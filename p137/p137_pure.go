package p137

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p127"
	"math"
	"unsafe"
)

func Fn295(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, g, Q, R, S, T, U, h, d, u, v int32
	var w, V, W, X, Y, Z, aa, ab, n, ac, ad, x, ae, o, e, i int32
	var af, y, ag, ah, j, ai, aj, z, A, ak, al, B, am, c, an, ao int32
	var C, D, E, F, G, H, ap, p, aq, I, ar, as, J, f, at, q int32
	var r, s, t, au, av, aw, ax, ay, az, k, aA, aB, aC int32
	l = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	h = l0
	d = l1
	u = l
	v = l
	w = l
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	n = l
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	o = u
	e = v
	i = w
i:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(n == y) != 0 {
		goto j
	}
	j = o
k:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto l
	}
	z = base.B2i32(j == 0)
m:
	if z != 0 {
		goto n
	}
	A = 1
o:
	if A == 0 {
		f = e
		goto a
	}
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	c = d
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	p = h
s:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
	J = e
u:
	f = J
a:
	at = m.G1
	if at == 0 {
		goto v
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
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = Q
	d = U
	u = R
	v = S
	w = T
	goto e
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = t
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 20
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	n = ab
	goto g
h:
	ad = m.G0
	x = ad - 16
	m.G0 = x
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ae
	e = 0
	i = x
	goto i
j:
	m.StepsLeft = b - 1
	ag = Fn6068(m, d, o)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		q = h
		r = d
		s = o
		t = 0
		goto b
	}
	j = ag
	goto k
l:
	z = j
	goto m
n:
	A = ai
	goto o
p:
	m.StepsLeft = b - 1
	al = Fn293(m, h, d)
	a = m.M
	b = m.StepsLeft
	B = 1
	am = m.G1
	if am == B {
		q = h
		r = d
		s = j
		t = B
		goto b
	}
	c = al
	goto q
r:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ao & 31
w:
	switch E - 10 {
	case 0:
		f = e
		goto a
	default:
	case 5:
		goto x
	case 11:
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	p = ap
	goto s
x:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if G&1 == 0 {
		f = e
		goto a
	}
	if uint32(G) < 2 {
		goto A
	}
	H = 0
B:
	f = H
	goto a
y:
	if uint32(c) < 2 {
		goto C
	}
	F = 0
D:
	f = F
	goto a
c:
	C = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(C)%32)&43 != 0 {
		goto E
	}
	D = 0
F:
	if D != 0 {
		goto z
	}
	E = c&1 | 20
	goto w
E:
	D = base.B2i32(uint32(C) <= 5)
	goto F
C:
	F = 6
	goto D
A:
	H = 6
	goto B
t:
	I = 1
	m.StepsLeft = b - 1
	ar = Fn8618(m, c, p, I, i)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == I {
		q = p
		r = c
		s = j
		t = 2
		goto b
	}
	J = ar
	goto u
v:
	m.G0 = i + 16
	m.StepsLeft = b
	return f
}
func Fn308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, U, V, W, X, Y, n, Z, aa, ab, d, e, o, ac, ad, ae int32
	var af, ag, ah, ai, i, aj, C, ak, al, am, an, ao, ap, aq, j, ar int32
	var as, at, au, av, aw, ax, ay, D, E, az, aA, F, aB, aC, aD, aE int32
	var aF, aG, G, aH, aI, aJ, aK, aL, H, aM, k, aN, p, aO, aP, aQ int32
	var aR, aS, f, aT, aU, aV, aW, aX, q, r, l, I, J, aY, aZ, a0 int32
	var a1, a2, a3, a4, K, a5, a6, s, L, a7, a8, a9, t, u, ba, N int32
	var bb, bc, O, bd, be, bf, bg, bh, bi, bj, g, bk, bl, bm, P, Q int32
	var bn, h, bo, R, bp, bq, c, v, br, bs, bt, S, bu, w, x, y int32
	var z, bv, bw, bx, by, bz, bA, A, bB, bC, bD int32
	var T int64
	B = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	d = l0
	e = l1
	o = B
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	i = B
g:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(i == C) != 0 {
		goto h
	}
	k = o
i:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
	h = e
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	v = d
m:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto n
	}
	S = v
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = Z
	e = ab
	o = aa
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = z
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	m.StepsLeft = b
	return 0
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = ai
	goto g
h:
	ak = m.G1
	if ak == 2 {
		goto q
	}
	j = e
r:
	ar = m.G1
	as = m.G1
	if as == 2 {
		goto s
	}
	D = 0
t:
	if base.B2i32(ar == 0)|base.B2i32(D == 0) != 0 {
		goto u
	}
	F = j
v:
	aB = m.G1
	if aB == 0 {
		H = F
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G1
	if aM == 1 {
		w = d
		x = e
		y = o
		z = 0
		goto a
	}
	k = H
	goto i
q:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	j = aq
	goto r
w:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = E
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + G
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = j
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + G
	H = 0
	goto b
s:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	D = ay
	goto t
u:
	E = 0
	m.StepsLeft = b - 1
	az = Fn5768(m, j, 2, E)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto w
	}
	F = az
	goto v
j:
	p = 0
	aO = m.G1
	if aO == 2 {
		goto x
	}
	q = d
	r = 36
	l = 17199780
	I = p
	J = p
y:
	aY = m.G1
	if aY == 2 {
		goto z
	}
	K = p
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	t = I
	u = J
C:
	ba = m.G1
	N = 0
	if base.B2i32(ba == N)|base.B2i32(K == N) != 0 {
		goto D
	}
	O = l
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 1
	bn = m.G1
	if bn == Q {
		w = d
		x = e
		y = k
		z = Q
		goto a
	}
	h = P
	goto k
x:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = aT
	r = aU
	l = aV
	I = aX
	J = aW
	goto y
G:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	P = 0
	goto c
z:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	K = a4
	goto A
B:
	a6 = m.G0
	s = a6 - 16
	m.G0 = s
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = L
	a7 = *(*int32)(unsafe.Add(a, uint32(L+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+328)))
	t = a9
	u = s
	goto C
D:
	m.StepsLeft = b - 1
	bb = Fn4467(m, t, q, r, l)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto G
	}
	O = bb
	goto E
F:
	m.G0 = u + 16
	P = O
	goto c
l:
	R = h + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bp&1 == 0 {
		goto H
	}
	c = R
I:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 5335732447000657921
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(c))) = 131
	v = c
	goto m
H:
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	c = bq
	goto I
n:
	m.StepsLeft = b - 1
	bs = Fn307(m, h, k)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		w = v
		x = h
		y = k
		z = 2
		goto a
	}
	S = bs
	goto o
p:
	m.StepsLeft = b
	return S
}
func Fn431(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aV, aW, aX, aY, aZ, l, a0, a1, a2, a3, a4, e, W, am, X int32
	var Y, a5, a6, a7, a8, a9, ba, bb, f, bc, bd, an, n, be, ao, o int32
	var bf, bg, bh, bi, bj, g, bk, bl, bm, bn, bo, bp, Z, h, A, ap int32
	var B, C, bq, br, bs, bt, bu, bv, bw, p, bx, by, D, E, c, bz int32
	var aq, bA, bB, ar, bC, bD, F, bE, as, bF, bG, aa, at, bH, bI, au int32
	var av, bJ, G, H, I, bK, bL, bM, q, bN, ab, bO, bP, J, bQ, bR int32
	var bS, K, bT, aw, L, N, O, P, Q, bU, bV, bW, bX, bY, bZ, i int32
	var b0, b1, b2, ax, b3, j, b4, b5, r, b6, ay, b7, b8, az, b9, ac int32
	var ca, s, cb, aA, t, aB, cc, aC, cd, ad, ce, cf, cg, ch, ci, ae int32
	var cj, ck, cl, u, aD, aE, cm, cn, co, cp, cq, cr, cs, aF, ct, aG int32
	var cu, R, S, cv, aH, af, cw, cx, d, cy, ag, aI, cz, aJ, aK, cA int32
	var cB, cC, cD, cE, cF, ah, cG, cH, cI, aL, cJ, aM, T, cK, cL, aN int32
	var cM, cN, U, cO, aO, cP, cQ, cR, cS, cT, ai, cU, cV, cW, V, aj int32
	var aP, cX, cY, cZ, c0, c1, c2, c3, aQ, c4, c5, ak, c6, aR, c7, c8 int32
	var aS, c9, da, db, dc, dd, de, df, al, dg, dh, di, aT, dj, aU, dk int32
	var v, w, x, y, dl, dm, dn, do, dp, dq, z, dr, ds, dt int32
	k = 0
	aV = m.G1
	if aV == 2 {
		goto g
	}
	e = l0
	W = k
	am = k
	X = k
	Y = k
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	f = k
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	n = am
l:
	be = m.G1
	ao = 0
	if base.B2i32(be == ao)|base.B2i32(f == ao) != 0 {
		goto m
	}
	j = X
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	r = W
p:
	b6 = m.G1
	if r != 0 {
		goto q
	}
	ay = 1
r:
	if ay != 0 {
		goto s
	}
	s = r
t:
	cb = m.G1
	if cb != 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = aA
	aB = base.B2i32(aA+1073741824 < 0)
v:
	cc = m.G1
	if aB|cc == 0 {
		goto w
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	aM = t
y:
	T = aM
z:
	cK = m.G1
	if cK == 0 {
		goto A
	}
B:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	U = T
D:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	aU = U
F:
	dk = m.G1
	if dk == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = a0
	W = a4
	am = a1
	X = a2
	Y = a3
	goto h
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = y
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = Y
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	m.StepsLeft = b
	return 0
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto j
k:
	bd = m.G0
	an = bd - 16
	m.G0 = an
	n = an
	goto l
m:
	o = 0
	bf = m.G1
	if bf == 2 {
		goto H
	}
	Z = e
	h = 10
	A = o
	ap = o
	B = o
	C = o
I:
	bq = m.G1
	if bq == 2 {
		goto J
	}
	p = o
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	E = Z
	c = ap
M:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(p == aq) != 0 {
		goto N
	}
	ar = E
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	F = ar
Q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(p == 1) != 0 {
		goto R
	}
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	G = F
	H = B
	I = C
U:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 2) != 0 {
		goto V
	}
	q = G
W:
	bN = m.G1
	if bN != 0 {
		goto X
	}
	ab = base.B2i32(A == 0)
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
	J = q
aa:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(p == 3) != 0 {
		goto ab
	}
ac:
	bS = m.G1
	if bS == 0 {
		goto ad
	}
	K = J
c:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b3 = m.G1
	if b3 == 1 {
		v = e
		w = W
		x = X
		y = 0
		goto a
	}
	j = ax
	goto n
H:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = bk
	h = bp
	A = bl
	ap = bm
	B = bn
	C = bo
	goto I
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = Q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	ax = 0
	goto d
J:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	p = bw
	goto K
L:
	by = m.G0
	D = by - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	E = D + 12
	c = D
	goto M
N:
	m.StepsLeft = b - 1
	bA = Fn7599(m, E)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		L = E
		N = h
		O = B
		P = C
		Q = 0
		goto b
	}
	ar = bA
	goto O
P:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = bD
	goto Q
R:
	m.StepsLeft = b - 1
	Fn7603(m, F)
	a = m.M
	b = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		L = F
		N = h
		O = B
		P = C
		Q = as
		goto b
	}
	goto S
T:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = aa + 16
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if bH&32 != 0 {
		goto af
	}
	au = at
ag:
	if A != 0 {
		goto ah
	}
	av = c + 8
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	G = bJ
	H = au
	I = av
	goto U
af:
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bI
	goto ag
ah:
	av = 0
	goto ai
V:
	m.StepsLeft = b - 1
	bL = Fn3274(m, H, G, I, 0, h, 7)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		L = G
		N = h
		O = H
		P = I
		Q = 2
		goto b
	}
	q = bL
	goto W
X:
	ab = h
	goto Y
Z:
	if ab != 0 {
		K = q
		goto c
	}
	if q != 2 {
		K = q
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = bP
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3279(m, J)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		L = J
		N = ab
		O = H
		P = I
		Q = 3
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.G0 = c + 16
	if K == 2 {
		goto aj
	}
	aw = K
ak:
	ax = aw
	goto d
aj:
	aw = 1
	goto ak
o:
	b5 = *(*int32)(unsafe.Add(a, _consts[3]))
	r = b5
	goto p
q:
	ay = b6
	goto r
s:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto al
	}
	ac = r
am:
	ca = m.G1
	if ca == 0 {
		goto an
	}
ao:
	s = ac
	goto t
al:
	m.StepsLeft = b - 1
	b8 = Fn7932(m, 16957579, 2)
	a = m.M
	b = m.StepsLeft
	az = 1
	b9 = m.G1
	if b9 == az {
		v = e
		w = r
		x = j
		y = az
		goto a
	}
	ac = b8
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[3])) = ac
	goto ao
u:
	t = e
	aB = Y
	goto v
w:
	aC = 1
	T = t<<(uint(aC)%32) | aC
	goto z
x:
	ad = 0
	ce = m.G1
	if ce == 2 {
		goto ap
	}
	u = t
	aD = ad
	aE = ad
aq:
	cm = m.G1
	if cm == 2 {
		goto ar
	}
	aF = ad
as:
	ct = m.G1
	if ct == 0 {
		goto at
	}
	R = aD
	S = aE
au:
	cv = m.G1
	aH = 0
	if base.B2i32(cv == aH)|base.B2i32(aF == aH) != 0 {
		goto av
	}
	d = R
aw:
	cy = m.G1
	if cy == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		v = t
		w = s
		x = j
		y = 2
		goto a
	}
	aM = aL
	goto y
ap:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	ck = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	u = cj
	aD = ck
	aE = cl
	goto aq
ay:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = S
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aL = 0
	goto e
ar:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aF = cs
	goto as
at:
	aG = u >> 31
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	R = cu
	S = aG ^ u - aG
	goto au
av:
	af = 1
	m.StepsLeft = b - 1
	cw = Fn3245(m, R, af, af)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == af {
		goto ay
	}
	d = cw
	goto aw
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag&16384 != 0 {
		goto az
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = S
	aJ = ag
	aK = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aK
	if u < 0 {
		goto aB
	}
aC:
	aL = d
	goto e
az:
	aI = ag&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = aI
	aK = S
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ & -8193
	goto aC
A:
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	goto B
C:
	aN = 1
	m.StepsLeft = b - 1
	cM = Fn8618(m, 21, s, aN, n)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == aN {
		v = T
		w = s
		x = j
		y = 3
		goto a
	}
	U = cM
	goto D
E:
	aO = 0
	cP = m.G1
	if cP == 2 {
		goto aD
	}
	V = j
	aj = U
	aP = aO
aE:
	cX = m.G1
	if cX == 2 {
		goto aF
	}
	aQ = aO
aG:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	ak = aP
aI:
	c6 = m.G1
	aR = 0
	if base.B2i32(c6 == aR)|base.B2i32(aQ == aR) != 0 {
		goto aJ
	}
	aS = V
aK:
	c9 = m.G1
	if c9 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dj = m.G1
	if dj == 1 {
		v = U
		w = s
		x = j
		y = 4
		goto a
	}
	aU = aT
	goto F
aD:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	cV = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	V = cU
	aj = cV
	aP = cW
	goto aE
aM:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(al))) = V
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	aT = 0
	goto f
aF:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aQ = c3
	goto aG
aH:
	c5 = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = c5
	goto aI
aJ:
	m.StepsLeft = b - 1
	c7 = Fn6863(m, ak, V, aj)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aM
	}
	aS = c7
	goto aK
aL:
	aT = aS
	goto f
G:
	m.G0 = n + 16
	m.StepsLeft = b
	return aU
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aj, ak, al, am, an, r, ao, ap, aq, ar, f, g, s, L, as int32
	var at, au, av, aw, ax, ay, i, az, t, aA, aB, N, d, aC, O, u int32
	var e, aD, aE, P, aF, aG, Q, j, aH, R, C, aI, aJ, S, aK, D int32
	var aL, v, w, aM, T, aN, aO, aP, aQ, aR, U, aS, aT, h, c, aU int32
	var aV, aW, aX, aY, aZ, a0, E, a1, V, x, a2, a3, a4, F, W, a5 int32
	var G, a6, a7, X, a8, Y, Z, a9, ba, H, bb, k, bc, bd, aa, be int32
	var ab, bf, ac, ad, bg, bh, bi, bj, bk, bl, ae, bm, bn, bo, I, bp int32
	var J, bq, l, y, z, br, af, bs, bt, ag, ah, ai, bu, bv, K, bw int32
	var bx, by, n, o, p, q, bz, bA, bB, bC, bD, bE, A, bF, bG, bH int32
	B = 0
	aj = m.G1
	if aj == 2 {
		goto k
	}
	f = l0
	g = l1
	s = l2
	L = B
l:
	as = m.G1
	if as == 2 {
		goto m
	}
	i = B
n:
	az = m.G1
	if az != 0 {
		goto o
	}
	t = base.B2i32(f <= 0)
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	N = B
	d = t
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	u = f
	e = g
t:
	aD = m.G1
	if aD|u == 0 {
		j = e >> 1
		goto u
	}
	aE = m.G1
	P = 0
	if base.B2i32(aE == P)|base.B2i32(i == P) != 0 {
		goto v
	}
	Q = u
w:
	j = Q
u:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	C = j
y:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	D = C
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	v = D
	w = e
e:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	J = v
D:
	bq = m.G1
	if bq == 0 {
		goto E
	}
	l = J
	y = w
	z = d
f:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	ag = l
	ah = y
	ai = z
I:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	K = ag
K:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	by = m.G1
	if by == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = ao
	g = ap
	s = aq
	L = ar
	goto l
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = q
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	m.StepsLeft = b
	return 0
m:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	i = ay
	goto n
o:
	t = L
	goto p
q:
	if t != 0 {
		l = f
		y = g
		z = t
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	N = base.B2i32(f == 1)
	d = aB
	goto r
s:
	if N != 0 {
		v = f
		w = g
		goto e
	}
	if f != 2 {
		l = f
		y = g
		z = d
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = base.B2i32(O&1 == 0)
	e = O
	goto t
v:
	m.StepsLeft = b - 1
	aF = Fn5894(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		n = u
		o = e
		p = d
		q = 0
		goto a
	}
	Q = aF
	goto w
x:
	if j < 0 {
		ag = j
		ah = e
		ai = d
		goto I
	}
	R = base.B2i32(j == 0)
	if j == 0 {
		v = R
		w = e
		goto e
	}
	C = R
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn518(m, s, d, e)
	a = m.M
	b = m.StepsLeft
	S = 1
	aK = m.G1
	if aK == S {
		n = C
		o = e
		p = d
		q = S
		goto a
	}
	D = aJ
	goto A
B:
	m.StepsLeft = b
	return D
C:
	T = 0
	aN = m.G1
	if aN == 2 {
		goto O
	}
	h = s
	c = d
P:
	aU = m.G1
	if aU == 2 {
		goto Q
	}
	E = T
R:
	a1 = m.G1
	if a1 == 0 {
		goto S
	}
	x = T
T:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
V:
	a8 = m.G1
	Y = 0
	if base.B2i32(a8 == Y)|base.B2i32(E == Y) != 0 {
		goto W
	}
	H = h
X:
	bb = m.G1
	if bb == 0 {
		goto Y
	}
	k = H
b:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(E == 1) != 0 {
		goto Z
	}
	ab = k
aa:
	bf = m.G1
	if bf == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		n = v
		o = w
		p = d
		q = 2
		goto a
	}
	J = I
	goto D
O:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	aT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h = aS
	c = aT
	goto P
g:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	I = 0
	goto c
Q:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	E = a0
	goto R
S:
	V = 0
	x = base.B2i32(c == V) | base.B2i32(c&3 != V)
	goto T
U:
	if x != 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = a4 & -2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17211488 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if W != 0 {
		F = W
		goto ac
	}
h:
	if c&1 != 0 {
		goto d
	}
	if c == 0 {
		goto i
	}
	if c&2 != 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a5 & 31
	a6 = base.B2i32(G == 10)
	if x|a6 == 0 {
		X = G
		goto j
	}
	if G != 10 {
		k = h
		goto b
	}
d:
	goto V
j:
	switch X - 4 {
	case 0, 11:
		goto d
	default:
		k = h
		goto b
	}
i:
	if x != 0 {
		k = h
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	X = a7 & 31
	goto j
W:
	Z = 1
	m.StepsLeft = b - 1
	a9 = Fn518(m, h, c, Z)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == Z {
		ac = h
		ad = 0
		goto g
	}
	H = a9
	goto X
Y:
	I = H
	goto c
Z:
	m.StepsLeft = b - 1
	bd = Fn5875(m, k, c, 47)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		ac = k
		ad = aa
		goto g
	}
	ab = bd
	goto aa
ab:
	I = ab
	goto c
E:
	m.StepsLeft = b
	return J
F:
	af = 1
	m.StepsLeft = b - 1
	Fn8594(m, l, af, 2)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == af {
		n = l
		o = y
		p = z
		q = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	K = bv
	goto K
L:
	m.StepsLeft = b - 1
	Fn3986(m, K, 16843808, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = K
		o = ah
		p = ai
		q = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var L, v, d, e, f, w, x, N, O, P, y, g, h, z, A, Q int32
	var R, S, o, T, U, i, j, B, C, D, V, W, E, X, Y, Z int32
	var p, aa, ab, ac, ad, ae, q, af, r, ag, s, ah, ai, aj, ak, F int32
	var k, G, l, n, al, am, an, ao, ap int32
	var b, aq, aB, H, aC, ar, aD, I, aE, as, aF, J, aG, at, aH, au int64
	var t, av, aw, ax, ay, az, aI, aJ, aK, aL, aA, u, aM, aN, aO, aP int64
	var aQ, aR, K, aS int64
	L = l4 << 27
	v = 1
	d = L | v
	b = base.I64_extend_i32_u(d)
	e = l4
	f = v
	w = 17
	x = v
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e&f == 0 {
		goto d
	}
	aq = base.I64_extend_i32_u(w)
	aB = base.I64_rem_u_s(aq*base.I64_extend_i32_u(x), b)
	N = base.I32_wrap_i64(aB)
	if e == f {
		goto e
	}
	O = e ^ f
	P = N
	H = aq
f:
	aC = base.I64_rem_u_s(H*H, b)
	e = O
	f = f << 1
	w = base.I32_wrap_i64(aC)
	x = P
	goto c
e:
	y = 1
	g = y << (uint(27-l0) % 32)
	h = y
	z = y
	A = N
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g&h == 0 {
		goto h
	}
	ar = base.I64_extend_i32_u(A)
	aD = base.I64_rem_u_s(ar*base.I64_extend_i32_u(z), b)
	Q = base.I32_wrap_i64(aD)
	if g == h {
		goto i
	}
	R = g ^ h
	S = Q
	I = ar
j:
	aE = base.I64_rem_u_s(I*I, b)
	g = R
	h = h << 1
	z = S
	A = base.I32_wrap_i64(aE)
	goto g
d:
	O = e
	P = x
	H = base.I64_extend_i32_u(w)
	goto f
i:
	o = 1
	T = o << (uint(l0) % 32)
	U = L - o
	i = U
	j = o
	B = Q
	C = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i&j == 0 {
		goto l
	}
	as = base.I64_extend_i32_u(B)
	aF = base.I64_rem_u_s(as*base.I64_extend_i32_u(C), b)
	D = base.I32_wrap_i64(aF)
	if i == j {
		goto m
	}
	V = i ^ j
	W = D
	J = as
n:
	aG = base.I64_rem_u_s(J*J, b)
	i = V
	j = j << 1
	B = base.I32_wrap_i64(aG)
	C = W
	goto k
h:
	R = g
	S = z
	I = base.I64_extend_i32_u(A)
	goto j
m:
	E = l0 - 1
	if E <= 0 {
		goto o
	}
	at = base.I64_extend_i32_u(D)
	aH = base.I64_rem_u_s(at*at, base.I64_extend_i32_u(d))
	m.StepsLeft = a - 1
	Fn541(m, l0, l1, l3, l2, E-1, base.I32_wrap_i64(aH), d)
	c = m.M
	a = m.StepsLeft
	X = l3
p:
	Y = 1
	Z = Y << (uint(l0-Y) % 32)
	p = l0 + (E ^ -1)
	aa = int32(uint32(Z) >> (uint(p) % 32))
	if aa != 0 {
		goto q
	}
r:
	ak = 1
	F = T
	k = ak
	G = ak
	l = U
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k&l == 0 {
		goto t
	}
	aA = base.I64_extend_i32_u(F)
	u = base.I64_rem_u_s(aA*base.I64_extend_i32_u(G), b)
	if k != l {
		goto u
	}
	if l0 != 0 {
		goto v
	}
	aQ = int64(*(*uint32)(unsafe.Add(c, uint32(l2))))
	aR = base.I64_rem_u_s(u*aQ, b)
	*(*uint32)(unsafe.Add(c, uint32(l2))) = uint32(aR)
a:
	m.StepsLeft = a
	return
l:
	V = i
	W = C
	J = base.I64_extend_i32_u(B)
	goto n
o:
	X = l1
	goto p
q:
	ab = 1
	ac = ab << (uint(p) % 32)
	ad = 2
	au = base.I64_extend_i32_u(D)
	t = base.I64_extend_i32_u(d)
	ae = d - ab
	q = 0
	av = 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = av & 4294967295
	af = 2
	ax = base.I64_extend_i32_u(ae)
	r = X + q<<1<<(uint(p)%32)<<(uint(af)%32)
	ag = ac
	s = l2 + q<<(uint(p)%32)<<(uint(af)%32)
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int64(*(*uint32)(unsafe.Add(c, uint32(r))))
	az = int64(*(*uint32)(unsafe.Add(c, uint32(r+ac<<(uint(ad)%32)))))
	aI = base.I64_rem_u_s(ay+az*ax, t)
	*(*uint32)(unsafe.Add(c, uint32(s+Z<<(uint(ad)%32)))) = uint32(aI)
	aJ = base.I64_rem_u_s(ay+az*aw, t)
	*(*uint32)(unsafe.Add(c, uint32(s))) = uint32(aJ)
	ah = 4
	ai = ag - 1
	if ai != 0 {
		r = r + ah
		ag = ai
		s = s + ah
		goto x
	}
	aK = base.I64_rem_u_s(au*aw, t)
	aL = base.I64_rem_u_s(au*ax, t)
	aj = q + 1
	if aj != aa {
		ae = base.I32_wrap_i64(aL)
		q = aj
		av = aK
		goto w
	}
	goto r
b:
	aS = base.I64_rem_u_s(K*K, b)
	F = base.I32_wrap_i64(aS)
	k = k << 1
	G = ao
	l = ap
	goto s
t:
	ao = G
	ap = l
	K = base.I64_extend_i32_u(F)
	goto b
u:
	ao = base.I32_wrap_i64(u)
	ap = k ^ l
	K = aA
	goto b
v:
	n = l2
	al = T & 2147483646
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int64(*(*uint32)(unsafe.Add(c, uint32(n))))
	aN = base.I64_rem_u_s(u*aM, b)
	*(*uint32)(unsafe.Add(c, uint32(n))) = uint32(aN)
	am = n + 4
	aO = int64(*(*uint32)(unsafe.Add(c, uint32(am))))
	aP = base.I64_rem_u_s(u*aO, b)
	*(*uint32)(unsafe.Add(c, uint32(am))) = uint32(aP)
	an = al - 2
	if an != 0 {
		n = n + 8
		al = an
		goto y
	}
	goto a
	goto a
}
func Fn731(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ad, ae, af, ag, ah, q, ai, aj, ak, al, c, d, E, i, am int32
	var an, ao, ap, aq, ar, as, g, at, h, au, av, F, G, r, H, e int32
	var aw, C, I, ax, J, ay, az, aA, K, L, aB, N, f, s, aC, t int32
	var aD, aE, aF, aG, aH, aI, O, aJ, aK, u, v, aL, aM, aN, aO, aP int32
	var aQ, aR, P, aS, Q, aT, R, aU, aV, aW, S, T, aX, aY, aZ, a0 int32
	var a1, a2, U, a3, a4, a5, V, a6, a7, D, a8, a9, ba, w, bb, bc int32
	var bd, be, bf, bg, W, bh, bi, x, y, bj, bk, bl, bm, bn, bo, bp int32
	var X, bq, Y, br, Z, bs, bt, bu, aa, ab, bv, bw, bx, by, bz, bA int32
	var ac, bB, bC, bD, bE, bF, j, z, A, bG, bH, bI, k, l, n, o int32
	var bJ, bK, bL, bM, bN, bO, B, bP, bQ, bR int32
	p = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	c = l0
	d = l1
	E = p
	i = p
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	g = p
h:
	at = m.G1
	if at != 0 {
		goto i
	}
	h = base.B2i32(c == 0)
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	r = h
	H = p
	e = i
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
n:
	ax = m.G1
	J = 0
	if base.B2i32(ax == J)|base.B2i32(g == J) != 0 {
		goto o
	}
p:
	az = m.G1
	if az == 0 {
		goto q
	}
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	f = c
	s = r
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	t = s
v:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	D = t
z:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	w = D
B:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
	j = f
	z = w
	A = e
b:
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
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = ai
	d = aj
	E = ak
	i = al
	goto f
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = o
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = as
	goto h
i:
	h = E
	goto j
k:
	if h != 0 {
		j = c
		z = h
		A = i
		goto b
	}
	if c&3 != 0 {
		j = c
		z = h
		A = i
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 12 {
		j = c
		z = h
		A = i
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = F & -2
	r = G
	H = G
	e = F
	goto l
m:
	C = H
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 17217000 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if I != 0 {
		C = I
		goto I
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4012(m, r, 17217000)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		k = c
		l = r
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
	K = c + 20
	L = 1
	if e&L != 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	N = aB
K:
	f = N
	s = base.B2i32(d&L == 0)
	goto t
J:
	N = K
	goto K
u:
	if s != 0 {
		D = s
		goto z
	}
	t = d >> 1
	goto v
w:
	aE = m.G1
	if aE == 2 {
		goto L
	}
	u = f
	v = t
M:
	aL = m.G1
	if aL == 2 {
		goto N
	}
	P = 0
O:
	aS = m.G1
	if u != 0 {
		goto P
	}
	Q = 1
Q:
	if Q != 0 {
		goto R
	}
S:
	aW = m.G1
	if aW == 0 {
		goto T
	}
c:
	V = 1
	a6 = m.G1
	if a6 == V {
		k = f
		l = t
		n = e
		o = V
		goto a
	}
	goto x
L:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	aK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	u = aJ
	v = aK
	goto M
U:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = v
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	goto c
N:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	P = aR
	goto O
P:
	Q = aS
	goto Q
R:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(P == R) != 0 {
		goto V
	}
W:
	aV = m.G1
	if aV == 0 {
		goto X
	}
	goto S
V:
	m.StepsLeft = b - 1
	Fn9746(m, 16825942, 16908527, 538, 16793310)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto U
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	S = 2
	if 8 <= uint32(v-S) {
		goto Y
	}
	T = v
Z:
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = T
	goto c
Y:
	T = S
	goto Z
y:
	m.StepsLeft = b
	return d
A:
	m.StepsLeft = b - 1
	a9 = Fn5894(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = f
		l = D
		n = e
		o = 2
		goto a
	}
	w = a9
	goto B
C:
	bc = m.G1
	if bc == 2 {
		goto aa
	}
	x = f
	y = w
ab:
	bj = m.G1
	if bj == 2 {
		goto ac
	}
	X = 0
ad:
	bq = m.G1
	if x != 0 {
		goto ae
	}
	Y = 1
af:
	if Y != 0 {
		goto ag
	}
ah:
	bu = m.G1
	if bu == 0 {
		goto ai
	}
d:
	bE = m.G1
	if bE == 1 {
		k = f
		l = w
		n = e
		o = 3
		goto a
	}
	goto D
aa:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	bi = *(*int32)(unsafe.Add(a, uint32(W)+4))
	x = bh
	y = bi
	goto ab
aj:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	goto d
ac:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	X = bp
	goto ad
ae:
	Y = bq
	goto af
ag:
	br = m.G1
	Z = 0
	if base.B2i32(br == Z)|base.B2i32(X == Z) != 0 {
		goto ak
	}
al:
	bt = m.G1
	if bt == 0 {
		goto am
	}
	goto ah
ak:
	m.StepsLeft = b - 1
	Fn9746(m, 16825942, 16908527, 538, 16793310)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto aj
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aa = 2
	if 8 <= uint32(y-aa) {
		goto an
	}
	ab = y
ao:
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = ab
	goto d
an:
	ab = aa
	goto ao
E:
	m.StepsLeft = b
	return d
F:
	m.StepsLeft = b - 1
	Fn4013(m, j, 16825936)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		k = j
		l = z
		n = A
		o = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ab, ac, ad, ae, af, q, ag, ah, ai, aj, c, d, E, i, ak int32
	var al, am, an, ao, ap, aq, g, ar, h, as, at, F, G, r, H, e int32
	var au, C, I, av, J, aw, ax, ay, K, L, az, N, f, s, aA, t int32
	var aB, aC, aD, aE, aF, aG, O, aH, aI, u, v, aJ, aK, aL, aM, aN int32
	var aO, aP, P, aQ, Q, aR, R, aS, aT, aU, S, aV, aW, aX, aY, aZ int32
	var a0, T, a1, a2, a3, U, a4, a5, D, a6, a7, a8, w, a9, ba, bb int32
	var bc, bd, be, V, bf, bg, x, y, bh, bi, bj, bk, bl, bm, bn, W int32
	var bo, X, bp, Y, bq, br, bs, Z, bt, bu, bv, bw, bx, by, aa, bz int32
	var bA, bB, bC, bD, j, z, A, bE, bF, bG, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, B, bN, bO, bP int32
	p = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	d = l1
	E = p
	i = p
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	g = p
h:
	ar = m.G1
	if ar != 0 {
		goto i
	}
	h = base.B2i32(c == 0)
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	r = h
	H = p
	e = i
l:
	au = m.G1
	if au == 0 {
		goto m
	}
n:
	av = m.G1
	J = 0
	if base.B2i32(av == J)|base.B2i32(g == J) != 0 {
		goto o
	}
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
r:
	ay = m.G1
	if ay == 0 {
		goto s
	}
	f = c
	s = r
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	t = s
v:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	D = t
z:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	w = D
B:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bD = m.G1
	if bD == 0 {
		goto E
	}
	j = f
	z = w
	A = e
b:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bG = m.G1
	if bG == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = ag
	d = ah
	E = ai
	i = aj
	goto f
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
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
	g = aq
	goto h
i:
	h = E
	goto j
k:
	if h != 0 {
		j = c
		z = h
		A = i
		goto b
	}
	if c&3 != 0 {
		j = c
		z = h
		A = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 12 {
		j = c
		z = h
		A = i
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = F & -2
	r = G
	H = G
	e = F
	goto l
m:
	C = H
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 17217000 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if I != 0 {
		C = I
		goto I
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4012(m, r, 17217000)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		k = c
		l = r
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
	K = c + 20
	L = 1
	if e&L != 0 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	N = az
K:
	f = N
	s = base.B2i32(d&L == 0)
	goto t
J:
	N = K
	goto K
u:
	if s != 0 {
		D = s
		goto z
	}
	t = d >> 1
	goto v
w:
	aC = m.G1
	if aC == 2 {
		goto L
	}
	u = f
	v = t
M:
	aJ = m.G1
	if aJ == 2 {
		goto N
	}
	P = 0
O:
	aQ = m.G1
	if u != 0 {
		goto P
	}
	Q = 1
Q:
	if Q != 0 {
		goto R
	}
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
c:
	U = 1
	a4 = m.G1
	if a4 == U {
		k = f
		l = t
		n = e
		o = U
		goto a
	}
	goto x
L:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	u = aH
	v = aI
	goto M
U:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = v
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	goto c
N:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	P = aP
	goto O
P:
	Q = aQ
	goto Q
R:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(P == R) != 0 {
		goto V
	}
W:
	aT = m.G1
	if aT == 0 {
		goto X
	}
	goto S
V:
	m.StepsLeft = b - 1
	Fn9746(m, 16825942, 16908527, 550, 16856121)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto U
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if v < 0 {
		goto Y
	}
	S = v
Z:
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = S
	goto c
Y:
	S = -1
	goto Z
y:
	m.StepsLeft = b
	return d
A:
	m.StepsLeft = b - 1
	a7 = Fn5894(m, d)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		k = f
		l = D
		n = e
		o = 2
		goto a
	}
	w = a7
	goto B
C:
	ba = m.G1
	if ba == 2 {
		goto aa
	}
	x = f
	y = w
ab:
	bh = m.G1
	if bh == 2 {
		goto ac
	}
	W = 0
ad:
	bo = m.G1
	if x != 0 {
		goto ae
	}
	X = 1
af:
	if X != 0 {
		goto ag
	}
ah:
	bs = m.G1
	if bs == 0 {
		goto ai
	}
d:
	bC = m.G1
	if bC == 1 {
		k = f
		l = w
		n = e
		o = 3
		goto a
	}
	goto D
aa:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	bg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	x = bf
	y = bg
	goto ab
aj:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = y
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	goto d
ac:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	W = bn
	goto ad
ae:
	X = bo
	goto af
ag:
	bp = m.G1
	Y = 0
	if base.B2i32(bp == Y)|base.B2i32(W == Y) != 0 {
		goto ak
	}
al:
	br = m.G1
	if br == 0 {
		goto am
	}
	goto ah
ak:
	m.StepsLeft = b - 1
	Fn9746(m, 16825942, 16908527, 550, 16856121)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aj
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if y < 0 {
		goto an
	}
	Z = y
ao:
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = Z
	goto d
an:
	Z = -1
	goto ao
E:
	m.StepsLeft = b
	return d
F:
	m.StepsLeft = b - 1
	Fn4013(m, j, 16825936)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		k = j
		l = z
		n = A
		o = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, al, am, an, ao, ap, e, aq, ar, as, at, au, y, K, L, N int32
	var O, av, aw, ax, ay, az, aA, aB, z, aC, aD, P, aE, Q, f, q int32
	var r, g, R, aF, aG, aH, aI, aJ, aK, S, A, aL, aM, aN, aO, aP int32
	var T, aQ, aR, U, V, aS, aT, aU, aV, aW, aX, aY, W, aZ, a0, X int32
	var a1, Y, s, h, a2, a3, Z, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var aa, bd, be, bf, ab, bg, ac, t, bh, bi, B, bj, bk, bl, bm, bn int32
	var i, bo, bp, bq, br, bs, j, u, k, ad, C, bt, bu, bv, bw, bx int32
	var by, bz, v, bA, bB, D, l, bC, ae, bD, bE, w, bF, bG, bH, n int32
	var x, bI, af, bJ, bK, ag, bL, E, bM, F, bN, bO, ah, bP, bQ, bR int32
	var bS, bT, G, H, I, J, bU, bV, bW, bX, bY, bZ, o, b0, b1, b2 int32
	var ai, b3, d, b4, aj, ak, b5, b6, b7, b8, b9, ca, p, cb, cc, cd int32
	_ = bP
	c = 0
	al = m.G1
	if al == 2 {
		goto g
	}
	y = l0
	K = c
	L = c
	N = c
	O = c
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	z = c
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	f = K
	q = L
	r = N
	g = O
	R = c
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
n:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(z == S) != 0 {
		goto o
	}
	ac = r
p:
	t = ac
c:
	bh = m.G1
	if bh == 0 {
		goto q
	}
r:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(z == 1) != 0 {
		goto s
	}
t:
	d = q
a:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = aq
	K = au
	L = ar
	N = at
	O = as
	goto h
d:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ak
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	m.StepsLeft = b
	return 0
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	z = aB
	goto j
k:
	aD = m.G0
	P = aD - 16
	m.G0 = P
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(uint32(aE)>>8) & 127
	f = Q
	q = 0
	r = 16921990
	g = P
	R = Q - 14
	goto l
m:
	switch R {
	case 0, 1, 25, 28, 32, 33:
		d = q
		goto a
	default:
	case 22, 23:
		goto v
	case 24:
		goto w
	case 26:
		goto x
	case 27:
		goto y
	case 99:
		t = r
		goto c
	case 100:
		goto z
	}
	goto n
z:
	t = 16917526
	goto c
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = aJ
	goto a
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = aI
	goto a
w:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = aH
	goto a
v:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = aG
	goto a
o:
	A = 0
	aL = m.G1
	if aL == 2 {
		goto A
	}
	U = A
	V = A
B:
	aS = m.G1
	if aS == 2 {
		goto C
	}
	W = A
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	s = U
	h = V
F:
	a2 = m.G1
	if a2 == 0 {
		goto G
	}
H:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(W == Z) != 0 {
		goto I
	}
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
L:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = m.G1
	if bg == 1 {
		aj = r
		ak = 0
		goto d
	}
	ac = ab
	goto p
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	aR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = aR
	V = aQ
	goto B
N:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = s
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	ab = 0
	goto e
C:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = aY
	goto D
E:
	a0 = m.G0
	X = a0 - 16
	m.G0 = X
	if uint32(f) <= 111 {
		goto O
	}
	Y = 0
P:
	s = Y
	h = X
	goto F
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[7])))
	Y = a1
	goto P
G:
	if s != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto H
I:
	m.StepsLeft = b - 1
	Fn4006(m, 16906719, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto N
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = h + 16
	ab = s
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	goto r
s:
	B = 0
	bj = m.G1
	if bj == 2 {
		goto Q
	}
	j = y
	u = 16817992
	k = g
	ad = B
	C = B
R:
	bt = m.G1
	if bt == 2 {
		goto S
	}
	v = B
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	l = ad
V:
	bC = m.G1
	ae = 0
	if base.B2i32(bC == ae)|base.B2i32(v == ae) != 0 {
		goto W
	}
	w = u
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	n = k
	x = C
Z:
	bI = m.G1
	if n != 0 {
		goto aa
	}
	af = 1
ab:
	if af != 0 {
		goto ac
	}
	F = n
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
af:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(v == 2) != 0 {
		goto ag
	}
ah:
	bR = m.G1
	if bR == 0 {
		goto ai
	}
f:
	ai = 1
	b3 = m.G1
	if b3 == ai {
		aj = t
		ak = ai
		goto d
	}
	goto t
Q:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bo
	u = bs
	k = bp
	ad = bq
	C = br
	goto R
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = J
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = I
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	goto f
S:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	v = bz
	goto T
U:
	bB = m.G0
	D = bB - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	l = D
	goto V
W:
	m.StepsLeft = b - 1
	bD = Fn7441(m, u, k)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		G = u
		H = k
		I = C
		J = 0
		goto b
	}
	w = bD
	goto X
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+256))
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	n = bH
	x = bG
	goto Z
aa:
	af = bI
	goto ab
ac:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(v == 1) != 0 {
		goto aj
	}
	E = n
ak:
	bM = m.G1
	if bM == 0 {
		goto al
	}
am:
	F = E
	goto ad
aj:
	m.StepsLeft = b - 1
	bK = Fn7932(m, 16823963, 13)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bL = m.G1
	if bL == ag {
		G = w
		H = n
		I = x
		J = ag
		goto b
	}
	E = bK
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[8])) = E
	goto am
ae:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	goto af
ag:
	ah = 1
	m.StepsLeft = b - 1
	bP = Fn8618(m, x, F, ah, l)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == ah {
		G = w
		H = F
		I = x
		J = 2
		goto b
	}
	goto ah
ai:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(j)+240)))
	bT = bS | 4096
	*(*uint16)(unsafe.Add(a, uint32(j)+240)) = uint16(bT)
	m.G0 = l + 16
	goto f
u:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
}
func Fn927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aW, aX, aY, aZ, a0, w, a1, a2, a3, a4, d, x, ak, al, a5 int32
	var a6, a7, a8, a9, ba, bb, n, bc, bd, y, z, am, an, Z, g, h int32
	var be, aa, ao, A, ab, ap, B, ac, bf, C, o, p, bg, bh, D, bi int32
	var aq, bj, bk, bl, E, bm, ar, bn, bo, bp, bq, br, F, bs, bt, bu int32
	var bv, G, ad, ae, as, bw, bx, by, bz, bA, bB, bC, at, bD, bE, af int32
	var bF, au, bG, bH, av, bI, bJ, bK, bL, bM, bN, bO, H, bP, bQ, bR int32
	var aw, ax, bS, ag, bT, bU, bV, I, q, bW, ay, bX, bY, az, bZ, b0 int32
	var aA, ah, b1, r, b2, b3, b4, b5, b6, i, b7, b8, b9, ca, cb, cc int32
	var c, f, aB, aC, aD, aE, cd, ce, cf, cg, ch, ci, cj, s, ck, cl int32
	var aF, aG, aH, e, j, J, t, cm, K, cn, co, u, k, cp, aI, cq int32
	var cr, v, cs, ct, aJ, cu, L, cv, cw, N, cx, aK, cy, cz, ai, cA int32
	var cB, cC, cD, aL, aM, aN, aO, cE, aP, aQ, aR, aS, cF, cG, aj, cH int32
	var cI, cJ, O, P, Q, R, S, T, cK, cL, cM, cN, cO, cP, l, cQ int32
	var cR, cS, cT, cU, aT, aU, cV, cW, aV, cX, U, V, W, cY, cZ, c0 int32
	var c1, c2, c3, X, c4, c5, c6 int32
	_ = cC
	Y = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	d = l0
	x = l1
	ak = Y
	al = Y
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	n = Y
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	C = x
	o = ak
	p = al
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	D = C
n:
	bi = m.G1
	aq = 0
	if base.B2i32(bi == aq)|base.B2i32(n == aq) != 0 {
		goto o
	}
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	E = D
r:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	ag = E
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	I = ag
	q = p
v:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	az = I
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	ah = az
z:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	aT = ah
	aU = q
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
F:
	aV = aU
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = a1
	x = a4
	ak = a2
	al = a3
	goto h
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = W
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	m.StepsLeft = b
	return 0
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
	y = 16
	z = bd - y
	m.G0 = z
	am = *(*int32)(unsafe.Add(a, uint32(d)+40))
	an = z + 12
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	Z = 2
	g = 0
	h = am
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(be)+uint32(_consts[9]))))
	if aa == -1 {
		goto I
	}
	if y <= aa {
		goto J
	}
	ao = y * g
	A = ao + aa
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(y)*base.I64_extend_i32_u(g))>>32) == 0)&base.B2i32(uint32(ao) <= uint32(A)) == 0 {
		goto K
	}
L:
	ab = h + 1
	if Z < 0 {
		g = A
		h = ab
		goto c
	}
	ap = Z - 1
	if ap != 0 {
		Z = ap
		g = A
		h = ab
		goto c
	}
	B = A
	ac = ab
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = ac - am
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = B
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	C = bf
	o = z
	p = B
	goto l
I:
	B = g
	ac = h
	goto d
J:
	B = g
	ac = h
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	goto L
m:
	if C != 0 {
		aT = C
		aU = p
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+156))
	D = bh
	goto n
o:
	m.StepsLeft = b - 1
	Fn910(m, d, D, 2)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		U = D
		V = p
		W = 0
		goto a
	}
	goto p
q:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+156))
	E = bl
	goto r
s:
	ar = 0
	bn = m.G1
	if bn == 2 {
		goto M
	}
	G = 16875377
	ad = 18
	ae = E
	as = ar
N:
	bw = m.G1
	if bw == 2 {
		goto O
	}
	at = ar
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	af = as
R:
	bF = m.G1
	au = 0
	if base.B2i32(bF == au)|base.B2i32(at == au) != 0 {
		goto S
	}
	av = G
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = 1
	bS = m.G1
	if bS == ax {
		U = E
		V = p
		W = ax
		goto a
	}
	ag = aw
	goto t
M:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	bt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bs
	ad = bt
	ae = bu
	as = bv
	goto N
V:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = af
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	aw = 0
	goto e
O:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	at = bC
	goto P
Q:
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	af = bE
	goto R
S:
	m.StepsLeft = b - 1
	bG = Fn7520(m, af, G, ad, ae)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto V
	}
	av = bG
	goto T
U:
	aw = av
	goto e
u:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	bV = *(*int32)(unsafe.Add(a, _consts[11]))
	I = bV
	q = bU
	goto v
w:
	ay = 1
	m.StepsLeft = b - 1
	bX = Fn8618(m, q, I, ay, o)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == ay {
		U = I
		V = q
		W = 2
		goto a
	}
	az = bX
	goto x
y:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	aA = b0 | 4096
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(aA)
	ah = aA
	goto z
A:
	r = 0
	b2 = m.G1
	if b2 == 2 {
		goto W
	}
	c = d
	f = 321
	aB = r
	aC = r
	aD = r
	aE = r
X:
	cd = m.G1
	if cd == 2 {
		goto Y
	}
	s = r
Z:
	ck = m.G1
	if ck == 0 {
		goto aa
	}
	e = aB
	j = aC
	J = aD
	t = aE
ab:
	cm = m.G1
	if cm == 0 {
		goto ac
	}
	K = J
ad:
	cn = m.G1
	if cn == 0 {
		goto ae
	}
	u = j
	k = K
af:
	cp = m.G1
	aI = 0
	if base.B2i32(cp == aI)|base.B2i32(s == aI) != 0 {
		goto ag
	}
	v = e
ah:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(s == 1) != 0 {
		goto ai
	}
	L = u
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	N = f
al:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(s == 2) != 0 {
		goto am
	}
	ai = v
an:
	cA = m.G1
	if cA == 0 {
		goto ao
	}
ap:
	aL = N
	aM = ai
	aN = L
	aO = k
aq:
	cE = m.G1
	if cE == 0 {
		goto ar
	}
	aP = aL
	aQ = aM
	aR = aN
	aS = aO
as:
	cF = m.G1
	if cF == 0 {
		goto at
	}
	aj = c
au:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(s == 3) != 0 {
		goto av
	}
aw:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
f:
	cT = m.G1
	if cT == 1 {
		U = ah
		V = q
		W = 3
		goto a
	}
	goto B
W:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = b7
	f = cc
	aB = b8
	aC = b9
	aD = ca
	aE = cb
	goto X
b:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = T
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 24
	goto f
Y:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	s = cj
	goto Z
aa:
	cl = m.G0
	aF = cl - 16
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e = aG
	j = aH
	J = base.B2i32(uint32(aH) < uint32(aG))
	t = aF
	goto ab
ac:
	if J != 0 {
		aP = f
		aQ = e
		aR = j
		aS = J
		goto as
	}
	K = base.B2i32(uint32(j) <= uint32(e))
	goto ad
ae:
	if K != 0 {
		aL = f
		aM = e
		aN = j
		aO = K
		goto aq
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+156))
	u = j - e
	k = co
	goto af
ag:
	m.StepsLeft = b - 1
	cq = Fn7539(m, e, u, k)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		O = c
		P = f
		Q = e
		R = u
		S = k
		T = 0
		goto b
	}
	v = cq
	goto ah
ai:
	m.StepsLeft = b - 1
	ct = Fn619(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cu = m.G1
	if cu == aJ {
		O = c
		P = f
		Q = v
		R = u
		S = k
		T = aJ
		goto b
	}
	L = ct
	goto aj
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	N = cw
	goto al
am:
	aK = 1
	m.StepsLeft = b - 1
	cy = Fn8618(m, N, L, aK, t)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aK {
		O = c
		P = N
		Q = v
		R = L
		S = k
		T = 2
		goto b
	}
	ai = cy
	goto an
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	cC = Fn6349(m, c, cB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ai
	cD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cD
	goto ap
ar:
	m.G0 = t + 16
	goto f
at:
	cG = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = cG
	goto au
av:
	m.StepsLeft = b - 1
	Fn3986(m, aj, 16852323, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		O = aj
		P = aP
		Q = aQ
		R = aR
		S = aS
		T = 3
		goto b
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aV = 0
	goto G
E:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cW + aT
	goto F
H:
	m.G0 = o + 16
	m.StepsLeft = b
	return aV
}
func Fn932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, d, c, q int32
	var G, W, X, aM, aN, aO, aP, aQ, aR, aS, j, aT, aU, Y, aV, f int32
	var k, aW, aX, g, aY, Z, aa, aZ, a0, a1, a2, a3, H, a4, a5, a6 int32
	var r, I, ab, a7, a8, a9, ba, bb, bc, bd, ac, be, bf, J, bg, ad int32
	var bh, bi, ae, bj, bk, bl, bm, bn, bo, bp, K, bq, br, bs, af, bt int32
	var l, bu, bv, s, bw, t, bx, ag, u, by, L, h, ah, ai, aj, ak int32
	var N, al, am, an, O, ao, ap, bz, n, aq, bA, v, o, bB, ar, bC int32
	var bD, bE, bF, bG, w, bH, bI, bJ, bK, x, P, Q, as, bL, bM, bN int32
	var bO, bP, bQ, bR, at, bS, bT, R, bU, au, bV, bW, av, bX, bY, bZ int32
	var b0, b1, b2, b3, y, b4, b5, b6, aw, ax, b7, S, b8, b9, z, ca int32
	var ay, cb, cc, az, cd, p, T, U, aA, ce, cf, cg, V, ch, ci, cj int32
	var ck, A, B, C, D, E, cl, cm, cn, co, cp, cq, i, cr, cs, ct int32
	F = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	d = l0
	c = l1
	q = l2
	G = l3
	W = F
	X = F
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	j = F
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	f = W
	k = X
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	g = G
n:
	aY = m.G1
	Z = 0
	if base.B2i32(aY == Z)|base.B2i32(j == Z) != 0 {
		goto o
	}
	l = q
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	v = d
	o = k
r:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	S = v
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	z = S
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	az = z
x:
	cd = m.G1
	if cd == 0 {
		goto d
	}
	p = az
	T = l
	U = g
	aA = o
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	V = c
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
d:
	ck = m.G1
	if ck == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aG
	c = aL
	q = aH
	G = aI
	W = aJ
	X = aK
	goto h
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = E
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = D
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	m.StepsLeft = b
	return
i:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	j = aS
	goto j
k:
	aU = m.G0
	Y = aU - 16
	m.G0 = Y
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+241)))
	f = Y
	k = base.B2i32(aV&4 == 0)
	goto l
m:
	if k != 0 {
		p = d
		T = q
		U = G
		aA = k
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+256))
	g = aX
	goto n
o:
	aa = 0
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	r = 16806667
	I = 32
	ab = aa
F:
	a7 = m.G1
	if a7 == 2 {
		goto G
	}
	ac = aa
H:
	be = m.G1
	if be == 0 {
		goto I
	}
	J = ab
J:
	bg = m.G1
	ad = 0
	if base.B2i32(bg == ad)|base.B2i32(ac == ad) != 0 {
		goto K
	}
	ae = r
L:
	bj = m.G1
	if bj == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G1
	if bt == 1 {
		A = d
		B = q
		C = g
		D = k
		E = 0
		goto a
	}
	l = af
	goto p
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	r = a4
	I = a5
	ab = a6
	goto F
N:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(K))) = r
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	af = 0
	goto e
G:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bd
	goto H
I:
	bf = *(*int32)(unsafe.Add(a, _consts[10]))
	J = bf
	goto J
K:
	m.StepsLeft = b - 1
	bh = Fn7545(m, J, r, I, 2)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto N
	}
	ae = bh
	goto L
M:
	af = ae
	goto e
q:
	if c&3 == 0 {
		h = c
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bv == 0 {
		goto O
	}
	s = c + 1
	if s&3 == 0 {
		h = s
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bw == 0 {
		n = s
		goto c
	}
	t = c + 2
	if t&3 == 0 {
		h = t
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bx == 0 {
		n = t
		goto c
	}
	ag = 3
	u = c + ag
	if u&ag == 0 {
		h = u
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if by == 0 {
		n = u
		goto c
	}
	L = c + 4
	if L&3 != 0 {
		n = L
		goto c
	}
	h = L
b:
	ah = h - 5
	ai = h - 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 4
	ak = ah + aj
	N = ai + aj
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	am = -2139062144
	if (16843008-al|al)&am == am {
		ah = ak
		ai = N
		goto P
	}
	an = ak
	O = N
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	ap = an + ao
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bz != 0 {
		an = ap
		O = O + ao
		goto Q
	}
	n = ap
c:
	aq = n - c
R:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+156))
	v = bA
	o = aq
	goto r
O:
	aq = 0
	goto R
s:
	ar = 0
	bC = m.G1
	if bC == 2 {
		goto S
	}
	x = c
	P = o
	Q = v
	as = ar
T:
	bL = m.G1
	if bL == 2 {
		goto U
	}
	at = ar
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	R = as
X:
	bU = m.G1
	au = 0
	if base.B2i32(bU == au)|base.B2i32(at == au) != 0 {
		goto Y
	}
	av = x
Z:
	bX = m.G1
	if bX == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = 1
	b7 = m.G1
	if b7 == ax {
		A = v
		B = l
		C = g
		D = o
		E = ax
		goto a
	}
	S = aw
	goto t
S:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bH
	P = bI
	Q = bJ
	as = bK
	goto T
ab:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aw = 0
	goto f
U:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	at = bR
	goto V
W:
	bT = *(*int32)(unsafe.Add(a, _consts[10]))
	R = bT
	goto X
Y:
	m.StepsLeft = b - 1
	bV = Fn7520(m, R, x, P, Q)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ab
	}
	av = bV
	goto Z
aa:
	aw = av
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	b9 = *(*int32)(unsafe.Add(a, _consts[13]))
	z = b9
	goto v
w:
	ay = 2
	m.StepsLeft = b - 1
	cb = Fn8618(m, g, z, ay, f)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		A = z
		B = l
		C = g
		D = o
		E = ay
		goto a
	}
	az = cb
	goto x
z:
	m.StepsLeft = b - 1
	cf = Fn933(m, p, c, T, U)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		A = p
		B = T
		C = U
		D = aA
		E = 3
		goto a
	}
	V = cf
	goto A
B:
	if V < 0 {
		goto d
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(p)+240)))
	cj = ci&65532 | V
	*(*uint16)(unsafe.Add(a, uint32(p)+240)) = uint16(cj)
	goto d
C:
	m.G0 = f + 16
	goto D
}
func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var o, c, j, e, E, F, p, G, l, k, q, r, H, n, f, I int32
	var s, t, J, u, v, w, K, L, x, y, a, z, A, g, B, h int32
	var i, C, D int32
	o = 0
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	j = int32(*(*int8)(unsafe.Add(b, uint32(c)+uint32(_consts[14]))))
	if o <= j {
		goto g
	}
	if base.I32_extend8_s(c) < 0 {
		goto h
	}
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if uint32((s-65)&255) < 26 {
		goto j
	}
	if 25 < uint32((s-97)&255) {
		u = 0
		goto k
	}
	t = -32
l:
	*(*int64)(unsafe.Add(b, uint32(l3))) = 4294967297
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*int32)(unsafe.Add(b, uint32(l3+8))) = t + J
	u = 1
k:
	m.StepsLeft = d
	return u
d:
	if uint32(a-33376) <= 25 {
		goto m
	}
	if uint32(a-33695) <= 23 {
		goto n
	}
	if uint32(a-33856) <= 32 {
		goto o
	}
	if uint32(a-33409) <= 25 {
		goto p
	}
	if 23 < uint32(a-33727) {
		g = a
		goto a
	}
	h = a
	i = a - 32
b:
	if a != h {
		goto q
	}
	if a == i {
		D = 0
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = i
s:
	C = 1
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = C
	*(*int32)(unsafe.Add(b, uint32(l3))) = z
	D = C
r:
	m.StepsLeft = d
	return D
e:
	a = f
	z = y
	goto d
t:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K|j<<8)+uint32(_consts[14]))))
	if L == 255 {
		goto u
	}
	x = -1
v:
	y = x
	goto e
h:
	v = -1
	if j == v {
		goto w
	}
	w = v
x:
	a = c
	z = w
	goto d
g:
	e = l1 + 1
	if l2 != e {
		goto y
	}
	G = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[15])))
	l = 0 - G
z:
	if l < 2 {
		f = c
		goto c
	}
	if uint32(l2) <= uint32(e) {
		f = c
		goto c
	}
	k = o
	q = c
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	r = l1 + k
	H = int32(*(*uint8)(unsafe.Add(b, uint32(r+1))))
	n = H | q<<8
	if l <= k+2 {
		f = n
		goto c
	}
	if uint32(r+2) < uint32(l2) {
		k = k + 1
		q = n
		goto A
	}
	f = n
c:
	if uint32(f) < 128 {
		goto i
	}
	if l2 != e {
		goto t
	}
	I = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[15])))
	y = 0 - I
	goto e
y:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E|j<<8)+uint32(_consts[14]))))
	if F == 255 {
		goto B
	}
	p = -1
C:
	l = p
	goto z
B:
	p = 2
	goto C
j:
	t = 32
	goto l
w:
	w = 1
	goto x
u:
	x = 2
	goto v
a:
	if uint32(a-33904) < 15 {
		goto f
	}
	if uint32(a-33920) <= 17 {
		goto f
	}
	h = g
	i = a
	goto b
m:
	g = a + 33
	goto a
n:
	g = a + 32
	goto a
o:
	if 33870 < uint32(a) {
		goto D
	}
	A = 48
E:
	g = A + a
	goto a
D:
	A = 49
	goto E
p:
	h = a
	i = a - 33
	goto b
f:
	if 33919 < uint32(a) {
		goto F
	}
	B = -48
G:
	h = g
	i = B + a
	goto b
F:
	B = -47
	goto G
q:
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = h
	goto s
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, af, ag, ah, ai, aj, z, ak, al, am, c, j, k, an, ao, ap int32
	var aq, ar, as, at, e, au, A, av, aw, I, J, K, B, ax, L, ay int32
	var az, p, aA, aB, aC, aD, aE, q, aF, aG, aH, aI, d, f, l, N int32
	var aJ, aK, aL, aM, aN, aO, aP, C, aQ, g, aR, aS, O, P, Q, r int32
	var s, aT, D, R, aU, S, aV, aW, aX, T, aY, U, t, u, aZ, a0 int32
	var E, a1, V, a2, a3, W, X, Y, Z, a4, a5, a6, a7, a8, a9, v int32
	var ba, bb, bc, aa, ab, bd, h, be, bf, w, bg, bh, ac, ad, bi, i int32
	var bj, bk, bl, ae, bm, bn, x, bo, bp, bq, y, br, bs, F, bt, bu int32
	var bv, n, o, bw, bx, by, bz, bA, bB, G, bC, bD, bE int32
	H = 0
	af = m.G1
	if af == 2 {
		goto h
	}
	c = l0
	j = l1
	k = l2
i:
	an = m.G1
	if an == 2 {
		goto j
	}
	e = H
k:
	au = m.G1
	if au != 0 {
		goto l
	}
	A = base.B2i32(c == 0)
m:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto n
	}
	if A != 0 {
		i = c
		goto b
	}
	if c&3 != 0 {
		i = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&2048 != 0 {
		i = c
		goto b
	}
	J = base.B2i32(I&16415 != 16389)
o:
	if J != 0 {
		goto p
	}
	K = 1
q:
	B = 0
	ax = m.G1
	if base.B2i32(ax == B)|base.B2i32(e == B) != 0 {
		goto r
	}
	L = B
s:
	if L != 0 {
		goto t
	}
u:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	h = c
w:
	be = m.G1
	if be == 0 {
		goto x
	}
	i = h
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	ae = i
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	x = ae
D:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	y = x
c:
	br = m.G1
	if br == 0 {
		goto H
	}
	F = y
I:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	m.StepsLeft = b
	return
h:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	al = *(*int32)(unsafe.Add(a, uint32(z)+4))
	am = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = ak
	j = al
	k = am
	goto i
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = o
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	m.StepsLeft = b
	return
j:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	e = at
	goto k
l:
	A = H
	goto m
n:
	J = A
	goto o
p:
	K = av
	goto q
r:
	L = K
	goto s
t:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		n = c
		o = 0
		goto a
	}
	goto u
v:
	p = 0
	aA = m.G1
	if aA == 2 {
		goto M
	}
	d = c
	f = 17315980
	l = p
	N = p
N:
	aJ = m.G1
	if aJ == 2 {
		goto O
	}
	C = p
P:
	aQ = m.G1
	if aQ != 0 {
		goto Q
	}
	g = base.B2i32(d == 0)
R:
	aR = m.G1
	if aR == 0 {
		goto S
	}
	Q = p
	r = l
	s = g
T:
	aT = m.G1
	if aT == 0 {
		goto U
	}
V:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(C == S) != 0 {
		goto W
	}
X:
	aW = m.G1
	if aW == 0 {
		goto Y
	}
Z:
	aX = m.G1
	if aX == 0 {
		goto aa
	}
	t = r
	u = s
d:
	aZ = m.G1
	if aZ == 0 {
		goto ab
	}
	E = f
ac:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(C == 1) != 0 {
		goto ad
	}
ae:
	a3 = m.G1
	if a3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = 1
	bd = m.G1
	if bd == ab {
		n = c
		o = ab
		goto a
	}
	h = aa
	goto w
M:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = aF
	f = aG
	l = aI
	N = aH
	goto N
f:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = X
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	aa = 0
	goto e
O:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	C = aP
	goto P
Q:
	g = N
	goto R
S:
	if g != 0 {
		t = l
		u = g
		goto d
	}
	if d&3 != 0 {
		t = l
		u = g
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		t = l
		u = g
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+16)))
	P = O & -2
	Q = P
	r = O
	s = P
	goto T
U:
	D = Q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == D {
		goto Z
	}
	R = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if R != 0 {
		D = R
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4012(m, s, f)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		W = f
		X = r
		Y = s
		Z = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	T = d + 20
	if r&1 != 0 {
		goto ah
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aY
ai:
	aa = U
	goto e
ah:
	U = T
	goto ai
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	E = a0
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4013(m, d, E)
	a = m.M
	b = m.StepsLeft
	V = 1
	a2 = m.G1
	if a2 == V {
		W = E
		X = t
		Y = u
		Z = V
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if h == 0 {
		ae = h
		goto B
	}
	bf = base.B2i32(h != j)
	if h != j {
		y = bf
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w == 2 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg != w {
		y = w
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bh != 1 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = base.B2i32(ac != ad)
	if ac != ad {
		y = bi
		goto c
	}
g:
	m.StepsLeft = b
	return
y:
	m.StepsLeft = b - 1
	Fn4096(m, i)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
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
	bn = *(*int32)(unsafe.Add(a, _consts[16]))
	x = bn
	goto D
E:
	m.StepsLeft = b - 1
	Fn3986(m, x, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = x
		o = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bs = *(*int32)(unsafe.Add(a, _consts[16]))
	F = bs
	goto I
J:
	m.StepsLeft = b - 1
	Fn3986(m, F, 16901411, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		n = F
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var o, c, j, e, E, F, p, G, l, k, q, r, H, n, f, I int32
	var s, t, J, u, v, w, K, L, x, y, a, z, A, g, B, h int32
	var i, C, D int32
	o = 0
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	j = int32(*(*int8)(unsafe.Add(b, uint32(c)+uint32(_consts[17]))))
	if o <= j {
		goto g
	}
	if base.I32_extend8_s(c) < 0 {
		goto h
	}
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if uint32((s-65)&255) < 26 {
		goto j
	}
	if 25 < uint32((s-97)&255) {
		u = 0
		goto k
	}
	t = -32
l:
	*(*int64)(unsafe.Add(b, uint32(l3))) = 4294967297
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*int32)(unsafe.Add(b, uint32(l3+8))) = t + J
	u = 1
k:
	m.StepsLeft = d
	return u
d:
	if uint32(a-33376) <= 25 {
		goto m
	}
	if uint32(a-33695) <= 23 {
		goto n
	}
	if uint32(a-33856) <= 32 {
		goto o
	}
	if uint32(a-33409) <= 25 {
		goto p
	}
	if 23 < uint32(a-33727) {
		g = a
		goto a
	}
	h = a
	i = a - 32
b:
	if a != h {
		goto q
	}
	if a == i {
		D = 0
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = i
s:
	C = 1
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = C
	*(*int32)(unsafe.Add(b, uint32(l3))) = z
	D = C
r:
	m.StepsLeft = d
	return D
e:
	a = f
	z = y
	goto d
t:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K|j<<8)+uint32(_consts[17]))))
	if L == 255 {
		goto u
	}
	x = -1
v:
	y = x
	goto e
h:
	v = -1
	if j == v {
		goto w
	}
	w = v
x:
	a = c
	z = w
	goto d
g:
	e = l1 + 1
	if l2 != e {
		goto y
	}
	G = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[18])))
	l = 0 - G
z:
	if l < 2 {
		f = c
		goto c
	}
	if uint32(l2) <= uint32(e) {
		f = c
		goto c
	}
	k = o
	q = c
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	r = l1 + k
	H = int32(*(*uint8)(unsafe.Add(b, uint32(r+1))))
	n = H | q<<8
	if l <= k+2 {
		f = n
		goto c
	}
	if uint32(r+2) < uint32(l2) {
		k = k + 1
		q = n
		goto A
	}
	f = n
c:
	if uint32(f) < 128 {
		goto i
	}
	if l2 != e {
		goto t
	}
	I = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[18])))
	y = 0 - I
	goto e
y:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E|j<<8)+uint32(_consts[17]))))
	if F == 255 {
		goto B
	}
	p = -1
C:
	l = p
	goto z
B:
	p = 2
	goto C
j:
	t = 32
	goto l
w:
	w = 1
	goto x
u:
	x = 2
	goto v
a:
	if uint32(a-33904) < 15 {
		goto f
	}
	if uint32(a-33920) <= 17 {
		goto f
	}
	h = g
	i = a
	goto b
m:
	g = a + 33
	goto a
n:
	g = a + 32
	goto a
o:
	if 33870 < uint32(a) {
		goto D
	}
	A = 48
E:
	g = A + a
	goto a
D:
	A = 49
	goto E
p:
	h = a
	i = a - 33
	goto b
f:
	if 33919 < uint32(a) {
		goto F
	}
	B = -48
G:
	h = g
	i = B + a
	goto b
F:
	B = -47
	goto G
q:
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = h
	goto s
}
func Fn1472(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ak, al, am, an, ao, p, ap, aq, ar, as, c, f, g, P, at int32
	var au, av, aw, ax, ay, az, h, aA, e, aB, aC, Q, R, i, B, d int32
	var aD, q, C, D, aE, S, aF, aG, T, aH, aI, U, E, F, V, r int32
	var j, W, X, aJ, Y, aK, aL, aM, aN, aO, G, aP, aQ, aR, s, H int32
	var Z, aS, aT, aU, aV, aW, aX, aY, I, aZ, a0, t, a1, aa, a2, a3 int32
	var u, a4, a5, J, a6, a7, ab, a8, a9, ac, ad, ae, ba, bb, bc, bd int32
	var be, bf, K, bg, bh, bi, af, ag, bj, L, bk, N, bl, k, l, n int32
	var bm, bn, bo, ah, ai, aj, bp, bq, O, br, bs, bt, v, w, x, y int32
	var z, bu, bv, bw, bx, by, bz, A, bA, bB, bC int32
	_ = a7
	o = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	f = o
	g = o
	P = o
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	h = o
h:
	aA = m.G1
	if aA != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	i = f
	B = g
	d = e
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	D = B
n:
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(h == S) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	T = D
r:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto s
	}
	U = c + 20
	if i&1 == 0 {
		goto t
	}
	F = U
u:
	V = *(*int32)(unsafe.Add(a, uint32(F)+88))
	r = V
	j = F
	W = V & -3
v:
	if W != 0 {
		goto w
	}
	X = 1
x:
	if X != 0 {
		goto y
	}
	N = r
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	k = N
	l = j
	n = d
b:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	ah = k
	ai = l
	aj = n
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	O = c
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	bt = m.G1
	if bt == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = ap
	f = as
	g = aq
	P = ar
	goto f
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = z
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = w
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	m.StepsLeft = b
	return 0
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	h = az
	goto h
i:
	e = P
	goto j
k:
	if e != 0 {
		k = f
		l = g
		n = e
		goto b
	}
	if c&3 != 0 {
		k = f
		l = g
		n = e
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		k = f
		l = g
		n = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	i = Q
	B = R
	d = R
	goto l
m:
	q = B
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17923556 {
		T = q
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if C != 0 {
		q = C
		goto K
	}
	D = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn4012(m, d, 17923556)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		v = c
		w = i
		x = D
		y = d
		z = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = i
	j = T
	W = d
	goto v
t:
	E = *(*int32)(unsafe.Add(a, uint32(U)))
	if E == 0 {
		ah = i
		ai = E
		aj = d
		goto E
	}
	F = E
	goto u
w:
	X = aH
	goto x
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	L = r
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
O:
	N = L
	goto z
L:
	Y = 0
	aK = m.G1
	if aK == 2 {
		goto P
	}
	s = j
	H = c
	Z = Y
Q:
	aS = m.G1
	if aS == 2 {
		goto R
	}
	I = Y
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
	t = Z
U:
	a1 = m.G1
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(I == aa) != 0 {
		goto V
	}
	u = s
W:
	a4 = m.G1
	if a4 == 0 {
		goto X
	}
	J = t
Y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(I == 1) != 0 {
		goto Z
	}
aa:
	a9 = m.G1
	if a9 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bj = m.G1
	if bj == ag {
		v = c
		w = r
		x = j
		y = d
		z = ag
		goto a
	}
	L = af
	goto M
P:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	s = aP
	H = aR
	Z = aQ
	goto Q
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ae
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	af = 0
	goto c
R:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	I = aY
	goto S
T:
	a0 = *(*int32)(unsafe.Add(a, _consts[19]))
	t = a0
	goto U
V:
	m.StepsLeft = b - 1
	a2 = Fn4463(m, t, s, 17923428)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ac = s
		ad = t
		ae = 0
		goto d
	}
	u = a2
	goto W
X:
	a5 = *(*int32)(unsafe.Add(a, _consts[20]))
	J = a5
	goto Y
Z:
	m.StepsLeft = b - 1
	a7 = Fn8493(m, u, J, H)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a8 = m.G1
	if a8 == ab {
		ac = u
		ad = J
		ae = ab
		goto d
	}
	goto aa
ab:
	af = u
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = L
	goto O
A:
	m.StepsLeft = b
	return N
B:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16828654)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		v = c
		w = k
		x = l
		y = n
		z = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	O = bq
	goto G
H:
	m.StepsLeft = b - 1
	Fn3986(m, O, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		v = O
		w = ah
		x = ai
		y = aj
		z = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1490(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, T, U, V, W, X, p, Y, Z, aa, ab, c, G, e, f, ac int32
	var ad, ae, af, ag, ah, ai, g, aj, d, ak, al, H, I, h, A, i int32
	var am, q, B, C, an, J, ao, ap, K, aq, L, D, E, N, r, j int32
	var s, ar, as, t, at, au, O, av, P, aw, k, l, n, ax, ay, az int32
	var Q, R, S, aA, aB, F, aC, aD, aE, u, v, w, x, y, aF, aG int32
	var aH, aI, aJ, aK, z, aL, aM, aN int32
	_ = au
	o = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	c = l0
	G = o
	e = o
	f = o
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	g = o
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	h = d
	A = e
	i = f
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	C = A
l:
	an = m.G1
	J = 0
	if base.B2i32(an == J)|base.B2i32(g == J) != 0 {
		goto m
	}
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	K = C
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	r = h
	j = K
	s = i
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
	t = r
t:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	P = t
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	k = P
	l = j
	n = s
b:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	Q = k
	R = l
	S = n
B:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	F = c
D:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = Y
	G = Z
	e = aa
	f = ab
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = y
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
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
	g = ai
	goto f
g:
	d = G
	goto h
i:
	if d != 0 {
		k = d
		l = e
		n = f
		goto b
	}
	if c&3 != 0 {
		k = d
		l = e
		n = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&31 != 12 {
		k = d
		l = e
		n = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	h = I
	A = I
	i = H
	goto j
k:
	q = A
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17923556 {
		K = q
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if B != 0 {
		q = B
		goto H
	}
	C = B
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17923556)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		u = c
		v = h
		w = C
		x = i
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if i&1 == 0 {
		goto I
	}
	E = L
J:
	N = *(*int32)(unsafe.Add(a, uint32(E)+52))
	r = base.B2i32(N == 2)
	j = E
	s = N
	goto r
I:
	D = *(*int32)(unsafe.Add(a, uint32(L)))
	if D == 0 {
		Q = h
		R = D
		S = i
		goto B
	}
	E = D
	goto J
s:
	if r != 0 {
		P = r
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+60))
	t = as
	goto t
u:
	m.StepsLeft = b - 1
	au = Fn1420(m, j, s, t)
	a = m.M
	b = m.StepsLeft
	O = 1
	av = m.G1
	if av == O {
		u = c
		v = t
		w = j
		x = s
		y = O
		goto a
	}
	goto v
x:
	m.StepsLeft = b
	return c
y:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16828654)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		u = c
		v = k
		w = l
		x = n
		y = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	F = aB
	goto D
E:
	m.StepsLeft = b - 1
	Fn3986(m, F, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		u = F
		v = Q
		w = R
		x = S
		y = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1514(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, W, X, Y, Z, aa, g, ab, ac, ad, ae, af, c, A, B, C int32
	var D, ag, ah, ai, aj, ak, al, am, t, an, n, o, d, u, E, ao int32
	var F, v, ap, h, p, i, e, aq, w, x, j, ar, G, as, at, au int32
	var av, aw, H, ax, ay, q, r, az, aA, aB, aC, aD, aE, aF, aG, I int32
	var aH, aI, J, aJ, aK, aL, aM, aN, aO, aP, K, aQ, aR, aS, L, aT int32
	var k, aU, N, O, P, s, aV, Q, y, aW, aX, R, aY, z, aZ, S int32
	var T, U, V, a0, a1, a2, a3, a4, a5, l, a6, a7, a8 int32
	var a9, ba, bb int64
	f = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	c = l0
	A = f
	B = f
	C = f
	D = f
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	t = f
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	h = A
	p = B
	i = C
	e = D
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	x = h
	j = p
j:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(t == G) != 0 {
		goto k
	}
	k = x
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	N = i
n:
	O = k
	P = j
	s = N
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	y = O
q:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	z = y
s:
	aZ = m.G1
	if aZ == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ab
	A = af
	B = ac
	C = ad
	D = ae
	goto d
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = V
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	m.StepsLeft = b
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	t = am
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != o {
		goto u
	}
	v = n
v:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = v
	p = base.B2i32(ap != v)
	i = o
	e = n
	goto h
u:
	d = n
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u != 0 {
		goto x
	}
	F = d + 8
	if o != F {
		d = F
		goto w
	}
	v = o
	goto v
x:
	E = base.I32_ctz(u)
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotl(int32(-2), E) & u
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	*(*int64)(unsafe.Add(a, uint32(d))) = a9
	m.StepsLeft = b
	return ao + E<<12
i:
	if p != 0 {
		O = h
		P = p
		s = i
		goto o
	}
	if h == e {
		goto y
	}
	w = int32(uint32(h-e) >> 2)
z:
	x = w
	j = w << 3
	goto j
y:
	w = 8
	goto z
k:
	as = m.G1
	if as == 2 {
		goto A
	}
	q = e
	r = j
B:
	az = m.G1
	aA = m.G1
	if aA == 2 {
		goto C
	}
	I = 0
D:
	if base.B2i32(az == 0)|base.B2i32(I == 0) != 0 {
		goto E
	}
	J = q
F:
	aJ = m.G1
	if aJ == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		S = x
		T = j
		U = i
		V = 0
		goto a
	}
	k = L
	goto l
A:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)+4))
	q = ax
	r = ay
	goto B
H:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = r
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	L = 0
	goto b
C:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	I = aG
	goto D
E:
	m.StepsLeft = b - 1
	aH = Fn4603(m, q, r, r)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto H
	}
	J = aH
	goto F
G:
	L = J
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k + j
	N = i - e + k
	goto n
p:
	Q = s + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	bb = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bb
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967294
	y = Q
	goto q
r:
	m.StepsLeft = b - 1
	aX = Fn4585(m, 131072)
	a = m.M
	b = m.StepsLeft
	R = 1
	aY = m.G1
	if aY == R {
		S = y
		T = P
		U = s
		V = R
		goto a
	}
	z = aX
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	m.StepsLeft = b
	return z
}
func Fn1531(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ak, al, am, an, ao, p, ap, aq, ar, as, c, f, g, P, at int32
	var au, av, aw, ax, ay, az, h, aA, e, aB, aC, Q, R, i, B, d int32
	var aD, q, C, D, aE, S, aF, aG, T, aH, aI, U, E, F, V, r int32
	var j, W, X, aJ, Y, aK, aL, aM, aN, aO, G, aP, aQ, aR, s, H int32
	var Z, aS, aT, aU, aV, aW, aX, aY, I, aZ, a0, t, a1, aa, a2, a3 int32
	var u, a4, a5, J, a6, a7, ab, a8, a9, ac, ad, ae, ba, bb, bc, bd int32
	var be, bf, K, bg, bh, bi, af, ag, bj, L, bk, N, bl, k, l, n int32
	var bm, bn, bo, ah, ai, aj, bp, bq, O, br, bs, bt, v, w, x, y int32
	var z, bu, bv, bw, bx, by, bz, A, bA, bB, bC int32
	_ = a7
	o = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	f = o
	g = o
	P = o
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	h = o
h:
	aA = m.G1
	if aA != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	i = f
	B = g
	d = e
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	D = B
n:
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(h == S) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	T = D
r:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto s
	}
	U = c + 20
	if i&1 == 0 {
		goto t
	}
	F = U
u:
	V = *(*int32)(unsafe.Add(a, uint32(F)+368))
	r = V
	j = F
	W = V & -3
v:
	if W != 0 {
		goto w
	}
	X = 1
x:
	if X != 0 {
		goto y
	}
	N = r
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	k = N
	l = j
	n = d
b:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	ah = k
	ai = l
	aj = n
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	O = c
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	bt = m.G1
	if bt == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = ap
	f = as
	g = aq
	P = ar
	goto f
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = z
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = w
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	m.StepsLeft = b
	return 0
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	h = az
	goto h
i:
	e = P
	goto j
k:
	if e != 0 {
		k = f
		l = g
		n = e
		goto b
	}
	if c&3 != 0 {
		k = f
		l = g
		n = e
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		k = f
		l = g
		n = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	i = Q
	B = R
	d = R
	goto l
m:
	q = B
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17923684 {
		T = q
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if C != 0 {
		q = C
		goto K
	}
	D = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn4012(m, d, 17923684)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		v = c
		w = i
		x = D
		y = d
		z = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = i
	j = T
	W = d
	goto v
t:
	E = *(*int32)(unsafe.Add(a, uint32(U)))
	if E == 0 {
		ah = i
		ai = E
		aj = d
		goto E
	}
	F = E
	goto u
w:
	X = aH
	goto x
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	L = r
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
O:
	N = L
	goto z
L:
	Y = 0
	aK = m.G1
	if aK == 2 {
		goto P
	}
	s = j
	H = c
	Z = Y
Q:
	aS = m.G1
	if aS == 2 {
		goto R
	}
	I = Y
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
	t = Z
U:
	a1 = m.G1
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(I == aa) != 0 {
		goto V
	}
	u = s
W:
	a4 = m.G1
	if a4 == 0 {
		goto X
	}
	J = t
Y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(I == 1) != 0 {
		goto Z
	}
aa:
	a9 = m.G1
	if a9 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bj = m.G1
	if bj == ag {
		v = c
		w = r
		x = j
		y = d
		z = ag
		goto a
	}
	L = af
	goto M
P:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	s = aP
	H = aR
	Z = aQ
	goto Q
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ae
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	af = 0
	goto c
R:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	I = aY
	goto S
T:
	a0 = *(*int32)(unsafe.Add(a, _consts[19]))
	t = a0
	goto U
V:
	m.StepsLeft = b - 1
	a2 = Fn4463(m, t, s, 17923428)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ac = s
		ad = t
		ae = 0
		goto d
	}
	u = a2
	goto W
X:
	a5 = *(*int32)(unsafe.Add(a, _consts[20]))
	J = a5
	goto Y
Z:
	m.StepsLeft = b - 1
	a7 = Fn8493(m, u, J, H)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a8 = m.G1
	if a8 == ab {
		ac = u
		ad = J
		ae = ab
		goto d
	}
	goto aa
ab:
	af = u
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(j)+368)) = L
	goto O
A:
	m.StepsLeft = b
	return N
B:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16828595)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		v = c
		w = k
		x = l
		y = n
		z = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	O = bq
	goto G
H:
	m.StepsLeft = b - 1
	Fn3986(m, O, 16797801, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		v = O
		w = ah
		x = ai
		y = aj
		z = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1566(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, y, au, av, aw, c, j, P, ax, ay, az int32
	var aA, aB, aC, aD, e, aE, f, aF, aG, Q, R, S, g, h, aH, z int32
	var T, aI, U, aJ, aK, aL, V, aM, W, A, B, X, t, aN, C, aO int32
	var aP, aQ, aR, aS, D, aT, aU, aV, k, Y, Z, aW, aX, aY, aZ, a0 int32
	var a1, a2, aa, a3, ab, a4, u, v, a5, ac, E, a6, a7, d, a8, F int32
	var ad, a9, ae, af, ba, bb, bc, bd, be, bf, G, bg, bh, bi, ag, ah int32
	var bj, H, bk, i, l, n, bl, bm, bn, I, J, K, bo, bp, bq, br int32
	var bs, bt, bu, bv, w, bw, bx, by, bz, bA, bB, bC, L, bD, ai, bE int32
	var bF, x, bG, bH, aj, bI, ak, bJ, al, am, bK, bL, bM, bN, bO, an int32
	var bP, bQ, bR, bS, bT, ao, bU, N, bV, bW, bX, o, p, q, r, bY int32
	var bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	j = s
	P = s
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	e = s
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	S = s
	g = j
	h = f
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
o:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto p
	}
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	t = c
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	H = t
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	i = H
	l = g
	n = h
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	I = i
	J = l
	K = n
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	N = I
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = au
	j = aw
	P = av
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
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
	e = aD
	goto i
j:
	f = P
	goto k
l:
	if f != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		i = c
		l = j
		n = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	S = R
	g = Q
	h = R
	goto m
n:
	z = S
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17923812 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if T != 0 {
		z = T
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17923812)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = c
		p = g
		q = h
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = c + 20
	if g&1 != 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aM
J:
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	if A == 0 {
		I = A
		J = g
		K = h
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if 0 <= B+1073741824 {
		goto K
	}
	t = B
	goto u
I:
	W = V
	goto J
K:
	X = 1
	m.StepsLeft = b
	return B<<(uint(X)%32) | X
v:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto L
	}
	k = t
	Y = C
	Z = C
M:
	aW = m.G1
	if aW == 2 {
		goto N
	}
	aa = C
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	u = Y
	v = Z
Q:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(aa == ac) != 0 {
		goto R
	}
	d = u
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bj = m.G1
	if bj == ah {
		o = t
		p = g
		q = h
		r = ah
		goto a
	}
	H = ag
	goto w
L:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	k = aT
	Y = aU
	Z = aV
	goto M
U:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = v
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	ag = 0
	goto c
N:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto O
P:
	ab = k >> 31
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	u = a4
	v = ab ^ k - ab
	goto Q
R:
	E = 1
	m.StepsLeft = b - 1
	a6 = Fn3245(m, u, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == E {
		goto U
	}
	d = a6
	goto S
T:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = v
	ae = F
	af = 1
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if k < 0 {
		goto X
	}
Y:
	ag = d
	goto c
V:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = v
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Y
x:
	m.StepsLeft = b
	return H
y:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16832657)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = l
		q = n
		r = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bp = m.G1
	if bp == 2 {
		goto Z
	}
	w = 16839077
aa:
	bw = m.G1
	if bw == 2 {
		goto ab
	}
	L = 0
ac:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(L == ai) != 0 {
		goto ad
	}
	x = w
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
	ak = x
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		o = I
		p = J
		q = K
		r = 3
		goto a
	}
	N = ao
	goto D
Z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	w = bv
	goto aa
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + an
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + an
	ao = 0
	goto d
ab:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	L = bC
	goto ac
ad:
	m.StepsLeft = b - 1
	bE = Fn7540(m, w)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		al = w
		am = 0
		goto e
	}
	x = bE
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn8428(m, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bI = m.G1
	if bI == aj {
		al = x
		am = aj
		goto e
	}
	ak = bH
	goto ag
ah:
	ao = ak
	goto d
E:
	m.StepsLeft = b - 1
	Fn3986(m, N, 16832630, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = N
		p = J
		q = K
		r = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, y, au, av, aw, c, j, P, ax, ay, az int32
	var aA, aB, aC, aD, e, aE, f, aF, aG, Q, R, S, g, h, aH, z int32
	var T, aI, U, aJ, aK, aL, V, aM, W, A, B, X, t, aN, C, aO int32
	var aP, aQ, aR, aS, D, aT, aU, aV, k, Y, Z, aW, aX, aY, aZ, a0 int32
	var a1, a2, aa, a3, ab, a4, u, v, a5, ac, E, a6, a7, d, a8, F int32
	var ad, a9, ae, af, ba, bb, bc, bd, be, bf, G, bg, bh, bi, ag, ah int32
	var bj, H, bk, i, l, n, bl, bm, bn, I, J, K, bo, bp, bq, br int32
	var bs, bt, bu, bv, w, bw, bx, by, bz, bA, bB, bC, L, bD, ai, bE int32
	var bF, x, bG, bH, aj, bI, ak, bJ, al, am, bK, bL, bM, bN, bO, an int32
	var bP, bQ, bR, bS, bT, ao, bU, N, bV, bW, bX, o, p, q, r, bY int32
	var bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	j = s
	P = s
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	e = s
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	S = s
	g = j
	h = f
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
o:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto p
	}
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	t = c
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	H = t
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	i = H
	l = g
	n = h
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	I = i
	J = l
	K = n
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	N = I
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = au
	j = aw
	P = av
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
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
	e = aD
	goto i
j:
	f = P
	goto k
l:
	if f != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		i = c
		l = j
		n = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	S = R
	g = Q
	h = R
	goto m
n:
	z = S
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17923812 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if T != 0 {
		z = T
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17923812)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = c
		p = g
		q = h
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = c + 20
	if g&1 != 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aM
J:
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	if A == 0 {
		I = A
		J = g
		K = h
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if 0 <= B+1073741824 {
		goto K
	}
	t = B
	goto u
I:
	W = V
	goto J
K:
	X = 1
	m.StepsLeft = b
	return B<<(uint(X)%32) | X
v:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto L
	}
	k = t
	Y = C
	Z = C
M:
	aW = m.G1
	if aW == 2 {
		goto N
	}
	aa = C
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	u = Y
	v = Z
Q:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(aa == ac) != 0 {
		goto R
	}
	d = u
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bj = m.G1
	if bj == ah {
		o = t
		p = g
		q = h
		r = ah
		goto a
	}
	H = ag
	goto w
L:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	k = aT
	Y = aU
	Z = aV
	goto M
U:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = v
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	ag = 0
	goto c
N:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto O
P:
	ab = k >> 31
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	u = a4
	v = ab ^ k - ab
	goto Q
R:
	E = 1
	m.StepsLeft = b - 1
	a6 = Fn3245(m, u, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == E {
		goto U
	}
	d = a6
	goto S
T:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = v
	ae = F
	af = 1
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if k < 0 {
		goto X
	}
Y:
	ag = d
	goto c
V:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = v
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Y
x:
	m.StepsLeft = b
	return H
y:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16832657)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = l
		q = n
		r = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bp = m.G1
	if bp == 2 {
		goto Z
	}
	w = 16839077
aa:
	bw = m.G1
	if bw == 2 {
		goto ab
	}
	L = 0
ac:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(L == ai) != 0 {
		goto ad
	}
	x = w
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
	ak = x
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		o = I
		p = J
		q = K
		r = 3
		goto a
	}
	N = ao
	goto D
Z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	w = bv
	goto aa
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + an
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + an
	ao = 0
	goto d
ab:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	L = bC
	goto ac
ad:
	m.StepsLeft = b - 1
	bE = Fn7540(m, w)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		al = w
		am = 0
		goto e
	}
	x = bE
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn8428(m, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bI = m.G1
	if bI == aj {
		al = x
		am = aj
		goto e
	}
	ak = bH
	goto ag
ah:
	ao = ak
	goto d
E:
	m.StepsLeft = b - 1
	Fn3986(m, N, 16832630, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = N
		p = J
		q = K
		r = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, y, au, av, aw, c, j, P, ax, ay, az int32
	var aA, aB, aC, aD, e, aE, f, aF, aG, Q, R, S, g, h, aH, z int32
	var T, aI, U, aJ, aK, aL, V, aM, W, A, B, X, t, aN, C, aO int32
	var aP, aQ, aR, aS, D, aT, aU, aV, k, Y, Z, aW, aX, aY, aZ, a0 int32
	var a1, a2, aa, a3, ab, a4, u, v, a5, ac, E, a6, a7, d, a8, F int32
	var ad, a9, ae, af, ba, bb, bc, bd, be, bf, G, bg, bh, bi, ag, ah int32
	var bj, H, bk, i, l, n, bl, bm, bn, I, J, K, bo, bp, bq, br int32
	var bs, bt, bu, bv, w, bw, bx, by, bz, bA, bB, bC, L, bD, ai, bE int32
	var bF, x, bG, bH, aj, bI, ak, bJ, al, am, bK, bL, bM, bN, bO, an int32
	var bP, bQ, bR, bS, bT, ao, bU, N, bV, bW, bX, o, p, q, r, bY int32
	var bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	j = s
	P = s
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	e = s
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	S = s
	g = j
	h = f
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
o:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto p
	}
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	t = c
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	H = t
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	i = H
	l = g
	n = h
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	I = i
	J = l
	K = n
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	N = I
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = au
	j = aw
	P = av
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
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
	e = aD
	goto i
j:
	f = P
	goto k
l:
	if f != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		i = c
		l = j
		n = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	S = R
	g = Q
	h = R
	goto m
n:
	z = S
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17923876 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if T != 0 {
		z = T
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17923876)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = c
		p = g
		q = h
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = c + 20
	if g&1 != 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aM
J:
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	if A == 0 {
		I = A
		J = g
		K = h
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+112))
	if 0 <= B+1073741824 {
		goto K
	}
	t = B
	goto u
I:
	W = V
	goto J
K:
	X = 1
	m.StepsLeft = b
	return B<<(uint(X)%32) | X
v:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto L
	}
	k = t
	Y = C
	Z = C
M:
	aW = m.G1
	if aW == 2 {
		goto N
	}
	aa = C
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	u = Y
	v = Z
Q:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(aa == ac) != 0 {
		goto R
	}
	d = u
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bj = m.G1
	if bj == ah {
		o = t
		p = g
		q = h
		r = ah
		goto a
	}
	H = ag
	goto w
L:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	k = aT
	Y = aU
	Z = aV
	goto M
U:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = v
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	ag = 0
	goto c
N:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto O
P:
	ab = k >> 31
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	u = a4
	v = ab ^ k - ab
	goto Q
R:
	E = 1
	m.StepsLeft = b - 1
	a6 = Fn3245(m, u, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == E {
		goto U
	}
	d = a6
	goto S
T:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = v
	ae = F
	af = 1
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if k < 0 {
		goto X
	}
Y:
	ag = d
	goto c
V:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = v
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Y
x:
	m.StepsLeft = b
	return H
y:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16873549)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = l
		q = n
		r = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bp = m.G1
	if bp == 2 {
		goto Z
	}
	w = 16839077
aa:
	bw = m.G1
	if bw == 2 {
		goto ab
	}
	L = 0
ac:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(L == ai) != 0 {
		goto ad
	}
	x = w
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
	ak = x
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		o = I
		p = J
		q = K
		r = 3
		goto a
	}
	N = ao
	goto D
Z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	w = bv
	goto aa
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + an
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + an
	ao = 0
	goto d
ab:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	L = bC
	goto ac
ad:
	m.StepsLeft = b - 1
	bE = Fn7540(m, w)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		al = w
		am = 0
		goto e
	}
	x = bE
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn8428(m, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bI = m.G1
	if bI == aj {
		al = x
		am = aj
		goto e
	}
	ak = bH
	goto ag
ah:
	ao = ak
	goto d
E:
	m.StepsLeft = b - 1
	Fn3986(m, N, 16873437, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = N
		p = J
		q = K
		r = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1592(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, y, au, av, aw, c, j, P, ax, ay, az int32
	var aA, aB, aC, aD, e, aE, f, aF, aG, Q, R, S, g, h, aH, z int32
	var T, aI, U, aJ, aK, aL, V, aM, W, A, B, X, t, aN, C, aO int32
	var aP, aQ, aR, aS, D, aT, aU, aV, k, Y, Z, aW, aX, aY, aZ, a0 int32
	var a1, a2, aa, a3, ab, a4, u, v, a5, ac, E, a6, a7, d, a8, F int32
	var ad, a9, ae, af, ba, bb, bc, bd, be, bf, G, bg, bh, bi, ag, ah int32
	var bj, H, bk, i, l, n, bl, bm, bn, I, J, K, bo, bp, bq, br int32
	var bs, bt, bu, bv, w, bw, bx, by, bz, bA, bB, bC, L, bD, ai, bE int32
	var bF, x, bG, bH, aj, bI, ak, bJ, al, am, bK, bL, bM, bN, bO, an int32
	var bP, bQ, bR, bS, bT, ao, bU, N, bV, bW, bX, o, p, q, r, bY int32
	var bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	j = s
	P = s
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	e = s
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	S = s
	g = j
	h = f
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
o:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto p
	}
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	t = c
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	H = t
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	i = H
	l = g
	n = h
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	I = i
	J = l
	K = n
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	N = I
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = au
	j = aw
	P = av
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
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
	e = aD
	goto i
j:
	f = P
	goto k
l:
	if f != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		i = c
		l = j
		n = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	S = R
	g = Q
	h = R
	goto m
n:
	z = S
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17923876 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if T != 0 {
		z = T
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17923876)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = c
		p = g
		q = h
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = c + 20
	if g&1 != 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aM
J:
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	if A == 0 {
		I = A
		J = g
		K = h
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if 0 <= B+1073741824 {
		goto K
	}
	t = B
	goto u
I:
	W = V
	goto J
K:
	X = 1
	m.StepsLeft = b
	return B<<(uint(X)%32) | X
v:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto L
	}
	k = t
	Y = C
	Z = C
M:
	aW = m.G1
	if aW == 2 {
		goto N
	}
	aa = C
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	u = Y
	v = Z
Q:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(aa == ac) != 0 {
		goto R
	}
	d = u
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bj = m.G1
	if bj == ah {
		o = t
		p = g
		q = h
		r = ah
		goto a
	}
	H = ag
	goto w
L:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	k = aT
	Y = aU
	Z = aV
	goto M
U:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = v
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	ag = 0
	goto c
N:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto O
P:
	ab = k >> 31
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	u = a4
	v = ab ^ k - ab
	goto Q
R:
	E = 1
	m.StepsLeft = b - 1
	a6 = Fn3245(m, u, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == E {
		goto U
	}
	d = a6
	goto S
T:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = v
	ae = F
	af = 1
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if k < 0 {
		goto X
	}
Y:
	ag = d
	goto c
V:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = v
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Y
x:
	m.StepsLeft = b
	return H
y:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16873549)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = l
		q = n
		r = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bp = m.G1
	if bp == 2 {
		goto Z
	}
	w = 16839077
aa:
	bw = m.G1
	if bw == 2 {
		goto ab
	}
	L = 0
ac:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(L == ai) != 0 {
		goto ad
	}
	x = w
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
	ak = x
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		o = I
		p = J
		q = K
		r = 3
		goto a
	}
	N = ao
	goto D
Z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	w = bv
	goto aa
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + an
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + an
	ao = 0
	goto d
ab:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	L = bC
	goto ac
ad:
	m.StepsLeft = b - 1
	bE = Fn7540(m, w)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		al = w
		am = 0
		goto e
	}
	x = bE
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn8428(m, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bI = m.G1
	if bI == aj {
		al = x
		am = aj
		goto e
	}
	ak = bH
	goto ag
ah:
	ao = ak
	goto d
E:
	m.StepsLeft = b - 1
	Fn3986(m, N, 16873437, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = N
		p = J
		q = K
		r = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1626(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, Z, aa, ab, ac, ad, s, ae, af, ag, ah, c, g, K, h, ai int32
	var aj, ak, al, am, an, ao, d, ap, e, aq, ar, L, N, B, f, t int32
	var as, u, C, D, at, O, au, av, P, aw, Q, ax, v, E, w, x int32
	var ay, az, R, aA, aB, i, j, k, aC, aD, aE, F, G, H, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, y, aN, aO, aP, aQ, aR, aS, aT, I, aU int32
	var S, aV, aW, z, aX, aY, T, aZ, U, a0, V, W, a1, a2, a3, a4 int32
	var a5, X, a6, a7, a8, a9, ba, Y, bb, J, bc, bd, be, l, n, o int32
	var p, q, bf, bg, bh, bi, bj, bk, A, bl, bm, bn int32
	_ = az
	r = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	c = l0
	g = r
	K = r
	h = r
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	d = r
h:
	ap = m.G1
	if ap != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	B = g
	f = e
	t = h
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	D = B
n:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(d == O) != 0 {
		goto o
	}
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	P = D
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	w = P
	x = t
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	i = w
	j = f
	k = x
b:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	F = i
	G = j
	H = k
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	J = c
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
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = ae
	g = ah
	K = af
	h = ag
	goto f
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = q
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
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
	d = ao
	goto h
i:
	e = K
	goto j
k:
	if e != 0 {
		i = g
		j = e
		k = h
		goto b
	}
	if c&3 != 0 {
		i = g
		j = e
		k = h
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		i = g
		j = e
		k = h
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = L & -2
	B = N
	f = N
	t = L
	goto l
m:
	u = B
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17923944 {
		P = u
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if C != 0 {
		u = C
		goto G
	}
	D = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn4012(m, f, 17923944)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		l = c
		n = D
		o = f
		p = t
		q = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Q = c + 20
	if t&1 == 0 {
		goto H
	}
	v = Q
I:
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if E == 0 {
		F = v
		G = f
		H = E
		goto A
	}
	w = v
	x = E
	goto t
H:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	v = ax
	goto I
u:
	m.StepsLeft = b - 1
	az = Fn1713(m, x)
	a = m.M
	b = m.StepsLeft
	R = 1
	aA = m.G1
	if aA == R {
		l = c
		n = w
		o = f
		p = x
		q = R
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16793025)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		l = c
		n = i
		o = j
		p = k
		q = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aG = m.G1
	if aG == 2 {
		goto J
	}
	y = 16839077
K:
	aN = m.G1
	if aN == 2 {
		goto L
	}
	I = 0
M:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(I == S) != 0 {
		goto N
	}
	z = y
O:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(I == 1) != 0 {
		goto P
	}
	U = z
Q:
	a0 = m.G1
	if a0 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bb = m.G1
	if bb == 1 {
		l = c
		n = F
		o = G
		p = H
		q = 3
		goto a
	}
	J = Y
	goto C
J:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	y = aM
	goto K
d:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = W
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + X
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + X
	Y = 0
	goto c
L:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	I = aT
	goto M
N:
	m.StepsLeft = b - 1
	aV = Fn7540(m, y)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		V = y
		W = 0
		goto d
	}
	z = aV
	goto O
P:
	m.StepsLeft = b - 1
	aY = Fn8428(m, z)
	a = m.M
	b = m.StepsLeft
	T = 1
	aZ = m.G1
	if aZ == T {
		V = z
		W = T
		goto d
	}
	U = aY
	goto Q
R:
	Y = U
	goto c
D:
	m.StepsLeft = b - 1
	Fn3986(m, J, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		l = J
		n = F
		o = G
		p = H
		q = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1783(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, W, X, Y, Z, aa, g, ab, ac, ad, ae, af, b, z, A, r int32
	var i, ag, ah, ai, aj, ak, al, am, s, an, B, d, j, ao, ap, e int32
	var k, aq, t, ar, C, D, E, l, n, as, F, G, at, au, u, av int32
	var H, aw, ax, ay, az, I, aA, J, K, o, p, v, w, aB, aC, aD int32
	var q, L, N, x, aE, O, aF, aG, aH, y, aI, aJ, P, Q, aK, R int32
	var S, T, U, V, aL, aM, aN, aO, aP, aQ, h, aR, aS, aT int32
	f = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	b = l0
	z = f
	A = f
	r = f
	i = f
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	s = f
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	d = z
	j = A
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	e = j
	k = r
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	l = k
	n = i
l:
	as = m.G1
	F = 0
	if base.B2i32(as == F)|base.B2i32(s == F) != 0 {
		goto m
	}
	u = d
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	J = u
	K = e
p:
	o = J
	p = K
	v = l
	w = n
a:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	q = o
	L = p
	N = v
	x = w
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	P = x
v:
	Q = P
w:
	aK = m.G1
	if aK == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = ab
	z = af
	A = ac
	r = ad
	i = ae
	goto d
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = V
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = U
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	m.StepsLeft = c
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	s = am
	goto f
g:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	d = B
	j = base.B2i32(B&18 == 0)
	goto h
i:
	if j != 0 {
		q = d
		L = j
		N = r
		x = i
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = ap
	k = base.B2i32(d&1024 == 0)
	goto j
k:
	if k != 0 {
		o = d
		p = e
		v = k
		w = i
		goto a
	}
	t = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	C = ar + e
	if C <= t {
		goto y
	}
	E = C
z:
	l = E
	n = t
	goto l
y:
	D = 1
	if d&16 == 0 {
		o = d
		p = e
		v = D
		w = t
		goto a
	}
	E = D
	goto z
m:
	G = 1
	m.StepsLeft = c - 1
	at = Fn1719(m, b, l, G)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == G {
		R = d
		S = e
		T = l
		U = n
		V = 0
		goto b
	}
	u = at
	goto n
o:
	if u != 0 {
		Q = n
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		goto A
	}
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = ay + az
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	J = aA & -1537
	K = I
	goto p
A:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, aw+ax, int32(0), H)
	goto B
q:
	aC = o | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aC)
	if p != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.StepsLeft = c
		return aD
	}
	m.StepsLeft = c
	return 0
s:
	O = 514
	if q&O != O {
		goto C
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aF == 1 {
		aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.StepsLeft = c
		return aG
	}
C:
	if q&1 == 0 {
		goto t
	}
	m.StepsLeft = c
	return 0
u:
	y = 1
	m.StepsLeft = c - 1
	aI = Fn1670(m, b, y)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == y {
		R = q
		S = L
		T = N
		U = x
		V = y
		goto b
	}
	P = aI
	goto v
x:
	m.StepsLeft = c
	return Q
}
func Fn1862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, at, au, av, aw, ax, e, ay, az, aA, aB, aC, aD, d, A, B int32
	var C, Q, R, aE, aF, aG, aH, aI, aJ, aK, k, aL, S, l, n, aM int32
	var T, aN, U, aO, aP, o, aQ, aR, V, D, aS, aT, W, E, p, aU int32
	var q, g, aV, X, Y, aW, Z, r, s, aX, aa, aY, aZ, a0, a1, a2 int32
	var t, a3, a4, a5, a6, ab, h, F, ac, a7, a8, a9, ba, bb, bc, bd int32
	var u, c, ad, be, v, bf, ae, bg, bh, i, bi, bj, af, bk, G, bl int32
	var ag, bm, bn, j, bo, ah, bp, ai, bq, br, bs, bt, aj, bu, bv, bw int32
	var H, bx, by, w, bz, ak, bA, I, J, bB, bC, bD, bE, bF, bG, x int32
	var bH, bI, bJ, y, al, bK, am, bL, bM, an, K, ao, bN, ap, L, bO int32
	var aq, bP, bQ, ar, as, bR, N, O, P, bS, bT, bU, bV, bW, bX, f int32
	var bY, bZ, b0 int32
	z = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	d = l0
	A = l1
	B = l2
	C = l3
	Q = z
	R = z
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	k = z
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	l = Q
	n = R
k:
	aM = m.G1
	if n != 0 {
		goto l
	}
	T = 1
m:
	if T != 0 {
		goto n
	}
	D = l
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	E = D
	p = n
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	r = E
	s = p
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	am = r
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	an = am
w:
	K = an
	ao = s
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	L = K
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	ar = L
B:
	as = ar
C:
	bR = m.G1
	if bR == 0 {
		goto D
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
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ay
	A = aD
	B = az
	C = aA
	Q = aB
	R = aC
	goto g
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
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
	k = aK
	goto i
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = S
	n = base.B2i32(uint32(S) < 3)
	goto k
l:
	T = aM
	goto m
n:
	aN = m.G1
	U = 0
	if base.B2i32(aN == U)|base.B2i32(k == U) != 0 {
		goto E
	}
	o = l
F:
	aQ = m.G1
	if aQ != 0 {
		goto G
	}
	if o != 0 {
		as = o
		goto C
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	V = aR
H:
	D = V
	goto o
E:
	m.StepsLeft = b - 1
	aO = Fn1863(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		N = l
		O = n
		P = 0
		goto b
	}
	o = aO
	goto F
G:
	V = o
	goto H
p:
	if D&255 == 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
		W = *(*int32)(unsafe.Add(a, uint32(aT)+8))
		E = W
		p = base.B2i32(W == 0)
		goto q
	}
	m.StepsLeft = b
	return 4
r:
	if p == 0 {
		goto I
	}
	Y = p
J:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Z = aW & -33
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(Z)
	K = Z
	ao = Y
	goto x
e:
	r = g
	s = q
	goto s
I:
	q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	g = E
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != g {
		goto L
	}
M:
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if X != 0 {
		g = X
		goto K
	}
	Y = q
	goto J
L:
	if q == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if aV == q {
		goto e
	}
	goto M
t:
	aa = 0
	aY = m.G1
	if aY == 2 {
		goto N
	}
	ab = r
	h = s
	F = d
	ac = aa
O:
	a7 = m.G1
	if a7 == 2 {
		goto P
	}
	u = aa
Q:
	c = ab
	ad = ac
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = m.G1
	if be != 0 {
		goto S
	}
	v = base.B2i32(c == F)
T:
	bf = m.G1
	if bf == 0 {
		goto U
	}
	i = v
V:
	bi = m.G1
	if bi == 0 {
		goto W
	}
	G = i
X:
	bl = m.G1
	ag = 0
	if base.B2i32(bl == ag)|base.B2i32(u == ag) != 0 {
		goto Y
	}
	j = G
Z:
	bo = m.G1
	if j != 0 {
		goto aa
	}
	ah = 1
ab:
	if ah != 0 {
		goto ac
	}
ad:
	bu = m.G1
	if bu == 0 {
		goto ae
	}
	H = j
af:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(u == 2) != 0 {
		goto ag
	}
ah:
	w = H
c:
	bz = m.G1
	if bz == 0 {
		goto ai
	}
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = 1
	bK = m.G1
	if bK == al {
		N = r
		O = s
		P = al
		goto b
	}
	am = y
	goto u
N:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ab = a3
	h = a6
	F = a4
	ac = a5
	goto O
d:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = J
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = I
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	y = 0
	goto a
P:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	u = bd
	goto Q
S:
	v = ad
	goto T
U:
	if v != 0 {
		w = v
		goto c
	}
	if h != 0 {
		goto al
	}
am:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = bh
	goto V
al:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bg = base.B2i32(ae != h)
	if ae != h {
		w = bg
		goto c
	}
	goto am
W:
	switch i {
	case 0, 2:
	default:
		H = i
		goto af
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bj&64 != 0 {
		goto an
	}
	af = base.B2i32(i != 2)
	if af == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
ap:
	G = af
	goto X
an:
	y = 2835
	goto a
ao:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bk)
	goto ap
Y:
	m.StepsLeft = b - 1
	bm = Fn2003(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		I = G
		J = 0
		goto d
	}
	j = bm
	goto Z
aa:
	ah = bo
	goto ab
ac:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(u == 1) != 0 {
		goto aq
	}
ar:
	br = m.G1
	if br == 0 {
		goto as
	}
	goto ad
aq:
	m.StepsLeft = b - 1
	Fn2004(m, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bq = m.G1
	if bq == ai {
		I = j
		J = ai
		goto d
	}
	goto ar
as:
	bs = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aj = bt & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aj)
	w = aj
	goto c
ae:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bw = bv & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bw)
	y = j
	goto a
ag:
	m.StepsLeft = b - 1
	Fn2004(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		I = H
		J = 2
		goto d
	}
	goto ah
ai:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ak != 0 {
		c = ak
		ad = w
		goto R
	}
	goto aj
ak:
	y = 0
	goto a
v:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	an = bM
	goto w
y:
	ap = K & 1
	if ap != 0 {
		L = ap
		goto z
	}
	m.StepsLeft = b
	return 8
A:
	aq = 1
	m.StepsLeft = b - 1
	bP = Fn1861(m, d, A, B, C, aq)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == aq {
		N = L
		O = ao
		P = 2
		goto b
	}
	ar = bP
	goto B
D:
	m.StepsLeft = b
	return as
}
func Fn1924(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, R, S, T, U, d, V, W, X, Y, Z, e, u, v, w int32
	var x, aa, ab, ac, ad, ae, af, ag, o, ah, ai, y, aj, j, ak, z int32
	var c, A, p, B, q, al, am, k, an, C, ao, ap, i, aq, l, D int32
	var f, ar, r, as, E, at, F, s, G, au, H, av, I, aw, J, K int32
	var L, ax, ay, az, aA, aB, aC, g, aD, aE, aF int32
	var aG, n, N, O, aH, P, t int64
	h = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	e = l0
	n = l1
	u = h
	v = h
	w = h
	x = h
c:
	aa = m.G1
	if aa == 2 {
		goto d
	}
	o = h
e:
	ah = m.G1
	if ah == 0 {
		goto f
	}
	t = n
	z = u
	c = v
	A = w
	p = x
g:
	B = z
	q = A
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = m.G1
	if al == 0 {
		goto i
	}
	k = B
j:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(o == C) != 0 {
		goto k
	}
	i = q
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	D = k
n:
	f = D
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	s = f
	G = i
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	I = s
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 28
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aG = *(*int64)(unsafe.Add(a, uint32(d)+4))
	e = V
	n = aG
	u = W
	v = X
	w = Y
	x = Z
	goto c
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = L
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 28
	m.StepsLeft = b
	return 0
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	o = ag
	goto e
f:
	ai = m.G0
	y = ai - 32
	m.G0 = y
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ak = base.B2i32(j <= 0)
	if j <= 0 {
		goto v
	}
	N = base.I64_extend_i32_u(j)
	O = N + n - 1
	aH = base.I64_rem_s(O, N)
	P = O - aH
w:
	t = P
	z = j
	c = y
	A = ak
	p = aj
	goto g
v:
	P = n
	goto w
i:
	am = *(*int32)(unsafe.Add(a, _consts[21]))
	k = am
	goto j
k:
	m.StepsLeft = b - 1
	ao = m.T0[k].(func(*base.Module, int32, int64) int32)(m, p, t)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		J = k
		K = q
		L = 0
		goto a
	}
	i = ao
	goto l
m:
	l = *(*int32)(unsafe.Add(a, _consts[22]))
	if 0 <= i {
		f = l
		goto o
	}
	if l == 27 {
		B = l
		q = i
		goto h
	}
	D = l
	goto n
p:
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	r = *(*int32)(unsafe.Add(a, uint32(e)+32))
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	if as != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 18889156
y:
	if uint32(f) <= 76 {
		goto z
	}
	E = 0
A:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[24]))))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = at + 18663584
	if r != 0 {
		goto B
	}
	F = 17012653
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16870974
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 45897
	s = 1546
	G = r
	goto q
x:
	I = 0
	goto t
z:
	E = f
	goto A
B:
	F = r
	goto C
r:
	m.StepsLeft = b - 1
	Fn1651(m, 1546, 16819334, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	av = m.G1
	if av == H {
		J = s
		K = G
		L = H
		goto a
	}
	goto s
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return I
}
func Fn1958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, F, c, a, G, H, I, J, K, L, N, O, x, d, y, z int32
	var A, B, e, P, Q, R, C, D, E int32
	f = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	g = f & 255
	if 0 <= f {
		c = g
		a = l1
	} else {
		h = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
		i = g<<7&16256 | h&127
		if 0 <= h {
			c = i
			a = l1 + 1
		} else {
			j = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
			k = j&127 | i<<7
			if 0 <= j {
				c = k
				a = l1 + 2
			} else {
				l = int32(*(*int8)(unsafe.Add(b, uint32(l1)+3)))
				n = l&127 | k<<7
				if 0 <= l {
					c = n
					a = l1 + 3
				} else {
					o = int32(*(*int8)(unsafe.Add(b, uint32(l1)+4)))
					p = o&127 | n<<7
					if 0 <= o {
						c = p
						a = l1 + 4
					} else {
						q = int32(*(*int8)(unsafe.Add(b, uint32(l1)+5)))
						r = q&127 | p<<7
						if 0 <= q {
							c = r
							a = l1 + 5
						} else {
							s = int32(*(*int8)(unsafe.Add(b, uint32(l1)+6)))
							t = s&127 | r<<7
							if 0 <= s {
								c = t
								a = l1 + 6
							} else {
								u = int32(*(*int8)(unsafe.Add(b, uint32(l1)+7)))
								v = 7
								w = u&127 | t<<(uint(v)%32)
								if 0 <= u {
									c = w
									a = l1 + v
								} else {
									F = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
									c = F&127 | w<<7
									a = l1 + 8
								}
							}
						}
					}
				}
			}
		}
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if 0 <= G {
		d = a + 2
	} else {
		H = int32(*(*int8)(unsafe.Add(b, uint32(a)+2)))
		if 0 <= H {
			d = a + 3
		} else {
			I = int32(*(*int8)(unsafe.Add(b, uint32(a)+3)))
			if 0 <= I {
				d = a + 4
			} else {
				J = int32(*(*int8)(unsafe.Add(b, uint32(a)+4)))
				if 0 <= J {
					d = a + 5
				} else {
					K = int32(*(*int8)(unsafe.Add(b, uint32(a)+5)))
					if 0 <= K {
						d = a + 6
					} else {
						L = int32(*(*int8)(unsafe.Add(b, uint32(a)+6)))
						if 0 <= L {
							d = a + 7
						} else {
							N = int32(*(*int8)(unsafe.Add(b, uint32(a)+7)))
							if 0 <= N {
								d = a + 8
							} else {
								O = int32(*(*int8)(unsafe.Add(b, uint32(a)+8)))
								if O < 0 {
									x = 10
								} else {
									x = 9
								}
								d = a + x
							}
						}
					}
				}
			}
		}
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+14)))
	if uint32(c) <= uint32(y) {
		z = 4
		A = c - l1 + d
		if uint32(A) <= uint32(z) {
			B = z
		} else {
			B = A
		}
		E = B
	} else {
		e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
		P = *(*int32)(unsafe.Add(b, uint32(l0)+52))
		Q = *(*int32)(unsafe.Add(b, uint32(P)+40))
		R = base.I32_rem_u_s(c-e, Q-4)
		C = e + R
		if uint32(y) < uint32(C) {
			D = e
		} else {
			D = C
		}
		E = d - l1 + D + 4
	}
	return E & 65535
}
func Fn2046(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, C, D, E, F, G, g, H, I, J, K, d, v, h, w, L int32
	var N, O, P, Q, R, S, i, T, U, V, n, e, W, x, y, o int32
	var X, z, Y, p, Z, aa, A, ab, b, ac, q, ad, ae, af, ag, ah int32
	var ai, j, aj, ak, al, B, r, am, k, an, ao, ap, s, t, u, aq int32
	var ar, as, at, au, av, l, aw, ax, ay int32
	f = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	d = l0
	v = f
	h = f
	w = f
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	i = f
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	n = v
	e = w
i:
	W = m.G1
	if W|n == 0 {
		goto j
	}
	o = n
k:
	X = m.G1
	z = 0
	if base.B2i32(X == z)|base.B2i32(i == z) != 0 {
		goto l
	}
m:
	p = o
n:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	b = p
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	q = h
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	j = q
t:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	B = j
v:
	r = B
b:
	am = m.G1
	if am == 0 {
		goto w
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
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = H
	v = K
	h = I
	w = J
	goto e
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = c
	return 0
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	i = S
	goto g
h:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	n = V & 144
	e = U
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	y = base.B2i32(x == 0)
	if x == 0 {
		p = y
		goto n
	}
	o = y
	goto k
l:
	m.StepsLeft = c - 1
	Fn1782(m, d)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		s = o
		t = h
		u = 0
		goto a
	}
	goto m
o:
	m.StepsLeft = c - 1
	aa = Fn1677(m, e, 32)
	a = m.M
	c = m.StepsLeft
	A = 1
	ab = m.G1
	if ab == A {
		s = p
		t = h
		u = A
		goto a
	}
	b = aa
	goto p
q:
	if b != 0 {
		q = base.B2i32(e == 0)
		goto r
	}
	m.StepsLeft = c
	return 7
s:
	if q != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+384))
	if uint32(ae) <= uint32(b) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(af) <= uint32(b) {
		r = 128
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(b) < uint32(ag)) {
		ah = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
		r = ah
		goto b
	}
c:
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	j = ai
	goto t
u:
	m.StepsLeft = c - 1
	ak = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		s = b
		t = j
		u = 2
		goto a
	}
	B = ak
	goto v
w:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1168
	ao = 4112
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	ap = int32(uint32(r+1048544) >> 4)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(ap)
	m.StepsLeft = c
	return k
}
func Fn2057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, aK, aL, d, e int32
	var A, Y, Z, aa, B, aM, aN, aO, aP, aQ, aR, aS, C, aT, D, aU int32
	var ab, q, r, E, aV, ac, h, F, ad, aW, G, aX, ae, af, j, s int32
	var aY, ag, H, aZ, a0, a1, a2, a3, t, a4, a5, a6, a7, ah, k, I int32
	var ai, a8, a9, ba, bb, bc, bd, be, u, c, aj, bf, v, bg, ak, bh int32
	var bi, l, bj, bk, al, bl, J, bm, am, bn, bo, n, bp, an, bq, ao int32
	var br, bs, bt, bu, ap, bv, bw, bx, K, by, bz, w, bA, aq, bB, L int32
	var N, bC, bD, bE, bF, bG, bH, x, bI, bJ, bK, y, bL, o, bM, O int32
	var P, Q, bN, R, ar, z, S, T, bO, bP, as, bQ, U, p, bR, bS int32
	var bT, bU, V, W, X, bV, bW, at, bX, au, av, bY, aw, ax, ay, az int32
	var bZ, b0, b1, b2, b3, b4, g, b5, b6, b7 int32
	i = 0
	aA = m.G1
	if aA == 2 {
		goto h
	}
	d = l0
	e = l1
	A = l2
	Y = i
	Z = i
	aa = i
	B = i
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	C = i
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	q = Y
	r = Z
	E = aa
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	ac = q
o:
	h = ac
	F = r
	ad = B
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW != 0 {
		goto q
	}
	G = base.B2i32(e == 0)
r:
	aX = m.G1
	if G|aX == 0 {
		goto s
	}
	j = F
	s = G
t:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(C == ag) != 0 {
		goto u
	}
	o = h
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	O = o
	P = j
	Q = s
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	ar = O
z:
	z = ar
	S = P
	T = Q
d:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	X = z
B:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(C == 1) != 0 {
		goto C
	}
	au = X
D:
	av = au
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aF
	e = aL
	A = aG
	Y = aH
	Z = aI
	aa = aJ
	B = aK
	goto i
e:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = az
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ay
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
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
	C = aS
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aU
	ab = *(*int32)(unsafe.Add(a, uint32(D)+8))
	q = base.B2i32(ab == 0)
	r = ab
	E = D
	goto m
n:
	if q != 0 {
		z = q
		S = r
		T = B
		goto d
	}
	ac = r
	goto o
q:
	G = ad
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+64))
	af = base.B2i32(ae != e)
	if ae != e {
		O = h
		P = F
		Q = af
		goto x
	}
	j = h
	s = af
	goto t
u:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto G
	}
	ah = j
	k = e
	I = H
	ai = H
H:
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	u = H
J:
	c = ah
	aj = ai
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf != 0 {
		goto L
	}
	v = base.B2i32(c == I)
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	l = v
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	J = l
Q:
	bm = m.G1
	am = 0
	if base.B2i32(bm == am)|base.B2i32(u == am) != 0 {
		goto R
	}
	n = J
S:
	bp = m.G1
	if n != 0 {
		goto T
	}
	an = 1
U:
	if an != 0 {
		goto V
	}
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
	K = n
Y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(u == 2) != 0 {
		goto Z
	}
aa:
	w = K
b:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
ac:
	bB = m.G1
	if bB == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bL = m.G1
	if bL == 1 {
		aw = h
		ax = j
		ay = s
		az = 0
		goto e
	}
	o = y
	goto v
G:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ah = a4
	k = a7
	I = a5
	ai = a6
	goto H
c:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = N
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = L
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	y = 0
	goto a
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	u = be
	goto J
L:
	v = aj
	goto M
N:
	if v != 0 {
		w = v
		goto b
	}
	if k != 0 {
		goto ae
	}
af:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = bi
	goto O
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bh = base.B2i32(ak != k)
	if ak != k {
		w = bh
		goto b
	}
	goto af
P:
	switch l {
	case 0, 2:
	default:
		K = l
		goto Y
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&64 != 0 {
		goto ag
	}
	al = base.B2i32(l != 2)
	if al == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
ai:
	J = al
	goto Q
ag:
	y = 2835
	goto a
ah:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	goto ai
R:
	m.StepsLeft = b - 1
	bn = Fn2003(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		L = J
		N = 0
		goto c
	}
	n = bn
	goto S
T:
	an = bp
	goto U
V:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(u == 1) != 0 {
		goto aj
	}
ak:
	bs = m.G1
	if bs == 0 {
		goto al
	}
	goto W
aj:
	m.StepsLeft = b - 1
	Fn2004(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	br = m.G1
	if br == ao {
		L = n
		N = ao
		goto c
	}
	goto ak
al:
	bt = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ap = bu & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ap)
	w = ap
	goto b
X:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bx = bw & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bx)
	y = n
	goto a
Z:
	m.StepsLeft = b - 1
	Fn2004(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		L = K
		N = 2
		goto c
	}
	goto aa
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aq != 0 {
		c = aq
		aj = w
		goto K
	}
	goto ac
ad:
	y = 0
	goto a
w:
	if o != 0 {
		av = o
		goto E
	}
	z = o
	S = j
	T = s
	goto d
y:
	R = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if R != 0 {
		h = R
		F = P
		ad = Q
		goto p
	}
	ar = R
	goto z
A:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if bP == 0 {
		W = z
		goto f
	}
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(as)
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if U == as {
		W = U
		goto f
	}
	p = U
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bR&16 == 0 {
		goto g
	}
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if bT != e {
		goto g
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bU)
g:
	V = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if V != 0 {
		p = V
		goto am
	}
	W = V
f:
	X = W
	goto B
C:
	m.StepsLeft = b - 1
	bW = Fn2083(m, E, e, 0, A)
	a = m.M
	b = m.StepsLeft
	at = 1
	bX = m.G1
	if bX == at {
		aw = X
		ax = S
		ay = T
		az = at
		goto e
	}
	au = bW
	goto D
F:
	m.StepsLeft = b
	return av
}
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var r, s, S, c, t, u, d, T, g, h, i, v, U, V, w, e int32
	var j, x, W, X, y, z, k, A, B, C, l, D, Y, Z, E, F int32
	var G, H, I, J, K, f, aa, ab, n, o, p, L, ac, ad, N, O int32
	var q, P, Q, R int32
	r = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if r < s {
		goto e
	}
f:
	R = 0
g:
	m.StepsLeft = a
	return R
e:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = base.B2i32(uint32(c) < 2)
	u = S + (c^t)<<4
	d = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if l2 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(u)))
	g = T
	h = l2
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if i == v {
		goto j
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[26]))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[26]))))
	if U != V {
		goto k
	}
l:
	w = 1
	g = g + w
	h = h + w
	goto i
b:
	Q = c + 1
	if Q != s {
		c = Q
		goto h
	}
	goto f
a:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if y == 0 {
		goto m
	}
	z = y
	k = l1 + 1
	A = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = (A + z&223) * -1640531535
	C = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if C != 0 {
		z = C
		k = k + 1
		A = B
		goto n
	}
	l = B
o:
	D = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if D != 0 {
		goto p
	}
	F = d + 28
	G = d + 32
q:
	H = 18698356
	I = *(*int32)(unsafe.Add(b, uint32(F)))
	if I == 0 {
		q = H
		goto c
	}
	J = G
	K = I
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(J)))
	aa = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if l != aa {
		goto d
	}
	ab = *(*int32)(unsafe.Add(b, uint32(f)+12))
	n = ab
	o = l1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if p == L {
		goto t
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[26]))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[26]))))
	if ac != ad {
		goto d
	}
u:
	N = 1
	n = n + N
	o = o + N
	goto s
k:
	if t != c {
		goto b
	}
	e = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[27]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e+l2))))
	if j == x {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[26]))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[26]))))
	if W != X {
		goto b
	}
x:
	e = e + 1
	goto v
j:
	if i != 0 {
		goto l
	}
	goto a
w:
	if j != 0 {
		goto x
	}
	goto a
m:
	l = 0
	goto o
p:
	Y = *(*int32)(unsafe.Add(b, uint32(d)+24))
	Z = base.I32_rem_u_s(l, Y)
	E = D + Z<<3
	F = E
	G = E + 4
	goto q
c:
	P = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if P != 0 {
		R = P
		goto g
	}
	goto b
y:
	q = H
	goto c
d:
	O = K - 1
	if O != 0 {
		J = f
		K = O
		goto r
	}
	goto y
t:
	if p != 0 {
		goto u
	}
	q = f
	goto c
}
func Fn2104(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, A, B, C, D, n, E, F, G, c, o, p, H, I, J int32
	var K, L, N, O, e, P, t, Q, R, u, d, f, S, T, U, V int32
	var W, X, Y, Z, v, aa, ab, ac, ad, g, ae, af, h, ag, ah, ai int32
	var q, aj, ak, al, am, an, w, x, y, ao, ap, r, aq, ar, i, j int32
	var k, as, at, au, av, aw, ax, s, ay, az, aA int32
	_, _ = ak, am
	l = 0
	z = m.G1
	if z == 2 {
		goto d
	}
	c = l0
	o = l
	p = l
e:
	H = m.G1
	if H == 2 {
		goto f
	}
	e = l
g:
	P = m.G1
	t = 0
	if base.B2i32(P == t)|base.B2i32(e == t) != 0 {
		goto h
	}
i:
	R = m.G1
	if R == 0 {
		goto j
	}
	d = o
	f = p
k:
	S = m.G1
	if S == 0 {
		goto l
	}
m:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	ab = m.G1
	if ab == 0 {
		goto p
	}
b:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	g = d
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	h = g
t:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	q = h
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
	x = q
x:
	y = x
y:
	ao = m.G1
	if ao == 0 {
		goto z
	}
	r = y
A:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
c:
	m.StepsLeft = b
	return
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = E
	o = G
	p = F
	goto e
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = k
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	m.StepsLeft = b
	return
f:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto g
h:
	m.StepsLeft = b - 1
	Fn1734(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		i = o
		j = p
		k = 0
		goto a
	}
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = u
	f = base.B2i32(u == 0)
	goto k
l:
	if f != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(T) <= uint32(c) {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(U) <= uint32(c) {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(W)) {
		X = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = X
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
C:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if Y == 0 {
		goto b
	}
	goto m
D:
	V = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn1656(m, d, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	aa = m.G1
	if aa == v {
		i = d
		j = f
		k = v
		goto a
	}
	goto o
p:
	m.StepsLeft = b
	return
q:
	ad = *(*int32)(unsafe.Add(a, _consts[28]))
	g = base.B2i32(ad == 0)
	goto r
s:
	if g != 0 {
		y = g
		goto y
	}
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	h = af
	goto t
u:
	m.StepsLeft = b - 1
	ah = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		i = h
		j = f
		k = 2
		goto a
	}
	q = ah
	goto v
w:
	ak = 18697960
	al = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = al - q
	am = 18697996
	an = *(*int32)(unsafe.Add(a, _consts[31]))
	w = an - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = w
	x = w
	goto x
z:
	ap = *(*int32)(unsafe.Add(a, _consts[29]))
	r = ap
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		i = r
		j = f
		k = 3
		goto a
	}
	goto c
	goto c
}
func Fn2313(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, U, V, W, X, Y, e, Z, aa, ab, ac, ad, c, f, w, p int32
	var j, ae, af, ag, ah, ai, aj, ak, q, al, am, k, an, x, ao, y int32
	var z, r, ap, A, aq, ar, B, d, as, s, at, au, t, C, D, E int32
	var av, F, G, u, l, H, aw, ax, ay, I, az, n, o, J, K, aA int32
	var aB, L, aC, N, aD, v, aE, aF, g, O, P, Q, R, S, T, aG int32
	var aH, aI, aJ, aK, aL, h, aM, aN, aO int32
	i = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	f = l1
	w = i
	p = i
	j = i
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	q = i
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	k = w
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	r = k
j:
	ap = m.G1
	A = 0
	if base.B2i32(ap == A)|base.B2i32(q == A) != 0 {
		goto k
	}
	B = r
l:
	d = B
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	u = c
	l = p
	H = j
o:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto p
	}
	if u != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = *(*int32)(unsafe.Add(a, uint32(d)+108))
	az = *(*int32)(unsafe.Add(a, uint32(d)+112))
	n = I
	o = ay
	J = base.B2i32(I < az)
q:
	if J != 0 {
		goto r
	}
	K = 1
s:
	if K != 0 {
		goto t
	}
	v = n
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
a:
	m.StepsLeft = b
	return
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = Z
	f = ad
	w = aa
	p = ab
	j = ac
	goto d
b:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = T
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 20
	m.StepsLeft = b
	return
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
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = am
	goto h
i:
	if k != 0 {
		d = k
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if x == 0 {
		goto w
	}
	z = x
x:
	r = z
	goto j
w:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	y = ao | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(y)
	z = y
	goto x
k:
	m.StepsLeft = b - 1
	aq = Fn1838(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		P = c
		Q = r
		R = p
		S = j
		T = 0
		goto b
	}
	B = aq
	goto l
n:
	s = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if s == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	t = au + 12
	C = -1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C + 1
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	av = base.B2i32(s != E)
	if s != E {
		t = t + 16
		C = D
		goto z
	}
	F = D
	G = av
A:
	u = base.B2i32(d == 0)
	l = F
	H = G
	goto o
y:
	F = -32768
	G = j
	goto A
p:
	n = u
	o = H
	J = f
	goto q
r:
	K = aw
	goto s
t:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
	N = n
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	v = N
	goto u
B:
	m.StepsLeft = b - 1
	aB = Fn1851(m, d, 148, o, l, 0)
	a = m.M
	b = m.StepsLeft
	L = 1
	aC = m.G1
	if aC == L {
		P = n
		Q = d
		R = l
		S = o
		T = L
		goto b
	}
	N = aB
	goto C
D:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v + 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+104))
	g = aF + v*20
	O = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g))) = 148
	goto a
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, F, G, H, I, J, g, K, L, N, O, d, b, h, v, P int32
	var Q, R, S, T, U, V, k, W, w, X, e, x, Y, Z, aa, ab int32
	var ac, y, ad, ae, f, af, z, ag, A, ah, ai, aj, l, B, ak, al int32
	var am, o, p, an, C, i, ao, D, q, r, s, t, ap, aq, ar, as int32
	var at, au, j, av, aw, ax int32
	var ay, E, u int64
	n = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	d = l0
	b = l1
	h = l2
	v = n
	E = 0
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	k = n
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	e = v
	x = n
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	u = E
k:
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(k == y) != 0 {
		goto l
	}
	f = e
m:
	af = m.G1
	if f != 0 {
		goto n
	}
	z = 1
o:
	if z == 0 {
		i = f
		goto p
	}
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto s
	}
	l = base.B2i32(h == 0)
t:
	if l != 0 {
		goto u
	}
	B = 1
v:
	if B != 0 {
		goto w
	}
x:
	am = m.G1
	if am == 0 {
		goto y
	}
	o = l
	p = f
c:
	an = m.G1
	if an != 0 {
		goto z
	}
	C = o
A:
	i = C
p:
	ao = m.G1
	if ao == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(g)+16))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = K
	b = O
	h = L
	v = N
	E = ay
	goto e
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = t
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = u
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
	m.StepsLeft = c
	return 0
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = V
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w << 1
	X = *(*int32)(unsafe.Add(a, uint32(d)+380))
	e = w<<5 | 8
	x = base.B2i32(uint32(X) <= uint32(b))
	goto i
j:
	if x != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(Z) <= uint32(b) {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if uint32(b) < uint32(aa) {
		goto b
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	if uint32(e) <= uint32(ab) {
		o = b
		p = e
		goto c
	}
b:
	u = base.I64_extend_i32_u(e)
	goto k
C:
	if 129 <= uint32(e) {
		goto b
	}
	o = b
	p = e
	goto c
l:
	m.StepsLeft = c - 1
	ad = Fn1678(m, d, b, u)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		r = b
		s = e
		t = 0
		goto a
	}
	f = ad
	goto m
n:
	z = af
	goto o
q:
	m.StepsLeft = c - 1
	Fn1857(m, d, b)
	a = m.M
	c = m.StepsLeft
	A = 1
	ah = m.G1
	if ah == A {
		r = b
		s = f
		t = A
		goto a
	}
	goto r
s:
	l = b
	goto t
u:
	B = ai
	goto v
w:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	goto x
D:
	m.StepsLeft = c - 1
	Fn1657(m, d, h)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		r = l
		s = f
		t = 2
		goto a
	}
	goto E
y:
	m.StepsLeft = c
	return 0
z:
	C = p
	goto A
B:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	q = i + D<<4
	*(*int32)(unsafe.Add(a, uint32(q+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(q+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = h
	m.StepsLeft = c
	return i
}
func Fn2486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, J, K, L, N, O, h, P, Q, R, j, b, d, S, T, U int32
	var V, W, X, Y, k, Z, aa, ab, r, f, s, t, ac, u, ad, ae int32
	var l, af, n, ag, ah, v, ai, w, e, aj, x, ak, y, al, z, o int32
	var am, A, an, B, C, p, ao, D, ap, E, F, aq, ar, as, G, H int32
	var at, au, av, aw, ax, ay, i, az, aA, aB int32
	var aC, I, g int64
	q = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	j = l0
	b = l1
	d = l2
	I = 0
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	k = q
e:
	Z = m.G1
	aa = m.G1
	if aa != 0 {
		goto f
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if d <= ab {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	f = r
	g = base.I64_extend_i32_u(d) * 9
	s = base.B2i32(r == 0)
h:
	if s != 0 {
		goto i
	}
	t = 1
j:
	if t != 0 {
		goto k
	}
	n = f
l:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	w = n
n:
	e = w
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = P
	b = R
	d = Q
	I = aC
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = H
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = g
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	m.StepsLeft = c
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	k = Y
	goto e
f:
	f = j
	g = I
	s = q
	goto h
g:
	m.StepsLeft = c
	return 0
i:
	t = Z
	goto j
k:
	ac = m.G1
	u = 0
	if base.B2i32(ac == u)|base.B2i32(k == u) != 0 {
		goto q
	}
	l = f
r:
	af = m.G1
	if af == 0 {
		e = l
		goto o
	}
	n = l
	goto l
q:
	m.StepsLeft = c - 1
	ad = Fn1677(m, f, g)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		G = f
		H = 0
		goto a
	}
	l = ad
	goto r
m:
	m.StepsLeft = c - 1
	ah = Fn1662(m, g)
	a = m.M
	c = m.StepsLeft
	v = 1
	ai = m.G1
	if ai == v {
		G = n
		H = v
		goto a
	}
	w = ah
	goto n
p:
	if e == 0 {
		goto s
	}
	x = base.I32_wrap_i64(g)
	if x != 0 {
		goto t
	}
u:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	y = ak << 2
	if y != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	z = 2
	o = d<<(uint(z)%32) + e
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	A = am<<1 + z
	if A != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	B = 1
	C = d << (uint(B) % 32)
	p = C + o
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	D = ao << (uint(B) % 32)
	if D != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	E = p + C
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if F != 0 {
		goto B
	}
C:
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+55)))
	as = ar | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+55)) = uint16(as)
	m.StepsLeft = c
	return 0
s:
	m.StepsLeft = c
	return 7
t:
	base.MemoryFill(m, e, int32(0), x)
	goto u
v:
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, e, al, y)
	goto w
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, o, an, A)
	goto y
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, p, ap, D)
	goto A
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, E, aq, F)
	goto C
}
func Fn2620(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aj, ak, al, am, an, g, ao, ap, aq, h, x, n, ar, as, at int32
	var au, av, aw, ax, o, ay, p, y, z, q, d, A, az, aA, aB, B int32
	var r, aC, C, D, aD, aE, E, c, aF, aG, i, F, G, s, H, I int32
	var J, K, L, N, j, O, P, Q, R, S, T, aH, U, f, V, W int32
	var aI, X, aJ, aK, aL, aM, aN, Y, aO, e, aP, aQ, aR, aS, aT, aU int32
	var aV, Z, aW, aX, aY, aa, ab, t, aZ, ac, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, ad, a9, ba, bb, ae, bc, bd, be, bf, af, ag, ah, bg int32
	var bh, bi, bj, bk, bl, k, bm, bn, bo int32
	var bp, u, l, bq, v, ai int64
	w = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	h = l0
	x = l1
	n = l2
	u = 0
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	o = w
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	q = x
	d = n
	A = w
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = q
k:
	aC = m.G1
	C = 0
	if base.B2i32(aC == C)|base.B2i32(o == C) != 0 {
		goto l
	}
	E = r
m:
	c = E
n:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto o
	}
	if c == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		goto a
	}
	if 192 <= uint32(i) {
		goto p
	}
	R = c
	S = i
q:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	U = R
	f = T
	l = base.I64_extend_i32_s(S)
	V = base.B2i32(aH&144 == 0)
r:
	if V != 0 {
		goto s
	}
	W = 1
t:
	if W != 0 {
		goto u
	}
v:
	be = m.G1
	if be == 0 {
		goto w
	}
a:
	m.StepsLeft = b
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ao
	x = aq
	n = ap
	u = bp
	goto e
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ah
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = ai
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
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
	o = ax
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	z = 514
	q = y
	d = p
	A = base.B2i32(y&z != z)
	goto i
j:
	if A != 0 {
		goto x
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if aA == 1 {
		aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
		c = aB
		goto n
	}
x:
	B = q & 1
	if B != 0 {
		goto a
	}
	r = B
	goto k
l:
	D = 1
	m.StepsLeft = b - 1
	aD = Fn1670(m, d, D)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == D {
		af = r
		ag = d
		ai = u
		ah = 0
		goto b
	}
	E = aD
	goto m
o:
	U = c
	f = d
	l = u
	V = h
	goto r
p:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))))
	G = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if G <= -65 {
		goto y
	}
	N = c
	j = F
z:
	O = 65533
	if j&-2048 == 55296 {
		goto A
	}
	P = j
B:
	if uint32(j) < 128 {
		goto C
	}
	Q = P
D:
	R = N
	S = Q
	goto q
y:
	s = c + 2
	H = G
	I = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = H&63 | I<<6
	K = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	L = s + 1
	if K < -64 {
		s = L
		H = K
		I = J
		goto E
	}
	N = L
	j = J
	goto z
A:
	P = O
	goto B
C:
	Q = O
	goto D
s:
	W = aF
	goto t
u:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	goto v
F:
	X = 0
	aJ = m.G1
	if aJ == 2 {
		goto I
	}
	e = f
	v = l
J:
	aP = m.G1
	if aP == 2 {
		goto K
	}
	Z = X
L:
	aW = m.G1
	aX = m.G1
	if aX != 0 {
		goto M
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	aa = base.B2i32(aY&144 == 0)
N:
	if aa != 0 {
		goto O
	}
	ab = 1
P:
	t = 0
	aZ = m.G1
	if base.B2i32(aZ == t)|base.B2i32(Z == t) != 0 {
		goto Q
	}
	ac = t
R:
	if ac != 0 {
		goto S
	}
T:
	a1 = m.G1
	if a1 == 0 {
		goto U
	}
c:
	ae = 1
	bc = m.G1
	if bc == ae {
		af = U
		ag = f
		ai = l
		ah = ae
		goto b
	}
	goto G
I:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	bq = *(*int64)(unsafe.Add(a, uint32(Y)+4))
	e = aO
	v = bq
	goto J
V:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = v
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	goto c
K:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	Z = aV
	goto L
M:
	aa = X
	goto N
O:
	ab = aW
	goto P
Q:
	ac = ab
	goto R
S:
	m.StepsLeft = b - 1
	Fn1723(m, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto V
	}
	goto T
U:
	a2 = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(a2)
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	goto c
H:
	m.StepsLeft = b
	return
w:
	bf = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bf)
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	goto a
}
func Fn2635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, j, Q, R, S, t, k, u, T, U, V int32
	var W, X, Y, Z, n, aa, ab, v, c, o, ac, ad, w, f, ae, af int32
	var ag, ah, x, y, g, z, e, h, ai, A, B, aj, ak, al, C, D int32
	var am, an, E, i, ao, p, ap, F, aq, ar, G, H, as, at, au, av int32
	var aw, ax, l, ay, az, aA int32
	var aB, I, aC, J, aD, d, q int64
	var r float64
	_ = ah
	s = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	t = l0
	k = l2
	u = s
	I = 0
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	n = s
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	g = t
	z = l1
	e = k
	h = u
	q = I
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
k:
	al = m.G1
	C = 0
	if base.B2i32(al == C)|base.B2i32(n == C) != 0 {
		goto l
	}
	E = g
m:
	i = E
b:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	p = i
o:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+16))
	t = Q
	k = R
	u = S
	I = aB
	goto e
c:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	m.StepsLeft = b
	return
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = Z
	goto g
h:
	ab = m.G0
	v = ab - 16
	m.G0 = v
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if o&36 != 0 {
		goto t
	}
	if o&8 != 0 {
		goto u
	}
	J = 0
	if o&18 == 0 {
		d = J
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac == 0 {
		d = J
		goto a
	}
	ad = m.G0
	w = 16
	f = ad - w
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	ah = Fn1831(m, ae, f+8, af, ag)
	a = m.M
	b = m.StepsLeft
	aD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + w
	d = aD
a:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = 0
	g = y
	z = base.B2i32(x == y)
	e = x
	h = v
	q = d
	goto i
t:
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	d = aC
	goto a
u:
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(r, float64(-9.223372036854775e+18)) != 0 {
		goto v
	}
	if base.F64_gt(r, float64(9.223372036854775e+18)) != 0 {
		goto w
	}
	d = base.I64_trunc_sat_f64_s(r)
	goto a
v:
	d = int64(-9223372036854775807 - 1)
	goto a
w:
	d = 9223372036854775807
	goto a
j:
	if z != 0 {
		i = g
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	B = 514
	if A&B != B {
		goto x
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aj == 1 {
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		i = ak
		goto b
	}
x:
	if A&1 != 0 {
		i = g
		goto b
	}
	goto k
l:
	D = 1
	m.StepsLeft = b - 1
	am = Fn1670(m, e, D)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == D {
		G = g
		H = 0
		goto c
	}
	E = am
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	p = base.I32_wrap_i64(q)
	goto o
p:
	m.StepsLeft = b - 1
	Fn1651(m, p, 16819530, h)
	a = m.M
	b = m.StepsLeft
	F = 1
	aq = m.G1
	if aq == F {
		G = p
		H = F
		goto c
	}
	goto q
r:
	m.G0 = h + 16
	goto s
}
func Fn2895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, j, k, f, l, b, n, c, o, g, p, q, h, d, r int32
	var s, t, u, v, w, y, x int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 0 <= e {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(e) & 255
		return 1
	}
	i = 255
	j = e & i
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	f = k & i
	if 0 <= k {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(j<<7&16256 | f)
		return 2
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	b = (l&127 | j<<14) & 2080895
	if 0 <= l {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(b | f<<7&16256)
		return 3
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	c = (f<<14 | n&127) & 2080895
	if 0 <= n {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(c | b<<7)
		return 4
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	g = o | b<<14
	p = base.I32_extend8_s(o)
	if 0 <= p {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(g|c<<7) | base.I64_extend_i32_u(int32(uint32(b)>>18))<<32
		return 5
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+5)))
	h = q&255 | c<<14
	d = c | b<<7
	if 0 <= q {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(h|g<<7&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>18))<<32
		return 6
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+6)))
	s = r&255 | g<<14
	if 0 <= r {
		t = 7
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(s&-266354561|h<<(uint(t)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>11))<<32
		return t
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+7)))
	v = u&255 | h<<14
	w = s & 2080895
	if 0 <= u {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(v&-266354561|w<<7) | base.I64_extend_i32_u(int32(uint32(d)>>4))<<32
		return 8
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	x = 15
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(v<<8&532709120|(y|w<<(uint(x)%32))) | base.I64_extend_i32_u(int32(uint32(p)>>3)&x|d<<4)<<32
	return 9
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, N, O, P, Q, h, R, S, T, U, j, f, c, r, V int32
	var W, X, Y, Z, aa, ab, s, ac, t, ad, k, d, ae, u, v, af int32
	var ag, l, ah, ai, g, w, x, e, y, n, z, o, A, B, aj, C int32
	var ak, al, am, an, ao, ap, i, aq, ar, as int32
	var D, E, at, F, au, G, av, H, aw, p, I, J, ax, K, ay int64
	q = 0
	D = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	j = l0
	f = l1
	c = l2
	r = q
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	s = q
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	k = j
	d = r
g:
	ae = m.G1
	u = 0
	if base.B2i32(ae == u)|base.B2i32(s == u) != 0 {
		goto h
	}
	l = k
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = R
	f = U
	c = S
	r = T
	goto c
k:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = v
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	m.StepsLeft = b
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = ab
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+20))
	k = t
	d = ad
	goto g
h:
	v = 0
	m.StepsLeft = b - 1
	af = Fn2830(m, d, v)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto k
	}
	l = af
	goto i
j:
	if l != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if f < 0 {
		goto m
	}
	if g <= f {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ay = *(*int64)(unsafe.Add(a, uint32(aj+f<<3)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
a:
	C = 0
o:
	m.StepsLeft = b
	return C
l:
	C = l
	goto o
m:
	if g <= 0 {
		goto a
	}
	w = g & 3
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(g) < 4 {
		goto p
	}
	e = x
	y = 0
	E = D
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	F = at + E
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	au = *(*int64)(unsafe.Add(a, uint32(e+8)))
	G = au + F
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	av = *(*int64)(unsafe.Add(a, uint32(e+16)))
	H = av + G
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	aw = *(*int64)(unsafe.Add(a, uint32(e+24)))
	p = aw + H
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	n = y + 4
	if g&2147483644 != n {
		e = e + 32
		y = n
		E = p
		goto q
	}
	if w == 0 {
		goto a
	}
	z = n
	I = p
r:
	o = x + z<<3
	A = w
	J = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int64)(unsafe.Add(a, uint32(o)))
	K = ax + J
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	B = A - 1
	if B != 0 {
		o = o + 8
		A = B
		J = K
		goto s
	}
	goto a
p:
	z = 0
	I = D
	goto r
n:
	m.StepsLeft = b
	return 25
}
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa, f int32
	var g, l, n, A, B, C, D, ab, ac, ad, ae, af, ag, ah, s, ai int32
	var aj, E, t, o, u, j, ak, al, k, am, p, an, ao, ap, F, aq int32
	var v, h, w, ar, G, H, as, at, q, au, av, x, r, y, aw, ax int32
	var I, ay, z, az, aA, aB, e, aC, J, K, L, N, aD, aE, aF, aG int32
	var aH, aI, d, aJ, aK, aL int32
	i = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	f = l0
	g = l1
	l = l2
	n = l3
	A = i
	B = i
	C = i
	D = i
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	s = i
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	o = A
	u = B
	j = C
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	v = o
	h = u
	w = D
j:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(s == G) != 0 {
		goto k
	}
	q = v
l:
	au = m.G1
	if au == 0 {
		goto m
	}
	x = f
	r = q
	y = w
n:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(s == 1) != 0 {
		goto o
	}
	z = r
p:
	az = m.G1
	if az == 0 {
		goto q
	}
r:
	e = z
a:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 32
	S = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = T
	g = aa
	l = U
	n = V
	A = X
	B = W
	C = Y
	D = Z
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = N
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 32
	m.StepsLeft = b
	return 0
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	s = ah
	goto f
g:
	aj = m.G0
	E = aj - 16
	m.G0 = E
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	o = 25
	u = base.B2i32(g < t)
	j = E
	goto h
i:
	if u != 0 {
		e = o
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if am <= g {
		e = o
		goto a
	}
	p = 0
	an = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+g))))
	if ao != 0 {
		e = p
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if ap&-3 == 1 {
		e = p
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+64))
	aq = base.B2i32(F == 0)
	if F == 0 {
		e = p
		goto a
	}
	v = p
	h = k
	w = aq
	goto j
k:
	H = 0
	m.StepsLeft = b - 1
	as = Fn2816(m, f, H)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		J = f
		K = v
		L = w
		N = H
		goto b
	}
	q = as
	goto l
m:
	if q != 0 {
		e = q
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+48))
	x = av
	r = j + 12
	y = j + 8
	goto n
o:
	m.StepsLeft = b - 1
	ax = Fn2817(m, h, x, g, r, y)
	a = m.M
	b = m.StepsLeft
	I = 1
	ay = m.G1
	if ay == I {
		J = x
		K = r
		L = y
		N = I
		goto b
	}
	z = ax
	goto p
q:
	if z == 0 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(h)+100)) = 0
	goto r
t:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+100))
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+104))
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	goto u
s:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
}
func Fn2991(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, C, w, h, D, E, F, G, H, i, e, f, I, J, x int32
	var j, K, L, N, O, P, d, k, Q, R, y, l, S, T, U, V int32
	var W, g, X, Y, z, n, Z, aa, ab, ac int32
	var ad, ae, o, af, ag, p, ah, ai, q, aj, A, ak, r int64
	var s, t, u, v float64
	_, _, _, _ = G, O, V, ac
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if c&36 != 0 {
		goto h
	}
	if c&8 != 0 {
		goto i
	}
	if c&18 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		e = c
		f = c
		goto b
	}
	C = m.G0
	w = 16
	h = C - w
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = b - 1
	G = Fn1831(m, D, h+8, E, F)
	a = m.M
	b = m.StepsLeft
	ae = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + w
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	o = ae
	i = H
d:
	if o < 0 {
		d = i
		goto a
	}
	e = i & 65535
	f = i
b:
	if e&36 != 0 {
		goto k
	}
	if e&8 != 0 {
		goto l
	}
	if e&18 == 0 {
		d = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == 0 {
		d = f
		goto a
	}
	J = m.G0
	x = 16
	j = J - x
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = b - 1
	O = Fn1831(m, K, j+8, L, N)
	a = m.M
	b = m.StepsLeft
	ag = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + x
	p = ag
e:
	if 2147483646 < p {
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	d = P
a:
	if d&36 != 0 {
		goto n
	}
	k = d & 65535
	if k&8 != 0 {
		goto o
	}
	if k&18 == 0 {
		g = k
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q == 0 {
		g = k
		goto c
	}
	R = m.G0
	y = 16
	l = R - y
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = b - 1
	V = Fn1831(m, S, l+8, T, U)
	a = m.M
	b = m.StepsLeft
	ai = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + y
	q = ai
f:
	if q < 0 {
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	g = W
c:
	if g&36 != 0 {
		goto q
	}
	if g&8 != 0 {
		goto r
	}
	A = 0
	if g&18 == 0 {
		r = A
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X == 0 {
		r = A
		goto g
	}
	Y = m.G0
	z = 16
	n = Y - z
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = b - 1
	ac = Fn1831(m, Z, n+8, aa, ab)
	a = m.M
	b = m.StepsLeft
	ak = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + z
	r = ak
g:
	m.StepsLeft = b
	return base.I32_wrap_i64(r)
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	o = ad
	i = c
	goto d
i:
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(s, float64(-9.223372036854775e+18)) != 0 {
		goto s
	}
	if base.F64_gt(s, float64(9.223372036854775e+18)) != 0 {
		goto t
	}
	o = base.I64_trunc_sat_f64_s(s)
	i = c
	goto d
s:
	d = c
	goto a
t:
	e = c
	f = c
	goto b
j:
	e = c
	f = c
	goto b
k:
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	p = af
	goto e
l:
	t = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(t, float64(-9.223372036854775e+18)) != 0 {
		d = f
		goto a
	}
	if base.F64_gt(t, float64(9.223372036854775e+18)) == 0 {
		p = base.I64_trunc_sat_f64_s(t)
		goto e
	}
	m.StepsLeft = b
	return 2147483647
m:
	m.StepsLeft = b
	return 2147483647
n:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	q = ah
	goto f
o:
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(u, float64(-9.223372036854775e+18)) != 0 {
		goto u
	}
	if base.F64_gt(u, float64(9.223372036854775e+18)) != 0 {
		g = k
		goto c
	}
	q = base.I64_trunc_sat_f64_s(u)
	goto f
u:
	m.StepsLeft = b
	return -1
p:
	m.StepsLeft = b
	return -1
q:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return base.I32_wrap_i64(aj)
r:
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(v, float64(-9.223372036854775e+18)) != 0 {
		goto v
	}
	if base.F64_gt(v, float64(9.223372036854775e+18)) != 0 {
		goto w
	}
	m.StepsLeft = b
	return base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
v:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b
	return -1
}
func Fn3019(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, b, e, A int32
	var B, C, p, ah, ai, aj, ak, al, am, an, q, ao, r, D, E, f int32
	var s, k, ap, aq, ar, F, t, u, v, as, G, H, at, au, I, av int32
	var aw, J, g, h, w, ax, ay, az, x, l, aA, K, aB, aC, aD, aE int32
	var aF, aG, aH, L, aI, aJ, n, o, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var N, aS, aT, O, aU, aV, aW, aX, aY, aZ, a0, a1, P, a2, a3, a4 int32
	var y, Q, a5, R, z, a6, S, T, U, V, a7, a8, a9, ba, bb, bc int32
	var i, bd, be, bf int32
	j = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	b = l0
	e = l1
	A = j
	B = j
	C = j
	p = j
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	q = j
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	f = A
	s = B
	k = C
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	u = s
	v = p
l:
	as = m.G1
	G = 0
	if base.B2i32(as == G)|base.B2i32(q == G) != 0 {
		goto m
	}
	I = u
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	J = f
p:
	g = J
	h = I
	w = v
b:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	x = g
	l = w
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
t:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	R = k
v:
	z = R
c:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = ab
	e = ag
	A = ac
	B = ad
	C = ae
	p = af
	goto f
d:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = V
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = U
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	m.StepsLeft = c
	return 0
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	q = an
	goto h
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(r))%64)&1125899907104772 != 0 {
		E = 514
		f = r
		s = base.B2i32(r&E != E)
		k = 0
		goto j
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	m.StepsLeft = c
	return D
k:
	if s != 0 {
		goto x
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aq == 1 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = f
		h = ar
		w = p
		goto b
	}
x:
	F = 0
	t = f & 1
	if t != 0 {
		g = f
		h = F
		w = t
		goto b
	}
	u = F
	v = t
	goto l
m:
	H = 1
	m.StepsLeft = c - 1
	at = Fn1670(m, b, H)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == H {
		S = f
		T = u
		U = v
		V = 0
		goto d
	}
	I = at
	goto n
o:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	J = aw
	goto p
q:
	if g&2 == 0 {
		goto y
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if ay == 1 {
		az = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(e))) = az
		m.StepsLeft = c
		return h
	}
y:
	x = base.B2i32(g&16 == 0)
	l = g
	goto r
s:
	if x == 0 {
		goto z
	}
	if l&1 != 0 {
		z = k
		goto c
	}
	goto t
z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l&1024 == 0 {
		z = K
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + aB
	m.StepsLeft = c
	return h
u:
	aD = m.G1
	if aD == 2 {
		goto A
	}
	n = b
	o = 1
B:
	aK = m.G1
	aL = m.G1
	if aL == 2 {
		goto C
	}
	N = 0
D:
	if base.B2i32(aK == 0)|base.B2i32(N == 0) != 0 {
		goto E
	}
	O = o
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = 1
	a5 = m.G1
	if a5 == Q {
		S = x
		T = h
		U = l
		V = Q
		goto d
	}
	R = y
	goto v
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aI
	o = aJ
	goto B
H:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	y = 0
	goto a
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	N = aR
	goto D
E:
	m.StepsLeft = c - 1
	aS = Fn1670(m, n, o)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto H
	}
	O = aS
	goto F
G:
	if O != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(n)+12))
		y = aV
		goto a
	}
	y = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	m.StepsLeft = c
	return h
}
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, P, Q, R, S, T, d, U, V, W, X, Y, k, l, e, w int32
	var D, Z, aa, ab, ac, ad, ae, af, f, ag, g, ah, E, h, n, ai int32
	var aj, F, ak, al, G, c, am, H, an, i, x, ao, I, o, p, q int32
	var ap, aq, J, ar, y, as, r, z, A, at, K, au, av, L, N, O int32
	var aw, ax, B, ay, az, aA, s, t, u, v, aB, aC, aD, aE, aF, aG int32
	var j, aH, aI, aJ int32
	C = 0
	P = m.G1
	if P == 2 {
		goto b
	}
	k = l0
	l = l1
	e = l2
	w = l3
	D = C
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	f = C
e:
	ag = m.G1
	if ag != 0 {
		goto f
	}
	g = base.B2i32(2 <= uint32(k))
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	h = k
	n = l
i:
	ai = m.G1
	if ai|n == 0 {
		c = h >> 1
		goto j
	}
	aj = m.G1
	F = 0
	if base.B2i32(aj == F)|base.B2i32(f == F) != 0 {
		goto k
	}
	G = g
l:
	c = G
j:
	am = m.G1
	if am == 0 {
		goto m
	}
	o = h
	p = n
	q = c
n:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	y = o
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	r = y
	z = p
	A = q
r:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	L = r
	N = z
	O = A
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	B = L
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = U
	l = Y
	e = V
	w = W
	D = X
	goto c
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = v
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
	m.StepsLeft = b
	return 0
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	f = af
	goto e
f:
	g = D
	goto g
h:
	if g != 0 {
		r = k
		z = l
		A = g
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	h = E
	n = base.B2i32(E&1 == 0)
	goto i
k:
	m.StepsLeft = b - 1
	ak = Fn5894(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		s = h
		t = n
		u = g
		v = 0
		goto a
	}
	G = ak
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H&8192 != 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+12)))
	i = an
C:
	if c <= i {
		goto D
	}
	x = i
E:
	ao = *(*int32)(unsafe.Add(a, _consts[33]))
	if w != 0 {
		goto F
	}
	I = 0
G:
	o = I
	p = x
	q = ao
	goto n
B:
	i = int32(uint32(H)>>15) & 127
	goto C
D:
	if c < 0 {
		L = i
		N = c
		O = c
		goto v
	}
	x = c
	goto E
F:
	I = i - x
	goto G
o:
	m.StepsLeft = b - 1
	aq = Fn3082(m, e, q, o, p)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		s = o
		t = p
		u = q
		v = J
		goto a
	}
	y = aq
	goto p
q:
	m.StepsLeft = b
	return y
s:
	K = 1
	m.StepsLeft = b - 1
	Fn8594(m, r, 0, K)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == K {
		s = r
		t = z
		u = A
		v = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	B = ax
	goto x
y:
	m.StepsLeft = b - 1
	Fn3986(m, B, 16864201, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = B
		t = N
		u = O
		v = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3106(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, F, G, H, I, l, J, K, L, c, s, t, N, O, P int32
	var Q, R, S, T, f, U, V, u, n, W, v, g, h, d, w, X int32
	var Y, x, y, o, Z, z, aa, ab, A, ac, ad, ae, af, i, B, j int32
	var k, ag, p, C, ah, D, ai, aj, ak, q, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	e = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	c = l0
	s = e
	t = e
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	f = e
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	g = e
	h = s
	d = t
	w = e
h:
	X = m.G1
	Y = m.G1
	if Y != 0 {
		goto i
	}
	if w != 0 {
		goto b
	}
	if g&2048|c&3 != 0 {
		goto b
	}
	x = base.B2i32(g&16415 != 16389)
j:
	if x != 0 {
		goto k
	}
	y = 1
l:
	o = 0
	Z = m.G1
	if base.B2i32(Z == o)|base.B2i32(f == o) != 0 {
		goto m
	}
	z = o
n:
	if z != 0 {
		goto o
	}
p:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
b:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = J
	s = K
	t = L
	goto d
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = q
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	f = T
	goto f
g:
	V = m.G0
	u = V - 16
	m.G0 = u
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&8192 != 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+12)))
	v = W
x:
	g = n
	h = v
	d = u
	w = base.B2i32(c == 0)
	goto h
w:
	v = int32(uint32(n)>>15) & 127
	goto x
i:
	x = g
	goto j
k:
	y = X
	goto l
m:
	z = y
	goto n
o:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		q = 0
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn3051(m, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	ac = m.G1
	if ac == A {
		q = A
		goto a
	}
	goto r
s:
	if 2 <= h {
		goto y
	}
z:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ae&32 != 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+20)))
	i = af
B:
	B = h<<2 + i
	if uint32(i) < uint32(B-4) {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	goto z
A:
	i = c + 12
	goto B
C:
	j = i
	k = B - 8
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	p = 4
	C = k + p
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	D = j + p
	if uint32(D) < uint32(k) {
		j = D
		k = k - p
		goto E
	}
	goto D
t:
	m.StepsLeft = b - 1
	Fn4096(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		q = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3121(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, O, P, Q, R, S, e, T, U, V, W, X, Y, d, i, w int32
	var x, j, k, Z, aa, ab, ac, ad, ae, af, l, ag, y, z, n, f int32
	var ah, A, ai, aj, b, ak, o, B, al, C, p, q, r, am, D, an int32
	var E, ao, ap, F, G, s, t, u, v, aq, H, ar, as, at, I, J int32
	var K, L, N, au, av, aw, ax, ay, az, g, aA, aB, aC int32
	h = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	d = l0
	i = l1
	w = h
	x = h
	j = h
	k = h
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	l = h
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	n = w
	f = x
h:
	ah = m.G1
	A = 0
	if base.B2i32(ah == A)|base.B2i32(l == A) != 0 {
		goto i
	}
	b = i
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	p = n
	q = j
	r = k
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	s = b
	t = p
	u = q
	v = r
n:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
p:
	as = m.G1
	if as == 0 {
		goto q
	}
a:
	at = m.G1
	if at == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = T
	i = Y
	w = U
	x = V
	j = W
	k = X
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = N
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = L
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 24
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
	l = af
	goto f
g:
	y = m.G0
	z = y - 16
	m.G0 = z
	n = y
	f = z
	goto h
i:
	m.StepsLeft = c - 1
	ai = Fn6087(m, i, 7, 16781400, 3361)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		I = i
		J = n
		K = j
		L = k
		N = 0
		goto b
	}
	b = ai
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	B = o & 8192
	if B != 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+12)))
	C = al
t:
	p = base.B2i32(C <= 0)
	q = o
	r = B
	goto l
s:
	C = int32(uint32(o)>>15) & 127
	goto t
m:
	if p != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&8192 != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	E = an
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	if r != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ap = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = ao
	G = ap
x:
	s = base.B2i32(d == b)
	t = E
	u = G
	v = F
	goto n
u:
	E = int32(uint32(D)>>15) & 127
	goto v
w:
	F = b + 12
	G = int32(uint32(q)>>15) & 127
	goto x
o:
	m.StepsLeft = c - 1
	Fn3122(m, d, t, 0, v, u, s)
	a = m.M
	c = m.StepsLeft
	H = 1
	ar = m.G1
	if ar == H {
		I = s
		J = t
		K = u
		L = v
		N = H
		goto b
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto a
r:
	m.G0 = f + 16
	m.StepsLeft = c
	return d
}
func Fn3170(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, B, aA, aB, aC, j, W, X, aD, aE, aF int32
	var aG, aH, aI, aJ, d, aK, aL, C, Y, aM, D, Z, aN, aO, r, e int32
	var aP, aQ, E, aa, aR, ab, aS, aT, s, aU, ac, k, aV, ad, t, aW int32
	var aX, aY, aZ, a0, f, a1, a2, a3, a4, a5, a6, u, F, G, H, I int32
	var ae, a7, a8, a9, ba, bb, bc, bd, af, be, bf, J, bg, ag, bh, bi int32
	var ah, bj, bk, bl, bm, bn, bo, bp, g, bq, br, bs, ai, bt, K, bu int32
	var c, v, bv, L, l, bw, aj, bx, ak, by, bz, bA, bB, al, w, x int32
	var bC, N, bD, bE, bF, bG, bH, h, bI, bJ, bK, bL, bM, bN, O, P int32
	var Q, y, am, an, bO, bP, bQ, bR, bS, bT, bU, ao, bV, bW, R, ap int32
	var S, T, bX, aq, bY, bZ, ar, b0, b1, b2, b3, b4, b5, b6, i, b7 int32
	var b8, b9, as, ca, at, U, au, cb, n, z, cc, cd, ce, o, p, q int32
	var cf, cg, ch, ci, cj, ck, V, cl, cm, cn int32
	A = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	j = l0
	W = A
	X = A
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	d = A
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	r = W
	e = X
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	k = r
l:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(d == ad) != 0 {
		goto m
	}
	K = j
n:
	bu = m.G1
	if bu == 0 {
		U = K
		au = k
		goto o
	}
	c = K
	v = k
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	l = v
r:
	bw = m.G1
	if l != 0 {
		goto s
	}
	aj = 1
t:
	if aj != 0 {
		goto u
	}
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	w = c
	x = l
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	at = w
B:
	U = at
	au = x
o:
	cb = m.G1
	if cb == 0 {
		goto C
	}
	n = U
	z = au
b:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
E:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = aA
	W = aC
	X = aB
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(V))) = o
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = e
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	m.StepsLeft = b
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	d = aJ
	goto h
i:
	aL = m.G0
	C = 16
	Y = aL - C
	m.G0 = Y
	aM = m.G0
	D = aM - C
	m.G0 = D
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	aN = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aO = Fn8581(m, aN)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + C
	r = base.B2i32(aO != 0)
	e = Y
	goto j
k:
	if r != 0 {
		c = j
		v = r
		goto p
	}
	aQ = m.G0
	E = aQ - 16
	m.G0 = E
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	aR = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn8598(m, aR)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto G
	}
	s = 0
H:
	m.G0 = E + 16
	if s&1 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aU = Fn7938(m, s)
	a = m.M
	b = m.StepsLeft
	ac = aU
J:
	k = ac
	goto l
G:
	aS = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	s = aT
	goto H
I:
	ac = s<<8 | 14
	goto J
m:
	t = 0
	aW = m.G1
	if aW == 2 {
		goto K
	}
	u = j
	F = k
	G = t
	H = t
	I = 1630
	ae = t
L:
	a7 = m.G1
	if a7 == 2 {
		goto M
	}
	af = t
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	J = ae
P:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(af == ag) != 0 {
		goto Q
	}
	ah = u
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		o = j
		p = k
		q = 0
		goto a
	}
	K = ai
	goto n
K:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = a1
	F = a2
	G = a3
	H = a4
	I = a5
	ae = a6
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
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = J
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
	ai = 0
	goto c
M:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	af = bd
	goto N
O:
	m.StepsLeft = b - 1
	bf = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	J = bf
	goto P
Q:
	m.StepsLeft = b - 1
	bh = Fn3836(m, u, F, G, H, I, J)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	ah = bh
	goto R
S:
	ai = ah
	goto c
q:
	if c == 0 {
		n = c
		z = v
		goto b
	}
	if c&3 != 0 {
		n = c
		z = v
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&2048 != 0 {
		n = c
		z = L
		goto b
	}
	l = base.B2i32(L&16415 != 16389)
	goto r
s:
	aj = bw
	goto t
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
V:
	goto v
U:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	ak = 1
	by = m.G1
	if by == ak {
		o = c
		p = l
		q = ak
		goto a
	}
	goto V
w:
	m.StepsLeft = b - 1
	Fn3051(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		o = c
		p = l
		q = 2
		goto a
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	al = e + 4
	w = al
	x = al
	goto z
A:
	N = 0
	bD = m.G1
	if bD == 2 {
		goto W
	}
	O = 1739
	P = w
	Q = 1740
	y = x
	am = N
	an = N
X:
	bO = m.G1
	if bO == 2 {
		goto Y
	}
	ao = N
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
	S = am
	T = an
ab:
	bX = m.G1
	aq = 0
	if base.B2i32(bX == aq)|base.B2i32(ao == aq) != 0 {
		goto ac
	}
	ar = y
ad:
	b0 = m.G1
	if b0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		o = w
		p = x
		q = 3
		goto a
	}
	at = as
	goto B
W:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	O = bI
	P = bJ
	Q = bK
	y = bL
	am = bN
	an = bM
	goto X
af:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 24
	as = 0
	goto d
Y:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ao = bU
	goto Z
aa:
	bW = m.G0
	R = bW - 16
	m.G0 = R
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ap
	S = ap
	T = R
	goto ab
ac:
	m.StepsLeft = b - 1
	bY = Fn4142(m, S, O, P, Q, y)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto af
	}
	ar = bY
	goto ad
ae:
	m.G0 = T + 16
	as = ar
	goto d
C:
	m.G0 = e + 16
	m.StepsLeft = b
	return U
D:
	m.StepsLeft = b - 1
	Fn4096(m, n)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		o = n
		p = z
		q = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, L, N, O, P, Q, g, R, S, T, U, V, A, d, j, B int32
	var v, W, X, Y, Z, aa, ab, ac, h, ad, C, ae, D, af, k, e int32
	var ag, E, ah, ai, c, aj, F, ak, al, G, l, w, am, H, an, ao int32
	var I, n, o, ap, J, x, aq, ar, as, y, at, f, z, au, av, aw int32
	var ax, K, ay, p, q, r, s, t, az, aA, aB, aC, aD, aE, i, aF int32
	var aG, aH int32
	u = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	A = l0
	d = l1
	j = l2
	B = u
	v = u
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	h = u
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	k = A
	e = B
g:
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(h == E) != 0 {
		goto h
	}
	c = k
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	l = d
	w = v
k:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	n = l
	o = w
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	x = e
q:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	y = c
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	f = y
	z = x
u:
	au = m.G1
	if au == 0 {
		goto v
	}
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
	K = f
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = R
	d = V
	j = S
	B = T
	v = U
	goto c
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = t
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
	m.StepsLeft = b
	return 0
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	h = ac
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 != 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	D = ae
B:
	af = *(*int32)(unsafe.Add(a, _consts[33]))
	k = af
	e = D
	goto g
A:
	D = int32(uint32(C)>>15) & 127
	goto B
h:
	m.StepsLeft = b - 1
	ah = Fn3056(m, k, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = k
		q = d
		r = e
		s = v
		t = 0
		goto a
	}
	c = ah
	goto i
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ak = base.B2i32(F&32 == 0)
	if F&32 == 0 {
		goto C
	}
	G = d + 12
D:
	l = G
	w = ak
	goto k
C:
	al = *(*int32)(unsafe.Add(a, uint32(d+20)))
	G = al
	goto D
l:
	m.StepsLeft = b - 1
	Fn3060(m, c, 0, e, l, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	an = m.G1
	if an == H {
		p = c
		q = l
		r = e
		s = w
		t = H
		goto a
	}
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	n = I
	o = base.B2i32(I&8192 == 0)
	goto o
p:
	if o != 0 {
		f = c
		z = e
		goto u
	}
	J = e << 15
	*(*int32)(unsafe.Add(a, uint32(c))) = J | n&-4161537
	x = J
	goto q
r:
	m.StepsLeft = b - 1
	ar = Fn3229(m, c, c, j)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		p = c
		q = n
		r = x
		s = o
		t = 2
		goto a
	}
	y = ar
	goto s
t:
	m.StepsLeft = b
	return y
v:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = z
	goto w
x:
	m.StepsLeft = b - 1
	aw = Fn3229(m, f, f, j)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = f
		q = n
		r = z
		s = o
		t = 3
		goto a
	}
	K = aw
	goto y
z:
	m.StepsLeft = b
	return K
}
func Fn3257(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, P, Q, R, S, T, h, U, V, W, X, b, u, v, w, Y int32
	var Z, aa, ab, ac, ad, ae, n, af, o, ag, x, y, f, ah, i, j int32
	var d, ai, z, aj, ak, e, al, am, an, p, ao, ap, q, A, B, C int32
	var aq, D, ar, as, at, au, av, E, aw, ax, r, F, ay, az, aA, aB int32
	var aC, aD, aE, G, aF, aG, k, aH, s, t, aI, H, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, I, aR, aS, aT, J, aU, aV, K, L, N, O, aW int32
	var aX, aY, aZ, a0, a1, l, a2, a3, a4 int32
	g = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	b = l0
	u = g
	v = g
	w = g
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	n = g
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	i = u
	j = v
	d = w
j:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(n == z) != 0 {
		goto k
	}
	e = i
l:
	al = m.G1
	if al == 0 {
		goto m
	}
	B = b
	C = j
n:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = U
	u = X
	v = V
	w = W
	goto f
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = O
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	m.StepsLeft = c
	return 0
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ae
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&16384 == 0 {
		goto r
	}
	x = int32(uint32(o)>>15) & 511
s:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	f = b + 4
a:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	i = int32(uint32(o)>>13) & 1
	j = ah
	d = x
	goto j
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	x = ag
	goto s
c:
	switch b {
	case 0:
		f = 18723716
		goto a
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	if b&1 != 0 {
		goto v
	}
	y = 18725212
w:
	f = y
	goto a
u:
	f = 18723712
	goto a
t:
	f = 18723708
	goto a
v:
	y = 18723644
	goto w
k:
	m.StepsLeft = c - 1
	aj = Fn3245(m, j, d, i)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		K = b
		L = i
		N = j
		O = 0
		goto b
	}
	e = aj
	goto l
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if am&64 != 0 {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+16)))
	p = an
y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ao&64 != 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+16)))
	q = ap
A:
	if uint32(d) < 1073741824 {
		goto B
	}
	B = q
	C = p
	goto n
x:
	p = e + 12
	goto y
z:
	q = b + 12
	goto A
B:
	if d == 0 {
		goto d
	}
	A = d << 2
	if A == 0 {
		goto d
	}
	base.MemoryCopy(m, p, q, A)
d:
	m.StepsLeft = c
	return e
o:
	D = 0
	ar = m.G1
	if ar == 2 {
		goto C
	}
	r = 4
	F = D
D:
	ay = m.G1
	if ay == 2 {
		goto E
	}
	G = D
F:
	aF = m.G1
	if aF == 0 {
		goto G
	}
	s = r
	t = F
H:
	aI = m.G1
	H = 0
	if base.B2i32(aI == H)|base.B2i32(G == H) != 0 {
		goto I
	}
J:
	aK = m.G1
	if aK == 0 {
		goto K
	}
L:
	J = 1
	aU = m.G1
	if aU == J {
		K = B
		L = e
		N = C
		O = J
		goto b
	}
	goto p
C:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)+4))
	r = aw
	F = ax
	goto D
M:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	goto L
E:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto F
G:
	aG = m.G0
	k = aG - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	s = aH
	t = k
	goto H
I:
	m.StepsLeft = c - 1
	Fn3986(m, s, 16958485, t)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto M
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
func Fn3410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ba, bb, bc, bd, be, u, bf, bg, bh, bi, bj, e, k, ak, O int32
	var B, bk, bl, bm, bn, bo, bp, bq, f, br, bs, C, bt, al, P, bu int32
	var bv, c, bw, g, bx, D, by, bz, bA, bB, bC, Q, bD, bE, bF, h int32
	var R, S, bG, bH, bI, bJ, bK, bL, bM, T, bN, am, bO, bP, i, bQ int32
	var U, bR, V, an, ao, ap, aq, ar, as, at, au, E, av, bS, W, bT int32
	var bU, aw, bV, bW, ax, ay, az, aA, bX, bY, bZ, b0, b1, b2, X, b3 int32
	var b4, b5, aB, aC, b6, l, b7, b8, aD, b9, ca, v, cb, aE, aF, aG int32
	var Y, cc, Z, cd, ce, cf, cg, ch, aa, ci, cj, ck, w, aH, aI, cl int32
	var cm, cn, co, cp, cq, cr, aJ, cs, ct, cu, ab, ac, cv, aK, aL, cw int32
	var cx, aM, cy, cz, cA, cB, cC, cD, cE, ad, cF, cG, cH, aN, cI, F int32
	var cJ, aO, aP, G, cK, aQ, cL, cM, cN, cO, cP, H, cQ, cR, cS, cT int32
	var I, j, J, aR, cU, cV, cW, cX, cY, cZ, c0, ae, c1, c2, aS, x int32
	var c3, aT, c4, c5, c6, c7, af, c8, c9, aU, ag, da, db, aV, dc, dd int32
	var aW, aX, aY, de, df, dg, dh, di, dj, K, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, aZ, dw, dx, n, a0, dy, y, a1, L, a2 int32
	var a3, a4, dz, dA, d, N, dB, dC, a5, dD, ah, ai, dE, aj, a6, dF int32
	var a7, a8, dG, dH, dI, dJ, dK, dL, dM, dN, dO, o, p, q, r, s int32
	var t, dP, dQ, dR, dS, dT, dU, z, dV, dW, dX int32
	var a9 int64
	_ = db
	A = 0
	ba = m.G1
	if ba == 2 {
		goto l
	}
	e = l0
	k = l1
	ak = A
	O = A
	B = A
m:
	bk = m.G1
	if bk == 2 {
		goto n
	}
	f = A
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	C = ak
q:
	bt = m.G1
	al = 0
	if base.B2i32(bt == al)|base.B2i32(f == al) != 0 {
		goto r
	}
	c = C
s:
	bw = m.G1
	if bw != 0 {
		goto t
	}
	g = c + 32
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	l = B
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
y:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	v = k
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	Y = v
C:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	F = Y
E:
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	G = e
G:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	dO = m.G1
	if dO == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bf
	k = bj
	ak = bg
	O = bh
	B = bi
	goto m
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = t
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = s
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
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
	f = bq
	goto o
p:
	bs = *(*int32)(unsafe.Add(a, _consts[34]))
	C = bs
	goto q
r:
	P = 0
	m.StepsLeft = b - 1
	bu = Fn3398(m, 2, C, P, P)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		o = e
		p = k
		q = C
		r = O
		s = B
		t = P
		goto a
	}
	c = bu
	goto s
t:
	g = O
	goto u
v:
	D = 0
	by = m.G1
	if by == 2 {
		goto M
	}
	h = D
	R = D
	S = D
N:
	bG = m.G1
	if bG == 2 {
		goto O
	}
	T = D
P:
	bN = m.G1
	am = 0
	if base.B2i32(bN == am)|base.B2i32(T == am) != 0 {
		goto Q
	}
	i = S
R:
	bQ = m.G1
	if bQ == 0 {
		goto S
	}
	U = R
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	E = h
	av = U
V:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(T == 1) != 0 {
		goto W
	}
	aw = E
X:
	bV = m.G1
	if bV == 0 {
		goto Y
	}
c:
	bW = m.G1
	if bW == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = 1
	b6 = m.G1
	if b6 == aC {
		o = e
		p = k
		q = c
		r = g
		s = B
		t = aC
		goto a
	}
	l = aB
	goto w
M:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	h = bD
	R = bE
	S = bF
	goto N
e:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aA
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = az
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	aB = 0
	goto d
O:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	T = bM
	goto P
Q:
	m.StepsLeft = b - 1
	bO = Fn4585(m, 16)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ax = h
		ay = R
		az = S
		aA = 0
		goto e
	}
	i = bO
	goto R
S:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(i))) = a9
	U = base.B2i32(h <= 0)
	goto T
U:
	if U != 0 {
		goto c
	}
	V = 2
	an = 3
	ao = int32(uint32(h) >> (uint(an) % 32))
	ap = ao | int32(uint32(int32(uint32(h)>>(uint(V)%32))|h|ao)>>(uint(V)%32))
	aq = 4
	ar = ap | int32(uint32(ap)>>(uint(aq)%32))
	as = ar | int32(uint32(ar)>>8)
	at = int32(uint32(as) >> 16)
	au = (as|at)<<(uint(V)%32) + aq
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	E = au << (uint(an) % 32)
	av = at
	goto V
W:
	W = 1
	m.StepsLeft = b - 1
	bT = Fn4468(m, W, E)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == W {
		ax = E
		ay = av
		az = i
		aA = W
		goto e
	}
	aw = bT
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aw
	goto c
Z:
	aB = i
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	goto y
z:
	aD = 1
	m.StepsLeft = b - 1
	b9 = Fn3396(m, c, k, aD)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == aD {
		o = e
		p = k
		q = c
		r = g
		s = l
		t = 2
		goto a
	}
	v = b9
	goto A
B:
	switch v {
	case 0, 10:
		aG = v
		goto aa
	default:
	}
	aE = 68
	aF = *(*int32)(unsafe.Add(a, uint32(v+aE)))
	*(*int32)(unsafe.Add(a, uint32(c+aE))) = aF
	aG = aF
aa:
	Y = aG
	goto C
D:
	Z = 0
	cd = m.G1
	if cd == 2 {
		goto ab
	}
	w = e
	aH = Z
	aI = Z
ac:
	cl = m.G1
	if cl == 2 {
		goto ad
	}
	aJ = Z
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	ab = aH
	ac = aI
ag:
	cv = m.G1
	aK = 0
	if base.B2i32(cv == aK)|base.B2i32(aJ == aK) != 0 {
		goto ah
	}
	aM = w
ai:
	cy = m.G1
	if cy == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		o = e
		p = Y
		q = c
		r = g
		s = l
		t = 3
		goto a
	}
	F = aN
	goto E
ab:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aa)))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	w = ci
	aH = ck
	aI = cj
	goto ac
ak:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aL
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	aN = 0
	goto f
ad:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aJ = cr
	goto ae
af:
	m.StepsLeft = b - 1
	ct = Fn9833(m, w)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, _consts[35]))
	ab = ct
	ac = cu
	goto ag
ah:
	aL = 0
	m.StepsLeft = b - 1
	cw = Fn7931(m, w, ab, ac, aL)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ak
	}
	aM = cw
	goto ai
aj:
	aN = aM
	goto f
F:
	aO = *(*int32)(unsafe.Add(a, _consts[36]))
	if aO != 0 {
		goto al
	}
	aP = c
am:
	G = aP
	goto G
al:
	aP = aO
	goto am
H:
	aQ = 0
	cL = m.G1
	if cL == 2 {
		goto an
	}
	I = G
	j = F
	J = c
	aR = aQ
ao:
	cU = m.G1
	if cU == 2 {
		goto ap
	}
	ae = aQ
aq:
	c1 = m.G1
	if c1 == 0 {
		goto ar
	}
	x = aR
as:
	c3 = m.G1
	aT = 0
	if base.B2i32(c3 == aT)|base.B2i32(ae == aT) != 0 {
		goto at
	}
au:
	c5 = m.G1
	if c5 == 0 {
		goto av
	}
	af = J
aw:
	c8 = m.G1
	if c8 == 0 {
		goto ax
	}
	ag = j
ay:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ae == 1) != 0 {
		goto az
	}
g:
	dd = m.G1
	if dd == 0 {
		goto aA
	}
h:
	dn = m.G1
	if dn == 1 {
		o = G
		p = F
		q = c
		r = g
		s = l
		t = 4
		goto a
	}
	goto I
an:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	cR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cQ
	j = cR
	J = cS
	aR = cT
	goto ao
i:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aY
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(K))) = I
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = x
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	goto h
ap:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ae = c0
	goto aq
ar:
	c2 = m.G0
	aS = c2 - 16
	m.G0 = aS
	x = aS
	goto as
at:
	m.StepsLeft = b - 1
	Fn8516(m, I, j, J)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aW = j
		aX = J
		aY = 0
		goto i
	}
	goto au
av:
	c6 = *(*int32)(unsafe.Add(a, _consts[37]))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+200))))
	af = base.B2i32(c7&1 == 0)
	goto aw
ax:
	if af != 0 {
		goto g
	}
	if j&1 != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	c9 = Fn7938(m, j)
	a = m.M
	b = m.StepsLeft
	aU = c9
aC:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aU
	ag = x + 12
	goto ay
aB:
	aU = j<<8 | 14
	goto aC
az:
	m.StepsLeft = b - 1
	db = Fn8679(m, I, 2929, ag)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dc = m.G1
	if dc == aV {
		aW = ag
		aX = af
		aY = aV
		goto i
	}
	goto g
aA:
	m.G0 = x + 16
	goto h
J:
	dp = m.G1
	if dp == 2 {
		goto aD
	}
	aZ = 0
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
aG:
	dF = m.G1
	a7 = 0
	if base.B2i32(dF == a7)|base.B2i32(aZ == a7) != 0 {
		goto aH
	}
aI:
	dH = m.G1
	if dH == 0 {
		goto aJ
	}
j:
	dN = m.G1
	if dN == 1 {
		o = G
		p = F
		q = c
		r = g
		s = l
		t = 5
		goto a
	}
	goto K
aK:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a8
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	goto j
aD:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aZ = dv
	goto aE
aF:
	dx = m.G0
	n = dx - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&30 != 2 {
		goto k
	}
	if a0&4096 != 0 {
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	y = dy
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = y | 4096
	if a1 == y {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == L {
		goto aM
	}
	a2 = L
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if y != L {
		y = L
		goto aL
	}
k:
	a3 = *(*int32)(unsafe.Add(a, _consts[38]))
	if a3 == 0 {
		goto aO
	}
	d = a3
aP:
	N = *(*int32)(unsafe.Add(a, uint32(d+132)))
	dB = *(*int32)(unsafe.Add(a, uint32(d+136)))
	if N != dB {
		goto aQ
	}
	a5 = d + 128
	dD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if N != 0 {
		goto aR
	}
	ah = 64
aS:
	m.StepsLeft = b - 1
	ai = Fn9844(m, dD, ah<<2)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d+136))) = ah
	*(*int32)(unsafe.Add(a, uint32(a5))) = ai
	dE = *(*int32)(unsafe.Add(a, uint32(d+132)))
	aj = dE
	a6 = ai
aT:
	*(*int32)(unsafe.Add(a, uint32(d+132))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(a6+aj<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 8
b:
	m.G0 = n + 16
	goto j
aM:
	a2 = a1
	goto aN
aO:
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a4
	dz = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+12)))
	d = dA
	goto aP
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(d+128)))
	aj = N
	a6 = dC
	goto aT
aR:
	ah = N << 1
	goto aS
aH:
	a8 = 0
	m.StepsLeft = b - 1
	Fn4006(m, 16778800, a8)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aK
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b
	return c
}
func Fn3504(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, aX, aY, aZ, a0, a1, am, a2, a3, c, an, a4, a5, a6, a7, a8 int32
	var a9, ba, i, bb, O, bc, bd, ao, ap, aq, P, be, ar, as, bf, bg int32
	var bh, bi, bj, bk, bl, d, bm, bn, bo, bp, bq, br, bs, Q, bt, at int32
	var bu, au, R, S, bv, T, bw, av, bx, by, v, bz, U, bA, aw, j int32
	var bB, bC, ax, bD, ay, bE, az, aA, bF, bG, bH, bI, bJ, aB, bK, bL int32
	var bM, bN, bO, k, bP, V, bQ, f, aC, bR, bS, l, bT, bU, bV, aD int32
	var bW, W, bX, w, bY, aE, bZ, b0, b1, b2, b3, b4, b5, e, b6, b7 int32
	var b8, b9, ca, cb, cc, X, cd, aF, ce, aG, Y, Z, cf, aa, cg, aH int32
	var ch, ci, x, cj, ab, ck, aI, n, cl, cm, aJ, cn, aK, co, aL, aM int32
	var cp, cq, cr, cs, ct, aN, cu, cv, cw, cx, cy, o, cz, ac, cA, y int32
	var cB, cC, cD, z, A, cE, cF, cG, cH, cI, cJ, B, cK, cL, q, ad int32
	var cM, cN, cO, cP, cQ, cR, cS, r, cT, aO, cU, cV, aP, cW, cX, C int32
	var cY, aQ, cZ, ae, c0, c1, c2, af, c3, D, c4, c5, c6, c7, aR, c8 int32
	var E, F, c9, da, db, dc, dd, de, G, df, dg, dh, ag, di, ah, dj int32
	var p, H, dk, dl, ai, dm, aS, dn, do, aT, dp, s, t, u, dq, dr int32
	var ds, dt, du, dv, aU, dw, dx, dy int32
	var dz, dA, aV, dB, dC, I, aj, dD, g, dE, h, aW, J, K, dF, ak float64
	var L, N float64
	al = 0
	aX = m.G1
	if aX == 2 {
		goto n
	}
	c = l0
	an = al
o:
	a4 = m.G1
	if a4 == 2 {
		goto p
	}
	i = al
q:
	bb = m.G1
	if bb != 0 {
		goto r
	}
	O = c & 1
s:
	bc = m.G1
	if O|bc == 0 {
		goto t
	}
	P = O
u:
	be = m.G1
	ar = 0
	if base.B2i32(be == ar)|base.B2i32(i == ar) != 0 {
		goto v
	}
	V = c
w:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	f = V
	aC = P
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	l = aC
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
C:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	W = f
E:
	bX = m.G1
	if bX == 0 {
		goto F
	}
	w = W
G:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	ac = w
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	y = ac
K:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	z = y
	A = l
M:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ah = z
O:
	dj = m.G1
	if dj == 0 {
		goto P
	}
	p = ah
	H = A
g:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	ai = H
R:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
	aT = p
T:
	dp = m.G1
	if dp == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c = a2
	an = a3
	goto o
c:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = u
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = s
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = t
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 8
	m.StepsLeft = b
	return 0
p:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto q
r:
	O = an
	goto s
t:
	bd = base.B2i32(c == 0)
	if c == 0 {
		p = c
		H = bd
		goto g
	}
	ao = c & 2
	if ao != 0 {
		p = c
		H = ao
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = base.B2i32(ap&31 != 10)
	if ap&31 != 10 {
		f = c
		aC = aq
		goto y
	}
	P = aq
	goto u
v:
	as = 0
	bf = m.G1
	if bf == 2 {
		goto V
	}
	d = c
W:
	bm = m.G1
	if bm == 2 {
		goto X
	}
	Q = as
Y:
	bt = m.G1
	if bt != 0 {
		goto Z
	}
	at = d & 1
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
ac:
	bw = m.G1
	av = 0
	if base.B2i32(bw == av)|base.B2i32(Q == av) != 0 {
		goto ad
	}
	v = d
ae:
	bz = m.G1
	if bz == 0 {
		goto af
	}
	U = v
ag:
	bA = m.G1
	if bA == 0 {
		goto ah
	}
	j = U
d:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(Q == 1) != 0 {
		goto ai
	}
	ay = j
aj:
	bE = m.G1
	if bE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bP = m.G1
	if bP == 1 {
		s = c
		t = P
		u = 0
		goto c
	}
	V = k
	goto w
V:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	d = bl
	goto W
k:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aA
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + aB
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = az
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aB
	k = 0
	goto a
X:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Q = bs
	goto Y
Z:
	at = as
	goto aa
ab:
	if at == 0 {
		goto al
	}
	R = int32(uint32(d) >> 31)
am:
	if R != 0 {
		j = R
		goto d
	}
	k = 1
	goto a
h:
	goto ac
an:
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if S&1 != 0 {
		goto ao
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	T = base.B2i32(bv&32 == 0)
ap:
	if T != 0 {
		j = T
		goto d
	}
	k = 1
	goto a
aq:
	R = base.B2i32(au&8192 == 0)
	goto am
al:
	if d == 0 {
		goto h
	}
	if d&2 != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	switch au&31 - 4 {
	case 0:
		U = d
		goto ag
	default:
		goto h
	case 6:
		goto aq
	case 11:
		goto an
	}
ao:
	T = int32(uint32(S) >> 31)
	goto ap
ad:
	m.StepsLeft = b - 1
	bx = Fn5874(m, d)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		az = d
		aA = 0
		goto k
	}
	v = bx
	goto ae
af:
	if v != 0 {
		j = v
		goto d
	}
	k = 1
	goto a
ah:
	dz = *(*float64)(unsafe.Add(a, uint32(U+12)))
	aw = base.F64_lt(dz, float64(0))
	if aw != 0 {
		j = aw
		goto d
	}
	k = 1
	goto a
ai:
	m.StepsLeft = b - 1
	bC = Fn5881(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	ax = 1
	bD = m.G1
	if bD == ax {
		az = j
		aA = ax
		goto k
	}
	ay = bC
	goto aj
ak:
	k = ay
	goto a
x:
	m.StepsLeft = b
	return V
z:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	l = bS&31 - 4
	goto A
B:
	switch l {
	case 0:
	default:
		p = f
		H = l
		goto g
	case 10:
		y = f
		goto K
	case 11:
		w = f
		goto G
	}
	goto C
D:
	m.StepsLeft = b - 1
	bV = Fn3510(m, f)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bW = m.G1
	if bW == aD {
		s = f
		t = l
		u = aD
		goto c
	}
	W = bV
	goto E
F:
	m.StepsLeft = b
	return W
H:
	aE = 0
	bZ = m.G1
	if bZ == 2 {
		goto ar
	}
	e = w
as:
	b6 = m.G1
	if b6 == 2 {
		goto at
	}
	X = aE
au:
	cd = m.G1
	if cd != 0 {
		goto av
	}
	aF = e & 1
aw:
	ce = m.G1
	if ce == 0 {
		goto ax
	}
ay:
	cg = m.G1
	aH = 0
	if base.B2i32(cg == aH)|base.B2i32(X == aH) != 0 {
		goto az
	}
	x = e
aA:
	cj = m.G1
	if cj == 0 {
		goto aB
	}
	ab = x
aC:
	ck = m.G1
	if ck == 0 {
		goto aD
	}
	n = ab
e:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(X == 1) != 0 {
		goto aE
	}
	aK = n
aF:
	co = m.G1
	if co == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cz = m.G1
	if cz == 1 {
		s = w
		t = l
		u = 2
		goto c
	}
	ac = o
	goto I
ar:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	e = b5
	goto as
l:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aM
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aN
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aL
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aN
	o = 0
	goto b
at:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	X = cc
	goto au
av:
	aF = aE
	goto aw
ax:
	if aF == 0 {
		goto aH
	}
	Y = int32(uint32(e) >> 31)
aI:
	if Y != 0 {
		n = Y
		goto e
	}
	o = 1
	goto b
i:
	goto ay
aJ:
	Z = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Z&1 != 0 {
		goto aK
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	aa = base.B2i32(cf&32 == 0)
aL:
	if aa != 0 {
		n = aa
		goto e
	}
	o = 1
	goto b
aM:
	Y = base.B2i32(aG&8192 == 0)
	goto aI
aH:
	if e == 0 {
		goto i
	}
	if e&2 != 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aG&31 - 4 {
	case 0:
		ab = e
		goto aC
	default:
		goto i
	case 6:
		goto aM
	case 11:
		goto aJ
	}
aK:
	aa = int32(uint32(Z) >> 31)
	goto aL
az:
	m.StepsLeft = b - 1
	ch = Fn5874(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aL = e
		aM = 0
		goto l
	}
	x = ch
	goto aA
aB:
	if x != 0 {
		n = x
		goto e
	}
	o = 1
	goto b
aD:
	dA = *(*float64)(unsafe.Add(a, uint32(ab+12)))
	aI = base.F64_lt(dA, float64(0))
	if aI != 0 {
		n = aI
		goto e
	}
	o = 1
	goto b
aE:
	m.StepsLeft = b - 1
	cm = Fn5881(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cn = m.G1
	if cn == aJ {
		aL = n
		aM = aJ
		goto l
	}
	aK = cm
	goto aF
aG:
	o = aK
	goto b
J:
	m.StepsLeft = b
	return ac
L:
	cC = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cD = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = cD
	A = cC
	goto M
N:
	aV = float64(0)
	cF = m.G1
	if cF == 2 {
		goto aN
	}
	q = A
	ad = z
	I = aV
	aj = aV
aO:
	cM = m.G1
	if cM == 2 {
		goto aP
	}
	r = 0
aQ:
	cT = m.G1
	aO = 0
	if base.B2i32(cT == aO)|base.B2i32(r == aO) != 0 {
		goto aR
	}
	g = aj
aS:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(r == 1) != 0 {
		goto aT
	}
	h = I
aU:
	cX = m.G1
	if cX != 0 {
		goto aV
	}
	C = base.F64_ne(g, float64(0))
aW:
	cY = m.G1
	if cY == 0 {
		goto aX
	}
	ae = C
	J = h
aY:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(r == 2) != 0 {
		goto aZ
	}
	af = ae
a0:
	c3 = m.G1
	if c3 == 0 {
		goto a1
	}
	D = af
	K = J
m:
	c4 = m.G1
	if c4 == 0 {
		goto a2
	}
	ak = K
a3:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(r == 3) != 0 {
		goto a4
	}
	aR = D
a5:
	c8 = m.G1
	if c8 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	di = m.G1
	if di == 1 {
		s = z
		t = A
		u = 3
		goto c
	}
	ah = ag
	goto O
aN:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	dB = *(*float64)(unsafe.Add(a, uint32(B)+8))
	dC = *(*float64)(unsafe.Add(a, uint32(B)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	q = cK
	ad = cL
	I = dB
	aj = dC
	goto aO
f:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = F
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	*(*float64)(unsafe.Add(a, uint32(G)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = N
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 24
	ag = 0
	goto j
aP:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	r = cS
	goto aQ
aR:
	m.StepsLeft = b - 1
	dD = Fn6110(m, ad)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		E = q
		L = I
		N = aj
		F = 0
		goto f
	}
	g = dD
	goto aS
aT:
	m.StepsLeft = b - 1
	dE = Fn6110(m, q)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cW = m.G1
	if cW == aP {
		E = q
		L = I
		N = g
		F = aP
		goto f
	}
	h = dE
	goto aU
aV:
	C = q
	goto aW
aX:
	if C != 0 {
		D = C
		K = h
		goto m
	}
	aQ = base.F64_ne(h, float64(0))
	if aQ != 0 {
		D = aQ
		K = h
		goto m
	}
	cZ = base.B2i32(base.I64_reinterpret_f64(g) < 0)
	if base.I64_reinterpret_f64(g) < 0 {
		goto a7
	}
	aW = h
a8:
	ae = cZ
	J = aW
	goto aY
a7:
	aW = base.F64_copysign(float64(3.141592653589793), h)
	goto a8
aZ:
	m.StepsLeft = b - 1
	c1 = Fn5881(m, J)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		E = ae
		L = J
		N = g
		F = 2
		goto f
	}
	af = c1
	goto a0
a1:
	ag = af
	goto j
a2:
	m.StepsLeft = b - 1
	dF = Fn9759(m, K, g)
	a = m.M
	b = m.StepsLeft
	ak = dF
	goto a3
a4:
	m.StepsLeft = b - 1
	c6 = Fn5881(m, ak)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		E = D
		L = ak
		N = g
		F = 3
		goto f
	}
	aR = c6
	goto a5
a6:
	ag = aR
	goto j
P:
	m.StepsLeft = b
	return ah
Q:
	dl = *(*int32)(unsafe.Add(a, _consts[39]))
	ai = dl
	goto R
S:
	aS = 0
	m.StepsLeft = b - 1
	dn = Fn8618(m, p, ai, aS, aS)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		s = p
		t = ai
		u = 4
		goto c
	}
	aT = dn
	goto T
U:
	m.StepsLeft = b
	return aT
}
func Fn3514(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ao, ap, aq, ar, as, i, at, au, av, aw, ax, f, P, d, Q int32
	var R, ay, az, aA, aB, aC, aD, aE, j, aF, aG, C, aH, S, o, p int32
	var D, aI, T, E, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT int32
	var F, q, r, s, U, V, aU, aV, aW, aX, aY, aZ, a0, G, a1, a2 int32
	var H, W, a3, a4, a5, t, u, I, a6, X, Y, a7, a8, e, a9, ba int32
	var Z, v, w, J, bb, aa, ab, ac, bc, ad, ae, af, ag, bd, ah, be int32
	var bf, ai, aj, ak, al, bg, bh, bi, bj, bk, bl, h, bm, bn, bo, am int32
	var bp, c, bq, k, br, bs, an, bt, bu, x, bv, K, L, bw, bx, N int32
	var by, O, bz, bA, bB, bC, bD, y, z, A, B, bE, bF, bG, bH, bI int32
	var bJ, l, bK, bL, bM int32
	n = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	f = l0
	P = n
	d = 1
	Q = n
	R = n
i:
	ay = m.G1
	if ay == 2 {
		goto j
	}
	j = n
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	o = P
	p = Q
	D = R
m:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(j == T) != 0 {
		goto n
	}
	c = o
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	k = p
q:
	br = m.G1
	if br == 0 {
		goto r
	}
s:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
c:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	x = d
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	L = x
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	N = L
e:
	by = m.G1
	if by != 0 {
		goto A
	}
	O = base.B2i32(c == 0)
B:
	bz = m.G1
	if bz == 0 {
		goto C
	}
D:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
a:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = ax
	P = au
	d = at
	Q = av
	R = aw
	goto i
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = B
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	m.StepsLeft = b
	return 0
j:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	j = aE
	goto k
l:
	aG = m.G0
	C = aG - 16
	m.G0 = C
	aH = *(*int32)(unsafe.Add(a, _consts[40]))
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = S
	o = aH
	p = S
	D = C
	goto m
n:
	E = 0
	aJ = m.G1
	if aJ == 2 {
		goto G
	}
	F = p
	q = o
	r = 14
	s = 20
	U = E
	V = E
H:
	aU = m.G1
	if aU == 2 {
		goto I
	}
	G = E
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	t = F
	u = U
	I = V
L:
	a6 = m.G1
	X = 0
	if base.B2i32(a6 == X)|base.B2i32(G == X) != 0 {
		goto M
	}
	e = t
N:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if e&3 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&31 != 26 {
		goto d
	}
	if v&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v & -131078
	ab = v
	ac = Z
P:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	ad = ab
	ae = ac
	af = base.B2i32(bc&64 == 0)
Q:
	if af != 0 {
		goto R
	}
	ag = 1
S:
	if ag != 0 {
		goto T
	}
U:
	bf = m.G1
	if bf == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bp = m.G1
	if bp == 1 {
		y = o
		z = d
		A = p
		B = 0
		goto b
	}
	c = am
	goto o
G:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = aO
	q = aT
	r = aP
	s = aQ
	U = aR
	V = aS
	goto H
g:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = al
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	am = 0
	goto f
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	G = a0
	goto J
K:
	a2 = m.G0
	H = a2 - 16
	m.G0 = H
	W = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(F+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+W)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+328)))
	t = a5
	u = H
	I = H + W
	goto L
M:
	Y = 1
	m.StepsLeft = b - 1
	a7 = Fn4453(m, t, q, r, Y, s, I)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == Y {
		ai = t
		aj = r
		ak = s
		al = 0
		goto g
	}
	e = a7
	goto N
O:
	ad = r
	ae = s
	af = q
	goto Q
d:
	w = int32(uint32(Z-12) >> 2)
	J = 127
	bb = base.B2i32(uint32(w) < uint32(J))
	if uint32(w) < uint32(J) {
		goto W
	}
	aa = J
X:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aa<<19 | 1610612736
	ab = bb
	ac = w
	goto P
W:
	aa = w
	goto X
R:
	ag = a9
	goto S
T:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(G == 1) != 0 {
		goto Y
	}
Z:
	goto U
Y:
	m.StepsLeft = b - 1
	Fn4454(m, e)
	a = m.M
	b = m.StepsLeft
	ah = 1
	be = m.G1
	if be == ah {
		ai = e
		aj = ad
		ak = ae
		al = ah
		goto g
	}
	goto Z
V:
	m.G0 = u + 16
	am = e
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	k = base.B2i32(d == 0)
	goto q
r:
	if k != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn4460(m, c, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bt = m.G1
	if bt == an {
		y = c
		z = d
		A = k
		B = an
		goto b
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	x = base.B2i32(f == 0)
	goto v
w:
	if x != 0 {
		N = x
		goto e
	}
	K = f & 3
	if K != 0 {
		N = K
		goto e
	}
	L = K
	goto x
y:
	m.StepsLeft = b - 1
	Fn4460(m, c, f)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		y = c
		z = L
		A = k
		B = 2
		goto b
	}
	goto z
A:
	O = N
	goto B
C:
	if O != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bA&8 != 0 {
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn8424(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		y = c
		z = O
		A = k
		B = 3
		goto b
	}
	goto a
F:
	m.G0 = D + 16
	m.StepsLeft = b
	return c
}
func Fn3527(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, bP, bQ, bR, bS, bT, aL, bU, bV, c, aM, bW, bX, bY, bZ, b0 int32
	var b1, b2, f, b3, A, b4, b5, aN, b6, o, aO, V, b7, aP, W, b8 int32
	var b9, ca, cb, cc, X, cd, ce, cf, p, aQ, Y, cg, ch, ci, cj, ck int32
	var cl, cm, Z, cn, B, co, aR, aa, aS, aT, ab, ac, cp, aU, cq, cr int32
	var ad, cs, q, aV, ct, r, ae, cu, cv, cw, cx, aW, cy, aX, C, cz int32
	var aY, aZ, a0, a1, cA, cB, cC, cD, cE, cF, af, cG, cH, cI, D, cJ int32
	var ag, cK, ah, cL, ai, cM, cN, cO, cP, cQ, E, cR, cS, cT, aj, a2 int32
	var a3, cU, cV, cW, cX, cY, cZ, c0, ak, c1, c2, al, a4, c3, F, G int32
	var am, c4, a5, c5, c6, g, c7, an, c8, c9, da, a6, db, dc, a7, a8 int32
	var a9, dd, de, df, dg, dh, di, H, dj, dk, dl, ba, bb, dm, ao, dn int32
	var ap, do, aq, dp, dq, dr, ds, dt, ar, du, dv, dw, d, bc, bd, dx int32
	var dy, dz, dA, dB, dC, dD, as, dE, be, i, at, dF, dG, dH, bf, bg int32
	var au, dI, bh, dJ, dK, av, dL, bi, w, dM, dN, I, aw, dO, dP, bj int32
	var dQ, bk, ax, dR, bl, bm, bn, bo, dS, dT, dU, dV, dW, dX, ay, dY int32
	var dZ, d0, bp, d1, az, d2, aA, d3, d4, d5, aB, d6, J, d7, d8, K int32
	var d9, bq, ea, eb, br, j, ec, bs, ed, ee, ef, eg, eh, bt, ei, ej int32
	var e, bu, ek, el, em, en, eo, ep, eq, s, er, aC, es, et, bv, bw int32
	var bx, aD, eu, by, ev, ew, aE, ex, h, bz, ey, ez, t, eA, eB, eC int32
	var bA, eD, aF, eE, L, eF, eG, eH, aG, eI, N, eJ, eK, eL, O, P int32
	var eM, eN, eO, aH, eP, u, Q, eQ, eR, aI, eS, bB, eT, eU, bC, eV int32
	var x, y, z, eW, eX, eY, eZ, e0, e1, bD, e2, e3, e4, v, e5, R int32
	var e6, bE, e7, e8, e9, fa, fb, bF, fc, fd, S, bG, fe, ff, fg, fh int32
	var fi, fj, fk, bH, fl, fm, T, U, fn, bI, fo, fp, bJ, fq, fr, fs int32
	var ft, fu, fv, fw, bK, fx, fy, fz, bL, fA, bM, fB, k, l, n, fC int32
	var fD, fE, fF, fG, fH, bN, fI, fJ, fK int32
	var fL, bO, fM, aJ float64
	aK = 0
	bP = m.G1
	if bP == 2 {
		goto s
	}
	c = l0
	aM = aK
t:
	bW = m.G1
	if bW == 2 {
		goto u
	}
	f = aK
v:
	b3 = m.G1
	if b3 != 0 {
		goto w
	}
	A = c & 1
x:
	b4 = m.G1
	if b4 == 0 {
		goto y
	}
	V = A
z:
	b7 = m.G1
	aP = 0
	if base.B2i32(b7 == aP)|base.B2i32(f == aP) != 0 {
		goto A
	}
	ag = V
B:
	cK = m.G1
	if cK == 0 {
		j = ag
		goto d
	}
	ah = ag
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	ao = ah
E:
	dn = m.G1
	if dn == 0 {
		j = ao
		goto d
	}
	ap = ao
F:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	az = ap
H:
	d2 = m.G1
	if d2 == 0 {
		j = az
		goto d
	}
	aA = az
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	aB = aA
K:
	d6 = m.G1
	if d6 == 0 {
		j = aB
		goto d
	}
	J = aB
h:
	d7 = m.G1
	if d7 == 0 {
		goto L
	}
	K = J
M:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	br = K
O:
	j = br
d:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	R = c
Q:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
	bM = R
S:
	fB = m.G1
	if fB == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	bV = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	c = bU
	aM = bV
	goto t
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = n
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = k
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = l
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 8
	m.StepsLeft = b
	return 0
u:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto v
w:
	A = aM
	goto x
y:
	if A != 0 {
		aO = A
		goto U
	}
	b5 = base.B2i32(c == 0)
	if c == 0 {
		J = b5
		goto h
	}
	aN = c & 2
	if aN != 0 {
		J = aN
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	o = b6&31 - 4
	switch o {
	case 0:
		ah = o
		goto C
	default:
		J = o
		goto h
	case 6:
		aO = o
	case 10:
		aA = o
		goto I
	case 11:
		ap = o
		goto F
	}
U:
	V = aO
	goto z
A:
	W = 0
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	p = c
	aQ = W
	Y = W
W:
	cg = m.G1
	if cg == 2 {
		goto X
	}
	Z = W
Y:
	cn = m.G1
	if cn != 0 {
		goto Z
	}
	B = base.B2i32(p&1 == 0)
aa:
	co = m.G1
	if co == 0 {
		goto ab
	}
	ab = p
	ac = B
ac:
	cp = m.G1
	aU = 0
	if base.B2i32(cp == aU)|base.B2i32(Z == aU) != 0 {
		goto ad
	}
	ad = ab
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	q = ad
	aV = ac
ag:
	ct = m.G1
	if ct == 0 {
		goto ah
	}
	r = aV
	ae = Y
ai:
	cu = m.G1
	if cu == 0 {
		goto aj
	}
ak:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(Z == 1) != 0 {
		goto al
	}
	aX = r
am:
	C = aX
i:
	cz = m.G1
	if cz == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		k = c
		l = V
		n = 0
		goto a
	}
	ag = D
	goto B
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	p = cd
	aQ = cf
	Y = ce
	goto W
k:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a1
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aY
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	D = 0
	goto e
X:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	Z = cm
	goto Y
Z:
	B = aQ
	goto aa
ab:
	if B != 0 {
		q = p
		aV = B
		goto ag
	}
	aR = p >> 31
	aa = p>>1 ^ aR - aR
	aS = base.B2i32(1073741823 < uint32(aa))
	if aS != 0 {
		ab = aa
		ac = aS
		goto ac
	}
	aT = 1
	D = aa<<(uint(aT)%32) | aT
	goto e
ad:
	m.StepsLeft = b - 1
	cq = Fn3262(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aY = ab
		aZ = ac
		a0 = Y
		a1 = 0
		goto k
	}
	ad = cq
	goto ae
af:
	D = ad
	goto e
ah:
	r = 2
	ae = base.B2i32(q == 0)
	goto ai
aj:
	if ae != 0 {
		C = r
		goto i
	}
	if q&2 != 0 {
		C = r
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if cv&31 != 10 {
		C = r
		goto i
	}
	goto ak
al:
	m.StepsLeft = b - 1
	cx = Fn3332(m, q)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cy = m.G1
	if cy == aW {
		aY = q
		aZ = r
		a0 = ae
		a1 = aW
		goto k
	}
	aX = cx
	goto am
an:
	D = C
	goto e
D:
	ai = 0
	cM = m.G1
	if cM == 2 {
		goto ao
	}
	aj = c
	a2 = ai
	a3 = ai
	bO = float64(0)
ap:
	cU = m.G1
	if cU == 2 {
		goto aq
	}
	ak = ai
ar:
	c1 = m.G1
	if c1 == 0 {
		goto as
	}
	F = aj
	G = a2
	am = a3
	aJ = bO
at:
	c4 = m.G1
	a5 = 0
	if base.B2i32(c4 == a5)|base.B2i32(ak == a5) != 0 {
		goto au
	}
	g = F
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	an = G
ax:
	c8 = m.G1
	if c8 == 0 {
		goto ay
	}
az:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ak == 1) != 0 {
		goto aA
	}
f:
	dc = m.G1
	if dc == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bb = 1
	dm = m.G1
	if dm == bb {
		k = c
		l = ah
		n = bb
		goto a
	}
	ao = ba
	goto E
ao:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(E)))
	fL = *(*float64)(unsafe.Add(a, uint32(E)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aj = cR
	a2 = cT
	a3 = cS
	bO = fL
	goto ap
m:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a9
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = am
	*(*float64)(unsafe.Add(a, uint32(H)+12)) = aJ
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	ba = 0
	goto l
aq:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ak = c0
	goto ar
as:
	c2 = m.G0
	al = c2 - 16
	m.G0 = al
	fM = *(*float64)(unsafe.Add(a, uint32(aj+12)))
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a4
	c3 = *(*int32)(unsafe.Add(a, _consts[42]))
	F = a4
	G = c3
	am = al
	aJ = fM
	goto at
au:
	m.StepsLeft = b - 1
	c5 = Fn4455(m, F, G, 4, 20)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		a7 = F
		a8 = G
		a9 = 0
		goto m
	}
	g = c5
	goto av
aw:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = base.F64_abs(aJ)
	an = base.B2i32(g == 0)
	goto ax
ay:
	if an != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c9&8 != 0 {
		goto f
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn8424(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	db = m.G1
	if db == a6 {
		a7 = g
		a8 = an
		a9 = a6
		goto m
	}
	goto f
aB:
	m.G0 = am + 16
	ba = g
	goto l
G:
	aq = 0
	dp = m.G1
	if dp == 2 {
		goto aC
	}
	d = c
	bc = aq
	bd = aq
aD:
	dx = m.G1
	if dx == 2 {
		goto aE
	}
	as = aq
aF:
	dE = m.G1
	if dE == 0 {
		goto aG
	}
	i = bc
	at = bd
aH:
	dF = m.G1
	if dF == 0 {
		goto aI
	}
	au = at
aJ:
	dI = m.G1
	bh = 0
	if base.B2i32(dI == bh)|base.B2i32(as == bh) != 0 {
		goto aK
	}
	av = au
aL:
	dL = m.G1
	if dL == 0 {
		goto aM
	}
	I = d
	aw = i
aN:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(as == 1) != 0 {
		goto aO
	}
	bk = I
aP:
	ax = bk
n:
	dR = m.G1
	if dR == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d1 = m.G1
	if d1 == 1 {
		k = c
		l = ap
		n = 2
		goto a
	}
	az = bp
	goto H
aC:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 12
	dt = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(ar)))
	dv = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	d = du
	bc = dv
	bd = dw
	goto aD
p:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bo
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bl
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bn
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	bp = 0
	goto o
aE:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	as = dD
	goto aF
aG:
	be = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i = be
	at = base.B2i32(be&1 == 0)
	goto aH
aI:
	if at == 0 {
		goto aR
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bf = dH & 32
	if bf != 0 {
		ax = d
		goto n
	}
	bg = bf
aS:
	au = bg
	goto aJ
aR:
	dG = base.B2i32(i < 0)
	if i < 0 {
		bg = dG
		goto aS
	}
	ax = d
	goto n
aK:
	m.StepsLeft = b - 1
	dJ = Fn5957(m, i)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bl = d
		bm = i
		bn = au
		bo = 0
		goto p
	}
	av = dJ
	goto aL
aM:
	if d == 0 {
		goto q
	}
	if d&3 != 0 {
		goto q
	}
	w = d + 4
g:
	dM = *(*int32)(unsafe.Add(a, uint32(w)))
	dN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	I = dN
	aw = dM
	goto aN
q:
	switch d {
	case 0:
		w = 18723716
		goto g
	default:
	case 2:
		goto aT
	case 6:
		goto aU
	}
	if d&1 != 0 {
		goto aV
	}
	bi = 18725212
aW:
	w = bi
	goto g
aU:
	w = 18723712
	goto g
aT:
	w = 18723708
	goto g
aV:
	bi = 18723644
	goto aW
aO:
	m.StepsLeft = b - 1
	dP = Fn6865(m, aw, av, I)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dQ = m.G1
	if dQ == bj {
		bl = I
		bm = aw
		bn = av
		bo = bj
		goto p
	}
	bk = dP
	goto aP
aQ:
	bp = ax
	goto o
J:
	m.StepsLeft = b - 1
	d4 = Fn3501(m, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		k = c
		l = aA
		n = 3
		goto a
	}
	aB = d4
	goto K
L:
	d8 = *(*int32)(unsafe.Add(a, _consts[43]))
	K = d8
	goto M
N:
	bq = 0
	m.StepsLeft = b - 1
	ea = Fn8618(m, c, K, bq, bq)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		k = c
		l = K
		n = 4
		goto a
	}
	br = ea
	goto O
P:
	bs = 0
	ed = m.G1
	if ed == 2 {
		goto aX
	}
	e = c
	bu = bs
aY:
	ek = m.G1
	if ek == 2 {
		goto aZ
	}
	s = bs
a0:
	er = m.G1
	if er != 0 {
		goto a1
	}
	aC = e & 1
a2:
	es = m.G1
	if aC|es == 0 {
		goto a3
	}
	aD = aC
a4:
	eu = m.G1
	by = 0
	if base.B2i32(eu == by)|base.B2i32(s == by) != 0 {
		goto a5
	}
	aE = e
a6:
	ex = m.G1
	if ex == 0 {
		goto a7
	}
	h = aE
	bz = aD
a8:
	ey = m.G1
	if ey == 0 {
		goto a9
	}
	t = bz
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
bc:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(s == 1) != 0 {
		goto bd
	}
	aF = h
be:
	eE = m.G1
	if eE == 0 {
		goto bf
	}
	L = aF
bg:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(s == 2) != 0 {
		goto bh
	}
	aG = L
bi:
	eI = m.G1
	if eI == 0 {
		goto bj
	}
	N = aG
bk:
	eJ = m.G1
	if eJ == 0 {
		goto bl
	}
	O = N
	P = t
bm:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(s == 3) != 0 {
		goto bn
	}
	aH = O
bo:
	eP = m.G1
	if eP == 0 {
		goto bp
	}
	u = aH
	Q = P
j:
	eQ = m.G1
	if eQ == 0 {
		goto bq
	}
	aI = Q
br:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(s == 4) != 0 {
		goto bs
	}
	bC = u
bt:
	eV = m.G1
	if eV == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e5 = m.G1
	if e5 == 1 {
		k = c
		l = j
		n = 5
		goto a
	}
	R = v
	goto Q
aX:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 8
	eh = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bt)))
	ej = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	e = ei
	bu = ej
	goto aY
c:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = z
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = x
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = y
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 8
	v = 0
	goto b
aZ:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	s = eq
	goto a0
a1:
	aC = bu
	goto a2
a3:
	et = base.B2i32(e == 0)
	if e == 0 {
		u = e
		Q = et
		goto j
	}
	bv = e & 2
	if bv != 0 {
		u = e
		Q = bv
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = base.B2i32(bw&31 != 10)
	if bw&31 != 10 {
		h = e
		bz = bx
		goto a8
	}
	aD = bx
	goto a4
a5:
	m.StepsLeft = b - 1
	ev = Fn3509(m, e)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		x = e
		y = aD
		z = 0
		goto c
	}
	aE = ev
	goto a6
a7:
	v = aE
	goto b
a9:
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	t = ez&31 - 4
	goto ba
bb:
	switch t {
	case 0:
	default:
		u = h
		Q = t
		goto j
	case 10:
		N = h
		goto bk
	case 11:
		L = h
		goto bg
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	eC = Fn3510(m, h)
	a = m.M
	b = m.StepsLeft
	bA = 1
	eD = m.G1
	if eD == bA {
		x = h
		y = t
		z = bA
		goto c
	}
	aF = eC
	goto be
bf:
	v = aF
	goto b
bh:
	m.StepsLeft = b - 1
	eG = Fn3509(m, L)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		x = L
		y = t
		z = 2
		goto c
	}
	aG = eG
	goto bi
bj:
	v = aG
	goto b
bl:
	eK = *(*int32)(unsafe.Add(a, uint32(N+16)))
	eL = *(*int32)(unsafe.Add(a, uint32(N+12)))
	O = eL
	P = eK
	goto bm
bn:
	m.StepsLeft = b - 1
	eN = Fn5823(m, P, O)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		x = O
		y = P
		z = 3
		goto c
	}
	aH = eN
	goto bo
bp:
	v = aH
	goto b
bq:
	eR = *(*int32)(unsafe.Add(a, _consts[39]))
	aI = eR
	goto br
bs:
	bB = 0
	m.StepsLeft = b - 1
	eT = Fn8618(m, u, aI, bB, bB)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		x = u
		y = aI
		z = 4
		goto c
	}
	bC = eT
	goto bt
bu:
	v = bC
	goto b
R:
	bE = 0
	e7 = m.G1
	if e7 == 2 {
		goto bv
	}
	S = R
	bG = bE
bw:
	fe = m.G1
	if fe == 2 {
		goto bx
	}
	bH = bE
by:
	fl = m.G1
	if fl == 0 {
		goto bz
	}
	U = bG
bA:
	fn = m.G1
	bI = 0
	if base.B2i32(fn == bI)|base.B2i32(bH == bI) != 0 {
		goto bB
	}
	bJ = S
bC:
	fq = m.G1
	if fq == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fA = m.G1
	if fA == 1 {
		k = R
		l = j
		n = 6
		goto a
	}
	bM = bL
	goto S
bv:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 8
	fb = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(bF)))
	fd = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	S = fc
	bG = fd
	goto bw
bE:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = S
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = U
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 8
	bL = 0
	goto r
bx:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	bH = fk
	goto by
bz:
	fm = m.G0
	T = fm - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	U = T
	goto bA
bB:
	m.StepsLeft = b - 1
	fo = Fn3058(m, 2, U)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bE
	}
	bJ = fo
	goto bC
bD:
	m.G0 = U + 16
	bL = bJ
	goto r
T:
	m.StepsLeft = b
	return bM
}
func Fn3529(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, i, R, S, T, aY int32
	var aZ, a0, a1, a2, a3, a4, j, a5, U, V, W, f, e, H, a6, r int32
	var a7, a8, I, a9, X, J, ba, bb, bc, bd, be, Y, bf, bg, k, Z int32
	var bh, bi, bj, bk, bl, bm, bn, aa, bo, s, ab, bp, ac, bq, ad, br int32
	var bs, ae, bt, bu, af, ag, bv, bw, bx, by, bz, bA, bB, ah, bC, bD int32
	var bE, ai, bF, aj, c, bG, ak, d, l, bH, bI, g, bJ, bK, t, bL int32
	var bM, bN, bO, bP, bQ, al, bR, bS, u, v, bT, bU, bV, bW, bX, bY int32
	var bZ, K, b0, am, b1, b2, L, b3, b4, an, b5, ao, b6, ap, aq, b7 int32
	var b8, b9, ca, cb, cc, ar, cd, ce, cf, as, at, cg, N, ch, w, ci int32
	var O, cj, ck, cl, cm, cn, au, co, cp, n, av, cq, cr, cs, ct, cu int32
	var cv, cw, aw, cx, x, ax, cy, ay, cz, az, cA, cB, aA, cC, cD, aB int32
	var aC, cE, cF, cG, cH, cI, cJ, cK, aD, cL, cM, cN, aE, cO, aF, o int32
	var y, p, cP, cQ, cR, cS, cT, cU, aG, cV, cW, z, A, cX, cY, cZ int32
	var c0, c1, c2, c3, P, c4, aH, c5, c6, Q, c7, c8, aI, c9, aJ, da int32
	var aK, aL, db, dc, dd, de, df, dg, aM, dh, di, dj, aN, dk, aO, dl int32
	var B, C, D, E, F, dm, dn, do, dp, dq, dr, G, ds, dt, du int32
	var dv, dw int64
	h = 0
	aP = m.G1
	if aP == 2 {
		goto j
	}
	i = l0
	R = h
	S = h
	T = h
k:
	aY = m.G1
	if aY == 2 {
		goto l
	}
	j = h
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	W = h
	f = R
	e = S
	H = T
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	I = H
q:
	a9 = m.G1
	X = 0
	if base.B2i32(a9 == X)|base.B2i32(j == X) != 0 {
		goto r
	}
	aj = I
s:
	c = aj
a:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	d = i
	l = f
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	g = l
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	t = d
y:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	N = t
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	w = N
C:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	aF = e
E:
	o = w
	y = g
	p = aF
c:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	aO = o
G:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = aU
	R = aV
	S = aX
	T = aW
	goto k
b:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = F
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = D
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	m.StepsLeft = b
	return 0
l:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	j = a4
	goto m
n:
	U = 3
	V = *(*int32)(unsafe.Add(a, uint32(i+12)))
	W = base.B2i32(V == 0)
	f = V
	e = U
	H = U
	goto o
p:
	if W != 0 {
		c = H
		goto a
	}
	r = 3
	if f&r != 0 {
		c = r
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	switch a7&31 - 4 {
	case 0:
	default:
		c = r
		goto a
	case 11:
		goto I
	}
	I = r
	goto q
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	c = a8
	goto a
r:
	J = 0
	ba = m.G1
	if ba == 2 {
		goto J
	}
	k = f
	Z = J
K:
	bh = m.G1
	if bh == 2 {
		goto L
	}
	aa = J
M:
	bo = m.G1
	if bo != 0 {
		goto N
	}
	dv = *(*int64)(unsafe.Add(a, uint32(k+12)))
	s = 3
	ab = base.B2i32(9218868437227405311 < uint64(dv&9223372036854775807))
O:
	bp = m.G1
	ac = 0
	if ab&base.B2i32(bp == ac) == ac {
		goto P
	}
	ag = s
Q:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		B = i
		C = f
		D = e
		E = I
		F = 0
		goto b
	}
	aj = ai
	goto s
J:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	bg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k = bf
	Z = bg
	goto K
S:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = s
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	ai = 0
	goto d
L:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aa = bn
	goto M
N:
	s = Z
	ab = J
	goto O
P:
	bq = m.G1
	ad = 0
	if base.B2i32(bq == ad)|base.B2i32(aa == ad) != 0 {
		goto T
	}
	ae = k
U:
	bt = m.G1
	if bt != 0 {
		goto V
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	af = bu
W:
	ag = af
	goto Q
T:
	m.StepsLeft = b - 1
	br = Fn6881(m, k)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto S
	}
	ae = br
	goto U
V:
	af = s
	goto W
R:
	ai = ag
	goto d
t:
	ak = *(*int32)(unsafe.Add(a, uint32(i+16)))
	d = ak
	l = base.B2i32(ak == 0)
	goto u
v:
	if l != 0 {
		o = d
		y = l
		p = e
		goto c
	}
	if d&3 != 0 {
		o = d
		y = l
		p = e
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	g = bI&31 - 4
	goto w
x:
	switch g {
	case 0:
		w = d
		goto C
	default:
		o = d
		y = g
		p = e
		goto c
	case 11:
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	t = bK
	goto y
z:
	bM = m.G1
	if bM == 2 {
		goto X
	}
	u = c
	v = t
Y:
	bT = m.G1
	if bT == 2 {
		goto Z
	}
	K = 0
aa:
	b0 = m.G1
	am = 0
	if base.B2i32(b0 == am)|base.B2i32(K == am) != 0 {
		goto ab
	}
	L = v
ac:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(K == 1) != 0 {
		goto ad
	}
	ao = u
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	cg = m.G1
	if cg == at {
		B = t
		C = g
		D = e
		E = c
		F = at
		goto b
	}
	N = as
	goto A
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(al)))
	bS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	u = bR
	v = bS
	goto Y
f:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aq
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	as = 0
	goto e
Z:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	K = bZ
	goto aa
ab:
	m.StepsLeft = b - 1
	b1 = Fn6890(m, v)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ap = v
		aq = 0
		goto f
	}
	L = b1
	goto ac
ad:
	m.StepsLeft = b - 1
	b4 = Fn6893(m, u, L)
	a = m.M
	b = m.StepsLeft
	an = 1
	b5 = m.G1
	if b5 == an {
		ap = L
		aq = an
		goto f
	}
	ao = b4
	goto ae
af:
	as = ao
	goto e
B:
	m.StepsLeft = b
	return N
D:
	O = 0
	cj = m.G1
	if cj == 2 {
		goto ag
	}
	n = w
	av = O
ah:
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	aw = O
aj:
	cx = m.G1
	if cx != 0 {
		goto ak
	}
	dw = *(*int64)(unsafe.Add(a, uint32(n+12)))
	x = 3
	ax = base.B2i32(9218868437227405311 < uint64(dw&9223372036854775807))
al:
	cy = m.G1
	ay = 0
	if ax&base.B2i32(cy == ay) == ay {
		goto am
	}
	aC = x
an:
	cE = m.G1
	if cE == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = m.G1
	if cO == 1 {
		B = w
		C = g
		D = e
		E = c
		F = 2
		goto b
	}
	aF = aE
	goto E
ag:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(au)))
	cp = *(*int32)(unsafe.Add(a, uint32(au)+4))
	n = co
	av = cp
	goto ah
ap:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = n
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = x
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aE = 0
	goto g
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aw = cw
	goto aj
ak:
	x = av
	ax = O
	goto al
am:
	cz = m.G1
	az = 0
	if base.B2i32(cz == az)|base.B2i32(aw == az) != 0 {
		goto aq
	}
	aA = n
ar:
	cC = m.G1
	if cC != 0 {
		goto as
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	aB = cD
at:
	aC = aB
	goto an
aq:
	m.StepsLeft = b - 1
	cA = Fn6881(m, n)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ap
	}
	aA = cA
	goto ar
as:
	aB = x
	goto at
ao:
	aE = aC
	goto g
F:
	cQ = m.G1
	if cQ == 2 {
		goto au
	}
	z = c
	A = p
av:
	cX = m.G1
	if cX == 2 {
		goto aw
	}
	P = 0
ax:
	c4 = m.G1
	aH = 0
	if base.B2i32(c4 == aH)|base.B2i32(P == aH) != 0 {
		goto ay
	}
	Q = A
az:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(P == 1) != 0 {
		goto aA
	}
	aJ = z
aB:
	da = m.G1
	if da == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dk = m.G1
	if dk == 1 {
		B = o
		C = y
		D = p
		E = c
		F = 3
		goto b
	}
	aO = aN
	goto G
au:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	cW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	z = cV
	A = cW
	goto av
i:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aL
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = z
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aK
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	aN = 0
	goto h
aw:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	P = c3
	goto ax
ay:
	m.StepsLeft = b - 1
	c5 = Fn6890(m, A)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aK = A
		aL = 0
		goto i
	}
	Q = c5
	goto az
aA:
	m.StepsLeft = b - 1
	c8 = Fn6893(m, z, Q)
	a = m.M
	b = m.StepsLeft
	aI = 1
	c9 = m.G1
	if c9 == aI {
		aK = Q
		aL = aI
		goto i
	}
	aJ = c8
	goto aB
aC:
	aN = aJ
	goto h
H:
	m.StepsLeft = b
	return aO
}
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, V, W, X, Y, Z, n, aa, ab, ac, ad, c, d, G, H, ae int32
	var af, ag, ah, ai, aj, ak, g, al, am, o, p, an, I, ao, ap, aq int32
	var ar, as, J, at, au, q, x, av, aw, ax, ay, az, aA, aB, aC, K int32
	var aD, aE, L, aF, aG, aH, aI, aJ, aK, aL, N, aM, aN, aO, O, aP int32
	var e, aQ, r, aR, y, z, aS, P, aT, A, aU, aV, s, h, aW, aX int32
	var aY, aZ, a0, a1, Q, a2, a3, t, B, a4, a5, a6, a7, a8, a9, ba int32
	var bb, R, bc, bd, S, be, bf, bg, bh, bi, bj, bk, T, bl, bm, bn int32
	var U, bo, f, bp, u, bq, C, D, br, bs, E, bt, F, bu, bv, bw int32
	var bx, by, i, j, k, l, bz, bA, bB, bC, bD, bE, v, bF, bG, bH int32
	w = 0
	V = m.G1
	if V == 2 {
		goto g
	}
	c = l0
	d = l1
	G = w
	H = w
h:
	ae = m.G1
	if ae == 2 {
		goto i
	}
	g = w
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	o = G
	p = H
l:
	an = m.G1
	I = 0
	if base.B2i32(an == I)|base.B2i32(g == I) != 0 {
		goto m
	}
	e = o
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	r = p
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	z = r
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	A = z
c:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	s = e
	h = A
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	f = s
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	u = d
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	D = u
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	E = D
d:
	bt = m.G1
	if bt != 0 {
		goto E
	}
	F = base.B2i32(c == 0)
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
H:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
b:
	by = m.G1
	if by == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aa
	d = ad
	G = ab
	H = ac
	goto h
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = l
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	m.StepsLeft = b
	return 0
i:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	g = ak
	goto j
k:
	am = *(*int32)(unsafe.Add(a, _consts[44]))
	o = am
	p = c + 12
	goto l
m:
	ao = m.G1
	if ao == 2 {
		goto K
	}
	q = d
	x = o
L:
	av = m.G1
	aw = m.G1
	if aw == 2 {
		goto M
	}
	K = 0
N:
	if base.B2i32(av == 0)|base.B2i32(K == 0) != 0 {
		goto O
	}
	L = q
P:
	aF = m.G1
	if aF == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = m.G1
	if aP == 1 {
		i = d
		j = o
		k = p
		l = 0
		goto a
	}
	e = O
	goto n
K:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	au = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q = at
	x = au
	goto L
R:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	O = 0
	goto e
M:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	K = aC
	goto N
O:
	m.StepsLeft = b - 1
	aD = Fn8478(m, q, x, 2)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto R
	}
	L = aD
	goto P
Q:
	O = L
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	r = base.B2i32(e == 0)
	goto p
q:
	if r != 0 {
		A = r
		goto c
	}
	y = e & 3
	if y != 0 {
		A = y
		goto c
	}
	z = y
	goto r
s:
	m.StepsLeft = b - 1
	Fn4460(m, c, e)
	a = m.M
	b = m.StepsLeft
	P = 1
	aT = m.G1
	if aT == P {
		i = d
		j = e
		k = z
		l = P
		goto a
	}
	goto t
u:
	aV = *(*int32)(unsafe.Add(a, _consts[45]))
	s = aV
	h = c + 16
	goto v
w:
	aX = m.G1
	if aX == 2 {
		goto S
	}
	t = d
	B = s
T:
	a4 = m.G1
	a5 = m.G1
	if a5 == 2 {
		goto U
	}
	R = 0
V:
	if base.B2i32(a4 == 0)|base.B2i32(R == 0) != 0 {
		goto W
	}
	S = t
X:
	be = m.G1
	if be == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = m.G1
	if bo == 1 {
		i = d
		j = s
		k = h
		l = 2
		goto a
	}
	f = U
	goto x
S:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = a2
	B = a3
	goto T
Z:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(T))) = t
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = B
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	U = 0
	goto f
U:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	R = bb
	goto V
W:
	m.StepsLeft = b - 1
	bc = Fn8478(m, t, B, 2)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto Z
	}
	S = bc
	goto X
Y:
	U = S
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	u = base.B2i32(f == 0)
	goto z
A:
	if u != 0 {
		E = u
		goto d
	}
	C = f & 3
	if C != 0 {
		E = C
		goto d
	}
	D = C
	goto B
C:
	m.StepsLeft = b - 1
	Fn4460(m, c, f)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		i = D
		j = f
		k = h
		l = 3
		goto a
	}
	goto D
E:
	F = E
	goto F
G:
	if F != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bv&8 != 0 {
		goto b
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn8424(m, c)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		i = F
		j = f
		k = h
		l = 4
		goto a
	}
	goto b
J:
	m.StepsLeft = b
	return c
}
func Fn3611(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, R, S, T, U, n, V, W, X, z, A, B, Y, Z, aa int32
	var ab, ac, ad, ae, o, af, C, D, ag, g, p, c, ah, E, q, h int32
	var ai, r, aj, ak, s, d, al, F, am, an, i, ao, t, ap, aq, G int32
	var H, j, u, ar, k, v, as, at, l, I, au, w, J, x, K, av int32
	var L, aw, ax, e, ay, N, O, P, az, aA, aB, aC, aD, aE, y, aF int32
	var aG, aH int32
	f = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	z = f
	A = f
	B = f
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	o = f
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	g = z
	p = A
	c = B
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	q = g
	h = p
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	d = q
m:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(o == F) != 0 {
		goto n
	}
	i = h
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	G = d
	H = i
q:
	j = G
	u = H
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
	k = j
	v = u
b:
	as = m.G1
	if as == 0 {
		goto t
	}
	x = k
	K = v
u:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	e = x
a:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = V
	A = X
	B = W
	goto e
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = P
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	m.StepsLeft = b
	return 0
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	o = ae
	goto g
h:
	C = m.G0
	D = C - 16
	m.G0 = D
	ag = *(*int32)(unsafe.Add(a, _consts[46]))
	g = ag
	p = C
	c = D
	goto i
j:
	if g != 0 {
		k = g
		v = p
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	q = base.B2i32(E < 0)
	h = E
	goto k
l:
	if q != 0 {
		d = 2
		goto m
	}
	r = h & 16777215
	aj = *(*int32)(unsafe.Add(a, _consts[49]))
	if r < aj {
		goto z
	}
	s = 0
A:
	*(*int32)(unsafe.Add(a, _consts[46])) = s
	j = s
	u = r
	goto r
z:
	ak = *(*int32)(unsafe.Add(a, uint32(r<<4)+uint32(_consts[50])))
	s = ak
	goto A
n:
	m.StepsLeft = b - 1
	am = Fn3607(m)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		N = d
		O = h
		P = 0
		goto c
	}
	i = am
	goto o
p:
	if i < 0 {
		e = d
		goto a
	}
	t = i & 16777215
	ap = *(*int32)(unsafe.Add(a, _consts[49]))
	if ap <= t {
		e = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[50])))
	G = aq
	H = t
	goto q
s:
	if j != 0 {
		k = j
		v = u
		goto b
	}
	e = 2
	goto a
t:
	at = *(*int32)(unsafe.Add(a, uint32(k+68)))
	l = at & 16777215
	I = base.B2i32(255 < uint32(l))
	if I == 0 {
		goto B
	}
	J = I
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	x = J
	K = l
	goto u
B:
	au = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	w = Fn3080(m, au, l)
	a = m.M
	b = m.StepsLeft
	if w != 2 {
		e = w
		goto a
	}
	J = w
	goto C
v:
	m.StepsLeft = b - 1
	Fn4006(m, 16795137, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		N = x
		O = K
		P = L
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, aR, aS, aT, aU, aV, s, aW, aX, aY, aZ, c, t, j, an, a0 int32
	var a1, a2, a3, a4, a5, a6, e, a7, u, a8, a9, ao, J, ap, ba, bb int32
	var v, bc, bd, K, aq, be, ar, bf, bg, w, bh, as, x, bi, at, au int32
	var bj, bk, bl, bm, bn, f, bo, bp, bq, br, bs, bt, y, L, N, O int32
	var P, av, bu, bv, bw, bx, by, bz, bA, aw, bB, bC, Q, bD, ax, bE int32
	var bF, ay, bG, bH, bI, bJ, bK, bL, bM, g, bN, bO, bP, az, bQ, R int32
	var bR, S, k, bS, z, bT, T, A, bU, U, aA, bV, bW, V, bX, B int32
	var bY, aB, W, bZ, b0, b1, b2, b3, C, b4, b5, b6, b7, X, Y, Z int32
	var aa, b8, b9, ca, cb, cc, cd, ce, cf, aC, aD, cg, ch, l, ci, cj int32
	var ck, cl, cm, cn, co, D, cp, cq, cr, aE, cs, n, ct, E, cu, cv int32
	var cw, cx, cy, h, cz, cA, cB, cC, cD, cE, ab, F, ac, G, ad, aF int32
	var cF, cG, cH, cI, cJ, cK, cL, ae, cM, cN, d, af, H, ag, o, cO int32
	var aG, ah, cP, aH, aI, cQ, cR, ai, cS, aJ, aj, ak, cT, cU, aK, cV int32
	var cW, aL, aM, aN, aO, cX, cY, cZ, c0, c1, c2, i, c3, c4, c5, c6 int32
	var c7, c8, al, aP, c9, aQ, da, db, p, q, r, dc, dd, de, df, dg int32
	var dh, I, di, dj, dk int32
	_ = cU
	am = 0
	aR = m.G1
	if aR == 2 {
		goto g
	}
	c = l0
	t = l1
	j = l2
	an = am
h:
	a0 = m.G1
	if a0 == 2 {
		goto i
	}
	e = am
j:
	a7 = m.G1
	if a7 != 0 {
		goto k
	}
	u = base.B2i32(2 <= uint32(c))
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	v = u
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	x = v
p:
	bi = m.G1
	at = 0
	if base.B2i32(bi == at)|base.B2i32(e == at) != 0 {
		goto q
	}
	R = c
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	S = R
	k = x
t:
	bS = m.G1
	if bS != 0 {
		goto u
	}
	z = base.B2i32(S == 0)
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	A = z
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	V = A
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	B = V
b:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	n = B
C:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	al = n
	aP = k
G:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	db = m.G1
	if db == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aW
	t = aZ
	j = aX
	an = aY
	goto h
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = r
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = q
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	m.StepsLeft = b
	return 0
i:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	e = a6
	goto j
k:
	u = an
	goto l
m:
	if u != 0 {
		al = c
		aP = u
		goto G
	}
	a9 = m.G0
	ao = 16
	J = a9 - ao
	m.G0 = J
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ap
	ba = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	m.StepsLeft = b - 1
	bb = Fn8581(m, ba)
	a = m.M
	b = m.StepsLeft
	m.G0 = J + ao
	v = base.B2i32(bb != 0)
	goto n
o:
	if v != 0 {
		S = c
		k = v
		goto t
	}
	bd = m.G0
	K = bd - 16
	m.G0 = K
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aq
	be = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	m.StepsLeft = b - 1
	ar = Fn8598(m, be)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto K
	}
	w = 0
L:
	m.G0 = K + 16
	if w&1 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bh = Fn7938(m, w)
	a = m.M
	b = m.StepsLeft
	as = bh
N:
	x = as
	goto p
K:
	bf = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+32)))
	w = bg
	goto L
M:
	as = w<<8 | 14
	goto N
q:
	au = 0
	bj = m.G1
	if bj == 2 {
		goto O
	}
	y = j
	L = x
	N = c
	O = t
	P = 1969
	av = au
P:
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	aw = au
R:
	bB = m.G1
	if bB == 0 {
		goto S
	}
	Q = av
T:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(aw == ax) != 0 {
		goto U
	}
	ay = y
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		p = c
		q = x
		r = 0
		goto a
	}
	R = az
	goto r
O:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = bo
	L = bp
	N = bq
	O = br
	P = bs
	av = bt
	goto P
X:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Q
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	az = 0
	goto c
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aw = bA
	goto R
S:
	m.StepsLeft = b - 1
	bC = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	Q = bC
	goto T
U:
	m.StepsLeft = b - 1
	bE = Fn3836(m, y, L, N, O, P, Q)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto X
	}
	ay = bE
	goto V
W:
	az = ay
	goto c
s:
	m.StepsLeft = b
	return R
u:
	z = S
	goto v
w:
	if z != 0 {
		B = z
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if T == 2 {
		B = T
		goto b
	}
	A = T
	goto x
y:
	U = 1
	aA = 0
	m.StepsLeft = b - 1
	bV = Fn3639(m, j, A, U, aA, aA)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == U {
		p = A
		q = k
		r = U
		goto a
	}
	V = bV
	goto z
A:
	m.StepsLeft = b
	return V
B:
	aB = 2
	W = 0
	bZ = m.G1
	if bZ == aB {
		goto Y
	}
	X = 10
	Y = aB
	Z = W
	aa = W
Z:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto aa
	}
	aC = W
ab:
	if base.B2i32(b8 == 0)|base.B2i32(aC == 0) != 0 {
		goto ac
	}
	l = aa
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cs = m.G1
	if cs == 1 {
		p = B
		q = k
		r = 2
		goto a
	}
	n = aE
	goto C
Y:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	X = b4
	Y = b5
	Z = b6
	aa = b7
	goto Z
af:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aD
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aE = 0
	goto d
aa:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aC = cf
	goto ab
ac:
	aD = 0
	m.StepsLeft = b - 1
	cg = Fn4456(m, aD, 20506, 16)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto af
	}
	l = cg
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(l+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(l+4))) = X
	aE = l
	goto d
D:
	E = 0
	cu = m.G1
	if cu == 2 {
		goto ag
	}
	ab = j
	F = 3169
	ac = E
	G = 2009
	ad = n
	aF = E
ah:
	cF = m.G1
	if cF == 2 {
		goto ai
	}
	ae = E
aj:
	cM = m.G1
	if cM == 0 {
		goto ak
	}
	H = ab
	ag = ac
	o = aF
al:
	cO = m.G1
	if H != 0 {
		goto am
	}
	aG = 1
an:
	ah = 0
	cP = m.G1
	if base.B2i32(cP == ah)|base.B2i32(ae == ah) != 0 {
		goto ao
	}
	aH = ah
ap:
	if aH != 0 {
		goto aq
	}
	ai = ag
ar:
	cS = m.G1
	if cS == 0 {
		goto as
	}
	aj = H
	ak = F
at:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ae == 1) != 0 {
		goto au
	}
av:
	cW = m.G1
	if cW == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c6 = m.G1
	if c6 == 1 {
		p = n
		q = k
		r = 3
		goto a
	}
	goto E
ag:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ab = cz
	F = cA
	ac = cB
	G = cC
	ad = cD
	aF = cE
	goto ah
f:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aO
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	goto e
ai:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ae = cL
	goto aj
ak:
	cN = m.G0
	d = cN - 32
	m.G0 = d
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	H = base.B2i32(G == af)
	ag = af
	o = d
	goto al
am:
	aG = cO
	goto an
ao:
	aH = aG
	goto ap
aq:
	aI = 0
	m.StepsLeft = b - 1
	cQ = Fn6406(m, G, ad, aI, -1)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aL = H
		aM = F
		aN = ag
		aO = aI
		goto f
	}
	ai = cQ
	goto ar
as:
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aJ
	aj = o + 8
	ak = aJ
	goto at
au:
	m.StepsLeft = b - 1
	cU = Fn8777(m, 4736, aj, ai, ak)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cV = m.G1
	if cV == aK {
		aL = aj
		aM = ak
		aN = ai
		aO = aK
		goto f
	}
	goto av
aw:
	m.G0 = o + 32
	goto e
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	m.StepsLeft = b
	return c8
H:
	aQ = 1
	m.StepsLeft = b - 1
	Fn8594(m, al, 0, aQ)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == aQ {
		p = al
		q = aP
		r = 4
		goto a
	}
	goto I
J:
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
	var am, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, c, t, j, an, aZ int32
	var a0, a1, a2, a3, a4, a5, e, a6, u, a7, a8, ao, K, ap, a9, ba int32
	var v, bb, bc, L, aq, bd, ar, be, bf, w, bg, as, x, bh, at, au int32
	var bi, bj, bk, bl, bm, f, bn, bo, bp, bq, br, bs, y, N, O, P int32
	var Q, av, bt, bu, bv, bw, bx, by, bz, aw, bA, bB, R, bC, ax, bD int32
	var bE, ay, bF, bG, bH, bI, bJ, bK, bL, g, bM, bN, bO, az, bP, S int32
	var bQ, T, k, bR, z, bS, U, A, bT, B, bU, bV, V, bW, C, bX int32
	var aA, W, bY, bZ, b0, b1, b2, D, b3, b4, b5, b6, X, Y, Z, aa int32
	var b7, b8, b9, ca, cb, cc, cd, ce, aB, aC, cf, cg, l, ch, ci, cj int32
	var ck, cl, cm, cn, E, co, cp, cq, aD, cr, n, cs, F, ct, cu, cv int32
	var cw, cx, h, cy, cz, cA, cB, cC, cD, ab, G, ac, H, ad, aE, cE int32
	var cF, cG, cH, cI, cJ, cK, ae, cL, cM, d, af, I, ag, o, cN, aF int32
	var ah, cO, aG, aH, cP, cQ, ai, cR, aI, aj, ak, cS, cT, aJ, cU, cV int32
	var aK, aL, aM, aN, cW, cX, cY, cZ, c0, c1, i, c2, c3, c4, c5, c6 int32
	var c7, al, aO, c8, aP, c9, da, p, q, r, db, dc, dd, de, df, dg int32
	var J, dh, di, dj int32
	_ = cT
	am = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	c = l0
	t = l1
	j = l2
	an = am
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	e = am
j:
	a6 = m.G1
	if a6 != 0 {
		goto k
	}
	u = base.B2i32(2 <= uint32(c))
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	v = u
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	x = v
p:
	bh = m.G1
	at = 0
	if base.B2i32(bh == at)|base.B2i32(e == at) != 0 {
		goto q
	}
	S = c
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	T = S
	k = x
t:
	bR = m.G1
	if bR != 0 {
		goto u
	}
	z = base.B2i32(T == 0)
v:
	bS = m.G1
	if bS == 0 {
		goto w
	}
	A = z
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	V = A
z:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	C = V
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	n = C
C:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	al = n
	aO = k
G:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	da = m.G1
	if da == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 16
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aV
	t = aY
	j = aW
	an = aX
	goto h
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = r
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = q
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	m.StepsLeft = b
	return 0
i:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	e = a5
	goto j
k:
	u = an
	goto l
m:
	if u != 0 {
		al = c
		aO = u
		goto G
	}
	a8 = m.G0
	ao = 16
	K = a8 - ao
	m.G0 = K
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ap
	a9 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	m.StepsLeft = b - 1
	ba = Fn8581(m, a9)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + ao
	v = base.B2i32(ba != 0)
	goto n
o:
	if v != 0 {
		T = c
		k = v
		goto t
	}
	bc = m.G0
	L = bc - 16
	m.G0 = L
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aq
	bd = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	m.StepsLeft = b - 1
	ar = Fn8598(m, bd)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto K
	}
	w = 0
L:
	m.G0 = L + 16
	if w&1 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bg = Fn7938(m, w)
	a = m.M
	b = m.StepsLeft
	as = bg
N:
	x = as
	goto p
K:
	be = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+32)))
	w = bf
	goto L
M:
	as = w<<8 | 14
	goto N
q:
	au = 0
	bi = m.G1
	if bi == 2 {
		goto O
	}
	y = j
	N = x
	O = c
	P = t
	Q = 1969
	av = au
P:
	bt = m.G1
	if bt == 2 {
		goto Q
	}
	aw = au
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	R = av
T:
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(aw == ax) != 0 {
		goto U
	}
	ay = y
V:
	bF = m.G1
	if bF == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		p = c
		q = x
		r = 0
		goto a
	}
	S = az
	goto r
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	br = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = bn
	N = bo
	O = bp
	P = bq
	Q = br
	av = bs
	goto P
X:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
	az = 0
	goto c
Q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aw = bz
	goto R
S:
	m.StepsLeft = b - 1
	bB = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	R = bB
	goto T
U:
	m.StepsLeft = b - 1
	bD = Fn3836(m, y, N, O, P, Q, R)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto X
	}
	ay = bD
	goto V
W:
	az = ay
	goto c
s:
	m.StepsLeft = b
	return S
u:
	z = T
	goto v
w:
	if z != 0 {
		C = z
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U == 2 {
		C = U
		goto b
	}
	A = U
	goto x
y:
	B = 1
	m.StepsLeft = b - 1
	bU = Fn3639(m, j, A, B, B, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == B {
		p = A
		q = k
		r = B
		goto a
	}
	V = bU
	goto z
A:
	m.StepsLeft = b
	return V
B:
	aA = 2
	W = 0
	bY = m.G1
	if bY == aA {
		goto Y
	}
	X = 10
	Y = aA
	Z = W
	aa = W
Z:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto aa
	}
	aB = W
ab:
	if base.B2i32(b7 == 0)|base.B2i32(aB == 0) != 0 {
		goto ac
	}
	l = aa
ad:
	ch = m.G1
	if ch == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cr = m.G1
	if cr == 1 {
		p = C
		q = k
		r = 2
		goto a
	}
	n = aD
	goto C
Y:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	X = b3
	Y = b4
	Z = b5
	aa = b6
	goto Z
af:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	aD = 0
	goto d
aa:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aB = ce
	goto ab
ac:
	aC = 0
	m.StepsLeft = b - 1
	cf = Fn4456(m, aC, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto af
	}
	l = cf
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(l+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(l+4))) = X
	aD = l
	goto d
D:
	F = 0
	ct = m.G1
	if ct == 2 {
		goto ag
	}
	ab = j
	G = 3169
	ac = F
	H = 2010
	ad = n
	aE = F
ah:
	cE = m.G1
	if cE == 2 {
		goto ai
	}
	ae = F
aj:
	cL = m.G1
	if cL == 0 {
		goto ak
	}
	I = ab
	ag = ac
	o = aE
al:
	cN = m.G1
	if I != 0 {
		goto am
	}
	aF = 1
an:
	ah = 0
	cO = m.G1
	if base.B2i32(cO == ah)|base.B2i32(ae == ah) != 0 {
		goto ao
	}
	aG = ah
ap:
	if aG != 0 {
		goto aq
	}
	ai = ag
ar:
	cR = m.G1
	if cR == 0 {
		goto as
	}
	aj = I
	ak = G
at:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(ae == 1) != 0 {
		goto au
	}
av:
	cV = m.G1
	if cV == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c5 = m.G1
	if c5 == 1 {
		p = n
		q = k
		r = 3
		goto a
	}
	goto E
ag:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 24
	cx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ab = cy
	G = cz
	ac = cA
	H = cB
	ad = cC
	aE = cD
	goto ah
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aN
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	goto e
ai:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ae = cK
	goto aj
ak:
	cM = m.G0
	d = cM - 32
	m.G0 = d
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	I = base.B2i32(H == af)
	ag = af
	o = d
	goto al
am:
	aF = cN
	goto an
ao:
	aG = aF
	goto ap
aq:
	aH = 0
	m.StepsLeft = b - 1
	cP = Fn6406(m, H, ad, aH, -1)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		aK = I
		aL = G
		aM = ag
		aN = aH
		goto f
	}
	ai = cP
	goto ar
as:
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aI
	aj = o + 8
	ak = aI
	goto at
au:
	m.StepsLeft = b - 1
	cT = Fn8777(m, 4736, aj, ai, ak)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cU = m.G1
	if cU == aJ {
		aK = aj
		aL = ak
		aM = ai
		aN = aJ
		goto f
	}
	goto av
aw:
	m.G0 = o + 32
	goto e
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	m.StepsLeft = b
	return c7
H:
	aP = 1
	m.StepsLeft = b - 1
	Fn8594(m, al, 0, aP)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == aP {
		p = al
		q = aO
		r = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, bH, bI, bJ, bK, F, bL, bM, bN, bO, aJ, g, i, c, bP, bQ int32
	var bR, bS, bT, bU, bV, h, bW, x, bX, bY, aK, aa, bZ, b0, b1, b2 int32
	var b3, G, b4, b5, b6, b7, j, H, aL, ab, b8, b9, ca, cb, cc, cd int32
	var ce, ac, cf, cg, I, ch, aM, ci, cj, d, ck, ad, cl, cm, aN, cn int32
	var co, aO, cp, aP, aQ, aR, cq, cr, cs, ct, cu, cv, J, cw, cx, cy int32
	var ae, cz, k, cA, cB, cC, aS, cD, af, cE, s, cF, cG, cH, cI, cJ int32
	var K, cK, cL, cM, cN, ag, aT, aU, aV, cO, cP, cQ, cR, cS, cT, cU int32
	var ah, cV, cW, aW, L, ai, cX, aX, aY, aZ, t, u, a0, aj, N, a1 int32
	var cY, a2, cZ, ak, a3, O, y, al, am, z, A, an, ao, c0, a4, a5 int32
	var c1, c2, P, a6, c3, ap, c4, Q, aq, c5, c6, a7, c7, a8, a9, ba int32
	var c8, c9, da, db, dc, dd, R, de, df, dg, bb, dh, bc, di, bd, be int32
	var dj, dk, bf, l, v, dl, ar, dm, dn, do, dp, dq, S, dr, ds, dt int32
	var du, n, T, bg, as, dv, dw, dx, dy, dz, dA, dB, at, dC, dD, U int32
	var dE, bh, dF, dG, e, dH, au, dI, dJ, bi, dK, dL, bj, dM, bk, bl int32
	var bm, dN, dO, dP, dQ, dR, dS, V, dT, dU, dV, av, dW, B, dX, dY int32
	var dZ, W, d0, bn, d1, bo, bp, d2, d3, d4, d5, d6, f, d7, d8, d9 int32
	var ea, eb, C, ec, ed, ee, ef, eg, aw, ax, bq, br, bs, eh, ei, ej int32
	var ek, el, em, en, ay, eo, ep, bt, az, aA, eq, bu, bv, bw, bx, w int32
	var aB, aC, aD, by, er, bz, es, aE, bA, X, aF, aG, D, aH, et, bB int32
	var bC, eu, ev, aI, ew, Y, ex, bD, ey, ez, bE, bF, eA, eB, eC, eD int32
	var eE, eF, E, eG, eH, eI, eJ, eK, o, p, q, r, eL, eM, eN, eO int32
	var eP, eQ, Z, eR, eS, eT int32
	_, _ = d3, ex
	bG = m.G1
	if bG == 2 {
		goto o
	}
	aJ = l0
	g = l1
	i = l2
	c = l3
p:
	bP = m.G1
	if bP == 2 {
		goto q
	}
	h = 0
r:
	bW = m.G1
	if bW != 0 {
		goto s
	}
	x = 2
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
v:
	bY = m.G1
	aK = 0
	if base.B2i32(bY == aK)|base.B2i32(h == aK) != 0 {
		goto w
	}
	k = x
x:
	cA = m.G1
	if base.B2i32(cA == 0)&base.B2i32(i < 2) != 0 {
		l = k
		v = g
		goto h
	}
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	af = g
z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	bc = k
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	bd = bc
	be = af
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	bf = bd
F:
	l = bf
	v = be
h:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	B = c
H:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
	W = v
J:
	d0 = m.G1
	bn = 1
	d1 = m.G1
	if d1 != 0 {
		goto K
	}
	bo = base.B2i32(i != bn)
L:
	if bo != 0 {
		goto M
	}
	bp = bn
N:
	if bp != 0 {
		goto O
	}
P:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
R:
	eK = m.G1
	if eK == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aJ = bL
	g = bM
	i = bN
	c = bO
	goto p
a:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = r
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = o
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = q
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 16
	m.StepsLeft = b
	return 0
q:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	h = bV
	goto r
s:
	x = aJ
	goto t
u:
	switch i {
	case 0:
		l = x
		v = g
		goto h
	case 1:
		bd = x
		be = g
		goto D
	default:
	}
	goto v
w:
	aa = 0
	bZ = m.G1
	if bZ == 2 {
		goto T
	}
	j = i
	H = c
	aL = aa
	ab = aa
U:
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	ac = aa
W:
	cf = m.G1
	if cf == 0 {
		goto X
	}
	I = aL
Y:
	ch = m.G1
	aM = 0
	if base.B2i32(ch == aM)|base.B2i32(ac == aM) != 0 {
		goto Z
	}
	d = I
aa:
	ck = m.G1
	if ck != 0 {
		goto ab
	}
	ad = base.B2i32(j <= 0)
ac:
	cl = m.G1
	if cl == 0 {
		goto ad
	}
ae:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(ac == 1) != 0 {
		goto af
	}
ag:
	co = m.G1
	if co == 0 {
		goto ah
	}
d:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cz = m.G1
	if cz == 1 {
		o = x
		p = g
		q = c
		r = 0
		goto a
	}
	k = ae
	goto x
T:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = b4
	H = b7
	aL = b5
	ab = b6
	goto U
i:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aR
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(J))) = j
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aQ
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	ae = 0
	goto e
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ac = ce
	goto W
X:
	cg = *(*int32)(unsafe.Add(a, _consts[33]))
	I = cg
	goto Y
Z:
	m.StepsLeft = b - 1
	ci = Fn3056(m, I, j)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aP = I
		aQ = ab
		aR = 0
		goto i
	}
	d = ci
	goto aa
ab:
	ad = ab
	goto ac
ad:
	if ad != 0 {
		goto d
	}
	if H == 0 {
		goto d
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3060(m, d, 0, j, H, d)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cn = m.G1
	if cn == aN {
		aP = d
		aQ = ad
		aR = aN
		goto i
	}
	goto ag
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO&-4161537 | j<<15
	ae = d
	goto e
ai:
	ae = d
	goto e
y:
	m.StepsLeft = b - 1
	cC = Fn3070(m, g, k)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cD = m.G1
	if cD == aS {
		o = k
		p = g
		q = c
		r = aS
		goto a
	}
	af = cC
	goto z
A:
	s = 0
	cF = m.G1
	if cF == 2 {
		goto aj
	}
	ag = k
	aT = s
	aU = s
	aV = s
ak:
	cO = m.G1
	if cO == 2 {
		goto al
	}
	ah = s
am:
	cV = m.G1
	if cV == 0 {
		goto an
	}
	t = ag
	u = aT
	a0 = s
	aj = aU
	N = aV
	a1 = s
ao:
	cY = m.G1
	if cY == 0 {
		goto ap
	}
	an = t
	ao = u
aq:
	c0 = m.G1
	a4 = 0
	if base.B2i32(c0 == a4)|base.B2i32(ah == a4) != 0 {
		goto ar
	}
as:
	c2 = m.G1
	if c2 == 0 {
		goto at
	}
	P = an
	a6 = ao
au:
	c3 = m.G1
	if c3 != 0 {
		goto av
	}
	ap = N + 12
aw:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
	a7 = P
ay:
	c7 = m.G1
	if c7 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dh = m.G1
	if dh == 1 {
		o = k
		p = af
		q = c
		r = 2
		goto a
	}
	bc = bb
	goto B
aj:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 16
	cJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(K)))
	cL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ag = cK
	aT = cL
	aU = cN
	aV = cM
	goto ak
k:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aj
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	bb = 0
	goto j
al:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ah = cU
	goto am
an:
	cW = m.G0
	aW = 16
	L = cW - aW
	m.G0 = L
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ag
	cX = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(cX+aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = aY & 2147418113
	t = aX
	u = aZ
	a0 = base.B2i32(aZ == 858980353)
	aj = ai
	N = L
	a1 = aY
	goto ao
ap:
	if a0 != 0 {
		z = t
		A = u
		goto b
	}
	if u == 1145307137 {
		z = t
		A = u
		goto b
	}
	if a1&2 == 0 {
		goto aA
	}
	O = t
	y = u
aB:
	if y == 858980353 {
		z = O
		A = y
		goto b
	}
	al = base.B2i32(y == 1145307137)
	if y == 1145307137 {
		z = O
		A = al
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(O-4)))
	if am != 0 {
		P = am
		a6 = al
		goto au
	}
	z = am
	A = al
b:
	an = z
	ao = A
	goto aq
aA:
	a2 = t
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a2-4)))
	ak = cZ & -4
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if a3&2 == 0 {
		a2 = ak
		goto aC
	}
	O = ak
	y = a3 & 2147418113
	goto aB
ar:
	a5 = 0
	m.StepsLeft = b - 1
	Fn8607(m, 16845281, 2, a5)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		a8 = an
		a9 = ao
		ba = a5
		goto k
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ap = a6
	goto aw
ax:
	Q = 1
	aq = 0
	m.StepsLeft = b - 1
	c5 = Fn8769(m, aj, P, Q, ap, aq, aq, aq, Q)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == Q {
		a8 = P
		a9 = ap
		ba = Q
		goto k
	}
	a7 = c5
	goto ay
az:
	m.G0 = N + 16
	bb = a7
	goto j
C:
	m.StepsLeft = b
	return 2
E:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = dk
	goto F
G:
	ar = 0
	dm = m.G1
	if dm == 2 {
		goto aD
	}
	n = i
	T = c
	bg = ar
	as = ar
aE:
	dv = m.G1
	if dv == 2 {
		goto aF
	}
	at = ar
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	U = bg
aI:
	dE = m.G1
	bh = 0
	if base.B2i32(dE == bh)|base.B2i32(at == bh) != 0 {
		goto aJ
	}
	e = U
aK:
	dH = m.G1
	if dH != 0 {
		goto aL
	}
	au = base.B2i32(n <= 0)
aM:
	dI = m.G1
	if dI == 0 {
		goto aN
	}
aO:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(at == 1) != 0 {
		goto aP
	}
aQ:
	dL = m.G1
	if dL == 0 {
		goto aR
	}
f:
	dM = m.G1
	if dM == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dW = m.G1
	if dW == 1 {
		o = l
		p = v
		q = c
		r = 3
		goto a
	}
	B = av
	goto H
aD:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(S)))
	ds = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(S)+12))
	du = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = dr
	T = du
	bg = ds
	as = dt
	goto aE
l:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bm
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(V))) = n
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bl
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 16
	av = 0
	goto g
aF:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	at = dB
	goto aG
aH:
	dD = *(*int32)(unsafe.Add(a, _consts[33]))
	U = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	dF = Fn3056(m, U, n)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		bk = U
		bl = as
		bm = 0
		goto l
	}
	e = dF
	goto aK
aL:
	au = as
	goto aM
aN:
	if au != 0 {
		goto f
	}
	if T == 0 {
		goto f
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3060(m, e, 0, n, T, e)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dK = m.G1
	if dK == bi {
		bk = e
		bl = au
		bm = bi
		goto l
	}
	goto aQ
aR:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if bj&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bj&-4161537 | n<<15
	av = e
	goto g
aS:
	av = e
	goto g
I:
	m.StepsLeft = b - 1
	dY = Fn3070(m, v, B)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		o = l
		p = v
		q = B
		r = 4
		goto a
	}
	W = dY
	goto J
K:
	bo = W
	goto L
M:
	bp = d0
	goto N
O:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 5) != 0 {
		goto aT
	}
aU:
	d5 = m.G1
	if d5 == 0 {
		goto aV
	}
	goto P
aT:
	m.StepsLeft = b - 1
	d3 = Fn8770(m, l)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		o = l
		p = W
		q = B
		r = 5
		goto a
	}
	goto aU
aV:
	m.StepsLeft = b
	return 2
Q:
	f = 0
	d7 = m.G1
	if d7 == 2 {
		goto aW
	}
	aw = f
	ax = f
	bq = f
	br = f
	bs = f
aX:
	eh = m.G1
	if eh == 2 {
		goto aY
	}
	ay = f
aZ:
	eo = m.G1
	if eo == 0 {
		goto a0
	}
	bx = f
	w = bq
	aB = br
	aC = f
	aD = bs
	by = f
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
	aH = w
a3:
	et = m.G1
	bB = 0
	if base.B2i32(et == bB)|base.B2i32(ay == bB) != 0 {
		goto a4
	}
a5:
	ev = m.G1
	if ev == 0 {
		goto a6
	}
	aI = aH
a7:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ay == 1) != 0 {
		goto a8
	}
a9:
	ez = m.G1
	if ez == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eJ = m.G1
	if eJ == 1 {
		o = l
		p = W
		q = B
		r = 6
		goto a
	}
	goto R
aW:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 20
	eb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	ed = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aw = ec
	ax = ed
	bq = ee
	br = eg
	bs = ef
	goto aX
n:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bF
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aB
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 20
	goto m
aY:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	ay = en
	goto aZ
a0:
	ep = m.G0
	bt = 16
	az = ep - bt
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	eq = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(eq+bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = bv & 2147418113
	bx = base.B2i32(bw == 858980353)
	w = bu
	aB = aA
	aC = bw
	aD = az
	by = bv
	goto a1
a2:
	if bx != 0 {
		D = w
		goto c
	}
	if aC == 1145307137 {
		D = w
		goto c
	}
	if by&2 == 0 {
		goto bb
	}
	X = w
	aF = aC
bc:
	if aF == 858980353 {
		D = X
		goto c
	}
	if aF == 1145307137 {
		D = X
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(X-4)))
	if aG != 0 {
		aI = aG
		goto a7
	}
	D = aG
c:
	aH = D
	goto a3
bb:
	bz = w
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(bz-4)))
	aE = es & -4
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bA&2 == 0 {
		bz = aE
		goto bd
	}
	X = aE
	aF = bA & 2147418113
	goto bc
a4:
	bC = 0
	m.StepsLeft = b - 1
	Fn8607(m, 16845281, 2, bC)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		bE = aH
		bF = bC
		goto n
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Y = 0
	m.StepsLeft = b - 1
	ex = Fn8769(m, aB, aI, aw, ax, Y, Y, Y, Y)
	a = m.M
	b = m.StepsLeft
	bD = 1
	ey = m.G1
	if ey == bD {
		bE = aI
		bF = bD
		goto n
	}
	goto a9
ba:
	m.G0 = aD + 16
	goto m
S:
	m.StepsLeft = b
	return 2
}
func Fn3830(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, L, N, O, P, Q, s, R, S, T, c, g, y, U, V, W int32
	var X, Y, Z, aa, h, ab, d, ac, ad, z, A, e, f, B, ae, t int32
	var C, af, D, ag, ah, ai, E, aj, i, ak, F, al, j, k, am, G int32
	var an, ao, H, u, v, ap, aq, n, ar, as, at, I, J, K, au, av int32
	var w, aw, ax, ay, o, p, q, r, az, aA, aB, aC, aD, aE, x, aF int32
	var aG, aH int32
	l = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	g = l
	y = l
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	h = l
f:
	ab = m.G1
	if ab != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	e = g
	f = d
	B = l
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
l:
	af = m.G1
	D = 0
	if base.B2i32(af == D)|base.B2i32(h == D) != 0 {
		goto m
	}
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	j = e
	k = f
b:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	H = c
	u = j
	v = k
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	n = H
w:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
	}
	I = n
	J = u
	K = v
A:
	au = m.G1
	if au == 0 {
		goto B
	}
	w = I
C:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	ay = m.G1
	if ay == 0 {
		goto F
	}
	m.StepsLeft = b
	return
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	T = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = R
	g = T
	y = S
	goto d
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = r
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	m.StepsLeft = b
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = aa
	goto f
g:
	d = y
	goto h
i:
	if d != 0 {
		j = g
		k = d
		goto b
	}
	if c&3 != 0 {
		j = g
		k = d
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad&31 != 12 {
		j = g
		k = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = z & -2
	e = z
	f = A
	B = A
	goto j
k:
	t = B
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17964644 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if C != 0 {
		t = C
		goto G
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, f, 17964644)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		o = c
		p = e
		q = f
		r = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = c + 20
	if e&1 == 0 {
		goto H
	}
	i = E
I:
	if i == 0 {
		H = i
		u = e
		v = f
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	al = base.B2i32(F != i)
	if F != i {
		I = al
		J = e
		K = f
		goto A
	}
	m.StepsLeft = b
	return
H:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	i = aj
	goto I
r:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16831107)
	a = m.M
	b = m.StepsLeft
	G = 1
	an = m.G1
	if an == G {
		o = c
		p = j
		q = k
		r = G
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aq = *(*int32)(unsafe.Add(a, _consts[51]))
	n = aq
	goto w
x:
	m.StepsLeft = b - 1
	Fn3986(m, n, 16831016, 0)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		o = n
		p = u
		q = v
		r = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	w = av
	goto C
D:
	m.StepsLeft = b - 1
	Fn3986(m, w, 16835234, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		o = w
		p = J
		q = K
		r = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3890(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Q, R, S, T, U, n, V, W, X, Y, c, w, F, h, Z int32
	var aa, ab, ac, ad, ae, af, i, ag, e, ah, ai, G, H, I, f, d int32
	var aj, x, J, ak, K, al, am, an, L, ao, o, y, ap, N, z, O int32
	var aq, ar, p, q, as, at, P, au, A, av, g, j, k, aw, ax, ay int32
	var B, C, D, az, aA, E, aB, aC, aD, r, s, t, u, aE, aF, aG int32
	var aH, aI, aJ, v, aK, aL, aM int32
	l = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	c = l0
	w = l1
	F = l
	h = l
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	i = l
g:
	ag = m.G1
	if ag != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	I = l
	f = e
	d = h
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
m:
	ak = m.G1
	K = 0
	if base.B2i32(ak == K)|base.B2i32(i == K) != 0 {
		goto n
	}
o:
	am = m.G1
	if am == 0 {
		goto p
	}
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	p = c
	q = f
s:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	A = p
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	g = A
	j = q
	k = d
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	B = g
	C = j
	D = k
c:
	az = m.G1
	if az == 0 {
		goto z
	}
	E = B
A:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = V
	w = W
	F = X
	h = Y
	goto e
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = u
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	i = af
	goto g
h:
	e = F
	goto i
j:
	if e != 0 {
		g = c
		j = e
		k = h
		goto b
	}
	if c&3 != 0 {
		g = c
		j = e
		k = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		g = c
		j = e
		k = h
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = G & -2
	I = H
	f = H
	d = G
	goto k
l:
	x = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17965348 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if J != 0 {
		x = J
		goto E
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, f, 17965348)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		r = c
		s = f
		t = d
		u = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	L = c + 20
	if d&1 == 0 {
		goto F
	}
	o = L
G:
	if o == 0 {
		B = o
		C = f
		D = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == 10 {
		B = y
		C = f
		D = d
		goto c
	}
	ap = m.G0
	N = 16
	z = ap - N
	m.G0 = z
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	ar = Fn8580(m, aq)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + N
	p = y
	q = base.B2i32(ar != 0)
	goto s
F:
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	o = ao
	goto G
t:
	m.StepsLeft = b - 1
	at = Fn6412(m, p, w, q)
	a = m.M
	b = m.StepsLeft
	P = 1
	au = m.G1
	if au == P {
		r = p
		s = q
		t = d
		u = P
		goto a
	}
	A = at
	goto u
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, g, 16829936)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = g
		s = j
		t = k
		u = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	E = aA
	goto A
B:
	m.StepsLeft = b - 1
	Fn3986(m, E, 16829902, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		r = E
		s = C
		t = D
		u = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3932(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, H, I, J, K, L, n, N, O, P, Q, c, d, x, g, R int32
	var S, T, U, V, W, X, h, Y, e, Z, aa, y, z, A, i, f int32
	var ab, u, B, ac, C, ad, ae, af, D, ag, v, o, ah, ai, E, aj int32
	var ak, j, k, al, am, an, F, G, ao, ap, w, aq, ar, as, p, q int32
	var r, s, at, au, av, aw, ax, ay, t, az, aA, aB int32
	l = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	c = l0
	d = l1
	x = l
	g = l
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	h = l
g:
	Y = m.G1
	if Y != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	A = l
	i = e
	f = g
k:
	ab = m.G1
	if ab == 0 {
		goto l
	}
m:
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(h == C) != 0 {
		goto n
	}
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	o = i
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
u:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
b:
	ak = m.G1
	if ak == 0 {
		goto w
	}
	j = o
	k = f
c:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	an = m.G1
	if an == 0 {
		goto z
	}
	F = j
	G = k
A:
	ao = m.G1
	if ao == 0 {
		goto B
	}
	w = c
C:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	as = m.G1
	if as == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = N
	d = O
	x = P
	g = Q
	goto e
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	m.StepsLeft = b
	return 0
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	h = X
	goto g
h:
	e = x
	goto i
j:
	if e != 0 {
		j = e
		k = g
		goto c
	}
	if c&3 != 0 {
		j = e
		k = g
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 != 12 {
		j = e
		k = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = y & -2
	A = z
	i = z
	f = y
	goto k
l:
	u = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17965348 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if B != 0 {
		u = B
		goto G
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, i, 17965348)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		p = c
		q = i
		r = f
		s = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	D = c + 20
	if f&1 == 0 {
		goto H
	}
	v = D
I:
	if v == 0 {
		F = i
		G = f
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	o = base.B2i32(d == 0)
	goto s
H:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	v = ag
	goto I
t:
	if o != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn4460(m, c, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	aj = m.G1
	if aj == E {
		p = c
		q = o
		r = f
		s = E
		goto a
	}
	goto b
w:
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16829936)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		p = c
		q = j
		r = k
		s = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	w = ap
	goto C
D:
	m.StepsLeft = b - 1
	Fn3986(m, w, 16829924, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		p = w
		q = F
		r = G
		s = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, at, au, av, aw, ax, e, ay, az, aA, aB, aC, d, c, i, S int32
	var T, aD, aE, aF, aG, aH, aI, aJ, f, aK, aL, A, j, aM, U, aN int32
	var aO, V, k, aP, aQ, W, X, g, B, aR, Y, aS, aT, aU, aV, aW int32
	var C, aX, aY, aZ, l, D, n, a0, a1, a2, a3, a4, a5, a6, E, a7 int32
	var Z, a8, a9, ba, aa, bb, bc, ab, bd, be, bf, bg, bh, bi, F, bj int32
	var bk, bl, ac, bm, ad, bn, o, bo, bp, p, bq, br, bs, bt, bu, bv int32
	var G, bw, bx, by, q, H, r, bz, bA, bB, bC, bD, bE, bF, I, bG int32
	var ae, bH, bI, bJ, af, bK, bL, ag, bM, bN, bO, bP, bQ, bR, J, bS int32
	var bT, bU, ah, ai, bV, aj, ak, al, bW, K, bX, bY, bZ, b0, b1, s int32
	var t, b2, b3, b4, b5, b6, b7, b8, b9, u, ca, cb, cc, cd, ce, cf int32
	var cg, ch, am, ci, cj, an, ck, cl, cm, cn, co, cp, ao, cq, cr, cs int32
	var ct, cu, ap, cv, L, cw, cx, cy, cz, cA, cB, N, cC, cD, cE, v int32
	var O, P, cF, cG, cH, cI, cJ, cK, cL, Q, cM, aq, cN, cO, cP, ar int32
	var cQ, cR, as, cS, cT, cU, cV, cW, cX, R, cY, cZ, c0, c1, c2, w int32
	var x, y, c3, c4, c5, c6, c7, c8, h, c9, da, db int32
	_, _, _ = ba, bJ, cP
	z = 0
	at = m.G1
	if at == 2 {
		goto j
	}
	d = l0
	c = l1
	i = l2
	S = z
	T = z
k:
	aD = m.G1
	if aD == 2 {
		goto l
	}
	f = z
m:
	aK = m.G1
	if aK == 0 {
		goto n
	}
	g = S
	B = T
o:
	aR = m.G1
	Y = 0
	if base.B2i32(aR == Y)|base.B2i32(f == Y) != 0 {
		goto p
	}
	ad = i
q:
	bn = m.G1
	if bn != 0 {
		goto r
	}
	o = base.B2i32(c == 10)
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	p = o
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	aj = c
w:
	ak = aj
	al = p
x:
	bW = m.G1
	if bW != 0 {
		goto y
	}
	K = base.B2i32(g == 0)
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	s = K
	t = al
B:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	L = t
D:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
b:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ay
	c = aC
	i = az
	S = aA
	T = aB
	goto k
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = y
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	m.StepsLeft = b
	return 0
l:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	f = aJ
	goto m
n:
	aL = m.G0
	A = aL - 16
	m.G0 = A
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	U = aM + 28
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	V = aN + aO<<2
	if uint32(U) < uint32(V) {
		goto G
	}
H:
	X = 0
I:
	g = X
	B = A
	goto o
G:
	k = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if aQ&128 == 0 {
		goto K
	}
	W = k + 28
	if uint32(W) < uint32(V) {
		k = W
		goto J
	}
	goto H
K:
	X = k
	goto I
p:
	aS = m.G1
	if aS == 2 {
		goto L
	}
	l = d
	D = 3761
	n = i
M:
	a0 = m.G1
	if a0 == 2 {
		goto N
	}
	E = 0
O:
	a7 = m.G1
	Z = 0
	if base.B2i32(a7 == Z)|base.B2i32(E == Z) != 0 {
		goto P
	}
Q:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(E == 1) != 0 {
		goto R
	}
S:
	bc = m.G1
	if bc == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		w = c
		x = i
		y = 0
		goto a
	}
	ad = ac
	goto q
L:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = aX
	D = aY
	n = aZ
	goto M
d:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	ac = 0
	goto c
N:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	E = a6
	goto O
P:
	m.StepsLeft = b - 1
	Fn8491(m, l)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		ab = 0
		goto d
	}
	goto Q
R:
	m.StepsLeft = b - 1
	ba = Fn8494(m, l, D, n)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bb = m.G1
	if bb == aa {
		ab = aa
		goto d
	}
	goto S
T:
	ac = n
	goto c
r:
	o = ad
	goto s
t:
	if o != 0 {
		ak = c
		al = o
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, _consts[52]))
	p = bp
	goto u
v:
	br = m.G1
	if br == 2 {
		goto U
	}
	q = d
	H = p
	r = c
V:
	bz = m.G1
	if bz == 2 {
		goto W
	}
	I = 0
X:
	bG = m.G1
	ae = 0
	if base.B2i32(bG == ae)|base.B2i32(I == ae) != 0 {
		goto Y
	}
Z:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(I == 1) != 0 {
		goto aa
	}
ab:
	bL = m.G1
	if bL == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = 1
	bV = m.G1
	if bV == ai {
		w = c
		x = p
		y = ai
		goto a
	}
	aj = ah
	goto w
U:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = *(*int32)(unsafe.Add(a, uint32(G)+8))
	q = bw
	H = bx
	r = by
	goto V
f:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ag
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = r
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	ah = 0
	goto e
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	I = bF
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8491(m, q)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ag = 0
		goto f
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	bJ = Fn8494(m, q, H, r)
	a = m.M
	b = m.StepsLeft
	af = 1
	bK = m.G1
	if bK == af {
		ag = af
		goto f
	}
	goto ab
ac:
	ah = r
	goto e
y:
	K = ak
	goto z
A:
	if K != 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ&2147418113 == 2040070145 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	b1 = *(*int32)(unsafe.Add(a, _consts[53]))
	s = b1
	t = b0
	goto B
C:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	u = t
ae:
	ca = m.G1
	cb = m.G1
	if cb == 2 {
		goto af
	}
	am = 0
ag:
	if base.B2i32(ca == 0)|base.B2i32(am == 0) != 0 {
		goto ah
	}
	an = u
ai:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cv = m.G1
	if cv == 1 {
		w = s
		x = t
		y = 2
		goto a
	}
	L = ap
	goto D
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	u = b9
	goto ae
ak:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + ao
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = u
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + ao
	ap = 0
	goto g
af:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	am = ch
	goto ag
ah:
	m.StepsLeft = b - 1
	ci = Fn5655(m, u)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto ak
	}
	an = ci
	goto ai
aj:
	ap = an
	goto g
E:
	cx = m.G1
	if cx == 2 {
		goto al
	}
	v = d
	O = s
	P = L
am:
	cF = m.G1
	if cF == 2 {
		goto an
	}
	Q = 0
ao:
	cM = m.G1
	aq = 0
	if base.B2i32(cM == aq)|base.B2i32(Q == aq) != 0 {
		goto ap
	}
aq:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(Q == 1) != 0 {
		goto ar
	}
as:
	cR = m.G1
	if cR == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c1 = m.G1
	if c1 == 1 {
		w = s
		x = L
		y = 3
		goto a
	}
	goto b
al:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(N)))
	cD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(N)+8))
	v = cC
	O = cD
	P = cE
	goto am
i:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = as
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	goto h
an:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	Q = cL
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8491(m, v)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		as = 0
		goto i
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	cP = Fn8494(m, v, O, P)
	a = m.M
	b = m.StepsLeft
	ar = 1
	cQ = m.G1
	if cQ == ar {
		as = ar
		goto i
	}
	goto as
F:
	m.G0 = B + 16
	m.StepsLeft = b
	return d
}
func Fn4075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bl, bm, bn, bo, bp, l, bq, br, bs, bt, bu, aw, ax, ay, az int32
	var aA, bv, bw, bx, by, bz, bA, bB, n, bC, aB, aC, aD, s, d, t int32
	var u, S, bD, T, aE, e, U, aF, bE, v, V, w, bF, aG, bG, o int32
	var x, y, f, W, bH, aH, aI, bI, bJ, bK, bL, bM, aJ, bN, bO, z int32
	var aK, bP, bQ, bR, bS, bT, bU, bV, aL, bW, bX, X, bY, aM, bZ, b0 int32
	var aN, b1, b2, b3, b4, b5, b6, b7, aO, b8, b9, ca, aP, cb, g, cc int32
	var cd, A, aQ, p, aR, B, ce, Y, cf, aS, C, cg, ch, aT, ci, Z int32
	var cj, aU, aa, aV, aW, ab, ac, ad, ck, h, cl, cm, cn, co, cp, i int32
	var cq, cr, cs, ct, cu, cv, c, aX, aY, D, ae, E, cw, cx, cy, cz int32
	var cA, cB, cC, af, cD, ag, cE, aZ, a0, F, ah, cF, ai, aj, ak, a1 int32
	var cG, q, G, H, I, J, cH, a2, cI, cJ, al, cK, am, an, ao, ap int32
	var aq, cL, cM, a3, cN, a4, K, cO, a5, a6, a7, a8, a9, ba, cP, cQ int32
	var cR, cS, cT, cU, j, cV, cW, cX, bb, cY, ar, cZ, bc, bd, as, be int32
	var c0, bf, c1, c2, c3, c4, c5, bg, c6, c7, at, bh, c8, c9, da, db int32
	var dc, dd, de, bi, df, dg, L, dh, au, av, di, bj, dj, dk, dl, dm int32
	var dn, do, dp, dq, bk, dr, ds, dt, du, dv, N, O, P, Q, R, dw int32
	var dx, dy, dz, dA, dB, r, dC, dD, dE int32
	k = 0
	bl = m.G1
	if bl == 2 {
		goto h
	}
	aw = l0
	ax = k
	ay = k
	az = k
	aA = k
i:
	bv = m.G1
	if bv == 2 {
		goto j
	}
	n = k
k:
	bC = m.G1
	if bC == 0 {
		goto l
	}
	s = aw
	d = ax
	t = ay
	u = az
	S = aA
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	y = s
	f = t
	W = u
o:
	bH = m.G1
	aH = 0
	if base.B2i32(bH == aH)|base.B2i32(n == aH) != 0 {
		goto p
	}
	g = W
q:
	cc = m.G1
	cd = m.G1
	if cd != 0 {
		goto r
	}
	A = base.B2i32(f == 0)
s:
	if A != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ != 0 {
		goto v
	}
	ab = y
	ac = A
	ad = f
w:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	ar = ab
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	bc = ar
	bd = ac
	as = ad
	be = g
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = bq
	ax = bu
	ay = br
	az = bs
	aA = bt
	goto i
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = R
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = S
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	m.StepsLeft = b
	return 0
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	n = bB
	goto k
l:
	aB = m.G0
	aC = *(*int32)(unsafe.Add(a, _consts[54]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	s = aB
	d = aC
	t = aD
	u = base.B2i32(1073741824 <= uint32(aD))
	S = aB
	goto m
n:
	if u != 0 {
		bc = s
		bd = d
		as = t
		be = u
		goto A
	}
	T = t << 2
	aE = (T + 15) & -16
	e = s - aE
	m.G0 = e
	if T == 0 {
		x = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if uint32(aF) <= uint32(U) {
		x = e
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+20)))
	v = bE + U*12
	V = U + 1
	w = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if bF != -1 {
		goto F
	}
	o = w
G:
	if uint32(aF) <= uint32(V) {
		x = o
		goto b
	}
	if o != T+e {
		v = v + 12
		V = V + 1
		w = o
		goto E
	}
	x = o
b:
	y = e
	f = (x - e) >> 2
	W = aE
	goto o
F:
	aG = 4
	bG = *(*int32)(unsafe.Add(a, uint32(v+aG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	o = w + aG
	goto G
p:
	aI = 0
	bI = m.G1
	if bI == 2 {
		goto H
	}
	z = f
	aK = aI
I:
	bP = m.G1
	if bP == 2 {
		goto J
	}
	aL = aI
K:
	bW = m.G1
	if bW == 0 {
		goto L
	}
	X = aK
M:
	bY = m.G1
	aM = 0
	if base.B2i32(bY == aM)|base.B2i32(aL == aM) != 0 {
		goto N
	}
	aN = z
O:
	b1 = m.G1
	if b1 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		N = y
		O = d
		P = f
		Q = W
		R = 0
		goto a
	}
	g = aP
	goto q
H:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	z = bN
	aK = bO
	goto I
Q:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = z
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = X
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	aP = 0
	goto d
J:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aL = bV
	goto K
L:
	bX = *(*int32)(unsafe.Add(a, _consts[33]))
	X = bX
	goto M
N:
	m.StepsLeft = b - 1
	bZ = Fn3056(m, X, z)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto Q
	}
	aN = bZ
	goto O
P:
	aP = aN
	goto d
r:
	A = d
	goto s
t:
	aQ = cc
	goto u
v:
	p = y
	aR = A
	B = f
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto S
	}
	C = aR
T:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(n == 1) != 0 {
		goto U
	}
	Z = C
V:
	cj = m.G1
	if cj == 0 {
		goto W
	}
	aV = p
	aW = B
X:
	ab = aV
	ac = Z
	ad = aW
	goto w
S:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if Y&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	cf = Fn7938(m, Y)
	a = m.M
	b = m.StepsLeft
	aS = cf
Z:
	C = aS
	goto T
Y:
	aS = Y<<8 | 14
	goto Z
U:
	m.StepsLeft = b - 1
	ch = Fn3070(m, g, C)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ci = m.G1
	if ci == aT {
		N = p
		O = C
		P = B
		Q = g
		R = aT
		goto a
	}
	Z = ch
	goto V
W:
	aU = p + 4
	aa = B - 1
	if aa != 0 {
		p = aU
		aR = Z
		B = aa
		goto R
	}
	aV = aU
	aW = aa
	goto X
x:
	h = 0
	cl = m.G1
	if cl == 2 {
		goto aa
	}
	c = g
	aX = h
	aY = h
	D = h
	ae = h
	E = h
ab:
	cw = m.G1
	if cw == 2 {
		goto ac
	}
	af = h
ad:
	cD = m.G1
	if cD != 0 {
		goto ae
	}
	ag = base.B2i32(c == 0)
af:
	cE = m.G1
	if cE == 0 {
		goto ag
	}
	F = ag
	ah = aY
ah:
	cF = m.G1
	if cF == 0 {
		goto ai
	}
	q = F
	G = ah
	H = D
	I = ae
	J = E
aj:
	cH = m.G1
	a2 = 0
	if base.B2i32(cH == a2)|base.B2i32(af == a2) != 0 {
		goto ak
	}
	al = G
al:
	cK = m.G1
	if cK == 0 {
		goto am
	}
an:
	am = q
	an = al
	ao = H
	ap = I
	aq = J
e:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(af == 1) != 0 {
		goto ao
	}
	a4 = c
ap:
	K = a4
c:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cY = m.G1
	if cY == 1 {
		N = ab
		O = ac
		P = ad
		Q = g
		R = 2
		goto a
	}
	ar = bb
	goto y
aa:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 24
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = cq
	aX = cr
	aY = cv
	D = cs
	ae = ct
	E = cu
	goto ab
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ba
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = a9
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	bb = 0
	goto f
ac:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	af = cC
	goto ad
ae:
	ag = aX
	goto af
ag:
	if ag != 0 {
		K = c
		goto c
	}
	if c&3 != 0 {
		K = c
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = aZ & 2048
	if a0 != 0 {
		K = c
		goto c
	}
	F = aZ & 16789504
	ah = a0
	goto ah
ai:
	if F != 0 {
		am = F
		an = ah
		ao = D
		ap = ae
		aq = E
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = c + 16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak <= ai {
		am = ai
		an = ak
		ao = D
		ap = aj
		aq = E
		goto e
	}
	a1 = c + 20
	cG = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = ai
	G = ak
	H = cG
	I = aj
	J = a1
	goto aj
ak:
	m.StepsLeft = b - 1
	cI = Fn4606(m, H, q, 4, G)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a5 = q
		a6 = G
		a7 = H
		a8 = I
		a9 = J
		ba = 0
		goto g
	}
	al = cI
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	goto an
ao:
	m.StepsLeft = b - 1
	cM = Fn6070(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cN = m.G1
	if cN == a3 {
		a5 = am
		a6 = an
		a7 = ao
		a8 = ap
		a9 = aq
		ba = a3
		goto g
	}
	a4 = cM
	goto ap
aq:
	bb = K
	goto f
z:
	m.G0 = S
	m.StepsLeft = b
	return ar
B:
	bf = 0
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	at = 4
	bh = bf
as:
	c8 = m.G1
	if c8 == 2 {
		goto at
	}
	bi = bf
au:
	df = m.G1
	if df == 0 {
		goto av
	}
	au = at
	av = bh
aw:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(bi == bj) != 0 {
		goto ax
	}
ay:
	dk = m.G1
	if dk == 0 {
		goto az
	}
aA:
	du = m.G1
	if du == 1 {
		N = bc
		O = bd
		P = as
		Q = be
		R = 3
		goto a
	}
	goto C
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	at = c6
	bh = c7
	goto as
aB:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = au
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = av
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	goto aA
at:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bi = de
	goto au
av:
	dg = m.G0
	L = dg - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = as
	dh = *(*int32)(unsafe.Add(a, _consts[6]))
	au = dh
	av = L
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3986(m, au, 16958485, av)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bh, bi, bj, bk, bl, C, bm, bn, bo, bp, e, p, aB, Y, bq int32
	var br, bs, bt, bu, bv, bw, i, bx, by, aC, d, bz, bA, aD, D, bB int32
	var bC, bD, bE, bF, E, bG, bH, bI, bJ, F, Z, aa, ab, bK, bL, bM int32
	var bN, bO, bP, bQ, ac, bR, bS, G, bT, aE, aF, bU, bV, q, bW, bX int32
	var bY, bZ, ad, ae, af, b0, b1, aG, b2, aH, b3, aI, aJ, aK, aL, aM int32
	var b4, b5, b6, b7, b8, b9, H, ca, cb, cc, aN, cd, aO, ag, ce, cf int32
	var I, j, cg, ch, aP, ci, J, cj, K, ck, ah, cl, cm, cn, co, cp int32
	var k, cq, cr, cs, ct, cu, cv, h, L, ai, N, aQ, aR, cw, cx, cy int32
	var cz, cA, cB, cC, aS, cD, cE, aT, O, c, cF, aU, aV, cG, aW, aj int32
	var ak, al, cH, aX, cI, cJ, am, cK, cL, cM, an, cN, cO, cP, cQ, cR int32
	var cS, cT, l, cU, cV, cW, aY, cX, aZ, cY, r, cZ, ao, c0, c1, c2 int32
	var c3, c4, P, c5, c6, c7, c8, f, s, a0, a1, c9, da, db, dc, dd int32
	var de, df, n, dg, dh, di, t, Q, dj, a2, dk, dl, R, dm, dn, o int32
	var do, dp, a3, dq, g, dr, ap, ds, aq, a4, ar, dt, du, dv, as, dw int32
	var at, a5, dx, a6, S, dy, dz, dA, dB, au, dC, dD, dE, u, v, w int32
	var x, dF, dG, dH, dI, dJ, dK, T, dL, dM, dN, a7, dO, av, dP, a8 int32
	var a9, dQ, dR, ba, U, bb, dS, aw, dT, dU, dV, dW, dX, dY, ax, dZ int32
	var d0, d1, V, ay, az, d2, d3, d4, d5, d6, d7, d8, d9, bc, bd, ea int32
	var eb, be, ec, ed, ee, ef, eg, eh, ei, aA, ej, ek, el, bf, em, bg int32
	var en, y, z, A, B, eo, ep, eq, er, es, et, W, eu, ev, ew int32
	X = 0
	bh = m.G1
	if bh == 2 {
		goto j
	}
	e = l0
	p = l1
	aB = X
	Y = X
k:
	bq = m.G1
	if bq == 2 {
		goto l
	}
	i = X
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	d = aB
o:
	bz = m.G1
	if bz|p != 0 {
		goto p
	}
	ag = 2
q:
	ce = m.G1
	if ce == 0 {
		goto r
	}
	I = ag
	j = Y
s:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	J = I
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	K = J
w:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	aZ = K
y:
	cY = m.G1
	if cY != 0 {
		goto z
	}
	r = d + 15
A:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	av = e
C:
	dP = m.G1
	if dP == 0 {
		U = av
		bb = r
		goto D
	}
	a8 = av
	a9 = r
E:
	dQ = m.G1
	if dQ == 0 {
		goto F
	}
	ba = a8
G:
	U = ba
	bb = a9
D:
	dS = m.G1
	if dS != 0 {
		goto H
	}
	aw = d + 8
I:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
	bg = U
K:
	en = m.G1
	if en == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = bm
	p = bp
	aB = bn
	Y = bo
	goto k
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = B
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = A
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	m.StepsLeft = b
	return 0
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	i = bw
	goto m
n:
	by = m.G0
	aC = by - 32
	m.G0 = aC
	d = aC
	goto o
p:
	bA = m.G1
	aD = 0
	if base.B2i32(bA == aD)|base.B2i32(i == aD) != 0 {
		goto M
	}
	aO = p
N:
	ag = aO
	goto q
M:
	D = 0
	bB = m.G1
	if bB == 2 {
		goto O
	}
	F = p
	Z = D
	aa = D
	ab = D
P:
	bK = m.G1
	if bK == 2 {
		goto Q
	}
	ac = D
R:
	bR = m.G1
	if bR == 0 {
		goto S
	}
	G = F
T:
	bT = m.G1
	aE = 0
	if base.B2i32(bT == aE)|base.B2i32(ac == aE) != 0 {
		goto U
	}
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
	q = G
X:
	bW = m.G1
	if bW == 0 {
		goto Y
	}
	ad = Z
	ae = aa
	af = ab
Z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(ac == 1) != 0 {
		goto aa
	}
	aH = q
ab:
	b3 = m.G1
	if b3 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		y = e
		z = p
		A = Y
		B = 0
		goto a
	}
	aO = aN
	goto N
O:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	bH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bG
	Z = bJ
	aa = bH
	ab = bI
	goto P
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aM
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aI
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aJ
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	aN = 0
	goto c
Q:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ac = bQ
	goto R
S:
	if F != 0 {
		q = F
		goto X
	}
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	G = bS
	goto T
U:
	aF = 0
	m.StepsLeft = b - 1
	Fn3986(m, G, 16845204, aF)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aI = G
		aJ = Z
		aK = aa
		aL = ab
		aM = aF
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bX = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	bY = Fn9833(m, q)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, _consts[55]))
	ad = bY
	ae = bZ
	af = bX
	goto Z
aa:
	m.StepsLeft = b - 1
	b1 = Fn7520(m, af, q, ad, ae)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b2 = m.G1
	if b2 == aG {
		aI = q
		aJ = ad
		aK = ae
		aL = af
		aM = aG
		goto d
	}
	aH = b1
	goto ab
ac:
	aN = aH
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	cf = *(*int32)(unsafe.Add(a, _consts[56]))
	I = cf
	j = d + 28
	goto s
t:
	m.StepsLeft = b - 1
	ch = Fn7457(m, I, e, j)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ci = m.G1
	if ci == aP {
		y = e
		z = I
		A = j
		B = aP
		goto a
	}
	J = ch
	goto u
v:
	if J != 0 {
		a8 = e
		a9 = J
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	K = d + 15
	goto w
x:
	ah = 0
	cl = m.G1
	if cl == 2 {
		goto ad
	}
	h = K
	L = 13
	ai = 16903771
	N = d
	aQ = ah
	aR = ah
ae:
	cw = m.G1
	if cw == 2 {
		goto af
	}
	aS = ah
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	O = aQ
	c = aR
ai:
	cF = m.G1
	if cF == 0 {
		goto aj
	}
	ak = L
	al = O
ak:
	cH = m.G1
	aX = 0
	if base.B2i32(cH == aX)|base.B2i32(aS == aX) != 0 {
		goto al
	}
	am = al
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
ao:
	an = am
e:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cX = m.G1
	if cX == 1 {
		y = e
		z = K
		A = j
		B = 2
		goto a
	}
	aZ = aY
	goto y
ad:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 24
	cp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+20))
	h = cq
	L = cr
	ai = cs
	N = ct
	aQ = cv
	aR = cu
	goto ae
aq:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = al
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 24
	aY = 0
	goto f
af:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aS = cC
	goto ag
ah:
	cE = m.G0
	aT = cE - 32
	m.G0 = aT
	O = base.B2i32(h == 0)
	c = aT
	goto ai
aj:
	if O == 0 {
		goto ar
	}
	aV = O
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	cG = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4148
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aW
	if h != 0 {
		goto at
	}
	aj = aW
au:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = c + 4
	al = aV
	goto ak
ar:
	aU = -1
	if L <= 0 {
		an = aU
		goto e
	}
	aV = aU
	goto as
at:
	aj = L - 1
	goto au
al:
	m.StepsLeft = b - 1
	cI = Fn7436(m, ak, ai, N)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aq
	}
	am = cI
	goto am
an:
	if h == 0 {
		an = am
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(cM)
	goto ao
ap:
	m.G0 = c + 32
	aY = an
	goto f
z:
	r = aZ
	goto A
B:
	ao = 0
	c0 = m.G1
	if c0 == 2 {
		goto av
	}
	f = e
	s = r
	a0 = ao
	a1 = ao
aw:
	c9 = m.G1
	if c9 == 2 {
		goto ax
	}
	n = ao
ay:
	dg = m.G1
	if dg == 0 {
		goto az
	}
	t = a0
	Q = a1
aA:
	dj = m.G1
	a2 = 0
	if base.B2i32(dj == a2)|base.B2i32(n == a2) != 0 {
		goto aB
	}
	R = s
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
	o = Q
aE:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(n == 1) != 0 {
		goto aF
	}
	g = R
aG:
	dr = m.G1
	if dr != 0 {
		goto aH
	}
	ap = base.B2i32(f != 26)
aI:
	ds = m.G1
	if ds == 0 {
		goto aJ
	}
	ar = ap
aK:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(n == 2) != 0 {
		goto aL
	}
	as = ar
aM:
	dw = m.G1
	if dw == 0 {
		S = as
		goto aN
	}
	at = as
g:
	a5 = 1
	dx = m.G1
	if dx != 0 {
		goto aO
	}
	a6 = f<<(uint(a5)%32) | a5
aP:
	S = a6
aN:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(n == 3) != 0 {
		goto aQ
	}
aR:
	dA = m.G1
	if dA == 0 {
		goto aS
	}
	au = S
aT:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(n == 4) != 0 {
		goto aU
	}
aV:
	dE = m.G1
	if dE == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dO = m.G1
	if dO == 1 {
		y = e
		z = r
		A = j
		B = 3
		goto a
	}
	av = a7
	goto C
av:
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
	f = c5
	s = c8
	a0 = c6
	a1 = c7
	goto aw
b:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = x
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = w
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	a7 = 0
	goto h
ax:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	n = df
	goto ay
az:
	dh = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	di = Fn9833(m, s)
	a = m.M
	b = m.StepsLeft
	t = dh
	Q = di
	goto aA
aB:
	m.StepsLeft = b - 1
	dk = Fn7932(m, s, Q)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		u = s
		v = t
		w = Q
		x = 0
		goto b
	}
	R = dk
	goto aC
aD:
	dn = *(*int32)(unsafe.Add(a, _consts[58]))
	o = dn
	goto aE
aF:
	m.StepsLeft = b - 1
	dp = Fn3417(m, t, R, o)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dq = m.G1
	if dq == a3 {
		u = R
		v = t
		w = o
		x = a3
		goto b
	}
	g = dp
	goto aG
aH:
	ap = t
	goto aI
aJ:
	if ap != 0 {
		goto aX
	}
	aq = 18718840
aY:
	*(*int32)(unsafe.Add(a, uint32(aq))) = g
	at = aq
	goto g
aZ:
	a4 = base.B2i32(0 <= f+1073741824)
	if 0 <= f+1073741824 {
		at = a4
		goto g
	}
	ar = a4
	goto aK
aX:
	if f != 6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = g
	aq = 18718836
	goto aY
aL:
	m.StepsLeft = b - 1
	du = Fn3262(m, f)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		u = g
		v = ar
		w = o
		x = 2
		goto b
	}
	as = du
	goto aM
aO:
	a6 = at
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn8551(m, g, 16836409, S)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		u = g
		v = S
		w = o
		x = 3
		goto b
	}
	goto aR
aS:
	dB = *(*int32)(unsafe.Add(a, _consts[56]))
	au = dB
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn7464(m, au, f, g)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		u = g
		v = au
		w = o
		x = 4
		goto b
	}
	goto aV
aW:
	a7 = g
	goto h
F:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ba = dR
	goto G
H:
	aw = bb
	goto I
J:
	dU = m.G1
	if dU == 2 {
		goto a0
	}
	V = 1
	ay = aw
	az = U
a1:
	d2 = m.G1
	d3 = m.G1
	if d3 == 2 {
		goto a2
	}
	bc = 0
a3:
	if base.B2i32(d2 == 0)|base.B2i32(bc == 0) != 0 {
		goto a4
	}
	be = V
a5:
	ec = m.G1
	if ec == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	em = m.G1
	if em == 1 {
		y = U
		z = aw
		A = j
		B = 4
		goto a
	}
	bg = bf
	goto K
a0:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	V = dZ
	ay = d0
	az = d1
	goto a1
a7:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bd
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = V
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	bf = 0
	goto i
a2:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bc = d9
	goto a3
a4:
	bd = 0
	m.StepsLeft = b - 1
	ea = Fn6079(m, V, ay, az, bd)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto a7
	}
	be = ea
	goto a5
a6:
	bf = be
	goto i
L:
	m.G0 = d + 32
	m.StepsLeft = b
	return bg
}
func Fn4086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, d, c, Y, Z, aN int32
	var aO, aP, aQ, aR, aS, aT, g, aU, aV, aW, s, aX, t, aY, aa, u int32
	var aZ, E, h, ab, ac, ad, ae, F, af, ag, ah, G, ai, aj, a0, j int32
	var ak, k, v, a1, al, a2, a3, w, a4, a5, i, a6, a7, a8, a9, ba int32
	var bb, H, bc, bd, be, I, J, x, bf, bg, bh, bi, bj, bk, bl, K int32
	var bm, am, bn, bo, y, bp, an, bq, br, ao, ap, bs, bt, bu, bv, bw int32
	var bx, L, by, bz, bA, aq, ar, bB, e, bC, N, bD, O, as, P, bE int32
	var Q, bF, bG, bH, bI, bJ, R, bK, bL, bM, l, at, au, bN, bO, bP int32
	var bQ, bR, bS, bT, av, bU, aw, bV, z, A, bW, ax, S, bX, bY, f int32
	var bZ, T, ay, b0, az, aA, b1, b2, b3, b4, b5, b6, U, b7, b8, b9 int32
	var aB, ca, V, cb, W, aC, cc, aD, B, cd, ce, cf, cg, X, ch, ci int32
	var cj, n, o, p, q, ck, cl, cm, cn, co, cp, C, cq, cr, cs int32
	D = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	d = l0
	c = l1
	Y = D
	Z = D
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	g = D
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	k = Y
	v = Z
m:
	a1 = m.G1
	al = 0
	if base.B2i32(a1 == al)|base.B2i32(g == al) != 0 {
		goto n
	}
	w = c
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	i = v
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	e = w
s:
	bC = m.G1
	if bC != 0 {
		goto t
	}
	N = base.B2i32(d != 26)
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	P = N
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	V = P
y:
	cb = m.G1
	if cb == 0 {
		B = V
		goto z
	}
	W = V
d:
	aC = 1
	cc = m.G1
	if cc != 0 {
		goto A
	}
	aD = d<<(uint(aC)%32) | aC
B:
	B = aD
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	X = B
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	cj = m.G1
	if cj == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aJ
	c = aM
	Y = aK
	Z = aL
	goto i
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = q
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	g = aT
	goto k
l:
	aV = *(*int32)(unsafe.Add(a, _consts[57]))
	if c&3 == 0 {
		h = c
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aW == 0 {
		goto J
	}
	s = c + 1
	if s&3 == 0 {
		h = s
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX == 0 {
		j = s
		goto c
	}
	t = c + 2
	if t&3 == 0 {
		h = t
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aY == 0 {
		j = t
		goto c
	}
	aa = 3
	u = c + aa
	if u&aa == 0 {
		h = u
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aZ == 0 {
		j = u
		goto c
	}
	E = c + 4
	if E&3 != 0 {
		j = E
		goto c
	}
	h = E
b:
	ab = h - 5
	ac = h - 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 4
	ae = ab + ad
	F = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = F
		goto K
	}
	ah = ae
	G = F
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a0 != 0 {
		ah = aj
		G = G + ai
		goto L
	}
	j = aj
c:
	ak = j - c
M:
	k = aV
	v = ak
	goto m
J:
	ak = 0
	goto M
n:
	m.StepsLeft = b - 1
	a2 = Fn7932(m, c, v)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		n = c
		o = k
		p = v
		q = 0
		goto a
	}
	w = a2
	goto o
p:
	a5 = *(*int32)(unsafe.Add(a, _consts[58]))
	i = a5
	goto q
r:
	a7 = m.G1
	if a7 == 2 {
		goto N
	}
	I = k
	J = w
	x = i
O:
	bf = m.G1
	if bf == 2 {
		goto P
	}
	K = 0
Q:
	bm = m.G1
	am = 0
	if base.B2i32(bm == am)|base.B2i32(K == am) != 0 {
		goto R
	}
	y = x
S:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(K == 1) != 0 {
		goto T
	}
U:
	br = m.G1
	if br == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = 1
	bB = m.G1
	if bB == ar {
		n = w
		o = k
		p = i
		q = ar
		goto a
	}
	e = aq
	goto s
N:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	bd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	be = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = bc
	J = bd
	x = be
	goto O
f:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ap
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(L))) = I
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	aq = 0
	goto e
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	K = bl
	goto Q
R:
	m.StepsLeft = b - 1
	bn = Fn3416(m, I, J, x)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ao = x
		ap = 0
		goto f
	}
	y = bn
	goto S
T:
	m.StepsLeft = b - 1
	Fn8799(m, y)
	a = m.M
	b = m.StepsLeft
	an = 1
	bq = m.G1
	if bq == an {
		ao = y
		ap = an
		goto f
	}
	goto U
V:
	aq = y
	goto e
t:
	N = k
	goto u
v:
	if N != 0 {
		goto W
	}
	O = 18718840
X:
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	W = O
	goto d
Y:
	as = base.B2i32(0 <= d+1073741824)
	if 0 <= d+1073741824 {
		W = as
		goto d
	}
	P = as
	goto w
W:
	if d != 6 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = e
	O = 18718836
	goto X
x:
	Q = 0
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	l = d
	at = Q
	au = Q
aa:
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	av = Q
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
	z = at
	A = au
ae:
	bW = m.G1
	ax = 0
	if base.B2i32(bW == ax)|base.B2i32(av == ax) != 0 {
		goto af
	}
	f = z
ag:
	bZ = m.G1
	if bZ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ca = m.G1
	if ca == 1 {
		n = e
		o = P
		p = i
		q = 2
		goto a
	}
	V = aB
	goto y
Z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+8))
	l = bK
	at = bL
	au = bM
	goto aa
ai:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = A
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	aB = 0
	goto g
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	av = bT
	goto ac
ad:
	aw = l >> 31
	bV = *(*int32)(unsafe.Add(a, _consts[4]))
	z = bV
	A = aw ^ l - aw
	goto ae
af:
	S = 1
	m.StepsLeft = b - 1
	bX = Fn3245(m, z, S, S)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == S {
		goto ai
	}
	f = bX
	goto ag
ah:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T&16384 != 0 {
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = A
	az = T
	aA = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aA
	if l < 0 {
		goto al
	}
am:
	aB = f
	goto g
aj:
	ay = T&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	az = ay
	aA = A
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(f))) = az & -8193
	goto am
A:
	aD = W
	goto B
C:
	m.StepsLeft = b - 1
	Fn8551(m, e, 16836409, B)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = e
		o = B
		p = i
		q = 3
		goto a
	}
	goto D
E:
	cg = *(*int32)(unsafe.Add(a, _consts[56]))
	X = cg
	goto F
G:
	m.StepsLeft = b - 1
	Fn7464(m, X, d, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		n = e
		o = X
		p = i
		q = 4
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return e
}
func Fn4383(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, w, ae, af, ag, c, i, D, ah, ai, aj int32
	var ak, al, am, an, j, ao, d, ap, aq, E, F, G, e, f, ar, x int32
	var H, as, I, at, au, av, J, aw, o, ax, y, K, p, ay, L, az int32
	var aA, aB, aC, aD, N, aE, aF, q, O, aG, aH, aI, aJ, aK, aL, aM int32
	var P, aN, aO, r, aP, Q, z, aQ, aR, g, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, U, V, a3, A, a4, h, k, l int32
	var a5, a6, a7, W, X, Y, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	i = n
	D = n
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	j = n
g:
	ao = m.G1
	if ao != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	G = n
	e = i
	f = d
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
m:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(j == I) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	p = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	A = p
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	h = A
	k = e
	l = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	W = h
	X = k
	Y = l
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = W
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ae
	i = ag
	D = af
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = t
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	m.StepsLeft = b
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	j = an
	goto g
h:
	d = D
	goto i
j:
	if d != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	e = E
	f = F
	goto k
l:
	x = G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17966648 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, f, 17966648)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = c
		t = e
		u = f
		v = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	J = c + 20
	if e&1 == 0 {
		goto G
	}
	o = J
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o+144))))
	if ax == 0 {
		W = o
		X = e
		Y = f
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if uint32(y) <= 1073741823 {
		goto I
	}
	p = y
	goto s
G:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aw
	goto H
I:
	K = 1
	m.StepsLeft = b
	return y<<(uint(K)%32) | K
t:
	L = 0
	az = m.G1
	if az == 2 {
		goto J
	}
	q = p
	O = L
K:
	aG = m.G1
	if aG == 2 {
		goto L
	}
	P = L
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	r = O
O:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(P == Q) != 0 {
		goto P
	}
	g = r
Q:
	aS = m.G1
	if aS == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a3 = m.G1
	if a3 == V {
		s = p
		t = e
		u = f
		v = V
		goto a
	}
	A = U
	goto u
J:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = aE
	O = aF
	goto K
S:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto c
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aM
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn3245(m, r, z, z)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == z {
		goto S
	}
	g = aQ
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&16384 != 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = q
	S = 1
U:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = S
	U = g
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = R&-16744449 | 32768
	S = q
	goto U
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, h, 16798736)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = h
		t = k
		u = l
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn3986(m, B, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = X
		u = Y
		v = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4385(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, w, ae, af, ag, c, i, D, ah, ai, aj int32
	var ak, al, am, an, j, ao, d, ap, aq, E, F, G, e, f, ar, x int32
	var H, as, I, at, au, av, J, aw, o, ax, y, K, p, ay, L, az int32
	var aA, aB, aC, aD, N, aE, aF, q, O, aG, aH, aI, aJ, aK, aL, aM int32
	var P, aN, aO, r, aP, Q, z, aQ, aR, g, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, U, V, a3, A, a4, h, k, l int32
	var a5, a6, a7, W, X, Y, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	i = n
	D = n
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	j = n
g:
	ao = m.G1
	if ao != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	G = n
	e = i
	f = d
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
m:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(j == I) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	p = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	A = p
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	h = A
	k = e
	l = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	W = h
	X = k
	Y = l
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = W
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ae
	i = ag
	D = af
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = t
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	m.StepsLeft = b
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	j = an
	goto g
h:
	d = D
	goto i
j:
	if d != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	e = E
	f = F
	goto k
l:
	x = G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17966648 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, f, 17966648)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = c
		t = e
		u = f
		v = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	J = c + 20
	if e&1 == 0 {
		goto G
	}
	o = J
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o+144))))
	if ax == 0 {
		W = o
		X = e
		Y = f
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if uint32(y) <= 1073741823 {
		goto I
	}
	p = y
	goto s
G:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aw
	goto H
I:
	K = 1
	m.StepsLeft = b
	return y<<(uint(K)%32) | K
t:
	L = 0
	az = m.G1
	if az == 2 {
		goto J
	}
	q = p
	O = L
K:
	aG = m.G1
	if aG == 2 {
		goto L
	}
	P = L
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	r = O
O:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(P == Q) != 0 {
		goto P
	}
	g = r
Q:
	aS = m.G1
	if aS == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a3 = m.G1
	if a3 == V {
		s = p
		t = e
		u = f
		v = V
		goto a
	}
	A = U
	goto u
J:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = aE
	O = aF
	goto K
S:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto c
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aM
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn3245(m, r, z, z)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == z {
		goto S
	}
	g = aQ
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&16384 != 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = q
	S = 1
U:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = S
	U = g
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = R&-16744449 | 32768
	S = q
	goto U
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, h, 16798736)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = h
		t = k
		u = l
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn3986(m, B, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = X
		u = Y
		v = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4386(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, w, ae, af, ag, c, i, D, ah, ai, aj int32
	var ak, al, am, an, j, ao, d, ap, aq, E, F, G, e, f, ar, x int32
	var H, as, I, at, au, av, J, aw, o, ax, y, K, p, ay, L, az int32
	var aA, aB, aC, aD, N, aE, aF, q, O, aG, aH, aI, aJ, aK, aL, aM int32
	var P, aN, aO, r, aP, Q, z, aQ, aR, g, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, U, V, a3, A, a4, h, k, l int32
	var a5, a6, a7, W, X, Y, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	i = n
	D = n
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	j = n
g:
	ao = m.G1
	if ao != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	G = n
	e = i
	f = d
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
m:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(j == I) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	p = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	A = p
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	h = A
	k = e
	l = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	W = h
	X = k
	Y = l
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = W
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ae
	i = ag
	D = af
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = t
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	m.StepsLeft = b
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	j = an
	goto g
h:
	d = D
	goto i
j:
	if d != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	e = E
	f = F
	goto k
l:
	x = G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17966648 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, f, 17966648)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = c
		t = e
		u = f
		v = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	J = c + 20
	if e&1 == 0 {
		goto G
	}
	o = J
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o+144))))
	if ax == 0 {
		W = o
		X = e
		Y = f
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+32)))
	if uint32(y) <= 1073741823 {
		goto I
	}
	p = y
	goto s
G:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aw
	goto H
I:
	K = 1
	m.StepsLeft = b
	return y<<(uint(K)%32) | K
t:
	L = 0
	az = m.G1
	if az == 2 {
		goto J
	}
	q = p
	O = L
K:
	aG = m.G1
	if aG == 2 {
		goto L
	}
	P = L
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	r = O
O:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(P == Q) != 0 {
		goto P
	}
	g = r
Q:
	aS = m.G1
	if aS == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a3 = m.G1
	if a3 == V {
		s = p
		t = e
		u = f
		v = V
		goto a
	}
	A = U
	goto u
J:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = aE
	O = aF
	goto K
S:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto c
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aM
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn3245(m, r, z, z)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == z {
		goto S
	}
	g = aQ
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&16384 != 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = q
	S = 1
U:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = S
	U = g
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = R&-16744449 | 32768
	S = q
	goto U
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, h, 16798736)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = h
		t = k
		u = l
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn3986(m, B, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = X
		u = Y
		v = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4389(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, w, ae, af, ag, c, i, D, ah, ai, aj int32
	var ak, al, am, an, j, ao, d, ap, aq, E, F, G, e, f, ar, x int32
	var H, as, I, at, au, av, J, aw, o, ax, y, K, p, ay, L, az int32
	var aA, aB, aC, aD, N, aE, aF, q, O, aG, aH, aI, aJ, aK, aL, aM int32
	var P, aN, aO, r, aP, Q, z, aQ, aR, g, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, U, V, a3, A, a4, h, k, l int32
	var a5, a6, a7, W, X, Y, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	i = n
	D = n
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	j = n
g:
	ao = m.G1
	if ao != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	G = n
	e = i
	f = d
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
m:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(j == I) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	p = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	A = p
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	h = A
	k = e
	l = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	W = h
	X = k
	Y = l
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = W
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ae
	i = ag
	D = af
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = t
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	m.StepsLeft = b
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	j = an
	goto g
h:
	d = D
	goto i
j:
	if d != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	e = E
	f = F
	goto k
l:
	x = G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17966648 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, f, 17966648)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = c
		t = e
		u = f
		v = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	J = c + 20
	if e&1 == 0 {
		goto G
	}
	o = J
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o+144))))
	if ax == 0 {
		W = o
		X = e
		Y = f
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if uint32(y) <= 1073741823 {
		goto I
	}
	p = y
	goto s
G:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aw
	goto H
I:
	K = 1
	m.StepsLeft = b
	return y<<(uint(K)%32) | K
t:
	L = 0
	az = m.G1
	if az == 2 {
		goto J
	}
	q = p
	O = L
K:
	aG = m.G1
	if aG == 2 {
		goto L
	}
	P = L
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	r = O
O:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(P == Q) != 0 {
		goto P
	}
	g = r
Q:
	aS = m.G1
	if aS == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a3 = m.G1
	if a3 == V {
		s = p
		t = e
		u = f
		v = V
		goto a
	}
	A = U
	goto u
J:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = aE
	O = aF
	goto K
S:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto c
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aM
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn3245(m, r, z, z)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == z {
		goto S
	}
	g = aQ
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&16384 != 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = q
	S = 1
U:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = S
	U = g
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = R&-16744449 | 32768
	S = q
	goto U
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, h, 16798736)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = h
		t = k
		u = l
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn3986(m, B, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = X
		u = Y
		v = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4392(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, P, Q, R, S, T, q, U, V, W, c, C, i, X, Y, Z int32
	var aa, ab, ac, ad, j, ae, e, af, ag, D, E, f, F, g, ah, z int32
	var G, ai, H, aj, ak, al, I, am, k, an, ao, r, ap, aq, J, ar int32
	var A, as, h, l, n, at, au, av, K, L, N, aw, ax, B, ay, az int32
	var aA, s, t, u, v, aB, aC, aD, aE, aF, aG, w, aH, aI, aJ int32
	var aK, d, aL, x, o, O, y int64
	p = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	C = p
	i = p
	d = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	j = p
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	f = e
	F = p
	g = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	H = 0
	if base.B2i32(ai == H)|base.B2i32(j == H) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	r = c
	x = d
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	A = r
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	h = A
	l = f
	n = g
	o = x
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	K = h
	L = l
	N = n
	O = o
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	B = K
A:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(q)+12))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = U
	C = W
	i = V
	d = aK
	goto d
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = v
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = y
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
	m.StepsLeft = b
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = ad
	goto f
g:
	e = C
	goto h
i:
	if e != 0 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	if c&3 != 0 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	f = E
	F = E
	g = D
	goto j
k:
	z = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17966648 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if G != 0 {
		z = G
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, f, 17966648)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		s = c
		t = f
		u = g
		y = d
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if g&1 == 0 {
		goto F
	}
	k = I
G:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k+144))))
	if an == 0 {
		K = k
		L = f
		N = g
		O = d
		goto y
	}
	aL = *(*int64)(unsafe.Add(a, uint32(k+88)))
	ao = *(*int32)(unsafe.Add(a, uint32(k+96)))
	r = ao
	x = aL
	goto r
F:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	k = am
	goto G
s:
	m.StepsLeft = b - 1
	aq = Fn8206(m, x, r)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		s = r
		t = f
		u = g
		y = x
		v = J
		goto a
	}
	A = aq
	goto t
u:
	m.StepsLeft = b
	return A
v:
	m.StepsLeft = b - 1
	Fn4013(m, h, 16798736)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		s = h
		t = l
		u = n
		y = o
		v = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ax = *(*int32)(unsafe.Add(a, _consts[60]))
	B = ax
	goto A
B:
	m.StepsLeft = b - 1
	Fn3986(m, B, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = B
		t = L
		u = N
		y = O
		v = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4393(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, P, Q, R, S, T, q, U, V, W, c, C, i, X, Y, Z int32
	var aa, ab, ac, ad, j, ae, e, af, ag, D, E, f, F, g, ah, z int32
	var G, ai, H, aj, ak, al, I, am, k, an, ao, r, ap, aq, J, ar int32
	var A, as, h, l, n, at, au, av, K, L, N, aw, ax, B, ay, az int32
	var aA, s, t, u, v, aB, aC, aD, aE, aF, aG, w, aH, aI, aJ int32
	var aK, d, aL, x, o, O, y int64
	p = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	C = p
	i = p
	d = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	j = p
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	f = e
	F = p
	g = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	H = 0
	if base.B2i32(ai == H)|base.B2i32(j == H) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	r = c
	x = d
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	A = r
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	h = A
	l = f
	n = g
	o = x
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	K = h
	L = l
	N = n
	O = o
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	B = K
A:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(q)+12))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = U
	C = W
	i = V
	d = aK
	goto d
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = v
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = y
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
	m.StepsLeft = b
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = ad
	goto f
g:
	e = C
	goto h
i:
	if e != 0 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	if c&3 != 0 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	f = E
	F = E
	g = D
	goto j
k:
	z = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17966648 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if G != 0 {
		z = G
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, f, 17966648)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		s = c
		t = f
		u = g
		y = d
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if g&1 == 0 {
		goto F
	}
	k = I
G:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k+144))))
	if an == 0 {
		K = k
		L = f
		N = g
		O = d
		goto y
	}
	aL = *(*int64)(unsafe.Add(a, uint32(k+104)))
	ao = *(*int32)(unsafe.Add(a, uint32(k+112)))
	r = ao
	x = aL
	goto r
F:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	k = am
	goto G
s:
	m.StepsLeft = b - 1
	aq = Fn8206(m, x, r)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		s = r
		t = f
		u = g
		y = x
		v = J
		goto a
	}
	A = aq
	goto t
u:
	m.StepsLeft = b
	return A
v:
	m.StepsLeft = b - 1
	Fn4013(m, h, 16798736)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		s = h
		t = l
		u = n
		y = o
		v = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ax = *(*int32)(unsafe.Add(a, _consts[60]))
	B = ax
	goto A
B:
	m.StepsLeft = b - 1
	Fn3986(m, B, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = B
		t = L
		u = N
		y = O
		v = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, R, S, T, U, V, e, W, X, Y, Z, aa, ab, h, k, l int32
	var y, z, A, ac, ad, ae, af, ag, ah, ai, q, aj, ak, n, B, C int32
	var al, am, an, i, o, f, ao, D, r, ap, aq, b, ar, as, s, d int32
	var t, p, u, at, E, v, w, x, au, F, G, H, I, J, av, K int32
	var aw, ax, L, N, O, P, Q, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG int32
	j = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	h = l0
	k = l1
	l = l2
	y = j
	z = j
	A = j
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	q = j
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	i = y
	o = z
	f = A
i:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(q == D) != 0 {
		goto j
	}
	b = l
k:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if b&3 != 0 {
		t = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d&31 != 26 {
		t = d
		goto a
	}
	if d&127002 == 53274 {
		t = d
		goto a
	}
	if k&268435456 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d & -131078
	v = s
	w = d
	x = f
b:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	F = v
	G = w
	H = x
	I = base.B2i32(au&64 == 0)
n:
	if I != 0 {
		goto o
	}
	J = 1
p:
	if J != 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = W
	k = ab
	l = X
	y = Y
	z = Z
	A = aa
	goto e
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = Q
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
	m.StepsLeft = c
	return 0
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = ai
	goto g
h:
	ak = m.G0
	n = ak - 16
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	C = 12
	al = *(*int32)(unsafe.Add(a, uint32(B+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+C)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	i = an
	o = n
	f = n + C
	goto i
j:
	r = 1
	m.StepsLeft = c - 1
	ap = Fn4453(m, i, h, r, r, l, f)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == r {
		L = h
		N = l
		O = i
		P = f
		Q = 0
		goto c
	}
	b = ap
	goto k
l:
	F = h
	G = i
	H = f
	I = h
	goto n
a:
	p = int32(uint32(s-12) >> 2)
	u = 127
	at = base.B2i32(uint32(p) < uint32(u))
	if uint32(p) < uint32(u) {
		goto t
	}
	E = u
u:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k&-66584577 | E<<19
	v = p
	w = t
	x = at
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = d | 131072
	v = s
	w = d
	x = f
	goto b
t:
	E = p
	goto u
o:
	J = ar
	goto p
q:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
w:
	goto r
v:
	m.StepsLeft = c - 1
	Fn4454(m, b)
	a = m.M
	c = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		L = F
		N = b
		O = G
		P = H
		Q = K
		goto c
	}
	goto w
s:
	m.G0 = o + 16
	m.StepsLeft = c
	return b
}
func Fn4504(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, e, A, o int32
	var B, C, D, ag, ah, ai, aj, ak, al, am, p, an, ao, E, q, i int32
	var ap, r, F, j, G, aq, s, H, ar, h, t, I, as, u, k, v int32
	var at, au, J, av, aw, ax, ay, K, az, L, aA, N, w, O, aB, f int32
	var x, l, n, aC, P, aD, Q, aE, aF, aG, aH, aI, y, z, aJ, R int32
	var aK, aL, aM, S, T, U, aN, aO, aP, aQ, aR, aS, g, aT, aU, aV int32
	c = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	e = l0
	A = c
	o = c
	B = c
	C = c
	D = c
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	p = c
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	q = B
	i = D
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	f = A
	x = o
	l = q
	n = C
k:
	aC = m.G1
	if f != 0 {
		goto l
	}
	P = 1
m:
	if P != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	y = x
	z = l
q:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
a:
	aM = m.G1
	if aM == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = aa
	A = ab
	o = af
	B = ac
	C = ad
	D = ae
	goto e
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = U
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	p = am
	goto g
h:
	ao = m.G0
	E = ao - 16
	m.G0 = E
	q = base.B2i32(e == 0)
	i = E
	goto i
j:
	if q != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	r = 0
	F = *(*int32)(unsafe.Add(a, _consts[38]))
	if F == r {
		goto w
	}
	h = F
	t = o
x:
	I = h + 156
	if h != 0 {
		goto y
	}
z:
	u = t
	k = h
	v = I
c:
	at = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if at == 1 {
		goto A
	}
B:
	if k == 0 {
		goto C
	}
	K = k + 328
D:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	L = az
E:
	N = u
	w = v
	O = L
F:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	f = aB
	x = N
	l = O
	n = w
	goto k
G:
	aA = *(*int32)(unsafe.Add(a, uint32(h+328)))
	N = t
	w = I
	O = aA
	goto F
w:
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	G = 156
	aq = base.B2i32(j == 0)
	if j == 0 {
		u = aq
		k = r
		v = G
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+28)))
	H = base.B2i32(s == 0)
	if s == 0 {
		u = H
		k = r
		v = G
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s+12)))
	h = ar
	t = H
	goto x
y:
	as = *(*int32)(unsafe.Add(a, _consts[62]))
	if as == 0 {
		goto G
	}
	goto z
A:
	au = *(*int32)(unsafe.Add(a, _consts[37]))
	J = au + 616
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if av != 0 {
		K = J
		goto D
	}
	goto B
C:
	aw = *(*int32)(unsafe.Add(a, _consts[37]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+32)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+328)))
	L = ay
	goto E
l:
	P = aC
	goto m
n:
	aD = m.G1
	Q = 0
	if base.B2i32(aD == Q)|base.B2i32(p == Q) != 0 {
		goto H
	}
I:
	aF = m.G1
	if aF == 0 {
		goto a
	}
	goto o
H:
	m.StepsLeft = b - 1
	Fn4505(m, l, e)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		S = x
		T = l
		U = 0
		goto b
	}
	goto I
p:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f+4)))
	y = aH
	z = aI
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, e, y)
	a = m.M
	b = m.StepsLeft
	R = 1
	aK = m.G1
	if aK == R {
		S = y
		T = z
		U = R
		goto b
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	goto a
u:
	m.G0 = i + 16
	goto v
}
func Fn4531(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, e, c, d, z, Y, A, Z, B, f, C, D, l int32
	var E, n, g, F, G, o, aa, H, I, ab, J, ac, K, h, L, N int32
	var p, O, q, i, P, Q, r, R, j, S, T, s, U, t, k, V int32
	var W, u, X int32
	if l1 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1-4)))
	w = v & 3
	if w == 1 {
		goto b
	}
	x = -8
	if w != 0 {
		goto d
	}
	y = x
e:
	e = v&x + y
f:
	m.StepsLeft = b - 1
	Fn9842(m, l1)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(e) <= 8191 {
		goto g
	}
	if c == 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = I
	if I < c {
		goto h
	}
	K = 0 - c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = h - K
	if uint32(L) <= uint32(h) {
		goto j
	}
	N = 0
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == p {
		goto l
	}
	O = p
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	if h != p {
		goto i
	}
	q = l0 + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	P = i - K
	if uint32(P) <= uint32(i) {
		goto o
	}
	Q = 0
p:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == r {
		goto q
	}
	R = r
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if i != r {
		goto n
	}
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = j - e
	if uint32(S) <= uint32(j) {
		goto s
	}
	T = 0
t:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == s {
		goto u
	}
	U = s
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	if j != s {
		goto a
	}
	t = l0 + 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	V = k - e
	if uint32(V) <= uint32(k) {
		goto x
	}
	W = 0
y:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if k == u {
		goto z
	}
	X = u
A:
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	if k != u {
		goto w
	}
c:
	m.StepsLeft = b
	return
b:
	e = 0
	goto f
d:
	y = -4
	goto e
g:
	d = c - e
	*(*int32)(unsafe.Add(a, _consts[63])) = d
	if 4294950912 < uint32(d+-8192) {
		goto c
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = z
	if z < d {
		goto B
	}
	B = 0 - d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = f - B
	if uint32(C) <= uint32(f) {
		goto D
	}
	D = 0
E:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == l {
		goto F
	}
	E = l
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	if f != l {
		goto C
	}
	n = l0 + 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	F = g - B
	if uint32(F) <= uint32(g) {
		goto I
	}
	G = 0
J:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = base.B2i32(g == o)
	if g == o {
		goto K
	}
	H = o
L:
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if aa == 0 {
		goto H
	}
	goto c
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + d
	A = l0 + 4
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + d
	m.StepsLeft = b
	return
D:
	D = C
	goto E
F:
	E = D
	goto G
I:
	G = F
	goto J
K:
	H = G
	goto L
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab + c
	J = l0 + 4
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + c
	goto a
j:
	N = L
	goto k
l:
	O = N
	goto m
o:
	Q = P
	goto p
q:
	R = Q
	goto r
s:
	T = S
	goto t
u:
	U = T
	goto v
x:
	W = V
	goto y
z:
	X = W
	goto A
}
func Fn4714(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var u, an, ao, ap, aq, ar, r, as, at, au, av, b, c, G, H, aw int32
	var ax, ay, az, aA, aB, aC, v, aD, w, x, aE, I, J, y, s, aF int32
	var K, aG, g, aH, aI, L, N, z, aJ, O, i, aK, aL, aM, aN, aO int32
	var j, aP, aQ, aR, aS, aT, aU, h, k, P, Q, R, S, aV, aW, aX int32
	var aY, aZ, a0, a1, T, a2, U, a3, a4, V, W, X, a5, a6, Y, a7 int32
	var A, B, C, o, Z, a8, a9, aa, ba, bb, ab, bc, bd, ac, D, be int32
	var bf, bg, bh, bi, bj, bk, l, bl, bm, bn, ad, bo, E, bp, d, f int32
	var bq, ae, af, ag, br, p, bs, q, F, bt, bu, ah, bv, ai, bw, aj int32
	var n, bx, ak, al, am, by, bz, bA, bB, bC, bD, t, bE, bF, bG int32
	u = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	b = l0
	c = l1
	G = u
	H = u
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	v = u
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	w = G
	x = H
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	y = w
	s = x
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	z = y
p:
	aJ = m.G1
	O = 0
	if base.B2i32(aJ == O)|base.B2i32(v == O) != 0 {
		goto q
	}
	E = b
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	d = E
	f = z
a:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	F = f
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ai = d
w:
	bw = m.G1
	if bw != 0 {
		goto x
	}
	aj = ai ^ 1
y:
	n = aj
b:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b = as
	c = av
	G = at
	H = au
	goto h
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	m.StepsLeft = e
	return 0
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	v = aC
	goto j
k:
	w = 0
	x = base.B2i32(b == c)
	goto l
m:
	if x != 0 {
		n = w
		goto b
	}
	I = 0
	J = base.B2i32(b == I)
	y = J
	s = J | base.B2i32(b&3 != I)
	goto n
o:
	if s != 0 {
		d = b
		f = y
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = base.B2i32(K&31 != 5)
	if K&31 != 5 {
		d = b
		f = aG
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	if g != aH {
		d = b
		f = g
		goto a
	}
	if c == 0 {
		d = b
		f = g
		goto a
	}
	if c&3 != 0 {
		d = b
		f = g
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI&31 != 5 {
		d = b
		f = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	N = base.B2i32(L != g)
	if L != g {
		d = b
		f = N
		goto a
	}
	z = N
	goto p
q:
	i = 0
	aK = m.G1
	if aK == 2 {
		goto A
	}
	h = b
	k = c
	P = i
	Q = i
	R = i
	S = i
B:
	aV = m.G1
	if aV == 2 {
		goto C
	}
	T = i
D:
	a2 = m.G1
	if a2 != 0 {
		goto E
	}
	U = h + 16
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if a3&32 != 0 {
		goto F
	}
	V = U
G:
	W = k + 16
	X = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if a5&32 != 0 {
		goto H
	}
	Y = W
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	A = X
	B = V
	C = Y
	o = 1
	Z = base.B2i32(X != a7)
J:
	a8 = m.G1
	if Z&base.B2i32(a8 == 0) != 0 {
		D = o
		goto e
	}
	a9 = m.G1
	aa = 0
	if base.B2i32(a9 == aa)|base.B2i32(T == aa) != 0 {
		goto K
	}
	ab = h
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	ac = o
N:
	D = ac
e:
	be = m.G1
	if be == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = m.G1
	if bo == 1 {
		ak = b
		al = z
		am = 0
		goto d
	}
	E = ad
	goto r
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h = aP
	k = aQ
	P = aU
	Q = aR
	R = aS
	S = aT
	goto B
P:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
	ad = 0
	goto f
C:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	T = a1
	goto D
E:
	A = P
	B = Q
	C = R
	o = S
	Z = i
	goto J
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a4
	goto G
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = a6
	goto I
K:
	m.StepsLeft = e - 1
	ba = Fn7632(m, h, k)
	a = m.M
	e = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto P
	}
	ab = ba
	goto L
M:
	if ab == 0 {
		D = o
		goto e
	}
	m.StepsLeft = e - 1
	bd = Fn9650(m, B, C, A)
	a = m.M
	e = m.StepsLeft
	ac = base.B2i32(bd != 0)
	goto N
O:
	ad = D
	goto f
s:
	m.StepsLeft = e
	return E
t:
	ae = -1
	if d == 10 {
		n = ae
		goto b
	}
	if c == 10 {
		n = ae
		goto b
	}
	af = base.B2i32(d&255 == 14)
	if af == 0 {
		goto Q
	}
R:
	p = 1
	if c&255 == 14 {
		n = p
		goto b
	}
	if c == 0 {
		q = p
		goto c
	}
	if c&3 != 0 {
		q = p
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs&31 == 20 {
		n = p
		goto b
	}
	q = p
c:
	F = q
	goto u
Q:
	if s != 0 {
		q = af
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	br = base.B2i32(ag&31 != 20)
	if ag&31 != 20 {
		q = br
		goto c
	}
	goto R
v:
	m.StepsLeft = e - 1
	bu = Fn3131(m, d, c)
	a = m.M
	e = m.StepsLeft
	ah = 1
	bv = m.G1
	if bv == ah {
		ak = d
		al = F
		am = ah
		goto d
	}
	ai = bu
	goto w
x:
	aj = F
	goto y
z:
	m.StepsLeft = e
	return n
}
func Fn4767(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, N, O, P, Q, R, S, T, b, U, V, W, X, Y, Z, aa int32
	var h, ab, p, g, ac, ad, q, r, i, f, s, ae, t, j, u, af int32
	var v, ag, ah, ai, w, aj, ak, k, al, d, am, x, an, ao, ap, aq int32
	var ar, y, as, at, e, z, au, av, aw, ax, ay, az, aA, A, aB, aC int32
	var l, aD, aE, n, aF, B, C, aG, aH, D, E, aI, aJ, aK, aL, aM int32
	var aN, aO, F, aP, aQ, aR, G, H, aS, I, aT, J, K, aU, aV, aW int32
	var aX, aY, L, aZ, a0, a1, a2, a3 int32
	o = 0
	N = m.G1
	if N == 2 {
		goto g
	}
	b = l0
h:
	U = m.G1
	if U == 2 {
		goto i
	}
	h = o
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	g = o
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
n:
	ai = m.G1
	w = 0
	if base.B2i32(ai == w)|base.B2i32(h == w) != 0 {
		goto o
	}
	k = b
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	d = k
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	I = d
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	b = T
	goto h
e:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = K
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + L
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = J
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + L
	m.StepsLeft = c
	return 0
i:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = aa
	goto j
k:
	p = 0
	g = base.B2i32(b == p) | base.B2i32(b&3 != p)
	goto l
m:
	if g == 0 {
		goto u
	}
	q = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(q)%32)&43 != 0 {
		goto v
	}
	r = 0
w:
	if r != 0 {
		goto b
	}
	i = b&1 | 20
x:
	if uint32(i) < 4 {
		goto c
	}
	if i == 26 {
		goto y
	}
	if g != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j&31 != 26 {
		goto b
	}
	if j&127002 == 53274 {
		goto b
	}
	if j&131072 != 0 {
		goto z
	}
	u = 1610612736
A:
	v = u
B:
	if v&67633151 != 0 {
		d = b
		goto a
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	if ag != ah {
		d = b
		goto a
	}
	goto n
C:
	if f&131072 != 0 {
		d = b
		goto a
	}
	goto c
b:
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	v = af
	goto B
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	i = ad & 31
	goto x
v:
	r = base.B2i32(uint32(q) <= 5)
	goto w
y:
	if g != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f&127007 == 53274 {
		goto C
	}
	if f&31 != 26 {
		goto d
	}
	if f&127002 == 53274 {
		goto d
	}
	if f&131072 != 0 {
		goto D
	}
	s = 1610612736
E:
	t = s
F:
	if t&67633151 == 0 {
		goto c
	}
	d = b
	goto a
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = ae
	goto F
D:
	s = 1879048193
	goto E
z:
	u = 1879048193
	goto A
o:
	m.StepsLeft = c - 1
	aj = Fn7519(m, b)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		J = b
		K = 0
		goto e
	}
	k = aj
	goto p
q:
	m.StepsLeft = c
	return k
r:
	x = 0
	an = m.G1
	if an == 2 {
		goto G
	}
	e = d
	z = x
H:
	au = m.G1
	if au == 2 {
		goto I
	}
	A = x
J:
	aB = m.G1
	if aB == 0 {
		goto K
	}
	l = z
L:
	aD = m.G1
	if aD == 0 {
		goto M
	}
	n = l
N:
	aF = m.G1
	B = 0
	if base.B2i32(aF == B)|base.B2i32(A == B) != 0 {
		goto O
	}
	D = e
P:
	E = D
Q:
	aI = m.G1
	if aI == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = 1
	aS = m.G1
	if aS == H {
		J = d
		K = H
		goto e
	}
	I = G
	goto s
G:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 8
	ar = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	at = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = as
	z = at
	goto H
S:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	G = 0
	goto f
I:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	A = aA
	goto J
K:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(aC&18432 == 2048)
	goto L
M:
	if l != 0 {
		E = e
		goto Q
	}
	m.StepsLeft = c - 1
	aE = Fn6050(m, e)
	a = m.M
	c = m.StepsLeft
	n = aE
	goto N
O:
	C = 1
	m.StepsLeft = c - 1
	aG = Fn7525(m, n, e, C)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == C {
		goto S
	}
	D = aG
	goto P
R:
	G = E
	goto f
t:
	m.StepsLeft = c
	return I
}
func Fn4795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aC, aD, aE, aF, aG, j, aH, aI, aJ, aK, aL, c, k, D, E int32
	var F, aM, aN, aO, aP, aQ, aR, aS, q, aT, r, aU, aV, S, aW, T int32
	var U, aX, V, s, W, t, l, n, aY, X, u, aZ, a0, a1, a2, a3 int32
	var f, a4, a5, a6, a7, a8, a9, g, v, w, Y, Z, aa, ba, bb, bc int32
	var bd, be, bf, bg, G, bh, bi, x, ab, ac, bj, bk, bl, y, o, H int32
	var bm, ad, ae, bn, bo, d, bp, bq, af, h, I, z, J, br, ag, ah int32
	var ai, aj, bs, ak, al, am, an, ao, bt, ap, bu, bv, aq, ar, as, at int32
	var au, bw, bx, by, bz, bA, bB, i, bC, bD, bE, av, bF, e, bG, bH int32
	var A, aw, K, bI, bJ, ax, bK, ay, B, az, aA, aB, bL, bM, bN, L int32
	var N, O, P, Q, bO, bP, bQ, bR, bS, bT, p, bU, bV, bW int32
	var R int64
	C = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	c = l0
	k = l1
	D = l2
	E = C
	F = C
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	q = C
i:
	aT = m.G1
	if aT != 0 {
		goto j
	}
	r = base.B2i32(D == 0)
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	t = r
	l = E
	n = F
m:
	aY = m.G1
	X = 0
	if base.B2i32(aY == X)|base.B2i32(q == X) != 0 {
		goto n
	}
	e = t
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	K = l
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	ay = c
s:
	B = ay
	az = e
	aA = K
	aB = n
t:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(q == 2) != 0 {
		goto u
	}
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aH
	k = aL
	D = aI
	E = aJ
	F = aK
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = Q
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	m.StepsLeft = b
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	q = aS
	goto i
j:
	r = D
	goto k
l:
	if r != 0 {
		B = c
		az = r
		aA = E
		aB = F
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, _consts[64]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S&32768 == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	T = aW
y:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if U&32768 == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k+28)))
	V = aX
A:
	s = T + V
	if 4 < uint32(s) {
		goto c
	}
	if uint32(s) <= 2 {
		goto c
	}
	W = s<<3 + 20
B:
	t = W
	l = s
	n = aV
	goto m
c:
	W = 40
	goto B
x:
	T = int32(uint32(S)>>16) & 15
	goto y
z:
	V = int32(uint32(U)>>16) & 15
	goto A
n:
	u = 0
	aZ = m.G1
	if aZ == 2 {
		goto C
	}
	g = n
	v = 8
	w = t
	Y = u
	Z = u
	aa = u
D:
	ba = m.G1
	if ba == 2 {
		goto E
	}
	G = u
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	y = Y
	o = Z
	H = aa
H:
	bm = m.G1
	ad = 0
	if base.B2i32(bm == ad)|base.B2i32(G == ad) != 0 {
		goto I
	}
	d = w
J:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto K
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if d&3 != 0 {
		I = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h&31 != 26 {
		I = h
		goto b
	}
	if h&127002 == 53274 {
		I = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h & -131078
	ah = h
	ai = af
	aj = o
L:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	ak = ah
	al = ai
	am = aj
	an = base.B2i32(bs&64 == 0)
M:
	if an != 0 {
		goto N
	}
	ao = 1
O:
	if ao != 0 {
		goto P
	}
Q:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		L = c
		N = t
		O = l
		P = n
		Q = 0
		goto a
	}
	e = av
	goto o
C:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = a4
	v = a9
	w = a5
	Y = a6
	Z = a7
	aa = a8
	goto D
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = au
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = H
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	av = 0
	goto d
E:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	G = bg
	goto F
G:
	bi = m.G0
	x = bi - 16
	m.G0 = x
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ab
	ac = 12
	bj = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ac)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	y = x
	o = bl
	H = x + ac
	goto H
I:
	ae = 1
	m.StepsLeft = b - 1
	bn = Fn4453(m, o, g, v, ae, w, H)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ae {
		aq = g
		ar = v
		as = w
		at = o
		au = 0
		goto e
	}
	d = bn
	goto J
K:
	ak = g
	al = v
	am = o
	an = g
	goto M
b:
	z = int32(uint32(af-12) >> 2)
	J = 127
	br = base.B2i32(uint32(z) < uint32(J))
	if uint32(z) < uint32(J) {
		goto S
	}
	ag = J
T:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ag<<19 | 1610612736
	ah = I
	ai = z
	aj = br
	goto L
S:
	ag = z
	goto T
N:
	ao = bp
	goto O
P:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(G == 1) != 0 {
		goto U
	}
V:
	goto Q
U:
	m.StepsLeft = b - 1
	Fn4454(m, d)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bu = m.G1
	if bu == ap {
		aq = ak
		ar = al
		as = d
		at = am
		au = ap
		goto e
	}
	goto V
R:
	m.G0 = y + 16
	av = d
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	if 5 <= uint32(l) {
		goto W
	}
	aw = l
X:
	K = aw
	goto q
W:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bH | 32768
	A = e + 16
	R = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(A))) = R
	aw = A
	goto X
r:
	m.StepsLeft = b - 1
	bJ = Fn4739(m, e, c)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bK = m.G1
	if bK == ax {
		L = c
		N = e
		O = K
		P = n
		Q = ax
		goto a
	}
	ay = bJ
	goto s
u:
	m.StepsLeft = b - 1
	Fn4727(m, k, 2624, B)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		L = B
		N = az
		O = aA
		P = aB
		Q = 2
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return B
}
func Fn4883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bc, bd, be, bf, bg, h, bh, bi, bj, bk, bl, ab, G, ac, H int32
	var ad, bm, bn, bo, bp, bq, br, bs, I, bt, ae, af, J, r, i, bu int32
	var ag, ah, bv, bw, bx, by, bz, bA, bB, c, bC, bD, bE, bF, bG, bH int32
	var bI, ai, bJ, aj, bK, bL, bM, ak, bN, bO, al, am, bP, bQ, bR, bS int32
	var bT, bU, an, bV, bW, bX, bY, bZ, ao, b0, e, b1, K, b2, b3, L int32
	var j, b4, N, b5, k, b6, b7, b8, b9, ca, s, cb, cc, cd, ce, t int32
	var ap, aq, ar, cf, cg, ch, ci, cj, ck, cl, as, cm, cn, O, at, au int32
	var av, aw, ax, co, u, cp, ay, v, az, w, cq, aA, cr, aB, aC, aD int32
	var aE, aF, cs, P, Q, ct, aG, cu, cv, cw, cx, cy, cz, cA, cB, x int32
	var cC, cD, cE, aH, cF, cG, aI, aJ, aK, R, aL, aM, aN, cH, d, cI int32
	var l, cJ, y, cK, z, cL, A, cM, S, f, aO, aP, aQ, aR, T, aS int32
	var aT, aU, U, aV, aW, cN, n, B, cO, cP, V, aX, W, g, X, o int32
	var aY, Y, aZ, a0, C, D, a1, a2, cQ, a3, a4, E, cR, F, cS, cT int32
	var Z, cU, a5, cV, a6, aa, cW, a7, a8, a9, ba, cX, cY, cZ, c0, c1 int32
	var c2, p, c3, c4, c5, bb int32
	q = 0
	bc = m.G1
	if bc == 2 {
		goto o
	}
	ab = l0
	G = l1
	ac = q
	H = q
	ad = q
p:
	bm = m.G1
	if bm == 2 {
		goto q
	}
	I = q
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	J = ab
	r = ac
	i = ad
t:
	bu = m.G1
	ag = 0
	if base.B2i32(bu == ag)|base.B2i32(I == ag) != 0 {
		goto u
	}
	e = H
v:
	b1 = m.G1
	if b1 != 0 {
		goto w
	}
	K = base.B2i32(e == 2)
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	L = K
	j = r
z:
	b4 = m.G1
	if b4 == 0 {
		goto A
	}
	N = L
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(I == 1) != 0 {
		goto C
	}
e:
	cG = m.G1
	if cG == 0 {
		goto D
	}
	a6 = j
E:
	aa = a6
f:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = bh
	G = bl
	ac = bi
	H = bj
	ad = bk
	goto p
g:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ba
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 20
	m.StepsLeft = b
	return 0
q:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	I = bs
	goto r
s:
	ae = m.G0
	af = ae - 16
	m.G0 = af
	J = ae
	r = 2
	i = af
	goto t
u:
	ah = 0
	bv = m.G1
	if bv == 2 {
		goto G
	}
	c = G
H:
	bC = m.G1
	if bC == 2 {
		goto I
	}
	ai = ah
J:
	bJ = m.G1
	if bJ != 0 {
		goto K
	}
	aj = base.B2i32(c == 0)
L:
	bK = m.G1
	if bK == 0 {
		goto M
	}
N:
	bM = m.G1
	ak = 0
	if base.B2i32(bM == ak)|base.B2i32(ai == ak) != 0 {
		goto O
	}
	al = c
P:
	am = al
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b0 = m.G1
	if b0 == 1 {
		a7 = J
		a8 = r
		a9 = H
		ba = 0
		goto g
	}
	e = ao
	goto v
G:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	c = bB
	goto H
S:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + an
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = c
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + an
	ao = 0
	goto h
I:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ai = bI
	goto J
K:
	aj = ah
	goto L
M:
	if aj != 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL&31 == 5 {
		am = c
		goto Q
	}
i:
	goto N
O:
	m.StepsLeft = b - 1
	bN = Fn6089(m, c, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto S
	}
	al = bN
	goto P
R:
	ao = am
	goto h
w:
	K = J
	goto x
y:
	if K != 0 {
		aa = r
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[38]))
	L = b3
	j = 0
	goto z
A:
	if L != 0 {
		goto e
	}
	N = i + 12
	goto B
C:
	k = 0
	b6 = m.G1
	if b6 == 2 {
		goto T
	}
	t = N
	ap = k
	aq = k
	ar = k
U:
	cf = m.G1
	if cf == 2 {
		goto V
	}
	as = k
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	ay = k
	v = ap
	az = aq
	w = ar
Y:
	cq = m.G1
	if cq == 0 {
		goto Z
	}
	Q = az
aa:
	ct = m.G1
	aG = 0
	if base.B2i32(ct == aG)|base.B2i32(as == aG) != 0 {
		goto ab
	}
j:
	cv = m.G1
	if cv == 0 {
		goto ac
	}
k:
	aH = 1
	cF = m.G1
	if cF == aH {
		a7 = N
		a8 = j
		a9 = e
		ba = aH
		goto g
	}
	goto e
T:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = cb
	ap = ce
	aq = cc
	ar = cd
	goto U
ad:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	goto k
V:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	as = cl
	goto W
X:
	cn = m.G0
	O = cn - 16
	m.G0 = O
	at = *(*int32)(unsafe.Add(a, _consts[37]))
	au = *(*int32)(unsafe.Add(a, _consts[38]))
	if au != 0 {
		u = au
		goto l
	}
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		u = aw
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	u = co
l:
	cp = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(u != cp)
	v = O
	az = u
	w = at
	goto Y
Z:
	if ay == 0 {
		goto ae
	}
	aC = *(*int32)(unsafe.Add(a, _consts[38]))
	if aC != 0 {
		P = aC
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		P = aE
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	P = cs
m:
	Q = P
	goto aa
ae:
	aA = w + 48
	cr = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cr + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	goto j
ab:
	m.StepsLeft = b - 1
	Fn9079(m, Q, w, t)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ad
	}
	goto j
ac:
	m.G0 = v + 16
	goto k
D:
	aI = *(*int32)(unsafe.Add(a, _consts[65]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		E = j
		goto n
	}
	aK = e + 16
	R = aI + 4
	aL = aJ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 61
	m.StepsLeft = b - 1
	aN = Fn9827(m, aL, aM)
	a = m.M
	b = m.StepsLeft
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cH == aM {
		goto ag
	}
	d = 0
ah:
	if d == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	l = d + 1
	if l&3 == 0 {
		f = l
		goto a
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cJ == 0 {
		goto ai
	}
	y = d + 2
	if y&3 == 0 {
		f = y
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cK == 0 {
		n = y
		goto b
	}
	bb = 3
	z = d + bb
	if z&bb == 0 {
		f = z
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cL == 0 {
		n = z
		goto b
	}
	A = d + 4
	if A&3 == 0 {
		f = A
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cM == 0 {
		n = A
		goto b
	}
	S = d + 5
	if S&3 != 0 {
		n = S
		goto b
	}
	f = S
a:
	aO = f - 5
	aP = f - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 4
	aR = aO + aQ
	T = aP + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = T
		goto aj
	}
	aU = aR
	U = T
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 1
	aW = aU + aV
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cN != 0 {
		aU = aW
		U = U + aV
		goto ak
	}
	n = aW
b:
	B = n - l
al:
	if cI != B {
		goto c
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cO&32 != 0 {
		goto am
	}
	V = aK
an:
	if B == 0 {
		goto ao
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aX == 0 {
		goto ap
	}
	W = d + 2
	g = V
	X = B - 1
	o = aX
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o != aY {
		C = g
		D = o
		goto d
	}
	if aY == 0 {
		C = g
		D = o
		goto d
	}
	if X == 0 {
		C = g
		D = o
		goto d
	}
	Y = 1
	aZ = g + Y
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if a0 != 0 {
		W = W + Y
		g = aZ
		X = X - Y
		o = a0
		goto aq
	}
	C = aZ
	D = 0
d:
	a1 = C
	a2 = D
ar:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a3 = a2 - cQ
as:
	if a3 != 0 {
		goto c
	}
	E = 6
n:
	cR = *(*int32)(unsafe.Add(a, _consts[38]))
	if cR != 0 {
		aa = E
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[37]))
	cS = *(*int32)(unsafe.Add(a, uint32(F+184)))
	cT = *(*int32)(unsafe.Add(a, uint32(F+44)))
	if cS == cT {
	}
	Z = F + 48
	cU = *(*int32)(unsafe.Add(a, uint32(Z)))
	a5 = cU - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5
	*(*int32)(unsafe.Add(a, uint32(i+12))) = a5
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cV == 0 {
		goto at
	}
au:
	a6 = E
	goto E
av:
	E = j
	goto n
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a4 != 0 {
		R = R + 4
		aL = a4
		goto af
	}
	goto av
ag:
	d = aN
	goto ah
ai:
	B = 0
	goto al
am:
	cP = *(*int32)(unsafe.Add(a, uint32(aK)))
	V = cP
	goto an
ao:
	a3 = 0
	goto as
ap:
	a1 = V
	a2 = 0
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(F+44))) = 0
	goto au
F:
	m.G0 = i + 16
	m.StepsLeft = b
	return aa
}
func Fn4997(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, O, P, Q, R, S, i, T, U, V, W, d, t, z, u, X int32
	var Y, Z, aa, ab, ac, ad, f, ae, af, A, c, ag, B, C, D, ah int32
	var ai, e, aj, j, ak, E, k, g, al, l, am, an, F, ao, n, ap int32
	var G, H, aq, v, w, ar, I, as, J, at, au, av, aw, K, x, ax int32
	var L, ay, N, az, y, aA, aB, aC, o, p, q, r, aD, aE, aF, aG int32
	var aH, aI, s, aJ, aK, aL int32
	h = 0
	O = m.G1
	if O == 2 {
		goto b
	}
	d = l0
	t = h
	z = h
	u = h
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	f = h
e:
	ae = m.G1
	if ae == 0 {
		goto f
	}
	c = z
g:
	ag = m.G1
	B = 0
	if base.B2i32(ag == B)|base.B2i32(f == B) != 0 {
		goto h
	}
	e = t
i:
	aj = m.G1
	if aj != 0 {
		goto j
	}
	j = base.B2i32(e == -1)
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	k = e
	g = j
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	l = k
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	n = l
q:
	ap = m.G1
	if n != 0 {
		goto r
	}
	G = 1
s:
	if G == 0 {
		K = n
		x = g
		goto t
	}
	H = n
u:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	v = H
	w = g
w:
	ar = m.G1
	if ar == 0 {
		goto x
	}
y:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	aw = m.G1
	if aw == 0 {
		goto B
	}
	K = v
	x = w
t:
	ax = m.G1
	if ax == 0 {
		goto C
	}
	y = d
D:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	aC = m.G1
	if aC == 0 {
		goto G
	}
	m.StepsLeft = b
	return
b:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = T
	t = W
	z = U
	u = V
	goto c
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = r
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	m.StepsLeft = b
	return
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = ad
	goto e
f:
	af = m.G0
	A = af - 48
	m.G0 = A
	c = A
	goto g
h:
	C = 1
	D = 0
	m.StepsLeft = b - 1
	ah = Fn9680(m, d, C, D)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == C {
		o = d
		p = t
		q = u
		r = D
		goto a
	}
	e = ah
	goto i
j:
	j = u
	goto k
l:
	if j != 0 {
		v = e
		w = j
		goto w
	}
	E = e&-2 | base.B2i32(2 < d)
	k = base.B2i32(E == e)
	g = E
	goto m
n:
	if k != 0 {
		H = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	l = c + 32
	goto o
p:
	m.StepsLeft = b - 1
	an = Fn9680(m, d, 2, l)
	a = m.M
	b = m.StepsLeft
	F = 1
	ao = m.G1
	if ao == F {
		o = d
		p = l
		q = g
		r = F
		goto a
	}
	n = an
	goto q
r:
	G = ap
	goto s
v:
	m.G0 = c + 48
	m.StepsLeft = b
	return
x:
	I = *(*int32)(unsafe.Add(a, _consts[22]))
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	if as != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 18889156
H:
	if uint32(I) <= 76 {
		goto I
	}
	J = 0
J:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[24]))))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at + 18663584
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto y
I:
	J = I
	goto J
z:
	m.StepsLeft = b - 1
	Fn4006(m, 16818582, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		o = d
		p = v
		q = w
		r = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	ay = *(*int32)(unsafe.Add(a, _consts[23]))
	if ay != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 18889156
K:
	if uint32(L) <= 76 {
		goto L
	}
	N = 0
M:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[24]))))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az + 18663584
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	y = c + 16
	goto D
L:
	N = L
	goto M
E:
	m.StepsLeft = b - 1
	Fn4006(m, 16818522, y)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		o = y
		p = K
		q = x
		r = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5012(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ao, ap, aq, ar, as, k, at, au, av, aw, ax, c, N, O, w int32
	var x, ay, az, aA, aB, aC, aD, aE, r, aF, aG, y, P, Q, aH, aI int32
	var z, l, s, aJ, aK, aL, aM, aN, f, g, h, aO, R, S, aP, aQ int32
	var aR, aS, aT, n, aU, aV, aW, aX, aY, A, B, t, o, T, aZ, a0 int32
	var a1, a2, a3, a4, a5, C, a6, a7, U, d, a8, V, a9, ba, u, bb int32
	var bc, bd, W, be, X, bf, Y, Z, bg, bh, bi, bj, bk, bl, p, bm int32
	var bn, bo, aa, bp, e, bq, ab, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var v, bA, bB, bC, bD, bE, bF, bG, bH, ac, ad, bI, bJ, ae, bK, bL int32
	var bM, bN, bO, bP, af, bQ, bR, bS, bT, bU, ag, ah, bV, ai, i, bW int32
	var aj, bX, ak, bY, D, E, F, G, bZ, al, b0, b1, am, b2, H, I int32
	var J, K, L, b3, b4, b5, b6, b7, b8, q, b9, ca, cb int32
	var an int64
	j = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	c = l0
	N = j
	O = j
	w = j
	x = j
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	r = j
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	l = N
	s = O
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	f = s
	g = w
	h = x
m:
	aO = m.G1
	R = 0
	if base.B2i32(aO == R)|base.B2i32(r == R) != 0 {
		goto n
	}
	e = l
o:
	bq = m.G1
	if bq != 0 {
		goto p
	}
	if e == 10 {
		D = e
		E = f
		F = g
		G = h
		goto b
	}
	ab = base.B2i32(e&1 == 0)
q:
	br = m.G1
	if ab|br == 0 {
		goto r
	}
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	ai = e
t:
	i = ai
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	D = i
	E = f
	F = g
	G = h
b:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(r == 2) != 0 {
		goto w
	}
	am = c
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = at
	N = ax
	O = au
	w = av
	x = aw
	goto g
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = L
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = K
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	m.StepsLeft = b
	return 0
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	r = aE
	goto i
j:
	aG = m.G0
	y = aG - 16
	m.G0 = y
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P+28)))
	aH = *(*int32)(unsafe.Add(a, uint32(Q+248)))
	if aH == 0 {
		goto z
	}
	z = 2
A:
	m.G0 = y + 16
	l = z
	s = base.B2i32(z == 2)
	goto k
z:
	aI = *(*int32)(unsafe.Add(a, uint32(Q+244)))
	z = aI
	goto A
l:
	if s != 0 {
		D = l
		E = s
		F = w
		G = x
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aL = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aM = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aN
	g = aK + aL
	h = aM
	goto m
n:
	S = 0
	aP = m.G1
	if aP == 2 {
		goto B
	}
	A = l
	B = f
	t = g
	o = h
	T = S
C:
	aZ = m.G1
	if aZ == 2 {
		goto D
	}
	C = S
E:
	a6 = m.G1
	if a6 == 0 {
		goto F
	}
	d = T
G:
	a8 = m.G1
	V = 0
	if base.B2i32(a8 == V)|base.B2i32(C == V) != 0 {
		goto H
	}
	u = t
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
K:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(C == 1) != 0 {
		goto L
	}
	X = o
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		H = l
		I = f
		J = g
		K = h
		L = 0
		goto a
	}
	e = aa
	goto o
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	A = aU
	B = aY
	t = aV
	o = aW
	T = aX
	goto C
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = Z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = d
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	aa = 0
	goto c
D:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	C = a5
	goto E
F:
	a7 = m.G0
	U = a7 - 32
	m.G0 = U
	d = U
	goto G
H:
	m.StepsLeft = b - 1
	a9 = Fn5313(m, t, o, 128)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		Y = t
		Z = 0
		goto d
	}
	u = a9
	goto I
J:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn4143(m, 4038, d, 4037, u)
	a = m.M
	b = m.StepsLeft
	W = 1
	be = m.G1
	if be == W {
		Y = u
		Z = W
		goto d
	}
	X = bd
	goto M
N:
	m.G0 = d + 32
	aa = X
	goto c
p:
	ab = f
	goto q
r:
	if !(e < 0) {
		i = int32(uint32(e) >> 1)
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0 - e>>1
	m.StepsLeft = b
	return -1
s:
	bt = m.G1
	if bt == 2 {
		goto O
	}
	v = e
P:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto Q
	}
	ac = 0
R:
	if base.B2i32(bA == 0)|base.B2i32(ac == 0) != 0 {
		goto S
	}
	ae = v
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = 1
	bV = m.G1
	if bV == ah {
		H = e
		I = f
		J = g
		K = h
		L = ah
		goto a
	}
	ai = ag
	goto t
O:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	v = bz
	goto P
V:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ad
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + af
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = v
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + af
	ag = 0
	goto e
Q:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ac = bH
	goto R
S:
	ad = 0
	m.StepsLeft = b - 1
	bI = Fn5919(m, v, ad)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto V
	}
	ae = bI
	goto T
U:
	ag = ae
	goto e
v:
	if 0 < i {
		goto W
	}
X:
	m.StepsLeft = b
	return i >> 31
W:
	aj = c + 36
	bX = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bX + i
	ak = c + 40
	bY = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bY - i
	goto X
w:
	al = 2
	m.StepsLeft = b - 1
	b0 = Fn8095(m, c, 2813, c, al)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		H = D
		I = E
		J = F
		K = G
		L = al
		goto a
	}
	am = b0
	goto x
y:
	m.StepsLeft = b
	return am
}
func Fn5165(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ae, af, ag, ah, ai, aj, ak, c, al, am, an, ao, ap, aq, ar int32
	var d, as, q, at, au, F, G, H, r, av, I, aw, ax, i, ay, k int32
	var J, l, az, s, aA, aB, aC, aD, aE, t, aF, aG, aH, j, K, L int32
	var aI, aJ, aK, aL, aM, aN, aO, N, aP, O, aQ, n, o, aR, P, u int32
	var aS, aT, e, aU, v, Q, aV, R, S, aW, aX, aY, aZ, a0, a1, w int32
	var a2, a3, a4, T, U, a5, x, a6, f, a7, a8, a9, V, ba, bb, p int32
	var bc, bd, be, y, bf, z, bg, bh, bi, bj, bk, W, bl, bm, X, Y int32
	var bn, bo, bp, bq, br, bs, bt, Z, bu, bv, A, aa, B, C, bw, ab int32
	var bx, by, bz, bA, bB, bC, bD, bE, ac, bF, bG, bH, bI, bJ, bK, D int32
	var bL, bM, bN, g, h, bO, bP, bQ, bR, bS, ad, bT, bU, bV, bW, bX int32
	E = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	c = l0
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	d = E
h:
	as = m.G1
	if as != 0 {
		goto i
	}
	q = base.B2i32(c == 0)
j:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto k
	}
	if q != 0 {
		f = c
		goto b
	}
	if c&3 != 0 {
		f = c
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		f = c
		goto b
	}
	G = base.B2i32(F&16415 != 16389)
l:
	if G != 0 {
		goto m
	}
	H = 1
n:
	r = 0
	av = m.G1
	if base.B2i32(av == r)|base.B2i32(d == r) != 0 {
		goto o
	}
	I = r
p:
	if I != 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	l = c
t:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	x = l
v:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	f = x
b:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
y:
	a9 = m.G1
	if a9 == 0 {
		goto z
	}
	V = f
A:
	ba = m.G1
	if ba == 0 {
		goto B
	}
	p = V
C:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	y = p
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	D = y
K:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = ak
	goto f
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = h
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + ad
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = g
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ad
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
	d = ar
	goto h
i:
	q = E
	goto j
k:
	G = q
	goto l
m:
	H = at
	goto n
o:
	I = H
	goto p
q:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		g = c
		h = 0
		goto a
	}
	goto r
s:
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		V = i
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ay < 0 {
		y = i
		goto G
	}
	k = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if k == 0 {
		goto O
	}
	if 0 <= k+1073741824 {
		goto P
	}
	l = k
	goto t
O:
	m.StepsLeft = b
	return 2
P:
	J = 1
	m.StepsLeft = b
	return k<<(uint(J)%32) | J
u:
	s = 0
	aA = m.G1
	if aA == 2 {
		goto Q
	}
	j = l
	K = s
	L = s
R:
	aI = m.G1
	if aI == 2 {
		goto S
	}
	N = s
T:
	aP = m.G1
	if aP == 0 {
		goto U
	}
	n = K
	o = L
V:
	aR = m.G1
	P = 0
	if base.B2i32(aR == P)|base.B2i32(N == P) != 0 {
		goto W
	}
	e = n
X:
	aU = m.G1
	if aU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	a5 = m.G1
	if a5 == U {
		g = l
		h = U
		goto a
	}
	x = T
	goto v
Q:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = aF
	K = aG
	L = aH
	goto R
Z:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	T = 0
	goto c
S:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	N = aO
	goto T
U:
	O = j >> 31
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	n = aQ
	o = O ^ j - O
	goto V
W:
	u = 1
	m.StepsLeft = b - 1
	aS = Fn3245(m, n, u, u)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == u {
		goto Z
	}
	e = aS
	goto X
Y:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&16384 != 0 {
		goto aa
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = o
	R = v
	S = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = S
	if j < 0 {
		goto ac
	}
ad:
	T = e
	goto c
aa:
	Q = v&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	R = Q
	S = o
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = R & -8193
	goto ad
w:
	m.StepsLeft = b
	return x
x:
	m.StepsLeft = b - 1
	Fn4096(m, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = f
		h = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bb = *(*int32)(unsafe.Add(a, _consts[16]))
	p = bb
	goto C
D:
	m.StepsLeft = b - 1
	Fn3986(m, p, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = p
		h = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	z = 0
	bg = m.G1
	if bg == 2 {
		goto ae
	}
	X = z
	Y = z
af:
	bn = m.G1
	if bn == 2 {
		goto ag
	}
	Z = z
ah:
	bu = m.G1
	if bu == 0 {
		goto ai
	}
	B = X
	C = Y
aj:
	bw = m.G1
	ab = 0
	if base.B2i32(bw == ab)|base.B2i32(Z == ab) != 0 {
		goto ak
	}
al:
	by = m.G1
	if by == 0 {
		goto am
	}
d:
	bI = m.G1
	if bI == 1 {
		g = y
		h = 4
		goto a
	}
	goto I
ae:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	bm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = bm
	Y = bl
	goto af
an:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = C
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = B
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	goto d
ag:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	Z = bt
	goto ah
ai:
	bv = m.G0
	A = bv - 16
	m.G0 = A
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aa
	B = aa
	C = A
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn8080(m, B)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto an
	}
	goto al
am:
	m.G0 = C + 16
	goto d
J:
	bK = *(*int32)(unsafe.Add(a, _consts[16]))
	D = bK
	goto K
L:
	m.StepsLeft = b - 1
	Fn3986(m, D, 17968032, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = D
		h = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5167(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aF, aG, aH, aI, aJ, F, aK, aL, aM, c, aa, x, aN, aO, aP int32
	var aQ, aR, aS, aT, d, aU, h, aV, G, H, i, j, aW, ab, I, aX int32
	var ac, aY, aZ, y, a0, k, z, a1, l, e, a2, ad, n, J, K, L int32
	var a3, N, a4, a5, a6, a7, a8, ae, a9, ba, af, ag, bb, bc, bd, be int32
	var bf, bg, bh, ah, bi, bj, A, bk, O, ai, bl, bm, P, Q, B, bn int32
	var aj, bo, bp, R, bq, ak, br, bs, al, C, bt, bu, bv, bw, bx, by int32
	var bz, am, bA, bB, bC, S, an, bD, ao, o, f, p, bE, ap, bF, bG int32
	var bH, bI, bJ, aq, bK, bL, D, ar, bM, bN, bO, bP, bQ, bR, bS, as int32
	var bT, bU, at, q, bV, bW, T, au, bX, U, av, V, bY, aw, bZ, b0 int32
	var W, b1, b2, b3, b4, b5, b6, b7, ax, b8, b9, ca, ay, cb, az, aA int32
	var aB, X, cc, g, r, s, cd, ce, cf, aC, aD, aE, cg, ch, Y, ci int32
	var cj, ck, t, u, v, w, cl, cm, cn, co, cp, cq, Z, cr, cs, ct int32
	E = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	c = l0
	aa = E
	x = E
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	d = E
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	h = base.B2i32(c == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	i = h
	j = x
o:
	aW = m.G1
	if i != 0 {
		goto p
	}
	ab = 1
q:
	I = 0
	aX = m.G1
	if base.B2i32(aX == I)|base.B2i32(d == I) != 0 {
		goto r
	}
	ac = I
s:
	if ac != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	k = c
	z = i
w:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	J = k
	K = z
	L = j
y:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	ao = K
A:
	o = J
	f = ao
	p = L
b:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	az = p
C:
	aA = o
	aB = f
	X = az
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	g = aA
	r = aB
	s = X
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	aC = g
	aD = r
	aE = s
I:
	cg = m.G1
	if cg == 0 {
		goto J
	}
	Y = aC
K:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	aL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = aK
	aa = aM
	x = aL
	goto i
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = w
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = v
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	d = aT
	goto k
l:
	h = aa
	goto m
n:
	if h != 0 {
		g = c
		r = h
		s = x
		goto c
	}
	if c&3 != 0 {
		g = c
		r = h
		s = x
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = G & 2048
	if H != 0 {
		g = c
		r = G
		s = H
		goto c
	}
	i = base.B2i32(G&16415 != 16389)
	j = H
	goto o
p:
	ab = aW
	goto q
r:
	ac = ab
	goto s
t:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		t = c
		u = i
		v = j
		w = 0
		goto a
	}
	goto u
v:
	y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if y == 0 {
		aC = y
		aD = i
		aE = j
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y+72)))
	k = y
	z = a0
	goto w
x:
	if z != 0 {
		o = k
		f = z
		p = j
		goto b
	}
	l = 2
	e = *(*int32)(unsafe.Add(a, uint32(k+68)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+12))))
	ad = 0
	n = base.B2i32(a2&l == ad)
	if n == ad {
		goto O
	}
	if e != 0 {
		o = n
		f = e
		p = l
		goto b
	}
	J = n
	K = e
	L = l
	goto y
O:
	if e != 0 {
		o = n
		f = e
		p = l
		goto b
	}
	aA = n
	aB = e
	X = l
	goto D
z:
	N = 0
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	af = N
	ag = N
Q:
	bb = m.G1
	if bb == 2 {
		goto R
	}
	ah = N
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	A = ag
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	Q = af
	B = A
W:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(ah == aj) != 0 {
		goto X
	}
	R = Q
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	al = B
aa:
	C = al
d:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = 1
	bD = m.G1
	if bD == an {
		t = J
		u = K
		v = L
		w = an
		goto a
	}
	ao = S
	goto A
P:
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
	goto Q
ac:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = Q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	S = 0
	goto e
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ah = bh
	goto S
T:
	bj = *(*int32)(unsafe.Add(a, _consts[46]))
	A = bj
	goto U
V:
	if A != 0 {
		C = A
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(0 <= O) {
		Q = O
		B = 0
		goto W
	}
	ai = O & 16777215
	bl = *(*int32)(unsafe.Add(a, _consts[49]))
	if ai < bl {
		goto ad
	}
	P = 0
ae:
	*(*int32)(unsafe.Add(a, _consts[46])) = P
	S = P
	goto e
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[50])))
	P = bm
	goto ae
X:
	m.StepsLeft = b - 1
	bo = Fn3607(m)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto ac
	}
	R = bo
	goto Y
Z:
	if R < 0 {
		C = B
		goto d
	}
	ak = R & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[49]))
	if br <= ak {
		C = 0
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak<<4)+uint32(_consts[50])))
	al = bs
	goto aa
ab:
	S = C
	goto e
B:
	ap = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	D = f
	ar = ap
ag:
	bM = m.G1
	if bM == 2 {
		goto ah
	}
	as = ap
ai:
	bT = m.G1
	if bT == 0 {
		goto aj
	}
	q = ar
ak:
	bV = m.G1
	if bV == 0 {
		goto al
	}
	V = D
am:
	bY = m.G1
	aw = 0
	if base.B2i32(bY == aw)|base.B2i32(as == aw) != 0 {
		goto an
	}
ao:
	b0 = m.G1
	if b0 == 0 {
		goto ap
	}
	W = V
f:
	b1 = m.G1
	if b1 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cb = m.G1
	if cb == 1 {
		t = o
		u = f
		v = p
		w = 2
		goto a
	}
	az = ay
	goto C
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	bL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	D = bK
	ar = bL
	goto ag
ar:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = V
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	ay = 0
	goto g
ah:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	as = bS
	goto ai
aj:
	bU = m.G0
	at = bU - 16
	m.G0 = at
	q = at
	goto ak
al:
	if D == 0 {
		goto as
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D+68)))
	T = bW & 16777215
	au = base.B2i32(255 < uint32(T))
	if au == 0 {
		goto at
	}
	av = au
au:
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	V = av
	goto am
as:
	W = 2
	goto f
at:
	bX = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	U = Fn3080(m, bX, T)
	a = m.M
	b = m.StepsLeft
	if U != 2 {
		W = U
		goto f
	}
	av = U
	goto au
an:
	m.StepsLeft = b - 1
	Fn4006(m, 16795137, q)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ar
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.G0 = q + 16
	ay = W
	goto g
E:
	m.StepsLeft = b
	return X
F:
	m.StepsLeft = b - 1
	Fn4096(m, g)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		t = g
		u = r
		v = s
		w = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ch = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = ch
	goto K
L:
	m.StepsLeft = b - 1
	Fn3986(m, Y, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		t = Y
		u = aD
		v = aE
		w = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, c, f, W, w int32
	var X, aR, aS, aT, aU, aV, aW, aX, x, aY, aZ, Y, a0, d, e, a1 int32
	var Z, y, a2, a3, a4, a5, a6, l, a7, a8, a9, ba, z, n, aa, ab int32
	var bb, bc, bd, be, bf, bg, bh, ac, bi, bj, A, ad, B, C, bk, ae int32
	var af, bl, bm, ag, bn, bo, bp, bq, br, bs, bt, o, bu, bv, bw, ah int32
	var bx, D, by, bz, p, bA, E, h, bB, F, ai, bC, bD, G, aj, bE int32
	var bF, H, ak, bG, bH, al, q, bI, I, J, r, bJ, K, i, bK, L int32
	var am, bL, bM, N, an, bN, bO, O, ao, bP, bQ, ap, s, bR, P, Q int32
	var aq, j, t, bS, ar, R, bT, as, S, T, at, U, au, bU, av, bV int32
	var bW, V, bX, bY, u, bZ, aw, ax, b0, b1, b2, ay, az, b3, b4, aA int32
	var aB, aC, aD, aE, aF, aG, b5, b6, b7, b8, b9, ca, k, cb, cc, cd int32
	v = 0
	aH = m.G1
	if aH == 2 {
		goto i
	}
	c = l0
	f = l1
	W = l2
	w = v
	X = v
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	x = v
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	d = W
	e = X
n:
	a1 = m.G1
	Z = 0
	if base.B2i32(a1 == Z)|base.B2i32(x == Z) != 0 {
		goto o
	}
	D = w
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	T = c
	at = f
	U = D
	au = e
r:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(x == 1) != 0 {
		goto s
	}
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	V = T
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = aM
	f = aN
	W = aO
	w = aQ
	X = aP
	goto j
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aG
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aE
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	m.StepsLeft = b
	return
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	x = aX
	goto l
m:
	aZ = m.G0
	Y = aZ - 16
	m.G0 = Y
	a0 = *(*int32)(unsafe.Add(a, _consts[66]))
	d = Y
	e = a0
	goto n
o:
	y = 0
	a2 = m.G1
	if a2 == 2 {
		goto y
	}
	z = c
	n = e
	aa = y
	ab = y
z:
	bb = m.G1
	if bb == 2 {
		goto A
	}
	ac = y
B:
	bi = m.G1
	if bi == 0 {
		goto C
	}
	B = aa
	C = ab
D:
	bk = m.G1
	ae = 0
	if base.B2i32(bk == ae)|base.B2i32(ac == ae) != 0 {
		goto E
	}
	ag = n
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		aC = c
		aD = f
		aE = w
		aF = e
		aG = 0
		goto b
	}
	D = ah
	goto p
y:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	z = a7
	n = a8
	aa = ba
	ab = a9
	goto z
H:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = af
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	ah = 0
	goto c
A:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ac = bh
	goto B
C:
	bj = m.G0
	A = bj - 16
	m.G0 = A
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ad
	B = ad
	C = A
	goto D
E:
	af = 0
	m.StepsLeft = b - 1
	bl = Fn8628(m, B, z, n, af)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto H
	}
	ag = bl
	goto F
G:
	m.G0 = C + 16
	ah = ag
	goto c
q:
	if D != 0 {
		V = c
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, _consts[60]))
	p = 0
	bA = m.G0
	E = bA - 16
	if 174 < uint32(f) {
		goto I
	}
	h = f
J:
	if h == 0 {
		I = p
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(bB) <= uint32(h) {
		I = p
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	ai = F + 20
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if bC&1 == 0 {
		goto K
	}
	G = ai
L:
	aj = int32(uint32(h) >> 9)
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bE) <= uint32(aj) {
		q = p
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = *(*int32)(unsafe.Add(a, uint32(bF+aj<<2)))
	if H == 0 {
		q = p
		goto e
	}
	ak = H + 20
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if bG&1 != 0 {
		goto M
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bH
N:
	q = al + h&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = E + 12
	if q == 0 {
		goto O
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q+4)))
	I = bI
d:
	J = I
P:
	r = 0
	bJ = m.G0
	K = bJ - 16
	if 174 < uint32(e) {
		goto Q
	}
	i = e
R:
	if i == 0 {
		P = r
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(bK) <= uint32(i) {
		P = r
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	am = L + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if bL&1 == 0 {
		goto S
	}
	N = am
T:
	an = int32(uint32(i) >> 9)
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bN) <= uint32(an) {
		s = r
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = *(*int32)(unsafe.Add(a, uint32(bO+an<<2)))
	if O == 0 {
		s = r
		goto g
	}
	ao = O + 20
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bP&1 != 0 {
		goto U
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bQ
V:
	s = ap + i&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = K + 12
	if s == 0 {
		goto W
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s+4)))
	P = bR
f:
	Q = P
X:
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	j = c + 4
a:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t == 0 {
		goto Y
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bS&8220 != 0 {
		goto Z
	}
	as = t
aa:
	S = as
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	T = S
	at = J
	U = bz
	au = Q
	goto r
I:
	h = int32(uint32(f) >> 4)
	goto J
K:
	bD = *(*int32)(unsafe.Add(a, uint32(ai)))
	G = bD
	goto L
M:
	al = ak
	goto N
O:
	J = 0
	goto P
Q:
	i = int32(uint32(e) >> 4)
	goto R
S:
	bM = *(*int32)(unsafe.Add(a, uint32(am)))
	N = bM
	goto T
U:
	ap = ao
	goto V
W:
	Q = 0
	goto X
h:
	switch c {
	case 0:
		j = 18723716
		goto a
	default:
	case 2:
		goto ac
	case 6:
		goto ad
	}
	if c&1 != 0 {
		goto ae
	}
	aq = 18725212
af:
	j = aq
	goto a
ad:
	j = 18723712
	goto a
ac:
	j = 18723708
	goto a
ae:
	aq = 18723644
	goto af
Y:
	S = 0
	goto ab
Z:
	ar = t
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(ar+20)))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if bT&8220 != 0 {
		ar = R
		goto ag
	}
	as = R
	goto aa
s:
	m.StepsLeft = b - 1
	Fn3986(m, U, 16845792, d)
	a = m.M
	b = m.StepsLeft
	av = 1
	bV = m.G1
	if bV == av {
		aC = T
		aD = at
		aE = U
		aF = au
		aG = av
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bY = m.G0
	u = bY - 16
	m.G0 = u
	bZ = *(*int32)(unsafe.Add(a, _consts[38]))
	if bZ == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[67])) = V
aj:
	aB = 16
	m.G0 = u + aB
	m.G0 = d + aB
	goto x
ak:
	ay = *(*int32)(unsafe.Add(a, _consts[38]))
	if ay != 0 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = az
	b3 = *(*int32)(unsafe.Add(a, uint32(az+28)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	aA = b4
am:
	*(*int32)(unsafe.Add(a, uint32(aA+308))) = V
	goto aj
ah:
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+32)))
	if b0 != b2 {
		goto ak
	}
	goto ai
al:
	aA = ay
	goto am
}
func Fn5304(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aR, aS, aT, aU, aV, t, aW, aX, aY, aZ, c, i, ar, j, a0 int32
	var a1, a2, a3, a4, a5, a6, k, a7, e, a8, a9, as, at, T, u, l int32
	var ba, v, U, V, bb, au, bc, bd, av, be, aw, ax, bf, ay, w, W int32
	var bg, x, bh, bi, bj, bk, bl, y, bm, bn, bo, bp, z, X, az, Y int32
	var bq, br, bs, bt, bu, bv, bw, A, bx, by, B, bz, aA, Z, f, g int32
	var h, bA, d, bB, aB, aC, C, n, D, aa, bC, E, ab, ac, bD, aD int32
	var bE, bF, ad, bG, aE, bH, F, bI, ae, aF, aG, af, aH, aI, aJ, bJ int32
	var aK, ag, ah, ai, bK, bL, G, bM, aL, bN, bO, o, H, I, J, bP int32
	var bQ, bR, aj, ak, al, am, an, bS, bT, bU, bV, bW, bX, K, bY, bZ int32
	var b0, aM, aN, b1, L, b2, ao, ap, p, q, r, b3, b4, b5, aO, aP int32
	var aQ, b6, b7, aq, b8, b9, ca, N, O, P, Q, R, cb, cc, cd, ce int32
	var cf, cg, S, ch, ci, cj int32
	s = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	c = l0
	i = s
	ar = s
	j = s
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	k = s
i:
	a7 = m.G1
	if a7 != 0 {
		goto j
	}
	e = base.B2i32(c == 0)
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	T = i
	u = e
	l = j
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	V = T
o:
	bb = m.G1
	au = 0
	if base.B2i32(bb == au)|base.B2i32(k == au) != 0 {
		goto p
	}
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	av = V
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	w = av
	W = u
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	L = W
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	p = w
	q = L
	r = l
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	aO = p
	aP = q
	aQ = r
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	aq = c
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 3) != 0 {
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
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = aW
	i = aX
	ar = aZ
	j = aY
	goto g
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = N
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	m.StepsLeft = b
	return 0
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	k = a6
	goto i
j:
	e = ar
	goto k
l:
	if e != 0 {
		p = i
		q = e
		r = j
		goto b
	}
	if c&3 != 0 {
		p = i
		q = e
		r = j
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		p = i
		q = e
		r = j
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	T = at
	u = at
	l = as
	goto m
n:
	v = T
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 17968256 {
		av = v
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if U != 0 {
		v = U
		goto H
	}
	V = U
	goto o
p:
	m.StepsLeft = b - 1
	Fn4012(m, u, 17968256)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		N = c
		O = V
		P = u
		Q = l
		R = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = c + 20
	ax = l & 1
	if ax != 0 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = bf
J:
	w = ay
	W = ax
	goto u
I:
	ay = aw
	goto J
v:
	x = 0
	bh = m.G1
	if bh == 2 {
		goto K
	}
	z = w
	X = x
	az = x
	Y = x
L:
	bq = m.G1
	if bq == 2 {
		goto M
	}
	A = x
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
	B = az
P:
	bz = m.G1
	if B != 0 {
		goto Q
	}
	aA = 1
R:
	if aA != 0 {
		goto S
	}
	af = z
	aH = X
	aI = B
	aJ = Y
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	aK = af
	ag = aH
	ah = aI
	ai = aJ
V:
	bK = m.G1
	if bK == 0 {
		goto W
	}
	G = aK
X:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(A == 1) != 0 {
		goto Y
	}
Z:
	bO = m.G1
	if bO == 0 {
		goto aa
	}
	o = G
	H = ag
	I = ah
	J = ai
c:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	b1 = m.G1
	if b1 == aN {
		N = c
		O = w
		P = W
		Q = l
		R = aN
		goto a
	}
	L = aM
	goto w
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bm
	X = bp
	az = bn
	Y = bo
	goto L
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = an
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ak
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	aM = 0
	goto e
M:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	A = bw
	goto N
O:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	B = base.B2i32(by&2 == 0)
	goto P
Q:
	aA = bz
	goto R
S:
	Z = z
	f = X
	g = B
	h = Y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto af
	}
	C = Z
	n = f
	D = g
	aa = h
ag:
	bC = m.G1
	if bC == 0 {
		goto ah
	}
	ac = aa
ai:
	bD = m.G1
	aD = 0
	if base.B2i32(bD == aD)|base.B2i32(A == aD) != 0 {
		goto aj
	}
ak:
	bF = m.G1
	if bF == 0 {
		goto al
	}
	ad = ac
am:
	bG = m.G1
	if bG == 0 {
		goto an
	}
	aF = C
	aG = D
ao:
	af = aF
	aH = n
	aI = aG
	aJ = ad
	goto T
af:
	d = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if d == 2 {
		aK = d
		ag = f
		ah = g
		ai = h
		goto V
	}
	if d == 0 {
		o = d
		H = f
		I = g
		J = h
		goto c
	}
	if d&3 != 0 {
		o = d
		H = f
		I = g
		J = h
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if bB&31 != 12 {
		o = d
		H = f
		I = g
		J = h
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	C = d
	n = aB
	D = aC
	aa = aC
	goto ag
ah:
	E = aa
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17968256 {
		ad = E
		goto am
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if ab != 0 {
		E = ab
		goto ap
	}
	ac = ab
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4012(m, D, 17968256)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		aj = C
		ak = n
		al = D
		am = ac
		an = 0
		goto d
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aE = C + 20
	if n&1 == 0 {
		goto aq
	}
	F = aE
ar:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(F+9))))
	ae = bI & 2
	if ae != 0 {
		Z = F
		f = n
		g = ae
		h = ad
		goto ae
	}
	aF = F
	aG = ae
	goto ao
aq:
	bH = *(*int32)(unsafe.Add(a, uint32(aE)))
	F = bH
	goto ar
U:
	aM = af
	goto e
W:
	bL = *(*int32)(unsafe.Add(a, _consts[70]))
	G = bL
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3986(m, G, 16985207, 0)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bN = m.G1
	if bN == aL {
		aj = G
		ak = ag
		al = ah
		am = ai
		an = aL
		goto d
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn4013(m, o, 16829731)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aj = o
		ak = H
		al = I
		am = J
		an = 2
		goto d
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ao = L + 16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		aO = ao
		aP = L
		aQ = ap
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	m.StepsLeft = b
	return c
y:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16829731)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		N = c
		O = p
		P = q
		Q = r
		R = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b7 = *(*int32)(unsafe.Add(a, _consts[71]))
	aq = b7
	goto D
E:
	m.StepsLeft = b - 1
	Fn3986(m, aq, 16984115, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		N = aq
		O = aO
		P = aP
		Q = aQ
		R = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5306(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, V, W, X, Y, Z, f, aa, ab, ac, ad, n, A, B, C, ae int32
	var af, ag, ah, ai, aj, ak, o, al, am, p, q, an, D, r, E, F int32
	var G, ao, H, c, s, d, g, t, h, ap, aq, I, ar, as, at, J int32
	var K, u, i, v, au, j, w, x, av, L, aw, ax, N, ay, O, y int32
	var az, z, P, aA, Q, k, aB, R, S, T, U, aC, aD, aE, aF, aG int32
	var aH, l, aI, aJ, aK int32
	e = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	n = l0
	A = e
	B = e
	C = e
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	o = e
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	p = A
	q = C
h:
	an = m.G1
	if q != 0 {
		goto i
	}
	D = 1
j:
	if D == 0 {
		k = p
		goto a
	}
	r = n
	E = p
	F = B
	G = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = m.G1
	if ao == 0 {
		goto l
	}
	d = r
	g = E
	t = F
	h = G
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
o:
	aq = m.G1
	I = 0
	if base.B2i32(aq == I)|base.B2i32(o == I) != 0 {
		goto p
	}
q:
	as = m.G1
	if as == 0 {
		goto r
	}
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	u = g
	i = t
	v = h
u:
	au = m.G1
	if au == 0 {
		goto v
	}
	x = u
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	N = x
A:
	ay = m.G1
	if ay == 0 {
		goto B
	}
	Q = N
C:
	k = Q
a:
	aB = m.G1
	if aB == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = aa
	A = ab
	B = ad
	C = ac
	goto d
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = U
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	m.StepsLeft = b
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	o = ak
	goto f
g:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	p = 1
	q = am & 128
	goto h
i:
	D = an
	goto j
l:
	H = 0
	c = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if c == 2 {
		k = H
		goto a
	}
	if c == 0 {
		goto E
	}
	if c&3 != 0 {
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&2048 != 0 {
		goto G
	}
	d = c
	g = H
	t = s
	h = s&31 - 5
	goto m
E:
	m.StepsLeft = b
	return 1
F:
	m.StepsLeft = b
	return 1
G:
	m.StepsLeft = b
	return 1
n:
	switch h {
	case 0:
		k = g
		goto a
	default:
	case 7:
		goto s
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4013(m, d, 16829731)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		R = g
		S = t
		T = h
		U = 0
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	J = *(*int32)(unsafe.Add(a, uint32(d+16)))
	K = J & -2
	u = K
	i = J
	v = K
	goto u
v:
	j = u
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 17968256 {
		N = j
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(j+52)))
	if w != 0 {
		j = w
		goto H
	}
	x = w
	goto w
x:
	m.StepsLeft = b - 1
	Fn4012(m, v, 17968256)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		R = x
		S = i
		T = v
		U = L
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	O = d + 20
	y = 1
	if i&y == 0 {
		goto I
	}
	z = O
J:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	aA = base.B2i32(P&128 == 0)
	if P&128 == 0 {
		r = z
		E = y
		F = i
		G = aA
		goto k
	}
	Q = y
	goto C
I:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	z = az
	goto J
D:
	m.StepsLeft = b
	return k
}
func Fn5433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, L, N, O, P, h, Q, R, S, T, U, c, d, i, B int32
	var j, V, W, X, Y, Z, aa, ab, q, ac, ad, C, r, k, ae, af int32
	var D, E, F, e, f, ag, s, G, ah, H, ai, aj, ak, I, al, l int32
	var am, an, n, o, ao, J, ap, aq, t, u, v, ar, as, w, at, au int32
	var av, x, y, z, A, aw, ax, ay, az, aA, aB, p, aC, aD, aE int32
	g = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	d = l1
	i = g
	B = g
	j = g
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	q = g
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	r = g
	k = B
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	F = r
	e = i
	f = j
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
m:
	ah = m.G1
	H = 0
	if base.B2i32(ah == H)|base.B2i32(q == H) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	n = e
	o = f
a:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	t = c
	u = n
	v = o
c:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	w = t
w:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
y:
	av = m.G1
	if av == 0 {
		goto z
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
	c = Q
	d = R
	i = U
	B = S
	j = T
	goto e
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = A
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	q = ab
	goto g
h:
	ad = m.G0
	C = ad - 16
	m.G0 = C
	r = base.B2i32(c == 0)
	k = C
	goto i
j:
	if r != 0 {
		n = i
		o = j
		goto a
	}
	if c&3 != 0 {
		n = i
		o = j
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		n = i
		o = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	F = E
	e = E
	f = D
	goto k
l:
	s = F
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17968976 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if G != 0 {
		s = G
		goto A
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, e, 17968976)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		x = c
		y = e
		z = f
		A = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	I = c + 20
	if f&1 == 0 {
		goto B
	}
	l = I
C:
	if d < 0 {
		t = l
		u = e
		v = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if am <= d {
		t = l
		u = e
		v = f
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d<<2+l+4)))
	m.G0 = k + 16
	m.StepsLeft = b
	return an
B:
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	l = al
	goto C
s:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16786760)
	a = m.M
	b = m.StepsLeft
	J = 1
	ap = m.G1
	if ap == J {
		x = c
		y = n
		z = o
		A = J
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	as = *(*int32)(unsafe.Add(a, _consts[72]))
	w = as
	goto w
x:
	m.StepsLeft = b - 1
	Fn3986(m, w, 16894354, k)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		x = w
		y = u
		z = v
		A = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, l, n, o int32
	var g, H, I, ar, as, at, au, av, aw, ax, h, ay, J, e, p, az int32
	var aA, K, L, aB, i, aC, aD, N, q, aE, O, aF, aG, aH, aI, aJ int32
	var aK, aL, r, aM, aN, aO, aP, aQ, aR, aS, aT, P, aU, aV, Q, aW int32
	var aX, aY, aZ, a0, a1, R, a2, a3, a4, a5, a6, S, a7, s, a8, T int32
	var U, a9, ba, V, c, t, bb, bc, bd, u, j, be, W, bf, bg, bh int32
	var bi, bj, v, bk, bl, bm, bn, w, D, E, X, bo, bp, bq, br, bs int32
	var bt, bu, Y, bv, bw, F, bx, Z, by, bz, aa, bA, bB, bC, bD, bE int32
	var bF, bG, x, bH, bI, bJ, ab, ac, bK, k, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, G, bT, bU, bV, bW, bX, bY, bZ, b0, ad, b1, b2, b3, b4 int32
	var b5, b6, b7, ae, b8, b9, ca, cb, cc, cd, ce, cf, cg, af, ch, y int32
	var z, A, B, ci, cj, ck, cl, cm, cn, f, co, cp, cq int32
	C = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	l = l0
	n = l1
	o = l2
	g = l3
	H = C
	I = C
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	h = C
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	e = H
	p = I
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	i = p
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
	q = e
o:
	aE = m.G1
	O = 0
	if base.B2i32(aE == O)|base.B2i32(h == O) != 0 {
		goto p
	}
	s = q
q:
	a8 = m.G1
	if s != 0 {
		goto r
	}
	T = 1
s:
	if T == 0 {
		c = s
		t = i
		goto b
	}
	U = s
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	V = U
v:
	c = V
	t = i
b:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	u = g
	j = t
x:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	k = u
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	af = l
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = al
	n = aq
	o = am
	g = an
	H = ao
	I = ap
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = B
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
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
	h = ax
	goto i
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	e = J
	p = base.B2i32(J&2176 == 0)
	goto k
l:
	if p == 0 {
		goto F
	}
	K = 0
	L = base.B2i32(e&512 == K)
	if L == K {
		goto G
	}
	i = base.B2i32(e&64 == 0)
	goto m
F:
	aA = *(*int32)(unsafe.Add(a, _consts[55]))
	c = aA
	t = p
	goto b
G:
	aB = *(*int32)(unsafe.Add(a, _consts[73]))
	c = aB
	t = L
	goto b
n:
	if i != 0 {
		goto H
	}
	N = 10
I:
	q = N
	goto o
H:
	aD = base.B2i32(e&256 == 0)
	if e&256 == 0 {
		U = aD
		goto t
	}
	N = 11
	goto I
p:
	aF = m.G1
	if aF == 2 {
		goto J
	}
	r = q
K:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto L
	}
	P = 0
M:
	if base.B2i32(aM == 0)|base.B2i32(P == 0) != 0 {
		goto N
	}
	Q = r
O:
	aW = m.G1
	if aW == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		y = g
		z = q
		A = i
		B = 0
		goto a
	}
	s = S
	goto q
J:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	r = aL
	goto K
Q:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + R
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + R
	S = 0
	goto c
L:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = aT
	goto M
N:
	m.StepsLeft = b - 1
	aU = Fn3583(m, r)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto Q
	}
	Q = aU
	goto O
P:
	S = Q
	goto c
r:
	T = a8
	goto s
u:
	ba = *(*int32)(unsafe.Add(a, uint32(n+68)))
	V = ba
	goto v
w:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	u = bd
	j = bc
	goto x
y:
	W = 0
	bf = m.G1
	if bf == 2 {
		goto R
	}
	w = j
	D = u
	E = c
	X = W
S:
	bo = m.G1
	if bo == 2 {
		goto T
	}
	Y = W
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	F = X
W:
	bx = m.G1
	Z = 0
	if base.B2i32(bx == Z)|base.B2i32(Y == Z) != 0 {
		goto X
	}
	aa = w
Y:
	bA = m.G1
	if bA == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = 1
	bK = m.G1
	if bK == ac {
		y = u
		z = c
		A = j
		B = ac
		goto a
	}
	k = ab
	goto z
R:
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
	w = bk
	D = bl
	E = bm
	X = bn
	goto S
aa:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	ab = 0
	goto d
T:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	Y = bu
	goto U
V:
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	F = bw
	goto W
X:
	m.StepsLeft = b - 1
	by = Fn7520(m, F, w, D, E)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto aa
	}
	aa = by
	goto Y
Z:
	ab = aa
	goto d
A:
	bM = m.G1
	if bM == 2 {
		goto ab
	}
	G = k
ac:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto ad
	}
	ad = 0
ae:
	if base.B2i32(bT == 0)|base.B2i32(ad == 0) != 0 {
		goto af
	}
ag:
	b2 = m.G1
	if b2 == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		y = k
		z = c
		A = j
		B = 2
		goto a
	}
	goto B
ab:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	G = bS
	goto ac
ah:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + ae
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = G
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + ae
	goto e
ad:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ad = b0
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6623(m, G)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ah
	}
	goto ag
C:
	m.StepsLeft = b - 1
	cf = Fn5601(m, l, n, o, k)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		y = k
		z = c
		A = j
		B = 3
		goto a
	}
	af = cf
	goto D
E:
	m.StepsLeft = b
	return af
}
func Fn5730(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ax, ay, az, aA, aB, p, aC, aD, aE, aF, aG, u, v, G, w int32
	var g, aH, aI, aJ, aK, aL, aM, aN, f, aO, Z, H, aP, aQ, aR, aS int32
	var aT, I, aU, aV, aW, c, aa, ab, aX, aY, aZ, a0, a1, a2, a3, x int32
	var a4, a5, ac, J, h, a6, a7, a8, q, a9, ad, ba, ae, bb, bc, K int32
	var bd, y, be, af, bf, ag, bg, L, bh, z, bi, bj, bk, ah, bl, bm int32
	var ai, aj, bn, N, O, P, bo, bp, bq, br, bs, bt, Q, bu, bv, bw int32
	var ak, bx, i, by, bz, A, bA, bB, R, S, al, am, an, bC, ao, ap int32
	var T, bD, U, bE, bF, V, bG, e, B, bH, d, bI, bJ, bK, C, bL int32
	var aq, bM, bN, ar, D, r, bO, bP, bQ, E, bR, F, W, X, bS, bT int32
	var bU, as, at, au, bV, bW, bX, bY, bZ, b0, b1, b2, Y, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, av, cb, cc, cd, ce, cf, cg, ch, aw, ci, cj int32
	var ck, cl, cm, cn, co, j, k, l, n, o, cp, cq, cr, cs, ct, cu int32
	var s, cv, cw, cx int32
	t = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	u = l0
	v = l1
	G = t
	w = t
	g = t
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	f = t
i:
	aO = m.G1
	Z = 0
	if base.B2i32(aO == Z)|base.B2i32(f == Z) != 0 {
		goto j
	}
	i = u
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	A = G
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	T = A
o:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	V = i
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	e = V
	B = T
c:
	bH = m.G1
	if bH != 0 {
		goto s
	}
	d = e
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	C = B
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	D = C
	r = g
x:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	E = d
z:
	bR = m.G1
	if bR|E == 0 {
		as = D
		at = E
		au = r
		goto A
	}
	F = D
	W = E
	X = r
B:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	as = F
	at = W
	au = X
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 5) != 0 {
		goto F
	}
G:
	co = m.G1
	if co == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	u = aC
	v = aG
	G = aD
	w = aE
	g = aF
	goto g
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = o
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = n
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
	m.StepsLeft = b
	return 0
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	f = aN
	goto i
j:
	H = 0
	aP = m.G1
	if aP == 2 {
		goto I
	}
	c = u
	aa = H
	ab = H
J:
	aX = m.G1
	if aX == 2 {
		goto K
	}
	x = H
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	J = aa
	h = ab
N:
	a6 = m.G1
	if a6 == 0 {
		goto O
	}
	q = J
P:
	a9 = m.G1
	if q != 0 {
		goto Q
	}
	ad = 1
R:
	if ad != 0 {
		goto S
	}
	y = q
T:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(x == 1) != 0 {
		goto U
	}
	L = c
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	z = L
X:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(x == 2) != 0 {
		goto Y
	}
	ah = z
Z:
	bl = m.G1
	if bl == 0 {
		goto aa
	}
	ai = ah
ab:
	aj = ai
ac:
	bn = m.G1
	if bn == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		j = u
		k = G
		l = w
		n = g
		o = 0
		goto a
	}
	i = ak
	goto k
I:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	aV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = aU
	aa = aW
	ab = aV
	goto J
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = P
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	ak = 0
	goto d
K:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	x = a3
	goto L
M:
	a5 = m.G0
	ac = a5 - 16
	m.G0 = ac
	J = base.B2i32(c == 0)
	h = ac
	goto N
O:
	if J != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 == 5 {
		aj = c
		goto ac
	}
e:
	a8 = *(*int32)(unsafe.Add(a, _consts[74]))
	q = a8
	goto P
Q:
	ad = a9
	goto R
S:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(x == ae) != 0 {
		goto ae
	}
	K = q
af:
	bd = m.G1
	if bd == 0 {
		goto ag
	}
ah:
	y = K
	goto T
ae:
	m.StepsLeft = b - 1
	bb = Fn7932(m, 16856401, 7)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		N = c
		O = q
		P = 0
		goto b
	}
	K = bb
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[74])) = K
	goto ah
U:
	af = 0
	m.StepsLeft = b - 1
	bf = Fn8756(m, c, y, af, af, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bg = m.G1
	if bg == ag {
		N = c
		O = y
		P = ag
		goto b
	}
	L = bf
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	z = h + 12
	goto X
Y:
	m.StepsLeft = b - 1
	bj = Fn7599(m, z)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		N = z
		O = y
		P = 2
		goto b
	}
	ah = bj
	goto Z
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = bm
	goto ab
ad:
	m.G0 = h + 16
	ak = aj
	goto d
l:
	bz = *(*int32)(unsafe.Add(a, _consts[38]))
	A = bz
	goto m
n:
	if A != 0 {
		e = i
		B = A
		goto c
	}
	bB = m.G0
	R = 16
	S = bB - R
	m.G0 = S
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	bC = *(*int32)(unsafe.Add(a, uint32(am+R)))
	ao = *(*int32)(unsafe.Add(a, uint32(bC+32)))
	m.G0 = S + R
	ap = base.B2i32(ao == an)
	if ao == an {
		e = i
		B = ap
		goto c
	}
	T = ap
	goto o
p:
	U = 1
	m.StepsLeft = b - 1
	bE = Fn6690(m, i, v, U)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == U {
		j = i
		k = T
		l = w
		n = g
		o = U
		goto a
	}
	V = bE
	goto q
r:
	m.StepsLeft = b
	return V
s:
	d = w
	goto t
u:
	m.StepsLeft = b - 1
	bJ = Fn4313(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		j = e
		k = B
		l = d
		n = g
		o = 2
		goto a
	}
	C = bJ
	goto v
w:
	if C != 0 {
		F = C
		W = d
		X = g
		goto B
	}
	aq = d + 16
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bM&32 != 0 {
		goto ai
	}
	ar = aq
aj:
	D = d
	r = ar
	goto x
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bN
	goto aj
y:
	m.StepsLeft = b - 1
	bP = Fn4309(m, r)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		j = e
		k = D
		l = d
		n = r
		o = 3
		goto a
	}
	E = bP
	goto z
C:
	m.StepsLeft = b - 1
	Fn5727(m, F, v)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = e
		k = F
		l = W
		n = X
		o = 4
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return 6
F:
	bW = m.G1
	if bW == 2 {
		goto ak
	}
	Y = e
al:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto am
	}
	av = 0
an:
	if base.B2i32(b3 == 0)|base.B2i32(av == 0) != 0 {
		goto ao
	}
ap:
	cc = m.G1
	if cc == 0 {
		goto aq
	}
ar:
	cn = m.G1
	if cn == 1 {
		j = e
		k = as
		l = at
		n = au
		o = 5
		goto a
	}
	goto G
ak:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	Y = b2
	goto al
as:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + aw
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = Y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aw
	goto ar
am:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	av = ca
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4094(m, Y, 16879221)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5797(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, bT, bU, bV, bW, bX, aH, bY, bZ, c, aI, b0, b1, b2, b3, b4 int32
	var b5, b6, i, b7, b8, t, b9, aJ, G, ca, cb, cc, cd, ce, H, cf int32
	var cg, ch, u, aK, aL, ci, cj, ck, cl, cm, cn, co, aM, cp, cq, aN int32
	var I, d, cr, J, aO, K, aP, aQ, cs, n, aR, ct, L, N, cu, cv int32
	var O, aS, aT, cw, aU, aV, cx, P, cy, aW, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, Q, cI, cJ, cK, cL, cM, cN, v, cO, w, cP, R, cQ int32
	var cR, cS, cT, cU, S, cV, cW, cX, x, aX, aY, cY, cZ, c0, c1, c2 int32
	var c3, c4, aZ, c5, c6, a0, T, e, c7, U, a1, V, a2, a3, c8, o int32
	var a4, c9, W, X, da, db, Y, a5, a6, dc, a7, a8, dd, Z, de, a9 int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, aa, do, dp, dq, ba, dr, bb int32
	var ds, dt, y, du, z, dv, ab, dw, dx, dy, dz, dA, ac, dB, dC, dD int32
	var A, bc, bd, dE, dF, dG, dH, dI, dJ, dK, be, dL, dM, bf, ad, f int32
	var dN, ae, bg, af, bh, bi, dO, p, bj, dP, ag, ah, dQ, dR, ai, bk int32
	var bl, dS, bm, bn, dT, aj, dU, bo, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, ak, d4, d5, d6, d7, bp, d8, d9, B, ea, C, eb, al, ec, ed int32
	var ee, ef, eg, am, eh, ei, ej, D, bq, br, ek, el, em, en, eo, ep int32
	var eq, bs, er, es, bt, an, g, et, ao, bu, ap, bv, bw, eu, q, bx int32
	var ev, aq, ar, ew, ex, as, by, bz, ey, bA, bB, ez, at, eA, bC, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, au, eK, eL, eM, eN, bD, eO, eP int32
	var E, eQ, F, eR, av, eS, eT, eU, eV, eW, aw, eX, eY, eZ, r, bE int32
	var bF, e0, e1, e2, e3, e4, e5, e6, bG, e7, e8, bH, ax, h, e9, fa int32
	var ay, bI, az, bJ, bK, fb, s, bL, fc, aA, aB, fd, fe, aC, bM, bN int32
	var ff, bO, bP, fg, aD, fh, bQ, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var aE, fr, fs, ft, fu, bR, fv, fw, aF, fx, fy, j, k, l, fz, fA int32
	var fB, fC, fD, fE, bS, fF, fG, fH int32
	_, _, _, _, _ = cz, df, dV, eB, fi
	aG = 0
	bT = m.G1
	if bT == 2 {
		goto r
	}
	c = l0
	aI = aG
s:
	b0 = m.G1
	if b0 == 2 {
		goto t
	}
	i = aG
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	t = aI
w:
	b9 = m.G1
	aJ = 0
	if base.B2i32(b9 == aJ)|base.B2i32(i == aJ) != 0 {
		goto x
	}
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
	v = t
A:
	cO = m.G1
	if cO == 0 {
		goto B
	}
	w = v
C:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
E:
	bb = w
F:
	ds = m.G1
	if ds == 0 {
		goto G
	}
	y = bb
H:
	du = m.G1
	if du == 0 {
		goto I
	}
	z = y
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
L:
	bp = z
M:
	d8 = m.G1
	if d8 == 0 {
		goto N
	}
	B = bp
O:
	ea = m.G1
	if ea == 0 {
		goto P
	}
	C = B
Q:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
S:
	bD = C
T:
	eO = m.G1
	if eO == 0 {
		goto U
	}
	E = bD
V:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	F = E
X:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
Z:
	bR = F
aa:
	fv = m.G1
	if fv == 0 {
		goto ab
	}
	aF = c
ac:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(i == 5) != 0 {
		goto ad
	}
b:
	m.StepsLeft = b
	return
r:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	c = bY
	aI = bZ
	goto s
a:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = l
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = j
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = k
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	m.StepsLeft = b
	return
t:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	i = b6
	goto u
v:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+128))))
	if b8 != 1 {
		goto b
	}
	t = c + 8
	goto w
x:
	G = 0
	ca = m.G1
	if ca == 2 {
		goto ae
	}
	u = t
	aK = G
	aL = G
af:
	ci = m.G1
	if ci == 2 {
		goto ag
	}
	aM = G
ah:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	I = aK
	d = aL
aj:
	cr = m.G1
	if cr == 0 {
		goto ak
	}
	P = I
al:
	cy = m.G1
	aW = 0
	if base.B2i32(cy == aW)|base.B2i32(aM == aW) != 0 {
		goto am
	}
d:
	cB = m.G1
	if cB == 0 {
		goto an
	}
e:
	cL = m.G1
	if cL == 1 {
		j = c
		k = t
		l = 0
		goto a
	}
	goto y
ae:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+8))
	u = cf
	aK = ch
	aL = cg
	goto af
ao:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	goto e
ag:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aM = co
	goto ah
ai:
	cq = m.G0
	aN = cq - 16
	m.G0 = aN
	I = base.B2i32(u == 0)
	d = aN
	goto aj
ak:
	if I != 0 {
		goto d
	}
	J = 0
	aO = *(*int32)(unsafe.Add(a, _consts[38]))
	if aO == J {
		goto ap
	}
	n = aO
aq:
	aR = n + 156
	if n != 0 {
		goto ar
	}
as:
	L = n
	N = aR
f:
	m.StepsLeft = b - 1
	cu = Fn4441(m, L)
	a = m.M
	b = m.StepsLeft
	O = N
	aS = cu
at:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if aT != 0 {
		goto au
	}
	aU = 0
av:
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(aV)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aV)
	cx = aU & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cx)
	P = d + 4
	goto al
aw:
	cv = *(*int32)(unsafe.Add(a, uint32(n+328)))
	O = aR
	aS = cv
	goto at
ap:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	aP = 156
	if K == 0 {
		L = J
		N = aP
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if aQ == 0 {
		L = J
		N = aP
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	n = cs
	goto aq
ar:
	ct = *(*int32)(unsafe.Add(a, _consts[62]))
	if ct == 0 {
		goto aw
	}
	goto as
au:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aT+8))))
	aU = cw
	goto av
am:
	m.StepsLeft = b - 1
	cz = Fn7473(m, u, 2527, P)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto ao
	}
	goto d
an:
	m.G0 = d + 16
	goto e
z:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c+129))))
	v = base.B2i32(cN != 1)
	goto A
B:
	if v != 0 {
		bb = v
		goto F
	}
	w = c + 32
	goto C
D:
	R = 0
	cQ = m.G1
	if cQ == 2 {
		goto ax
	}
	x = w
	aX = R
	aY = R
ay:
	cY = m.G1
	if cY == 2 {
		goto az
	}
	aZ = R
aA:
	c5 = m.G1
	if c5 == 0 {
		goto aB
	}
	T = aX
	e = aY
aC:
	c7 = m.G1
	if c7 == 0 {
		goto aD
	}
	Z = T
aE:
	de = m.G1
	a9 = 0
	if base.B2i32(de == a9)|base.B2i32(aZ == a9) != 0 {
		goto aF
	}
g:
	dh = m.G1
	if dh == 0 {
		goto aG
	}
h:
	ba = 1
	dr = m.G1
	if dr == ba {
		j = c
		k = w
		l = ba
		goto a
	}
	goto E
ax:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(S)))
	cW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	x = cV
	aX = cX
	aY = cW
	goto ay
aH:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	goto h
az:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aZ = c4
	goto aA
aB:
	c6 = m.G0
	a0 = c6 - 16
	m.G0 = a0
	T = base.B2i32(x == 0)
	e = a0
	goto aC
aD:
	if T != 0 {
		goto g
	}
	U = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[38]))
	if a1 == U {
		goto aI
	}
	o = a1
aJ:
	a4 = o + 156
	if o != 0 {
		goto aK
	}
aL:
	W = o
	X = a4
i:
	m.StepsLeft = b - 1
	da = Fn4441(m, W)
	a = m.M
	b = m.StepsLeft
	Y = X
	a5 = da
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a6 != 0 {
		goto aN
	}
	a7 = 0
aO:
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+13)) = uint16(a8)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(a8)
	dd = a7 & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dd)
	Z = e + 4
	goto aE
aP:
	db = *(*int32)(unsafe.Add(a, uint32(o+328)))
	Y = a4
	a5 = db
	goto aM
aI:
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	a2 = 156
	if V == 0 {
		W = U
		X = a2
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if a3 == 0 {
		W = U
		X = a2
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	o = c8
	goto aJ
aK:
	c9 = *(*int32)(unsafe.Add(a, _consts[62]))
	if c9 == 0 {
		goto aP
	}
	goto aL
aN:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a6+8))))
	a7 = dc
	goto aO
aF:
	m.StepsLeft = b - 1
	df = Fn7473(m, x, 2527, Z)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aH
	}
	goto g
aG:
	m.G0 = e + 16
	goto h
G:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c+132))))
	y = base.B2i32(dt != 1)
	goto H
I:
	if y != 0 {
		bp = y
		goto M
	}
	z = c + 104
	goto J
K:
	ab = 0
	dw = m.G1
	if dw == 2 {
		goto aQ
	}
	A = z
	bc = ab
	bd = ab
aR:
	dE = m.G1
	if dE == 2 {
		goto aS
	}
	be = ab
aT:
	dL = m.G1
	if dL == 0 {
		goto aU
	}
	ad = bc
	f = bd
aV:
	dN = m.G1
	if dN == 0 {
		goto aW
	}
	aj = ad
aX:
	dU = m.G1
	bo = 0
	if base.B2i32(dU == bo)|base.B2i32(be == bo) != 0 {
		goto aY
	}
j:
	dX = m.G1
	if dX == 0 {
		goto aZ
	}
k:
	d7 = m.G1
	if d7 == 1 {
		j = c
		k = z
		l = 2
		goto a
	}
	goto L
aQ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	dC = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	A = dB
	bc = dD
	bd = dC
	goto aR
a0:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = A
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	goto k
aS:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	be = dK
	goto aT
aU:
	dM = m.G0
	bf = dM - 16
	m.G0 = bf
	ad = base.B2i32(A == 0)
	f = bf
	goto aV
aW:
	if ad != 0 {
		goto j
	}
	ae = 0
	bg = *(*int32)(unsafe.Add(a, _consts[38]))
	if bg == ae {
		goto a1
	}
	p = bg
a2:
	bj = p + 156
	if p != 0 {
		goto a3
	}
a4:
	ag = p
	ah = bj
l:
	m.StepsLeft = b - 1
	dQ = Fn4441(m, ag)
	a = m.M
	b = m.StepsLeft
	ai = ah
	bk = dQ
a5:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bl != 0 {
		goto a6
	}
	bm = 0
a7:
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+13)) = uint16(bn)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(bn)
	dT = bm & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(dT)
	aj = f + 4
	goto aX
a8:
	dR = *(*int32)(unsafe.Add(a, uint32(p+328)))
	ai = bj
	bk = dR
	goto a5
a1:
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	bh = 156
	if af == 0 {
		ag = ae
		ah = bh
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if bi == 0 {
		ag = ae
		ah = bh
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	p = dO
	goto a2
a3:
	dP = *(*int32)(unsafe.Add(a, _consts[62]))
	if dP == 0 {
		goto a8
	}
	goto a4
a6:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bl+8))))
	bm = dS
	goto a7
aY:
	m.StepsLeft = b - 1
	dV = Fn7473(m, A, 2528, aj)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a0
	}
	goto j
aZ:
	m.G0 = f + 16
	goto k
N:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+130))))
	B = base.B2i32(d9 != 1)
	goto O
P:
	if B != 0 {
		bD = B
		goto T
	}
	C = c + 56
	goto Q
R:
	al = 0
	ec = m.G1
	if ec == 2 {
		goto a9
	}
	D = C
	bq = al
	br = al
ba:
	ek = m.G1
	if ek == 2 {
		goto bb
	}
	bs = al
bc:
	er = m.G1
	if er == 0 {
		goto bd
	}
	an = bq
	g = br
be:
	et = m.G1
	if et == 0 {
		goto bf
	}
	at = an
bg:
	eA = m.G1
	bC = 0
	if base.B2i32(eA == bC)|base.B2i32(bs == bC) != 0 {
		goto bh
	}
m:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
n:
	eN = m.G1
	if eN == 1 {
		j = c
		k = C
		l = 3
		goto a
	}
	goto S
a9:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(am)))
	ei = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(am)+8))
	D = eh
	bq = ej
	br = ei
	goto ba
bj:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(au))) = D
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	goto n
bb:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bs = eq
	goto bc
bd:
	es = m.G0
	bt = es - 16
	m.G0 = bt
	an = base.B2i32(D == 0)
	g = bt
	goto be
bf:
	if an != 0 {
		goto m
	}
	ao = 0
	bu = *(*int32)(unsafe.Add(a, _consts[38]))
	if bu == ao {
		goto bk
	}
	q = bu
bl:
	bx = q + 156
	if q != 0 {
		goto bm
	}
bn:
	aq = q
	ar = bx
o:
	m.StepsLeft = b - 1
	ew = Fn4441(m, aq)
	a = m.M
	b = m.StepsLeft
	as = ar
	by = ew
bo:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	if bz != 0 {
		goto bp
	}
	bA = 0
bq:
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+13)) = uint16(bB)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bB)
	ez = bA & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ez)
	at = g + 4
	goto bg
br:
	ex = *(*int32)(unsafe.Add(a, uint32(q+328)))
	as = bx
	by = ex
	goto bo
bk:
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap
	bv = 156
	if ap == 0 {
		aq = ao
		ar = bv
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if bw == 0 {
		aq = ao
		ar = bv
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	q = eu
	goto bl
bm:
	ev = *(*int32)(unsafe.Add(a, _consts[62]))
	if ev == 0 {
		goto br
	}
	goto bn
bp:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bz+8))))
	bA = ey
	goto bq
bh:
	m.StepsLeft = b - 1
	eB = Fn7473(m, D, 2527, at)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bj
	}
	goto m
bi:
	m.G0 = g + 16
	goto n
U:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c+131))))
	E = base.B2i32(eP != 1)
	goto V
W:
	if E != 0 {
		bR = E
		goto aa
	}
	F = c + 80
	goto X
Y:
	av = 0
	eS = m.G1
	if eS == 2 {
		goto bs
	}
	r = F
	bE = av
	bF = av
bt:
	e0 = m.G1
	if e0 == 2 {
		goto bu
	}
	bG = av
bv:
	e7 = m.G1
	if e7 == 0 {
		goto bw
	}
	ax = bE
	h = bF
bx:
	e9 = m.G1
	if e9 == 0 {
		goto by
	}
	aD = ax
bz:
	fh = m.G1
	bQ = 0
	if base.B2i32(fh == bQ)|base.B2i32(bG == bQ) != 0 {
		goto bA
	}
c:
	fk = m.G1
	if fk == 0 {
		goto bB
	}
p:
	fu = m.G1
	if fu == 1 {
		j = c
		k = F
		l = 4
		goto a
	}
	goto Z
bs:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	r = eX
	bE = eZ
	bF = eY
	goto bt
bC:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = r
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 12
	goto p
bu:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bG = e6
	goto bv
bw:
	e8 = m.G0
	bH = e8 - 16
	m.G0 = bH
	ax = base.B2i32(r == 0)
	h = bH
	goto bx
by:
	if ax != 0 {
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if fa == 0 {
		goto c
	}
	ay = 0
	bI = *(*int32)(unsafe.Add(a, _consts[38]))
	if bI == ay {
		goto bD
	}
	s = bI
bE:
	bL = s + 156
	if s != 0 {
		goto bF
	}
bG:
	aA = s
	aB = bL
q:
	m.StepsLeft = b - 1
	fd = Fn4441(m, aA)
	a = m.M
	b = m.StepsLeft
	aC = aB
	bM = fd
bH:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	bN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bN != 0 {
		goto bI
	}
	bO = 0
bJ:
	bP = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+13)) = uint16(bP)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(bP)
	fg = bO & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(fg)
	aD = h + 4
	goto bz
bK:
	fe = *(*int32)(unsafe.Add(a, uint32(s+328)))
	aC = bL
	bM = fe
	goto bH
bD:
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = az
	bJ = 156
	if az == 0 {
		aA = ay
		aB = bJ
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if bK == 0 {
		aA = ay
		aB = bJ
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	s = fb
	goto bE
bF:
	fc = *(*int32)(unsafe.Add(a, _consts[62]))
	if fc == 0 {
		goto bK
	}
	goto bG
bI:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bN+8))))
	bO = ff
	goto bJ
bA:
	m.StepsLeft = b - 1
	fi = Fn7473(m, r, 2529, aD)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bC
	}
	goto c
bB:
	m.G0 = h + 16
	goto p
ab:
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = fw
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4507(m, aF)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = aF
		k = bR
		l = 5
		goto a
	}
	goto b
	goto b
}
func Fn5960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ai, aj, ak, al, am, y, an, ao, d, c, ap, aq, ar, as, at int32
	var au, av, e, aw, ax, z, f, ay, A, g, az, B, C, aA, D, E int32
	var aB, aC, aD, aE, aF, F, aG, aH, i, G, aI, aJ, aK, aL, aM, aN int32
	var aO, H, aP, aQ, j, k, aR, I, aS, aT, J, aU, aV, aW, aX, aY int32
	var aZ, a0, K, a1, a2, a3, L, a4, v, a5, l, a6, a7, a8, a9, ba int32
	var bb, bc, bd, n, be, bf, bg, bh, bi, bj, bk, bl, N, O, bm, bn int32
	var P, bo, bp, bq, br, bs, bt, Q, bu, bv, bw, bx, by, R, S, bz int32
	var h, bA, bB, bC, bD, bE, bF, bG, bH, o, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, T, U, bQ, bR, V, bS, bT, bU, bV, bW, bX, W, bY, bZ int32
	var b0, b1, b2, X, b3, w, b4, Y, b5, b6, b7, b8, b9, Z, ca, cb int32
	var p, aa, cc, cd, ce, cf, cg, ch, ci, ab, cj, ck, q, r, cl, ac int32
	var cm, cn, ad, co, cp, cq, cr, cs, ct, cu, ae, cv, cw, cx, af, cy int32
	var ag, cz, s, t, u, cA, cB, cC, cD, cE, cF, ah, cG, cH, cI int32
	x = 0
	ai = m.G1
	if ai == 2 {
		goto j
	}
	d = l0
	c = l1
k:
	ap = m.G1
	if ap == 2 {
		goto l
	}
	e = x
m:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto n
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	f = d + 4
a:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	g = c + 4
b:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	B = base.B2i32(ay != az)
o:
	if B != 0 {
		goto p
	}
	C = 1
q:
	if C != 0 {
		goto r
	}
	l = d
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	h = l
u:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	w = c
w:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	ag = h
y:
	cz = m.G1
	if cz == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = an
	c = ao
	goto k
c:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = u
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = t
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	m.StepsLeft = b
	return 0
l:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	e = av
	goto m
n:
	B = x
	goto o
d:
	switch d {
	case 0:
		f = 18723716
		goto a
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	if d&1 != 0 {
		goto C
	}
	z = 18725212
D:
	f = z
	goto a
B:
	f = 18723712
	goto a
A:
	f = 18723708
	goto a
C:
	z = 18723644
	goto D
e:
	switch c {
	case 0:
		g = 18723716
		goto b
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	if c&1 != 0 {
		goto G
	}
	A = 18725212
H:
	g = A
	goto b
F:
	g = 18723712
	goto b
E:
	g = 18723708
	goto b
G:
	A = 18723644
	goto H
p:
	C = aw
	goto q
r:
	aA = m.G1
	D = 0
	if base.B2i32(aA == D)|base.B2i32(e == D) != 0 {
		goto I
	}
	v = d
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	l = v
	goto s
I:
	E = 0
	aB = m.G1
	if aB == 2 {
		goto L
	}
	i = d
	G = E
M:
	aI = m.G1
	if aI == 2 {
		goto N
	}
	H = E
O:
	aP = m.G1
	if aP == 0 {
		goto P
	}
	k = G
Q:
	aR = m.G1
	I = 0
	if base.B2i32(aR == I)|base.B2i32(H == I) != 0 {
		goto R
	}
	J = i
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G1
	if a4 == 1 {
		s = d
		t = c
		u = 0
		goto c
	}
	v = L
	goto J
L:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	aH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = aG
	G = aH
	goto M
U:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = k
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	L = 0
	goto f
N:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	H = aO
	goto O
P:
	aQ = m.G0
	j = aQ - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	k = j
	goto Q
R:
	m.StepsLeft = b - 1
	aS = Fn3058(m, 2, k)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto U
	}
	J = aS
	goto S
T:
	m.G0 = k + 16
	L = J
	goto f
K:
	m.StepsLeft = b
	return v
t:
	a7 = m.G1
	if a7 == 2 {
		goto V
	}
	n = l
W:
	be = m.G1
	bf = m.G1
	if bf == 2 {
		goto X
	}
	N = 0
Y:
	if base.B2i32(be == 0)|base.B2i32(N == 0) != 0 {
		goto Z
	}
	P = n
aa:
	bo = m.G1
	if bo == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = 1
	bz = m.G1
	if bz == S {
		s = l
		t = c
		u = S
		goto c
	}
	h = R
	goto u
V:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = bd
	goto W
ac:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + Q
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = n
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + Q
	R = 0
	goto g
X:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	N = bl
	goto Y
Z:
	O = 1
	m.StepsLeft = b - 1
	bm = Fn6104(m, n, O)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == O {
		goto ac
	}
	P = bm
	goto aa
ab:
	R = P
	goto g
v:
	bB = m.G1
	if bB == 2 {
		goto ad
	}
	o = c
ae:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto af
	}
	T = 0
ag:
	if base.B2i32(bI == 0)|base.B2i32(T == 0) != 0 {
		goto ah
	}
	V = o
ai:
	bS = m.G1
	if bS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = m.G1
	if b3 == 1 {
		s = h
		t = c
		u = 2
		goto c
	}
	w = X
	goto w
ad:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	o = bH
	goto ae
ak:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + W
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = o
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + W
	X = 0
	goto h
af:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	T = bP
	goto ag
ah:
	U = 1
	m.StepsLeft = b - 1
	bQ = Fn6104(m, o, U)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == U {
		goto ak
	}
	V = bQ
	goto ai
aj:
	X = V
	goto h
x:
	Y = 0
	b5 = m.G1
	if b5 == 2 {
		goto al
	}
	p = h
	aa = Y
am:
	cc = m.G1
	if cc == 2 {
		goto an
	}
	ab = Y
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	r = aa
aq:
	cl = m.G1
	ac = 0
	if base.B2i32(cl == ac)|base.B2i32(ab == ac) != 0 {
		goto ar
	}
	ad = p
as:
	co = m.G1
	if co == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cy = m.G1
	if cy == 1 {
		s = h
		t = w
		u = 3
		goto c
	}
	ag = af
	goto y
al:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	p = ca
	aa = cb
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
	ae = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = r
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	af = 0
	goto i
an:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ab = ci
	goto ao
ap:
	ck = m.G0
	q = ck - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	r = q
	goto aq
ar:
	m.StepsLeft = b - 1
	cm = Fn3058(m, 2, r)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto au
	}
	ad = cm
	goto as
at:
	m.G0 = r + 16
	af = ad
	goto i
z:
	m.StepsLeft = b
	return ag
}
func Fn6066(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a1, a2, a3, a4, a5, E, a6, a7, a8, q, r, l, a9, ba, bb int32
	var bc, bd, be, bf, e, bg, al, F, bh, bi, bj, bk, bl, s, bm, bn int32
	var bo, bp, t, G, H, I, bq, br, bs, bt, bu, bv, bw, bx, am, an int32
	var by, bz, ao, bA, bB, bC, bD, bE, bF, bG, u, bH, bI, bJ, ap, bK int32
	var v, bL, J, bM, bN, bO, bP, bQ, K, bR, bS, bT, d, aq, L, bU int32
	var bV, bW, bX, bY, bZ, b0, N, b1, b2, ar, as, b3, O, P, b4, at int32
	var Q, b5, b6, f, b7, R, b8, b9, ca, cb, au, cc, av, aw, cd, ax int32
	var ay, az, ce, cf, cg, ch, ci, cj, S, ck, cl, cm, T, aA, cn, c int32
	var co, U, aB, aC, cp, cq, V, W, n, cr, aD, cs, X, ct, cu, cv int32
	var cw, cx, aE, cy, cz, aF, aG, cA, cB, cC, cD, cE, cF, cG, aH, cH int32
	var cI, w, cJ, Y, aI, cK, cL, Z, aa, x, cM, aJ, cN, cO, ab, cP int32
	var aK, cQ, cR, aL, y, cS, cT, cU, cV, cW, cX, cY, aM, cZ, c0, c1 int32
	var ac, c2, aN, k, c3, c4, ad, c5, aO, aP, z, c6, c7, c8, A, c9 int32
	var o, ae, da, aQ, db, dc, dd, de, df, aR, dg, dh, B, aS, di, af int32
	var dj, dk, dl, dm, dn, do, dp, dq, aT, dr, ds, ag, dt, aU, du, dv int32
	var ah, dw, dx, dy, dz, dA, dB, aV, dC, dD, dE, aW, dF, p, dG, dH int32
	var ai, dI, dJ, dK, aj, dL, aX, aY, aZ, dM, dN, dO, a0, C, dP, g int32
	var h, i, j, dQ, dR, dS, dT, dU, dV, ak, dW, dX, dY int32
	D = 0
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	q = l0
	r = D
	l = D
n:
	a9 = m.G1
	if a9 == 2 {
		goto o
	}
	e = D
p:
	bg = m.G1
	al = 0
	if base.B2i32(bg == al)|base.B2i32(e == al) != 0 {
		goto q
	}
	v = q
r:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	c = v
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	n = r
v:
	cr = m.G1
	if n != 0 {
		goto w
	}
	aD = 1
x:
	if aD != 0 {
		goto y
	}
	k = n
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	ad = l
B:
	c5 = m.G1
	if c5|ad == 0 {
		goto C
	}
	z = ad
D:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	A = k
F:
	c9 = m.G1
	if c9 == 0 {
		goto G
	}
	o = A
	ae = z
H:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	p = ae
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	ai = o
L:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	aj = ai
N:
	dL = m.G1
	if aj != 0 {
		goto O
	}
	aX = 1
P:
	if aX == 0 {
		C = c
		goto b
	}
	aY = aj
	aZ = p
Q:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	a0 = c
S:
	C = a0
b:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q = a6
	r = a8
	l = a7
	goto n
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = j
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = i
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	m.StepsLeft = b
	return 0
o:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	e = bf
	goto p
q:
	F = 0
	bh = m.G1
	if bh == 2 {
		goto U
	}
	t = q
	G = 2865
	H = F
	I = F
V:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto W
	}
	am = F
X:
	if base.B2i32(bq == 0)|base.B2i32(am == 0) != 0 {
		goto Y
	}
	ao = t
Z:
	bA = m.G1
	if bA == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bK = m.G1
	if bK == 1 {
		g = q
		h = r
		i = l
		j = 0
		goto a
	}
	v = ap
	goto r
U:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bm
	G = bn
	H = bo
	I = bp
	goto V
ab:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = I
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	ap = 0
	goto g
W:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	am = bx
	goto X
Y:
	an = 1
	m.StepsLeft = b - 1
	by = Fn8642(m, t, G, H, I, an)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == an {
		goto ab
	}
	ao = by
	goto Z
aa:
	ap = ao
	goto g
s:
	J = 0
	bM = m.G1
	if bM == 2 {
		goto ac
	}
	d = v
	aq = J
	L = J
ad:
	bU = m.G1
	if bU == 2 {
		goto ae
	}
	N = J
af:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
	P = aq
ah:
	b4 = m.G1
	at = 0
	if base.B2i32(b4 == at)|base.B2i32(N == at) != 0 {
		goto ai
	}
	f = P
aj:
	b7 = m.G1
	if b7 != 0 {
		goto ak
	}
	R = base.B2i32(f == 0)
al:
	b8 = m.G1
	if b8 == 0 {
		goto am
	}
an:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(N == 1) != 0 {
		goto ao
	}
	av = f
ap:
	aw = av
aq:
	cd = m.G1
	if cd == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	cn = m.G1
	if cn == aA {
		g = v
		h = r
		i = l
		j = aA
		goto a
	}
	c = T
	goto t
ac:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	bS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = bR
	aq = bT
	L = bS
	goto ad
h:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = az
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ay
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	T = 0
	goto c
ae:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	N = b0
	goto af
ag:
	b2 = base.B2i32(d == 0)
	if d == 0 {
		O = b2
		goto d
	}
	ar = d & 3
	if ar != 0 {
		O = ar
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = base.B2i32(as&31 != 5)
	if as&31 != 5 {
		O = b3
		goto d
	}
	T = d
	goto c
d:
	P = O
	goto ah
ai:
	Q = 0
	m.StepsLeft = b - 1
	b5 = Fn8618(m, d, 3473, Q, Q)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ax = P
		ay = L
		az = Q
		goto h
	}
	f = b5
	goto aj
ak:
	R = L
	goto al
am:
	if R != 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b9&31 == 5 {
		aw = f
		goto aq
	}
i:
	goto an
ao:
	m.StepsLeft = b - 1
	cb = Fn6065(m, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	cc = m.G1
	if cc == au {
		ax = f
		ay = R
		az = au
		goto h
	}
	av = cb
	goto ap
ar:
	T = aw
	goto c
u:
	U = *(*int32)(unsafe.Add(a, _consts[75]))
	if U != 0 {
		W = U
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, _consts[76]))
	if aB < 0 {
		W = U
		goto j
	}
	aC = aB & 16777215
	cp = *(*int32)(unsafe.Add(a, _consts[49]))
	if aC < cp {
		goto as
	}
	V = 0
at:
	*(*int32)(unsafe.Add(a, _consts[75])) = V
	W = V
j:
	n = W
	goto v
as:
	cq = *(*int32)(unsafe.Add(a, uint32(aC<<4)+uint32(_consts[50])))
	V = cq
	goto at
w:
	aD = cr
	goto x
y:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 2) != 0 {
		goto au
	}
	aN = n
av:
	k = aN
	goto z
au:
	X = 0
	ct = m.G1
	if ct == 2 {
		goto aw
	}
	aF = X
	aG = X
ax:
	cA = m.G1
	if cA == 2 {
		goto ay
	}
	aH = X
az:
	cH = m.G1
	if cH == 0 {
		goto aA
	}
	w = aG
aB:
	cJ = m.G1
	if cJ == 0 {
		goto aC
	}
	aa = aF
	x = w
aD:
	cM = m.G1
	aJ = 0
	if base.B2i32(cM == aJ)|base.B2i32(aH == aJ) != 0 {
		goto aE
	}
	ab = aa
aF:
	cP = m.G1
	if cP == 0 {
		goto aG
	}
	aL = x
aH:
	y = aL
e:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c2 = m.G1
	if c2 == 1 {
		g = c
		h = n
		i = l
		j = 2
		goto a
	}
	aN = ac
	goto av
aw:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	cz = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = cz
	aG = cy
	goto ax
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = x
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aa
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	ac = 0
	goto f
ay:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aH = cG
	goto az
aA:
	cI = *(*int32)(unsafe.Add(a, _consts[46]))
	w = cI
	goto aB
aC:
	if w != 0 {
		y = w
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(0 <= Y) {
		aa = Y
		x = 0
		goto aD
	}
	aI = Y & 16777215
	cK = *(*int32)(unsafe.Add(a, _consts[49]))
	if aI < cK {
		goto aK
	}
	Z = 0
aL:
	*(*int32)(unsafe.Add(a, _consts[46])) = Z
	ac = Z
	goto f
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[50])))
	Z = cL
	goto aL
aE:
	m.StepsLeft = b - 1
	cN = Fn3607(m)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aJ
	}
	ab = cN
	goto aF
aG:
	if ab < 0 {
		y = x
		goto e
	}
	aK = ab & 16777215
	cQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if cQ <= aK {
		y = 0
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[50])))
	aL = cR
	goto aH
aI:
	ac = y
	goto f
A:
	c4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ad = base.B2i32(c4 != 1)
	goto B
C:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	aP = base.B2i32(aO&1 == 0)
	if aO&1 == 0 {
		o = k
		ae = aP
		goto H
	}
	z = aP
	goto D
E:
	m.StepsLeft = b - 1
	c7 = Fn7535(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = c
		h = k
		i = z
		j = 3
		goto a
	}
	A = c7
	goto F
G:
	if A == 0 {
		aY = A
		aZ = z
		goto Q
	}
	C = c
	goto b
I:
	aQ = 0
	db = m.G1
	if db == 2 {
		goto aM
	}
	B = c
	aS = aQ
aN:
	di = m.G1
	if di != 0 {
		goto aO
	}
	af = 0
aP:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto aQ
	}
	aT = aQ
aR:
	if base.B2i32(dj == 0)|base.B2i32(aT == 0) != 0 {
		goto aS
	}
	ag = B
aT:
	dt = m.G1
	if dt == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dF = m.G1
	if dF == 1 {
		g = c
		h = o
		i = ae
		j = 4
		goto a
	}
	p = aW
	goto J
aV:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = af
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	aW = 0
	goto k
aM:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(aR)))
	dh = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	B = dg
	aS = dh
	goto aN
aO:
	af = aS
	goto aP
aQ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aT = dq
	goto aR
aS:
	m.StepsLeft = b - 1
	dr = Fn3561(m, B)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aV
	}
	ag = dr
	goto aT
aU:
	if ag < 0 {
		ah = af
		goto l
	}
	aU = ag & 16777215
	du = *(*int32)(unsafe.Add(a, _consts[49]))
	if du <= aU {
		ah = 0
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aU<<4)+uint32(_consts[50])))
	ah = dv
l:
	aW = ah
	goto k
K:
	dH = base.B2i32(o == p)
	if o == p {
		C = c
		goto b
	}
	ai = dH
	goto L
M:
	m.StepsLeft = b - 1
	dJ = Fn7535(m, c)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		g = c
		h = ai
		i = p
		j = 5
		goto a
	}
	aj = dJ
	goto N
O:
	aX = dL
	goto P
R:
	m.StepsLeft = b - 1
	dN = Fn7652(m, c)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		g = c
		h = aY
		i = aZ
		j = 6
		goto a
	}
	a0 = dN
	goto S
T:
	m.StepsLeft = b
	return C
}
func Fn6111(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ad, ae, af, ag, ah, l, ai, aj, c, B, ak, al, am, an, ao int32
	var ap, aq, e, ar, n, as, at, C, D, o, au, E, av, aw, ax, ay int32
	var az, F, aA, aB, p, q, aC, aD, aE, aF, aG, aH, aI, aJ, G, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, H, aS, aT, aU, aV, aW, I, aX, aY int32
	var f, aZ, a0, a1, a2, a3, a4, a5, J, a6, k, a7, a8, a9, ba, bb int32
	var bc, bd, r, be, K, bf, bg, bh, L, N, bi, O, bj, bk, bl, P int32
	var bm, bn, bo, bp, bq, br, Q, bs, bt, bu, R, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, S, bG, bH, s, t, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, T, bQ, bR, bS, bT, bU, bV, bW, bX, U, bY, bZ, b0 int32
	var b1, b2, b3, V, b4, b5, W, b6, h, i, b7, b8, b9, ca, cb, cc int32
	var u, cd, ce, cf int32
	var cg, d, ch, ci, v, cj, g, X, Y, Z, aa, ab, w, x, ck, y float64
	var z, ac, cl, j float64
	A = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	c = l0
	B = A
	d = float64(0)
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	e = A
g:
	ar = m.G1
	if ar != 0 {
		goto h
	}
	n = base.B2i32(c == 0)
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	o = n
k:
	au = m.G1
	E = 0
	if base.B2i32(au == E)|base.B2i32(e == E) != 0 {
		goto l
	}
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	I = o
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	f = I
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
s:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	w = d
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	x = w
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	y = x
y:
	bz = m.G1
	if bz == 0 {
		goto z
	}
	z = y
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	ac = z
E:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	W = c
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cg = *(*float64)(unsafe.Add(a, uint32(l)+8))
	c = ai
	B = aj
	d = cg
	goto e
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = i
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = j
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	m.StepsLeft = b
	return float64(0)
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto g
h:
	n = B
	goto i
j:
	if n == 0 {
		goto I
	}
J:
	C = 0
	D = base.B2i32(c&1 == C)
	if D == C {
		goto K
	}
	o = D
	goto k
I:
	at = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		I = at
		goto o
	}
	goto J
K:
	m.StepsLeft = b
	return base.F64_convert_i32_s(c >> 1)
l:
	av = m.G1
	if av == 2 {
		goto L
	}
	p = c
	q = 16798879
M:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto N
	}
	G = 0
O:
	if base.B2i32(aC == 0)|base.B2i32(G == 0) != 0 {
		goto P
	}
Q:
	aL = m.G1
	if aL == 0 {
		goto R
	}
S:
	aV = m.G1
	if aV == 1 {
		h = o
		j = d
		i = 0
		goto a
	}
	goto m
L:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = aA
	q = aB
	goto M
T:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	goto S
N:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	G = aJ
	goto O
P:
	m.StepsLeft = b - 1
	Fn4030(m, p, q, 16863023)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto T
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aY&31 - 4
	goto q
r:
	switch f {
	case 0:
		goto U
	case 1:
		z = d
		goto A
	default:
		ac = d
		goto E
	case 6:
	case 11:
		x = d
		goto w
	}
	goto s
U:
	ch = *(*float64)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b
	return ch
t:
	a1 = m.G1
	if a1 == 2 {
		goto V
	}
	k = c
	v = float64(0)
W:
	a7 = m.G1
	if a7 == 2 {
		goto X
	}
	r = 0
Y:
	be = m.G1
	K = 0
	if base.B2i32(be == K)|base.B2i32(r == K) != 0 {
		goto Z
	}
	g = v
aa:
	bg = m.G1
	bh = m.G1
	if bh != 0 {
		goto ab
	}
	L = base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000)))
ac:
	if L != 0 {
		goto ad
	}
	N = 1
ae:
	if N != 0 {
		goto af
	}
	Z = g
ag:
	bl = m.G1
	if bl == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = 1
	bv = m.G1
	if bv == R {
		h = f
		j = d
		i = R
		goto a
	}
	w = ab
	goto u
V:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	ci = *(*float64)(unsafe.Add(a, uint32(J)+4))
	k = a6
	v = ci
	goto W
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = P
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	*(*float64)(unsafe.Add(a, uint32(Q)+4)) = aa
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	ab = float64(0)
	goto b
X:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	r = bd
	goto Y
Z:
	m.StepsLeft = b - 1
	cj = Fn3294(m, k)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		aa = v
		P = 0
		goto c
	}
	g = cj
	goto aa
ab:
	L = k
	goto ac
ad:
	N = bg
	goto ae
af:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(r == 1) != 0 {
		goto ai
	}
aj:
	bk = m.G1
	if bk != 0 {
		goto ak
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto al
	}
	X = math.Float64frombits(uint64(0x7ff0000000000000))
am:
	Y = X
an:
	Z = Y
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn3999(m, 16883269, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	bj = m.G1
	if bj == O {
		aa = g
		P = O
		goto c
	}
	goto aj
ak:
	Y = g
	goto an
al:
	X = math.Float64frombits(uint64(0xfff0000000000000))
	goto am
ah:
	ab = Z
	goto b
v:
	m.StepsLeft = b
	return w
x:
	m.StepsLeft = b - 1
	ck = Fn6108(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		h = f
		j = x
		i = 2
		goto a
	}
	y = ck
	goto y
z:
	m.StepsLeft = b
	return y
B:
	bB = m.G1
	if bB == 2 {
		goto ao
	}
	s = c
	t = 16798879
ap:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto aq
	}
	T = 0
ar:
	if base.B2i32(bI == 0)|base.B2i32(T == 0) != 0 {
		goto as
	}
at:
	bR = m.G1
	if bR == 0 {
		goto au
	}
av:
	b1 = m.G1
	if b1 == 1 {
		h = f
		j = z
		i = 3
		goto a
	}
	goto C
ao:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	bH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s = bG
	t = bH
	goto ap
aw:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = t
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	goto av
aq:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	T = bP
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4030(m, s, t, 16863023)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	V = 4
	m.StepsLeft = b - 1
	b4 = Fn6087(m, c, V, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = f
		j = ac
		i = V
		goto a
	}
	W = b4
	goto G
H:
	cl = *(*float64)(unsafe.Add(a, uint32(W+12)))
	m.StepsLeft = b
	return cl
}
func Fn6143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bs, bt, bu, bv, bw, k, bx, by, bz, bA, bB, bC, A, ah, B int32
	var aS, ai, aj, bD, bE, bF, bG, bH, bI, bJ, f, bK, bL, C, D, s int32
	var bM, aT, bN, bO, d, bP, bQ, e, g, bR, bS, E, bT, bU, bV, bW int32
	var bX, F, bY, bZ, b0, b1, ak, aU, al, am, b2, b3, b4, b5, b6, b7 int32
	var b8, G, b9, ca, H, I, l, cb, aV, cc, cd, J, ce, aW, cf, K int32
	var L, cg, ch, aX, ci, N, cj, ck, cl, aY, cm, an, ao, ap, aq, cn int32
	var co, cp, cq, cr, cs, O, ct, cu, cv, aZ, a0, cw, P, cx, cy, cz int32
	var Q, cA, ar, cB, cC, cD, cE, cF, as, cG, cH, cI, at, a1, au, cJ int32
	var cK, cL, cM, cN, cO, cP, t, cQ, cR, u, R, av, cS, a2, a3, cT int32
	var cU, v, cV, w, cW, aw, ax, cX, a4, cY, cZ, h, c0, c1, c2, c3 int32
	var c4, x, c5, c6, c7, a5, c8, S, T, U, c9, da, db, dc, dd, de int32
	var ay, df, dg, dh, a6, di, a7, V, dj, a8, dk, dl, dm, dn, do, W int32
	var dp, dq, dr, ds, X, i, Y, a9, dt, du, dv, dw, dx, dy, dz, az int32
	var dA, dB, ba, y, dC, bb, dD, dE, dF, dG, aA, dH, dI, bc, aB, dJ int32
	var dK, bd, dL, dM, be, bf, bg, dN, dO, dP, dQ, dR, dS, Z, dT, dU int32
	var dV, dW, dX, aa, dY, bh, dZ, d0, d1, d2, d3, aC, d4, d5, d6, ab int32
	var j, bi, d7, d8, d9, ea, eb, ec, ed, ac, ee, ef, aD, c, eg, bj int32
	var aE, eh, bk, ei, ej, ad, ek, el, em, ae, en, eo, bl, ep, aF, eq int32
	var af, aG, er, es, et, bm, eu, aH, aI, aJ, ev, ew, ex, ey, ez, eA int32
	var aK, eB, eC, eD, bn, eE, aL, eF, eG, eH, eI, eJ, eK, aM, eL, eM int32
	var eN, ag, aN, aO, eO, eP, eQ, eR, eS, eT, eU, aP, eV, bo, eW, eX int32
	var aQ, eY, bp, eZ, e0, bq, br, e1, e2, e3, e4, e5, e6, aR, e7, e8 int32
	var e9, fa, fb, n, o, p, q, fc, fd, fe, ff, fg, fh, r, fi, fj int32
	var fk int32
	_ = dK
	z = 0
	bs = m.G1
	if bs == 2 {
		goto p
	}
	A = l0
	ah = l1
	B = l2
	aS = z
	ai = z
	aj = z
q:
	bD = m.G1
	if bD == 2 {
		goto r
	}
	f = z
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	D = ah
	s = aS
u:
	bM = m.G1
	aT = 0
	if base.B2i32(bM == aT)|base.B2i32(f == aT) != 0 {
		goto v
	}
	d = D
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	e = ai
	g = aj
y:
	bR = m.G1
	if bR|g == 0 {
		goto z
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	P = d
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	Q = P
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	a7 = Q
F:
	V = a7
G:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	dX = m.G1
	if dX == 0 {
		goto J
	}
	aa = V
e:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	aL = aa
L:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	fb = m.G1
	if fb == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = bx
	ah = bC
	B = by
	aS = bz
	ai = bA
	aj = bB
	goto q
a:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = q
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	m.StepsLeft = b
	return 0
r:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto s
t:
	bL = m.G0
	C = bL - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ah
	D = C + 12
	s = C
	goto u
v:
	m.StepsLeft = b - 1
	bN = Fn7950(m, D)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		n = D
		o = ai
		p = aj
		q = 0
		goto a
	}
	d = bN
	goto w
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e = bQ
	g = base.B2i32(d == 0)
	goto y
z:
	if base.B2i32(d&14 == 10)&base.B2i32(174 < uint32(d)) != 0 {
		V = d
		goto G
	}
	aa = d
	goto e
A:
	E = 0
	bT = m.G1
	if bT == 2 {
		goto P
	}
	ak = e
	aU = E
	al = E
	am = E
Q:
	b2 = m.G1
	if b2 == 2 {
		goto R
	}
	G = E
S:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	I = ak
	l = aU
U:
	cb = m.G1
	aV = 0
	if base.B2i32(cb == aV)|base.B2i32(G == aV) != 0 {
		goto V
	}
	J = al
W:
	ce = m.G1
	if ce == 0 {
		goto X
	}
	K = I
	L = am
Y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(G == 1) != 0 {
		goto Z
	}
	N = K
aa:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(G == 2) != 0 {
		goto ab
	}
	aY = N
ac:
	cm = m.G1
	if cm == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = 1
	cw = m.G1
	if cw == a0 {
		n = d
		o = e
		p = g
		q = a0
		goto a
	}
	P = aZ
	goto B
P:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ak = bY
	aU = bZ
	al = b1
	am = b0
	goto Q
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aq
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(O))) = an
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ao
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aZ = 0
	goto f
R:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	G = b8
	goto S
T:
	ca = m.G0
	H = ca - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	I = H + 12
	l = H
	goto U
V:
	m.StepsLeft = b - 1
	cc = Fn7604(m, I)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		an = I
		ao = al
		ap = am
		aq = 0
		goto c
	}
	J = cc
	goto W
X:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	K = aW
	L = cf
	goto Y
Z:
	m.StepsLeft = b - 1
	ch = Fn3563(m, K)
	a = m.M
	b = m.StepsLeft
	aX = 1
	ci = m.G1
	if ci == aX {
		an = K
		ao = J
		ap = L
		aq = aX
		goto c
	}
	N = ch
	goto aa
ab:
	m.StepsLeft = b - 1
	ck = Fn7928(m, J, L, N, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		an = N
		ao = J
		ap = L
		aq = 2
		goto c
	}
	aY = ck
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	m.G0 = l + 16
	aZ = base.B2i32(aY == 10)
	goto f
C:
	cy = base.B2i32(P == 0)
	if P == 0 {
		aa = cy
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Q = cz
	goto D
E:
	ar = 0
	cB = m.G1
	if cB == 2 {
		goto ae
	}
	at = Q
	a1 = ar
	au = ar
af:
	cJ = m.G1
	if cJ == 2 {
		goto ag
	}
	t = ar
ah:
	cQ = m.G1
	if cQ == 0 {
		goto ai
	}
	R = at
	av = a1
aj:
	cS = m.G1
	a2 = 0
	if base.B2i32(cS == a2)|base.B2i32(t == a2) != 0 {
		goto ak
	}
	v = R
al:
	cV = m.G1
	if cV != 0 {
		goto am
	}
	w = base.B2i32(v&1 == 0)
an:
	cW = m.G1
	if cW == 0 {
		goto ao
	}
	ax = v
ap:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(t == 1) != 0 {
		goto aq
	}
ar:
	cZ = m.G1
	if cZ == 0 {
		goto as
	}
	h = ax
at:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
av:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(t == 2) != 0 {
		goto aw
	}
ax:
	c4 = m.G1
	if c4 == 0 {
		goto ay
	}
	x = h
g:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(t == 3) != 0 {
		goto az
	}
	a5 = x
aA:
	c8 = m.G1
	if c8 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	di = m.G1
	if di == 1 {
		n = Q
		o = e
		p = g
		q = 2
		goto a
	}
	a7 = a6
	goto F
ae:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	cH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = cG
	a1 = cI
	au = cH
	goto af
b:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = U
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = S
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = T
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	a6 = 0
	goto h
ag:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	t = cP
	goto ah
ai:
	cR = m.G0
	u = cR - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	R = u + 8 | 1
	av = u
	goto aj
ak:
	a3 = 0
	m.StepsLeft = b - 1
	cT = Fn7506(m, 18690392, R, a3)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		S = R
		T = au
		U = a3
		goto b
	}
	v = cT
	goto al
am:
	w = au
	goto an
ao:
	if w != 0 {
		h = v
		goto at
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v&-2)))
	if aw&255 == 14 {
		x = aw
		goto g
	}
	ax = aw
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cY = m.G1
	if cY == a4 {
		S = ax
		T = w
		U = a4
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if h == 0 {
		goto i
	}
	if h&2 != 0 {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c1&31 == 20 {
		x = h
		goto g
	}
i:
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		S = h
		T = w
		U = 2
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	c6 = Fn7925(m, x)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		S = x
		T = w
		U = 3
		goto b
	}
	a5 = c6
	goto aA
aB:
	m.G0 = av + 16
	a6 = a5
	goto h
H:
	a8 = 0
	dk = m.G1
	if dk == 2 {
		goto aC
	}
	X = A
	i = V
	Y = B
	a9 = a8
aD:
	dt = m.G1
	if dt == 2 {
		goto aE
	}
	az = a8
aF:
	dA = m.G1
	if dA == 0 {
		goto aG
	}
	y = a9
aH:
	dC = m.G1
	bb = 0
	if base.B2i32(dC == bb)|base.B2i32(az == bb) != 0 {
		goto aI
	}
aJ:
	dE = m.G1
	if dE == 0 {
		goto aK
	}
	aA = Y
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	aB = i
aN:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(az == 1) != 0 {
		goto aO
	}
j:
	dM = m.G1
	if dM == 0 {
		goto aP
	}
k:
	dW = m.G1
	if dW == 1 {
		n = V
		o = e
		p = g
		q = 3
		goto a
	}
	goto I
aC:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	dq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = dp
	i = dq
	Y = dr
	a9 = ds
	goto aD
l:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bg
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = y
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 16
	goto k
aE:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	az = dz
	goto aF
aG:
	dB = m.G0
	ba = dB - 16
	m.G0 = ba
	y = ba
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn8516(m, X, i, Y)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		be = i
		bf = Y
		bg = 0
		goto l
	}
	goto aJ
aK:
	dF = *(*int32)(unsafe.Add(a, _consts[37]))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+200))))
	aA = base.B2i32(dG&1 == 0)
	goto aL
aM:
	if aA != 0 {
		goto j
	}
	if i&1 != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	dI = Fn7938(m, i)
	a = m.M
	b = m.StepsLeft
	bc = dI
aR:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bc
	aB = y + 12
	goto aN
aQ:
	bc = i<<8 | 14
	goto aR
aO:
	m.StepsLeft = b - 1
	dK = Fn8679(m, X, 2929, aB)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dL = m.G1
	if dL == bd {
		be = aB
		bf = aA
		bg = bd
		goto l
	}
	goto j
aP:
	m.G0 = y + 16
	goto k
J:
	m.G0 = s + 16
	m.StepsLeft = b
	return B
K:
	bh = 0
	dZ = m.G1
	if dZ == 2 {
		goto aS
	}
	ab = 17976608
	j = 24
	bi = bh
aT:
	d7 = m.G1
	if d7 == 2 {
		goto aU
	}
	ac = bh
aV:
	ee = m.G1
	if ee == 0 {
		goto aW
	}
	c = bi
aX:
	eg = m.G1
	if eg == 0 {
		goto aY
	}
	aE = ab
aZ:
	eh = m.G1
	bk = 0
	if base.B2i32(eh == bk)|base.B2i32(ac == bk) != 0 {
		goto a0
	}
a1:
	ej = m.G1
	if ej == 0 {
		goto a2
	}
	ad = aE
m:
	ek = m.G1
	if ek == 0 {
		goto a3
	}
	ae = ad
a4:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(ac == 1) != 0 {
		goto a5
	}
	aF = ae
a6:
	eq = m.G1
	if eq == 0 {
		goto a7
	}
	af = aF
	aG = j
a8:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(ac == 2) != 0 {
		goto a9
	}
	bm = af
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eE = m.G1
	if eE == 1 {
		n = aa
		o = e
		p = g
		q = 4
		goto a
	}
	aL = bn
	goto L
aS:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ab = d4
	j = d6
	bi = d5
	goto aT
d:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = aJ
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = c
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	bn = 0
	goto n
aU:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ac = ed
	goto aV
aW:
	ef = m.G0
	aD = ef - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 1610612736
	c = aD
	goto aX
aY:
	if ab != 0 {
		ad = ab
		goto m
	}
	bj = 17012653
	if j == 0 {
		ad = bj
		goto m
	}
	aE = bj
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4010(m, 16908551, 755, 16820208, 16950909)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aH = aE
		aI = j
		aJ = 0
		goto d
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	el = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = el
	em = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(em)
	ae = c + 4
	goto a4
a5:
	m.StepsLeft = b - 1
	eo = Fn7522(m, ae)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ep = m.G1
	if ep == bl {
		aH = ae
		aI = j
		aJ = bl
		goto d
	}
	aF = eo
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF
	af = c + 4
	aG = c + 30
	goto a8
a9:
	m.StepsLeft = b - 1
	es = Fn7506(m, 18725168, af, aG)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		aH = af
		aI = aG
		aJ = 2
		goto d
	}
	bm = es
	goto ba
bb:
	m.G0 = c + 32
	bn = bm
	goto n
M:
	eG = m.G1
	if eG == 2 {
		goto bc
	}
	ag = aL
	aN = A
	aO = e
bd:
	eO = m.G1
	if eO == 2 {
		goto be
	}
	aP = 0
bf:
	eV = m.G1
	bo = 0
	if base.B2i32(eV == bo)|base.B2i32(aP == bo) != 0 {
		goto bg
	}
	aQ = ag
bh:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aP == 1) != 0 {
		goto bi
	}
bj:
	e0 = m.G1
	if e0 == 0 {
		goto bk
	}
bl:
	fa = m.G1
	if fa == 1 {
		n = aL
		o = e
		p = g
		q = 5
		goto a
	}
	goto N
bc:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 12
	eK = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(aM)))
	eM = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ag = eL
	aN = eM
	aO = eN
	goto bd
o:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = br
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aO
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	goto bl
be:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aP = eU
	goto bf
bg:
	m.StepsLeft = b - 1
	eW = Fn4025(m, ag, aN, aO)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		bq = ag
		br = 0
		goto o
	}
	aQ = eW
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4115(m, aQ)
	a = m.M
	b = m.StepsLeft
	bp = 1
	eZ = m.G1
	if eZ == bp {
		bq = aQ
		br = bp
		goto o
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bb, bc, bd, be, bf, j, bg, bh, bi, bj, bk, bl, y, ab, z int32
	var aJ, ac, ad, bm, bn, bo, bp, bq, br, bs, f, bt, bu, A, B, r int32
	var bv, aK, bw, bx, d, by, bz, e, g, bA, bB, C, bC, bD, bE, bF int32
	var bG, D, bH, bI, bJ, bK, ae, aL, af, ag, bL, bM, bN, bO, bP, bQ int32
	var bR, E, bS, bT, F, G, k, bU, aM, bV, bW, H, bX, aN, bY, I int32
	var J, bZ, b0, aO, b1, K, b2, b3, b4, aP, b5, aQ, ah, ai, aj, ak int32
	var b6, b7, b8, b9, ca, cb, L, cc, cd, ce, aR, aS, cf, N, cg, ch int32
	var ci, O, cj, al, ck, cl, cm, cn, co, am, cp, cq, cr, an, aT, ao int32
	var cs, ct, cu, cv, cw, cx, cy, s, cz, cA, t, P, ap, cB, aU, aV int32
	var cC, cD, u, cE, v, cF, aq, ar, cG, aW, cH, cI, h, cJ, cK, cL int32
	var cM, cN, w, cO, cP, cQ, aX, cR, Q, R, S, cS, cT, cU, cV, cW int32
	var cX, as, cY, cZ, c0, aY, c1, aZ, T, c2, c3, c4, U, c5, a0, c6 int32
	var c7, c8, c9, da, at, db, dc, dd, V, i, a1, de, df, dg, dh, di int32
	var dj, dk, W, dl, dm, au, c, dn, a2, av, do, a3, dp, dq, X, dr int32
	var ds, dt, Y, du, dv, a4, dw, aw, dx, Z, ax, dy, dz, dA, a5, dB int32
	var ay, az, aA, dC, dD, dE, dF, dG, dH, aB, dI, dJ, dK, a6, dL, aC int32
	var dM, dN, dO, dP, dQ, dR, aD, dS, dT, dU, aa, aE, aF, dV, dW, dX int32
	var dY, dZ, d0, d1, aG, d2, a7, d3, d4, aH, d5, a8, d6, d7, a9, ba int32
	var d8, d9, ea, eb, ec, ed, aI, ee, ef, eg, eh, ei, l, n, o, p int32
	var ej, ek, el, em, en, eo, q, ep, eq, er int32
	x = 0
	bb = m.G1
	if bb == 2 {
		goto m
	}
	y = l0
	ab = l1
	z = l2
	aJ = x
	ac = x
	ad = x
n:
	bm = m.G1
	if bm == 2 {
		goto o
	}
	f = x
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	B = ab
	r = aJ
r:
	bv = m.G1
	aK = 0
	if base.B2i32(bv == aK)|base.B2i32(f == aK) != 0 {
		goto s
	}
	d = B
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	e = ac
	g = ad
v:
	bA = m.G1
	if bA|g == 0 {
		goto w
	}
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	N = d
y:
	cg = m.G1
	if cg == 0 {
		goto z
	}
	O = N
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aZ = O
C:
	T = aZ
D:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	U = T
e:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	aC = U
I:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	ei = m.G1
	if ei == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = bg
	ab = bl
	z = bh
	aJ = bi
	ac = bj
	ad = bk
	goto n
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = p
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 24
	m.StepsLeft = b
	return 0
o:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	f = bs
	goto p
q:
	bu = m.G0
	A = bu - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	B = A + 12
	r = A
	goto r
s:
	m.StepsLeft = b - 1
	bw = Fn7950(m, B)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		l = B
		n = ac
		o = ad
		p = 0
		goto a
	}
	d = bw
	goto t
u:
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = bz
	g = base.B2i32(d == 0)
	goto v
w:
	if base.B2i32(d&14 == 12)&base.B2i32(174 < uint32(d)) != 0 {
		T = d
		goto D
	}
	U = d
	goto e
x:
	C = 0
	bC = m.G1
	if bC == 2 {
		goto M
	}
	ae = e
	aL = C
	af = C
	ag = C
N:
	bL = m.G1
	if bL == 2 {
		goto O
	}
	E = C
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	G = ae
	k = aL
R:
	bU = m.G1
	aM = 0
	if base.B2i32(bU == aM)|base.B2i32(E == aM) != 0 {
		goto S
	}
	H = af
T:
	bX = m.G1
	if bX == 0 {
		goto U
	}
	I = G
	J = ag
V:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(E == 1) != 0 {
		goto W
	}
	K = I
X:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(E == 2) != 0 {
		goto Y
	}
	aP = K
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cf = m.G1
	if cf == aS {
		l = d
		n = e
		o = g
		p = aS
		goto a
	}
	N = aR
	goto y
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	bI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ae = bH
	aL = bI
	af = bK
	ag = bJ
	goto N
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ak
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ai
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aR = 0
	goto f
O:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	E = bR
	goto P
Q:
	bT = m.G0
	F = bT - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ae
	G = F + 12
	k = F
	goto R
S:
	m.StepsLeft = b - 1
	bV = Fn7604(m, G)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		ah = G
		ai = af
		aj = ag
		ak = 0
		goto c
	}
	H = bV
	goto T
U:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	I = aN
	J = bY
	goto V
W:
	m.StepsLeft = b - 1
	b0 = Fn3563(m, I)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b1 = m.G1
	if b1 == aO {
		ah = I
		ai = H
		aj = J
		ak = aO
		goto c
	}
	K = b0
	goto X
Y:
	m.StepsLeft = b - 1
	b3 = Fn7928(m, H, J, K, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		ah = K
		ai = H
		aj = J
		ak = 2
		goto c
	}
	aP = b3
	goto Z
aa:
	aQ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + aQ
	m.G0 = k + 16
	aR = base.B2i32(aP == aQ)
	goto f
z:
	ch = base.B2i32(N == 0)
	if N == 0 {
		U = ch
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	O = ci
	goto A
B:
	al = 0
	ck = m.G1
	if ck == 2 {
		goto ab
	}
	an = O
	aT = al
	ao = al
ac:
	cs = m.G1
	if cs == 2 {
		goto ad
	}
	s = al
ae:
	cz = m.G1
	if cz == 0 {
		goto af
	}
	P = an
	ap = aT
ag:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(s == aU) != 0 {
		goto ah
	}
	u = P
ai:
	cE = m.G1
	if cE != 0 {
		goto aj
	}
	v = base.B2i32(u&1 == 0)
ak:
	cF = m.G1
	if cF == 0 {
		goto al
	}
	ar = u
am:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(s == 1) != 0 {
		goto an
	}
ao:
	cI = m.G1
	if cI == 0 {
		goto ap
	}
	h = ar
aq:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
as:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(s == 2) != 0 {
		goto at
	}
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
	w = h
g:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(s == 3) != 0 {
		goto aw
	}
	aX = w
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c1 = m.G1
	if c1 == 1 {
		l = O
		n = e
		o = g
		p = 2
		goto a
	}
	aZ = aY
	goto C
ab:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	cq = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = cp
	aT = cr
	ao = cq
	goto ac
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = S
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = R
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	aY = 0
	goto h
ad:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	s = cy
	goto ae
af:
	cA = m.G0
	t = cA - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	P = t + 8 | 1
	ap = t
	goto ag
ah:
	aV = 0
	m.StepsLeft = b - 1
	cC = Fn7506(m, 18690392, P, aV)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		Q = P
		R = ao
		S = aV
		goto b
	}
	u = cC
	goto ai
aj:
	v = ao
	goto ak
al:
	if v != 0 {
		h = u
		goto aq
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u&-2)))
	if aq&255 == 14 {
		w = aq
		goto g
	}
	ar = aq
	goto am
an:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cH = m.G1
	if cH == aW {
		Q = ar
		R = v
		S = aW
		goto b
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if h == 0 {
		goto i
	}
	if h&2 != 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if cK&31 == 20 {
		w = h
		goto g
	}
i:
	goto as
at:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		Q = h
		R = v
		S = 2
		goto b
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	cP = Fn7925(m, w)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		Q = w
		R = v
		S = 3
		goto b
	}
	aX = cP
	goto ax
ay:
	m.G0 = ap + 16
	aY = aX
	goto h
E:
	m.StepsLeft = b - 1
	Fn8558(m, y, T, z)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = T
		n = e
		o = g
		p = 3
		goto a
	}
	goto F
G:
	m.G0 = r + 16
	m.StepsLeft = b
	return z
H:
	a0 = 0
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	V = 17976640
	i = 46
	a1 = a0
aA:
	de = m.G1
	if de == 2 {
		goto aB
	}
	W = a0
aC:
	dl = m.G1
	if dl == 0 {
		goto aD
	}
	c = a1
aE:
	dn = m.G1
	if dn == 0 {
		goto aF
	}
	av = V
aG:
	do = m.G1
	a3 = 0
	if base.B2i32(do == a3)|base.B2i32(W == a3) != 0 {
		goto aH
	}
aI:
	dq = m.G1
	if dq == 0 {
		goto aJ
	}
	X = av
j:
	dr = m.G1
	if dr == 0 {
		goto aK
	}
	Y = X
aL:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(W == 1) != 0 {
		goto aM
	}
	aw = Y
aN:
	dx = m.G1
	if dx == 0 {
		goto aO
	}
	Z = aw
	ax = i
aP:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(W == 2) != 0 {
		goto aQ
	}
	a5 = Z
aR:
	dB = m.G1
	if dB == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dL = m.G1
	if dL == 1 {
		l = U
		n = e
		o = g
		p = 4
		goto a
	}
	aC = a6
	goto I
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	dc = *(*int32)(unsafe.Add(a, uint32(at)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	V = db
	i = dd
	a1 = dc
	goto aA
d:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aA
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = c
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	a6 = 0
	goto k
aB:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	W = dk
	goto aC
aD:
	dm = m.G0
	au = dm - 32
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 1610612736
	c = au
	goto aE
aF:
	if V != 0 {
		X = V
		goto j
	}
	a2 = 17012653
	if i == 0 {
		X = a2
		goto j
	}
	av = a2
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4010(m, 16908551, 755, 16820208, 16950909)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ay = av
		az = i
		aA = 0
		goto d
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	ds = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ds
	dt = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(dt)
	Y = c + 4
	goto aL
aM:
	m.StepsLeft = b - 1
	dv = Fn7522(m, Y)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dw = m.G1
	if dw == a4 {
		ay = Y
		az = i
		aA = a4
		goto d
	}
	aw = dv
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	Z = c + 4
	ax = c + 30
	goto aP
aQ:
	m.StepsLeft = b - 1
	dz = Fn7506(m, 18725168, Z, ax)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		ay = Z
		az = ax
		aA = 2
		goto d
	}
	a5 = dz
	goto aR
aS:
	m.G0 = c + 32
	a6 = a5
	goto k
J:
	dN = m.G1
	if dN == 2 {
		goto aT
	}
	aa = aC
	aE = y
	aF = e
aU:
	dV = m.G1
	if dV == 2 {
		goto aV
	}
	aG = 0
aW:
	d2 = m.G1
	a7 = 0
	if base.B2i32(d2 == a7)|base.B2i32(aG == a7) != 0 {
		goto aX
	}
	aH = aa
aY:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aG == 1) != 0 {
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
		l = aC
		n = e
		o = g
		p = 5
		goto a
	}
	goto K
aT:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aD)))
	dT = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aa = dS
	aE = dT
	aF = dU
	goto aU
l:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ba
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = a9
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	goto a2
aV:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aG = d1
	goto aW
aX:
	m.StepsLeft = b - 1
	d3 = Fn4025(m, aa, aE, aF)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		a9 = aa
		ba = 0
		goto l
	}
	aH = d3
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4115(m, aH)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	d6 = m.G1
	if d6 == a8 {
		a9 = aH
		ba = a8
		goto l
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, w, x, y, z, A, c, B, C, D, E, F, G, H, I, J int32
	var g, l, n, o, f, h, i, j, q, K, L, N, O, P, Q, R int32
	var r, S, T, k, U, s, V, W, b, X, t, u, Y, Z, aa, ab int32
	var ac, ad, ae, af, d, ag, ah, ai int32
	var v, aj, ak, al, am, an, ao, ap, aq int64
	p = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	g = l0
	l = l1
	n = l2
	o = l3
	f = l4
	h = l5
	i = l6
	j = l7
	q = p
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	r = p
d:
	S = m.G1
	if S == 0 {
		goto e
	}
	k = q
f:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(r == s) != 0 {
		goto g
	}
	b = k
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 36
	A = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = B
	l = C
	n = D
	o = E
	f = F
	h = G
	i = H
	j = I
	q = J
	goto b
j:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 36
	m.StepsLeft = e
	return 0
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = R
	goto d
e:
	T = *(*int32)(unsafe.Add(a, uint32(g+204)))
	k = T
	goto f
g:
	m.StepsLeft = e - 1
	V = Fn5861(m, k, 8, 84)
	a = m.M
	e = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto j
	}
	b = V
	goto h
i:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = v
	*(*int64)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2048
	aj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ak
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	t = g + 208
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y&32767 | Z<<15
	al = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = al
	am = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = aq
	m.StepsLeft = e
	return b
}
func Fn6304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, D, E, F, G, H, e, I, J, K, L, N, i, j, f, g int32
	var l, O, P, Q, R, S, T, U, p, V, n, W, X, k, Y, q int32
	var Z, aa, b, ab, r, s, t, ac, u, v, w, ad, x, d, y, ae int32
	var z, af, A, B, ag, ah, ai, aj, ak, al, am, h, an, ao, ap int32
	var C, aq, ar, as int64
	o = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	i = l0
	j = l1
	f = l2
	g = l3
	l = o
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	p = o
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	n = l
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	k = n
i:
	Y = m.G1
	q = 0
	if base.B2i32(Y == q)|base.B2i32(p == q) != 0 {
		goto j
	}
	b = k
k:
	ab = m.G1
	if ab == 0 {
		goto l
	}
a:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = I
	j = K
	f = L
	g = N
	l = J
	goto c
n:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
	m.StepsLeft = c
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	p = U
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(f+24))) = l
	n = base.B2i32(j == 0)
	goto g
h:
	if n != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+204)))
	k = X
	goto i
j:
	m.StepsLeft = c - 1
	Z = Fn5861(m, k, 43, 36)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto n
	}
	b = Z
	goto k
l:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = C
	*(*int64)(unsafe.Add(a, uint32(b+12))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	aq = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ar
	r = i + 208
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s + t
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	u = 28
	v = b + u
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	w = b + 32
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad&32767 | ac<<15
	x = f + u
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(x))) = b
	goto a
o:
	y = d + 28
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(v))) = ae + 1
	z = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if z != 0 {
		goto q
	}
	A = d
r:
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	B = 12
	as = *(*int64)(unsafe.Add(a, uint32(d+B)))
	*(*int64)(unsafe.Add(a, uint32(b+B))) = as
	goto p
q:
	af = *(*int32)(unsafe.Add(a, uint32(z+28)))
	A = af
	goto r
m:
	m.StepsLeft = c
	return f
}
func Fn6490(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, S, T, U, V, W, f, X, Y, Z, aa, ab, c, g, h, D int32
	var E, ac, ad, ae, af, ag, ah, ai, q, aj, ak, F, d, i, al, am int32
	var G, H, j, s, k, an, r, t, u, ao, I, ap, aq, J, ar, K int32
	var as, L, at, au, v, w, N, l, n, o, av, O, aw, ax, P, Q int32
	var x, R, ay, az, aA, aB, y, z, A, B, C, aC, aD, aE, aF, aG int32
	var aH, p, aI, aJ, aK int32
	e = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	g = e
	h = e
	D = e
	E = e
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	q = e
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	d = D
	i = E
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	j = g
	s = h
	k = d
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	u = s
l:
	ao = m.G1
	I = 0
	if base.B2i32(ao == I)|base.B2i32(q == I) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	J = u
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	l = j
	n = J
	o = k
a:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	P = c
	Q = l
	x = n
	R = o
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
w:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
y:
	aB = m.G1
	if aB == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = X
	g = ab
	h = Y
	D = Z
	E = aa
	goto d
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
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
	q = ai
	goto f
g:
	ak = m.G0
	F = ak - 16
	m.G0 = F
	d = base.B2i32(c == 0)
	i = F
	goto h
i:
	if d != 0 {
		l = g
		n = h
		o = d
		goto a
	}
	if c&3 != 0 {
		l = g
		n = h
		o = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		l = g
		n = h
		o = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = G & -2
	j = G
	s = H
	k = H
	goto j
k:
	r = s
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 18073328 {
		J = r
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if t != 0 {
		r = t
		goto A
	}
	u = t
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, k, 18073328)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		y = c
		z = j
		A = u
		B = k
		C = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	K = c + 20
	if j&1 != 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	L = as
C:
	at = *(*int32)(unsafe.Add(a, uint32(L+16)))
	au = *(*int32)(unsafe.Add(a, uint32(at+8)))
	v = *(*int32)(unsafe.Add(a, uint32(au+44)))
	if v == 0 {
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		P = w
		Q = j
		x = v
		R = k
		goto u
	}
	N = w
E:
	m.G0 = i + 16
	m.StepsLeft = b
	return N
B:
	L = K
	goto C
D:
	N = 2
	goto E
r:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16891922)
	a = m.M
	b = m.StepsLeft
	O = 1
	aw = m.G1
	if aw == O {
		y = c
		z = l
		A = n
		B = o
		C = O
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	goto w
x:
	m.StepsLeft = b - 1
	Fn4006(m, 16835115, i)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		y = P
		z = Q
		A = x
		B = R
		C = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6507(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, g, ah, ai, aj, ak, al, am, h, J, z int32
	var K, A, p, an, ao, ap, aq, ar, as, at, j, au, av, q, k, aw int32
	var L, B, ax, ay, az, aA, aB, l, aC, aD, aE, aF, aG, C, D, r int32
	var N, O, aH, aI, aJ, aK, aL, aM, aN, P, aO, aP, E, Q, aQ, aR int32
	var aS, F, G, aT, R, aU, aV, S, aW, aX, aY, aZ, a0, a1, a2, n int32
	var a3, a4, a5, T, a6, c, a7, a8, a9, U, V, ba, W, bb, X, d int32
	var e, H, bc, Y, bd, be, Z, I, o, s, bf, bg, bh, bi, aa, bj int32
	var bk, bl, bm, ab, bn, t, u, v, w, x, y, bo, bp, bq, br, bs int32
	var bt, i, bu, bv, bw int32
	f = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	h = l0
	J = f
	z = f
	K = f
	A = f
	p = f
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	j = f
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	q = J
	k = K
i:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(j == L) != 0 {
		goto j
	}
	c = q
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	d = z
	e = k
	H = A
m:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	o = H
	s = p
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
s:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
b:
	bi = m.G1
	if bi == 0 {
		goto u
	}
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
	ab = h
x:
	bn = m.G1
	if bn == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+20))
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ah
	J = am
	z = aj
	K = ai
	A = ak
	p = al
	goto e
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = y
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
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
	j = at
	goto g
h:
	av = *(*int32)(unsafe.Add(a, _consts[77]))
	q = av
	k = h + 20
	goto i
j:
	B = 0
	ax = m.G1
	if ax == 2 {
		goto z
	}
	C = q
	D = 28
	r = 18073264
	N = B
	O = B
A:
	aH = m.G1
	if aH == 2 {
		goto B
	}
	P = B
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	F = N
	G = O
E:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(P == R) != 0 {
		goto F
	}
	S = r
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		t = q
		u = z
		v = k
		w = A
		x = p
		y = 0
		goto a
	}
	c = T
	goto k
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = aC
	D = aD
	r = aE
	N = aG
	O = aF
	goto A
I:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = F
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	T = 0
	goto c
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aN
	goto C
D:
	aP = m.G0
	E = aP - 16
	m.G0 = E
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	aQ = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+328)))
	F = aS
	G = E
	goto E
F:
	m.StepsLeft = b - 1
	aU = Fn4467(m, F, C, D, r)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto I
	}
	S = aU
	goto G
H:
	m.G0 = G + 16
	T = S
	goto c
l:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if a8&1 == 0 {
		goto J
	}
	U = k
K:
	V = c + 20
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	W = ba & 1
	if W != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	X = bb
M:
	d = X
	e = U
	H = W
	goto m
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	U = a9
	goto K
L:
	X = V
	goto M
n:
	m.StepsLeft = b - 1
	Fn8826(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bd = m.G1
	if bd == Y {
		t = c
		u = d
		v = e
		w = H
		x = p
		y = Y
		goto a
	}
	goto o
p:
	Z = 16
	I = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	*(*int32)(unsafe.Add(a, uint32(d+Z))) = I
	o = I
	s = base.B2i32(I == 0)
	goto q
r:
	if s != 0 {
		goto b
	}
	if o&3 != 0 {
		goto b
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn4460(m, c, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		t = c
		u = d
		v = e
		w = o
		x = s
		y = 2
		goto a
	}
	goto b
u:
	aa = 20
	bj = *(*int32)(unsafe.Add(a, uint32(e+aa)))
	*(*int32)(unsafe.Add(a, uint32(d+aa))) = bj
	goto v
w:
	m.StepsLeft = b - 1
	bl = Fn6054(m, h, c, 2)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		t = c
		u = d
		v = e
		w = o
		x = s
		y = 3
		goto a
	}
	ab = bl
	goto x
y:
	m.StepsLeft = b
	return ab
}
func Fn6516(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, at, au, av, aw, ax, k, ay, az, aA, aB, c, F, ae, G, aC int32
	var aD, aE, aF, aG, aH, aI, l, aJ, aK, n, o, f, aL, af, H, aM int32
	var aN, aO, aP, aQ, p, aR, aS, aT, aU, q, g, I, J, aV, aW, aX int32
	var aY, aZ, a0, a1, h, a2, ag, a3, a4, d, a5, a6, K, i, a7, a8 int32
	var a9, r, ba, ah, bb, bc, j, bd, be, bf, L, bg, ai, bh, bi, bj int32
	var bk, s, t, u, v, bl, bm, bn, bo, bp, bq, w, br, bs, bt, aj int32
	var bu, x, bv, N, y, e, bw, bx, ak, by, bz, z, bA, al, bB, O int32
	var bC, P, am, bD, bE, A, Q, bF, bG, an, bH, R, bI, ao, B, S int32
	var bJ, bK, T, bL, bM, bN, bO, bP, bQ, U, bR, bS, bT, C, V, W int32
	var bU, bV, bW, bX, bY, bZ, b0, X, b1, ap, b2, b3, Y, b4, aq, b5 int32
	var b6, ar, as, b7, b8, b9, ca, cb, cc, Z, cd, ce, cf, cg, ch, aa int32
	var ab, ac, ad, ci, cj, ck, cl, cm, cn, D, co, cp, cq int32
	E = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	c = l0
	F = l1
	ae = E
	G = E
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	l = E
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	o = F
	f = ae
l:
	aL = m.G1
	af = 0
	if base.B2i32(aL == af)|base.B2i32(l == af) != 0 {
		goto m
	}
	x = o
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	y = x
	e = G
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	A = c
	Q = y
r:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	R = Q
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	B = A
	S = R
c:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	T = S
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = ay
	F = aB
	ae = az
	G = aA
	goto h
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ad
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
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
	l = aI
	goto j
k:
	aK = m.G0
	n = aK - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	o = n + 12
	f = n
	goto l
m:
	H = 0
	aM = m.G1
	if aM == 2 {
		goto A
	}
	q = c
	g = o
	I = H
	J = H
B:
	aV = m.G1
	if aV == 2 {
		goto C
	}
	h = H
D:
	a2 = m.G1
	ag = 0
	if base.B2i32(a2 == ag)|base.B2i32(h == ag) != 0 {
		goto E
	}
	d = I
F:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	K = g
	i = J
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	r = K
J:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	j = r
N:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
	L = i
P:
	bg = m.G1
	if L != 0 {
		goto Q
	}
	ai = 1
R:
	if ai == 0 {
		goto d
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
T:
	bj = m.G1
	if bj == 0 {
		goto U
	}
d:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bu = m.G1
	if bu == 1 {
		aa = c
		ab = o
		ac = G
		ad = 0
		goto b
	}
	x = aj
	goto n
A:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aR
	g = aU
	I = aS
	J = aT
	goto B
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = v
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	aj = 0
	goto e
C:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h = a1
	goto D
E:
	m.StepsLeft = b - 1
	a3 = Fn7950(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		s = g
		t = I
		u = J
		v = 0
		goto a
	}
	d = a3
	goto F
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	K = a6
	i = base.B2i32(d == 0)
	goto H
I:
	if i != 0 {
		j = K
		goto N
	}
	m.StepsLeft = b - 1
	a8 = Fn7947(m, d)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	a9 = Fn4003(m, d)
	a = m.M
	b = m.StepsLeft
	r = a9
	goto J
K:
	m.StepsLeft = b - 1
	Fn6156(m, 16819924, q, r)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bb = m.G1
	if bb == ah {
		s = r
		t = d
		u = i
		v = ah
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	be = Fn7960(m, j)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		s = j
		t = d
		u = i
		v = 2
		goto a
	}
	L = be
	goto P
Q:
	ai = bg
	goto R
S:
	m.StepsLeft = b - 1
	Fn6156(m, 16819924, q, j)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		s = j
		t = d
		u = L
		v = 3
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aj = d
	goto e
o:
	if x == 4049 {
		goto W
	}
	N = x
X:
	y = base.B2i32(N == 0)
	e = N
	goto p
W:
	N = 153
	goto X
q:
	if y != 0 {
		B = c
		S = y
		goto c
	}
	if e != 153 {
		goto Y
	}
Z:
	ak = c + 20
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if by&1 == 0 {
		goto aa
	}
	z = ak
ab:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bA == 3 {
		goto ac
	}
	P = z
ad:
	am = 8
	bD = *(*int32)(unsafe.Add(a, uint32(P+am)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bE
	A = f + am
	Q = P
	goto r
Y:
	bx = base.B2i32(uint32(e-4048) <= 4294967151)
	if uint32(e-4048) <= 4294967151 {
		B = c
		S = bx
		goto c
	}
	goto Z
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	z = bz
	goto ab
ac:
	al = z
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(al+4)))
	O = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bC == 3 {
		al = O
		goto ae
	}
	P = O
	goto ad
s:
	m.StepsLeft = b - 1
	bG = Fn6521(m, A, e, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bH = m.G1
	if bH == an {
		aa = A
		ab = Q
		ac = e
		ad = an
		goto b
	}
	R = bG
	goto t
u:
	m.G0 = f + 16
	if R != 0 {
		goto af
	}
	ao = 0
ag:
	m.StepsLeft = b
	return ao
af:
	ao = 6
	goto ag
v:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = bK
	goto w
x:
	bM = m.G1
	if bM == 2 {
		goto ah
	}
	C = 16826875
	V = B
	W = T
ai:
	bU = m.G1
	if bU == 2 {
		goto aj
	}
	X = 0
ak:
	b1 = m.G1
	ap = 0
	if base.B2i32(b1 == ap)|base.B2i32(X == ap) != 0 {
		goto al
	}
	Y = C
am:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(X == 1) != 0 {
		goto an
	}
ao:
	b6 = m.G1
	if b6 == 0 {
		goto ap
	}
aq:
	cg = m.G1
	if cg == 1 {
		aa = B
		ab = T
		ac = e
		ad = 2
		goto b
	}
	goto y
ah:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	bS = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(U)+8))
	C = bR
	V = bS
	W = bT
	goto ai
f:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = as
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	goto aq
aj:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	X = b0
	goto ak
al:
	m.StepsLeft = b - 1
	b2 = Fn7531(m, C)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ar = C
		as = 0
		goto f
	}
	Y = b2
	goto am
an:
	m.StepsLeft = b - 1
	Fn4114(m, Y, V, W)
	a = m.M
	b = m.StepsLeft
	aq = 1
	b5 = m.G1
	if b5 == aq {
		ar = Y
		as = aq
		goto f
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6767(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, i, K, q, L, N, e, r, c, O, s, f, t, u, j, d int32
	var P, v, w, x, k, g, y, z, A, Q, h, l, B, R, C, D int32
	var S, E, n, F, o, G, H, I, J int32
	p = 0
	i = l0 + 2500
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if p < q {
		L = *(*int32)(unsafe.Add(a, uint32(l0+2496)))
		o = L
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 624
		N = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = p
		r = N
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = l0 + e
			O = *(*int32)(unsafe.Add(a, uint32(c+1588)))
			s = c + 4
			f = *(*int32)(unsafe.Add(a, uint32(s)))
			t = 1
			*(*int32)(unsafe.Add(a, uint32(c))) = O ^ (0-f&t)&-1727483681 ^ int32(uint32(f&2147483646|r&-2147483648)>>(uint(t)%32))
			if e == 904 {
				break
			}
			S = *(*int32)(unsafe.Add(a, uint32(c+1592)))
			E = 8
			n = *(*int32)(unsafe.Add(a, uint32(c+E)))
			F = 1
			*(*int32)(unsafe.Add(a, uint32(s))) = S ^ (0-n&F)&-1727483681 ^ int32(uint32(n&2147483646|f&-2147483648)>>(uint(F)%32))
			e = e + E
			r = n
			continue
			break
		}
		u = f
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = c + j
			P = *(*int32)(unsafe.Add(a, uint32(d-904)))
			v = 0
			w = 8
			x = d + w
			k = *(*int32)(unsafe.Add(a, uint32(x)))
			g = 1
			y = -1727483681
			z = 2147483646
			A = -2147483648
			*(*int32)(unsafe.Add(a, uint32(d+4))) = P ^ (v-k&g)&y ^ int32(uint32(k&z|u&A)>>(uint(g)%32))
			Q = *(*int32)(unsafe.Add(a, uint32(d-900)))
			h = *(*int32)(unsafe.Add(a, uint32(d+12)))
			*(*int32)(unsafe.Add(a, uint32(x))) = Q ^ (v-h&g)&y ^ int32(uint32(h&z|k&A)>>(uint(g)%32))
			l = j + w
			if l != 1584 {
				u = h
				j = l
				continue
			}
			break
			break
		}
		B = c + l
		R = *(*int32)(unsafe.Add(a, uint32(B-904)))
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		D = 1
		*(*int32)(unsafe.Add(a, uint32(B+4))) = R ^ (0-C&D)&-1727483681 ^ int32(uint32(C&2147483646|h&-2147483648)>>(uint(D)%32))
		o = l0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2496))) = o + 4
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	H = int32(uint32(G)>>11) ^ G
	I = H<<7&-1658038656 ^ H
	J = I<<15&-272236544 ^ I
	m.StepsLeft = b
	return int32(uint32(J)>>18) ^ J
}
func Fn6873(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, bu, bv, bw, bx, by, v, bz, bA, bB, f, aH, aI, bC, bD, bE int32
	var bF, bG, bH, bI, l, bJ, aJ, ae, g, bK, bL, aK, aL, bM, e, bN int32
	var n, w, bO, aM, aN, bP, bQ, bR, bS, bT, af, bU, bV, c, aO, bW int32
	var bX, bY, bZ, b0, b1, b2, o, b3, ag, b4, b5, aP, aQ, ah, b6, aR int32
	var b7, b8, aS, b9, ca, p, cb, cc, aT, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, aU, cm, cn, aV, co, x, y, cp, cq, cr, cs, ct, cu, ai int32
	var cv, cw, cx, cy, cz, cA, z, cB, aW, cC, cD, cE, cF, cG, aj, cH int32
	var cI, d, aX, cJ, cK, cL, cM, cN, cO, cP, q, cQ, ak, cR, cS, aY int32
	var aZ, al, cT, a0, cU, cV, a1, cW, cX, r, cY, cZ, a2, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, a3, c9, da, a4, db, A, B, dc, dd, de int32
	var df, dg, dh, am, di, dj, dk, a5, dl, dm, dn, O, do, dp, dq, dr int32
	var ds, P, dt, du, dv, a6, a7, a8, dw, dx, dy, dz, dA, dB, dC, an int32
	var dD, dE, ao, a9, dF, Q, R, ap, dG, ba, dH, dI, h, dJ, aq, dK int32
	var dL, dM, bb, dN, dO, bc, bd, be, dP, dQ, dR, dS, dT, dU, S, dV int32
	var dW, dX, bf, dY, ar, dZ, C, D, d0, d1, d2, T, d3, d4, d5, d6 int32
	var d7, U, d8, d9, ea, bg, bh, bi, eb, ec, ed, ee, ef, eg, eh, as int32
	var ei, ej, at, bj, ek, V, W, au, el, bk, em, en, i, eo, av, ep int32
	var eq, er, bl, es, et, bm, bn, bo, eu, ev, ew, ex, ey, ez, X, eA int32
	var eB, eC, bp, eD, bq, eE, E, F, G, eF, eG, eH, eI, eJ, eK, H int32
	var eL, eM, eN int32
	var br, eO, eP, I, s, eQ, j, eR, eS, aw, ax, eT, ay, az, bs, eU float64
	var J, t, Y, eV, k, eW, eX, aA, aB, eY, aC, aD, bt, eZ, K, u float64
	var Z, aa, e0, aE, ab, ac, e1, aF, e2, aG, L, N float64
	ad = 0
	br = float64(0)
	bu = m.G1
	if bu == 2 {
		goto n
	}
	f = l0
	aH = ad
	aI = ad
	I = br
	s = br
o:
	bC = m.G1
	if bC == 2 {
		goto p
	}
	l = ad
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	ae = aH
	g = aI
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	w = ae
u:
	bO = m.G1
	aM = 0
	if base.B2i32(bO == aM)|base.B2i32(l == aM) != 0 {
		goto v
	}
	Y = I
w:
	cz = m.G1
	if cz == 0 {
		goto x
	}
	z = f
y:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(l == 1) != 0 {
		goto z
	}
	Z = s
A:
	dm = m.G1
	if dm != 0 {
		goto B
	}
	aa = base.F64_div(Y, Z)
C:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
	ar = z
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	C = ar
	D = w
	ab = aa
	ac = Z
i:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	aF = ab
H:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
	bq = C
J:
	eE = m.G1
	if eE == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eO = *(*float64)(unsafe.Add(a, uint32(v)+20))
	eP = *(*float64)(unsafe.Add(a, uint32(v)+8))
	f = bz
	aH = bA
	aI = bB
	I = eP
	s = eO
	goto o
c:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = G
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*float64)(unsafe.Add(a, uint32(H)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = g
	*(*float64)(unsafe.Add(a, uint32(H)+20)) = N
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 28
	m.StepsLeft = b
	return 0
p:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	l = bI
	goto q
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ae = aJ & 1
	g = aJ
	goto s
t:
	if ae == 0 {
		goto L
	}
M:
	e = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if e&1 != 0 {
		C = f
		D = e
		ab = I
		ac = s
		goto i
	}
	if e == 0 {
		n = e
		goto d
	}
	if e&2 != 0 {
		n = e
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if bN&31 == 10 {
		C = f
		D = e
		ab = I
		ac = s
		goto i
	}
	n = e
d:
	w = n
	goto u
L:
	bL = base.B2i32(g == 0)
	if g == 0 {
		n = bL
		goto d
	}
	aK = g & 2
	if aK != 0 {
		n = aK
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = base.B2i32(aL&31 != 10)
	if aL&31 != 10 {
		n = bM
		goto d
	}
	goto M
v:
	aN = 0
	bP = m.G1
	if bP == 2 {
		goto N
	}
	c = g
	aO = aN
	j = float64(0)
O:
	bW = m.G1
	if bW == 2 {
		goto P
	}
	o = aN
Q:
	b3 = m.G1
	if b3 != 0 {
		goto R
	}
	ag = base.B2i32(c == 0)
S:
	b4 = m.G1
	if b4 == 0 {
		goto T
	}
	ah = ag
U:
	b6 = m.G1
	aR = 0
	if base.B2i32(b6 == aR)|base.B2i32(o == aR) != 0 {
		goto V
	}
W:
	b8 = m.G1
	if b8 == 0 {
		goto X
	}
	aS = ah
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	p = aS
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(o == 1) != 0 {
		goto ad
	}
	aw = j
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	ax = aw
ag:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(o == 2) != 0 {
		goto ah
	}
	ay = ax
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	az = ay
ak:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(o == 3) != 0 {
		goto al
	}
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	bs = az
ao:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(o == 4) != 0 {
		goto ap
	}
	aV = c
aq:
	co = m.G1
	if co == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cy = m.G1
	if cy == 1 {
		E = f
		F = w
		L = I
		N = s
		G = 0
		goto c
	}
	Y = t
	goto w
N:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	bV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eQ = *(*float64)(unsafe.Add(a, uint32(af)+8))
	c = bU
	aO = bV
	j = eQ
	goto O
e:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = y
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = x
	*(*float64)(unsafe.Add(a, uint32(ai)+8)) = J
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	t = float64(0)
	goto a
P:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	o = b2
	goto Q
R:
	ag = aO
	goto S
T:
	if ag == 0 {
		goto as
	}
at:
	aP = 0
	aQ = base.B2i32(c&1 == aP)
	if aQ == aP {
		goto au
	}
	ah = aQ
	goto U
as:
	b5 = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aS = b5
		goto Y
	}
	goto at
au:
	t = base.F64_convert_i32_s(c >> 1)
	goto a
V:
	m.StepsLeft = b - 1
	Fn4029(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		x = ah
		J = j
		y = 0
		goto e
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ca&31 - 4
	goto aa
ab:
	switch p {
	case 0:
		goto av
	case 1:
		az = j
		goto ak
	default:
		bs = j
		goto ao
	case 6:
	case 11:
		ax = j
		goto ag
	}
	goto ac
av:
	eR = *(*float64)(unsafe.Add(a, uint32(c+12)))
	t = eR
	goto a
ad:
	m.StepsLeft = b - 1
	eS = Fn3293(m, c)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cd = m.G1
	if cd == aT {
		x = p
		J = j
		y = aT
		goto e
	}
	aw = eS
	goto ae
af:
	t = aw
	goto a
ah:
	m.StepsLeft = b - 1
	eT = Fn6108(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		x = p
		J = ax
		y = 2
		goto e
	}
	ay = eT
	goto ai
aj:
	t = ay
	goto a
al:
	m.StepsLeft = b - 1
	Fn4029(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		x = p
		J = az
		y = 3
		goto e
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aU = 4
	m.StepsLeft = b - 1
	cm = Fn6087(m, c, aU, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		x = p
		J = bs
		y = aU
		goto e
	}
	aV = cm
	goto aq
ar:
	eU = *(*float64)(unsafe.Add(a, uint32(aV+12)))
	t = eU
	goto a
x:
	cA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	z = cA
	goto y
z:
	aW = 0
	cC = m.G1
	if cC == 2 {
		goto aw
	}
	d = z
	aX = aW
	k = float64(0)
ax:
	cJ = m.G1
	if cJ == 2 {
		goto ay
	}
	q = aW
az:
	cQ = m.G1
	if cQ != 0 {
		goto aA
	}
	ak = base.B2i32(d == 0)
aB:
	cR = m.G1
	if cR == 0 {
		goto aC
	}
	al = ak
aD:
	cT = m.G1
	a0 = 0
	if base.B2i32(cT == a0)|base.B2i32(q == a0) != 0 {
		goto aE
	}
aF:
	cV = m.G1
	if cV == 0 {
		goto aG
	}
	a1 = al
aH:
	cW = m.G1
	if cW == 0 {
		goto aI
	}
	r = a1
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
aL:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(q == 1) != 0 {
		goto aM
	}
	aA = k
aN:
	c1 = m.G1
	if c1 == 0 {
		goto aO
	}
	aB = aA
aP:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(q == 2) != 0 {
		goto aQ
	}
	aC = aB
aR:
	c4 = m.G1
	if c4 == 0 {
		goto aS
	}
	aD = aC
aT:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(q == 3) != 0 {
		goto aU
	}
aV:
	c7 = m.G1
	if c7 == 0 {
		goto aW
	}
	bt = aD
aX:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(q == 4) != 0 {
		goto aY
	}
	a4 = d
aZ:
	db = m.G1
	if db == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = 1
	dl = m.G1
	if dl == a5 {
		E = z
		F = w
		L = Y
		N = s
		G = a5
		goto c
	}
	Z = u
	goto A
aw:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aj)))
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eV = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	d = cH
	aX = cI
	k = eV
	goto ax
f:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = B
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(am))) = d
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = A
	*(*float64)(unsafe.Add(a, uint32(am)+8)) = K
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	u = float64(0)
	goto b
ay:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	q = cP
	goto az
aA:
	ak = aX
	goto aB
aC:
	if ak == 0 {
		goto a1
	}
a2:
	aY = 0
	aZ = base.B2i32(d&1 == aY)
	if aZ == aY {
		goto a3
	}
	al = aZ
	goto aD
a1:
	cS = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		a1 = cS
		goto aH
	}
	goto a2
a3:
	u = base.F64_convert_i32_s(d >> 1)
	goto b
aE:
	m.StepsLeft = b - 1
	Fn4029(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		A = al
		K = k
		B = 0
		goto f
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	r = cX&31 - 4
	goto aJ
aK:
	switch r {
	case 0:
		goto a4
	case 1:
		aD = k
		goto aT
	default:
		bt = k
		goto aX
	case 6:
	case 11:
		aB = k
		goto aP
	}
	goto aL
a4:
	eW = *(*float64)(unsafe.Add(a, uint32(d+12)))
	u = eW
	goto b
aM:
	m.StepsLeft = b - 1
	eX = Fn3293(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	c0 = m.G1
	if c0 == a2 {
		A = r
		K = k
		B = a2
		goto f
	}
	aA = eX
	goto aN
aO:
	u = aA
	goto b
aQ:
	m.StepsLeft = b - 1
	eY = Fn6108(m, d)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		A = r
		K = aB
		B = 2
		goto f
	}
	aC = eY
	goto aR
aS:
	u = aC
	goto b
aU:
	m.StepsLeft = b - 1
	Fn4029(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		A = r
		K = aD
		B = 3
		goto f
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	a3 = 4
	m.StepsLeft = b - 1
	c9 = Fn6087(m, d, a3, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		A = r
		K = bt
		B = a3
		goto f
	}
	a4 = c9
	goto aZ
a0:
	eZ = *(*float64)(unsafe.Add(a, uint32(a4+12)))
	u = eZ
	goto b
B:
	aa = Y
	goto C
D:
	O = 0
	do = m.G1
	if do == 2 {
		goto a5
	}
	aE = aa
	a6 = O
	a7 = O
	a8 = O
a6:
	dw = m.G1
	if dw == 2 {
		goto a7
	}
	an = O
a8:
	dD = m.G1
	if dD == 0 {
		goto a9
	}
	Q = a6
	R = a7
	ap = a8
ba:
	dG = m.G1
	ba = 0
	if base.B2i32(dG == ba)|base.B2i32(an == ba) != 0 {
		goto bb
	}
	h = Q
bc:
	dJ = m.G1
	if dJ == 0 {
		goto bd
	}
	aq = R
be:
	dK = m.G1
	if dK == 0 {
		goto bf
	}
bg:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(an == 1) != 0 {
		goto bh
	}
g:
	dO = m.G1
	if dO == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dY = m.G1
	if dY == 1 {
		E = z
		F = w
		L = aa
		N = Z
		G = 2
		goto c
	}
	ar = bf
	goto E
a5:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 20
	ds = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ds)))
	e0 = *(*float64)(unsafe.Add(a, uint32(P)))
	dt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	du = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aE = e0
	a6 = dv
	a7 = dt
	a8 = du
	goto a6
k:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = be
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*float64)(unsafe.Add(a, uint32(S))) = aE
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = ap
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	bf = 0
	goto j
a7:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	an = dC
	goto a8
a9:
	dE = m.G0
	ao = dE - 16
	m.G0 = ao
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a9
	dF = *(*int32)(unsafe.Add(a, _consts[42]))
	Q = a9
	R = dF
	ap = ao
	goto ba
bb:
	m.StepsLeft = b - 1
	dH = Fn4455(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bc = Q
		bd = R
		be = 0
		goto k
	}
	h = dH
	goto bc
bd:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = aE
	aq = base.B2i32(h == 0)
	goto be
bf:
	if aq != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dL&8 != 0 {
		goto g
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn8424(m, h)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dN = m.G1
	if dN == bb {
		bc = h
		bd = aq
		be = bb
		goto k
	}
	goto g
bi:
	m.G0 = ap + 16
	bf = h
	goto j
F:
	m.StepsLeft = b
	return ar
G:
	m.StepsLeft = b - 1
	e1 = Fn5935(m, g, D)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		E = C
		F = D
		L = ab
		N = ac
		G = 3
		goto c
	}
	aF = e1
	goto H
I:
	T = 0
	d3 = m.G1
	if d3 == 2 {
		goto bj
	}
	aG = aF
	bg = T
	bh = T
	bi = T
bk:
	eb = m.G1
	if eb == 2 {
		goto bl
	}
	as = T
bm:
	ei = m.G1
	if ei == 0 {
		goto bn
	}
	V = bg
	W = bh
	au = bi
bo:
	el = m.G1
	bk = 0
	if base.B2i32(el == bk)|base.B2i32(as == bk) != 0 {
		goto bp
	}
	i = V
bq:
	eo = m.G1
	if eo == 0 {
		goto br
	}
	av = W
bs:
	ep = m.G1
	if ep == 0 {
		goto bt
	}
bu:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(as == 1) != 0 {
		goto bv
	}
h:
	et = m.G1
	if et == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eD = m.G1
	if eD == 1 {
		E = C
		F = D
		L = aF
		N = ac
		G = 4
		goto c
	}
	bq = bp
	goto J
bj:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 20
	d7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d7)))
	e2 = *(*float64)(unsafe.Add(a, uint32(U)))
	d8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aG = e2
	bg = ea
	bh = d8
	bi = d9
	goto bk
m:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bo
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*float64)(unsafe.Add(a, uint32(X))) = aG
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = au
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	bp = 0
	goto l
bl:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	as = eh
	goto bm
bn:
	ej = m.G0
	at = ej - 16
	m.G0 = at
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bj
	ek = *(*int32)(unsafe.Add(a, _consts[42]))
	V = bj
	W = ek
	au = at
	goto bo
bp:
	m.StepsLeft = b - 1
	em = Fn4455(m, V, W, 4, 20)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bm = V
		bn = W
		bo = 0
		goto m
	}
	i = em
	goto bq
br:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aG
	av = base.B2i32(i == 0)
	goto bs
bt:
	if av != 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if eq&8 != 0 {
		goto h
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn8424(m, i)
	a = m.M
	b = m.StepsLeft
	bl = 1
	es = m.G1
	if es == bl {
		bm = i
		bn = av
		bo = bl
		goto m
	}
	goto h
bw:
	m.G0 = au + 16
	bp = i
	goto l
K:
	m.StepsLeft = b
	return bq
}
func Fn6883(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, bZ, b0, b1, b2, b3, au, b4, b5, b6, I, aT, aU, b7, b8, b9 int32
	var ca, cb, cc, cd, j, ce, cf, aV, k, av, i, cg, aW, ch, aw, ci int32
	var aX, aY, cj, ck, cl, cm, cn, aZ, co, cp, w, a0, cq, cr, cs, ct int32
	var cu, cv, cw, ax, cx, J, cy, a1, a2, a3, a4, a5, ay, K, cz, a6 int32
	var cA, cB, az, cC, L, a7, cD, cE, a8, cF, a9, cG, ba, bb, bc, cH int32
	var cI, cJ, cK, cL, cM, bd, cN, cO, cP, N, cQ, be, x, e, cR, cS int32
	var bf, cT, O, cU, aA, cV, cW, cX, cY, cZ, P, c0, c1, c2, c3, s int32
	var l, bg, bh, c4, c5, c6, c7, c8, c9, da, y, db, dc, bi, c, Q int32
	var dd, bj, de, bk, df, dg, aB, dh, f, di, z, dj, dk, dl, dm, bl int32
	var dn, aC, do, A, dp, R, S, dq, dr, ds, dt, du, T, dv, bm, dw int32
	var dx, bn, aD, dy, U, V, W, X, dz, dA, dB, dC, dD, dE, Y, dF int32
	var dG, dH, bo, dI, Z, dJ, aE, dK, dL, dM, dN, dO, aa, dP, dQ, dR int32
	var dS, t, n, bp, bq, dT, dU, dV, dW, dX, dY, dZ, B, d0, d1, br int32
	var d, ab, d2, bs, d3, bt, d4, d5, aF, d6, g, d7, C, d8, d9, ea int32
	var eb, bu, ec, aG, ed, D, ee, ac, ad, ef, eg, eh, ei, ej, ae, ek int32
	var bv, el, em, bw, aH, en, af, ag, ah, ai, eo, ep, eq, er, es, et int32
	var aj, eu, ev, ew, bx, ex, E, ey, ez, eA, ak, eB, by, eC, eD, eE int32
	var eF, eG, aI, eH, eI, eJ, u, F, bz, eK, eL, eM, eN, eO, eP, eQ int32
	var al, eR, bA, eS, am, bB, eT, bC, eU, eV, aJ, eW, h, eX, an, eY int32
	var eZ, e0, e1, bD, e2, aK, e3, v, e4, e5, e6, bE, e7, aL, aM, aN int32
	var e8, e9, fa, fb, fc, fd, aO, fe, ff, fg, ao, fh, G, fi, fj, bF int32
	var bG, fk, bH, fl, fm, fn, fo, fp, bI, fq, fr, H, bJ, fs, ft, fu int32
	var fv, fw, fx, fy, aP, fz, ap, fA, bK, bL, bM, bN, bO, aQ, aq, fB int32
	var bP, fC, fD, aR, fE, ar, bQ, fF, fG, bR, fH, bS, fI, bT, bU, bV int32
	var fJ, fK, fL, fM, fN, fO, bW, fP, fQ, fR, as, fS, bX, bY, fT, o int32
	var p, q, r, fU, fV, fW, fX, fY, fZ, aS, f0, f1, f2 int32
	at = 0
	bZ = m.G1
	if bZ == 2 {
		goto r
	}
	I = l0
	aT = at
	aU = at
s:
	b7 = m.G1
	if b7 == 2 {
		goto t
	}
	j = at
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	k = I
	av = aT
	i = aU
w:
	cg = m.G1
	if cg == 0 {
		goto x
	}
	aw = av
y:
	ci = m.G1
	aX = 0
	if base.B2i32(ci == aX)|base.B2i32(j == aX) != 0 {
		goto z
	}
	be = k
A:
	x = be
	e = aw
k:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(j == 1) != 0 {
		goto B
	}
	O = x
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	Z = O
E:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	E = Z
G:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
	ak = i
I:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(j == 5) != 0 {
		goto J
	}
	G = E
K:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto L
	}
	bF = base.B2i32(e == 0)
M:
	if bF != 0 {
		goto N
	}
	bG = 1
O:
	if bG != 0 {
		goto P
	}
	bY = G
Q:
	fT = m.G1
	if fT == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(au)))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	I = b4
	aT = b5
	aU = b6
	goto s
a:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = r
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = o
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = q
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	m.StepsLeft = b
	return 0
t:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	j = cd
	goto u
v:
	cf = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(I+12)))
	k = aV
	av = base.B2i32(aV&1 == 0)
	i = cf
	goto w
x:
	if av == 0 {
		goto S
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ch&32 != 0 {
		x = k
		e = 0
		goto k
	}
T:
	aw = 1
	goto y
S:
	aW = 0
	if k < aW {
		goto T
	}
	x = k
	e = aW
	goto k
z:
	aY = 0
	cj = m.G1
	if cj == 2 {
		goto U
	}
	w = k
	a0 = aY
V:
	cq = m.G1
	if cq == 2 {
		goto W
	}
	ax = aY
X:
	cx = m.G1
	if cx != 0 {
		goto Y
	}
	J = base.B2i32(w&1 == 0)
Z:
	cy = m.G1
	if cy == 0 {
		goto aa
	}
	ay = w
	K = J
ab:
	cz = m.G1
	a6 = 0
	if base.B2i32(cz == a6)|base.B2i32(ax == a6) != 0 {
		goto ac
	}
	az = ay
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	L = az
	a7 = K
af:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(ax == 1) != 0 {
		goto ag
	}
	a9 = L
ah:
	cG = m.G1
	if cG == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cQ = m.G1
	if cQ == 1 {
		o = k
		p = aw
		q = i
		r = 0
		goto a
	}
	be = N
	goto A
U:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cp = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	w = co
	a0 = cp
	goto V
l:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = bc
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bb
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	N = 0
	goto b
W:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ax = cw
	goto X
Y:
	J = a0
	goto Z
aa:
	if J != 0 {
		L = w
		a7 = J
		goto af
	}
	a1 = 0
	a2 = w >> 1
	a3 = a1 - a2
	a4 = base.B2i32(a2 == -1073741824)
	if a4 != a1 {
		ay = a4
		K = a3
		goto ab
	}
	a5 = 1
	N = a3<<(uint(a5)%32) | a5
	goto b
ac:
	m.StepsLeft = b - 1
	cA = Fn3262(m, K)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ba = ay
		bb = K
		bc = 0
		goto l
	}
	az = cA
	goto ad
ae:
	N = az
	goto b
ag:
	m.StepsLeft = b - 1
	cE = Fn3301(m, L)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cF = m.G1
	if cF == a8 {
		ba = L
		bb = a7
		bc = a8
		goto l
	}
	a9 = cE
	goto ah
ai:
	N = a9
	goto b
B:
	m.StepsLeft = b - 1
	cS = Fn5906(m, x, 5)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cT = m.G1
	if cT == bf {
		o = x
		p = e
		q = i
		r = bf
		goto a
	}
	O = cS
	goto C
D:
	aA = 0
	cV = m.G1
	if cV == 2 {
		goto aj
	}
	s = O
	l = i
	bg = aA
	bh = aA
ak:
	c4 = m.G1
	if c4 == 2 {
		goto al
	}
	y = aA
am:
	db = m.G1
	if db == 0 {
		goto an
	}
	c = bg
	Q = bh
ao:
	dd = m.G1
	if Q != 0 {
		goto ap
	}
	bj = 1
aq:
	if bj != 0 {
		goto ar
	}
	f = s
as:
	di = m.G1
	if di != 0 {
		goto at
	}
	z = base.B2i32(f == 0)
au:
	dj = m.G1
	if dj == 0 {
		goto av
	}
aw:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(y == 1) != 0 {
		goto ax
	}
	aC = f
ay:
	do = m.G1
	if do == 0 {
		aD = aC
		goto m
	}
	A = aC
g:
	dp = m.G1
	if dp == 0 {
		goto az
	}
	R = A
	S = l
aA:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(y == 2) != 0 {
		goto aB
	}
aC:
	ds = m.G1
	if ds == 0 {
		goto aD
	}
	T = R
aE:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(y == 3) != 0 {
		goto aF
	}
	bn = T
aG:
	aD = bn
m:
	dy = m.G1
	if dy == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dI = m.G1
	if dI == 1 {
		o = O
		p = e
		q = i
		r = 2
		goto a
	}
	Z = bo
	goto E
aj:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	c1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	s = c0
	l = c3
	bg = c1
	bh = c2
	goto ak
c:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = X
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	bo = 0
	goto n
al:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	y = da
	goto am
an:
	dc = m.G0
	bi = dc - 16
	m.G0 = bi
	c = bi
	Q = base.B2i32(s&1 == 0)
	goto ao
ap:
	bj = dd
	goto aq
ar:
	de = m.G1
	bk = 0
	if base.B2i32(de == bk)|base.B2i32(y == bk) != 0 {
		goto aI
	}
	aB = s
aJ:
	dh = m.G1
	if dh == 0 {
		aD = aB
		goto m
	}
	f = aB
	goto as
aI:
	m.StepsLeft = b - 1
	df = Fn5911(m, s, l)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		U = s
		V = l
		W = Q
		X = 0
		goto c
	}
	aB = df
	goto aJ
at:
	z = Q
	goto au
av:
	if z != 0 {
		A = f
		goto g
	}
	if f&2 != 0 {
		A = f
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	if dk&31 != 10 {
		A = f
		goto g
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	dm = Fn3302(m, f, l)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dn = m.G1
	if dn == bl {
		U = f
		V = l
		W = z
		X = bl
		goto c
	}
	aC = dm
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	R = c + 12
	S = c + 8
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5876(m, R, S)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		U = R
		V = S
		W = z
		X = 2
		goto c
	}
	goto aC
aD:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = du
	goto aE
aF:
	bm = 1
	m.StepsLeft = b - 1
	dw = Fn8618(m, T, 43, bm, c)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == bm {
		U = T
		V = S
		W = z
		X = 3
		goto c
	}
	bn = dw
	goto aG
aH:
	m.G0 = c + 16
	bo = aD
	goto n
F:
	aE = 0
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	t = Z
	n = 3
	bp = aE
	bq = aE
aL:
	dT = m.G1
	if dT == 2 {
		goto aM
	}
	B = aE
aN:
	d0 = m.G1
	if d0 == 0 {
		goto aO
	}
	d = bp
	ab = bq
aP:
	d2 = m.G1
	if ab != 0 {
		goto aQ
	}
	bs = 1
aR:
	if bs != 0 {
		goto aS
	}
	g = t
aT:
	d7 = m.G1
	if d7 != 0 {
		goto aU
	}
	C = base.B2i32(g == 0)
aV:
	d8 = m.G1
	if d8 == 0 {
		goto aW
	}
aX:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(B == 1) != 0 {
		goto aY
	}
	aG = g
aZ:
	ed = m.G1
	if ed == 0 {
		aH = aG
		goto o
	}
	D = aG
h:
	ee = m.G1
	if ee == 0 {
		goto a0
	}
	ac = D
	ad = n
a1:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(B == 2) != 0 {
		goto a2
	}
a3:
	eh = m.G1
	if eh == 0 {
		goto a4
	}
	ae = ac
a5:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(B == 3) != 0 {
		goto a6
	}
	bw = ae
a7:
	aH = bw
o:
	en = m.G1
	if en == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ex = m.G1
	if ex == 1 {
		o = Z
		p = e
		q = i
		r = 3
		goto a
	}
	E = bx
	goto G
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 16
	dO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	t = dP
	n = dS
	bp = dQ
	bq = dR
	goto aL
d:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = ai
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	bx = 0
	goto p
aM:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	B = dZ
	goto aN
aO:
	d1 = m.G0
	br = d1 - 16
	m.G0 = br
	d = br
	ab = base.B2i32(t&1 == 0)
	goto aP
aQ:
	bs = d2
	goto aR
aS:
	d3 = m.G1
	bt = 0
	if base.B2i32(d3 == bt)|base.B2i32(B == bt) != 0 {
		goto a9
	}
	aF = t
ba:
	d6 = m.G1
	if d6 == 0 {
		aH = aF
		goto o
	}
	g = aF
	goto aT
a9:
	m.StepsLeft = b - 1
	d4 = Fn5912(m, t, n)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		af = t
		ag = n
		ah = ab
		ai = 0
		goto d
	}
	aF = d4
	goto ba
aU:
	C = ab
	goto aV
aW:
	if C != 0 {
		D = g
		goto h
	}
	if g&2 != 0 {
		D = g
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if d9&31 != 10 {
		D = g
		goto h
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	eb = Fn3307(m, g, n)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ec = m.G1
	if ec == bu {
		af = g
		ag = n
		ah = C
		ai = bu
		goto d
	}
	aG = eb
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	ac = d + 12
	ad = d + 8
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5876(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		af = ac
		ag = ad
		ah = C
		ai = 2
		goto d
	}
	goto a3
a4:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = ej
	goto a5
a6:
	bv = 1
	m.StepsLeft = b - 1
	el = Fn8618(m, ae, 45, bv, d)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == bv {
		af = ae
		ag = ad
		ah = C
		ai = 3
		goto d
	}
	bw = el
	goto a7
a8:
	m.G0 = d + 16
	bx = aH
	goto p
H:
	m.StepsLeft = b - 1
	ez = Fn5906(m, i, 5)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		o = E
		p = e
		q = i
		r = 4
		goto a
	}
	ak = ez
	goto I
J:
	by = 0
	eC = m.G1
	if eC == 2 {
		goto bb
	}
	u = E
	F = ak
	bz = by
bc:
	eK = m.G1
	if eK == 2 {
		goto bd
	}
	al = by
be:
	eR = m.G1
	bA = 1
	eS = m.G1
	if eS != 0 {
		goto bf
	}
	am = base.B2i32(u&bA == 0)
bg:
	if am != 0 {
		goto bh
	}
	bB = bA
bi:
	if bB != 0 {
		goto bj
	}
	h = u
bk:
	eX = m.G1
	if eX != 0 {
		goto bl
	}
	an = base.B2i32(h == 0)
bm:
	eY = m.G1
	if eY == 0 {
		goto bn
	}
bo:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(al == 1) != 0 {
		goto bp
	}
	aK = h
bq:
	e3 = m.G1
	if e3 == 0 {
		goto br
	}
	v = aK
i:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(al == 2) != 0 {
		goto bs
	}
	bE = v
bt:
	e7 = m.G1
	if e7 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fh = m.G1
	if fh == 1 {
		o = E
		p = e
		q = ak
		r = 5
		goto a
	}
	G = ao
	goto K
bb:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 12
	eG = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(aI)))
	eI = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	u = eH
	F = eJ
	bz = eI
	goto bc
j:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = aN
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aM
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	ao = 0
	goto e
bd:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	al = eQ
	goto be
bf:
	am = bz
	goto bg
bh:
	bB = eR
	goto bi
bj:
	eT = m.G1
	bC = 0
	if base.B2i32(eT == bC)|base.B2i32(al == bC) != 0 {
		goto bv
	}
	aJ = u
bw:
	eW = m.G1
	if eW == 0 {
		goto bx
	}
	h = aJ
	goto bk
bv:
	m.StepsLeft = b - 1
	eU = Fn5905(m, u, F, 3697)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		aL = u
		aM = am
		aN = 0
		goto j
	}
	aJ = eU
	goto bw
bx:
	ao = aJ
	goto e
bl:
	an = am
	goto bm
bn:
	if an != 0 {
		v = h
		goto i
	}
	if h&2 != 0 {
		v = h
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if eZ&31 != 10 {
		v = h
		goto i
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	e1 = Fn3314(m, h, F)
	a = m.M
	b = m.StepsLeft
	bD = 1
	e2 = m.G1
	if e2 == bD {
		aL = h
		aM = an
		aN = bD
		goto j
	}
	aK = e1
	goto bq
br:
	ao = aK
	goto e
bs:
	m.StepsLeft = b - 1
	e5 = Fn5936(m, v, F)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		aL = v
		aM = an
		aN = 2
		goto j
	}
	bE = e5
	goto bt
bu:
	ao = bE
	goto e
L:
	bF = e
	goto M
N:
	bG = fi
	goto O
P:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(j == 6) != 0 {
		goto by
	}
	bX = G
bz:
	bY = bX
	goto Q
by:
	bH = 0
	fl = m.G1
	if fl == 2 {
		goto bA
	}
	H = G
	bJ = bH
bB:
	fs = m.G1
	if fs == 2 {
		goto bC
	}
	aP = bH
bD:
	fz = m.G1
	if fz != 0 {
		goto bE
	}
	ap = base.B2i32(H&1 == 0)
bF:
	fA = m.G1
	if fA == 0 {
		goto bG
	}
	aQ = H
	aq = ap
bH:
	fB = m.G1
	bP = 0
	if base.B2i32(fB == bP)|base.B2i32(aP == bP) != 0 {
		goto bI
	}
	aR = aQ
bJ:
	fE = m.G1
	if fE == 0 {
		goto bK
	}
	ar = aR
	bQ = aq
bL:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(aP == 1) != 0 {
		goto bM
	}
	bS = ar
bN:
	fI = m.G1
	if fI == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fS = m.G1
	if fS == 1 {
		o = G
		p = e
		q = ak
		r = 6
		goto a
	}
	bX = as
	goto bz
bA:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(bI)))
	fr = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	H = fq
	bJ = fr
	goto bB
q:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = bV
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bT
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	as = 0
	goto f
bC:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	aP = fy
	goto bD
bE:
	ap = bJ
	goto bF
bG:
	if ap != 0 {
		ar = H
		bQ = ap
		goto bL
	}
	bK = 0
	bL = H >> 1
	bM = bK - bL
	bN = base.B2i32(bL == -1073741824)
	if bN != bK {
		aQ = bN
		aq = bM
		goto bH
	}
	bO = 1
	as = bM<<(uint(bO)%32) | bO
	goto f
bI:
	m.StepsLeft = b - 1
	fC = Fn3262(m, aq)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		bT = aQ
		bU = aq
		bV = 0
		goto q
	}
	aR = fC
	goto bJ
bK:
	as = aR
	goto f
bM:
	m.StepsLeft = b - 1
	fG = Fn3301(m, ar)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fH = m.G1
	if fH == bR {
		bT = ar
		bU = bQ
		bV = bR
		goto q
	}
	bS = fG
	goto bN
bO:
	as = bS
	goto f
R:
	m.StepsLeft = b
	return bY
}
func Fn6889(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, N, O, P, Q, R, S, T, d, U, V, W, X, Y, Z, aa int32
	var v, ab, w, ac, ad, ae, x, l, af, ag, ah, ai, aj, e, ak, al int32
	var am, an, ao, ap, i, j, n, k, o, y, aq, g, ar, as, at, au int32
	var av, aw, ax, p, ay, z, q, az, aA, c, aB, aC, A, h, aD, r int32
	var s, B, aE, t, C, aF, D, aG, aH, E, F, G, H, aI, aJ, aK int32
	var aL, aM, aN, f, aO, aP, aQ, I, aR, J, K, aS, aT, aU, aV, aW int32
	var aX, L, aY, aZ, a0, a1, a2 int32
	u = 0
	N = m.G1
	if N == 2 {
		goto f
	}
	d = l0
g:
	U = m.G1
	if U == 2 {
		goto h
	}
	v = u
i:
	ab = m.G1
	if ab != 0 {
		goto j
	}
	w = base.B2i32(d == 0)
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
m:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(v == x) != 0 {
		goto n
	}
	J = d
o:
	K = J
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	d = T
	goto g
r:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + L
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + L
	m.StepsLeft = b
	return 0
h:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	v = aa
	goto i
j:
	w = u
	goto k
l:
	if w != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad&31 == 15 {
		K = d
		goto p
	}
a:
	goto m
n:
	l = 0
	af = m.G1
	if af == 2 {
		goto s
	}
	i = d
	j = 15
	n = 16851656
	k = 3521
	o = l
	y = l
t:
	aq = m.G1
	if aq != 0 {
		goto u
	}
	g = 2
v:
	ar = m.G1
	if ar == 2 {
		goto w
	}
	p = l
x:
	ay = m.G1
	z = 0
	if base.B2i32(ay == z)|base.B2i32(p == z) != 0 {
		goto y
	}
	c = o
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	t = j
	C = g
B:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aR = m.G1
	if aR == 1 {
		goto r
	}
	J = I
	goto o
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = H
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 24
	I = 0
	goto b
s:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	i = ak
	j = al
	n = am
	k = an
	o = ao
	y = ap
	goto t
u:
	g = y
	goto v
w:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = ax
	goto x
y:
	q = 0
	m.StepsLeft = b - 1
	az = Fn8755(m, i, k, q, q)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		E = j
		F = g
		G = o
		H = q
		goto c
	}
	c = az
	goto z
A:
	switch c - 2 {
	case 0, 8:
		B = g
		goto F
	default:
	}
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	r = g
	s = aC & 31
e:
	if s != j {
		goto G
	}
	B = c
F:
	I = B
	goto b
G:
	m.StepsLeft = b - 1
	aE = Fn7940(m, k)
	a = m.M
	b = m.StepsLeft
	t = aE
	C = r
	goto B
d:
	A = 1
	h = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(h) <= 5)&(int32(base.Ui32(int32(43))>>(uint(h)%32))&A) == 0 {
		r = h
		s = c&A | 20
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[78])))
	r = h
	s = aD
	goto e
C:
	m.StepsLeft = b - 1
	Fn4033(m, i, n, t, c)
	a = m.M
	b = m.StepsLeft
	D = 1
	aG = m.G1
	if aG == D {
		E = t
		F = C
		G = c
		H = D
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return K
}
func Fn6908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aR, aS, aT, aU, aV, i, aW, aX, aY, aZ, a0, d, c, aj, T int32
	var j, a1, a2, a3, a4, a5, a6, a7, k, a8, s, a9, ba, bb, ak, U int32
	var al, bc, bd, t, l, be, bf, am, V, bg, bh, bi, bj, bk, an, bl int32
	var bm, g, ao, bn, bo, bp, bq, br, bs, bt, W, bu, ap, u, aq, bv int32
	var v, bw, ar, bx, by, X, bz, n, as, bA, bB, Y, bC, bD, at, bE int32
	var au, bF, av, aw, ax, bG, bH, bI, bJ, bK, bL, ay, bM, bN, bO, Z int32
	var bP, w, bQ, az, h, e, bR, aA, aB, bS, aC, x, y, o, p, bT int32
	var aD, bU, aa, bV, bW, bX, bY, bZ, z, b0, b1, b2, b3, A, aE, B int32
	var aF, b4, b5, b6, b7, b8, b9, ca, ab, cb, cc, ac, f, ad, cd, aG int32
	var aH, ce, cf, ae, cg, af, ch, ci, C, D, cj, ck, ag, cl, aI, cm int32
	var cn, co, aJ, ah, cp, aK, aL, aM, cq, cr, cs, ct, cu, cv, E, cw int32
	var cx, cy, aN, aO, cz, aP, F, cA, cB, G, cC, cD, cE, ai, cF, q int32
	var H, I, J, K, cG, aQ, cH, cI, L, N, O, P, Q, R, cJ, cK int32
	var cL, cM, cN, cO, r, cP, cQ, cR int32
	S = 0
	aR = m.G1
	if aR == 2 {
		goto i
	}
	d = l0
	c = l1
	aj = l2
	T = S
	j = S
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	k = S
l:
	a8 = m.G1
	if a8 != 0 {
		goto m
	}
	s = base.B2i32(d <= 0)
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	t = s
	l = T
p:
	be = m.G1
	if be|l == 0 {
		goto q
	}
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(k == am) != 0 {
		goto r
	}
	w = t
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	h = d
	e = w
d:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	x = h
	y = c
	o = l
	p = j
v:
	bT = m.G1
	if y != 0 {
		goto w
	}
	aD = 1
x:
	if aD != 0 {
		goto y
	}
	F = x
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	G = y
B:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	ai = F
D:
	cF = m.G1
	if cF == 0 {
		goto E
	}
	q = ai
	H = G
	I = e
	J = o
	K = p
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	cI = m.G1
	if cI == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aW
	c = a0
	aj = aX
	T = aY
	j = aZ
	goto j
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = R
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Q
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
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
	k = a7
	goto l
m:
	s = aj
	goto n
o:
	if s != 0 {
		q = d
		H = c
		I = s
		J = T
		K = j
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d<<2+c-4)))
	bb = m.G0
	ak = 16
	U = bb - ak
	m.G0 = U
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = al
	bc = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bd = Fn8580(m, bc)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + ak
	t = ba
	l = bd
	goto p
q:
	h = d
	e = 2
	goto d
r:
	V = 0
	bg = m.G1
	if bg == 2 {
		goto I
	}
	g = t
	ao = V
J:
	bn = m.G1
	if bn == 2 {
		goto K
	}
	W = V
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	u = ao
	aq = V
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	v = u
P:
	bw = m.G1
	ar = 0
	if base.B2i32(bw == ar)|base.B2i32(W == ar) != 0 {
		goto Q
	}
	X = g
R:
	bz = m.G1
	if bz == 0 {
		goto S
	}
	n = X
	as = v
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	Y = as
V:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(W == 1) != 0 {
		goto W
	}
	au = n
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		L = d
		N = c
		O = t
		P = l
		Q = j
		R = 0
		goto a
	}
	w = Z
	goto s
I:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(an)))
	bm = *(*int32)(unsafe.Add(a, uint32(an)+4))
	g = bl
	ao = bm
	goto J
e:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ax
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	Z = 0
	goto c
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	W = bt
	goto L
M:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	u = ap
	aq = ap & 32768
	goto N
O:
	if aq != 0 {
		n = g
		as = u
		goto T
	}
	v = int32(uint32(u)>>16) & 15
	goto P
Q:
	m.StepsLeft = b - 1
	bx = Fn4738(m, g, v)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		av = g
		aw = v
		ax = 0
		goto e
	}
	X = bx
	goto R
S:
	Z = X
	goto c
U:
	bB = *(*int32)(unsafe.Add(a, uint32(n+28)))
	Y = bB
	goto V
W:
	m.StepsLeft = b - 1
	bD = Fn4738(m, n, Y)
	a = m.M
	b = m.StepsLeft
	at = 1
	bE = m.G1
	if bE == at {
		av = n
		aw = Y
		ax = at
		goto e
	}
	au = bD
	goto X
Y:
	Z = au
	goto c
t:
	az = d - 1
	if az != 0 {
		h = az
		e = w
		goto d
	}
	q = 0
	H = c
	I = w
	J = l
	K = j
	goto b
u:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 10
	if 2 <= uint32(h) {
		goto Z
	}
	aC = aB
aa:
	x = 1
	y = base.B2i32(e == 2)
	o = aC
	p = aA
	goto v
Z:
	if h != 2 {
		q = h
		H = c
		I = e
		J = aB
		K = aA
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aC = bS
	goto aa
w:
	aD = bT
	goto x
y:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(k == 1) != 0 {
		goto ab
	}
	aP = x
ac:
	F = aP
	goto z
ab:
	aa = 0
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	A = e
	aE = aa
	B = 1
	aF = aa
ae:
	b4 = m.G1
	if b4 == 2 {
		goto af
	}
	ab = aa
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	f = aE
	ad = aF
ai:
	cd = m.G1
	aG = 0
	if base.B2i32(cd == aG)|base.B2i32(ab == aG) != 0 {
		goto aj
	}
	ae = A
ak:
	cg = m.G1
	if cg != 0 {
		goto al
	}
	af = base.B2i32(ae == 0)
am:
	ch = m.G1
	if ch == 0 {
		goto an
	}
	C = af
	D = B
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	ag = C
aq:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ab == 1) != 0 {
		goto ar
	}
as:
	cn = m.G1
	if cn == 0 {
		goto at
	}
au:
	co = m.G1
	if co != 0 {
		goto av
	}
	aJ = 0
aw:
	ah = aJ
f:
	cp = m.G1
	if cp == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = 1
	cz = m.G1
	if cz == aO {
		L = x
		N = y
		O = e
		P = o
		Q = p
		R = aO
		goto a
	}
	aP = aN
	goto ac
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = b0
	aE = b3
	B = b2
	aF = b1
	goto ae
h:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aM
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ad
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	aN = 0
	goto g
af:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ab = ca
	goto ag
ah:
	cc = m.G0
	ac = cc - 16
	m.G0 = ac
	f = ac
	ad = ac + 12
	goto ai
aj:
	aH = 1
	m.StepsLeft = b - 1
	ce = Fn3470(m, A, 17976180, aH, ad)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == aH {
		aK = A
		aL = B
		aM = 0
		goto h
	}
	ae = ce
	goto ak
al:
	af = ae
	goto am
an:
	if af != 0 {
		ah = B
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = ci
	D = 1
	goto ao
ap:
	switch C {
	case 0:
		goto au
	default:
	case 6:
		ah = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16838366
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = ck
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3986(m, ag, 17976144, f)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cm = m.G1
	if cm == aI {
		aK = ag
		aL = D
		aM = aI
		goto h
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aJ = D
	goto aw
ax:
	m.G0 = f + 16
	aN = ah
	goto g
A:
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	G = cB
	goto B
C:
	m.StepsLeft = b - 1
	cD = Fn6886(m, G, p, o, F)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		L = F
		N = G
		O = e
		P = o
		Q = p
		R = 2
		goto a
	}
	ai = cD
	goto D
E:
	m.StepsLeft = b
	return ai
F:
	aQ = 1
	m.StepsLeft = b - 1
	Fn8594(m, q, aQ, 2)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == aQ {
		L = q
		N = H
		O = I
		P = J
		Q = K
		R = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, C, D, E, F, G, f, H, I, J, K, L, k, l, n, i int32
	var t, N, O, P, Q, R, S, T, u, U, V, o, W, g, c, X int32
	var p, q, Y, v, Z, aa, w, ab, j, e, ac, x, y, r, z, A int32
	var ad, ae, af, B, d, ag, ah, ai, aj, ak, al, am, h, an, ao, ap int32
	s = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	k = l0
	l = l1
	n = l2
	i = l3
	t = s
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	u = s
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	g = k
	c = t
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	p = l
	q = n
j:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(u == v) != 0 {
		goto k
	}
	w = g
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
	B = w
n:
	d = B
a:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = H
	l = L
	n = I
	i = J
	t = K
	goto d
p:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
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
	u = T
	goto f
g:
	V = m.G0
	o = V - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(k+68)))
	g = W
	c = o
	goto h
i:
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		p = c + 8
		q = c + 4
		goto j
	}
	d = -217
	goto a
k:
	m.StepsLeft = b - 1
	Z = Fn7457(m, g, p, q)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto p
	}
	w = Z
	goto l
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+8)))
	switch e {
	case 0:
		d = -11
		goto a
	case 1:
		goto r
	default:
	}
	if e < 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if i == 0 {
		goto b
	}
	y = e + 1
	r = x + e<<2 - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y - 1
	if z <= 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+A<<2)))
	if ae == -1 {
		y = z
		r = r - 4
		goto t
	}
	d = A
	goto a
q:
	d = -217
	goto a
r:
	ac = *(*int32)(unsafe.Add(a, uint32(j+16)))
	d = ac
	goto a
s:
	d = e
	goto a
b:
	af = *(*int32)(unsafe.Add(a, uint32(x+e<<2-4)))
	B = af
	goto n
o:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
}
func Fn7225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, be, bf, bg, bh, bi, z, bj, bk, bl, bm, av, aw, R, ax, bn int32
	var bo, bp, bq, br, bs, bt, g, bu, bv, ay, az, bw, h, bx, d, by int32
	var bz, bA, bB, aA, bC, bD, S, bE, aB, bF, T, bG, bH, aC, i, bI int32
	var bJ, aD, bK, bL, aE, aF, U, bM, bN, A, c, V, n, bO, aG, bP int32
	var bQ, W, o, aH, bR, B, bS, C, bT, bU, bV, bW, bX, D, bY, bZ int32
	var b0, b1, e, aI, aJ, aK, b2, b3, b4, b5, b6, b7, b8, aL, b9, ca int32
	var X, aM, p, cb, cc, Y, E, Z, aa, cd, aN, ce, cf, F, cg, aO int32
	var ch, ci, ab, cj, ck, cl, cm, cn, co, G, cp, cq, cr, aP, cs, H int32
	var ct, cu, aQ, cv, cw, aR, I, cx, cy, q, cz, aS, cA, cB, cC, ac int32
	var cD, J, cE, r, cF, cG, cH, cI, cJ, j, cK, cL, cM, cN, cO, cP int32
	var ad, ae, af, ag, aT, aU, cQ, cR, cS, cT, cU, cV, cW, aV, cX, cY int32
	var aW, ah, ai, cZ, s, aX, aj, aY, c0, ak, aZ, a0, al, c1, t, c2 int32
	var a1, am, an, c3, a2, a3, c4, c5, a4, c6, c7, c8, c9, da, db, dc int32
	var k, dd, de, df, a5, dg, K, dh, L, di, dj, dk, dl, dm, N, dn int32
	var do, dp, dq, ao, a6, a7, a8, dr, ds, dt, du, dv, dw, dx, a9, dy int32
	var dz, ap, u, dA, f, dB, dC, dD, dE, dF, dG, ba, dH, dI, aq, dJ int32
	var bb, dK, ar, dL, O, as, at, au, dM, bc, bd, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, P, dV, dW, dX, dY, dZ, v, w, x, y, d0, d1, d2 int32
	var d3, d4, d5, Q, d6, d7, d8 int32
	l = 0
	be = m.G1
	if be == 2 {
		goto o
	}
	av = l0
	aw = l
	R = l
	ax = l
p:
	bn = m.G1
	if bn == 2 {
		goto q
	}
	g = l
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	c = av
	V = aw
	n = ax
t:
	bO = m.G1
	if bO != 0 {
		goto u
	}
	if V != 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = base.B2i32(aG&31 == 5)
	if aG&31 == 5 {
		aR = bP
		I = R
		goto v
	}
g:
	bQ = *(*int32)(unsafe.Add(a, _consts[60]))
	W = 16850025
	o = bQ
	aH = base.B2i32(c == 2)
w:
	bR = m.G1
	B = 0
	bS = m.G1
	if base.B2i32(aH&base.B2i32(bR == B) == B)&(base.B2i32(bS == B)|base.B2i32(g == B)) != 0 {
		goto x
	}
	H = W
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	aR = H
	I = o
v:
	cx = m.G1
	if cx == 0 {
		goto E
	}
	q = aR
F:
	cz = m.G1
	if q != 0 {
		goto G
	}
	aS = 1
H:
	if aS != 0 {
		goto I
	}
	J = q
J:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	K = c
L:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	dZ = m.G1
	if dZ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	av = bj
	aw = bk
	R = bm
	ax = bl
	goto p
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = y
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = x
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	m.StepsLeft = b
	return 0
q:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	g = bt
	goto r
s:
	bv = m.G0
	ay = 16
	az = bv - ay
	m.G0 = az
	bw = m.G0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bw-ay)+12)) = h
	bx = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = bx
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by != 0 {
		goto Q
	}
R:
	bA = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB&2147418113 == 1717960705 {
		goto S
	}
	aA = d + 28
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aA) < uint32(bC+bD<<2) {
		d = aA
		goto P
	}
d:
	aE = h + 68
T:
	aF = 2
	U = *(*int32)(unsafe.Add(a, uint32(aE)))
	if U == 0 {
		A = aF
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if bM&126976 != 8192 {
		A = aF
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U+8)))
	A = bN
h:
	c = A
	V = base.B2i32(A == 0)
	n = az
	goto t
i:
	aE = i - 8
	goto T
e:
	bI = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	if bI == i {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = 5
	if bJ&aD != aD {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	if bL&1 == 0 {
		goto i
	}
	goto d
S:
	bH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if aC == 0 {
		goto d
	}
	i = aC
	goto e
U:
	S = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bE&2 != 0 {
		i = S
		goto e
	}
	aB = S
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aB-4)))
	T = bF & -4
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bG&2 == 0 {
		aB = T
		goto V
	}
	i = T
	goto e
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bz != 0 {
		goto U
	}
	goto R
u:
	W = V
	o = R
	aH = l
	goto w
x:
	C = 0
	bT = m.G1
	if bT == 2 {
		goto W
	}
	e = c
	aI = C
	aJ = C
	aK = C
X:
	b2 = m.G1
	if b2 == 2 {
		goto Y
	}
	aL = C
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	Y = e
	E = aI
	Z = aJ
	aa = aK
ab:
	cd = m.G1
	aN = 0
	if base.B2i32(cd == aN)|base.B2i32(aL == aN) != 0 {
		goto ac
	}
	F = E
ad:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cs = m.G1
	if cs == 1 {
		v = c
		w = W
		x = o
		y = 0
		goto a
	}
	H = aP
	goto y
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e = bY
	aI = bZ
	aJ = b1
	aK = b0
	goto X
af:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Z
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aP = 0
	goto j
Y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aL = b8
	goto Z
aa:
	ca = m.G0
	X = ca - 16
	m.G0 = X
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	p = e + 4
b:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	cc = Fn6049(m, cb)
	a = m.M
	b = m.StepsLeft
	Y = 0
	E = cc
	Z = X + 15
	aa = X
	goto ab
k:
	switch e {
	case 0:
		p = 18723716
		goto b
	default:
	case 2:
		goto ag
	case 6:
		goto ah
	}
	if e&1 != 0 {
		goto ai
	}
	aM = 18725212
aj:
	p = aM
	goto b
ah:
	p = 18723712
	goto b
ag:
	p = 18723708
	goto b
ai:
	aM = 18723644
	goto aj
ac:
	m.StepsLeft = b - 1
	ce = Fn8423(m, E, Z, 4637)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto af
	}
	F = ce
	goto ad
ae:
	if F == 2 {
		ab = Y
		goto l
	}
	aO = F + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if ch&32 == 0 {
		ab = aO
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aO)))
	ab = ci
l:
	m.G0 = aa + 16
	aP = ab
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	goto A
B:
	m.StepsLeft = b - 1
	Fn3986(m, o, 16963787, n)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cv = m.G1
	if cv == aQ {
		v = c
		w = H
		x = o
		y = aQ
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cy = *(*int32)(unsafe.Add(a, _consts[79]))
	q = cy
	goto F
G:
	aS = cz
	goto H
I:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 2) != 0 {
		goto ak
	}
	ac = q
al:
	cD = m.G1
	if cD == 0 {
		goto am
	}
an:
	J = ac
	goto J
ak:
	m.StepsLeft = b - 1
	cB = Fn7932(m, 16833128, 4)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		v = c
		w = q
		x = I
		y = 2
		goto a
	}
	ac = cB
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[79])) = ac
	goto an
K:
	r = 0
	cF = m.G1
	if cF == 2 {
		goto ao
	}
	ad = c
	ae = J
	af = r
	ag = r
	aT = r
	aU = r
ap:
	cQ = m.G1
	if cQ == 2 {
		goto aq
	}
	aV = r
ar:
	cX = m.G1
	if cX == 0 {
		goto as
	}
	am = aT
	an = aU
at:
	c3 = m.G1
	a2 = 0
	if base.B2i32(c3 == a2)|base.B2i32(aV == a2) != 0 {
		goto au
	}
	a4 = am
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dg = m.G1
	if dg == 1 {
		v = c
		w = J
		x = I
		y = 3
		goto a
	}
	K = a5
	goto L
ao:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ad = cK
	ae = cP
	af = cL
	ag = cM
	aT = cN
	aU = cO
	goto ap
ax:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = a3
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = an
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 24
	a5 = 0
	goto m
aq:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aV = cW
	goto ar
as:
	cY = m.G0
	aW = 16
	ah = cY - aW
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ai
	cZ = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	s = *(*int32)(unsafe.Add(a, uint32(cZ+aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = aX & 2147418113
	if aj == 858980353 {
		t = 0
		goto c
	}
	if aj == 1145307137 {
		t = 0
		goto c
	}
	if aX&2 == 0 {
		goto ay
	}
	a0 = s
	al = aj
az:
	if al == 858980353 {
		t = 0
		goto c
	}
	if al == 1145307137 {
		t = 0
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(a0-4)))
	t = c1
c:
	*(*int32)(unsafe.Add(a, uint32(ai+80))) = t
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = c2 | 2048
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	am = a1
	an = ah
	goto at
ay:
	aY = s
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	ak = c0 & -4
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aZ&2 == 0 {
		aY = ak
		goto aA
	}
	a0 = ak
	al = aZ & 2147418113
	goto az
au:
	a3 = 0
	m.StepsLeft = b - 1
	c4 = Fn8642(m, ad, ae, af, ag, a3)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ax
	}
	a4 = c4
	goto av
aw:
	m.G0 = an + 16
	a5 = a4
	goto m
M:
	L = 0
	di = m.G1
	if di == 2 {
		goto aB
	}
	ao = K
	a6 = L
	a7 = L
	a8 = L
aC:
	dr = m.G1
	if dr == 2 {
		goto aD
	}
	a9 = L
aE:
	dy = m.G1
	if dy == 0 {
		goto aF
	}
	as = a6
	at = a7
	au = a8
aG:
	dM = m.G1
	bc = 0
	if base.B2i32(dM == bc)|base.B2i32(a9 == bc) != 0 {
		goto aH
	}
aI:
	dO = m.G1
	if dO == 0 {
		goto aJ
	}
n:
	dY = m.G1
	if dY == 1 {
		v = K
		w = J
		x = I
		y = 4
		goto a
	}
	goto N
aB:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	do = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ao = dn
	a6 = do
	a7 = dq
	a8 = dp
	goto aC
aK:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bd
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = at
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	goto n
aD:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a9 = dx
	goto aE
aF:
	dz = m.G0
	ap = dz - 16
	m.G0 = ap
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = u
	dA = *(*int32)(unsafe.Add(a, uint32(u+8)))
	f = dA
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if dB != 0 {
		goto aM
	}
aN:
	dD = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE&2147418113 == 1717960705 {
		goto aO
	}
	ba = f + 28
	dH = *(*int32)(unsafe.Add(a, uint32(u)))
	dI = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if uint32(ba) < uint32(dH+dI<<2) {
		f = ba
		goto aL
	}
	O = 0
f:
	as = O
	at = u
	au = ap
	goto aG
aP:
	aq = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dJ&2 != 0 {
		O = aq
		goto f
	}
	bb = aq
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	ar = dK & -4
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dL&2 == 0 {
		bb = ar
		goto aQ
	}
	O = ar
	goto f
aM:
	dC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dC != 0 {
		goto aP
	}
	goto aN
aO:
	dF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	O = dG
	goto f
aH:
	bd = 0
	m.StepsLeft = b - 1
	Fn8646(m, at, as, bd, ao)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aK
	}
	goto aI
aJ:
	m.G0 = au + 16
	goto n
O:
	m.G0 = n + 16
	m.StepsLeft = b
	return K
}
func Fn7299(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ak, al, am, an, ao, f, ap, aq, ar, as, at, g, K, L, N int32
	var n, au, av, aw, ax, ay, az, aA, h, aB, O, P, o, i, d, aC int32
	var aD, p, aE, Q, R, aF, aG, c, aH, aI, q, aJ, aK, aL, aM, aN int32
	var aO, S, aP, aQ, r, C, aR, aS, aT, aU, aV, aW, aX, aY, T, aZ int32
	var a0, U, a1, a2, a3, a4, a5, a6, a7, V, a8, a9, ba, W, X, bb int32
	var j, bc, bd, Y, k, s, t, be, u, bf, bg, bh, bi, bj, bk, D int32
	var bl, bm, bn, E, F, G, bo, bp, bq, br, bs, bt, bu, bv, Z, bw int32
	var bx, by, bz, bA, bB, bC, bD, H, bE, bF, bG, bH, bI, I, bJ, bK int32
	var bL, bM, bN, bO, aa, bP, bQ, v, J, bR, bS, bT, bU, bV, bW, bX int32
	var bY, ab, bZ, b0, ac, b1, b2, b3, b4, b5, b6, b7, ad, b8, b9, ca int32
	var ae, cb, af, cc, cd, ag, ah, ai, aj, ce, w, x, y, z, A, B int32
	var cf, cg, ch, ci, cj, ck, l, cl, cm, cn int32
	_ = bw
	e = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	g = l0
	K = e
	L = e
	N = e
	n = e
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	h = e
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	o = K
	i = L
	d = N
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	p = g
l:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(h == Q) != 0 {
		goto m
	}
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
	c = p
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	q = o
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	j = q
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	k = i
	s = d
	t = n
v:
	be = m.G1
	if be == 0 {
		goto w
	}
	u = j
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	bI = m.G1
	if bI == 0 {
		goto A
	}
	I = u
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	af = I
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	ag = af
F:
	ah = c
	ai = ag
	aj = s
G:
	ce = m.G1
	if ce == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ap
	K = at
	L = aq
	N = ar
	n = as
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = B
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = A
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	m.StepsLeft = b
	return 0
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	h = aA
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(uint32(O) >> 25)
	o = O
	i = base.B2i32(P == 127)
	d = P
	goto j
k:
	if i != 0 {
		c = g
		goto p
	}
	if d != 0 {
		ah = g
		ai = o
		aj = d
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	p = aD
	goto l
m:
	R = 0
	m.StepsLeft = b - 1
	Fn3986(m, p, 16783468, R)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		w = p
		x = o
		y = i
		z = d
		A = n
		B = R
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aI = *(*int32)(unsafe.Add(a, _consts[80]))
	q = aI
	goto r
s:
	aK = m.G1
	if aK == 2 {
		goto I
	}
	r = c
	C = q
J:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto K
	}
	T = 0
L:
	if base.B2i32(aR == 0)|base.B2i32(T == 0) != 0 {
		goto M
	}
	U = r
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bb = m.G1
	if bb == X {
		w = c
		x = q
		y = i
		z = d
		A = n
		B = X
		goto a
	}
	j = W
	goto t
I:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	r = aP
	C = aQ
	goto J
P:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = C
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	W = 0
	goto b
K:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	T = aY
	goto L
M:
	m.StepsLeft = b - 1
	aZ = Fn8478(m, r, C, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto P
	}
	U = aZ
	goto N
O:
	W = U
	goto b
u:
	bd = *(*int32)(unsafe.Add(a, _consts[80]))
	Y = j >> 1
	k = bd
	s = Y
	t = base.B2i32(uint32(Y) < 128)
	goto v
w:
	if t != 0 {
		I = j
		goto B
	}
	u = j | 1 - 2
	goto x
y:
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	E = c
	F = k
	G = u
R:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto S
	}
	Z = 0
T:
	if base.B2i32(bo == 0)|base.B2i32(Z == 0) != 0 {
		goto U
	}
c:
	bH = m.G1
	if bH == 1 {
		w = c
		x = u
		y = k
		z = s
		A = t
		B = 2
		goto a
	}
	goto z
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = bl
	F = bm
	G = bn
	goto R
V:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	goto c
S:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	Z = bv
	goto T
U:
	m.StepsLeft = b - 1
	bw = Fn8494(m, E, F, G)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto V
	}
	goto c
A:
	m.StepsLeft = b
	return 0
C:
	bK = m.G1
	if bK == 2 {
		goto W
	}
	v = c
	J = k
X:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto Y
	}
	ab = 0
Z:
	if base.B2i32(bR == 0)|base.B2i32(ab == 0) != 0 {
		goto aa
	}
	ac = v
ab:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		w = c
		x = I
		y = k
		z = s
		A = t
		B = 3
		goto a
	}
	af = ae
	goto D
W:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	v = bP
	J = bQ
	goto X
ad:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = v
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = J
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	ae = 0
	goto d
Y:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ab = bY
	goto Z
aa:
	m.StepsLeft = b - 1
	bZ = Fn8482(m, v, J, 2)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ad
	}
	ac = bZ
	goto ab
ac:
	ae = ac
	goto d
E:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = cd
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai&33554431 | aj<<25 - 33554432
	m.StepsLeft = b
	return 0
}
func Fn7357(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, p, aA, aB, aC, aD, c, f, R, S, aE int32
	var aF, aG, aH, aI, aJ, aK, h, aL, T, U, B, aM, C, V, D, W int32
	var aN, q, aO, E, aP, aQ, X, aR, Y, aS, F, aT, i, r, G, aU int32
	var Z, aV, aW, H, aX, I, aY, aZ, aa, a0, j, k, l, a1, ab, n int32
	var s, a2, ac, J, a3, ad, ae, a4, a5, a6, af, a7, a8, a9, ba, bb int32
	var bc, bd, d, be, bf, bg, bh, bi, bj, bk, K, bl, ag, t, bm, bn int32
	var ah, ai, L, o, aj, bo, ak, N, al, bp, am, bq, br, bs, an, bt int32
	var bu, O, bv, g, bw, bx, ao, by, ap, bz, aq, ar, bA, bB, bC, bD int32
	var bE, as, bF, bG, bH, bI, bJ, P, at, bK, au, e, bL, bM, bN, Q int32
	var bO, bP, bQ, bR, u, v, w, x, y, bS, bT, bU, bV, bW, bX, z int32
	var bY, bZ, b0 int32
	A = 0
	av = m.G1
	if av == 2 {
		goto m
	}
	c = l0
	f = l1
	R = A
	S = A
n:
	aE = m.G1
	if aE == 2 {
		goto o
	}
	h = A
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	i = f
	r = R
	G = S
r:
	aU = m.G1
	Z = 0
	if base.B2i32(aU == Z)|base.B2i32(h == Z) != 0 {
		goto s
	}
	H = r
t:
	aX = m.G1
	if aX != 0 {
		goto u
	}
	I = base.B2i32(H == 0)
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	j = i
	k = I
	l = G
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
z:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	au = c
B:
	e = au
a:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	Q = j
D:
	bO = m.G1
	if bO == 0 {
		goto E
	}
F:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
b:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aA
	f = aD
	R = aB
	S = aC
	goto n
c:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = y
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	m.StepsLeft = b
	return 0
o:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h = aK
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = T & 2048
	if U != 0 {
		goto I
	}
	B = 0
	aM = m.G0
	C = aM - 16
	m.G0 = C
	V = *(*int32)(unsafe.Add(a, _consts[38]))
	if V == B {
		goto J
	}
	q = V
K:
	if q != 0 {
		goto L
	}
M:
	E = q
j:
	m.StepsLeft = b - 1
	aP = Fn4441(m, E)
	a = m.M
	b = m.StepsLeft
	X = aP
N:
	m.StepsLeft = b - 1
	Fn4536(m, X, f)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + 16
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = aR
O:
	if Y&8192 != 0 {
		goto P
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+20)))
	F = aS
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(F+16)))
	i = F
	r = aT
	G = U
	goto r
I:
	Y = T
	goto O
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(q+328)))
	X = aQ
	goto N
J:
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	if D == 0 {
		E = B
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if W == 0 {
		E = B
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W+12)))
	q = aN
	goto K
L:
	aO = *(*int32)(unsafe.Add(a, _consts[62]))
	if aO == 0 {
		goto R
	}
	goto M
P:
	F = f + 12
	goto Q
s:
	m.StepsLeft = b - 1
	aV = Fn7491(m, r, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		u = c
		v = i
		w = r
		x = G
		y = 0
		goto c
	}
	H = aV
	goto t
u:
	I = H
	goto v
w:
	if I != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(i+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	j = aa
	k = aZ
	l = base.B2i32(a0 == 18079948)
	goto x
y:
	if l != 0 {
		e = c
		goto a
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	n = c + 4
d:
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s == 0 {
		goto S
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if a2&8220 != 0 {
		goto T
	}
	ad = s
U:
	ae = ad
V:
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	if ae != a4 {
		e = c
		goto a
	}
	if c == 0 {
		e = c
		goto a
	}
	if c&3 != 0 {
		e = c
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a5&8 != 0 {
		e = c
		goto a
	}
	goto z
k:
	switch c {
	case 0:
		n = 18723716
		goto d
	default:
	case 2:
		goto W
	case 6:
		goto X
	}
	if c&1 != 0 {
		goto Y
	}
	ab = 18725212
Z:
	n = ab
	goto d
X:
	n = 18723712
	goto d
W:
	n = 18723708
	goto d
Y:
	ab = 18723644
	goto Z
S:
	ae = 0
	goto V
T:
	ac = s
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if a3&8220 != 0 {
		ac = J
		goto aa
	}
	ad = J
	goto U
A:
	af = 0
	a7 = m.G1
	if a7 == 2 {
		goto ab
	}
	d = c
ac:
	be = m.G1
	if be == 2 {
		goto ad
	}
	K = af
ae:
	bl = m.G1
	if bl == 0 {
		goto af
	}
	t = af
ag:
	bm = m.G1
	if bm == 0 {
		goto ah
	}
ai:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(K == an) != 0 {
		goto aj
	}
	O = d
ak:
	bv = m.G1
	if bv == 0 {
		goto al
	}
	g = O
e:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(K == 1) != 0 {
		goto am
	}
	ap = g
an:
	bz = m.G1
	if bz == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = 1
	bK = m.G1
	if bK == at {
		u = c
		v = j
		w = k
		x = l
		y = at
		goto c
	}
	au = P
	goto B
ab:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	d = bd
	goto ac
l:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + as
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aq
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + as
	P = 0
	goto g
ad:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	K = bk
	goto ae
af:
	ag = 0
	t = base.B2i32(d == ag) | base.B2i32(d&3 != ag)
	goto ag
ah:
	if t == 0 {
		goto ap
	}
	ah = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(ah)%32)&43 != 0 {
		goto aq
	}
	ai = 0
ar:
	if ai != 0 {
		goto f
	}
	L = d&1 | 20
as:
	if uint32(L) < 4 {
		goto h
	}
	if L == 26 {
		goto at
	}
	if t != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N&31 != 26 {
		goto f
	}
	if N&127002 == 53274 {
		goto f
	}
	if N&131072 != 0 {
		goto au
	}
	al = 1610612736
av:
	am = al
aw:
	if am&67633151 != 0 {
		g = d
		goto e
	}
h:
	bq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	br = *(*int32)(unsafe.Add(a, _consts[10]))
	if bq != br {
		g = d
		goto e
	}
	goto ai
ax:
	if o&131072 != 0 {
		g = d
		goto e
	}
	goto h
f:
	bp = *(*int32)(unsafe.Add(a, uint32(d+8)))
	am = bp
	goto aw
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	L = bn & 31
	goto as
aq:
	ai = base.B2i32(uint32(ah) <= 5)
	goto ar
at:
	if t != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o&127007 == 53274 {
		goto ax
	}
	if o&31 != 26 {
		goto i
	}
	if o&127002 == 53274 {
		goto i
	}
	if o&131072 != 0 {
		goto ay
	}
	aj = 1610612736
az:
	ak = aj
aA:
	if ak&67633151 == 0 {
		goto h
	}
	g = d
	goto e
i:
	bo = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ak = bo
	goto aA
ay:
	aj = 1879048193
	goto az
au:
	al = 1879048193
	goto av
aj:
	m.StepsLeft = b - 1
	bt = Fn7519(m, d)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aq = d
		ar = 0
		goto l
	}
	O = bt
	goto ak
al:
	P = O
	goto g
am:
	m.StepsLeft = b - 1
	bx = Fn7565(m, g)
	a = m.M
	b = m.StepsLeft
	ao = 1
	by = m.G1
	if by == ao {
		aq = g
		ar = ao
		goto l
	}
	ap = bx
	goto an
ao:
	P = ap
	goto g
C:
	m.StepsLeft = b - 1
	bM = Fn7493(m, j, e)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		u = e
		v = j
		w = k
		x = l
		y = 2
		goto c
	}
	Q = bM
	goto D
E:
	if Q != 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn4460(m, k, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		u = e
		v = Q
		w = k
		x = l
		y = 3
		goto c
	}
	goto b
H:
	m.StepsLeft = b
	return 0
}
func Fn7687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, N, O, P, Q, R, f, S, T, U, V, W, g, e, c, C int32
	var D, X, Y, Z, aa, ab, ac, ad, h, ae, af, E, i, l, ag, ah int32
	var F, ai, aj, G, n, ak, j, al, d, o, am, H, I, J, w, x int32
	var an, ao, K, ap, y, aq, p, z, ar, as, at, L, au, q, A, av int32
	var B, aw, ax, ay, r, s, t, u, az, aA, aB, aC, aD, aE, k, aF int32
	var aG, aH int32
	v = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	g = l0
	e = l1
	c = l2
	C = v
	D = v
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	h = v
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	i = C
	l = D
i:
	ag = m.G1
	if ag|l != 0 {
		goto j
	}
	n = e >> 1
k:
	ak = m.G1
	if ak != 0 {
		goto l
	}
	j = base.B2i32(n != -1)
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	d = n
	o = c
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	x = o
q:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	y = d
s:
	aq = m.G1
	if aq == 0 {
		goto t
	}
u:
	p = y
	z = x
v:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	L = p
x:
	au = m.G1
	if au == 0 {
		goto b
	}
	q = L
	A = z
y:
	av = m.G1
	if av != 0 {
		goto z
	}
	B = int32(uint32(q)>>31) + q
A:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
b:
	ay = m.G1
	if ay == 0 {
		goto C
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
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = S
	e = W
	c = T
	C = U
	D = V
	goto e
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = u
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	h = ad
	goto g
h:
	af = m.G0
	E = af - 16
	m.G0 = E
	i = E
	l = base.B2i32(e&1 == 0)
	goto i
j:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(h == F) != 0 {
		goto D
	}
	G = e
E:
	n = G
	goto k
D:
	m.StepsLeft = b - 1
	ai = Fn5894(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		r = e
		s = c
		t = l
		u = 0
		goto a
	}
	G = ai
	goto E
l:
	j = l
	goto m
n:
	if j != 0 {
		q = n
		A = c
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	d = c
	o = base.B2i32(c == 0)
	goto o
p:
	if o != 0 {
		w = o
		goto c
	}
	H = d & 3
	if H != 0 {
		w = H
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = base.B2i32(I&31 == 5)
	if I&31 == 5 {
		p = d
		z = J
		goto v
	}
	w = J
c:
	x = w
	goto q
r:
	m.StepsLeft = b - 1
	ao = Fn6087(m, d, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	K = 1
	ap = m.G1
	if ap == K {
		r = d
		s = x
		t = j
		u = K
		goto a
	}
	y = ao
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	goto u
w:
	m.StepsLeft = b - 1
	as = Fn7626(m, g, p)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		r = p
		s = z
		t = j
		u = 2
		goto a
	}
	L = as
	goto x
z:
	B = q
	goto A
B:
	m.StepsLeft = b - 1
	Fn7645(m, g, B, 0, A)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = B
		s = A
		t = j
		u = 3
		goto a
	}
	goto b
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
}
func Fn7690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aC, aD, aE, aF, aG, j, aH, aI, aJ, aK, aL, e, d, k, Z int32
	var y, aM, aN, aO, aP, aQ, aR, aS, f, aT, z, aU, aV, l, aW, aa int32
	var ab, aX, aY, aZ, a0, a1, ac, a2, a3, c, ad, a4, a5, a6, a7, a8 int32
	var a9, ba, n, bb, A, bc, ae, bd, O, be, af, bf, bg, B, bh, ag int32
	var bi, C, bj, bk, ah, bl, D, bm, g, bn, bo, bp, ai, P, aj, bq int32
	var E, Q, br, bs, bt, F, G, H, bu, bv, bw, bx, by, bz, ak, bA int32
	var bB, bC, al, bD, h, bE, bF, o, bG, am, bH, bI, an, bJ, R, bK int32
	var p, bL, q, bM, bN, bO, bP, bQ, bR, I, bS, bT, bU, bV, J, S int32
	var T, U, bW, bX, bY, bZ, b0, b1, b2, b3, ao, ap, b4, b5, aq, b6 int32
	var b7, b8, b9, ca, cb, cc, K, cd, ce, cf, ar, cg, i, ch, L, ci int32
	var cj, as, V, at, ck, cl, au, W, cm, cn, co, av, aw, X, cp, Y int32
	var ax, ay, az, aA, cq, aB, cr, cs, r, s, t, u, v, w, ct, cu int32
	var cv, cw, cx, cy, x, cz, cA, cB int32
	N = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	e = l0
	d = l1
	k = l2
	Z = N
	y = N
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	f = N
k:
	aT = m.G1
	if aT != 0 {
		goto l
	}
	z = base.B2i32(e <= 0)
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	l = z
o:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(f == aa) != 0 {
		goto p
	}
	h = y
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	o = k
s:
	bG = m.G1
	if o != 0 {
		goto t
	}
	am = 1
u:
	if am != 0 {
		goto v
	}
	p = o
w:
	bL = m.G1
	if bL != 0 {
		goto x
	}
	q = 2
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	i = d
A:
	ch = m.G1
	if ch != 0 {
		goto B
	}
	L = base.B2i32(i == 2)
C:
	ci = m.G1
	if ci == 0 {
		goto D
	}
	W = L
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	av = q
G:
	aw = W
	X = av
H:
	cp = m.G1
	if cp == 0 {
		goto I
	}
	Y = aw
	ax = i
	ay = p
	az = X
	aA = h
J:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	cs = m.G1
	if cs == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = aH
	d = aL
	k = aI
	Z = aJ
	y = aK
	goto i
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = w
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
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
	f = aS
	goto k
l:
	z = Z
	goto m
n:
	if z != 0 {
		Y = e
		ax = d
		ay = k
		az = z
		aA = y
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = aV
	goto o
p:
	ab = 0
	aX = m.G1
	if aX == 2 {
		goto N
	}
	c = l
	ad = ab
O:
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	n = ab
Q:
	bb = m.G1
	if bb != 0 {
		goto R
	}
	A = base.B2i32(c == 0)
S:
	bc = m.G1
	if bc == 0 {
		goto T
	}
	O = A
U:
	be = m.G1
	af = 0
	if base.B2i32(be == af)|base.B2i32(n == af) != 0 {
		goto V
	}
	B = O
W:
	bh = m.G1
	if bh == 0 {
		goto X
	}
	C = B
d:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(n == 1) != 0 {
		goto Y
	}
	D = C
Z:
	bm = m.G1
	if base.B2i32(bm == 0)&base.B2i32(D == 2) != 0 {
		E = c
		Q = D
		goto e
	}
	g = D
c:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 2) != 0 {
		goto aa
	}
	ai = c
ab:
	P = ai
	aj = g
ac:
	bq = m.G1
	if bq == 0 {
		goto ad
	}
	E = P
	Q = aj
e:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 3) != 0 {
		goto ae
	}
af:
	bt = m.G1
	if bt == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = m.G1
	if bD == 1 {
		r = e
		s = d
		t = k
		u = l
		v = y
		w = 0
		goto a
	}
	h = al
	goto q
N:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = a2
	ad = a3
	goto O
b:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = H
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = F
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = G
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	al = 0
	goto f
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	n = ba
	goto Q
R:
	A = ad
	goto S
T:
	if A != 0 {
		C = A
		goto d
	}
	ae = c & 3
	if ae != 0 {
		C = ae
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bd&31 - 5 {
	case 0:
		g = c
		goto c
	case 1:
		P = c
		aj = c
		goto ac
	default:
	}
	O = c
	goto U
V:
	m.StepsLeft = b - 1
	bf = Fn6089(m, c, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		F = c
		G = O
		H = 0
		goto b
	}
	B = bf
	goto W
X:
	if B != 2 {
		g = B
		goto c
	}
	ag = 2
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi&31 == 6 {
		g = ag
		goto c
	}
	E = c
	Q = ag
	goto e
Y:
	m.StepsLeft = b - 1
	bk = Fn6089(m, c, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bl = m.G1
	if bl == ah {
		F = c
		G = C
		H = ah
		goto b
	}
	D = bk
	goto Z
aa:
	m.StepsLeft = b - 1
	bo = Fn6968(m, g)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		F = c
		G = g
		H = 2
		goto b
	}
	ai = bo
	goto ab
ad:
	al = P
	goto f
ae:
	m.StepsLeft = b - 1
	Fn3989(m, E, 6)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		F = E
		G = Q
		H = 3
		goto b
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bF = *(*int32)(unsafe.Add(a, _consts[81]))
	o = bF
	goto s
t:
	am = bG
	goto u
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 1) != 0 {
		goto ah
	}
	R = o
ai:
	bK = m.G1
	if bK == 0 {
		goto aj
	}
ak:
	p = R
	goto w
ah:
	m.StepsLeft = b - 1
	bI = Fn7932(m, 16857779, 5)
	a = m.M
	b = m.StepsLeft
	an = 1
	bJ = m.G1
	if bJ == an {
		r = e
		s = d
		t = o
		u = l
		v = h
		w = an
		goto a
	}
	R = bI
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[81])) = R
	goto ak
x:
	q = l
	goto y
z:
	bN = m.G1
	if bN == 2 {
		goto al
	}
	J = h
	S = p
	T = e
	U = d
am:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto an
	}
	ao = 0
ao:
	if base.B2i32(bW == 0)|base.B2i32(ao == 0) != 0 {
		goto ap
	}
	aq = J
aq:
	b6 = m.G1
	if b6 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cg = m.G1
	if cg == 1 {
		r = e
		s = d
		t = p
		u = q
		v = h
		w = 2
		goto a
	}
	i = ar
	goto A
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bS
	S = bT
	T = bU
	U = bV
	goto am
as:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = U
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	ar = 0
	goto g
an:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ao = b3
	goto ao
ap:
	ap = 1
	m.StepsLeft = b - 1
	b4 = Fn8642(m, J, S, T, U, ap)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == ap {
		goto as
	}
	aq = b4
	goto aq
ar:
	ar = aq
	goto g
B:
	L = e
	goto C
D:
	if L != 0 {
		aw = L
		X = q
		goto H
	}
	cj = m.G0
	as = 16
	V = cj - as
	m.G0 = V
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = at
	ck = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	cl = Fn8581(m, ck)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + as
	au = base.B2i32(cl != 0)
	if au != 0 {
		W = au
		goto E
	}
	m.StepsLeft = b
	return i
F:
	m.StepsLeft = b - 1
	cn = Fn8770(m, i)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = W
		s = i
		t = p
		u = q
		v = h
		w = 3
		goto a
	}
	av = cn
	goto G
I:
	m.StepsLeft = b
	return X
K:
	aB = 1
	m.StepsLeft = b - 1
	Fn8594(m, Y, aB, 2)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aB {
		r = Y
		s = ax
		t = ay
		u = az
		v = aA
		w = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, i int32
	var g, k, q, C, D, E, F, an, ao, ap, aq, ar, as, at, G, au int32
	var r, av, H, I, J, K, l, L, N, aw, ax, O, P, ay, s, az int32
	var Q, R, t, f, u, j, n, v, S, aA, w, T, U, aB, o, aC int32
	var d, x, aD, V, aE, aF, y, aG, z, A, W, aH, aI, X, B, Y int32
	var Z, p, aJ, aK, aL, aM, aN, aO, aP, aQ, e, aR, aS, aT int32
	h = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	i = l0
	g = l1
	k = l2
	q = l3
	C = h
	D = h
	E = h
	F = h
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	G = h
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	Q = i
	R = g
	t = k
	f = C
	u = D
	j = E
	n = F
i:
	v = Q
	S = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto k
	}
	d = v
	x = S
l:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(G == V) != 0 {
		goto m
	}
	y = x
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
a:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = af
	g = am
	k = ag
	q = ah
	C = ai
	D = aj
	E = ak
	F = al
	goto e
q:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 32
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
	G = at
	goto g
h:
	r = i + 16
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if av&32 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if J != 0 {
		l = I
		L = J
		goto b
	}
	K = I
s:
	m.StepsLeft = b
	return k - K
b:
	N = g + 16
	aw = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	O = 0
	P = base.B2i32(ax&32 == O)
	if P == O {
		goto t
	}
	s = N
u:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Q = k - l + 1
	R = P
	t = az
	f = l
	u = s
	j = L
	n = l + aw
	goto i
r:
	H = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if H == 0 {
		K = r
		goto s
	}
	l = r
	L = H
	goto b
t:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	s = ay
	goto u
k:
	w = v
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto w
	}
	T = w - 1
	U = T + f
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aB != t&255 {
		w = T
		goto v
	}
	o = U
x:
	aC = base.B2i32(o == 0)
	if o == 0 {
		goto a
	}
	d = o
	x = aC
	goto l
w:
	o = 0
	goto x
m:
	m.StepsLeft = b - 1
	aE = Fn7102(m, q, f, d, n)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto q
	}
	y = aE
	goto n
o:
	if d != y {
		goto y
	}
	if uint32(n) < uint32(d+j) {
		goto c
	}
	if j != 0 {
		goto z
	}
A:
	Z = 0
B:
	if Z != 0 {
		goto c
	}
	m.StepsLeft = b
	return d - f
y:
	p = y - f + 1
C:
	aJ = base.B2i32(0 < p)
	if 0 < p {
		v = p
		S = aJ
		goto j
	}
	goto a
c:
	p = d - f
	goto C
z:
	z = d
	A = u
	W = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	X = aH - aI
	if X != 0 {
		Z = X
		goto B
	}
	B = 1
	Y = W - B
	if Y != 0 {
		z = z + B
		A = A + B
		W = Y
		goto D
	}
	goto A
p:
	m.StepsLeft = b
	return -1
}
func Fn7853(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aj, ak, al, am, an, d, ao, ap, aq, ar, as, at, au, av, f int32
	var g, y, z, A, B, C, D, aw, ax, ay, az, aA, aB, aC, o, aD int32
	var E, F, aE, G, H, I, J, aF, K, aG, p, i, j, q, r, s int32
	var h, aH, aI, L, N, k, O, P, aJ, Q, aK, aL, R, aM, aN, S int32
	var l, t, aO, aP, T, U, n, V, W, aQ, aR, X, aS, Y, Z, aT int32
	var u, v, aa, aU, aV, ab, w, ac, ad, ae, x, aW, af, ag, ah, ai int32
	var aX, aY, aZ, a0, a1, a2, e, a3, a4, a5 int32
	c = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	f = l0
	g = l1
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	o = c
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	p = c
	i = y
	j = z
	q = A
	r = B
	s = C
	h = D
h:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto i
	}
	if p != 0 {
		x = h
		goto a
	}
	L = 127
	N = int32(uint32(q)>>22) & L
	k = N
	O = base.B2i32(N != L)
j:
	if O != 0 {
		goto k
	}
	P = 1
l:
	if P != 0 {
		goto m
	}
	l = j
	t = k
n:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto o
	}
	T = 127
	U = int32(uint32(l)>>22) & T
	n = U
	V = base.B2i32(U != T)
p:
	if V != 0 {
		goto q
	}
	W = 1
r:
	if W != 0 {
		goto s
	}
	Z = n
t:
	aT = m.G1
	if aT == 0 {
		goto u
	}
	ae = h
v:
	x = ae
a:
	aW = m.G1
	if aW == 0 {
		goto w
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
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = ao
	g = ap
	y = av
	z = aq
	A = as
	B = ar
	C = at
	D = au
	goto d
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ai
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 32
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
	o = aC
	goto f
g:
	E = f + 16
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F&8192 != 0 {
		goto x
	}
	G = E
y:
	H = g + 16
	I = *(*int32)(unsafe.Add(a, uint32(f+12)))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J&8192 != 0 {
		goto z
	}
	K = H
A:
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	p = base.B2i32(I != aG)
	i = I
	j = J
	q = F
	r = G
	s = K
	h = 0
	goto h
x:
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	G = aE
	goto y
z:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	K = aF
	goto A
i:
	k = q
	O = p
	goto j
k:
	P = aH
	goto l
m:
	aJ = m.G1
	Q = 0
	if base.B2i32(aJ == Q)|base.B2i32(o == Q) != 0 {
		goto B
	}
	R = k
C:
	aM = m.G1
	if aM != 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	S = aN
E:
	l = S
	t = R
	goto n
B:
	m.StepsLeft = b - 1
	aK = Fn3561(m, f)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		af = f
		ag = j
		ah = k
		ai = 0
		goto b
	}
	R = aK
	goto C
D:
	S = j
	goto E
o:
	n = f
	V = l
	goto p
q:
	W = aO
	goto r
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
	Y = n
G:
	Z = Y
	goto t
F:
	m.StepsLeft = b - 1
	aR = Fn3561(m, g)
	a = m.M
	b = m.StepsLeft
	X = 1
	aS = m.G1
	if aS == X {
		af = n
		ag = l
		ah = t
		ai = X
		goto b
	}
	Y = aR
	goto G
u:
	if Z != t {
		x = h
		goto a
	}
	if i != 0 {
		goto H
	}
I:
	ad = 0
J:
	ae = base.B2i32(ad == 0)
	goto v
H:
	u = r
	v = s
	aa = i
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ab = aU - aV
	if ab != 0 {
		ad = ab
		goto J
	}
	w = 1
	ac = aa - w
	if ac != 0 {
		u = u + w
		v = v + w
		aa = ac
		goto K
	}
	goto I
w:
	m.StepsLeft = b
	return x
}
func Fn7861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Q, R, S, T, U, e, V, W, X, Y, Z, aa, h, j, k int32
	var x, y, z, ab, ac, ad, ae, af, ag, ah, o, ai, aj, l, A, B int32
	var ak, n, c, f, p, q, al, C, D, E, r, s, am, F, an, ao int32
	var t, ap, G, u, aq, H, d, v, ar, as, at, au, I, av, w, aw int32
	var J, ax, K, L, N, O, P, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG int32
	i = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	h = l0
	j = l1
	k = l2
	x = i
	y = i
	z = i
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	o = i
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	n = h
	c = k
	f = x
	p = y
	q = z
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	s = n
k:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(o == F) != 0 {
		goto l
	}
	t = c
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
o:
	G = s
	u = t
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	d = G
	v = j
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
t:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
	w = d
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
x:
	J = w
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 24
	U = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = V
	j = aa
	k = W
	x = X
	y = Y
	z = Z
	goto e
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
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
	o = ah
	goto g
h:
	aj = m.G0
	l = aj - 16
	m.G0 = l
	A = k + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	n = base.B2i32(h == 0)
	c = h
	f = l
	p = B
	q = ak
	goto i
j:
	if n != 0 {
		r = n
		goto b
	}
	C = c & 3
	if C != 0 {
		r = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = base.B2i32(D&31 == 5)
	if D&31 == 5 {
		G = E
		u = c
		goto p
	}
	r = E
b:
	s = r
	goto k
l:
	m.StepsLeft = b - 1
	an = Fn6087(m, c, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		L = s
		N = j
		O = c
		P = 0
		goto a
	}
	t = an
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = H
	v = base.B2i32(H == 0)
	goto r
s:
	if v != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as&31 == 5 {
		J = d
		goto y
	}
c:
	goto t
u:
	m.StepsLeft = b - 1
	au = Fn6087(m, d, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	I = 1
	av = m.G1
	if av == I {
		L = d
		N = v
		O = u
		P = I
		goto a
	}
	w = au
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	goto x
z:
	K = q + p<<3
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K+4))) = J
	m.G0 = f + 16
	m.StepsLeft = b
	return 0
}
func Fn7862(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, an int32
	var c, k, h, w, x, y, z, A, B, ao, ap, aq, ar, as, at, au int32
	var p, av, C, D, E, F, G, H, aw, I, J, q, r, g, i, l int32
	var s, ax, ay, n, K, t, L, j, az, N, aA, aB, o, aC, O, P int32
	var Q, R, S, u, T, aD, aE, v, aF, aG, U, aH, V, aI, aJ, W int32
	var X, Y, Z, aK, aL, aM, aN, aO, aP, e, aQ, aR, aS int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto b
	}
	c = l0
	k = l1
	h = l2
	w = f
	x = f
	y = f
	z = f
	A = f
	B = f
c:
	ao = m.G1
	if ao == 2 {
		goto d
	}
	p = f
e:
	av = m.G1
	if av == 0 {
		goto f
	}
	J = f
	q = w
	r = x
	g = y
	i = z
	l = A
	s = B
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	j = r
i:
	az = m.G1
	N = 0
	if base.B2i32(az == N)|base.B2i32(p == N) != 0 {
		goto j
	}
	o = g
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	Q = c
	R = j
m:
	S = Q
	u = R
	T = o
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	v = S
p:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	V = k
r:
	aI = m.G1
	if aI == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
b:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 36
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c = af
	k = ag
	h = ah
	w = an
	x = ai
	y = aj
	z = ak
	A = al
	B = am
	goto c
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Z
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 36
	m.StepsLeft = b
	return
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = au
	goto e
f:
	C = 8
	D = *(*int32)(unsafe.Add(a, uint32(c+C)))
	E = c + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = F - G
	aw = *(*int32)(unsafe.Add(a, uint32(h+C)))
	I = H + aw
	J = base.B2i32(uint32(I) <= uint32(D))
	q = H
	r = F
	g = I
	i = D
	l = E
	s = G
	goto g
h:
	if J != 0 {
		S = c
		u = r
		T = g
		goto n
	}
	if i == 0 {
		goto u
	}
	n = i
v:
	if uint32(n) < uint32(g) {
		goto w
	}
	L = n
x:
	j = L
	goto i
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = ay
	goto v
w:
	K = n
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(K), float64(1.2)))
	if uint32(t) < uint32(g) {
		K = t
		goto y
	}
	L = t
	goto x
j:
	m.StepsLeft = b - 1
	aA = Fn4603(m, s, j, i)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		W = c
		X = j
		Y = g
		Z = 0
		goto a
	}
	o = aA
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	O = c + 4
	P = q + o
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = O
	R = P
	goto m
o:
	aE = *(*int32)(unsafe.Add(a, uint32(h+28)))
	v = aE
	goto p
q:
	m.StepsLeft = b - 1
	aG = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, k, u, h)
	a = m.M
	b = m.StepsLeft
	U = 1
	aH = m.G1
	if aH == U {
		W = v
		X = u
		Y = T
		Z = U
		goto a
	}
	V = aG
	goto r
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = V + aJ
	goto t
}
func Fn8234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bt, bu, bv, bw, bx, k, by, bz, bA, bB, bC, f, c, ak, aL int32
	var al, bD, bE, bF, bG, bH, bI, bJ, l, bK, bL, aM, g, bM, aN, n int32
	var bN, bO, bP, bQ, bR, o, bS, bT, bU, bV, bW, d, p, q, aO, aP int32
	var bX, bY, bZ, b0, b1, b2, b3, Q, b4, b5, aQ, h, r, b6, b7, aR int32
	var aS, am, s, t, b8, R, an, ao, b9, aT, ca, cb, aU, cc, aV, cd int32
	var S, ce, u, v, w, cf, aW, cg, ch, aX, aY, aZ, ci, cj, ck, ap int32
	var cl, cm, cn, aq, ar, as, at, co, cp, cq, cr, cs, ct, x, cu, cv int32
	var cw, a0, cx, y, cy, i, cz, cA, cB, T, au, U, av, cC, V, cD int32
	var cE, cF, cG, cH, z, cI, cJ, cK, cL, cM, A, W, a1, aw, ax, cN int32
	var X, cO, cP, cQ, cR, cS, cT, cU, ay, cV, a2, cW, cX, Y, cY, cZ int32
	var a3, a4, a5, c0, c1, a6, c2, a7, c3, a8, a9, c4, ba, bb, c5, c6 int32
	var c7, c8, c9, da, B, db, dc, dd, bc, bd, de, az, df, Z, aA, dg int32
	var C, dh, di, dj, dk, dl, D, dm, dn, do, dp, dq, e, E, F, be int32
	var bf, dr, ds, dt, du, dv, dw, dx, aa, dy, dz, bg, j, G, dA, dB int32
	var bh, bi, aB, H, I, dC, ab, aC, aD, dD, bj, dE, dF, bk, dG, bl int32
	var dH, ac, dI, J, K, L, dJ, bm, dK, dL, bn, bo, bp, dM, dN, dO int32
	var aE, dP, dQ, dR, aF, aG, aH, aI, dS, dT, dU, dV, dW, dX, N, dY int32
	var dZ, d0, bq, d1, ad, d2, aJ, d3, d4, d5, ae, d6, br, bs, aK, d7 int32
	var af, ag, ah, ai, aj, d8, d9, ea, eb, ec, ed, O, ee, ef, eg int32
	var eh, ei int64
	P = 0
	bt = m.G1
	if bt == 2 {
		goto l
	}
	f = l0
	c = l1
	ak = P
	aL = P
	al = P
m:
	bD = m.G1
	if bD == 2 {
		goto n
	}
	l = P
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	g = aL
q:
	bM = m.G1
	aN = 0
	if base.B2i32(bM == aN)|base.B2i32(l == aN) != 0 {
		goto r
	}
	y = al
s:
	cy = m.G1
	if cy != 0 {
		goto t
	}
	i = base.B2i32(c == 0)
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
	av = i
w:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	az = c
y:
	df = m.G1
	if df == 0 {
		aK = az
		goto g
	}
	Z = az
	aA = av
z:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ad = Z
B:
	d2 = m.G1
	if d2 == 0 {
		goto C
	}
	aJ = f
D:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
	ae = ad
F:
	d6 = m.G1
	if d6 == 0 {
		goto G
	}
	bs = ae
H:
	aK = bs
g:
	d7 = m.G1
	if d7 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = by
	c = bC
	ak = bz
	aL = bA
	al = bB
	goto m
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = aj
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(O))) = af
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ai
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	m.StepsLeft = b
	return 0
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	l = bJ
	goto o
p:
	bL = m.G0
	aM = bL - 16
	m.G0 = aM
	g = aM
	goto q
r:
	n = 0
	bN = m.G1
	if bN == 2 {
		goto J
	}
	d = f
	p = n
	q = n
	aO = n
	aP = n
K:
	bX = m.G1
	if bX == 2 {
		goto L
	}
	Q = n
M:
	b4 = m.G1
	if b4 == 0 {
		goto N
	}
	h = aO
	r = aP
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	am = p
	s = q
	t = h
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	ao = am
S:
	b9 = m.G1
	aT = 0
	if base.B2i32(b9 == aT)|base.B2i32(Q == aT) != 0 {
		goto T
	}
U:
	cb = m.G1
	if cb == 0 {
		goto V
	}
	aU = ao
W:
	cc = m.G1
	if cc == 0 {
		goto X
	}
	u = aU
	v = s
	w = t
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Q == 1) != 0 {
		goto Y
	}
Z:
	ch = m.G1
	if ch == 0 {
		goto aa
	}
	aX = u
	aY = v
	aZ = w
ab:
	ci = m.G1
	if ci == 0 {
		goto ac
	}
	ap = aX
ad:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(Q == 2) != 0 {
		goto ae
	}
af:
	cn = m.G1
	if cn == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cx = m.G1
	if cx == 1 {
		af = f
		ag = c
		ah = ak
		ai = al
		aj = 0
		goto a
	}
	y = a0
	goto s
J:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	d = bS
	p = bT
	q = bW
	aO = bU
	aP = bV
	goto K
c:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = at
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ar
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	a0 = 0
	goto h
L:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	Q = b3
	goto M
N:
	b5 = m.G0
	aQ = b5 - 16
	m.G0 = aQ
	h = base.B2i32(d == 0)
	r = aQ
	goto O
P:
	if h != 0 {
		u = p
		v = q
		w = h
		goto b
	}
	if d&3 != 0 {
		u = p
		v = q
		w = h
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b7&31 != 12 {
		u = p
		v = q
		w = h
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aS = aR & -2
	am = aS
	s = aR
	t = aS
	goto Q
R:
	R = am
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 18084480 {
		aU = R
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if an != 0 {
		R = an
		goto ah
	}
	ao = an
	goto S
T:
	m.StepsLeft = b - 1
	Fn4012(m, t, 18084480)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aq = ao
		ar = s
		as = t
		at = 0
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aV = d + 20
	if s&1 == 0 {
		goto ai
	}
	S = aV
aj:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(S+28))))
	if ce&14336 == 6144 {
		aX = S
		aY = s
		aZ = t
		goto ab
	}
	m.G0 = r + 16
	a0 = S
	goto h
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	S = cd
	goto aj
Y:
	m.StepsLeft = b - 1
	Fn4013(m, d, 16877040)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cg = m.G1
	if cg == aW {
		aq = u
		ar = v
		as = w
		at = aW
		goto c
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cj = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	ck = Fn6050(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	ap = cj
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3986(m, ap, 16994953, r)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aq = ap
		ar = aY
		as = aZ
		at = 2
		goto c
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = ak
	goto u
v:
	if i != 0 {
		U = i
		goto d
	}
	if c&3 != 0 {
		U = i
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA&31 != 12 {
		U = i
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = cB & -2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 18084480 {
		Z = c
		aA = T
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if au != 0 {
		T = au
		goto ak
	}
	U = au
d:
	av = U
	goto w
x:
	V = 0
	cD = m.G1
	if cD == 2 {
		goto al
	}
	A = f
	W = c
	a1 = V
	aw = V
	ax = V
am:
	cN = m.G1
	if cN != 0 {
		goto an
	}
	X = 2
ao:
	cO = m.G1
	if cO == 2 {
		goto ap
	}
	ay = V
aq:
	cV = m.G1
	a2 = 0
	if base.B2i32(cV == a2)|base.B2i32(ay == a2) != 0 {
		goto ar
	}
	Y = aw
as:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto at
	}
	a3 = base.B2i32(Y&-9 == 2)
au:
	if a3 != 0 {
		goto av
	}
	a4 = 1
aw:
	if a4 != 0 {
		goto ax
	}
	a9 = X
ay:
	c4 = m.G1
	if c4 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bd = 1
	de = m.G1
	if de == bd {
		af = f
		ag = c
		ah = av
		ai = y
		aj = bd
		goto a
	}
	az = bc
	goto y
al:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cI
	W = cM
	a1 = cJ
	aw = cK
	ax = cL
	goto am
j:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bb
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ax
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	bc = 0
	goto i
an:
	X = a1
	goto ao
ap:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ay = cU
	goto aq
ar:
	m.StepsLeft = b - 1
	cW = Fn8119(m, 1828, A, W)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		ba = aw
		bb = 0
		goto j
	}
	Y = cW
	goto as
at:
	a3 = ax
	goto au
av:
	a4 = cY
	goto aw
ax:
	a5 = 1
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ay == a5) != 0 {
		goto aA
	}
	a7 = A
aB:
	c3 = m.G1
	if c3 != 0 {
		goto aC
	}
	a8 = a5 - a7<<1
aD:
	a9 = a8
	goto ay
aA:
	m.StepsLeft = b - 1
	c1 = Fn3256(m, Y, A, W)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c2 = m.G1
	if c2 == a6 {
		ba = Y
		bb = a6
		goto j
	}
	a7 = c1
	goto aB
aC:
	a8 = X
	goto aD
az:
	bc = a9
	goto i
A:
	C = 0
	dh = m.G1
	if dh == 2 {
		goto aE
	}
	e = Z
	E = C
	F = C
	be = C
	bf = C
aF:
	dr = m.G1
	if dr == 2 {
		goto aG
	}
	aa = C
aH:
	dy = m.G1
	if dy == 0 {
		goto aI
	}
	j = be
	G = bf
aJ:
	dA = m.G1
	if dA == 0 {
		goto aK
	}
	aB = E
	H = F
	I = j
aL:
	dC = m.G1
	if dC == 0 {
		goto aM
	}
	aD = aB
aN:
	dD = m.G1
	bj = 0
	if base.B2i32(dD == bj)|base.B2i32(aa == bj) != 0 {
		goto aO
	}
aP:
	dF = m.G1
	if dF == 0 {
		goto aQ
	}
	bk = aD
aR:
	dG = m.G1
	if dG == 0 {
		goto aS
	}
	J = bk
	K = H
	L = I
e:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(aa == 1) != 0 {
		goto aT
	}
aU:
	dL = m.G1
	if dL == 0 {
		goto aV
	}
	bn = J
	bo = K
	bp = L
aW:
	dM = m.G1
	if dM == 0 {
		goto aX
	}
	aE = bn
aY:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aa == 2) != 0 {
		goto aZ
	}
a0:
	dR = m.G1
	if dR == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d1 = m.G1
	if d1 == 1 {
		af = f
		ag = Z
		ah = aA
		ai = y
		aj = 2
		goto a
	}
	ad = bq
	goto B
aE:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 20
	dl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	dn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	do = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = dm
	E = dn
	F = dq
	be = do
	bf = dp
	goto aF
f:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aI
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aG
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	bq = 0
	goto k
aG:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aa = dx
	goto aH
aI:
	dz = m.G0
	bg = dz - 16
	m.G0 = bg
	j = base.B2i32(e == 0)
	G = bg
	goto aJ
aK:
	if j != 0 {
		J = E
		K = F
		L = j
		goto e
	}
	if e&3 != 0 {
		J = E
		K = F
		L = j
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if dB&31 != 12 {
		J = E
		K = F
		L = j
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bi = bh & -2
	aB = bi
	H = bh
	I = bi
	goto aL
aM:
	ab = aB
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 18084480 {
		bk = ab
		goto aR
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if aC != 0 {
		ab = aC
		goto a2
	}
	aD = aC
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4012(m, I, 18084480)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		aF = aD
		aG = H
		aH = I
		aI = 0
		goto f
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bl = e + 20
	if H&1 == 0 {
		goto a3
	}
	ac = bl
a4:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(ac+28))))
	if dI&14336 == 6144 {
		bn = ac
		bo = H
		bp = I
		goto aW
	}
	m.G0 = G + 16
	bq = ac
	goto k
a3:
	dH = *(*int32)(unsafe.Add(a, uint32(bl)))
	ac = dH
	goto a4
aT:
	m.StepsLeft = b - 1
	Fn4013(m, e, 16877040)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dK = m.G1
	if dK == bm {
		aF = J
		aG = K
		aH = L
		aI = bm
		goto f
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	dN = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	dO = Fn6050(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = dO
	aE = dN
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3986(m, aE, 16994953, G)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		aF = aE
		aG = bo
		aH = bp
		aI = 2
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eh = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ei
	aJ = g + 8
	goto D
E:
	m.StepsLeft = b - 1
	d4 = Fn8284(m, aJ, g)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		af = aJ
		ag = ad
		ah = aA
		ai = y
		aj = 3
		goto a
	}
	ae = d4
	goto F
G:
	if ae == 0 {
		goto a5
	}
	if 0 < ae {
		goto a6
	}
	br = -1
a7:
	bs = br
	goto H
a5:
	aK = 1
	goto g
a6:
	br = 3
	goto a7
I:
	m.G0 = g + 16
	m.StepsLeft = b
	return aK
}
func Fn8466(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, t, f, H, I int32
	var J, aj, ak, al, am, an, ao, ap, k, aq, ar, K, as, c, u, at int32
	var g, au, v, L, av, w, x, l, N, aw, n, h, ax, O, P, ay int32
	var az, aA, aB, aC, o, aD, aE, aF, aG, y, z, p, Q, aH, aI, aJ int32
	var aK, aL, aM, aN, R, aO, aP, i, A, B, aQ, S, C, aR, aS, T int32
	var aT, aU, aV, aW, aX, aY, aZ, q, a0, a1, a2, U, a3, D, a4, r int32
	var V, a5, s, a6, a7, W, a8, X, Y, a9, ba, bb, bc, bd, be, E int32
	var F, G, bf, bg, bh, bi, bj, bk, j, bl, bm, bn int32
	_, _ = a7, bc
	d = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	t = l0
	f = l1
	H = d
	I = d
	J = d
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	k = d
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	c = H
	u = I
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	x = u
	l = J
	N = d
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	n = x
	h = l
n:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(k == O) != 0 {
		goto o
	}
	D = n
p:
	a4 = m.G1
	if a4 == 0 {
		X = D
		Y = h
		goto q
	}
	r = D
	V = h
r:
	a5 = m.G1
	if a5 != 0 {
		goto s
	}
	s = c + 15
t:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	X = r
	Y = s
q:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
x:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
a:
	be = m.G1
	if be == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = ae
	f = af
	H = ai
	I = ag
	J = ah
	goto f
b:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = G
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	m.StepsLeft = b
	return
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto h
i:
	ar = m.G0
	K = ar - 16
	m.G0 = K
	as = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = K
	u = as
	goto j
k:
	if u != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if g == 0 {
		goto a
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(au)
	if g&3 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v&31 != 26 {
		goto c
	}
	if v&127002 == 53274 {
		goto c
	}
	if v&131072 != 0 {
		goto B
	}
	L = 1610612736
C:
	w = L
D:
	x = w
	l = g
	N = base.B2i32(w&67108864 == 0)
	goto l
c:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	w = av
	goto D
B:
	L = 1879048193
	goto C
m:
	if N != 0 {
		r = x
		V = l
		goto r
	}
	n = l + 12
	h = c + 15
	goto n
o:
	P = 0
	ay = m.G1
	if ay == 2 {
		goto E
	}
	y = n
	z = 4659
	p = h
	Q = P
F:
	aH = m.G1
	if aH == 2 {
		goto G
	}
	R = P
H:
	aO = m.G1
	if aO == 0 {
		goto I
	}
	A = z
	B = Q
J:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(R == S) != 0 {
		goto K
	}
	T = p
L:
	aT = m.G1
	if aT == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a3 = m.G1
	if a3 == 1 {
		E = n
		F = h
		G = 0
		goto b
	}
	D = U
	goto p
E:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	y = aD
	z = aE
	p = aF
	Q = aG
	goto F
N:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = C
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	U = 0
	goto d
G:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = aN
	goto H
I:
	aP = m.G0
	i = aP - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	A = i + 8
	B = i
	goto J
K:
	C = 0
	m.StepsLeft = b - 1
	aR = Fn7472(m, y, 4151, C, A, C)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto N
	}
	T = aR
	goto L
M:
	m.G0 = B + 16
	U = T
	goto d
s:
	s = V
	goto t
u:
	m.StepsLeft = b - 1
	a7 = Fn7405(m, r, 4660, s)
	a = m.M
	b = m.StepsLeft
	W = 1
	a8 = m.G1
	if a8 == W {
		E = r
		F = s
		G = W
		goto b
	}
	goto v
w:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if ba != 1 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	bc = Fn8463(m, t, f)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		E = X
		F = Y
		G = 2
		goto b
	}
	goto a
z:
	m.G0 = c + 16
	goto A
}
func Fn8538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aQ, aR, aS, aT, aU, o, aV, aW, aX, aY, aZ, p, P, at, Q int32
	var R, a0, a1, a2, a3, a4, a5, a6, f, a7, a8, t, u, q, a9, au int32
	var ba, bb, d, bc, bd, e, g, be, bf, bg, av, bh, S, bi, T, bj int32
	var v, bk, bl, bm, bn, bo, w, bp, bq, br, bs, U, aw, V, W, bt int32
	var bu, bv, bw, bx, by, bz, x, bA, bB, y, z, i, bC, ax, bD, bE int32
	var A, bF, ay, bG, B, C, bH, bI, az, bJ, D, bK, bL, bM, aA, bN int32
	var X, Y, Z, aa, bO, bP, bQ, bR, bS, bT, E, bU, bV, bW, aB, bX int32
	var F, bY, bZ, b0, G, b1, b2, b3, b4, b5, b6, aC, b7, b8, ab, ac int32
	var b9, ca, cb, cc, cd, ce, cf, cg, aD, ch, ci, cj, ck, cl, cm, cn int32
	var co, aE, cp, cq, cr, cs, ct, H, cu, aF, cv, cw, cx, cy, cz, ad int32
	var cA, cB, cC, I, h, aG, cD, cE, cF, cG, cH, cI, cJ, J, cK, cL int32
	var ae, c, cM, aH, af, cN, aI, cO, cP, K, cQ, cR, cS, L, cT, cU int32
	var aJ, cV, ag, cW, N, ah, cX, cY, cZ, aK, c0, ai, aj, ak, c1, c2 int32
	var c3, c4, c5, c6, al, c7, c8, c9, aL, da, am, db, dc, dd, de, df int32
	var dg, an, dh, di, dj, O, ao, ap, dk, dl, dm, dn, do, dp, dq, aq int32
	var dr, aM, ds, dt, ar, du, aN, dv, dw, aO, aP, dx, dy, dz, dA, dB int32
	var dC, as, dD, dE, dF, dG, dH, j, k, l, n, dI, dJ, dK, dL, dM int32
	var dN, r, dO, dP, dQ int32
	s = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	p = l0
	P = l1
	at = s
	Q = s
	R = s
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	f = s
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	u = P
	q = at
n:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(f == au) != 0 {
		goto o
	}
	d = u
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	e = Q
	g = R
r:
	be = m.G1
	if be == 0 {
		goto s
	}
t:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	S = d
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	T = S
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	F = T
z:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	G = F
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	H = G
d:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	am = H
G:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aV
	P = aZ
	at = aW
	Q = aX
	R = aY
	goto j
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = n
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 20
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
	f = a6
	goto l
m:
	a8 = m.G0
	t = a8 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = P
	u = t + 12
	q = t
	goto n
o:
	m.StepsLeft = b - 1
	ba = Fn7950(m, u)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = u
		k = Q
		l = R
		n = 0
		goto a
	}
	d = ba
	goto p
q:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e = bd
	g = base.B2i32(d == 0)
	goto r
s:
	if g != 0 {
		T = d
		goto x
	}
	if base.B2i32(d&14 == 10)&base.B2i32(174 < uint32(d)) == 0 {
		H = d
		goto d
	}
	goto t
u:
	m.StepsLeft = b - 1
	bg = Fn8526(m, p, d)
	a = m.M
	b = m.StepsLeft
	av = 1
	bh = m.G1
	if bh == av {
		j = d
		k = e
		l = g
		n = av
		goto a
	}
	S = bg
	goto v
w:
	m.G0 = q + 16
	m.StepsLeft = b
	return S
y:
	v = 0
	bk = m.G1
	if bk == 2 {
		goto K
	}
	U = e
	aw = v
	V = v
	W = v
L:
	bt = m.G1
	if bt == 2 {
		goto M
	}
	x = v
N:
	bA = m.G1
	if bA == 0 {
		goto O
	}
	z = U
	i = aw
P:
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(x == ax) != 0 {
		goto Q
	}
	A = V
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	B = z
	C = W
T:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(x == 1) != 0 {
		goto U
	}
	D = B
V:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(x == 2) != 0 {
		goto W
	}
	aA = D
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bX = m.G1
	if bX == 1 {
		j = T
		k = e
		l = g
		n = 2
		goto a
	}
	F = aB
	goto z
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	br = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+12))
	U = bp
	aw = bq
	V = bs
	W = br
	goto L
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aa
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	aB = 0
	goto e
M:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	x = bz
	goto N
O:
	bB = m.G0
	y = bB - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = U
	z = y + 12
	i = y
	goto P
Q:
	m.StepsLeft = b - 1
	bD = Fn7604(m, z)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		X = z
		Y = V
		Z = W
		aa = 0
		goto b
	}
	A = bD
	goto R
S:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	B = ay
	C = bG
	goto T
U:
	m.StepsLeft = b - 1
	bI = Fn3563(m, B)
	a = m.M
	b = m.StepsLeft
	az = 1
	bJ = m.G1
	if bJ == az {
		X = B
		Y = A
		Z = C
		aa = az
		goto b
	}
	D = bI
	goto V
W:
	m.StepsLeft = b - 1
	bL = Fn7928(m, A, C, D, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		X = D
		Y = A
		Z = C
		aa = 2
		goto b
	}
	aA = bL
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	m.G0 = i + 16
	aB = base.B2i32(aA == 10)
	goto e
A:
	bZ = base.B2i32(F == 0)
	if F == 0 {
		H = bZ
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = b0
	goto B
C:
	b2 = m.G1
	if b2 == 2 {
		goto Z
	}
	ab = p
	ac = G
aa:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto ab
	}
	aD = 0
ac:
	if base.B2i32(b9 == 0)|base.B2i32(aD == 0) != 0 {
		goto ad
	}
ae:
	ci = m.G1
	if ci == 0 {
		goto af
	}
ag:
	cs = m.G1
	if cs == 1 {
		j = G
		k = e
		l = g
		n = 3
		goto a
	}
	goto D
Z:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ab = b7
	ac = b8
	goto aa
ah:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ab
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ac
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	goto ag
ab:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aD = cg
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn6156(m, 16900310, ab, ac)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aF = 0
	cv = m.G1
	if cv == 2 {
		goto ai
	}
	I = 16877714
	h = 49
	aG = aF
aj:
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	J = aF
al:
	cK = m.G1
	if cK == 0 {
		goto am
	}
	c = aG
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	af = I
ap:
	cN = m.G1
	aI = 0
	if base.B2i32(cN == aI)|base.B2i32(J == aI) != 0 {
		goto aq
	}
ar:
	cP = m.G1
	if cP == 0 {
		goto as
	}
	K = af
f:
	cQ = m.G1
	if cQ == 0 {
		goto at
	}
	L = K
au:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(J == 1) != 0 {
		goto av
	}
	ag = L
aw:
	cW = m.G1
	if cW == 0 {
		goto ax
	}
	N = ag
	ah = h
ay:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(J == 2) != 0 {
		goto az
	}
	aK = N
aA:
	c0 = m.G1
	if c0 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	da = m.G1
	if da == 1 {
		j = H
		k = e
		l = g
		n = 4
		goto a
	}
	am = aL
	goto G
ai:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	cB = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	I = cA
	h = cC
	aG = cB
	goto aj
c:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ak
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = c
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	aL = 0
	goto g
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	J = cJ
	goto al
am:
	cL = m.G0
	ae = cL - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 1610612736
	c = ae
	goto an
ao:
	if I != 0 {
		K = I
		goto f
	}
	aH = 17012653
	if h == 0 {
		K = aH
		goto f
	}
	af = aH
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4010(m, 16908551, 755, 16820208, 16950909)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		ai = af
		aj = h
		ak = 0
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	cR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cR
	cS = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(cS)
	L = c + 4
	goto au
av:
	m.StepsLeft = b - 1
	cU = Fn7522(m, L)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cV = m.G1
	if cV == aJ {
		ai = L
		aj = h
		ak = aJ
		goto c
	}
	ag = cU
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	N = c + 4
	ah = c + 30
	goto ay
az:
	m.StepsLeft = b - 1
	cY = Fn7506(m, 18725168, N, ah)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ai = N
		aj = ah
		ak = 2
		goto c
	}
	aK = cY
	goto aA
aB:
	m.G0 = c + 32
	aL = aK
	goto g
H:
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	O = am
	ao = p
	ap = e
aD:
	dk = m.G1
	if dk == 2 {
		goto aE
	}
	aq = 0
aF:
	dr = m.G1
	aM = 0
	if base.B2i32(dr == aM)|base.B2i32(aq == aM) != 0 {
		goto aG
	}
	ar = O
aH:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aq == 1) != 0 {
		goto aI
	}
aJ:
	dw = m.G1
	if dw == 0 {
		goto aK
	}
aL:
	dG = m.G1
	if dG == 1 {
		j = am
		k = e
		l = g
		n = 5
		goto a
	}
	goto I
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(an)))
	di = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(an)+8))
	O = dh
	ao = di
	ap = dj
	goto aD
h:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aP
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aO
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	goto aL
aE:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aq = dq
	goto aF
aG:
	m.StepsLeft = b - 1
	ds = Fn4025(m, O, ao, ap)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aO = O
		aP = 0
		goto h
	}
	ar = ds
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4115(m, ar)
	a = m.M
	b = m.StepsLeft
	aN = 1
	dv = m.G1
	if dv == aN {
		aO = ar
		aP = aN
		goto h
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, F, G, H, I, J, f, K, L, N, O, P, n, g, d, v int32
	var w, Q, R, S, T, U, V, W, o, X, x, h, y, z, A, Y int32
	var i, p, q, Z, aa, ab, r, ac, ad, s, t, k, u, ae, B, af int32
	var ag, b, ah, ai, aj, C, ak, e, al, am, D, E, an, ao, ap, aq int32
	var ar, as, j, at, au, av int32
	l = 0
	F = m.G1
	if F == 2 {
		goto e
	}
	n = l0
	g = l1
	d = l2
	v = l
	w = l
f:
	Q = m.G1
	if Q == 2 {
		goto g
	}
	o = l
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	i = d
	p = v
	q = w
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	s = n
	t = g
	k = i
	u = p
l:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(o == B) != 0 {
		goto m
	}
	b = u
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
r:
	e = b
a:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 20
	J = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = K
	g = P
	d = L
	v = N
	w = O
	goto f
c:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = E
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
	m.StepsLeft = c
	return 0
g:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	o = W
	goto h
i:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	h = d + 4
b:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = 4
	A = *(*int32)(unsafe.Add(a, uint32(g+z)))
	Y = *(*int32)(unsafe.Add(a, uint32(A+z)))
	i = A
	p = base.B2i32(y != Y)
	q = y
	goto j
d:
	switch d {
	case 0:
		h = 18723716
		goto b
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	if d&1 != 0 {
		goto v
	}
	x = 18725212
w:
	h = x
	goto b
u:
	h = 18723712
	goto b
t:
	h = 18723708
	goto b
v:
	x = 18723644
	goto w
k:
	if p != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if ab&128 == 0 {
		e = i
		goto a
	}
x:
	r = 18087920
	if i == r {
		e = r
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	s = g + 4
	t = ad
	k = ac
	u = r
	goto l
m:
	m.StepsLeft = c - 1
	af = Fn8609(m, t, q)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		D = u
		E = 0
		goto c
	}
	b = af
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	if k == 0 {
		e = b
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ai&64 != 0 {
		e = b
		goto a
	}
	if b&3 != 0 {
		e = b
		goto a
	}
	goto p
q:
	m.StepsLeft = c - 1
	Fn4460(m, k, b)
	a = m.M
	c = m.StepsLeft
	C = 1
	ak = m.G1
	if ak == C {
		D = b
		E = C
		goto c
	}
	goto r
s:
	am = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = c
	return am
}
func Fn8653(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bv, bw, bx, by, bz, h, bA, bB, bC, bD, bE, c, an, ao, ap int32
	var B, bF, bG, bH, bI, bJ, bK, bL, C, bM, bN, aq, bO, bP, n, g int32
	var e, bQ, o, bR, ar, i, bS, bT, bU, bV, bW, p, bX, bY, bZ, b0 int32
	var q, as, at, au, b1, b2, b3, b4, b5, b6, b7, av, b8, b9, D, aw int32
	var ax, ay, az, aA, ca, r, cb, aB, s, aC, t, cc, aD, cd, aE, aF int32
	var aG, aH, aI, ce, E, F, cf, aJ, cg, ch, ci, cj, ck, cl, cm, cn int32
	var u, co, cp, cq, cr, aK, cs, aL, ct, aM, G, H, v, aN, aO, aP int32
	var aQ, aR, I, aS, aT, J, aU, aV, K, aW, aX, cu, L, N, d, cv int32
	var O, aY, cw, P, w, aZ, a0, Q, a1, a2, R, S, T, a3, a4, a5 int32
	var U, V, W, a6, a7, a8, cx, a9, cy, ba, cz, f, cA, X, cB, cC int32
	var cD, cE, cF, x, cG, cH, cI, cJ, Y, Z, bb, aa, cK, cL, cM, cN int32
	var cO, cP, cQ, bc, cR, cS, j, ab, ac, cT, bd, ad, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, y, c3, c4, c5, be, c6, c7, c8, c9, ae, z int32
	var bf, bg, af, bh, bi, ag, ah, ai, bj, bk, bl, aj, ak, al, bm, bn int32
	var bo, da, bp, db, bq, dc, dd, de, df, dg, A, dh, di, am, dj, br int32
	var dk, bs, bt, bu, dl, dm, dn, do, dp, dq, k, dr, ds, dt int32
	var du, dv, dw int64
	_, _, _ = cw, cU, c8
	l = 0
	bv = m.G1
	if bv == 2 {
		goto k
	}
	c = l0
	an = l1
	ao = l
	ap = l
	B = l
l:
	bF = m.G1
	if bF == 2 {
		goto m
	}
	C = l
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	n = an
	g = ao
	e = ap
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	o = n
r:
	bR = m.G1
	ar = 0
	if base.B2i32(bR == ar)|base.B2i32(C == ar) != 0 {
		goto s
	}
t:
	aK = o
u:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	N = aK
	d = B
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	f = N
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(C == 1) != 0 {
		goto z
	}
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
a:
	df = m.G1
	if df == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = bA
	an = bB
	ao = bE
	ap = bC
	B = bD
	goto l
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bu
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = g
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	m.StepsLeft = b
	return
m:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	C = bL
	goto n
o:
	bN = m.G0
	aq = bN - 16
	m.G0 = aq
	bO = *(*int32)(unsafe.Add(a, _consts[37]))
	bP = *(*int32)(unsafe.Add(a, _consts[38]))
	n = bP
	g = bO
	e = aq
	goto p
q:
	if n != 0 {
		aK = n
		goto u
	}
	o = e + 8
	goto r
s:
	i = 0
	bS = m.G1
	if bS == 2 {
		goto E
	}
	q = o
	as = i
	at = i
	au = i
F:
	b1 = m.G1
	if b1 == 2 {
		goto G
	}
	av = i
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	aB = i
	s = as
	aC = at
	t = au
J:
	cc = m.G1
	if cc == 0 {
		goto K
	}
	F = aC
L:
	cf = m.G1
	aJ = 0
	if base.B2i32(cf == aJ)|base.B2i32(av == aJ) != 0 {
		goto M
	}
c:
	ch = m.G1
	if ch == 0 {
		goto N
	}
d:
	cr = m.G1
	if cr == 1 {
		bs = o
		bt = B
		bu = 0
		goto b
	}
	goto t
E:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = bX
	as = b0
	at = bY
	au = bZ
	goto F
O:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	goto d
G:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	av = b7
	goto H
I:
	b9 = m.G0
	D = b9 - 16
	m.G0 = D
	aw = *(*int32)(unsafe.Add(a, _consts[37]))
	ax = *(*int32)(unsafe.Add(a, _consts[38]))
	if ax != 0 {
		r = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		r = az
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	r = ca
e:
	cb = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	aB = base.B2i32(r != cb)
	s = D
	aC = r
	t = aw
	goto J
K:
	if aB == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, _consts[38]))
	if aF != 0 {
		E = aF
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if aI == aH {
		E = aH
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	E = ce
f:
	F = E
	goto L
P:
	aD = t + 48
	cd = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cd + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	goto c
M:
	m.StepsLeft = b - 1
	Fn9079(m, F, t, q)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto O
	}
	goto c
N:
	m.G0 = s + 16
	goto d
v:
	aL = g + 740
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ct + 1
	aM = g + 720
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(aM)))
	if H <= G {
		L = G
		goto g
	}
	if 174 < uint32(c) {
		goto Q
	}
	v = c
R:
	aN = *(*int32)(unsafe.Add(a, uint32(g+732)))
	aO = 2
	aP = aN + H<<(uint(aO)%32)
	aQ = 1
	aR = H - aQ
	I = v & aR
	aS = *(*int32)(unsafe.Add(a, uint32(aP+I<<(uint(aO)%32))))
	if v != int32(uint32(aS)>>(uint(aQ)%32)) {
		goto S
	}
	aX = I
T:
	cu = *(*int32)(unsafe.Add(a, uint32(aN+aX<<2)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cu
	L = 1
g:
	N = base.B2i32(L == 0)
	d = aM
	goto w
Q:
	v = int32(uint32(c) >> 4)
	goto R
S:
	aT = I
	J = 1
	aU = aS
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU&1 == 0 {
		L = G
		goto g
	}
	aV = 1
	K = (aT + J) & aR
	aW = *(*int32)(unsafe.Add(a, uint32(aP+K<<2)))
	if v != int32(uint32(aW)>>(uint(aV)%32)) {
		aT = K
		J = J + aV
		aU = aW
		goto U
	}
	aX = K
	goto T
x:
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if O&1 == 0 {
		f = O
		goto y
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(O&-2))) = aY
	cw = 18726736
	du = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, _consts[82])) = du + 1
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P <= aY {
		goto h
	}
	if 174 < uint32(c) {
		goto V
	}
	w = c
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a0 = 2
	Q = aZ + P<<(uint(a0)%32)
	a1 = 1
	a2 = P - a1
	R = w & a2
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<(uint(a0)%32))))
	if w != int32(uint32(S)>>(uint(a1)%32)) {
		goto X
	}
	W = R
	a6 = S
Y:
	a7 = Q + W<<2
	if a6&1 == 0 {
		goto Z
	}
aa:
	a9 = d + 4
	cy = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cy - ba
	*(*int32)(unsafe.Add(a, uint32(aZ+W<<2))) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cz & ba
h:
	goto a
V:
	w = int32(uint32(c) >> 4)
	goto W
X:
	T = 1
	a3 = R
	a4 = S
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4&1 == 0 {
		goto h
	}
	a5 = 1
	U = (T + a3) & a2
	V = *(*int32)(unsafe.Add(a, uint32(Q+U<<2)))
	if w != int32(uint32(V)>>(uint(a5)%32)) {
		T = T + a5
		a3 = U
		a4 = V
		goto ab
	}
	W = U
	a6 = V
	goto Y
Z:
	a8 = d + 8
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cx - 1
	goto aa
z:
	X = 0
	cB = m.G1
	if cB == 2 {
		goto ac
	}
	Y = f
	Z = 4705
	bb = X
	aa = X
ad:
	cK = m.G1
	if cK == 2 {
		goto ae
	}
	bc = X
af:
	cR = m.G1
	if cR == 0 {
		goto ag
	}
	ab = Z
	ac = bb
ah:
	cT = m.G1
	bd = 0
	if base.B2i32(cT == bd)|base.B2i32(bc == bd) != 0 {
		goto ai
	}
aj:
	cW = m.G1
	if cW == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = 1
	c6 = m.G1
	if c6 == be {
		bs = f
		bt = d
		bu = be
		goto b
	}
	goto A
ac:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Y = cG
	Z = cH
	bb = cJ
	aa = cI
	goto ad
al:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ad
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ac
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	goto i
ae:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bc = cQ
	goto af
ag:
	cS = m.G0
	j = cS - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	ab = j + 8
	ac = j
	goto ah
ai:
	ad = 0
	m.StepsLeft = b - 1
	cU = Fn7497(m, Y, 4152, ad, ab, ad)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto al
	}
	goto aj
ak:
	m.G0 = ac + 16
	goto i
B:
	c8 = 18726736
	dv = *(*int64)(unsafe.Add(a, _consts[82]))
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(f+12))))
	*(*int64)(unsafe.Add(a, _consts[82])) = dv + dw
	c9 = *(*int32)(unsafe.Add(a, uint32(g+736)))
	if c9 == c {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae <= 0 {
		goto j
	}
	if 174 < uint32(c) {
		goto am
	}
	z = c
an:
	bf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bg = 2
	af = bf + ae<<(uint(bg)%32)
	bh = 1
	bi = ae - bh
	ag = z & bi
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<(uint(bg)%32))))
	if z != int32(uint32(ah)>>(uint(bh)%32)) {
		goto ao
	}
	al = ag
	bm = ah
ap:
	bn = af + al<<2
	if bm&1 == 0 {
		goto aq
	}
ar:
	bp = d + 4
	db = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = db - bq
	*(*int32)(unsafe.Add(a, uint32(bf+al<<2))) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dc & bq
j:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	de = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if !(5 <= uint32(dd)) {
	}
	m.StepsLeft = b - 1
	Fn4608(m, de)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, f)
	a = m.M
	b = m.StepsLeft
	goto a
am:
	z = int32(uint32(c) >> 4)
	goto an
ao:
	ai = 1
	bj = ag
	bk = ah
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk&1 == 0 {
		goto j
	}
	bl = 1
	aj = (ai + bj) & bi
	ak = *(*int32)(unsafe.Add(a, uint32(af+aj<<2)))
	if z != int32(uint32(ak)>>(uint(bl)%32)) {
		ai = ai + bl
		bj = aj
		bk = ak
		goto as
	}
	al = aj
	bm = ak
	goto ap
aq:
	bo = d + 8
	da = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = da - 1
	goto ar
C:
	dg = *(*int32)(unsafe.Add(a, _consts[38]))
	if dg == 0 {
		goto at
	}
au:
	m.G0 = e + 16
	goto D
at:
	A = *(*int32)(unsafe.Add(a, _consts[37]))
	dh = *(*int32)(unsafe.Add(a, uint32(A+184)))
	di = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if dh == di {
	}
	am = A + 48
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	br = dj - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = br
	*(*int32)(unsafe.Add(a, uint32(e+8))) = br
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	if dk == 0 {
		goto av
	}
aw:
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(A+44))) = 0
	goto aw
}
func Fn8794(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, at, au, av, aw, ax, n, ay, az, aA, aB, c, o, T, U, aC int32
	var aD, aE, aF, aG, aH, aI, d, aJ, aK, A, B, V, p, e, aL, W int32
	var q, aM, f, aN, X, C, aO, aP, aQ, aR, aS, r, aT, aU, aV, aW int32
	var D, E, F, G, aX, aY, aZ, a0, a1, a2, a3, a4, Y, H, a5, a6 int32
	var g, a7, a8, a9, ba, bb, bc, bd, s, be, bf, bg, Z, bh, t, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, I, br, bs, bt, bu, bv, bw, bx int32
	var aa, by, ab, bz, J, bA, ac, bB, bC, bD, bE, bF, bG, bH, ad, bI int32
	var bJ, bK, bL, bM, ae, bN, bO, u, v, bP, bQ, af, bR, bS, bT, bU int32
	var bV, ag, bW, bX, h, ah, bY, bZ, b0, b1, b2, b3, b4, ai, b5, b6 int32
	var K, b7, aj, b8, b9, ak, ca, cb, cc, cd, ce, cf, cg, al, ch, ci int32
	var cj, am, ck, L, cl, cm, w, x, cn, co, cp, cq, cr, cs, N, ct int32
	var cu, cv, y, O, P, cw, cx, cy, cz, cA, cB, cC, cD, an, ao, cE int32
	var cF, ap, cG, cH, cI, cJ, cK, cL, cM, Q, cN, cO, cP, aq, cQ, R int32
	var cR, cS, cT, cU, cV, cW, cX, cY, S, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, ar, c7, c8, c9, da, db, dc, dd, as, de, df, dg, dh, di, dj int32
	var dk, i, j, k, dl, dm, dn, do, dp, dq, z, dr, ds, dt int32
	l = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	c = l0
	o = l1
	T = l
	U = l
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	d = l
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	V = l
	p = T
	e = U
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	f = o
l:
	aN = m.G1
	X = 0
	if base.B2i32(aN == X)|base.B2i32(d == X) != 0 {
		goto m
	}
	t = c
n:
	bi = m.G1
	if bi == 0 {
		goto o
	}
p:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	u = t
	v = f
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	L = u
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
	w = L
	x = v
z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	R = w
B:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	m.StepsLeft = b
	return
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = ay
	o = az
	T = aB
	U = aA
	goto f
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = k
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	m.StepsLeft = b
	return
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	d = aI
	goto h
i:
	aK = m.G0
	A = aK - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = B
	V = B
	p = B
	e = A
	goto j
k:
	W = V
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if q == 0 {
		u = c
		v = o
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM != c {
		W = q
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = o
	f = p + 76
	goto l
m:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto G
	}
	D = c
	E = C
	F = 7
	G = C
H:
	aX = m.G1
	aY = m.G1
	if aY == 2 {
		goto I
	}
	Y = C
J:
	if base.B2i32(aX == 0)|base.B2i32(Y == 0) != 0 {
		goto K
	}
	g = G
L:
	a7 = m.G1
	if a7 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = m.G1
	if bh == 1 {
		i = c
		j = f
		k = 0
		goto a
	}
	t = Z
	goto n
G:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = aT
	E = aU
	F = aV
	G = aW
	goto H
N:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = H
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	Z = 0
	goto b
I:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Y = a4
	goto J
K:
	H = 0
	m.StepsLeft = b - 1
	a5 = Fn4942(m, 3, H, 16, H)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto N
	}
	g = a5
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = F
	*(*int32)(unsafe.Add(a, uint32(g+8))) = E
	*(*int32)(unsafe.Add(a, uint32(g+4))) = D
	Z = g
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	goto p
q:
	bk = m.G1
	if bk == 2 {
		goto O
	}
	I = p
P:
	br = m.G1
	if br == 2 {
		goto Q
	}
	aa = 0
R:
	by = m.G1
	if by == 0 {
		goto S
	}
	J = I
T:
	bA = m.G1
	ac = 0
	if base.B2i32(bA == ac)|base.B2i32(aa == ac) != 0 {
		goto U
	}
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
X:
	ae = 1
	bN = m.G1
	if bN == ae {
		i = t
		j = f
		k = ae
		goto a
	}
	goto r
O:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	I = bq
	goto P
Y:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ad
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = J
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ad
	goto X
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aa = bx
	goto R
S:
	ab = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(ab+16))) = 7
	bz = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	J = bz
	goto T
U:
	m.StepsLeft = b - 1
	Fn9654(m, J)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto Y
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	goto v
w:
	af = 0
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	h = 16834945
	ah = af
aa:
	bY = m.G1
	if bY == 2 {
		goto ab
	}
	ai = af
ac:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
	K = ah
ae:
	b7 = m.G1
	aj = 0
	if base.B2i32(b7 == aj)|base.B2i32(ai == aj) != 0 {
		goto af
	}
	ak = h
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		i = u
		j = v
		k = 2
		goto a
	}
	L = am
	goto x
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ag)))
	bX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h = bW
	ah = bX
	goto aa
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(al))) = h
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = K
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	am = 0
	goto c
ab:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ai = b4
	goto ac
ad:
	m.StepsLeft = b - 1
	b6 = Fn9833(m, h)
	a = m.M
	b = m.StepsLeft
	K = b6
	goto ae
af:
	m.StepsLeft = b - 1
	b8 = Fn7544(m, h, K)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ai
	}
	ak = b8
	goto ag
ah:
	am = ak
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	cm = *(*int32)(unsafe.Add(a, _consts[83]))
	w = e + 4
	x = cm
	goto z
A:
	co = m.G1
	if co == 2 {
		goto aj
	}
	y = 3
	O = w
	P = x
ak:
	cw = m.G1
	cx = m.G1
	if cx == 2 {
		goto al
	}
	an = 0
am:
	if base.B2i32(cw == 0)|base.B2i32(an == 0) != 0 {
		goto an
	}
	ap = y
ao:
	cG = m.G1
	if cG == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cQ = m.G1
	if cQ == 1 {
		i = w
		j = x
		k = 3
		goto a
	}
	R = aq
	goto B
aj:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	cu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(N)+8))
	y = ct
	O = cu
	P = cv
	goto ak
aq:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ao
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aq = 0
	goto d
al:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	an = cD
	goto am
an:
	ao = 0
	m.StepsLeft = b - 1
	cE = Fn6079(m, y, O, P, ao)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aq
	}
	ap = cE
	goto ao
ap:
	aq = ap
	goto d
C:
	cS = m.G1
	if cS == 2 {
		goto ar
	}
	S = R
as:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto at
	}
	ar = 0
au:
	if base.B2i32(cZ == 0)|base.B2i32(ar == 0) != 0 {
		goto av
	}
aw:
	c8 = m.G1
	if c8 == 0 {
		goto ax
	}
ay:
	dj = m.G1
	if dj == 1 {
		i = R
		j = x
		k = 4
		goto a
	}
	goto D
ar:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	S = cY
	goto as
az:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + as
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = S
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + as
	goto ay
at:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ar = c6
	goto au
av:
	m.StepsLeft = b - 1
	Fn4127(m, S, 6, 10)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8875(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aK, aL, aM, aN, aO, i, aP, aQ, aR, aS, aT, o, Y, Z, p int32
	var aa, aU, aV, aW, aX, aY, aZ, a0, j, a1, a2, K, ab, ac, a3, a4 int32
	var ad, ae, a5, q, r, s, a6, af, a7, a8, a9, ba, bb, t, bc, bd int32
	var be, bf, u, L, N, O, bg, bh, bi, bj, bk, bl, bm, bn, ag, bo int32
	var bp, ah, bq, br, bs, bt, bu, bv, bw, v, bx, by, bz, ai, bA, d int32
	var bB, w, bC, bD, bE, bF, bG, x, bH, bI, bJ, bK, c, f, k, aj int32
	var bL, bM, bN, bO, bP, bQ, bR, P, bS, g, bT, bU, ak, al, am, y int32
	var z, bV, Q, an, bW, ao, bX, bY, bZ, ap, b0, aq, A, B, b1, b2 int32
	var R, b3, ar, b4, b5, as, at, au, av, b6, b7, b8, b9, ca, cb, C int32
	var cc, cd, ce, aw, ax, cf, e, cg, ay, az, aA, aB, ch, S, aC, D int32
	var ci, cj, ck, aD, cl, cm, cn, co, cp, T, cq, cr, cs, U, E, aE int32
	var ct, cu, cv, cw, cx, cy, cz, V, cA, cB, aF, cC, cD, F, W, cE int32
	var aG, cF, cG, l, cH, aH, cI, cJ, aI, aJ, cK, cL, cM, cN, cO, cP int32
	var X, cQ, cR, cS, cT, cU, G, H, I, J, cV, cW, cX, cY, cZ, c0 int32
	var n, c1, c2, c3 int32
	h = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	o = l0
	Y = h
	Z = h
	p = h
	aa = h
j:
	aU = m.G1
	if aU == 2 {
		goto k
	}
	j = h
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	q = Y
	r = Z
	s = aa
n:
	a6 = m.G1
	af = 0
	if base.B2i32(a6 == af)|base.B2i32(j == af) != 0 {
		goto o
	}
	d = o
p:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	e = q
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	D = p
t:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = aP
	Y = aT
	Z = aQ
	p = aR
	aa = aS
	goto j
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = J
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	m.StepsLeft = b
	return 0
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	j = a0
	goto l
m:
	a2 = m.G0
	K = a2 - 16
	m.G0 = K
	ab = *(*int32)(unsafe.Add(a, _consts[38]))
	if ab != 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ac
	a3 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	ad = a4
A:
	ae = ad + 328
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = ae
	r = K
	s = a5
	goto n
z:
	ad = ab
	goto A
o:
	a7 = m.G1
	if a7 == 2 {
		goto B
	}
	u = s
	L = o
	N = 18088032
	O = 264
C:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto D
	}
	ag = 0
E:
	if base.B2i32(bg == 0)|base.B2i32(ag == 0) != 0 {
		goto F
	}
	ah = u
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = m.G1
	if bA == 1 {
		G = o
		H = q
		I = p
		J = 0
		goto a
	}
	d = ai
	goto p
B:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bc
	L = bd
	N = bf
	O = be
	goto C
I:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = N
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ai = 0
	goto c
D:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ag = bn
	goto E
F:
	m.StepsLeft = b - 1
	bo = Fn4467(m, u, L, O, N)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto I
	}
	ah = bo
	goto G
H:
	ai = ah
	goto c
q:
	w = 0
	bC = m.G1
	if bC == 2 {
		goto J
	}
	c = d
	f = 18088032
	k = w
	aj = w
K:
	bL = m.G1
	if bL == 2 {
		goto L
	}
	P = w
M:
	bS = m.G1
	if bS != 0 {
		goto N
	}
	g = base.B2i32(c == 0)
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	am = w
	y = k
	z = g
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
S:
	bW = m.G1
	ao = 0
	if base.B2i32(bW == ao)|base.B2i32(P == ao) != 0 {
		goto T
	}
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
W:
	bZ = m.G1
	if bZ == 0 {
		goto X
	}
	A = y
	B = z
b:
	b1 = m.G1
	if b1 == 0 {
		goto Y
	}
	R = f
Z:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(P == 1) != 0 {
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
d:
	ax = 1
	cf = m.G1
	if cf == ax {
		G = d
		H = q
		I = p
		J = ax
		goto a
	}
	e = aw
	goto r
J:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = bH
	f = bI
	k = bK
	aj = bJ
	goto K
e:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = av
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = at
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aw = 0
	goto d
L:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	P = bR
	goto M
N:
	g = aj
	goto O
P:
	if g != 0 {
		A = k
		B = g
		goto b
	}
	if c&3 != 0 {
		A = k
		B = g
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&31 != 12 {
		A = k
		B = g
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+16)))
	al = ak & -2
	am = al
	y = ak
	z = al
	goto Q
R:
	Q = am
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == Q {
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if an != 0 {
		Q = an
		goto ad
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn4012(m, z, f)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		as = f
		at = y
		au = z
		av = 0
		goto e
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ap = c + 20
	if y&1 != 0 {
		goto ae
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = b0
af:
	aw = aq
	goto d
ae:
	aq = ap
	goto af
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	R = b2
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4013(m, c, R)
	a = m.M
	b = m.StepsLeft
	ar = 1
	b4 = m.G1
	if b4 == ar {
		as = R
		at = A
		au = B
		av = ar
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ay = *(*int32)(unsafe.Add(a, _consts[38]))
	if ay != 0 {
		S = ay
		goto f
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if aB == az {
		S = az
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	S = ch
f:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = S
	aC = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aC
	D = aC
	goto t
u:
	m.StepsLeft = b - 1
	Fn8874(m, e, d, D)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		G = d
		H = e
		I = D
		J = 2
		goto a
	}
	goto v
w:
	aD = 0
	cl = m.G1
	if cl == 2 {
		goto ag
	}
	U = e
	E = s
	aE = aD
ah:
	ct = m.G1
	if ct == 2 {
		goto ai
	}
	V = aD
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	F = U
	W = aE
al:
	cE = m.G1
	aG = 0
	if base.B2i32(cE == aG)|base.B2i32(V == aG) != 0 {
		goto am
	}
	l = E
an:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(V == 1) != 0 {
		goto ao
	}
ap:
	cJ = m.G1
	if cJ == 0 {
		goto aq
	}
g:
	cT = m.G1
	if cT == 1 {
		G = d
		H = e
		I = D
		J = 3
		goto a
	}
	goto x
ag:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	cr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = cq
	E = cs
	aE = cr
	goto ah
h:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aJ
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(X))) = F
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	goto g
ai:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	V = cz
	goto aj
ak:
	cB = *(*int32)(unsafe.Add(a, _consts[84]))
	aF = 24
	cC = *(*int32)(unsafe.Add(a, uint32(U+aF)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+aF)))
	F = cD
	W = cB
	goto al
am:
	m.StepsLeft = b - 1
	cF = Fn4465(m, E, W)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aI = E
		aJ = 0
		goto h
	}
	l = cF
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4470(m, l)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cI = m.G1
	if cI == aH {
		aI = l
		aJ = aH
		goto h
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = l
	*(*int32)(unsafe.Add(a, uint32(l+20))) = F
	goto g
y:
	m.G0 = r + 16
	m.StepsLeft = b
	return d
}
func Fn8922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, K, L, N, O, P, f, Q, R, S, T, U, y, k, e, g int32
	var z, V, W, X, Y, Z, aa, ab, l, ac, A, c, h, ad, n, B int32
	var ae, af, d, o, C, ag, D, ah, E, ai, aj, ak, F, p, al, am int32
	var G, an, H, ao, ap, aq, q, ar, as, I, at, au, J, av, r, s int32
	var t, aw, ax, ay, u, v, w, x, az, aA, aB, aC, aD, aE, i, aF int32
	var aG, aH int32
	j = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	y = l0
	k = l1
	e = l2
	g = j
	z = j
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	l = j
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	c = y
	h = z
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	d = g
	o = h
	C = j
k:
	ag = m.G1
	D = 0
	if C&base.B2i32(ag == D) == D {
		goto l
	}
	p = o
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	q = e
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
q:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
a:
	au = m.G1
	if au == 0 {
		goto s
	}
	r = q
	s = d
	t = p
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 2) != 0 {
		goto t
	}
u:
	ay = m.G1
	if ay == 0 {
		goto v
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
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = Q
	k = R
	e = S
	g = U
	z = T
	goto e
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = x
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = ab
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c = A
	h = base.B2i32(A == 0)
	goto i
j:
	if h != 0 {
		r = e
		s = g
		t = h
		goto b
	}
	if c&3 != 0 {
		r = e
		s = g
		t = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&2048 != 0 {
		r = e
		s = g
		t = n
		goto b
	}
	B = 4
	ae = *(*int32)(unsafe.Add(a, uint32(k+B)))
	af = *(*int32)(unsafe.Add(a, uint32(ae-B)))
	d = af
	o = n
	C = base.B2i32(n&16415 != 16389)
	goto k
l:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(l == E) != 0 {
		goto w
	}
x:
	aj = m.G1
	if aj != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ak
z:
	p = F
	goto m
w:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = e
		v = d
		w = o
		x = 0
		goto c
	}
	goto x
y:
	F = o
	goto z
n:
	if p&1040384 != 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+20)))
	G = am
B:
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = 8
	ao = *(*int32)(unsafe.Add(a, uint32(an+H)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+H)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	*(*int32)(unsafe.Add(a, uint32(G+aq<<2))) = d
	q = base.B2i32(d == 0)
	goto o
A:
	G = c + 16
	goto B
p:
	if q != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4460(m, c, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	at = m.G1
	if at == I {
		u = q
		v = d
		w = p
		x = I
		goto c
	}
	goto a
s:
	J = k + 4
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = av - 8
	m.StepsLeft = b
	return d
t:
	m.StepsLeft = b - 1
	Fn4096(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		u = r
		v = s
		w = t
		x = 2
		goto c
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, h, H, b, k, l, n, o, p, q, r, s, at, au, av int32
	var aw, ax, ay, az, t, aA, aB, i, aC, aD, u, v, I, J, K, aE int32
	var L, N, aF, j, w, aG, O, P, aH, aI, g, x, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, y, z, A, B, C, D, E, F, G, aT int32
	var aU, Q, aV, R, aW, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var aX, aY, aZ, a0, a1, a2, d, a3, a4, a5 int32
	f = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	h = l0
	H = l1
	b = l2
	k = l3
	l = f
	n = f
	o = f
	p = f
	q = f
	r = f
	s = f
d:
	at = m.G1
	if at == 2 {
		goto e
	}
	t = f
f:
	aA = m.G1
	if aA == 0 {
		goto g
	}
	i = H
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	j = h
	w = i
j:
	aG = m.G1
	O = 0
	if base.B2i32(aG == O)|base.B2i32(t == O) != 0 {
		goto k
	}
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	g = j
	x = w
a:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	y = x
	z = b
	A = l
	B = n
	C = o
	D = p
	E = q
	F = r
	G = s
o:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	R = g
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 44
	ah = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = ai
	H = aj
	b = ak
	k = al
	l = as
	n = am
	o = an
	p = ao
	q = ap
	r = aq
	s = ar
	goto d
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = V
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 44
	m.StepsLeft = e
	return 0
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = az
	goto f
g:
	aB = *(*int32)(unsafe.Add(a, _consts[38]))
	i = aB
	goto h
i:
	if i != 0 {
		g = h
		x = i
		goto a
	}
	aD = m.G0
	u = 16
	v = aD - u
	m.G0 = v
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I+28)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(J+u)))
	L = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	m.G0 = v + u
	N = base.B2i32(L == K)
	if L == K {
		g = h
		x = N
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[85]))
	j = aF
	w = N
	goto j
k:
	P = 0
	m.StepsLeft = e - 1
	Fn3986(m, j, 16820585, P)
	a = m.M
	e = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		S = j
		T = w
		U = b
		V = l
		W = n
		X = o
		Y = p
		Z = q
		aa = r
		ab = s
		ac = P
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aS = *(*int32)(unsafe.Add(a, uint32(b+32)))
	y = aK
	z = aS
	A = aR
	B = aL
	C = aM
	D = aN
	E = aO
	F = aP
	G = aQ
	goto o
p:
	m.StepsLeft = e - 1
	aU = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, y, B, C, D, E, F, G, A, z)
	a = m.M
	e = m.StepsLeft
	Q = 1
	aV = m.G1
	if aV == Q {
		S = g
		T = y
		U = z
		V = A
		W = B
		X = C
		Y = D
		Z = E
		aa = F
		ab = G
		ac = Q
		goto b
	}
	R = aU
	goto q
r:
	m.StepsLeft = e
	return R
}
func Fn9027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, J, K, L, N, O, b, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, g, v, c, h, w, x, y, z, A, B, C int32
	var D, E, F, ad, ae, af, ag, ah, ai, aj, G, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, i, j, k, l, n, o, p, q int32
	var r, s, t, u, ax, H, ay, az, I, aA, aB, aC, aD, aE, aF, aG int32
	var d, aH, aI, aJ int32
	e = 0
	J = m.G1
	if J == 2 {
		goto a
	}
	g = l0
	v = l1
	c = l2
	h = l3
	w = e
	x = e
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
b:
	ad = m.G1
	if ad == 2 {
		goto c
	}
	G = e
d:
	ak = m.G1
	if ak == 0 {
		goto e
	}
	i = v
	j = c
	k = w
	l = x
	n = y
	o = z
	p = A
	q = B
	r = C
	s = D
	t = E
	u = F
f:
	ax = m.G1
	H = 0
	if base.B2i32(ax == H)|base.B2i32(G == H) != 0 {
		goto g
	}
	I = g
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 56
	O = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g = P
	v = Q
	c = R
	h = S
	w = ac
	x = T
	y = U
	z = V
	A = W
	B = X
	C = Y
	D = Z
	E = aa
	F = ab
	goto b
j:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 56
	m.StepsLeft = f
	return 0
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	G = aj
	goto d
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	an = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+24)))
	as = *(*int32)(unsafe.Add(a, uint32(c+28)))
	at = *(*int32)(unsafe.Add(a, uint32(c+32)))
	au = *(*int32)(unsafe.Add(a, uint32(c+36)))
	av = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+44)))
	i = al
	j = aw
	k = av
	l = am
	n = an
	o = ao
	p = ap
	q = aq
	r = ar
	s = as
	t = at
	u = au
	goto f
g:
	m.StepsLeft = f - 1
	ay = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, u, k, j)
	a = m.M
	f = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto j
	}
	I = ay
	goto h
i:
	m.StepsLeft = f
	return I
}
func Fn9046(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, b, f, H, g, ad int32
	var ae, af, ag, ah, ai, aj, h, ak, e, al, am, I, J, D, q, r int32
	var an, s, E, F, ao, K, ap, aq, L, ar, N, as, G, O, at, i int32
	var j, k, au, P, av, aw, Q, ax, d, ay, az, aA, aB, R, aC, S int32
	var T, t, l, aD, n, u, v, w, aE, aF, aG, x, y, z, A, B int32
	var aH, aI, aJ, aK, aL, aM, C, aN, aO, aP int32
	o = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	b = l0
	f = o
	H = o
	g = o
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	h = o
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	e = base.B2i32(b == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	D = f
	q = e
	r = g
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	F = D
m:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(h == K) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	L = F
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	i = L
	j = q
	k = r
s:
	au = m.G1
	if i != 0 {
		goto t
	}
	P = 1
u:
	if P == 0 {
		t = b
		l = i
		goto b
	}
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	d = i
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
y:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	S = b
	T = d
C:
	t = S
	l = T
b:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	n = t
	u = l
	v = j
	w = k
c:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	aG = m.G1
	if aG == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = Z
	f = ac
	H = aa
	g = ab
	goto e
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = B
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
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
	h = aj
	goto g
h:
	e = H
	goto i
j:
	if e != 0 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	if b&3 != 0 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&31 != 12 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16)))
	J = I & -2
	D = J
	q = J
	r = I
	goto k
l:
	s = D
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 18089736 {
		L = s
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto H
	}
	F = E
	goto m
n:
	m.StepsLeft = c - 1
	Fn4012(m, q, 18089736)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		x = b
		y = F
		z = q
		A = r
		B = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = b + 20
	if r&1 == 0 {
		goto I
	}
	G = N
J:
	O = G + 4
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	i = at
	j = G
	k = O
	goto s
I:
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	G = as
	goto J
t:
	P = au
	goto u
v:
	m.StepsLeft = c - 1
	aw = Fn9047(m, b)
	a = m.M
	c = m.StepsLeft
	Q = 1
	ax = m.G1
	if ax == Q {
		x = b
		y = i
		z = j
		A = k
		B = Q
		goto a
	}
	d = aw
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		t = b
		l = d
		goto b
	}
	if d&3 != 0 {
		t = b
		l = d
		goto b
	}
	goto y
z:
	m.StepsLeft = c - 1
	Fn4460(m, b, d)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		x = b
		y = d
		z = j
		A = k
		B = 2
		goto a
	}
	goto A
B:
	R = j + 4
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	S = R
	T = aC
	goto C
D:
	m.StepsLeft = c
	return l
E:
	m.StepsLeft = c - 1
	Fn4013(m, n, 16890312)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		x = n
		y = u
		z = v
		A = w
		B = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9049(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, b, f, H, g, ad int32
	var ae, af, ag, ah, ai, aj, h, ak, e, al, am, I, J, D, q, r int32
	var an, s, E, F, ao, K, ap, aq, L, ar, N, as, G, O, at, i int32
	var j, k, au, P, av, aw, Q, ax, d, ay, az, aA, aB, R, aC, S int32
	var T, t, l, aD, n, u, v, w, aE, aF, aG, x, y, z, A, B int32
	var aH, aI, aJ, aK, aL, aM, C, aN, aO, aP int32
	o = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	b = l0
	f = o
	H = o
	g = o
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	h = o
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	e = base.B2i32(b == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	D = f
	q = e
	r = g
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	F = D
m:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(h == K) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	L = F
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	i = L
	j = q
	k = r
s:
	au = m.G1
	if i != 0 {
		goto t
	}
	P = 1
u:
	if P == 0 {
		t = b
		l = i
		goto b
	}
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	d = i
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
y:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	S = b
	T = d
C:
	t = S
	l = T
b:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	n = t
	u = l
	v = j
	w = k
c:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	aG = m.G1
	if aG == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = Z
	f = ac
	H = aa
	g = ab
	goto e
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = B
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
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
	h = aj
	goto g
h:
	e = H
	goto i
j:
	if e != 0 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	if b&3 != 0 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&31 != 12 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16)))
	J = I & -2
	D = J
	q = J
	r = I
	goto k
l:
	s = D
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 18089736 {
		L = s
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto H
	}
	F = E
	goto m
n:
	m.StepsLeft = c - 1
	Fn4012(m, q, 18089736)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		x = b
		y = F
		z = q
		A = r
		B = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = b + 20
	if r&1 == 0 {
		goto I
	}
	G = N
J:
	O = G + 8
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	i = at
	j = G
	k = O
	goto s
I:
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	G = as
	goto J
t:
	P = au
	goto u
v:
	m.StepsLeft = c - 1
	aw = Fn9050(m, b)
	a = m.M
	c = m.StepsLeft
	Q = 1
	ax = m.G1
	if ax == Q {
		x = b
		y = i
		z = j
		A = k
		B = Q
		goto a
	}
	d = aw
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		t = b
		l = d
		goto b
	}
	if d&3 != 0 {
		t = b
		l = d
		goto b
	}
	goto y
z:
	m.StepsLeft = c - 1
	Fn4460(m, b, d)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		x = b
		y = d
		z = j
		A = k
		B = 2
		goto a
	}
	goto A
B:
	R = j + 8
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	S = R
	T = aC
	goto C
D:
	m.StepsLeft = c
	return l
E:
	m.StepsLeft = c - 1
	Fn4013(m, n, 16890312)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		x = n
		y = u
		z = v
		A = w
		B = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9121(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, U, V, W, X, Y, k, Z, aa, ab, ac, x, y, r, z, ad int32
	var ae, af, ag, ah, ai, aj, s, ak, al, t, A, B, l, b, u, am int32
	var C, i, D, d, an, ao, E, F, ap, aq, G, H, n, ar, I, e int32
	var v, as, at, o, p, au, J, av, aw, K, g, h, f, ax, L, N int32
	var O, ay, az, w, aA, P, aB, aC, Q, R, S, T, aD, aE, aF, aG int32
	var aH, aI, q, aJ, aK, aL int32
	j = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	x = l0
	y = l1
	r = j
	z = j
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	s = j
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	l = x
	b = y
	u = z
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	i = l
	D = j
	d = r
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	o = i
	p = b
l:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(s == J) != 0 {
		goto m
	}
	K = d
n:
	g = o
	h = p
	f = K
a:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	L = g
	N = h
	O = f
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	w = L
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = Z
	y = aa
	r = ac
	z = ab
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = T
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	m.StepsLeft = c
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	s = aj
	goto f
g:
	al = m.G0
	t = al - 16
	m.G0 = t
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A+72)))
	l = base.B2i32(B == 0)
	b = B
	u = t
	goto h
i:
	if l != 0 {
		L = l
		N = b
		O = r
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	i = C
	D = base.B2i32(C == 32)
	d = 2
	goto j
k:
	if D != 0 {
		g = i
		h = b
		f = d
		goto a
	}
	ao = base.B2i32(i == 64)
	if i == 64 {
		g = ao
		h = b
		f = d
		goto a
	}
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(b+E)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = *(*int32)(unsafe.Add(a, uint32(F+E)))
	G = ap + aq<<2
	H = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if uint32(H) < uint32(G) {
		goto v
	}
w:
	e = 0
x:
	if e == 0 {
		g = e
		h = b
		f = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if v == 0 {
		g = e
		h = b
		f = d
		goto a
	}
	if v&3 != 0 {
		g = e
		h = b
		f = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if as&127007 != 28698 {
		g = e
		h = b
		f = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = e
	p = at
	goto l
v:
	n = H
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ar != 0 {
		e = n
		goto x
	}
	I = n + 28
	if uint32(I) < uint32(G) {
		n = I
		goto y
	}
	goto w
m:
	m.StepsLeft = c - 1
	av = Fn8832(m, p, o)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		Q = o
		R = p
		S = d
		T = 0
		goto b
	}
	K = av
	goto n
o:
	m.G0 = u + 16
	m.StepsLeft = c
	return f
q:
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	w = az
	goto r
s:
	m.StepsLeft = c - 1
	Fn3986(m, w, 16888368, 0)
	a = m.M
	c = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		Q = w
		R = N
		S = O
		T = P
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, J, K, L, N, O, q, P, Q, r, s, R, S, T, U, V int32
	var W, X, e, Y, Z, l, t, u, d, n, v, aa, ab, c, w, ac int32
	var x, ad, y, f, ae, z, af, ag, ah, ai, aj, ak, al, g, am, an int32
	var ao, ap, aq, ar, as, at, A, au, av, B, aw, ax, ay, az, aA, aB int32
	var C, aC, aD, aE, aF, aG, D, aH, o, aI, E, aJ, aK, h, aL, F int32
	var aM, aN, G, aO, aP, i, aQ, aR, aS, H, aT, aU, aV, j, k, aW int32
	var aX, aY, aZ, a0, a1, I, a2, a3, a4 int32
	p = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	r = l0
	s = l1
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	e = p
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	d = r
	n = s
	v = p
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	f = d
k:
	ae = m.G1
	z = 0
	if base.B2i32(ae == z)|base.B2i32(e == z) != 0 {
		goto l
	}
	o = f
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	E = o
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	h = E
q:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	G = h
u:
	aO = m.G1
	if aO == 0 {
		goto v
	}
	i = G
w:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	aS = m.G1
	if aS == 0 {
		goto z
	}
	H = i
A:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = P
	s = Q
	goto e
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = k
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	m.StepsLeft = b
	return 0
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	e = X
	goto g
h:
	Z = m.G0
	l = Z - 16
	m.G0 = l
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(t+72)))
	d = u
	n = l
	v = base.B2i32(u == 0)
	goto i
j:
	if v != 0 {
		E = d
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ab&16 == 0 {
		G = d
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if c == 10 {
		H = c
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if w&127007 == 28698 {
		y = c
		goto E
	}
b:
	if w&8192 != 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+20)))
	x = ac
G:
	ad = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = ad
E:
	f = y
	goto k
F:
	x = c + 12
	goto G
l:
	af = m.G1
	if af == 2 {
		goto H
	}
	g = f
I:
	am = m.G1
	an = m.G1
	if an == 2 {
		goto J
	}
	A = 0
K:
	if base.B2i32(am == 0)|base.B2i32(A == 0) != 0 {
		goto L
	}
	B = g
M:
	aw = m.G1
	if aw == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aH = m.G1
	if aH == 1 {
		j = f
		k = 0
		goto a
	}
	o = D
	goto m
H:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	g = al
	goto I
O:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + C
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + C
	D = 0
	goto c
J:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	A = at
	goto K
L:
	m.StepsLeft = b - 1
	au = Fn5655(m, g)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto O
	}
	B = au
	goto M
N:
	D = B
	goto c
n:
	m.G0 = n + 16
	m.StepsLeft = b
	return o
p:
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	h = aK
	goto q
r:
	m.StepsLeft = b - 1
	Fn3986(m, h, 16888368, 0)
	a = m.M
	b = m.StepsLeft
	F = 1
	aM = m.G1
	if aM == F {
		j = h
		k = F
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	i = aP
	goto w
x:
	m.StepsLeft = b - 1
	Fn3986(m, i, 16789631, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		j = i
		k = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn4006(m, 16882415, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		j = H
		k = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ap, aq, ar, as, at, c, au, av, aw, ax, ay, az, aA, aB, aC int32
	var e, x, h, U, p, q, y, j, k, aD, aE, aF, aG, aH, aI, aJ int32
	var z, aK, n, aL, r, V, W, i, s, f, l, aM, aN, X, A, t int32
	var B, Y, Z, aO, o, u, v, aP, aa, aQ, aR, C, aS, w, D, E int32
	var F, aT, G, H, I, J, K, L, aU, N, O, P, Q, R, S, aV int32
	var ab, aW, aX, aY, aZ, a0, a1, a2, ac, a3, a4, a5, a6, a7, a8, a9 int32
	var ad, ba, bb, T, bc, ae, af, bd, be, bf, bg, bh, bi, bj, bk, ag int32
	var bl, bm, bn, bo, bp, ah, bq, br, ai, aj, ak, al, am, an, ao, bs int32
	var bt, bu, bv, bw, bx, d, by, bz, bA int32
	_ = bd
	g = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	e = l0
	x = l1
	h = l2
	U = g
	p = g
	q = g
	y = g
	j = g
	k = g
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	z = g
g:
	aK = m.G1
	if aK != 0 {
		goto h
	}
	n = base.B2i32(h == 0)
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	i = n
	s = p
	f = q
	l = y
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	o = s
	u = j
	v = k
m:
	aP = m.G1
	aa = 0
	if base.B2i32(aP == aa)|base.B2i32(z == aa) != 0 {
		goto n
	}
	C = i
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
q:
	w = C
	D = o
	E = u
	F = v
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
t:
	G = w
	H = D
	I = f
	J = l
	K = E
	L = F
a:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	N = G
	O = H
	P = I
	Q = J
	R = K
	S = L
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(z == 1) != 0 {
		goto v
	}
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 36
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = au
	x = aC
	h = av
	U = aw
	p = ax
	q = ay
	y = az
	j = aA
	k = aB
	goto e
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ao
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 36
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
	z = aJ
	goto g
h:
	n = U
	goto i
j:
	if n != 0 {
		G = n
		H = p
		I = q
		J = y
		K = j
		L = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(r^-1) < uint32(h) {
		N = n
		O = p
		P = q
		Q = r
		R = j
		S = k
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	W = h + r
	i = V
	s = base.B2i32(uint32(V) < uint32(W))
	f = W
	l = r
	goto k
l:
	if s == 0 {
		goto y
	}
	X = 1
	if uint32(i) <= uint32(X) {
		goto z
	}
	A = i
A:
	if 2 <= uint32(f) {
		goto B
	}
	Y = A
C:
	Z = e + 8
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = Y
	u = aO
	v = Z
	goto m
y:
	aN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = aN
	D = s
	E = j
	F = k
	goto r
z:
	A = X
	goto A
B:
	t = A
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t < 0 {
		N = i
		O = t
		P = f
		Q = l
		R = j
		S = k
		goto b
	}
	B = t << 1
	if uint32(B) < uint32(f) {
		t = B
		goto D
	}
	Y = B
	goto C
n:
	m.StepsLeft = b - 1
	aQ = Fn4603(m, u, o, i)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ai = i
		aj = o
		ak = f
		al = l
		am = u
		an = v
		ao = 0
		goto c
	}
	C = aQ
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = o
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if h == 0 {
		G = w
		H = D
		I = f
		J = l
		K = E
		L = F
		goto a
	}
	base.MemoryFill(m, w+l, x, h)
	goto t
u:
	m.StepsLeft = b
	return
v:
	ab = 0
	aW = m.G1
	if aW == 2 {
		goto E
	}
	ac = ab
F:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	ad = ab
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	T = ac
J:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(ad == ae) != 0 {
		goto K
	}
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
N:
	ah = 1
	bq = m.G1
	if bq == ah {
		ai = N
		aj = O
		ak = P
		al = Q
		am = R
		an = S
		ao = ah
		goto c
	}
	goto w
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ac = a2
	goto F
O:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ag
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = T
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + ag
	goto N
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ad = a9
	goto H
I:
	bb = *(*int32)(unsafe.Add(a, _consts[86]))
	T = bb
	goto J
K:
	af = 1
	m.StepsLeft = b - 1
	bd = Fn9807(m, 17001842, 33, af, T)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == af {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ap, aq, ar, as, at, c, au, av, aw, ax, ay, az, aA, aB, aC int32
	var e, x, h, U, p, q, y, j, k, aD, aE, aF, aG, aH, aI, aJ int32
	var z, aK, n, aL, r, V, W, i, s, f, l, aM, aN, X, A, t int32
	var B, Y, Z, aO, o, u, v, aP, aa, aQ, aR, C, aS, w, D, E int32
	var F, aT, G, H, I, J, K, L, aU, N, O, P, Q, R, S, aV int32
	var ab, aW, aX, aY, aZ, a0, a1, a2, ac, a3, a4, a5, a6, a7, a8, a9 int32
	var ad, ba, bb, T, bc, ae, af, bd, be, bf, bg, bh, bi, bj, bk, ag int32
	var bl, bm, bn, bo, bp, ah, bq, br, ai, aj, ak, al, am, an, ao, bs int32
	var bt, bu, bv, bw, bx, d, by, bz, bA int32
	_ = bd
	g = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	e = l0
	x = l1
	h = l2
	U = g
	p = g
	q = g
	y = g
	j = g
	k = g
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	z = g
g:
	aK = m.G1
	if aK != 0 {
		goto h
	}
	n = base.B2i32(h == 0)
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	i = n
	s = p
	f = q
	l = y
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	o = s
	u = j
	v = k
m:
	aP = m.G1
	aa = 0
	if base.B2i32(aP == aa)|base.B2i32(z == aa) != 0 {
		goto n
	}
	C = i
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
q:
	w = C
	D = o
	E = u
	F = v
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
t:
	G = w
	H = D
	I = f
	J = l
	K = E
	L = F
a:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	N = G
	O = H
	P = I
	Q = J
	R = K
	S = L
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(z == 1) != 0 {
		goto v
	}
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 36
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = au
	x = aC
	h = av
	U = aw
	p = ax
	q = ay
	y = az
	j = aA
	k = aB
	goto e
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ao
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 36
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
	z = aJ
	goto g
h:
	n = U
	goto i
j:
	if n != 0 {
		G = n
		H = p
		I = q
		J = y
		K = j
		L = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(r^-1) < uint32(h) {
		N = n
		O = p
		P = q
		Q = r
		R = j
		S = k
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	W = h + r
	i = V
	s = base.B2i32(uint32(V) < uint32(W))
	f = W
	l = r
	goto k
l:
	if s == 0 {
		goto y
	}
	X = 1
	if uint32(i) <= uint32(X) {
		goto z
	}
	A = i
A:
	if 2 <= uint32(f) {
		goto B
	}
	Y = A
C:
	Z = e + 8
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = Y
	u = aO
	v = Z
	goto m
y:
	aN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = aN
	D = s
	E = j
	F = k
	goto r
z:
	A = X
	goto A
B:
	t = A
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t < 0 {
		N = i
		O = t
		P = f
		Q = l
		R = j
		S = k
		goto b
	}
	B = t << 1
	if uint32(B) < uint32(f) {
		t = B
		goto D
	}
	Y = B
	goto C
n:
	m.StepsLeft = b - 1
	aQ = Fn4603(m, u, o, i)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ai = i
		aj = o
		ak = f
		al = l
		am = u
		an = v
		ao = 0
		goto c
	}
	C = aQ
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = o
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if h == 0 {
		G = w
		H = D
		I = f
		J = l
		K = E
		L = F
		goto a
	}
	base.MemoryCopy(m, w+l, x, h)
	goto t
u:
	m.StepsLeft = b
	return
v:
	ab = 0
	aW = m.G1
	if aW == 2 {
		goto E
	}
	ac = ab
F:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	ad = ab
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	T = ac
J:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(ad == ae) != 0 {
		goto K
	}
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
N:
	ah = 1
	bq = m.G1
	if bq == ah {
		ai = N
		aj = O
		ak = P
		al = Q
		am = R
		an = S
		ao = ah
		goto c
	}
	goto w
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ac = a2
	goto F
O:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ag
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = T
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + ag
	goto N
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ad = a9
	goto H
I:
	bb = *(*int32)(unsafe.Add(a, _consts[86]))
	T = bb
	goto J
K:
	af = 1
	m.StepsLeft = b - 1
	bd = Fn9807(m, 17001842, 33, af, T)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == af {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var e, C, D, E, F, G, c, H, I, J, K, L, N, O, P, Q int32
	var R, S, h, j, k, l, n, o, u, p, q, r, s, T, U, V int32
	var W, X, Y, Z, v, aa, w, f, x, ab, ac, t, y, z, i, ad int32
	var A, ae, af, B, b, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	var ar, as, at int64
	e = 0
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
	u = e
	p = e
	q = e
	r = e
	s = e
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	v = e
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	f = u
	x = e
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
	B = f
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
	o = Q
	u = R
	p = P
	q = O
	r = N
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 44
	m.StepsLeft = g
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
	f = w
	x = base.B2i32(w == 0)
	goto g
h:
	if x != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	t = *(*int32)(unsafe.Add(a, uint32(f+8)))
	y = ac - t
	z = f + t
	i = (-12 - z) & 3
	if uint32(y) < uint32(i) {
		goto a
	}
	if !(uint32(y-i) < 48) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = i + t + 48
		b = i + (z + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = g - 1
	ae = Fn9175(m, h, 48, 4)
	a = m.M
	g = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto n
	}
	B = ae
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(s)
	ah = 11
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	ar = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	m.StepsLeft = g
	return b
}
func Fn9272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	var ar, as, at int64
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
	if !(uint32(y-i) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = i + t + 48
		b = i + (z + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ae = Fn9175(m, h, 48, 4)
	a = m.M
	f = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto n
	}
	B = ae
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(s)
	ah = 95
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	m.StepsLeft = f
	return b
}
func Fn9469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, P, Q, R, S, T, l, U, V, W, X, b, g, d, x, Y int32
	var Z, aa, ab, ac, ad, ae, r, af, ag, ah, y, ai, aj, e, z, ak int32
	var al, f, am, an, ao, A, ap, B, C, n, h, D, E, aq, F, ar int32
	var as, at, G, o, au, av, i, s, aw, ax, H, j, k, ay, az, aA int32
	var t, u, v, w, aB, I, aC, J, K, L, N, O, aD, aE, aF, aG int32
	var aH, aI, p, aJ, aK, aL int32
	q = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	b = l0
	g = l1
	d = l2
	x = q
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	r = q
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	e = x
	z = q
j:
	ak = m.G1
	al = m.G1
	if al != 0 {
		goto k
	}
	switch e {
	case 0:
		goto l
	default:
		j = d
		k = e
	case 8:
		goto m
	case 9:
		goto n
	}
b:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	t = b
	u = g
	v = j
	w = k
p:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
a:
	m.StepsLeft = c
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = U
	g = V
	d = W
	x = X
	goto f
d:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = O
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = N
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	m.StepsLeft = c
	return
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto h
i:
	if d != 0 {
		goto r
	}
s:
	ah = *(*int32)(unsafe.Add(a, uint32(b+320)))
	y = ah << 3
	ai = *(*int32)(unsafe.Add(a, uint32(b+316)))
	aj = *(*int32)(unsafe.Add(a, uint32(y+ai)))
	e = aj - 16
	z = y
	goto j
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if ag == 54 {
		goto a
	}
	goto s
c:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	H = i
u:
	j = H
	k = s
	goto b
k:
	n = d
	h = e
	D = z
v:
	if D != 0 {
		goto w
	}
	E = 1
x:
	if E != 0 {
		goto y
	}
	o = n
z:
	au = m.G1
	if au == 0 {
		goto A
	}
	i = o
	s = h
	goto c
n:
	ap = base.B2i32(d == 0)
	if d == 0 {
		j = ap
		k = e
		goto b
	}
	B = b + 196
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	n = C
	h = B
	D = base.B2i32(C != 15)
	goto v
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b+196)))
	A = ao - 3
	switch A {
	case 0, 8:
		goto a
	default:
		j = A
		k = e
		goto b
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(b+196)))
	am = base.B2i32(17 < uint32(f))
	if 17 < uint32(f) {
		i = f
		s = am
		goto c
	}
	an = base.B2i32(int32(1)<<(uint(f)%32)&165896 == 0)
	if int32(1)<<(uint(f)%32)&165896 == 0 {
		i = f
		s = an
		goto c
	}
	goto a
w:
	E = ak
	goto x
y:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(r == F) != 0 {
		goto B
	}
C:
	as = m.G1
	if as != 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	G = at
E:
	o = G
	goto z
B:
	m.StepsLeft = c - 1
	Fn9364(m, b)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		J = b
		K = g
		L = n
		N = h
		O = 0
		goto d
	}
	goto C
D:
	G = n
	goto E
A:
	av = base.B2i32(o == 17)
	if o == 17 {
		goto a
	}
	j = av
	k = h
	goto b
t:
	ax = base.B2i32(i == 54)
	if i == 54 {
		goto a
	}
	H = ax
	goto u
o:
	az = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+12)))
	t = b + 276
	u = aA
	v = b + 4
	w = az
	goto p
q:
	m.StepsLeft = c - 1
	Fn9220(m, v, t, w, u, 299)
	a = m.M
	c = m.StepsLeft
	I = 1
	aC = m.G1
	if aC == I {
		J = t
		K = u
		L = v
		N = w
		O = I
		goto d
	}
	goto a
	goto a
}
func Fn9513(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var b, j, F, G, H, s, I, t, u, ao, ap, aq, ar, as, at, au int32
	var v, av, aw, ax, w, J, K, ay, x, g, h, k, y, az, aA, aB int32
	var l, n, o, aC, L, aD, aE, aF, aG, aH, p, aI, aJ, aK, aL, q int32
	var z, A, B, aM, aN, aO, aP, aQ, aR, aS, aT, N, O, aU, aV, P int32
	var aW, aX, aY, aZ, a0, a1, a2, r, a3, a4, a5, Q, a6, C, a7, i int32
	var R, S, a8, D, a9, ba, E, bb, T, bc, bd, U, V, W, X, Y int32
	var Z, be, bf, bg, bh, bi, bj, d, bk, bl, bm int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	b = l0
	j = l1
	F = f
	G = f
	H = f
	s = f
	I = f
	t = f
	u = f
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	v = f
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	x = j
	g = F
	h = G
	k = H
	y = I
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	l = x
	n = t
	o = u
k:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(v == L) != 0 {
		goto l
	}
	C = l
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
o:
	i = C
	R = n
	S = o
p:
	a8 = m.G1
	if a8 != 0 {
		goto q
	}
	D = base.B2i32(i == 0)
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	E = g
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(v == 1) != 0 {
		goto u
	}
a:
	bd = m.G1
	if bd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 36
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
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = af
	j = an
	F = ah
	G = ai
	H = aj
	s = ag
	I = ak
	t = al
	u = am
	goto e
b:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = Z
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 36
	m.StepsLeft = e
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	v = au
	goto g
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	w = aw + ax
	J = *(*int32)(unsafe.Add(a, uint32(j+4)))
	K = b + 32
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	x = base.B2i32(w != ay)
	g = w
	h = w + J
	k = J
	y = K
	goto i
j:
	if x != 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if h == aA {
		aB = *(*int32)(unsafe.Add(a, uint32(b+40)))
		i = aB
		R = t
		S = u
		goto p
	}
w:
	l = b + 4
	n = b + 40
	o = b + 364
	goto k
l:
	aD = m.G1
	if aD == 2 {
		goto x
	}
	q = l
	z = o
	A = g
	B = k
y:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto z
	}
	N = 0
A:
	if base.B2i32(aM == 0)|base.B2i32(N == 0) != 0 {
		goto B
	}
	P = q
C:
	aW = m.G1
	if aW == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		U = l
		V = g
		W = h
		X = n
		Y = o
		Z = 0
		goto b
	}
	C = Q
	goto m
x:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aI
	z = aJ
	A = aK
	B = aL
	goto y
E:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = O
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	Q = 0
	goto c
z:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	N = aT
	goto A
B:
	O = 0
	m.StepsLeft = e - 1
	aU = Fn9214(m, q, z, A, B, O)
	a = m.M
	e = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto E
	}
	P = aU
	goto C
D:
	Q = P
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(b+36))) = h
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	goto o
q:
	D = h
	goto r
s:
	if D != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+172)))
	E = g - ba
	goto t
u:
	m.StepsLeft = e - 1
	Fn9357(m, b, i, E, k, s)
	a = m.M
	e = m.StepsLeft
	T = 1
	bc = m.G1
	if bc == T {
		U = i
		V = E
		W = D
		X = R
		Y = S
		Z = T
		goto b
	}
	goto a
v:
	m.StepsLeft = e
	return i
}
