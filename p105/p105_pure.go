package p105

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p95"
	"math"
	"unsafe"
)

func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bs, bt, bu, bv, bw, t, bx, by, bz, bA, bB, bC, n, o, q int32
	var aJ, aK, aj, bD, bE, bF, bG, bH, bI, bJ, f, bK, bL, aL, J, u int32
	var bM, aM, aN, bN, aO, bO, aP, ak, aQ, bP, bQ, aR, al, e, bR, bS int32
	var am, aS, bT, aT, bU, bV, aU, bW, D, bX, aV, an, bY, bZ, b0, b1 int32
	var b2, v, b3, b4, b5, b6, b7, b8, K, ao, ap, aq, ar, aW, b9, ca int32
	var cb, cc, cd, ce, cf, aX, cg, ch, as, ci, aY, cj, ck, aZ, cl, cm int32
	var cn, co, cp, cq, cr, w, cs, ct, cu, a0, cv, at, cw, d, c, cx int32
	var a1, au, cy, a2, a3, a4, cz, L, N, cA, cB, cC, cD, cE, cF, O int32
	var cG, cH, cI, cJ, P, av, aw, ax, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var a5, a6, cS, cT, a7, cU, cV, cW, cX, cY, cZ, c0, Q, c1, c2, c3 int32
	var a8, a9, c4, R, c5, c6, S, c7, c8, c9, ba, bb, E, da, db, r int32
	var bc, dc, dd, de, T, df, dg, dh, U, di, dj, bd, x, ay, dk, dl int32
	var dm, V, dn, do, dp, p, dq, dr, ds, W, dt, du, dv, X, dw, be int32
	var az, dx, Y, y, dy, bf, aA, dz, dA, dB, Z, dC, dD, dE, aa, dF int32
	var dG, bg, z, aB, dH, dI, dJ, ab, dK, dL, dM, s, dN, dO, dP, ac int32
	var dQ, dR, dS, ad, dT, bh, bi, F, G, A, H, dU, I, ae, af, ag int32
	var ah, dV, bj, dW, dX, dY, dZ, d0, aC, d1, d2, d3, ai, aD, aE, d4 int32
	var d5, d6, d7, d8, d9, ea, aF, eb, bk, ec, ed, aG, ee, bl, ef, eg int32
	var bm, bn, eh, ei, ej, ek, el, em, aH, en, eo, ep, eq, er, bo, bp int32
	var aI, bq, br, es, et, eu, ev, g, h, i, j, k, l, ew, ex, ey int32
	var ez, eA, eB, B, eC, eD, eE int32
	_ = et
	C = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	n = l0
	o = l1
	q = l2
	aJ = C
	aK = C
	aj = C
j:
	bD = m.G1
	if bD == 2 {
		goto k
	}
	f = C
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	J = aJ
	u = aK
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	aR = C
	al = J
	e = aj
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	D = al
r:
	bX = m.G1
	aV = 0
	if base.B2i32(bX == aV)|base.B2i32(f == aV) != 0 {
		goto s
	}
	at = q
t:
	cw = m.G1
	if cw == 0 {
		F = n
		G = o
		A = at
		H = D
		goto b
	}
	d = at
	c = D
u:
	cx = m.G1
	if cx == 0 {
		goto v
	}
	au = n
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	L = au
	N = o
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	R = L
A:
	c5 = m.G1
	if c5 == 0 {
		goto B
	}
	S = N
C:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	ba = R
E:
	bb = S
	E = ba
F:
	da = m.G1
	db = m.G1
	if db != 0 {
		goto G
	}
	r = base.B2i32(0 <= E)
H:
	if r != 0 {
		goto I
	}
	bc = 1
J:
	if bc != 0 {
		goto K
	}
	Y = E
	y = r
L:
	dy = m.G1
	if dy == 0 {
		goto M
	}
	aA = Y
N:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 9) != 0 {
		goto O
	}
	Z = aA
P:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 10) != 0 {
		goto Q
	}
	aa = Z
R:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	bg = aa
T:
	z = bg
	aB = y
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 11) != 0 {
		goto V
	}
	ab = aB
W:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 12) != 0 {
		goto X
	}
	s = z
Y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 13) != 0 {
		goto Z
	}
	ac = ab
aa:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 14) != 0 {
		goto ab
	}
	ad = ac
ac:
	dT = m.G1
	if dT == 0 {
		goto ad
	}
	bi = ad
ae:
	F = s
	G = bi
	A = d
	H = c
b:
	dU = m.G1
	if dU == 0 {
		goto af
	}
	I = F
	ae = G
	af = A
	ag = H
	ah = e
c:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 15) != 0 {
		goto ag
	}
ah:
	er = m.G1
	if er == 0 {
		goto ai
	}
	bo = I
	bp = ae
	aI = af
	bq = ag
	br = ah
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 16) != 0 {
		goto aj
	}
e:
	ev = m.G1
	if ev == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	n = bx
	o = by
	q = bz
	aJ = bA
	aK = bC
	aj = bB
	goto j
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = l
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = u
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 24
	m.StepsLeft = b
	return 0
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto l
m:
	bL = m.G0
	aL = bL - 16
	m.G0 = aL
	J = base.B2i32(n <= 0)
	u = aL
	goto n
o:
	if J != 0 {
		I = n
		ae = o
		af = q
		ag = J
		ah = aj
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = 3
	if n != 1 {
		goto ak
	}
	aO = aN
al:
	bO = m.G0
	aP = 16
	ak = bO - aP
	m.G0 = ak
	m.StepsLeft = b - 1
	aQ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aQ
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	bQ = Fn10781(m, bP)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + aP
	aR = base.B2i32(bQ != 0)
	al = aM
	e = aO
	goto p
ak:
	if n != 2 {
		I = n
		ae = o
		af = q
		ag = aM
		ah = aN
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aO = bN
	goto al
q:
	if aR != 0 {
		d = q
		c = al
		goto u
	}
	bS = m.G0
	am = bS - 16
	m.G0 = am
	m.StepsLeft = b - 1
	aS = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aS
	bT = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn10805(m, bT)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto am
	}
	aU = 0
an:
	m.G0 = am + 16
	m.StepsLeft = b - 1
	bW = Fn9954(m, aU)
	a = m.M
	b = m.StepsLeft
	D = bW
	goto r
am:
	bU = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+32)))
	aU = bV
	goto an
s:
	an = 0
	bY = m.G1
	if bY == 2 {
		goto ao
	}
	K = q
	ao = D
	ap = n
	aq = o
	ar = an
	aW = an
ap:
	b9 = m.G1
	if b9 == 2 {
		goto aq
	}
	aX = an
ar:
	cg = m.G1
	if cg == 0 {
		goto as
	}
	as = aW
at:
	ci = m.G1
	aY = 0
	if base.B2i32(ci == aY)|base.B2i32(aX == aY) != 0 {
		goto au
	}
	aZ = K
av:
	cl = m.G1
	if cl == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		g = n
		h = o
		i = q
		j = D
		k = e
		l = 0
		goto a
	}
	at = a0
	goto t
ao:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 24
	b2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	K = b3
	ao = b4
	ap = b5
	aq = b6
	ar = b7
	aW = b8
	goto ap
ax:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = as
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	a0 = 0
	goto f
aq:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aX = cf
	goto ar
as:
	m.StepsLeft = b - 1
	ch = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	as = ch
	goto at
au:
	m.StepsLeft = b - 1
	cj = Fn4870(m, K, ao, ap, aq, ar, as)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ax
	}
	aZ = cj
	goto av
aw:
	a0 = aZ
	goto f
v:
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a1
	au = base.B2i32(e&a1 == 0)
	goto w
x:
	if au != 0 {
		cz = *(*int32)(unsafe.Add(a, _consts[0]))
		L = cz
		N = u + 12
		goto y
	}
	a2 = e >> 1
	a3 = 0
	a4 = base.B2i32(a3 < a2)
	bb = a4
	E = a4 - base.B2i32(a2 < a3)
	goto F
z:
	cB = m.G1
	if cB == 2 {
		goto ay
	}
	P = e
	av = L
	aw = 1
	ax = N
az:
	cK = m.G1
	cL = m.G1
	if cL == 2 {
		goto aA
	}
	a5 = 0
aB:
	if base.B2i32(cK == 0)|base.B2i32(a5 == 0) != 0 {
		goto aC
	}
	a7 = P
aD:
	cU = m.G1
	if cU == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = 1
	c4 = m.G1
	if c4 == a9 {
		g = L
		h = N
		i = d
		j = c
		k = e
		l = a9
		goto a
	}
	R = a8
	goto A
ay:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	cH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cG
	av = cH
	aw = cI
	ax = cJ
	goto az
aF:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a8 = 0
	goto g
aA:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a5 = cR
	goto aB
aC:
	a6 = 1
	m.StepsLeft = b - 1
	cS = Fn10867(m, P, av, aw, ax, a6)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a6 {
		goto aF
	}
	a7 = cS
	goto aD
aE:
	a8 = a7
	goto g
B:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	S = c6
	goto C
D:
	m.StepsLeft = b - 1
	c8 = Fn4189(m, R, e, S)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = R
		h = S
		i = d
		j = c
		k = e
		l = 2
		goto a
	}
	ba = c8
	goto E
G:
	r = bb
	goto H
I:
	bc = da
	goto J
K:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 3) != 0 {
		goto aG
	}
	T = E
aH:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 4) != 0 {
		goto aI
	}
	U = T
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	bd = U
aL:
	x = bd
	ay = r
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 5) != 0 {
		goto aN
	}
	V = ay
aO:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 6) != 0 {
		goto aP
	}
	p = x
aQ:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 7) != 0 {
		goto aR
	}
	W = V
aS:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 8) != 0 {
		goto aT
	}
	X = W
aU:
	dw = m.G1
	if dw == 0 {
		goto aV
	}
	az = X
aW:
	dx = m.G1
	if dx == 0 {
		F = p
		G = az
		A = d
		H = c
		goto b
	}
	Y = p
	y = az
	goto L
aG:
	m.StepsLeft = b - 1
	dd = Fn412(m, d, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = E
		h = r
		i = d
		j = c
		k = e
		l = 3
		goto a
	}
	T = dd
	goto aH
aI:
	m.StepsLeft = b - 1
	dg = Fn4189(m, T, d, c)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = T
		h = r
		i = d
		j = c
		k = e
		l = 4
		goto a
	}
	U = dg
	goto aJ
aK:
	dj = base.B2i32(U < 0)
	if U < 0 {
		F = dj
		G = r
		A = d
		H = c
		goto b
	}
	bd = d
	goto aL
aN:
	m.StepsLeft = b - 1
	dl = Fn11033(m, x)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = x
		h = ay
		i = d
		j = c
		k = e
		l = 5
		goto a
	}
	V = dl
	goto aO
aP:
	m.StepsLeft = b - 1
	do = Fn398(m, x, e)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = x
		h = V
		i = d
		j = c
		k = e
		l = 6
		goto a
	}
	p = do
	goto aQ
aR:
	m.StepsLeft = b - 1
	dr = Fn412(m, p, c)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		g = p
		h = V
		i = d
		j = c
		k = e
		l = 7
		goto a
	}
	W = dr
	goto aS
aT:
	m.StepsLeft = b - 1
	du = Fn4189(m, W, p, c)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = p
		h = W
		i = d
		j = c
		k = e
		l = 8
		goto a
	}
	X = du
	goto aU
aV:
	be = base.B2i32(0 <= X)
	if 0 <= X {
		x = p
		ay = be
		goto aM
	}
	az = be
	goto aW
M:
	bf = base.B2i32(Y == 0)
	if Y == 0 {
		bo = bf
		bp = y
		aI = d
		bq = c
		br = e
		goto d
	}
	aA = bf
	goto N
O:
	m.StepsLeft = b - 1
	dA = Fn412(m, d, c)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = aA
		h = y
		i = d
		j = c
		k = e
		l = 9
		goto a
	}
	Z = dA
	goto P
Q:
	m.StepsLeft = b - 1
	dD = Fn4189(m, Z, d, c)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		g = Z
		h = y
		i = d
		j = c
		k = e
		l = 10
		goto a
	}
	aa = dD
	goto R
S:
	dG = base.B2i32(0 < aa)
	if 0 < aa {
		F = dG
		G = y
		A = d
		H = c
		goto b
	}
	bg = d
	goto T
V:
	m.StepsLeft = b - 1
	dI = Fn11033(m, z)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		g = z
		h = aB
		i = d
		j = c
		k = e
		l = 11
		goto a
	}
	ab = dI
	goto W
X:
	m.StepsLeft = b - 1
	dL = Fn398(m, z, e)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = z
		h = ab
		i = d
		j = c
		k = e
		l = 12
		goto a
	}
	s = dL
	goto Y
Z:
	m.StepsLeft = b - 1
	dO = Fn412(m, s, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = s
		h = ab
		i = d
		j = c
		k = e
		l = 13
		goto a
	}
	ac = dO
	goto aa
ab:
	m.StepsLeft = b - 1
	dR = Fn4189(m, ac, s, c)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		g = s
		h = ac
		i = d
		j = c
		k = e
		l = 14
		goto a
	}
	ad = dR
	goto ac
ad:
	bh = base.B2i32(ad <= 0)
	if ad <= 0 {
		z = s
		aB = bh
		goto U
	}
	bi = bh
	goto ae
af:
	m.G0 = u + 16
	m.StepsLeft = b
	return A
ag:
	bj = 2
	dW = m.G1
	if dW == bj {
		goto aX
	}
	ai = I
	aD = 1
	aE = bj
aY:
	d4 = m.G1
	if d4 == 2 {
		goto aZ
	}
	aF = 0
a0:
	eb = m.G1
	bk = 0
	if base.B2i32(eb == bk)|base.B2i32(aF == bk) != 0 {
		goto a1
	}
	aG = ai
a2:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aF == 1) != 0 {
		goto a3
	}
a4:
	eg = m.G1
	if eg == 0 {
		goto a5
	}
a6:
	eq = m.G1
	if eq == 1 {
		g = I
		h = ae
		i = af
		j = ag
		k = ah
		l = 15
		goto a
	}
	goto ah
aX:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ai = d1
	aD = d2
	aE = d3
	goto aY
h:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bn
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	goto a6
aZ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aF = ea
	goto a0
a1:
	m.StepsLeft = b - 1
	ec = Fn10800(m, ai, aD, aE)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bm = ai
		bn = 0
		goto h
	}
	aG = ec
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5210(m, aG)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ef = m.G1
	if ef == bl {
		bm = aG
		bn = bl
		goto h
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	et = Fn11033(m, aI)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = bo
		h = bp
		i = aI
		j = bq
		k = br
		l = 16
		goto a
	}
	goto e
	goto e
}
func Fn494(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, a9, ba, bb, bc, bd, h, be, bf, bg, bh, bi, bj, bk, J, b int32
	var ao, ap, w, aq, X, bl, bm, bn, bo, bp, bq, br, g, bs, bt, ar int32
	var as, K, x, d, bu, L, bv, bw, at, bx, y, t, e, by, au, bz int32
	var bA, Y, av, bB, f, aw, bC, ax, ay, az, aA, bD, bE, Z, aa, bF int32
	var aB, aC, aD, aE, bG, bH, ab, aF, aG, aH, aI, aJ, aK, bI, aL, aM int32
	var aN, aO, aP, aQ, ac, i, bJ, bK, ad, z, bL, N, bM, ae, bN, bO int32
	var aR, bP, bQ, aS, aT, A, B, bR, O, bS, bT, aU, bU, bV, aV, bW int32
	var bX, aW, aX, C, r, bY, P, bZ, af, ag, b0, b1, b2, b3, aY, Q int32
	var ah, b4, ai, aj, R, ak, b5, b6, b7, b8, aZ, al, D, u, b9, S int32
	var ca, a0, cb, cc, a1, cd, ce, a2, a3, T, E, cf, U, cg, V, ch int32
	var a4, ci, cj, a5, ck, cl, a6, a7, F, v, cm, am, cn, co, cp, cq int32
	var cr, a8, an, cs, ct, cu, cv, j, k, l, n, o, cw, cx, cy, cz int32
	var cA, cB, p, cC, cD, cE int32
	var cF, G, cG, W, H, I, q float64
	s = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	J = l0
	b = l1
	ao = s
	ap = s
	w = s
	aq = s
	X = s
	G = float64(0)
f:
	bl = m.G1
	if bl == 2 {
		goto g
	}
	g = s
h:
	bs = m.G1
	if bs == 0 {
		goto i
	}
	K = ao
	x = ap
	d = aq
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	L = K
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	y = L
	t = x
	e = X
n:
	by = m.G1
	au = 0
	if base.B2i32(by == au)|base.B2i32(g == au) != 0 {
		goto o
	}
	W = G
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	aM = y
	aN = w
	aO = e
r:
	aP = aM
	aQ = t
	ac = aN
	i = aO
	H = W
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	ad = aP
	z = aQ
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	N = ad
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	aR = z
y:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	aT = N
A:
	A = aT
	B = aR
B:
	bR = m.G1
	if bR != 0 {
		goto C
	}
	O = base.B2i32(A < 213447717)
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
F:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	aV = B
H:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	aX = A
J:
	C = aX
	r = aV
K:
	bY = m.G1
	if bY == 0 {
		goto L
	}
	P = O
M:
	bZ = m.G1
	if bZ == 0 {
		goto N
	}
	ag = P
O:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
Q:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
	aY = C
S:
	Q = aY
	ah = ag
c:
	b4 = m.G1
	if b4 == 0 {
		goto T
	}
	ai = Q
	aj = r
	R = ah
	ak = i
	I = H
U:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
W:
	b7 = m.G1
	if b7 == 0 {
		goto X
	}
	al = ai
	D = aj
	u = ak
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	S = al
aa:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
	a1 = D
ac:
	cd = m.G1
	if cd == 0 {
		goto ad
	}
	a3 = S
ae:
	T = a3
	E = a1
af:
	cf = m.G1
	if cf != 0 {
		goto ag
	}
	U = base.B2i32(T < 213447717)
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	V = T
aj:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	a5 = E
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	a7 = V
an:
	F = a7
	v = a5
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	am = U
aq:
	cn = m.G1
	if cn == 0 {
		goto ar
	}
as:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 7) != 0 {
		goto at
	}
au:
	cq = m.G1
	if cq == 0 {
		goto av
	}
	a8 = F
aw:
	an = a8
d:
	cs = m.G1
	if base.B2i32(cs == 0)&base.B2i32(an == u) != 0 {
		goto b
	}
ax:
	ct = m.G1
	if ct == 0 {
		goto ay
	}
b:
	cv = m.G1
	if cv == 0 {
		goto az
	}
aA:
	m.StepsLeft = c
	return
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
	bd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cF = *(*float64)(unsafe.Add(a, uint32(h)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = be
	b = bk
	ao = bf
	ap = bg
	w = bh
	aq = bi
	X = bj
	G = cF
	goto f
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = o
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(p)+28)) = q
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 36
	m.StepsLeft = c
	return
g:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	g = br
	goto h
i:
	bt = m.G0
	ar = bt + -64
	m.G0 = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	K = as & 128
	x = as
	d = ar
	goto j
k:
	if K != 0 {
		ai = K
		aj = x
		R = w
		ak = X
		I = G
		goto U
	}
	L = base.B2i32(x&1 == 0)
	goto l
m:
	if L != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
		y = bx
		t = int32(uint32(at)>>17) & 31
		e = int32(uint32(at)>>22) & 15
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = L
	aQ = x
	ac = w
	i = bw
	H = G
	goto s
o:
	m.StepsLeft = c - 1
	cG = Fn483(m, b)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = y
		k = t
		l = w
		n = e
		q = G
		o = 0
		goto a
	}
	W = cG
	goto p
q:
	Y = d + 60
	av = d + 56
	bB = base.B2i32(e < 3)
	f = y - bB
	if base.F64_eq(W, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aB
	}
	if e < 3 {
		goto aC
	}
	aa = e
aD:
	bF = base.I32_div_s(aa*979-2919, int32(32))
	aB = f * 1461
	aC = 2
	if f < 0 {
		goto aE
	}
	aD = int32(uint32(aB) >> (uint(aC) % 32))
aF:
	if f < 0 {
		goto aG
	}
	bH = base.I32_div_u_s(f, int32(100))
	ab = bH
aH:
	aF = t + bF + aD - ab + ab>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(aF), W) != 0 {
		goto aI
	}
	aI = aF
	aJ = 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(av))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y))) = aI
aK:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = bI | 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = aL
	aN = Y
	aO = aK
	goto r
aB:
	if e < 3 {
		goto aL
	}
	aw = e
aM:
	bC = base.I32_div_s(aw*979-2919, int32(32))
	ax = f * 1461
	ay = 2
	if f < 0 {
		goto aN
	}
	az = int32(uint32(ax) >> (uint(ay) % 32))
aO:
	if f < 0 {
		goto aP
	}
	bE = base.I32_div_u_s(f, int32(100))
	Z = bE
aQ:
	*(*int32)(unsafe.Add(a, uint32(Y))) = t + bC + az - Z + Z>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	goto aK
aL:
	aw = e + 12
	goto aM
aN:
	az = ax >> (uint(ay) % 32)
	goto aO
aP:
	aA = -1
	bD = base.I32_div_u_s(f^aA, int32(100))
	Z = bD ^ aA
	goto aQ
aC:
	aa = e + 12
	goto aD
aE:
	aD = aB >> (uint(aC) % 32)
	goto aF
aG:
	aE = -1
	bG = base.I32_div_u_s(f^aE, int32(100))
	ab = bG ^ aE
	goto aH
aI:
	aG = 0
	if e < 3 {
		goto aR
	}
	aH = aG
aS:
	aI = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(y+aH+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aa+1), float64(30.6001)))), base.F64_convert_i32_s(t)), float64(-1524)))
	aJ = aG
	goto aJ
aR:
	aH = -1
	goto aS
t:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = base.B2i32(i < 0)
	z = bK
	goto u
v:
	if ad != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
		N = d + 16
		goto w
	}
	A = i
	B = z
	goto B
x:
	ae = 1
	m.StepsLeft = c - 1
	bN = Fn10834(m, z, 45, ae, N)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == ae {
		j = N
		k = z
		l = ac
		n = i
		q = H
		o = ae
		goto a
	}
	aR = bN
	goto y
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = bQ + 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aT = aS
	goto A
C:
	O = ac
	goto D
E:
	if O != 0 {
		C = A
		r = B
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto F
G:
	aU = 1
	m.StepsLeft = c - 1
	bU = Fn10834(m, B, 43, aU, d)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == aU {
		j = A
		k = B
		l = O
		n = i
		q = H
		o = 2
		goto a
	}
	aV = bU
	goto H
I:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = bX - 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = aW
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	P = base.B2i32(r == 0)
	goto M
N:
	if P != 0 {
		Q = C
		ah = P
		goto c
	}
	af = r & 3
	if af != 0 {
		Q = C
		ah = af
		goto c
	}
	ag = af
	goto O
P:
	m.StepsLeft = c - 1
	Fn5606(m, J, r)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		j = C
		k = r
		l = ag
		n = i
		q = H
		o = 3
		goto a
	}
	goto Q
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = b3
	goto S
T:
	if Q != i {
		goto ax
	}
	goto b
V:
	m.StepsLeft = c - 1
	Fn489(m, b)
	a = m.M
	c = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		j = ai
		k = aj
		l = R
		n = ak
		q = I
		o = 4
		goto a
	}
	goto W
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = base.B2i32(aZ < 0)
	D = b8
	u = aZ
	goto Y
Z:
	if al != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = 3
		S = d + 48
		goto aa
	}
	T = u
	E = D
	goto af
ab:
	a0 = 1
	m.StepsLeft = c - 1
	cb = Fn10834(m, D, 45, a0, S)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == a0 {
		j = S
		k = D
		l = R
		n = u
		q = I
		o = 5
		goto a
	}
	a1 = cb
	goto ac
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = ce + 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = a2
	goto ae
ag:
	U = R
	goto ah
ai:
	if U != 0 {
		F = T
		v = E
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	V = d + 32
	goto aj
ak:
	a4 = 1
	m.StepsLeft = c - 1
	ci = Fn10834(m, E, 43, a4, V)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == a4 {
		j = V
		k = E
		l = U
		n = u
		q = I
		o = 6
		goto a
	}
	a5 = ci
	goto al
am:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = cl - 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = a6
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	am = base.B2i32(v == 0)
	goto aq
ar:
	if am != 0 {
		an = F
		goto d
	}
	if v&3 != 0 {
		an = F
		goto d
	}
	goto as
at:
	m.StepsLeft = c - 1
	Fn5606(m, J, v)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		j = F
		k = v
		l = am
		n = u
		q = I
		o = 7
		goto a
	}
	goto au
av:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = cr
	goto aw
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cu & -5
	goto b
az:
	m.G0 = d - -64
	goto aA
}
func Fn1350(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, bw, bx, by, bz, bA, l, bB, bC, bD, bE, bF, bG, bH, bI, b int32
	var aL, aM, Q, R, S, aN, T, bJ, bK, bL, bM, bN, bO, bP, r, bQ int32
	var aO, aP, bR, v, ak, p, bS, bT, aQ, aR, bU, bV, al, bW, U, bX int32
	var bY, w, bZ, b0, b1, b2, b3, b4, b5, am, b6, b7, b8, V, an, ao int32
	var b9, ca, cb, cc, cd, ce, cf, cg, aS, aT, ch, ci, aU, cj, ck, cl int32
	var cm, cn, co, cp, ap, cq, cr, cs, aV, aW, ct, aq, cu, aX, cv, ar int32
	var aY, aZ, a0, h, s, i, f, e, j, cw, a1, cx, W, x, cy, cz int32
	var a2, a3, a4, as, at, cA, cB, cC, X, cD, cE, a5, a6, d, cF, g int32
	var au, cG, cH, a7, n, t, cI, cJ, y, a8, cK, a9, cL, Y, ba, bb int32
	var q, Z, cM, aa, bc, cN, bd, cO, ab, ac, z, cP, cQ, cR, cS, cT int32
	var cU, av, cV, cW, cX, ad, aw, ax, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var be, bf, c6, c7, bg, c8, c9, da, db, dc, dd, de, ay, df, dg, dh int32
	var bh, di, ae, dj, bi, bj, bk, dk, dl, bl, bm, bn, A, B, u, C int32
	var dm, bo, az, aA, dn, do, dp, aB, dq, bp, bq, dr, aC, ds, dt, du int32
	var dv, dw, D, dx, dy, dz, dA, dB, af, ag, E, br, aD, dC, dD, dE int32
	var dF, dG, dH, dI, ah, dJ, dK, aE, F, dL, bs, dM, dN, ai, dO, dP int32
	var dQ, G, aj, dR, bt, dS, dT, bu, dU, aF, dV, aG, dW, dX, bv, dY int32
	var dZ, d0, aH, aI, aJ, aK, d1, d2, d3, d4, d5, d6, H, d7, d8, d9 int32
	var ea, eb, I, J, K, L, N, O, P, ec, ed, ee, ef, eg, eh, o int32
	var ei, ej, ek int32
	_ = dY
	k = 0
	bw = m.G1
	if bw == 2 {
		goto k
	}
	b = l0
	aL = k
	aM = k
	Q = k
	R = k
	S = k
	aN = k
	T = k
l:
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	r = k
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	v = aL
	ak = aM
	p = aN
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
r:
	bT = m.G1
	aQ = 0
	if base.B2i32(bT == aQ)|base.B2i32(r == aQ) != 0 {
		goto s
	}
	al = v
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
v:
	U = al
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	w = ak
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(r == 1) != 0 {
		goto B
	}
	aq = w
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
E:
	aX = aq
F:
	cv = m.G1
	if cv == 0 {
		goto G
	}
	aY = aX
	aZ = S
	a0 = T
H:
	h = U
	s = aY
	i = Q
	f = R
	e = aZ
	j = a0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cw = m.G1
	if cw == 0 {
		goto I
	}
	W = h
	x = i
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	at = W
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(r == 2) != 0 {
		goto M
	}
	X = at
N:
	cD = m.G1
	if cD == 0 {
		goto O
	}
	a5 = x
P:
	a6 = X
	d = a5
Q:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	ab = a6
	ac = d
	z = f
S:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(r == 3) != 0 {
		goto T
	}
	ae = ab
U:
	dj = m.G1
	if dj == 0 {
		goto V
	}
	bi = ae
	bj = ac
	bk = z
W:
	dk = m.G1
	if dk == 0 {
		goto X
	}
	bm = bi
	bn = bj
Y:
	A = bm
	B = s
	u = bn
	C = bk
c:
	dm = m.G1
	if dm == 0 {
		goto Z
	}
	az = A
	aA = B
aa:
	dn = m.G1
	if dn == 0 {
		goto ab
	}
	bq = az
ac:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(r == 4) != 0 {
		goto ad
	}
e:
	eb = m.G1
	if eb == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 32
	bA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = bB
	aL = bI
	aM = bC
	Q = bD
	R = bE
	S = bF
	aN = bG
	T = bH
	goto l
b:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = P
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = O
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 32
	m.StepsLeft = c
	return 0
m:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	r = bP
	goto n
o:
	aO = m.G0
	aP = aO - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	v = bR
	ak = aO
	p = aP
	goto p
q:
	if v != 0 {
		U = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 60
	goto r
s:
	aR = 1
	m.StepsLeft = c - 1
	bU = Fn5699(m, 60, aR)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == aR {
		I = v
		J = ak
		K = Q
		L = R
		N = S
		O = T
		P = 0
		goto b
	}
	al = bU
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	goto v
x:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = base.B2i32(bY < 4097)
	goto y
z:
	if w != 0 {
		aX = w
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 60
	goto A
B:
	b1 = m.G1
	if b1 == 2 {
		goto af
	}
	V = U
	an = 60
	ao = 1
ag:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto ah
	}
	aS = 0
ai:
	if base.B2i32(b9 == 0)|base.B2i32(aS == 0) != 0 {
		goto aj
	}
	aU = V
ak:
	cj = m.G1
	if cj == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aW = 1
	ct = m.G1
	if ct == aW {
		I = U
		J = w
		K = Q
		L = R
		N = S
		O = T
		P = aW
		goto b
	}
	aq = aV
	goto C
af:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	b7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	V = b6
	an = b7
	ao = b8
	goto ag
am:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aT
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = V
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	aV = 0
	goto f
ah:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aS = cg
	goto ai
aj:
	aT = 0
	m.StepsLeft = c - 1
	ch = Fn5798(m, V, an, ao, aT)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto am
	}
	aU = ch
	goto ak
al:
	aV = aU
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto E
G:
	ar = 0
	aY = ar
	aZ = ar
	a0 = ar
	goto H
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = base.B2i32(uint32(cx) <= uint32(a1))
	x = a1
	goto J
K:
	if W != 0 {
		as = W
		goto g
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	a2 = cz & 64
	if a2 != 0 {
		as = a2
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a4 = base.B2i32(uint32(a3) < 2)
	if uint32(a3) < 2 {
		a6 = a4
		d = x
		goto Q
	}
	as = a4
g:
	at = as
	goto L
M:
	m.StepsLeft = c - 1
	cB = Fn1335(m, b)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		I = at
		J = s
		K = x
		L = f
		N = e
		O = j
		P = 2
		goto b
	}
	X = cB
	goto N
O:
	if X != 0 {
		bi = X
		bj = x
		bk = f
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5 = cE
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g == 13 {
		goto an
	}
	if 4294967269 < uint32(g&223-91) {
		goto ao
	}
	n = d + 1
h:
	t = n - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	cJ = cI & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(cJ)
	if uint32(j) < 32 {
		goto ap
	}
	y = 0
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cK = base.B2i32(uint32(t) <= uint32(a8))
	if uint32(t) <= uint32(a8) {
		A = t
		B = cK
		u = y
		C = n
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cL = base.B2i32(a9 != 10)
	if a9 != 10 {
		A = t
		B = cL
		u = y
		C = n
		goto c
	}
	Y = n - 2
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bb = base.B2i32(ba != 13)
	if ba != 13 {
		A = Y
		B = bb
		u = y
		C = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	A = Y
	B = bb
	u = y
	C = n
	goto c
ao:
	q = g - 101
	switch q {
	case 0, 14, 16:
		goto ar
	default:
	case 4:
		goto as
	case 8:
		goto at
	case 9:
		goto au
	case 10:
		goto av
	case 19:
		goto aw
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z + 1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(Z+cM))) = uint8(g)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cN = base.B2i32(bc < aa)
	if bc < aa {
		h = aa
		i = Z
		f = cN
		goto a
	}
	bd = aa << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ab = bd
	ac = Z
	z = cO
	goto S
an:
	au = d + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(cG) <= uint32(au) {
		n = au
		goto h
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cH == 10 {
		goto ax
	}
	a7 = au
ay:
	n = a7
	goto h
ax:
	a7 = d + 2
	goto ay
ap:
	y = s
	goto aq
aw:
	h = g
	i = d
	f = q
	e = e | 2
	goto a
as:
	h = g
	i = d
	f = q
	e = e | 1
	goto a
ar:
	h = g
	s = g
	i = d
	f = q
	j = 16
	goto a
at:
	h = g
	i = d
	f = q
	e = e | 4
	goto a
av:
	h = g
	i = d
	f = q
	e = e | 65536
	goto a
au:
	h = g
	i = d
	f = q
	j = 32
	goto a
T:
	cQ = m.G1
	if cQ == 2 {
		goto az
	}
	ad = z
	aw = ab
	ax = 1
aA:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto aB
	}
	be = 0
aC:
	if base.B2i32(cY == 0)|base.B2i32(be == 0) != 0 {
		goto aD
	}
	bg = ad
aE:
	c8 = m.G1
	if c8 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	di = m.G1
	if di == 1 {
		I = ab
		J = s
		K = ac
		L = z
		N = e
		O = j
		P = 3
		goto b
	}
	ae = bh
	goto U
az:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(av)))
	cW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ad = cV
	aw = cW
	ax = cX
	goto aA
aG:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bf
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ad
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	bh = 0
	goto i
aB:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	be = c5
	goto aC
aD:
	bf = 0
	m.StepsLeft = c - 1
	c6 = Fn5798(m, ad, aw, ax, bf)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aG
	}
	bg = c6
	goto aE
aF:
	bh = bg
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	h = ae
	i = ac
	f = z
	goto a
X:
	dl = base.B2i32(uint32(j) < 32)
	if uint32(j) < 32 {
		goto aH
	}
	bl = 0
aI:
	bm = dl
	bn = bl
	goto Y
aH:
	bl = s
	goto aI
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	az = bo
	aA = base.B2i32(bo == 0)
	goto aa
ab:
	if aA != 0 {
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(do+az))) = uint8(dp)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aB
	if 1 < aB {
		goto aJ
	}
	bp = 25404065
aK:
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	bq = aB
	goto ac
aJ:
	bp = 25209206
	goto aK
ad:
	aC = 0
	ds = m.G1
	if ds == 2 {
		goto aL
	}
	af = b
	ag = 25200564
	E = p
	br = aC
	aD = aC
aM:
	dC = m.G1
	if dC == 2 {
		goto aN
	}
	ah = aC
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
	F = br
aQ:
	dL = m.G1
	bs = 0
	if base.B2i32(dL == bs)|base.B2i32(ah == bs) != 0 {
		goto aR
	}
	ai = ag
aS:
	dO = m.G1
	if dO == 0 {
		goto aT
	}
	G = E
	aj = aD
aU:
	dR = m.G1
	if G != 0 {
		goto aV
	}
	bt = 1
aW:
	if bt != 0 {
		goto aX
	}
	aG = G
aY:
	dW = m.G1
	if dW == 0 {
		goto aZ
	}
a0:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ah == 2) != 0 {
		goto a1
	}
a2:
	d0 = m.G1
	if d0 == 0 {
		goto a3
	}
j:
	ea = m.G1
	if ea == 1 {
		I = bq
		J = aA
		K = u
		L = C
		N = e
		O = j
		P = 4
		goto b
	}
	goto e
aL:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 20
	dw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	af = dx
	ag = dB
	E = dy
	br = dz
	aD = dA
	goto aM
d:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aK
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aJ
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	goto j
aN:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	ah = dI
	goto aO
aP:
	dK = m.G0
	aE = dK - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = E
	F = aE
	goto aQ
aR:
	m.StepsLeft = c - 1
	dM = Fn9365(m, ag, E)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aH = ag
		aI = E
		aJ = aD
		aK = 0
		goto d
	}
	ai = dM
	goto aS
aT:
	m.StepsLeft = c - 1
	dP = Fn1344(m, af)
	a = m.M
	c = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	G = dQ
	aj = dP
	goto aU
aV:
	bt = dR
	goto aW
aX:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(ah == 1) != 0 {
		goto a4
	}
	aF = G
a5:
	dV = m.G1
	if dV == 0 {
		goto a6
	}
a7:
	aG = aF
	goto aY
a4:
	m.StepsLeft = c - 1
	dT = Fn9946(m, 25213011, 13)
	a = m.M
	c = m.StepsLeft
	bu = 1
	dU = m.G1
	if dU == bu {
		aH = ai
		aI = G
		aJ = aj
		aK = bu
		goto d
	}
	aF = dT
	goto a5
a6:
	*(*int32)(unsafe.Add(a, _consts[1])) = aF
	goto a7
aZ:
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	goto a0
a1:
	bv = 1
	m.StepsLeft = c - 1
	dY = Fn10834(m, aj, aG, bv, F)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == bv {
		aH = ai
		aI = aG
		aJ = aj
		aK = 2
		goto d
	}
	goto a2
a3:
	m.StepsLeft = c - 1
	Fn1295(m, af)
	a = m.M
	c = m.StepsLeft
	m.G0 = F + 16
	goto j
ae:
	m.G0 = p + 16
	m.StepsLeft = c
	return e | (j | u<<8&65280)
}
func Fn1786(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var C, aG, aH, j, aI, D, k, f, E, l, aJ, F, n, G, H, I int32
	var aK, J, aL, aM, K, L, aN, N, o, O, p, aO, P, q, r, Q int32
	var R, aP, S, aQ, aR, T, U, V, g, b, aS, s, t, W, X, Y int32
	var aT, Z, aU, aV, aa, ab, ac, ad, ae, u, h, af, ag, ah, ai, v int32
	var aj, w, ak, x, al, am, aW, an, aX, aY, ao, ap, aq, y, c, aZ int32
	var z, A, ar, as, at, a0, au, a1, a2, av, aw, a3, a4, e, ax, ay int32
	var a5, i, B, a6, az, aA, aB, aC, a7, aD, a8, a9, aE, aF, ba int32
	C = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if aG == C {
		goto b
	}
	j = C
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	D = aI + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if f == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[7]))))
	o = N << 2
	O = l1 + o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1030)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1028)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	r = int32(int64(aO) | int64(P<<(uint(q)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(r)
	if 16-p < q {
		goto e
	}
	g = r
	b = p + q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = b
	if 236 <= uint32((N-28)&255) {
		goto g
	}
	h = b
	af = g
h:
	ag = f - 1
	if uint32(f) < 257 {
		goto i
	}
	ah = int32(uint32(ag)>>7) + 27703024
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	v = ai << 2
	aj = l2 + v
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	x = int32(int64(af) | int64(ak<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(x)
	if 16-w < h {
		goto k
	}
	y = x
	c = h + w
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = c
	if uint32(ai) < 4 {
		ax = c
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	z = ag - aZ
	A = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	if 16-A < c {
		goto n
	}
	a4 = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(a4)
	e = c + A
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = e
	ax = e
m:
	ay = j + 3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if uint32(ay) < uint32(a5) {
		j = ay
		goto c
	}
	i = ax
o:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	aA = int32(int64(a6) | int64(az<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(aA)
	if 16-B < i {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = i + B
	m.StepsLeft = d
	return
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	i = aH
	goto o
d:
	E = l1 + k<<2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	G = int32(int64(aJ) | int64(F<<(uint(n)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(G)
	if !(16-l < n) {
		e = l + n
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + I
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(H+aK))) = uint8(G)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J + I
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(J+aL))) = uint8(aM)
	K = 16
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	aN = int32(uint32(F) >> (uint(K-L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(aN)
	e = l + L - K
	goto a
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q + R
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(Q+aP))) = uint8(r)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + R
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(S+aQ))) = uint8(aR)
	T = 16
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	V = int32(uint32(P) >> (uint(T-U) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(V)
	g = V
	b = p + U - T
	goto f
g:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	s = k - aS
	t = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if 16-t < b {
		goto q
	}
	ad = int32(int64(g) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(ad)
	ae = ad
	u = b + t
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = u
	h = u
	af = ae
	goto h
q:
	W = int32(int64(g) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + Y
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(X+aT))) = uint8(W)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z + Y
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+aU))) = uint8(aV)
	aa = 16
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	ac = int32(uint32(s&65535) >> (uint(aa-ab) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(ac)
	ae = ac
	u = ab + t - aa
	goto r
i:
	ah = f + 27702767
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + am
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(al+aW))) = uint8(x)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an + am
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(an+aX))) = uint8(aY)
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	aq = int32(uint32(ak) >> (uint(ao-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(aq)
	y = aq
	c = ap + w - ao
	goto l
n:
	ar = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+a0))) = uint8(ar)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(au+a1))) = uint8(a2)
	av = 16
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	a3 = int32(uint32(z&65535) >> (uint(av-aw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(a3)
	e = aw + A - av
	goto a
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB + aC
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aB+a7))) = uint8(aA)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aC
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(aD+a8))) = uint8(a9)
	aE = 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	ba = int32(uint32(az) >> (uint(aE-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = aF + B - aE
	m.StepsLeft = d
	return
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, dO, dP, dQ, dR, dS, K, dT, dU, dV, dW, dX, dY, z, F, as int32
	var bN, bO, bP, dZ, d0, d1, d2, d3, d4, d5, j, d6, bQ, bR, aW, U int32
	var V, d7, bS, at, d8, d9, ea, eb, ec, aX, ed, ee, ef, u, W, bT int32
	var eg, eh, ei, ej, ek, el, em, X, en, L, eo, ep, bU, bV, bW, N int32
	var O, eq, aY, bX, er, bY, es, et, eu, bZ, ev, Y, b0, Z, aa, ew int32
	var b1, ex, ey, b2, aZ, a0, ez, eA, au, eB, eC, eD, b3, b4, b5, eE int32
	var eF, a1, eG, eH, eI, av, aw, ax, ay, eJ, eK, eL, eM, eN, eO, a2 int32
	var eP, eQ, eR, b6, eS, c, eT, az, eU, eV, a3, a4, b7, b8, ab, l int32
	var g, a5, eW, eX, eY, b9, eZ, ca, h, e0, e1, ac, e2, e3, cb, cc int32
	var e4, cd, e5, aA, e6, e7, e8, e9, fa, a6, fb, fc, fd, aB, a7, ce int32
	var fe, ff, fg, fh, fi, fj, fk, cf, fl, fm, a8, fn, cg, ch, fo, fp int32
	var ci, fq, fr, fs, ft, fu, fv, fw, a9, fx, fy, fz, cj, fA, ba, fB int32
	var bb, ad, fC, fD, fE, ck, fF, ae, aC, aD, aE, fG, cl, fH, fI, fJ int32
	var fK, fL, bc, fM, fN, fO, aF, bd, be, fP, fQ, fR, fS, fT, fU, fV int32
	var bf, fW, cm, fX, fY, bg, fZ, cn, f0, f1, co, cp, f2, f3, f4, f5 int32
	var f6, f7, bh, f8, f9, ga, gb, gc, cq, bi, bj, aG, gd, ge, aH, gf int32
	var gg, gh, af, ag, P, ah, gi, cr, gj, gk, gl, gm, gn, bk, gp, gq int32
	var gr, ai, bl, cs, gs, gt, gu, gv, gw, gx, gy, bm, gz, gA, aI, ct int32
	var gB, cu, cv, gC, gD, gE, gF, bn, gG, cw, gH, gI, cx, cy, gJ, gK int32
	var gL, gM, gN, gO, bo, gP, gQ, gR, gS, gT, bp, Q, k, A, gU, gV int32
	var cz, bq, cA, cB, cC, gW, br, cD, cE, cF, cG, bs, gX, gY, gZ, bt int32
	var cH, aJ, g0, aK, g1, g2, aL, aj, g3, cI, g4, g5, g6, g7, ak, cJ int32
	var g8, g9, ha, cK, cL, hb, hc, aM, hd, he, hf, bu, bv, hg, hh, hi int32
	var al, hj, aN, bw, cM, hk, hl, hm, cN, n, G, x, aO, hn, ho, bx int32
	var cO, cP, cQ, hp, by, hq, bz, cR, cS, hr, hs, bA, cT, cU, cV, ht int32
	var hu, cW, R, H, S, bB, cX, cY, I, cZ, c0, c1, c2, c3, hv, aP int32
	var am, i, hw, an, hx, ao, hy, ap, aq, hz, c4, hA, aQ, hB, hC, hD int32
	var hE, c5, hF, aR, hG, hH, hI, hJ, c6, hK, aS, hL, hM, hN, hO, c7 int32
	var hP, aT, hQ, hR, hS, hT, c8, c9, da, db, J, dc, dd, de, df, hU int32
	var hV, hW, hX, hY, dg, d, e, f, hZ, dh, h0, di, h1, dj, h2, dk int32
	var h3, dl, h4, dm, h5, dn, h6, do, h7, dp, h8, dq, h9, dr, ia, ds int32
	var ib, dt, ic, du, id, dv, ie, dw, ig, dx, ih, dy, ii, dz, ij, bC int32
	var bD, aU, bE, v, dA, ik, B, y, il, w, dB, im, in, dC, io, ip int32
	var dD, iq, ir, dE, is, it, dF, iu, iv, dG, iw, ix, dH, dI, iy, iz int32
	var dJ, dK, bF, aV, C, D, iA, iB, bG, iC, dL, iD, bH, iE, iF, bI int32
	var iG, iH, bJ, iI, iJ, bK, iK, iL, bL, iM, iN, E, dM, dN, bM, iO int32
	var o, p, q, r, s, t, iP, iQ, iR, iS, iT, iU, T, iV, iW, iX int32
	ar = 0
	dO = m.G1
	if dO == 2 {
		goto r
	}
	z = l0
	F = l1
	as = l2
	bN = ar
	bO = ar
	bP = ar
s:
	dZ = m.G1
	if dZ == 2 {
		goto t
	}
	j = ar
u:
	d6 = m.G1
	if d6 == 0 {
		goto v
	}
	aW = bN
	U = bO
	V = bP
w:
	d7 = m.G1
	bS = 0
	if base.B2i32(d7 == bS)|base.B2i32(j == bS) != 0 {
		goto x
	}
	c = as
y:
	eT = m.G1
	if eT != 0 {
		goto z
	}
	az = base.B2i32(z <= 0)
A:
	eU = m.G1
	if eU == 0 {
		goto B
	}
	ab = z
	l = F
	g = az
	a5 = U
C:
	eW = m.G1
	if eW|l == 0 {
		h = ab >> 1
		goto D
	}
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	ca = a5
F:
	h = ca
D:
	e0 = m.G1
	if e0 == 0 {
		goto G
	}
	ac = ab
H:
	e2 = m.G1
	if e2 == 0 {
		goto I
	}
J:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(j == 2) != 0 {
		goto K
	}
	ba = g
L:
	fB = m.G1
	if fB == 0 {
		bM = ba
		goto g
	}
	bb = ac
	ad = ba
M:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
	ck = bb
O:
	fF = m.G1
	if fF == 0 {
		bM = ad
		goto g
	}
	ae = ck
	aC = l
	aD = ad
	aE = h
h:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
Q:
	gc = m.G1
	if gc == 0 {
		goto R
	}
	cq = ae
	bi = aC
	bj = aD
	aG = aE
S:
	gd = m.G1
	if gd == 0 {
		goto T
	}
	aH = cq
U:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
W:
	gh = m.G1
	if gh == 0 {
		goto X
	}
	af = aH
	ag = bi
	P = bj
	ah = aG
e:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
Z:
	gT = m.G1
	if gT == 0 {
		goto aa
	}
	bp = af
	Q = ag
	k = P
	A = ah
i:
	gU = m.G1
	gV = m.G1
	if gV != 0 {
		goto ab
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = cz
	cA = cz & 4
ac:
	if cA != 0 {
		goto ad
	}
	cB = 1
ae:
	if cB != 0 {
		goto af
	}
	aJ = bq
ag:
	g0 = m.G1
	if g0 == 0 {
		goto ah
	}
	aL = aJ
	aj = Q
ai:
	g3 = m.G1
	if aL != 0 {
		goto aj
	}
	cI = 1
ak:
	if cI != 0 {
		goto al
	}
am:
	g6 = m.G1
	g7 = m.G1
	if g7 != 0 {
		goto an
	}
	ak = base.B2i32(k == 2)
ao:
	if ak != 0 {
		goto ap
	}
	cJ = 1
aq:
	if cJ != 0 {
		goto ar
	}
	cL = ak
as:
	hb = m.G1
	if hb == 0 {
		goto at
	}
	aM = cL
au:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(j == 10) != 0 {
		goto av
	}
aw:
	hf = m.G1
	if hf == 0 {
		goto ax
	}
	bu = aM
	bv = aj
j:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(j == 11) != 0 {
		goto ay
	}
	al = k
az:
	hj = m.G1
	if hj == 0 {
		goto aA
	}
aB:
	bM = al
g:
	iO = m.G1
	if iO == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 24
	dS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	dU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	z = dT
	F = dY
	as = dU
	bN = dV
	bO = dW
	bP = dX
	goto s
a:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = t
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(T))) = o
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = V
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 24
	m.StepsLeft = b
	return 0
t:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	j = d5
	goto u
v:
	bQ = m.G0
	bR = bQ - 16
	m.G0 = bR
	aW = bQ
	U = 1
	V = bR
	goto w
x:
	at = 0
	d8 = m.G1
	if d8 == 2 {
		goto aD
	}
	u = as
	W = at
	bT = at
aE:
	eg = m.G1
	if eg == 2 {
		goto aF
	}
	X = at
aG:
	en = m.G1
	if en != 0 {
		goto aH
	}
	L = base.B2i32(u == 0)
aI:
	eo = m.G1
	if eo == 0 {
		goto aJ
	}
	bW = at
	N = W
	O = L
aK:
	eq = m.G1
	if eq == 0 {
		goto aL
	}
aM:
	er = m.G1
	bY = 0
	if base.B2i32(er == bY)|base.B2i32(X == bY) != 0 {
		goto aN
	}
aO:
	et = m.G1
	if et == 0 {
		goto aP
	}
aQ:
	eu = m.G1
	if eu == 0 {
		goto aR
	}
	Z = N
	aa = O
f:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(X == 1) != 0 {
		goto aS
	}
aT:
	ey = m.G1
	if ey == 0 {
		goto aU
	}
	b2 = u
	aZ = Z
	a0 = aa
aV:
	ez = m.G1
	if ez == 0 {
		goto aW
	}
	au = b2
aX:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(X == 2) != 0 {
		goto aY
	}
aZ:
	eD = m.G1
	if eD == 0 {
		goto a0
	}
	b3 = au
	b4 = aZ
	b5 = a0
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	a1 = b3
a3:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(X == 3) != 0 {
		goto a4
	}
a5:
	eI = m.G1
	if eI == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eS = m.G1
	if eS == 1 {
		o = z
		p = F
		q = as
		r = aW
		s = U
		t = 0
		goto a
	}
	c = b6
	goto y
aD:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aX)))
	ee = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	u = ed
	W = ef
	bT = ee
	goto aE
c:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = ay
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = av
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aw
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	b6 = 0
	goto k
aF:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	X = em
	goto aG
aH:
	L = bT
	goto aI
aJ:
	if L != 0 {
		Z = W
		aa = L
		goto f
	}
	if u&3 != 0 {
		Z = W
		aa = L
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if ep&31 != 12 {
		Z = W
		aa = L
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bV = bU & -2
	bW = bV
	N = bU
	O = bV
	goto aK
aL:
	aY = bW
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 27705632 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	if bX != 0 {
		aY = bX
		goto a7
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5076(m, O, 27705632)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		av = u
		aw = N
		ax = O
		ay = 0
		goto c
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bZ = u + 20
	if N&1 == 0 {
		goto a8
	}
	Y = bZ
a9:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b0&1 == 0 {
		b2 = Y
		aZ = N
		a0 = O
		goto aV
	}
	if b0&64 != 0 {
		b3 = Y
		b4 = N
		b5 = O
		goto a1
	}
	b6 = Y
	goto k
a8:
	ev = *(*int32)(unsafe.Add(a, uint32(bZ)))
	Y = ev
	goto a9
aS:
	m.StepsLeft = b - 1
	Fn5077(m, u, 25269095)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	ex = m.G1
	if ex == b1 {
		av = u
		aw = Z
		ax = aa
		ay = b1
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	eA = *(*int32)(unsafe.Add(a, _consts[12]))
	au = eA
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5036(m, au, 25238089, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		av = au
		aw = aZ
		ax = a0
		ay = 2
		goto c
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	eF = *(*int32)(unsafe.Add(a, _consts[13]))
	a1 = eF
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5036(m, a1, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		av = a1
		aw = b4
		ax = b5
		ay = 3
		goto c
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	az = aW
	goto A
B:
	if az != 0 {
		ae = z
		aC = F
		aD = az
		aE = U
		goto h
	}
	if z != 1 {
		goto ba
	}
	a3 = 2
	a4 = U
bb:
	b7 = base.B2i32(a4 == 0)
	if a4 == 0 {
		ae = z
		aC = F
		aD = a3
		aE = b7
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = b8
	l = base.B2i32(b8&1 == 0)
	g = a3
	a5 = b7
	goto C
ba:
	eV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a3 = eV
	a4 = base.B2i32(z == 2)
	goto bb
E:
	m.StepsLeft = b - 1
	eY = Fn7407(m, ab)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eZ = m.G1
	if eZ == b9 {
		o = ab
		p = l
		q = c
		r = g
		s = a5
		t = b9
		goto a
	}
	ca = eY
	goto F
G:
	e1 = base.B2i32(h < 0)
	if h < 0 {
		cq = e1
		bi = l
		bj = g
		aG = h
		goto S
	}
	ac = base.B2i32(g == 2)
	goto H
I:
	if ac == 0 {
		goto bc
	}
	if h != 0 {
		bp = ac
		Q = l
		k = g
		A = h
		goto i
	}
	goto J
bc:
	e3 = base.B2i32(g == 0)
	if g == 0 {
		af = e3
		ag = l
		P = g
		ah = h
		goto e
	}
	cb = g & 3
	if cb != 0 {
		af = cb
		ag = l
		P = g
		ah = h
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	e4 = base.B2i32(cc&31 != 5)
	if cc&31 != 5 {
		af = e4
		ag = l
		P = g
		ah = h
		goto e
	}
	cd = base.B2i32(h == 0)
	if h == 0 {
		bb = cd
		ad = g
		goto M
	}
	bp = cd
	Q = l
	k = g
	A = h
	goto i
K:
	aA = 0
	e6 = m.G1
	if e6 == 2 {
		goto bd
	}
	aB = aA
	a7 = aA
	ce = aA
be:
	fe = m.G1
	if fe == 2 {
		goto bf
	}
	cf = aA
bg:
	fl = m.G1
	if fl == 0 {
		goto bh
	}
	a8 = ce
bi:
	fn = m.G1
	cg = 0
	if base.B2i32(fn == cg)|base.B2i32(cf == cg) != 0 {
		goto bj
	}
	ci = aB
bk:
	fq = m.G1
	if fq == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fA = m.G1
	if fA == 1 {
		o = ac
		p = l
		q = c
		r = g
		s = h
		t = 2
		goto a
	}
	ba = cj
	goto L
bd:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 12
	fa = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(a6)))
	fc = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	aB = fb
	a7 = fc
	ce = fd
	goto be
bm:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ch
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aB
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	cj = 0
	goto l
bf:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cf = fk
	goto bg
bh:
	fm = *(*int32)(unsafe.Add(a, _consts[14]))
	a8 = fm
	goto bi
bj:
	ch = 0
	m.StepsLeft = b - 1
	fo = Fn9504(m, a8, aB, a7, ch)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bm
	}
	ci = fo
	goto bk
bl:
	cj = ci
	goto l
N:
	m.StepsLeft = b - 1
	fD = Fn9476(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		o = bb
		p = l
		q = c
		r = ad
		s = h
		t = 3
		goto a
	}
	ck = fD
	goto O
P:
	cl = 2
	fH = m.G1
	if fH == cl {
		goto bn
	}
	aF = ae
	bd = 1
	be = cl
bo:
	fP = m.G1
	if fP == 2 {
		goto bp
	}
	bf = 0
bq:
	fW = m.G1
	cm = 0
	if base.B2i32(fW == cm)|base.B2i32(bf == cm) != 0 {
		goto br
	}
	bg = aF
bs:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(bf == 1) != 0 {
		goto bt
	}
bu:
	f1 = m.G1
	if f1 == 0 {
		goto bv
	}
bw:
	gb = m.G1
	if gb == 1 {
		o = ae
		p = aC
		q = c
		r = aD
		s = aE
		t = 4
		goto a
	}
	goto Q
bn:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	fN = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	aF = fM
	bd = fN
	be = fO
	goto bo
m:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = cp
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = co
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = be
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	goto bw
bp:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	bf = fV
	goto bq
br:
	m.StepsLeft = b - 1
	fX = Fn10800(m, aF, bd, be)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		co = aF
		cp = 0
		goto m
	}
	bg = fX
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5210(m, bg)
	a = m.M
	b = m.StepsLeft
	cn = 1
	f0 = m.G1
	if f0 == cn {
		co = bg
		cp = cn
		goto m
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(V))) = aG
	ge = *(*int32)(unsafe.Add(a, _consts[15]))
	aH = ge
	goto U
V:
	m.StepsLeft = b - 1
	Fn5036(m, aH, 25235396, V)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = aH
		p = bi
		q = c
		r = bj
		s = aG
		t = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cr = 0
	gj = m.G1
	if gj == 2 {
		goto bx
	}
	ai = P
	bl = 5
	cs = cr
by:
	gs = m.G1
	if gs == 2 {
		goto bz
	}
	bm = cr
bA:
	gz = m.G1
	gA = m.G1
	if gA != 0 {
		goto bB
	}
	aI = base.B2i32(ai != 10)
bC:
	if aI != 0 {
		goto bD
	}
	ct = 1
bE:
	if ct != 0 {
		goto bF
	}
bG:
	gE = m.G1
	if gE == 0 {
		goto bH
	}
	bn = aI
bI:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bm == 1) != 0 {
		goto bJ
	}
bK:
	gI = m.G1
	if gI == 0 {
		goto bL
	}
bM:
	gS = m.G1
	if gS == 1 {
		o = af
		p = ag
		q = c
		r = P
		s = ah
		t = 6
		goto a
	}
	goto Z
bx:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bk)))
	gq = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ai = gp
	bl = gq
	cs = gr
	goto by
n:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cy
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ai
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cx
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 12
	goto bM
bz:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bm = gy
	goto bA
bB:
	aI = cs
	goto bC
bD:
	ct = gz
	goto bE
bF:
	gB = m.G1
	cu = 0
	if base.B2i32(gB == cu)|base.B2i32(bm == cu) != 0 {
		goto bN
	}
bO:
	gD = m.G1
	if gD == 0 {
		goto bP
	}
	goto bG
bN:
	cv = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, cv)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cx = aI
		cy = cv
		goto n
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	gF = Fn5080(m, ai)
	a = m.M
	b = m.StepsLeft
	bn = gF
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5079(m, ai, bn, bl)
	a = m.M
	b = m.StepsLeft
	cw = 1
	gH = m.G1
	if gH == cw {
		cx = bn
		cy = cw
		goto n
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bq = bp
	cA = Q
	goto ac
ad:
	cB = gU
	goto ae
af:
	cC = bq
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = m.G1
	if gW == 0 {
		goto bR
	}
	bs = cC
bS:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(j == 7) != 0 {
		goto bT
	}
bU:
	gZ = m.G1
	if gZ == 0 {
		goto bV
	}
	cH = bs
bW:
	aJ = cH
	goto ag
bR:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if br != 2 {
		goto bX
	}
	cG = br
bY:
	bs = cG
	goto bS
bX:
	cD = *(*int32)(unsafe.Add(a, uint32(br)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = base.B2i32(cD != cE)
	if cD != cE {
		bu = cF
		bv = Q
		goto j
	}
	cG = cF
	goto bY
bT:
	m.StepsLeft = b - 1
	Fn1901(m, c, k)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		o = bs
		p = Q
		q = c
		r = k
		s = A
		t = 7
		goto a
	}
	goto bU
bV:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&4 == 0 {
		cC = bt
		goto bQ
	}
	cH = bt
	goto bW
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK != 2 {
		goto bZ
	}
b0:
	aL = aJ & 512
	aj = aK
	goto ai
bZ:
	g1 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g1 != g2 {
		bu = aJ
		bv = aK
		goto j
	}
	goto b0
aj:
	cI = g3
	goto ak
al:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 8) != 0 {
		goto b1
	}
b2:
	goto am
b1:
	m.StepsLeft = b - 1
	Fn1911(m, c, k)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		o = aL
		p = aj
		q = c
		r = k
		s = A
		t = 8
		goto a
	}
	goto b2
an:
	ak = aL
	goto ao
ap:
	cJ = g6
	goto aq
ar:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(j == 9) != 0 {
		goto b3
	}
	cK = ak
b4:
	cL = cK
	goto as
b3:
	m.StepsLeft = b - 1
	g9 = Fn9476(m, k, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		o = ak
		p = aj
		q = c
		r = k
		s = A
		t = 9
		goto a
	}
	cK = g9
	goto b4
at:
	hc = *(*int32)(unsafe.Add(a, _consts[16]))
	aM = hc
	goto au
av:
	m.StepsLeft = b - 1
	Fn5036(m, aM, 25292493, 0)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		o = aM
		p = aj
		q = c
		r = k
		s = A
		t = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	hh = Fn1913(m, c, A, k)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		o = bu
		p = bv
		q = c
		r = k
		s = A
		t = 11
		goto a
	}
	al = hh
	goto az
aA:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if bw <= aN {
		goto b5
	}
	cM = al + 16
	hk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if hl&32 != 0 {
		goto b6
	}
	cN = cM
b7:
	n = cN + aN
	G = bw - aN
	x = 0
	if n == x {
		goto b8
	}
	aO = hk ^ -1
	if 23 <= uint32(G) {
		goto b9
	}
	bC = aO
	bD = n
	aU = G
ca:
	if 8 <= uint32(aU) {
		goto cb
	}
	aV = bC
	C = bD
	D = aU
cc:
	if D == 0 {
		E = aV
		goto b
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	iB = *(*int32)(unsafe.Add(a, uint32((iA^aV)&255<<2)+uint32(_consts[17])))
	bG = iB ^ int32(uint32(aV)>>8)
	if D == 1 {
		E = bG
		goto b
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	dL = 2
	iD = *(*int32)(unsafe.Add(a, uint32((iC^bG)&255<<(uint(dL)%32))+uint32(_consts[17])))
	bH = iD ^ int32(uint32(bG)>>8)
	if D == dL {
		E = bH
		goto b
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	iF = *(*int32)(unsafe.Add(a, uint32((iE^bH)&255<<2)+uint32(_consts[17])))
	bI = iF ^ int32(uint32(bH)>>8)
	if D == 3 {
		E = bI
		goto b
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	iH = *(*int32)(unsafe.Add(a, uint32((iG^bI)&255<<2)+uint32(_consts[17])))
	bJ = iH ^ int32(uint32(bI)>>8)
	if D == 4 {
		E = bJ
		goto b
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	iJ = *(*int32)(unsafe.Add(a, uint32((iI^bJ)&255<<2)+uint32(_consts[17])))
	bK = iJ ^ int32(uint32(bJ)>>8)
	if D == 5 {
		E = bK
		goto b
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	iL = *(*int32)(unsafe.Add(a, uint32((iK^bK)&255<<2)+uint32(_consts[17])))
	bL = iL ^ int32(uint32(bK)>>8)
	if D == 6 {
		E = bL
		goto b
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	iN = *(*int32)(unsafe.Add(a, uint32((iM^bL)&255<<2)+uint32(_consts[17])))
	E = iN ^ int32(uint32(bL)>>8)
b:
	dM = E ^ -1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dM
	dN = 0
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dN
	goto aB
b5:
	dN = aN - bw
	goto ce
b6:
	hm = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = hm
	goto b7
b8:
	dM = 0
	goto cd
b9:
	if n&3 == 0 {
		R = aO
		H = n
		S = G
		goto d
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ho = *(*int32)(unsafe.Add(a, uint32((hn^aO)&255<<2)+uint32(_consts[17])))
	bx = ho ^ int32(uint32(aO)>>8)
	cO = 1
	cP = n + cO
	cQ = G - cO
	if cQ == 0 {
		goto o
	}
	if cP&3 == 0 {
		goto o
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	by = 2
	hq = *(*int32)(unsafe.Add(a, uint32((hp^bx)&255<<(uint(by)%32))+uint32(_consts[17])))
	bz = hq ^ int32(uint32(bx)>>8)
	cR = n + by
	cS = G - by
	if cS == 0 {
		goto p
	}
	if cR&3 == 0 {
		goto p
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	hs = *(*int32)(unsafe.Add(a, uint32((hr^bz)&255<<2)+uint32(_consts[17])))
	bA = hs ^ int32(uint32(bz)>>8)
	cT = 3
	cU = n + cT
	cV = G - cT
	if cV == 0 {
		goto q
	}
	if cU&3 == 0 {
		goto q
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	hu = *(*int32)(unsafe.Add(a, uint32((ht^bA)&255<<2)+uint32(_consts[17])))
	cW = 4
	R = hu ^ int32(uint32(bA)>>8)
	H = n + cW
	S = G - cW
d:
	bB = base.I32_div_u_s(S, int32(20))
	cX = bB - 1
	if cX == 0 {
		goto cf
	}
	cY = R
	I = H
	cZ = x
	c0 = x
	c1 = x
	c2 = x
	c3 = cX
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(I)))
	aP = hv ^ cY
	am = 22
	i = 1020
	hw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(am)%32))&i)+uint32(_consts[18])))
	an = 14
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(an)%32))&i)+uint32(_consts[19])))
	ao = 6
	hy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(ao)%32))&i)+uint32(_consts[20])))
	ap = 255
	aq = 2
	hz = *(*int32)(unsafe.Add(a, uint32(aP&ap<<(uint(aq)%32))+uint32(_consts[21])))
	c4 = hw ^ (hx ^ (hy ^ hz))
	hA = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aQ = hA ^ c2
	hB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(am)%32))&i)+uint32(_consts[18])))
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(an)%32))&i)+uint32(_consts[19])))
	hD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(ao)%32))&i)+uint32(_consts[20])))
	hE = *(*int32)(unsafe.Add(a, uint32(aQ&ap<<(uint(aq)%32))+uint32(_consts[21])))
	c5 = hB ^ (hC ^ (hD ^ hE))
	hF = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aR = hF ^ c1
	hG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(am)%32))&i)+uint32(_consts[18])))
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(an)%32))&i)+uint32(_consts[19])))
	hI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(ao)%32))&i)+uint32(_consts[20])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aR&ap<<(uint(aq)%32))+uint32(_consts[21])))
	c6 = hG ^ (hH ^ (hI ^ hJ))
	hK = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aS = hK ^ cZ
	hL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(am)%32))&i)+uint32(_consts[18])))
	hM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(an)%32))&i)+uint32(_consts[19])))
	hN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(ao)%32))&i)+uint32(_consts[20])))
	hO = *(*int32)(unsafe.Add(a, uint32(aS&ap<<(uint(aq)%32))+uint32(_consts[21])))
	c7 = hL ^ (hM ^ (hN ^ hO))
	hP = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aT = hP ^ c0
	hQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(am)%32))&i)+uint32(_consts[18])))
	hR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(an)%32))&i)+uint32(_consts[19])))
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(ao)%32))&i)+uint32(_consts[20])))
	hT = *(*int32)(unsafe.Add(a, uint32(aT&ap<<(uint(aq)%32))+uint32(_consts[21])))
	c8 = hQ ^ (hR ^ (hS ^ hT))
	c9 = c3 - 1
	if c9 != 0 {
		cY = c4
		I = I + 20
		cZ = c7
		c0 = c8
		c1 = c6
		c2 = c5
		c3 = c9
		goto cg
	}
	da = 20
	db = c4
	J = H + bB*da - da
	dc = c7
	dd = c8
	de = c6
	df = c5
ch:
	hU = *(*int32)(unsafe.Add(a, uint32(J)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(J)))
	dg = hY ^ db
	d = 8
	e = 255
	f = 2
	hZ = *(*int32)(unsafe.Add(a, uint32(dg&e<<(uint(f)%32))+uint32(_consts[17])))
	dh = int32(uint32(dg)>>(uint(d)%32)) ^ hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(dh&e<<(uint(f)%32))+uint32(_consts[17])))
	di = int32(uint32(dh)>>(uint(d)%32)) ^ h0
	h1 = *(*int32)(unsafe.Add(a, uint32(di&e<<(uint(f)%32))+uint32(_consts[17])))
	dj = int32(uint32(di)>>(uint(d)%32)) ^ h1
	h2 = *(*int32)(unsafe.Add(a, uint32(dj&e<<(uint(f)%32))+uint32(_consts[17])))
	dk = hX ^ (h2 ^ dd) ^ int32(uint32(dj)>>(uint(d)%32))
	h3 = *(*int32)(unsafe.Add(a, uint32(dk&e<<(uint(f)%32))+uint32(_consts[17])))
	dl = int32(uint32(dk)>>(uint(d)%32)) ^ h3
	h4 = *(*int32)(unsafe.Add(a, uint32(dl&e<<(uint(f)%32))+uint32(_consts[17])))
	dm = int32(uint32(dl)>>(uint(d)%32)) ^ h4
	h5 = *(*int32)(unsafe.Add(a, uint32(dm&e<<(uint(f)%32))+uint32(_consts[17])))
	dn = int32(uint32(dm)>>(uint(d)%32)) ^ h5
	h6 = *(*int32)(unsafe.Add(a, uint32(dn&e<<(uint(f)%32))+uint32(_consts[17])))
	do = hW ^ (h6 ^ dc) ^ int32(uint32(dn)>>(uint(d)%32))
	h7 = *(*int32)(unsafe.Add(a, uint32(do&e<<(uint(f)%32))+uint32(_consts[17])))
	dp = int32(uint32(do)>>(uint(d)%32)) ^ h7
	h8 = *(*int32)(unsafe.Add(a, uint32(dp&e<<(uint(f)%32))+uint32(_consts[17])))
	dq = int32(uint32(dp)>>(uint(d)%32)) ^ h8
	h9 = *(*int32)(unsafe.Add(a, uint32(dq&e<<(uint(f)%32))+uint32(_consts[17])))
	dr = int32(uint32(dq)>>(uint(d)%32)) ^ h9
	ia = *(*int32)(unsafe.Add(a, uint32(dr&e<<(uint(f)%32))+uint32(_consts[17])))
	ds = hV ^ (ia ^ de) ^ int32(uint32(dr)>>(uint(d)%32))
	ib = *(*int32)(unsafe.Add(a, uint32(ds&e<<(uint(f)%32))+uint32(_consts[17])))
	dt = int32(uint32(ds)>>(uint(d)%32)) ^ ib
	ic = *(*int32)(unsafe.Add(a, uint32(dt&e<<(uint(f)%32))+uint32(_consts[17])))
	du = int32(uint32(dt)>>(uint(d)%32)) ^ ic
	id = *(*int32)(unsafe.Add(a, uint32(du&e<<(uint(f)%32))+uint32(_consts[17])))
	dv = int32(uint32(du)>>(uint(d)%32)) ^ id
	ie = *(*int32)(unsafe.Add(a, uint32(dv&e<<(uint(f)%32))+uint32(_consts[17])))
	dw = hU ^ (ie ^ df) ^ int32(uint32(dv)>>(uint(d)%32))
	ig = *(*int32)(unsafe.Add(a, uint32(dw&e<<(uint(f)%32))+uint32(_consts[17])))
	dx = int32(uint32(dw)>>(uint(d)%32)) ^ ig
	ih = *(*int32)(unsafe.Add(a, uint32(dx&e<<(uint(f)%32))+uint32(_consts[17])))
	dy = int32(uint32(dx)>>(uint(d)%32)) ^ ih
	ii = *(*int32)(unsafe.Add(a, uint32(dy&e<<(uint(f)%32))+uint32(_consts[17])))
	dz = int32(uint32(dy)>>(uint(d)%32)) ^ ii
	ij = *(*int32)(unsafe.Add(a, uint32(dz&e<<(uint(f)%32))+uint32(_consts[17])))
	bC = int32(uint32(dz)>>(uint(d)%32)) ^ ij
	bD = J + 20
	aU = S + bB*-20
	goto ca
o:
	R = bx
	H = cP
	S = cQ
	goto d
p:
	R = bz
	H = cR
	S = cS
	goto d
q:
	R = bA
	H = cU
	S = cV
	goto d
cf:
	db = R
	J = H
	dc = x
	dd = x
	de = x
	df = x
	goto ch
cb:
	bE = bC
	v = bD
	dA = aU
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	B = 255
	y = 2
	il = *(*int32)(unsafe.Add(a, uint32((ik^bE)&B<<(uint(y)%32))+uint32(_consts[17])))
	w = 8
	dB = il ^ int32(uint32(bE)>>(uint(w)%32))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	in = *(*int32)(unsafe.Add(a, uint32((im^dB)&B<<(uint(y)%32))+uint32(_consts[17])))
	dC = int32(uint32(dB)>>(uint(w)%32)) ^ in
	io = int32(*(*uint8)(unsafe.Add(a, uint32(v+y))))
	ip = *(*int32)(unsafe.Add(a, uint32((io^dC)&B<<(uint(y)%32))+uint32(_consts[17])))
	dD = int32(uint32(dC)>>(uint(w)%32)) ^ ip
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	ir = *(*int32)(unsafe.Add(a, uint32((iq^dD)&B<<(uint(y)%32))+uint32(_consts[17])))
	dE = int32(uint32(dD)>>(uint(w)%32)) ^ ir
	is = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	it = *(*int32)(unsafe.Add(a, uint32((is^dE)&B<<(uint(y)%32))+uint32(_consts[17])))
	dF = int32(uint32(dE)>>(uint(w)%32)) ^ it
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	iv = *(*int32)(unsafe.Add(a, uint32((iu^dF)&B<<(uint(y)%32))+uint32(_consts[17])))
	dG = int32(uint32(dF)>>(uint(w)%32)) ^ iv
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	ix = *(*int32)(unsafe.Add(a, uint32((iw^dG)&B<<(uint(y)%32))+uint32(_consts[17])))
	dH = int32(uint32(dG)>>(uint(w)%32)) ^ ix
	dI = 7
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(v+dI))))
	iz = *(*int32)(unsafe.Add(a, uint32((iy^dH)&B<<(uint(y)%32))+uint32(_consts[17])))
	dJ = int32(uint32(dH)>>(uint(w)%32)) ^ iz
	dK = v + w
	bF = dA - w
	if uint32(dI) < uint32(bF) {
		bE = dJ
		v = dK
		dA = bF
		goto ci
	}
	aV = dJ
	C = dK
	D = bF
	goto cc
aC:
	m.G0 = V + 16
	m.StepsLeft = b
	return bM
}
func Fn2050(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bA, bB, bC, bD, bE, v, bF, bG, bH, bI, bJ, bK, c, d, ay int32
	var az, C, aA, bL, bM, bN, bO, bP, bQ, bR, g, bS, bT, aB, bU, bV int32
	var r, D, q, bW, aC, bX, aD, bY, bZ, Q, b0, b1, b2, b3, b4, E int32
	var b5, b6, b7, b8, b9, h, s, aE, aF, aG, ca, cb, cc, cd, ce, cf int32
	var cg, ae, ch, ci, af, aH, cj, F, j, R, ck, aI, cl, aJ, cm, cn int32
	var co, cp, cq, cr, aK, aL, cs, ag, ct, cu, aM, cv, cw, aN, ah, G int32
	var cx, aO, cy, cz, cA, aP, cB, cC, cD, cE, cF, cG, H, cH, cI, cJ int32
	var aQ, cK, cL, cM, cN, aR, aS, cO, S, T, aT, aU, cP, cQ, cR, aV int32
	var aW, e, U, ai, cS, aX, cT, cU, cV, cW, cX, aY, V, aj, cY, aZ int32
	var cZ, a0, c0, c1, a1, c2, c3, a2, ak, I, c4, a3, c5, c6, J, t int32
	var al, c7, u, c8, c9, a4, a5, da, W, X, db, a6, dc, dd, de, df int32
	var dg, a7, dh, di, Y, a8, dj, dk, dl, dm, dn, do, dp, a9, dq, dr int32
	var ba, K, ds, dt, am, bb, du, an, bc, ao, dv, bd, dw, dx, ap, dy int32
	var dz, dA, dB, dC, dD, dE, be, dF, dG, dH, bf, dI, Z, dJ, aa, bg int32
	var dK, dL, dM, dN, dO, w, dP, dQ, dR, dS, dT, dU, L, aq, ab, ar int32
	var bh, bi, dV, dW, dX, dY, dZ, d0, d1, as, d2, d3, x, ac, ad, at int32
	var d4, bj, bk, d5, d6, au, d7, d8, av, d9, ea, bl, eb, bm, ec, bn int32
	var bo, bp, ed, ee, ef, eg, eh, ei, y, ej, ek, el, bq, em, aw, en int32
	var eo, br, f, z, N, ep, eq, er, bs, es, i, O, et, bt, eu, ev int32
	var ew, ex, ey, ez, eA, bu, bv, eB, bw, eC, eD, bx, eE, eF, by, ax int32
	var P, eG, bz, eH, eI, eJ, k, l, n, o, p, eK, eL, eM, eN, eO int32
	var eP, A, eQ, eR, eS int32
	B = 0
	bA = m.G1
	if bA == 2 {
		goto n
	}
	c = l0
	d = l1
	ay = B
	az = B
	C = B
	aA = B
o:
	bL = m.G1
	if bL == 2 {
		goto p
	}
	g = B
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	r = ay
	D = az
	q = aA
s:
	bW = m.G1
	if D != 0 {
		goto t
	}
	aC = 1
u:
	if aC != 0 {
		goto v
	}
w:
	cM = m.G1
	cN = m.G1
	if cN != 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = int32(uint32(aR)>>22) & 127
	cO = *(*int32)(unsafe.Add(a, _consts[22]))
	S = aS
	T = aR
	aT = base.B2i32(aS != cO)
y:
	if aT != 0 {
		goto z
	}
	aU = 1
A:
	if aU != 0 {
		goto B
	}
	J = r
	t = S
	al = T
C:
	c7 = m.G1
	if c7 != 0 {
		goto D
	}
	u = base.B2i32(al&3145728 == 1048576)
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	W = J
	X = t
G:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 5) != 0 {
		goto H
	}
	Z = W
I:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 6) != 0 {
		goto J
	}
	aw = d
K:
	en = m.G1
	if en == 0 {
		goto L
	}
	br = Z
M:
	f = aw
	z = br
	N = X
c:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 7) != 0 {
		goto N
	}
O:
	er = m.G1
	if er == 0 {
		goto P
	}
	i = z
	O = N
Q:
	et = m.G1
	if O != 0 {
		goto R
	}
	bt = 1
S:
	if bt != 0 {
		goto T
	}
U:
	ex = m.G1
	ey = m.G1
	if ey != 0 {
		goto V
	}
	if i == 0 {
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = base.B2i32(uint32(i) <= uint32(ez-eA))
W:
	if bu != 0 {
		goto X
	}
	bv = 1
Y:
	if bv != 0 {
		goto Z
	}
aa:
	eD = m.G1
	if eD == 0 {
		goto ab
	}
b:
	eJ = m.G1
	if eJ == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
n:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bF
	d = bK
	ay = bG
	az = bH
	C = bI
	aA = bJ
	goto o
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = p
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 24
	m.StepsLeft = b
	return
p:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	g = bR
	goto q
r:
	bT = m.G0
	aB = bT - 16
	m.G0 = aB
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = bV
	D = base.B2i32(bU != 1)
	q = aB
	goto s
t:
	aC = bW
	goto u
v:
	bX = m.G1
	aD = 0
	if base.B2i32(bX == aD)|base.B2i32(g == aD) != 0 {
		goto ae
	}
af:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto ag
	}
ah:
	cL = m.G1
	if cL == 0 {
		goto b
	}
	goto w
ae:
	m.StepsLeft = b - 1
	Fn2053(m, c, r)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		k = d
		l = r
		n = D
		o = C
		p = 0
		goto a
	}
	goto af
ag:
	Q = 0
	b0 = m.G1
	if b0 == 2 {
		goto ai
	}
	h = c
	s = d
	aE = Q
	aF = Q
	aG = Q
aj:
	ca = m.G1
	if ca == 2 {
		goto ak
	}
	ae = Q
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	F = aE
	j = aF
	R = aG
an:
	ck = m.G1
	if R != 0 {
		goto ao
	}
	aI = 1
ap:
	if aI != 0 {
		goto aq
	}
ar:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto as
	}
	if j == 0 {
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = base.B2i32(uint32(j) <= uint32(cq-cr))
at:
	if aK != 0 {
		goto au
	}
	aL = 1
av:
	if aL != 0 {
		goto aw
	}
ax:
	cu = m.G1
	if cu == 0 {
		goto ay
	}
d:
	cA = m.G1
	if cA == 0 {
		goto az
	}
e:
	aQ = 1
	cK = m.G1
	if cK == aQ {
		k = d
		l = r
		n = D
		o = C
		p = aQ
		goto a
	}
	goto ah
ai:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h = b5
	s = b6
	aE = b9
	aF = b7
	aG = b8
	goto aj
f:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aP
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = F
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	goto e
ak:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ae = cg
	goto al
am:
	ci = m.G0
	af = ci - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+68))
	F = af
	j = aH
	R = base.B2i32(uint32(aH) <= uint32(cj))
	goto an
ao:
	aI = ck
	goto ap
aq:
	cl = m.G1
	aJ = 0
	if base.B2i32(cl == aJ)|base.B2i32(ae == aJ) != 0 {
		goto aA
	}
aB:
	cn = m.G1
	if cn == 0 {
		goto d
	}
	goto ar
aA:
	m.StepsLeft = b - 1
	Fn1960(m, h, s)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aP = 0
		goto f
	}
	goto aB
as:
	aK = R
	goto at
au:
	aL = co
	goto av
aw:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ae == 1) != 0 {
		goto aC
	}
aD:
	goto ax
aC:
	ag = 1
	m.StepsLeft = b - 1
	Fn1962(m, h, 0, j, ag)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == ag {
		aP = ag
		goto f
	}
	goto aD
ay:
	aM = s + 16
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cv&32 != 0 {
		goto aE
	}
	aN = aM
aF:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(ah) < uint32(j) {
		goto aG
	}
	G = j
aH:
	if G != 0 {
		goto aI
	}
aJ:
	if uint32(j) <= uint32(ah) {
		goto g
	}
	aO = j - G
	if aO == 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryFill(m, cy+G, int32(0), aO)
g:
	cz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j + cz
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	goto d
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cw
	goto aF
aG:
	G = ah
	goto aH
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, cx, aN, G)
	goto aJ
az:
	m.G0 = F + 16
	goto e
x:
	S = D
	T = C
	aT = C
	goto y
z:
	aU = cM
	goto A
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 2) != 0 {
		goto aK
	}
aL:
	cR = m.G1
	if cR == 0 {
		goto aM
	}
	e = r
	U = S
	ai = T
aN:
	cS = m.G1
	if U != 0 {
		goto aO
	}
	aX = 1
aP:
	if aX != 0 {
		goto aQ
	}
aR:
	cW = m.G1
	if cW == 0 {
		goto aS
	}
	V = U
	aj = ai
aT:
	cY = m.G1
	if V != 0 {
		goto aU
	}
	aZ = 1
aV:
	if aZ != 0 {
		goto aW
	}
aX:
	c1 = m.G1
	if c1 == 0 {
		goto aY
	}
	J = e
	t = V
	al = aj
	goto C
aK:
	m.StepsLeft = b - 1
	Fn2052(m, c, r)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		k = d
		l = r
		n = S
		o = T
		p = 2
		goto a
	}
	goto aL
aM:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aW
	U = base.B2i32(uint32(aW) <= uint32(aV))
	ai = aV
	goto aN
aO:
	aX = cS
	goto aP
aQ:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 3) != 0 {
		goto aZ
	}
a0:
	cV = m.G1
	if cV == 0 {
		goto b
	}
	goto aR
aZ:
	m.StepsLeft = b - 1
	Fn1960(m, c, d)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = d
		l = e
		n = U
		o = ai
		p = 3
		goto a
	}
	goto a0
aS:
	if e == 0 {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = base.B2i32(uint32(e) <= uint32(cX-aY))
	aj = aY
	goto aT
aU:
	aZ = cY
	goto aV
aW:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto a1
	}
a2:
	goto aX
a1:
	a0 = 1
	m.StepsLeft = b - 1
	Fn1962(m, c, 0, e, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == a0 {
		k = d
		l = e
		n = V
		o = aj
		p = 4
		goto a
	}
	goto a2
aY:
	a1 = d + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c2&32 != 0 {
		goto a3
	}
	a2 = a1
a4:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ak) < uint32(e) {
		goto a5
	}
	I = e
a6:
	if I != 0 {
		goto a7
	}
a8:
	if uint32(e) <= uint32(ak) {
		goto h
	}
	a3 = e - I
	if a3 == 0 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, c5+I, int32(0), a3)
h:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + c6
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	goto b
a3:
	c3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = c3
	goto a4
a5:
	I = ak
	goto a6
a7:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, c4, a2, I)
	goto a8
D:
	u = al
	goto E
F:
	if u != 0 {
		f = d
		z = J
		N = t
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if c9 == t {
		f = d
		z = J
		N = t
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[24]))
	a5 = base.B2i32(a4 == t)
	if a4 == t {
		f = d
		z = J
		N = a5
		goto c
	}
	da = *(*int32)(unsafe.Add(a, _consts[25]))
	W = da
	X = a5
	goto G
H:
	a6 = 0
	dc = m.G1
	if dc == 2 {
		goto a9
	}
	Y = W
	a8 = a6
ba:
	dj = m.G1
	if dj == 2 {
		goto bb
	}
	a9 = a6
bc:
	dq = m.G1
	if dq == 0 {
		goto bd
	}
	K = a8
be:
	ds = m.G1
	if ds == 0 {
		goto bf
	}
	ao = Y
bg:
	dv = m.G1
	bd = 0
	if base.B2i32(dv == bd)|base.B2i32(a9 == bd) != 0 {
		goto bh
	}
bi:
	dx = m.G1
	if dx == 0 {
		goto bj
	}
	ap = ao
i:
	dy = m.G1
	if dy == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dI = m.G1
	if dI == 1 {
		k = d
		l = W
		n = X
		o = u
		p = 5
		goto a
	}
	Z = bf
	goto I
a9:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	di = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Y = dh
	a8 = di
	goto ba
bl:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ao
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = K
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	bf = 0
	goto j
bb:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a9 = dp
	goto bc
bd:
	dr = m.G0
	ba = dr - 16
	m.G0 = ba
	K = ba
	goto be
bf:
	if Y == 0 {
		goto bm
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y+68)))
	am = dt & 16777215
	bb = base.B2i32(255 < uint32(am))
	if bb == 0 {
		goto bn
	}
	bc = bb
bo:
	*(*int32)(unsafe.Add(a, uint32(K))) = am
	ao = bc
	goto bg
bm:
	ap = 2
	goto i
bn:
	du = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	an = Fn3994(m, du, am)
	a = m.M
	b = m.StepsLeft
	if an != 2 {
		ap = an
		goto i
	}
	bc = an
	goto bo
bh:
	m.StepsLeft = b - 1
	Fn5066(m, 25183959, K)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto bl
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.G0 = K + 16
	bf = ap
	goto j
J:
	aa = 0
	bg = 2
	dK = m.G1
	if dK == bg {
		goto bp
	}
	L = d
	aq = Z
	ab = aa
	ar = bg
	bh = aa
	bi = aa
bq:
	dV = m.G1
	if dV == 2 {
		goto br
	}
	as = aa
bs:
	d2 = m.G1
	if d2 == 0 {
		goto bt
	}
	ac = aq
	ad = bh
	at = bi
bu:
	d4 = m.G1
	bj = 0
	if base.B2i32(d4 == bj)|base.B2i32(as == bj) != 0 {
		goto bv
	}
	au = ac
bw:
	d7 = m.G1
	if d7 == 0 {
		goto bx
	}
	av = ab
by:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(as == 1) != 0 {
		goto bz
	}
	bm = L
bA:
	ec = m.G1
	if ec == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	em = m.G1
	if em == 1 {
		k = d
		l = Z
		n = X
		o = u
		p = 6
		goto a
	}
	aw = bq
	goto K
bp:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 24
	dO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	L = dP
	aq = dU
	ab = dQ
	ar = dR
	bh = dS
	bi = dT
	goto bq
l:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bp
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = at
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	bq = 0
	goto k
br:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	as = d1
	goto bs
bt:
	d3 = m.G0
	x = d3 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = L
	ac = x + 12
	ad = x
	at = x + 8
	goto bu
bv:
	bk = 1
	m.StepsLeft = b - 1
	d5 = Fn10482(m, bk, ac, at, ab, ar)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bk {
		bn = ac
		bo = ab
		bp = 0
		goto l
	}
	au = d5
	goto bw
bx:
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	av = d8
	goto by
bz:
	m.StepsLeft = b - 1
	ea = Fn10483(m, av, L, au)
	a = m.M
	b = m.StepsLeft
	bl = 1
	eb = m.G1
	if eb == bl {
		bn = au
		bo = av
		bp = bl
		goto l
	}
	bm = ea
	goto bA
bB:
	m.G0 = ad + 16
	bq = bm
	goto k
L:
	eo = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	br = eo
	goto M
N:
	m.StepsLeft = b - 1
	Fn2053(m, c, z)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		k = f
		l = z
		n = N
		o = u
		p = 7
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	es = *(*int32)(unsafe.Add(a, uint32(c)+68))
	i = bs
	O = base.B2i32(uint32(bs) <= uint32(es))
	goto Q
R:
	bt = et
	goto S
T:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 8) != 0 {
		goto bC
	}
bD:
	ew = m.G1
	if ew == 0 {
		goto b
	}
	goto U
bC:
	m.StepsLeft = b - 1
	Fn1960(m, c, f)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		k = f
		l = i
		n = O
		o = u
		p = 8
		goto a
	}
	goto bD
V:
	bu = O
	goto W
X:
	bv = ex
	goto Y
Z:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 9) != 0 {
		goto bE
	}
bF:
	goto aa
bE:
	bw = 1
	m.StepsLeft = b - 1
	Fn1962(m, c, 0, i, bw)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bw {
		k = f
		l = i
		n = O
		o = u
		p = 9
		goto a
	}
	goto bF
ab:
	bx = f + 16
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eE&32 != 0 {
		goto bG
	}
	by = bx
bH:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ax) < uint32(i) {
		goto bI
	}
	P = i
bJ:
	if P != 0 {
		goto bK
	}
bL:
	if uint32(i) <= uint32(ax) {
		goto m
	}
	bz = i - P
	if bz == 0 {
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, eH+P, int32(0), bz)
m:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + eI
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	goto b
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = eF
	goto bH
bI:
	P = ax
	goto bJ
bK:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, eG, by, P)
	goto bL
ac:
	m.G0 = q + 16
	goto ad
}
func Fn2298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bu, bv, bw, bx, by, e, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, v, w, F, G, H, x, I, aK, aL, ai, aM, bK, bL, bM int32
	var bN, bO, bP, bQ, k, bR, aN, aO, aj, h, bS, ak, o, y, z, J int32
	var K, A, L, N, O, bT, aP, bU, bV, al, am, an, ao, bW, aQ, ap int32
	var aR, aq, ar, bX, P, bY, aS, bZ, b0, c, as, aT, B, b1, aU, at int32
	var l, b2, aV, au, Q, aW, R, b3, b4, b5, aX, av, S, aY, aZ, b6 int32
	var a0, b7, a1, T, aw, a2, ax, b8, ay, a3, a4, n, b9, a5, ca, a6 int32
	var a7, U, V, W, X, a8, a9, ba, az, aA, Y, cb, cc, cd, Z, ce int32
	var aa, cf, bb, i, f, aB, cg, ch, aC, ci, cj, bc, C, ck, cl, cm int32
	var bd, D, aD, E, cn, ab, co, cp, cq, ac, cr, be, bf, bg, bh, cs int32
	var aE, ct, bi, p, ad, ae, cu, aF, cv, cw, cx, cy, cz, bj, cA, cB int32
	var d, af, cC, cD, cE, cF, cG, cH, cI, bk, cJ, cK, ag, bl, cL, cM int32
	var bm, ah, cN, bn, cO, aG, aH, aI, cP, bo, cQ, cR, bp, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, bq, c0, c1, c2, aJ, c3, br, bs, c4, bt, c5 int32
	var q, r, s, t, u, c6, c7, c8, c9, da, db, g, dc, dd, de int32
	j = 0
	bu = m.G1
	if bu == 2 {
		goto h
	}
	v = l0
	w = l1
	F = l2
	G = l3
	H = l4
	x = l5
	I = l6
	aK = j
	aL = j
	ai = j
	aM = j
i:
	bK = m.G1
	if bK == 2 {
		goto j
	}
	k = j
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	aj = aL
	h = aM
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	A = v
	L = aK
	N = aj
	O = ai
o:
	bT = m.G1
	aP = 0
	if base.B2i32(bT == aP)|base.B2i32(k == aP) != 0 {
		goto p
	}
q:
	bV = m.G1
	if bV == 0 {
		ap = A
		aR = L
		aq = N
		ar = O
		goto r
	}
	al = A
	am = L
	an = N
	ao = O
s:
	bW = m.G1
	if w != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ == 0 {
		c = al
		as = am
		aT = an
		B = ao
		goto v
	}
	ap = al
	aR = am
	aq = an
	ar = ao
r:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	P = aR
x:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
z:
	b0 = m.G1
	if b0 == 0 {
		bt = P
		goto A
	}
	c = ap
	as = P
	aT = aq
	B = ar
v:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	az = as
	aA = aT
	Y = B
C:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	Z = az
E:
	ce = m.G1
	if ce != 0 {
		goto F
	}
	aa = base.B2i32(Z == 0)
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	bb = aa
I:
	i = Z
	f = bb
	aB = Y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto K
	}
	aC = aB
L:
	ci = m.G1
	if ci == 0 {
		goto M
	}
	C = aC
N:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 3) != 0 {
		goto O
	}
P:
	cm = m.G1
	if cm == 0 {
		goto Q
	}
	D = i
	aD = f
	E = C
f:
	cn = m.G1
	if cn != 0 {
		goto R
	}
	ab = D
S:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 4) != 0 {
		goto T
	}
	ac = D
U:
	cr = m.G1
	if ac != 0 {
		goto V
	}
	be = 1
W:
	if be == 0 {
		i = ac
		f = ab
		aB = E
		goto J
	}
	bf = ac
	bg = ab
	bh = E
X:
	cs = m.G1
	if cs == 0 {
		goto Y
	}
	bi = bf
Z:
	p = bi
	ad = bg
	ae = bh
b:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(k == 5) != 0 {
		goto aa
	}
	br = p
ab:
	bs = br
ac:
	c4 = m.G1
	if c4 == 0 {
		goto ad
	}
ae:
	bt = bs
A:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 44
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = bz
	w = bJ
	F = bA
	G = bB
	H = bC
	x = bD
	I = bE
	aK = bG
	aL = bF
	ai = bH
	aM = bI
	goto i
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = u
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = h
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 44
	m.StepsLeft = b
	return 0
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	k = bQ
	goto k
l:
	aN = m.G0
	aO = aN - 32
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aj = aN
	h = aO
	goto m
n:
	if v == 0 {
		goto ag
	}
	ak = 25285020
	o = int32(*(*uint8)(unsafe.Add(a, uint32(v)+93)))
	y = o - 109
	switch y {
	case 0:
		goto ah
	case 1, 2, 3, 4, 5, 6, 7, 8:
		z = ak
		J = o
		K = y
		goto c
	case 9:
		al = v
		am = ak
		an = o
		ao = y
		goto s
	default:
	}
	if o != 186 {
		z = ak
		J = o
		K = y
		goto c
	}
ah:
	z = 25290756
	J = o
	K = y
c:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	A = h + 16
	L = z
	N = J
	O = K
	goto o
ag:
	z = 25315852
	J = aj
	K = ai
	goto c
p:
	m.StepsLeft = b - 1
	Fn2236(m, 21, 25215231, A)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		q = A
		r = L
		s = N
		t = O
		u = 0
		goto a
	}
	goto q
t:
	aQ = bW
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 152486
	*(*int32)(unsafe.Add(a, uint32(h))) = 25261302
	P = 21
	goto x
y:
	m.StepsLeft = b - 1
	Fn2236(m, 21, 25302969, h)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bZ = m.G1
	if bZ == aS {
		q = ap
		r = P
		s = aq
		t = ar
		u = aS
		goto a
	}
	goto z
B:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if aU == 0 {
		goto ai
	}
	a8 = as
	a9 = aU
	ba = B
aj:
	az = a8
	aA = a9
	Y = ba
	goto C
ai:
	at = 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b2 = base.B2i32(l <= 0)
	if l <= 0 {
		U = at
		V = b2
		W = l
		X = B
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 1 {
		goto ak
	}
	ay = at
	a3 = B
	a4 = j
al:
	n = *(*int32)(unsafe.Add(a, uint32(aV+a4<<4)+4))
	b9 = base.B2i32(n == 0)
	if n == 0 {
		U = ay
		V = n
		W = b9
		X = a3
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ca
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if a6 != 0 {
		goto am
	}
	a7 = ay
an:
	U = a7
	V = n
	W = a6
	X = a5
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(U)
	a8 = V
	a9 = W
	ba = X
	goto aj
ak:
	au = at
	Q = aV + 20
	aW = j
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if R != 0 {
		goto ap
	}
	av = au
aq:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	aY = 0
	aZ = base.B2i32(S == aY)
	if aZ == aY {
		goto ar
	}
	T = av
	aw = aZ
as:
	a2 = Q + 32
	ax = aW + 2
	if l&2147483646 != ax {
		au = T
		Q = a2
		aW = ax
		goto ao
	}
	b8 = base.B2i32(l&1 == 0)
	if l&1 == 0 {
		U = T
		V = a2
		W = b8
		X = aw
		goto d
	}
	ay = T
	a3 = aw
	a4 = ax
	goto al
ap:
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if b5 != 0 {
		goto at
	}
	aX = au
au:
	av = aX
	goto aq
at:
	aX = 0
	goto au
ar:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = a0
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if b7 != 0 {
		goto av
	}
	a1 = av
aw:
	T = a1
	aw = a0
	goto as
av:
	a1 = 0
	goto aw
am:
	a7 = 0
	goto an
D:
	m.StepsLeft = b - 1
	cc = Fn2502(m, c, w, F, G, H, x, I)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = c
		r = az
		s = aA
		t = Y
		u = 2
		goto a
	}
	Z = cc
	goto E
F:
	aa = aA
	goto G
H:
	if aa != 0 {
		bf = Z
		bg = aa
		bh = Y
		goto X
	}
	bb = 0
	goto I
K:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if ch != 0 {
		p = i
		ad = f
		ae = aB
		goto b
	}
	aC = base.B2i32(i != 513)
	goto L
M:
	if aC != 0 {
		goto ax
	}
	cj = base.B2i32(25 <= f)
	if !(25 <= f) {
		D = f + 1
		aD = f
		E = cj
		goto f
	}
ax:
	bc = base.B2i32(i != 17)
	if i != 17 {
		p = i
		ad = f
		ae = bc
		goto b
	}
	C = bc
	goto N
O:
	m.StepsLeft = b - 1
	Fn2503(m, c, -1, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		q = c
		r = i
		s = f
		t = C
		u = 3
		goto a
	}
	goto P
Q:
	bd = base.B2i32(f == 0)
	if f == 0 {
		D = 1
		aD = bd
		E = C
		goto f
	}
	p = 17
	ad = bd
	ae = C
	goto b
R:
	ab = aD
	goto S
T:
	m.StepsLeft = b - 1
	cp = Fn2502(m, c, w, F, G, H, x, I)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		q = c
		r = D
		s = ab
		t = E
		u = 4
		goto a
	}
	ac = cp
	goto U
V:
	be = cr
	goto W
Y:
	aE = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if ct == aE {
		bs = aE
		goto ac
	}
	bi = aE
	goto Z
aa:
	aF = 0
	cv = m.G1
	if cv == 2 {
		goto ay
	}
	d = c
	af = p
az:
	cC = m.G1
	if cC == 2 {
		goto aA
	}
	bk = aF
aB:
	cJ = m.G1
	if cJ == 0 {
		goto aC
	}
	ag = aF
	bl = aF
aD:
	cL = m.G1
	if cL == 0 {
		goto aE
	}
	aI = af
aF:
	cP = m.G1
	bo = 0
	if base.B2i32(cP == bo)|base.B2i32(bk == bo) != 0 {
		goto aG
	}
aH:
	cR = m.G1
	if cR == 0 {
		goto aI
	}
	bp = aI
aJ:
	cS = m.G1
	if cS == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c3 = m.G1
	if c3 == 1 {
		q = c
		r = p
		s = ad
		t = ae
		u = 5
		goto a
	}
	br = aJ
	goto ab
ay:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	cB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	d = cA
	af = cB
	goto az
aL:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aI
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	aJ = 0
	goto e
aA:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bk = cI
	goto aB
aC:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	ag = cK
	bl = base.B2i32(af == 3082)
	goto aD
aE:
	if bl|ag&255 == 0 {
		bp = af
		goto aJ
	}
	cM = base.B2i32(ag&255 == 0)
	if ag&255 == 0 {
		aH = cM
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if bm != 0 {
		aH = bm
		goto g
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = ah
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(ah)
	cN = *(*int32)(unsafe.Add(a, uint32(d)+328))
	bn = cN - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bn
	if bn == ah {
		goto aM
	}
	aG = ah
aN:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aG)
	aH = aG
g:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	aI = aH
	goto aF
aM:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	aG = cO
	goto aN
aG:
	m.StepsLeft = b - 1
	Fn2319(m, d, 7)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aL
	}
	goto aH
aI:
	aJ = 7
	goto e
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aJ = bp & cT
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 0
	goto ae
af:
	m.G0 = h + 32
	m.StepsLeft = b
	return bt
}
func Fn2337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bj, bk, bl, bm, bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, p, X, Y, Z, as, at, au, av, aw, ax, ay, bz, bA, bB int32
	var bC, bD, bE, bF, q, bG, bH, az, bI, bJ, aA, aa, r, h, bK, bL int32
	var ab, u, bM, aB, bN, aC, aD, aE, ac, I, J, K, aF, aG, aH, bO int32
	var aI, aJ, bP, bQ, bR, bS, bT, ad, ae, L, bU, bV, v, N, w, bW int32
	var aK, aL, bX, bY, O, bZ, af, b0, b1, e, P, f, b2, aM, aN, b3 int32
	var aO, aP, ag, b4, b5, aQ, b6, ah, b7, ai, b8, aR, b9, aS, x, y int32
	var ca, aT, cb, cc, cd, aj, ce, ak, cf, cg, ch, aU, z, Q, ci, cj int32
	var aV, al, aW, aX, ck, cl, R, S, cm, aY, cn, aZ, co, cp, a0, a1 int32
	var a2, a3, a4, a5, s, i, t, cq, l, cr, cs, a6, a7, A, ct, cu int32
	var am, an, cv, cw, n, T, cx, cy, ao, cz, B, C, D, E, cA, cB int32
	var cC, cD, cE, cF, d, cG, cH, cI int32
	var F, cJ, cK, cL, cM, cN, a8, a9, ba, bb, bc, ap, bd, be, bf, G int64
	var aq, U, o, bg, bh, g, cO, V, bi, j, W, ar, H int64
	k = 0
	F = 0
	bj = m.G1
	if bj == 2 {
		goto g
	}
	p = l0
	X = l1
	Y = l2
	Z = l3
	as = k
	at = k
	au = k
	av = k
	a8 = F
	aw = k
	a9 = F
	ax = k
	ay = k
	ba = F
	bb = F
	bc = F
h:
	bz = m.G1
	if bz == 2 {
		goto i
	}
	q = k
j:
	bG = m.G1
	if bG == 0 {
		goto k
	}
	aa = as
	r = at
	h = av
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	aC = X
	aD = aa
	aE = au
	bf = a8
	ac = aw
	G = a9
	I = ax
	J = ay
	aq = ba
	U = bc
n:
	K = aC
	aF = aD
	aG = r
	aH = aE
	o = bf
	bg = bb
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto p
	}
	ad = aF
	ae = aG
	L = aH
	g = bg
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	v = ad
	N = ae
	w = L
s:
	bW = m.G1
	aK = 0
	if base.B2i32(bW == aK)|base.B2i32(q == aK) != 0 {
		goto t
	}
	O = N
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	e = v
	P = O
	f = w
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	ag = P
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
	ah = ag
A:
	b7 = m.G1
	if b7 == 0 {
		z = ah
		Q = f
		goto d
	}
	ai = ah
e:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	x = ai
	y = f
C:
	ca = m.G1
	if x != 0 {
		goto D
	}
	aT = 1
E:
	if aT != 0 {
		goto F
	}
	ak = x
G:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(q == 3) != 0 {
		goto H
	}
	aU = ak
I:
	z = aU
	Q = y
d:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	aV = e
K:
	al = aV
	aW = z
	aX = Q
L:
	ck = m.G1
	if ck == 0 {
		goto M
	}
	a3 = al
	a4 = aW
	a5 = aX
	bi = g
N:
	s = a3
	i = a4
	t = a5
	j = bi
a:
	cq = m.G1
	if cq == 0 {
		goto O
	}
	am = s
	an = t
P:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(q == 4) != 0 {
		goto Q
	}
R:
	n = i
	T = an
	W = j
c:
	cx = m.G1
	if cx == 0 {
		goto S
	}
T:
	ao = n
f:
	cz = m.G1
	if cz == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 84
	bn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cK = *(*int64)(unsafe.Add(a, uint32(c)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cL = *(*int64)(unsafe.Add(a, uint32(c)+60))
	cM = *(*int64)(unsafe.Add(a, uint32(c)+68))
	cN = *(*int64)(unsafe.Add(a, uint32(c)+76))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = bo
	X = by
	Y = bp
	Z = bq
	as = br
	at = bs
	au = bt
	av = bu
	a8 = cJ
	aw = bv
	a9 = cK
	ax = bw
	ay = bx
	ba = cL
	bb = cM
	bc = cN
	goto h
b:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = E
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = U
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 84
	m.StepsLeft = b
	return 0
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	q = bF
	goto j
k:
	bH = m.G0
	az = bH - 16
	m.G0 = az
	bI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)+36))
	aa = base.B2i32(0 < aA)
	r = aA
	h = az
	goto l
m:
	if aa == 0 {
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	bM = base.B2i32(r < u)
	if r < u {
		goto W
	}
	aB = u
X:
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	ap = base.I64_extend_i32_s(r)
	bd = ap * base.I64_extend_i32_u(X)
	be = bd - ap
	aC = base.I32_wrap_i64(be)
	aD = ab
	aE = bM
	bf = be
	ac = u
	G = base.I64_extend_i32_s(u)
	I = aB
	J = bN
	aq = ap
	U = bd
	goto n
V:
	ao = 0
	goto f
W:
	aB = r
	goto X
p:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aI
	bh = base.I64_div_s(o, G)
	aJ = base.I32_wrap_i64(bh)
	bP = *(*int32)(unsafe.Add(a, _consts[27]))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+36))
	bT = base.I32_div_u_s(bP, bS)
	ad = aJ
	ae = aI
	L = base.B2i32(aJ == bT)
	g = bh
	goto q
r:
	if L != 0 {
		n = ae
		T = L
		W = g
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(J)+220))
	v = ad + 1
	N = h + 12
	w = bV
	goto s
t:
	aL = 0
	m.StepsLeft = b - 1
	bX = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, v, N, aL)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		B = v
		C = N
		D = w
		H = g
		E = aL
		goto b
	}
	O = bX
	goto u
v:
	if O != 0 {
		s = v
		i = O
		t = w
		j = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+28)))
	e = af
	P = base.B2i32(b1&4 == 0)
	f = b0
	goto w
x:
	if P != 0 {
		ai = P
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b3 = base.B2i32(uint32(aM) < uint32(aN))
	if uint32(aM) < uint32(aN) {
		ai = b3
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aP = base.B2i32(aO == 0)
	if aO == 0 {
		al = e
		aW = aP
		aX = f
		goto L
	}
	ag = aP
	goto y
z:
	m.StepsLeft = b - 1
	b5 = Fn2342(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b6 = m.G1
	if b6 == aQ {
		B = e
		C = ag
		D = f
		H = g
		E = aQ
		goto b
	}
	ah = b5
	goto A
B:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if aR != 0 {
		s = e
		i = aR
		t = f
		j = g
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+156))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+168))
	x = base.B2i32(uint32(b9) <= uint32(aS))
	y = aS
	goto C
D:
	aT = ca
	goto E
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(q == 2) != 0 {
		goto Y
	}
	aj = x
Z:
	ce = m.G1
	if ce == 0 {
		z = aj
		Q = y
		goto d
	}
	ak = aj
	goto G
Y:
	m.StepsLeft = b - 1
	cc = Fn2343(m, e)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		B = e
		C = x
		D = y
		H = g
		E = 2
		goto b
	}
	aj = cc
	goto Z
H:
	m.StepsLeft = b - 1
	cg = Fn2344(m, e)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		B = e
		C = ak
		D = y
		H = g
		E = 3
		goto b
	}
	aU = cg
	goto I
J:
	if z != 0 {
		s = e
		i = z
		t = Q
		j = g
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = cj
	goto K
M:
	cO = base.I64_rem_s(o, aq)
	cl = *(*int32)(unsafe.Add(a, uint32(al)+4))
	V = G * g
	R = cl - base.I32_wrap_i64(V) + K
	if I != 0 {
		goto aa
	}
ab:
	S = 0
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(S)
	if Z != 0 {
		s = R
		i = S
		t = aY
		j = V
		goto a
	}
	cn = base.B2i32(o != 0)
	if o != 0 {
		s = R
		i = S
		t = cn
		j = V
		goto a
	}
	aZ = R + 28
	co = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cp)+48))
	a1 = 16711935
	a2 = base.I32_rotr(a0&a1, int32(8)) | base.I32_rotr(a0, int32(24))&a1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a2
	a3 = a2
	a4 = S
	a5 = aZ
	bi = V
	goto N
aa:
	base.MemoryCopy(m, R, base.I32_wrap_i64(cO)+Y, I)
	goto ab
O:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cr = base.B2i32(l == 0)
	if l == 0 {
		n = i
		T = cr
		W = j
		goto c
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	a6 = 0
	a7 = base.B2i32(cs&32 == a6)
	if a7 != a6 {
		am = l
		an = a7
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+144))
	*(*int32)(unsafe.Add(a, uint32(A)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(A)+128))
	*(*int32)(unsafe.Add(a, uint32(A)+128)) = cu - 1
	n = i
	T = A
	W = j
	goto c
Q:
	m.StepsLeft = b - 1
	Fn2304(m, am)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		B = am
		C = i
		D = an
		H = j
		E = 4
		goto b
	}
	goto R
S:
	if n != 0 {
		ao = n
		goto f
	}
	ar = o + G
	cy = base.B2i32(ar < U)
	if ar < U {
		K = K + ac
		aF = cy
		aG = n
		aH = T
		o = ar
		bg = W
		goto o
	}
	goto T
U:
	m.G0 = h + 16
	m.StepsLeft = b
	return ao
}
func Fn2680(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bb, bc, bd, be, bf, e, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, d, au, av, aw, ax, ay, az, aA, ag, aB, bq, br, bs, bt, bu int32
	var bv, bw, k, bx, by, H, ah, o, ai, aC, aj, I, aD, aE, ak, aF int32
	var aG, aH, bz, aI, aJ, aK, al, J, aL, K, aM, bA, bB, bC, bD, aN int32
	var aO, am, an, bE, ao, bF, aP, ap, aQ, bG, bH, L, l, c, N, O int32
	var h, i, n, p, bI, aR, bJ, bK, P, bL, bM, aS, bN, bO, Q, R int32
	var S, bP, bQ, aT, bR, T, bS, aU, aV, bT, bU, U, V, q, bV, bW int32
	var bX, W, bY, bZ, b0, b1, X, Y, b2, b3, b4, r, b5, aW, aX, b6 int32
	var aY, Z, aZ, a0, a1, a2, aq, a3, aa, ab, s, b7, b8, a4, b9, ar int32
	var ac, ca, cb, ad, cc, cd, ce, a5, cf, cg, a6, a7, ae, as, ch, at int32
	var ci, cj, a8, t, ck, u, v, w, x, y, z, A, B, C, cl, cm int32
	var cn, co, cp, cq, f, cr, cs, ct int32
	var a9, cu, cv, ba, af, cw, D, j, cx, E, cy, cz, F, G int64
	g = 0
	a9 = 0
	bb = m.G1
	if bb == 2 {
		goto d
	}
	d = l0
	au = g
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
	ag = g
	aB = g
	ba = a9
	af = a9
e:
	bq = m.G1
	if bq == 2 {
		goto f
	}
	k = g
g:
	bx = m.G1
	if bx == 0 {
		goto h
	}
	L = au
	l = av
	c = aw
	N = ax
	O = ay
	h = az
	i = aA
	n = ag
	p = aB
	D = ba
i:
	bI = m.G1
	aR = 0
	if base.B2i32(bI == aR)|base.B2i32(k == aR) != 0 {
		goto j
	}
	P = L
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	Q = P
	R = N
	S = O
	j = D
m:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	T = Q
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
	U = T
	V = R
	q = S
	E = af
q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
	W = U
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	X = W
	Y = V
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 3) != 0 {
		goto v
	}
	r = X
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	aY = l
	Z = Y
	aZ = h
	a0 = i
	a1 = n
y:
	a2 = d
	aq = aY
	a3 = q
	aa = aZ
	ab = a0
	s = a1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
	ar = a2
	ac = a3
B:
	ca = m.G1
	if ca == 0 {
		goto C
	}
	ad = ar
D:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
	a5 = ad
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	a6 = ab
	a7 = s
H:
	ae = a6
	as = a7
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
K:
	cj = m.G1
	if cj != 0 {
		goto L
	}
	a8 = r | as
M:
	t = a8
b:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 56
	bf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cu = *(*int64)(unsafe.Add(a, uint32(e)+40))
	cv = *(*int64)(unsafe.Add(a, uint32(e)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bg
	au = bp
	av = bh
	aw = bi
	ax = bj
	ay = bk
	az = bl
	aA = bm
	ag = bn
	aB = bo
	ba = cu
	af = cv
	goto e
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = C
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = G
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 56
	m.StepsLeft = b
	return 0
f:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	k = bw
	goto g
h:
	by = m.G0
	H = by - 16
	m.G0 = H
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+52))
	cw = *(*int64)(unsafe.Add(a, uint32(o)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+168))
	aj = aC - 200
	if aj <= 0 {
		am = ai
		an = ag
		goto c
	}
	I = aC - 201
	aD = base.I32_div_u_s(I, int32(200))
	aE = 3
	if aD&aE != aE {
		goto O
	}
	aK = aj
	al = ai
P:
	if uint32(I) < 600 {
		am = al
		an = I
		goto c
	}
	J = aK - 600
	aL = al
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J + ah
	aM = 600
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K+aM))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(K+200))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(K+400))))
	aN = bB + (bC + (aL + bA + bD))
	aO = 800
	if aO < J+aM {
		J = J - aO
		aL = aN
		goto Q
	}
	am = aN
	an = I
c:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	ao = 8
	bF = bE | ao
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(bF)
	aP = *(*int32)(unsafe.Add(a, uint32(o)+68))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = 16711935
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = base.I32_rotr(ap&aQ, ao) | base.I32_rotr(ap, int32(24))&aQ
	bG = *(*int32)(unsafe.Add(a, uint32(aP)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	L = aP
	l = ap
	c = o
	N = bH
	O = H + ao
	h = am
	i = ah
	n = an
	p = H
	D = cw
	goto i
O:
	ak = aj
	aF = (aD + 1) & 3
	aG = ai
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = ak - 200
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ak+ah))))
	aI = aG + bz
	aJ = aF - 1
	if aJ != 0 {
		ak = aH
		aF = aJ
		aG = aI
		goto R
	}
	aK = aH
	al = aI
	goto P
j:
	m.StepsLeft = b - 1
	bJ = m.T0[N].(func(*base.Module, int32, int32, int32, int64) int32)(m, L, O, 4, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		u = d
		v = L
		w = l
		x = N
		y = O
		z = h
		A = i
		B = n
		F = D
		G = af
		C = 0
		goto a
	}
	P = bJ
	goto k
l:
	if P != 0 {
		t = P
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+168))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(aS)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Q = aS
	R = bO
	S = bM
	j = D + 4
	goto m
n:
	m.StepsLeft = b - 1
	bQ = m.T0[R].(func(*base.Module, int32, int32, int32, int64) int32)(m, Q, i, S, j)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bR = m.G1
	if bR == aT {
		u = d
		v = Q
		w = l
		x = R
		y = S
		z = h
		A = i
		B = n
		F = j
		G = af
		C = aT
		goto a
	}
	T = bQ
	goto o
p:
	if T != 0 {
		t = T
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cx = *(*int64)(unsafe.Add(a, uint32(c)+168))
	aV = 16711935
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = base.I32_rotr(h, int32(24))&aV | base.I32_rotr(h&aV, int32(8))
	bT = *(*int32)(unsafe.Add(a, uint32(aU)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	U = aU
	V = bU
	q = p + 12
	E = j + cx
	goto q
r:
	m.StepsLeft = b - 1
	bW = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, U, q, 4, E)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		u = d
		v = U
		w = l
		x = V
		y = q
		z = h
		A = i
		B = n
		F = j
		G = E
		C = 2
		goto a
	}
	W = bW
	goto s
t:
	if W != 0 {
		t = W
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bZ + 1
	cy = *(*int64)(unsafe.Add(a, uint32(c)+80))
	cz = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = cy + cz + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	X = b1
	Y = b0
	goto u
v:
	m.StepsLeft = b - 1
	b3 = Fn2574(m, X, Y)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		u = d
		v = X
		w = l
		x = Y
		y = q
		z = h
		A = i
		B = n
		F = j
		G = E
		C = 3
		goto a
	}
	r = b3
	goto w
x:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aW <= 0 {
		t = r
		goto b
	}
	aX = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = aX
	Z = b6
	aZ = 16
	a0 = aW
	a1 = aX
	goto y
A:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	a4 = aa + b8
	b9 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	ar = a4
	ac = base.B2i32(uint32(b9) < uint32(Z))
	goto B
C:
	if ac != 0 {
		ae = ab
		as = s
		goto I
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ar)))
	ad = cb
	goto D
E:
	m.StepsLeft = b - 1
	cd = Fn2574(m, ad, Z)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		u = ad
		v = r
		w = aq
		x = Z
		y = ac
		z = aa
		A = ab
		B = s
		F = j
		G = E
		C = 4
		goto a
	}
	a5 = cd
	goto F
G:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+104))
	a6 = cg
	a7 = a5 | s
	goto H
J:
	at = aq + 1
	ci = base.B2i32(at < ae)
	if at < ae {
		a2 = ci
		aq = at
		a3 = ac
		aa = aa + 48
		ab = ae
		s = as
		goto z
	}
	goto K
L:
	a8 = r
	goto M
N:
	m.G0 = p + 16
	m.StepsLeft = b
	return t
}
func Fn2741(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a9, ba, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, bl, b int32
	var d, ad, at, N, O, au, i, bm, bn, bo, bp, bq, br, bs, f, bt int32
	var bu, av, bv, y, r, bw, bx, z, by, bz, P, bA, aw, bB, bC, Q int32
	var R, bD, ax, ay, bE, bF, S, bG, bH, az, A, aA, bI, aB, bJ, aC int32
	var ae, af, bK, bL, aD, bM, T, B, s, t, bN, bO, aE, bP, u, bQ int32
	var aF, aG, ag, bR, bS, bT, aH, v, ah, bU, aI, ai, C, D, aj, bV int32
	var aJ, ak, w, bW, bX, bY, U, bZ, aK, b0, b1, V, E, b2, b3, b4 int32
	var W, b5, b6, aL, aM, aN, b7, b8, aO, X, b9, ca, cb, cc, F, G int32
	var H, I, cd, ce, cf, J, cg, aP, ch, Y, ci, aQ, aR, K, Z, aa int32
	var cj, ck, L, cl, cm, ab, cn, aS, co, cp, aT, aU, cq, aV, aW, cr int32
	var aX, al, am, cs, aY, aZ, a0, a1, a2, ct, a3, an, a4, a5, ac, a6 int32
	var cu, a7, a8, ao, ap, aq, cv, cw, ar, cx, cy, as, cz, cA, cB, cC int32
	var cD, cE, cF, x, cG, j, k, l, n, o, p, q, cH, cI, cJ, cK int32
	var cL, cM, g, cN, cO, cP int32
	_ = cA
	h = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	b = l0
	d = l1
	ad = h
	at = h
	N = h
	O = h
	au = h
	i = h
j:
	bm = m.G1
	if bm == 2 {
		goto k
	}
	f = h
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	y = at
	r = au
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	z = ad
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	P = y
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	Q = z
	R = P
t:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(f == ax) != 0 {
		goto u
	}
	S = Q
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	az = S
x:
	A = az
	aA = R
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	aC = aA
A:
	ae = A
	af = aC
d:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	T = ae
	B = af
	s = N
	t = O
C:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	u = T
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	ag = B
G:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aH = u
I:
	v = aH
	ah = ag
e:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	ai = v
	C = ah
	D = s
	aj = t
f:
	bV = m.G1
	if bV == 0 {
		goto K
	}
	ak = ai
	w = aj
L:
	bW = m.G1
	if bW == 0 {
		goto M
	}
	U = ak
N:
	bZ = m.G1
	if bZ == 0 {
		goto O
	}
	V = U
	E = C
P:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	W = V
R:
	b5 = m.G1
	if b5 == 0 {
		goto S
	}
	aL = E
T:
	aM = W
	aN = aL
U:
	b7 = m.G1
	if b7 == 0 {
		goto V
	}
W:
	aO = aM
	X = aN
X:
	b9 = m.G1
	if b9 == 0 {
		goto Y
	}
	F = aO
	G = D
	H = w
	I = i
Z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	J = X
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
	Y = d
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	K = Y
	Z = F
	aa = G
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
	L = aa
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	ab = K
aj:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 5) != 0 {
		goto ak
	}
	aT = ab
al:
	aU = aT
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	aX = aU
ao:
	al = aX
	am = L
g:
	cs = m.G1
	if cs == 0 {
		goto ap
	}
	aZ = al
aq:
	a0 = aZ
	a1 = Z
	a2 = am
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	a3 = a0
	an = a1
	a4 = J
	a5 = a2
	ac = H
	a6 = I
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	ao = a3
	ap = a4
	aq = a5
av:
	cv = m.G1
	if cv == 0 {
		goto aw
	}
	ar = aq
ax:
	cx = m.G1
	if cx == 0 {
		goto ay
	}
	as = ao
az:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 6) != 0 {
		goto aA
	}
h:
	cC = m.G1
	if cC == 0 {
		goto aB
	}
c:
	cE = m.G1
	if cE == 0 {
		goto aC
	}
aD:
	x = an
b:
	cG = m.G1
	if cG == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = be
	d = bl
	ad = bf
	at = bg
	N = bh
	O = bi
	au = bj
	i = bk
	goto j
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = q
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = p
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 32
	m.StepsLeft = c
	return 0
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	f = bs
	goto l
m:
	bu = m.G0
	av = bu - 16
	m.G0 = av
	bv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	y = bv
	r = av
	goto n
o:
	if y != 0 {
		ai = ad
		C = y
		D = N
		aj = O
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	z = bx
	goto p
q:
	switch z {
	case 0, 5:
	default:
		ae = z
		af = y
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	P = bz
	goto r
s:
	if P != 0 {
		A = z
		aA = P
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	Q = aw
	R = bC
	goto t
u:
	ay = 1
	m.StepsLeft = c - 1
	bE = m.T0[R].(func(*base.Module, int32, int32) int32)(m, Q, ay)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == ay {
		j = d
		k = Q
		l = R
		n = N
		o = O
		p = i
		q = 0
		goto a
	}
	S = bE
	goto v
w:
	if S != 0 {
		x = S
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	az = bH
	goto x
z:
	aB = base.B2i32(A&255 == 5)
	if A&255 == 5 {
		ae = A
		af = aB
		goto d
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bJ)
	aC = aB
	goto A
B:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	T = aD
	B = bM
	s = r + 12
	t = bL
	goto C
D:
	m.StepsLeft = c - 1
	bO = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, t, 0, s)
	a = m.M
	c = m.StepsLeft
	aE = 1
	bP = m.G1
	if bP == aE {
		j = d
		k = T
		l = B
		n = s
		o = t
		p = i
		q = aE
		goto a
	}
	u = bO
	goto E
F:
	if u != 0 {
		v = u
		ah = B
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = base.B2i32(aF == 0)
	if aF == 0 {
		v = u
		ah = aG
		goto e
	}
	ag = aG
	goto G
H:
	m.StepsLeft = c - 1
	bS = Fn2641(m, b)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = d
		k = u
		l = ag
		n = s
		o = t
		p = i
		q = 2
		goto a
	}
	aH = bS
	goto I
J:
	if v != 0 {
		x = v
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aI != 0 {
		ai = v
		C = aI
		D = s
		aj = t
		goto f
	}
	x = 0
	goto b
K:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ak = base.B2i32(uint32(aJ) < 4)
	w = aJ
	goto L
M:
	if ak == 0 {
		goto aF
	}
aG:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	U = bY
	goto N
aF:
	bX = base.B2i32(w != 5)
	if w != 5 {
		aO = bX
		X = C
		goto X
	}
	goto aG
O:
	if U != 0 {
		aM = U
		aN = C
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+28))
	V = aK
	E = b1
	goto P
Q:
	m.StepsLeft = c - 1
	b3 = m.T0[E].(func(*base.Module, int32, int32) int32)(m, V, 4)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = d
		k = V
		l = E
		n = D
		o = w
		p = i
		q = 3
		goto a
	}
	W = b3
	goto R
S:
	if W != 0 {
		a3 = d
		an = W
		a4 = E
		a5 = D
		ac = w
		a6 = i
		goto at
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aL = b6
	goto T
V:
	b8 = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(b8)
	goto W
Y:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+224))
	F = 0
	G = cc
	H = cb
	I = ca
	goto Z
aa:
	m.StepsLeft = c - 1
	ce = Fn2717(m, X, d, I, H, G)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = d
		k = F
		l = X
		n = G
		o = H
		p = I
		q = 4
		goto a
	}
	J = ce
	goto ab
ac:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aP
	if J == aP {
		x = F
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Y = ch
	goto ad
ae:
	if Y != 0 {
		a0 = Y
		a1 = F
		a2 = G
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	K = aR
	Z = aQ
	aa = base.B2i32(aR == 0)
	goto af
ag:
	if aa != 0 {
		al = K
		am = aa
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	L = ck
	goto ah
ai:
	if L != 0 {
		aU = K
		goto am
	}
	cm = *(*int32)(unsafe.Add(a, uint32(K)+32))
	ab = cm
	goto aj
ak:
	aS = 1
	m.StepsLeft = c - 1
	co = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, Z, aS)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == aS {
		j = ab
		k = Z
		l = J
		n = L
		o = H
		p = I
		q = 5
		goto a
	}
	aT = co
	goto al
an:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	aW = base.B2i32(aV == 5)
	if aV == 5 {
		al = aW
		am = L
		goto g
	}
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(cr)
	aX = aW
	goto ao
ap:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aY)
	aZ = aY
	goto aq
as:
	x = J
	goto b
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ao = a8
	ap = a7
	aq = base.B2i32(a8 == 0)
	goto av
aw:
	if aq != 0 {
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ar = cw
	goto ax
ay:
	if ar != 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	as = cy
	goto az
aA:
	m.StepsLeft = c - 1
	cA = m.T0[as].(func(*base.Module, int32, int32) int32)(m, ap, ac)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = as
		k = an
		l = ap
		n = ar
		o = ac
		p = a6
		q = 6
		goto a
	}
	goto h
aB:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if cD == 5 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(ac)
	goto c
aC:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(cF)
	goto aD
aE:
	m.G0 = r + 16
	m.StepsLeft = c
	return x
}
func Fn3021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aQ, aR, aS, aT, aU, h, aV, aW, aX, aY, aZ, a0, a1, k, d int32
	var e, E, ao, F, f, a2, a3, a4, a5, a6, a7, a8, i, a9, ba, A int32
	var ap, bb, aq, bc, bd, W, be, G, bf, bg, H, bh, bi, I, bj, bk int32
	var ar, bl, w, bm, bn, bo, bp, J, bq, br, bs, g, bt, bu, bv, K int32
	var bw, bx, by, X, bz, bA, bB, Y, bC, bD, bE, x, as, at, au, Z int32
	var bF, bG, L, bH, bI, bJ, av, aa, N, bK, aw, O, P, bL, bM, Q int32
	var ax, bN, ay, bO, bP, y, R, c, S, bQ, bR, az, aA, aB, ab, ac int32
	var ad, bS, bT, aC, ae, aD, af, aE, aF, aG, bU, aH, aI, B, ag, bV int32
	var bW, bX, l, bY, aJ, aK, ah, aL, bZ, b0, aM, aN, n, o, p, q int32
	var r, s, b1, b2, b3, b4, b5, b6, j, b7, b8, b9 int32
	var ca, z, ai, aj, t, ak, T, u, al, am, U, V, C, aO, aP, an int64
	var v int64
	_, _ = bA, bD
	D = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	k = l0
	d = l1
	e = l2
	E = l3
	ao = D
	F = D
	z = 0
	f = D
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	i = D
i:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto j
	}
	A = base.B2i32(k == 0)
k:
	if A != 0 {
		goto l
	}
	ap = 1
m:
	if ap != 0 {
		goto n
	}
	G = F
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	H = A
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	I = H
s:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	w = I
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	J = G
	u = z
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	g = J
y:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	K = w
A:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	X = K
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	au = X
	Z = g
	al = u
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	L = au
G:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	av = Z
I:
	aa = L
	N = av
	am = al
J:
	bK = m.G1
	if N != 0 {
		goto K
	}
	aw = 1
L:
	if aw == 0 {
		y = e
		R = aa
		c = N
		V = am
		S = f
		goto b
	}
	O = aa
	P = N
	U = am
d:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto M
	}
	Q = base.B2i32(d == 0)
N:
	if Q != 0 {
		goto O
	}
	ax = 1
P:
	if ax != 0 {
		goto Q
	}
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	y = Q
	R = O
	c = P
	V = U
	S = f
b:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
	aH = d
	aI = y
	B = R
	an = V
	ag = S
U:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
	l = k
W:
	bY = m.G1
	if bY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 36
	aU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ca = *(*int64)(unsafe.Add(a, uint32(h)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = aV
	d = a1
	e = aW
	E = aX
	ao = aY
	F = aZ
	z = ca
	f = a0
	goto g
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = s
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 36
	m.StepsLeft = b
	return 0
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i = a8
	goto i
j:
	A = ao
	goto k
l:
	ap = a9
	goto m
n:
	bb = m.G1
	aq = 0
	if base.B2i32(bb == aq)|base.B2i32(i == aq) != 0 {
		goto Y
	}
	W = F
Z:
	be = m.G1
	if be == 0 {
		aa = A
		N = W
		am = z
		goto J
	}
	G = W
	goto o
Y:
	m.StepsLeft = b - 1
	bc = Fn2267(m, k, 44)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		n = d
		o = e
		p = A
		q = F
		v = z
		r = f
		s = 0
		goto a
	}
	W = bc
	goto Z
p:
	bg = *(*int32)(unsafe.Add(a, _consts[29]))
	H = base.B2i32(bg == 0)
	goto q
r:
	if H != 0 {
		au = H
		Z = G
		al = z
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, _consts[30]))
	I = bi
	goto s
t:
	m.StepsLeft = b - 1
	bk = m.T0[I].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bl = m.G1
	if bl == ar {
		n = d
		o = e
		p = I
		q = G
		v = z
		r = f
		s = ar
		goto a
	}
	w = bk
	goto u
v:
	bn = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(bn) <= 43 {
		goto aa
	}
ab:
	ai = *(*int64)(unsafe.Add(a, _consts[32]))
	if ai <= 0 {
		T = ai
		goto c
	}
	aj = base.I64_extend_i32_s(w)
	t = int64(*(*uint32)(unsafe.Add(a, _consts[33])))
	if ai-aj <= t {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	T = t
c:
	bp = *(*int32)(unsafe.Add(a, _consts[35]))
	J = bp
	u = T
	goto w
aa:
	*(*int32)(unsafe.Add(a, _consts[31])) = 44
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[34])) = 1
	ak = *(*int64)(unsafe.Add(a, _consts[36]))
	if ak == 0 {
		T = t
		goto c
	}
	bo = base.B2i32(t < ak-aj)
	if t < ak-aj {
		T = t
		goto c
	}
	O = w
	P = bo
	U = t
	goto d
x:
	m.StepsLeft = b - 1
	br = m.T0[J].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		n = d
		o = e
		p = w
		q = J
		v = u
		r = f
		s = 2
		goto a
	}
	g = br
	goto y
z:
	bu = base.B2i32(g == 0)
	if g == 0 {
		O = bu
		P = g
		U = u
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, _consts[37]))
	K = bv
	goto A
B:
	m.StepsLeft = b - 1
	bx = m.T0[K].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		n = d
		o = e
		p = K
		q = g
		v = u
		r = f
		s = 3
		goto a
	}
	X = bx
	goto C
D:
	bA = 28480488
	bB = *(*int32)(unsafe.Add(a, _consts[33]))
	Y = bB + X
	*(*int32)(unsafe.Add(a, _consts[33])) = Y
	bC = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(bC) < uint32(Y) {
		goto ad
	}
ae:
	bD = 28480524
	bE = *(*int32)(unsafe.Add(a, _consts[39]))
	x = bE + 1
	*(*int32)(unsafe.Add(a, _consts[39])) = x
	as = *(*int32)(unsafe.Add(a, _consts[40]))
	at = base.B2i32(uint32(x) <= uint32(as))
	if uint32(x) <= uint32(as) {
		y = e
		R = x
		c = g
		V = u
		S = at
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = x
	y = e
	R = x
	c = g
	V = u
	S = at
	goto b
ad:
	*(*int32)(unsafe.Add(a, _consts[38])) = Y
	goto ae
F:
	bG = *(*int32)(unsafe.Add(a, _consts[35]))
	L = bG
	goto G
H:
	m.StepsLeft = b - 1
	bI = m.T0[L].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		n = d
		o = e
		p = L
		q = Z
		v = al
		r = f
		s = 4
		goto a
	}
	av = bI
	goto I
K:
	aw = bK
	goto L
M:
	Q = e
	goto N
O:
	ax = bL
	goto P
Q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(i == 5) != 0 {
		goto af
	}
ag:
	goto R
af:
	ay = 1
	m.StepsLeft = b - 1
	Fn2832(m, k, d, ay)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == ay {
		n = d
		o = Q
		p = O
		q = P
		v = U
		r = f
		s = 5
		goto a
	}
	goto ag
S:
	m.StepsLeft = b
	return 0
T:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	bR = 2955
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bR)
	az = 1
	aA = E - y + az
	aB = y - az
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	ac = aA - ab
	ad = aB + ab
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[28]))))
	if bT&ab != 0 {
		aA = ac
		aB = ad
		goto ah
	}
	aC = 1
	ae = E - aC
	aD = ac + aC
	aO = base.I64_extend_i32_s(ac) + 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aO - 1
	af = 1
	aE = aD - af
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aG = ae - af
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[28]))))
	if bU&af != 0 {
		ae = aG
		aD = aE
		aO = aP
		goto ai
	}
	aH = aG
	aI = aF
	B = aE
	an = aP
	ag = ad
	goto U
V:
	m.StepsLeft = b - 1
	bW = Fn2267(m, k, an)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		n = aH
		o = aI
		p = B
		q = c
		v = an
		r = ag
		s = 6
		goto a
	}
	l = bW
	goto W
X:
	if l == 0 {
		goto e
	}
	if B != 0 {
		goto aj
	}
ak:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l+B))) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aK == aJ {
		goto e
	}
	ah = l
	aL = aK
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL&255)+uint32(_consts[28]))))
	if bZ&1 != 0 {
		goto am
	}
an:
	aM = ah + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if aN != 0 {
		ah = aM
		aL = aN
		goto al
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	m.StepsLeft = b
	return c
aj:
	base.MemoryCopy(m, l, ag, B)
	goto ak
am:
	b0 = 32
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(b0)
	goto an
}
func Fn3183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, a0, a1, j, r, W, X, Y, s, Z, aa, t, ab, a2, a3, ac int32
	var ad, ae, af, ag, ah, ai, k, a4, a5, u, v, w, aj, a6, a7, ak int32
	var al, x, a8, a9, am, g, y, e, an, z, ao, ap, ba, bb, aq, A int32
	var ar, as, B, C, D, E, at, bc, bd, au, av, c, d, aw, F, G int32
	var l, H, ax, ay, I, az, aA, aB, J, aC, be, bf, aD, aE, aF, aG int32
	var aH, aI, aJ, n, bg, bh, K, L, N, aK, bi, bj, aL, aM, O, aN int32
	var f, P, o, aO, aP, Q, aQ, h, bk, bl, bm, aR, bn, R, S, T int32
	var aS, bo, bp, aT, bq, aU, aV, br, bs, aW, p, q, aX, U, V, aY int32
	var aZ int64
	i = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int64)(unsafe.Add(a, uint32(a0)+32))
	if aZ&16384 == 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if a1 != 0 {
		goto b
	}
	if l2 == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if am == 0 {
		goto p
	}
	g = am
	y = i
	e = 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if an <= 0 {
		c = y
		d = e
		goto a
	}
	z = g + 36
	ao = an
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(l2+ap<<2)))
	if 0 <= ba {
		goto g
	}
	if l3 != 0 {
		goto s
	}
t:
	aq = ao - 1
	if aq != 0 {
		z = z + 8
		ao = aq
		goto r
	}
	c = y
	d = e
a:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aw != 0 {
		g = aw
		y = c
		e = d
		goto q
	}
	F = c
	G = d
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ax != 0 {
		goto v
	}
	J = i
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if aC != 0 {
		goto x
	}
	aE = l + 60
	aF = l - -64
y:
	aG = 28480884
	aH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aH == 0 {
		O = aG
		goto c
	}
	aI = aF
	aJ = aH
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if J != bg {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	K = bh
	L = H
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if N == aK {
		goto B
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[41]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[41]))))
	if bi != bj {
		goto h
	}
C:
	aL = 1
	K = K + aL
	L = L + aL
	goto A
i:
	m.StepsLeft = b
	return aY
b:
	aY = 0
	goto i
d:
	if U != 0 {
		aY = V
		goto i
	}
	goto b
o:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W == 0 {
		goto D
	}
	X = W
	Y = 0
	s = r + 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = (Y + X&223) * -1640531535
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aa != 0 {
		X = aa
		Y = Z
		s = s + 1
		goto E
	}
	t = Z
F:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ab != 0 {
		goto G
	}
	ad = j + 60
	ae = j - -64
H:
	af = 28480884
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ag == 0 {
		x = af
		goto e
	}
	ah = ae
	ai = ag
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if t != a4 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = a5
	v = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == aj {
		goto K
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[41]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[41]))))
	if a6 != a7 {
		goto j
	}
L:
	ak = 1
	u = u + ak
	v = v + ak
	goto J
D:
	t = 0
	goto F
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+56))
	a3 = base.I32_rem_u_s(t, a2)
	ac = ab + a3<<3
	ad = ac
	ae = ac + 4
	goto H
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if a8 != 0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	U = base.B2i32(a9 != 0)
	V = 1
	goto d
N:
	x = af
	goto e
j:
	al = ai - 1
	if al != 0 {
		ah = k
		ai = al
		goto I
	}
	goto N
K:
	if w != 0 {
		goto L
	}
	x = k
	goto e
M:
	m.StepsLeft = b
	return 1
p:
	F = i
	G = 1
	goto u
O:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar == 0 {
		goto P
	}
	B = 1
	if A == 0 {
		c = B
		d = e
		goto a
	}
	C = A
	D = ar
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if E == at {
		goto R
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[41]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[41]))))
	if bc != bd {
		c = B
		d = e
		goto a
	}
S:
	au = 1
	C = C + au
	D = D + au
	goto Q
g:
	goto O
s:
	bb = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if ap == bb {
		goto g
	}
	goto t
k:
	c = av
	d = 2
	goto a
P:
	as = 1
	if A == 0 {
		av = as
		goto k
	}
	c = as
	d = e
	goto a
R:
	if E != 0 {
		goto S
	}
	av = B
	goto k
v:
	ay = ax
	I = H + 1
	az = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = (az + ay&223) * -1640531535
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aB != 0 {
		ay = aB
		I = I + 1
		az = aA
		goto T
	}
	J = aA
	goto w
x:
	be = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bf = base.I32_rem_u_s(J, be)
	aD = aC + bf<<3
	aE = aD
	aF = aD + 4
	goto y
c:
	aN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aN == 0 {
		U = F
		V = G
		goto d
	}
	f = aN
	P = F
	o = G
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aO <= 0 {
		p = P
		q = o
		goto l
	}
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	Q = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < aP {
		goto W
	}
X:
	aV = Q + 1
	if aV != aO {
		Q = aV
		goto V
	}
	p = P
	q = o
l:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aX != 0 {
		f = aX
		P = p
		o = q
		goto U
	}
	U = p
	V = q
	goto d
Y:
	O = aG
	goto c
h:
	aM = aJ - 1
	if aM != 0 {
		aI = n
		aJ = aM
		goto z
	}
	goto Y
B:
	if N != 0 {
		goto C
	}
	O = n
	goto c
Z:
	if aZ&34359738368 != 0 {
		goto m
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if br == 0 {
		goto m
	}
	m.StepsLeft = b
	return 2
n:
	goto Z
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+Q<<3)+40))
	h = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2+h<<2)))
	if bk < 0 {
		goto ab
	}
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = bm + h*12
	if aQ != 0 {
		goto ad
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+10)))
	if bq&1 != 0 {
		goto n
	}
f:
	aU = h + 1
	if aU != aP {
		h = aU
		goto aa
	}
	goto X
ab:
	if l3 == 0 {
		goto f
	}
	bl = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if h != bl {
		goto f
	}
	goto ac
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(aR)))
	R = bn
	S = aQ
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T == aS {
		goto af
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[41]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[41]))))
	if bo != bp {
		goto f
	}
ag:
	aT = 1
	R = R + aT
	S = S + aT
	goto ae
af:
	if T != 0 {
		goto ag
	}
	goto n
m:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if bs == l1 {
		goto ah
	}
	aW = o
ai:
	p = 1
	q = aW
	goto l
ah:
	aW = 2
	goto ai
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bQ, bR, bS, bT, bU, d, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, g, B, F, ax, ay, aW, aX, aY, aZ, az, R, G int32
	var S, b8, b9, ca, cb, cc, cd, ce, j, cf, cg, a0, a1, aA, ch, aB int32
	var a2, a3, a4, a5, a6, a7, a8, aC, T, k, n, o, aD, ci, cj, a9 int32
	var aE, ck, cl, ba, cm, cn, bb, l, aa, co, cp, bc, cq, c, cr, ab int32
	var cs, bd, be, ac, bf, ad, C, U, e, H, ct, cu, ae, cv, af, cw int32
	var bg, ag, cx, aF, I, bh, bi, bj, bk, aG, bl, bm, bn, aH, bo, bp int32
	var cy, V, bq, br, W, D, cz, bs, cA, cB, cC, aI, cD, aJ, cE, cF int32
	var cG, bt, J, cH, bu, bv, aK, ah, ai, cI, bw, bx, aj, aL, h, cJ int32
	var cK, ak, cL, al, cM, by, am, cN, aM, K, bz, bA, bB, bC, aN, bD int32
	var bE, bF, aO, bG, bH, cO, X, aP, bI, aQ, L, cP, cQ, cR, N, cS int32
	var bJ, aR, an, aS, cT, bK, bL, aT, ao, ap, aq, ar, as, at, cU, Y int32
	var cV, cW, O, cX, cY, au, cZ, c0, c1, aU, c2, c3, bM, bN, c4, bO int32
	var c5, c6, p, q, r, s, t, u, v, w, x, y, z, c7, c8, c9 int32
	var da, db, dc, f, dd, de, df int32
	var dg, P, Q, E, av, Z, aV, aw, bP, A int64
	i = 0
	bQ = m.G1
	if bQ == 2 {
		goto h
	}
	g = l0
	B = l1
	F = l2
	ax = l3
	ay = i
	aW = i
	aX = i
	aY = i
	aZ = i
	P = 0
	az = i
	R = i
	G = i
	S = i
i:
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	j = i
k:
	cf = m.G1
	if cf == 0 {
		goto l
	}
	aC = ay
	T = aW
	k = aX
	n = aY
	o = aZ
	aD = az
m:
	ci = m.G1
	if ci|F == 0 {
		goto n
	}
	cj = m.G1
	a9 = 0
	if base.B2i32(cj == a9)|base.B2i32(j == a9) != 0 {
		goto o
	}
	ba = aD
p:
	cm = m.G1
	if cm != 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = cn
r:
	l = ba
	aa = bb
s:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	c = aa
u:
	cr = m.G1
	if cr != 0 {
		goto v
	}
	ab = base.B2i32(c == 0)
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	ad = B
	C = ab
	U = T
	e = R
	H = S
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	W = ad
	E = P
	D = G
A:
	cz = m.G1
	if W != 0 {
		goto B
	}
	bs = 1
C:
	if bs != 0 {
		goto D
	}
	aJ = W
E:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	bt = aJ
G:
	J = bt
H:
	cH = m.G1
	if cH == 0 {
		goto I
	}
	bv = U
J:
	aK = J
	ah = bv
	av = E
	ai = D
f:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	aj = aK
	aL = ah
	h = n
L:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	aQ = aj
	L = aL
	Z = av
N:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	N = aQ
P:
	cS = m.G1
	if cS == 0 {
		goto Q
	}
	bJ = C
R:
	aR = N
	an = bJ
	aS = L
	aV = Z
g:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	bL = aR
T:
	aT = bL
	ao = an
	ap = aS
	aq = h
	aw = aV
	ar = e
	as = ai
	at = H
U:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
	O = c
W:
	cX = m.G1
	if cX == 0 {
		goto X
	}
	au = aT
Y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 6) != 0 {
		goto Z
	}
	aU = g
aa:
	c2 = m.G1
	c3 = m.G1
	if c3 != 0 {
		goto ab
	}
	bM = base.B2i32(O == 0)
ac:
	if bM != 0 {
		goto ad
	}
	bN = 1
ae:
	if bN != 0 {
		goto af
	}
ag:
	c6 = m.G1
	if c6 == 0 {
		goto ah
	}
ai:
	m.StepsLeft = b
	return
h:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 60
	bU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dg = *(*int64)(unsafe.Add(a, uint32(d)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bV
	B = b7
	F = bW
	ax = bX
	ay = bY
	aW = bZ
	aX = b0
	aY = b1
	aZ = b2
	P = dg
	az = b3
	R = b4
	G = b5
	S = b6
	goto i
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = z
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = y
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 60
	m.StepsLeft = b
	return
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	j = ce
	goto k
l:
	cg = m.G0
	a0 = cg - 32
	m.G0 = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if aA == 0 {
		goto aj
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	aB = ch + 12
	a2 = -1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = a2 + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	a5 = aB + 16
	if aA != a4 {
		aB = a5
		a2 = a3
		goto ak
	}
	a6 = a5
	a7 = a3
	a8 = a4
al:
	aC = a6
	T = aA
	k = a1
	n = a7
	o = a0
	aD = a8
	goto m
aj:
	a6 = ay
	a7 = -32768
	a8 = az
	goto al
n:
	l = 0
	aa = k
	goto s
o:
	aE = 0
	m.StepsLeft = b - 1
	ck = Fn3070(m, k, F, aE, aE)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		p = g
		q = B
		r = F
		s = aC
		t = T
		u = n
		A = P
		v = aD
		w = R
		x = G
		y = S
		z = aE
		goto a
	}
	ba = ck
	goto p
q:
	bb = aC
	goto r
t:
	m.StepsLeft = b - 1
	cp = Fn2267(m, aa, 56)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cq = m.G1
	if cq == bc {
		p = g
		q = B
		r = F
		s = aa
		t = T
		u = n
		A = P
		v = l
		w = R
		x = G
		y = S
		z = bc
		goto a
	}
	c = cp
	goto u
v:
	ab = F
	goto w
x:
	if ab != 0 {
		aT = B
		ao = ab
		ap = T
		aq = n
		aw = P
		ar = R
		as = G
		at = S
		goto U
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c+48))) = Q
	bd = c + 24
	*(*int64)(unsafe.Add(a, uint32(bd))) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c+40))) = Q
	*(*int64)(unsafe.Add(a, uint32(c+32))) = Q
	*(*int64)(unsafe.Add(a, uint32(c+16))) = Q
	be = c + 8
	*(*int64)(unsafe.Add(a, uint32(be))) = Q
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c+52))) = ac
	*(*int32)(unsafe.Add(a, uint32(bd))) = -1
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = base.B2i32(bf == ac)
	C = ac
	U = ac
	e = bf
	H = be
	goto y
z:
	if ad != 0 {
		aK = ad
		ah = U
		av = P
		ai = G
		goto f
	}
	if e&3 == 0 {
		I = e
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cu == 0 {
		goto am
	}
	ae = e + 1
	if ae&3 == 0 {
		I = ae
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cv == 0 {
		V = ae
		goto c
	}
	af = e + 2
	if af&3 == 0 {
		I = af
		goto b
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cw == 0 {
		V = af
		goto c
	}
	bg = 3
	ag = e + bg
	if ag&bg == 0 {
		I = ag
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cx == 0 {
		V = ag
		goto c
	}
	aF = e + 4
	if aF&3 != 0 {
		V = aF
		goto c
	}
	I = aF
b:
	bh = I - 5
	bi = I - 4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 4
	bk = bh + bj
	aG = bi + bj
	bl = *(*int32)(unsafe.Add(a, uint32(aG)))
	bm = -2139062144
	if (16843008-bl|bl)&bm == bm {
		bh = bk
		bi = aG
		goto an
	}
	bn = bk
	aH = aG
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	bp = bn + bo
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cy != 0 {
		bn = bp
		aH = aH + bo
		goto ao
	}
	V = bp
c:
	bq = V - e
ap:
	br = bq + 1
	W = base.B2i32(k == 0)
	E = base.I64_extend_i32_u(br)
	D = br
	goto A
am:
	bq = 0
	goto ap
B:
	bs = cz
	goto C
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 2) != 0 {
		goto aq
	}
	aI = W
ar:
	cD = m.G1
	if cD == 0 {
		J = aI
		goto H
	}
	aJ = aI
	goto E
aq:
	m.StepsLeft = b - 1
	cB = Fn2267(m, k, E)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		p = g
		q = W
		r = C
		s = c
		t = U
		u = n
		A = E
		v = l
		w = e
		x = D
		y = H
		z = 2
		goto a
	}
	aI = cB
	goto ar
F:
	m.StepsLeft = b - 1
	cF = Fn2251(m, E)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = g
		q = aJ
		r = C
		s = c
		t = U
		u = n
		A = E
		v = l
		w = e
		x = D
		y = H
		z = 3
		goto a
	}
	bt = cF
	goto G
I:
	bu = 0
	if J == bu {
		aK = J
		ah = bu
		av = E
		ai = D
		goto f
	}
	if D != 0 {
		goto as
	}
at:
	bv = J
	goto J
as:
	base.MemoryCopy(m, J, e, D)
	goto at
K:
	*(*int32)(unsafe.Add(a, uint32(H))) = ah
	bw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+n<<4)))
	aj = base.B2i32(bx == 0)
	aL = bw
	h = bx
	goto L
M:
	if aj != 0 {
		aR = aj
		an = C
		aS = aL
		aV = av
		goto g
	}
	if h&3 == 0 {
		K = h
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cK == 0 {
		goto au
	}
	ak = h + 1
	if ak&3 == 0 {
		K = ak
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cL == 0 {
		X = ak
		goto e
	}
	al = h + 2
	if al&3 == 0 {
		K = al
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cM == 0 {
		X = al
		goto e
	}
	by = 3
	am = h + by
	if am&by == 0 {
		K = am
		goto d
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cN == 0 {
		X = am
		goto e
	}
	aM = h + 4
	if aM&3 != 0 {
		X = aM
		goto e
	}
	K = aM
d:
	bz = K - 5
	bA = K - 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 4
	bC = bz + bB
	aN = bA + bB
	bD = *(*int32)(unsafe.Add(a, uint32(aN)))
	bE = -2139062144
	if (16843008-bD|bD)&bE == bE {
		bz = bC
		bA = aN
		goto av
	}
	bF = bC
	aO = aN
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 1
	bH = bF + bG
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cO != 0 {
		bF = bH
		aO = aO + bG
		goto aw
	}
	X = bH
e:
	aP = X - h
ax:
	bI = aP + 1
	aQ = aP
	L = bI
	Z = base.I64_extend_i32_u(bI)
	goto N
au:
	aP = 0
	goto ax
O:
	m.StepsLeft = b - 1
	cQ = Fn2267(m, k, Z)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		p = g
		q = aQ
		r = C
		s = c
		t = L
		u = h
		A = Z
		v = l
		w = e
		x = ai
		y = H
		z = 4
		goto a
	}
	N = cQ
	goto P
Q:
	if N == 0 {
		aR = N
		an = C
		aS = L
		aV = Z
		goto g
	}
	if L != 0 {
		goto ay
	}
az:
	bJ = N
	goto R
ay:
	base.MemoryCopy(m, N, h, L)
	goto az
S:
	bK = c + 52
	*(*int32)(unsafe.Add(a, uint32(bK))) = an
	bL = bK
	goto T
V:
	Y = 0
	m.StepsLeft = b - 1
	cV = Fn2973(m, g, Y, c, l, Y, Y, Y, 131072, Y)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = g
		q = aT
		r = ao
		s = c
		t = ap
		u = aq
		A = aw
		v = l
		w = ar
		x = as
		y = at
		z = 5
		goto a
	}
	O = cV
	goto W
X:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ax
	cY = 10
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = bP
	au = o + 4
	goto Y
Z:
	m.StepsLeft = b - 1
	c0 = Fn2969(m, g, O, au)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		p = g
		q = au
		r = ao
		s = O
		t = ap
		u = aq
		A = aw
		v = l
		w = ar
		x = as
		y = at
		z = 6
		goto a
	}
	aU = c0
	goto aa
ab:
	bM = aU
	goto ac
ad:
	bN = c2
	goto ae
af:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(j == 7) != 0 {
		goto aA
	}
aB:
	goto ag
aA:
	bO = 1
	m.StepsLeft = b - 1
	Fn2832(m, k, O, bO)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == bO {
		p = aU
		q = au
		r = ao
		s = O
		t = ap
		u = aq
		A = aw
		v = l
		w = ar
		x = as
		y = at
		z = 7
		goto a
	}
	goto aB
ah:
	m.G0 = o + 32
	goto ai
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a7, a8, a9, ba, bb, c, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, e, f, r, E, F, s, v, t, au int32
	var av, aw, ax, ay, az, G, H, bs, bt, bu, bv, bw, bx, by, w, bz int32
	var bA, aA, aB, ae, bB, af, aC, aD, bC, aE, bD, bE, I, bF, x, J int32
	var k, h, i, u, l, bG, aF, aG, aH, aI, aJ, K, bH, aK, bI, bJ int32
	var y, bK, aL, bL, aM, bM, bN, aN, bO, bP, bQ, L, N, O, bR, aO int32
	var bS, z, A, B, bT, bU, ag, bV, aP, P, Q, aQ, aR, n, o, ah int32
	var ai, bW, aS, bX, bY, aj, C, ak, p, bZ, aT, b0, aU, b1, b2, R int32
	var q, D, b3, aV, b4, b5, b6, al, b7, S, b8, aW, j, am, aX, aY int32
	var an, T, b9, ca, cb, U, cc, cd, aZ, a0, a1, a2, ao, ap, aq, ar int32
	var ce, a3, a4, as, cf, a5, a6, at, cg, ch, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ci, cj, ck, cl, cm, cn, d, co, cp, cq int32
	g = 0
	a7 = m.G1
	if a7 == 2 {
		goto f
	}
	e = l0
	f = l1
	r = l2
	E = l3
	F = l4
	s = l5
	v = l6
	t = l7
	au = g
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	G = g
	H = g
g:
	bs = m.G1
	if bs == 2 {
		goto h
	}
	w = g
i:
	bz = m.G1
	if bz == 0 {
		goto j
	}
	x = F
	J = au
	k = av
	h = aw
	i = ax
	u = ay
	l = az
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	K = J
m:
	bH = m.G1
	aK = 0
	if base.B2i32(bH == aK)|base.B2i32(w == aK) != 0 {
		goto n
	}
o:
	bJ = m.G1
	if bJ == 0 {
		z = x
		A = K
		B = k
		goto a
	}
	y = K
c:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	L = x
	N = y
	O = k
q:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(w == 1) != 0 {
		goto r
	}
s:
	z = L
	A = N
	B = O
a:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	ag = A
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	aP = B
	P = H
w:
	Q = E
	aQ = z
	aR = t
	n = ag
	o = aP
	ah = u
	ai = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = m.G1
	if bW == 0 {
		goto y
	}
	C = Q
	ak = aQ
	p = aR
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	R = ak
	q = ah
	D = ai
B:
	b3 = m.G1
	if D != 0 {
		goto C
	}
	aV = 1
D:
	if aV != 0 {
		goto E
	}
	S = R
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	aX = S
	aY = D
H:
	an = aX
	T = aY
I:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(w == 3) != 0 {
		goto J
	}
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	a1 = an
	a2 = p
M:
	ao = a1
	ap = a2
	aq = q
	ar = T
d:
	ce = m.G1
	if ce == 0 {
		goto N
	}
	as = o
O:
	cf = m.G1
	if cf != 0 {
		goto P
	}
	a5 = as + l
Q:
	a6 = as
	at = a5
R:
	cg = m.G1
	if cg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + -64
	bb = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = bc
	f = br
	r = bd
	E = be
	F = bf
	s = bg
	v = bh
	t = bi
	au = bj
	av = bk
	aw = bl
	ax = bm
	ay = bn
	az = bo
	G = bp
	H = bq
	goto g
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ad
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ac
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - -64
	m.StepsLeft = b
	return 0
h:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	w = by
	goto i
j:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	if bA == 1 {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if ae == 0 {
		goto U
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	af = bB + 12
	aC = -1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = aC + 1
	bC = *(*int32)(unsafe.Add(a, uint32(af)))
	if ae != bC {
		af = af + 16
		aC = aD
		goto V
	}
	aE = aD
W:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F < 0 {
		goto X
	}
	I = F
Y:
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	x = I
	J = bF & 128
	k = ae
	h = aE
	i = bD
	u = aB
	l = I + 1
	goto k
T:
	aA = -999
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	m.StepsLeft = b
	return 0
U:
	aE = -32768
	goto W
X:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+44))
	I = bE
	goto Y
l:
	if J != 0 {
		y = J
		goto c
	}
	aF = 0
	aG = base.B2i32(s == aF)
	if aG == aF {
		goto Z
	}
	aJ = aG
aa:
	K = aJ
	goto m
Z:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aI = base.B2i32(aH == 0)
	if aH == 0 {
		y = aI
		goto c
	}
	aJ = aI
	goto aa
n:
	m.StepsLeft = b - 1
	Fn3046(m, e, x, h, f, r)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		V = E
		W = x
		X = t
		Y = K
		Z = k
		aa = u
		ab = G
		ac = H
		ad = 0
		goto b
	}
	goto o
p:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+91)))
	if aL != 0 {
		z = aL
		A = y
		B = k
		goto a
	}
	bL = base.B2i32(h == 1)
	if h == 1 {
		z = bL
		A = y
		B = k
		goto a
	}
	aM = h << 4
	bM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(aM+bM)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+9)))
	bO = base.B2i32(aN == 0)
	if aN == 0 {
		z = bO
		A = aM
		B = k
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	L = bQ
	N = base.B2i32(r == 114)
	O = bP
	goto q
r:
	m.StepsLeft = b - 1
	Fn3261(m, e, h, L, N, O)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bS = m.G1
	if bS == aO {
		V = E
		W = L
		X = t
		Y = N
		Z = O
		aa = u
		ab = G
		ac = H
		ad = aO
		goto b
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = bU
	goto u
v:
	if ag != 0 {
		aP = 0
		P = s + 1
		goto w
	}
	a6 = 0
	at = l
	goto R
y:
	aS = o + l
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(n)+55)))
	if bX&3 != 2 {
		aj = Q
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bY&128 == 0 {
		aj = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	aj = 0
e:
	C = aj
	ak = base.B2i32(s == 0)
	p = aS
	goto z
A:
	if ak == 0 {
		goto ab
	}
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+108))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+112))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	R = aU
	q = b2
	D = base.B2i32(aU < b1)
	goto B
ab:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+P))))
	b0 = base.B2i32(aT == 0)
	if aT == 0 {
		ao = b0
		ap = p
		aq = ah
		ar = ai
		goto d
	}
	goto ac
C:
	aV = b3
	goto D
E:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(w == 2) != 0 {
		goto ad
	}
	al = R
ae:
	b7 = m.G1
	if b7 == 0 {
		an = al
		T = D
		goto I
	}
	S = al
	goto F
ad:
	m.StepsLeft = b - 1
	b5 = Fn2482(m, i, r, p, q, h)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		V = C
		W = R
		X = p
		Y = n
		Z = o
		aa = q
		ab = D
		ac = P
		ad = 2
		goto b
	}
	al = b5
	goto ae
G:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = S + 1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+104))
	j = aW + S*20
	am = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(am)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(am)
	aX = j
	aY = aW
	goto H
J:
	m.StepsLeft = b - 1
	Fn3186(m, e, n)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		V = C
		W = an
		X = p
		Y = n
		Z = o
		aa = q
		ab = T
		ac = P
		ad = 3
		goto b
	}
	goto K
L:
	U = *(*int32)(unsafe.Add(a, uint32(i)+108))
	cc = base.B2i32(U <= 0)
	if U <= 0 {
		ao = U
		ap = cc
		aq = q
		ar = T
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+104))
	aZ = cd + U*20 - 18
	a0 = C & 255
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(a0)
	a1 = aZ
	a2 = a0
	goto M
N:
	a3 = o + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if a4 != 0 {
		Q = C
		aQ = ao
		aR = ap
		n = a4
		o = a3
		ah = aq
		ai = ar
		goto x
	}
	as = a3
	goto O
P:
	a5 = l
	goto Q
S:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ch < at {
		goto af
	}
ag:
	m.StepsLeft = b
	return a6
af:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = at
	goto ag
}
func Fn3199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, o, d, S int32
	var T, U, V, bq, br, bs, bt, bu, bv, bw, W, bx, by, X, Y, bz int32
	var bA, z, p, g, bB, bC, Z, aa, k, q, r, ab, ac, h, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, A, B, an, ao, C, ap, aq, ar int32
	var as, at, au, s, av, D, t, E, aw, ax, F, ay, az, aA, G, aB int32
	var bD, bE, aC, aD, aE, aF, aG, aH, aI, u, bF, bG, H, I, aJ, J int32
	var bH, bI, aK, aL, K, L, bJ, aM, aN, aO, aP, v, e, bK, N, bL int32
	var aQ, aR, bM, bN, bO, l, w, O, aS, aT, i, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, P, Q, bP, a4, a5, R, a6, a7, a8, a9, ba int32
	var bb, bc, x, n, bd, be, y, bQ, bR, bS, bT, bU, bV, bW, j, bX int32
	var bY, bZ int32
	_ = bM
	c = 0
	bf = m.G1
	if bf == 2 {
		goto f
	}
	o = l0
	d = l1
	S = c
	T = c
	U = c
	V = c
g:
	bq = m.G1
	if bq == 2 {
		goto h
	}
	W = c
i:
	bx = m.G1
	if bx == 0 {
		goto j
	}
	z = S
	p = U
	g = V
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	aM = z
	aN = T
	aO = p
m:
	aP = aM
	v = aN
	e = aO
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto o
	}
	N = aP
p:
	bL = m.G1
	aQ = 0
	if base.B2i32(bL == aQ)|base.B2i32(W == aQ) != 0 {
		goto q
	}
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	be = e
t:
	y = be
a:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = bk
	d = bp
	S = bl
	T = bm
	U = bn
	V = bo
	goto g
v:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aR
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = g
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
	m.StepsLeft = b
	return 0
h:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	W = bw
	goto i
j:
	by = m.G0
	X = by - 16
	m.G0 = X
	Y = 0
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+33)))
	z = base.B2i32(bA&64 == Y)
	p = Y
	g = X
	goto k
l:
	if z != 0 {
		y = p
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if bC != 0 {
		y = p
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aa != 0 {
		goto w
	}
	D = Z
x:
	t = *(*int32)(unsafe.Add(a, uint32(d)+60))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aw != 0 {
		goto y
	}
	G = c
z:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if aB != 0 {
		goto A
	}
	aD = t + 60
	aE = t - -64
B:
	aF = 28480884
	aG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aG == 0 {
		K = aF
		goto b
	}
	aH = aG
	aI = aE
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if G != bF {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = bG
	I = E
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aJ == J {
		goto E
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[41]))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[41]))))
	if bH != bI {
		goto d
	}
F:
	aK = 1
	H = H + aK
	I = I + aK
	goto D
w:
	k = aa
	q = Z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if r <= 0 {
		s = q
		goto e
	}
	ab = r & 3
	ac = 0
	if 4 <= uint32(r) {
		goto H
	}
	an = ac
	ao = q
I:
	C = k + an<<3 + 36
	ap = ab
	aq = ao
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 31 < ar {
		goto K
	}
	as = int32(1) << (uint(ar) % 32)
L:
	at = aq | as
	au = ap - 1
	if au != 0 {
		C = C + 8
		ap = au
		aq = at
		goto J
	}
	s = at
e:
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if av != 0 {
		k = av
		q = s
		goto G
	}
	D = s
	goto x
H:
	h = k + 60
	ad = ac
	ae = q
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 31 < af {
		goto N
	}
	ag = int32(1) << (uint(af) % 32)
O:
	ah = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if 31 < ah {
		goto P
	}
	ai = int32(1) << (uint(ah) % 32)
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if 31 < aj {
		goto R
	}
	ak = int32(1) << (uint(aj) % 32)
S:
	al = *(*int32)(unsafe.Add(a, uint32(h-24)))
	if 31 < al {
		goto T
	}
	am = int32(1) << (uint(al) % 32)
U:
	A = ag | (ai | (ak | (ae | am)))
	B = ad + 4
	if r&2147483644 != B {
		h = h + 32
		ad = B
		ae = A
		goto M
	}
	if ab == 0 {
		s = A
		goto e
	}
	an = B
	ao = A
	goto I
N:
	ag = -1
	goto O
P:
	ai = -1
	goto Q
R:
	ak = -1
	goto S
T:
	am = -1
	goto U
K:
	as = -1
	goto L
y:
	ax = aw
	F = E + 1
	ay = c
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = (ay + ax&223) * -1640531535
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aA != 0 {
		ax = aA
		F = F + 1
		ay = az
		goto V
	}
	G = az
	goto z
A:
	bD = *(*int32)(unsafe.Add(a, uint32(t)+56))
	bE = base.I32_rem_u_s(G, bD)
	aC = bE<<3 + aB
	aD = aC
	aE = aC + 4
	goto B
b:
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bJ = base.B2i32(L == 0)
	if L == 0 {
		y = D
		goto a
	}
	aM = bJ
	aN = L
	aO = D
	goto m
W:
	K = aF
	goto b
d:
	aL = aH - 1
	if aL != 0 {
		aH = aL
		aI = u
		goto C
	}
	goto W
E:
	if J != 0 {
		goto F
	}
	K = u
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = g + 12
	goto p
q:
	aR = 0
	m.StepsLeft = b - 1
	bM = Fn3239(m, o, d, v, N, aR)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto v
	}
	goto r
s:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l == 0 {
		x = l
		n = e
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l)+50)))
	if w == 0 {
		x = l
		n = e
		goto c
	}
	O = w & 3
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = 0
	if 4 <= uint32(w) {
		goto X
	}
	a4 = aT
	a5 = e
Y:
	R = aS + a4<<1
	a6 = O
	a7 = a5
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(R))))
	if 31 < a8 {
		goto aa
	}
	a9 = int32(1) << (uint(a8) % 32)
ab:
	ba = a7 | a9
	bb = R + 2
	bc = a6 - 1
	if bc != 0 {
		R = bb
		a6 = bc
		a7 = ba
		goto Z
	}
	x = bb
	n = ba
c:
	bd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bd != 0 {
		aP = x
		v = bd
		e = n
		goto n
	}
	be = n
	goto t
X:
	i = aS
	aU = aT
	aV = e
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*int16)(unsafe.Add(a, uint32(i+6))))
	if 31 < aW {
		goto ad
	}
	aX = int32(1) << (uint(aW) % 32)
ae:
	aY = int32(*(*int16)(unsafe.Add(a, uint32(i+4))))
	if 31 < aY {
		goto af
	}
	aZ = int32(1) << (uint(aY) % 32)
ag:
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(i+2))))
	if 31 < a0 {
		goto ah
	}
	a1 = int32(1) << (uint(a0) % 32)
ai:
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(i))))
	if 31 < a2 {
		goto aj
	}
	a3 = int32(1) << (uint(a2) % 32)
ak:
	P = aX | (aZ | (a1 | (aV | a3)))
	Q = aU + 4
	if w&65532 != Q {
		i = i + 8
		aU = Q
		aV = P
		goto ac
	}
	bP = base.B2i32(O == 0)
	if O == 0 {
		x = bP
		n = P
		goto c
	}
	a4 = Q
	a5 = P
	goto Y
ad:
	aX = -1
	goto ae
af:
	aZ = -1
	goto ag
ah:
	a1 = -1
	goto ai
aj:
	a3 = -1
	goto ak
aa:
	a9 = -1
	goto ab
u:
	m.G0 = g + 16
	m.StepsLeft = b
	return y
}
func Fn3205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bd, be, bf, bg, bh, c, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, v, L, ad, au, w, N, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, bx, by, bz, bA, bB, bC, bD, x, bE, bF, aE int32
	var bG, bH, aF, bI, ae, y, f, z, O, bJ, P, bK, aG, af, aH, aI int32
	var aJ, n, A, k, i, aK, o, e, j, h, bL, ag, bM, bN, aL, bO int32
	var bP, Q, B, bQ, aM, aN, aO, bR, bS, l, bT, bU, bV, ah, aP, bW int32
	var R, C, p, bX, aQ, bY, bZ, aR, b0, ai, b1, S, b2, aS, q, aT int32
	var aU, aV, aj, b3, b4, b5, T, b6, b7, b8, aW, aX, b9, ak, D, r int32
	var ca, E, cb, cc, cd, al, ce, cf, aY, aZ, am, U, an, cg, a0, ch int32
	var a1, ci, a2, cj, a3, a4, V, ao, W, ck, a5, ap, cl, cm, s, F int32
	var t, u, cn, a6, co, cp, cq, cr, cs, a7, a8, a9, ba, aq, ar, as int32
	var at, ct, bb, G, H, I, J, K, cu, bc, cv, X, Y, Z, aa, ab int32
	var ac, cw, cx, cy, cz, cA, cB, d, cC, cD, cE int32
	g = 0
	bd = m.G1
	if bd == 2 {
		goto h
	}
	v = l0
	L = l1
	ad = l2
	au = l3
	w = l4
	N = l5
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
	aB = g
	aC = g
	aD = g
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	x = g
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	ae = L
	y = ay
	f = az
	z = aB
	O = aC
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	aH = ae
	aI = av
	aJ = aA
	n = O
o:
	A = aH
	k = au
	i = aI
	aK = aw
	o = ax
	e = y
	j = aJ
	h = aD
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL != 0 {
		goto q
	}
	ag = base.B2i32(w == 0)
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	Q = ag
	B = o
t:
	bQ = m.G1
	aM = 0
	if base.B2i32(bQ == aM)|base.B2i32(x == aM) != 0 {
		goto u
	}
	l = j
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	R = i
	C = Q
	p = B
x:
	bX = m.G1
	if C != 0 {
		goto y
	}
	aQ = 1
z:
	if aQ != 0 {
		goto A
	}
	S = R
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	aT = S
	aU = C
D:
	aV = aT
	aj = aU
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	T = aV
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	ak = T
	D = aj
	r = p
I:
	ca = m.G1
	if ca == 0 {
		goto J
	}
	E = ak
K:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(x == 2) != 0 {
		goto L
	}
M:
	cd = m.G1
	if cd == 0 {
		am = E
		U = D
		an = r
		goto d
	}
	al = E
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	aZ = al
P:
	am = aZ
	U = D
	an = r
d:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	V = am
	ao = U
	W = an
R:
	ck = m.G1
	if ck == 0 {
		goto S
	}
	s = V
	F = ao
	t = W
	u = h
T:
	cn = m.G1
	if F != 0 {
		goto U
	}
	a6 = 1
V:
	if a6 != 0 {
		goto W
	}
X:
	cr = m.G1
	if cr == 0 {
		goto Y
	}
	a9 = s
	ba = F
Z:
	aq = a9
	ar = ba
	as = t
	at = u
e:
	ct = m.G1
	if ct != 0 {
		goto aa
	}
	bb = e
ab:
	G = bb
	H = ar
	I = as
	J = l
	K = at
a:
	cu = m.G1
	if cu == 0 {
		goto ac
	}
c:
	cv = m.G1
	if cv == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 60
	bh = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	br = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = bi
	L = bw
	ad = bj
	au = bk
	w = bl
	N = bm
	av = bn
	aw = bo
	ax = bp
	ay = bq
	az = br
	aA = bs
	aB = bt
	aC = bu
	aD = bv
	goto i
b:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ac
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ab
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 60
	m.StepsLeft = b
	return
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	x = bD
	goto k
l:
	bF = m.G0
	aE = bF - 16
	m.G0 = aE
	bG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aF = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+28)))
	ae = base.B2i32(bI&128 == aF)
	y = bG
	f = bH
	z = aE
	O = aF
	goto m
n:
	if ae != 0 {
		af = O
		goto f
	}
	if y == 0 {
		goto c
	}
	P = y
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(P)+55)))
	if bK&3 == 2 {
		goto ag
	}
	aG = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aG != 0 {
		P = aG
		goto af
	}
	af = O
f:
	if y == 0 {
		goto c
	}
	aH = w
	aI = 0
	aJ = -1
	n = af
	goto o
ag:
	af = P
	goto f
q:
	ag = aK
	goto r
s:
	if ag == 0 {
		goto ah
	}
	bO = base.B2i32(e == n)
	if e == n {
		G = i
		H = bO
		I = o
		J = j
		K = h
		goto a
	}
ai:
	bP = base.B2i32(k == N)
	if k == N {
		G = i
		H = bP
		I = o
		J = j
		K = h
		goto a
	}
	Q = z + 12
	B = 0
	goto t
ah:
	bN = base.B2i32(e == n)
	if e == n {
		G = i
		H = bN
		I = o
		J = j
		K = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL != 0 {
		goto ai
	}
	G = i
	H = aL
	I = o
	J = j
	K = h
	goto a
u:
	aN = 0
	aO = 1
	m.StepsLeft = b - 1
	bR = Fn3237(m, v, e, ad, aN, aO, Q, i, j)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aO {
		X = i
		Y = Q
		Z = B
		aa = j
		ab = h
		ac = aN
		goto b
	}
	l = bR
	goto v
w:
	if w == 0 {
		ah = B
		goto g
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+55)))
	if bU&2048 == 0 {
		ah = B
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = bV
g:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+108))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+112))
	R = aP
	C = base.B2i32(aP < bW)
	p = ah
	goto x
y:
	aQ = bX
	goto z
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(x == 1) != 0 {
		goto aj
	}
	ai = R
ak:
	b1 = m.G1
	if b1 == 0 {
		aV = ai
		aj = C
		goto E
	}
	S = ai
	goto B
aj:
	m.StepsLeft = b - 1
	bZ = Fn2482(m, f, 142, k, l, p)
	a = m.M
	b = m.StepsLeft
	aR = 1
	b0 = m.G1
	if b0 == aR {
		X = R
		Y = C
		Z = p
		aa = l
		ab = h
		ac = aR
		goto b
	}
	ai = bZ
	goto ak
C:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = S + 1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+104))
	q = aS + S*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q))) = 142
	aT = q
	aU = aS
	goto D
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+83)))
	T = b5
	goto G
H:
	if T != 0 {
		am = T
		U = aj
		an = p
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aW = b7 + b8*20
	aX = aW - 19
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ak = aX
	D = base.B2i32(b9 == 0)
	r = aW
	goto I
J:
	if D != 0 {
		al = ak
		goto N
	}
	E = r - 20
	goto K
L:
	m.StepsLeft = b - 1
	Fn2470(m, f, E, e, -6)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		X = E
		Y = D
		Z = r
		aa = l
		ab = h
		ac = 2
		goto b
	}
	goto M
O:
	cf = 250
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cf)
	aY = r - 4
	*(*int32)(unsafe.Add(a, uint32(aY))) = e
	aZ = aY
	goto P
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < a0 {
		goto al
	}
	a3 = U
am:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	V = base.B2i32(a4 == 0)
	ao = a3
	W = a4
	goto R
al:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+104))
	a1 = ch + a0*20 - 18
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(e)+55)))
	if ci&8 != 0 {
		goto an
	}
	a2 = 52
ao:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(e+a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(cj)
	a3 = a1
	goto am
an:
	a2 = 50
	goto ao
S:
	if V != 0 {
		aq = V
		ar = ao
		as = W
		at = h
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	cm = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	s = W ^ -1
	F = base.B2i32(0 <= cl+cm)
	t = ap
	u = a5
	goto T
U:
	a6 = cn
	goto V
W:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(x == 3) != 0 {
		goto ap
	}
aq:
	cq = m.G1
	if cq == 0 {
		aq = s
		ar = F
		as = t
		at = u
		goto e
	}
	goto X
ap:
	m.StepsLeft = b - 1
	Fn3235(m, t, u, s)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		X = s
		Y = F
		Z = t
		aa = l
		ab = u
		ac = 3
		goto b
	}
	goto aq
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(t)+72))
	a7 = cs + s<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+108))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	a9 = a8
	ba = a7
	goto Z
aa:
	bb = aq
	goto ab
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bc != 0 {
		A = A + 4
		k = k + 1
		i = G
		aK = H
		o = I
		e = bc
		j = J
		h = K
		goto p
	}
	goto c
ad:
	m.G0 = z + 16
	goto ae
}
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, i, e, D, ag, aE, aF, aG, aH, aI, aJ, bL, bM, bN, bO, bP int32
	var bQ, bR, l, bS, bT, aK, ah, p, E, q, bU, ai, bV, aL, bW, r int32
	var aj, N, d, bX, aM, bY, bZ, c, b0, aN, aO, ak, al, b1, aP, F int32
	var O, G, aQ, aR, b2, aS, aT, aU, b3, aV, aW, P, aX, aY, aZ, am int32
	var b4, a0, a1, Q, b5, a2, a3, a4, a5, b6, b7, an, ao, ap, a6, b8 int32
	var b9, a7, a8, a9, ba, R, bb, ca, cb, aq, ar, as, bc, cc, cd, bd int32
	var be, S, T, at, au, g, ce, bf, bg, av, bh, bi, cf, U, V, aw int32
	var cg, bj, ch, ci, cj, ck, H, I, J, W, cl, cm, bk, cn, ax, co int32
	var X, Y, Z, aa, ay, cp, cq, cr, cs, bl, bm, bn, bo, ab, s, t int32
	var u, j, ct, cu, cv, cw, cx, cy, bp, bq, az, cz, cA, cB, aA, ac int32
	var K, ad, L, cC, cD, ae, cE, cF, af, cG, cH, cI, aB, cJ, cK, cL int32
	var cM, cN, br, bs, bt, bu, cO, cP, aC, cQ, cR, n, o, cS, v, w int32
	var x, y, z, A, B, C, cT, cU, cV, cW, cX, cY, h, cZ, c0, c1 int32
	var c2, bv, aD int64
	_, _ = cK, cM
	k = 0
	bw = m.G1
	if bw == 2 {
		goto i
	}
	i = l0
	e = l1
	D = l2
	ag = l3
	aE = k
	aF = k
	aG = k
	aH = k
	aI = k
	aJ = k
	bv = 0
j:
	bL = m.G1
	if bL == 2 {
		goto k
	}
	l = k
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	ah = aE
	p = aH
	E = aI
	q = aJ
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	r = D
	aj = ah
	N = aF
	d = aG
	aD = bv
p:
	bX = m.G1
	aM = 0
	if base.B2i32(bX == aM)|base.B2i32(l == aM) != 0 {
		goto q
	}
	c = aj
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	T = r
	at = N
	au = p
	g = q
t:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	H = e
	I = T
	J = at
	W = au
v:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	ax = i
x:
	co = m.G1
	if co == 0 {
		ab = ax
		s = H
		t = I
		u = J
		j = W
		goto c
	}
	X = ax
	Y = H
	Z = I
	aa = J
	ay = W
y:
	cp = m.G1
	if cp == 0 {
		goto z
	}
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	bn = X
	bo = ay
E:
	ab = bn
	s = Y
	t = Z
	u = aa
	j = bo
c:
	ct = m.G1
	if ct == 0 {
		goto F
	}
	az = ab
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	cB = m.G1
	if cB == 0 {
		n = j
		o = g
		goto a
	}
	aA = az
	ac = s
	K = t
	ad = u
	L = j
e:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	ae = aA
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	af = ae
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
	aB = K
O:
	cJ = m.G1
	if cJ == 0 {
		goto P
	}
	bs = af
Q:
	bt = bs
	bu = aB
R:
	cO = m.G1
	if cO == 0 {
		goto S
	}
	aC = bt
T:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(l == 5) != 0 {
		goto U
	}
V:
	n = L
	o = g
a:
	cS = m.G1
	if cS == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 48
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	c2 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = bB
	e = bK
	D = bC
	ag = bD
	aE = bE
	aF = bF
	aG = bG
	aH = bH
	aI = bI
	aJ = bJ
	bv = c2
	goto j
b:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = C
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aD
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 48
	m.StepsLeft = b
	return 0
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	l = bR
	goto l
m:
	bT = m.G0
	aK = bT - 16
	m.G0 = aK
	ah = base.B2i32(D == 0)
	p = 7
	E = aK
	q = -1
	goto n
o:
	if ah != 0 {
		n = p
		o = q
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	bV = base.B2i32(ai == 0)
	if ai == 0 {
		n = p
		o = q
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aL
	aj = bV
	N = ai
	d = bW
	aD = base.I64_extend_i32_u(aL) + 1
	goto p
q:
	m.StepsLeft = b - 1
	bY = Fn2267(m, d, aD)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		v = i
		w = e
		x = r
		y = aj
		z = N
		A = p
		B = q
		C = 0
		goto b
	}
	c = bY
	goto r
s:
	if c == 0 {
		n = p
		o = q
		goto a
	}
	aN = 0
	aO = base.B2i32(r == aN)
	if aO == aN {
		goto X
	}
Y:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(r+c))) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(al)+uint32(_consts[28]))))
	aP = base.B2i32(ak <= b1)
	if aP == ak {
		goto Z
	}
	aV = aP
	aW = aO
aa:
	P = 0
	if c == P {
		Q = P
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aX == 0 {
		Q = P
		goto f
	}
	aY = aX
	aZ = P
	am = c + 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY&255)+uint32(_consts[41]))))
	a0 = b4 + aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a1 != 0 {
		aY = a1
		aZ = a0
		am = am + 1
		goto ab
	}
	Q = a0
f:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+34)))
	a2 = Q & 255
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+Q&15)+64)))
	a5 = a3 + a4*12
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+7)))
	if a2 != b6 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	an = b7
	ao = c
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap == a6 {
		goto ad
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[41]))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[41]))))
	if b8 != b9 {
		goto g
	}
ae:
	a7 = 1
	an = an + a7
	ao = ao + a7
	goto ac
X:
	base.MemoryCopy(m, c, N, r)
	goto Y
Z:
	if al == 91 {
		goto af
	}
	F = al
ag:
	O = 1
	G = c
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+c))))
	if aQ == F {
		goto ai
	}
	aS = O
	aT = aQ
aj:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aT)
	aU = 1
	O = aS + aU
	G = G + aU
	goto ah
af:
	F = 93
	goto ag
ak:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(b3)
	aV = G
	aW = F
	goto aa
ai:
	aR = O + 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aR))))
	if F != b2 {
		goto ak
	}
	aS = aR
	aT = F
	goto aj
al:
	T = base.B2i32(S < 0)
	at = aV
	au = aW
	g = S
	goto t
d:
	goto al
g:
	a8 = 1
	a9 = base.I32_extend16_s(b5)
	if a9 <= a8 {
		goto am
	}
	ba = a9
an:
	R = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = a3 + R*12
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+7)))
	if ca != a2 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(bb)))
	aq = cb
	ar = c
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as == bc {
		goto aq
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[41]))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[41]))))
	if cc != cd {
		goto h
	}
ar:
	bd = 1
	aq = aq + bd
	ar = ar + bd
	goto ap
ad:
	if ap != 0 {
		goto ae
	}
	S = a4
	goto d
am:
	ba = a8
	goto an
as:
	S = -1
	goto d
h:
	be = R + 1
	if be != ba {
		R = be
		goto ao
	}
	goto as
aq:
	if as != 0 {
		goto ar
	}
	S = R
	goto d
u:
	if T != 0 {
		X = i
		Y = e
		Z = T
		aa = at
		ay = au
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if bg == 0 {
		goto at
	}
	av = bf + 12
	bh = -1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = bh + 1
	cf = *(*int32)(unsafe.Add(a, uint32(av)))
	if bg != cf {
		av = av + 16
		bh = bi
		goto au
	}
	U = bi
av:
	V = 0
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+388))
	if cg == V {
		ab = i
		s = e
		t = aw
		u = U
		j = V
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+201)))
	if bj != 0 {
		ab = i
		s = e
		t = bj
		u = U
		j = V
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(bf+U<<4)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+g*12)))
	H = ck
	I = ch
	J = ci
	W = V
	goto v
at:
	U = -32768
	goto av
w:
	m.StepsLeft = b - 1
	cm = Fn3048(m, i, 26, I, J, H)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cn = m.G1
	if cn == bk {
		v = i
		w = H
		x = I
		y = c
		z = J
		A = W
		B = g
		C = bk
		goto b
	}
	ax = cm
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	goto A
B:
	m.StepsLeft = b - 1
	Fn2311(m, X, 25205399, E)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		v = X
		w = Y
		x = Z
		y = c
		z = aa
		A = ay
		B = g
		C = 2
		goto b
	}
	goto C
D:
	bl = 1
	bm = base.B2i32(d == 0)
	if d == 0 {
		aA = bm
		ac = Y
		K = Z
		ad = aa
		L = bl
		goto e
	}
	bn = bm
	bo = bl
	goto E
F:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(cu) <= uint32(c) {
		goto aw
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(cv) <= uint32(c) {
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(cx)) {
		cy = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = cy
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		n = j
		o = g
		goto a
	}
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+552))
	bq = base.B2i32(bp == 0)
	if bp == 0 {
		aA = bq
		ac = s
		K = t
		ad = u
		L = j
		goto e
	}
	az = bq
	goto G
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	n = j
	o = g
	goto a
H:
	m.StepsLeft = b - 1
	Fn2242(m, d, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		v = az
		w = s
		x = t
		y = c
		z = u
		A = j
		B = g
		C = 3
		goto b
	}
	goto I
J:
	cD = *(*int32)(unsafe.Add(a, _consts[29]))
	ae = base.B2i32(cD == 0)
	goto K
L:
	if ae != 0 {
		bt = ae
		bu = K
		goto R
	}
	cF = *(*int32)(unsafe.Add(a, _consts[37]))
	af = cF
	goto M
N:
	m.StepsLeft = b - 1
	cH = m.T0[af].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		v = af
		w = ac
		x = K
		y = c
		z = ad
		A = L
		B = g
		C = 4
		goto b
	}
	aB = cH
	goto O
P:
	cK = 28480488
	cL = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = cL - aB
	cM = 28480524
	cN = *(*int32)(unsafe.Add(a, _consts[39]))
	br = cN - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = br
	bs = br
	goto Q
S:
	cP = *(*int32)(unsafe.Add(a, _consts[42]))
	aC = cP
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		v = aC
		w = ac
		x = bu
		y = c
		z = ad
		A = L
		B = g
		C = 5
		goto b
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(ag))) = o
	m.G0 = E + 16
	m.StepsLeft = b
	return n
}
func Fn3266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bp, bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, H, o, I, i, aF, aG, aH, ah, ai, p, bE, bF, bG, bH, bI int32
	var bJ, bK, q, bL, bM, aI, bN, bO, c, J, f, bP, aJ, aK, aL, bQ int32
	var r, s, t, bR, aM, bS, aN, aO, bT, bU, aP, bV, aQ, bW, bX, u int32
	var aR, n, l, h, bY, g, aS, bZ, b0, aj, aT, v, ak, b1, al, am int32
	var an, ao, aU, b2, aV, aW, b3, b4, aX, b5, b6, aY, ap, w, x, j int32
	var b7, aZ, a0, y, K, z, b8, L, a1, a2, a3, b9, N, A, ca, a4 int32
	var a5, a6, a7, aq, ar, as, at, cb, a8, cc, cd, a9, ba, au, ce, cf int32
	var bb, cg, O, B, C, P, ch, bc, ci, cj, ck, bd, cl, Q, cm, cn int32
	var D, av, aw, R, S, ax, ay, co, be, cp, T, U, V, az, cq, bf int32
	var cr, cs, ct, bg, cu, aA, cv, cw, E, cx, W, X, Y, Z, aa, ab int32
	var ac, ad, cy, cz, cA, cB, cC, cD, e, cE, cF, cG int32
	var cH, F, bh, bi, bj, bk, ae, aB, aC, bl, aD, bm, aE, G, bn, af int64
	var bo, ag int64
	_ = cf
	k = 0
	bp = m.G1
	if bp == 2 {
		goto h
	}
	H = l0
	o = l1
	I = l2
	i = l3
	aF = k
	aG = k
	F = 0
	aH = k
	ah = k
	ai = k
	p = k
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	q = k
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	c = aF
	J = aG
	f = aH
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	r = H
	s = o
	t = I
o:
	bR = m.G1
	if r != 0 {
		goto p
	}
	aM = 1
q:
	if aM != 0 {
		goto r
	}
	aQ = r
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	n = aQ
	l = s
	h = t
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	w = J
	x = ah
	j = ai
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	y = w
	aC = F
	K = x
	z = p
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	ar = l
	as = y
	at = K
A:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
C:
	cd = m.G1
	if cd == 0 {
		goto a
	}
	a9 = ar
	ba = as
	au = at
D:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	O = n
	B = a9
	C = h
	P = ba
	aE = aC
F:
	ch = m.G1
	if P != 0 {
		goto G
	}
	bc = 1
H:
	if bc != 0 {
		goto I
	}
	Q = O
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	av = Q
	aw = B
	R = C
	S = P
	G = aE
	ax = au
	ay = z
c:
	co = m.G1
	if co == 0 {
		goto L
	}
	T = av
	U = aw
	V = R
	az = S
	bo = G
M:
	cq = m.G1
	if az != 0 {
		goto N
	}
	bf = 1
O:
	if bf != 0 {
		goto P
	}
	aA = T
Q:
	cv = m.G1
	if cv == 0 {
		goto R
	}
a:
	cx = m.G1
	if cx == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 48
	bt = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = bu
	o = bD
	I = bv
	i = bw
	aF = bx
	aG = by
	F = cH
	aH = bz
	ah = bA
	ai = bB
	p = bC
	goto i
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ad
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ac
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 48
	m.StepsLeft = b
	return
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	q = bK
	goto k
l:
	bM = m.G0
	aI = bM - 32
	m.G0 = aI
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	bO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c = bO
	J = base.B2i32(bN&8 == 0)
	f = aI
	goto m
n:
	if J != 0 {
		n = H
		l = o
		h = I
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if I != 0 {
		goto U
	}
	aK = aJ
V:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	r = base.B2i32(aL < bQ)
	s = aK
	t = aL
	goto o
U:
	aK = 0 - aJ
	goto V
p:
	aM = bR
	goto q
r:
	bS = m.G1
	aN = 0
	if base.B2i32(bS == aN)|base.B2i32(q == aN) != 0 {
		goto W
	}
	aP = r
X:
	bV = m.G1
	if bV == 0 {
		goto a
	}
	aQ = aP
	goto s
W:
	aO = 0
	m.StepsLeft = b - 1
	bT = Fn2482(m, c, 72, s, i, aO)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		W = r
		X = s
		Y = t
		Z = J
		ag = F
		aa = ah
		ab = ai
		ac = p
		ad = aO
		goto b
	}
	aP = bT
	goto X
t:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
	bX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	u = bX + t*20
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u))) = 72
	goto a
v:
	g = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = f + 16
	bh = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bZ != 48 {
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if b0|32 != 120 {
		goto d
	}
	aj = 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 1
	v = aj + aT
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g+aj+aT))))
	if ak == 48 {
		aj = v
		goto Y
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[28]))))
	if b1&8 == 0 {
		goto Z
	}
	al = ak
	am = v
	bi = bh
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	bj = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(al<<(uint(an)%32)))>>7)&9+al)&15) | bi<<4
	ao = am + an
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+am+an))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[28]))))
	if b2&8 != 0 {
		al = aU
		am = ao
		bi = bj
		goto aa
	}
	aV = ao
	bk = bj
	aW = g + ao
ab:
	*(*int64)(unsafe.Add(a, uint32(aS))) = bk
	if 16 < aV-v {
		aY = 2
		goto e
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ap = base.B2i32(b3 != 0)
ac:
	w = ap
	x = base.B2i32(ap == 2)
	j = g
	goto w
e:
	ap = aY
	goto ac
d:
	m.StepsLeft = b - 1
	b4 = Fn12684(m, g, 25336335)
	a = m.M
	b = m.StepsLeft
	aX = b4 & 1073741823
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+aX))))
	m.StepsLeft = b - 1
	b6 = Fn2460(m, g, aS, aX+base.B2i32(b5 != 0), 1)
	a = m.M
	b = m.StepsLeft
	aY = b6
	goto e
Z:
	aV = v
	bk = bh
	aW = g + v
	goto ab
x:
	if x != 0 {
		aB = F
		goto f
	}
	aZ = 0
	if base.B2i32(h != aZ)|base.B2i32(w != 3) == aZ {
		aB = F
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if h == 0 {
		av = n
		aw = l
		R = h
		S = w
		G = ae
		ax = x
		ay = p
		goto c
	}
	if ae != int64(-9223372036854775807-1) {
		av = n
		aw = l
		R = h
		S = w
		G = ae
		ax = x
		ay = p
		goto c
	}
	aB = ae
f:
	if j == 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = a0
	aC = aB
	K = 25171781
	z = base.B2i32(a0 == 0)
	goto y
z:
	if z != 0 {
		N = y
		A = K
		goto g
	}
	if y == 48 {
		goto ad
	}
	a2 = y
	a3 = K
ae:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[41]))))
	N = b9
	A = a3
g:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[41]))))
	a5 = base.B2i32(a4 != N)
	if a4 != N {
		a9 = l
		ba = a5
		au = A
		goto D
	}
	a6 = a5
	a7 = A
af:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	if h != 0 {
		goto ag
	}
	aq = 25404065
ah:
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	ar = aq
	as = a6
	at = a7
	goto A
ad:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if L == 0 {
		goto ai
	}
	a1 = 25171782
	if L&223 == 88 {
		a6 = L
		a7 = a1
		goto af
	}
	a2 = L
	a3 = a1
	goto ae
ai:
	N = 0
	A = 25171782
	goto g
ag:
	aq = 25348805
	goto ah
B:
	m.StepsLeft = b - 1
	Fn2311(m, n, 25307851, f)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cc = m.G1
	if cc == a8 {
		W = n
		X = ar
		Y = h
		Z = as
		ag = aC
		aa = at
		ab = j
		ac = z
		ad = a8
		goto b
	}
	goto C
E:
	m.StepsLeft = b - 1
	cf = Fn2576(m, j, f+24)
	a = m.M
	b = m.StepsLeft
	bl = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if h != 0 {
		goto aj
	}
	aD = bl
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bm = int64(uint64(aD) >> 32)
	O = bb
	B = base.I32_wrap_i64(aD)
	C = base.I32_wrap_i64(bm)
	P = base.B2i32(bb < cg)
	aE = bm
	goto F
aj:
	aD = bl ^ int64(-9223372036854775807-1)
	goto ak
G:
	bc = ch
	goto H
I:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(q == 2) != 0 {
		goto al
	}
	bd = O
am:
	cl = m.G1
	if cl == 0 {
		goto a
	}
	Q = bd
	goto J
al:
	m.StepsLeft = b - 1
	cj = Fn2482(m, c, 154, B, i, C)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		W = O
		X = B
		Y = C
		Z = P
		ag = aE
		aa = au
		ab = j
		ac = z
		ad = 2
		goto b
	}
	bd = cj
	goto am
K:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Q + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D = cn + Q*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D))) = 154
	goto a
L:
	if S == 3 {
		goto an
	}
	bn = 0 - G
ao:
	if R != 0 {
		goto ap
	}
	af = G
aq:
	be = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	T = be
	U = base.I32_wrap_i64(af)
	V = base.I32_wrap_i64(int64(uint64(af) >> 32))
	az = base.B2i32(be < cp)
	bo = af
	goto M
an:
	bn = int64(-9223372036854775807 - 1)
	goto ao
ap:
	af = bn
	goto aq
N:
	bf = cq
	goto O
P:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(q == 3) != 0 {
		goto ar
	}
	bg = T
as:
	cu = m.G1
	if cu == 0 {
		goto a
	}
	aA = bg
	goto Q
ar:
	m.StepsLeft = b - 1
	cs = Fn2482(m, c, 73, U, i, V)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		W = T
		X = U
		Y = V
		Z = az
		ag = bo
		aa = ax
		ab = j
		ac = ay
		ad = 3
		goto b
	}
	bg = cs
	goto as
R:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aA + 1
	cw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	E = cw + aA*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E))) = 73
	goto a
S:
	m.G0 = f + 32
	goto T
}
func Fn3464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cD, cE, cF, cG, cH, c, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, V, bJ, aT, bK, aU, ax, ay, bL, aV, az int32
	var aW, aA, aB, aC, aX, cX, cY, cZ, c0, c1, c2, c3, A, c4, c5, bM int32
	var bN, bO, aD, u, W, k, c6, X, bP, bQ, c7, c8, aY, aZ, a0, c9 int32
	var bR, bS, da, db, bT, aE, v, Y, dc, dd, bU, bV, bW, w, aF, a1 int32
	var l, n, de, df, bX, p, a2, bY, a3, a4, g, bZ, a5, b0, a6, a7 int32
	var dg, b1, b2, aG, f, i, dh, di, b3, b4, x, y, s, b5, Z, b6 int32
	var b7, dj, b8, b9, q, r, h, dk, a8, dl, a9, dm, ba, ca, cb, cc int32
	var bb, aH, dn, cd, ce, cf, bc, cg, ch, ci, cj, aI, aJ, aK, aL, aM int32
	var do, ck, dp, dq, cl, dr, ds, dt, bd, be, bf, bg, bh, du, aN, cm int32
	var cn, co, cp, bi, bj, bk, bl, bm, bn, dv, cq, aa, bo, bp, bq, ab int32
	var ac, dw, B, ad, br, bs, cr, dx, C, aO, D, E, F, G, H, I int32
	var dy, aP, cs, bt, bu, dz, bv, bw, bx, by, bz, bA, bB, bC, bD, dA int32
	var ct, t, J, K, L, N, O, o, z, P, Q, R, S, T, U, dB int32
	var aQ, dC, bE, dD, dE, dF, dG, dH, ae, dI, dJ, dK, dL, dM, aR, af int32
	var bF, aS, cu, dN, dO, dP, dQ, dR, dS, dT, cv, dU, dV, cw, j, cx int32
	var dW, cy, bG, dX, cz, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var ag, d9, ea, eb, cA, ec, bH, ed, ee, bI, ef, cB, eg, eh, cC, ei int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ej, ek, el, em, en, eo, d, ep, eq, er int32
	_ = eg
	e = 0
	cD = m.G1
	if cD == 2 {
		goto h
	}
	V = l0
	bJ = l1
	aT = l2
	bK = e
	aU = e
	ax = e
	ay = e
	bL = e
	aV = e
	az = e
	aW = e
	aA = e
	aB = e
	aC = e
	aX = e
i:
	cX = m.G1
	if cX == 2 {
		goto j
	}
	A = e
k:
	c4 = m.G1
	if c4 == 0 {
		goto l
	}
	aD = bJ
	u = aT
	W = bK
	k = bL
m:
	c6 = m.G1
	if c6 == 0 {
		goto n
	}
	aZ = aD
	a0 = aU
o:
	c9 = m.G1
	bR = 0
	if base.B2i32(c9 == bR)|base.B2i32(A == bR) != 0 {
		goto p
	}
	bT = W
q:
	aE = aZ
	v = bT
	Y = a0
c:
	dc = m.G1
	if dc == 0 {
		goto r
	}
	w = aE
	aF = u
	a1 = aV
	l = aW
	n = aX
s:
	de = m.G1
	if de == 0 {
		goto t
	}
	bX = ax
	p = aA
u:
	a2 = V
	bY = aF
	a3 = v
	a4 = Y
	g = bX
	bZ = ay
	a5 = a1
	b0 = az
	a6 = aB
	a7 = aC
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if dg == 0 {
		goto w
	}
	aG = bY
	f = bZ
	i = b0
x:
	dh = m.G1
	if dh == 0 {
		goto y
	}
	b3 = aG
	b4 = a3
z:
	x = a2
	y = b3
	s = b4
	b5 = a4
	Z = a5
	b6 = a6
	b7 = a7
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto B
	}
	q = b5
	r = b6
	h = b7
C:
	dk = m.G1
	if dk == 0 {
		goto D
	}
	aI = x
	aJ = y
	aK = s
	aL = q
	aM = Z
E:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(A == 1) != 0 {
		goto F
	}
G:
	dq = m.G1
	if dq == 0 {
		goto H
	}
I:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(A == 2) != 0 {
		goto J
	}
K:
	dt = m.G1
	if dt == 0 {
		cC = k
		goto L
	}
	bd = aI
	be = aJ
	bf = aK
	bg = aL
	bh = aM
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	co = bg
	cp = r
O:
	bi = bd
	bj = be
	bk = bf
	bl = co
	bm = bh
	bn = cp
P:
	dv = m.G1
	if dv == 0 {
		goto Q
	}
	aa = bi
	bo = bj
	bp = bk
	bq = bl
	ab = bm
	ac = bn
R:
	dw = m.G1
	if dw == 0 {
		goto S
	}
	C = aa
	aO = bo
	D = bp
	E = bq
	F = f
	G = ab
	H = ac
	I = h
d:
	dy = m.G1
	if dy == 0 {
		goto T
	}
	bt = aO
	bu = g
U:
	dz = m.G1
	if dz == 0 {
		t = C
		J = bt
		K = D
		L = E
		N = bu
		O = F
		o = k
		z = G
		P = i
		Q = l
		R = p
		S = H
		T = I
		U = n
		goto b
	}
	bv = C
	bw = bt
	bx = D
	by = E
	bz = bu
	bA = F
	bB = G
	bC = H
	bD = I
e:
	dA = m.G1
	if dA != 0 {
		goto V
	}
	ct = 25203168
W:
	t = bv
	J = bw
	K = bx
	L = by
	N = bz
	O = bA
	o = k
	z = ct
	P = i
	Q = l
	R = p
	S = bC
	T = bD
	U = n
b:
	dB = m.G1
	if dB == 0 {
		goto X
	}
	aQ = w
Y:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(A == 3) != 0 {
		goto Z
	}
	bH = K
aa:
	ed = m.G1
	if ed == 0 {
		goto ab
	}
	bI = t
ac:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(A == 4) != 0 {
		goto ad
	}
ae:
	cC = o
L:
	ei = m.G1
	if ei == 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
h:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 60
	cH = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = cI
	bJ = cW
	aT = cJ
	bK = cK
	aU = cL
	ax = cM
	ay = cN
	bL = cO
	aV = cP
	az = cQ
	aW = cR
	aA = cS
	aB = cT
	aC = cU
	aX = cV
	goto i
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aw
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = av
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 60
	m.StepsLeft = b
	return
j:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	A = c3
	goto k
l:
	c5 = m.G0
	bM = c5 - 144
	m.G0 = bM
	bN = 0
	bO = *(*int32)(unsafe.Add(a, uint32(aT)))
	aD = base.B2i32(bO == bN)
	u = bO
	W = bN
	k = bM
	goto m
n:
	if aD != 0 {
		aE = aD
		v = W
		Y = aU
		goto c
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	bP = 514
	if X&bP != bP {
		goto ah
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+18)))
	c7 = base.B2i32(bQ != 1)
	if bQ == 1 {
		c8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
		aE = c7
		v = c8
		Y = X
		goto c
	}
ah:
	aY = X & 1
	if aY != 0 {
		aE = aY
		v = W
		Y = X
		goto c
	}
	aZ = aY
	a0 = X
	goto o
p:
	bS = 1
	m.StepsLeft = b - 1
	da = Fn2260(m, u, bS)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == bS {
		ah = V
		ai = aZ
		aj = u
		ak = W
		al = a0
		am = ax
		an = ay
		ao = k
		ap = aV
		aq = az
		ar = aW
		as = aA
		at = aB
		au = aC
		av = aX
		aw = 0
		goto a
	}
	bT = da
	goto q
r:
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	bU = *(*int32)(unsafe.Add(a, uint32(dd)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	if v != 0 {
		goto ai
	}
	bW = 25404065
aj:
	w = bW
	aF = base.B2i32(bV <= 0)
	a1 = 25206203
	l = bU
	n = bV
	goto s
ai:
	bW = v
	goto aj
t:
	if aF != 0 {
		t = V
		J = aF
		K = v
		L = Y
		N = ax
		O = ay
		o = k
		z = a1
		P = az
		Q = l
		R = aA
		S = aB
		T = aC
		U = n
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bX = 0
	p = df
	goto u
w:
	b1 = p + g<<4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aG = base.B2i32(b2 == 0)
	f = b1
	i = b2
	goto x
y:
	if aG != 0 {
		C = a2
		aO = aG
		D = a3
		E = a4
		F = f
		G = a5
		H = a6
		I = a7
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = w
	b4 = di
	goto z
B:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	q = b8
	r = b9
	h = base.B2i32(b8 != b9)
	goto C
D:
	if h != 0 {
		bd = x
		be = y
		bf = s
		bg = q
		bh = Z
		goto M
	}
	if q != 0 {
		bi = x
		bj = y
		bk = s
		bl = q
		bm = Z
		bn = r
		goto P
	}
	if uint32(g) < 2 {
		bv = x
		bw = y
		bx = s
		by = q
		bz = g
		bA = f
		bB = Z
		bC = r
		bD = h
		goto e
	}
	a8 = 25291384
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if dl != 0 {
		t = x
		J = y
		K = s
		L = q
		N = g
		O = f
		o = k
		z = a8
		P = i
		Q = l
		R = p
		S = r
		T = h
		U = n
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a9 != 0 {
		t = x
		J = a9
		K = s
		L = q
		N = g
		O = f
		o = k
		z = a8
		P = i
		Q = l
		R = p
		S = r
		T = h
		U = n
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(dm)+48))
	ca = 0
	cb = base.B2i32(ba == ca)
	if cb == ca {
		goto ak
	}
	cg = cb
	ch = a9
	ci = ba
	cj = q
al:
	aI = cg
	aJ = ch
	aK = ci
	aL = cj
	aM = a8
	goto E
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = ba
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	cd = base.B2i32(cc != dn)
	if cd == 0 {
		goto an
	}
	cf = cd
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != 0 {
		bb = bc
		goto am
	}
	cg = cf
	ch = aH
	ci = bc
	cj = cc
	goto al
an:
	ce = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = ce
	cf = ce
	goto ao
F:
	m.StepsLeft = b - 1
	Fn2376(m, i)
	a = m.M
	b = m.StepsLeft
	ck = 1
	dp = m.G1
	if dp == ck {
		ah = aI
		ai = w
		aj = aJ
		ak = aK
		al = aL
		am = g
		an = f
		ao = k
		ap = aM
		aq = i
		ar = l
		as = p
		at = r
		au = h
		av = n
		aw = ck
		goto a
	}
	goto G
H:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cl
	goto I
J:
	m.StepsLeft = b - 1
	Fn2352(m, l)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		ah = aI
		ai = w
		aj = aJ
		ak = aK
		al = aL
		am = g
		an = f
		ao = k
		ap = aM
		aq = i
		ar = l
		as = p
		at = r
		au = h
		av = n
		aw = 2
		goto a
	}
	goto K
N:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[41]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[41]))))
	cn = base.B2i32(aN != cm)
	if aN != cm {
		aa = bd
		bo = be
		bp = bf
		bq = cn
		ab = bh
		ac = aN
		goto R
	}
	co = cn
	cp = aN
	goto O
Q:
	cq = 1
	x = bi
	y = bj + cq
	s = bk + cq
	b5 = bl
	Z = bm
	b6 = bn
	b7 = h
	goto A
S:
	if g != 0 {
		C = aa
		aO = bo
		D = bp
		E = bq
		F = f
		G = ab
		H = ac
		I = h
		goto d
	}
	B = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[43]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(w+B))))
	bs = base.B2i32(ad != br)
	if bs == 0 {
		goto aq
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[41]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[41]))))
	if cr != dx {
		C = aa
		aO = ad
		D = B
		E = cr
		F = bs
		G = ab
		H = ac
		I = h
		goto d
	}
ar:
	B = B + 1
	goto ap
aq:
	if ad != 0 {
		goto ar
	}
	bv = aa
	bw = ad
	bx = B
	by = br
	bz = g
	bA = bs
	bB = ab
	bC = ac
	bD = h
	goto e
T:
	aP = g + 1
	cs = base.B2i32(n != aP)
	if n != aP {
		a2 = C
		bY = cs
		a3 = D
		a4 = E
		g = aP
		bZ = F
		a5 = G
		b0 = i
		a6 = H
		a7 = I
		goto v
	}
	bt = cs
	bu = aP
	goto U
V:
	ct = bB
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	aQ = o + 16
	goto Y
Z:
	bE = 0
	dD = m.G1
	if dD == 2 {
		goto as
	}
	aR = 128
	af = aQ
	bF = z
	aS = o
	cu = bE
at:
	dN = m.G1
	if dN == 2 {
		goto au
	}
	cv = bE
av:
	dU = m.G1
	if dU == 0 {
		goto aw
	}
	j = cu
	cx = bE
ax:
	dW = m.G1
	if dW == 0 {
		goto ay
	}
	bG = aR
az:
	dX = m.G1
	cz = 0
	if base.B2i32(dX == cz)|base.B2i32(cv == cz) != 0 {
		goto aA
	}
aB:
	dZ = m.G1
	if dZ == 0 {
		goto aC
	}
f:
	d2 = m.G1
	if d2 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ec = m.G1
	if ec == 1 {
		ah = t
		ai = aQ
		aj = J
		ak = K
		al = L
		am = N
		an = O
		ao = o
		ap = z
		aq = P
		ar = Q
		as = R
		at = S
		au = T
		av = U
		aw = 3
		goto a
	}
	bH = cA
	goto aa
as:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aR = dI
	af = dJ
	bF = dK
	aS = dL
	cu = dM
	goto at
aE:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = j
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	cA = 0
	goto g
au:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	cv = dT
	goto av
aw:
	dV = m.G0
	cw = dV - 32
	m.G0 = cw
	j = cw
	cx = base.B2i32(aR <= 0)
	goto ax
ay:
	if cx != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aR
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cy
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	bG = j + 8
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2256(m, bG, bF, aS)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aE
	}
	goto aB
aC:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(af+d0))) = uint8(d1)
	goto f
aD:
	m.G0 = j + 32
	cA = af
	goto g
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 1
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	bI = ee
	goto ac
ad:
	cB = 1
	m.StepsLeft = b - 1
	eg = Fn2315(m, bI, bH, -1, cB, -1)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == cB {
		ah = bI
		ai = aQ
		aj = J
		ak = bH
		al = L
		am = N
		an = O
		ao = o
		ap = z
		aq = P
		ar = Q
		as = R
		at = S
		au = T
		av = U
		aw = 4
		goto a
	}
	goto ae
af:
	m.G0 = cC + 144
	goto ag
}
func Fn3541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var ad, aB, b, ae, af, ag, u, v, w, f, x, y, g, ah, z, h int32
	var A, B, e, i, aC, ai, aj, C, D, ak, j, E, F, al, k, G int32
	var am, l, aD, H, I, aE, an, J, K, ao, n, L, N, ap, o, O int32
	var P, aq, p, ar, Q, R, S, T, q, U, V, as, W, r, at, d int32
	var X, au, av, aw, ax, Y, ay, Z, aa, s, ab, az, ac, t, aA int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	_ = aC
	ad = 0
	aB = m.G0
	b = aB - 16
	m.G0 = b
	if l1 == 133 {
		goto k
	}
	e = l1
	i = ad
l:
	aC = base.B2i32(e != 126)
	if e != 126 {
		P = i
		goto f
	}
	ai = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = ai
	aj = l0 + i
	C = ai
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aH = Fn2455(m, C+aj, b+12)
	c = m.M
	a = m.StepsLeft
	D = C + base.I32_wrap_i64(aH)
	ak = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if ak&-2 == 184 {
		C = D
		goto m
	}
	if ak != 22 {
		G = D
		goto g
	}
	j = 1
	E = D
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aI = Fn2455(m, E+aj, b+12)
	c = m.M
	a = m.StepsLeft
	F = E + base.I32_wrap_i64(aI)
	al = *(*int32)(unsafe.Add(c, uint32(b)+12))
	switch al - 22 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if al != 186 {
		k = j
		goto b
	}
	G = F
g:
	am = G + i
	l = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	m.StepsLeft = a - 1
	aJ = Fn2455(m, l0+am+l, b+12)
	c = m.M
	a = m.StepsLeft
	aD = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if 4294967293 < uint32(aD-186) {
		l = base.I32_wrap_i64(aJ) + l
		goto q
	}
	H = l + am
	I = l0 + H
	aE = int32(*(*uint8)(unsafe.Add(c, uint32(I))))
	if aE != 40 {
		P = H
		goto f
	}
	an = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = an
	J = an
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aK = Fn2455(m, J+I, b+12)
	c = m.M
	a = m.StepsLeft
	K = J + base.I32_wrap_i64(aK)
	ao = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if ao&-2 == 184 {
		J = K
		goto r
	}
	if ao != 22 {
		O = K
		goto h
	}
	n = 1
	L = K
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aL = Fn2455(m, L+I, b+12)
	c = m.M
	a = m.StepsLeft
	N = L + base.I32_wrap_i64(aL)
	ap = *(*int32)(unsafe.Add(c, uint32(b)+12))
	switch ap - 22 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if ap != 186 {
		o = n
		goto c
	}
	O = N
h:
	P = O + H
f:
	aq = 0
	p = P
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = ar
	Q = l0 + p
	R = ar
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aM = Fn2455(m, R+Q, b+12)
	c = m.M
	a = m.StepsLeft
	S = R + base.I32_wrap_i64(aM)
	T = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if T&-2 == 184 {
		R = S
		goto w
	}
	if T == 22 {
		goto x
	}
	d = T
	X = S
y:
	au = d - 114
	if int32(1)<<(uint(au)%32)&7745 != 0 {
		goto z
	}
	av = 0
A:
	if av != 0 {
		goto a
	}
	if base.B2i32(d == 121)&base.B2i32(aq != 131) != 0 {
		goto a
	}
	if d <= 95 {
		goto B
	}
	if d == 96 {
		goto a
	}
	if d == 133 {
		goto a
	}
	if d == 186 {
		goto a
	}
C:
	if base.B2i32(base.B2i32(e != 19) == 0)&base.B2i32(d == 132) != 0 {
		goto a
	}
	if d == 19 {
		goto D
	}
E:
	aq = d
	p = X + p
	goto v
k:
	ae = 0
	m.StepsLeft = a - 1
	af = Fn3541(m, l0, ae)
	c = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = ae
	ag = l0 + af
	u = ad
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aF = Fn2455(m, u+ag, b+12)
	c = m.M
	a = m.StepsLeft
	v = u + base.I32_wrap_i64(aF)
	w = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if w&-2 == 184 {
		u = v
		goto F
	}
	if w != 22 {
		A = w
		B = v
		goto i
	}
	f = 1
	x = v
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aG = Fn2455(m, x+ag, b+12)
	c = m.M
	a = m.StepsLeft
	y = x + base.I32_wrap_i64(aG)
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	switch g - 22 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if g != 186 {
		z = g
		h = f
		goto d
	}
	A = g
	B = y
i:
	e = A
	i = B + af
	goto l
J:
	A = z
	B = y
	goto i
d:
	if 0 < h {
		f = h
		x = y
		goto G
	}
	goto J
I:
	ah = 22
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = ah
	z = ah
	h = f - 1
	goto d
H:
	z = 22
	h = f + 1
	goto d
K:
	G = F
	goto g
b:
	if 0 < k {
		j = k
		E = F
		goto n
	}
	goto K
p:
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 22
	k = j - 1
	goto b
o:
	k = j + 1
	goto b
L:
	O = N
	goto h
c:
	if 0 < o {
		n = o
		L = N
		goto s
	}
	goto L
u:
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 22
	o = n - 1
	goto c
t:
	o = n + 1
	goto c
M:
	m.G0 = b + 16
	m.StepsLeft = a
	return p
a:
	goto M
x:
	q = 1
	U = S
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aN = Fn2455(m, U+Q, b+12)
	c = m.M
	a = m.StepsLeft
	V = *(*int32)(unsafe.Add(c, uint32(b)+12))
	switch V - 22 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	if V != 186 {
		W = V
		r = q
		goto e
	}
	goto a
Q:
	d = W
	X = at
	goto y
e:
	at = U + base.I32_wrap_i64(aN)
	if 0 < r {
		q = r
		U = at
		goto N
	}
	goto Q
P:
	as = 22
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = as
	W = as
	r = q - 1
	goto e
O:
	W = 22
	r = q + 1
	goto e
z:
	av = base.B2i32(uint32(au) <= 12)
	goto A
B:
	if 3 <= uint32(d-23) {
		goto C
	}
	goto a
D:
	if e != 126 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = aw
	ax = X + Q
	Y = aw
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aO = Fn2455(m, Y+ax, b+12)
	c = m.M
	a = m.StepsLeft
	ay = Y + base.I32_wrap_i64(aO)
	Z = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if Z&-2 == 184 {
		Y = ay
		goto R
	}
	if Z == 22 {
		goto S
	}
	aA = Z
T:
	if aA != 132 {
		goto a
	}
	goto E
S:
	aa = ay
	s = 1
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aP = Fn2455(m, aa+ax, b+12)
	c = m.M
	a = m.StepsLeft
	ab = *(*int32)(unsafe.Add(c, uint32(b)+12))
	switch ab - 22 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	if ab == 186 {
		goto a
	}
	ac = ab
	t = s
j:
	if 0 < t {
		aa = aa + base.I32_wrap_i64(aP)
		s = t
		goto U
	}
	aA = ac
	goto T
W:
	az = 22
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = az
	ac = az
	t = s - 1
	goto j
V:
	ac = 22
	t = s + 1
	goto j
}
func Fn3610(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, br, bs, bt, bu, bv, w, bw, bx, by, bz, bA, e, f, aA, aB int32
	var aC, bB, bC, bD, bE, bF, bG, bH, g, bI, bJ, bK, aD, bL, L, N int32
	var r, bM, aE, bN, aF, O, bO, bP, bQ, bR, bS, P, bT, bU, bV, bW int32
	var Q, s, aG, aH, bX, bY, bZ, b0, b1, b2, b3, ai, b4, b5, R, d int32
	var b6, b7, S, b8, aI, b9, aJ, ca, cb, cc, cd, ce, aK, aj, cf, cg int32
	var D, ch, aL, ci, cj, aM, ck, aN, cl, cm, aO, cn, aP, aQ, ak, co int32
	var cp, cq, cr, aR, aS, aT, cs, ct, cu, cv, cw, cx, T, cy, cz, cA int32
	var U, cB, al, cC, am, cD, cE, aU, c, cF, V, cG, E, cH, aV, cI int32
	var aW, aX, cJ, cK, cL, cM, cN, W, cO, cP, cQ, cR, t, an, x, ao int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, aY, c0, c1, aZ, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, X, db, dc, dd, a0, de, df, dg, dh, a1, di int32
	var a2, a3, dj, dk, u, dl, a4, dm, a5, dn, do, dp, y, dq, a6, dr int32
	var ds, dt, Y, du, dv, dw, ap, dx, Z, z, dy, dz, aa, dA, dB, dC int32
	var aq, dD, dE, a7, dF, dG, a8, a9, ba, bb, ar, dH, dI, ab, dJ, dK int32
	var dL, bc, bd, F, dM, dN, q, as, h, dO, dP, ac, A, B, dQ, dR int32
	var be, ad, dS, bf, dT, dU, dV, at, dW, bg, dX, dY, dZ, v, ae, au int32
	var av, af, d0, d1, bh, bi, d2, bj, bk, d3, d4, d5, bl, d6, G, d7 int32
	var aw, d8, d9, ea, i, j, k, l, n, o, eb, ec, ed, ee, ef, eg int32
	var C, eh, ei, ej int32
	var ek, ag, el, bm, H, em, en, bn, bo, ax, eo, bp, I, ay, ah, bq int64
	var ep, J, eq, az, p int64
	_, _ = dE, dF
	K = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	e = l0
	f = l1
	aA = K
	aB = K
	aC = K
	ag = 0
i:
	bB = m.G1
	if bB == 2 {
		goto j
	}
	g = K
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	L = aA
	N = aB
	r = aC
m:
	bM = m.G1
	if N != 0 {
		goto n
	}
	aE = 1
o:
	if aE != 0 {
		goto p
	}
	am = L
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
	aU = am
s:
	c = aU
t:
	cF = m.G1
	if cF != 0 {
		goto u
	}
	V = base.B2i32(c == 0)
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	E = V
	H = ag
x:
	cH = m.G1
	if E != 0 {
		goto y
	}
	aV = 1
z:
	if aV != 0 {
		goto A
	}
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	a2 = E
	bo = H
D:
	a3 = a2
	ax = bo
E:
	dj = m.G1
	if dj == 0 {
		goto F
	}
	u = a3
G:
	dl = m.G1
	if u != 0 {
		goto H
	}
	a4 = 1
I:
	if a4 != 0 {
		goto J
	}
K:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	y = r
	I = ax
M:
	dq = m.G1
	if y != 0 {
		goto N
	}
	a6 = 1
O:
	if a6 != 0 {
		goto P
	}
	q = e
	as = f
	h = c
	J = I
Q:
	dO = m.G1
	if dO == 0 {
		goto R
	}
	ac = as
	A = u
	B = y
S:
	dQ = m.G1
	if dQ == 0 {
		goto T
	}
	ad = ac
U:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	dU = m.G1
	if dU == 0 {
		goto X
	}
	at = ad
Y:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 7) != 0 {
		goto Z
	}
aa:
	dY = m.G1
	if dY == 0 {
		goto ab
	}
	v = q
	ae = at
	au = h
	av = A
	af = B
	az = J
ac:
	d0 = m.G1
	d1 = m.G1
	if d1 != 0 {
		goto ad
	}
	bh = base.B2i32(af&16 == 0)
ae:
	if bh != 0 {
		goto af
	}
	bi = 1
ag:
	if bi != 0 {
		goto ah
	}
ai:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
ak:
	G = v
b:
	d7 = m.G1
	if d7 == 0 {
		goto al
	}
d:
	m.StepsLeft = b
	return
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	by = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ek = *(*int64)(unsafe.Add(a, uint32(w)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = bw
	f = bA
	aA = bx
	aB = by
	aC = bz
	ag = ek
	goto i
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = o
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(C)+20)) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 28
	m.StepsLeft = b
	return
j:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	g = bH
	goto k
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(aD)+16)))
	L = aD
	N = base.B2i32(bL < 0)
	r = bK
	goto m
n:
	aE = bM
	goto o
p:
	bN = m.G1
	aF = 0
	if base.B2i32(bN == aF)|base.B2i32(g == aF) != 0 {
		goto am
	}
	al = L
an:
	cC = m.G1
	if cC == 0 {
		c = al
		goto t
	}
	am = al
	goto q
am:
	O = 0
	bO = m.G1
	if bO == 2 {
		goto ao
	}
	Q = e
	s = O
	aG = O
	aH = O
ap:
	bX = m.G1
	if bX == 2 {
		goto aq
	}
	ai = O
ar:
	b4 = m.G1
	if b4 == 0 {
		goto as
	}
	R = aG
	d = aH
at:
	b6 = m.G1
	if b6 == 0 {
		goto au
	}
	S = Q
av:
	b8 = m.G1
	if S != 0 {
		goto aw
	}
	aI = 1
ax:
	if aI != 0 {
		goto ay
	}
az:
	cc = m.G1
	if cc == 0 {
		goto aA
	}
e:
	ce = m.G1
	if ce == 0 {
		goto aB
	}
	aj = S
aC:
	cf = m.G1
	if cf == 0 {
		goto aD
	}
	D = R
aE:
	ch = m.G1
	if D != 0 {
		goto aF
	}
	aL = 1
aG:
	if aL != 0 {
		goto aH
	}
	aO = D
aI:
	cn = m.G1
	if cn == 0 {
		goto aJ
	}
	aQ = aO
aK:
	ak = aQ
aL:
	co = m.G1
	if co == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cB = m.G1
	if cB == 1 {
		i = e
		j = f
		k = L
		l = N
		n = r
		p = ag
		o = 0
		goto a
	}
	al = U
	goto an
ao:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	bU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bT
	s = bU
	aG = bW
	aH = bV
	goto ap
f:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aT
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aR
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aS
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	U = 0
	goto c
aq:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ai = b3
	goto ar
as:
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(0 < s)
	d = b5
	goto at
au:
	if R != 0 {
		aj = Q
		goto aC
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	S = base.B2i32(b7&144 == 0)
	goto av
aw:
	aI = b8
	goto ax
ay:
	b9 = m.G1
	aJ = 0
	if base.B2i32(b9 == aJ)|base.B2i32(ai == aJ) != 0 {
		goto aN
	}
aO:
	cb = m.G1
	if cb == 0 {
		goto e
	}
	goto az
aN:
	m.StepsLeft = b - 1
	Fn2316(m, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aR = S
		aS = R
		aT = 0
		goto f
	}
	goto aO
aA:
	cd = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cd)
	goto e
aB:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	U = aK
	goto c
aD:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	D = base.B2i32(s <= cg)
	goto aE
aF:
	aL = ch
	goto aG
aH:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ai == 1) != 0 {
		goto aP
	}
	aN = D
aQ:
	cl = m.G1
	if cl == 0 {
		goto aR
	}
	aO = aN
	goto aI
aP:
	m.StepsLeft = b - 1
	cj = Fn2312(m, d, s, 0)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ck = m.G1
	if ck == aM {
		aR = aj
		aS = D
		aT = aM
		goto f
	}
	aN = cj
	goto aQ
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = cm
	goto aL
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	aQ = aP
	goto aK
aM:
	cp = 32768
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if ak == 0 {
		goto aS
	}
	if s != 0 {
		goto aT
	}
aU:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = cr
	goto c
aS:
	U = 0
	goto c
aT:
	base.MemoryFill(m, ak, int32(0), s)
	goto aU
r:
	cE = *(*int32)(unsafe.Add(a, uint32(am)+8))
	aU = cE
	goto s
u:
	V = N
	goto v
w:
	if V != 0 {
		v = e
		ae = f
		au = c
		av = V
		af = r
		az = ag
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	el = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(c)+16))
	E = base.B2i32(uint64(bm+2) < uint64(el))
	H = bm
	goto x
y:
	aV = cH
	goto z
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 1) != 0 {
		goto aV
	}
aW:
	df = m.G1
	if df == 0 {
		a3 = E
		ax = H
		goto E
	}
	goto B
aV:
	aW = 2
	aX = 0
	cJ = m.G1
	if cJ == aW {
		goto aX
	}
	t = c
	an = 25303277
	x = aW
	ao = aX
aY:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto aZ
	}
	aY = aX
a0:
	if base.B2i32(cS == 0)|base.B2i32(aY == 0) != 0 {
		goto a1
	}
	aZ = ao
a2:
	c2 = m.G1
	if c2|aZ == 0 {
		goto a3
	}
g:
	a0 = 1
	de = m.G1
	if de == a0 {
		i = e
		j = f
		k = c
		l = E
		n = r
		p = H
		o = a0
		goto a
	}
	goto aW
aX:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 16
	cN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	cP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = cO
	an = cP
	x = cQ
	ao = cR
	goto aY
a4:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ao
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	goto g
aZ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aY = cZ
	goto a0
a1:
	m.StepsLeft = b - 1
	c0 = Fn2931(m, t, x)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a4
	}
	aZ = c0
	goto a2
a3:
	if x != 0 {
		goto a5
	}
a6:
	em = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = em + base.I64_extend_i32_u(x)
	goto g
a5:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	base.MemoryCopy(m, c3+c4, an, x)
	goto a6
C:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = dh + base.I32_wrap_i64(H)
	di = 93
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(di)
	en = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bn = en + 2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bn
	a2 = a1
	bo = bn
	goto D
F:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	u = base.B2i32(dk == 0)
	goto G
H:
	a4 = dl
	goto I
J:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 2) != 0 {
		goto a7
	}
a8:
	do = m.G1
	if do == 0 {
		goto a9
	}
	goto K
a7:
	a5 = 0
	m.StepsLeft = b - 1
	Fn2937(m, c, a5, a5)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = e
		j = f
		k = c
		l = u
		n = r
		p = ax
		o = 2
		goto a
	}
	goto a8
a9:
	m.StepsLeft = b
	return
L:
	eo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bp = eo - 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bp
	y = base.B2i32(r&16 == 0)
	I = bp
	goto M
N:
	a6 = dq
	goto O
P:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 3) != 0 {
		goto ba
	}
bb:
	dt = m.G1
	if dt != 0 {
		goto bc
	}
	Y = base.B2i32(f == 0)
bd:
	du = m.G1
	if du == 0 {
		goto be
	}
	Z = Y
	z = c
	ah = I
bf:
	dy = m.G1
	if dy == 0 {
		goto bg
	}
	aa = Z
bh:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 4) != 0 {
		goto bi
	}
	aq = aa
bj:
	dD = m.G1
	if dD == 0 {
		goto bk
	}
	a9 = aq
	ba = f
bl:
	bb = a9
	ar = ba
bm:
	dH = m.G1
	if dH == 0 {
		goto bn
	}
	ab = bb
bo:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 5) != 0 {
		goto bp
	}
bq:
	dL = m.G1
	if dL == 0 {
		goto br
	}
	bc = ab
	bd = ar
	F = z
	bq = ah
bs:
	dM = m.G1
	if dM == 0 {
		goto bt
	}
	q = bc
	as = bd
	h = F
	J = bq
	goto Q
ba:
	m.StepsLeft = b - 1
	Fn2941(m, c)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		i = e
		j = f
		k = c
		l = u
		n = y
		p = I
		o = 3
		goto a
	}
	goto bb
bc:
	Y = e
	goto bd
be:
	if Y != 0 {
		bc = Y
		bd = f
		F = c
		bq = I
		goto bs
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dv != 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = dw - 8
	ay = *(*int64)(unsafe.Add(a, uint32(ap)))
	if !(2 <= uint64(ay)) {
		dx = *(*int32)(unsafe.Add(a, _consts[29]))
		Z = base.B2i32(dx == 0)
		z = ap
		ah = ay
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(ap))) = ay - 1
	m.StepsLeft = b
	return
bg:
	if Z != 0 {
		bb = Z
		ar = f
		goto bm
	}
	dz = *(*int32)(unsafe.Add(a, _consts[37]))
	aa = dz
	goto bh
bi:
	m.StepsLeft = b - 1
	dB = m.T0[aa].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = aa
		j = f
		k = z
		l = u
		n = y
		p = ah
		o = 4
		goto a
	}
	aq = dB
	goto bj
bk:
	dE = 28480488
	a7 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = a7 - aq
	dF = 28480524
	dG = *(*int32)(unsafe.Add(a, _consts[39]))
	a8 = dG - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = a8
	a9 = a8
	ba = a7
	goto bl
bn:
	dI = *(*int32)(unsafe.Add(a, _consts[42]))
	ab = dI
	goto bo
bp:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = ab
		j = ar
		k = z
		l = u
		n = y
		p = ah
		o = 5
		goto a
	}
	goto bq
br:
	m.StepsLeft = b
	return
bt:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+25)))
	if dN != 0 {
		goto d
	}
	ep = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = ep - 1
	m.StepsLeft = b
	return
R:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = base.B2i32(as == 0)
	A = dP
	B = base.I32_wrap_i64(J)
	goto S
T:
	if ac != 0 {
		at = ac
		goto Y
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if dR != 0 {
		goto bu
	}
	be = 1419
bv:
	ad = be
	goto U
bu:
	be = -1
	goto bv
V:
	bf = 1
	m.StepsLeft = b - 1
	Fn2400(m, q, A, B, bf, ad)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bf {
		i = q
		j = ad
		k = h
		l = A
		n = B
		p = J
		o = 6
		goto a
	}
	goto W
X:
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(dV)
	G = q
	goto b
Z:
	bg = 1
	m.StepsLeft = b - 1
	Fn2400(m, q, A, B, bg, -1)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bg {
		i = q
		j = at
		k = h
		l = A
		n = B
		p = J
		o = 7
		goto a
	}
	goto aa
ab:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if dZ != 0 {
		G = q
		goto b
	}
	eq = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eq - 1
	G = q
	goto b
ad:
	bh = ae
	goto ae
af:
	bi = d0
	goto ag
ah:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 8) != 0 {
		goto bw
	}
bx:
	d4 = m.G1
	if d4 == 0 {
		G = v
		goto b
	}
	goto ai
bw:
	bj = 1
	bk = 0
	m.StepsLeft = b - 1
	Fn2400(m, v, 27730815, bj, bk, bk)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bj {
		i = v
		j = ae
		k = au
		l = av
		n = af
		p = az
		o = 8
		goto a
	}
	goto bx
aj:
	bl = 1
	m.StepsLeft = b - 1
	Fn2400(m, v, 25303147, 2, bl, 0)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bl {
		i = v
		j = ae
		k = au
		l = av
		n = af
		p = az
		o = 9
		goto a
	}
	goto ak
al:
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	d8 = 74
	*(*uint8)(unsafe.Add(a, uint32(aw)+19)) = uint8(d8)
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+16)))
	ea = d9 | 2048
	*(*uint16)(unsafe.Add(a, uint32(aw)+16)) = uint16(ea)
	goto d
}
func Fn3628(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aU, aV, aW, aX, aY, r, aZ, a0, a1, a2, a3, a4, a5, c, P int32
	var ah, ai, Q, R, S, a6, a7, a8, a9, ba, bb, bc, d, bd, be, bf int32
	var B, s, bg, y, z, T, U, bh, aj, ak, al, am, an, ao, v, ap int32
	var aq, ar, i, bi, as, at, au, av, t, aw, ax, bj, e, bk, bl, bm int32
	var C, ay, V, bn, az, D, A, bo, aA, bp, bq, W, aB, br, bs, aC int32
	var aD, bt, aE, X, Y, f, g, h, bu, bv, bw, aF, bx, by, Z, aG int32
	var aa, ab, bz, aH, bA, bB, aI, E, w, bC, bD, F, bE, bF, G, bG int32
	var bH, bI, ac, bJ, bK, bL, bM, bN, aJ, aK, aL, bO, bP, H, bQ, bR int32
	var aM, bS, aN, I, x, bT, bU, J, bV, bW, K, bX, bY, bZ, ad, b0 int32
	var b1, b2, b3, b4, aO, aP, aQ, b5, b6, L, b7, b8, ae, b9, ca, N int32
	var cb, cc, O, cd, ce, cf, af, cg, ch, ci, cj, ck, aR, aS, aT, cl int32
	var cm, ag, cn, co, j, k, l, n, o, p, cp, cq, cr, cs, ct, cu int32
	var u, cv, cw, cx int32
	_, _, _, _, _, _ = bK, bM, b1, b3, ch, cj
	q = 0
	aU = m.G1
	if aU == 2 {
		goto d
	}
	c = l0
	P = q
	ah = q
	ai = q
	Q = q
	R = q
	S = q
e:
	a6 = m.G1
	if a6 == 2 {
		goto f
	}
	d = q
g:
	bd = m.G1
	if bd == 0 {
		goto h
	}
	B = ah
	s = ai
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	al = P
	am = B
	an = Q
	ao = R
	v = S
k:
	ap = al
	aq = am
	ar = an
	i = ao
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto m
	}
	au = ap
	av = aq
	t = ar
n:
	aw = au
	ax = av
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto p
	}
	D = aw
	A = ax
q:
	bo = m.G1
	aA = 0
	if base.B2i32(bo == aA)|base.B2i32(d == aA) != 0 {
		goto r
	}
s:
	bq = m.G1
	if bq == 0 {
		aw = D
		ax = A
		goto o
	}
	W = D
	aB = A
t:
	br = m.G1
	if br == 0 {
		goto u
	}
	X = W
	Y = aB
	f = t
	g = i
	h = v
b:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	aa = X
	ab = Y
w:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	E = aa
	w = ab
A:
	bC = m.G1
	if bC == 0 {
		goto B
	}
	F = E
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
	G = F
E:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	ac = G
G:
	bJ = m.G1
	if bJ == 0 {
		goto H
	}
	aK = ac
I:
	aL = aK
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	H = aL
L:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
N:
	aM = H
O:
	bS = m.G1
	if bS == 0 {
		goto P
	}
	I = aM
	x = w
Q:
	bT = m.G1
	if bT == 0 {
		goto R
	}
	J = I
S:
	bV = m.G1
	if bV == 0 {
		goto T
	}
	K = J
U:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	ad = K
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	aP = ad
Y:
	aQ = aP
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
	L = aQ
ab:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
ad:
	ae = L
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	N = x
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	O = N
ai:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 6) != 0 {
		goto aj
	}
	af = O
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	aS = af
am:
	aT = aS
an:
	cl = m.G1
	if cl == 0 {
		goto ao
	}
	ag = aT
ap:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
c:
	m.StepsLeft = b
	return
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aZ
	P = a4
	ah = a5
	ai = a0
	Q = a1
	R = a2
	S = a3
	goto e
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = p
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 28
	m.StepsLeft = b
	return
f:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	d = bc
	goto g
h:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	B = base.B2i32(bf == 0)
	s = be
	goto i
j:
	if B != 0 {
		X = P
		Y = B
		f = Q
		g = R
		h = S
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	T = 1
	U = int32(uint32(z) >> (uint(T) % 32))
	bh = base.B2i32(uint32(y) < uint32(z))
	if uint32(y) < uint32(z) {
		goto ar
	}
	aj = U - T
as:
	if uint32(y) < uint32(z) {
		goto at
	}
	ak = U
au:
	al = y
	am = bh
	an = U
	ao = ak
	v = aj
	goto k
ar:
	aj = y & (z - T)
	goto as
at:
	ak = 0
	goto au
m:
	as = i << 2
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	au = as
	av = at
	t = as + at
	goto n
p:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = base.B2i32(e == 0)
	if e == 0 {
		W = bk
		aB = e
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bm - 1
	C = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if C != 0 {
		goto av
	}
	az = C
aw:
	D = az
	A = e
	goto q
av:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(V)+44))
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = bn - 1
	az = V
	goto aw
r:
	m.StepsLeft = b - 1
	Fn3635(m, A)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		j = D
		k = A
		l = t
		n = i
		o = v
		p = 0
		goto a
	}
	goto s
u:
	bs = base.B2i32(i == v)
	if i == v {
		X = W
		Y = bs
		f = t
		g = i
		h = v
		goto b
	}
	aC = 1
	aD = i + aC
	bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aE = bt - aC
	ap = aD
	aq = aE
	ar = t
	i = aD & aE
	goto l
v:
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = bv - bw
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aF
	bx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = bx - by
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z
	aG = aF - Z + 10
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aG
	aa = Z
	ab = aG
	goto w
x:
	m.StepsLeft = b - 1
	Fn3630(m, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bA = m.G1
	if bA == aH {
		j = aa
		k = ab
		l = f
		n = g
		o = h
		p = aH
		goto a
	}
	goto y
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	E = base.B2i32(aI == 0)
	w = aI
	goto A
B:
	if E != 0 {
		aM = E
		goto O
	}
	bD = *(*int32)(unsafe.Add(a, _consts[29]))
	F = base.B2i32(bD == 0)
	goto C
D:
	if F != 0 {
		aL = F
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, _consts[37]))
	G = bF
	goto E
F:
	m.StepsLeft = b - 1
	bH = m.T0[G].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = G
		k = w
		l = f
		n = g
		o = h
		p = 2
		goto a
	}
	ac = bH
	goto G
H:
	bK = 28480488
	bL = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = bL - ac
	bM = 28480524
	bN = *(*int32)(unsafe.Add(a, _consts[39]))
	aJ = bN - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = aJ
	aK = aJ
	goto I
K:
	bP = *(*int32)(unsafe.Add(a, _consts[42]))
	H = bP
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = H
		k = w
		l = f
		n = g
		o = h
		p = 3
		goto a
	}
	goto N
P:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	I = base.B2i32(aN == 0)
	x = aN
	goto Q
R:
	if I != 0 {
		ae = I
		goto ae
	}
	bU = *(*int32)(unsafe.Add(a, _consts[29]))
	J = base.B2i32(bU == 0)
	goto S
T:
	if J != 0 {
		aQ = J
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, _consts[37]))
	K = bW
	goto U
V:
	m.StepsLeft = b - 1
	bY = m.T0[K].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = K
		k = x
		l = f
		n = g
		o = h
		p = 4
		goto a
	}
	ad = bY
	goto W
X:
	b1 = 28480488
	b2 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = b2 - ad
	b3 = 28480524
	b4 = *(*int32)(unsafe.Add(a, _consts[39]))
	aO = b4 - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = aO
	aP = aO
	goto Y
aa:
	b6 = *(*int32)(unsafe.Add(a, _consts[42]))
	L = b6
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = L
		k = x
		l = f
		n = g
		o = h
		p = 5
		goto a
	}
	goto ad
af:
	ca = *(*int32)(unsafe.Add(a, _consts[29]))
	N = base.B2i32(ca == 0)
	goto ag
ah:
	if N != 0 {
		aT = N
		goto an
	}
	cc = *(*int32)(unsafe.Add(a, _consts[37]))
	O = cc
	goto ai
aj:
	m.StepsLeft = b - 1
	ce = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = ae
		k = O
		l = f
		n = g
		o = h
		p = 6
		goto a
	}
	af = ce
	goto ak
al:
	ch = 28480488
	ci = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = ci - af
	cj = 28480524
	ck = *(*int32)(unsafe.Add(a, _consts[39]))
	aR = ck - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = aR
	aS = aR
	goto am
ao:
	cm = *(*int32)(unsafe.Add(a, _consts[42]))
	ag = cm
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = ae
		k = ag
		l = f
		n = g
		o = h
		p = 7
		goto a
	}
	goto c
	goto c
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bP, bQ, bR, bS, bT, v, bU, bV, bW, bX, bY, bZ, b0, C, aK int32
	var k, aL, aM, P, aN, b1, b2, b3, b4, b5, b6, b7, j, b8, aO, aP int32
	var aQ, w, Q, R, b9, aR, aS, ca, Z, aT, aa, ab, ac, ad, cb, aU int32
	var aV, cc, cd, aW, ce, cf, aX, d, ae, af, e, cg, aY, z, ag, ch int32
	var ci, cj, aZ, a0, a1, a2, ah, ai, aj, ck, cl, cm, cn, co, cp, a3 int32
	var cq, cr, S, T, cs, ct, cu, cv, cw, cx, cy, cz, a4, cA, cB, a5 int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, a6, cK, cL, cM, ak, a7, cN, a8 int32
	var H, I, c, cO, a9, ba, bb, x, U, al, cP, cQ, cR, bc, am, an int32
	var ao, cS, bd, cT, cU, be, cV, cW, bf, f, ap, h, cX, bg, aq, A int32
	var cY, cZ, c0, bh, bi, bj, bk, ar, as, at, c1, c2, c3, c4, c5, c6 int32
	var bl, c7, c8, V, W, c9, da, db, dc, dd, de, df, dg, bm, dh, di int32
	var bn, dj, dk, dl, dm, dn, do, dp, dq, bo, dr, ds, dt, au, du, bp int32
	var J, D, g, dv, av, dw, aw, ax, dx, bq, dy, dz, br, dA, dB, dC int32
	var dD, K, B, dE, bs, dF, dG, dH, X, dI, bt, ay, dJ, dK, dL, dM int32
	var Y, dN, bu, az, dO, bv, dP, dQ, dR, dS, dT, bw, dU, dV, E, aA int32
	var dW, dX, dY, dZ, d0, d1, d2, aB, d3, d4, bx, d5, L, by, bz, d6 int32
	var bA, d7, d8, d9, ea, eb, aC, ec, bB, ed, i, aD, ee, ef, eg, eh int32
	var bC, ei, bD, aE, ej, bE, ek, el, bF, bG, N, em, bH, bI, bJ, bK int32
	var en, eo, ep, eq, er, es, bL, et, eu, ev, ew, ex, F, ey, aF, aG int32
	var bM, aH, bN, bO, ez, eA, l, n, o, p, q, r, s, eB, eC, eD int32
	var eE, eF, eG, y, eH, eI, eJ int32
	var eK, t, O, aI, aJ, eL, eM, u int64
	G = 0
	bP = m.G1
	if bP == 2 {
		goto m
	}
	C = l0
	aK = l1
	k = l2
	aL = G
	aM = G
	P = G
	aN = G
	t = 0
n:
	b1 = m.G1
	if b1 == 2 {
		goto o
	}
	j = G
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	w = aK
	Q = aL
	R = aM
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	ab = Q
	ac = R
	ad = aN
t:
	cb = m.G1
	aU = 0
	if base.B2i32(cb == aU)|base.B2i32(j == aU) != 0 {
		goto u
	}
	aW = ad
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	aX = w
x:
	d = aX
	ae = ab
	af = ac
	e = aW
g:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	z = ae
	ag = af
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	ai = z
	aj = ag
B:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	a8 = aj
D:
	H = d
	I = ai
	c = a8
c:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	x = H
	U = I
	al = P
F:
	cP = m.G1
	if cP == 0 {
		goto G
	}
	an = U
	ao = al
H:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 2) != 0 {
		goto I
	}
	be = ao
J:
	cV = m.G1
	if cV == 0 {
		goto K
	}
	bf = x
L:
	f = bf
	ap = an
	h = be
h:
	cX = m.G1
	if cX == 0 {
		goto M
	}
	aq = k
	A = ap
N:
	cY = m.G1
	if cY == 0 {
		goto O
	}
	as = aq
	at = A
P:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	bp = as
R:
	J = f
	D = at
	g = bp
d:
	dv = m.G1
	if dv != 0 {
		goto S
	}
	av = base.B2i32(e == 0)
T:
	dw = m.G1
	if av|dw == 0 {
		goto U
	}
	ax = av
V:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
X:
	dz = m.G1
	if dz == 0 {
		goto Y
	}
	br = ax
Z:
	dA = m.G1
	if dA == 0 {
		goto aa
	}
	K = br
	B = D
ab:
	dE = m.G1
	if K != 0 {
		goto ac
	}
	bs = 1
ad:
	if bs != 0 {
		goto ae
	}
	ay = K
af:
	dJ = m.G1
	if dJ == 0 {
		goto ag
	}
	O = t
ah:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(j == 6) != 0 {
		goto ai
	}
	Y = ay
aj:
	dN = m.G1
	if Y != 0 {
		goto ak
	}
	bu = 1
al:
	if bu == 0 {
		F = Y
		aJ = O
		goto am
	}
	az = Y
	aI = O
an:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 7) != 0 {
		goto ao
	}
ap:
	ex = m.G1
	if ex == 0 {
		goto aq
	}
	F = az
	aJ = aI
am:
	ey = m.G1
	if ey == 0 {
		goto ar
	}
	aH = g
	bN = B
	bO = e
as:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(j == 8) != 0 {
		goto at
	}
i:
	m.StepsLeft = b
	return
m:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 36
	bT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	eK = *(*int64)(unsafe.Add(a, uint32(v)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	C = bU
	aK = b0
	k = bV
	aL = bW
	aM = bX
	P = bY
	aN = bZ
	t = eK
	goto n
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = s
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(y))) = C
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(y)+28)) = u
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 36
	m.StepsLeft = b
	return
o:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	j = b7
	goto p
q:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+16)))
	aQ = 514
	w = aO
	Q = aP
	R = base.B2i32(aP&aQ != aQ)
	goto r
s:
	if R != 0 {
		Z = R
		goto j
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	aS = base.B2i32(aR != 1)
	if aR != 1 {
		Z = aS
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = w
	ae = Q
	af = aS
	e = ca
	goto g
j:
	aT = 0
	aa = Q & 1
	if aa != 0 {
		d = w
		ae = aa
		af = Z
		e = aT
		goto g
	}
	ab = aa
	ac = Z
	ad = aT
	goto t
u:
	aV = 1
	m.StepsLeft = b - 1
	cc = Fn2260(m, w, aV)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aV {
		l = w
		n = k
		o = ab
		p = ac
		q = P
		r = ad
		u = t
		s = 0
		goto a
	}
	aW = cc
	goto v
w:
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = cf
	goto x
y:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	z = aY
	ag = base.B2i32(aY&2 == 0)
	goto z
A:
	if ag != 0 {
		goto au
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if ci == 1 {
		cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
		H = d
		I = z
		c = cj
		goto c
	}
au:
	if z&16 != 0 {
		goto av
	}
	a2 = 0
	ah = z & 1
	if ah != 0 {
		H = d
		I = ah
		c = a2
		goto c
	}
	ai = ah
	aj = a2
	goto B
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = base.B2i32(z&1024 == 0)
	if z&1024 == 0 {
		H = d
		I = a0
		c = aZ
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	H = a1
	I = a0
	c = aZ + a1
	goto c
C:
	cl = m.G1
	if cl == 2 {
		goto aw
	}
	S = d
	T = 1
ax:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto ay
	}
	a4 = 0
az:
	if base.B2i32(cs == 0)|base.B2i32(a4 == 0) != 0 {
		goto aA
	}
	a5 = T
aB:
	cC = m.G1
	if cC == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = 1
	cN = m.G1
	if cN == a7 {
		l = d
		n = k
		o = ai
		p = aj
		q = P
		r = e
		u = t
		s = a7
		goto a
	}
	a8 = ak
	goto D
aw:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(a3)))
	cr = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	S = cq
	T = cr
	goto ax
aD:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = S
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = T
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	ak = 0
	goto e
ay:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	a4 = cz
	goto az
aA:
	m.StepsLeft = b - 1
	cA = Fn2260(m, S, T)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aD
	}
	a5 = cA
	goto aB
aC:
	if a5 != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(S)+12))
		ak = cD
		goto e
	}
	ak = 0
	goto e
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+16)))
	bb = 514
	x = a9
	U = ba
	al = base.B2i32(ba&bb != bb)
	goto F
G:
	if al != 0 {
		goto aE
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if cQ == 1 {
		cR = *(*int32)(unsafe.Add(a, uint32(x)+8))
		f = x
		ap = U
		h = cR
		goto h
	}
aE:
	bc = 0
	am = U & 1
	if am != 0 {
		f = x
		ap = am
		h = bc
		goto h
	}
	an = am
	ao = bc
	goto H
I:
	bd = 1
	m.StepsLeft = b - 1
	cT = Fn2260(m, x, bd)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == bd {
		l = x
		n = k
		o = an
		p = c
		q = ao
		r = e
		u = t
		s = 2
		goto a
	}
	be = cT
	goto J
K:
	cW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = cW
	goto L
M:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	aq = base.B2i32(bg&2 == 0)
	A = bg
	goto N
O:
	if aq != 0 {
		goto aF
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if cZ == 1 {
		c0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
		J = f
		D = A
		g = c0
		goto d
	}
aF:
	if A&16 != 0 {
		goto aG
	}
	bk = 0
	ar = A & 1
	if ar != 0 {
		J = f
		D = ar
		g = bk
		goto d
	}
	as = bk
	at = ar
	goto P
aG:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = base.B2i32(A&1024 == 0)
	if A&1024 == 0 {
		J = f
		D = bi
		g = bh
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	J = bj
	D = bi
	g = bh + bj
	goto d
Q:
	c2 = m.G1
	if c2 == 2 {
		goto aH
	}
	V = f
	W = 1
aI:
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto aJ
	}
	bm = 0
aK:
	if base.B2i32(c9 == 0)|base.B2i32(bm == 0) != 0 {
		goto aL
	}
	bn = W
aM:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	du = m.G1
	if du == 1 {
		l = f
		n = as
		o = at
		p = c
		q = h
		r = e
		u = t
		s = 3
		goto a
	}
	bp = au
	goto R
aH:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 8
	c6 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	V = c7
	W = c8
	goto aI
aO:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = V
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = W
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	au = 0
	goto f
aJ:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bm = dg
	goto aK
aL:
	m.StepsLeft = b - 1
	dh = Fn2260(m, V, W)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aO
	}
	bn = dh
	goto aM
aN:
	if bn != 0 {
		dk = *(*int32)(unsafe.Add(a, uint32(V)+12))
		au = dk
		goto f
	}
	au = 0
	goto f
S:
	av = J
	goto T
U:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw != 0 {
		br = aw
		goto Z
	}
	ax = aw
	goto V
W:
	bq = 1
	m.StepsLeft = b - 1
	Fn2400(m, C, h, g, bq, -1)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == bq {
		l = ax
		n = g
		o = D
		p = c
		q = h
		r = e
		u = t
		s = 4
		goto a
	}
	goto X
Y:
	m.StepsLeft = b
	return
aa:
	dB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	dD = *(*int32)(unsafe.Add(a, _consts[44]))
	K = dD
	B = dC
	goto ab
ac:
	bs = dE
	goto ad
ae:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(j == 5) != 0 {
		goto aP
	}
	X = K
aQ:
	dI = m.G1
	if X != 0 {
		goto aR
	}
	bt = 1
aS:
	if bt == 0 {
		az = X
		aI = t
		goto an
	}
	ay = X
	goto af
aP:
	m.StepsLeft = b - 1
	dG = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		l = K
		n = g
		o = B
		p = c
		q = h
		r = e
		u = t
		s = 5
		goto a
	}
	X = dG
	goto aQ
aR:
	bt = dI
	goto aS
ag:
	O = base.I64_extend_i32_s(c) + base.I64_extend_i32_s(g) + 17
	goto ah
ai:
	m.StepsLeft = b - 1
	dL = Fn2251(m, O)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		l = ay
		n = g
		o = B
		p = c
		q = h
		r = e
		u = O
		s = 6
		goto a
	}
	Y = dL
	goto aj
ak:
	bu = dN
	goto al
ao:
	bv = 0
	dP = m.G1
	if dP == 2 {
		goto aT
	}
	E = C
	aA = bv
aU:
	dW = m.G1
	if dW == 2 {
		goto aV
	}
	aB = bv
aW:
	d3 = m.G1
	d4 = m.G1
	if d4 != 0 {
		goto aX
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+17)))
	L = bx
	by = base.B2i32(d5&144 == 0)
aY:
	if by != 0 {
		goto aZ
	}
	bz = 1
a0:
	if bz != 0 {
		goto a1
	}
a2:
	ea = m.G1
	if ea == 0 {
		goto a3
	}
a4:
	aC = L
a5:
	ec = m.G1
	if ec == 0 {
		goto a6
	}
	i = E
	aD = aC
a7:
	ee = m.G1
	if ee == 0 {
		goto a8
	}
	aE = aD
a9:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aB == 1) != 0 {
		goto ba
	}
bb:
	el = m.G1
	if el == 0 {
		goto bc
	}
b:
	ew = m.G1
	if ew == 1 {
		l = az
		n = g
		o = B
		p = c
		q = h
		r = e
		u = aI
		s = 7
		goto a
	}
	goto ap
aT:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bw)))
	dV = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	E = dU
	aA = dV
	goto aU
k:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bK
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bI
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	goto b
aV:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aB = d2
	goto aW
aX:
	L = aA
	by = aA
	goto aY
aZ:
	bz = d3
	goto a0
a1:
	d6 = m.G1
	bA = 0
	if base.B2i32(d6 == bA)|base.B2i32(aB == bA) != 0 {
		goto bd
	}
be:
	d8 = m.G1
	if d8 == 0 {
		goto bf
	}
	goto a2
bd:
	m.StepsLeft = b - 1
	Fn2316(m, L)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bI = E
		bJ = L
		bK = 0
		goto k
	}
	goto be
bf:
	d9 = *(*int32)(unsafe.Add(a, uint32(E)))
	aC = d9
	goto a5
a3:
	eb = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(eb)
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 7
	bB = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+83)))
	i = bB
	aD = ed
	goto a7
a8:
	if aD != 0 {
		goto b
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if ef != 0 {
		goto b
	}
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < eh {
		goto bg
	}
bh:
	bC = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(bC)
	ei = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = ei + 1
	bD = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if bD == bC {
		goto b
	}
	aE = bD
	goto a9
bg:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto bh
ba:
	m.StepsLeft = b - 1
	Fn2311(m, aE, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	ek = m.G1
	if ek == bE {
		bI = i
		bJ = aE
		bK = bE
		goto k
	}
	goto bb
bc:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = 7
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+164))
	if bG == 0 {
		goto b
	}
	N = bG
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 7
	em = *(*int32)(unsafe.Add(a, uint32(N)+40))
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = em + 1
	bH = *(*int32)(unsafe.Add(a, uint32(N)+164))
	if bH != 0 {
		N = bH
		goto bi
	}
	goto b
aq:
	m.StepsLeft = b
	return
ar:
	eL = *(*int64)(unsafe.Add(a, uint32(B)+64))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(B)+56))
	*(*int64)(unsafe.Add(a, uint32(F))) = eM
	aF = F + 16
	if c != 0 {
		goto bj
	}
bk:
	aG = aF + c
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bM)
	if h == bM {
		goto l
	}
	if g == 0 {
		goto l
	}
	base.MemoryCopy(m, aG+1, h, g)
l:
	aH = base.I32_wrap_i64(aJ)
	bN = aF
	bO = aG
	goto as
bj:
	base.MemoryCopy(m, aF, e, c)
	goto bk
at:
	m.StepsLeft = b - 1
	Fn2400(m, C, F, aH, 0, 1418)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		l = F
		n = aH
		o = bN
		p = c
		q = h
		r = bO
		u = aJ
		s = 8
		goto a
	}
	goto i
	goto i
}
func Fn3839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bH, bI, bJ, bK, bL, c, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var w, g, o, h, J, a2, as, at, a3, bV, bW, bX, bY, bZ, b0, b1 int32
	var x, b2, b3, K, a4, L, i, b4, p, N, O, b5, a5, a6, j, e int32
	var a7, P, au, a8, b6, b7, a9, b8, b9, y, q, ca, ba, cb, bb, cc int32
	var cd, Q, ce, bc, av, cf, cg, bd, ch, r, ci, cj, ck, be, R, S int32
	var cl, bf, bg, cm, bh, aw, ax, cn, T, U, V, W, X, co, cp, bi int32
	var bj, cq, ay, bk, bl, cr, bm, bn, bo, bp, Y, az, cs, ct, aA, cu int32
	var cv, aB, cw, Z, f, aC, s, cx, cy, cz, cA, z, A, cB, bq, cC int32
	var cD, cE, aa, cF, br, bs, cG, cH, aD, cI, cJ, cK, B, cL, bt, bu int32
	var ab, bv, cM, aE, cN, bw, bx, aF, cO, aG, aH, cP, cQ, by, bz, bA int32
	var cR, cS, ac, ad, ae, af, ag, ah, cT, cU, cV, cW, cX, cY, d, cZ int32
	var c0, c1 int32
	var ai, c2, c3, c4, c5, C, D, E, aj, bB, ak, bC, k, t, u, aI int64
	var aJ, aK, aL, aM, aN, al, am, an, aO, aP, aQ, aR, c6, c7, bD, bE int64
	var l, F, v, G, aS, H, I, c8, bF, aT, aU, aV, bG, aW, aX, aY int64
	var aZ, a0, a1, ao, ap, aq, ar int64
	n = 0
	ai = 0
	bH = m.G1
	if bH == 2 {
		goto f
	}
	w = l0
	g = l1
	o = l2
	h = l3
	J = l4
	a2 = n
	as = n
	C = ai
	at = n
	a3 = n
	D = ai
	E = ai
	aj = ai
g:
	bV = m.G1
	if bV == 2 {
		goto h
	}
	x = n
i:
	b2 = m.G1
	if b2 == 0 {
		goto j
	}
	L = a2
	i = a3
k:
	b4 = m.G1
	if b4 == 0 {
		goto l
	}
	j = J
	e = L
	a7 = n
	P = as
	au = at
	a8 = n
m:
	b6 = m.G1
	if b6 == 0 {
		goto n
	}
	y = P
	k = C
	q = au
	t = D
	u = E
o:
	ca = m.G1
	if y != 0 {
		goto p
	}
	ba = 1
q:
	if ba != 0 {
		goto r
	}
	av = y
s:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
	r = av
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	be = q
w:
	R = r
	aI = k
	S = be
	aJ = t
	aK = u
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
	aw = R
	aL = aI
	ax = S
	aM = aJ
	aN = aK
c:
	cn = m.G1
	if cn == 0 {
		goto z
	}
A:
	T = h
	U = j
	V = e
	W = aw
	al = aL
	X = ax
	am = aM
	an = aN
b:
	co = m.G1
	if co == 0 {
		goto B
	}
	ay = T
	bk = U
	bl = V
C:
	cr = m.G1
	if ay != 0 {
		goto D
	}
	bm = 1
E:
	if bm != 0 {
		goto F
	}
G:
	cS = m.G1
	if cS == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
f:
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
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+44))
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = bM
	g = bU
	o = bN
	h = bO
	J = bP
	a2 = bQ
	as = bR
	C = c2
	at = bS
	a3 = bT
	D = c3
	E = c4
	aj = c5
	goto g
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ah
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = ar
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 68
	m.StepsLeft = b
	return
h:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	x = b1
	goto i
j:
	b3 = m.G0
	K = b3 - 16
	m.G0 = K
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a4
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	L = base.B2i32(h == a4)
	i = K
	goto k
l:
	if L != 0 {
		T = h
		U = J
		V = L
		W = as
		al = C
		X = at
		am = D
		an = E
		goto b
	}
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	b5 = base.B2i32(p == 0)
	if p == 0 {
		T = h
		U = p
		V = N
		W = b5
		al = C
		X = O
		am = D
		an = E
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+28))
	a6 = p + O
	j = p
	e = N
	a7 = base.B2i32(uint32(a5) < uint32(a6))
	P = a5
	au = O
	a8 = a6
	goto m
n:
	if a7 == 0 {
		goto J
	}
	if P != 0 {
		goto K
	}
	a9 = 64
L:
	bB = base.I64_extend_i32_u(a8)
	ak = base.I64_extend_i32_s(a9)
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = ak << 1
	if uint64(ak) < uint64(bB) {
		ak = bC
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, _consts[44]))
	y = b9
	k = ak
	q = b8
	t = bC
	u = bB
	goto o
J:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = b7
	aI = C
	S = au
	aJ = D
	aK = E
	goto x
K:
	a9 = P
	goto L
p:
	ba = ca
	goto q
r:
	cb = m.G1
	bb = 0
	if base.B2i32(cb == bb)|base.B2i32(x == bb) != 0 {
		goto N
	}
	Q = y
O:
	ce = m.G1
	if Q != 0 {
		goto P
	}
	bc = 1
Q:
	if bc == 0 {
		aw = Q
		aL = k
		ax = q
		aM = t
		aN = u
		goto c
	}
	av = Q
	goto s
N:
	m.StepsLeft = b - 1
	cc = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ac = h
		ad = j
		ae = e
		af = y
		ao = k
		ag = q
		ap = t
		aq = u
		ar = aj
		ah = 0
		goto a
	}
	Q = cc
	goto O
P:
	bc = ce
	goto Q
t:
	m.StepsLeft = b - 1
	cg = Fn2254(m, q, k)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ch = m.G1
	if ch == bd {
		ac = h
		ad = j
		ae = e
		af = av
		ao = k
		ag = q
		ap = t
		aq = u
		ar = aj
		ah = bd
		goto a
	}
	r = cg
	goto u
v:
	cj = base.B2i32(r == 0)
	if r == 0 {
		aw = r
		aL = k
		ax = cj
		aM = t
		aN = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*uint32)(unsafe.Add(a, uint32(e)+28)) = uint32(k)
	ck = *(*int32)(unsafe.Add(a, uint32(e)+24))
	be = ck
	goto w
y:
	if j != 0 {
		goto R
	}
	bg = S
S:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bh = j + cm
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bh
	T = bh
	U = j
	V = e
	W = R
	al = aI
	X = bg
	am = aJ
	an = aK
	goto b
R:
	bf = R + S
	base.MemoryCopy(m, bf, h+1, j)
	bg = bf
	goto S
z:
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = 7
	goto A
B:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = i + 12
	m.StepsLeft = b - 1
	cq = Fn3784(m, cp, bi, bj, i)
	a = m.M
	b = m.StepsLeft
	ay = cq
	bk = bi
	bl = bj
	goto C
D:
	bm = cr
	goto E
F:
	bn = ay
	bo = bk
	bp = bl
	Y = W
	aO = al
	az = X
	aP = am
	aQ = an
	aR = aj
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = m.G1
	if cs == 0 {
		goto U
	}
	aA = bn
V:
	cu = m.G1
	if cu == 0 {
		goto W
	}
	Z = aA
	f = bo
	aC = bp
	l = aO
	s = az
	F = aP
	v = aQ
	G = aR
X:
	cx = m.G1
	if cx == 0 {
		goto Y
	}
	z = aC
	A = Y
Z:
	cB = m.G1
	if A != 0 {
		goto aa
	}
	bq = 1
ab:
	if bq != 0 {
		goto ac
	}
	bs = A
ad:
	cG = m.G1
	if cG == 0 {
		goto ae
	}
	aD = bs
	H = l
	I = G
af:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(x == 3) != 0 {
		goto ag
	}
	B = z
ah:
	cL = m.G1
	if cL == 0 {
		goto ai
	}
	bu = aD
	bF = H
aj:
	ab = B
	bv = bu
	aT = bF
	aU = I
ak:
	cM = m.G1
	if cM == 0 {
		goto al
	}
	aF = bv
	aW = aT
	aX = aU
d:
	cO = m.G1
	if cO == 0 {
		goto am
	}
an:
	aG = aF
	aY = aW
	aH = s
	aZ = F
	a0 = v
	a1 = aX
e:
	cP = m.G1
	if cP == 0 {
		goto ao
	}
ap:
	goto G
U:
	ct = *(*int32)(unsafe.Add(a, uint32(w)+44))
	aA = ct
	goto V
W:
	if aA != 0 {
		aG = Y
		aY = aO
		aH = az
		aZ = aP
		a0 = aQ
		a1 = aR
		goto e
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(o)))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = *(*int64)(unsafe.Add(a, uint32(i)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	bD = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(aB)))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = cw
	f = aB
	aC = base.B2i32(bD == bE)
	l = bD
	s = cv
	F = c6
	v = c7
	G = bE
	goto X
Y:
	if aC != 0 {
		cz = *(*int32)(unsafe.Add(a, _consts[44]))
		cA = *(*int32)(unsafe.Add(a, uint32(f)+16))
		z = cA
		A = cz
		goto Z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = cy
	bv = Y
	aT = l
	aU = G
	goto ak
aa:
	bq = cB
	goto ab
ac:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(x == 2) != 0 {
		goto aq
	}
	aa = A
ar:
	cF = m.G1
	if aa != 0 {
		goto as
	}
	br = 1
at:
	if br == 0 {
		aF = aa
		aW = l
		aX = G
		goto d
	}
	bs = aa
	goto ad
aq:
	m.StepsLeft = b - 1
	cD = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ac = Z
		ad = f
		ae = z
		af = A
		ao = l
		ag = s
		ap = F
		aq = v
		ar = G
		ah = 2
		goto a
	}
	aa = cD
	goto ar
as:
	br = cF
	goto at
ae:
	cH = base.B2i32(l == 0)
	if l == 0 {
		goto au
	}
	aS = l << 1
av:
	aD = cH
	H = aS
	I = aS * 24
	goto af
au:
	aS = 64
	goto av
ag:
	m.StepsLeft = b - 1
	cJ = Fn2254(m, z, I)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ac = Z
		ad = f
		ae = z
		af = aD
		ao = H
		ag = s
		ap = F
		aq = v
		ar = I
		ah = 3
		goto a
	}
	B = cJ
	goto ah
ai:
	bt = base.B2i32(B == 0)
	if B == 0 {
		aF = bt
		aW = H
		aX = I
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	c8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bu = bt
	bF = c8
	goto aj
al:
	aE = 24
	*(*int64)(unsafe.Add(a, uint32(ab+base.I32_wrap_i64(aT)*aE))) = F
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = ab + cN*aE
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = v
	aV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bG = aV + 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bG
	bx = ab + base.I32_wrap_i64(aV)*aE
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = s
	aG = bw
	aY = aV
	aH = s
	aZ = bG
	a0 = v
	a1 = aU
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = 7
	goto an
ao:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bz = i + 12
	m.StepsLeft = b - 1
	bA = Fn3784(m, cQ, by, bz, i)
	a = m.M
	b = m.StepsLeft
	cR = base.B2i32(bA == 0)
	if bA == 0 {
		bn = cR
		bo = by
		bp = bz
		Y = aG
		aO = aY
		az = aH
		aP = aZ
		aQ = a0
		aR = a1
		goto T
	}
	goto ap
H:
	m.G0 = i + 16
	goto I
}
func Fn4247(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bs, bt, bu, bv, bw, j, bx, by, bz, bA, bB, bC, t, P, Q int32
	var R, S, T, bD, bE, bF, bG, bH, bI, bJ, u, bK, av, v, bL, bM int32
	var bN, bO, bP, w, bQ, bR, bS, bT, d, aw, ax, ay, bU, bV, bW, bX int32
	var bY, bZ, b0, U, b1, V, b2, az, aA, p, b3, x, y, g, b4, aB int32
	var b5, b6, k, b7, b8, b9, W, ca, cb, X, aC, aD, aE, cc, aF, cd int32
	var ce, aG, aH, aI, aJ, cf, cg, ch, ci, cj, ck, z, cl, cm, cn, aK int32
	var co, c, cp, A, aL, cq, cr, aM, Y, B, C, l, D, n, cs, aN int32
	var ct, Z, q, cu, aa, aO, ab, cv, aP, E, ac, ad, cw, aQ, cx, cy int32
	var ae, cz, cA, af, aR, aS, aT, aU, aV, aW, ag, ah, ai, F, cB, aX int32
	var e, aY, h, aj, cC, aZ, a0, f, a1, r, G, cD, H, ak, a2, cE int32
	var a3, cF, a4, cG, al, a5, I, a6, cH, a7, J, a8, cI, a9, ba, bb int32
	var bc, s, K, cJ, L, am, bd, cK, be, cL, bf, cM, an, bg, bh, N int32
	var bi, cN, bj, bk, bl, bm, bn, bo, bp, O, cO, cP, cQ, cR, bq, br int32
	var cS, ao, ap, aq, ar, as, at, au, cT, cU, cV, cW, cX, cY, o, cZ int32
	var c0, c1 int32
	i = 0
	bs = m.G1
	if bs == 2 {
		goto h
	}
	t = l0
	P = i
	Q = i
	R = i
	S = i
	T = i
i:
	bD = m.G1
	if bD == 2 {
		goto j
	}
	u = i
k:
	bK = m.G1
	av = 0
	if base.B2i32(bK == av)|base.B2i32(u == av) != 0 {
		goto l
	}
	c = Q
m:
	cp = m.G1
	if cp == 0 {
		goto n
	}
	B = t
	C = P
	l = R
	D = S
	n = T
o:
	cs = m.G1
	if B != 0 {
		goto p
	}
	aN = 1
q:
	if aN != 0 {
		goto r
	}
	aX = B
	e = C
	aY = l
	h = D
	aj = n
s:
	cC = m.G1
	if cC != 0 {
		goto t
	}
	aZ = e & 3
	a0 = e << 2
	f = h + a0
	a1 = 0
	if 4 <= uint32(e) {
		goto u
	}
	a5 = a1
v:
	I = h + (a0 - a5<<2) - 4
	a6 = aZ
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cH ^ -1
	a7 = a6 - 1
	if a7 != 0 {
		I = I - 4
		a6 = a7
		goto w
	}
x:
	J = h
	a8 = e
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = cI + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto z
	}
	ba = a8 - 1
	if ba != 0 {
		J = J + 4
		a8 = ba
		goto y
	}
	br = -1
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = bx
	P = bC
	Q = by
	R = bz
	S = bB
	T = bA
	goto i
b:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = au
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = at
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
	m.StepsLeft = b
	return 0
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	u = bJ
	goto k
l:
	v = 0
	bL = m.G1
	if bL == 2 {
		goto C
	}
	d = t
	aw = v
	ax = v
	ay = v
D:
	bU = m.G1
	if bU == 2 {
		goto E
	}
	U = v
F:
	b1 = m.G1
	if b1 == 0 {
		goto G
	}
	x = aw
	y = ax
	g = ay
H:
	b4 = m.G1
	aB = 0
	if base.B2i32(b4 == aB)|base.B2i32(U == aB) != 0 {
		goto I
	}
	k = y
J:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	aD = d
	aE = x
L:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(U == 1) != 0 {
		goto M
	}
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	co = m.G1
	if co == 1 {
		ao = t
		ap = P
		aq = Q
		ar = R
		as = S
		at = T
		au = 0
		goto b
	}
	c = aK
	goto m
C:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bQ
	aw = bT
	ax = bS
	ay = bR
	goto D
d:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aJ
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aK = 0
	goto c
E:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	U = b0
	goto F
G:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V&16384 == 0 {
		goto P
	}
	az = int32(uint32(V)>>15) & 511
Q:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	p = d + 4
a:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	x = b3
	y = int32(uint32(V)>>13) & 1
	g = az
	goto H
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	az = b2
	goto Q
e:
	switch d {
	case 0:
		p = 28506244
		goto a
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if d&1 != 0 {
		goto T
	}
	aA = 28507740
U:
	p = aA
	goto a
S:
	p = 28506240
	goto a
R:
	p = 28506236
	goto a
T:
	aA = 28506172
	goto U
I:
	m.StepsLeft = b - 1
	b5 = Fn4174(m, x, g, y)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		aG = d
		aH = x
		aI = y
		aJ = 0
		goto d
	}
	k = b5
	goto J
K:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if b8&64 != 0 {
		goto V
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	W = b9
W:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ca&64 != 0 {
		goto X
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+16)))
	X = cb
Y:
	if uint32(g) < 1073741824 {
		goto Z
	}
	aD = X
	aE = W
	goto L
V:
	W = k + 12
	goto W
X:
	X = d + 12
	goto Y
Z:
	if g == 0 {
		goto f
	}
	aC = g << 2
	if aC == 0 {
		goto f
	}
	base.MemoryCopy(m, W, X, aC)
f:
	aK = k
	goto c
M:
	m.StepsLeft = b - 1
	Fn5710(m, 4, g)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cd = m.G1
	if cd == aF {
		aG = aD
		aH = aE
		aI = k
		aJ = aF
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = m.G1
	if cO == 0 {
		goto aa
	}
ab:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(u == 2) != 0 {
		goto ac
	}
	bq = O
ad:
	br = bq
	goto A
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = A & 16384
	if aL == 0 {
		goto ae
	}
	aM = c + 12
	Y = int32(uint32(A)>>15) & 511
af:
	if Y == 0 {
		goto ag
	}
	B = base.B2i32(A&8192 == 0)
	C = Y
	l = aL
	D = aM
	n = A
	goto o
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aM = cq
	Y = cr
	goto af
ag:
	m.StepsLeft = b
	return -1
p:
	aN = cs
	goto q
r:
	ct = m.G1
	if ct == 0 {
		goto ah
	}
	E = B
	ac = C
	ad = D
ai:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(u == 1) != 0 {
		goto aj
	}
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
	aT = E
	aU = l
	aV = n
am:
	aW = aT
	ag = ac
	ah = aU
	ai = ad
	F = aV
an:
	cB = m.G1
	if cB == 0 {
		bm = ag
		bn = ah
		bo = ai
		bp = F
		O = F & -8193
		goto g
	}
	aX = aW
	e = ag
	aY = ah
	h = ai
	aj = F
	goto s
ah:
	Z = C
	q = D
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = cu + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		aW = aa
		ag = Z
		ah = l
		ai = q
		F = n
		goto an
	}
	aO = q + 4
	ab = Z - 1
	if ab != 0 {
		Z = ab
		q = aO
		goto ao
	}
	if l == 0 {
		goto ap
	}
	aP = int32(uint32(n)>>15) & 511
aq:
	E = aP + 1
	ac = ab
	ad = aO
	goto ai
ap:
	cv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aP = cv
	goto aq
aj:
	m.StepsLeft = b - 1
	Fn4185(m, c, E)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cx = m.G1
	if cx == aQ {
		ao = E
		ap = ac
		aq = c
		ar = l
		as = ad
		at = n
		au = aQ
		goto b
	}
	goto ak
al:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&16384 == 0 {
		goto ar
	}
	af = c + 12
	aR = int32(uint32(ae)>>15) & 511
as:
	aS = aR<<2 + af - 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = 1
	aT = aS
	aU = af
	aV = ae
	goto am
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = cz
	aR = cA
	goto as
t:
	bk = aY
	bl = aX
at:
	bm = e
	bn = bk
	bo = h
	bp = aj
	O = bl
	goto g
u:
	r = a1
	G = f - 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	H = -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD ^ H
	ak = 2
	a2 = f + (r^1073741822)<<(uint(ak)%32)
	cE = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cE ^ H
	a3 = f + (r^1073741821)<<(uint(ak)%32)
	cF = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cF ^ H
	a4 = f + (r^1073741820)<<(uint(ak)%32)
	cG = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cG ^ H
	al = r + 4
	if e&-4 != al {
		r = al
		G = G - 16
		goto au
	}
	if aZ == 0 {
		goto x
	}
	a5 = al
	goto v
z:
	bb = e & 3
	bc = 0
	if 4 <= uint32(e) {
		goto av
	}
	bg = bc
aw:
	bh = 2
	N = h + (e<<(uint(bh)%32) - bg<<(uint(bh)%32)) - 4
	bi = bb
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cN ^ -1
	bj = bi - 1
	if bj != 0 {
		N = N - 4
		bi = bj
		goto ax
	}
ay:
	bk = f
	bl = aj | 8192
	goto at
av:
	s = bc
	K = h + e<<2 - 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	L = -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cJ ^ L
	am = 2
	bd = f + (s^1073741822)<<(uint(am)%32)
	cK = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cK ^ L
	be = f + (s^1073741821)<<(uint(am)%32)
	cL = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cL ^ L
	bf = f + (s^1073741820)<<(uint(am)%32)
	cM = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cM ^ L
	an = s + 4
	if e&-4 != an {
		s = an
		K = K - 16
		goto az
	}
	if bb == 0 {
		goto ay
	}
	bg = an
	goto aw
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto ab
ac:
	m.StepsLeft = b - 1
	cQ = Fn4193(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ao = O
		ap = bm
		aq = c
		ar = bn
		as = bo
		at = bp
		au = 2
		goto b
	}
	bq = cQ
	goto ad
B:
	m.StepsLeft = b
	return br
}
func Fn4306(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, eE, eF, eG, eH, eI, W, eJ, eK, eL, eM, X, aZ, a0, a1, eN int32
	var eO, eP, eQ, eR, eS, eT, e, eU, cp, a2, eV, eW, eX, eY, eZ, D int32
	var e0, e1, e2, e3, e4, a3, a4, Y, cq, cr, e5, e6, e7, e8, e9, fa int32
	var fb, cs, fc, fd, a5, ct, fe, ff, fg, a6, a7, fh, cu, fi, fj, cv int32
	var fk, fl, fm, fn, fo, fp, fq, E, fr, fs, ft, cw, fu, d, fv, cx int32
	var fw, fx, Z, fy, c, aa, s, fz, fA, cy, fB, r, fC, fD, cz, fE int32
	var fF, fG, fH, fI, ab, fJ, fK, fL, fM, ac, F, a8, a9, fN, fO, fP int32
	var fQ, fR, fS, fT, ad, fU, cA, cB, fV, fW, ae, fX, fY, cC, fZ, ba int32
	var f0, cD, f1, bb, bc, bd, f2, f3, f4, f5, f6, f7, af, f8, f9, ga int32
	var gb, gc, gd, ag, ge, gf, gg, gh, gi, gj, gk, gl, ah, gm, gn, gp int32
	var gq, gr, gs, gt, gu, cE, cF, gv, gw, cG, gx, gy, gz, gA, gB, gC int32
	var cH, gD, gE, gF, gG, gH, cI, gI, ai, gJ, gK, gL, gM, gN, gO, be int32
	var gP, gQ, gR, bf, aj, G, gS, gT, gU, gV, gW, gX, gY, ak, gZ, cJ int32
	var g0, g1, al, g2, g3, cK, g4, bg, g5, g6, bh, bi, bj, g7, g8, g9 int32
	var ha, hb, hc, bk, hd, he, hf, hg, hh, hi, am, an, hj, bl, hk, hl int32
	var hm, hn, ho, bm, hp, hq, hr, o, cL, cM, hs, ht, hu, hv, hw, hx int32
	var hy, bn, hz, cN, hA, cO, hB, ao, t, hC, cP, hD, hE, k, hF, hG int32
	var hH, cQ, bo, hI, cR, hJ, hK, cS, cT, cU, cV, hL, hM, hN, hO, hP int32
	var hQ, bp, hR, hS, hT, bq, hU, br, hV, hW, ap, H, hX, bs, hY, hZ int32
	var h0, h1, h2, bt, h3, h4, h5, p, cW, cX, h6, h7, h8, h9, ia, ib int32
	var ic, bu, id, cY, ie, cZ, ig, aq, u, ih, c0, ii, ij, l, ik, il int32
	var im, c1, bv, in, c2, io, ip, c3, c4, c5, c6, iq, ir, is, it, iu int32
	var iv, bw, iw, ix, iy, bx, iz, ar, iA, iB, v, iC, iD, iE, iF, iG int32
	var I, iH, iI, iJ, iK, iL, c7, c8, c9, by, as, iM, iN, iO, iP, iQ int32
	var iR, iS, at, iT, iU, da, iV, iW, J, au, av, iX, db, iY, dc, iZ int32
	var i0, bz, i1, aw, i2, dd, ax, i3, i4, de, i5, K, i6, df, dg, bA int32
	var bB, i7, i8, i9, dh, ja, di, jb, bC, bD, bE, bF, jc, jd, je, jf int32
	var jg, jh, L, ji, jj, jk, dj, jl, bG, jm, jn, ay, az, jo, bH, jp int32
	var jq, jr, js, jt, bI, ju, jv, jw, q, dk, dl, jx, jy, jz, jA, jB int32
	var jC, jD, bJ, jE, dm, jF, dn, jG, aA, w, jH, do, jI, jJ, n, jK int32
	var jL, jM, dp, bK, jN, dq, jO, jP, dr, ds, dt, du, jQ, jR, jS, jT int32
	var jU, jV, bL, jW, jX, jY, bM, jZ, aB, j0, N, j1, x, j2, j3, j4 int32
	var j5, j6, O, j7, j8, j9, ka, kb, dv, dw, dx, bN, aC, kc, kd, ke int32
	var kf, kg, kh, ki, aD, kj, kk, dy, kl, km, P, aE, aF, kn, dz, ko int32
	var dA, kp, kq, bO, kr, aG, ks, dB, aH, kt, ku, dC, kv, Q, kw, dD int32
	var dE, bP, bQ, kx, ky, kz, dF, kA, dG, kB, bR, bS, bT, bU, kC, kD int32
	var kE, kF, kG, kH, R, kI, kJ, kK, dH, kL, aI, kM, kN, bV, kO, kP int32
	var kQ, kR, kS, dI, kT, kU, bW, bX, kV, kW, kX, kY, kZ, k0, k1, bY int32
	var k2, dJ, k3, k4, bZ, k5, k6, dK, k7, y, k8, dL, dM, k9, la, lb int32
	var lc, ld, le, dN, lf, lg, lh, dO, li, b0, lj, lk, aJ, aK, ll, b1 int32
	var lm, ln, lo, lp, lq, dP, lr, ls, z, dQ, lt, lu, lv, lw, lx, ly int32
	var lz, b2, lA, dR, aL, dS, lB, aM, lC, dT, lD, lE, b3, lF, S, dU int32
	var lG, lH, b4, lI, lJ, dV, lK, dW, lL, dX, dY, dZ, lM, lN, lO, lP int32
	var lQ, lR, d0, lS, lT, lU, b5, lV, b6, lW, lX, aN, aO, lY, b7, lZ int32
	var l1, l2, l3, l4, d1, l5, l6, A, d2, l7, l8, l9, ma, mb, mc, md int32
	var b8, me, d3, aP, d4, mf, aQ, mg, d5, mh, mi, b9, mj, T, d6, mk int32
	var ml, ca, mm, mn, d7, mo, d8, mp, d9, ea, eb, mq, mr, ms, mt, mu int32
	var mv, ec, mw, mx, my, cb, mz, aR, mA, aS, mB, cc, mC, mD, mE, mF int32
	var mG, ed, mH, mI, cd, ce, mJ, mK, mL, mM, mN, mO, mP, cf, mQ, ee int32
	var mR, mS, cg, mT, mU, ef, mV, B, mW, eg, eh, mX, mY, mZ, m0, m1 int32
	var m2, ei, m3, m4, m5, ej, m6, aT, m7, aU, m8, ek, m9, na, nb, nc int32
	var nd, ne, nf, el, ng, nh, ni, nj, nk, nl, nm, em, nn, no, aV, np int32
	var en, nq, nr, ch, ns, nt, nu, nv, nw, nx, eo, ny, nz, nA, nB, nC int32
	var ep, nD, aW, nE, U, nF, eq, nG, nH, nI, nJ, nK, nL, nM, er, nN int32
	var nO, nP, nQ, nR, nS, nT, es, nU, nV, aX, nW, et, nX, nY, ci, nZ int32
	var n0, n1, n2, n3, n4, eu, n5, n6, n7, n8, n9, ev, oa, cj, ob, oc int32
	var ck, od, oe, of, og, oh, ew, oi, oj, cl, cm, ok, ol, om, on, oo int32
	var op, oq, cn, or, ex, os, ot, co, ou, ov, ey, ow, C, ox, ez, eA int32
	var oy, oz, oA, oB, oC, oD, eB, oE, oF, oG, eC, oH, eD, oI, oJ, f int32
	var g, h, i, j, oK, oL, oM, oN, oO, oP, aY, oQ, oR, oS int32
	V = 0
	eE = m.G1
	if eE == 2 {
		goto D
	}
	X = l0
	aZ = V
	a0 = V
	a1 = V
E:
	eN = m.G1
	if eN == 2 {
		goto F
	}
	e = V
G:
	eU = m.G1
	cp = 0
	if base.B2i32(eU == cp)|base.B2i32(e == cp) != 0 {
		goto H
	}
	d = a1
I:
	fv = m.G1
	if fv == 0 {
		goto J
	}
	c = X
	aa = aZ
	s = a0
K:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
	r = aa
M:
	fC = m.G1
	if fC == 0 {
		goto N
	}
O:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
Q:
	gc = m.G1
	if gc == 0 {
		goto R
	}
	ag = s
S:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	ai = ag
U:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
W:
	hh = m.G1
	if hh == 0 {
		goto X
	}
	am = r
	an = ai
Y:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	br = am
aa:
	hV = m.G1
	if hV == 0 {
		goto ab
	}
	ap = br
	H = an
ac:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 6) != 0 {
		goto ad
	}
	ar = ap
ae:
	iA = m.G1
	if iA == 0 {
		goto af
	}
ag:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
	bG = H
ai:
	jm = m.G1
	if jm == 0 {
		goto aj
	}
	ay = ar
	az = bG
ak:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
	aB = ay
am:
	j0 = m.G1
	if j0 == 0 {
		goto an
	}
	N = az
ao:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
	aI = aB
aq:
	kM = m.G1
	if kM == 0 {
		goto ar
	}
as:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
	b0 = N
au:
	lj = m.G1
	if lj == 0 {
		goto av
	}
	aJ = aI
	aK = b0
aw:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(e == 11) != 0 {
		goto ax
	}
	b6 = aJ
ay:
	lW = m.G1
	if lW == 0 {
		goto az
	}
	aN = b6
	aO = aK
aA:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(e == 12) != 0 {
		goto aB
	}
	aR = aN
aC:
	mA = m.G1
	if mA == 0 {
		goto aD
	}
	aS = aO
aE:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(e == 13) != 0 {
		goto aF
	}
	aT = aR
aG:
	m7 = m.G1
	if m7 == 0 {
		goto aH
	}
	aU = aS
aI:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(e == 14) != 0 {
		goto aJ
	}
	aW = aT
aK:
	nE = m.G1
	if nE == 0 {
		goto aL
	}
	U = aU
aM:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(e == 15) != 0 {
		goto aN
	}
	cj = aW
aO:
	ob = m.G1
	if ob == 0 {
		goto aP
	}
aQ:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(e == 16) != 0 {
		goto aR
	}
	eD = U
aS:
	oI = m.G1
	if oI == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 16
	eI = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(W)))
	eK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = eJ
	aZ = eM
	a0 = eK
	a1 = eL
	goto E
a:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = j
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = f
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = i
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 16
	m.StepsLeft = b
	return 0
F:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	e = eT
	goto G
H:
	a2 = 0
	eV = m.G1
	if eV == 2 {
		goto aU
	}
	a3 = X
	a4 = 76
	Y = 27746636
	cq = a2
	cr = a2
aV:
	e5 = m.G1
	if e5 == 2 {
		goto aW
	}
	cs = a2
aX:
	fc = m.G1
	if fc == 0 {
		goto aY
	}
	a6 = cq
	a7 = cr
aZ:
	fh = m.G1
	cu = 0
	if base.B2i32(fh == cu)|base.B2i32(cs == cu) != 0 {
		goto a0
	}
	cv = Y
a1:
	fk = m.G1
	if fk == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fu = m.G1
	if fu == 1 {
		f = X
		g = aZ
		h = a0
		i = a1
		j = 0
		goto a
	}
	d = cw
	goto I
aU:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 20
	eZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	a3 = e0
	a4 = e1
	Y = e2
	cq = e4
	cr = e3
	goto aV
a3:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = a6
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 20
	cw = 0
	goto k
aW:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cs = fb
	goto aX
aY:
	fd = m.G0
	a5 = fd - 16
	m.G0 = a5
	m.StepsLeft = b - 1
	ct = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ct
	fe = *(*int32)(unsafe.Add(a, uint32(ct+28)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+12)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+328)))
	a6 = fg
	a7 = a5
	goto aZ
a0:
	m.StepsLeft = b - 1
	fi = Fn5613(m, a6, a3, a4, Y)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto a3
	}
	cv = fi
	goto a1
a2:
	m.G0 = a7 + 16
	cw = cv
	goto k
J:
	cx = d + 20
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if fw&1 == 0 {
		goto a4
	}
	Z = cx
a5:
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	fy = *(*int32)(unsafe.Add(a, _consts[45]))
	c = Z
	aa = fy
	s = Z + 8
	goto K
a4:
	fx = *(*int32)(unsafe.Add(a, uint32(cx)))
	Z = fx
	goto a5
L:
	m.StepsLeft = b - 1
	fA = Fn7591(m, aa)
	a = m.M
	b = m.StepsLeft
	cy = 1
	fB = m.G1
	if fB == cy {
		f = c
		g = aa
		h = s
		i = d
		j = cy
		goto a
	}
	r = fA
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	goto O
P:
	cz = 0
	fE = m.G1
	if fE == 2 {
		goto a6
	}
	ac = r
	F = 25200090
	a8 = 2057
	a9 = cz
a7:
	fN = m.G1
	if fN == 2 {
		goto a8
	}
	ad = cz
a9:
	fU = m.G1
	cA = 0
	if base.B2i32(fU == cA)|base.B2i32(ad == cA) != 0 {
		goto ba
	}
	ae = ac
bb:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(ad == 1) != 0 {
		goto bc
	}
	ba = F
bd:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(ad == 2) != 0 {
		goto be
	}
l:
	gb = m.G1
	if gb == 1 {
		f = c
		g = r
		h = s
		i = d
		j = 2
		goto a
	}
	goto Q
a6:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 16
	fI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	fK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = fJ
	F = fK
	a8 = fL
	a9 = fM
	goto a7
b:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = bd
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bb
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = a9
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	goto l
a8:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	ad = fT
	goto a9
ba:
	cB = 0
	m.StepsLeft = b - 1
	fV = Fn4402(m, ac, cB, 10)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		bb = ac
		bc = F
		bd = cB
		goto b
	}
	ae = fV
	goto bb
bc:
	m.StepsLeft = b - 1
	fY = Fn9947(m, F)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fZ = m.G1
	if fZ == cC {
		bb = ae
		bc = F
		bd = cC
		goto b
	}
	ba = fY
	goto bd
be:
	cD = 1
	m.StepsLeft = b - 1
	Fn10914(m, ae, ba, a8, a9, cD)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == cD {
		bb = ae
		bc = ba
		bd = 2
		goto b
	}
	goto l
R:
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = gd
	goto S
T:
	gf = m.G1
	if gf == 2 {
		goto bf
	}
	ah = ag
bg:
	gm = m.G1
	gn = m.G1
	if gn == 2 {
		goto bh
	}
	cE = 0
bi:
	if base.B2i32(gm == 0)|base.B2i32(cE == 0) != 0 {
		goto bj
	}
	cG = ah
bk:
	gx = m.G1
	if gx == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gI = m.G1
	if gI == 1 {
		f = c
		g = r
		h = ag
		i = d
		j = 3
		goto a
	}
	ai = cI
	goto U
bf:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ah = gl
	goto bg
bm:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cH = 4
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + cH
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = ah
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + cH
	cI = 0
	goto m
bh:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cE = gu
	goto bi
bj:
	cF = 1
	m.StepsLeft = b - 1
	gv = Fn4402(m, ah, cF, 10)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == cF {
		goto bm
	}
	cG = gv
	goto bk
bl:
	cI = cG
	goto m
V:
	gK = m.G1
	if gK == 2 {
		goto bn
	}
	bf = ai
	aj = 25186207
	G = 25200090
bo:
	gS = m.G1
	if gS == 2 {
		goto bp
	}
	ak = 0
bq:
	gZ = m.G1
	cJ = 0
	if base.B2i32(gZ == cJ)|base.B2i32(ak == cJ) != 0 {
		goto br
	}
	al = aj
bs:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(ak == 1) != 0 {
		goto bt
	}
	bg = G
bu:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(ak == 2) != 0 {
		goto bv
	}
n:
	hg = m.G1
	if hg == 1 {
		f = c
		g = r
		h = ai
		i = d
		j = 4
		goto a
	}
	goto W
bn:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 12
	gO = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(be)))
	gQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bf = gP
	aj = gQ
	G = gR
	goto bo
c:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = bj
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bf
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bi
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	goto n
bp:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	ak = gY
	goto bq
br:
	m.StepsLeft = b - 1
	g0 = Fn9947(m, aj)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		bh = aj
		bi = G
		bj = 0
		goto c
	}
	al = g0
	goto bs
bt:
	m.StepsLeft = b - 1
	g3 = Fn9947(m, G)
	a = m.M
	b = m.StepsLeft
	cK = 1
	g4 = m.G1
	if g4 == cK {
		bh = al
		bi = G
		bj = cK
		goto c
	}
	bg = g3
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn10977(m, bf, al, bg)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		bh = al
		bi = bg
		bj = 2
		goto c
	}
	goto n
X:
	hi = *(*int32)(unsafe.Add(a, _consts[46]))
	am = hi
	an = c + 12
	goto Y
Z:
	bl = 0
	hk = m.G1
	if hk == 2 {
		goto bw
	}
	o = am
	cL = bl
	cM = bl
bx:
	hs = m.G1
	if hs == 2 {
		goto by
	}
	bn = bl
bz:
	hz = m.G1
	if hz == 0 {
		goto bA
	}
	ao = cL
	t = cM
bB:
	hC = m.G1
	cP = 0
	if base.B2i32(hC == cP)|base.B2i32(bn == cP) != 0 {
		goto bC
	}
	k = ao
bD:
	hF = m.G1
	if hF == 0 {
		goto bE
	}
	bo = o
bF:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(bn == 1) != 0 {
		goto bG
	}
bH:
	hK = m.G1
	if hK == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hU = m.G1
	if hU == 1 {
		f = c
		g = am
		h = an
		i = d
		j = 5
		goto a
	}
	br = bq
	goto aa
bw:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bm)))
	hq = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	o = hp
	cL = hr
	cM = hq
	goto bx
o:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = cV
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cT
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = t
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	bq = 0
	goto d
by:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bn = hy
	goto bz
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	if cN&8192 != 0 {
		goto bJ
	}
	hA = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cO = hA
bK:
	hB = *(*int32)(unsafe.Add(a, _consts[47]))
	ao = hB
	t = cO
	goto bB
bJ:
	cO = int32(uint32(cN)>>15) & 127
	goto bK
bC:
	m.StepsLeft = b - 1
	hD = Fn3964(m, ao, t)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		cT = o
		cU = ao
		cV = 0
		goto o
	}
	k = hD
	goto bD
bE:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if hG&32 != 0 {
		goto bL
	}
	hH = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cQ = hH
bM:
	bo = cQ
	goto bF
bL:
	cQ = o + 12
	goto bM
bG:
	m.StepsLeft = b - 1
	Fn3968(m, k, 0, t, bo, k)
	a = m.M
	b = m.StepsLeft
	cR = 1
	hJ = m.G1
	if hJ == cR {
		cT = bo
		cU = k
		cV = cR
		goto o
	}
	goto bH
bI:
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	if cS&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k+12))) = t
		bq = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cS&-4161537 | t<<15
	bq = k
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(an))) = br
	hW = *(*int32)(unsafe.Add(a, _consts[48]))
	ap = hW
	H = c + 24
	goto ac
ad:
	bs = 0
	hY = m.G1
	if hY == 2 {
		goto bN
	}
	p = ap
	cW = bs
	cX = bs
bO:
	h6 = m.G1
	if h6 == 2 {
		goto bP
	}
	bu = bs
bQ:
	id = m.G1
	if id == 0 {
		goto bR
	}
	aq = cW
	u = cX
bS:
	ih = m.G1
	c0 = 0
	if base.B2i32(ih == c0)|base.B2i32(bu == c0) != 0 {
		goto bT
	}
	l = aq
bU:
	ik = m.G1
	if ik == 0 {
		goto bV
	}
	bv = p
bW:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bu == 1) != 0 {
		goto bX
	}
bY:
	ip = m.G1
	if ip == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	iz = m.G1
	if iz == 1 {
		f = c
		g = ap
		h = H
		i = d
		j = 6
		goto a
	}
	ar = bx
	goto ae
bN:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	p = h3
	cW = h5
	cX = h4
	goto bO
p:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = c6
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c4
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = u
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 12
	bx = 0
	goto e
bP:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	bu = ic
	goto bQ
bR:
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if cY&8192 != 0 {
		goto b0
	}
	ie = *(*int32)(unsafe.Add(a, uint32(p+12)))
	cZ = ie
b1:
	ig = *(*int32)(unsafe.Add(a, _consts[47]))
	aq = ig
	u = cZ
	goto bS
b0:
	cZ = int32(uint32(cY)>>15) & 127
	goto b1
bT:
	m.StepsLeft = b - 1
	ii = Fn3964(m, aq, u)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		c4 = p
		c5 = aq
		c6 = 0
		goto p
	}
	l = ii
	goto bU
bV:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if il&32 != 0 {
		goto b2
	}
	im = *(*int32)(unsafe.Add(a, uint32(p+20)))
	c1 = im
b3:
	bv = c1
	goto bW
b2:
	c1 = p + 12
	goto b3
bX:
	m.StepsLeft = b - 1
	Fn3968(m, l, 0, u, bv, l)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	io = m.G1
	if io == c2 {
		c4 = bv
		c5 = l
		c6 = c2
		goto p
	}
	goto bY
bZ:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c3&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l+12))) = u
		bx = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c3&-4161537 | u<<15
	bx = l
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(H))) = ar
	goto ag
ah:
	v = 0
	iC = m.G1
	if iC == 2 {
		goto b4
	}
	c7 = v
	c8 = v
	c9 = v
	by = v
	as = v
b5:
	iM = m.G1
	if iM == 2 {
		goto b6
	}
	at = v
b7:
	iT = m.G1
	if iT == 0 {
		goto b8
	}
	J = c7
	au = c8
	av = c9
b9:
	iX = m.G1
	if au != 0 {
		goto ca
	}
	db = 1
cb:
	if db != 0 {
		goto cc
	}
	aw = J
cd:
	i2 = m.G1
	if i2 == 0 {
		goto ce
	}
	ax = au
cf:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(at == 1) != 0 {
		goto cg
	}
	K = aw
ch:
	i6 = m.G1
	if i6 == 0 {
		goto ci
	}
	bA = ax
	bB = as
cj:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(at == 2) != 0 {
		goto ck
	}
	dh = by
cl:
	ja = m.G1
	if ja == 0 {
		goto cm
	}
cn:
	di = K
co:
	jb = m.G1
	if jb == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jl = m.G1
	if jl == 1 {
		f = c
		g = ar
		h = H
		i = d
		j = 7
		goto a
	}
	bG = dj
	goto ai
b4:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 20
	iG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(I)))
	iI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c7 = iH
	c8 = iL
	c9 = iI
	by = iK
	as = iJ
	goto b5
f:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = bF
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = by
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 20
	dj = 0
	goto q
b6:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	at = iS
	goto b7
b8:
	iU = m.G0
	da = iU - 16
	m.G0 = da
	iV = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	iW = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	J = iV
	au = base.B2i32(iW == 0)
	av = da
	goto b9
ca:
	db = iX
	goto cb
cc:
	iY = m.G1
	dc = 0
	if base.B2i32(iY == dc)|base.B2i32(at == dc) != 0 {
		goto cq
	}
	bz = J
cr:
	i1 = m.G1
	if i1 == 0 {
		di = bz
		goto co
	}
	aw = bz
	goto cd
cq:
	m.StepsLeft = b - 1
	iZ = Fn5602(m, J, 8199, 24)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		bC = J
		bD = au
		bE = as
		bF = 0
		goto f
	}
	bz = iZ
	goto cr
ce:
	m.StepsLeft = b - 1
	dd = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dd
	ax = dd
	goto cf
cg:
	m.StepsLeft = b - 1
	i4 = Fn5601(m, ax, aw, 7, 24)
	a = m.M
	b = m.StepsLeft
	de = 1
	i5 = m.G1
	if i5 == de {
		bC = aw
		bD = ax
		bE = as
		bF = de
		goto f
	}
	K = i4
	goto ch
ci:
	df = K + 20
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = K + 12
	*(*int64)(unsafe.Add(a, uint32(dg))) = 0
	bA = df
	bB = dg
	goto cj
ck:
	m.StepsLeft = b - 1
	i8 = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		bC = K
		bD = bA
		bE = bB
		bF = 2
		goto f
	}
	dh = i8
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	*(*int32)(unsafe.Add(a, uint32(bA))) = dh
	goto cn
cp:
	m.G0 = av + 16
	dj = di
	goto q
aj:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bG
	jn = *(*int32)(unsafe.Add(a, _consts[49]))
	ay = jn
	az = c + 32
	goto ak
al:
	bH = 0
	jp = m.G1
	if jp == 2 {
		goto cs
	}
	q = ay
	dk = bH
	dl = bH
ct:
	jx = m.G1
	if jx == 2 {
		goto cu
	}
	bJ = bH
cv:
	jE = m.G1
	if jE == 0 {
		goto cw
	}
	aA = dk
	w = dl
cx:
	jH = m.G1
	do = 0
	if base.B2i32(jH == do)|base.B2i32(bJ == do) != 0 {
		goto cy
	}
	n = aA
cz:
	jK = m.G1
	if jK == 0 {
		goto cA
	}
	bK = q
cB:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(bJ == 1) != 0 {
		goto cC
	}
cD:
	jP = m.G1
	if jP == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jZ = m.G1
	if jZ == 1 {
		f = c
		g = ay
		h = az
		i = d
		j = 8
		goto a
	}
	aB = bM
	goto am
cs:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 12
	jt = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(bI)))
	jv = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	q = ju
	dk = jw
	dl = jv
	goto ct
r:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = du
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ds
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = w
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 12
	bM = 0
	goto g
cu:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	bJ = jD
	goto cv
cw:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if dm&8192 != 0 {
		goto cF
	}
	jF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	dn = jF
cG:
	jG = *(*int32)(unsafe.Add(a, _consts[47]))
	aA = jG
	w = dn
	goto cx
cF:
	dn = int32(uint32(dm)>>15) & 127
	goto cG
cy:
	m.StepsLeft = b - 1
	jI = Fn3964(m, aA, w)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		ds = q
		dt = aA
		du = 0
		goto r
	}
	n = jI
	goto cz
cA:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if jL&32 != 0 {
		goto cH
	}
	jM = *(*int32)(unsafe.Add(a, uint32(q+20)))
	dp = jM
cI:
	bK = dp
	goto cB
cH:
	dp = q + 12
	goto cI
cC:
	m.StepsLeft = b - 1
	Fn3968(m, n, 0, w, bK, n)
	a = m.M
	b = m.StepsLeft
	dq = 1
	jO = m.G1
	if jO == dq {
		ds = bK
		dt = n
		du = dq
		goto r
	}
	goto cD
cE:
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	if dr&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(n+12))) = w
		bM = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dr&-4161537 | w<<15
	bM = n
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
	N = c + 36
	goto ao
ap:
	x = 0
	j2 = m.G1
	if j2 == 2 {
		goto cJ
	}
	dv = x
	dw = x
	dx = x
	bN = x
	aC = x
cK:
	kc = m.G1
	if kc == 2 {
		goto cL
	}
	aD = x
cM:
	kj = m.G1
	if kj == 0 {
		goto cN
	}
	P = dv
	aE = dw
	aF = dx
cO:
	kn = m.G1
	if aE != 0 {
		goto cP
	}
	dz = 1
cQ:
	if dz != 0 {
		goto cR
	}
	aG = P
cS:
	ks = m.G1
	if ks == 0 {
		goto cT
	}
	aH = aE
cU:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(aD == 1) != 0 {
		goto cV
	}
	Q = aG
cW:
	kw = m.G1
	if kw == 0 {
		goto cX
	}
	bP = aH
	bQ = aC
cY:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(aD == 2) != 0 {
		goto cZ
	}
	dF = bN
c0:
	kA = m.G1
	if kA == 0 {
		goto c1
	}
c2:
	dG = Q
c3:
	kB = m.G1
	if kB == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kL = m.G1
	if kL == 1 {
		f = c
		g = aB
		h = N
		i = d
		j = 9
		goto a
	}
	aI = dH
	goto aq
cJ:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 20
	j6 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(O)))
	j8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	j9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(O)+16))
	kb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dv = j7
	dw = kb
	dx = j8
	bN = ka
	aC = j9
	goto cK
h:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = bU
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bN
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 20
	dH = 0
	goto s
cL:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	aD = ki
	goto cM
cN:
	kk = m.G0
	dy = kk - 16
	m.G0 = dy
	kl = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	km = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	P = kl
	aE = base.B2i32(km == 0)
	aF = dy
	goto cO
cP:
	dz = kn
	goto cQ
cR:
	ko = m.G1
	dA = 0
	if base.B2i32(ko == dA)|base.B2i32(aD == dA) != 0 {
		goto c5
	}
	bO = P
c6:
	kr = m.G1
	if kr == 0 {
		dG = bO
		goto c3
	}
	aG = bO
	goto cS
c5:
	m.StepsLeft = b - 1
	kp = Fn5602(m, P, 8199, 24)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		bR = P
		bS = aE
		bT = aC
		bU = 0
		goto h
	}
	bO = kp
	goto c6
cT:
	m.StepsLeft = b - 1
	dB = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = dB
	aH = dB
	goto cU
cV:
	m.StepsLeft = b - 1
	ku = Fn5601(m, aH, aG, 7, 24)
	a = m.M
	b = m.StepsLeft
	dC = 1
	kv = m.G1
	if kv == dC {
		bR = aG
		bS = aH
		bT = aC
		bU = dC
		goto h
	}
	Q = ku
	goto cW
cX:
	dD = Q + 20
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = Q + 12
	*(*int64)(unsafe.Add(a, uint32(dE))) = 0
	bP = dD
	bQ = dE
	goto cY
cZ:
	m.StepsLeft = b - 1
	ky = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		bR = Q
		bS = bP
		bT = bQ
		bU = 2
		goto h
	}
	dF = ky
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = dF
	goto c2
c4:
	m.G0 = aF + 16
	dH = dG
	goto s
ar:
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	goto as
at:
	bV = 0
	kO = m.G1
	if kO == 2 {
		goto c7
	}
	bW = bV
	bX = bV
c8:
	kV = m.G1
	if kV == 2 {
		goto c9
	}
	bY = bV
da:
	k2 = m.G1
	dJ = 0
	if base.B2i32(k2 == dJ)|base.B2i32(bY == dJ) != 0 {
		goto db
	}
	bZ = bX
dc:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(bY == 1) != 0 {
		goto dd
	}
	y = bW
de:
	k8 = m.G1
	if k8 == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	li = m.G1
	if li == 1 {
		f = c
		g = aI
		h = N
		i = d
		j = 10
		goto a
	}
	b0 = dO
	goto au
c7:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 8
	kS = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(dI)))
	kU = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	bW = kT
	bX = kU
	goto c8
u:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = dM
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bW
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = dL
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 8
	dO = 0
	goto t
c9:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	bY = k1
	goto da
db:
	m.StepsLeft = b - 1
	k3 = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		dL = bX
		dM = 0
		goto u
	}
	bZ = k3
	goto dc
dd:
	m.StepsLeft = b - 1
	k6 = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	dK = 1
	k7 = m.G1
	if k7 == dK {
		dL = bZ
		dM = dK
		goto u
	}
	y = k6
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bZ
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 27863776
	*(*int64)(unsafe.Add(a, uint32(y))) = 770
	dO = y
	goto t
av:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+48))) = b0
	lk = *(*int32)(unsafe.Add(a, _consts[50]))
	aJ = lk
	aK = c + 40
	goto aw
ax:
	b1 = 0
	lm = m.G1
	if lm == 2 {
		goto dg
	}
	z = aJ
	dQ = b1
dh:
	lt = m.G1
	if lt == 2 {
		goto di
	}
	b2 = b1
dj:
	lA = m.G1
	if lA == 0 {
		goto dk
	}
	aL = dQ
	dS = b1
dl:
	lB = m.G1
	if lB == 0 {
		goto dm
	}
	aM = aL
dn:
	lC = m.G1
	dT = 0
	if base.B2i32(lC == dT)|base.B2i32(b2 == dT) != 0 {
		goto do
	}
	b3 = z
dp:
	lF = m.G1
	if lF == 0 {
		goto dq
	}
	S = b3
	dU = aM
dr:
	lG = m.G1
	if lG == 0 {
		goto ds
	}
	b4 = dU
dt:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(b2 == 1) != 0 {
		goto du
	}
	dW = S
dv:
	lL = m.G1
	if lL == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lV = m.G1
	if lV == 1 {
		f = c
		g = aJ
		h = aK
		i = d
		j = 11
		goto a
	}
	b6 = b5
	goto ay
dg:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 8
	lq = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(dP)))
	ls = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	z = lr
	dQ = ls
	goto dh
v:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = dZ
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = dX
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = dY
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 8
	b5 = 0
	goto i
di:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	b2 = lz
	goto dj
dk:
	dR = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = dR
	dS = dR & 32768
	goto dl
dm:
	if dS != 0 {
		S = z
		dU = aL
		goto dr
	}
	aM = int32(uint32(aL)>>16) & 15
	goto dn
do:
	m.StepsLeft = b - 1
	lD = Fn5956(m, z, aM)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		dX = z
		dY = aM
		dZ = 0
		goto v
	}
	b3 = lD
	goto dp
dq:
	b5 = b3
	goto i
ds:
	lH = *(*int32)(unsafe.Add(a, uint32(S+28)))
	b4 = lH
	goto dt
du:
	m.StepsLeft = b - 1
	lJ = Fn5956(m, S, b4)
	a = m.M
	b = m.StepsLeft
	dV = 1
	lK = m.G1
	if lK == dV {
		dX = S
		dY = b4
		dZ = dV
		goto v
	}
	dW = lJ
	goto dv
dw:
	b5 = dW
	goto i
az:
	*(*int32)(unsafe.Add(a, uint32(aK))) = b6
	lX = *(*int32)(unsafe.Add(a, _consts[51]))
	aN = lX
	aO = c + 44
	goto aA
aB:
	b7 = 0
	lZ = m.G1
	if lZ == 2 {
		goto dx
	}
	A = aN
	d2 = b7
dy:
	l7 = m.G1
	if l7 == 2 {
		goto dz
	}
	b8 = b7
dA:
	me = m.G1
	if me == 0 {
		goto dB
	}
	aP = d2
	d4 = b7
dC:
	mf = m.G1
	if mf == 0 {
		goto dD
	}
	aQ = aP
dE:
	mg = m.G1
	d5 = 0
	if base.B2i32(mg == d5)|base.B2i32(b8 == d5) != 0 {
		goto dF
	}
	b9 = A
dG:
	mj = m.G1
	if mj == 0 {
		goto dH
	}
	T = b9
	d6 = aQ
dI:
	mk = m.G1
	if mk == 0 {
		goto dJ
	}
	ca = d6
dK:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(b8 == 1) != 0 {
		goto dL
	}
	d8 = T
dM:
	mp = m.G1
	if mp == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	mz = m.G1
	if mz == 1 {
		f = c
		g = aN
		h = aO
		i = d
		j = 12
		goto a
	}
	aR = cb
	goto aC
dx:
	l1 = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3 - 8
	l4 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(d1)))
	l6 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	A = l5
	d2 = l6
	goto dy
w:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = eb
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = d9
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ea
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	cb = 0
	goto j
dz:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	b8 = md
	goto dA
dB:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	aP = d3
	d4 = d3 & 32768
	goto dC
dD:
	if d4 != 0 {
		T = A
		d6 = aP
		goto dI
	}
	aQ = int32(uint32(aP)>>16) & 15
	goto dE
dF:
	m.StepsLeft = b - 1
	mh = Fn5956(m, A, aQ)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		d9 = A
		ea = aQ
		eb = 0
		goto w
	}
	b9 = mh
	goto dG
dH:
	cb = b9
	goto j
dJ:
	ml = *(*int32)(unsafe.Add(a, uint32(T+28)))
	ca = ml
	goto dK
dL:
	m.StepsLeft = b - 1
	mn = Fn5956(m, T, ca)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	mo = m.G1
	if mo == d7 {
		d9 = T
		ea = ca
		eb = d7
		goto w
	}
	d8 = mn
	goto dM
dN:
	cb = d8
	goto j
aD:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aR
	aS = c + 52
	goto aE
aF:
	cc = 0
	mC = m.G1
	if mC == 2 {
		goto dO
	}
	cd = cc
	ce = cc
dP:
	mJ = m.G1
	if mJ == 2 {
		goto dQ
	}
	cf = cc
dR:
	mQ = m.G1
	ee = 0
	if base.B2i32(mQ == ee)|base.B2i32(cf == ee) != 0 {
		goto dS
	}
	cg = ce
dT:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(cf == 1) != 0 {
		goto dU
	}
	B = cd
dV:
	mW = m.G1
	if mW == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m6 = m.G1
	if m6 == 1 {
		f = c
		g = aR
		h = aS
		i = d
		j = 13
		goto a
	}
	aT = ej
	goto aG
dO:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 8
	mG = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(ed)))
	mI = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	cd = mH
	ce = mI
	goto dP
y:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = eh
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = cd
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = eg
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 8
	ej = 0
	goto x
dQ:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	cf = mP
	goto dR
dS:
	m.StepsLeft = b - 1
	mR = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		eg = ce
		eh = 0
		goto y
	}
	cg = mR
	goto dT
dU:
	m.StepsLeft = b - 1
	mU = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	ef = 1
	mV = m.G1
	if mV == ef {
		eg = cg
		eh = ef
		goto y
	}
	B = mU
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = cg
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 27863784
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	ej = B
	goto x
aH:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	aU = c + 60
	goto aI
aJ:
	ek = 0
	m9 = m.G1
	if m9 == 2 {
		goto dX
	}
	el = ek
dY:
	ng = m.G1
	if ng == 2 {
		goto dZ
	}
	em = ek
d0:
	nn = m.G1
	if nn == 0 {
		goto d1
	}
	aV = el
d2:
	np = m.G1
	en = 0
	if base.B2i32(np == en)|base.B2i32(em == en) != 0 {
		goto d3
	}
	ch = aV
d4:
	ns = m.G1
	if ns == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nD = m.G1
	if nD == 1 {
		f = c
		g = aT
		h = aU
		i = d
		j = 14
		goto a
	}
	aW = ep
	goto aK
dX:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 4
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	el = nf
	goto dY
d6:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = 0
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	eo = 4
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + eo
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = aV
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + eo
	ep = 0
	goto z
dZ:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	em = nm
	goto d0
d1:
	no = *(*int32)(unsafe.Add(a, _consts[52]))
	aV = no
	goto d2
d3:
	m.StepsLeft = b - 1
	nq = Fn5602(m, aV, 8, 40)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		goto d6
	}
	ch = nq
	goto d4
d5:
	*(*int64)(unsafe.Add(a, uint32(ch+12))) = 2
	ep = ch
	goto z
aL:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW
	U = c - -64
	goto aM
aN:
	eq = 0
	nG = m.G1
	if nG == 2 {
		goto d7
	}
	er = eq
d8:
	nN = m.G1
	if nN == 2 {
		goto d9
	}
	es = eq
ea:
	nU = m.G1
	if nU == 0 {
		goto eb
	}
	aX = er
ec:
	nW = m.G1
	et = 0
	if base.B2i32(nW == et)|base.B2i32(es == et) != 0 {
		goto ed
	}
	ci = aX
ee:
	nZ = m.G1
	if nZ == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	oa = m.G1
	if oa == 1 {
		f = c
		g = aW
		h = U
		i = d
		j = 15
		goto a
	}
	cj = ev
	goto aO
d7:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	er = nM
	goto d8
eg:
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = 0
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	eu = 4
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + eu
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = aX
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + eu
	ev = 0
	goto A
d9:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	es = nT
	goto ea
eb:
	nV = *(*int32)(unsafe.Add(a, _consts[52]))
	aX = nV
	goto ec
ed:
	m.StepsLeft = b - 1
	nX = Fn5602(m, aX, 8, 40)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		goto eg
	}
	ci = nX
	goto ee
ef:
	*(*int64)(unsafe.Add(a, uint32(ci+12))) = 2
	ev = ci
	goto A
aP:
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	goto aQ
aR:
	ck = 0
	od = m.G1
	if od == 2 {
		goto eh
	}
	cl = ck
	cm = ck
ei:
	ok = m.G1
	if ok == 2 {
		goto ej
	}
	cn = ck
ek:
	or = m.G1
	ex = 0
	if base.B2i32(or == ex)|base.B2i32(cn == ex) != 0 {
		goto el
	}
	co = cm
em:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(cn == 1) != 0 {
		goto en
	}
	C = cl
eo:
	ox = m.G1
	if ox == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oH = m.G1
	if oH == 1 {
		f = c
		g = cj
		h = U
		i = d
		j = 16
		goto a
	}
	eD = eC
	goto aS
eh:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 8
	oh = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(ew)))
	oj = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	cl = oi
	cm = oj
	goto ei
C:
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = eA
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 4
	oD = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = cl
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = ez
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 8
	eC = 0
	goto B
ej:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	cn = oq
	goto ek
el:
	m.StepsLeft = b - 1
	os = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		ez = cm
		eA = 0
		goto C
	}
	co = os
	goto em
en:
	m.StepsLeft = b - 1
	ov = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	ey = 1
	ow = m.G1
	if ow == ey {
		ez = co
		eA = ey
		goto C
	}
	C = ov
	goto eo
ep:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = co
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 27863776
	*(*int64)(unsafe.Add(a, uint32(C))) = 770
	eC = C
	goto B
aT:
	oJ = 257
	*(*uint16)(unsafe.Add(a, uint32(c+73))) = uint16(oJ)
	*(*int32)(unsafe.Add(a, uint32(c+68))) = eD
	m.StepsLeft = b
	return d
}
func Fn4359(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cR, cS, cT, cU, cV, e, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, x, n, bd, aG, y, aH, be, o, k, bf, aI, aJ, c8 int32
	var c9, da, db, dc, dd, de, p, df, dg, bg, dh, aa, z, A, di, ab int32
	var dj, bh, B, dk, dl, dm, dn, do, ac, dp, dq, dr, ds, ad, bi, bj int32
	var bk, dt, du, dv, dw, dx, dy, dz, bl, dA, dB, aK, bm, bn, bo, bp int32
	var bq, dC, ae, dD, br, af, bs, ag, dE, bt, dF, bu, bv, bw, bx, by int32
	var dG, aL, aM, dH, bz, aN, dI, dJ, dK, dL, dM, dN, dO, dP, ah, dQ int32
	var dR, dS, dT, bA, dU, aO, ai, dV, bB, bC, aj, c, q, r, dW, bD int32
	var bE, dX, bF, dY, dZ, ak, al, bG, am, aP, s, bH, bI, d0, an, bJ int32
	var d1, d2, d3, aQ, ao, bK, bL, bM, aR, bN, bO, d4, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, aS, bZ, b0, b1, b2, b3, b4, ap, aT, C int32
	var D, E, aU, d5, aq, d6, d7, d8, d9, ea, ar, eb, ec, ed, ee, t int32
	var b5, b6, b7, ef, eg, eh, ei, ej, ek, el, u, em, b8, b9, en, F int32
	var G, l, eo, ca, ep, cb, cc, eq, er, i, es, cd, aV, ce, cf, cg int32
	var aW, aX, et, ch, eu, ev, v, aY, aZ, ew, ex, ey, h, ez, ci, eA int32
	var cj, as, at, eB, eC, eD, ck, eE, eF, cl, eG, H, I, J, K, L int32
	var eH, eI, eJ, eK, eL, eM, au, eN, eO, eP, a0, cm, eQ, d, eR, cn int32
	var eS, eT, co, av, N, eU, a1, cp, cq, cr, cs, aw, ct, ax, O, cu int32
	var eV, cv, w, ay, eW, cw, cx, a2, a3, eX, eY, az, eZ, cy, aA, cz int32
	var cA, cB, cC, cD, a4, aB, aC, aD, aE, e0, aF, e1, a5, a6, e2, e3 int32
	var a7, e4, cE, cF, P, cG, a8, cH, cI, cJ, e5, cK, e6, e7, a9, cL int32
	var ba, bb, cM, cN, e8, cO, e9, fa, fb, fc, j, fd, cP, fe, ff, bc int32
	var fg, cQ, fh, Q, R, S, T, U, V, W, X, Y, Z, fi, fj, fk int32
	var fl, fm, fn, f, fo, fp, fq int32
	g = 0
	cR = m.G1
	if cR == 2 {
		goto l
	}
	x = l0
	n = l1
	bd = g
	aG = g
	y = g
	aH = g
	be = g
	o = g
	k = g
	bf = g
	aI = g
	aJ = g
m:
	c8 = m.G1
	if c8 == 2 {
		goto n
	}
	p = g
o:
	df = m.G1
	if df == 0 {
		goto p
	}
	aa = bd
	z = be
	A = bf
q:
	di = m.G1
	if di == 0 {
		goto r
	}
	ab = aa
s:
	dj = m.G1
	bh = 0
	if base.B2i32(dj == bh)|base.B2i32(p == bh) != 0 {
		goto t
	}
u:
	bA = ab
v:
	dU = m.G1
	if dU == 0 {
		goto w
	}
	bC = bA
	aj = aG
	c = aH
	q = aI
	r = aJ
x:
	dW = m.G1
	if dW == 0 {
		goto y
	}
	ap = bC
	aT = aj
	C = y
	D = z
	E = o
	aU = k
z:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(p == 1) != 0 {
		goto A
	}
	d = aT
B:
	eR = m.G1
	if eR == 0 {
		goto C
	}
	av = ap
	N = aU
D:
	eU = m.G1
	if eU == 0 {
		goto E
	}
	cr = av
	cs = C
	aw = c
F:
	ct = cr
	ax = cs
	O = D
	cu = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = m.G1
	if eV == 0 {
		goto H
	}
	w = ct
	ay = cu
I:
	eW = m.G1
	if eW == 0 {
		goto J
	}
	a3 = ay
K:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(p == 2) != 0 {
		goto L
	}
M:
	az = a3
d:
	eZ = m.G1
	if eZ == 0 {
		goto N
	}
	cB = w
	cC = ax
	cD = O
O:
	a4 = cB
	aB = cC
	aC = aw
	aD = cD
	aE = az
e:
	e0 = m.G1
	if e0 == 0 {
		goto P
	}
	aF = a4
Q:
	e1 = m.G1
	if e1 == 0 {
		goto R
	}
	a6 = aF
S:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
U:
	a7 = a6
f:
	e4 = m.G1
	if e4 != 0 {
		goto V
	}
	cE = d
W:
	cF = a7
	P = d
	cG = aB
	a8 = cE
	cH = aD
	cI = aE
	cJ = N
X:
	e5 = m.G1
	if e5 == 0 {
		goto Y
	}
	bb = cF
	cM = cG
	cN = cH
Z:
	e8 = m.G1
	if bb != 0 {
		goto aa
	}
	cO = 1
ab:
	if cO != 0 {
		goto ac
	}
ad:
	fb = m.G1
	if fb == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
l:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 48
	cV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = cW
	n = c7
	bd = cX
	aG = cY
	y = cZ
	aH = c0
	be = c1
	o = c2
	k = c3
	bf = c4
	aI = c5
	aJ = c6
	goto m
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = Z
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Y
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 48
	m.StepsLeft = b
	return
n:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	p = de
	goto o
p:
	dg = m.G0
	bg = dg - 16
	m.G0 = bg
	dh = *(*int32)(unsafe.Add(a, _consts[53]))
	aa = dh
	z = 0
	A = bg
	goto q
r:
	if aa != 0 {
		bA = aa
		goto v
	}
	ab = A + 12
	goto s
t:
	B = 0
	dk = m.G1
	if dk == 2 {
		goto ag
	}
	ad = ab
	bi = B
	bj = B
	bk = B
ah:
	dt = m.G1
	if dt == 2 {
		goto ai
	}
	bl = B
aj:
	dA = m.G1
	if dA == 0 {
		goto ak
	}
	br = B
	af = bi
	bs = bj
	ag = bk
al:
	dE = m.G1
	if dE == 0 {
		goto am
	}
	aM = bs
an:
	dH = m.G1
	bz = 0
	if base.B2i32(dH == bz)|base.B2i32(bl == bz) != 0 {
		goto ao
	}
g:
	dJ = m.G1
	if dJ == 0 {
		goto ap
	}
h:
	dT = m.G1
	if dT == 1 {
		Q = ab
		R = aG
		S = y
		T = aH
		U = z
		V = o
		W = k
		X = aI
		Y = aJ
		Z = 0
		goto a
	}
	goto u
ag:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = dp
	bi = ds
	bj = dq
	bk = dr
	goto ah
aq:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = aN
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 16
	goto h
ai:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bl = dz
	goto aj
ak:
	dB = m.G0
	aK = dB - 16
	m.G0 = aK
	bm = *(*int32)(unsafe.Add(a, _consts[54]))
	bn = *(*int32)(unsafe.Add(a, _consts[53]))
	if bn != 0 {
		ae = bn
		goto i
	}
	m.StepsLeft = b - 1
	bo = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bo
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	if bq == bp {
		ae = bp
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	ae = dC
i:
	dD = *(*int32)(unsafe.Add(a, uint32(bm+44)))
	br = base.B2i32(ae != dD)
	af = aK
	bs = ae
	ag = bm
	goto al
am:
	if br == 0 {
		goto ar
	}
	bv = *(*int32)(unsafe.Add(a, _consts[53]))
	if bv != 0 {
		aL = bv
		goto j
	}
	m.StepsLeft = b - 1
	bw = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bw
	bx = 0
	by = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	if by == bx {
		aL = bx
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(by+12)))
	aL = dG
j:
	aM = aL
	goto an
ar:
	bt = ag + 48
	dF = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dF + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu
	goto g
ao:
	aN = 0
	m.StepsLeft = b - 1
	Fn11437(m, aM, ag, aN, aN, ad)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aq
	}
	goto g
ap:
	m.G0 = af + 16
	goto h
w:
	aO = 0
	ai = *(*int32)(unsafe.Add(a, uint32(x+56)))
	dV = base.B2i32(ai == 6)
	if ai == 6 {
		goto as
	}
	bB = ai
at:
	bC = dV
	aj = ai
	c = bB
	q = base.B2i32(n&3 != aO)
	r = base.B2i32(n == aO)
	goto x
as:
	bB = aO
	goto at
y:
	if c != 0 {
		goto au
	}
	bZ = aj
	b0 = y
	b1 = z
	b2 = o
	b3 = k
	b4 = 2
av:
	ap = b4
	aT = bZ
	C = b0
	D = b1
	E = b2
	aU = b3
	goto z
au:
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dX = base.B2i32(bD != bE)
	if bD != bE {
		cF = dX
		P = aj
		cG = y
		a8 = c
		cH = z
		cI = o
		cJ = k
		goto X
	}
	bF = c + 12
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if dY&4 != 0 {
		goto aw
	}
	ak = bF
ax:
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto ay
	}
	bV = o
	bW = k
	bX = 0
az:
	bY = c + 8
	aS = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = bY
	b0 = aS
	b1 = ak
	b2 = bV
	b3 = bW
	b4 = aS << (uint(base.B2i32(uint32(aS) <= uint32(bX))) % 32)
	goto av
aw:
	dZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	ak = dZ
	goto ax
ay:
	bG = al & 3
	am = 0
	if 4 <= uint32(al) {
		goto aA
	}
	bK = am
	bL = am
	bM = k
aB:
	aR = ak + bL<<2
	bN = bG
	bO = bK
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	bP = base.B2i32(d4 != 0)
	bQ = bP + bO
	bR = bN - 1
	if bR != 0 {
		aR = aR + 4
		bN = bR
		bO = bQ
		goto aC
	}
	bS = bQ
	bT = bP
	bU = bM
aD:
	bV = bT
	bW = bU
	bX = bS << 1
	goto az
aA:
	aP = al & -4
	s = ak
	bH = am
	bI = am
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	an = 0
	bJ = 4
	d1 = *(*int32)(unsafe.Add(a, uint32(s+bJ)))
	d2 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	d3 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aQ = base.B2i32(d0 != an) + bH + base.B2i32(d1 != an) + base.B2i32(d2 != an) + base.B2i32(d3 != an)
	ao = bI + bJ
	if aP != ao {
		s = s + 16
		bH = aQ
		bI = ao
		goto aE
	}
	if bG == 0 {
		bS = aQ
		bT = ao
		bU = aP
		goto aD
	}
	bK = aQ
	bL = ao
	bM = aP
	goto aB
A:
	aq = 0
	d6 = m.G1
	if d6 == 2 {
		goto aF
	}
	t = ap
	b5 = aq
	b6 = aq
	b7 = aq
aG:
	ef = m.G1
	if ef == 2 {
		goto aH
	}
	u = aq
aI:
	em = m.G1
	if em == 0 {
		goto aJ
	}
	F = b5
	G = b6
	l = b7
aK:
	eo = m.G1
	if G != 0 {
		goto aL
	}
	ca = 1
aM:
	if ca != 0 {
		goto aN
	}
	v = t
	aY = F
	aZ = G
aO:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(u == 2) != 0 {
		goto aP
	}
	h = aY
aQ:
	ez = m.G1
	if ez == 0 {
		goto aR
	}
	as = aZ
	at = l
aS:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(u == 3) != 0 {
		goto aT
	}
aU:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(u == 4) != 0 {
		goto aV
	}
	cl = as
aW:
	eG = m.G1
	if eG == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cm = 1
	eQ = m.G1
	if eQ == cm {
		Q = ap
		R = aT
		S = C
		T = c
		U = D
		V = E
		W = aU
		X = q
		Y = r
		Z = cm
		goto a
	}
	d = a0
	goto B
aF:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ar)))
	ec = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	t = eb
	b5 = ee
	b6 = ec
	b7 = ed
	goto aG
b:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = L
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = H
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = K
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	a0 = 0
	goto c
aH:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	u = el
	goto aI
aJ:
	b8 = t << 2
	b9 = b8 + 12
	m.StepsLeft = b - 1
	en = Fn5755(m, b9)
	a = m.M
	b = m.StepsLeft
	F = b9
	G = base.B2i32(en == 0)
	l = b8
	goto aK
aL:
	ca = eo
	goto aM
aN:
	ep = m.G1
	cb = 0
	if base.B2i32(ep == cb)|base.B2i32(u == cb) != 0 {
		goto aY
	}
	i = F
aZ:
	es = m.G1
	if es == 0 {
		goto a0
	}
	aW = t
	aX = G
a1:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(u == 1) != 0 {
		goto a2
	}
a3:
	ev = m.G1
	if ev == 0 {
		goto a4
	}
	v = aW
	aY = i
	aZ = aX
	goto aO
aY:
	cc = 0
	m.StepsLeft = b - 1
	eq = Fn5602(m, cc, 57626, F)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		H = t
		I = F
		J = G
		K = l
		L = cc
		goto b
	}
	i = eq
	goto aZ
a0:
	cd = i + 8
	*(*int32)(unsafe.Add(a, uint32(cd))) = t
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aV
	ce = base.B2i32(l == aV)
	if ce == aV {
		goto a5
	}
	cg = ce
a6:
	aW = cg
	aX = cd
	goto a1
a5:
	cf = i + 12
	base.MemoryFill(m, cf, int32(0), l)
	cg = cf
	goto a6
a2:
	m.StepsLeft = b - 1
	Fn5617(m, i)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eu = m.G1
	if eu == ch {
		H = aW
		I = i
		J = aX
		K = l
		L = ch
		goto b
	}
	goto a3
a4:
	a0 = i
	goto c
aP:
	m.StepsLeft = b - 1
	ex = Fn5602(m, 0, 57626, 16)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		H = v
		I = aY
		J = aZ
		K = l
		L = 2
		goto b
	}
	h = ex
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(h+4))) = 0
	ci = h + 12
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	cj = eA | 262144
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	as = cj
	at = ci
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5617(m, h)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		H = v
		I = h
		J = as
		K = at
		L = 3
		goto b
	}
	goto aU
aV:
	ck = 4
	m.StepsLeft = b - 1
	eE = Fn5614(m, v, ck)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		H = v
		I = h
		J = as
		K = at
		L = ck
		goto b
	}
	cl = eE
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = v
	*(*int32)(unsafe.Add(a, uint32(at))) = cl
	a0 = h
	goto c
C:
	cn = d + 12
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eS&4 != 0 {
		goto a7
	}
	co = cn
a8:
	av = base.B2i32(c == 0)
	N = co
	goto D
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = eT
	goto a8
E:
	if av != 0 {
		a4 = av
		aB = C
		aC = c
		aD = D
		aE = E
		goto e
	}
	a1 = c + 4
	cp = *(*int32)(unsafe.Add(a, uint32(a1)))
	cq = base.B2i32(cp == 0)
	if cp == 0 {
		a4 = cq
		aB = C
		aC = a1
		aD = D
		aE = E
		goto e
	}
	cr = cq
	cs = 0
	aw = a1
	goto F
H:
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	w = cv
	ay = base.B2i32(cv == 0)
	goto I
J:
	if ay != 0 {
		az = ay
		goto d
	}
	cw = d + 4
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx + 1
	*(*int32)(unsafe.Add(a, uint32(N+cx<<2))) = w
	a2 = w & 3
	if a2 != 0 {
		az = a2
		goto d
	}
	a3 = a2
	goto K
L:
	m.StepsLeft = b - 1
	Fn5606(m, d, w)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		Q = w
		R = d
		S = ax
		T = aw
		U = O
		V = a3
		W = N
		X = q
		Y = r
		Z = 2
		goto a
	}
	goto M
N:
	cy = O + 4
	aA = ax + 1
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	cA = base.B2i32(uint32(aA) < uint32(cz))
	if uint32(aA) < uint32(cz) {
		ct = cA
		ax = aA
		O = cy
		cu = az
		goto G
	}
	cB = cA
	cC = aA
	cD = cy
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(x+56))) = d
	aF = base.B2i32(d == 0)
	goto Q
R:
	if aF != 0 {
		a7 = aF
		goto f
	}
	a5 = d & 3
	if a5 != 0 {
		a7 = a5
		goto f
	}
	a6 = a5
	goto S
T:
	m.StepsLeft = b - 1
	Fn5606(m, x, d)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		Q = a6
		R = d
		S = aB
		T = aC
		U = aD
		V = aE
		W = N
		X = q
		Y = r
		Z = 3
		goto a
	}
	goto U
V:
	cE = aC
	goto W
Y:
	cK = P + 12
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	if e6&4 != 0 {
		goto a9
	}
	a9 = cK
ba:
	cL = a8 + 4
	ba = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba + 1
	*(*int32)(unsafe.Add(a, uint32(a9+ba<<2))) = n
	bb = q | r
	cM = ba
	cN = a9
	goto Z
a9:
	e7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	a9 = e7
	goto ba
aa:
	cO = e8
	goto ab
ac:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(p == 4) != 0 {
		goto bb
	}
bc:
	goto ad
bb:
	m.StepsLeft = b - 1
	Fn5606(m, P, n)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		Q = bb
		R = P
		S = cM
		T = a8
		U = cN
		V = cI
		W = cJ
		X = q
		Y = r
		Z = 4
		goto a
	}
	goto bc
ae:
	fc = *(*int32)(unsafe.Add(a, _consts[53]))
	if fc == 0 {
		goto bd
	}
be:
	m.G0 = A + 16
	goto af
bd:
	j = *(*int32)(unsafe.Add(a, _consts[54]))
	fd = *(*int32)(unsafe.Add(a, uint32(j+184)))
	cP = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if fd != cP {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j+188)))
	ff = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if fe != ff {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10052(m, j, cP)
	a = m.M
	b = m.StepsLeft
k:
	bc = j + 48
	fg = *(*int32)(unsafe.Add(a, uint32(bc)))
	cQ = fg - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cQ
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cQ
	fh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fh == 0 {
		goto bf
	}
bg:
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto bg
}
func Fn4473(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aU, aV, aW, aX, aY, L, aZ, a0, a1, a2, f, ap, x, aq, a3 int32
	var a4, a5, a6, a7, a8, a9, g, ba, ar, y, bb, bc, N, q, bd, as int32
	var at, be, bf, bg, bh, bi, au, bj, bk, d, av, bl, bm, bn, bo, bp int32
	var bq, br, r, bs, z, bt, aw, ax, ac, bu, ay, bv, bw, ad, bx, h int32
	var az, by, bz, j, bA, bB, bC, aA, bD, ae, bE, O, bF, bG, bH, af int32
	var bI, P, bJ, bK, bL, ag, bM, s, Q, bN, aB, bO, bP, aC, bQ, A int32
	var B, C, bR, bS, bT, bU, bV, bW, aD, bX, bY, bZ, t, b0, c, b1 int32
	var b2, R, b3, aE, b4, b5, b6, b7, b8, aF, b9, ca, e, aG, cb, cc int32
	var cd, ce, cf, cg, ch, u, ci, D, cj, aH, aI, ah, ck, aJ, cl, cm int32
	var ai, cn, i, aK, co, cp, k, cq, cr, cs, aL, ct, aj, cu, S, cv int32
	var cw, cx, ak, cy, T, cz, cA, cB, al, cC, v, U, cD, aM, cE, cF int32
	var aN, cG, E, F, G, cH, cI, cJ, cK, cL, cM, aO, cN, cO, cP, w int32
	var aP, cQ, H, cR, aQ, cS, cT, cU, am, cV, I, cW, cX, V, aR, cY int32
	var cZ, c0, an, c1, J, c2, c3, W, c4, aS, c5, c6, c7, ao, c8, X int32
	var c9, da, db, Y, Z, dc, dd, de, aa, df, dg, dh, aT, di, l, n int32
	var o, p, dj, dk, dl, dm, dn, do, ab, dp, dq, dr int32
	K = 0
	aU = m.G1
	if aU == 2 {
		goto j
	}
	f = l0
	ap = K
	x = K
	aq = K
k:
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	g = K
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	N = ap
	q = aq
o:
	bd = m.G1
	as = 0
	if base.B2i32(bd == as)|base.B2i32(g == as) != 0 {
		goto p
	}
	c = N
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	R = f
s:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	H = R
u:
	cR = m.G1
	if c != 0 {
		goto v
	}
	aQ = 1
w:
	if aQ != 0 {
		goto x
	}
	I = H
y:
	cW = m.G1
	cX = m.G1
	if cX != 0 {
		goto z
	}
	V = base.B2i32(c&3 == 0)
A:
	if V != 0 {
		goto B
	}
	aR = 1
C:
	if aR != 0 {
		goto D
	}
	J = I
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	W = V
G:
	c4 = m.G1
	if W != 0 {
		goto H
	}
	aS = 1
I:
	if aS != 0 {
		goto J
	}
	X = J
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	Y = c
	Z = W
M:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	aa = X
O:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 6) != 0 {
		goto P
	}
	aT = aa
Q:
	di = m.G1
	if di == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = aZ
	ap = a2
	x = a0
	aq = a1
	goto k
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = p
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	m.StepsLeft = b
	return 0
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	g = a9
	goto m
n:
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	y = f + 4
f:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	bc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	N = bc
	q = bb
	goto o
i:
	switch f {
	case 0:
		y = 28506244
		goto f
	default:
	case 2:
		goto S
	case 6:
		goto T
	}
	if f&1 != 0 {
		goto U
	}
	ar = 28507740
V:
	y = ar
	goto f
T:
	y = 28506240
	goto f
S:
	y = 28506236
	goto f
U:
	ar = 28506172
	goto V
p:
	at = 0
	be = m.G1
	if be == 2 {
		goto W
	}
	d = N
	av = at
X:
	bl = m.G1
	if bl == 2 {
		goto Y
	}
	r = at
Z:
	bs = m.G1
	if bs != 0 {
		goto aa
	}
	z = d & 1
ab:
	bt = m.G1
	if z|bt == 0 {
		goto ac
	}
	ac = z
ad:
	bu = m.G1
	ay = 0
	if base.B2i32(bu == ay)|base.B2i32(r == ay) != 0 {
		goto ae
	}
	ad = d
af:
	bx = m.G1
	if bx == 0 {
		goto ag
	}
	h = ad
	az = ac
ah:
	by = m.G1
	if by == 0 {
		goto ai
	}
	j = az
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
al:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(r == 1) != 0 {
		goto am
	}
	ae = h
an:
	bE = m.G1
	if bE == 0 {
		goto ao
	}
	O = ae
ap:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(r == 2) != 0 {
		goto aq
	}
	af = O
ar:
	bI = m.G1
	if bI == 0 {
		goto as
	}
	P = af
at:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(r == 3) != 0 {
		goto au
	}
	ag = P
av:
	bM = m.G1
	if bM == 0 {
		goto aw
	}
	s = ag
	Q = j
g:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(r == 4) != 0 {
		goto ax
	}
	aC = s
ay:
	bQ = m.G1
	if bQ == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b0 = m.G1
	if b0 == 1 {
		l = f
		n = N
		o = x
		p = 0
		goto a
	}
	c = t
	goto q
W:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	bk = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d = bj
	av = bk
	goto X
d:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = C
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = A
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = B
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	t = 0
	goto b
Y:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	r = br
	goto Z
aa:
	z = av
	goto ab
ac:
	if d == 0 {
		s = d
		Q = z
		goto g
	}
	if d&2 != 0 {
		s = d
		Q = z
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = base.B2i32(aw&31 != 10)
	if aw&31 != 10 {
		h = d
		az = ax
		goto ah
	}
	ac = ax
	goto ad
ae:
	m.StepsLeft = b - 1
	bv = Fn7444(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		A = d
		B = ac
		C = 0
		goto d
	}
	ad = bv
	goto af
ag:
	t = ad
	goto b
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	j = bz&31 - 4
	goto aj
ak:
	switch j {
	case 0:
	default:
		s = h
		Q = j
		goto g
	case 10:
		P = h
		goto at
	case 11:
		O = h
		goto ap
	}
	goto al
am:
	m.StepsLeft = b - 1
	bC = Fn7393(m, h)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bD = m.G1
	if bD == aA {
		A = h
		B = j
		C = aA
		goto d
	}
	ae = bC
	goto an
ao:
	t = ae
	goto b
aq:
	m.StepsLeft = b - 1
	bG = Fn8616(m, O)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		A = O
		B = j
		C = 2
		goto d
	}
	af = bG
	goto ar
as:
	t = af
	goto b
au:
	m.StepsLeft = b - 1
	bK = Fn4473(m, P)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		A = P
		B = j
		C = 3
		goto d
	}
	ag = bK
	goto av
aw:
	t = ag
	goto b
ax:
	aB = 0
	m.StepsLeft = b - 1
	bO = Fn10834(m, s, 133, aB, aB)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		A = s
		B = Q
		C = 4
		goto d
	}
	aC = bO
	goto ay
az:
	t = aC
	goto b
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	R = b2
	goto s
t:
	aE = 0
	b4 = m.G1
	if b4 == 2 {
		goto aA
	}
	e = R
	aG = aE
aB:
	cb = m.G1
	if cb == 2 {
		goto aC
	}
	u = aE
aD:
	ci = m.G1
	if ci != 0 {
		goto aE
	}
	D = e & 1
aF:
	cj = m.G1
	if D|cj == 0 {
		goto aG
	}
	ah = D
aH:
	ck = m.G1
	aJ = 0
	if base.B2i32(ck == aJ)|base.B2i32(u == aJ) != 0 {
		goto aI
	}
	ai = e
aJ:
	cn = m.G1
	if cn == 0 {
		goto aK
	}
	i = ai
	aK = ah
aL:
	co = m.G1
	if co == 0 {
		goto aM
	}
	k = aK
aN:
	cq = m.G1
	if cq == 0 {
		goto aO
	}
aP:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(u == 1) != 0 {
		goto aQ
	}
	aj = i
aR:
	cu = m.G1
	if cu == 0 {
		goto aS
	}
	S = aj
aT:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(u == 2) != 0 {
		goto aU
	}
	ak = S
aV:
	cy = m.G1
	if cy == 0 {
		goto aW
	}
	T = ak
aX:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(u == 3) != 0 {
		goto aY
	}
	al = T
aZ:
	cC = m.G1
	if cC == 0 {
		goto a0
	}
	v = al
	U = k
h:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(u == 4) != 0 {
		goto a1
	}
	aN = v
a2:
	cG = m.G1
	if cG == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = 1
	cQ = m.G1
	if cQ == aP {
		l = R
		n = c
		o = x
		p = aP
		goto a
	}
	H = w
	goto u
aA:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	e = b9
	aG = ca
	goto aB
e:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = G
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = E
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = F
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	w = 0
	goto c
aC:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	u = ch
	goto aD
aE:
	D = aG
	goto aF
aG:
	if e == 0 {
		v = e
		U = D
		goto h
	}
	if e&2 != 0 {
		v = e
		U = D
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = base.B2i32(aH&31 != 10)
	if aH&31 != 10 {
		i = e
		aK = aI
		goto aL
	}
	ah = aI
	goto aH
aI:
	m.StepsLeft = b - 1
	cl = Fn7444(m, e)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		E = e
		F = ah
		G = 0
		goto e
	}
	ai = cl
	goto aJ
aK:
	w = ai
	goto c
aM:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	k = cp&31 - 4
	goto aN
aO:
	switch k {
	case 0:
	default:
		v = i
		U = k
		goto h
	case 10:
		T = i
		goto aX
	case 11:
		S = i
		goto aT
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	cs = Fn7393(m, i)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ct = m.G1
	if ct == aL {
		E = i
		F = k
		G = aL
		goto e
	}
	aj = cs
	goto aR
aS:
	w = aj
	goto c
aU:
	m.StepsLeft = b - 1
	cw = Fn8616(m, S)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		E = S
		F = k
		G = 2
		goto e
	}
	ak = cw
	goto aV
aW:
	w = ak
	goto c
aY:
	m.StepsLeft = b - 1
	cA = Fn4473(m, T)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		E = T
		F = k
		G = 3
		goto e
	}
	al = cA
	goto aZ
a0:
	w = al
	goto c
a1:
	aM = 0
	m.StepsLeft = b - 1
	cE = Fn10834(m, v, 133, aM, aM)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		E = v
		F = U
		G = 4
		goto e
	}
	aN = cE
	goto a2
a3:
	w = aN
	goto c
v:
	aQ = cR
	goto w
x:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto a4
	}
	am = H
a5:
	cV = m.G1
	if cV == 0 {
		goto a6
	}
	I = am
	goto y
a4:
	m.StepsLeft = b - 1
	cT = Fn4469(m, q, c, H)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		l = H
		n = c
		o = x
		p = 2
		goto a
	}
	am = cT
	goto a5
a6:
	m.StepsLeft = b
	return am
z:
	V = x
	goto A
B:
	aR = cW
	goto C
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 3) != 0 {
		goto a7
	}
	an = I
a8:
	c1 = m.G1
	if c1 == 0 {
		goto a9
	}
	J = an
	goto E
a7:
	m.StepsLeft = b - 1
	cZ = Fn4469(m, q, c, I)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		l = I
		n = c
		o = V
		p = 3
		goto a
	}
	an = cZ
	goto a8
a9:
	m.StepsLeft = b
	return an
F:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	W = base.B2i32(c3&31 == 14)
	goto G
H:
	aS = c4
	goto I
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 4) != 0 {
		goto ba
	}
	ao = J
bb:
	c8 = m.G1
	if c8 == 0 {
		goto bc
	}
	X = ao
	goto K
ba:
	m.StepsLeft = b - 1
	c6 = Fn4469(m, q, c, J)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		l = J
		n = c
		o = W
		p = 4
		goto a
	}
	ao = c6
	goto bb
bc:
	m.StepsLeft = b
	return ao
L:
	da = *(*int32)(unsafe.Add(a, uint32(c+12)))
	db = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = db
	Z = da
	goto M
N:
	m.StepsLeft = b - 1
	dd = Fn4475(m, Y, X)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		l = X
		n = Y
		o = Z
		p = 5
		goto a
	}
	aa = dd
	goto O
P:
	m.StepsLeft = b - 1
	dg = Fn4469(m, q, Z, aa)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		l = aa
		n = Y
		o = Z
		p = 6
		goto a
	}
	aT = dg
	goto Q
R:
	m.StepsLeft = b
	return aT
}
func Fn4474(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aU, aV, aW, aX, aY, aa, aZ, a0, c, ab, a1, a2, a3, a4, a5 int32
	var a6, a7, h, a8, j, a9, ac, ad, D, ba, ae, af, bb, bc, bd, be int32
	var bf, ag, bg, bh, k, ah, bi, bj, bk, bl, bm, bn, bo, E, bp, q int32
	var bq, ai, aj, ak, al, am, F, r, br, an, bs, bt, G, bu, s, ao int32
	var bv, bw, ap, bx, aq, by, ar, as, at, bz, bA, bB, bC, bD, bE, au int32
	var bF, bG, bH, t, bI, H, bJ, e, av, bK, bL, g, bM, bN, I, bO int32
	var bP, bQ, bR, bS, u, bT, bU, bV, J, aw, ax, bW, bX, bY, bZ, b0 int32
	var b1, b2, K, b3, b4, L, ay, b5, v, w, N, b6, az, b7, b8, f int32
	var b9, O, ca, cb, cc, aA, cd, ce, aB, aC, aD, cf, cg, ch, ci, cj int32
	var ck, x, cl, cm, cn, aE, aF, co, P, cp, y, cq, Q, cr, cs, ct int32
	var cu, cv, R, cw, cx, cy, d, aG, aH, cz, cA, cB, cC, cD, cE, cF int32
	var S, cG, aI, l, cH, cI, T, z, cJ, aJ, cK, cL, U, cM, cN, A int32
	var cO, cP, aK, cQ, aL, cR, aM, aN, aO, cS, cT, cU, cV, cW, cX, V int32
	var cY, cZ, c0, aP, c1, W, c2, B, c3, c4, c5, X, c6, i, C, c7 int32
	var aQ, c8, c9, aR, da, n, o, p, db, dc, dd, de, df, dg, aS, dh int32
	var di, dj int32
	var dk, aT, dl, Y float64
	Z = 0
	aU = m.G1
	if aU == 2 {
		goto l
	}
	c = l0
	ab = Z
m:
	a1 = m.G1
	if a1 == 2 {
		goto n
	}
	h = Z
o:
	a8 = m.G1
	if a8 != 0 {
		goto p
	}
	j = c & 1
q:
	a9 = m.G1
	if j|a9 == 0 {
		goto r
	}
	D = j
s:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(h == ae) != 0 {
		goto t
	}
	H = c
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	e = H
	av = D
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	g = av
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
A:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	P = e
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	y = P
E:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	W = y
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	B = W
I:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	X = B
K:
	c6 = m.G1
	if c6 == 0 {
		goto L
	}
	i = X
	C = g
e:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	aR = i
N:
	da = m.G1
	if da == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c = aZ
	ab = a0
	goto m
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = p
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = o
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	m.StepsLeft = b
	return 0
n:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h = a7
	goto o
p:
	j = ab
	goto q
r:
	if c == 0 {
		i = c
		C = j
		goto e
	}
	if c&2 != 0 {
		i = c
		C = j
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(ac&31 != 10)
	if ac&31 != 10 {
		e = c
		av = ad
		goto w
	}
	D = ad
	goto s
t:
	af = 0
	bb = m.G1
	if bb == 2 {
		goto P
	}
	k = c
	ah = af
Q:
	bi = m.G1
	if bi == 2 {
		goto R
	}
	E = af
S:
	bp = m.G1
	if bp != 0 {
		goto T
	}
	q = base.B2i32(k&1 == 0)
U:
	bq = m.G1
	if bq == 0 {
		goto V
	}
	F = k
	r = q
W:
	br = m.G1
	an = 0
	if base.B2i32(br == an)|base.B2i32(E == an) != 0 {
		goto X
	}
	G = F
Y:
	bu = m.G1
	if bu == 0 {
		goto Z
	}
	s = G
	ao = r
aa:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
	aq = s
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = m.G1
	if bI == 1 {
		n = c
		o = D
		p = 0
		goto a
	}
	H = t
	goto u
P:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	k = bg
	ah = bh
	goto Q
f:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = at
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	t = 0
	goto b
R:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	E = bo
	goto S
T:
	q = ah
	goto U
V:
	if q != 0 {
		s = k
		ao = q
		goto aa
	}
	ai = 0
	aj = k >> 1
	ak = ai - aj
	al = base.B2i32(aj == -1073741824)
	if al != ai {
		F = al
		r = ak
		goto W
	}
	am = 1
	t = ak<<(uint(am)%32) | am
	goto b
X:
	m.StepsLeft = b - 1
	bs = Fn4195(m, r)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ar = F
		as = r
		at = 0
		goto f
	}
	G = bs
	goto Y
Z:
	t = G
	goto b
ab:
	m.StepsLeft = b - 1
	bw = Fn4246(m, s)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bx = m.G1
	if bx == ap {
		ar = s
		as = ao
		at = ap
		goto f
	}
	aq = bw
	goto ac
ad:
	t = aq
	goto b
v:
	m.StepsLeft = b
	return H
x:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	g = bL&31 - 4
	goto y
z:
	switch g {
	case 0:
	default:
		i = e
		C = g
		goto e
	case 10:
		B = e
		goto I
	case 11:
		y = e
		goto E
	}
	goto A
B:
	I = 0
	bO = m.G1
	if bO == 2 {
		goto ae
	}
	J = e
	aw = I
	ax = I
	aT = float64(0)
af:
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	K = I
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	v = J
	w = aw
	N = ax
	Y = aT
aj:
	b6 = m.G1
	az = 0
	if base.B2i32(b6 == az)|base.B2i32(K == az) != 0 {
		goto ak
	}
	f = v
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	O = w
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
ap:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(K == 1) != 0 {
		goto aq
	}
c:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = 1
	co = m.G1
	if co == aF {
		n = e
		o = g
		p = aF
		goto a
	}
	P = aE
	goto C
ae:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	dk = *(*float64)(unsafe.Add(a, uint32(u)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	J = bT
	aw = bU
	ax = bV
	aT = dk
	goto af
h:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aD
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(x)+12)) = Y
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	aE = 0
	goto g
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	K = b2
	goto ah
ai:
	b4 = m.G0
	L = b4 - 16
	m.G0 = L
	dl = *(*float64)(unsafe.Add(a, uint32(J+12)))
	m.StepsLeft = b - 1
	ay = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ay
	b5 = *(*int32)(unsafe.Add(a, _consts[55]))
	v = ay
	w = b5
	N = L
	Y = dl
	goto aj
ak:
	m.StepsLeft = b - 1
	b7 = Fn5601(m, v, w, 4, 20)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aB = v
		aC = w
		aD = 0
		goto h
	}
	f = b7
	goto al
am:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = base.F64_neg(Y)
	O = base.B2i32(f == 0)
	goto an
ao:
	if O != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cb&8 != 0 {
		goto c
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10560(m, f)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cd = m.G1
	if cd == aA {
		aB = f
		aC = O
		aD = aA
		goto h
	}
	goto c
ar:
	m.G0 = N + 16
	aE = f
	goto g
D:
	m.StepsLeft = b
	return P
F:
	Q = 0
	cr = m.G1
	if cr == 2 {
		goto as
	}
	d = y
	aG = Q
	aH = Q
at:
	cz = m.G1
	if cz == 2 {
		goto au
	}
	S = Q
av:
	cG = m.G1
	if cG == 0 {
		goto aw
	}
	T = aG
	z = aH
ax:
	cJ = m.G1
	aJ = 0
	if base.B2i32(cJ == aJ)|base.B2i32(S == aJ) != 0 {
		goto ay
	}
	U = z
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
	A = d
aB:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(S == 1) != 0 {
		goto aC
	}
	aL = A
aD:
	cR = m.G1
	if cR == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c1 = m.G1
	if c1 == 1 {
		n = y
		o = g
		p = 2
		goto a
	}
	W = aP
	goto G
as:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	cx = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d = cw
	aG = cy
	aH = cx
	goto at
j:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aO
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aN
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	aP = 0
	goto i
au:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	S = cF
	goto av
aw:
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	l = d + 4
d:
	cH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	T = cI
	z = cH
	goto ax
k:
	switch d {
	case 0:
		l = 28506244
		goto d
	default:
	case 2:
		goto aF
	case 6:
		goto aG
	}
	if d&1 != 0 {
		goto aH
	}
	aI = 28507740
aI:
	l = aI
	goto d
aG:
	l = 28506240
	goto d
aF:
	l = 28506236
	goto d
aH:
	aI = 28506172
	goto aI
ay:
	m.StepsLeft = b - 1
	cK = Fn7444(m, z)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aM = d
		aN = z
		aO = 0
		goto j
	}
	U = cK
	goto az
aA:
	cN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	A = cN
	goto aB
aC:
	m.StepsLeft = b - 1
	cP = Fn8617(m, T, U, A)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cQ = m.G1
	if cQ == aK {
		aM = A
		aN = U
		aO = aK
		goto j
	}
	aL = cP
	goto aD
aE:
	aP = aL
	goto i
H:
	m.StepsLeft = b
	return W
J:
	m.StepsLeft = b - 1
	c4 = Fn4473(m, B)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		n = B
		o = g
		p = 3
		goto a
	}
	X = c4
	goto K
L:
	m.StepsLeft = b
	return X
M:
	aQ = 0
	m.StepsLeft = b - 1
	c8 = Fn10834(m, i, 133, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		n = i
		o = C
		p = 4
		goto a
	}
	aR = c8
	goto N
O:
	m.StepsLeft = b
	return aR
}
func Fn4576(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bR, bS, bT, bU, bV, s, bW, bX, bY, bZ, b0, b1, b2, e, c int32
	var ao, aR, aS, H, ap, b3, b4, b5, b6, b7, b8, b9, g, ca, cb, aT int32
	var cc, I, d, cd, J, ce, aU, B, cf, cg, ch, ci, cj, K, ck, cl int32
	var cm, cn, L, aV, aW, aX, co, cp, cq, cr, cs, ct, cu, aY, cv, cw int32
	var aq, aZ, a0, a1, a2, a3, cx, N, cy, a4, O, a5, P, cz, a6, cA int32
	var a7, a8, a9, ba, bb, cB, ar, as, cC, bc, at, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, Q, cL, cM, cN, cO, bd, cP, be, bf, R, au, x, cQ int32
	var S, bg, T, U, av, cR, cS, bh, cT, aw, cU, cV, bi, bj, ax, y int32
	var V, cW, bk, W, cX, X, cY, Y, Z, cZ, c0, c1, ay, c2, bl, bm int32
	var bn, bo, az, aA, h, c3, C, z, c4, c5, c6, aa, c7, ab, c8, bp int32
	var ac, c9, aB, A, bq, br, bs, bt, aC, bu, bv, bw, aD, bx, by, da int32
	var D, aE, db, aF, aG, bz, E, aH, ad, ae, dc, dd, de, t, df, bA int32
	var bB, bC, bD, bE, aI, aJ, dg, af, bF, dh, bG, di, bH, bI, aK, ag int32
	var aL, dj, dk, dl, bJ, F, f, u, q, dm, dn, r, do, bK, dp, dq int32
	var aM, dr, bL, ds, G, dt, du, ah, dv, dw, dx, aN, dy, dz, ai, aj int32
	var dA, dB, dC, ak, bM, dD, bN, al, am, dE, aO, dF, dG, bO, aP, an int32
	var dH, dI, dJ, bP, bQ, dK, dL, aQ, dM, dN, dO, i, j, k, l, n int32
	var o, p, dP, dQ, dR, dS, dT, dU, v, dV, dW, dX int32
	w = 0
	bR = m.G1
	if bR == 2 {
		goto l
	}
	e = l0
	c = l1
	ao = w
	aR = w
	aS = w
	H = w
	ap = w
m:
	b3 = m.G1
	if b3 == 2 {
		goto n
	}
	g = w
o:
	ca = m.G1
	if ca == 0 {
		goto p
	}
	I = aR
	d = aS
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	J = I
s:
	ce = m.G1
	aU = 0
	if base.B2i32(ce == aU)|base.B2i32(g == aU) != 0 {
		goto t
	}
u:
	bd = J
v:
	cP = m.G1
	if cP == 0 {
		goto w
	}
	R = ao
	au = bd
	x = ap
x:
	cQ = m.G1
	if cQ == 0 {
		goto y
	}
	T = R
	U = au
	av = H
z:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	aw = T
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	bj = U
D:
	ax = aw
	y = bj
	V = av
e:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	W = ax
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	Y = W
	Z = V
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	ay = Y
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	bn = Z
	bo = x
L:
	az = ay
	aA = bn
	h = bo
f:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	C = az
	z = aA
N:
	c4 = m.G1
	if c4 == 0 {
		goto O
	}
	aH = C
	ad = y
	ae = z
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	t = ad
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	bB = c
	bC = aH
T:
	bD = bB
	bE = bC
	aI = t
	aJ = ae
U:
	dg = m.G1
	if dg == 0 {
		goto V
	}
	aK = bD
	ag = bE
	aL = aI
W:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
	bJ = ag
Y:
	F = aK
	f = bJ
	u = aL
	q = aJ
b:
	dm = m.G1
	if dm == 0 {
		goto Z
	}
	G = F
aa:
	dt = m.G1
	if dt == 0 {
		goto ab
	}
	ah = e
ac:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
ae:
	dx = m.G1
	if dx == 0 {
		goto af
	}
	aN = ah
ag:
	dy = m.G1
	if dy == 0 {
		goto ah
	}
	ai = aN
	aj = G
ai:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	ak = ai
	bM = aj
am:
	dD = m.G1
	if dD == 0 {
		goto an
	}
	al = bM
	am = u
ao:
	dE = m.G1
	if dE == 0 {
		goto ap
	}
	aP = al
	an = am
aq:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
as:
	dJ = m.G1
	if dJ == 0 {
		goto at
	}
	bP = aP
	bQ = an
au:
	dK = m.G1
	if dK == 0 {
		goto av
	}
	aQ = ak
aw:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 8) != 0 {
		goto ax
	}
ay:
	dO = m.G1
	if dO == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 28
	bV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = bW
	c = b2
	ao = bX
	aR = bY
	aS = bZ
	H = b0
	ap = b1
	goto m
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = p
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 28
	m.StepsLeft = b
	return 0
n:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	g = b9
	goto o
p:
	cb = m.G0
	aT = cb - 32
	m.G0 = aT
	cc = *(*int32)(unsafe.Add(a, _consts[53]))
	I = cc
	d = aT
	goto q
r:
	if I != 0 {
		bd = I
		goto v
	}
	J = d + 24
	goto s
t:
	B = 0
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	L = J
	aV = B
	aW = B
	aX = B
aB:
	co = m.G1
	if co == 2 {
		goto aC
	}
	aY = B
aD:
	cv = m.G1
	if cv == 0 {
		goto aE
	}
	a4 = B
	O = aV
	a5 = aW
	P = aX
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
	as = a5
aH:
	cC = m.G1
	bc = 0
	if base.B2i32(cC == bc)|base.B2i32(aY == bc) != 0 {
		goto aI
	}
g:
	cE = m.G1
	if cE == 0 {
		goto aJ
	}
h:
	cO = m.G1
	if cO == 1 {
		i = e
		j = c
		k = ao
		l = J
		n = H
		o = ap
		p = 0
		goto a
	}
	goto u
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	cl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = ck
	aV = cn
	aW = cl
	aX = cm
	goto aB
aK:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = at
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	goto h
aC:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aY = cu
	goto aD
aE:
	cw = m.G0
	aq = cw - 16
	m.G0 = aq
	aZ = *(*int32)(unsafe.Add(a, _consts[54]))
	a0 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a0 != 0 {
		N = a0
		goto i
	}
	m.StepsLeft = b - 1
	a1 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if a3 == a2 {
		N = a2
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	N = cx
i:
	cy = *(*int32)(unsafe.Add(a, uint32(aZ+44)))
	a4 = base.B2i32(N != cy)
	O = aq
	a5 = N
	P = aZ
	goto aF
aG:
	if a4 == 0 {
		goto aL
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a8 != 0 {
		ar = a8
		goto j
	}
	m.StepsLeft = b - 1
	a9 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a9
	ba = 0
	bb = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	if bb == ba {
		ar = ba
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ar = cB
j:
	as = ar
	goto aH
aL:
	a6 = P + 48
	cA = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = cA + 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	goto g
aI:
	at = 0
	m.StepsLeft = b - 1
	Fn11437(m, as, P, at, at, L)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aK
	}
	goto g
aJ:
	m.G0 = O + 16
	goto h
w:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = be
	bf = -1
	R = base.B2i32(c == be)
	au = bf
	x = bf
	goto x
y:
	if R != 0 {
		ax = R
		y = au
		V = H
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[58]))
	bg = base.B2i32(S == 0)
	if S == 0 {
		ax = S
		y = -1
		V = bg
		goto e
	}
	T = S
	U = d + 28
	av = bg
	goto z
A:
	m.StepsLeft = b - 1
	cS = Fn9383(m, T, c, U)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cT = m.G1
	if cT == bh {
		i = e
		j = c
		k = T
		l = U
		n = av
		o = x
		p = bh
		goto a
	}
	aw = cS
	goto B
C:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw != 0 {
		goto aM
	}
	bi = -1
aN:
	bj = bi
	goto D
aM:
	bi = cV
	goto aN
E:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bk
	W = base.B2i32(e == bk)
	goto F
G:
	if W != 0 {
		az = W
		aA = V
		h = x
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[58]))
	cY = base.B2i32(X == 0)
	if X == 0 {
		az = X
		aA = cY
		h = x
		goto f
	}
	Y = X
	Z = d + 28
	goto H
I:
	m.StepsLeft = b - 1
	c0 = Fn9383(m, Y, e, Z)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = e
		j = c
		k = Y
		l = y
		n = Z
		o = x
		p = 2
		goto a
	}
	ay = c0
	goto J
K:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ay != 0 {
		goto aO
	}
	bm = -1
aP:
	bn = bl
	bo = bm
	goto L
aO:
	bm = bl
	goto aP
M:
	C = -1
	z = base.B2i32(0 <= y)
	goto N
O:
	if z != 0 {
		bD = c
		bE = C
		aI = y
		aJ = z
		goto U
	}
	c5 = base.B2i32(c == 0)
	if c == 0 {
		F = c
		f = C
		u = c5
		q = z
		goto b
	}
	if c&3 == 0 {
		A = c
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c6 == 0 {
		goto aQ
	}
	aa = c + 1
	if aa&3 == 0 {
		A = aa
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if c7 == 0 {
		D = aa
		goto d
	}
	ab = c + 2
	if ab&3 == 0 {
		A = ab
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c8 == 0 {
		D = ab
		goto d
	}
	bp = 3
	ac = c + bp
	if ac&bp == 0 {
		A = ac
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c9 == 0 {
		D = ac
		goto d
	}
	aB = c + 4
	if aB&3 != 0 {
		D = aB
		goto d
	}
	A = aB
c:
	bq = A - 5
	br = A - 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 4
	bt = bq + bs
	aC = br + bs
	bu = *(*int32)(unsafe.Add(a, uint32(aC)))
	bv = -2139062144
	if (16843008-bu|bu)&bv == bv {
		bq = bt
		br = aC
		goto aR
	}
	bw = bt
	aD = aC
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	by = bw + bx
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if da != 0 {
		bw = by
		aD = aD + bx
		goto aS
	}
	D = by
d:
	aE = D - c
aT:
	db = base.B2i32(63 < uint32(aE))
	if 63 < uint32(aE) {
		F = c
		f = C
		u = db
		q = z
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[56]))
	aG = aF + 1
	bz = base.B2i32(256 < aG)
	if 256 < aG {
		goto aU
	}
	E = aG
aV:
	if E < 0 {
		F = c
		f = E
		u = aF
		q = bz
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = E
	aH = E
	ad = aF
	ae = bz
	goto P
aQ:
	aE = 0
	goto aT
aU:
	E = -2
	goto aV
Q:
	m.StepsLeft = b - 1
	dd = Fn4570(m, 28494652, ad, c, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		i = e
		j = c
		k = aH
		l = ad
		n = ae
		o = h
		p = 3
		goto a
	}
	t = dd
	goto R
S:
	bA = base.B2i32(t < 0)
	if t < 0 {
		F = bA
		f = t
		u = t
		q = ae
		goto b
	}
	bB = bA
	bC = t
	goto T
V:
	af = aI & 16777215
	bF = *(*int32)(unsafe.Add(a, _consts[56]))
	dh = base.B2i32(bF <= af)
	if bF <= af {
		goto aW
	}
	bG = af << 4
	di = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[57])))
	bH = bG + 28494660
	bI = di
aX:
	aK = bH
	ag = bI
	aL = af
	goto W
aW:
	bH = dh
	bI = 0
	goto aX
X:
	m.StepsLeft = b - 1
	dk = Fn4577(m, 28494652, e, ag, h)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = e
		j = aK
		k = ag
		l = aL
		n = aJ
		o = h
		p = 4
		goto a
	}
	bJ = dk
	goto Y
Z:
	dn = *(*int32)(unsafe.Add(a, _consts[53]))
	if dn == 0 {
		goto aY
	}
aZ:
	G = f + 3
	goto aa
aY:
	r = *(*int32)(unsafe.Add(a, _consts[54]))
	do = *(*int32)(unsafe.Add(a, uint32(r+184)))
	bK = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if do != bK {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(r+188)))
	dq = *(*int32)(unsafe.Add(a, uint32(r+48)))
	if dp != dq {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10052(m, r, bK)
	a = m.M
	b = m.StepsLeft
k:
	aM = r + 48
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	bL = dr - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bL
	*(*int32)(unsafe.Add(a, uint32(d+24))) = bL
	ds = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ds == 0 {
		goto a0
	}
a1:
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(r+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, r+40)
	a = m.M
	b = m.StepsLeft
	goto a1
ab:
	switch G {
	case 0:
		aN = e
		goto ag
	case 1:
	default:
		ak = e
		bM = G
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 256
	du = *(*int32)(unsafe.Add(a, _consts[59]))
	ah = du
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5036(m, ah, 25360291, d)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = ah
		j = G
		k = f
		l = u
		n = q
		o = h
		p = 5
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN
	dz = *(*int32)(unsafe.Add(a, _consts[15]))
	ai = d + 16
	aj = dz
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, aj, 25289522, ai)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		i = ai
		j = aj
		k = f
		l = u
		n = q
		o = h
		p = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bN = 0
	al = base.B2i32(f < bN)
	am = bN
	goto ao
ap:
	if al != 0 {
		bP = al
		bQ = am
		goto au
	}
	aO = f & 16777215
	dF = *(*int32)(unsafe.Add(a, _consts[56]))
	if aO < dF {
		goto a2
	}
	bO = am
a3:
	aP = aO
	an = bO
	goto aq
a2:
	dG = *(*int32)(unsafe.Add(a, uint32(aO<<4)+uint32(_consts[57])))
	bO = dG
	goto a3
ar:
	m.StepsLeft = b - 1
	Fn4571(m, ak, an)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = ak
		j = aP
		k = f
		l = an
		n = q
		o = h
		p = 7
		goto a
	}
	goto as
at:
	m.G0 = d + 32
	m.StepsLeft = b
	return f
av:
	dL = *(*int32)(unsafe.Add(a, _consts[15]))
	aQ = dL
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5036(m, aQ, 25251716, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = aQ
		j = bP
		k = f
		l = bQ
		n = q
		o = h
		p = 8
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ek, el, em, en, eo, d, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, A, B, h, az, cf, N, C, D, E, F, G, H, eB int32
	var eC, eD, eE, eF, eG, eH, i, eI, aA, eJ, eK, cg, a8, ch, eL, eM int32
	var aB, eN, eO, a9, ci, eP, cj, eQ, eR, aC, ck, cl, cm, eS, cn, co int32
	var aD, ba, eT, cp, cq, eU, eV, eW, eX, eY, O, eZ, e0, e1, e2, e3 int32
	var e4, aE, bb, bc, bd, be, cr, e5, e6, e7, e8, e9, fa, fb, cs, fc int32
	var fd, bf, fe, ct, ff, fg, cu, fh, fi, fj, fk, fl, fm, fn, P, fo int32
	var fp, fq, cv, fr, bg, fs, bh, cw, ae, ft, aF, af, fu, ag, fv, ah int32
	var ai, fw, fx, fy, cx, fz, cy, aj, fA, fB, ak, Q, R, fC, S, fD int32
	var fE, fF, fG, fH, al, fI, fJ, fK, fL, fM, cz, cA, cB, bi, aG, fN int32
	var fO, fP, fQ, fR, fS, fT, aH, fU, fV, cC, fW, fX, am, aI, aJ, fY int32
	var cD, fZ, cE, f0, f1, bj, f2, aK, f3, cF, aL, f4, f5, cG, f6, an int32
	var f7, cH, cI, bk, bl, f8, f9, ga, cJ, gb, cK, gc, bm, bn, bo, bp int32
	var gd, ge, gf, gg, gh, gi, ao, gj, gk, gl, cL, gm, c, gn, cM, bq int32
	var gp, aM, gq, gr, gs, gt, gu, T, gv, gw, gx, gy, gz, gA, br, aN int32
	var bs, ap, bt, cN, gB, gC, gD, gE, gF, gG, gH, bu, gI, gJ, I, bv int32
	var aO, bw, aq, gK, cO, bx, gL, cP, cQ, gM, gN, by, gO, cR, bz, bA int32
	var gP, gQ, cS, gR, cT, gS, cU, cV, cW, cX, gT, gU, gV, gW, gX, gY int32
	var U, gZ, g0, g1, cY, g2, cZ, g3, c0, c1, c2, c3, c4, g4, c5, aP int32
	var c6, c7, V, W, X, Y, bB, aQ, c8, J, bC, c9, da, g5, db, dc int32
	var aR, g6, bD, dd, aS, de, df, dg, K, dh, Z, di, L, dj, dk, g7 int32
	var g8, g9, dl, bE, dm, dn, ha, bF, aT, g, k, l, hb, do, hc, aa int32
	var hd, he, hf, hg, hh, aU, hi, hj, hk, hl, bG, dp, dq, dr, hm, hn int32
	var ho, hp, hq, hr, hs, bH, ht, hu, ds, aV, bI, hv, dt, du, dv, ab int32
	var ac, dw, bJ, aW, dx, hw, dy, hx, bK, dz, aX, ar, bL, bM, as, at int32
	var bN, bO, hy, dA, dB, hz, hA, aY, dC, hB, bP, hC, aZ, a0, hD, hE int32
	var dD, hF, dE, dF, dG, hG, hH, hI, hJ, hK, hL, a1, hM, hN, hO, dH int32
	var hP, bQ, hQ, bR, hR, a2, hS, hT, dI, hU, a3, hV, hW, hX, bS, hY int32
	var bT, hZ, j, h0, h1, h2, h3, h4, au, h5, h6, h7, h8, h9, bU, bV int32
	var dJ, dK, dL, ia, ib, ic, id, ie, ig, ih, bW, ii, ij, dM, bX, bY int32
	var ik, dN, dO, dP, dQ, ad, bZ, b0, b1, dR, il, dS, im, b2, dT, a4 int32
	var b3, b4, av, b5, in, dU, dV, io, ip, a5, iq, aw, ir, dW, is, dX int32
	var it, dY, dZ, iu, iv, iw, ix, iy, iz, ax, iA, iB, iC, d0, iD, d1 int32
	var ay, iE, d2, b6, b7, d3, iF, a6, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, iG, ef, iH, iI, iJ, iK, iL, b8, iM, iN, iO, a7, b9 int32
	var ca, iP, iQ, iR, iS, iT, iU, iV, cb, iW, eg, iX, iY, cc, iZ, eh int32
	var i0, i1, ei, ej, i2, i3, i4, i5, i6, i7, cd, i8, i9, ja, jb, jc int32
	var ce, jd, n, o, p, q, r, s, t, u, v, w, x, y, z, je int32
	var jf, jg, jh, ji, jj, e, jk, jl, jm int32
	f = 0
	ek = m.G1
	if ek == 2 {
		goto r
	}
	A = l0
	B = l1
	h = l2
	az = f
	cf = f
	N = f
	C = f
	D = f
	E = f
	F = f
	G = f
	H = f
s:
	eB = m.G1
	if eB == 2 {
		goto t
	}
	i = f
u:
	eI = m.G1
	if eI != 0 {
		goto v
	}
	aA = base.B2i32(2 <= uint32(A))
w:
	eJ = m.G1
	if eJ == 0 {
		goto x
	}
	aB = aA
y:
	eN = m.G1
	if eN == 0 {
		goto z
	}
	aD = az
	ba = aB
A:
	eT = m.G1
	cp = 0
	if base.B2i32(eT == cp)|base.B2i32(i == cp) != 0 {
		goto B
	}
	bg = A
C:
	fs = m.G1
	if fs == 0 {
		ce = bg
		goto f
	}
	bh = bg
	cw = aD
	ae = ba
D:
	ft = m.G1
	if ft == 0 {
		goto E
	}
	aF = bh
	af = cw
F:
	fu = m.G1
	if fu == 0 {
		goto G
	}
	ah = aF
	ai = B
H:
	fw = m.G1
	if fw|ai == 0 {
		aj = ah >> 1
		goto I
	}
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	cy = af
K:
	aj = cy
I:
	fA = m.G1
	if fA == 0 {
		goto L
	}
	ak = ah
	Q = ai
	R = aj
d:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
	c = N
N:
	gn = m.G1
	if gn == 0 {
		goto O
	}
	bq = ak
P:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
	cZ = bq
R:
	g3 = m.G1
	if g3 == 0 {
		goto S
	}
	c6 = cZ
	c7 = Q
	V = C
	W = D
	X = E
	Y = F
T:
	bB = c6
	aQ = c7
	c8 = h
	J = R
	bC = ae
	c9 = G
	da = H
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = m.G1
	if g5 == 0 {
		goto U
	}
	de = bB
	df = aQ
	dg = J
	K = bC
V:
	dh = de
	Z = df
	di = c8
	L = dg
	dj = c9
	dk = da
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = m.G1
	if g7 == 0 {
		goto X
	}
	aT = dh
	g = di
	k = dj
	l = dk
Y:
	hb = m.G1
	do = 0
	if l&base.B2i32(hb == do) == do {
		goto Z
	}
	bR = aT
aa:
	hR = m.G1
	if hR != 0 {
		goto ab
	}
	a2 = base.B2i32(bR != 1)
ac:
	hS = m.G1
	if hS == 0 {
		goto ad
	}
	a3 = a2
ae:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(i == 5) != 0 {
		goto af
	}
	bS = a3
ag:
	hY = m.G1
	if hY == 0 {
		ay = bS
		goto h
	}
	bT = bS
ah:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(i == 6) != 0 {
		goto ai
	}
	d1 = bT
aj:
	ay = d1
h:
	iE = m.G1
	if iE == 0 {
		goto ak
	}
	b7 = Z
	d3 = L
al:
	iF = m.G1
	if iF == 0 {
		goto am
	}
	a6 = ay
	d4 = b7
	d5 = g
	d6 = d3
	d7 = K
	d8 = c
	d9 = V
	ea = W
	eb = X
	ec = Y
	ed = k
	ee = l
an:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(i == 7) != 0 {
		goto ao
	}
ap:
	jc = m.G1
	if jc == 0 {
		goto aq
	}
	ce = a6
f:
	jd = m.G1
	if jd == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 48
	eo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	es = *(*int32)(unsafe.Add(a, uint32(d)+16))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = ep
	B = eA
	h = eq
	az = er
	cf = es
	N = et
	C = eu
	D = ev
	E = ew
	F = ex
	G = ey
	H = ez
	goto s
a:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = z
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = y
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 48
	m.StepsLeft = b
	return 0
t:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	i = eH
	goto u
v:
	aA = cf
	goto w
x:
	if aA != 0 {
		a6 = A
		d4 = B
		d5 = h
		d6 = az
		d7 = aA
		d8 = N
		d9 = C
		ea = D
		eb = E
		ec = F
		ed = G
		ee = H
		goto an
	}
	eK = m.G0
	cg = 16
	a8 = eK - cg
	m.G0 = a8
	m.StepsLeft = b - 1
	ch = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ch
	eL = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	m.StepsLeft = b - 1
	eM = Fn10781(m, eL)
	a = m.M
	b = m.StepsLeft
	m.G0 = a8 + cg
	aB = base.B2i32(eM != 0)
	goto y
z:
	if aB != 0 {
		bh = A
		cw = az
		ae = aB
		goto D
	}
	eO = m.G0
	a9 = eO - 16
	m.G0 = a9
	m.StepsLeft = b - 1
	ci = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ci
	eP = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	m.StepsLeft = b - 1
	cj = Fn10805(m, eP)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto as
	}
	aC = 0
at:
	m.G0 = a9 + 16
	ck = 0
	cl = base.B2i32(aC&1 == ck)
	if cl == ck {
		goto au
	}
	m.StepsLeft = b - 1
	eS = Fn9954(m, aC)
	a = m.M
	b = m.StepsLeft
	cn = cl
	co = eS
av:
	aD = co
	ba = cn
	goto A
as:
	eQ = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+32)))
	aC = eR
	goto at
au:
	cm = aC << 8
	cn = cm
	co = cm | 14
	goto av
B:
	cq = 0
	eU = m.G1
	if eU == 2 {
		goto aw
	}
	aE = h
	bb = aD
	bc = A
	bd = B
	be = 2304
	cr = cq
ax:
	e5 = m.G1
	if e5 == 2 {
		goto ay
	}
	cs = cq
az:
	fc = m.G1
	if fc == 0 {
		goto aA
	}
	bf = cr
aB:
	fe = m.G1
	ct = 0
	if base.B2i32(fe == ct)|base.B2i32(cs == ct) != 0 {
		goto aC
	}
	cu = aE
aD:
	fh = m.G1
	if fh == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fr = m.G1
	if fr == 1 {
		n = A
		o = B
		p = h
		q = aD
		r = ba
		s = N
		t = C
		u = D
		v = E
		w = F
		x = G
		y = H
		z = 0
		goto a
	}
	bg = cv
	goto C
aw:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 24
	eY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	e0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	aE = eZ
	bb = e0
	bc = e1
	bd = e2
	be = e3
	cr = e4
	goto ax
aF:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bf
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	cv = 0
	goto i
ay:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cs = fb
	goto az
aA:
	m.StepsLeft = b - 1
	fd = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	bf = fd
	goto aB
aC:
	m.StepsLeft = b - 1
	ff = Fn4870(m, aE, bb, bc, bd, be, bf)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto aF
	}
	cu = ff
	goto aD
aE:
	cv = cu
	goto i
E:
	aF = base.B2i32(bh == 0)
	af = -1
	goto F
G:
	if aF != 0 {
		ak = aF
		Q = B
		R = af
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	fv = base.B2i32(ag == 2)
	if ag == 2 {
		ak = ag
		Q = fv
		R = af
		goto d
	}
	ah = ag
	ai = base.B2i32(ag&1 == 0)
	goto H
J:
	m.StepsLeft = b - 1
	fy = Fn7407(m, ah)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fz = m.G1
	if fz == cx {
		n = ah
		o = ai
		p = h
		q = af
		r = ae
		s = N
		t = C
		u = D
		v = E
		w = F
		x = G
		y = H
		z = cx
		goto a
	}
	cy = fy
	goto K
L:
	fB = base.B2i32(0 < aj)
	if 0 < aj {
		ak = fB
		Q = ai
		R = aj
		goto d
	}
	m.StepsLeft = b
	return 2
M:
	S = 0
	fD = m.G1
	if fD == 2 {
		goto aG
	}
	cz = S
	cA = S
	cB = S
	bi = S
	aG = S
aH:
	fN = m.G1
	if fN == 2 {
		goto aI
	}
	aH = S
aJ:
	fU = m.G1
	if fU == 0 {
		goto aK
	}
	am = cz
	aI = cA
	aJ = cB
aL:
	fY = m.G1
	if aI != 0 {
		goto aM
	}
	cD = 1
aN:
	if cD != 0 {
		goto aO
	}
	aK = am
aP:
	f3 = m.G1
	if f3 == 0 {
		goto aQ
	}
	aL = aI
aR:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(aH == 1) != 0 {
		goto aS
	}
	an = aK
aT:
	f7 = m.G1
	if f7 == 0 {
		goto aU
	}
	bk = aL
	bl = aG
aV:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(aH == 2) != 0 {
		goto aW
	}
	cJ = bi
aX:
	gb = m.G1
	if gb == 0 {
		goto aY
	}
aZ:
	cK = an
a0:
	gc = m.G1
	if gc == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gm = m.G1
	if gm == 1 {
		n = ak
		o = Q
		p = h
		q = R
		r = ae
		s = N
		t = C
		u = D
		v = E
		w = F
		x = G
		y = H
		z = 2
		goto a
	}
	c = cL
	goto N
aG:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 20
	fH = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(al)))
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(al)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(al)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cz = fI
	cA = fM
	cB = fJ
	bi = fL
	aG = fK
	goto aH
e:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bp
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bm
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bi
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 20
	cL = 0
	goto j
aI:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	aH = fT
	goto aJ
aK:
	fV = m.G0
	cC = fV - 16
	m.G0 = cC
	fW = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	fX = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	am = fW
	aI = base.B2i32(fX == 0)
	aJ = cC
	goto aL
aM:
	cD = fY
	goto aN
aO:
	fZ = m.G1
	cE = 0
	if base.B2i32(fZ == cE)|base.B2i32(aH == cE) != 0 {
		goto a2
	}
	bj = am
a3:
	f2 = m.G1
	if f2 == 0 {
		cK = bj
		goto a0
	}
	aK = bj
	goto aP
a2:
	m.StepsLeft = b - 1
	f0 = Fn5602(m, am, 8199, 24)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		bm = am
		bn = aI
		bo = aG
		bp = 0
		goto e
	}
	bj = f0
	goto a3
aQ:
	m.StepsLeft = b - 1
	cF = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cF
	aL = cF
	goto aR
aS:
	m.StepsLeft = b - 1
	f5 = Fn5601(m, aL, aK, 7, 24)
	a = m.M
	b = m.StepsLeft
	cG = 1
	f6 = m.G1
	if f6 == cG {
		bm = aK
		bn = aL
		bo = aG
		bp = cG
		goto e
	}
	an = f5
	goto aT
aU:
	cH = an + 20
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = an + 12
	*(*int64)(unsafe.Add(a, uint32(cI))) = 0
	bk = cH
	bl = cI
	goto aV
aW:
	m.StepsLeft = b - 1
	f9 = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		bm = an
		bn = bk
		bo = bl
		bp = 2
		goto e
	}
	cJ = f9
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = cJ
	goto aZ
a1:
	m.G0 = aJ + 16
	cL = cK
	goto j
O:
	cM = c + 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	bq = cM
	goto P
Q:
	aM = 0
	gq = m.G1
	if gq == 2 {
		goto a4
	}
	br = h
	aN = 3169
	bs = aM
	ap = 2305
	bt = c
	cN = aM
a5:
	gB = m.G1
	if gB == 2 {
		goto a6
	}
	bu = aM
a7:
	gI = m.G1
	if gI == 0 {
		goto a8
	}
	aO = br
	bw = bs
	aq = cN
a9:
	gK = m.G1
	if aO != 0 {
		goto ba
	}
	cO = 1
bb:
	bx = 0
	gL = m.G1
	if base.B2i32(gL == bx)|base.B2i32(bu == bx) != 0 {
		goto bc
	}
	cP = bx
bd:
	if cP != 0 {
		goto be
	}
	by = bw
bf:
	gO = m.G1
	if gO == 0 {
		goto bg
	}
	bz = aO
	bA = aN
bh:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(bu == 1) != 0 {
		goto bi
	}
	cT = ap
bj:
	gS = m.G1
	if gS == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g2 = m.G1
	if g2 == 1 {
		n = bq
		o = Q
		p = h
		q = R
		r = ae
		s = c
		t = C
		u = D
		v = E
		w = F
		x = G
		y = H
		z = 3
		goto a
	}
	cZ = cY
	goto R
a4:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 24
	gu = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(T)))
	gw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(T)+20))
	br = gv
	aN = gw
	bs = gx
	ap = gy
	bt = gz
	cN = gA
	goto a5
l:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = cX
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = aq
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 24
	cY = 0
	goto k
a6:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	bu = gH
	goto a7
a8:
	gJ = m.G0
	I = gJ - 32
	m.G0 = I
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = br
	aO = base.B2i32(ap == bv)
	bw = bv
	aq = I
	goto a9
ba:
	cO = gK
	goto bb
bc:
	cP = cO
	goto bd
be:
	cQ = 0
	m.StepsLeft = b - 1
	gM = Fn8050(m, ap, bt, cQ, -1)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		cU = aO
		cV = aN
		cW = bw
		cX = cQ
		goto l
	}
	by = gM
	goto bf
bg:
	cR = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = cR
	bz = aq + 8
	bA = cR
	goto bh
bi:
	m.StepsLeft = b - 1
	gQ = Fn11041(m, 5019, bz, by, bA)
	a = m.M
	b = m.StepsLeft
	cS = 1
	gR = m.G1
	if gR == cS {
		cU = bz
		cV = bA
		cW = by
		cX = cS
		goto l
	}
	cT = gQ
	goto bj
bk:
	m.G0 = aq + 32
	cY = cT
	goto k
S:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = 0
	c2 = base.B2i32(c0&8192 == c1)
	if c2 == c1 {
		goto bl
	}
	c4 = c + 12
	g4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = c4
	aP = g4
bm:
	if aP == 0 {
		goto bn
	}
	c6 = c5
	c7 = c2
	V = aP
	W = c + 12
	X = base.B2i32(aP <= 0)
	Y = c + 20
	goto T
bl:
	c3 = int32(uint32(c0) >> 15)
	c5 = c3
	aP = c3 & 127
	goto bm
bn:
	m.StepsLeft = b
	return 2
U:
	db = 0
	dc = base.B2i32(J < db)
	if dc == db {
		goto bo
	}
	bD = dc
	dd = aQ
	aS = -1
bp:
	if X != 0 {
		bB = bD
		aQ = dd
		J = aS
		bC = aS
		goto g
	}
	de = bD
	df = V
	dg = 0
	K = aS
	goto V
bo:
	aR = 2
	g6 = base.B2i32(uint32(J) < uint32(aR))
	if uint32(J) < uint32(aR) {
		ce = aR
		goto f
	}
	bD = aR
	dd = g6
	aS = J - 1
	goto bp
X:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if g8&32 != 0 {
		goto bq
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dl = g9
br:
	bE = *(*int32)(unsafe.Add(a, uint32(dl+L)))
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	dn = dm & 8192
	if dn != 0 {
		goto bs
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bF = ha
bt:
	aT = bF
	g = bE
	k = dn
	l = base.B2i32(bF < 2)
	goto Y
bq:
	dl = W
	goto br
bs:
	bF = int32(uint32(dm)>>15) & 127
	goto bt
Z:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(i == 4) != 0 {
		goto bu
	}
	bQ = aT
bv:
	hQ = m.G1
	if hQ == 0 {
		ay = bQ
		goto h
	}
	bR = bQ
	goto aa
bu:
	aa = 0
	hd = m.G1
	if hd == 2 {
		goto bw
	}
	bG = g
	dp = aa
	dq = aa
	dr = aa
bx:
	hm = m.G1
	if hm == 2 {
		goto by
	}
	bH = aa
bz:
	ht = m.G1
	if ht == 0 {
		goto bA
	}
	ab = bG
	ac = dp
	dw = aa
	bJ = dq
	aW = dr
	dx = aa
bB:
	hw = m.G1
	if hw == 0 {
		goto bC
	}
	bN = ab
	bO = ac
bD:
	hy = m.G1
	dA = 0
	if base.B2i32(hy == dA)|base.B2i32(bH == dA) != 0 {
		goto bE
	}
bF:
	hA = m.G1
	if hA == 0 {
		goto bG
	}
	aY = bN
	dC = bO
bH:
	hB = m.G1
	if hB != 0 {
		goto bI
	}
	bP = aW + 12
bJ:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bH == 1) != 0 {
		goto bK
	}
	dD = aY
bL:
	hF = m.G1
	if hF == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hP = m.G1
	if hP == 1 {
		n = aT
		o = Z
		p = g
		q = L
		r = K
		s = c
		t = V
		u = W
		v = X
		w = Y
		x = k
		y = l
		z = 4
		goto a
	}
	bQ = dH
	goto bv
bw:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 16
	hh = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(aU)))
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bG = hi
	dp = hj
	dq = hl
	dr = hk
	goto bx
n:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = dG
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dE
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = bJ
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 16
	dH = 0
	goto m
by:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	bH = hs
	goto bz
bA:
	hu = m.G0
	ds = 16
	aV = hu - ds
	m.G0 = aV
	bI = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bG
	hv = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	dt = *(*int32)(unsafe.Add(a, uint32(hv+ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = du & 2147418113
	ab = dt
	ac = dv
	dw = base.B2i32(dv == 858980353)
	bJ = bI
	aW = aV
	dx = du
	goto bB
bC:
	if dw != 0 {
		as = ab
		at = ac
		goto b
	}
	if ac == 1145307137 {
		as = ab
		at = ac
		goto b
	}
	if dx&2 == 0 {
		goto bN
	}
	aX = ab
	ar = ac
bO:
	if ar == 858980353 {
		as = aX
		at = ar
		goto b
	}
	bL = base.B2i32(ar == 1145307137)
	if ar == 1145307137 {
		as = aX
		at = bL
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	if bM != 0 {
		aY = bM
		dC = bL
		goto bH
	}
	as = bM
	at = bL
b:
	bN = as
	bO = at
	goto bD
bN:
	dy = ab
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dy-4)))
	bK = hx & -4
	dz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dz&2 == 0 {
		dy = bK
		goto bP
	}
	aX = bK
	ar = dz & 2147418113
	goto bO
bE:
	dB = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, dB)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		dE = bN
		dF = bO
		dG = dB
		goto n
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	bP = dC
	goto bJ
bK:
	aZ = 1
	a0 = 0
	m.StepsLeft = b - 1
	hD = Fn11032(m, bJ, aY, aZ, bP, a0, a0, a0, a0, aZ)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == aZ {
		dE = aY
		dF = bP
		dG = aZ
		goto n
	}
	dD = hD
	goto bL
bM:
	m.G0 = aW + 16
	dH = dD
	goto m
ab:
	a2 = bR
	goto ac
ad:
	if a2 != 0 {
		bT = a2
		goto ah
	}
	if k != 0 {
		goto bQ
	}
	hT = *(*int32)(unsafe.Add(a, uint32(g+20)))
	dI = hT
bR:
	hU = *(*int32)(unsafe.Add(a, uint32(dI)))
	a3 = hU
	goto ae
bQ:
	dI = g + 12
	goto bR
af:
	m.StepsLeft = b - 1
	hW = Fn11033(m, a3)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		n = a3
		o = Z
		p = g
		q = L
		r = K
		s = c
		t = V
		u = W
		v = X
		w = Y
		x = k
		y = l
		z = 5
		goto a
	}
	bS = hW
	goto ag
ai:
	j = 0
	h0 = m.G1
	if h0 == 2 {
		goto bS
	}
	bU = j
	bV = j
	dJ = j
	dK = j
	dL = j
bT:
	ia = m.G1
	if ia == 2 {
		goto bU
	}
	bW = j
bV:
	ii = m.G1
	if ii == 0 {
		goto bW
	}
	dQ = j
	ad = dJ
	bZ = dK
	b0 = j
	b1 = dL
	dR = j
bX:
	il = m.G1
	if il == 0 {
		goto bY
	}
	b5 = ad
bZ:
	in = m.G1
	dU = 0
	if base.B2i32(in == dU)|base.B2i32(bW == dU) != 0 {
		goto b0
	}
b1:
	ip = m.G1
	if ip == 0 {
		goto b2
	}
	a5 = b5
b3:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(bW == 1) != 0 {
		goto b4
	}
	dX = a5
b5:
	it = m.G1
	if it == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iD = m.G1
	if iD == 1 {
		n = bT
		o = Z
		p = g
		q = L
		r = K
		s = c
		t = V
		u = W
		v = X
		w = Y
		x = k
		y = l
		z = 6
		goto a
	}
	d1 = d0
	goto aj
bS:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 20
	h4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(au)))
	h6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bU = h5
	bV = h6
	dJ = h7
	dK = h9
	dL = h8
	goto bT
p:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = dZ
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bU
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bZ
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 20
	d0 = 0
	goto o
bU:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	bW = ih
	goto bV
bW:
	ij = m.G0
	dM = 16
	bX = ij - dM
	m.G0 = bX
	bY = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = bY
	ik = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	dN = *(*int32)(unsafe.Add(a, uint32(ik+dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = dO & 2147418113
	dQ = base.B2i32(dP == 858980353)
	ad = dN
	bZ = bY
	b0 = dP
	b1 = bX
	dR = dO
	goto bX
bY:
	if dQ != 0 {
		av = ad
		goto c
	}
	if b0 == 1145307137 {
		av = ad
		goto c
	}
	if dR&2 == 0 {
		goto b7
	}
	a4 = ad
	b3 = b0
b8:
	if b3 == 858980353 {
		av = a4
		goto c
	}
	if b3 == 1145307137 {
		av = a4
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(a4-4)))
	if b4 != 0 {
		a5 = b4
		goto b3
	}
	av = b4
c:
	b5 = av
	goto bZ
b7:
	dS = ad
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = *(*int32)(unsafe.Add(a, uint32(dS-4)))
	b2 = im & -4
	dT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dT&2 == 0 {
		dS = b2
		goto b9
	}
	a4 = b2
	b3 = dT & 2147418113
	goto b8
b0:
	dV = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, dV)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		dY = b5
		dZ = dV
		goto p
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	aw = 0
	m.StepsLeft = b - 1
	ir = Fn11032(m, bZ, a5, bU, bV, aw, aw, aw, aw, aw)
	a = m.M
	b = m.StepsLeft
	dW = 1
	is = m.G1
	if is == dW {
		dY = a5
		dZ = dW
		goto p
	}
	dX = ir
	goto b5
b6:
	m.G0 = b1 + 16
	d0 = dX
	goto o
ak:
	d2 = L + 4
	b6 = Z - 1
	if b6 != 0 {
		dh = ay
		Z = b6
		di = g
		L = d2
		dj = k
		dk = l
		goto W
	}
	b7 = b6
	d3 = d2
	goto al
am:
	bB = ay
	aQ = b7
	c8 = g
	J = K
	bC = K
	c9 = k
	da = l
	goto g
ao:
	ef = 0
	iH = m.G1
	if iH == 2 {
		goto ca
	}
	a7 = a6
	b9 = ef
	ca = 1
cb:
	iP = m.G1
	if iP == 2 {
		goto cc
	}
	cb = ef
cd:
	iW = m.G1
	eg = 0
	if base.B2i32(iW == eg)|base.B2i32(cb == eg) != 0 {
		goto ce
	}
	cc = a7
cf:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(cb == 1) != 0 {
		goto cg
	}
ch:
	i1 = m.G1
	if i1 == 0 {
		goto ci
	}
cj:
	jb = m.G1
	if jb == 1 {
		n = a6
		o = d4
		p = d5
		q = d6
		r = d7
		s = d8
		t = d9
		u = ea
		v = eb
		w = ec
		x = ed
		y = ee
		z = 7
		goto a
	}
	goto ap
ca:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 12
	iL = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(b8)))
	iN = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	a7 = iM
	b9 = iN
	ca = iO
	goto cb
q:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = ej
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ei
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ca
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 12
	goto cj
cc:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cb = iV
	goto cd
ce:
	m.StepsLeft = b - 1
	iX = Fn10800(m, a7, b9, ca)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		ei = a7
		ej = 0
		goto q
	}
	cc = iX
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn5210(m, cc)
	a = m.M
	b = m.StepsLeft
	eh = 1
	i0 = m.G1
	if i0 == eh {
		ei = cc
		ej = eh
		goto q
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b
	return ce
}
func Fn4757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, cL, cM, cN, cO, cP, y, cQ, cR, cS, cT, cU, cV, cW, K, w int32
	var k, x, bD, t, E, cX, cY, cZ, c0, c1, c2, c3, h, c4, L, c5 int32
	var c6, bE, aK, c7, c8, c9, da, db, aa, dc, dd, de, df, z, ab, bF int32
	var aL, dg, dh, di, dj, dk, dl, dm, aM, dn, do, ac, dp, bG, dq, dr int32
	var u, ds, aN, dt, du, bH, dv, dw, bI, dx, bJ, bK, bL, dy, dz, dA int32
	var dB, dC, dD, ad, dE, dF, dG, aO, dH, F, dI, bM, ae, dJ, G, dK int32
	var dL, dM, dN, dO, af, dP, dQ, dR, dS, aP, bN, bO, bP, dT, dU, dV int32
	var dW, dX, dY, dZ, aQ, d0, d1, bQ, ag, aR, d2, bR, bS, bT, H, I int32
	var bU, aS, ah, bV, d3, bW, d4, aT, bX, ai, N, aU, aV, O, P, aW int32
	var aX, d5, bY, bZ, d6, d7, aj, b0, d8, aY, d9, ak, al, ea, eb, b1 int32
	var ec, b2, b3, b4, ed, ee, ef, eg, eh, ei, am, ej, ek, el, b5, b6 int32
	var em, aZ, en, an, a0, b7, eo, ep, Q, eq, er, es, a1, et, ao, ap int32
	var aq, eu, v, ev, ew, ex, ey, ez, R, eA, eB, eC, eD, eE, a2, a3 int32
	var b8, b9, ca, eF, eG, eH, eI, eJ, eK, eL, a4, eM, eN, cb, a5, a6 int32
	var eO, cc, cd, ce, cf, J, a7, a8, a9, cg, eP, ch, eQ, ba, ci, ar int32
	var bb, bc, S, bd, eR, cj, ck, eS, eT, as, eU, T, eV, cl, eW, cm int32
	var eX, cn, co, eY, eZ, e0, e1, e2, e3, U, e4, e5, e6, cp, e7, cq int32
	var be, c, e, e8, cr, cs, bf, i, V, e9, at, fa, bg, bh, fb, fc int32
	var au, fd, d, fe, bi, ff, fg, fh, W, A, fi, fj, X, fk, B, fl int32
	var fm, ct, fn, fo, bj, av, fp, fq, fr, bk, fs, j, cu, ft, fu, cv int32
	var cw, fv, fw, bl, aw, fx, bm, fy, fz, fA, fB, fC, ax, fD, fE, fF int32
	var fG, Y, ay, bn, bo, fH, fI, fJ, fK, fL, fM, fN, az, fO, cx, fP int32
	var fQ, C, fR, aA, fS, cy, cz, bp, fT, fU, cA, fV, bq, fW, br, fX int32
	var fY, fZ, bs, bt, bu, bv, f0, f1, f2, f3, f4, f5, aB, f6, f7, f8 int32
	var bw, f9, bx, ga, f, g, gb, gc, gd, ge, gf, gg, aC, gh, gi, gj int32
	var gk, aD, by, bz, bA, gl, gm, gn, gp, gq, gr, gs, gt, cB, cC, gu int32
	var gv, cD, gw, gx, gy, gz, gA, gB, gC, aE, gD, gE, gF, cE, gG, aF int32
	var gH, gI, aG, gJ, gK, gL, cF, Z, bB, gM, gN, cG, cH, bC, aH, gO int32
	var aI, gP, gQ, gR, gS, cI, cJ, cK, gT, gU, gV, l, n, o, p, q int32
	var r, s, gW, gX, gY, gZ, g0, g1, D, g2, g3, g4 int32
	aJ = 0
	cL = m.G1
	if cL == 2 {
		goto v
	}
	K = l0
	w = l1
	k = l2
	x = l3
	bD = l4
	t = aJ
	E = aJ
w:
	cX = m.G1
	if cX == 2 {
		goto x
	}
	h = aJ
y:
	c4 = m.G1
	if c4 != 0 {
		goto z
	}
	L = 2
A:
	c5 = m.G1
	if c5 == 0 {
		goto B
	}
C:
	c6 = m.G1
	bE = 0
	if base.B2i32(c6 == bE)|base.B2i32(h == bE) != 0 {
		goto D
	}
	F = L
E:
	dI = m.G1
	if dI == 0 {
		goto F
	}
	ae = K
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	aZ = k
I:
	en = m.G1
	if en == 0 {
		be = ae
		c = aZ
		e = F
		goto k
	}
	an = ae
	a0 = aZ
	b7 = F
J:
	eo = m.G1
	if eo == 0 {
		goto K
	}
	Q = b7
L:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	a1 = a0
N:
	et = m.G1
	if et == 0 {
		be = an
		c = a1
		e = Q
		goto k
	}
	ao = an
	ap = a1
	aq = Q
l:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	cq = ap
P:
	be = ao
	c = cq
	e = aq
k:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	bf = be
	i = x
	V = E
R:
	e9 = m.G1
	if e9 == 0 {
		goto S
	}
	at = bf
T:
	fa = m.G1
	if fa == 0 {
		goto U
	}
	bh = at
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
X:
	au = bh
m:
	fd = m.G1
	if fd == 0 {
		goto Y
	}
	d = au
Z:
	fe = m.G1
	if fe != 0 {
		goto aa
	}
	bi = base.B2i32(d&c&1 == 0)
ab:
	ff = m.G1
	if ff == 0 {
		goto ac
	}
	W = t
	A = bi
ad:
	fi = m.G1
	if fi == 0 {
		goto ae
	}
	X = W
af:
	fk = m.G1
	if fk == 0 {
		goto ag
	}
	av = X
ah:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	bk = d
aj:
	fs = m.G1
	if fs == 0 {
		Z = bk
		bB = av
		goto n
	}
	j = bk
	cu = av
ak:
	ft = m.G1
	if ft == 0 {
		goto al
	}
	aw = cu
am:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 6) != 0 {
		goto an
	}
	bx = j
ao:
	ga = m.G1
	if ga == 0 {
		Z = bx
		bB = aw
		goto n
	}
	f = bx
	g = aw
a:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	aF = f
aq:
	gH = m.G1
	if gH == 0 {
		goto ar
	}
	aG = g
as:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
	cF = aF
au:
	Z = cF
	bB = aG
n:
	gM = m.G1
	if gM == 0 {
		goto av
	}
	cG = Z
aw:
	cH = cG
	bC = bB
	aH = A
ax:
	gO = m.G1
	if gO == 0 {
		goto ay
	}
	aI = cH
az:
	gP = m.G1
	if gP == 0 {
		goto aA
	}
aB:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(h == 9) != 0 {
		goto aC
	}
f:
	gS = m.G1
	if gS == 0 {
		goto aD
	}
aE:
	cI = aI
	cJ = bC
	cK = aH
aF:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(h == 10) != 0 {
		goto aG
	}
c:
	gV = m.G1
	if gV == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 28
	cP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	K = cQ
	w = cW
	k = cR
	x = cS
	bD = cT
	t = cU
	E = cV
	goto w
b:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = s
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = r
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 28
	m.StepsLeft = b
	return 0
x:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	h = c3
	goto y
z:
	L = bD
	goto A
B:
	switch k {
	case 0:
		ao = K
		ap = k
		aq = L
		goto l
	case 1:
		an = K
		a0 = k
		b7 = L
		goto J
	default:
	}
	goto C
D:
	aK = 0
	c7 = m.G1
	if c7 == 2 {
		goto aI
	}
	z = k
	ab = x
	bF = aK
	aL = aK
aJ:
	dg = m.G1
	if dg == 2 {
		goto aK
	}
	aM = aK
aL:
	dn = m.G1
	if dn == 0 {
		goto aM
	}
	ac = bF
aN:
	dp = m.G1
	bG = 0
	if base.B2i32(dp == bG)|base.B2i32(aM == bG) != 0 {
		goto aO
	}
	u = ac
aP:
	ds = m.G1
	if ds != 0 {
		goto aQ
	}
	aN = base.B2i32(z <= 0)
aR:
	dt = m.G1
	if dt == 0 {
		goto aS
	}
aT:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aM == 1) != 0 {
		goto aU
	}
aV:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
g:
	dx = m.G1
	if dx == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		l = K
		n = k
		o = x
		p = L
		q = t
		r = E
		s = 0
		goto b
	}
	F = aO
	goto E
aI:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = dc
	ab = df
	bF = dd
	aL = de
	goto aJ
o:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bL
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bK
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	aO = 0
	goto h
aK:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aM = dm
	goto aL
aM:
	do = *(*int32)(unsafe.Add(a, _consts[47]))
	ac = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dq = Fn3964(m, ac, z)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bJ = ac
		bK = aL
		bL = 0
		goto o
	}
	u = dq
	goto aP
aQ:
	aN = aL
	goto aR
aS:
	if aN != 0 {
		goto g
	}
	if ab == 0 {
		goto g
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3968(m, u, 0, z, ab, u)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dv = m.G1
	if dv == bH {
		bJ = u
		bK = aN
		bL = bH
		goto o
	}
	goto aV
aW:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if bI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(u+12))) = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bI&-4161537 | z<<15
	aO = u
	goto h
aX:
	aO = u
	goto h
F:
	bM = base.B2i32(k < 2)
	if k < 2 {
		ao = bM
		ap = k
		aq = F
		goto l
	}
	ae = bM
	goto G
H:
	G = 0
	dK = m.G1
	if dK == 2 {
		goto aY
	}
	aP = F
	bN = G
	bO = G
	bP = G
aZ:
	dT = m.G1
	if dT == 2 {
		goto a0
	}
	aQ = G
a1:
	d0 = m.G1
	if d0 == 0 {
		goto a2
	}
	H = aP
	I = bN
	bU = G
	aS = bO
	ah = bP
	bV = G
a3:
	d3 = m.G1
	if d3 == 0 {
		goto a4
	}
	aW = H
	aX = I
a5:
	d5 = m.G1
	bY = 0
	if base.B2i32(d5 == bY)|base.B2i32(aQ == bY) != 0 {
		goto a6
	}
a7:
	d7 = m.G1
	if d7 == 0 {
		goto a8
	}
	aj = aW
	b0 = aX
a9:
	d8 = m.G1
	if d8 != 0 {
		goto ba
	}
	aY = ah + 12
bb:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aQ == 1) != 0 {
		goto bc
	}
	b1 = aj
bd:
	ec = m.G1
	if ec == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b6 = 1
	em = m.G1
	if em == b6 {
		l = ae
		n = k
		o = x
		p = F
		q = t
		r = E
		s = b6
		goto b
	}
	aZ = b5
	goto I
aY:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 16
	dO = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(af)))
	dQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aP = dP
	bN = dQ
	bO = dS
	bP = dR
	goto aZ
q:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = b4
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(am))) = b2
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aS
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	b5 = 0
	goto p
a0:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aQ = dZ
	goto a1
a2:
	d1 = m.G0
	bQ = 16
	ag = d1 - bQ
	m.G0 = ag
	aR = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aP
	d2 = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(d2+bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = bS & 2147418113
	H = bR
	I = bT
	bU = base.B2i32(bT == 858980353)
	aS = aR
	ah = ag
	bV = bS
	goto a3
a4:
	if bU != 0 {
		O = H
		P = I
		goto d
	}
	if I == 1145307137 {
		O = H
		P = I
		goto d
	}
	if bV&2 == 0 {
		goto bf
	}
	ai = H
	N = I
bg:
	if N == 858980353 {
		O = ai
		P = N
		goto d
	}
	aU = base.B2i32(N == 1145307137)
	if N == 1145307137 {
		O = ai
		P = aU
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	if aV != 0 {
		aj = aV
		b0 = aU
		goto a9
	}
	O = aV
	P = aU
d:
	aW = O
	aX = P
	goto a5
bf:
	bW = H
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bW-4)))
	aT = d4 & -4
	bX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bX&2 == 0 {
		bW = aT
		goto bh
	}
	ai = aT
	N = bX & 2147418113
	goto bg
a6:
	bZ = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, bZ)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		b2 = aW
		b3 = aX
		b4 = bZ
		goto q
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	aY = b0
	goto bb
bc:
	ak = 1
	al = 0
	m.StepsLeft = b - 1
	ea = Fn11032(m, aS, aj, ak, aY, al, al, al, al, ak)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == ak {
		b2 = aj
		b3 = aY
		b4 = ak
		goto q
	}
	b1 = ea
	goto bd
be:
	m.G0 = ah + 16
	b5 = b1
	goto p
K:
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = ep
	goto L
M:
	m.StepsLeft = b - 1
	er = Fn11033(m, Q)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		l = an
		n = a0
		o = x
		p = Q
		q = t
		r = E
		s = 2
		goto b
	}
	a1 = er
	goto N
O:
	v = 0
	ev = m.G1
	if ev == 2 {
		goto bi
	}
	a2 = v
	a3 = v
	b8 = v
	b9 = v
	ca = v
bj:
	eF = m.G1
	if eF == 2 {
		goto bk
	}
	a4 = v
bl:
	eM = m.G1
	if eM == 0 {
		goto bm
	}
	cf = v
	J = b8
	a7 = b9
	a8 = v
	a9 = ca
	cg = v
bn:
	eP = m.G1
	if eP == 0 {
		goto bo
	}
	bd = J
bp:
	eR = m.G1
	cj = 0
	if base.B2i32(eR == cj)|base.B2i32(a4 == cj) != 0 {
		goto bq
	}
br:
	eT = m.G1
	if eT == 0 {
		goto bs
	}
	as = bd
bt:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(a4 == 1) != 0 {
		goto bu
	}
	cm = as
bv:
	eX = m.G1
	if eX == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e7 = m.G1
	if e7 == 1 {
		l = ao
		n = ap
		o = x
		p = aq
		q = t
		r = E
		s = 3
		goto b
	}
	cq = cp
	goto P
bi:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 20
	ez = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(R)))
	eB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(R)+16))
	a2 = eA
	a3 = eB
	b8 = eC
	b9 = eE
	ca = eD
	goto bj
s:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = co
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = a7
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 20
	cp = 0
	goto r
bk:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	a4 = eL
	goto bl
bm:
	eN = m.G0
	cb = 16
	a5 = eN - cb
	m.G0 = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a6
	eO = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(eO+cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = cd & 2147418113
	cf = base.B2i32(ce == 858980353)
	J = cc
	a7 = a6
	a8 = ce
	a9 = a5
	cg = cd
	goto bn
bo:
	if cf != 0 {
		S = J
		goto e
	}
	if a8 == 1145307137 {
		S = J
		goto e
	}
	if cg&2 == 0 {
		goto bx
	}
	ar = J
	bb = a8
by:
	if bb == 858980353 {
		S = ar
		goto e
	}
	if bb == 1145307137 {
		S = ar
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	if bc != 0 {
		as = bc
		goto bt
	}
	S = bc
e:
	bd = S
	goto bp
bx:
	ch = J
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ch-4)))
	ba = eQ & -4
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ci&2 == 0 {
		ch = ba
		goto bz
	}
	ar = ba
	bb = ci & 2147418113
	goto by
bq:
	ck = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, ck)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		cn = bd
		co = ck
		goto s
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	T = 0
	m.StepsLeft = b - 1
	eV = Fn11032(m, a7, as, a2, a3, T, T, T, T, T)
	a = m.M
	b = m.StepsLeft
	cl = 1
	eW = m.G1
	if eW == cl {
		cn = as
		co = cl
		goto s
	}
	cm = eV
	goto bv
bw:
	m.G0 = a9 + 16
	cp = cm
	goto r
Q:
	cr = w + 4
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	bf = cs
	i = cr
	V = base.B2i32(cs != 10)
	goto R
S:
	if V != 0 {
		d = bf
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	at = base.B2i32(c == 0)
	goto T
U:
	if at != 0 {
		au = at
		goto m
	}
	bg = c & 3
	if bg != 0 {
		au = bg
		goto m
	}
	bh = bg
	goto V
W:
	m.StepsLeft = b - 1
	Fn5606(m, w, c)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		l = bh
		n = c
		o = i
		p = e
		q = t
		r = V
		s = 4
		goto b
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = e
	if e == 0 {
		goto c
	}
	if e&3 == 0 {
		cI = au
		cJ = t
		cK = V
		goto aF
	}
	goto c
aa:
	bi = V
	goto ab
ac:
	if bi != 0 {
		goto t
	}
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if fg&1 != 0 {
		goto t
	}
	fh = base.B2i32(c <= d)
	if c <= d {
		goto c
	}
	cH = fh
	bC = t
	aH = c & 3
	goto ax
t:
	W = base.B2i32(c == 0)
	A = c & 3
	goto ad
ae:
	if W != 0 {
		f = d
		g = W
		goto a
	}
	if A != 0 {
		f = d
		g = W
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	X = fj&31 - 4
	goto af
ag:
	switch X {
	case 0:
		j = d
		cu = X
		goto ak
	case 1:
	default:
		f = d
		g = X
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fl = *(*int32)(unsafe.Add(a, _consts[14]))
	if B != fl {
		f = d
		g = B
		goto a
	}
	if d == 0 {
		f = d
		g = B
		goto a
	}
	if d&3 != 0 {
		f = d
		g = B
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	if fm&31 != 5 {
		f = d
		g = B
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fn = base.B2i32(ct != B)
	if ct != B {
		f = d
		g = fn
		goto a
	}
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	bj = fo & 4
	if bj != 0 {
		f = d
		g = bj
		goto a
	}
	av = bj
	goto ah
ai:
	m.StepsLeft = b - 1
	fq = Fn9617(m, c, d)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		l = d
		n = c
		o = i
		p = e
		q = av
		r = A
		s = 5
		goto b
	}
	bk = fq
	goto aj
al:
	fu = base.B2i32(j == 0)
	if j == 0 {
		f = j
		g = fu
		goto a
	}
	cv = j & 3
	if cv != 0 {
		f = j
		g = cv
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	fv = base.B2i32(cw&31 != 4)
	if cw&31 != 4 {
		f = j
		g = fv
		goto a
	}
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	bl = fw & 2
	if bl != 0 {
		f = j
		g = bl
		goto a
	}
	aw = bl
	goto am
an:
	bm = 0
	fy = m.G1
	if fy == 2 {
		goto bA
	}
	Y = c
	ay = j
	bn = bm
	bo = bm
bB:
	fH = m.G1
	if fH == 2 {
		goto bC
	}
	az = bm
bD:
	fO = m.G1
	cx = 0
	if base.B2i32(fO == cx)|base.B2i32(az == cx) != 0 {
		goto bE
	}
	C = bn
bF:
	fR = m.G1
	if fR != 0 {
		goto bG
	}
	aA = base.B2i32(C == 2)
bH:
	fS = m.G1
	if fS == 0 {
		goto bI
	}
	bp = Y
bJ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(az == 1) != 0 {
		goto bK
	}
	bq = bp
bL:
	fW = m.G1
	if fW == 0 {
		goto bM
	}
	br = bq
bN:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(az == 2) != 0 {
		goto bO
	}
bP:
	fZ = m.G1
	if fZ == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f9 = m.G1
	if f9 == 1 {
		l = j
		n = c
		o = i
		p = e
		q = aw
		r = A
		s = 6
		goto b
	}
	bx = bw
	goto ao
bA:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 16
	fC = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(ax)))
	fE = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Y = fD
	ay = fG
	bn = fE
	bo = fF
	goto bB
j:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = bv
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bs
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bu
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	bw = 0
	goto i
bC:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	az = fN
	goto bD
bE:
	m.StepsLeft = b - 1
	fP = Fn7406(m, Y, ay)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bs = Y
		bt = bn
		bu = bo
		bv = 0
		goto j
	}
	C = fP
	goto bF
bG:
	aA = bo
	goto bH
bI:
	if aA != 0 {
		br = Y
		goto bN
	}
	cy = 0
	cz = base.B2i32(C&1 == cy)
	if cz != cy {
		bp = cz
		goto bJ
	}
	bw = C >> 1
	goto i
bK:
	m.StepsLeft = b - 1
	fU = Fn7407(m, C)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fV = m.G1
	if fV == cA {
		bs = bp
		bt = C
		bu = aA
		bv = cA
		goto j
	}
	bq = fU
	goto bL
bM:
	bw = bq
	goto i
bO:
	m.StepsLeft = b - 1
	Fn4456(m, br, ay, 25239892)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		bs = br
		bt = C
		bu = aA
		bv = 2
		goto j
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	gc = m.G1
	if gc == 2 {
		goto bR
	}
	aD = c
	by = 135
	bz = 1
	bA = i
bS:
	gl = m.G1
	gm = m.G1
	if gm == 2 {
		goto bT
	}
	cB = 0
bU:
	if base.B2i32(gl == 0)|base.B2i32(cB == 0) != 0 {
		goto bV
	}
	cD = aD
bW:
	gw = m.G1
	if gw == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gG = m.G1
	if gG == 1 {
		l = f
		n = c
		o = i
		p = e
		q = g
		r = A
		s = 7
		goto b
	}
	aF = cE
	goto aq
bR:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 16
	gg = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(aC)))
	gi = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = gh
	by = gi
	bz = gj
	bA = gk
	goto bS
bY:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bA
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 16
	cE = 0
	goto u
bT:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	cB = gt
	goto bU
bV:
	cC = 1
	m.StepsLeft = b - 1
	gu = Fn10867(m, aD, by, bz, bA, cC)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == cC {
		goto bY
	}
	cD = gu
	goto bW
bX:
	cE = cD
	goto u
ar:
	gI = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = gI
	goto as
at:
	m.StepsLeft = b - 1
	gK = Fn4189(m, aF, c, aG)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		l = aF
		n = c
		o = i
		p = e
		q = aG
		r = A
		s = 8
		goto b
	}
	cF = gK
	goto au
av:
	gN = base.B2i32(Z <= 0)
	if Z <= 0 {
		goto c
	}
	cG = gN
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	aI = base.B2i32(c == 0)
	goto az
aA:
	if aI != 0 {
		goto f
	}
	if aH != 0 {
		goto f
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5606(m, w, c)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		l = aI
		n = c
		o = i
		p = e
		q = bC
		r = aH
		s = 9
		goto b
	}
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = e
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto aE
aG:
	m.StepsLeft = b - 1
	Fn5606(m, w, e)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		l = cI
		n = c
		o = i
		p = e
		q = cJ
		r = cK
		s = 10
		goto b
	}
	goto c
aH:
	m.StepsLeft = b
	return 2
}
func Fn4768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cP, cQ, cR, cS, cT, d, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, bu, L, A, v, aI, N, bv, bw, bx, by, O, P, c6 int32
	var c7, c8, c9, da, db, dc, f, dd, de, aJ, df, ad, bz, bA, bB, dg int32
	var aK, B, aL, Q, R, C, ae, dh, bC, bD, di, dj, dk, dl, dm, bE int32
	var dn, do, af, bF, dp, dq, dr, ds, dt, du, dv, bG, dw, dx, aM, dy int32
	var bH, dz, dA, bI, dB, dC, dD, dE, dF, dG, dH, bJ, dI, dJ, dK, bK int32
	var dL, c, dM, ag, dN, dO, dP, aN, dQ, dR, dS, dT, dU, ah, dV, dW int32
	var dX, dY, w, ai, bL, aO, dZ, d0, d1, d2, d3, d4, d5, aP, d6, d7 int32
	var aj, d8, bM, d9, ea, g, eb, aQ, ec, ed, bN, ee, ef, bO, eg, bP int32
	var bQ, bR, eh, ei, ej, ek, el, em, ak, en, eo, ep, aR, bS, eq, bT int32
	var S, er, aS, es, et, eu, bU, bV, x, y, z, h, T, bW, bX, ev int32
	var bY, aT, D, ew, bZ, ex, ey, b0, b1, b2, al, E, F, ez, b3, b4 int32
	var eA, aU, U, G, i, eB, b5, eC, H, eD, eE, eF, eG, eH, am, eI int32
	var eJ, eK, eL, aV, b6, b7, b8, eM, eN, eO, eP, eQ, eR, eS, aW, eT int32
	var eU, b9, an, aX, eV, ca, cb, cc, I, J, cd, aY, ao, ce, eW, cf int32
	var eX, aZ, cg, ap, V, a0, a1, W, X, a2, a3, eY, ch, ci, eZ, e0 int32
	var aq, cj, e1, a4, e2, ar, as, e3, e4, ck, e5, cl, cm, cn, e6, e7 int32
	var e8, e9, fa, fb, at, fc, fd, fe, co, ff, a5, fg, cp, fh, au, fi int32
	var fj, a6, fk, av, aw, fl, fm, fn, a7, fo, a8, ax, fp, j, fq, fr int32
	var fs, ft, fu, Y, fv, fw, fx, fy, fz, a9, ba, cq, cr, cs, fA, fB int32
	var fC, fD, fE, fF, fG, bb, fH, fI, ct, bc, bd, fJ, cu, cv, cw, cx int32
	var K, be, bf, bg, cy, fK, cz, fL, bh, cA, ay, bi, bj, Z, bk, fM int32
	var cB, cC, fN, fO, az, fP, aa, fQ, cD, fR, cE, fS, cF, cG, fT, fU int32
	var fV, fW, fX, fY, ab, fZ, f0, f1, cH, f2, bl, f3, bm, bn, bo, f4 int32
	var f5, f6, cI, aA, aB, aC, f7, aD, aE, ac, aF, bp, f8, aG, cJ, cK int32
	var cL, bq, f9, cM, cN, ga, br, bs, aH, bt, gb, gc, gd, cO, ge, l int32
	var n, o, p, q, r, s, t, u, gf, gg, gh, gi, gj, gk, e, gl int32
	var gm, gn int32
	k = 0
	cP = m.G1
	if cP == 2 {
		goto p
	}
	bu = l0
	L = l1
	A = l2
	v = l3
	aI = l4
	N = k
	bv = k
	bw = k
	bx = k
	by = k
	O = k
	P = k
q:
	c6 = m.G1
	if c6 == 2 {
		goto r
	}
	f = k
s:
	dd = m.G1
	if dd == 0 {
		goto t
	}
	B = bu
	aL = L
	Q = bv
	R = bw
	C = bx
	ae = by
u:
	dh = m.G1
	bC = 0
	if base.B2i32(dh == bC)|base.B2i32(f == bC) != 0 {
		goto v
	}
	c = aI
w:
	dM = m.G1
	if dM != 0 {
		goto x
	}
	ag = 2
y:
	dN = m.G1
	if dN == 0 {
		goto z
	}
A:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	bT = ag
C:
	S = bT
g:
	er = m.G1
	if er != 0 {
		goto D
	}
	aS = 0
E:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	eu = m.G1
	if eu == 0 {
		goto H
	}
	bU = B
	bV = S
	x = O
	y = P
I:
	z = bU
	h = bV
	T = aS
	bW = v
	bX = N
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = m.G1
	if ev == 0 {
		goto K
	}
	aT = bW
	D = bX
L:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	al = z
	E = aT
	F = D
N:
	ez = m.G1
	if ez == 0 {
		goto O
	}
	U = al
	G = h
	i = T
P:
	eB = m.G1
	if U != 0 {
		goto Q
	}
	b5 = 1
R:
	if b5 != 0 {
		goto S
	}
	cp = U
T:
	fh = m.G1
	if fh != 0 {
		goto U
	}
	au = base.B2i32(G != 1)
V:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	av = au
	aw = G
X:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	a7 = av
Z:
	fo = m.G1
	if fo == 0 {
		aA = a7
		aB = aw
		aC = i
		goto d
	}
	a8 = a7
	ax = aw
aa:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	bl = a8
ac:
	f3 = m.G1
	if f3 == 0 {
		aA = bl
		aB = ax
		aC = i
		goto d
	}
	bm = bl
	bn = ax
	bo = i
ad:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
	cI = bm
af:
	aA = cI
	aB = bn
	aC = bo
d:
	f7 = m.G1
	if f7 == 0 {
		goto ag
	}
	aD = aA
	aE = aB
	ac = aC
	aF = E
	bp = F
h:
	f8 = m.G1
	if f8 == 0 {
		goto ah
	}
	aH = aF
	bt = bp
ai:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	cO = aH
ak:
	ge = m.G1
	if ge == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 48
	cT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = cU
	L = c5
	A = cV
	v = cW
	aI = cX
	N = cY
	bv = cZ
	bw = c0
	bx = c1
	by = c2
	O = c3
	P = c4
	goto q
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = u
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = t
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 48
	m.StepsLeft = b
	return 0
r:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	f = dc
	goto s
t:
	de = m.G0
	aJ = de - 16
	m.G0 = aJ
	df = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(L+8)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ad
	bz = L + 12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA + 1
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bB&8192 != 0 {
		goto am
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	aK = dg
an:
	B = aK + 1
	aL = aK
	Q = aJ
	R = ad
	C = bA
	ae = df
	goto u
am:
	aK = int32(uint32(bB)>>15) & 127
	goto an
v:
	bD = 0
	di = m.G1
	if di == 2 {
		goto ao
	}
	af = B
	bF = bD
ap:
	dp = m.G1
	if dp == 2 {
		goto aq
	}
	bG = bD
ar:
	dw = m.G1
	if dw == 0 {
		goto as
	}
	aM = bF
at:
	dy = m.G1
	bH = 0
	if base.B2i32(dy == bH)|base.B2i32(bG == bH) != 0 {
		goto au
	}
	bI = af
av:
	dB = m.G1
	if dB == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dL = m.G1
	if dL == 1 {
		l = B
		n = aL
		o = A
		p = v
		q = aI
		r = N
		s = O
		t = P
		u = 0
		goto a
	}
	c = bK
	goto w
ao:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bE)))
	do = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	af = dn
	bF = do
	goto ap
ax:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = af
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aM
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	bK = 0
	goto i
aq:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bG = dv
	goto ar
as:
	dx = *(*int32)(unsafe.Add(a, _consts[47]))
	aM = dx
	goto at
au:
	m.StepsLeft = b - 1
	dz = Fn3964(m, aM, af)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto ax
	}
	bI = dz
	goto av
aw:
	bK = bI
	goto i
x:
	ag = aL
	goto y
z:
	switch A {
	case 0:
		S = ag
		goto g
	case 1:
		goto ay
	default:
	}
	goto A
ay:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	S = dO
	goto g
B:
	aN = 0
	dQ = m.G1
	if dQ == 2 {
		goto az
	}
	w = A
	ai = v
	bL = aN
	aO = aN
aA:
	dZ = m.G1
	if dZ == 2 {
		goto aB
	}
	aP = aN
aC:
	d6 = m.G1
	if d6 == 0 {
		goto aD
	}
	aj = bL
aE:
	d8 = m.G1
	bM = 0
	if base.B2i32(d8 == bM)|base.B2i32(aP == bM) != 0 {
		goto aF
	}
	g = aj
aG:
	eb = m.G1
	if eb != 0 {
		goto aH
	}
	aQ = base.B2i32(w <= 0)
aI:
	ec = m.G1
	if ec == 0 {
		goto aJ
	}
aK:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aP == 1) != 0 {
		goto aL
	}
aM:
	ef = m.G1
	if ef == 0 {
		goto aN
	}
e:
	eg = m.G1
	if eg == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bS = 1
	eq = m.G1
	if eq == bS {
		l = B
		n = ag
		o = A
		p = v
		q = c
		r = N
		s = O
		t = P
		u = bS
		goto a
	}
	bT = aR
	goto C
az:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ah)))
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	w = dV
	ai = dY
	bL = dW
	aO = dX
	goto aA
j:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bR
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bQ
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	aR = 0
	goto f
aB:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aP = d5
	goto aC
aD:
	d7 = *(*int32)(unsafe.Add(a, _consts[47]))
	aj = d7
	goto aE
aF:
	m.StepsLeft = b - 1
	d9 = Fn3964(m, aj, w)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bP = aj
		bQ = aO
		bR = 0
		goto j
	}
	g = d9
	goto aG
aH:
	aQ = aO
	goto aI
aJ:
	if aQ != 0 {
		goto e
	}
	if ai == 0 {
		goto e
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3968(m, g, 0, w, ai, g)
	a = m.M
	b = m.StepsLeft
	bN = 1
	ee = m.G1
	if ee == bN {
		bP = g
		bQ = aQ
		bR = bN
		goto j
	}
	goto aM
aN:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if bO&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bO&-4161537 | w<<15
	aR = g
	goto f
aO:
	aR = g
	goto f
D:
	aS = A
	goto E
F:
	m.StepsLeft = b - 1
	Fn3981(m, c, 0, S)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		l = B
		n = S
		o = aS
		p = v
		q = c
		r = N
		s = O
		t = P
		u = 2
		goto a
	}
	goto G
H:
	bU = R + 12
	bV = 0
	x = R + 20
	y = C << 2
	goto I
K:
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	aT = bY & 8192
	D = bY
	goto L
M:
	if aT == 0 {
		goto aP
	}
	b0 = base.B2i32(uint32(h) < uint32(int32(uint32(D)>>15)&127))
	if uint32(h) < uint32(int32(uint32(D)>>15)&127) {
		aD = z
		aE = h
		ac = T
		aF = z
		bp = b0
		goto h
	}
	b1 = z
	b2 = b0
aQ:
	al = base.B2i32(ae != 2)
	E = b1
	F = b2
	goto N
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	ex = base.B2i32(bZ <= h)
	if bZ <= h {
		b1 = ex
		b2 = D
		goto aQ
	}
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = z
	aE = h
	ac = T
	aF = ey
	bp = D
	goto h
O:
	if al != 0 {
		bm = al
		bn = h
		bo = T
		goto ad
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = b3 & 8192
	if b4 != 0 {
		goto aR
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aU = eA
aS:
	U = base.B2i32(aU < 2)
	G = aU
	i = b4
	goto P
aR:
	aU = int32(uint32(b3)>>15) & 127
	goto aS
Q:
	b5 = eB
	goto R
S:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 3) != 0 {
		goto aT
	}
	a5 = U
aU:
	fg = m.G1
	if fg == 0 {
		aA = a5
		aB = G
		aC = i
		goto d
	}
	cp = a5
	goto T
aT:
	H = 0
	eD = m.G1
	if eD == 2 {
		goto aV
	}
	aV = c
	b6 = H
	b7 = H
	b8 = H
aW:
	eM = m.G1
	if eM == 2 {
		goto aX
	}
	aW = H
aY:
	eT = m.G1
	if eT == 0 {
		goto aZ
	}
	I = aV
	J = b6
	cd = H
	aY = b7
	ao = b8
	ce = H
a0:
	eW = m.G1
	if eW == 0 {
		goto a1
	}
	a2 = I
	a3 = J
a2:
	eY = m.G1
	ch = 0
	if base.B2i32(eY == ch)|base.B2i32(aW == ch) != 0 {
		goto a3
	}
a4:
	e0 = m.G1
	if e0 == 0 {
		goto a5
	}
	aq = a2
	cj = a3
a6:
	e1 = m.G1
	if e1 != 0 {
		goto a7
	}
	a4 = ao + 12
a8:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aW == 1) != 0 {
		goto a9
	}
	ck = aq
ba:
	e5 = m.G1
	if e5 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ff = m.G1
	if ff == 1 {
		l = U
		n = G
		o = i
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 3
		goto a
	}
	a5 = co
	goto aU
aV:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(am)))
	eJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	aV = eI
	b6 = eJ
	b7 = eL
	b8 = eK
	goto aW
l:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = cn
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cl
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aY
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 16
	co = 0
	goto k
aX:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aW = eS
	goto aY
aZ:
	eU = m.G0
	b9 = 16
	an = eU - b9
	m.G0 = an
	aX = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aV
	eV = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(eV+b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = cb & 2147418113
	I = ca
	J = cc
	cd = base.B2i32(cc == 858980353)
	aY = aX
	ao = an
	ce = cb
	goto a0
a1:
	if cd != 0 {
		W = I
		X = J
		goto b
	}
	if J == 1145307137 {
		W = I
		X = J
		goto b
	}
	if ce&2 == 0 {
		goto bc
	}
	ap = I
	V = J
bd:
	if V == 858980353 {
		W = ap
		X = V
		goto b
	}
	a0 = base.B2i32(V == 1145307137)
	if V == 1145307137 {
		W = ap
		X = a0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	if a1 != 0 {
		aq = a1
		cj = a0
		goto a6
	}
	W = a1
	X = a0
b:
	a2 = W
	a3 = X
	goto a2
bc:
	cf = I
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cf-4)))
	aZ = eX & -4
	cg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cg&2 == 0 {
		cf = aZ
		goto be
	}
	ap = aZ
	V = cg & 2147418113
	goto bd
a3:
	ci = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, ci)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		cl = a2
		cm = a3
		cn = ci
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	a4 = cj
	goto a8
a9:
	ar = 1
	as = 0
	m.StepsLeft = b - 1
	e3 = Fn11032(m, aY, aq, ar, a4, as, as, as, as, ar)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == ar {
		cl = aq
		cm = a4
		cn = ar
		goto l
	}
	ck = e3
	goto ba
bb:
	m.G0 = ao + 16
	co = ck
	goto k
U:
	au = cp
	goto V
W:
	if au != 0 {
		a8 = au
		ax = G
		goto aa
	}
	if i != 0 {
		goto bf
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a6 = fj
bg:
	fk = *(*int32)(unsafe.Add(a, uint32(a6)))
	av = fk
	aw = a6
	goto X
bf:
	a6 = c + 12
	goto bg
Y:
	m.StepsLeft = b - 1
	fm = Fn11033(m, av)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		l = av
		n = aw
		o = i
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 4
		goto a
	}
	a7 = fm
	goto Z
ab:
	j = 0
	fq = m.G1
	if fq == 2 {
		goto bh
	}
	a9 = j
	ba = j
	cq = j
	cr = j
	cs = j
bi:
	fA = m.G1
	if fA == 2 {
		goto bj
	}
	bb = j
bk:
	fH = m.G1
	if fH == 0 {
		goto bl
	}
	cx = j
	K = cq
	be = cr
	bf = j
	bg = cs
	cy = j
bm:
	fK = m.G1
	if fK == 0 {
		goto bn
	}
	bk = K
bo:
	fM = m.G1
	cB = 0
	if base.B2i32(fM == cB)|base.B2i32(bb == cB) != 0 {
		goto bp
	}
bq:
	fO = m.G1
	if fO == 0 {
		goto br
	}
	az = bk
bs:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(bb == 1) != 0 {
		goto bt
	}
	cE = az
bu:
	fS = m.G1
	if fS == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f2 = m.G1
	if f2 == 1 {
		l = a8
		n = ax
		o = i
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 5
		goto a
	}
	bl = cH
	goto ac
bh:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 20
	fu = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(Y)))
	fw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	a9 = fv
	ba = fw
	cq = fx
	cr = fz
	cs = fy
	goto bi
n:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = cG
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = be
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	cH = 0
	goto m
bj:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bb = fG
	goto bk
bl:
	fI = m.G0
	ct = 16
	bc = fI - ct
	m.G0 = bc
	bd = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = bd
	fJ = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(fJ+ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = cv & 2147418113
	cx = base.B2i32(cw == 858980353)
	K = cu
	be = bd
	bf = cw
	bg = bc
	cy = cv
	goto bm
bn:
	if cx != 0 {
		Z = K
		goto c
	}
	if bf == 1145307137 {
		Z = K
		goto c
	}
	if cy&2 == 0 {
		goto bw
	}
	ay = K
	bi = bf
bx:
	if bi == 858980353 {
		Z = ay
		goto c
	}
	if bi == 1145307137 {
		Z = ay
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	if bj != 0 {
		az = bj
		goto bs
	}
	Z = bj
c:
	bk = Z
	goto bo
bw:
	cz = K
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cz-4)))
	bh = fL & -4
	cA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cA&2 == 0 {
		cz = bh
		goto by
	}
	ay = bh
	bi = cA & 2147418113
	goto bx
bp:
	cC = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, cC)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		cF = bk
		cG = cC
		goto n
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	aa = 0
	m.StepsLeft = b - 1
	fQ = Fn11032(m, be, az, a9, ba, aa, aa, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fR = m.G1
	if fR == cD {
		cF = az
		cG = cD
		goto n
	}
	cE = fQ
	goto bu
bv:
	m.G0 = bg + 16
	cH = cE
	goto m
ae:
	m.StepsLeft = b - 1
	f5 = Fn3984(m, ae, c)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		l = bm
		n = bn
		o = bo
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 6
		goto a
	}
	cI = f5
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Q + 12
	m.G0 = Q + 16
	m.StepsLeft = b
	return 2
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(ac+aF)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cJ&8192 == 0 {
		goto bz
	}
	bq = base.B2i32(C < int32(uint32(cJ)>>15)&127)
	if bq == 0 {
		br = bq
		bs = 2
		goto o
	}
	cM = bq
	cN = aG + 12
bA:
	ga = *(*int32)(unsafe.Add(a, uint32(cN+y)))
	br = cM
	bs = ga
o:
	aH = bs
	bt = br
	goto ai
bB:
	f9 = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	cM = cL
	cN = f9
	goto bA
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	cL = base.B2i32(C < cK)
	if C < cK {
		goto bB
	}
	br = cL
	bs = 2
	goto o
aj:
	m.StepsLeft = b - 1
	gc = Fn3984(m, c, aH)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		l = aD
		n = aE
		o = ac
		p = aH
		q = c
		r = bt
		s = x
		t = y
		u = 7
		goto a
	}
	cO = gc
	goto ak
al:
	z = aD
	h = aE + 1
	T = ac + 4
	bW = cO
	bX = bt
	goto J
}
func Fn5774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, b0, b1, b2, b3, b4, i, b5, b6, b7, b8, b9, ca, cb, d, u int32
	var v, j, aQ, aR, aS, cc, cd, ce, cf, cg, ch, ci, e, cj, ck, ai int32
	var aj, aT, ak, aU, cl, K, aV, cm, z, cn, co, aW, cp, cq, cr, cs int32
	var aX, ct, aY, cu, aZ, a0, cv, c, L, w, cw, A, cx, a1, N, al int32
	var O, cy, P, Q, am, a2, a3, a4, R, an, ao, ap, cz, x, aq, a5 int32
	var a6, a7, ar, cA, cB, a8, a9, cC, ba, as, S, y, at, k, T, cD int32
	var bb, cE, cF, f, cG, cH, bc, cI, cJ, cK, cL, cM, bd, cN, cO, U int32
	var be, cP, cQ, au, cR, cS, cT, cU, cV, cW, cX, cY, bf, cZ, c0, bg int32
	var c1, c2, c3, c4, c5, c6, c7, bh, c8, c9, da, bi, bj, db, g, dc int32
	var B, dd, de, C, df, D, dg, dh, di, dj, dk, V, dl, dm, dn, do int32
	var E, bk, bl, bm, dp, dq, dr, ds, dt, du, dv, bn, dw, dx, bo, bp int32
	var bq, br, dy, bs, bt, bu, dz, dA, dB, av, bv, aw, ax, ay, bw, bx int32
	var az, dC, by, dD, dE, dF, dG, dH, dI, dJ, dK, W, dL, dM, dN, bz int32
	var dO, aA, dP, dQ, X, bA, dR, bB, bC, bD, bE, aB, aC, aD, dS, dT int32
	var dU, dV, dW, bF, bG, aE, F, h, G, H, dX, dY, aF, dZ, bH, aG int32
	var aH, bI, d0, I, d1, d2, Y, d3, d4, d5, d6, Z, d7, d8, d9, ea int32
	var eb, ec, ed, ee, aI, ef, eg, eh, ei, ej, ek, el, bJ, em, bK, en int32
	var aJ, eo, bL, bM, ep, eq, er, es, et, eu, ev, bN, ew, ex, ey, ez int32
	var eA, eB, eC, aa, aK, aL, aM, aN, aO, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, ab, ac, ad, ae, af, ag, eL, bO, bP, bQ, bR, bS, bT, eM, bU int32
	var eN, eO, eP, eQ, eR, bV, eS, eT, aP, ah, eU, eV, eW, eX, eY, eZ int32
	var e0, bW, e1, e2, bX, e3, bY, e4, e5, e6, e7, e8, e9, fa, fb, bZ int32
	var fc, fd, fe, ff, fg, l, n, o, p, q, r, s, fh, fi, fj, fk int32
	var fl, fm, t, fn, fo, fp int32
	J = 0
	b0 = m.G1
	if b0 == 2 {
		goto i
	}
	d = l0
	u = l1
	v = l2
	j = l3
	aQ = J
	aR = J
	aS = J
j:
	cc = m.G1
	if cc == 2 {
		goto k
	}
	e = J
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	c = aQ
	L = aR
	w = aS
n:
	cw = m.G1
	if cw == 0 {
		goto o
	}
	A = L
p:
	cx = m.G1
	if cx == 0 {
		goto q
	}
	R = u
	an = v
	ao = A
	ap = w
r:
	cz = m.G1
	if cz == 0 {
		goto s
	}
	S = R
	y = an
	at = j
	k = ao
	T = ap
t:
	cD = m.G1
	bb = 0
	if base.B2i32(cD == bb)|base.B2i32(e == bb) != 0 {
		goto u
	}
	f = at
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
x:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	g = S
z:
	dc = m.G1
	if dc != 0 {
		goto A
	}
	B = base.B2i32(g == 0)
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	C = d
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	aA = B
F:
	dP = m.G1
	if dP == 0 {
		goto G
	}
	X = C
	bA = aA
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	aB = y
	aC = f
	aD = bA
J:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	dU = m.G1
	if dU == 0 {
		goto M
	}
	bF = aB
	bG = aC
N:
	aE = X
	F = bF
	h = bG
	G = k
	H = aD
O:
	dX = m.G1
	if dX == 0 {
		goto P
	}
	Z = aE
Q:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
S:
	eC = m.G1
	if eC == 0 {
		goto T
	}
	aa = Z
	aK = g
	aL = F
	aM = h
	aN = G
	aO = H
U:
	eD = m.G1
	if eD == 0 {
		goto V
	}
W:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	eI = m.G1
	if eI == 0 {
		goto Z
	}
aa:
	ab = aa
	ac = aK
	ad = aL
	ae = aM
	af = aN
	ag = aO
c:
	eL = m.G1
	if eL == 0 {
		goto ab
	}
	bO = ab
	bP = ac
	bQ = ad
	bR = ae
	bS = af
	bT = ag
ac:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 6) != 0 {
		goto ad
	}
ae:
	fg = m.G1
	if fg == 0 {
		goto af
	}
	m.StepsLeft = b
	return
i:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 28
	b4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = b5
	u = cb
	v = b6
	j = b7
	aQ = b8
	aR = b9
	aS = ca
	goto j
a:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = s
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 28
	m.StepsLeft = b
	return
k:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	e = ci
	goto l
m:
	ck = m.G0
	ai = ck + -64
	m.G0 = ai
	aj = 0
	aT = *(*int32)(unsafe.Add(a, _consts[53]))
	if aT == aj {
		goto ag
	}
	K = aT
ah:
	if K != 0 {
		goto ai
	}
aj:
	z = K
f:
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if cn == 1 {
		goto ak
	}
al:
	if z == 0 {
		goto am
	}
	aX = z + 328
an:
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = ct
ao:
	aZ = z
	a0 = aY
ap:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a0+16))))
	c = ai
	L = cv & 64
	w = aZ
	goto n
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(K+328)))
	aZ = cm
	a0 = cu
	goto ap
ag:
	ak = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ak
	if ak == 0 {
		z = aj
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if aU == 0 {
		z = aj
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	K = cl
	goto ah
ai:
	aV = *(*int32)(unsafe.Add(a, _consts[63]))
	cm = base.B2i32(aV == 0)
	if aV == 0 {
		goto aq
	}
	goto aj
ak:
	co = *(*int32)(unsafe.Add(a, _consts[54]))
	aW = co + 616
	cp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cp != 0 {
		aX = aW
		goto an
	}
	goto al
am:
	cq = *(*int32)(unsafe.Add(a, _consts[54]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+32)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+328)))
	aY = cs
	goto ao
o:
	if L != 0 {
		bO = d
		bP = u
		bQ = v
		bR = j
		bS = L
		bT = w
		goto ac
	}
	A = base.B2i32(d == 0)
	goto p
q:
	if A != 0 {
		ab = d
		ac = u
		ad = v
		ae = j
		af = A
		ag = w
		goto c
	}
	if d&3 != 0 {
		ab = d
		ac = u
		ad = v
		ae = j
		af = A
		ag = w
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a1 != 0 {
		P = a1
		Q = w
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	al = 0
	if N == al {
		P = al
		Q = N
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if O == 0 {
		P = al
		Q = O
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(O+12)))
	P = cy
	Q = O
d:
	am = P + 156
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = am
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	a4 = c + 40
	*(*int32)(unsafe.Add(a, uint32(am))) = a4
	R = base.B2i32(j == a3)
	an = a4
	ao = a2
	ap = Q
	goto r
s:
	if R != 0 {
		aa = d
		aK = R
		aL = an
		aM = j
		aN = ao
		aO = ap
		goto U
	}
	x = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(x+a5)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(x+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(ar+44)))
	cB = *(*int32)(unsafe.Add(a, uint32(a7+a5)))
	a8 = base.B2i32(cA != cB)
	if a8 == aq {
		goto ar
	}
	ba = a8
	as = aq
as:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	S = ba
	y = a6
	at = as
	k = x
	T = ar
	goto t
ar:
	a9 = ar + 48
	cC = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = a9
	as = cC
	goto as
u:
	m.StepsLeft = b - 1
	cE = Fn5775(m, 98328)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = d
		n = S
		o = y
		p = at
		q = k
		r = T
		s = 0
		goto a
	}
	f = cE
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	goto x
y:
	bc = 0
	cI = m.G1
	if cI == 2 {
		goto at
	}
	U = f
	be = bc
au:
	cP = m.G0
	cQ = m.G1
	if cQ != 0 {
		goto av
	}
	au = cP
aw:
	cR = m.G1
	cS = m.G1
	if cS == 2 {
		goto ax
	}
	bf = bc
ay:
	if base.B2i32(cR == 0)|base.B2i32(bf == 0) != 0 {
		goto az
	}
	bg = U
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = 1
	db = m.G1
	if db == bj {
		l = d
		n = S
		o = y
		p = f
		q = k
		r = T
		s = bj
		goto a
	}
	g = bi
	goto z
aC:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = U
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = au
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	bi = 0
	goto g
at:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bd)))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	U = cN
	be = cO
	goto au
av:
	au = be
	goto aw
ax:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	bf = cY
	goto ay
az:
	m.StepsLeft = b - 1
	cZ = Fn12360(m, U)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aC
	}
	bg = cZ
	goto aA
aB:
	m.G0 = au
	bi = bg
	goto g
A:
	B = T
	goto B
C:
	if B != 0 {
		X = d
		bA = B
		goto H
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+32))
	C = de
	goto D
E:
	D = 0
	dg = m.G1
	if dg == 2 {
		goto aD
	}
	E = C
	bk = D
	bl = D
	bm = D
aE:
	dp = m.G1
	if dp == 2 {
		goto aF
	}
	bn = D
aG:
	dw = m.G1
	dx = m.G1
	if dx != 0 {
		goto aH
	}
	bo = 12
	bp = *(*int32)(unsafe.Add(a, uint32(E+bo)))
	bq = 16
	br = bp + bq
	dy = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(E+28)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+bq)))
	dz = *(*int32)(unsafe.Add(a, uint32(bu+44)))
	dA = *(*int32)(unsafe.Add(a, uint32(bt+bo)))
	if dz == dA {
		goto aI
	}
	av = bs
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	aw = dy
	ax = bv
	ay = av
	bw = base.B2i32(av == bv)
aK:
	if bw != 0 {
		goto aL
	}
	bx = 1
aM:
	az = 0
	dC = m.G1
	if base.B2i32(dC == az)|base.B2i32(bn == az) != 0 {
		goto aN
	}
	by = az
aO:
	if by != 0 {
		goto aP
	}
aQ:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dO = m.G1
	if dO == 1 {
		l = C
		n = g
		o = y
		p = f
		q = k
		r = B
		s = 2
		goto a
	}
	aA = bz
	goto F
aD:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(V)))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	do = *(*int32)(unsafe.Add(a, uint32(V)+12))
	E = dl
	bk = do
	bl = dm
	bm = dn
	goto aE
aS:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(W))) = E
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aw
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	bz = 0
	goto h
aF:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bn = dv
	goto aG
aH:
	aw = bk
	ax = bl
	ay = bm
	bw = D
	goto aK
aI:
	dB = *(*int32)(unsafe.Add(a, uint32(bu+48)))
	av = dB
	goto aJ
aL:
	bx = dw
	goto aM
aN:
	by = bx
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn11444(m, E, ax, ay)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aS
	}
	goto aQ
aR:
	bz = aw
	goto h
G:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = C
	F = y
	h = f
	G = dQ
	H = aA
	goto O
I:
	bB = c + 8
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bB
	bC = *(*int32)(unsafe.Add(a, _consts[53]))
	if bC != 0 {
		goto aT
	}
	bD = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bD
	bE = bD
aU:
	aB = bE
	aC = bB
	aD = 0
	goto J
aT:
	bE = bC
	goto aU
K:
	m.StepsLeft = b - 1
	Fn5777(m, X)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		l = X
		n = g
		o = aB
		p = aC
		q = k
		r = aD
		s = 3
		goto a
	}
	goto L
M:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bF = dW
	bG = dV
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = F
	dY = m.G0
	aF = dY - 16
	m.G0 = aF
	if h == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[54]))
	if dZ != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn12692(m, h)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aF + 16
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if g == 0 {
		ab = aE
		ac = g
		ad = F
		ae = h
		af = G
		ag = H
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = d6
	goto Q
aV:
	bH = *(*int32)(unsafe.Add(a, _consts[53]))
	if bH == 0 {
		goto aW
	}
	I = bH
aX:
	if I == 0 {
		Y = I
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[63]))
	if d1 != 0 {
		Y = I
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn5700(m, d2, h)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	d3 = Fn5582(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, d3, h)
	a = m.M
	b = m.StepsLeft
	goto e
aW:
	m.StepsLeft = b - 1
	aG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	aH = 0
	if aG == aH {
		Y = aH
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bI == 0 {
		Y = aH
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	I = d0
	goto aX
R:
	d8 = m.G1
	if d8 == 2 {
		goto aY
	}
	aI = Z
aZ:
	ef = m.G1
	if ef == 2 {
		goto a0
	}
	bJ = 0
a1:
	em = m.G1
	if em == 0 {
		goto a2
	}
	aJ = aI
a3:
	eo = m.G1
	bL = 0
	if base.B2i32(eo == bL)|base.B2i32(bJ == bL) != 0 {
		goto a4
	}
a5:
	eq = m.G1
	if eq == 0 {
		goto a6
	}
a7:
	eB = m.G1
	if eB == 1 {
		l = Z
		n = g
		o = F
		p = h
		q = G
		r = H
		s = 4
		goto a
	}
	goto S
aY:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aI = ee
	goto aZ
a8:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + bN
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = aJ
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bN
	goto a7
a0:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bJ = el
	goto a1
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	*(*int32)(unsafe.Add(a, uint32(bK+16))) = H
	en = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	aJ = en
	goto a3
a4:
	bM = 1
	m.StepsLeft = b - 1
	Fn12361(m, aJ, bM)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == bM {
		goto a8
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eE = *(*int32)(unsafe.Add(a, _consts[53]))
	if eE == 0 {
		goto a9
	}
ba:
	goto W
a9:
	eF = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eF
	goto ba
X:
	m.StepsLeft = b - 1
	Fn5777(m, aa)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		l = aa
		n = aK
		o = aL
		p = aM
		q = aN
		r = aO
		s = 5
		goto a
	}
	goto Y
Z:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	goto aa
ab:
	m.G0 = c - -64
	m.StepsLeft = b
	return
ad:
	bU = 0
	eN = m.G1
	if eN == 2 {
		goto bb
	}
	aP = 25327702
	ah = bU
bc:
	eU = m.G1
	if eU == 2 {
		goto bd
	}
	bW = bU
be:
	e1 = m.G1
	if e1 == 0 {
		goto bf
	}
bg:
	e3 = m.G1
	bY = 0
	if base.B2i32(e3 == bY)|base.B2i32(bW == bY) != 0 {
		goto bh
	}
bi:
	e5 = m.G1
	if e5 == 0 {
		goto bj
	}
bk:
	ff = m.G1
	if ff == 1 {
		l = bO
		n = bP
		o = bQ
		p = bR
		q = bS
		r = bT
		s = 6
		goto a
	}
	goto ae
bb:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bV)))
	eT = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	aP = eS
	ah = eT
	goto bc
bl:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aP
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = ah
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	goto bk
bd:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bW = e0
	goto be
bf:
	e2 = m.G0
	bX = e2 - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = ah
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5064(m, aP, ah)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bl
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, cm, cn, co, cp, cq, e, cr, cs, ct, cu, cv, cw, cx, cy, aj int32
	var ak, A, aY, aZ, a0, a1, a2, cz, cA, cB, cC, cD, cE, cF, k, cG int32
	var cH, d, f, cI, a3, cJ, cK, cL, K, a4, a5, a6, a7, al, a8, cM int32
	var a9, cN, am, an, p, c, B, g, l, n, cO, ba, cP, cQ, q, cR int32
	var cS, bb, cT, cU, cV, cW, cX, bc, cY, cZ, L, bd, c0, c1, ao, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, be, da, db, bf, dc, dd, de, df, dg int32
	var dh, di, bg, dj, dk, dl, bh, bi, dm, N, dn, bj, bk, do, h, dp int32
	var C, dq, dr, ds, dt, du, O, dv, dw, dx, dy, D, bl, bm, bn, dz int32
	var dA, dB, dC, dD, dE, dF, bo, dG, dH, bp, bq, br, bs, dI, bt, bu int32
	var bv, dJ, dK, dL, ap, bw, aq, ar, as, bx, by, at, dM, bz, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, P, dV, dW, dX, bA, dY, bB, dZ, d0, r int32
	var au, d1, d2, bC, bD, bE, bF, d3, av, bG, bH, aw, ax, d4, Q, d5 int32
	var d6, d7, d8, d9, E, ea, eb, ec, ed, ee, F, s, bI, bJ, ay, ef int32
	var eg, eh, ei, ej, ek, el, R, em, en, bK, eo, ep, az, i, eq, S int32
	var er, bL, es, et, T, eu, ev, U, ew, ex, bM, ey, aA, ez, eA, eB int32
	var aB, aC, aD, eC, bN, eD, eE, eF, aE, aF, aG, aH, aI, eG, eH, eI int32
	var eJ, eK, eL, G, eM, eN, eO, eP, eQ, bO, eR, V, W, eS, bP, eT int32
	var eU, eV, eW, eX, aJ, eY, eZ, e0, X, Y, bQ, e1, e2, e3, e4, e5 int32
	var e6, e7, bR, e8, e9, Z, aK, fa, bS, bT, fb, fc, fd, fe, ff, fg int32
	var fh, fi, aL, fj, fk, fl, fm, aa, H, ab, fn, bU, fo, bV, fp, fq int32
	var fr, fs, ft, bW, fu, fv, aM, aN, bX, fw, bY, aO, aP, aQ, I, bZ int32
	var b0, fx, fy, fz, b1, b2, ac, aR, fA, fB, fC, fD, fE, fF, ad, fG int32
	var fH, fI, fJ, ae, aS, aT, aU, fK, fL, fM, fN, fO, fP, fQ, fR, b3 int32
	var b4, fS, fT, b5, fU, fV, fW, fX, fY, fZ, f0, af, f1, f2, f3, b6 int32
	var f4, b7, f5, ag, f6, b8, f7, f8, f9, b9, ga, gb, ca, gc, cb, cc int32
	var cd, ce, cf, gd, ge, gf, cg, ch, ci, cj, gg, ah, gh, aV, gi, ck int32
	var aW, aX, cl, gj, J, gk, gl, ai, gm, t, u, v, w, x, y, z int32
	var gn, gp, gq, gr, gs, gt, j, gu, gv, gw int32
	_ = eD
	o = 0
	cm = m.G1
	if cm == 2 {
		goto m
	}
	aj = l0
	ak = l1
	A = l2
	aY = o
	aZ = o
	a0 = o
	a1 = o
	a2 = o
n:
	cz = m.G1
	if cz == 2 {
		goto o
	}
	k = o
p:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	an = aj
	p = ak
	c = aY
	B = aZ
	g = a0
	l = a1
	n = a2
r:
	cO = m.G1
	ba = 0
	if base.B2i32(cO == ba)|base.B2i32(k == ba) != 0 {
		goto s
	}
	q = an
t:
	cR = m.G1
	if cR == 0 {
		goto u
	}
v:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	N = q
x:
	dn = m.G1
	if dn == 0 {
		goto y
	}
	h = p
z:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	bB = N
B:
	dZ = m.G1
	if dZ == 0 {
		goto C
	}
	aw = bB
	ax = B
D:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	eQ = m.G1
	if eQ == 0 {
		goto G
	}
	V = aw
	W = ax
H:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
J:
	aa = V
	H = h
	ab = W
c:
	fn = m.G1
	if fn == 0 {
		goto K
	}
	aM = aa
	aN = ab
	bX = l
L:
	fw = m.G1
	if fw == 0 {
		goto M
	}
	bY = H
	aO = aN
	aP = bX
N:
	aQ = aM
	I = bY
	bZ = g
	b0 = n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = m.G1
	if fx == 0 {
		goto P
	}
	ac = bZ
	aR = b0
Q:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
	b7 = ac
S:
	f5 = m.G1
	if f5 == 0 {
		goto T
	}
	ce = I
	cf = b7
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	cg = ce
	ch = cf
W:
	ci = cg
	cj = ch
X:
	gg = m.G1
	if gg == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
m:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 32
	cq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = cr
	ak = cy
	A = cs
	aY = ct
	aZ = cu
	a0 = cv
	a1 = cw
	a2 = cx
	goto n
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = z
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 32
	m.StepsLeft = b
	return
o:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	k = cF
	goto p
q:
	cH = m.G0
	d = cH + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aj
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	cI = *(*int32)(unsafe.Add(a, uint32(f+76)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cI
	a3 = f + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(a3)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cL
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ak
	a4 = 10
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(f+a5)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	al = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(al+44)))
	cM = *(*int32)(unsafe.Add(a, uint32(a7+a5)))
	a9 = base.B2i32(a8 != cM)
	if a9 == K {
		goto aa
	}
	am = K
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	an = am
	p = f
	c = d
	B = a9
	g = a6
	l = al
	n = a8
	goto r
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(al+48)))
	am = cN
	goto ab
s:
	m.StepsLeft = b - 1
	cP = Fn5775(m, 98328)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		t = an
		u = p
		v = B
		w = g
		x = l
		y = n
		z = 0
		goto a
	}
	q = cP
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	goto v
w:
	bb = 0
	cT = m.G1
	if cT == 2 {
		goto ac
	}
	L = q
	bd = bb
ad:
	c0 = m.G0
	c1 = m.G1
	if c1 != 0 {
		goto ae
	}
	ao = c0
af:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto ag
	}
	be = bb
ah:
	if base.B2i32(c2 == 0)|base.B2i32(be == 0) != 0 {
		goto ai
	}
	bf = L
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	dm = m.G1
	if dm == bi {
		t = q
		u = p
		v = B
		w = g
		x = l
		y = n
		z = bi
		goto a
	}
	N = bh
	goto x
al:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = L
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ao
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	bh = 0
	goto f
ac:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(bc)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	L = cY
	bd = cZ
	goto ad
ae:
	ao = bd
	goto af
ag:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	be = c9
	goto ah
ai:
	m.StepsLeft = b - 1
	da = Fn12360(m, L)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto al
	}
	bf = da
	goto aj
ak:
	m.G0 = ao
	bh = bf
	goto f
y:
	if N != 0 {
		do = *(*int32)(unsafe.Add(a, uint32(c)+28))
		h = do
		goto z
	}
	bj = p + 12
	bk = c + 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	aa = bj
	H = p
	ab = bk
	goto c
A:
	C = 0
	dq = m.G1
	if dq == 2 {
		goto am
	}
	D = h
	bl = C
	bm = C
	bn = C
an:
	dz = m.G1
	if dz == 2 {
		goto ao
	}
	bo = C
ap:
	dG = m.G1
	dH = m.G1
	if dH != 0 {
		goto aq
	}
	bp = 12
	bq = *(*int32)(unsafe.Add(a, uint32(D+bp)))
	br = 16
	bs = bq + br
	dI = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(D+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+br)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bv+44)))
	dK = *(*int32)(unsafe.Add(a, uint32(bu+bp)))
	if dJ == dK {
		goto ar
	}
	ap = bt
as:
	bw = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	aq = dI
	ar = bw
	as = ap
	bx = base.B2i32(ap == bw)
at:
	if bx != 0 {
		goto au
	}
	by = 1
av:
	at = 0
	dM = m.G1
	if base.B2i32(dM == at)|base.B2i32(bo == at) != 0 {
		goto aw
	}
	bz = at
ax:
	if bz != 0 {
		goto ay
	}
az:
	dO = m.G1
	if dO == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dY = m.G1
	if dY == 1 {
		t = N
		u = h
		v = B
		w = g
		x = l
		y = n
		z = 2
		goto a
	}
	bB = bA
	goto B
am:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(O)))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	D = dv
	bl = dy
	bm = dw
	bn = dx
	goto an
aB:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bA = 0
	goto g
ao:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bo = dF
	goto ap
aq:
	aq = bl
	ar = bm
	as = bn
	bx = C
	goto at
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(bv+48)))
	ap = dL
	goto as
au:
	by = dG
	goto av
aw:
	bz = by
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn11444(m, D, ar, as)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aB
	}
	goto az
aA:
	bA = aq
	goto g
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d0 + 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	au = 10
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	d1 = base.B2i32(r == au)
	if r == au {
		aa = r
		H = h
		ab = d1
		goto c
	}
	d2 = m.G0
	bC = *(*int32)(unsafe.Add(a, _consts[53]))
	if bC != 0 {
		av = bC
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(d2-16)+12)) = bD
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if bF == bE {
		av = bE
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	av = d3
h:
	bG = *(*int32)(unsafe.Add(a, uint32(av+312)))
	bH = base.B2i32(bG == 2)
	if bG == 2 {
		aa = r
		H = h
		ab = bH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	aw = r
	ax = bH
	goto D
E:
	Q = 0
	d5 = m.G1
	if d5 == 2 {
		goto aC
	}
	F = 25384525
	s = c
	bI = Q
	bJ = Q
	ay = Q
aD:
	ef = m.G1
	if ef == 2 {
		goto aE
	}
	R = Q
aF:
	em = m.G1
	if em == 0 {
		goto aG
	}
	az = bI
	i = bJ
aH:
	eq = m.G1
	if eq == 0 {
		goto aI
	}
	S = az
aJ:
	er = m.G1
	bL = 0
	if base.B2i32(er == bL)|base.B2i32(R == bL) != 0 {
		goto aK
	}
	T = S
aL:
	eu = m.G1
	if eu == 0 {
		goto aM
	}
	U = ay
aN:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(R == 1) != 0 {
		goto aO
	}
	aA = s
aP:
	ez = m.G1
	if ez == 0 {
		goto aQ
	}
	aB = F
	aC = aA
	aD = T
aR:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(R == 2) != 0 {
		goto aS
	}
i:
	eF = m.G1
	if eF == 0 {
		goto aT
	}
j:
	eP = m.G1
	if eP == 1 {
		t = aw
		u = h
		v = ax
		w = g
		x = l
		y = n
		z = 3
		goto a
	}
	goto F
aC:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	eb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = ea
	s = ee
	bI = eb
	bJ = ec
	ay = ed
	goto aD
d:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = aI
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aH
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 20
	goto j
aE:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	R = el
	goto aF
aG:
	en = m.G0
	bK = en - 16
	m.G0 = bK
	m.StepsLeft = b - 1
	eo = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	az = base.B2i32(ep == 2)
	i = bK
	goto aH
aI:
	if az != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	S = i + 8
	goto aJ
aK:
	m.StepsLeft = b - 1
	es = Fn11098(m, S)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		aE = F
		aF = s
		aG = S
		aH = ay
		aI = 0
		goto d
	}
	T = es
	goto aL
aM:
	ev = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = ev
	goto aN
aO:
	m.StepsLeft = b - 1
	ex = Fn5044(m, 0, T, U, F, s)
	a = m.M
	b = m.StepsLeft
	bM = 1
	ey = m.G1
	if ey == bM {
		aE = F
		aF = s
		aG = T
		aH = U
		aI = bM
		goto d
	}
	aA = ex
	goto aP
aQ:
	eA = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aA
	eB = *(*int32)(unsafe.Add(a, _consts[66]))
	aB = eA
	aC = eB
	aD = i + 12
	goto aR
aS:
	bN = 1
	m.StepsLeft = b - 1
	eD = Fn10953(m, aB, aC, bN, aD)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == bN {
		aE = aB
		aF = aC
		aG = aD
		aH = U
		aI = 2
		goto d
	}
	goto i
aT:
	m.G0 = i + 16
	goto j
G:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(bO+76)))
	V = bO
	W = eR
	goto H
I:
	bP = 0
	eT = m.G1
	if eT == 2 {
		goto aU
	}
	X = V
	Y = W
	bQ = bP
aV:
	e1 = m.G1
	if e1 == 2 {
		goto aW
	}
	bR = bP
aX:
	e8 = m.G1
	if e8 == 0 {
		goto aY
	}
	aK = bQ
aZ:
	fa = m.G1
	bS = 0
	if base.B2i32(fa == bS)|base.B2i32(bR == bS) != 0 {
		goto a0
	}
a1:
	fc = m.G1
	if fc == 0 {
		goto a2
	}
k:
	fm = m.G1
	if fm == 1 {
		t = V
		u = h
		v = W
		w = g
		x = l
		y = n
		z = 4
		goto a
	}
	goto J
aU:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	X = eY
	Y = eZ
	bQ = e0
	goto aV
a3:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bT
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	goto k
aW:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bR = e7
	goto aX
aY:
	e9 = m.G0
	Z = e9 - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	aK = Z
	goto aZ
a0:
	bT = 0
	m.StepsLeft = b - 1
	Fn5206(m, X, Y, 2, bT)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto a3
	}
	goto a1
a2:
	m.G0 = aK + 16
	goto k
K:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bV = 8
	fp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(fo+bV))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+bV)))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(fr+4))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = ft + 76
	fu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bW))) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aM = bU
	aN = base.B2i32(fv <= bU)
	bX = bW
	goto L
M:
	if aN != 0 {
		ci = H
		cj = g
		goto X
	}
	bY = aM<<2 + 4
	aO = A + 12
	aP = A + 20
	goto N
P:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if fy&32 != 0 {
		goto a4
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aP)))
	b1 = fz
a5:
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+I)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	ac = b2
	aR = c + 60
	goto Q
a4:
	b1 = aO
	goto a5
R:
	fB = m.G1
	if fB == 2 {
		goto a6
	}
	ae = ac
	aS = 3569
	aT = 1
	aU = aR
a7:
	fK = m.G1
	fL = m.G1
	if fL == 2 {
		goto a8
	}
	b3 = 0
a9:
	if base.B2i32(fK == 0)|base.B2i32(b3 == 0) != 0 {
		goto ba
	}
	b5 = ae
bb:
	fU = m.G1
	if fU == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f4 = m.G1
	if f4 == 1 {
		t = aQ
		u = I
		v = aO
		w = ac
		x = aP
		y = aR
		z = 5
		goto a
	}
	b7 = b6
	goto S
a6:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 16
	fF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(ad)))
	fH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = fG
	aS = fH
	aT = fI
	aU = fJ
	goto a7
bd:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = b4
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aU
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 16
	b6 = 0
	goto l
a8:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	b3 = fR
	goto a9
ba:
	b4 = 0
	m.StepsLeft = b - 1
	fS = Fn10849(m, ae, aS, aT, aU, 10, b4)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bd
	}
	b5 = fS
	goto bb
bc:
	b6 = b5
	goto l
T:
	ag = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = 8
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(f6+b8))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+b8)))
	b9 = 4
	ga = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(f9+b9))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ca = gb + 76
	gc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ca))) = gc
	cb = I + b9
	cc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cd = base.B2i32(ag < cc)
	if ag < cc {
		aQ = ag
		I = cb
		bZ = cd
		b0 = ca
		goto O
	}
	ce = cb
	cf = cd
	goto U
V:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = gf
	ch = ge
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(ci+12))) = cj
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gh = m.G0
	aV = gh - 16
	m.G0 = aV
	if ah == 0 {
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, _consts[54]))
	if gi != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn12692(m, ah)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aV + 16
	m.G0 = c - -64
	goto Z
be:
	ck = *(*int32)(unsafe.Add(a, _consts[53]))
	if ck == 0 {
		goto bf
	}
	J = ck
bg:
	if J == 0 {
		ai = J
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, _consts[63]))
	if gk != 0 {
		ai = J
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(J+328)))
	m.StepsLeft = b - 1
	Fn5700(m, gl, ah)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	gm = Fn5582(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, gm, ah)
	a = m.M
	b = m.StepsLeft
	goto e
bf:
	m.StepsLeft = b - 1
	aW = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aW
	aX = 0
	if aW == aX {
		ai = aX
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	if cl == 0 {
		ai = aX
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	J = gj
	goto bg
}
func Fn6105(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, dd, de, df, dg, dh, e, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, bn, O, P, bo, K, i, aK, j, k, l, aa, n, du int32
	var dv, dw, dx, dy, dz, dA, g, dB, bp, bq, ab, D, dC, br, L, dD int32
	var dE, dF, dG, dH, Q, dI, dJ, dK, dL, dM, bs, bt, bu, aL, ac, dN int32
	var dO, dP, dQ, dR, dS, dT, ad, dU, dV, bv, dW, dX, R, ae, af, dY int32
	var bw, dZ, bx, d0, d1, aM, d2, ag, d3, by, ah, d4, d5, bz, d6, S int32
	var d7, bA, bB, aN, aO, d8, d9, ea, bC, eb, bD, ec, aP, aQ, aR, aS int32
	var ed, ee, ef, eg, eh, ei, T, ej, ek, el, bE, em, c, en, aT, eo int32
	var ep, eq, er, es, bF, et, eu, aU, bG, ev, aV, ew, ex, ey, ez, eA int32
	var eB, eC, eD, bH, eE, eF, aW, eG, bI, eH, eI, aX, eJ, eK, eL, eM int32
	var eN, eO, bJ, eP, eQ, eR, bK, bL, eS, o, eT, eU, ai, eV, aj, eW int32
	var U, eX, eY, eZ, e0, e1, ak, e2, e3, e4, e5, al, bM, bN, bO, e6 int32
	var e7, e8, e9, fa, fb, fc, bP, fd, fe, aY, bQ, bR, bS, bT, bU, ff int32
	var am, fg, bV, an, bW, ao, fh, bX, fi, bY, bZ, b0, b1, b2, fj, aZ int32
	var a0, fk, b3, a1, fl, fm, fn, fo, fp, fq, fr, fs, ap, ft, fu, fv int32
	var fw, b4, fx, b5, b6, aq, ar, a2, fy, b7, b8, E, H, b9, fz, ca int32
	var cb, fA, a3, as, p, fB, at, fC, a4, fD, fE, fF, fG, fH, au, fI int32
	var fJ, fK, fL, av, a5, cc, cd, fM, fN, fO, fP, fQ, fR, fS, ce, fT int32
	var fU, fV, a6, a7, fW, cf, fX, fY, cg, fZ, f0, f1, f2, f3, f4, f5 int32
	var aw, f6, f7, f8, ch, f9, V, ga, ax, gb, ay, gc, gd, ge, gf, gg int32
	var az, gh, gi, gj, gk, aA, a8, a9, ba, gl, gm, gn, gp, gq, gr, gs int32
	var bb, gt, gu, aB, gv, ci, cj, gw, gx, W, gy, gz, gA, gB, bc, bd int32
	var be, gC, gD, ck, gE, cl, gF, cm, cn, co, cp, cq, gG, gH, gI, gJ int32
	var gK, gL, aC, gM, gN, gO, cr, gP, X, gQ, cs, gR, gS, gT, gU, gV int32
	var ct, gW, gX, aD, cu, gY, gZ, g0, g1, g2, g3, g4, cv, g5, g6, aE int32
	var aF, g7, cw, g8, g9, cx, ha, hb, hc, hd, he, hf, hg, cy, hh, hi int32
	var hj, cz, hk, aG, hl, hm, hn, cA, bf, cB, ho, bg, cC, cD, cE, cF int32
	var cG, cH, cI, hp, cJ, cK, cL, F, hq, cM, hr, hs, bh, ht, cN, hu int32
	var cO, cP, cQ, Y, aH, cR, cS, cT, cU, cV, I, cW, hv, bi, hw, hx int32
	var cX, cY, cZ, G, c0, h, c1, c2, c3, J, c4, q, hy, Z, c5, hz int32
	var hA, c6, c7, c8, c9, da, hB, aI, bj, hC, hD, hE, N, hF, hG, hH int32
	var db, aJ, hI, bk, bl, hJ, hK, bm, hL, dc, hM, r, s, t, u, v int32
	var w, x, y, z, A, B, C, hN, hO, hP, hQ, hR, hS, f, hT, hU int32
	var hV int32
	d = 0
	dd = m.G1
	if dd == 2 {
		goto r
	}
	bn = l0
	O = d
	P = d
	bo = d
	K = d
	i = d
	aK = d
	j = d
	k = d
	l = d
	aa = d
	n = d
s:
	du = m.G1
	if du == 2 {
		goto t
	}
	g = d
u:
	dB = m.G1
	if dB == 0 {
		goto v
	}
	ab = bn
	D = bo
w:
	dC = m.G1
	br = 0
	if base.B2i32(dC == br)|base.B2i32(g == br) != 0 {
		goto x
	}
	c = aK
y:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	o = aa
A:
	eT = m.G1
	if eT == 0 {
		goto B
	}
	ai = ab
C:
	eV = m.G1
	if eV == 0 {
		goto D
	}
	aj = ai
E:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	b4 = aj
H:
	fx = m.G1
	if fx == 0 {
		goto I
	}
	aq = b4
	ar = O
	a2 = P
J:
	fy = m.G1
	if fy == 0 {
		goto K
	}
	b7 = ar
L:
	b8 = aq
	E = b7
	H = a2
	b9 = K
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = m.G1
	if fz == 0 {
		goto N
	}
	as = b8
	p = b9
O:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	at = as
Q:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	V = at
S:
	ga = m.G1
	if ga != 0 {
		goto T
	}
	ax = p + 1
U:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	X = ax
W:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	aG = V
Y:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	cA = aG
aa:
	bf = cA
	cB = X
ab:
	ho = m.G1
	if ho == 0 {
		goto ac
	}
	cD = E
	cE = cB
ad:
	cF = bf
	cG = cD
	cH = cE
	cI = p
ae:
	hp = m.G1
	if hp == 0 {
		goto af
	}
	cP = cF
	cQ = j
	Y = l
	aH = n
ag:
	cR = cP
	cS = cG
	cT = cH
	cU = cI
	cV = i
	I = cQ
	cW = k
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = m.G1
	if hv == 0 {
		goto ai
	}
	G = cR
	c0 = cS
	h = cT
	c1 = cU
	c2 = cW
aj:
	c3 = c0
	J = c1
	c4 = cV
	q = c2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = m.G1
	if hy == 0 {
		goto al
	}
	aI = c3
	bj = c4
am:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(g == 7) != 0 {
		goto an
	}
	N = aI
ao:
	hF = m.G1
	if hF == 0 {
		goto ap
	}
	aJ = bj
aq:
	hI = m.G1
	if hI == 0 {
		goto ar
	}
	bl = aJ
as:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(g == 8) != 0 {
		goto at
	}
au:
	bm = bl
c:
	hL = m.G1
	if hL == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 48
	dh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	do = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = di
	O = dj
	P = dt
	bo = dl
	K = dm
	i = dk
	aK = dn
	j = do
	k = dp
	l = dq
	aa = dr
	n = ds
	goto s
a:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = C
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = B
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 48
	m.StepsLeft = b
	return 0
t:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	g = dA
	goto u
v:
	bp = m.G0
	bq = bp - 16
	m.G0 = bq
	ab = bp
	D = bq
	goto w
x:
	L = 0
	dD = m.G1
	if dD == 2 {
		goto aw
	}
	bs = L
	bt = L
	bu = L
	aL = L
	ac = L
ax:
	dN = m.G1
	if dN == 2 {
		goto ay
	}
	ad = L
az:
	dU = m.G1
	if dU == 0 {
		goto aA
	}
	R = bs
	ae = bt
	af = bu
aB:
	dY = m.G1
	if ae != 0 {
		goto aC
	}
	bw = 1
aD:
	if bw != 0 {
		goto aE
	}
	ag = R
aF:
	d3 = m.G1
	if d3 == 0 {
		goto aG
	}
	ah = ae
aH:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(ad == 1) != 0 {
		goto aI
	}
	S = ag
aJ:
	d7 = m.G1
	if d7 == 0 {
		goto aK
	}
	aN = ah
	aO = ac
aL:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(ad == 2) != 0 {
		goto aM
	}
	bC = aL
aN:
	eb = m.G1
	if eb == 0 {
		goto aO
	}
aP:
	bD = S
aQ:
	ec = m.G1
	if ec == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	em = m.G1
	if em == 1 {
		r = ab
		s = O
		t = P
		u = K
		v = i
		w = aK
		x = j
		y = k
		z = l
		A = aa
		B = n
		C = 0
		goto a
	}
	c = bE
	goto y
aw:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(Q)))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bs = dI
	bt = dM
	bu = dJ
	aL = dL
	ac = dK
	goto ax
b:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aS
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aP
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aL
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	bE = 0
	goto d
ay:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	ad = dT
	goto az
aA:
	dV = m.G0
	bv = dV - 16
	m.G0 = bv
	dW = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	dX = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	R = dW
	ae = base.B2i32(dX == 0)
	af = bv
	goto aB
aC:
	bw = dY
	goto aD
aE:
	dZ = m.G1
	bx = 0
	if base.B2i32(dZ == bx)|base.B2i32(ad == bx) != 0 {
		goto aS
	}
	aM = R
aT:
	d2 = m.G1
	if d2 == 0 {
		bD = aM
		goto aQ
	}
	ag = aM
	goto aF
aS:
	m.StepsLeft = b - 1
	d0 = Fn5602(m, R, 8199, 24)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		aP = R
		aQ = ae
		aR = ac
		aS = 0
		goto b
	}
	aM = d0
	goto aT
aG:
	m.StepsLeft = b - 1
	by = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = by
	ah = by
	goto aH
aI:
	m.StepsLeft = b - 1
	d5 = Fn5601(m, ah, ag, 7, 24)
	a = m.M
	b = m.StepsLeft
	bz = 1
	d6 = m.G1
	if d6 == bz {
		aP = ag
		aQ = ah
		aR = ac
		aS = bz
		goto b
	}
	S = d5
	goto aJ
aK:
	bA = S + 20
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = S + 12
	*(*int64)(unsafe.Add(a, uint32(bB))) = 0
	aN = bA
	aO = bB
	goto aL
aM:
	m.StepsLeft = b - 1
	d9 = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aP = S
		aQ = aN
		aR = aO
		aS = 2
		goto b
	}
	bC = d9
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = bC
	goto aP
aR:
	m.G0 = af + 16
	bE = bD
	goto d
z:
	aT = 0
	eo = m.G1
	if eo == 2 {
		goto aU
	}
	aU = aT
	bG = aT
aV:
	ev = m.G1
	if ev != 0 {
		goto aW
	}
	aV = 0
aX:
	ew = m.G1
	ex = m.G1
	if ex == 2 {
		goto aY
	}
	bH = aT
aZ:
	if base.B2i32(ew == 0)|base.B2i32(bH == 0) != 0 {
		goto a0
	}
	aW = aU
a1:
	eG = m.G1
	if eG == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = 1
	eS = m.G1
	if eS == bL {
		r = ab
		s = O
		t = P
		u = K
		v = i
		w = c
		x = j
		y = k
		z = l
		A = aa
		B = n
		C = bL
		goto a
	}
	o = bK
	goto A
aU:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(bF)))
	eu = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aU = eu
	bG = et
	goto aV
a3:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aV
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aU
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	bK = 0
	goto e
aW:
	aV = bG
	goto aX
aY:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bH = eD
	goto aZ
a0:
	m.StepsLeft = b - 1
	eE = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto a3
	}
	aW = eE
	goto a1
a2:
	if aW < 0 {
		aX = aV
		goto f
	}
	bI = aW & 16777215
	eH = *(*int32)(unsafe.Add(a, _consts[56]))
	if eH <= bI {
		aX = 0
		goto f
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[57])))
	aX = eI
f:
	bK = aX
	goto e
B:
	eU = *(*int32)(unsafe.Add(a, _consts[53]))
	ai = eU
	goto C
D:
	if ai != 0 {
		b4 = ai
		goto H
	}
	aj = D + 4
	goto E
F:
	U = 0
	eX = m.G1
	if eX == 2 {
		goto a4
	}
	al = aj
	bM = U
	bN = U
	bO = U
a5:
	e6 = m.G1
	if e6 == 2 {
		goto a6
	}
	bP = U
a7:
	fd = m.G1
	if fd == 0 {
		goto a8
	}
	bV = U
	an = bM
	bW = bN
	ao = bO
a9:
	fh = m.G1
	if fh == 0 {
		goto ba
	}
	a0 = bW
bb:
	fk = m.G1
	b3 = 0
	if base.B2i32(fk == b3)|base.B2i32(bP == b3) != 0 {
		goto bc
	}
g:
	fm = m.G1
	if fm == 0 {
		goto bd
	}
h:
	fw = m.G1
	if fw == 1 {
		r = aj
		s = O
		t = P
		u = K
		v = i
		w = c
		x = j
		y = k
		z = l
		A = o
		B = n
		C = 2
		goto a
	}
	goto G
a4:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 16
	e1 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = e2
	bM = e5
	bN = e3
	bO = e4
	goto a5
be:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = a1
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	goto h
a6:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bP = fc
	goto a7
a8:
	fe = m.G0
	aY = fe - 16
	m.G0 = aY
	bQ = *(*int32)(unsafe.Add(a, _consts[54]))
	bR = *(*int32)(unsafe.Add(a, _consts[53]))
	if bR != 0 {
		am = bR
		goto i
	}
	m.StepsLeft = b - 1
	bS = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bS
	bT = 0
	bU = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	if bU == bT {
		am = bT
		goto i
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	am = ff
i:
	fg = *(*int32)(unsafe.Add(a, uint32(bQ+44)))
	bV = base.B2i32(am != fg)
	an = aY
	bW = am
	ao = bQ
	goto a9
ba:
	if bV == 0 {
		goto bf
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[53]))
	if bZ != 0 {
		aZ = bZ
		goto j
	}
	m.StepsLeft = b - 1
	b0 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if b2 == b1 {
		aZ = b1
		goto j
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	aZ = fj
j:
	a0 = aZ
	goto bb
bf:
	bX = ao + 48
	fi = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = fi + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	*(*int32)(unsafe.Add(a, uint32(al))) = bY
	goto g
bc:
	a1 = 0
	m.StepsLeft = b - 1
	Fn11437(m, a0, ao, a1, a1, al)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto be
	}
	goto g
bd:
	m.G0 = an + 16
	goto h
I:
	b5 = *(*int32)(unsafe.Add(a, _consts[67]))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aq = base.B2i32(b6 == 0)
	ar = b5
	a2 = b6
	goto J
K:
	if aq != 0 {
		cF = aq
		cG = ar
		cH = a2
		cI = K
		goto ae
	}
	b7 = ar + 4
	goto L
N:
	ca = 61
	m.StepsLeft = b - 1
	cb = Fn12668(m, H, ca)
	a = m.M
	b = m.StepsLeft
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if fA == ca {
		goto bg
	}
	a3 = 0
bh:
	as = base.B2i32(a3 == 0)
	p = a3
	goto O
bg:
	a3 = cb
	goto bh
P:
	if as != 0 {
		bf = as
		cB = H
		goto ab
	}
	at = p - H
	goto Q
R:
	a4 = 0
	fD = m.G1
	if fD == 2 {
		goto bi
	}
	av = H
	a5 = at
	cc = a4
	cd = a4
bj:
	fM = m.G1
	if fM == 2 {
		goto bk
	}
	ce = a4
bl:
	fT = m.G1
	if fT == 0 {
		goto bm
	}
	a6 = cc
	a7 = cd
bn:
	fW = m.G1
	cf = 0
	if base.B2i32(fW == cf)|base.B2i32(ce == cf) != 0 {
		goto bo
	}
	cg = av
bp:
	fZ = m.G1
	if fZ == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f9 = m.G1
	if f9 == 1 {
		r = at
		s = E
		t = H
		u = p
		v = i
		w = c
		x = j
		y = k
		z = l
		A = o
		B = n
		C = 3
		goto a
	}
	V = ch
	goto S
bi:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 16
	fH = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(au)))
	fJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = fI
	a5 = fJ
	cc = fL
	cd = fK
	goto bj
br:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a6
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	ch = 0
	goto k
bk:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	ce = fS
	goto bl
bm:
	fU = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	fV = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	a6 = fU
	a7 = fV
	goto bn
bo:
	m.StepsLeft = b - 1
	fX = Fn9473(m, a6, av, a5, a7)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto br
	}
	cg = fX
	goto bp
bq:
	ch = cg
	goto k
T:
	ax = H
	goto U
V:
	ay = 0
	gc = m.G1
	if gc == 2 {
		goto bs
	}
	aA = ax
	a8 = ay
	a9 = ay
	ba = ay
bt:
	gl = m.G1
	if gl == 2 {
		goto bu
	}
	bb = ay
bv:
	gt = m.G1
	if gt == 0 {
		goto bw
	}
	aB = aA
bx:
	gv = m.G1
	ci = 0
	if base.B2i32(gv == ci)|base.B2i32(bb == ci) != 0 {
		goto by
	}
bz:
	gx = m.G1
	if gx == 0 {
		goto bA
	}
	W = aB
bB:
	gy = m.G1
	if gy == 0 {
		goto bC
	}
	bc = a8
	bd = a9
	be = ba
bD:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(bb == 1) != 0 {
		goto bE
	}
	cl = W
bF:
	gF = m.G1
	if gF == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gP = m.G1
	if gP == 1 {
		r = V
		s = E
		t = ax
		u = p
		v = i
		w = c
		x = j
		y = k
		z = l
		A = o
		B = n
		C = 4
		goto a
	}
	X = cr
	goto W
bs:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 16
	gg = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(az)))
	gi = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = gh
	a8 = gk
	a9 = gi
	ba = gj
	goto bt
m:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = cq
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cm
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cn
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	cr = 0
	goto l
bu:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	bb = gs
	goto bv
bw:
	if aA != 0 {
		W = aA
		goto bB
	}
	gu = *(*int32)(unsafe.Add(a, _consts[15]))
	aB = gu
	goto bx
by:
	cj = 0
	m.StepsLeft = b - 1
	Fn5036(m, aB, 25235067, cj)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		cm = aB
		cn = a8
		co = a9
		cp = ba
		cq = cj
		goto m
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	gz = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	gA = Fn12676(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gB = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	bc = gA
	bd = gB
	be = gz
	goto bD
bE:
	m.StepsLeft = b - 1
	gD = Fn9473(m, be, W, bc, bd)
	a = m.M
	b = m.StepsLeft
	ck = 1
	gE = m.G1
	if gE == ck {
		cm = W
		cn = bc
		co = bd
		cp = be
		cq = ck
		goto m
	}
	cl = gD
	goto bF
bG:
	cr = cl
	goto l
X:
	cs = 0
	gR = m.G1
	if gR == 2 {
		goto bH
	}
	aD = X
	cu = cs
bI:
	gY = m.G1
	if gY == 2 {
		goto bJ
	}
	cv = cs
bK:
	g5 = m.G1
	if g5 == 0 {
		goto bL
	}
	aF = cu
bM:
	g7 = m.G1
	cw = 0
	if base.B2i32(g7 == cw)|base.B2i32(cv == cw) != 0 {
		goto bN
	}
	cx = aD
bO:
	ha = m.G1
	if ha == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hk = m.G1
	if hk == 1 {
		r = V
		s = E
		t = X
		u = p
		v = i
		w = c
		x = j
		y = k
		z = l
		A = o
		B = n
		C = 5
		goto a
	}
	aG = cz
	goto Y
bH:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 8
	gV = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(ct)))
	gX = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aD = gW
	cu = gX
	goto bI
bQ:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aD
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = aF
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 8
	cz = 0
	goto n
bJ:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	cv = g4
	goto bK
bL:
	g6 = m.G0
	aE = g6 - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE))) = V
	aF = aE
	goto bM
bN:
	m.StepsLeft = b - 1
	g8 = Fn3966(m, 2, aF)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto bQ
	}
	cx = g8
	goto bO
bP:
	m.G0 = aF + 16
	cz = cx
	goto n
Z:
	m.StepsLeft = b - 1
	hm = Fn3984(m, c, aG)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		r = aG
		s = E
		t = X
		u = p
		v = i
		w = c
		x = j
		y = k
		z = l
		A = o
		B = n
		C = 6
		goto a
	}
	cA = hm
	goto aa
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	cC = E + 4
	if bg != 0 {
		b8 = bf
		E = cC
		H = bg
		b9 = p
		goto M
	}
	cD = cC
	cE = bg
	goto ad
af:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[53]))
	if cK == cJ {
		goto bR
	}
	cO = cK
bS:
	cP = cO
	cQ = cJ
	Y = c + 12
	aH = c + 20
	goto ag
bR:
	cL = D + 4
	F = *(*int32)(unsafe.Add(a, _consts[54]))
	hq = *(*int32)(unsafe.Add(a, uint32(F+184)))
	cM = *(*int32)(unsafe.Add(a, uint32(F+44)))
	if hq != cM {
		goto o
	}
	hr = *(*int32)(unsafe.Add(a, uint32(F+188)))
	hs = *(*int32)(unsafe.Add(a, uint32(F+48)))
	if hr != hs {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10052(m, F, cM)
	a = m.M
	b = m.StepsLeft
o:
	bh = F + 48
	ht = *(*int32)(unsafe.Add(a, uint32(bh)))
	cN = ht - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = cN
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN
	hu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if hu == 0 {
		goto bT
	}
bU:
	cO = cL
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(F+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, F+40)
	a = m.M
	b = m.StepsLeft
	goto bU
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi&8192 == 0 {
		goto bV
	}
	if I < int32(uint32(bi)>>15)&127 {
		cX = Y
		goto p
	}
bW:
	m.G0 = D + 16
	m.StepsLeft = b
	return c
p:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(cX+I<<2)))
	G = cZ + 12
	c0 = bi
	h = cZ
	c1 = cY
	c2 = cY
	goto aj
bV:
	hw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hw <= I {
		goto bW
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aH)))
	cX = hx
	goto p
al:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if Z&8192 == 0 {
		goto bX
	}
	c6 = base.B2i32(uint32(q) < uint32(int32(uint32(Z)>>15)&127))
	if uint32(q) < uint32(int32(uint32(Z)>>15)&127) {
		c9 = G
		da = c6
		goto q
	}
	c7 = G
	c8 = c6
bY:
	cR = G
	cS = c7
	cT = h
	cU = J
	cV = c8
	I = I + 1
	cW = q
	goto ah
q:
	hB = *(*int32)(unsafe.Add(a, uint32(c9+J)))
	aI = hB
	bj = da
	goto am
bX:
	c5 = *(*int32)(unsafe.Add(a, uint32(G)))
	hz = base.B2i32(c5 <= q)
	if c5 <= q {
		c7 = hz
		c8 = Z
		goto bY
	}
	hA = *(*int32)(unsafe.Add(a, uint32(h+20)))
	c9 = hA
	da = Z
	goto q
an:
	m.StepsLeft = b - 1
	hD = Fn6025(m, aI, o)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		r = G
		s = aI
		t = h
		u = J
		v = bj
		w = c
		x = I
		y = q
		z = Y
		A = o
		B = aH
		C = 7
		goto a
	}
	N = hD
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if hG&32 != 0 {
		goto bZ
	}
	hH = *(*int32)(unsafe.Add(a, uint32(h+20)))
	db = hH
b0:
	*(*int32)(unsafe.Add(a, uint32(db+J))) = N
	aJ = base.B2i32(N == 0)
	goto aq
bZ:
	db = G
	goto b0
ar:
	if aJ != 0 {
		bm = aJ
		goto c
	}
	bk = N & 3
	if bk != 0 {
		bm = bk
		goto c
	}
	bl = bk
	goto as
at:
	m.StepsLeft = b - 1
	Fn5606(m, h, N)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		r = G
		s = N
		t = h
		u = J
		v = bl
		w = c
		x = I
		y = q
		z = Y
		A = o
		B = aH
		C = 8
		goto a
	}
	goto au
av:
	dc = D + 12
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dc
	hM = *(*int32)(unsafe.Add(a, uint32(dc)))
	c3 = hM
	J = J + 4
	c4 = bm
	q = q + 1
	goto ak
}
func Fn6196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, b0, b1, b2, b3, b4, g, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, ax, j, w, c, ay, az, ab, aY, aZ, d, e, cg, ch, ci int32
	var cj, ck, cl, cm, h, cn, a0, ac, ad, K, z, co, a1, aA, cp, cq int32
	var cr, cs, ct, a2, cu, cv, ae, a3, cw, cx, cy, cz, cA, cB, cC, a4 int32
	var cD, a5, B, a6, cE, cF, cG, a7, cH, cI, aB, cJ, a8, cK, cL, cM int32
	var cN, cO, cP, cQ, a9, cR, cS, cT, ba, cU, aC, cV, aD, cW, cX, cY int32
	var cZ, c0, bb, c1, c2, aE, aF, c3, c4, c5, c6, c7, c8, c9, aG, da int32
	var bc, db, dc, aH, dd, de, bd, df, af, dg, be, dh, di, bf, bg, bh int32
	var dj, dk, dl, dm, dn, do, bi, dp, dq, dr, bj, bk, ds, ag, dt, E int32
	var du, dv, dw, dx, dy, L, dz, dA, dB, dC, dD, x, aI, aJ, N, bl int32
	var dE, dF, dG, dH, dI, dJ, dK, aK, dL, F, dM, dN, bm, bn, bo, ah int32
	var ai, dO, aL, bp, dP, bq, dQ, dR, dS, br, dT, bs, dU, dV, aj, ak int32
	var dW, bt, dX, dY, bu, bv, bw, dZ, d0, d1, d2, d3, d4, O, d5, d6 int32
	var d7, bx, d8, al, d9, ea, k, eb, ec, ed, am, ee, ef, eg, an, eh int32
	var ei, ej, ek, C, el, ao, em, y, en, by, bz, eo, bA, bB, ap, aM int32
	var aq, A, ep, P, bC, aN, aO, aP, eq, er, es, bD, G, et, bE, eu int32
	var bF, ev, bG, l, f, D, ew, ex, bH, bI, aQ, Q, R, ey, ar, aR int32
	var aS, ez, eA, eB, aT, eC, bJ, eD, bK, S, eE, eF, bL, bM, bN, n int32
	var aU, aV, aW, aX, eG, eH, T, eI, bO, H, U, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, eJ, I, V, W, X, Y, Z, eK, eL, eM int32
	var as, aa, at, au, av, aw, eN, eO, eP, o, p, q, r, s, t, u int32
	var v, eQ, eR, eS, eT, eU, eV, i, eW, eX, eY int32
	var eZ, e0 int64
	_ = dV
	J = 0
	b0 = m.G1
	if b0 == 2 {
		goto m
	}
	ax = l0
	j = l1
	w = l2
	c = l3
	ay = l4
	az = l5
	ab = l6
	aY = J
	aZ = J
	d = J
	e = J
n:
	cg = m.G1
	if cg == 2 {
		goto o
	}
	h = J
p:
	cn = m.G1
	if cn == 0 {
		goto q
	}
	ad = ax
	K = aY
	z = aZ
r:
	co = m.G1
	a1 = 0
	if base.B2i32(co == a1)|base.B2i32(h == a1) != 0 {
		goto s
	}
	aC = ad
t:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	ag = aC
v:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	al = ag
x:
	d9 = m.G1
	if d9 == 0 {
		goto y
	}
	k = K
z:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	am = al
B:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 4) != 0 {
		goto C
	}
	an = am
D:
	eh = m.G1
	if eh == 0 {
		goto E
	}
F:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(h == 5) != 0 {
		goto G
	}
	C = w
H:
	el = m.G1
	if el != 0 {
		goto I
	}
	ao = base.B2i32(C == 0)
J:
	em = m.G1
	if em == 0 {
		goto K
	}
	ap = ao
	aM = j
	aq = k
	A = d
L:
	ep = m.G1
	if ep == 0 {
		goto M
	}
	aO = aM
	aP = e
N:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(h == 6) != 0 {
		goto O
	}
P:
	es = m.G1
	if es == 0 {
		goto Q
	}
	bD = aO
	G = aP
R:
	et = m.G1
	if et == 0 {
		goto S
	}
	l = ap
	f = bD
	D = aq
T:
	ew = m.G1
	if ew == 0 {
		goto U
	}
	aQ = D
	Q = A
	R = G
V:
	ey = m.G1
	if ey == 0 {
		goto W
	}
	aS = aQ
X:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 7) != 0 {
		goto Y
	}
Z:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
	aT = aS
ab:
	eC = m.G1
	if eC == 0 {
		goto ac
	}
	bM = l
	bN = f
ad:
	n = bM
	aU = bN
	aV = aT
	aW = Q
	aX = R
f:
	eG = m.G1
	if eG == 0 {
		goto ae
	}
	bR = n
	bS = aU
	bT = c
af:
	bU = bR
	bV = bS
	bW = bT
	bX = aV
	bY = aW
	bZ = aX
ag:
	eJ = m.G1
	if eJ == 0 {
		goto ah
	}
	I = bU
	V = bV
	W = bW
	X = bX
	Y = bY
	Z = bZ
c:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(h == 8) != 0 {
		goto ai
	}
aj:
	eM = m.G1
	if eM == 0 {
		goto ak
	}
	as = I
	aa = V
	at = W
	au = X
	av = Y
	aw = Z
d:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(h == 9) != 0 {
		goto al
	}
am:
	eP = m.G1
	if eP == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 44
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = b5
	j = cf
	w = b6
	c = b7
	ay = b8
	az = b9
	ab = ca
	aY = cb
	aZ = cc
	d = cd
	e = ce
	goto n
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = v
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = u
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 44
	m.StepsLeft = b
	return 0
o:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	h = cm
	goto p
q:
	a0 = m.G0
	ac = a0 - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ax
	ad = ac + 12
	K = a0
	z = ac
	goto r
s:
	aA = 0
	cp = m.G1
	if cp == 2 {
		goto ao
	}
	ae = ad
	a3 = aA
ap:
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	a4 = aA
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	B = a3
	a6 = aA
at:
	cE = m.G1
	if cE == 0 {
		goto au
	}
av:
	cG = m.G1
	a7 = 0
	if base.B2i32(cG == a7)|base.B2i32(a4 == a7) != 0 {
		goto aw
	}
	aB = B
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
az:
	a8 = aB
aA:
	cK = m.G1
	if cK == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cU = m.G1
	if cU == 1 {
		o = ad
		p = j
		q = w
		r = c
		s = K
		t = d
		u = e
		v = 0
		goto a
	}
	aC = ba
	goto t
ao:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	cv = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ae = cu
	a3 = cv
	goto ap
aC:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ae
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = B
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	ba = 0
	goto g
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a4 = cC
	goto ar
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = a5
	a6 = base.B2i32(a5 == 0)
	goto at
au:
	if a6 != 0 {
		goto h
	}
	if B&3 != 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if cF&31 == 5 {
		a8 = B
		goto aA
	}
h:
	goto av
aw:
	m.StepsLeft = b - 1
	cH = Fn7622(m, B, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aC
	}
	aB = cH
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB
	goto az
aB:
	ba = a8
	goto g
u:
	aD = 0
	cW = m.G1
	if cW == 2 {
		goto aD
	}
	aE = aD
	aF = aD
aE:
	c3 = m.G1
	if c3 == 2 {
		goto aF
	}
	aG = aD
aG:
	da = m.G1
	bc = 0
	if base.B2i32(da == bc)|base.B2i32(aG == bc) != 0 {
		goto aH
	}
	aH = aF
aI:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(aG == 1) != 0 {
		goto aJ
	}
	af = aE
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = 1
	ds = m.G1
	if ds == bk {
		o = aC
		p = j
		q = w
		r = c
		s = K
		t = d
		u = e
		v = bk
		goto a
	}
	ag = bj
	goto v
aD:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	aE = c1
	aF = c2
	goto aE
j:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bh
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aE
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bg
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	bj = 0
	goto i
aF:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aG = c9
	goto aG
aH:
	m.StepsLeft = b - 1
	db = Fn7975(m)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bg = aF
		bh = 0
		goto j
	}
	aH = db
	goto aI
aJ:
	m.StepsLeft = b - 1
	de = Fn5612(m, 0, 16, 27861964)
	a = m.M
	b = m.StepsLeft
	bd = 1
	df = m.G1
	if df == bd {
		bg = aH
		bh = bd
		goto j
	}
	af = de
	goto aK
aL:
	be = af + 20
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if dh&1 != 0 {
		goto aM
	}
	di = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = di
aN:
	*(*int32)(unsafe.Add(a, uint32(bf))) = aH
	bj = af
	goto i
aM:
	bf = be
	goto aN
w:
	E = 0
	du = m.G1
	if du == 2 {
		goto aO
	}
	x = ag
	aI = E
	aJ = E
	N = E
	bl = E
aP:
	dE = m.G1
	if dE == 2 {
		goto aQ
	}
	aK = E
aR:
	dL = m.G1
	if dL != 0 {
		goto aS
	}
	F = base.B2i32(x == 0)
aT:
	dM = m.G1
	if dM == 0 {
		goto aU
	}
	bo = E
	ah = N
	ai = F
aV:
	dO = m.G1
	if dO == 0 {
		goto aW
	}
aX:
	dP = m.G1
	bq = 0
	if base.B2i32(dP == bq)|base.B2i32(aK == bq) != 0 {
		goto aY
	}
aZ:
	dR = m.G1
	if dR == 0 {
		goto a0
	}
a1:
	dS = m.G1
	if dS == 0 {
		goto a2
	}
	aj = ah
	ak = ai
e:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aK == 1) != 0 {
		goto a3
	}
a4:
	dY = m.G1
	if dY == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d8 = m.G1
	if d8 == 1 {
		o = ag
		p = j
		q = w
		r = c
		s = K
		t = d
		u = e
		v = 2
		goto a
	}
	al = bx
	goto x
aO:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(L)))
	dA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(L)+16))
	x = dz
	aI = dA
	aJ = dB
	N = dD
	bl = dC
	goto aP
l:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bw
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bu
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	bx = 0
	goto k
aQ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aK = dK
	goto aR
aS:
	F = bl
	goto aT
aU:
	if F != 0 {
		aj = N
		ak = F
		goto e
	}
	if x&3 != 0 {
		aj = N
		ak = F
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(x)))
	if dN&31 != 12 {
		aj = N
		ak = F
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bn = bm & -2
	bo = bn
	ah = bm
	ai = bn
	goto aV
aW:
	aL = bo
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 27861964 {
		goto a1
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aL+52)))
	if bp != 0 {
		aL = bp
		goto a6
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5076(m, ai, 27861964)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bu = ah
		bv = ai
		bw = 0
		goto l
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	br = x + 20
	if ah&1 != 0 {
		goto a7
	}
	dT = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dT
a8:
	dU = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = b - 1
	dV = Fn7976(m, dU, aI, aJ)
	a = m.M
	b = m.StepsLeft
	bx = x
	goto k
a7:
	bs = br
	goto a8
a3:
	m.StepsLeft = b - 1
	Fn5077(m, x, 25217163)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dX = m.G1
	if dX == bt {
		bu = aj
		bv = ak
		bw = bt
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ea = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = ea
	goto z
A:
	m.StepsLeft = b - 1
	ec = Fn9101(m, al, j, k, w)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		o = al
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 3
		goto a
	}
	am = ec
	goto B
C:
	m.StepsLeft = b - 1
	ef = Fn6197(m, am)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		o = am
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 4
		goto a
	}
	an = ef
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(z))) = 8589934594
	goto F
G:
	m.StepsLeft = b - 1
	ej = Fn6198(m, an, 2, c, z)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		o = an
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 5
		goto a
	}
	C = ej
	goto H
I:
	ao = an
	goto J
K:
	if ao != 0 {
		bU = ao
		bV = j
		bW = c
		bX = k
		bY = d
		bZ = e
		goto ag
	}
	y = *(*int32)(unsafe.Add(a, uint32(z)))
	en = base.B2i32(y == 0)
	if y == 0 {
		I = y
		V = en
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	by = y & 3
	if by != 0 {
		I = y
		V = by
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	eo = base.B2i32(bz&31 != 12)
	if bz&31 != 12 {
		I = y
		V = eo
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bB = bA & -2
	ap = y
	aM = bB
	aq = bA
	A = bB
	goto L
M:
	P = aM
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = base.B2i32(P == 27749820)
	if P == 27749820 {
		bD = P
		G = bC
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if aN != 0 {
		P = aN
		goto a9
	}
	aO = aN
	aP = bC
	goto N
O:
	m.StepsLeft = b - 1
	Fn5076(m, A, 27749820)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		o = ap
		p = aO
		q = C
		r = c
		s = aq
		t = A
		u = aP
		v = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bE = ap + 20
	if aq&1 != 0 {
		goto ba
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = eu
bb:
	ev = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = ev
	f = bG
	D = base.B2i32(bG == 2)
	goto T
ba:
	bF = bE
	goto bb
U:
	if D != 0 {
		n = l
		aU = f
		aV = D
		aW = A
		aX = G
		goto f
	}
	if f == 0 {
		as = l
		aa = f
		at = c
		au = D
		av = A
		aw = G
		goto d
	}
	if f&3 != 0 {
		as = l
		aa = f
		at = c
		au = D
		av = A
		aw = G
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if ex&31 != 12 {
		as = l
		aa = f
		at = c
		au = D
		av = A
		aw = G
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bI = bH & -2
	aQ = bI
	Q = bH
	R = bI
	goto V
W:
	ar = aQ
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 27749820 {
		aT = ar
		goto ab
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ar+52)))
	if aR != 0 {
		ar = aR
		goto bc
	}
	aS = aR
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5076(m, R, 27749820)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		o = l
		p = f
		q = C
		r = c
		s = aS
		t = Q
		u = R
		v = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bJ = f + 20
	if Q&1 != 0 {
		goto bd
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = eD
be:
	S = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if eE&32512 != 2816 {
		n = l
		aU = S
		aV = aT
		aW = Q
		aX = R
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if eF == l {
		goto bf
	}
	bL = l
bg:
	bM = bL
	bN = S
	goto ad
bd:
	bK = bJ
	goto be
bf:
	bL = S
	goto bg
ae:
	if ay == 0 {
		H = n
		U = c
		goto b
	}
	if c != az {
		H = n
		U = c
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	if eH&32512 != 2816 {
		H = n
		U = c
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if T == 0 {
		H = n
		U = T
		goto b
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if eI&127 != 0 {
		goto bh
	}
	bO = T
bi:
	H = bO
	U = T
b:
	bP = H + 12
	eZ = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = eZ
	bQ = H + 4
	e0 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = e0
	bR = bQ
	bS = bP
	bT = U
	goto af
bh:
	bO = n
	goto bi
ah:
	m.G0 = z + 16
	m.StepsLeft = b
	return C
ai:
	m.StepsLeft = b - 1
	Fn5077(m, I, 25275074)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		o = I
		p = V
		q = C
		r = W
		s = X
		t = Y
		u = Z
		v = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn5077(m, aa, 25275074)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		o = as
		p = aa
		q = C
		r = at
		s = au
		t = av
		u = aw
		v = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6328(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, e, am, p, h int32
	var an, a8, a9, ba, bb, bc, bd, be, i, bf, bg, ao, j, B, bh, bi int32
	var ap, bj, q, C, bk, aq, bl, ar, bm, bn, r, bo, D, bp, E, as int32
	var bq, br, at, X, au, bs, bt, F, G, H, bu, s, bv, bw, bx, by int32
	var bz, k, bA, bB, bC, bD, bE, bF, I, J, K, av, Y, aw, bG, bH int32
	var bI, bJ, bK, bL, bM, Z, bN, bO, ax, L, N, bP, ay, bQ, bR, t int32
	var bS, bT, az, aA, bU, bV, aB, bW, O, bX, aC, bY, aD, bZ, b0, aE int32
	var b1, aF, aa, b2, aG, aH, b3, b4, b5, b6, b7, b8, l, b9, ca, cb int32
	var aI, aJ, cc, aK, cd, ab, P, u, ce, cf, b, cg, ch, ci, Q, cj int32
	var ac, R, ad, ck, cl, cm, d, cn, ae, co, aL, S, aM, aN, cp, T int32
	var U, V, cq, aO, cr, cs, ct, cu, cv, af, cw, cx, cy, v, ag, aP int32
	var cz, cA, cB, cC, cD, cE, cF, ah, cG, cH, W, aQ, cI, aR, aS, cJ int32
	var cK, cL, cM, ai, cN, aT, cO, cP, aU, aV, cQ, cR, cS, cT, cU, cV int32
	var aj, cW, cX, cY, cZ, c0, w, x, y, z, c1, c2, c3, c4, c5, c6 int32
	var A, c7, c8, c9 int32
	var aW, f, ak, da, aX, g, al, db int64
	n = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	e = l0
	am = n
	p = n
	h = n
	an = n
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	i = n
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	j = am
	B = an
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	q = j
	C = p
o:
	bk = m.G1
	if q != 0 {
		goto p
	}
	aq = 1
q:
	if aq != 0 {
		goto r
	}
	ac = q
	R = C
	ad = h
s:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	d = ac
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	aL = ad
w:
	S = d
	aM = R
	aN = aL
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	T = S
	U = aM
	V = aN
b:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 4) != 0 {
		goto z
	}
A:
	c0 = m.G1
	if c0 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = a3
	am = a7
	p = a4
	h = a5
	an = a6
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = z
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = B
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	m.StepsLeft = c
	return 0
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	i = be
	goto k
l:
	bg = m.G0
	ao = bg - 16
	m.G0 = ao
	j = base.B2i32(e == 0)
	B = ao
	goto m
n:
	if j != 0 {
		T = j
		U = p
		V = h
		goto b
	}
	if e&3 != 0 {
		T = j
		U = p
		V = h
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi&31 != 11 {
		T = j
		U = p
		V = h
		goto b
	}
	ap = e + 12
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = base.B2i32(bj == 0)
	C = ap
	goto o
p:
	aq = bk
	goto q
r:
	bl = m.G1
	ar = 0
	if base.B2i32(bl == ar)|base.B2i32(i == ar) != 0 {
		goto C
	}
	r = q
D:
	bo = m.G1
	if bo != 0 {
		goto E
	}
	D = base.B2i32(r == 0)
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	F = r
	G = D
	H = h
H:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	aK = G
J:
	cd = m.G1
	if cd == 0 {
		goto K
	}
L:
	ab = F
	P = aK
	u = H
c:
	ce = m.G1
	if ce == 0 {
		goto M
	}
	b = ab
N:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
P:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
	ac = b
	R = P
	ad = u
	goto s
C:
	m.StepsLeft = c - 1
	bm = Fn6308(m, e)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		w = q
		x = C
		y = h
		z = 0
		goto a
	}
	r = bm
	goto D
E:
	D = C
	goto F
G:
	if D != 0 {
		ab = r
		P = D
		u = h
		goto c
	}
	E = r + 16
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	bq = base.B2i32(as == 0)
	if as == 0 {
		ab = E
		P = bq
		u = h
		goto c
	}
	br = m.G0
	at = 16
	X = br - at
	m.G0 = X
	m.StepsLeft = c - 1
	au = Fn11093(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = au
	bs = *(*int32)(unsafe.Add(a, uint32(au+28)))
	*(*int32)(unsafe.Add(a, uint32(bs+144))) = 2
	m.G0 = X + at
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	F = E
	G = bt
	H = B + 12
	goto H
I:
	s = 0
	bv = m.G1
	if bv == 2 {
		goto R
	}
	I = G
	J = H
	K = s
	av = s
	Y = s
	aw = s
S:
	bG = m.G1
	if bG == 2 {
		goto T
	}
	Z = s
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	L = av
	N = aw
W:
	bP = m.G1
	ay = 0
	if base.B2i32(bP == ay)|base.B2i32(Z == ay) != 0 {
		goto X
	}
	t = K
Y:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto Z
	}
	az = base.B2i32(t == 2)
aa:
	if az != 0 {
		goto ab
	}
	aA = 1
ac:
	if aA == 0 {
		aa = L
		goto d
	}
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(Z == 1) != 0 {
		goto ad
	}
	O = Y
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	aF = L
ag:
	aa = aF
d:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = 1
	cc = m.G1
	if cc == aJ {
		w = F
		x = G
		y = H
		z = aJ
		goto a
	}
	aK = aI
	goto J
R:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = bA
	J = bF
	K = bB
	av = bC
	Y = bE
	aw = bD
	goto S
f:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aH
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Y
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	aI = 0
	goto e
T:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	Z = bM
	goto U
V:
	bO = m.G0
	ax = bO - 16
	m.G0 = ax
	L = 0
	N = ax
	goto W
X:
	m.StepsLeft = c - 1
	bQ = Fn8189(m, I, K)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aG = K
		aH = 0
		goto f
	}
	t = bQ
	goto Y
Z:
	az = I
	goto aa
ab:
	aA = bS
	goto ac
ad:
	m.StepsLeft = c - 1
	bV = Fn5081(m, t, 27855868)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bW = m.G1
	if bW == aB {
		aG = t
		aH = aB
		goto f
	}
	O = bV
	goto ae
af:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if J != 0 {
		goto ai
	}
aj:
	aD = -1
	if aC == aD {
		goto ak
	}
	m.StepsLeft = c - 1
	aE = Fn11093(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aE
	b1 = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	*(*int32)(unsafe.Add(a, uint32(b1+144))) = t
	aF = aC
	goto ag
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(O+4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	goto aj
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = c - 1
	b0 = Fn5302(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ
	aa = aD
	goto d
ah:
	m.G0 = N + 16
	aI = aa
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto L
M:
	cf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	b = cf
	goto N
O:
	m.StepsLeft = c - 1
	Fn6303(m, b)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		w = b
		x = P
		y = u
		z = 2
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+28))) = f
	ak = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b+20))) = ak
	*(*int64)(unsafe.Add(a, uint32(b+12))) = f
	*(*int64)(unsafe.Add(a, uint32(b+36))) = f
	*(*int64)(unsafe.Add(a, uint32(b+44))) = f
	*(*int64)(unsafe.Add(a, uint32(b+52))) = f
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+84))) = f
	*(*int64)(unsafe.Add(a, uint32(b+92))) = f
	*(*int64)(unsafe.Add(a, uint32(b+100))) = f
	*(*int64)(unsafe.Add(a, uint32(b+116))) = ak
	*(*int64)(unsafe.Add(a, uint32(b+108))) = aW
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = f
	*(*int64)(unsafe.Add(a, uint32(b+72))) = f
	*(*int64)(unsafe.Add(a, uint32(b+124))) = 8589934594
	Q = b + 132
	*(*int32)(unsafe.Add(a, uint32(b+136))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 2
	*(*int64)(unsafe.Add(a, uint32(b+140))) = ak
	*(*int32)(unsafe.Add(a, uint32(Q))) = Q
	cj = *(*int32)(unsafe.Add(a, _consts[54]))
	da = *(*int64)(unsafe.Add(a, uint32(cj+192)))
	*(*int64)(unsafe.Add(a, uint32(b+152))) = da
	S = b
	aM = Q
	aN = u
	goto x
t:
	m.StepsLeft = c - 1
	cl = Fn5775(m, 160)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		w = ac
		x = R
		y = ad
		z = 3
		goto a
	}
	d = cl
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	aX = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = aX
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = g
	al = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 2
	ae = d + 132
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = ae
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	co = *(*int32)(unsafe.Add(a, _consts[54]))
	db = *(*int64)(unsafe.Add(a, uint32(co+192)))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = db
	aL = ae
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	m.G0 = B + 16
	m.StepsLeft = c
	return S
z:
	aO = 0
	cr = m.G1
	if cr == 2 {
		goto al
	}
	v = e
	ag = 11
	aP = aO
am:
	cz = m.G1
	if cz == 2 {
		goto an
	}
	ah = aO
ao:
	cG = m.G1
	cH = m.G1
	if cH != 0 {
		goto ap
	}
	W = base.B2i32(v != 10)
aq:
	if W != 0 {
		goto ar
	}
	aQ = 1
as:
	if aQ != 0 {
		goto at
	}
au:
	cL = m.G1
	if cL == 0 {
		goto av
	}
	ai = W
aw:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
aA:
	cZ = m.G1
	if cZ == 1 {
		w = T
		x = U
		y = V
		z = 4
		goto a
	}
	goto A
al:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	cx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(af)+8))
	v = cw
	ag = cx
	aP = cy
	goto am
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aV
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aU
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	goto aA
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ah = cF
	goto ao
ap:
	W = aP
	goto aq
ar:
	aQ = cG
	goto as
at:
	cI = m.G1
	aR = 0
	if base.B2i32(cI == aR)|base.B2i32(ah == aR) != 0 {
		goto aB
	}
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	goto au
aB:
	aS = 0
	m.StepsLeft = c - 1
	Fn5066(m, 25280635, aS)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aU = W
		aV = aS
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = c - 1
	cM = Fn5080(m, v)
	a = m.M
	c = m.StepsLeft
	ai = cM
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn5079(m, v, ai, ag)
	a = m.M
	c = m.StepsLeft
	aT = 1
	cO = m.G1
	if cO == aT {
		aU = ai
		aV = aT
		goto g
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cj, ck, cl, cm, cn, u, co, cp, cq, cr, cs, ct, bi, av, aw int32
	var q, f, e, cu, cv, cw, cx, cy, cz, cA, g, cB, cC, P, c, Q int32
	var cD, bj, ax, cE, cF, cG, cH, cI, bk, cJ, cK, R, bl, cL, cM, cN int32
	var cO, cP, cQ, cR, bm, cS, bn, r, bo, cT, cU, cV, bp, cW, cX, ay int32
	var cY, bq, cZ, c0, c1, c2, c3, c4, c5, br, c6, c7, c8, bs, c9, bt int32
	var da, db, bu, az, bv, dc, aA, dd, S, T, de, bw, df, dg, U, bx int32
	var dh, by, V, W, di, bz, X, dj, dk, dl, dm, dn, v, do, dp, dq int32
	var dr, ds, dt, C, aB, aC, aD, aE, aF, du, dv, dw, dx, dy, dz, dA int32
	var Y, dB, bA, bB, dC, dD, s, dE, bC, dF, dG, bD, Z, dH, bE, dI int32
	var dJ, dK, dL, aG, dM, dN, dO, dP, aH, aI, aJ, aK, dQ, dR, dS, dT int32
	var dU, dV, w, dW, dX, dY, bF, bG, dZ, aa, d0, bH, d1, d2, d, d3 int32
	var t, d4, bI, d5, ab, d6, d7, d8, d9, ea, aL, eb, ec, ed, ac, aM int32
	var bJ, ee, ef, eg, eh, ei, ej, ek, bK, el, em, aN, en, bL, bM, eo int32
	var ep, bN, eq, er, es, et, eu, ev, ew, aO, ex, ey, ez, bO, eA, aP int32
	var eB, ad, eC, aQ, aR, ae, af, eD, bP, eE, eF, eG, D, bQ, bR, p int32
	var aS, eH, eI, eJ, ag, eK, eL, eM, E, eN, eO, eP, F, eQ, G, eR int32
	var ah, eS, eT, bS, aT, bT, eU, eV, ai, aj, ak, eW, H, eX, eY, eZ int32
	var e0, e1, x, e2, e3, e4, e5, e6, e7, al, am, an, bU, aU, bV, e8 int32
	var e9, fa, fb, fc, fd, fe, aV, ff, fg, bW, bX, ao, fh, bY, fi, fj int32
	var I, fk, fl, bZ, b0, fm, fn, b1, fo, ap, fp, fq, fr, fs, ft, b2 int32
	var fu, fv, b3, b4, fw, fx, fy, fz, fA, fB, y, fC, fD, fE, fF, fG int32
	var aq, ar, as, fH, fI, fJ, b5, fK, b6, b7, b8, aW, b9, ca, fL, aX int32
	var aY, aZ, a0, a1, fM, fN, at, fO, fP, fQ, J, z, K, L, N, O int32
	var fR, fS, fT, cb, a2, a3, a4, a5, a6, fU, fV, au, fW, fX, fY, a7 int32
	var a8, a9, ba, bb, bc, fZ, bd, f0, f1, f2, f3, f4, cc, f5, f6, cd int32
	var ce, f7, f8, f9, ga, gb, gc, gd, cf, ge, gf, be, cg, bf, bg, gg int32
	var ch, gh, gi, gj, gk, gl, gm, gn, gp, ci, gq, gr, gs, gt, gu, gv int32
	var bh, gw, gx, gy, h, i, j, k, l, n, o, gz, gA, gB, gC, gD int32
	var gE, A, gF, gG, gH int32
	B = 0
	cj = m.G1
	if cj == 2 {
		goto n
	}
	bi = l0
	av = l1
	aw = B
	q = B
	f = B
	e = B
o:
	cu = m.G1
	if cu == 2 {
		goto p
	}
	g = B
q:
	cB = m.G1
	if cB == 0 {
		goto r
	}
	c = bi
	Q = av
s:
	cD = m.G1
	bj = 0
	if base.B2i32(cD == bj)|base.B2i32(g == bj) != 0 {
		goto t
	}
	bt = Q
u:
	da = m.G1
	if da == 0 {
		goto v
	}
	S = bt
	T = aw
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	V = S
	W = T
y:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aa = V
A:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	d = aa
C:
	d3 = m.G1
	if d3 == 0 {
		goto D
	}
	t = W
E:
	d4 = m.G1
	if t != 0 {
		goto F
	}
	bI = 1
G:
	if bI != 0 {
		goto H
	}
	ad = q
I:
	eC = m.G1
	if eC == 0 {
		goto J
	}
	ae = t
	af = ad
K:
	eD = m.G1
	if ae != 0 {
		goto L
	}
	bP = 1
M:
	if bP != 0 {
		goto N
	}
O:
	eG = m.G1
	if eG == 0 {
		goto P
	}
	p = ae
	aS = af
Q:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	ag = aS
S:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
	E = ag
U:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 7) != 0 {
		goto V
	}
	F = d
W:
	eQ = m.G1
	if eQ != 0 {
		goto X
	}
	G = base.B2i32(F == 0)
Y:
	eR = m.G1
	if eR == 0 {
		goto Z
	}
	ai = F
	aj = G
	ak = e
aa:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 8) != 0 {
		goto ab
	}
ac:
	fG = m.G1
	if fG == 0 {
		goto ad
	}
ae:
	aq = ai
	ar = aj
	as = ak
e:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 9) != 0 {
		goto af
	}
ag:
	fJ = m.G1
	if fJ == 0 {
		goto ah
	}
	b6 = aq
ai:
	b7 = b6
	b8 = p
	aW = E
	b9 = ar
	ca = as
aj:
	fL = m.G1
	if fL == 0 {
		goto ak
	}
	aX = b7
	aY = b8
	aZ = aW
	a0 = b9
	a1 = ca
al:
	fM = m.G1
	if fM == 0 {
		goto am
	}
	at = c
an:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 10) != 0 {
		goto ao
	}
ap:
	fQ = m.G1
	if fQ == 0 {
		goto aq
	}
	J = at
	z = aX
	K = aY
	L = aZ
	N = a0
	O = a1
b:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(g == 11) != 0 {
		goto ar
	}
as:
	fT = m.G1
	if fT == 0 {
		goto at
	}
	cb = J
	a2 = z
	a3 = K
	a4 = L
	a5 = N
	a6 = O
au:
	fU = m.G1
	if fU == 0 {
		goto av
	}
	au = cb
aw:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(g == 12) != 0 {
		goto ax
	}
ay:
	fY = m.G1
	if fY == 0 {
		goto az
	}
	a7 = au
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
aA:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(g == 13) != 0 {
		goto aB
	}
aC:
	gu = m.G1
	if gu == 0 {
		goto aD
	}
	bh = a7
aE:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(g == 14) != 0 {
		goto aF
	}
aG:
	gy = m.G1
	if gy == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 24
	cn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = co
	av = ct
	aw = cp
	q = cq
	f = cr
	e = cs
	goto o
a:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = o
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 24
	m.StepsLeft = b
	return 0
p:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	g = cA
	goto q
r:
	cC = m.G0
	P = cC - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = av
	c = P
	Q = P + 8
	goto s
t:
	ax = 0
	cE = m.G1
	if cE == 2 {
		goto aI
	}
	R = Q
	bl = ax
aJ:
	cL = m.G1
	if cL == 2 {
		goto aK
	}
	bm = ax
aL:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
	r = bl
	bo = ax
aN:
	cT = m.G1
	if cT == 0 {
		goto aO
	}
aP:
	cV = m.G1
	bp = 0
	if base.B2i32(cV == bp)|base.B2i32(bm == bp) != 0 {
		goto aQ
	}
	ay = r
aR:
	cY = m.G1
	if cY == 0 {
		goto aS
	}
aT:
	bq = ay
aU:
	cZ = m.G1
	if cZ == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c9 = m.G1
	if c9 == 1 {
		h = c
		i = Q
		j = aw
		k = q
		l = f
		n = e
		o = 0
		goto a
	}
	bt = bs
	goto u
aI:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	cK = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	R = cJ
	bl = cK
	goto aJ
aW:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(br))) = R
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = r
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	bs = 0
	goto f
aK:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bm = cR
	goto aL
aM:
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	r = bn
	bo = base.B2i32(bn == 0)
	goto aN
aO:
	if bo != 0 {
		goto g
	}
	if r&3 != 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if cU&31 == 5 {
		bq = r
		goto aU
	}
g:
	goto aP
aQ:
	m.StepsLeft = b - 1
	cW = Fn7622(m, r, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aW
	}
	ay = cW
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	goto aT
aV:
	bs = bq
	goto f
v:
	db = m.G0
	bu = 16
	az = db - bu
	m.G0 = az
	m.StepsLeft = b - 1
	bv = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bv
	dc = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	*(*int32)(unsafe.Add(a, uint32(dc+144))) = 2
	m.G0 = az + bu
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	dd = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	S = aA
	T = base.B2i32(dd != 1)
	goto w
x:
	if T == 0 {
		goto aX
	}
	by = T
aY:
	V = c + 12
	W = by
	goto y
aX:
	bw = S + 16
	df = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if df&32 != 0 {
		goto aZ
	}
	U = bw
a0:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	dh = base.B2i32(bx == 45)
	if bx == 45 {
		aX = dh
		aY = U
		aZ = q
		a0 = f
		a1 = e
		goto al
	}
	by = U
	goto aY
aZ:
	dg = *(*int32)(unsafe.Add(a, uint32(bw)))
	U = dg
	goto a0
z:
	bz = 1
	X = 0
	dj = m.G1
	if dj == 2 {
		goto a1
	}
	C = bz
	aB = V
	aC = bz
	aD = X
	aE = X
	aF = X
a2:
	du = m.G1
	if du == 2 {
		goto a3
	}
	Y = X
a4:
	dB = m.G1
	bA = 0
	if base.B2i32(dB == bA)|base.B2i32(Y == bA) != 0 {
		goto a5
	}
	s = aF
a6:
	dE = m.G1
	if dE == 0 {
		goto a7
	}
	Z = aE
a8:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(Y == 1) != 0 {
		goto a9
	}
ba:
	dJ = m.G1
	if dJ == 0 {
		goto bb
	}
	aG = C
bc:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(Y == 2) != 0 {
		goto bd
	}
be:
	dO = m.G1
	if dO == 0 {
		goto bf
	}
h:
	dP = m.G1
	if dP == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bG = 1
	dZ = m.G1
	if dZ == bG {
		h = c
		i = V
		j = W
		k = q
		l = f
		n = e
		o = bG
		goto a
	}
	aa = bF
	goto A
a1:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 24
	dn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	C = do
	aB = dt
	aC = dp
	aD = dq
	aE = dr
	aF = ds
	goto a2
c:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aK
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aJ
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 24
	bF = 0
	goto i
a3:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	Y = dA
	goto a4
a5:
	bB = 0
	m.StepsLeft = b - 1
	dC = Fn5612(m, bB, 96, 27855932)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aH = C
		aI = aE
		aJ = aF
		aK = bB
		goto c
	}
	s = dC
	goto a6
a7:
	bC = s + 20
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if dF&1 != 0 {
		goto bh
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dG
bi:
	Z = bD
	goto a8
bh:
	bD = bC
	goto bi
a9:
	m.StepsLeft = b - 1
	Fn8205(m, C, aB, aC, s)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dI = m.G1
	if dI == bE {
		aH = C
		aI = Z
		aJ = s
		aK = bE
		goto c
	}
	goto ba
bb:
	if aD != 0 {
		goto h
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(Z+33))))
	if dK&32 == 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, _consts[15]))
	aG = dL
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5036(m, aG, 25286190, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aH = aG
		aI = Z
		aJ = s
		aK = 2
		goto c
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	bF = s
	goto i
B:
	bH = 1
	m.StepsLeft = b - 1
	d1 = Fn6327(m, aa, 25221005, bH, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bH {
		h = c
		i = aa
		j = W
		k = q
		l = f
		n = e
		o = 2
		goto a
	}
	d = d1
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	t = base.B2i32(d != 2)
	goto E
F:
	bI = d4
	goto G
H:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 3) != 0 {
		goto bj
	}
	aP = q
bk:
	eB = m.G1
	if eB == 0 {
		b7 = d
		b8 = t
		aW = aP
		b9 = f
		ca = e
		goto aj
	}
	ad = aP
	goto I
bj:
	ab = 0
	d6 = m.G1
	if d6 == 2 {
		goto bl
	}
	ac = ab
	aM = ab
	bJ = ab
bm:
	ee = m.G1
	if ee == 2 {
		goto bn
	}
	bK = ab
bo:
	el = m.G1
	if el == 0 {
		goto bp
	}
	aN = bJ
bq:
	en = m.G1
	bL = 0
	if base.B2i32(en == bL)|base.B2i32(bK == bL) != 0 {
		goto br
	}
	bN = ac
bs:
	eq = m.G1
	if eq == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eA = m.G1
	if eA == 1 {
		h = c
		i = d
		j = t
		k = q
		l = f
		n = e
		o = 3
		goto a
	}
	aP = bO
	goto bk
bl:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 12
	ea = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aL)))
	ec = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ac = eb
	aM = ec
	bJ = ed
	goto bm
bu:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bM
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ac
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 12
	bO = 0
	goto j
bn:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bK = ek
	goto bo
bp:
	em = *(*int32)(unsafe.Add(a, _consts[14]))
	aN = em
	goto bq
br:
	bM = 0
	m.StepsLeft = b - 1
	eo = Fn9504(m, aN, ac, aM, bM)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bu
	}
	bN = eo
	goto bs
bt:
	bO = bN
	goto j
J:
	if d == 0 {
		J = c
		z = d
		K = t
		L = ad
		N = f
		O = e
		goto b
	}
	if d&3 != 0 {
		J = c
		z = d
		K = t
		L = ad
		N = f
		O = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = aQ & 2048
	if aR != 0 {
		J = c
		z = d
		K = aQ
		L = aR
		N = f
		O = e
		goto b
	}
	ae = base.B2i32(aQ&16415 != 16389)
	af = aR
	goto K
L:
	bP = eD
	goto M
N:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(g == 4) != 0 {
		goto bv
	}
bw:
	goto O
bv:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		h = c
		i = d
		j = ae
		k = af
		l = f
		n = e
		o = 4
		goto a
	}
	goto bw
P:
	D = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if D == 0 {
		cb = c
		a2 = d
		a3 = D
		a4 = af
		a5 = f
		a6 = e
		goto au
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bR = base.B2i32(bQ < 0)
	if bQ < 0 {
		a7 = c
		a8 = d
		a9 = D
		ba = bR
		bb = f
		bc = e
		goto aA
	}
	p = D
	aS = bR
	goto Q
R:
	m.StepsLeft = b - 1
	eI = Fn6506(m, p)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		h = c
		i = d
		j = p
		k = aS
		l = f
		n = e
		o = 5
		goto a
	}
	ag = eI
	goto S
T:
	m.StepsLeft = b - 1
	eL = Fn6291(m, p, ag, 2)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = c
		i = d
		j = p
		k = ag
		l = f
		n = e
		o = 6
		goto a
	}
	E = eL
	goto U
V:
	m.StepsLeft = b - 1
	eO = Fn6308(m, d)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		h = c
		i = d
		j = p
		k = E
		l = f
		n = e
		o = 7
		goto a
	}
	F = eO
	goto W
X:
	G = f
	goto Y
Z:
	if G != 0 {
		aq = F
		ar = G
		as = e
		goto e
	}
	ah = F + 16
	eS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eS == 0 {
		aq = ah
		ar = G
		as = e
		goto e
	}
	eT = m.G0
	bS = 16
	aT = eT - bS
	m.G0 = aT
	m.StepsLeft = b - 1
	bT = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bT
	eU = *(*int32)(unsafe.Add(a, uint32(bT+28)))
	*(*int32)(unsafe.Add(a, uint32(eU+144))) = 2
	m.G0 = aT + bS
	eV = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = ah
	aj = eV
	ak = c + 12
	goto aa
ab:
	H = 0
	eX = m.G1
	if eX == 2 {
		goto bx
	}
	al = aj
	am = ak
	an = H
	bU = H
	aU = H
	bV = H
by:
	e8 = m.G1
	if e8 == 2 {
		goto bz
	}
	aV = H
bA:
	ff = m.G1
	if ff == 0 {
		goto bB
	}
	bX = bU
	ao = bV
bC:
	fh = m.G1
	bY = 0
	if base.B2i32(fh == bY)|base.B2i32(aV == bY) != 0 {
		goto bD
	}
	I = an
bE:
	fk = m.G1
	fl = m.G1
	if fl != 0 {
		goto bF
	}
	bZ = base.B2i32(I == 2)
bG:
	if bZ != 0 {
		goto bH
	}
	b0 = 1
bI:
	if b0 == 0 {
		goto d
	}
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aV == 1) != 0 {
		goto bJ
	}
	ap = aU
bK:
	fp = m.G1
	if fp == 0 {
		goto bL
	}
d:
	fv = m.G1
	if fv == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fF = m.G1
	if fF == 1 {
		h = c
		i = ai
		j = p
		k = E
		l = aj
		n = ak
		o = 8
		goto a
	}
	goto ac
bx:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 24
	e1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	al = e2
	am = e7
	an = e3
	bU = e4
	aU = e6
	bV = e5
	goto by
l:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = b4
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aU
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	goto k
bz:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aV = fe
	goto bA
bB:
	fg = m.G0
	bW = fg - 16
	m.G0 = bW
	bX = 0
	ao = bW
	goto bC
bD:
	m.StepsLeft = b - 1
	fi = Fn8189(m, al, an)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		b3 = an
		b4 = 0
		goto l
	}
	I = fi
	goto bE
bF:
	bZ = al
	goto bG
bH:
	b0 = fk
	goto bI
bJ:
	m.StepsLeft = b - 1
	fn = Fn5081(m, I, 27855868)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	fo = m.G1
	if fo == b1 {
		b3 = I
		b4 = b1
		goto l
	}
	ap = fn
	goto bK
bL:
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if am != 0 {
		goto bN
	}
bO:
	if fq == -1 {
		goto bP
	}
	m.StepsLeft = b - 1
	b2 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = b2
	fu = *(*int32)(unsafe.Add(a, uint32(b2+28)))
	*(*int32)(unsafe.Add(a, uint32(fu+144))) = I
	goto d
bN:
	fr = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	*(*int32)(unsafe.Add(a, uint32(am))) = fr
	goto bO
bP:
	fs = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	m.StepsLeft = b - 1
	ft = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ft))) = fs
	goto d
bM:
	m.G0 = ao + 16
	goto k
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6303(m, p)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = c
		i = aq
		j = p
		k = E
		l = ar
		n = as
		o = 9
		goto a
	}
	goto ag
ah:
	b5 = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	fK = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = fK
	goto ai
ak:
	m.G0 = c + 16
	m.StepsLeft = b
	return aW
am:
	fN = *(*int32)(unsafe.Add(a, _consts[68]))
	at = fN
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5036(m, at, 25266592, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		h = at
		i = aX
		j = aY
		k = aZ
		l = a0
		n = a1
		o = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn5180(m, z)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		h = J
		i = z
		j = K
		k = L
		l = N
		n = O
		o = 11
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	fV = *(*int32)(unsafe.Add(a, _consts[69]))
	au = fV
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5036(m, au, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		h = au
		i = a2
		j = a3
		k = a4
		l = a5
		n = a6
		o = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bd = 0
	f0 = m.G1
	if f0 == 2 {
		goto bQ
	}
	cd = bd
	ce = bd
bR:
	f7 = m.G1
	if f7 == 2 {
		goto bS
	}
	cf = bd
bT:
	ge = m.G1
	if ge == 0 {
		goto bU
	}
	bf = cd
	bg = ce
bV:
	gg = m.G1
	ch = 0
	if base.B2i32(gg == ch)|base.B2i32(cf == ch) != 0 {
		goto bW
	}
bX:
	gi = m.G1
	if gi == 0 {
		goto bY
	}
m:
	gt = m.G1
	if gt == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = 13
		goto a
	}
	goto aC
bQ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = f6
	ce = f5
	goto bR
bZ:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bg
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = bf
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	goto m
bS:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cf = gd
	goto bT
bU:
	gf = m.G0
	be = gf - 16
	m.G0 = be
	m.StepsLeft = b - 1
	cg = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cg
	bf = cg
	bg = be
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn10145(m, bf)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bZ
	}
	goto bX
bY:
	m.G0 = bg + 16
	goto m
aD:
	gv = *(*int32)(unsafe.Add(a, _consts[69]))
	bh = gv
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5036(m, bh, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		h = bh
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = 14
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cw, cx, cy, cz, cA, u, cB, cC, cD, cE, cF, cG, cH, cI, w int32
	var f, e, bs, bt, aM, aN, U, cJ, cK, cL, cM, cN, cO, cP, i, cQ int32
	var cR, bu, V, c, cS, bv, cT, cU, bw, aO, bx, cV, cW, J, K, L int32
	var cX, cY, by, aP, cZ, c0, c1, c2, c3, bz, c4, c5, A, bA, c6, c7 int32
	var c8, c9, da, db, dc, aQ, dd, bB, W, bC, de, X, df, bD, dg, dh int32
	var aR, di, N, bE, dj, dk, aS, dl, dm, bF, dn, bG, do, bH, bI, bJ int32
	var dp, dq, dr, ds, dt, du, bK, dv, dw, dx, aT, dy, Y, dz, bL, j int32
	var g, dA, bM, B, dB, Z, aa, bN, aU, O, d, dC, ab, dD, dE, dF int32
	var bO, dG, bP, y, dH, bQ, dI, ac, aV, dJ, dK, dL, ad, P, bR, dM int32
	var C, dN, dO, dP, ae, bS, af, bT, x, dQ, ag, dR, dS, dT, aW, ah int32
	var bU, D, ai, E, dU, bV, dV, dW, bW, dX, aj, F, dY, dZ, d0, aX int32
	var d1, d2, bX, bY, bZ, Q, aY, ak, al, am, d3, an, d4, aZ, d5, d6 int32
	var d7, d8, d9, G, ea, eb, ec, ed, ee, ef, a0, a1, a2, ao, b0, b1 int32
	var eg, eh, ei, ej, ek, el, em, b2, en, eo, a3, b3, a4, a5, ep, b4 int32
	var eq, er, b5, es, et, eu, ev, ew, ex, ey, H, ez, eA, eB, b6, eC int32
	var b7, a6, a7, a8, ap, a9, eD, aq, ar, as, at, au, eE, av, eF, eG int32
	var eH, eI, eJ, aw, eK, eL, eM, eN, ax, ba, b8, bb, eO, eP, eQ, eR int32
	var eS, eT, eU, bc, eV, eW, b9, ay, eX, ca, eY, eZ, az, e0, bd, e1 int32
	var be, e2, e3, bf, bg, bh, e4, e5, cb, e6, e7, e8, cc, cd, ce, cf int32
	var e9, fa, fb, fc, fd, fe, aA, ff, fg, fh, cg, fi, ch, fj, fk, aB int32
	var fl, bi, fm, fn, fo, fp, fq, ci, fr, fs, R, cj, ft, fu, fv, fw int32
	var fx, fy, fz, bj, fA, fB, ck, S, cl, fC, fD, cm, fE, fF, fG, fH int32
	var bk, fI, cn, fJ, fK, co, cp, fL, fM, fN, fO, fP, fQ, cq, fR, fS int32
	var fT, fU, fV, T, aC, aD, aE, aF, aG, aH, fW, fX, fY, fZ, f0, f1 int32
	var bl, f2, f3, f4, aI, bm, bn, f5, f6, f7, f8, f9, ga, gb, bo, gc int32
	var cr, gd, ge, bp, gf, cs, gg, gh, ct, cu, gi, gj, gk, gl, gm, gn int32
	var bq, gp, gq, gr, gs, gt, k, l, n, o, p, q, r, s, gu, gv int32
	var gw, gx, gy, gz, v, gA, gB, gC int32
	var gD, h, gE, cv, I, aJ, br, aK, aL, t int64
	_ = e5
	z = 0
	cw = m.G1
	if cw == 2 {
		goto n
	}
	w = l0
	f = l1
	e = l2
	bs = z
	bt = z
	aM = z
	aN = z
	U = z
	h = 0
o:
	cJ = m.G1
	if cJ == 2 {
		goto p
	}
	i = z
q:
	cQ = m.G1
	if cQ == 0 {
		goto r
	}
	V = bs
	c = bt
s:
	cS = m.G1
	if cS == 0 {
		goto t
	}
	J = V
	K = aM
	L = aN
u:
	cX = m.G1
	if cX|K == 0 {
		goto v
	}
	cY = m.G1
	by = 0
	if base.B2i32(cY == by)|base.B2i32(i == by) != 0 {
		goto w
	}
	Y = U
x:
	dz = m.G1
	if dz == 0 {
		goto y
	}
	j = w
	g = Y
e:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	aU = J
	O = K
	d = L
A:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	ab = aU
C:
	dD = m.G1
	if dD|ab != 0 {
		goto D
	}
	y = d >> 1
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	ac = j
	aV = O
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
I:
	dL = m.G1
	if dL == 0 {
		goto J
	}
	ad = ac
	P = y
	bR = aV
K:
	dM = m.G1
	if dM != 0 {
		goto L
	}
	C = c + 36
M:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	dP = m.G1
	if dP == 0 {
		goto P
	}
	af = ad
	bT = P
	x = C
Q:
	dQ = m.G1
	if dQ != 0 {
		goto R
	}
	ag = c + 36
S:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
U:
	dT = m.G1
	if dT == 0 {
		goto V
	}
	D = af
	ai = f
	E = ag
W:
	dU = m.G1
	if dU|ai == 0 {
		goto X
	}
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
	cv = h
Z:
	bW = ai
	I = cv
aa:
	dX = m.G1
	if dX == 0 {
		goto ab
	}
	aj = bW
	F = e
ac:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 6) != 0 {
		goto ad
	}
	aX = aj
ae:
	d1 = m.G1
	if d1 == 0 {
		goto af
	}
	bZ = aX
ag:
	Q = D
	aY = bZ
	ak = F
	al = E
	am = x
	aJ = I
f:
	d3 = m.G1
	if d3 != 0 {
		goto ah
	}
	an = c + 36
ai:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(i == 7) != 0 {
		goto aj
	}
	b7 = al
ak:
	a6 = Q
	a7 = an
	a8 = ak
	ap = b7
	a9 = am
	br = aJ
g:
	eD = m.G1
	if eD == 0 {
		goto al
	}
	aq = a6
	ar = a7
	as = a8
	at = ap
	au = a9
	aK = br
am:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
	ch = aq
ao:
	fj = m.G1
	if fj == 0 {
		goto ap
	}
	aB = ch
aq:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(i == 9) != 0 {
		goto ar
	}
as:
	fV = m.G1
	if fV == 0 {
		goto at
	}
	T = aB
	aC = ar
	aD = as
	aE = at
	aF = au
	aG = d
	aH = g
	aL = aK
b:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 10) != 0 {
		goto au
	}
av:
	gt = m.G1
	if gt == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 40
	cA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+28))
	gD = *(*int64)(unsafe.Add(a, uint32(u)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = cB
	f = cI
	e = cC
	bs = cD
	bt = cE
	aM = cF
	aN = cG
	U = cH
	h = gD
	goto o
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = s
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = t
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 40
	m.StepsLeft = b
	return 0
p:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	i = cP
	goto q
r:
	cR = m.G0
	bu = cR - 48
	m.G0 = bu
	V = base.B2i32(w <= 0)
	c = bu
	goto s
t:
	if V != 0 {
		T = w
		aC = f
		aD = e
		aE = V
		aF = aM
		aG = aN
		aH = U
		aL = h
		goto b
	}
	bv = 2
	cT = *(*int32)(unsafe.Add(a, uint32(w<<(uint(bv)%32)+f-4)))
	cU = m.G0
	bw = 16
	aO = cU - bw
	m.G0 = aO
	m.StepsLeft = b - 1
	bx = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bx
	cV = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	m.StepsLeft = b - 1
	cW = Fn10780(m, cV)
	a = m.M
	b = m.StepsLeft
	m.G0 = aO + bw
	J = cT
	K = cW
	L = bv
	goto u
v:
	j = w
	g = 2
	goto e
w:
	aP = 0
	cZ = m.G1
	if cZ == 2 {
		goto ax
	}
	A = J
	bA = aP
ay:
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	aQ = aP
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	W = bA
	bC = aP
aC:
	de = m.G1
	if de == 0 {
		goto aD
	}
	X = W
aE:
	df = m.G1
	bD = 0
	if base.B2i32(df == bD)|base.B2i32(aQ == bD) != 0 {
		goto aF
	}
	aR = A
aG:
	di = m.G1
	if di == 0 {
		goto aH
	}
	N = aR
	bE = X
aI:
	dj = m.G1
	if dj == 0 {
		goto aJ
	}
	aS = bE
aK:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(aQ == 1) != 0 {
		goto aL
	}
	bG = N
aM:
	do = m.G1
	if do == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dy = m.G1
	if dy == 1 {
		k = w
		l = f
		n = e
		o = J
		p = K
		q = L
		r = U
		t = h
		s = 0
		goto a
	}
	Y = aT
	goto x
ax:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	A = c4
	bA = c5
	goto ay
h:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bJ
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bH
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 8
	aT = 0
	goto c
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aQ = dc
	goto aA
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	W = bB
	bC = bB & 32768
	goto aC
aD:
	if bC != 0 {
		N = A
		bE = W
		goto aI
	}
	X = int32(uint32(W)>>16) & 15
	goto aE
aF:
	m.StepsLeft = b - 1
	dg = Fn5956(m, A, X)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bH = A
		bI = X
		bJ = 0
		goto h
	}
	aR = dg
	goto aG
aH:
	aT = aR
	goto c
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aS = dk
	goto aK
aL:
	m.StepsLeft = b - 1
	dm = Fn5956(m, N, aS)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dn = m.G1
	if dn == bF {
		bH = N
		bI = aS
		bJ = bF
		goto h
	}
	bG = dm
	goto aM
aN:
	aT = bG
	goto c
y:
	bL = w - 1
	if bL != 0 {
		j = bL
		g = Y
		goto e
	}
	T = 0
	aC = f
	aD = e
	aE = J
	aF = K
	aG = L
	aH = Y
	aL = h
	goto b
z:
	bM = 1
	if uint32(bM) < uint32(j) {
		goto aO
	}
	B = bM
aP:
	if uint32(j) <= uint32(B) {
		goto aQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B<<2+f)))
	Z = dB
	aa = B + 1
aR:
	if aa+base.B2i32(uint32(aa) < uint32(j)) != j {
		T = j
		aC = f
		aD = e
		aE = aa
		aF = B
		aG = Z
		aH = g
		aL = h
		goto b
	}
	bN = 2
	aU = bN
	O = base.B2i32(Z == bN)
	d = Z
	goto A
aO:
	B = 2
	goto aP
aQ:
	Z = L
	aa = B
	goto aR
B:
	if O != 0 {
		ad = j
		P = aU
		bR = O
		goto K
	}
	ab = base.B2i32(d&1 == 0)
	goto C
D:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(i == 1) != 0 {
		goto aS
	}
	bP = ab
aT:
	y = bP
	goto E
aS:
	m.StepsLeft = b - 1
	dF = Fn7407(m, d)
	a = m.M
	b = m.StepsLeft
	bO = 1
	dG = m.G1
	if dG == bO {
		k = j
		l = f
		n = e
		o = ab
		p = O
		q = d
		r = g
		t = h
		s = bO
		goto a
	}
	bP = dF
	goto aT
F:
	bQ = base.B2i32(0 <= y)
	if 0 <= y {
		af = j
		bT = y
		x = bQ
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	dI = *(*int32)(unsafe.Add(a, _consts[15]))
	ac = dI
	aV = bQ
	goto G
H:
	m.StepsLeft = b - 1
	Fn5036(m, ac, 25235370, c)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		k = ac
		l = f
		n = e
		o = y
		p = aV
		q = d
		r = g
		t = h
		s = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	C = bR
	goto M
N:
	m.StepsLeft = b - 1
	Fn6509(m, e, ad, f, g, C)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		k = ad
		l = f
		n = e
		o = P
		p = C
		q = d
		r = g
		t = h
		s = 3
		goto a
	}
	goto O
P:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bS = base.B2i32(ae != 2)
	if ae != 2 {
		Q = ae
		aY = bS
		ak = e
		al = P
		am = C
		aJ = h
		goto f
	}
	a6 = ae
	a7 = bS
	a8 = e
	ap = P
	a9 = C
	br = h
	goto g
R:
	ag = bT
	goto S
T:
	m.StepsLeft = b - 1
	Fn6509(m, e, af, f, g, ag)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		k = af
		l = f
		n = e
		o = ag
		p = x
		q = d
		r = g
		t = h
		s = 4
		goto a
	}
	goto U
V:
	aW = 2
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ah == aW {
		a6 = ah
		a7 = f
		a8 = e
		ap = aW
		a9 = x
		br = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bU
	D = ah
	ai = base.B2i32(d&1 == bU)
	E = aW
	goto W
X:
	bV = d >> 1
	bW = bV
	I = base.I64_extend_i32_s(bV)
	goto aa
Y:
	m.StepsLeft = b - 1
	gE = Fn7435(m, d)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		k = D
		l = ai
		n = e
		o = E
		p = x
		q = d
		r = g
		t = h
		s = 5
		goto a
	}
	cv = gE
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	aj = c + 8
	F = c + 4
	goto ac
ad:
	m.StepsLeft = b - 1
	dZ = Fn5252(m, 3265, aj, F)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		k = D
		l = aj
		n = F
		o = E
		p = x
		q = d
		r = g
		t = I
		s = 6
		goto a
	}
	aX = dZ
	goto ae
af:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d2 != 0 {
		aq = D
		ar = aX
		as = F
		at = E
		au = x
		aK = I
		goto am
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bY = base.B2i32(bX != 2)
	if bX != 2 {
		Q = D
		aY = bY
		ak = F
		al = E
		am = x
		aJ = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	bZ = bY
	goto ag
ah:
	an = aY
	goto ai
aj:
	aZ = 0
	d5 = m.G1
	if d5 == 2 {
		goto aU
	}
	a0 = 3266
	a1 = an
	a2 = 3263
	ao = Q
	b0 = aZ
	b1 = aZ
aV:
	eg = m.G1
	if eg == 2 {
		goto aW
	}
	b2 = aZ
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	a4 = b0
	a5 = b1
aZ:
	ep = m.G1
	b4 = 0
	if base.B2i32(ep == b4)|base.B2i32(b2 == b4) != 0 {
		goto a0
	}
	b5 = ao
a1:
	es = m.G1
	if es == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eC = m.G1
	if eC == 1 {
		k = Q
		l = an
		n = ak
		o = al
		p = am
		q = d
		r = g
		t = aJ
		s = 7
		goto a
	}
	b7 = b6
	goto ak
aU:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 24
	d9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(G)))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(G)+20))
	a0 = ea
	a1 = eb
	a2 = ec
	ao = ed
	b0 = ef
	b1 = ee
	goto aV
a3:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a4
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 24
	b6 = 0
	goto i
aW:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	b2 = em
	goto aX
aY:
	eo = m.G0
	a3 = eo - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	b3 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = b3
	a4 = b3
	a5 = a3
	goto aZ
a0:
	m.StepsLeft = b - 1
	eq = Fn5253(m, a4, a0, a1, a2, ao)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto a3
	}
	b5 = eq
	goto a1
a2:
	m.G0 = a5 + 16
	b6 = b5
	goto i
al:
	m.G0 = c + 48
	m.StepsLeft = b
	return ap
an:
	av = 0
	eF = m.G1
	if eF == 2 {
		goto a4
	}
	ax = aq
	ba = av
	b8 = av
	bb = av
a5:
	eO = m.G1
	if eO == 2 {
		goto a6
	}
	bc = av
a7:
	eV = m.G1
	if eV == 0 {
		goto a8
	}
	ay = b8
a9:
	eX = m.G1
	ca = 0
	if base.B2i32(eX == ca)|base.B2i32(bc == ca) != 0 {
		goto ba
	}
	az = ax
bb:
	e0 = m.G1
	if e0 != 0 {
		goto bc
	}
	bd = base.B2i32(az == 0)
bd:
	e1 = m.G1
	if e1 == 0 {
		goto be
	}
	bf = az
	bg = bd
	bh = bb
bf:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(bc == 1) != 0 {
		goto bg
	}
bh:
	e7 = m.G1
	if e7 == 0 {
		goto bi
	}
d:
	e8 = m.G1
	if e8 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fi = m.G1
	if fi == 1 {
		k = aq
		l = ar
		n = as
		o = at
		p = au
		q = d
		r = g
		t = aK
		s = 8
		goto a
	}
	ch = cg
	goto ao
a4:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 16
	eJ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aw)))
	eL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = eK
	ba = eN
	b8 = eL
	bb = eM
	goto a5
k:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = cf
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cc
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ce
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	cg = 0
	goto j
a6:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bc = eU
	goto a7
a8:
	eW = m.G0
	b9 = eW - 16
	m.G0 = b9
	ay = b9
	goto a9
ba:
	m.StepsLeft = b - 1
	eY = Fn6308(m, ax)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		cc = ax
		cd = ba
		ce = bb
		cf = 0
		goto k
	}
	az = eY
	goto bb
bc:
	bd = ba
	goto bd
be:
	if bd != 0 {
		goto d
	}
	be = az + 16
	e2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if e2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn8188(m)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = be
	bg = e3
	bh = ay + 12
	goto bf
bg:
	m.StepsLeft = b - 1
	e5 = Fn8191(m, bg, bh, 0)
	a = m.M
	b = m.StepsLeft
	cb = 1
	e6 = m.G1
	if e6 == cb {
		cc = bf
		cd = bg
		ce = bh
		cf = cb
		goto k
	}
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	goto d
bj:
	m.G0 = ay + 16
	cg = 2
	goto j
ap:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = fk
	goto aq
ar:
	bi = 0
	fm = m.G1
	if fm == 2 {
		goto bk
	}
	R = aB
	cj = bi
bl:
	ft = m.G1
	if ft == 2 {
		goto bm
	}
	bj = bi
bn:
	fA = m.G1
	if fA == 0 {
		goto bo
	}
	S = cj
	cl = bi
bp:
	fC = m.G1
	if fC == 0 {
		goto bq
	}
br:
	fD = m.G1
	cm = 0
	if base.B2i32(fD == cm)|base.B2i32(bj == cm) != 0 {
		goto bs
	}
bt:
	fF = m.G1
	if fF == 0 {
		goto bu
	}
bv:
	fG = m.G1
	if fG == 0 {
		goto bw
	}
	bk = S
bx:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(bj == 1) != 0 {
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
		k = aB
		l = ar
		n = as
		o = at
		p = au
		q = d
		r = g
		t = aK
		s = 9
		goto a
	}
	goto as
bk:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 8
	fq = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(ci)))
	fs = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	R = fr
	cj = fs
	goto bl
l:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = cp
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = R
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = co
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 8
	goto bB
bm:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bj = fz
	goto bn
bo:
	fB = m.G0
	ck = fB - 16
	m.G0 = ck
	S = ck
	cl = base.B2i32(4294967287 < uint32(R-9))
	goto bp
bq:
	if cl != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5066(m, 25295284, S)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		co = S
		cp = 0
		goto l
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.StepsLeft = b - 1
	fH = Fn5220(m)
	a = m.M
	b = m.StepsLeft
	bk = fH
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5245(m, bk, R)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fJ = m.G1
	if fJ == cn {
		co = bk
		cp = cn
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
au:
	fX = m.G1
	if fX == 2 {
		goto bC
	}
	aI = T
	bm = 1
	bn = 4
bD:
	f5 = m.G1
	if f5 == 2 {
		goto bE
	}
	bo = 0
bF:
	gc = m.G1
	cr = 0
	if base.B2i32(gc == cr)|base.B2i32(bo == cr) != 0 {
		goto bG
	}
	bp = aI
bH:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(bo == 1) != 0 {
		goto bI
	}
bJ:
	gh = m.G1
	if gh == 0 {
		goto bK
	}
bL:
	gs = m.G1
	if gs == 1 {
		k = T
		l = aC
		n = aD
		o = aE
		p = aF
		q = aG
		r = aH
		t = aL
		s = 10
		goto a
	}
	goto av
bC:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	aI = f2
	bm = f3
	bn = f4
	goto bD
m:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = cu
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ct
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bn
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 12
	goto bL
bE:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bo = gb
	goto bF
bG:
	m.StepsLeft = b - 1
	gd = Fn10800(m, aI, bm, bn)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		ct = aI
		cu = 0
		goto m
	}
	bp = gd
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5210(m, bp)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gg = m.G1
	if gg == cs {
		ct = bp
		cu = cs
		goto m
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE, bF, bG, y, E int32
	var F, aK, aL, H, I, bH, bI, bJ, bK, bL, bM, bN, j, bO, bP, aM int32
	var c, J, bQ, g, bR, aN, bS, bT, i, bU, bV, bW, K, G, d, f int32
	var bX, bY, aO, bZ, z, b0, L, b1, v, A, b2, b3, b4, N, b5, aP int32
	var aQ, b6, aR, O, ae, af, P, B, aS, aT, ag, ah, aU, aV, ai, aW int32
	var aX, aY, aj, ak, Q, w, e, b7, aZ, b8, a0, b9, a1, ca, a2, cb int32
	var a3, cc, a4, cd, k, h, a5, a6, al, am, R, an, ce, a7, cf, cg int32
	var ch, ci, cj, a8, ck, cl, S, a9, cm, cn, co, cp, cq, cr, cs, ba int32
	var ct, cu, T, cv, bb, ao, cw, cx, C, cy, bc, cz, bd, cA, cB, cC int32
	var cD, cE, cF, be, cG, cH, cI, bf, cJ, bg, ap, aq, ar, U, cK, V int32
	var as, at, au, av, aw, cL, bh, bi, cM, cN, cO, cP, cQ, ax, cR, cS int32
	var cT, W, ay, az, cU, cV, cW, cX, cY, cZ, c0, aA, c1, bj, c2, c3 int32
	var aB, c4, bk, c5, c6, bl, bm, c7, c8, c9, da, db, dc, aC, dd, de int32
	var df, dg, dh, bn, aD, aE, aF, aG, aH, di, dj, X, dk, dl, dm, aI int32
	var Y, Z, aa, ab, ac, dn, do, ad, dp, dq, dr, bo, bp, bq, br, bs int32
	var bt, bu, ds, dt, aJ, du, dv, dw, l, n, o, p, q, r, s, t int32
	var dx, dy, dz, dA, dB, dC, x, dD, dE, dF int32
	var dG, dH, dI, dJ, dK int64
	D = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	y = l0
	E = l1
	F = l2
	aK = D
	aL = D
	H = D
	I = D
i:
	bH = m.G1
	if bH == 2 {
		goto j
	}
	j = D
k:
	bO = m.G1
	if bO == 0 {
		goto l
	}
	c = aK
	J = aL
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	g = J
o:
	bR = m.G1
	aN = 0
	if base.B2i32(bR == aN)|base.B2i32(j == aN) != 0 {
		goto p
	}
	i = y
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	K = E
	G = F
	d = H
	f = I
s:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	z = K
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	v = z
	A = G
w:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	N = i
y:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	aQ = N
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	al = aQ
	am = v
	R = A
	an = g
C:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	bg = al
E:
	ap = am
	aq = R
	ar = an
	U = bg
c:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	V = U
	as = ap
	at = aq
	au = ar
	av = d
	aw = f
G:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	bn = V
	aD = as
	aE = at
	aF = au
	aG = av
	aH = aw
K:
	di = m.G1
	if di == 0 {
		goto L
	}
	X = bn
M:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	dm = m.G1
	if dm == 0 {
		goto P
	}
	aI = X
	Y = aD
	Z = aE
	aa = aF
	ab = aG
	ac = aH
d:
	dn = m.G1
	if dn == 0 {
		goto Q
	}
	ad = aI
R:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(j == 6) != 0 {
		goto S
	}
T:
	dr = m.G1
	if dr == 0 {
		goto U
	}
	bo = ad
	bp = Y
	bq = Z
	br = c
	bs = aa
	bt = ab
	bu = ac
V:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	aJ = bo
X:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 7) != 0 {
		goto Y
	}
Z:
	dw = m.G1
	if dw == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 28
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = bA
	E = bG
	F = bB
	aK = bC
	aL = bD
	H = bE
	I = bF
	goto i
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = t
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = s
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 28
	m.StepsLeft = b
	return 0
j:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	j = bN
	goto k
l:
	bP = m.G0
	aM = bP - 16
	m.G0 = aM
	c = aM
	J = base.B2i32(3 <= uint32(y))
	goto m
n:
	if J != 0 {
		V = y
		as = E
		at = F
		au = J
		av = H
		aw = I
		goto G
	}
	g = c + 4
	goto o
p:
	m.StepsLeft = b - 1
	bS = Fn6677(m, F, y, E, g, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = y
		n = E
		o = F
		p = c
		q = g
		r = H
		s = I
		t = 0
		goto a
	}
	i = bS
	goto q
r:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = c + 12
	G = c + 8
	d = bV
	f = bW
	goto s
t:
	m.StepsLeft = b - 1
	bY = Fn6597(m, i, K, G)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bZ = m.G1
	if bZ == aO {
		l = i
		n = K
		o = G
		p = c
		q = g
		r = d
		s = f
		t = aO
		goto a
	}
	z = bY
	goto u
v:
	if z == 0 {
		bn = i
		aD = z
		aE = G
		aF = g
		aG = d
		aH = f
		goto K
	}
	L = d + f
	if uint32(L) < uint32(f) {
		aI = i
		Y = z
		Z = L
		aa = g
		ab = d
		ac = f
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(b1) < uint32(L) {
		aI = i
		Y = z
		Z = L
		aa = g
		ab = d
		ac = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	v = c + 12
	A = c + 8
	goto w
x:
	m.StepsLeft = b - 1
	b3 = Fn6597(m, i, v, A)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = i
		n = v
		o = A
		p = c
		q = g
		r = d
		s = f
		t = 2
		goto a
	}
	N = b3
	goto y
z:
	aP = base.B2i32(N == 0)
	if N == 0 {
		bo = aP
		bp = v
		bq = A
		br = c
		bs = g
		bt = d
		bu = f
		goto V
	}
	aQ = aP
	goto A
B:
	if d == 0 {
		ap = v
		aq = A
		ar = g
		U = 1
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aR + f
	ae = int32(uint32(d) >> 3)
	if ae == 0 {
		goto ab
	}
	af = ae & 3
	P = 0
	if 32 <= uint32(d) {
		goto ac
	}
	aU = P
	aV = P
ad:
	ai = aR + (f + aV<<3)
	aW = af
	aX = aU
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int64)(unsafe.Add(a, uint32(ai)))
	aY = base.I32_wrap_i64(base.I64_popcnt(dK)) + aX
	aj = aW - 1
	if aj != 0 {
		ai = ai + 8
		aW = aj
		aX = aY
		goto ae
	}
	ak = aj
	Q = aY
e:
	w = d & 7
	if w == 0 {
		k = ak
		h = Q
		goto b
	}
	e = O + d&-8
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aZ = base.I32_popcnt(b7) + Q
	if w == 1 {
		k = e
		h = aZ
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	a0 = base.I32_popcnt(b8) + aZ
	if w == 2 {
		k = e
		h = a0
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	a1 = base.I32_popcnt(b9) + a0
	if w == 3 {
		k = e
		h = a1
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	a2 = base.I32_popcnt(ca) + a1
	if w == 4 {
		k = e
		h = a2
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	a3 = base.I32_popcnt(cb) + a2
	if w == 5 {
		k = e
		h = a3
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	a4 = base.I32_popcnt(cc) + a3
	if w == 6 {
		k = e
		h = a4
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	k = e
	h = a4 + base.I32_popcnt(cd)
b:
	a5 = 1
	a6 = base.B2i32(1073741823 < uint32(h))
	if a6 == 0 {
		ap = k
		aq = h
		ar = O
		U = h<<(uint(a5)%32) | a5
		goto c
	}
	al = a6
	am = k
	R = h
	an = O
	goto C
ab:
	ak = v
	Q = 0
	goto e
ac:
	B = O
	aS = P
	aT = P
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int64)(unsafe.Add(a, uint32(B+24)))
	dH = *(*int64)(unsafe.Add(a, uint32(B+16)))
	dI = *(*int64)(unsafe.Add(a, uint32(B+8)))
	dJ = *(*int64)(unsafe.Add(a, uint32(B)))
	ag = base.I32_wrap_i64(base.I64_popcnt(dG)) + (base.I32_wrap_i64(base.I64_popcnt(dH)) + (base.I32_wrap_i64(base.I64_popcnt(dI)) + (base.I32_wrap_i64(base.I64_popcnt(dJ)) + aS)))
	ah = aT + 4
	if ae&536870908 != ah {
		B = B + 32
		aS = ag
		aT = ah
		goto af
	}
	if af == 0 {
		ak = af
		Q = ag
		goto e
	}
	aU = ag
	aV = ah
	goto ad
D:
	a7 = 0
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	S = R
	a9 = a7
ah:
	cm = m.G1
	if cm == 2 {
		goto ai
	}
	ba = a7
aj:
	ct = m.G1
	if ct == 0 {
		goto ak
	}
	T = a9
al:
	cv = m.G1
	bb = 0
	if base.B2i32(cv == bb)|base.B2i32(ba == bb) != 0 {
		goto am
	}
	C = T
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cJ = m.G1
	if cJ == 1 {
		l = al
		n = am
		o = R
		p = c
		q = an
		r = d
		s = f
		t = 3
		goto a
	}
	bg = bf
	goto E
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(a8)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	S = ck
	a9 = cl
	goto ah
ap:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(be))) = S
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = T
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	bf = 0
	goto f
ai:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ba = cs
	goto aj
ak:
	cu = *(*int32)(unsafe.Add(a, _consts[71]))
	T = cu
	goto al
am:
	ao = 1
	m.StepsLeft = b - 1
	cw = Fn4174(m, T, ao, ao)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == ao {
		goto ap
	}
	C = cw
	goto an
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if bc&16384 != 0 {
		goto aq
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = S
	bd = 1
ar:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = bd
	bf = C
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(C))) = bc&-16744449 | 32768
	bd = S
	goto ar
F:
	m.G0 = c + 16
	m.StepsLeft = b
	return U
H:
	bh = 0
	bi = 2
	cM = m.G1
	if cM == bi {
		goto as
	}
	W = V
	ay = bh
	az = bi
at:
	cU = m.G1
	if cU == 2 {
		goto au
	}
	aA = bh
av:
	c1 = m.G1
	bj = 0
	if base.B2i32(c1 == bj)|base.B2i32(aA == bj) != 0 {
		goto aw
	}
	aB = W
ax:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(aA == 1) != 0 {
		goto ay
	}
az:
	c6 = m.G1
	if c6 == 0 {
		goto aA
	}
aB:
	dg = m.G1
	if dg == 1 {
		l = V
		n = as
		o = at
		p = c
		q = au
		r = av
		s = aw
		t = 4
		goto a
	}
	goto I
as:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	cS = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	W = cR
	ay = cS
	az = cT
	goto at
g:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bm
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = az
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto aB
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aA = c0
	goto av
aw:
	m.StepsLeft = b - 1
	c2 = Fn10800(m, W, ay, az)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bl = W
		bm = 0
		goto g
	}
	aB = c2
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5210(m, aB)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c5 = m.G1
	if c5 == bk {
		bl = aB
		bm = bk
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dj = *(*int32)(unsafe.Add(a, _consts[70]))
	X = dj
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, X, 25376763, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		l = X
		n = aD
		o = aE
		p = c
		q = aF
		r = aG
		s = aH
		t = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	do = *(*int32)(unsafe.Add(a, _consts[15]))
	ad = do
	goto R
S:
	m.StepsLeft = b - 1
	Fn5036(m, ad, 25375846, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		l = ad
		n = Y
		o = Z
		p = c
		q = aa
		r = ab
		s = ac
		t = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dt = *(*int32)(unsafe.Add(a, _consts[70]))
	aJ = dt
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5036(m, aJ, 25376763, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		l = aJ
		n = bp
		o = bq
		p = br
		q = bs
		r = bt
		s = bu
		t = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6986(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bz, bA, bB, bC, bD, j, bE, bF, bG, bH, bI, bJ, bK, bL, f int32
	var e, aH, af, ag, aI, B, K, bM, bN, bO, bP, bQ, bR, bS, g, bT int32
	var aJ, aK, ah, c, bU, aL, bV, bW, y, bX, aM, L, E, bY, aN, bZ int32
	var N, b0, b1, b2, b3, b4, O, b5, b6, b7, b8, h, aO, aP, ai, b9 int32
	var ca, cb, cc, cd, ce, cf, aj, cg, ch, aQ, aR, P, ak, ci, aS, al int32
	var cj, aT, ck, cl, am, cm, aU, cn, co, cp, cq, aV, Q, an, ao, cr int32
	var cs, aW, ct, ap, cu, cv, aX, aY, aZ, a0, cw, cx, cy, cz, cA, cB int32
	var R, cC, cD, cE, a1, a2, cF, a3, cG, cH, a4, aq, C, cI, a5, cJ int32
	var a6, cK, d, F, k, cL, a7, a8, cM, cN, ar, cO, S, cP, T, cQ int32
	var cR, cS, cT, cU, U, cV, cW, cX, cY, V, as, at, au, cZ, c0, c1 int32
	var c2, c3, c4, c5, av, c6, c7, W, c8, a9, ba, c9, da, G, db, dc int32
	var dd, de, aw, ax, ay, df, dg, bb, dh, bc, di, bd, be, bf, bg, bh int32
	var dj, dk, dl, dm, dn, do, X, dp, dq, dr, bi, ds, z, dt, du, bj int32
	var dv, az, A, dw, dx, dy, aA, dz, aB, dA, bk, dB, Y, dC, dD, dE int32
	var bl, aC, bm, dF, bn, aD, bo, bp, dG, dH, i, bq, br, bs, H, l int32
	var aE, dI, bt, dJ, dK, Z, aa, ab, D, I, dL, dM, dN, bu, dO, bv int32
	var bw, bx, J, n, aF, dP, dQ, dR, ac, ad, ae, dS, dT, dU, by, dV int32
	var dW, dX, aG, dY, dZ, d0, d1, o, p, q, r, s, t, u, v, d2 int32
	var d3, d4, d5, d6, d7, w, d8, d9, ea int32
	_ = dZ
	x = 0
	bz = m.G1
	if bz == 2 {
		goto i
	}
	f = l0
	e = l1
	aH = x
	af = x
	ag = x
	aI = x
	B = x
	K = x
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	g = x
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	ah = aH
	c = aI
n:
	bU = m.G1
	aL = 0
	if base.B2i32(bU == aL)|base.B2i32(g == aL) != 0 {
		goto o
	}
	y = ah
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	L = af
	E = ag
r:
	bY = m.G1
	if E != 0 {
		goto s
	}
	aN = 1
t:
	if aN != 0 {
		goto u
	}
	aq = L
	C = E
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	d = e
	F = aq
	k = K
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	S = y
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	z = F
B:
	dt = m.G1
	if dt == 0 {
		goto C
	}
	az = S
	A = B
D:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	aA = az
F:
	dz = m.G1
	if dz != 0 {
		goto G
	}
	aB = base.B2i32(aA == 0)
H:
	dA = m.G1
	if dA == 0 {
		goto I
	}
	Y = aB
J:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	bl = z
L:
	aC = Y
	bm = bl
M:
	dF = m.G1
	if dF != 0 {
		goto N
	}
	bn = aC + 12
O:
	aD = bn
	bo = bm
	bp = A
P:
	dG = m.G1
	if dG == 0 {
		goto Q
	}
	Z = f
	aa = aD
	ab = bo
	D = C
	I = bp
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
	bu = Z
T:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	ac = bu
	ad = aa
	ae = ab
V:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	by = ac
X:
	dV = m.G1
	if dV == 0 {
		goto Y
	}
	aG = by
Z:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
ab:
	d1 = m.G1
	if d1 == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = bE
	e = bL
	aH = bF
	af = bG
	ag = bI
	aI = bH
	B = bJ
	K = bK
	goto j
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = v
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 32
	m.StepsLeft = b
	return
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	g = bS
	goto l
m:
	aJ = m.G0
	aK = aJ - 16
	m.G0 = aK
	ah = aJ
	c = aK
	goto n
o:
	m.StepsLeft = b - 1
	bV = Fn4561(m, e)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = f
		p = e
		q = ah
		r = af
		s = ag
		t = B
		u = K
		v = 0
		goto a
	}
	y = bV
	goto p
q:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	L = aM
	E = aM & 3145728
	goto r
s:
	aN = bY
	goto t
u:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto ae
	}
	a3 = E
af:
	cG = m.G1
	if cG != 0 {
		goto ag
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = cH
ah:
	aq = a4
	C = a3
	goto v
ae:
	N = 0
	b0 = m.G1
	if b0 == 2 {
		goto ai
	}
	h = e
	aO = N
	aP = N
	ai = N
aj:
	b9 = m.G1
	if b9 == 2 {
		goto ak
	}
	aj = N
al:
	cg = m.G1
	if cg == 0 {
		goto am
	}
	P = aO
	ak = aP
an:
	ci = m.G1
	if P != 0 {
		goto ao
	}
	aS = 1
ap:
	al = 0
	cj = m.G1
	if base.B2i32(cj == al)|base.B2i32(aj == al) != 0 {
		goto aq
	}
	aT = al
ar:
	if aT != 0 {
		goto as
	}
	am = ak
at:
	cm = m.G1
	if cm == 0 {
		goto au
	}
	Q = P
	an = am
	ao = ai
av:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(aj == 1) != 0 {
		goto aw
	}
	ap = Q
ax:
	cu = m.G1
	if cu == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = 1
	cF = m.G1
	if cF == a2 {
		o = f
		p = e
		q = y
		r = L
		s = E
		t = B
		u = K
		v = a2
		goto a
	}
	a3 = a1
	goto af
ai:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	b6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h = b5
	aO = b8
	aP = b6
	ai = b7
	goto aj
e:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aZ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	a1 = 0
	goto d
ak:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aj = cf
	goto al
am:
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = 127
	aR = int32(uint32(ch)>>22) & aQ
	P = base.B2i32(aR != aQ)
	ak = aR
	goto an
ao:
	aS = ci
	goto ap
aq:
	aT = aS
	goto ar
as:
	m.StepsLeft = b - 1
	ck = Fn4561(m, h)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aX = P
		aY = ak
		aZ = ai
		a0 = 0
		goto e
	}
	am = ck
	goto at
au:
	aU = h + 16
	m.StepsLeft = b - 1
	cn = Fn4568(m, am)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cp&32 != 0 {
		goto az
	}
	aV = aU
aA:
	Q = aV
	an = cn
	ao = co
	goto av
az:
	cq = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cq
	goto aA
aw:
	m.StepsLeft = b - 1
	cs = Fn9492(m, Q, ao, an)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ct = m.G1
	if ct == aW {
		aX = Q
		aY = an
		aZ = ao
		a0 = aW
		goto e
	}
	ap = cs
	goto ax
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cv&-3145729 | ap
	a1 = ap
	goto d
ag:
	a4 = L
	goto ah
w:
	a5 = e + 16
	if aq&8192 != 0 {
		goto aB
	}
	a6 = a5
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = cK
	F = base.B2i32(y < 13)
	k = a6
	goto x
aB:
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cJ
	goto aC
y:
	if F != 0 {
		aD = y
		bo = F
		bp = B
		goto P
	}
	a7 = 0
	if y < a7 {
		ar = a7
		goto f
	}
	a8 = y & 16777215
	cM = *(*int32)(unsafe.Add(a, _consts[56]))
	if cM <= a8 {
		ar = 0
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a8<<4)+uint32(_consts[57])))
	ar = cN
f:
	cO = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	S = cO
	goto z
A:
	T = 0
	cQ = m.G1
	if cQ == 2 {
		goto aD
	}
	V = S
	as = T
	at = T
	au = T
aE:
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	av = T
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	W = V
aI:
	c8 = m.G1
	a9 = 0
	if base.B2i32(c8 == a9)|base.B2i32(av == a9) != 0 {
		goto aJ
	}
aK:
	da = m.G1
	if da == 0 {
		goto aL
	}
	G = W
aM:
	db = m.G1
	if db == 0 {
		goto aN
	}
	aw = as
	ax = at
	ay = au
aO:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(av == 1) != 0 {
		goto aP
	}
	bc = G
aQ:
	di = m.G1
	if di == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		o = f
		p = d
		q = S
		r = F
		s = C
		t = B
		u = k
		v = 2
		goto a
	}
	z = bi
	goto B
aD:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	cW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = cV
	as = cY
	at = cW
	au = cX
	goto aE
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bh
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bd
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = be
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	bi = 0
	goto g
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	av = c5
	goto aG
aH:
	if V != 0 {
		G = V
		goto aM
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[15]))
	W = c7
	goto aI
aJ:
	ba = 0
	m.StepsLeft = b - 1
	Fn5036(m, W, 25235067, ba)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		bd = W
		be = as
		bf = at
		bg = au
		bh = ba
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	dc = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	dd = Fn12676(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	de = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aw = dd
	ax = de
	ay = dc
	goto aO
aP:
	m.StepsLeft = b - 1
	dg = Fn9473(m, ay, G, aw, ax)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dh = m.G1
	if dh == bb {
		bd = G
		be = aw
		bf = ax
		bg = ay
		bh = bb
		goto h
	}
	bc = dg
	goto aQ
aR:
	bi = bc
	goto g
C:
	du = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bj = du + 4
	dv = *(*int32)(unsafe.Add(a, uint32(bj)))
	az = bj
	A = dv
	goto D
E:
	m.StepsLeft = b - 1
	dx = Fn9383(m, A, z, c)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		o = f
		p = d
		q = az
		r = z
		s = C
		t = A
		u = k
		v = 3
		goto a
	}
	aA = dx
	goto F
G:
	aB = aA
	goto H
I:
	if aB == 0 {
		goto aS
	}
aT:
	dB = *(*int32)(unsafe.Add(a, uint32(A+12)))
	Y = dB
	goto J
aS:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= bk {
		aC = bk
		bm = z
		goto M
	}
	goto aT
K:
	m.StepsLeft = b - 1
	dD = Fn9386(m, A, z, Y)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		o = f
		p = d
		q = Y
		r = z
		s = C
		t = A
		u = k
		v = 4
		goto a
	}
	bl = dD
	goto L
N:
	bn = aC
	goto O
Q:
	dH = base.I32_div_s(C, int32(1048576))
	i = dH | aD<<2
	if uint32(i) < 128 {
		goto aU
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(i)
	bq = int32(uint32(i) >> 8)
	if uint32(i) < 16384 {
		H = bq
		l = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(bq)
	br = int32(uint32(i) >> 16)
	if uint32(i) < 2097152 {
		H = br
		l = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(br)
	bs = int32(uint32(i) >> 24)
	if uint32(i) < 268435456 {
		H = bs
		l = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bs)
	H = 0
	l = 4
b:
	aE = 1
	dI = (H<<(uint(aE)%32) | aE) << (uint(l) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-l+10))) = uint8(dI)
	bt = f + 12
	dJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	Z = dK
	aa = l + aE
	ab = 0
	D = bt
	I = c + (l ^ -1) + 11
	goto R
aU:
	H = i
	l = 0
	goto b
S:
	m.StepsLeft = b - 1
	dM = Fn9518(m, Z, I, aa)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		o = Z
		p = d
		q = aa
		r = ab
		s = D
		t = I
		u = k
		v = 5
		goto a
	}
	bu = dM
	goto T
U:
	if uint32(d) < 128 {
		J = d
		n = ab
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	bv = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		goto aV
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(bv)
	bw = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		goto aW
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(bw)
	bx = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		goto aX
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bx)
	J = 0
	n = 4
c:
	aF = 1
	dP = (J<<(uint(aF)%32) | aF) << (uint(n) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-n+15))) = uint8(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ac = dR
	ad = c + (n ^ -1) + 16
	ae = n + aF
	goto V
aV:
	J = bv
	n = 1
	goto c
aW:
	J = bw
	n = 2
	goto c
aX:
	J = bx
	n = 3
	goto c
W:
	m.StepsLeft = b - 1
	dT = Fn9518(m, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = ac
		p = d
		q = ad
		r = ae
		s = D
		t = I
		u = k
		v = 6
		goto a
	}
	by = dT
	goto X
Y:
	dW = *(*int32)(unsafe.Add(a, uint32(D)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aG = dX
	goto Z
aa:
	m.StepsLeft = b - 1
	dZ = Fn9518(m, aG, k, d)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		o = aG
		p = d
		q = ad
		r = ae
		s = D
		t = I
		u = k
		v = 7
		goto a
	}
	goto ab
ac:
	m.G0 = c + 16
	goto ad
}
func Fn7952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bI, bJ, bK, bL, bM, i, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, e, c, d, aS, aT, aU, aV, aW, aX, am, bX, bY, bZ, b0, b1 int32
	var b2, b3, l, b4, b5, aY, an, f, n, b6, aZ, a0, a1, O, W, g int32
	var j, b7, v, X, b8, a2, b9, ca, U, P, Q, cb, a3, cc, a4, cd int32
	var ce, ao, cf, ap, cg, ch, a5, ci, w, cj, ck, cl, o, cm, R, cn int32
	var a6, a7, a8, a9, Y, K, L, co, cp, ba, bb, cq, bc, S, aq, cr int32
	var N, cs, ct, cu, cv, cw, p, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var h, V, ar, Z, as, bd, be, bf, at, cG, cH, cI, cJ, cK, cL, cM int32
	var au, cN, cO, bg, cP, cQ, cR, bh, bi, cS, cT, aa, ab, av, aw, cU int32
	var bj, cV, cW, bk, cX, bl, cY, cZ, bm, c0, c1, c2, ac, ax, ay, az int32
	var c3, c4, bn, c5, bo, c6, bp, bq, br, bs, bt, c7, c8, c9, da, db int32
	var dc, q, dd, de, df, dg, dh, bu, aA, x, di, bv, bw, dj, bx, dk int32
	var ad, ae, af, dl, aB, dm, dn, aC, do, aD, aE, aF, dp, by, bz, bA int32
	var bB, aG, ag, dq, bC, aH, T, dr, bD, bE, bF, bG, ds, ah, ai, aj int32
	var dt, aI, du, dv, aJ, dw, aK, aL, aM, dx, aN, dy, r, s, y, t int32
	var z, A, dz, dA, dB, ak, dC, dD, dE, bH, dF, aO, aP, aQ, aR, dG int32
	var dH, dI, dJ, al, dK, B, C, D, E, F, G, H, I, J, dL, dM int32
	var dN, dO, dP, dQ, k, dR, dS, dT int32
	u = 0
	bI = m.G1
	if bI == 2 {
		goto i
	}
	e = l0
	c = l1
	d = l2
	aS = u
	aT = u
	aU = u
	aV = u
	aW = u
	aX = u
	am = u
j:
	bX = m.G1
	if bX == 2 {
		goto k
	}
	l = u
l:
	b4 = m.G1
	if b4 == 0 {
		goto m
	}
	an = aS
	f = aT
	n = aV
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	O = an
	W = aU
	g = aW
	j = aX
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	U = O
	P = W
	Q = am
r:
	cb = m.G1
	if U != 0 {
		goto s
	}
	a3 = 1
t:
	if a3 != 0 {
		goto u
	}
	ap = U
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	w = ap
x:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	o = P
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	a8 = w
	a9 = Q
B:
	Y = a8
	K = o
	L = a9
c:
	co = m.G1
	if co == 0 {
		goto C
	}
	S = Y
	aq = f
D:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	aA = e
	x = aq
H:
	di = m.G1
	if di == 0 {
		goto I
	}
	ad = aA
	ae = S
	af = x
J:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
	aC = af
L:
	do = m.G1
	if do == 0 {
		goto M
	}
N:
	aD = ad
	aE = ae
	aF = aC
e:
	dp = m.G1
	if dp == 0 {
		goto O
	}
	bA = aD
P:
	bB = bA
	aG = aE
	ag = aF
Q:
	dq = m.G1
	if dq == 0 {
		goto R
	}
	aH = bB
	T = c
S:
	dr = m.G1
	if dr == 0 {
		goto T
	}
	ah = aH
	ai = T
	aj = ag
U:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(l == 5) != 0 {
		goto V
	}
	aJ = ah
W:
	dw = m.G1
	if dw == 0 {
		goto X
	}
Y:
	aK = aJ
	aL = ai
	aM = aj
f:
	dx = m.G1
	if dx == 0 {
		goto Z
	}
	r = aK
	s = aL
	y = aG
	t = aM
	z = K
	A = L
b:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(l == 6) != 0 {
		goto aa
	}
	ak = g
ab:
	dC = m.G1
	if dC == 0 {
		goto ac
	}
	aO = y
	aP = z
	aQ = j
	aR = A
ad:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(l == 7) != 0 {
		goto ae
	}
af:
	dI = m.G1
	if dI == 0 {
		goto ag
	}
ah:
	al = t
d:
	dK = m.G1
	if dK == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 40
	bM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = bN
	c = bW
	d = bO
	aS = bP
	aT = bQ
	aU = bR
	aV = bS
	aW = bT
	aX = bU
	am = bV
	goto j
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = J
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = I
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 40
	m.StepsLeft = b
	return 0
k:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	l = b3
	goto l
m:
	b5 = m.G0
	aY = b5 - 16
	m.G0 = aY
	an = base.B2i32(d == 0)
	f = 1
	n = aY
	goto n
o:
	if an != 0 {
		al = f
		goto d
	}
	aZ = 4
	a0 = c + aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	O = a1
	W = base.B2i32(a1 == 0)
	g = d + aZ
	j = a0
	goto p
q:
	if W != 0 {
		Y = O
		K = W
		L = am
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	X = base.B2i32(v == 0)
	if v == 0 {
		Y = O
		K = v
		L = X
		goto c
	}
	b8 = base.B2i32(O == v)
	if O == v {
		r = e
		s = c
		y = b8
		t = f
		z = v
		A = X
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b9 = base.B2i32(a2 == 0)
	if a2 == 0 {
		r = e
		s = c
		y = b9
		t = f
		z = v
		A = X
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+8)))
	U = ca
	P = v
	Q = X
	goto r
s:
	a3 = cb
	goto t
u:
	cc = m.G1
	a4 = 0
	if base.B2i32(cc == a4)|base.B2i32(l == a4) != 0 {
		goto aj
	}
	ao = U
ak:
	cf = m.G1
	if cf == 0 {
		r = e
		s = c
		y = ao
		t = f
		z = P
		A = Q
		goto b
	}
	ap = ao
	goto v
aj:
	m.StepsLeft = b - 1
	cd = Fn7966(m, d)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		B = e
		C = c
		D = U
		E = f
		F = P
		G = g
		H = j
		I = Q
		J = 0
		goto a
	}
	ao = cd
	goto ak
w:
	m.StepsLeft = b - 1
	ch = Fn7966(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	ci = m.G1
	if ci == a5 {
		B = e
		C = c
		D = ap
		E = f
		F = P
		G = g
		H = j
		I = Q
		J = a5
		goto a
	}
	w = ch
	goto x
y:
	m.StepsLeft = b - 1
	ck = Fn7966(m, d)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		B = e
		C = c
		D = w
		E = f
		F = P
		G = g
		H = j
		I = Q
		J = 2
		goto a
	}
	o = ck
	goto z
A:
	R = base.B2i32(w == o)
	if R == 0 {
		goto al
	}
	a7 = base.B2i32(w == 1)
	if w == 1 {
		r = e
		s = c
		y = a7
		t = f
		z = o
		A = R
		goto b
	}
	a8 = a7
	a9 = R
	goto B
al:
	cn = base.B2i32(w == 1)
	if w == 1 {
		r = e
		s = c
		y = cn
		t = f
		z = o
		A = R
		goto b
	}
	a6 = base.B2i32(o != 1)
	if o != 1 {
		Y = a6
		K = o
		L = R
		goto c
	}
	r = e
	s = c
	y = a6
	t = f
	z = o
	A = R
	goto b
C:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(cp+ba)))
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(cq+ba)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	S = bc
	aq = bb
	goto D
E:
	N = 0
	cs = m.G1
	if cs == 2 {
		goto am
	}
	h = e
	V = N
	ar = 25353464
	Z = n
	as = N
	bd = N
	be = N
	bf = N
	at = N
an:
	cG = m.G1
	if cG == 2 {
		goto ao
	}
	au = N
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
	aa = V
	ab = bd
	av = be
	aw = bf
ar:
	cU = m.G1
	bj = 0
	if base.B2i32(cU == bj)|base.B2i32(au == bj) != 0 {
		goto as
	}
	bk = aa
at:
	cX = m.G1
	if cX == 0 {
		goto au
	}
	ac = h
	ax = bk
	ay = as
	az = at
av:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(au == 1) != 0 {
		goto aw
	}
	bo = ac
ax:
	c6 = m.G1
	if c6 == 0 {
		goto ay
	}
g:
	dg = m.G1
	if dg == 1 {
		B = e
		C = c
		D = S
		E = aq
		F = K
		G = g
		H = j
		I = L
		J = 3
		goto a
	}
	goto F
am:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 36
	cw = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(p)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = cx
	V = cF
	ar = cy
	Z = cz
	as = cA
	bd = cB
	be = cC
	bf = cD
	at = cE
	goto an
h:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bt
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bs
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 36
	goto g
ao:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	au = cM
	goto ap
aq:
	cO = m.G0
	bg = cO - 16
	m.G0 = bg
	if V != 0 {
		goto az
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h+40)))
	cR = *(*int32)(unsafe.Add(a, uint32(h+36)))
	bh = cQ - cR
	bi = h + 144
aA:
	cS = *(*int32)(unsafe.Add(a, uint32(bi)))
	cT = *(*int32)(unsafe.Add(a, uint32(h+180)))
	aa = cT
	ab = bg
	av = bh
	aw = cS
	goto ar
az:
	cP = *(*int32)(unsafe.Add(a, uint32(V+12)))
	bh = cP
	bi = V + 8
	goto aA
as:
	m.StepsLeft = b - 1
	cV = Fn6278(m, aa)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		bp = h
		bq = aa
		br = as
		bs = at
		bt = 0
		goto h
	}
	bk = cV
	goto at
au:
	bl = h + 240
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	cZ = cY | 4096
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(cZ)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	bm = h + 260
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h+152)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h+156)))
	ac = c2
	ax = bm
	ay = c0
	az = c1
	goto av
aw:
	m.StepsLeft = b - 1
	c4 = Fn5035(m, ay, az, aw, av, ac, ar, Z)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c5 = m.G1
	if c5 == bn {
		bp = ac
		bq = ax
		br = ay
		bs = az
		bt = bn
		goto h
	}
	bo = c4
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo
	m.G0 = ab + 16
	goto g
G:
	bu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aA = base.B2i32(bu <= 0)
	x = bu
	goto H
I:
	if aA == 0 {
		goto aB
	}
	dj = base.B2i32(0 <= x)
	if 0 <= x {
		bB = dj
		aG = S
		ag = x
		goto Q
	}
	bx = c + 12
	dk = *(*int32)(unsafe.Add(a, uint32(bx)))
	ad = bx
	ae = dk
	af = x + 1
	goto J
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = base.B2i32(bv == 1)
	if bv == 1 {
		aD = bw
		aE = S
		aF = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aD = bw
	aE = S
	aF = x
	goto e
K:
	aB = 1
	m.StepsLeft = b - 1
	dm = Fn5798(m, ae, aB, aB, af)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == aB {
		B = ad
		C = c
		D = ae
		E = af
		F = K
		G = g
		H = j
		I = L
		J = 4
		goto a
	}
	aC = dm
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC
	goto N
O:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(by)
	bA = bz
	goto P
R:
	bC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aH = base.B2i32(bC <= 0)
	T = bC
	goto S
T:
	if aH == 0 {
		goto aC
	}
	bF = 0
	if bF <= T {
		al = bF
		goto d
	}
	bG = d + 12
	ds = *(*int32)(unsafe.Add(a, uint32(bG)))
	ah = ds
	ai = T + 1
	aj = bG
	goto U
aC:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = base.B2i32(bD == 1)
	if bD == 1 {
		aK = bE
		aL = T
		aM = ag
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aK = bE
	aL = T
	aM = ag
	goto f
V:
	aI = 1
	m.StepsLeft = b - 1
	du = Fn5798(m, ah, aI, aI, ai)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == aI {
		B = ah
		C = ai
		D = aG
		E = aj
		F = K
		G = g
		H = j
		I = L
		J = 5
		goto a
	}
	aJ = du
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ
	goto Y
Z:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aN
	dy = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(aN)
	al = aN
	goto d
aa:
	m.StepsLeft = b - 1
	dA = Fn7966(m, d)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		B = r
		C = s
		D = y
		E = t
		F = z
		G = g
		H = j
		I = A
		J = 6
		goto a
	}
	ak = dA
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ak
	dD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bH = 12
	dF = *(*int32)(unsafe.Add(a, uint32(d+bH)))
	aO = dF
	aP = dD
	aQ = dE
	aR = n + bH
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn7991(m, r, s, aO, aP, aQ, ak, aR)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		B = r
		C = s
		D = aO
		E = t
		F = aP
		G = ak
		H = aQ
		I = aR
		J = 7
		goto a
	}
	goto af
ag:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	goto ah
ai:
	m.G0 = n + 16
	m.StepsLeft = b
	return al
}
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cb, cc, cd, ce, cf, g, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, l, n, e, be, bf, az, Y, Z, A, B, cq, cr, cs, ct, cu int32
	var cv, cw, h, cx, cy, bg, aa, o, cz, cA, cB, bh, aA, bi, cC, cD int32
	var ab, c, cE, cF, ac, cG, bj, bk, cH, cI, bl, K, d, cJ, L, cK int32
	var bm, bn, aB, ad, ae, f, i, j, cL, af, aC, aD, cM, bo, cN, cO int32
	var bp, cP, bq, cQ, aE, br, N, cR, bs, cS, cT, ag, ah, ai, H, cU int32
	var bt, cV, cW, cX, cY, cZ, aF, c0, c1, c2, aG, aj, bu, c3, ak, c4 int32
	var c5, c6, c7, c8, c9, da, db, bv, bw, dc, dd, al, de, bx, df, by int32
	var aH, dg, dh, di, dj, dk, dl, aI, dm, dn, do, bz, dp, C, dq, dr int32
	var am, ds, bA, dt, du, bB, aJ, bC, dv, dw, O, an, dx, dy, dz, dA int32
	var dB, dC, D, dD, dE, dF, dG, dH, dI, dJ, ao, aK, aL, aM, aN, aO int32
	var aP, dK, dL, dM, dN, dO, dP, dQ, dR, bD, dS, dT, bE, dU, dV, dW int32
	var dX, dY, dZ, d0, E, d1, d2, d3, bF, d4, aQ, d5, bG, ap, d6, aq int32
	var P, I, d7, d8, d9, ar, ea, bH, aR, bI, eb, bJ, bK, ec, ed, as int32
	var at, au, ee, ef, eg, eh, ei, ej, F, ek, el, em, en, eo, ep, eq int32
	var av, aS, aT, aU, aV, aW, aX, er, es, et, eu, ev, ew, ex, ey, bL int32
	var ez, eA, bM, eB, eC, eD, eE, eF, eG, eH, G, eI, eJ, eK, bN, eL int32
	var bO, bP, bQ, aY, bR, eM, aw, aZ, a0, a1, a2, a3, a4, a5, a6, eN int32
	var eO, eP, eQ, eR, eS, a7, eT, eU, eV, ax, a8, a9, eW, eX, eY, eZ int32
	var e0, e1, e2, ba, e3, bS, e4, e5, bb, e6, bT, e7, e8, bU, bV, e9 int32
	var fa, fb, fc, fd, fe, bc, ff, fg, fh, fi, fj, Q, R, J, S, T int32
	var U, V, W, X, fk, fl, fm, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var fn, b5, fo, fp, fq, fr, fs, b6, ft, fu, bd, ay, fv, fw, fx, fy int32
	var fz, fA, fB, b7, fC, fD, b8, fE, b9, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, ca, fN, fO, fP, fQ, fR, p, q, r, s, t, u, v, w, x int32
	var y, fS, fT, fU, fV, fW, fX, k, fY, fZ, f0 int32
	z = 0
	cb = m.G1
	if cb == 2 {
		goto j
	}
	l = l0
	n = l1
	e = l2
	be = z
	bf = z
	az = z
	Y = z
	Z = z
	A = z
	B = z
k:
	cq = m.G1
	if cq == 2 {
		goto l
	}
	h = z
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	aa = be
	o = bf
o:
	cz = m.G1
	if cz == 0 {
		goto p
	}
	ab = aa
	c = az
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	ac = ab
s:
	cG = m.G1
	bj = 0
	if base.B2i32(cG == bj)|base.B2i32(h == bj) != 0 {
		goto t
	}
	bl = Y
u:
	K = ac
	d = bl
v:
	cJ = m.G1
	if cJ == 0 {
		goto w
	}
	aB = l
	ad = n
	ae = K
	f = Z
	i = A
	j = B
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	aD = aB
z:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	bp = aD
D:
	cP = m.G1
	if cP == 0 {
		goto E
	}
	ag = bp
	ah = ad
	ai = e
	H = ae
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	C = ah
H:
	dq = m.G1
	if dq == 0 {
		goto I
	}
	am = ag
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	O = am
	an = ai
L:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	aQ = an
N:
	d5 = m.G1
	if d5 == 0 {
		bP = O
		bQ = C
		aY = aQ
		bR = H
		goto O
	}
	bG = O
	ap = aQ
P:
	d6 = m.G1
	if d6 == 0 {
		goto Q
	}
	aq = bG
	P = C
	I = H
R:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
	as = aq
	at = P
	au = ap
V:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	bO = au
X:
	bP = as
	bQ = at
	aY = bO
	bR = I
O:
	eM = m.G1
	if eM == 0 {
		goto Y
	}
	aw = bP
	aZ = bQ
	a0 = aY
	a1 = bR
	a2 = c
	a3 = d
	a4 = f
	a5 = i
	a6 = j
Z:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	fj = m.G1
	if fj == 0 {
		goto ac
	}
	Q = aw
	R = aZ
	J = a0
	S = a1
	T = a2
	U = a3
	V = a4
	W = a5
	X = a6
c:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
ae:
	fm = m.G1
	if fm == 0 {
		goto af
	}
	bW = Q
	bX = R
	bY = J
	bZ = S
	b0 = T
	b1 = U
	b2 = V
	b3 = W
	b4 = X
ag:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 8) != 0 {
		goto ah
	}
ai:
	fR = m.G1
	if fR == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 40
	cf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+32))
	co = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = cg
	n = cp
	e = ch
	be = ci
	bf = cj
	az = ck
	Y = cl
	Z = cm
	A = cn
	B = co
	goto k
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = y
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = x
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 40
	m.StepsLeft = b
	return 0
l:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	h = cw
	goto m
n:
	cy = m.G0
	bg = cy - 16
	m.G0 = bg
	aa = base.B2i32(l <= 0)
	o = bg
	goto o
p:
	if aa != 0 {
		aw = l
		aZ = n
		a0 = e
		a1 = aa
		a2 = az
		a3 = Y
		a4 = Z
		a5 = A
		a6 = B
		goto Z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	cB = m.G0
	bh = 16
	aA = cB - bh
	m.G0 = aA
	m.StepsLeft = b - 1
	bi = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bi
	cC = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	m.StepsLeft = b - 1
	cD = Fn10781(m, cC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + bh
	ab = base.B2i32(cD != 0)
	c = cA
	goto q
r:
	if ab == 0 {
		K = ab
		d = 2
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, _consts[72]))
	ac = cF
	goto s
t:
	bk = 0
	m.StepsLeft = b - 1
	cH = Fn8053(m, ac, bk)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		p = l
		q = n
		r = e
		s = ac
		t = c
		u = Y
		v = Z
		w = A
		x = B
		y = bk
		goto a
	}
	bl = cH
	goto u
w:
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = L
	if e == 0 {
		Q = l
		R = n
		J = e
		S = K
		T = c
		U = d
		V = L
		W = A
		X = B
		goto c
	}
	if e&3 != 0 {
		Q = l
		R = n
		J = e
		S = K
		T = c
		U = d
		V = L
		W = A
		X = B
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if cK&31 != 12 {
		Q = l
		R = n
		J = e
		S = K
		T = c
		U = d
		V = L
		W = A
		X = B
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bn = bm & -2
	aB = bn
	ad = bm
	ae = bn
	f = L
	i = n + 4
	j = l - 1
	goto x
y:
	af = aB
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 27855664 {
		bp = af
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if aC != 0 {
		af = aC
		goto ak
	}
	aD = aC
	goto z
A:
	m.StepsLeft = b - 1
	Fn5076(m, ae, 27855664)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cN = m.G1
	if cN == bo {
		p = aD
		q = ad
		r = e
		s = ae
		t = c
		u = d
		v = f
		w = i
		x = j
		y = bo
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bq = e + 20
	if ad&1 == 0 {
		goto al
	}
	aE = bq
am:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	N = c + 4
b:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	bs = aE + 16
	cS = *(*int32)(unsafe.Add(a, uint32(bs)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+12)))
	ag = bs
	ah = cR
	ai = aE
	H = cT
	goto F
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	aE = cQ
	goto am
d:
	switch c {
	case 0:
		N = 28506244
		goto b
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if c&1 != 0 {
		goto ap
	}
	br = 28507740
aq:
	N = br
	goto b
ao:
	N = 28506240
	goto b
an:
	N = 28506236
	goto b
ap:
	br = 28506172
	goto aq
G:
	bt = 0
	cV = m.G1
	if cV == 2 {
		goto ar
	}
	aG = ah
	aj = H
	bu = bt
as:
	c3 = m.G1
	if c3 != 0 {
		goto at
	}
	ak = 0
au:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto av
	}
	bv = bt
aw:
	if base.B2i32(c4 == 0)|base.B2i32(bv == 0) != 0 {
		goto ax
	}
	al = aj
ay:
	de = m.G1
	if de == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dp = m.G1
	if dp == 1 {
		p = ag
		q = ah
		r = ai
		s = H
		t = c
		u = d
		v = f
		w = i
		x = j
		y = 2
		goto a
	}
	C = bz
	goto H
aA:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bw
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ak
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	bz = 0
	goto e
ar:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = c0
	aj = c1
	bu = c2
	goto as
at:
	ak = bu
	goto au
av:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bv = db
	goto aw
ax:
	bw = 0
	m.StepsLeft = b - 1
	dc = Fn10825(m, aG, aj, bw)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aA
	}
	al = dc
	goto ay
az:
	if al == 0 {
		aH = ak
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bx == 0 {
		aH = ak
		goto f
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if df&15 != 7 {
		goto aB
	}
	by = 0
aC:
	aH = by
f:
	bz = aH
	goto e
aB:
	by = al
	goto aC
I:
	dr = *(*int32)(unsafe.Add(a, uint32(ag)))
	am = base.B2i32(C != dr)
	goto J
K:
	if am != 0 {
		bG = am
		ap = ai
		goto P
	}
	if d != 2 {
		goto aD
	}
	bA = 0
aE:
	*(*int32)(unsafe.Add(a, uint32(f+80))) = bA
	dt = *(*int32)(unsafe.Add(a, uint32(C+12)))
	du = m.G0
	bB = 16
	aJ = du - bB
	m.G0 = aJ
	m.StepsLeft = b - 1
	bC = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bC
	dv = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dw = Fn10780(m, dv)
	a = m.M
	b = m.StepsLeft
	m.G0 = aJ + bB
	O = dt
	an = base.B2i32(dw != 0)
	goto L
aD:
	bA = d
	goto aE
M:
	dy = m.G1
	if dy == 2 {
		goto aF
	}
	ao = f
	aK = c
	aL = O
	aM = j
	aN = i
	aO = C
	aP = an
aG:
	dK = m.G1
	dL = m.G1
	if dL == 2 {
		goto aH
	}
	bD = 0
aI:
	if base.B2i32(dK == 0)|base.B2i32(bD == 0) != 0 {
		goto aJ
	}
	bE = ao
aK:
	dU = m.G1
	if dU == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d4 = m.G1
	if d4 == 1 {
		p = O
		q = C
		r = an
		s = H
		t = c
		u = d
		v = f
		w = i
		x = j
		y = 3
		goto a
	}
	aQ = bF
	goto N
aF:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 28
	dC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	dE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ao = dD
	aK = dE
	aL = dF
	aM = dG
	aN = dH
	aO = dI
	aP = dJ
	goto aG
aM:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = aP
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 28
	bF = 0
	goto g
aH:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bD = dR
	goto aI
aJ:
	m.StepsLeft = b - 1
	dS = Fn10858(m, ao, aK, aL, aM, aN, aO, aP)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aM
	}
	bE = dS
	goto aK
aL:
	bF = bE
	goto g
Q:
	aq = o + 12
	P = o + 8
	I = o + 4
	goto R
S:
	m.StepsLeft = b - 1
	Fn8162(m, ap, c, aq, P, I, o, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		p = aq
		q = P
		r = ap
		s = I
		t = c
		u = d
		v = f
		w = i
		x = j
		y = 4
		goto a
	}
	goto T
U:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	ea = m.G0
	bH = 16
	aR = ea - bH
	m.G0 = aR
	m.StepsLeft = b - 1
	bI = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bI
	eb = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	m.StepsLeft = b - 1
	bJ = Fn10780(m, eb)
	a = m.M
	b = m.StepsLeft
	m.G0 = aR + bH
	if d != 2 {
		goto aN
	}
	bK = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(f+80))) = bK
	ec = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if ec == 0 {
		bW = bJ
		bX = P
		bY = ar
		bZ = I
		b0 = c
		b1 = d
		b2 = f
		b3 = i
		b4 = j
		goto ag
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	as = base.B2i32(bJ != 0)
	at = ed
	au = ar
	goto V
aN:
	bK = d
	goto aO
W:
	ef = m.G1
	if ef == 2 {
		goto aP
	}
	av = f
	aS = c
	aT = at
	aU = j
	aV = i
	aW = au
	aX = as
aQ:
	er = m.G1
	es = m.G1
	if es == 2 {
		goto aR
	}
	bL = 0
aS:
	if base.B2i32(er == 0)|base.B2i32(bL == 0) != 0 {
		goto aT
	}
	bM = av
aU:
	eB = m.G1
	if eB == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eL = m.G1
	if eL == 1 {
		p = as
		q = at
		r = au
		s = I
		t = c
		u = d
		v = f
		w = i
		x = j
		y = 5
		goto a
	}
	bO = bN
	goto X
aP:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 28
	ej = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	el = *(*int32)(unsafe.Add(a, uint32(F)+4))
	em = *(*int32)(unsafe.Add(a, uint32(F)+8))
	en = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(F)+24))
	av = ek
	aS = el
	aT = em
	aU = en
	aV = eo
	aW = ep
	aX = eq
	goto aQ
aW:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(G))) = av
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aX
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 28
	bN = 0
	goto h
aR:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bL = ey
	goto aS
aT:
	m.StepsLeft = b - 1
	ez = Fn10858(m, av, aS, aT, aU, aV, aW, aX)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto aW
	}
	bM = ez
	goto aU
aV:
	bN = bM
	goto h
Y:
	m.G0 = o + 16
	m.StepsLeft = b
	return aY
aa:
	eO = m.G1
	if eO == 2 {
		goto aX
	}
	ax = aw
	a8 = 1
	a9 = -1
aY:
	eW = m.G1
	if eW == 2 {
		goto aZ
	}
	ba = 0
a0:
	e3 = m.G1
	bS = 0
	if base.B2i32(e3 == bS)|base.B2i32(ba == bS) != 0 {
		goto a1
	}
	bb = ax
a2:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(ba == 1) != 0 {
		goto a3
	}
a4:
	e8 = m.G1
	if e8 == 0 {
		goto a5
	}
a6:
	fi = m.G1
	if fi == 1 {
		p = aw
		q = aZ
		r = a0
		s = a1
		t = a2
		u = a3
		v = a4
		w = a5
		x = a6
		y = 6
		goto a
	}
	goto ab
aX:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	eU = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ax = eT
	a8 = eU
	a9 = eV
	goto aY
i:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bV
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bU
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = a9
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 12
	goto a6
aZ:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ba = e2
	goto a0
a1:
	m.StepsLeft = b - 1
	e4 = Fn10800(m, ax, a8, a9)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		bU = ax
		bV = 0
		goto i
	}
	bb = e4
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5210(m, bb)
	a = m.M
	b = m.StepsLeft
	bT = 1
	e7 = m.G1
	if e7 == bT {
		bU = bb
		bV = bT
		goto i
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn5077(m, J, 25282067)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		p = Q
		q = R
		r = J
		s = S
		t = T
		u = U
		v = V
		w = W
		x = X
		y = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	b5 = 0
	fo = m.G1
	if fo == 2 {
		goto a7
	}
	bd = 25345935
	ay = b5
a8:
	fv = m.G1
	if fv == 2 {
		goto a9
	}
	b7 = b5
ba:
	fC = m.G1
	if fC == 0 {
		goto bb
	}
bc:
	fE = m.G1
	b9 = 0
	if base.B2i32(fE == b9)|base.B2i32(b7 == b9) != 0 {
		goto bd
	}
be:
	fG = m.G1
	if fG == 0 {
		goto bf
	}
bg:
	fQ = m.G1
	if fQ == 1 {
		p = bW
		q = bX
		r = bY
		s = bZ
		t = b0
		u = b1
		v = b2
		w = b3
		x = b4
		y = 8
		goto a
	}
	goto ai
a7:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(b6)))
	fu = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	bd = ft
	ay = fu
	goto a8
bh:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = bd
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ay
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 8
	goto bg
a9:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	b7 = fB
	goto ba
bb:
	fD = m.G0
	b8 = fD - 16
	m.G0 = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = ay
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5064(m, bd, ay)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bh
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8302(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bG, bH, bI, bJ, bK, t, bL, bM, bN, bO, bP, bQ, bR, d, s int32
	var aK, F, G, aL, ak, bS, bT, bU, bV, bW, bX, bY, e, bZ, aM, H int32
	var x, b0, aN, al, b1, aO, am, b2, b3, b4, b5, b6, an, b7, b8, b9 int32
	var I, aP, aQ, ca, cb, cc, cd, ce, cf, cg, aR, ch, ci, aS, ao, r int32
	var cj, ap, aT, aq, aU, aV, ck, y, aW, cl, ar, as, cm, cn, at, aX int32
	var aY, co, aZ, a0, cp, au, cq, a1, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, av, cA, cB, cC, cD, cE, a2, cF, J, K, cG, a3, a4, L, a5 int32
	var N, a6, z, cH, cI, cJ, O, cK, a7, cL, cM, a8, P, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, cN, bi, bj, cO, bk, g, bl, bm, bn, bo int32
	var f, h, cP, cQ, bp, cR, p, c, cS, cT, Q, cU, cV, cW, aw, cX int32
	var cY, R, cZ, c0, c1, ax, c2, c3, S, c4, c5, c6, ay, c7, c8, T int32
	var c9, da, db, az, dc, dd, U, de, df, dg, aA, dh, di, V, dj, dk int32
	var dl, W, dm, dn, do, X, A, dp, aB, dq, dr, ds, dt, du, B, dv int32
	var dw, dx, dy, dz, Y, bq, Z, br, bs, dA, dB, dC, dD, dE, dF, dG int32
	var aC, dH, dI, bt, C, aD, bu, bv, dJ, bw, aa, ab, dK, ac, dL, dM int32
	var dN, bx, ad, ae, dO, by, dP, bz, dQ, dR, bA, bB, bC, bD, dS, dT int32
	var dU, dV, dW, dX, D, dY, dZ, d0, d1, d2, aE, af, d3, d4, ag, d5 int32
	var d6, d7, aF, ah, d8, d9, ai, ea, eb, ec, E, bE, ed, ee, w, ef int32
	var eg, eh, ei, aj, ej, ek, el, aG, aH, em, en, aI, eo, ep, q, eq int32
	var aJ, bF, er, i, j, k, l, n, o, es, et, eu, ev, ew, ex, u int32
	var ey, ez, eA int32
	_ = cr
	v = 0
	bG = m.G1
	if bG == 2 {
		goto i
	}
	d = l0
	s = l1
	aK = v
	F = v
	G = v
	aL = v
	ak = v
j:
	bS = m.G1
	if bS == 2 {
		goto k
	}
	e = v
l:
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	H = aK
	x = aL
n:
	b0 = m.G1
	if H != 0 {
		goto o
	}
	aN = 1
p:
	al = 0
	b1 = m.G1
	if base.B2i32(b1 == al)|base.B2i32(e == al) != 0 {
		goto q
	}
	aO = al
r:
	if aO != 0 {
		goto s
	}
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	J = H
	K = ak
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	a4 = J
	L = F
	a5 = x
x:
	N = a4
	a6 = G
	z = a5
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto z
	}
	O = a6
A:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	cM = m.G1
	if cM == 0 {
		goto D
	}
	bb = N
	bc = O
	bd = z
E:
	be = bb
	bf = L
	bg = bc
	bh = bd
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	bk = be
	g = bf
	bl = bh
	bm = K
H:
	bn = bk
	bo = bg
	f = bl
	h = bm
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto J
	}
	p = bn
	c = bo
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	Q = p
M:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	cW = m.G1
	if cW == 0 {
		q = c
		goto b
	}
	aw = Q
P:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	R = aw
R:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	c1 = m.G1
	if c1 == 0 {
		q = c
		goto b
	}
	ax = R
U:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
	S = ax
W:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	c6 = m.G1
	if c6 == 0 {
		q = c
		goto b
	}
	ay = S
Z:
	c7 = m.G1
	if c7 == 0 {
		goto aa
	}
	T = ay
ab:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	db = m.G1
	if db == 0 {
		q = c
		goto b
	}
	az = T
ae:
	dc = m.G1
	if dc == 0 {
		goto af
	}
	U = az
ag:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
ai:
	dg = m.G1
	if dg == 0 {
		q = c
		goto b
	}
	aA = U
aj:
	dh = m.G1
	if dh == 0 {
		goto ak
	}
	V = aA
al:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
an:
	dl = m.G1
	if dl == 0 {
		q = c
		goto b
	}
	W = V
ao:
	dm = m.G1
	if dm == 0 {
		goto ap
	}
	X = W
	A = c
aq:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
as:
	d2 = m.G1
	if d2 == 0 {
		q = A
		goto b
	}
	aE = X
	af = A
at:
	d3 = m.G1
	if d3 == 0 {
		goto au
	}
	ag = aE
av:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
ax:
	d7 = m.G1
	if d7 == 0 {
		q = af
		goto b
	}
	aF = ag
	ah = af
ay:
	d8 = m.G1
	if d8 == 0 {
		goto az
	}
	ai = aF
aA:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
aC:
	ec = m.G1
	if ec == 0 {
		q = ah
		goto b
	}
	E = ai
	bE = ah
aD:
	ed = m.G1
	if ed == 0 {
		goto aE
	}
	w = bE
aF:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 11) != 0 {
		goto aG
	}
aH:
	eh = m.G1
	if eh == 0 {
		goto aI
	}
	aj = E
aJ:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 12) != 0 {
		goto aK
	}
aL:
	el = m.G1
	if el == 0 {
		q = w
		goto b
	}
	aG = aj
	aH = w
aM:
	em = m.G1
	if em == 0 {
		goto aN
	}
	aI = aG
aO:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
aQ:
	q = aH
b:
	eq = m.G1
	if eq == 0 {
		goto aR
	}
c:
	m.StepsLeft = b
	return
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 28
	bK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+24))
	d = bL
	s = bM
	aK = bN
	F = bR
	G = bO
	aL = bP
	ak = bQ
	goto j
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = o
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 28
	m.StepsLeft = b
	return
k:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	e = bY
	goto l
m:
	if s == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s+32)))
	H = base.B2i32(aM == 0)
	x = aM
	goto n
o:
	aN = b0
	goto p
q:
	aO = aN
	goto r
s:
	am = 0
	b2 = m.G1
	if b2 == 2 {
		goto aS
	}
	I = x
	aP = am
	aQ = am
aT:
	ca = m.G1
	if ca == 2 {
		goto aU
	}
	aR = am
aV:
	ch = m.G1
	if ch == 0 {
		goto aW
	}
	ao = aP
	r = aQ
aX:
	cj = m.G1
	if cj == 0 {
		goto aY
	}
	au = ao
aZ:
	cq = m.G1
	a1 = 0
	if base.B2i32(cq == a1)|base.B2i32(aR == a1) != 0 {
		goto a0
	}
e:
	ct = m.G1
	if ct == 0 {
		goto a1
	}
f:
	cD = m.G1
	if cD == 1 {
		i = H
		j = F
		k = G
		l = x
		n = ak
		o = 0
		goto a
	}
	goto t
aS:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	b8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	I = b7
	aP = b9
	aQ = b8
	goto aT
a2:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	goto f
aU:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aR = cg
	goto aV
aW:
	ci = m.G0
	aS = ci - 16
	m.G0 = aS
	ao = base.B2i32(I == 0)
	r = aS
	goto aX
aY:
	if ao != 0 {
		goto e
	}
	ap = 0
	aT = *(*int32)(unsafe.Add(a, _consts[53]))
	if aT == ap {
		goto a3
	}
	y = aT
a4:
	aW = y + 156
	if y != 0 {
		goto a5
	}
a6:
	ar = y
	as = aW
g:
	m.StepsLeft = b - 1
	cm = Fn5582(m, ar)
	a = m.M
	b = m.StepsLeft
	at = as
	aX = cm
a7:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	aY = *(*int32)(unsafe.Add(a, uint32(at)))
	if aY != 0 {
		goto a8
	}
	aZ = 0
a9:
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+13)) = uint16(a0)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(a0)
	cp = aZ & 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(cp)
	au = r + 4
	goto aZ
ba:
	cn = *(*int32)(unsafe.Add(a, uint32(y+328)))
	at = aW
	aX = cn
	goto a7
a3:
	m.StepsLeft = b - 1
	aq = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	aU = 156
	if aq == 0 {
		ar = ap
		as = aU
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if aV == 0 {
		ar = ap
		as = aU
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	y = ck
	goto a4
a5:
	cl = *(*int32)(unsafe.Add(a, _consts[63]))
	if cl == 0 {
		goto ba
	}
	goto a6
a8:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aY+8))))
	aZ = co
	goto a9
a0:
	m.StepsLeft = b - 1
	cr = Fn9404(m, I, 2805, au)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto a2
	}
	goto e
a1:
	m.G0 = r + 16
	goto f
u:
	a2 = s + 20
	cF = *(*int32)(unsafe.Add(a, uint32(a2)))
	J = base.B2i32(cF == 0)
	K = a2
	goto v
w:
	if J != 0 {
		be = J
		bf = F
		bg = G
		bh = x
		goto F
	}
	a3 = 0
	a4 = a3
	L = s + 16
	a5 = a3
	goto x
z:
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	cJ = *(*int32)(unsafe.Add(a, uint32(z+cI)))
	O = cJ
	goto A
B:
	m.StepsLeft = b - 1
	Fn5671(m, d, O)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cL = m.G1
	if cL == a7 {
		i = N
		j = L
		k = O
		l = z
		n = K
		o = a7
		goto a
	}
	goto C
D:
	a8 = z + 4
	P = N + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = base.B2i32(uint32(P) < uint32(a9))
	if uint32(P) < uint32(a9) {
		N = P
		a6 = ba
		z = a8
		goto y
	}
	bb = P
	bc = ba
	bd = a8
	goto E
G:
	bi = s + 8
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	cO = base.B2i32(bj == 0)
	if bj == 0 {
		goto c
	}
	bk = cO
	g = bi
	bl = 24
	bm = 0
	goto H
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bp = f + cQ
	cR = *(*int32)(unsafe.Add(a, uint32(bp-24)))
	p = bp
	c = cR
	goto K
L:
	switch c {
	case 0:
	case 1:
		W = p
		goto ao
	case 2:
		aA = p
		goto aj
	case 3:
		aE = p
		af = c
		goto at
	case 4:
		aF = p
		ah = c
		goto ay
	case 5:
		aw = p
		goto P
	case 6:
		ax = p
		goto U
	case 7:
		ay = p
		goto Z
	case 8:
		az = p
		goto ae
	case 9:
		E = p
		bE = c
		goto aD
	case 10:
		aG = p
		aH = c
		goto aM
	default:
		q = c
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = cT
	goto M
N:
	m.StepsLeft = b - 1
	Fn5671(m, d, Q)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = Q
		j = g
		k = c
		l = f
		n = h
		o = 2
		goto a
	}
	goto O
Q:
	cY = *(*int32)(unsafe.Add(a, uint32(aw)))
	R = cY
	goto R
S:
	m.StepsLeft = b - 1
	Fn5671(m, d, R)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = R
		j = g
		k = c
		l = f
		n = h
		o = 3
		goto a
	}
	goto T
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	S = c3
	goto W
X:
	m.StepsLeft = b - 1
	Fn5671(m, d, S)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = S
		j = g
		k = c
		l = f
		n = h
		o = 4
		goto a
	}
	goto Y
aa:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	T = c8
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5671(m, d, T)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = T
		j = g
		k = c
		l = f
		n = h
		o = 5
		goto a
	}
	goto ad
af:
	dd = *(*int32)(unsafe.Add(a, uint32(az+4)))
	U = dd
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5671(m, d, U)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		i = U
		j = g
		k = c
		l = f
		n = h
		o = 6
		goto a
	}
	goto ai
ak:
	di = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	V = di
	goto al
am:
	m.StepsLeft = b - 1
	Fn5671(m, d, V)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		i = V
		j = g
		k = c
		l = f
		n = h
		o = 7
		goto a
	}
	goto an
ap:
	dn = *(*int32)(unsafe.Add(a, uint32(W)))
	do = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = do
	A = dn
	goto aq
ar:
	aB = 0
	dq = m.G1
	if dq == 2 {
		goto bb
	}
	Y = d
	bq = A
	Z = X
	br = aB
	bs = aB
bc:
	dA = m.G1
	if dA == 2 {
		goto bd
	}
	aC = aB
be:
	dH = m.G1
	if dH == 0 {
		goto bf
	}
	bt = bs
bg:
	C = bq
	aD = Z
	bu = br
	bv = bt
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto bi
	}
	aa = bu
	ab = bv
bj:
	dK = m.G1
	ac = 0
	dL = m.G1
	if base.B2i32(aa&base.B2i32(dK == ac) == ac)&(base.B2i32(dL == ac)|base.B2i32(aC == ac)) != 0 {
		goto bk
	}
bl:
	dN = m.G1
	if dN == 0 {
		goto bm
	}
	ad = aa
	ae = ab
bn:
	dO = m.G1
	by = 0
	if ad&base.B2i32(dO == by) == by {
		goto bo
	}
bp:
	dR = m.G1
	if dR == 0 {
		goto bq
	}
d:
	d1 = m.G1
	if d1 == 1 {
		i = X
		j = g
		k = A
		l = f
		n = h
		o = 8
		goto a
	}
	goto as
bb:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(B)))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Y = dv
	bq = dw
	Z = dx
	br = dz
	bs = dy
	goto bc
h:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bD
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bB
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	goto d
bd:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aC = dG
	goto be
bf:
	dI = base.B2i32(Z <= 0)
	if Z <= 0 {
		goto d
	}
	bt = dI
	goto bg
bi:
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = base.B2i32(bw == 0)
	ab = bw
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5671(m, Y, ab)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bB = aa
		bC = ab
		bD = 0
		goto h
	}
	goto bl
bm:
	bx = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ad = base.B2i32(bx == 0)
	ae = bx
	goto bn
bo:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aC == 1) != 0 {
		goto br
	}
bs:
	goto bp
br:
	m.StepsLeft = b - 1
	Fn5671(m, Y, ae)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dQ = m.G1
	if dQ == bz {
		bB = ad
		bC = ae
		bD = bz
		goto h
	}
	goto bs
bq:
	bA = aD - 1
	if bA != 0 {
		C = C + 12
		aD = bA
		bu = ad
		bv = ae
		goto bh
	}
	goto d
au:
	d4 = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	ag = d4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5671(m, d, ag)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = ag
		j = g
		k = af
		l = f
		n = h
		o = 9
		goto a
	}
	goto ax
az:
	d9 = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	ai = d9
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5671(m, d, ai)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		i = ai
		j = g
		k = ah
		l = f
		n = h
		o = 10
		goto a
	}
	goto aC
aE:
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	w = ee
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5671(m, d, w)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		i = E
		j = g
		k = w
		l = f
		n = h
		o = 11
		goto a
	}
	goto aH
aI:
	ei = *(*int32)(unsafe.Add(a, uint32(E+16)))
	aj = ei
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5671(m, d, aj)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		i = aj
		j = g
		k = w
		l = f
		n = h
		o = 12
		goto a
	}
	goto aL
aN:
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = en
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5671(m, d, aI)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = aI
		j = g
		k = aH
		l = f
		n = h
		o = 13
		goto a
	}
	goto aQ
aR:
	aJ = h + 1
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	er = base.B2i32(uint32(aJ) < uint32(bF))
	if uint32(aJ) < uint32(bF) {
		bn = er
		bo = q
		f = f + 56
		h = aJ
		goto I
	}
	goto c
	goto c
}
func Fn8509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bK, bL, bM, bN, bO, u, bP, bQ, bR, bS, bT, bU, e, d, aX int32
	var N, aY, ar, bV, bW, bX, bY, bZ, b0, b1, f, b2, b3, aZ, b4, D int32
	var c, b5, O, b6, a0, b7, b8, as, b9, E, F, ca, cb, cc, G, at int32
	var au, P, cd, a1, a2, Q, a3, a4, av, R, aw, ce, ax, cf, cg, ch int32
	var ci, cj, S, ck, cl, cm, cn, v, T, a5, a6, co, cp, cq, cr, cs int32
	var ct, cu, H, cv, cw, a7, cx, U, s, cy, a8, cz, a9, cA, cB, ba int32
	var cC, cD, bb, V, cE, cF, bc, cG, W, cH, cI, cJ, cK, z, cL, cM int32
	var cN, cO, X, Y, cP, cQ, cR, cS, cT, cU, Z, cV, cW, cX, bd, be int32
	var cY, bf, I, J, K, cZ, ay, az, aA, c0, c1, c2, bg, bh, q, aB int32
	var c3, c4, w, L, c5, c6, c7, c8, c9, da, aa, db, dc, dd, de, ab int32
	var aC, aD, aE, df, dg, dh, di, dj, dk, dl, dm, bi, bj, dn, do, bk int32
	var dp, dq, dr, ds, dt, du, dv, ac, dw, dx, dy, bl, dz, ad, dA, dB int32
	var dC, g, bm, dD, ae, dE, dF, dG, dH, dI, dJ, dK, dL, dM, af, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, bn, bo, dV, dW, bp, dX, dY, dZ, d0 int32
	var d1, d2, bq, d3, d4, d5, d6, d7, br, d8, bs, t, d9, ea, eb, A int32
	var ec, bt, ed, ag, aF, ee, ef, eg, bu, B, bv, ah, aG, eh, bw, bx int32
	var by, aH, bz, bA, ai, aj, bB, ei, ej, ak, ek, el, em, aI, en, aJ int32
	var bC, al, aK, aL, aM, aN, eo, bD, bE, am, aO, aP, ep, eq, er, an int32
	var ao, es, et, eu, aQ, bF, bG, bH, ap, bI, ev, ew, aR, aS, ex, ey int32
	var ez, h, i, j, k, l, n, o, eA, eB, eC, eD, eE, eF, x, eG int32
	var eH, eI int32
	var eJ, y, aT, aq, r, aU, aV, aW, bJ, p int64
	C = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	e = l0
	d = l1
	aX = C
	N = C
	aY = C
	ar = C
	y = 0
k:
	bV = m.G1
	if bV == 2 {
		goto l
	}
	f = C
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	D = aX
	c = aY
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	O = ar
q:
	b6 = m.G1
	a0 = 0
	if base.B2i32(b6 == a0)|base.B2i32(f == a0) != 0 {
		goto r
	}
	as = N
s:
	b9 = m.G1
	if b9 == 0 {
		I = D
		J = as
		K = O
		goto e
	}
	E = as
	F = O
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	av = D
	R = E
	aw = F
v:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	bf = R
x:
	I = av
	J = bf
	K = aw
e:
	cZ = m.G1
	if cZ == 0 {
		goto y
	}
	ay = I
	az = J
	aA = K
	aq = y
z:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	bg = az
B:
	bh = ay
	q = aA
	r = aq
	aB = bg
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
	w = bh
	L = aB
E:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	ad = e
G:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	g = L
I:
	bm = 1
	dD = m.G1
	if dD != 0 {
		goto J
	}
	ae = base.B2i32(g&bm == 0)
K:
	dE = m.G1
	if ae|dE == 0 {
		t = g >> (uint(bm) % 32)
		goto L
	}
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
	bs = ae
N:
	t = bs
L:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
	A = w
P:
	ec = m.G1
	if ec == 0 {
		goto Q
	}
	ag = t
	aF = d
R:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
T:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	bu = ag
	B = aF
	bv = A
	ah = g
	aG = q
	aU = r
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	bA = bu
	ai = bv
	aj = aG
X:
	bB = bA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = m.G1
	if ei == 0 {
		goto Z
	}
	ak = bB
aa:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	aI = ak
ac:
	en = m.G1
	if en == 0 {
		goto ad
	}
	bC = aI
ae:
	al = bC
	aK = B
	aL = ai
	aM = ah
	aN = aj
	aV = aU
f:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	bD = al
	bE = aK
	am = aL
	aO = aM
	aP = aN
	aW = aV
ag:
	ep = m.G1
	if ep == 0 {
		goto ah
	}
	an = bD
	ao = bE
ai:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 9) != 0 {
		goto aj
	}
ak:
	eu = m.G1
	if eu == 0 {
		goto al
	}
	aQ = an
	bF = ao
	bG = am
	bH = aO
	ap = c
	bI = aP
	bJ = aW
am:
	ev = m.G1
	if ev == 0 {
		goto an
	}
	aR = aQ
	aS = bF
ao:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
aq:
	ez = m.G1
	if ez == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+20))
	eJ = *(*int64)(unsafe.Add(a, uint32(u)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bP
	d = bU
	aX = bQ
	N = bR
	aY = bS
	ar = bT
	y = eJ
	goto k
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = p
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 32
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
	f = b1
	goto m
n:
	b3 = m.G0
	aZ = b3 - 48
	m.G0 = aZ
	b4 = *(*int32)(unsafe.Add(a, _consts[73]))
	D = base.B2i32(b4 != e)
	c = aZ
	goto o
p:
	if D != 0 {
		E = N
		F = ar
		goto t
	}
	O = 27857140
	goto q
r:
	m.StepsLeft = b - 1
	b7 = Fn8501(m)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		h = e
		i = d
		j = D
		k = N
		l = c
		n = O
		p = y
		o = 0
		goto a
	}
	as = b7
	goto s
u:
	if e == 0 {
		P = E
		goto d
	}
	if e&3 != 0 {
		P = E
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if cb&31 != 12 {
		P = E
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	G = cc & -2
	at = G
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 27857076 {
		goto at
	}
	au = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if au != 0 {
		at = au
		goto as
	}
	P = au
d:
	aT = base.I64_extend_i32_u(d) + 1
	cd = base.B2i32(1073741822 < uint32(d))
	if 1073741822 < uint32(d) {
		ay = cd
		az = P
		aA = F
		aq = aT
		goto z
	}
	a1 = 1
	a2 = base.I32_wrap_i64(aT) << (uint(a1) % 32)
	bh = a2
	q = F
	r = aT
	aB = a2 | a1
	goto C
at:
	Q = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if Q == 0 {
		bD = e
		bE = d
		am = G
		aO = Q
		aP = F
		aW = y
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G+56)))
	a4 = base.B2i32(G != 27857176)
	if G != 27857176 {
		I = a4
		J = Q
		K = a3
		goto e
	}
	av = a4
	R = Q
	aw = a3
	goto v
w:
	ax = 0
	cf = m.G1
	if cf == 2 {
		goto au
	}
	v = R
	T = e
	a5 = ax
	a6 = ax
av:
	co = m.G1
	if co == 2 {
		goto aw
	}
	H = ax
ax:
	cv = m.G1
	if cv == 0 {
		goto ay
	}
	U = a5
	s = a6
az:
	cy = m.G1
	if U != 0 {
		goto aA
	}
	a8 = 1
aB:
	if a8 == 0 {
		goto b
	}
	cz = m.G1
	a9 = 0
	if base.B2i32(cz == a9)|base.B2i32(H == a9) != 0 {
		goto aC
	}
	ba = U
aD:
	cC = m.G1
	if cC == 0 {
		goto aE
	}
	V = ba
aF:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(H == 1) != 0 {
		goto aG
	}
	W = V
aH:
	cH = m.G1
	if cH == 0 {
		goto aI
	}
aJ:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(H == 2) != 0 {
		goto aK
	}
	z = W
aL:
	cL = m.G1
	if cL == 0 {
		goto aM
	}
aN:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(H == 3) != 0 {
		goto aO
	}
b:
	cO = m.G1
	if cO == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = 1
	cY = m.G1
	if cY == be {
		h = e
		i = d
		j = av
		k = R
		l = c
		n = aw
		p = y
		o = be
		goto a
	}
	bf = bd
	goto x
au:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	cl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	v = ck
	T = cn
	a5 = cl
	a6 = cm
	goto av
c:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = Y
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = s
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	bd = 0
	goto g
aw:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	H = cu
	goto ax
ay:
	cw = m.G0
	a7 = cw - 32
	m.G0 = a7
	cx = *(*int32)(unsafe.Add(a, uint32(v+2500)))
	U = cx
	s = a7
	goto az
aA:
	a8 = cy
	goto aB
aC:
	m.StepsLeft = b - 1
	cA = Fn8503(m, s, 16, v)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		X = U
		Y = 0
		goto c
	}
	ba = cA
	goto aD
aE:
	cD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(cD) <= 1 {
		goto aQ
	}
	bb = 4
aR:
	V = bb
	goto aF
aQ:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	bb = 5
	goto aR
aG:
	m.StepsLeft = b - 1
	cF = Fn4200(m, s, V, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cG = m.G1
	if cG == bc {
		X = V
		Y = bc
		goto c
	}
	W = cF
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn12657(m, s, 16)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	cJ = Fn8504(m, 27857140, v, W)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		X = W
		Y = 2
		goto c
	}
	z = cJ
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(v))) = z
	if T == 0 {
		goto b
	}
	if z == 0 {
		goto b
	}
	if z&3 != 0 {
		goto b
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5606(m, T, z)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		X = z
		Y = 3
		goto c
	}
	goto b
aP:
	m.G0 = s + 32
	bd = v
	goto g
y:
	if d != 0 {
		bu = e
		B = d
		bv = I
		ah = J
		aG = K
		aU = y
		goto V
	}
	al = 0
	aK = d
	aL = I
	aM = J
	aN = K
	aV = y
	goto f
A:
	m.StepsLeft = b - 1
	c1 = Fn4217(m, aq)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		h = e
		i = d
		j = ay
		k = az
		l = c
		n = aA
		p = aq
		o = 2
		goto a
	}
	bg = c1
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aB
	c4 = *(*int32)(unsafe.Add(a, _consts[74]))
	w = c + 44
	L = c4
	goto E
F:
	c6 = m.G1
	if c6 == 2 {
		goto aS
	}
	ab = e
	aC = L
	aD = 1
	aE = w
aT:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aU
	}
	bi = 0
aV:
	if base.B2i32(df == 0)|base.B2i32(bi == 0) != 0 {
		goto aW
	}
	bk = ab
aX:
	dp = m.G1
	if dp == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dz = m.G1
	if dz == 1 {
		h = e
		i = d
		j = w
		k = L
		l = c
		n = q
		p = r
		o = 3
		goto a
	}
	ad = bl
	goto G
aS:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aa)))
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = db
	aC = dc
	aD = dd
	aE = de
	goto aT
aZ:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bj
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aE
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bl = 0
	goto h
aU:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bi = dm
	goto aV
aW:
	bj = 0
	m.StepsLeft = b - 1
	dn = Fn10867(m, ab, aC, aD, aE, bj)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aZ
	}
	bk = dn
	goto aX
aY:
	bl = bk
	goto h
H:
	m.StepsLeft = b - 1
	dB = Fn7627(m, ad)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		h = ad
		i = d
		j = w
		k = L
		l = c
		n = q
		p = r
		o = 4
		goto a
	}
	g = dB
	goto I
J:
	ae = ad
	goto K
M:
	dG = m.G1
	if dG == 2 {
		goto a0
	}
	af = g
a1:
	dN = m.G1
	dO = m.G1
	if dO == 2 {
		goto a2
	}
	bn = 0
a3:
	if base.B2i32(dN == 0)|base.B2i32(bn == 0) != 0 {
		goto a4
	}
	bp = af
a5:
	dX = m.G1
	if dX == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		h = ae
		i = d
		j = w
		k = g
		l = c
		n = q
		p = r
		o = 5
		goto a
	}
	bs = br
	goto N
a0:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	af = dM
	goto a1
a7:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bo
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + bq
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = af
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bq
	br = 0
	goto i
a2:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bn = dU
	goto a3
a4:
	bo = 0
	m.StepsLeft = b - 1
	dV = Fn7433(m, af, bo)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a7
	}
	bp = dV
	goto a5
a6:
	br = bp
	goto i
O:
	m.StepsLeft = b - 1
	ea = Fn7384(m, g)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		h = t
		i = d
		j = w
		k = g
		l = c
		n = q
		p = r
		o = 6
		goto a
	}
	A = ea
	goto P
Q:
	if A != 0 {
		aQ = t
		bF = d
		bG = A
		bH = g
		ap = c
		bI = q
		bJ = r
		goto am
	}
	bt = base.B2i32(uint32(t) <= uint32(d))
	if uint32(t) <= uint32(d) {
		al = t
		aK = bt
		aL = A
		aM = g
		aN = q
		aV = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	ed = *(*int32)(unsafe.Add(a, _consts[75]))
	ag = ed
	aF = bt
	goto R
S:
	m.StepsLeft = b - 1
	Fn5036(m, ag, 25284305, c)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		h = ag
		i = aF
		j = A
		k = g
		l = c
		n = q
		p = r
		o = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bw = B | int32(uint32(B)>>1)
	bx = bw | int32(uint32(bw)>>2)
	by = bx | int32(uint32(bx)>>4)
	aH = by | int32(uint32(by)>>8)
	bz = 16
	bA = aH
	ai = aH | int32(uint32(aH)>>(uint(bz)%32))
	aj = aG + bz
	goto X
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = ej
	goto aa
ab:
	m.StepsLeft = b - 1
	el = m.T0[ak].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		h = ak
		i = B
		j = ai
		k = ah
		l = c
		n = aj
		p = aU
		o = 8
		goto a
	}
	aI = el
	goto ac
ad:
	aJ = aI & ai
	if uint32(B) < uint32(aJ) {
		bB = aJ
		goto Y
	}
	bC = aJ
	goto ae
af:
	m.G0 = c + 48
	m.StepsLeft = b
	return al
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eq
	er = *(*int32)(unsafe.Add(a, _consts[15]))
	an = c + 32
	ao = er
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, ao, 25205475, an)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		h = an
		i = ao
		j = am
		k = aO
		l = c
		n = aP
		p = aW
		o = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aQ
	ew = *(*int32)(unsafe.Add(a, _consts[75]))
	aR = ap + 16
	aS = ew
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5036(m, aS, 25284208, aR)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		h = aR
		i = aS
		j = bG
		k = bH
		l = ap
		n = bI
		p = bJ
		o = 10
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bs, bt, bu, bv, bw, w, bx, by, bz, bA, bB, bC, bD, e, d int32
	var c, av, aV, aW, Z, bE, bF, bG, bH, bI, bJ, bK, g, bL, bM, aX int32
	var bN, s, q, bO, aa, bP, aY, bQ, bR, aw, bS, K, A, bT, bU, bV int32
	var L, ax, ay, ab, bW, bX, B, N, O, bY, aZ, bZ, az, b0, b1, b2 int32
	var b3, b4, ac, b5, b6, b7, b8, x, ad, a0, a1, b9, ca, cb, cc, cd int32
	var ce, cf, P, cg, ch, a2, ci, ae, t, cj, a3, ck, a4, cl, cm, a5 int32
	var cn, co, a6, af, cp, cq, a7, cr, ag, cs, ct, cu, cv, C, cw, cx int32
	var cy, cz, ah, ai, cA, cB, cC, cD, cE, cF, aj, cG, cH, cI, a8, a9 int32
	var cJ, ba, bb, cK, bc, bd, h, be, f, cL, Q, aA, u, cM, bf, cN int32
	var cO, cP, bg, cQ, cR, cS, r, cT, cU, bh, R, cV, cW, ak, cX, cY int32
	var cZ, al, c0, c1, c2, v, c3, c4, aB, bi, aC, am, c5, c6, S, T int32
	var c7, bj, aD, an, aE, c8, c9, da, ao, ap, db, dc, dd, bk, aF, aq int32
	var ar, aG, de, bl, df, as, aH, dg, dh, di, at, aI, aJ, aK, aL, aM int32
	var dj, bm, dk, dl, dm, dn, do, aN, dp, dq, dr, au, aO, aP, ds, dt int32
	var du, dv, dw, dx, dy, aQ, dz, bn, dA, dB, aR, dC, bo, dD, dE, bp int32
	var bq, dF, dG, dH, dI, dJ, dK, aS, dL, dM, dN, dO, dP, U, V, D int32
	var W, X, Y, dQ, dR, dS, E, F, y, G, H, I, dT, br, dU, dV int32
	var dW, aT, aU, dX, dY, dZ, i, j, k, l, n, o, p, d0, d1, d2 int32
	var d3, d4, d5, z, d6, d7, d8 int32
	J = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	e = l0
	d = l1
	c = l2
	av = J
	aV = J
	aW = J
	Z = J
j:
	bE = m.G1
	if bE == 2 {
		goto k
	}
	g = J
l:
	bL = m.G1
	if bL == 0 {
		goto m
	}
	s = aV
	q = aW
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	aa = av
p:
	bP = m.G1
	aY = 0
	if base.B2i32(bP == aY)|base.B2i32(g == aY) != 0 {
		goto q
	}
	aw = Z
r:
	bS = m.G1
	if bS == 0 {
		h = aa
		be = s
		f = aw
		goto s
	}
	K = aa
	A = aw
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	B = K
	N = s
	O = A
v:
	bY = m.G1
	if N != 0 {
		goto w
	}
	aZ = 1
x:
	if aZ != 0 {
		goto y
	}
	bb = N
z:
	cK = m.G1
	if cK == 0 {
		goto A
	}
	bd = bb
B:
	h = B
	be = bd
	f = O
s:
	cL = m.G1
	if cL == 0 {
		goto C
	}
	u = be
D:
	cM = m.G1
	if u != 0 {
		goto E
	}
	bf = 1
F:
	if bf != 0 {
		goto G
	}
H:
	cP = m.G1
	if e != 0 {
		goto I
	}
	bg = 1
J:
	if bg != 0 {
		goto K
	}
	R = h
L:
	cV = m.G1
	if cV == 0 {
		goto M
	}
	ak = e
N:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	al = ak
P:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	v = R
R:
	c3 = m.G1
	if c3 == 0 {
		goto S
	}
	bi = al
T:
	aC = bi
	am = v
U:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	S = aC
	T = am
d:
	c7 = m.G1
	if c7 == 0 {
		goto X
	}
	bj = S
	aD = T
	an = u
	aE = f
Y:
	c8 = m.G1
	if c8 == 0 {
		goto Z
	}
	ao = bj
	ap = d
aa:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
ac:
	dd = m.G1
	if dd == 0 {
		goto ad
	}
	bk = ao
	aF = ap
	aq = aD
	ar = an
	aG = aE
ae:
	de = m.G1
	if de == 0 {
		goto af
	}
	as = bk
	aH = c
ag:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
ai:
	di = m.G1
	if di == 0 {
		goto aj
	}
	at = as
	aI = aF
	aJ = aH
	aK = aq
	aL = ar
	aM = aG
ak:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
am:
	dP = m.G1
	if dP == 0 {
		goto an
	}
	U = at
	V = aI
	D = aJ
	W = aK
	X = aL
	Y = aM
f:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 10) != 0 {
		goto ao
	}
ap:
	dS = m.G1
	if dS == 0 {
		goto aq
	}
	E = U
	F = V
	y = D
	G = W
	H = X
	I = Y
b:
	dT = m.G1
	if dT == 0 {
		goto ar
	}
	aT = E
	aU = F
as:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 11) != 0 {
		goto at
	}
au:
	dZ = m.G1
	if dZ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = bx
	d = bD
	c = by
	av = bz
	aV = bA
	aW = bB
	Z = bC
	goto j
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = p
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 28
	m.StepsLeft = b
	return 0
k:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g = bK
	goto l
m:
	bM = m.G0
	aX = bM - 48
	m.G0 = aX
	bN = *(*int32)(unsafe.Add(a, _consts[73]))
	s = base.B2i32(bN != c)
	q = aX
	goto n
o:
	if s != 0 {
		K = av
		A = Z
		goto t
	}
	aa = 27857140
	goto p
q:
	m.StepsLeft = b - 1
	bQ = Fn8501(m)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = e
		j = d
		k = c
		l = aa
		n = s
		o = Z
		p = 0
		goto a
	}
	aw = bQ
	goto r
u:
	if c == 0 {
		E = e
		F = d
		y = c
		G = K
		H = s
		I = A
		goto b
	}
	if c&3 != 0 {
		E = e
		F = d
		y = c
		G = K
		H = s
		I = A
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&31 != 12 {
		E = e
		F = d
		y = c
		G = K
		H = s
		I = A
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = bV & -2
	ax = L
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 27857076 {
		goto ax
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	if ay != 0 {
		ax = ay
		goto aw
	}
	E = e
	F = d
	y = c
	G = ay
	H = L
	I = A
	goto b
ax:
	ab = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bW = base.B2i32(ab == 0)
	if ab == 0 {
		bj = e
		aD = bW
		an = L
		aE = ab
		goto Y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L+56)))
	B = bX
	N = base.B2i32(L != 27857176)
	O = ab
	goto v
w:
	aZ = bY
	goto x
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto ay
	}
	ba = N
az:
	bb = ba
	goto z
ay:
	az = 0
	b0 = m.G1
	if b0 == 2 {
		goto aA
	}
	x = O
	ad = c
	a0 = az
	a1 = az
aB:
	b9 = m.G1
	if b9 == 2 {
		goto aC
	}
	P = az
aD:
	cg = m.G1
	if cg == 0 {
		goto aE
	}
	ae = a0
	t = a1
aF:
	cj = m.G1
	if ae != 0 {
		goto aG
	}
	a3 = 1
aH:
	if a3 == 0 {
		goto c
	}
	ck = m.G1
	a4 = 0
	if base.B2i32(ck == a4)|base.B2i32(P == a4) != 0 {
		goto aI
	}
	a5 = ae
aJ:
	cn = m.G1
	if cn == 0 {
		goto aK
	}
	af = a5
aL:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(P == 1) != 0 {
		goto aM
	}
	ag = af
aN:
	cs = m.G1
	if cs == 0 {
		goto aO
	}
aP:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(P == 2) != 0 {
		goto aQ
	}
	C = ag
aR:
	cw = m.G1
	if cw == 0 {
		goto aS
	}
aT:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(P == 3) != 0 {
		goto aU
	}
c:
	cz = m.G1
	if cz == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = 1
	cJ = m.G1
	if cJ == a9 {
		i = e
		j = d
		k = c
		l = B
		n = N
		o = O
		p = a9
		goto a
	}
	ba = a8
	goto az
aA:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	x = b5
	ad = b8
	a0 = b6
	a1 = b7
	goto aB
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ai
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = x
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = t
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a8 = 0
	goto g
aC:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	P = cf
	goto aD
aE:
	ch = m.G0
	a2 = ch - 32
	m.G0 = a2
	ci = *(*int32)(unsafe.Add(a, uint32(x+2500)))
	ae = ci
	t = a2
	goto aF
aG:
	a3 = cj
	goto aH
aI:
	m.StepsLeft = b - 1
	cl = Fn8503(m, t, 16, x)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		ah = ae
		ai = 0
		goto e
	}
	a5 = cl
	goto aJ
aK:
	co = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(co) <= 1 {
		goto aW
	}
	a6 = 4
aX:
	af = a6
	goto aL
aW:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	a6 = 5
	goto aX
aM:
	m.StepsLeft = b - 1
	cq = Fn4200(m, t, af, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cr = m.G1
	if cr == a7 {
		ah = af
		ai = a7
		goto e
	}
	ag = cq
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn12657(m, t, 16)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	cu = Fn8504(m, 27857140, x, ag)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		ah = ag
		ai = 2
		goto e
	}
	C = cu
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(x))) = C
	if ad == 0 {
		goto c
	}
	if C == 0 {
		goto c
	}
	if C&3 != 0 {
		goto c
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5606(m, ad, C)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		ah = C
		ai = 3
		goto e
	}
	goto c
aV:
	m.G0 = t + 32
	a8 = x
	goto g
A:
	bc = base.B2i32(B == 0)
	if B == 0 {
		E = e
		F = d
		y = c
		G = B
		H = bc
		I = O
		goto b
	}
	bd = bc
	goto B
C:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if Q != 1 {
		bk = e
		aF = d
		aq = h
		ar = Q
		aG = f
		goto ae
	}
	if 2 <= uint32(e) {
		at = e
		aI = d
		aJ = c
		aK = h
		aL = Q
		aM = f
		goto ak
	}
	if c == 0 {
		U = e
		V = d
		D = c
		W = h
		X = Q
		Y = f
		goto f
	}
	if c&3 != 0 {
		U = e
		V = d
		D = c
		W = h
		X = Q
		Y = f
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&2048 != 0 {
		U = e
		V = d
		D = c
		W = h
		X = aA
		Y = f
		goto f
	}
	u = base.B2i32(aA&16415 != 16389)
	goto D
E:
	bf = cM
	goto F
G:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 2) != 0 {
		goto aY
	}
aZ:
	goto H
aY:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = e
		j = d
		k = c
		l = h
		n = u
		o = f
		p = 2
		goto a
	}
	goto aZ
I:
	bg = cP
	goto J
K:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 3) != 0 {
		goto a0
	}
	r = h
a1:
	cT = m.G1
	if cT == 0 {
		goto a2
	}
	R = r
	goto L
a0:
	m.StepsLeft = b - 1
	cR = Fn8539(m, h, f)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = e
		j = d
		k = c
		l = h
		n = u
		o = f
		p = 3
		goto a
	}
	r = cR
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	cU = base.B2i32(r == 0)
	if r == 0 {
		S = cU
		T = r
		goto d
	}
	bh = base.B2i32(r&3 == 0)
	if r&3 == 0 {
		aC = bh
		am = r
		goto U
	}
	S = bh
	T = r
	goto d
M:
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = cW
	goto N
O:
	m.StepsLeft = b - 1
	cY = Fn7627(m, ak)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		i = ak
		j = d
		k = c
		l = R
		n = u
		o = f
		p = 4
		goto a
	}
	al = cY
	goto P
Q:
	m.StepsLeft = b - 1
	c1 = Fn8504(m, R, f, al)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = al
		j = d
		k = c
		l = R
		n = u
		o = f
		p = 5
		goto a
	}
	v = c1
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	c4 = base.B2i32(v == 0)
	if v == 0 {
		S = c4
		T = v
		goto d
	}
	aB = v & 3
	if aB != 0 {
		S = aB
		T = v
		goto d
	}
	bi = aB
	goto T
V:
	m.StepsLeft = b - 1
	Fn5606(m, c, am)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = aC
		j = d
		k = c
		l = am
		n = u
		o = f
		p = 6
		goto a
	}
	goto W
X:
	m.G0 = q + 48
	m.StepsLeft = b
	return c
Z:
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = c9
	da = *(*int32)(unsafe.Add(a, _consts[15]))
	ao = q + 32
	ap = da
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5036(m, ap, 25205475, ao)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = ao
		j = ap
		k = c
		l = aD
		n = an
		o = aE
		p = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bl
	df = *(*int32)(unsafe.Add(a, _consts[76]))
	as = df
	aH = bl
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5036(m, as, 25294705, q)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = as
		j = aF
		k = aH
		l = aq
		n = ar
		o = aG
		p = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bm = 0
	dk = m.G1
	if dk == 2 {
		goto a3
	}
	au = at
	aO = bm
	aP = 1
a4:
	ds = m.G1
	if ds == 2 {
		goto a5
	}
	aQ = bm
a6:
	dz = m.G1
	bn = 0
	if base.B2i32(dz == bn)|base.B2i32(aQ == bn) != 0 {
		goto a7
	}
	aR = au
a8:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aQ == 1) != 0 {
		goto a9
	}
ba:
	dE = m.G1
	if dE == 0 {
		goto bb
	}
bc:
	dO = m.G1
	if dO == 1 {
		i = at
		j = aI
		k = aJ
		l = aK
		n = aL
		o = aM
		p = 9
		goto a
	}
	goto am
a3:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aN)))
	dq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	au = dp
	aO = dq
	aP = dr
	goto a4
h:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bq
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto bc
a5:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aQ = dy
	goto a6
a7:
	m.StepsLeft = b - 1
	dA = Fn10800(m, au, aO, aP)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bp = au
		bq = 0
		goto h
	}
	aR = dA
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5210(m, aR)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dD = m.G1
	if dD == bo {
		bp = aR
		bq = bo
		goto h
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn5180(m, D)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		i = U
		j = V
		k = D
		l = W
		n = X
		o = Y
		p = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	br = 16
	dU = *(*int32)(unsafe.Add(a, uint32(y+br)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU&-2)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dV
	dW = *(*int32)(unsafe.Add(a, _consts[76]))
	aT = q + br
	aU = dW
	goto as
at:
	m.StepsLeft = b - 1
	Fn5036(m, aU, 25207262, aT)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		i = aT
		j = aU
		k = y
		l = G
		n = H
		o = I
		p = 11
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, by, bz, bA, bB, bC, C, bD, bE, bF, bG, bH, v, i, j, aK int32
	var aL, bI, bJ, bK, bL, bM, bN, bO, l, bP, bQ, aM, bR, bS, aN, bT int32
	var N, y, bU, bV, aO, aj, aP, bW, bX, O, bY, aQ, aR, bZ, aS, aT int32
	var aU, P, Q, b0, aV, b1, b2, b3, b4, b5, aW, b6, b7, R, ak, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, aX, aY, cg, ch, aZ, ci, cj, ck, cl int32
	var cm, cn, co, a0, cp, cq, cr, a1, cs, al, ct, z, d, a2, cu, cv int32
	var D, a3, cw, cx, a4, cy, am, cz, a5, cA, cB, a6, cC, a7, cD, S int32
	var a8, E, e, F, c, cE, cF, T, cG, a9, cH, G, cI, w, cJ, cK int32
	var cL, cM, cN, ba, bb, cO, H, cP, cQ, an, U, cR, cS, cT, ao, cU int32
	var bc, h, cV, cW, bd, be, cX, cY, ap, V, cZ, aq, c0, c1, c2, c3 int32
	var c4, W, c5, c6, c7, c8, I, X, ar, as, c9, da, db, dc, dd, de int32
	var df, Y, dg, bf, dh, di, x, dj, Z, dk, bg, bh, at, dl, dm, bi int32
	var dn, au, do, av, dp, dq, dr, aw, ax, ay, az, ds, dt, du, dv, dw int32
	var dx, aa, dy, dz, dA, aA, dB, aB, dC, g, f, dD, ab, dE, dF, dG int32
	var dH, dI, dJ, ac, dK, dL, dM, dN, ad, aC, aD, aE, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, bj, bk, dW, dX, bl, dY, dZ, d0, d1, d2, d3, d4 int32
	var ae, d5, d6, d7, bm, d8, af, d9, ea, ag, eb, ec, ed, bn, J, A int32
	var ee, bo, aF, bp, ef, bq, K, B, eg, eh, br, bs, k, n, o, p int32
	var ei, bt, aG, aH, aI, ej, ek, ah, el, em, en, bu, bv, bw, bx, eo int32
	var ep, aJ, eq, er, es, q, r, s, t, u, et, eu, ev, ew, ex, ey int32
	var L, ez, eA, eB int32
	ai = 0
	by = m.G1
	if by == 2 {
		goto l
	}
	v = l0
	i = l1
	j = l2
	aK = ai
	aL = ai
m:
	bI = m.G1
	if bI == 2 {
		goto n
	}
	l = ai
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	N = aK
	y = aL
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	O = N
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	P = j
	Q = O
u:
	b0 = m.G1
	aV = 0
	if base.B2i32(b0 == aV)|base.B2i32(l == aV) != 0 {
		goto v
	}
	al = v
w:
	ct = m.G1
	if ct == 0 {
		k = al
		n = i
		o = P
		p = Q
		goto b
	}
	z = al
	d = P
	a2 = Q
x:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto y
	}
	D = base.B2i32(z == 0)
z:
	if D != 0 {
		goto A
	}
	a3 = 1
B:
	if a3 != 0 {
		goto C
	}
	a5 = z
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	e = a5
	F = i
	c = D
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	T = F
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	G = T
J:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	U = G
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	ao = c
N:
	cU = m.G1
	if cU == 0 {
		J = U
		A = ao
		goto g
	}
	bc = U
	h = ao
O:
	cV = m.G1
	if cV == 0 {
		goto P
	}
	V = bc
Q:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aB = h
S:
	dC = m.G1
	if dC == 0 {
		J = V
		A = aB
		goto g
	}
	g = V
	f = aB
a:
	dD = m.G1
	if dD != 0 {
		goto T
	}
	ab = y + 12
U:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	af = ab
W:
	d9 = m.G1
	if d9 == 0 {
		goto X
	}
	ag = f
Y:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
	bn = ag
aa:
	J = af
	A = bn
g:
	ee = m.G1
	if ee == 0 {
		goto ab
	}
	bo = J
	aF = A
ac:
	if e < aF {
		goto ad
	}
	bp = 0
ae:
	ef = m.G1
	if ef != 0 {
		goto af
	}
	bq = bp
ag:
	K = bo
	B = bq
ah:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	bs = e
aj:
	k = bs
	n = K
	o = d
	p = B
b:
	ei = m.G1
	if ei == 0 {
		goto ak
	}
	bt = k
	aG = n
	aH = o
	aI = p
al:
	ej = m.G1
	if ej == 0 {
		goto am
	}
	ah = bt
an:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(l == 6) != 0 {
		goto ao
	}
ap:
	en = m.G1
	if en == 0 {
		goto aq
	}
	bu = ah
	bv = aG
	bw = aH
	bx = aI
ar:
	eo = m.G1
	if eo == 0 {
		goto as
	}
	aJ = bu
at:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(l == 7) != 0 {
		goto au
	}
av:
	es = m.G1
	if es == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = bD
	i = bH
	j = bE
	aK = bF
	aL = bG
	goto m
c:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = u
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = y
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 20
	m.StepsLeft = b
	return 0
n:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	l = bO
	goto o
p:
	bQ = m.G0
	aM = bQ - 16
	m.G0 = aM
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if bR&4064 != 0 {
		goto ax
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aN = bS
ay:
	bT = *(*int32)(unsafe.Add(a, uint32(aN)))
	N = base.B2i32(bT == 2)
	y = aM
	goto q
ax:
	aN = j + 16
	goto ay
r:
	if N != 0 {
		bt = v
		aG = i
		aH = j
		aI = N
		goto al
	}
	bV = m.G0
	aO = 16
	aj = bV - aO
	m.G0 = aj
	m.StepsLeft = b - 1
	aP = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aP
	bW = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	bX = Fn10781(m, bW)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + aO
	O = base.B2i32(base.B2i32(bX != 0) == 0)
	goto s
t:
	if O != 0 {
		z = v
		d = j
		a2 = O
		goto x
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	aR = base.B2i32(aQ&4064 == 0)
	if aQ&4064 == 0 {
		goto az
	}
	aS = j + 16
aA:
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aU = base.B2i32(aT == 2)
	if aT == 2 {
		bu = v
		bv = i
		bw = aU
		bx = aR
		goto ar
	}
	P = aU
	Q = aR
	goto u
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aS = bZ
	goto aA
v:
	b1 = m.G1
	if b1 == 2 {
		goto aB
	}
	R = v
	ak = i
aC:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto aD
	}
	aX = 0
aE:
	if base.B2i32(b8 == 0)|base.B2i32(aX == 0) != 0 {
		goto aF
	}
	aZ = R
aG:
	ci = m.G1
	if ci == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cs = m.G1
	if cs == 1 {
		q = v
		r = i
		s = P
		t = Q
		u = 0
		goto c
	}
	al = a1
	goto w
aB:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	R = b6
	ak = b7
	goto aC
aI:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aY
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = R
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ak
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	a1 = 0
	goto h
aD:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aX = cf
	goto aE
aF:
	aY = 0
	m.StepsLeft = b - 1
	cg = Fn10936(m, R, ak, aY)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aI
	}
	aZ = cg
	goto aG
aH:
	a1 = aZ
	goto h
y:
	D = a2
	goto z
A:
	a3 = cu
	goto B
C:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(l == 1) != 0 {
		goto aJ
	}
	am = z
aK:
	cz = m.G1
	if cz == 0 {
		k = am
		n = i
		o = d
		p = D
		goto b
	}
	a5 = am
	goto D
aJ:
	m.StepsLeft = b - 1
	cx = Fn8572(m, z, i, d)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cy = m.G1
	if cy == a4 {
		q = z
		r = i
		s = d
		t = D
		u = a4
		goto c
	}
	am = cx
	goto aK
E:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	if cB&4064 != 0 {
		goto aL
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	S = cD
	a8 = a7
aM:
	E = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = E
	if E == 2 {
		k = S
		n = i
		o = d
		p = E
		goto b
	}
	e = S
	F = base.B2i32(S&E&1 == 0)
	c = E
	goto F
aL:
	a6 = d + 16
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	S = cC
	a8 = a6
	goto aM
G:
	if F != 0 {
		goto i
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if cF&1 != 0 {
		goto i
	}
	if e <= c {
		bo = F
		aF = c
		goto ac
	}
	k = 2
	n = F
	o = d
	p = c
	goto b
i:
	T = base.B2i32(e == 0)
	goto H
I:
	if T != 0 {
		g = T
		f = c
		goto a
	}
	a9 = e & 3
	if a9 != 0 {
		g = a9
		f = c
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	G = cH&31 - 4
	goto J
K:
	switch G {
	case 0:
		bc = G
		h = c
		goto O
	case 1:
	default:
		g = G
		f = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cJ = *(*int32)(unsafe.Add(a, _consts[14]))
	if w != cJ {
		g = w
		f = c
		goto a
	}
	if c == 0 {
		g = w
		f = c
		goto a
	}
	if c&3 != 0 {
		g = w
		f = c
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if cK&31 != 5 {
		g = w
		f = c
		goto a
	}
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = cL
d:
	cP = base.B2i32(H != w)
	if H != w {
		g = cP
		f = c
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	an = cQ & 4
	if an != 0 {
		g = an
		f = c
		goto a
	}
	U = an
	goto L
j:
	switch c {
	case 0:
		bb = 28506244
		goto aN
	default:
	case 2:
		goto aO
	case 6:
		goto aP
	}
	if c&1 != 0 {
		goto aQ
	}
	ba = 28507740
aR:
	bb = ba
aN:
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	H = cO
	goto d
aP:
	cN = *(*int32)(unsafe.Add(a, _consts[77]))
	H = cN
	goto d
aO:
	cM = *(*int32)(unsafe.Add(a, _consts[78]))
	H = cM
	goto d
aQ:
	ba = 28506172
	goto aR
M:
	m.StepsLeft = b - 1
	cS = Fn9617(m, e, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		q = e
		r = U
		s = d
		t = c
		u = 2
		goto c
	}
	ao = cS
	goto N
P:
	cW = base.B2i32(h == 0)
	if h == 0 {
		g = cW
		f = h
		goto a
	}
	bd = h & 3
	if bd != 0 {
		g = bd
		f = h
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cX = base.B2i32(be&31 != 4)
	if be&31 != 4 {
		g = cX
		f = h
		goto a
	}
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	ap = cY & 2
	if ap != 0 {
		g = ap
		f = h
		goto a
	}
	V = ap
	goto Q
R:
	aq = 0
	c0 = m.G1
	if c0 == 2 {
		goto aS
	}
	I = e
	X = h
	ar = aq
	as = aq
aT:
	c9 = m.G1
	if c9 == 2 {
		goto aU
	}
	Y = aq
aV:
	dg = m.G1
	bf = 0
	if base.B2i32(dg == bf)|base.B2i32(Y == bf) != 0 {
		goto aW
	}
	x = ar
aX:
	dj = m.G1
	if dj != 0 {
		goto aY
	}
	Z = base.B2i32(x == 2)
aZ:
	dk = m.G1
	if dk == 0 {
		goto a0
	}
	at = I
a1:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(Y == 1) != 0 {
		goto a2
	}
	au = at
a3:
	do = m.G1
	if do == 0 {
		goto a4
	}
	av = au
a5:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(Y == 2) != 0 {
		goto a6
	}
a7:
	dr = m.G1
	if dr == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dB = m.G1
	if dB == 1 {
		q = e
		r = V
		s = d
		t = h
		u = 3
		goto c
	}
	aB = aA
	goto S
aS:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	c6 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	I = c5
	X = c8
	ar = c6
	as = c7
	goto aT
f:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = az
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ay
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	aA = 0
	goto e
aU:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	Y = df
	goto aV
aW:
	m.StepsLeft = b - 1
	dh = Fn7406(m, I, X)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aw = I
		ax = ar
		ay = as
		az = 0
		goto f
	}
	x = dh
	goto aX
aY:
	Z = as
	goto aZ
a0:
	if Z != 0 {
		av = I
		goto a5
	}
	bg = 0
	bh = base.B2i32(x&1 == bg)
	if bh != bg {
		at = bh
		goto a1
	}
	aA = x >> 1
	goto e
a2:
	m.StepsLeft = b - 1
	dm = Fn7407(m, x)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dn = m.G1
	if dn == bi {
		aw = at
		ax = x
		ay = Z
		az = bi
		goto f
	}
	au = dm
	goto a3
a4:
	aA = au
	goto e
a6:
	m.StepsLeft = b - 1
	Fn4456(m, av, X, 25239892)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aw = av
		ax = x
		ay = Z
		az = 2
		goto f
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ab = g
	goto U
V:
	dF = m.G1
	if dF == 2 {
		goto a9
	}
	ad = e
	aC = 135
	aD = 1
	aE = ab
ba:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto bb
	}
	bj = 0
bc:
	if base.B2i32(dO == 0)|base.B2i32(bj == 0) != 0 {
		goto bd
	}
	bl = ad
be:
	dY = m.G1
	if dY == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d8 = m.G1
	if d8 == 1 {
		q = e
		r = ab
		s = d
		t = f
		u = 4
		goto c
	}
	af = bm
	goto W
a9:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	dL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = dK
	aC = dL
	aD = dM
	aE = dN
	goto ba
bg:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aE
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bm = 0
	goto k
bb:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bj = dV
	goto bc
bd:
	bk = 1
	m.StepsLeft = b - 1
	dW = Fn10867(m, ad, aC, aD, aE, bk)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bk {
		goto bg
	}
	bl = dW
	goto be
bf:
	bm = bl
	goto k
X:
	ea = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ag = ea
	goto Y
Z:
	m.StepsLeft = b - 1
	ec = Fn4189(m, af, e, ag)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		q = e
		r = af
		s = d
		t = ag
		u = 5
		goto c
	}
	bn = ec
	goto aa
ab:
	if A <= 0 {
		K = J
		B = A
		goto ah
	}
	k = 2
	n = J
	o = d
	p = A
	goto b
ad:
	bp = -1
	goto ae
af:
	bq = aF
	goto ag
ai:
	if B != 0 {
		k = e
		n = K
		o = d
		p = B
		goto b
	}
	if d == 0 {
		k = e
		n = K
		o = d
		p = B
		goto b
	}
	if d&3 != 0 {
		k = e
		n = K
		o = d
		p = B
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if eh < 0 {
		goto bh
	}
	br = e
bi:
	bs = br
	goto aj
bh:
	br = 2
	goto bi
ak:
	m.G0 = y + 16
	m.StepsLeft = b
	return k
am:
	ek = *(*int32)(unsafe.Add(a, _consts[75]))
	ah = ek
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5036(m, ah, 25273539, 0)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		q = ah
		r = aG
		s = aH
		t = aI
		u = 6
		goto c
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ep = *(*int32)(unsafe.Add(a, _consts[75]))
	aJ = ep
	goto at
au:
	m.StepsLeft = b - 1
	Fn5036(m, aJ, 25281860, 0)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		q = aJ
		r = bv
		s = bw
		t = bx
		u = 7
		goto c
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aY, aZ, a0, a1, a2, c, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, p, d, e, t, q, aq, ar, as, at, L, bd, be, bf, bg, bh int32
	var bi, bj, A, bk, bl, au, av, N, h, j, bm, aw, ax, B, s, bn int32
	var C, u, bo, ay, bp, bq, az, br, v, aA, O, bs, bt, P, Q, bu int32
	var bv, aB, bw, D, bx, aC, aD, aE, aF, w, aG, by, R, E, bz, F int32
	var x, aH, y, k, z, S, f, bA, aI, T, bB, bC, bD, l, bE, bF int32
	var bG, bH, aJ, U, aK, bI, V, G, bJ, aL, aM, W, X, H, bK, Y int32
	var aN, aO, Z, I, aP, bL, aQ, aa, n, aR, bM, ab, J, aS, K, ac int32
	var o, bN, aT, ad, ae, bO, af, aU, aV, ag, ah, bP, aW, aX, bQ, i int32
	var bR, ai, aj, ak, al, am, an, ao, ap, bS, bT, bU, bV, bW, bX, g int32
	var bY, bZ, b0 int32
	r = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	p = l0
	d = l1
	e = l2
	t = l3
	q = l4
	aq = r
	ar = r
	as = r
	at = r
	L = r
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	A = r
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	N = aq
	h = as
	j = at
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	B = N
	s = ar
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	C = B
	u = L
p:
	bo = m.G1
	ay = 0
	if base.B2i32(bo == ay)|base.B2i32(A == ay) != 0 {
		goto q
	}
	az = C
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	P = az
	Q = u
t:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(A == 1) != 0 {
		goto u
	}
	D = s
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	aD = e
x:
	aE = aD
	aF = P
	w = D
	aG = Q
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	y = p
	k = d
	z = aE
	S = q
	f = aF
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	T = y
C:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(A == 2) != 0 {
		goto D
	}
	l = w
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	aJ = T
G:
	U = aJ
	aK = l
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	V = U
	G = aK
c:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	aL = V
	aM = k
	W = z
	X = f
	H = G
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aN = aM
M:
	aO = aN
	Z = W
	I = X
	aP = H
N:
	bL = m.G1
	if bL == 0 {
		goto O
	}
	aQ = aO
	aa = Z
	n = I
	aR = aP
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
	K = aQ
	ac = aa
	o = n
d:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	aV = ac
S:
	ag = aV
	ah = o
e:
	bP = m.G1
	if bP == 0 {
		goto T
	}
	aW = ag
	aX = ah
U:
	bQ = m.G1
	if bQ == 0 {
		goto V
	}
W:
	i = aW
a:
	bR = m.G1
	if bR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 40
	a2 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = a3
	d = bc
	e = a4
	t = a5
	q = a6
	aq = a7
	ar = a8
	as = a9
	at = ba
	L = bb
	goto h
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ao
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 40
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
	A = bj
	goto j
k:
	bl = m.G0
	au = bl - 16
	m.G0 = au
	av = e - d
	N = base.B2i32(0 < av)
	h = au
	j = av
	goto l
m:
	if N != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(p+68)))
		ax = 0
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = ax
		B = base.B2i32(aw == ax)
		s = aw
		goto n
	}
	i = -214
	goto a
o:
	if B != 0 {
		P = B
		Q = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	C = h + 8
	u = h + 4
	goto p
q:
	m.StepsLeft = b - 1
	bp = Fn9383(m, s, C, u)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		ai = p
		aj = d
		ak = e
		al = q
		am = C
		an = s
		ao = u
		ap = 0
		goto b
	}
	az = bp
	goto r
s:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v == 0 {
		aE = e
		aF = v
		w = s
		aG = u
		goto y
	}
	aA = v + 8
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if O <= 0 {
		aL = aA
		aM = d
		W = e
		X = v
		H = O
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+9))))
	if bt&1 != 0 {
		aQ = d
		aa = e
		n = v
		aR = O
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q+44))) = e
	*(*int32)(unsafe.Add(a, uint32(q+40))) = d
	i = -219
	goto a
u:
	m.StepsLeft = b - 1
	bv = Fn9369(m, 27860712, 5)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bw = m.G1
	if bw == aB {
		ai = p
		aj = d
		ak = e
		al = q
		am = P
		an = s
		ao = Q
		ap = aB
		goto b
	}
	D = bv
	goto v
w:
	if D != 0 {
		aC = p + 68
		*(*int32)(unsafe.Add(a, uint32(aC))) = D
		aD = aC
		goto x
	}
	i = -5
	goto a
z:
	R = -5
	m.StepsLeft = b - 1
	E = Fn12690(m, 24)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		i = R
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p+60)))
	F = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	m.StepsLeft = b - 1
	x = Fn12690(m, j+F)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		aW = R
		aX = E
		goto U
	}
	if j != 0 {
		goto Y
	}
Z:
	if F <= 0 {
		goto f
	}
	if F == 0 {
		goto f
	}
	base.MemoryFill(m, x+j, int32(0), F)
f:
	*(*int32)(unsafe.Add(a, uint32(E))) = x
	m.StepsLeft = b - 1
	aH = Fn12690(m, 8)
	a = m.M
	b = m.StepsLeft
	y = x
	k = aH
	z = R
	S = base.B2i32(aH == 0)
	f = E
	goto A
Y:
	base.MemoryCopy(m, x, d, j)
	goto Z
B:
	if S != 0 {
		U = y
		aK = w
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	aI = y + j
	*(*int32)(unsafe.Add(a, uint32(k+4))) = aI
	T = aI
	goto C
D:
	m.StepsLeft = b - 1
	bC = Fn9386(m, w, k, f)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ai = T
		aj = k
		ak = z
		al = S
		am = f
		an = w
		ao = aG
		ap = 2
		goto b
	}
	l = bC
	goto E
F:
	bF = base.B2i32(l == 0)
	if l == 0 {
		V = bF
		G = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn12693(m, k)
	a = m.M
	b = m.StepsLeft
	bG = base.B2i32(0 <= l)
	if 0 <= l {
		V = bG
		G = l
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = bH
	goto G
I:
	m.StepsLeft = b - 1
	Fn12693(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12693(m, f)
	a = m.M
	b = m.StepsLeft
	i = z
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = j
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 1
	aO = k
	Z = z
	I = f
	aP = G
	goto N
L:
	Y = H + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Y
	if H != 0 {
		K = Y
		ac = W
		o = X
		goto d
	}
	aN = Y
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(I+16))) = t
	ag = Z
	ah = I
	goto e
Q:
	ab = aR + 1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ab
	if ab != 2 {
		K = ab
		ac = aa
		o = n
		goto d
	}
	m.StepsLeft = b - 1
	J = Fn12690(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n+20))) = J
	if J != 0 {
		*(*int32)(unsafe.Add(a, uint32(n+12))) = 8
		aS = *(*int32)(unsafe.Add(a, uint32(n+16)))
		*(*int32)(unsafe.Add(a, uint32(J+4))) = t
		*(*int32)(unsafe.Add(a, uint32(J))) = aS
		ag = aS
		ah = n
		goto e
	}
	i = -5
	goto a
R:
	aT = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ad = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ad < K {
		goto aa
	}
	af = aT
	aU = K
ab:
	*(*int32)(unsafe.Add(a, uint32(aU<<2+af-4))) = t
	aV = af
	goto S
aa:
	m.StepsLeft = b - 1
	ae = Fn12695(m, aT, ad<<3)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		*(*int32)(unsafe.Add(a, uint32(o+12))) = ad << 1
		*(*int32)(unsafe.Add(a, uint32(o+20))) = ae
		bO = *(*int32)(unsafe.Add(a, uint32(o+8)))
		af = ae
		aU = bO
		goto ab
	}
	i = -5
	goto a
T:
	i = 0
	goto a
V:
	m.StepsLeft = b - 1
	Fn12693(m, aX)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.G0 = h + 16
	m.StepsLeft = b
	return i
}
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var d, bo, bp, bq, br, bs, b, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, f, K, t int32
	var L, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, bP, bQ, bR, bS, bT, bU, bV, aC, bW, N, O, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, P, u, v, aL, Q, R, S, T, U, g int32
	var V, e, aM, aN, aO, W, i, X, n, o, bX, aP, w, aQ, bY, aR int32
	var bZ, aS, b0, aT, b1, x, y, Y, p, z, A, b2, aU, b3, j, B int32
	var b4, aV, aW, b5, aX, b6, C, Z, D, E, b7, aY, aZ, a0, b8, b9 int32
	var ca, cb, F, G, q, H, cc, a1, cd, ce, aa, cf, ab, cg, ac, ch int32
	var a2, a3, a4, a5, ad, I, J, r, ci, ae, cj, af, ck, a6, a7, a8 int32
	var a9, ba, bb, bc, cl, bd, ag, ah, be, bf, ai, bg, bh, bi, cm, bj int32
	var bk, bl, bm, bn, aj, cn, co, k, l, cp, s, cq, cr, cs, ct, cu int32
	var cv, cw, c, cx, cy, cz int32
	d = 0
	bo = m.G1
	if bo == 2 {
		goto e
	}
	f = l0
	K = l1
	t = l2
	L = l3
	ak = d
	al = d
	am = d
	an = d
	ao = d
	ap = d
	aq = d
	ar = d
	as = d
	at = d
	au = d
	av = d
	aw = d
	ax = d
	ay = d
	az = d
	aA = d
	aB = d
f:
	bP = m.G1
	if bP == 2 {
		goto g
	}
	aC = d
h:
	bW = m.G1
	if bW == 0 {
		goto i
	}
	aH = K
	aI = al
	aJ = ap
	aK = aq
	P = ar
	u = as
	v = at
	aL = au
	Q = ax
	R = ay
	S = az
	T = aA
	U = aB
j:
	g = aH
	V = ak
	e = aI
	aM = am
	aN = an
	aO = ao
	W = aJ
	i = aK
	X = aL
	n = av
	o = aw
k:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	bX = m.G1
	if bX == 0 {
		goto l
	}
	Y = V
	p = aM
	z = aN
	A = aO
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	C = Y
	Z = z
	D = A
	E = W
o:
	b7 = m.G1
	if b7 == 0 {
		goto p
	}
	F = C
	G = Z
	q = n
	H = o
q:
	cc = m.G1
	a1 = 0
	if base.B2i32(cc == a1)|base.B2i32(aC == a1) != 0 {
		goto r
	}
	aa = G
s:
	cf = m.G1
	if cf != 0 {
		goto t
	}
	ab = -2
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cg != H&255 {
		s = ab
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	ch = base.B2i32(q != ac)
	if q != ac {
		s = ab
		goto b
	}
	a2 = ab
	a3 = ch
	a4 = ac
	a5 = base.B2i32(aa != 0)
u:
	ad = a2
	I = a3
	J = a4
	r = a5
d:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	a6 = ad
	a7 = r
	a8 = D
	a9 = E
	ba = I
	bb = J
w:
	if e == -1 {
		goto x
	}
	bc = e
y:
	cl = m.G1
	if cl != 0 {
		goto z
	}
	bd = bc
A:
	ag = a6
	ah = bd
	be = a7
	bf = a8
	ai = a9
	bg = i
	bh = ba
	bi = bb
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	bm = g
	bn = ag
	aj = ah
D:
	cn = m.G1
	if cn == 0 {
		goto E
	}
F:
	k = bn
	l = aj
a:
	cp = m.G1
	if cp == 0 {
		goto G
	}
H:
	s = k
b:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 88
	bs = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = bt
	K = bO
	t = bu
	L = bv
	ak = bw
	al = bx
	am = by
	an = bz
	ao = bA
	ap = bB
	aq = bC
	ar = bD
	as = bE
	at = bF
	au = bG
	av = bH
	aw = bI
	ax = bJ
	ay = bK
	az = bL
	aA = bM
	aB = bN
	goto f
J:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = U
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 88
	m.StepsLeft = h
	return 0
g:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aC = bV
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	O = -1
	aD = f + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = f + 20
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = N & int32(int64(O<<(uint(aE)%32))^int64(O))
	aI = O
	aJ = aE
	aK = aG
	P = N
	u = f + 16
	v = f + 3
	aL = N
	Q = aD
	R = f + 2
	S = f + 8
	T = aF
	U = aG
	goto j
l:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = int32(int64(i) + int64(int32(12)<<(uint(aP)%32)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch aQ {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	aT = g << 2
	b1 = *(*int32)(unsafe.Add(a, uint32(aT+w)))
	x = aT
	y = b1
c:
	Y = x
	p = y
	z = aQ
	A = aP
	goto m
M:
	aS = g << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(aS+w)))
	x = aS
	y = b0
	goto c
L:
	aR = g << 1
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aR+w))))
	x = aR
	y = bZ
	goto c
K:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g+w))))
	x = V
	y = bY
	goto c
n:
	switch p {
	case 0:
		goto N
	case 1:
		a6 = Y
		a7 = z
		a8 = A
		a9 = W
		ba = n
		bb = o
		goto w
	default:
	}
	aV = 12
	aW = f + aV
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = U + p*aV
	b6 = *(*int32)(unsafe.Add(a, uint32(aX-24)))
	C = base.B2i32(P == b6)
	Z = aX
	D = b5
	E = aW
	goto o
N:
	aU = f + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b3 + 1
	j = -1
	if e == j {
		goto O
	}
	B = int32(int64(i) + int64(int32(12)<<(uint(A)%32)))
	switch z {
	case 0:
		bm = B
		bn = j
		aj = e
		goto D
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(B+e<<2))) = 0
	k = j
	l = e
	goto a
O:
	k = j
	l = g
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(B+e<<2))) = 0
	k = j
	l = e
	goto a
P:
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(B+e<<1))) = uint16(b4)
	k = j
	l = e
	goto a
p:
	if C == 0 {
		ad = C
		I = n
		J = o
		r = 1
		goto d
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(Z-20)))
	a0 = base.B2i32(aZ != t)
	if a0 == aY {
		ad = a0
		I = n
		J = o
		r = aY
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	F = cb
	G = aZ
	q = b8
	H = b9
	goto q
r:
	m.StepsLeft = h - 1
	cd = m.T0[F].(func(*base.Module, int32, int32) int32)(m, t, G)
	a = m.M
	h = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto J
	}
	aa = cd
	goto s
t:
	a2 = F
	a3 = q
	a4 = H
	a5 = aa
	goto u
v:
	ae = -2
	cj = *(*int32)(unsafe.Add(a, uint32(E)))
	if cj != D {
		s = ae
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(T)))
	if i != af {
		s = ae
		goto b
	}
	if r != 0 {
		ck = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		ag = ae
		ah = e
		be = r
		bf = af
		ai = ck
		bg = af
		bh = I
		bi = J
		goto B
	}
	k = p
	l = g
	goto a
x:
	bc = g
	goto y
z:
	bd = e
	goto A
C:
	bj = -1
	bk = int32(int64(bj<<(uint(ai)%32)) ^ int64(bj))
	bl = int32(uint32(X) >> 11)
	g = bk & (bl + g*5 + 1)
	V = ag
	e = ah
	aM = bk
	aN = be
	aO = bf
	W = ai
	i = bg
	X = bl
	n = bh
	o = bi
	goto k
E:
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+aj))) = uint8(co)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	goto H
I:
	m.StepsLeft = h
	return s
}
func Fn9749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, b9, ca, cb, cc, cd, e, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, u, aH, c, ba, bb, bc, bd, be, aI, aJ, aK, aL, cq int32
	var cr, cs, ct, cu, cv, cw, g, cx, cy, bf, aM, bg, cz, bh, aN, aO int32
	var d, aa, y, cA, aP, bi, A, bj, B, bk, aQ, aR, aS, aT, cB, aU int32
	var C, ab, cC, bl, bm, bn, aV, aW, cD, bo, cE, cF, aX, cG, F, aY int32
	var cH, D, v, w, x, cI, cJ, bp, cK, G, cL, cM, cN, bq, ac, br int32
	var bs, bt, bu, cO, bv, cP, aZ, bw, bx, by, ad, P, ae, H, I, cQ int32
	var bz, cR, cS, cT, bA, af, cU, bB, bC, cV, cW, a0, cX, cY, Q, ag int32
	var R, S, cZ, c0, c1, a1, c2, bD, bE, J, a2, ah, bF, ai, aj, ak int32
	var al, c3, bG, bH, bI, T, am, an, ao, c4, bJ, c5, c6, c7, bK, U int32
	var c8, bL, bM, c9, da, a3, ap, db, aq, dc, dd, de, df, dg, K, dh int32
	var di, dj, dk, dl, dm, ar, E, z, a4, bN, bO, dn, do, dp, dq, dr int32
	var ds, dt, a5, du, dv, bP, bQ, L, bR, V, dw, dx, bS, dy, dz, a6 int32
	var dA, bT, bU, N, dB, as, dC, dD, bV, dE, at, dF, dG, au, dH, a7 int32
	var dI, bW, dJ, av, bX, dK, bY, bZ, W, dL, b0, a8, dM, b1, b2, b3 int32
	var dN, dO, dP, dQ, dR, dS, O, dT, dU, dV, b4, dW, b5, b6, X, Y int32
	var aw, ax, ay, az, aA, aB, aC, dX, aD, dY, dZ, aE, d0, d1, d2, a9 int32
	var d3, b7, Z, d4, aF, d5, d6, d7, aG, d8, d9, b8, ea, i, j, k int32
	var l, n, o, p, q, r, s, t, eb, ec, ed, ee, ef, eg, f, eh int32
	var ei, ej int32
	h = 0
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	u = l0
	aH = l1
	c = l2
	ba = h
	bb = h
	bc = h
	bd = h
	be = h
	aI = h
	aJ = h
	aK = h
	aL = h
k:
	cq = m.G1
	if cq == 2 {
		goto l
	}
	g = h
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	aN = ba
	aO = bb
	d = bc
	aa = bd
	y = be
o:
	cA = m.G1
	if cA == 0 {
		goto p
	}
	bi = aO
q:
	A = aH
	bj = aN
	B = bi
	bk = aa
	aQ = aI
	aR = aJ
	aS = aK
	aT = aL
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto s
	}
	C = bj
	ab = bk
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	aW = ab
v:
	cD = m.G1
	bo = 0
	if base.B2i32(cD == bo)|base.B2i32(g == bo) != 0 {
		goto w
	}
	aX = C
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
z:
	F = aX
	aY = aW
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
	D = aQ
	v = aR
	w = aS
	x = aT
C:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	G = aY
E:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	bs = A
	bt = F
	bu = B
I:
	cO = m.G1
	if cO == 0 {
		goto J
	}
	ad = u
	P = bs
	ae = bt
	H = bu
	I = y
K:
	cQ = m.G1
	if ad != 0 {
		goto L
	}
	bz = 1
M:
	if bz != 0 {
		goto N
	}
	af = ae
O:
	cU = m.G1
	if cU == 0 {
		goto P
	}
	Q = ad
	ag = af
	R = G
	S = D
Q:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	a1 = ag
S:
	c2 = m.G1
	if c2 == 0 {
		b6 = Q
		X = P
		Y = a1
		aw = H
		ax = R
		ay = I
		az = S
		aA = v
		aB = w
		aC = x
		goto T
	}
	bD = Q
	bE = P
	J = a1
	a2 = H
	ah = R
	bF = I
	ai = S
	aj = v
	ak = w
	al = x
U:
	c3 = m.G1
	if c3 == 0 {
		goto V
	}
	T = bD
	am = bE
	an = a2
	ao = bF
W:
	c4 = m.G1
	if ao != 0 {
		goto X
	}
	bJ = 1
Y:
	if bJ != 0 {
		goto Z
	}
	U = an
aa:
	c8 = m.G1
	if c8 == 0 {
		goto ab
	}
	ap = ao
ac:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
	b5 = J
ae:
	b6 = T
	X = am
	Y = b5
	aw = U
	ax = ah
	ay = ap
	az = ai
	aA = aj
	aB = ak
	aC = al
T:
	dX = m.G1
	if dX != 0 {
		goto af
	}
	aD = base.B2i32(0 < Y)
ag:
	dY = m.G1
	if dY == 0 {
		goto ah
	}
	aE = aD
ai:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
	a9 = Y
ak:
	d3 = m.G1
	if d3 == 0 {
		b8 = a9
		goto al
	}
	b7 = aE
	Z = a9
am:
	d4 = m.G1
	if d4 != 0 {
		goto an
	}
	aF = X - Z
ao:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 8) != 0 {
		goto ap
	}
	aG = Z
aq:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
as:
	b8 = aG
al:
	ea = m.G1
	if ea == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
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
	u = ce
	aH = cp
	c = cf
	ba = cg
	bb = ci
	bc = ch
	bd = cj
	be = ck
	aI = cl
	aJ = cm
	aK = cn
	aL = co
	goto k
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = t
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = s
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 48
	m.StepsLeft = b
	return 0
l:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	g = cw
	goto m
n:
	cy = m.G0
	bf = cy - 288
	m.G0 = bf
	aM = c + 16
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&8192 != 0 {
		goto au
	}
	bh = aM
av:
	aN = bh
	aO = bg
	d = bf
	aa = base.B2i32(u <= 0)
	y = aM
	goto o
au:
	cz = *(*int32)(unsafe.Add(a, uint32(aM)))
	bh = cz
	goto av
p:
	if aa != 0 {
		bD = u
		bE = aH
		J = aN
		a2 = aO
		ah = aa
		bF = y
		ai = aI
		aj = aJ
		ak = aK
		al = aL
		goto U
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	bi = aP
	goto q
s:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aU
	C = aU
	ab = base.B2i32(aU == 0)
	goto t
u:
	if ab != 0 {
		aV = ab
		goto c
	}
	bl = C & 3
	if bl != 0 {
		aV = bl
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = base.B2i32(bm&31 == 5)
	if bm&31 == 5 {
		F = C
		aY = bn
		goto A
	}
	aV = bn
c:
	aW = aV
	goto v
w:
	m.StepsLeft = b - 1
	cE = Fn7622(m, C, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = u
		j = A
		k = C
		l = B
		n = aW
		o = y
		p = aQ
		q = aR
		r = aS
		s = aT
		t = 0
		goto a
	}
	aX = cE
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aX
	goto z
B:
	D = d + 8
	v = d + 16
	w = base.B2i32(B == 0)
	x = d + 12
	goto C
D:
	m.StepsLeft = b - 1
	cJ = Fn4598(m, c, F)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cK = m.G1
	if cK == bp {
		i = u
		j = A
		k = F
		l = B
		n = aY
		o = y
		p = D
		q = v
		r = w
		s = x
		t = bp
		goto a
	}
	G = cJ
	goto E
F:
	m.StepsLeft = b - 1
	Fn9831(m, F, v, w, x, D, G)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = u
		j = A
		k = F
		l = B
		n = G
		o = y
		p = D
		q = v
		r = w
		s = x
		t = 2
		goto a
	}
	goto G
H:
	bq = A + 4
	ac = B + 1
	br = base.B2i32(ac != u)
	if ac != u {
		A = bq
		bj = br
		B = ac
		bk = G
		aQ = D
		aR = v
		aS = w
		aT = x
		goto r
	}
	bs = bq
	bt = br
	bu = ac
	goto I
J:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&8192 != 0 {
		goto aw
	}
	aZ = y
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bx = 127
	by = int32(uint32(bv)>>22) & bx
	ad = base.B2i32(by != bx)
	P = bw
	ae = by
	H = aZ + bw
	I = aZ
	goto K
aw:
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = cP
	goto ax
L:
	bz = cQ
	goto M
N:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 3) != 0 {
		goto ay
	}
	bA = ae
az:
	af = bA
	goto O
ay:
	m.StepsLeft = b - 1
	cS = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		i = ad
		j = P
		k = ae
		l = H
		n = G
		o = I
		p = D
		q = v
		r = w
		s = x
		t = 3
		goto a
	}
	bA = cS
	goto az
P:
	bB = 0
	if af < bB {
		a0 = bB
		goto d
	}
	bC = af & 16777215
	cV = *(*int32)(unsafe.Add(a, _consts[56]))
	if cV <= bC {
		a0 = 0
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bC<<4)+uint32(_consts[57])))
	a0 = cW
d:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = cY
	ag = cX
	R = d + 16
	S = a0
	goto Q
R:
	m.StepsLeft = b - 1
	c0 = Fn9832(m, I, H, S, R, ag, Q)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = Q
		j = P
		k = ag
		l = H
		n = R
		o = I
		p = S
		q = v
		r = w
		s = x
		t = 4
		goto a
	}
	a1 = c0
	goto S
V:
	bG = 127
	bH = int32(uint32(a2)>>22) & bG
	bI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	T = J + bI
	am = bI
	an = bH
	ao = base.B2i32(bH != bG)
	goto W
X:
	bJ = c4
	goto Y
Z:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 5) != 0 {
		goto aA
	}
	bK = an
aB:
	U = bK
	goto aa
aA:
	m.StepsLeft = b - 1
	c6 = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = T
		j = am
		k = J
		l = an
		n = ah
		o = ao
		p = ai
		q = aj
		r = ak
		s = al
		t = 5
		goto a
	}
	bK = c6
	goto aB
ab:
	bL = 0
	if U < bL {
		a3 = bL
		goto e
	}
	bM = U & 16777215
	c9 = *(*int32)(unsafe.Add(a, _consts[56]))
	if c9 <= bM {
		a3 = 0
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(bM<<4)+uint32(_consts[57])))
	a3 = da
e:
	ap = a3
	goto ac
ad:
	aq = 0
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	ar = c
	E = J
	z = T
	a4 = ap
	bN = aq
	bO = aq
aD:
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	a5 = aq
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
	L = bN
	bR = aq
	V = bO
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
aJ:
	dx = m.G1
	bS = 0
	if base.B2i32(dx == bS)|base.B2i32(a5 == bS) != 0 {
		goto aK
	}
	a6 = ar
aL:
	dA = m.G1
	if dA == 0 {
		goto aM
	}
	bT = L
aN:
	bU = a6
	N = bT
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB != 0 {
		goto aP
	}
	as = V + 12
aQ:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(a5 == 1) != 0 {
		goto aR
	}
	at = as
aS:
	dF = m.G1
	if dF == 0 {
		goto aT
	}
	a7 = N
aU:
	dI = m.G1
	if dI == 0 {
		W = a7
		goto b
	}
	bW = a7
aV:
	dJ = m.G1
	if dJ == 0 {
		goto aW
	}
	bZ = bW
aX:
	W = bZ
b:
	dL = m.G1
	if dL != 0 {
		goto aY
	}
	b0 = W - E
aZ:
	a8 = b0
f:
	dM = m.G1
	if dM == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dW = m.G1
	if dW == 1 {
		i = T
		j = am
		k = J
		l = U
		n = ah
		o = ap
		p = ai
		q = aj
		r = ak
		s = al
		t = 6
		goto a
	}
	b5 = b4
	goto ae
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 24
	dg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	di = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ar = dh
	E = di
	z = dj
	a4 = dk
	bN = dl
	bO = dm
	goto aD
h:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = b3
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = V
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 24
	b4 = 0
	goto g
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a5 = dt
	goto aF
aG:
	dv = m.G0
	bP = dv - 16
	m.G0 = bP
	bQ = 0
	L = bQ
	bR = base.B2i32(E == bQ)
	V = bP
	goto aH
aI:
	if bR != 0 {
		a8 = L
		goto f
	}
	if uint32(z) <= uint32(E) {
		a8 = L
		goto f
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	dy = Fn9564(m, ar)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		b1 = ar
		b2 = L
		b3 = 0
		goto h
	}
	a6 = dy
	goto aL
aM:
	if a6 != 0 {
		bW = L
		goto aV
	}
	bT = E
	goto aN
aP:
	as = bU
	goto aQ
aR:
	m.StepsLeft = b - 1
	dD = Fn4607(m, N, z, as, a4)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dE = m.G1
	if dE == bV {
		b1 = as
		b2 = N
		b3 = bV
		goto h
	}
	at = dD
	goto aS
aT:
	if uint32(at-9) < 5 {
		goto i
	}
	if at == 0 {
		goto i
	}
	if at != 32 {
		W = N
		goto b
	}
i:
	dG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	au = N + dG
	dH = base.B2i32(uint32(au) < uint32(z))
	if uint32(au) < uint32(z) {
		bU = dH
		N = au
		goto aO
	}
	a7 = au
	goto aU
aW:
	av = E
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bX != 0 {
		goto a2
	}
a3:
	bY = av + 1
	if bY != z {
		av = bY
		goto a1
	}
	bZ = z
	goto aX
a2:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[79]))))
	if dK == 0 {
		W = av
		goto b
	}
	goto a3
aY:
	b0 = W
	goto aZ
a0:
	m.G0 = V + 16
	b4 = a8
	goto g
af:
	aD = b6
	goto ag
ah:
	if aD != 0 {
		b7 = aD
		Z = Y
		goto am
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[14]))
	aE = dZ
	goto ai
aj:
	m.StepsLeft = b - 1
	d1 = Fn9510(m, aE, c)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		i = aE
		j = X
		k = Y
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 7
		goto a
	}
	a9 = d1
	goto ak
an:
	aF = b7
	goto ao
ap:
	m.StepsLeft = b - 1
	d6 = Fn9591(m, c, Z, aF)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		i = aF
		j = X
		k = Z
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 8
		goto a
	}
	aG = d6
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9571(m, aG, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		i = aF
		j = X
		k = aG
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 9
		goto a
	}
	goto as
at:
	m.G0 = d + 288
	m.StepsLeft = b
	return b8
}
func Fn9750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bv, bw, bx, by, bz, e, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, i, P, c, aW, aX, as, aY, at, Q, R, S, T, bM int32
	var bN, bO, bP, bQ, bR, bS, g, bT, bU, aZ, bV, a0, a1, au, d, U int32
	var bW, a2, av, bX, a3, bY, bZ, V, b0, a4, a5, b1, b2, aw, ax, b3 int32
	var b4, a6, ay, W, v, az, b5, aA, a7, y, a8, a9, z, aB, aC, aD int32
	var aE, b6, aF, A, X, b7, ba, bb, bc, aG, aH, b8, b9, bd, ca, aI int32
	var cb, D, aJ, cc, B, C, w, x, cd, ce, cf, E, cg, ch, ci, be int32
	var Y, bf, aK, bg, F, cj, ck, bh, bi, Z, aa, cl, bj, cm, cn, co int32
	var bk, ab, cp, bl, bm, cq, cr, aL, cs, ct, aM, bn, cu, cv, G, ac int32
	var ad, H, I, J, K, cw, cx, cy, aN, cz, bo, bp, L, aO, aP, ae int32
	var aQ, aR, aS, aT, cA, bq, af, aU, cB, cC, cD, br, bs, N, O, ag int32
	var ah, ai, aj, ak, al, am, cE, an, cF, cG, ao, cH, cI, cJ, aV, cK int32
	var bt, ap, cL, aq, cM, cN, cO, ar, cP, cQ, bu, cR, j, k, l, n int32
	var o, p, q, r, s, t, u, cS, cT, cU, cV, cW, cX, f, cY, cZ int32
	var c0 int32
	h = 0
	bv = m.G1
	if bv == 2 {
		goto e
	}
	i = l0
	P = l1
	c = l2
	aW = h
	aX = h
	as = h
	aY = h
	at = h
	Q = h
	R = h
	S = h
	T = h
f:
	bM = m.G1
	if bM == 2 {
		goto g
	}
	g = h
h:
	bT = m.G1
	if bT == 0 {
		goto i
	}
	au = aW
	d = aX
	U = aY
j:
	bW = m.G1
	if U != 0 {
		goto k
	}
	a2 = 1
l:
	av = 0
	bX = m.G1
	if base.B2i32(bX == av)|base.B2i32(g == av) != 0 {
		goto m
	}
	a3 = av
n:
	if a3 != 0 {
		goto o
	}
	V = au
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	ay = V
	W = as
	v = U
	az = at
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	a7 = az
t:
	y = P
	a8 = ay
	a9 = W
	z = a7
	aB = Q
	aC = R
	aD = S
	aE = T
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	A = a8
	X = a9
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	aH = X
y:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aI = A
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
C:
	D = aI
	aJ = aH
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	B = aB
	C = aC
	w = aD
	x = aE
F:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	E = aJ
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	aK = y
	bg = D
	F = z
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	Z = i
	aa = bg
N:
	cl = m.G1
	if Z != 0 {
		goto O
	}
	bj = 1
P:
	if bj != 0 {
		goto Q
	}
	ab = aa
R:
	cp = m.G1
	if cp == 0 {
		goto S
	}
	G = Z
	ac = aK
	ad = ab
	H = E
	I = v
	J = B
	K = C
T:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
	aN = ad
V:
	cz = m.G1
	if cz == 0 {
		bs = G
		N = ac
		O = aN
		ag = H
		ah = I
		ai = F
		aj = J
		ak = K
		al = w
		am = x
		goto W
	}
	bo = G
	bp = ac
	L = aN
	aO = H
	aP = I
	ae = F
	aQ = J
	aR = K
	aS = w
	aT = x
X:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	af = bo
	aU = bp
Z:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	br = L
ab:
	bs = af
	N = aU
	O = br
	ag = aO
	ah = aP
	ai = ae
	aj = aQ
	ak = aR
	al = aS
	am = aT
W:
	cE = m.G1
	if cE != 0 {
		goto ac
	}
	an = base.B2i32(0 < O)
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	ao = an
af:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	aV = O
ah:
	cK = m.G1
	if cK == 0 {
		bu = aV
		goto ai
	}
	bt = ao
	ap = aV
aj:
	cL = m.G1
	if cL != 0 {
		goto ak
	}
	aq = N - ap
al:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
	ar = ap
an:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
ap:
	bu = ar
ai:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 48
	bz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = bA
	P = bL
	c = bB
	aW = bC
	aX = bD
	as = bE
	aY = bF
	at = bG
	Q = bH
	R = bI
	S = bJ
	T = bK
	goto f
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = u
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 48
	m.StepsLeft = b
	return 0
g:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	g = bS
	goto h
i:
	bU = m.G0
	aZ = bU - 288
	m.G0 = aZ
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = 127
	a1 = int32(uint32(bV)>>22) & a0
	au = a1
	d = aZ
	U = base.B2i32(a1 != a0)
	goto j
k:
	a2 = bW
	goto l
m:
	a3 = a2
	goto n
o:
	m.StepsLeft = b - 1
	bY = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = i
		k = P
		l = au
		n = as
		o = U
		p = at
		q = Q
		r = R
		s = S
		t = T
		u = 0
		goto a
	}
	V = bY
	goto p
q:
	a4 = 0
	if V < a4 {
		aw = a4
		goto b
	}
	a5 = V & 16777215
	b1 = *(*int32)(unsafe.Add(a, _consts[56]))
	if b1 <= a5 {
		aw = 0
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a5<<4)+uint32(_consts[57])))
	aw = b2
b:
	ax = c + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b3&32 != 0 {
		goto ar
	}
	a6 = ax
as:
	ay = a6
	W = base.B2i32(i <= 0)
	v = ax
	az = aw
	goto r
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	a6 = b4
	goto as
s:
	if W != 0 {
		bo = i
		bp = P
		L = ay
		aO = W
		aP = v
		ae = az
		aQ = Q
		aR = R
		aS = S
		aT = T
		goto X
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	a7 = aA
	goto t
v:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aF
	A = aF
	X = base.B2i32(aF == 0)
	goto w
x:
	if X != 0 {
		aG = X
		goto c
	}
	ba = A & 3
	if ba != 0 {
		aG = ba
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = base.B2i32(bb&31 == 5)
	if bb&31 == 5 {
		D = A
		aJ = bc
		goto D
	}
	aG = bc
c:
	aH = aG
	goto y
z:
	m.StepsLeft = b - 1
	b9 = Fn7622(m, A, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ca = m.G1
	if ca == bd {
		j = i
		k = y
		l = A
		n = aH
		o = v
		p = z
		q = aB
		r = aC
		s = aD
		t = aE
		u = bd
		goto a
	}
	aI = b9
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aI
	goto C
E:
	B = d + 12
	C = d + 8
	w = d + 16
	x = base.B2i32(z == 0)
	goto F
G:
	m.StepsLeft = b - 1
	ce = Fn4598(m, c, D)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = i
		k = y
		l = D
		n = aJ
		o = v
		p = z
		q = B
		r = C
		s = w
		t = x
		u = 2
		goto a
	}
	E = ce
	goto H
I:
	m.StepsLeft = b - 1
	Fn9831(m, D, w, x, B, C, E)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		j = i
		k = y
		l = D
		n = E
		o = v
		p = z
		q = B
		r = C
		s = w
		t = x
		u = 3
		goto a
	}
	goto J
K:
	be = y + 4
	Y = z + 1
	bf = base.B2i32(Y != i)
	if Y != i {
		y = be
		a8 = bf
		a9 = E
		z = Y
		aB = B
		aC = C
		aD = w
		aE = x
		goto u
	}
	aK = be
	bg = bf
	F = Y
	goto L
M:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = 127
	bi = int32(uint32(ck)>>22) & bh
	Z = base.B2i32(bi != bh)
	aa = bi
	goto N
O:
	bj = cl
	goto P
Q:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 4) != 0 {
		goto at
	}
	bk = aa
au:
	ab = bk
	goto R
at:
	m.StepsLeft = b - 1
	cn = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = Z
		k = aK
		l = aa
		n = E
		o = v
		p = F
		q = B
		r = C
		s = w
		t = x
		u = 4
		goto a
	}
	bk = cn
	goto au
S:
	bl = 0
	if ab < bl {
		aL = bl
		goto d
	}
	bm = ab & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[56]))
	if cq <= bm {
		aL = 0
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bm<<4)+uint32(_consts[57])))
	aL = cr
d:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cs&32 != 0 {
		goto av
	}
	aM = v
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = cv
	ac = bn
	ad = aL
	H = cu
	I = aM
	J = aM + bn
	K = d + 16
	goto T
av:
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	aM = ct
	goto aw
U:
	m.StepsLeft = b - 1
	cx = Fn9833(m, c, I, J, ad, K, H, G)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = G
		k = ac
		l = ad
		n = H
		o = I
		p = F
		q = J
		r = K
		s = w
		t = x
		u = 5
		goto a
	}
	aN = cx
	goto V
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = L + bq
	aU = bq
	goto Z
aa:
	m.StepsLeft = b - 1
	cC = Fn9835(m, c, L, af, ae)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		j = af
		k = aU
		l = L
		n = aO
		o = aP
		p = ae
		q = aQ
		r = aR
		s = aS
		t = aT
		u = 6
		goto a
	}
	br = cC
	goto ab
ac:
	an = bs
	goto ad
ae:
	if an != 0 {
		bt = an
		ap = O
		goto aj
	}
	cG = *(*int32)(unsafe.Add(a, _consts[14]))
	ao = cG
	goto af
ag:
	m.StepsLeft = b - 1
	cI = Fn9510(m, ao, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = ao
		k = N
		l = O
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = al
		t = am
		u = 7
		goto a
	}
	aV = cI
	goto ah
ak:
	aq = bt
	goto al
am:
	m.StepsLeft = b - 1
	cN = Fn9591(m, c, 0, aq)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = aq
		k = N
		l = ap
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = al
		t = am
		u = 8
		goto a
	}
	ar = cN
	goto an
ao:
	m.StepsLeft = b - 1
	Fn9571(m, ar, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		j = aq
		k = N
		l = ar
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = al
		t = am
		u = 9
		goto a
	}
	goto ap
aq:
	m.G0 = d + 288
	m.StepsLeft = b
	return bu
}
func Fn9866(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bg, bh, bi, bj, bk, h, bl, bm, bn, bo, bp, bq, br, bs, d int32
	var p, aI, aJ, ae, x, y, aK, bt, bu, bv, bw, bx, by, bz, z, bA int32
	var bB, aL, aM, A, K, bC, aN, af, bD, aO, ag, bE, L, ah, f, bF int32
	var l, aP, bG, bH, aQ, ai, bI, aR, N, bJ, O, bK, aS, q, bL, aT int32
	var bM, bN, B, bO, aj, aU, aV, bP, ak, aW, P, al, e, c, i, am int32
	var bQ, bR, C, bS, aX, bT, an, aY, Q, R, bU, aZ, bV, a0, ao, bW int32
	var j, a1, bX, bY, ap, a2, bZ, aq, a3, a4, D, ar, as, n, b0, a5 int32
	var b1, b2, at, b3, b4, au, a6, r, a7, av, aw, a8, a9, ba, ax, S int32
	var bb, ay, az, b5, b6, bc, b7, aA, aB, T, b8, bd, b9, ca, U, E int32
	var F, G, H, I, cb, cc, V, cd, ce, cf, s, t, o, u, v, w int32
	var cg, J, aC, aD, aE, aF, W, ch, ci, be, cj, bf, aG, aH, ck, cl int32
	var cm, X, Y, Z, aa, ab, ac, ad, cn, co, cp, cq, cr, cs, k, ct int32
	var cu, cv int32
	g = 0
	bg = m.G1
	if bg == 2 {
		goto h
	}
	d = l0
	p = l1
	aI = g
	aJ = g
	ae = g
	x = g
	y = g
	aK = g
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	z = g
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	L = aI
	ah = aJ
	f = aK
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	P = L
	al = ah
	e = ae
	c = x
	i = y
	am = g
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	D = d
	ar = P
	as = al
	n = i
q:
	b0 = m.G1
	a5 = 0
	if base.B2i32(b0 == a5)|base.B2i32(z == a5) != 0 {
		goto r
	}
	at = as
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	S = D
	bb = ar
	ay = at
	az = n
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	aB = S
	T = bb
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(z == 1) != 0 {
		goto x
	}
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	U = aB
	E = T
	F = ay
	G = e
	H = c
	I = az
d:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	V = U
B:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(z == 2) != 0 {
		goto C
	}
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	s = V
	t = E
	o = F
	u = G
	v = H
	w = I
a:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	J = s
	aC = t
	aD = o
	aE = u
	aF = v
	W = w
e:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	aG = J
	aH = aC
H:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(z == 3) != 0 {
		goto I
	}
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 32
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	br = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bl
	p = bs
	aI = bm
	aJ = bn
	ae = bo
	x = bp
	y = bq
	aK = br
	goto i
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ad
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = f
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 32
	m.StepsLeft = b
	return 0
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto k
l:
	bB = m.G0
	aL = bB - 32
	m.G0 = aL
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	A = d + 4
c:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K == 0 {
		goto L
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if bC&8220 != 0 {
		goto M
	}
	aO = K
N:
	ag = aO
O:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ag+94))))
	L = ag
	ah = bE & 32
	f = aL
	goto m
f:
	switch d {
	case 0:
		A = 28506244
		goto c
	default:
	case 2:
		goto P
	case 6:
		goto Q
	}
	if d&1 != 0 {
		goto R
	}
	aM = 28507740
S:
	A = aM
	goto c
Q:
	A = 28506240
	goto c
P:
	A = 28506236
	goto c
R:
	aM = 28506172
	goto S
L:
	ag = 0
	goto O
M:
	aN = K
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if bD&8220 != 0 {
		aN = af
		goto T
	}
	aO = af
	goto N
n:
	if ah == 0 {
		goto U
	}
	O = L
V:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if bK&1 != 0 {
		goto W
	}
	aS = 96
X:
	q = *(*int32)(unsafe.Add(a, uint32(O+aS)))
	bL = base.B2i32(q == 2)
	if q == 2 {
		U = d
		E = O
		F = bL
		G = q
		H = x
		I = y
		goto d
	}
	aT = q + 20
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if bM&1 == 0 {
		goto Y
	}
	B = aT
Z:
	bO = base.B2i32(B == 0)
	if B == 0 {
		U = d
		E = B
		F = bO
		G = q
		H = x
		I = y
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	aV = aU & 8192
	if aV != 0 {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	ak = bP
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aW & 1040384
	al = base.B2i32(10 < ak)
	e = aj
	c = ak
	i = aV
	am = aW
	goto o
U:
	l = L
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = base.B2i32(aP&8223 != 8194)
	if aP&8223 != 8194 {
		U = d
		E = l
		F = bG
		G = ae
		H = x
		I = y
		goto d
	}
	if l == 0 {
		goto ad
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bH&8220 != 0 {
		goto ae
	}
	aR = l
af:
	N = aR
ag:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(N+94))))
	if bJ&32 == 0 {
		l = N
		goto ac
	}
	O = N
	goto V
ad:
	N = 0
	goto ag
ae:
	aQ = l
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aQ+20)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bI&8220 != 0 {
		aQ = ai
		goto ah
	}
	aR = ai
	goto af
W:
	aS = 104
	goto X
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	B = bN
	goto Z
aa:
	ak = int32(uint32(aU)>>15) & 127
	goto ab
p:
	if al == 0 {
		goto ai
	}
	if P != 0 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j = bW
ak:
	a1 = c - 1
	if i == 0 {
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+a1<<2+12)))
	aq = bZ >> 1
	a3 = base.B2i32(aq != j)
	if aq != j {
		J = d
		aC = j
		aD = a3
		aE = e
		aF = c
		W = aq
		goto e
	}
	a4 = a3
am:
	D = c - 3
	ar = j
	as = a4
	n = e + 12
	goto q
ai:
	if P != 0 {
		goto an
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	C = bR
ao:
	bS = base.B2i32(c != C)
	if c != C {
		S = d
		bb = C
		ay = bS
		az = i
		goto u
	}
	aX = -1
	bT = base.B2i32(c <= 0)
	if c <= 0 {
		s = bT
		t = C
		o = aX
		u = e
		v = c
		w = i
		goto a
	}
	an = e + 12
	aY = 0
	Q = aY
	R = aY
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto aq
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aZ = bU
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(aZ+R)))
	if p == bV {
		goto as
	}
	a0 = R + 4
	ao = Q + 1
	if c != ao {
		Q = ao
		R = a0
		goto ap
	}
	s = ao
	t = a0
	o = aX
	u = an
	v = c
	w = i
	goto a
an:
	C = int32(uint32(am)>>13) & 127
	goto ao
aq:
	aZ = an
	goto ar
as:
	s = Q
	t = R
	o = Q
	u = an
	v = c
	w = i
	goto a
aj:
	j = int32(uint32(am)>>13) & 127
	goto ak
al:
	bX = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+a1<<2)))
	ap = bY >> 1
	a2 = base.B2i32(ap == j)
	if ap == j {
		a4 = a2
		goto am
	}
	J = d
	aC = j
	aD = a2
	aE = e
	aF = c
	W = ap
	goto e
r:
	m.StepsLeft = b - 1
	b1 = Fn9936(m, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		X = D
		Y = ar
		Z = as
		aa = e
		ab = c
		ac = n
		ad = 0
		goto b
	}
	at = b1
	goto s
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	au = b4 & 8192
	a6 = int32(uint32(at) >> 3)
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = D & a6
	if au == 0 {
		goto au
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n+r<<2)))
	if aw != p {
		ax = aw
		goto g
	}
	a8 = n
	a9 = aw
av:
	ba = *(*int32)(unsafe.Add(a, uint32(a8+r<<2+4)))
	s = ba
	t = r
	o = ba >> 1
	u = a9
	v = au
	w = n
	goto a
g:
	if ax&-3 != 0 {
		goto aw
	}
	s = D
	t = r
	o = -1
	u = ax
	v = au
	w = n
	goto a
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	av = *(*int32)(unsafe.Add(a, uint32(a7+r<<2)))
	if av == p {
		a8 = a7
		a9 = av
		goto av
	}
	ax = av
	goto g
aw:
	a6 = r*5 + 2
	goto at
v:
	b6 = *(*int32)(unsafe.Add(a, _consts[76]))
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if bc&1040384 != 0 {
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	aA = b7
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	aB = aA
	T = b6
	goto w
ax:
	aA = int32(uint32(bc)>>13) & 127
	goto ay
x:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25355192, f)
	a = m.M
	b = m.StepsLeft
	bd = 1
	b9 = m.G1
	if b9 == bd {
		X = aB
		Y = T
		Z = ay
		aa = e
		ab = c
		ac = az
		ad = bd
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cc = *(*int32)(unsafe.Add(a, _consts[76]))
	V = cc
	goto B
C:
	m.StepsLeft = b - 1
	Fn5036(m, V, 25185877, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		X = V
		Y = E
		Z = F
		aa = G
		ab = H
		ac = I
		ad = 2
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = f + 32
	m.StepsLeft = b
	return o
G:
	ci = *(*int32)(unsafe.Add(a, _consts[76]))
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if be&1040384 != 0 {
		goto az
	}
	cj = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bf = cj
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	aG = f + 16
	aH = ci
	goto H
az:
	bf = int32(uint32(be)>>13) & 127
	goto aA
I:
	m.StepsLeft = b - 1
	Fn5036(m, aH, 25355237, aG)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		X = aG
		Y = aH
		Z = aD
		aa = aE
		ab = aF
		ac = W
		ad = 3
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bM, bN, bO, bP, bQ, d, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, c, Y, G, H, aS, aT, aU, am, Z, aV, aa, ab, b3 int32
	var b4, b5, b6, b7, b8, b9, g, ca, aW, aX, aY, cb, cc, an, aZ, ao int32
	var N, h, w, cd, a0, O, a1, ce, ap, A, aq, cf, a2, ac, cg, ch int32
	var ci, cj, ck, P, cl, cm, cn, co, cp, ar, as, ad, a3, a4, cq, cr int32
	var cs, ct, cu, cv, cw, a5, cx, cy, at, a6, cz, cA, cB, au, av, cC int32
	var a7, cD, cE, a8, cF, cG, cH, cI, cJ, cK, cL, Q, cM, cN, cO, a9 int32
	var cP, i, cQ, aw, ba, cR, bb, cS, bc, I, B, ax, J, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, ae, c1, c2, c3, c4, c5, c6, c7, c8, bd, c9 int32
	var da, db, dc, dd, de, df, be, dg, dh, di, dj, dk, bf, bg, dl, ay int32
	var dm, dn, do, af, dp, dq, dr, az, ds, ag, bh, dt, bi, aA, aB, aC int32
	var aD, du, dv, dw, bj, bk, aE, bl, bm, C, D, E, F, dx, bn, bo int32
	var dy, bp, dz, ah, K, x, y, dA, bq, dB, br, dC, dD, j, dE, dF int32
	var R, dG, dH, dI, dJ, dK, S, dL, dM, dN, dO, dP, aF, aG, T, bs int32
	var bt, dQ, dR, dS, dT, dU, dV, dW, aH, dX, dY, aI, bu, dZ, aJ, bv int32
	var ai, d0, d1, aj, d2, bw, bx, d3, d4, aK, d5, d6, d7, d8, aL, d9 int32
	var ea, by, eb, bz, ec, bA, bB, bC, ed, ee, ef, eg, eh, ei, U, ej int32
	var ek, el, bD, em, e, en, eo, ep, eq, er, es, et, eu, aM, ev, ew int32
	var ex, ey, ez, eA, eB, eC, bE, eD, eE, eF, eG, eH, eI, eJ, bF, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, V, eT, eU, eV, bG, bH, W, eW int32
	var bI, eX, aN, eY, bJ, bK, X, L, z, eZ, bL, ak, al, e0, aO, aP int32
	var e1, e2, aQ, e3, aR, e4, e5, e6, k, l, n, o, p, q, r, s int32
	var t, u, e7, e8, e9, fa, fb, fc, f, fd, fe, ff int32
	v = 0
	bM = m.G1
	if bM == 2 {
		goto k
	}
	c = l0
	Y = l1
	G = l2
	H = l3
	aS = v
	aT = v
	aU = v
	am = v
	Z = v
	aV = v
	aa = v
	ab = v
l:
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	g = v
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	ao = aS
	N = aT
	h = aU
	w = aV
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	ap = ao
	A = N
	aq = am
r:
	cf = m.G1
	a2 = 0
	if base.B2i32(cf == a2)|base.B2i32(g == a2) != 0 {
		goto s
	}
	i = Z
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	I = ap
	B = aq
	ax = aa
	J = ab
v:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	ay = ax
x:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	af = ay
z:
	dp = m.G1
	if dp == 0 {
		goto A
	}
	aB = I
	aC = A
	aD = h
B:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	dw = m.G1
	if dw == 0 {
		goto E
	}
	bk = aC
F:
	aE = aB
	bl = bk
	bm = aD
	C = B
	D = i
	E = af
	F = J
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	ah = aE
	K = bl
	x = bm
	y = w
I:
	dA = m.G1
	if K != 0 {
		goto J
	}
	bq = 1
K:
	if bq != 0 {
		goto L
	}
	bG = c
	bH = ah
	W = K
M:
	eW = m.G1
	if eW == 0 {
		goto N
	}
	bJ = bG
	bK = bH
O:
	X = bJ
	L = bK
	z = W
b:
	eZ = m.G1
	if eZ == 0 {
		goto P
	}
	ak = X
	al = L
Q:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	aP = ak
S:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 8) != 0 {
		goto T
	}
U:
	aQ = aP
d:
	e3 = m.G1
	if e3 == 0 {
		goto V
	}
	aR = aQ
W:
	e4 = m.G1
	if e4 == 0 {
		goto X
	}
Y:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(g == 9) != 0 {
		goto Z
	}
c:
	m.StepsLeft = b
	return
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 48
	bQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bR
	Y = b2
	G = bS
	H = bT
	aS = bU
	aT = bV
	aU = bW
	am = bX
	Z = bZ
	aV = bY
	aa = b0
	ab = b1
	goto l
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = u
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 48
	m.StepsLeft = b
	return
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	g = b9
	goto n
o:
	aW = int32(uint32(Y) >> 9)
	aX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aY = aX + 20
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if cb&1 == 0 {
		goto aa
	}
	an = aY
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = base.B2i32(uint32(aZ) <= uint32(aW))
	N = aZ
	h = an
	w = aW
	goto p
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(aY)))
	an = cc
	goto ab
q:
	if ao == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	a0 = 16
ae:
	O = a0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = O << 1
	ce = base.B2i32(uint32(O) <= uint32(w))
	if uint32(O) <= uint32(w) {
		O = a1
		goto af
	}
	ap = a1
	A = O
	aq = ce
	goto r
ac:
	aE = h
	bl = N
	bm = h
	C = am
	D = Z
	E = aa
	F = ab
	goto G
ad:
	a0 = N << 1
	goto ae
s:
	ac = 0
	cg = m.G1
	if cg == 2 {
		goto ag
	}
	ar = ac
	as = 8
	ad = 27865280
	a3 = ac
	a4 = ac
ah:
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	a5 = ac
aj:
	cx = m.G1
	if cx == 0 {
		goto ak
	}
	au = a3
	av = a4
al:
	cC = m.G1
	a7 = 0
	if base.B2i32(cC == a7)|base.B2i32(a5 == a7) != 0 {
		goto am
	}
	a8 = ad
an:
	cF = m.G1
	if cF == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		k = c
		l = ap
		n = A
		o = h
		p = aq
		q = Z
		r = w
		s = aa
		t = ab
		u = 0
		goto a
	}
	i = a9
	goto t
ag:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 20
	ck = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	cm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(P)+8))
	co = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ar = cl
	as = cm
	ad = cn
	a3 = cp
	a4 = co
	goto ah
ap:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = au
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	a9 = 0
	goto e
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a5 = cw
	goto aj
ak:
	cy = m.G0
	at = cy - 16
	m.G0 = at
	m.StepsLeft = b - 1
	a6 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a6
	cz = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+328)))
	au = cB
	av = at
	goto al
am:
	m.StepsLeft = b - 1
	cD = Fn5613(m, au, ar, as, ad)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ap
	}
	a8 = cD
	goto an
ao:
	m.G0 = av + 16
	a9 = a8
	goto e
u:
	aw = i + 20
	ba = i + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bb = cR & 1
	if bb != 0 {
		goto aq
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aw)))
	bc = cS
ar:
	I = aw
	B = bc
	ax = bb
	J = ba
	goto v
aq:
	bc = aw
	goto ar
w:
	cU = m.G1
	if cU == 2 {
		goto as
	}
	ae = i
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
ax:
	da = m.G1
	if da == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bg = 1
	dl = m.G1
	if dl == bg {
		k = c
		l = I
		n = A
		o = h
		p = B
		q = i
		r = w
		s = ax
		t = J
		u = bg
		goto a
	}
	ay = bf
	goto x
as:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ae = c0
	goto at
az:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + be
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ae
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + be
	bf = 0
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
	Fn8316(m, ae)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto az
	}
	goto ax
ay:
	bf = ae
	goto f
y:
	m.StepsLeft = b - 1
	dn = Fn5614(m, A, 4)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		k = c
		l = I
		n = A
		o = h
		p = B
		q = i
		r = w
		s = ay
		t = J
		u = 2
		goto a
	}
	af = dn
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B+4))) = af
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dq&1 == 0 {
		goto aA
	}
	az = I
aB:
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = ds << 2
	if ag == 0 {
		aA = h
		goto g
	}
	if ag == 0 {
		aA = h
		goto g
	}
	bh = 4
	dt = *(*int32)(unsafe.Add(a, uint32(az+bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(h+bh)))
	base.MemoryCopy(m, dt, bi, ag)
	aA = bi
g:
	aB = az
	aC = ag
	aD = aA
	goto B
aA:
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	az = dr
	goto aB
C:
	m.StepsLeft = b - 1
	Fn5708(m, i)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		k = c
		l = aB
		n = aC
		o = aD
		p = B
		q = i
		r = w
		s = af
		t = J
		u = 3
		goto a
	}
	goto D
E:
	bj = c + 8
	*(*int32)(unsafe.Add(a, uint32(bj))) = i
	bk = bj
	goto F
H:
	bn = w << 2
	bo = aE + 4
	dy = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = bn + dy
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	ah = bp
	K = dz
	x = bo
	y = bn
	goto I
J:
	bq = dA
	goto K
L:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 4) != 0 {
		goto aC
	}
	j = ah
aD:
	dE = m.G1
	if dE == 0 {
		goto aE
	}
aF:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(g == 5) != 0 {
		goto aG
	}
	e = K
aH:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 6) != 0 {
		goto aI
	}
aJ:
	eQ = m.G1
	if eQ == 0 {
		goto aK
	}
	V = c
aL:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 7) != 0 {
		goto aM
	}
aN:
	eV = m.G1
	if eV == 0 {
		X = V
		L = j
		z = e
		goto b
	}
	bG = V
	bH = j
	W = e
	goto M
aC:
	br = 1
	m.StepsLeft = b - 1
	dC = Fn5614(m, br, 4104)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == br {
		k = c
		l = ah
		n = K
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 4
		goto a
	}
	j = dC
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(j))) = 2199023256064
	goto aF
aG:
	R = 0
	dG = m.G1
	if dG == 2 {
		goto aO
	}
	aF = R
	aG = j
	T = 27865488
	bs = R
	bt = R
aP:
	dQ = m.G1
	if dQ == 2 {
		goto aQ
	}
	aH = R
aR:
	dX = m.G1
	if dX == 0 {
		goto aS
	}
	aJ = bs
	bv = R
	ai = bt
aT:
	d0 = m.G1
	if d0 == 0 {
		goto aU
	}
	aj = aF
aV:
	d2 = m.G1
	bw = 0
	if base.B2i32(d2 == bw)|base.B2i32(aH == bw) != 0 {
		goto aW
	}
aX:
	d4 = m.G1
	if d4 == 0 {
		goto aY
	}
	aK = aj
aZ:
	d5 = m.G1
	if d5 == 0 {
		goto a0
	}
	aL = ai
a1:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aH == 1) != 0 {
		goto a2
	}
	bz = T
a3:
	ec = m.G1
	if ec == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	em = m.G1
	if em == 1 {
		k = c
		l = j
		n = K
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 5
		goto a
	}
	e = bD
	goto aH
aO:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aF = dL
	aG = dM
	T = dN
	bs = dP
	bt = dO
	goto aP
i:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bC
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aJ
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	bD = 0
	goto h
aQ:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aH = dW
	goto aR
aS:
	dY = m.G0
	aI = dY - 16
	m.G0 = aI
	m.StepsLeft = b - 1
	bu = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bu
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(T+60))))
	aJ = aI
	bv = base.B2i32(dZ&2 == 0)
	ai = bu
	goto aT
aU:
	if bv != 0 {
		aK = aF
		goto aZ
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[76]))
	aj = d1
	goto aV
aW:
	bx = 0
	m.StepsLeft = b - 1
	Fn5036(m, aj, 25300009, bx)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bA = aj
		bB = ai
		bC = bx
		goto i
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+12)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+328)))
	aL = d8
	goto a1
a2:
	m.StepsLeft = b - 1
	ea = Fn5610(m, aL, aK, 0, aG, T, 24)
	a = m.M
	b = m.StepsLeft
	by = 1
	eb = m.G1
	if eb == by {
		bA = aK
		bB = aL
		bC = by
		goto i
	}
	bz = ea
	goto a3
a4:
	m.G0 = aJ + 16
	bD = bz
	goto h
aI:
	eo = m.G1
	if eo == 2 {
		goto a5
	}
	aM = e
a6:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto a7
	}
	bE = 0
a8:
	if base.B2i32(ev == 0)|base.B2i32(bE == 0) != 0 {
		goto a9
	}
ba:
	eE = m.G1
	if eE == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eP = m.G1
	if eP == 1 {
		k = c
		l = j
		n = e
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 6
		goto a
	}
	goto aJ
a5:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aM = eu
	goto a6
bb:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + bF
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aM
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + bF
	goto j
a7:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bE = eC
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn8316(m, aM)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bb
	}
	goto ba
aK:
	eR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y+eR))) = e
	if e == 0 {
		X = c
		L = j
		z = e
		goto b
	}
	if e&3 != 0 {
		X = c
		L = j
		z = e
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	V = eS
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5606(m, V, e)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		k = V
		l = j
		n = e
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 7
		goto a
	}
	goto aN
N:
	bI = W + 20
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	aN = eX & 1
	if aN != 0 {
		X = aN
		L = bI
		z = W
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = aN
	bK = eY
	goto O
P:
	bL = L + Y&511<<3
	*(*int32)(unsafe.Add(a, uint32(bL+12))) = G
	ak = base.B2i32(G == 0)
	al = bL + 8
	goto Q
R:
	if ak != 0 {
		aQ = ak
		goto d
	}
	aO = G & 3
	if aO != 0 {
		aQ = aO
		goto d
	}
	aP = aO
	goto S
T:
	m.StepsLeft = b - 1
	Fn5606(m, z, G)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		k = aP
		l = al
		n = z
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 8
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(al))) = H
	aR = base.B2i32(H == 0)
	goto W
X:
	if aR != 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5606(m, z, H)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		k = aR
		l = al
		n = z
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 9
		goto a
	}
	goto c
	goto c
}
func Fn9990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bo, bp, bq, br, bs, f, bt, bu, bv, bw, bx, by, bz, c, e int32
	var p, ah, ai, u, q, bA, bB, bC, bD, bE, bF, bG, aj, bH, i, ak int32
	var al, am, an, ao, v, ap, w, aq, ar, as, x, y, z, bI, at, au int32
	var av, aw, A, B, j, ax, bJ, C, ay, az, D, aA, aB, aC, aD, aE int32
	var E, aF, aG, aH, aI, aJ, F, G, k, bK, aK, aL, bL, bM, r, bN int32
	var aM, h, H, aN, aO, I, aP, J, K, L, aQ, aR, aS, bO, N, aT int32
	var aU, O, P, aV, aW, aX, Q, R, aY, S, T, aZ, a0, a1, U, V int32
	var a2, a3, a4, bP, W, bQ, a5, X, Y, a6, bR, l, bS, bT, s, bU int32
	var bV, a7, n, bW, a8, t, o, Z, a9, ba, aa, bb, bc, bd, ab, be int32
	var bf, ac, bg, bh, ad, ae, bi, bX, af, bj, bk, ag, bY, bl, bZ, bm int32
	var b0, bn, b1, b2, b3, b4, b5, b6, g, b7, b8, b9 int32
	d = 0
	bo = m.G1
	if bo == 2 {
		goto e
	}
	c = l0
	e = l1
	p = l2
	ah = d
	ai = d
	u = d
	q = d
f:
	bA = m.G1
	if bA == 2 {
		goto g
	}
	aj = d
h:
	bH = m.G1
	if bH == 0 {
		goto i
	}
	A = d
	B = ah
	j = ai
	ax = q
j:
	bJ = m.G1
	if bJ == 0 {
		goto k
	}
	G = B
	k = ax
l:
	bK = m.G1
	aK = 0
	if base.B2i32(bK == aK)|base.B2i32(aj == aK) != 0 {
		goto m
	}
	r = u
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	a7 = j
p:
	n = a7
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
e:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	by = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c = bt
	e = bu
	p = bv
	ah = bw
	ai = bx
	u = bz
	q = by
	goto f
t:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
	m.StepsLeft = b
	return
g:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aj = bG
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i <= 0 {
		au = q
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+12)))
	al = 2
	am = ak + i<<(uint(al)%32)
	an = 1
	ao = i - an
	v = ao & e
	ap = *(*int32)(unsafe.Add(a, uint32(am+v<<(uint(al)%32))))
	if e != int32(uint32(ap)>>(uint(an)%32)) {
		goto u
	}
	at = v
v:
	*(*int32)(unsafe.Add(a, uint32(ak+at<<2))) = p
	m.StepsLeft = b
	return
c:
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = av>>1 + av
	A = aw
	B = base.B2i32(aw < i)
	j = i
	ax = au
	goto j
u:
	w = 1
	aq = v
	ar = ap
	as = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar&1 == 0 {
		au = as
		goto c
	}
	x = 1
	y = (w + aq) & ao
	z = *(*int32)(unsafe.Add(a, uint32(am+y<<2)))
	bI = base.B2i32(int32(uint32(z)>>(uint(x)%32)) != e)
	if int32(uint32(z)>>(uint(x)%32)) != e {
		w = w + x
		aq = y
		ar = z
		as = bI
		goto w
	}
	at = y
	goto v
k:
	if B != 0 {
		n = j
		goto q
	}
	C = 4
	ay = *(*int32)(unsafe.Add(a, uint32(c+C)))
	az = ay + ay>>1
	D = 2
	aA = az>>(uint(D)%32) | az>>3
	aB = aA | aA>>(uint(D)%32)
	aC = aB | aB>>(uint(C)%32)
	aD = aC | aC>>8
	aE = (aD|aD>>16)<<(uint(D)%32) + C
	if aE < j {
		goto x
	}
	F = aE
y:
	G = F << 3
	k = F
	goto l
x:
	E = 2
	aF = A>>(uint(E)%32) | A>>3
	aG = aF>>(uint(E)%32) | aF
	aH = 4
	aI = aG>>(uint(aH)%32) | aG
	aJ = aI>>8 | aI
	F = (aJ>>16|aJ)<<(uint(E)%32) + aH
	goto y
m:
	aL = 1
	m.StepsLeft = b - 1
	bL = Fn5614(m, aL, G)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == aL {
		goto t
	}
	r = bL
	goto n
o:
	aM = c + 12
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 0 {
		goto z
	}
	aN = k - 1
	aO = 2
	I = r + k<<(uint(aO)%32)
	aP = 0
	J = aP
	K = aP
	L = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = K << 2
	aR = *(*int32)(unsafe.Add(a, uint32(h+H<<(uint(aO)%32)+aQ)))
	aS = int32(uint32(aR) >> 1)
	if aS != 0 {
		goto B
	}
	U = J
	V = L
C:
	a2 = K + 1
	if H != a2 {
		J = U
		K = a2
		L = V
		goto A
	}
	a3 = U
	a4 = V
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(aM))) = r
	*(*int32)(unsafe.Add(a, uint32(c+8))) = a4
	*(*int32)(unsafe.Add(a, uint32(c+4))) = a3
	bP = m.G0
	W = bP - 16
	m.G0 = W
	if h == 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[54]))
	if bQ != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn12692(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = W + 16
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = bV
	goto p
z:
	a3 = 0
	a4 = d
	goto D
B:
	bO = *(*int32)(unsafe.Add(a, uint32(aQ+h)))
	N = aS & aN
	aT = 2
	aU = I + N<<(uint(aT)%32)
	O = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(aT) <= uint32(O) {
		goto F
	}
	T = O
	aZ = N
G:
	a0 = aZ << 2
	*(*int32)(unsafe.Add(a, uint32(r+a0))) = bO
	*(*int32)(unsafe.Add(a, uint32(a0+I))) = aR&-2 | T
	a1 = 1
	U = J + a1
	V = L + (T ^ a1)
	goto C
F:
	P = 1
	aV = O
	aW = N
	aX = aU
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aV | Q
	R = (P + aW) & aN
	aY = I + R<<2
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(Q) < uint32(S) {
		P = P + Q
		aV = S
		aW = R
		aX = aY
		goto H
	}
	T = S
	aZ = R
	goto G
E:
	a5 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a5 == 0 {
		goto I
	}
	l = a5
J:
	if l == 0 {
		s = l
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[63]))
	if bS != 0 {
		s = l
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+328)))
	m.StepsLeft = b - 1
	Fn5700(m, bT, h)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	bU = Fn5582(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, bU, h)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	m.StepsLeft = b - 1
	X = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	Y = 0
	if X == Y {
		s = Y
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if a6 == 0 {
		s = Y
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	l = bR
	goto J
r:
	a8 = n - 1
	t = a8 & e
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o == 0 {
		ad = t
		ae = n
		goto d
	}
	Z = 2
	a9 = o + n<<(uint(Z)%32) + t<<(uint(Z)%32)
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(ba) < uint32(Z) {
		ad = t
		ae = n
		goto d
	}
	aa = 1
	bb = t
	bc = a9
	bd = ba
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd | ab
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = 2
	ac = (aa + bb) & a8
	bg = o + be<<(uint(bf)%32) + ac<<(uint(bf)%32)
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(ab) < uint32(bh) {
		aa = aa + ab
		bb = ac
		bc = bg
		bd = bh
		goto K
	}
	ad = ac
	ae = be
d:
	bi = c + 4
	bX = *(*int32)(unsafe.Add(a, uint32(bi)))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bX + af
	bj = 2
	bk = ad << (uint(bj) % 32)
	ag = bk + (o + ae<<(uint(bj)%32))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bY&af == 0 {
		goto L
	}
	bn = af
M:
	*(*int32)(unsafe.Add(a, uint32(bk+o))) = p
	*(*int32)(unsafe.Add(a, uint32(ag))) = bn | e<<1
	goto s
L:
	bl = c + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bZ + bm
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	bn = b0 & bm
	goto M
}
func Fn10980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cA, cB, cC, cD, cE, l, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var d, f, al, c, h, bw, bx, by, aW, cO, cP, cQ, cR, cS, cT, cU int32
	var i, cV, cW, aX, A, g, am, cX, bz, cY, cZ, e, c0, an, c1, F int32
	var c2, c3, c4, aY, ao, j, c5, c6, aZ, c7, c8, c9, da, db, a0, dc int32
	var dd, de, a1, bA, bB, df, dg, dh, di, dj, dk, dl, bC, dm, dn, a2 int32
	var do, ap, a3, aq, dp, bD, dq, dr, a4, ds, dt, bE, du, dv, dw, dx int32
	var dy, dz, a5, dA, dB, dC, bF, bG, dD, G, dE, bH, bI, bJ, dF, dG int32
	var ar, dH, a6, a7, a8, dI, dJ, dK, dL, dM, dN, dO, dP, as, dQ, dR int32
	var dS, dT, dU, dV, dW, bK, dX, dY, at, dZ, bL, d0, d1, bM, d2, d3 int32
	var d4, d5, d6, d7, bN, d8, d9, ea, eb, ec, a9, ed, k, ee, ef, H int32
	var eg, bO, eh, ei, ej, ek, el, bP, em, en, ba, bb, eo, ep, eq, er int32
	var es, et, eu, bc, ev, ew, I, ex, bQ, ey, ez, bd, eA, bR, eB, eC int32
	var bS, eD, bT, bU, eE, bV, bW, eF, eG, eH, eI, eJ, eK, bX, eL, eM int32
	var eN, bY, eO, be, eP, eQ, bf, bZ, J, au, av, eR, aw, eS, eT, eU int32
	var eV, eW, K, eX, eY, eZ, e0, e1, e2, B, U, ax, b0, b1, bg, e3 int32
	var e4, e5, e6, e7, e8, e9, V, fa, fb, b2, fc, fd, bh, L, fe, ff int32
	var ay, fg, b3, fh, fi, W, fj, fk, X, fl, fm, b4, fn, az, fo, fp int32
	var fq, bi, fr, fs, ft, aA, aB, aC, aD, aE, fu, fv, fw, fx, fy, fz int32
	var N, fA, fB, fC, fD, fE, fF, fG, bj, aF, fH, bk, aG, fI, b5, aH int32
	var b6, b7, fJ, fK, b8, Y, Z, aa, bl, fL, fM, fN, fO, b9, aI, fP int32
	var bm, fQ, aJ, fR, fS, fT, fU, fV, O, fW, fX, fY, fZ, f0, f1, x int32
	var ab, ac, ad, y, ca, f2, f3, f4, f5, f6, f7, f8, ae, f9, ga, cb int32
	var gb, gc, z, cc, gd, ge, cd, ce, gf, gg, P, gh, gi, aK, Q, gj int32
	var gk, cf, gl, af, gm, aL, cg, ch, ci, gn, bn, bo, bp, aM, gp, gq int32
	var cj, ck, cl, cm, cn, gr, bq, co, cp, cq, cr, gs, gt, br, gu, gv int32
	var gw, aN, aO, aP, aQ, aR, aS, gx, gy, gz, gA, gB, gC, R, gD, gE int32
	var gF, gG, n, C, D, E, gH, bs, gI, aT, aU, aV, gJ, gK, gL, bt int32
	var gM, cs, ct, cu, ag, ah, ai, aj, S, ak, gN, cv, cw, cx, cy, bu int32
	var cz, gO, gP, bv, gQ, gR, gS, o, p, q, r, s, t, u, v, gT int32
	var gU, gV, gW, gX, gY, w, gZ, g0, g1 int32
	_ = eQ
	T = 0
	cA = m.G1
	if cA == 2 {
		goto n
	}
	d = l0
	f = l1
	al = l2
	c = l3
	h = l4
	bw = T
	bx = T
	by = T
	aW = T
o:
	cO = m.G1
	if cO == 2 {
		goto p
	}
	i = T
q:
	cV = m.G1
	if cV == 0 {
		goto r
	}
	A = bw
	g = bx
	am = by
s:
	cX = m.G1
	bz = 0
	if base.B2i32(cX == bz)|base.B2i32(i == bz) != 0 {
		goto t
	}
	e = am
u:
	c0 = m.G1
	if c0 != 0 {
		goto v
	}
	an = base.B2i32(e == 0)
w:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	ao = A
	j = an
y:
	c5 = m.G1
	if c5|h == 0 {
		goto z
	}
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	G = ao
B:
	dE = m.G1
	if dE == 0 {
		goto C
	}
	a7 = h
	a8 = G
D:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	k = a8
F:
	ee = m.G1
	if ee == 0 {
		goto G
	}
	H = a7
H:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
	be = c
J:
	eP = m.G1
	if eP == 0 {
		goto K
	}
	J = f
	au = be
	av = H
L:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	fE = m.G1
	if fE == 0 {
		goto O
	}
	Y = J
	Z = au
	aa = av
	bl = k
P:
	fL = m.G1
	if fL|Z == 0 {
		aI = Y >> 1
		goto Q
	}
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	b9 = bl
S:
	aI = b9
Q:
	fP = m.G1
	if fP != 0 {
		goto T
	}
	bm = 1
U:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
W:
	n = bm
	C = Z
	D = aa
	E = aI
b:
	gH = m.G1
	if gH == 0 {
		goto X
	}
	aT = C
	aU = D
	aV = E
Y:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(i == 7) != 0 {
		goto Z
	}
	bt = n
aa:
	gM = m.G1
	if gM == 0 {
		goto ab
	}
	ct = d
	cu = aV
ac:
	ag = ct
	ah = bt
	ai = aT
	aj = aU
	S = cu
	ak = j
c:
	gN = m.G1
	if gN == 0 {
		goto ad
	}
	cv = ag
	cw = ah
	cx = ai
	cy = aj
	bu = S
	cz = ak
ae:
	gO = m.G1
	if gO == 0 {
		goto af
	}
	bv = cv
ag:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(i == 8) != 0 {
		goto ah
	}
ai:
	gS = m.G1
	if gS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 36
	cE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = cF
	f = cN
	al = cG
	c = cH
	h = cI
	bw = cJ
	bx = cK
	by = cL
	aW = cM
	goto o
a:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = v
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 36
	m.StepsLeft = b
	return 0
p:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	i = cU
	goto q
r:
	cW = m.G0
	aX = cW - 48
	m.G0 = aX
	A = -1
	g = aX
	am = aX + 40
	goto s
t:
	m.StepsLeft = b - 1
	cY = Fn10825(m, f, 157, am)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		o = d
		p = f
		q = c
		r = h
		s = A
		t = am
		u = aW
		v = 0
		goto a
	}
	e = cY
	goto u
v:
	an = aW
	goto w
x:
	if an != 0 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = an
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if F == 0 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = F
		goto c
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if c2&15 == 7 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = F
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if c3&16 != 0 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = F
		goto c
	}
	if c&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	c4 = Fn9954(m, c)
	a = m.M
	b = m.StepsLeft
	aY = c4
al:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 6
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aY
	ao = aY
	j = F
	goto y
ak:
	aY = c<<8 | 14
	goto al
z:
	n = 1
	C = c
	D = h
	E = ao
	goto b
A:
	aZ = 0
	c7 = m.G1
	if c7 == 2 {
		goto am
	}
	a1 = e
	bA = aZ
	bB = aZ
an:
	df = m.G1
	if df == 2 {
		goto ao
	}
	bC = aZ
ap:
	dm = m.G1
	if dm == 0 {
		goto aq
	}
	ap = a1
	a3 = bA
	aq = bB
ar:
	dp = m.G1
	bD = 0
	if base.B2i32(dp == bD)|base.B2i32(bC == bD) != 0 {
		goto as
	}
	a4 = ap
at:
	ds = m.G1
	if ds == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bG = 1
	dD = m.G1
	if dD == bG {
		o = d
		p = f
		q = c
		r = h
		s = ao
		t = e
		u = j
		v = bG
		goto a
	}
	G = bF
	goto B
am:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(a0)))
	dd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	de = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = dc
	bA = de
	bB = dd
	goto an
av:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ap
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a3
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	bF = 0
	goto h
ao:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bC = dl
	goto ap
aq:
	dn = m.G0
	a2 = dn - 16
	m.G0 = a2
	do = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	ap = do
	a3 = a2 + 12
	aq = a2
	goto ar
as:
	m.StepsLeft = b - 1
	dq = Fn8063(m, ap, a3)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto av
	}
	a4 = dq
	goto at
au:
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.G0 = aq + 16
	if a4 != dt {
		goto aw
	}
	bE = 0
ax:
	bF = bE ^ a4
	goto h
aw:
	bE = -1
	goto ax
C:
	if 3 <= G {
		cv = d
		cw = f
		cx = c
		cy = h
		bu = G
		cz = j
		goto ae
	}
	bH = base.B2i32(G == 1)
	if bH == 0 {
		goto ay
	}
	bI = *(*int32)(unsafe.Add(a, _consts[53]))
	if bI == 0 {
		goto az
	}
	ar = bI
aA:
	dH = *(*int32)(unsafe.Add(a, uint32(ar+312)))
	a6 = base.B2i32(dH != 2)
	if a6 == 0 {
		goto aB
	}
	a7 = a6
	a8 = ar
	goto D
ay:
	n = 2
	C = c
	D = bH
	E = G
	goto b
az:
	bJ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bJ
	dF = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	ar = dG
	goto aA
aB:
	n = 1
	C = c
	D = a6
	E = ar
	goto b
E:
	dJ = m.G1
	if dJ == 2 {
		goto aC
	}
	as = e
aD:
	dQ = m.G1
	if dQ == 2 {
		goto aE
	}
	bK = 0
aF:
	dX = m.G1
	if dX == 0 {
		goto aG
	}
	at = as
aH:
	dZ = m.G1
	bL = 0
	if base.B2i32(dZ == bL)|base.B2i32(bK == bL) != 0 {
		goto aI
	}
	bM = at
aJ:
	d2 = m.G1
	if d2 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ed = m.G1
	if ed == 1 {
		o = d
		p = f
		q = c
		r = a7
		s = a8
		t = e
		u = j
		v = 2
		goto a
	}
	k = a9
	goto F
aC:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	as = dP
	goto aD
aL:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bN
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = at
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bN
	a9 = 0
	goto f
aE:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bK = dW
	goto aF
aG:
	if as != 0 {
		dY = *(*int32)(unsafe.Add(a, uint32(as+8)))
		at = dY
		goto aH
	}
	a9 = 2
	goto f
aI:
	m.StepsLeft = b - 1
	d0 = Fn8098(m, at)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aL
	}
	bM = d0
	goto aJ
aK:
	a9 = bM
	goto f
G:
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	H = ef
	goto H
I:
	bO = 0
	eh = m.G1
	if eh == 2 {
		goto aM
	}
	ba = c
	bb = bO
aN:
	eo = m.G1
	if eo == 2 {
		goto aO
	}
	bc = bO
aP:
	ev = m.G1
	if ev == 0 {
		goto aQ
	}
	I = ba
aR:
	ex = m.G1
	bQ = 0
	if base.B2i32(ex == bQ)|base.B2i32(bc == bQ) != 0 {
		goto aS
	}
	bd = bb
aT:
	eA = m.G1
	if bd != 0 {
		goto aU
	}
	bR = 1
aV:
	if bR != 0 {
		goto aW
	}
	bU = I
aX:
	eE = m.G1
	if eE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eO = m.G1
	if eO == 1 {
		o = d
		p = f
		q = c
		r = H
		s = k
		t = e
		u = j
		v = 3
		goto a
	}
	be = bY
	goto J
aM:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 8
	el = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bP)))
	en = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ba = em
	bb = en
	goto aN
j:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bW
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = I
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bY = 0
	goto i
aO:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bc = eu
	goto aP
aQ:
	m.StepsLeft = b - 1
	ew = Fn9933(m, ba)
	a = m.M
	b = m.StepsLeft
	I = ew
	goto aR
aS:
	m.StepsLeft = b - 1
	ey = Fn9655(m, I)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bV = bb
		bW = 0
		goto j
	}
	bd = ey
	goto aT
aU:
	bR = eA
	goto aV
aW:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(bc == 1) != 0 {
		goto aZ
	}
	bT = I
a0:
	bU = bT
	goto aX
aZ:
	m.StepsLeft = b - 1
	eC = Fn9640(m, I)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eD = m.G1
	if eD == bS {
		bV = bd
		bW = bS
		goto j
	}
	bT = eC
	goto a0
aY:
	bY = bU
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = be
	eQ = base.B2i32(H&8223 == 8194)
	if H&8223 == 8194 {
		goto a1
	}
	bf = 35
a2:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bf
	if H&8223 == 8194 {
		goto a3
	}
	bZ = f
a4:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bZ
	J = 1
	au = g + 16
	av = bf
	goto L
a1:
	bf = 46
	goto a2
a3:
	bZ = al
	goto a4
M:
	aw = 0
	eS = m.G1
	if eS == 2 {
		goto a5
	}
	B = 1
	U = 25216114
	ax = au
	b0 = aw
	b1 = aw
	bg = aw
a6:
	e3 = m.G1
	if e3 == 2 {
		goto a7
	}
	V = aw
a8:
	fa = m.G1
	if fa == 0 {
		goto a9
	}
	bh = b0
	L = b1
ba:
	fe = m.G1
	if fe == 0 {
		goto bb
	}
	ay = bh
bc:
	fg = m.G1
	b3 = 0
	if base.B2i32(fg == b3)|base.B2i32(V == b3) != 0 {
		goto bd
	}
	W = ay
be:
	fj = m.G1
	if fj == 0 {
		goto bf
	}
	X = bg
bg:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(V == 1) != 0 {
		goto bh
	}
	az = U
bi:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(V == 2) != 0 {
		goto bj
	}
	bi = B
bk:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(V == 3) != 0 {
		goto bl
	}
g:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
k:
	fD = m.G1
	if fD == 1 {
		o = d
		p = J
		q = au
		r = av
		s = k
		t = e
		u = j
		v = 4
		goto a
	}
	goto N
a5:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	B = eX
	U = e2
	ax = eY
	b0 = eZ
	b1 = e0
	bg = e1
	goto a6
d:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = aE
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aD
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 24
	goto k
a7:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	V = e9
	goto a8
a9:
	fb = m.G0
	b2 = fb - 16
	m.G0 = b2
	m.StepsLeft = b - 1
	fc = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bh = base.B2i32(fd == 2)
	L = b2
	goto ba
bb:
	if bh != 0 {
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, _consts[80]))
	if int32(uint32(ff)>>(uint(B)%32))&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ax
	ay = L + 12
	goto bc
bd:
	m.StepsLeft = b - 1
	fh = Fn11098(m, ay)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		aA = B
		aB = U
		aC = ay
		aD = bg
		aE = 0
		goto d
	}
	W = fh
	goto be
bf:
	fk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	X = fk
	goto bg
bh:
	m.StepsLeft = b - 1
	fm = Fn5044(m, 0, W, X, U, ax)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fn = m.G1
	if fn == b4 {
		aA = B
		aB = U
		aC = W
		aD = X
		aE = b4
		goto d
	}
	az = fm
	goto bi
bj:
	m.StepsLeft = b - 1
	fp = Fn5050(m, B)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		aA = B
		aB = az
		aC = W
		aD = X
		aE = 2
		goto d
	}
	bi = fp
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5049(m, az, bi)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		aA = bi
		aB = az
		aC = W
		aD = X
		aE = 3
		goto d
	}
	goto g
bm:
	m.G0 = L + 16
	goto k
O:
	fF = base.B2i32(k == 2)
	if k == 2 {
		n = J
		C = fF
		D = av
		E = k
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if fG&32 == 0 {
		goto bn
	}
	bk = k + 12
	aG = *(*int32)(unsafe.Add(a, uint32(bk)))
	fI = base.B2i32(aG == 2)
	if aG == 2 {
		n = J
		C = bk
		D = fI
		E = aG
		goto b
	}
	b5 = bk
	aH = aG
bo:
	b6 = aH + 16
	b7 = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if fJ&32 != 0 {
		goto bp
	}
	b8 = b6
bq:
	Y = b7
	Z = base.B2i32(b7&1 == 0)
	aa = b8
	bl = aH
	goto P
bn:
	bj = *(*int32)(unsafe.Add(a, uint32(k+20)))
	aF = *(*int32)(unsafe.Add(a, uint32(bj)))
	fH = base.B2i32(aF != 2)
	if aF != 2 {
		b5 = bj
		aH = aF
		goto bo
	}
	n = J
	C = bj
	D = fH
	E = aF
	goto b
bp:
	fK = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = fK
	goto bq
R:
	m.StepsLeft = b - 1
	fN = Fn7407(m, Y)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		o = d
		p = Y
		q = Z
		r = aa
		s = bl
		t = e
		u = j
		v = 5
		goto a
	}
	b9 = fN
	goto S
T:
	bm = Y
	goto U
V:
	aJ = 0
	fR = m.G1
	if fR == 2 {
		goto br
	}
	x = 1
	ab = aa
	ac = aI
	ad = 25264694
	y = aJ
	ca = aJ
bs:
	f2 = m.G1
	if f2 == 2 {
		goto bt
	}
	ae = aJ
bu:
	f9 = m.G1
	if f9 == 0 {
		goto bv
	}
	z = ca
	cc = aJ
bw:
	gd = m.G1
	if gd == 0 {
		goto bx
	}
by:
	ge = m.G1
	cd = 0
	if base.B2i32(ge == cd)|base.B2i32(ae == cd) != 0 {
		goto bz
	}
	P = ad
bA:
	gh = m.G1
	if gh == 0 {
		goto bB
	}
	aK = ab
	Q = ac
bC:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(ae == 1) != 0 {
		goto bD
	}
	af = aK
bE:
	gm = m.G1
	if gm == 0 {
		goto bF
	}
	bp = x
	aM = y
bG:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(ae == 2) != 0 {
		goto bH
	}
bI:
	cj = bp
	ck = af
	cl = Q
	cm = P
	cn = aM
bJ:
	gr = m.G1
	if gr == 0 {
		goto bK
	}
	bq = cj
	co = ck
	cp = cl
	cq = cm
	cr = cn
bL:
	gs = m.G1
	if gs == 0 {
		goto bM
	}
	br = bq
bN:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(ae == 3) != 0 {
		goto bO
	}
bP:
	gw = m.G1
	if gw == 0 {
		goto bQ
	}
l:
	gG = m.G1
	if gG == 1 {
		o = d
		p = bm
		q = Z
		r = aa
		s = aI
		t = e
		u = j
		v = 6
		goto a
	}
	goto W
br:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 24
	fV = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(O)))
	fX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	x = fW
	ab = fX
	ac = fY
	ad = fZ
	y = f0
	ca = f1
	goto bs
e:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = aS
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = z
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 24
	goto l
bt:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ae = f8
	goto bu
bv:
	ga = m.G0
	cb = ga - 16
	m.G0 = cb
	m.StepsLeft = b - 1
	gb = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	z = cb
	cc = base.B2i32(gc == 2)
	goto bw
bx:
	if cc != 0 {
		cj = x
		ck = ab
		cl = ac
		cm = ad
		cn = y
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	goto by
bz:
	ce = 0
	m.StepsLeft = b - 1
	gf = Fn5044(m, ce, ab, ac, ad, y)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		aN = x
		aO = ab
		aP = ac
		aQ = ad
		aR = y
		aS = ce
		goto e
	}
	P = gf
	goto bA
bB:
	gi = *(*int32)(unsafe.Add(a, _consts[81]))
	aK = gi
	Q = z + 12
	goto bC
bD:
	m.StepsLeft = b - 1
	gk = Fn9383(m, aK, x, Q)
	a = m.M
	b = m.StepsLeft
	cf = 1
	gl = m.G1
	if gl == cf {
		aN = x
		aO = aK
		aP = Q
		aQ = P
		aR = y
		aS = cf
		goto e
	}
	af = gk
	goto bE
bF:
	if af == 0 {
		bq = x
		co = af
		cp = Q
		cq = P
		cr = y
		goto bL
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aL == 0 {
		bn = x
		bo = 2
		goto m
	}
	cg = 0
	ch = base.B2i32(aL&1 == cg)
	if ch == cg {
		goto bR
	}
	m.StepsLeft = b - 1
	gn = Fn9954(m, aL)
	a = m.M
	b = m.StepsLeft
	bn = ch
	bo = gn
m:
	bp = bn
	aM = bo
	goto bG
bR:
	ci = aL << 8
	bn = ci
	bo = ci | 14
	goto m
bH:
	m.StepsLeft = b - 1
	Fn5049(m, P, aM)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		aN = bp
		aO = af
		aP = Q
		aQ = P
		aR = aM
		aS = 2
		goto e
	}
	goto bI
bK:
	m.G0 = z + 16
	goto l
bM:
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	gt = *(*int32)(unsafe.Add(a, _consts[15]))
	br = gt
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5036(m, br, 25296269, z)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		aN = br
		aO = co
		aP = cp
		aQ = cq
		aR = cr
		aS = 3
		goto e
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bs = d + 80
	gI = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	aT = gI
	aU = g + 32
	aV = bs
	goto Y
Z:
	m.StepsLeft = b - 1
	gK = Fn10858(m, d, al, 157, n, aU, e, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		o = d
		p = n
		q = aT
		r = aU
		s = aV
		t = e
		u = j
		v = 7
		goto a
	}
	bt = gK
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aT
	cs = bt & -3
	ct = cs
	cu = base.B2i32(cs != 0)
	goto ac
ad:
	m.G0 = g + 48
	m.StepsLeft = b
	return S
af:
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	gP = *(*int32)(unsafe.Add(a, _consts[15]))
	bv = gP
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5036(m, bv, 25359988, g)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		o = bv
		p = cw
		q = cx
		r = cy
		s = bu
		t = e
		u = cz
		v = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, d0, d1, d2, d3, d4, A, d5, d6, d7, d8, d9, ea, eb, ec, u int32
	var e, d, ar, c, cv, cw, a9, ed, ee, ef, eg, eh, ei, ej, f, ek int32
	var el, cx, as, v, em, V, F, en, eo, cy, cz, ba, bb, cA, cB, cC int32
	var W, cD, X, Q, x, ep, cE, eq, cF, cG, er, es, et, eu, ev, bc int32
	var ew, ex, ey, at, G, cH, ez, eA, eB, eC, eD, eE, eF, au, eG, eH int32
	var bd, g, eI, cI, be, eJ, cJ, eK, eL, av, eM, eN, eO, aw, eP, eQ int32
	var cK, eR, bf, eS, ax, bg, eT, eU, eV, cL, eW, bh, bi, bj, eX, eY int32
	var eZ, e0, e1, e2, bk, e3, e4, e5, cM, e6, bl, e7, cN, e8, e9, Y int32
	var cO, fa, cP, fb, fc, fd, fe, ff, bm, fg, fh, fi, ay, H, cQ, fj int32
	var fk, fl, fm, fn, fo, fp, az, fq, fr, bn, h, fs, cR, bo, ft, cS int32
	var fu, fv, aA, fw, fx, fy, aB, fz, fA, cT, fB, bp, fC, aC, bq, fD int32
	var fE, fF, cU, fG, br, bs, bt, fH, fI, fJ, fK, fL, fM, bu, fN, fO int32
	var fP, cV, cW, fQ, bv, fR, cX, fS, fT, Z, cY, fU, cZ, fV, fW, fX int32
	var fY, fZ, bw, f0, f1, f2, aD, I, c0, f3, f4, f5, f6, f7, f8, f9 int32
	var aE, ga, gb, bx, i, gc, c1, by, gd, c2, ge, gf, aF, gg, gh, gi int32
	var aG, gj, gk, c3, gl, bz, gm, aH, bA, gn, gp, gq, c4, gr, bB, bC int32
	var bD, gs, gt, gu, gv, gw, gx, bE, gy, gz, gA, c5, gB, bF, gC, gD int32
	var c6, gE, bG, gF, bH, gG, c7, gH, gI, gJ, gK, gL, bI, gM, gN, gO int32
	var aI, J, c8, gP, gQ, gR, gS, gT, gU, gV, aJ, gW, gX, bJ, j, gY int32
	var c9, bK, gZ, da, g0, g1, aK, g2, g3, g4, aL, g5, g6, db, g7, bL int32
	var g8, aM, bM, g9, ha, hb, dc, hc, bN, bO, bP, hd, he, hf, hg, hh int32
	var hi, bQ, hj, hk, hl, dd, hm, de, R, aa, hn, df, dg, dh, di, bR int32
	var bS, bT, bU, ho, dj, hp, hq, hr, hs, ht, bV, hu, hv, hw, aN, K int32
	var dk, hx, hy, hz, hA, hB, hC, hD, aO, hE, hF, bW, k, hG, dl, bX int32
	var hH, dm, hI, hJ, aP, hK, hL, hM, aQ, hN, hO, dn, hP, bY, hQ, aR int32
	var bZ, hR, hS, hT, do, hU, b0, b1, b2, hV, hW, hX, hY, hZ, h0, b3 int32
	var h1, h2, h3, dp, h4, dq, L, y, B, b4, h5, h6, C, h7, aS, ab int32
	var h8, b5, h9, ia, ib, ic, id, aT, ie, ig, ih, ii, N, aU, dr, b6 int32
	var ij, ik, il, im, in, io, ip, b7, iq, ir, aV, is, ds, it, iu, z int32
	var iv, b8, iw, ix, dt, iy, iz, du, iA, dv, dw, dx, iB, iC, iD, iE int32
	var iF, iG, aW, iH, iI, iJ, b9, iK, ac, iL, iM, iN, ca, iO, cb, cc int32
	var iP, cd, iQ, iR, iS, iT, iU, ad, iV, iW, iX, iY, iZ, ae, aX, aY int32
	var dy, ce, i0, i1, i2, i3, i4, i5, i6, S, i7, i8, aZ, i9, dz, ja int32
	var jb, D, jc, jd, T, je, jf, dA, jg, a0, jh, ji, jj, cf, jk, jl int32
	var jm, cg, jn, jo, jp, dB, jq, af, ag, ah, ai, jr, js, jt, ju, jv int32
	var jw, aj, jx, jy, jz, dC, jA, dD, a1, ak, jB, jC, al, dE, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, ch, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, dF, jV, jW, jX, jY, jZ, j0, j1, dG, j2, j3, j4, j5, j6, j7 int32
	var j8, dH, ci, cj, ck, cl, cm, j9, ka, a2, kb, kc, kd, a3, am, an int32
	var w, O, ao, ke, kf, dI, ap, a4, kg, dJ, cn, kh, dK, co, cp, a5 int32
	var ki, kj, kk, a6, dL, dM, dN, dO, dP, dQ, kl, cq, km, dR, dS, dT int32
	var kn, cr, ko, kp, kq, kr, ks, dU, kt, ku, P, U, kv, kw, kx, ky int32
	var kz, kA, kB, a7, kC, kD, dV, kE, a8, kF, dW, kG, kH, cs, kI, dX int32
	var kJ, kK, dY, kL, kM, kN, kO, kP, kQ, kR, kS, ct, cu, kT, kU, kV int32
	var kW, kX, kY, dZ, kZ, k0, k1, k2, k3, l, n, o, p, q, r, s int32
	var t, k4, k5, k6, k7, k8, k9, E, la, lb, lc int32
	aq = 0
	d0 = m.G1
	if d0 == 2 {
		goto B
	}
	u = l0
	e = l1
	d = l2
	ar = l3
	c = l4
	cv = aq
	cw = aq
	a9 = aq
C:
	ed = m.G1
	if ed == 2 {
		goto D
	}
	f = aq
E:
	ek = m.G1
	if ek == 0 {
		goto F
	}
	as = cv
	v = cw
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	X = u
	Q = as
	x = a9
I:
	ep = m.G1
	if X != 0 {
		goto J
	}
	cE = 1
K:
	if cE != 0 {
		goto L
	}
	cN = X
M:
	e8 = m.G1
	e9 = m.G1
	if e9 != 0 {
		goto N
	}
	Y = base.B2i32(c&2 == 0)
O:
	if Y != 0 {
		goto P
	}
	cO = 1
Q:
	if cO != 0 {
		goto R
	}
	cX = Y
S:
	fS = m.G1
	fT = m.G1
	if fT != 0 {
		goto T
	}
	Z = base.B2i32(c&8 == 0)
U:
	if Z != 0 {
		goto V
	}
	cY = 1
W:
	if cY != 0 {
		goto X
	}
	c6 = Z
Y:
	gE = m.G1
	if gE == 0 {
		goto Z
	}
	bH = c6
aa:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
	de = bH
ac:
	R = de
	aa = x
d:
	hn = m.G1
	if hn == 0 {
		goto ad
	}
	dh = Q
	di = v
ae:
	bR = R
	bS = dh
	bT = di
	bU = aa
af:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(f == 4) != 0 {
		goto ag
	}
	dq = bR
ah:
	L = dq
	y = bS
	B = bT
	b4 = bU
ai:
	h5 = m.G1
	if h5 == 0 {
		goto aj
	}
	C = b4
ak:
	h7 = m.G1
	if h7 == 0 {
		goto al
	}
	aS = e
	ab = d
am:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(f == 5) != 0 {
		goto an
	}
	ac = aS
ao:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(f == 6) != 0 {
		goto ap
	}
	ca = ab
aq:
	iO = m.G1
	if iO == 0 {
		a1 = ac
		ak = ca
		goto ar
	}
	cb = ac
	cc = ca
as:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(f == 7) != 0 {
		goto at
	}
	dD = cc
au:
	a1 = cb
	ak = dD
ar:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto av
	}
	al = c & 32
aw:
	if al != 0 {
		goto ax
	}
	dE = 1
ay:
	if dE != 0 {
		goto az
	}
aA:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
aC:
	j8 = m.G1
	if j8 == 0 {
		goto aD
	}
	dH = al
	ci = a1
	cj = ak
	ck = y
	cl = B
	cm = C
aE:
	j9 = m.G1
	if j9 == 0 {
		goto aF
	}
	a2 = dH
aG:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(f == 10) != 0 {
		goto aH
	}
aI:
	kd = m.G1
	if kd == 0 {
		goto aJ
	}
	a3 = a2
	am = ci
	an = cj
	w = ck
	O = cl
	ao = cm
e:
	ke = m.G1
	if ke == 0 {
		goto aK
	}
	cp = a3
	a5 = c
aL:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(f == 11) != 0 {
		goto aM
	}
aN:
	kk = m.G1
	if kk == 0 {
		goto aO
	}
	a6 = cp
	dL = am
	dM = an
	dN = a5
	dO = w
	dP = O
	dQ = ao
aP:
	kl = m.G1
	if kl == 0 {
		goto aQ
	}
	dS = dL
	dT = dN
aR:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(f == 12) != 0 {
		goto aS
	}
aT:
	k3 = m.G1
	if k3 == 0 {
		goto aU
	}
	m.StepsLeft = b
	return
B:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 32
	d4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(A)))
	d6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(A)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+4))
	u = d5
	e = ec
	d = d6
	ar = d7
	c = d8
	cv = d9
	cw = ea
	a9 = eb
	goto C
a:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = t
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = s
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 32
	m.StepsLeft = b
	return
D:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	f = ej
	goto E
F:
	el = m.G0
	cx = el - 16
	m.G0 = cx
	as = base.B2i32(e == 0)
	v = cx
	goto G
H:
	if as != 0 {
		dH = u
		ci = e
		cj = d
		ck = as
		cl = v
		cm = a9
		goto aE
	}
	V = *(*int32)(unsafe.Add(a, _consts[82]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&255 != 14 {
		goto aV
	}
aW:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(u+84))))
	cy = eo & 2
	if cy == 0 {
		goto aX
	}
	cD = cy
aY:
	X = base.B2i32(c&1 == 0)
	Q = cD
	x = V
	goto I
aV:
	if F == 0 {
		a3 = u
		am = e
		an = d
		w = F
		O = v
		ao = V
		goto e
	}
	if F&3 != 0 {
		a3 = u
		am = e
		an = d
		w = F
		O = v
		ao = V
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(F)))
	if en&31 != 20 {
		a3 = u
		am = e
		an = d
		w = F
		O = v
		ao = V
		goto e
	}
	goto aW
aX:
	cz = u + 104
	m.StepsLeft = b - 1
	Fn10150(m, cz)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(cz)))
	bb = *(*int32)(unsafe.Add(a, uint32(u+100)))
	if uint32(ba) < uint32(bb) {
		goto aZ
	}
	cA = (ba-bb)>>2 + 1
a0:
	cB = *(*int32)(unsafe.Add(a, uint32(u+108)))
	cC = int32(uint32(cB) >> 2)
	if cC == 0 {
		goto a1
	}
	if uint32(cB) < 8196 {
		goto a2
	}
	W = base.B2i32(uint32(cC-2048) < uint32(cA))
n:
	if W != 0 {
		a6 = u
		dL = e
		dM = d
		dN = c
		dO = W
		dP = v
		dQ = V
		goto aP
	}
	cD = W
	goto aY
aZ:
	cA = (bb - ba) >> 2
	goto a0
a1:
	W = 0
	goto n
a2:
	W = 1
	goto n
J:
	cE = ep
	goto K
L:
	eq = m.G1
	cF = 0
	if base.B2i32(eq == cF)|base.B2i32(f == cF) != 0 {
		goto a3
	}
	bl = X
a4:
	e7 = m.G1
	if e7 == 0 {
		R = bl
		aa = x
		goto d
	}
	cN = bl
	goto M
a3:
	cG = 0
	er = m.G1
	if er == 2 {
		goto a5
	}
	at = 25208581
	G = 41
	cH = cG
a6:
	ez = m.G1
	if ez == 2 {
		goto a7
	}
	au = cG
a8:
	eG = m.G1
	if eG == 0 {
		goto a9
	}
	g = cH
ba:
	eI = m.G1
	if eI == 0 {
		goto bb
	}
	be = at
bc:
	eJ = m.G1
	cJ = 0
	if base.B2i32(eJ == cJ)|base.B2i32(au == cJ) != 0 {
		goto bd
	}
be:
	eL = m.G1
	if eL == 0 {
		goto bf
	}
	av = be
o:
	eM = m.G1
	if eM == 0 {
		goto bg
	}
	aw = av
bh:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(au == 1) != 0 {
		goto bi
	}
	bf = aw
bj:
	eS = m.G1
	if eS == 0 {
		goto bk
	}
	ax = bf
	bg = G
bl:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(au == 2) != 0 {
		goto bm
	}
	cL = ax
bn:
	eW = m.G1
	if eW == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e6 = m.G1
	if e6 == 1 {
		l = X
		n = e
		o = d
		p = c
		q = Q
		r = v
		s = x
		t = 0
		goto a
	}
	bl = cM
	goto a4
a5:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bc)))
	ex = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	at = ew
	G = ey
	cH = ex
	goto a6
f:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bj
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = g
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	cM = 0
	goto p
a7:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	au = eF
	goto a8
a9:
	eH = m.G0
	bd = eH - 32
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 1610612736
	g = bd
	goto ba
bb:
	if at != 0 {
		av = at
		goto o
	}
	cI = 25404065
	if G == 0 {
		av = cI
		goto o
	}
	be = cI
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		bh = be
		bi = G
		bj = 0
		goto f
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	eN = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eN
	eO = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(eO)
	aw = g + 4
	goto bh
bi:
	m.StepsLeft = b - 1
	eQ = Fn9477(m, aw)
	a = m.M
	b = m.StepsLeft
	cK = 1
	eR = m.G1
	if eR == cK {
		bh = aw
		bi = G
		bj = cK
		goto f
	}
	bf = eQ
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bf
	ax = g + 4
	bg = g + 30
	goto bl
bm:
	m.StepsLeft = b - 1
	eU = Fn9451(m, 28507696, ax, bg)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bh = ax
		bi = bg
		bj = 2
		goto f
	}
	cL = eU
	goto bn
bo:
	m.G0 = g + 32
	cM = cL
	goto p
N:
	Y = cN
	goto O
P:
	cO = e8
	goto Q
R:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 1) != 0 {
		goto bp
	}
	bv = Y
bq:
	fR = m.G1
	if fR == 0 {
		R = bv
		aa = x
		goto d
	}
	cX = bv
	goto S
bp:
	cP = 0
	fb = m.G1
	if fb == 2 {
		goto br
	}
	ay = 25208623
	H = 43
	cQ = cP
bs:
	fj = m.G1
	if fj == 2 {
		goto bt
	}
	az = cP
bu:
	fq = m.G1
	if fq == 0 {
		goto bv
	}
	h = cQ
bw:
	fs = m.G1
	if fs == 0 {
		goto bx
	}
	bo = ay
by:
	ft = m.G1
	cS = 0
	if base.B2i32(ft == cS)|base.B2i32(az == cS) != 0 {
		goto bz
	}
bA:
	fv = m.G1
	if fv == 0 {
		goto bB
	}
	aA = bo
q:
	fw = m.G1
	if fw == 0 {
		goto bC
	}
	aB = aA
bD:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(az == 1) != 0 {
		goto bE
	}
	bp = aB
bF:
	fC = m.G1
	if fC == 0 {
		goto bG
	}
	aC = bp
	bq = H
bH:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(az == 2) != 0 {
		goto bI
	}
	cU = aC
bJ:
	fG = m.G1
	if fG == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cW = 1
	fQ = m.G1
	if fQ == cW {
		l = Y
		n = e
		o = d
		p = c
		q = Q
		r = v
		s = x
		t = cW
		goto a
	}
	bv = cV
	goto bq
br:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 12
	ff = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(bm)))
	fh = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ay = fg
	H = fi
	cQ = fh
	goto bs
g:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bt
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = h
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	cV = 0
	goto r
bt:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	az = fp
	goto bu
bv:
	fr = m.G0
	bn = fr - 32
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = 1610612736
	h = bn
	goto bw
bx:
	if ay != 0 {
		aA = ay
		goto q
	}
	cR = 25404065
	if H == 0 {
		aA = cR
		goto q
	}
	bo = cR
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		br = bo
		bs = H
		bt = 0
		goto g
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	fx = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = fx
	fy = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+30)) = uint16(fy)
	aB = h + 4
	goto bD
bE:
	m.StepsLeft = b - 1
	fA = Fn9477(m, aB)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fB = m.G1
	if fB == cT {
		br = aB
		bs = H
		bt = cT
		goto g
	}
	bp = fA
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bp
	aC = h + 4
	bq = h + 30
	goto bH
bI:
	m.StepsLeft = b - 1
	fE = Fn9451(m, 28507696, aC, bq)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		br = aC
		bs = bq
		bt = 2
		goto g
	}
	cU = fE
	goto bJ
bK:
	m.G0 = h + 32
	cV = cU
	goto r
T:
	Z = cX
	goto U
V:
	cY = fS
	goto W
X:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 2) != 0 {
		goto bL
	}
	bF = Z
bM:
	gC = m.G1
	if gC == 0 {
		goto bN
	}
	c6 = bF
	goto Y
bL:
	cZ = 0
	fV = m.G1
	if fV == 2 {
		goto bO
	}
	aD = 25208715
	I = 54
	c0 = cZ
bP:
	f3 = m.G1
	if f3 == 2 {
		goto bQ
	}
	aE = cZ
bR:
	ga = m.G1
	if ga == 0 {
		goto bS
	}
	i = c0
bT:
	gc = m.G1
	if gc == 0 {
		goto bU
	}
	by = aD
bV:
	gd = m.G1
	c2 = 0
	if base.B2i32(gd == c2)|base.B2i32(aE == c2) != 0 {
		goto bW
	}
bX:
	gf = m.G1
	if gf == 0 {
		goto bY
	}
	aF = by
s:
	gg = m.G1
	if gg == 0 {
		goto bZ
	}
	aG = aF
b0:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(aE == 1) != 0 {
		goto b1
	}
	bz = aG
b2:
	gm = m.G1
	if gm == 0 {
		goto b3
	}
	aH = bz
	bA = I
b4:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(aE == 2) != 0 {
		goto b5
	}
	c4 = aH
b6:
	gr = m.G1
	if gr == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gB = m.G1
	if gB == 1 {
		l = Z
		n = e
		o = d
		p = c
		q = Q
		r = v
		s = x
		t = 2
		goto a
	}
	bF = c5
	goto bM
bO:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 12
	fZ = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	f1 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	aD = f0
	I = f2
	c0 = f1
	goto bP
h:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = bD
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = i
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 12
	c5 = 0
	goto t
bQ:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	aE = f9
	goto bR
bS:
	gb = m.G0
	bx = gb - 32
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = 1610612736
	i = bx
	goto bT
bU:
	if aD != 0 {
		aF = aD
		goto s
	}
	c1 = 25404065
	if I == 0 {
		aF = c1
		goto s
	}
	by = c1
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		bB = by
		bC = I
		bD = 0
		goto h
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	gh = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gh
	gi = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(gi)
	aG = i + 4
	goto b0
b1:
	m.StepsLeft = b - 1
	gk = Fn9477(m, aG)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	gl = m.G1
	if gl == c3 {
		bB = aG
		bC = I
		bD = c3
		goto h
	}
	bz = gk
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bz
	aH = i + 4
	bA = i + 30
	goto b4
b5:
	m.StepsLeft = b - 1
	gp = Fn9451(m, 28507696, aH, bA)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		bB = aH
		bC = bA
		bD = 2
		goto h
	}
	c4 = gp
	goto b6
b7:
	m.G0 = i + 32
	c5 = c4
	goto t
bN:
	gD = *(*int32)(unsafe.Add(a, _consts[83]))
	R = bF
	aa = gD
	goto d
Z:
	bG = c & 16
	if bG != 0 {
		bH = bG
		goto aa
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = bG
	bS = gF
	bT = c & 4
	bU = x
	goto af
ab:
	c7 = 0
	gH = m.G1
	if gH == 2 {
		goto b8
	}
	aI = 25208667
	J = 47
	c8 = c7
b9:
	gP = m.G1
	if gP == 2 {
		goto ca
	}
	aJ = c7
cb:
	gW = m.G1
	if gW == 0 {
		goto cc
	}
	j = c8
cd:
	gY = m.G1
	if gY == 0 {
		goto ce
	}
	bK = aI
cf:
	gZ = m.G1
	da = 0
	if base.B2i32(gZ == da)|base.B2i32(aJ == da) != 0 {
		goto cg
	}
ch:
	g1 = m.G1
	if g1 == 0 {
		goto ci
	}
	aK = bK
u:
	g2 = m.G1
	if g2 == 0 {
		goto cj
	}
	aL = aK
ck:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aJ == 1) != 0 {
		goto cl
	}
	bL = aL
cm:
	g8 = m.G1
	if g8 == 0 {
		goto cn
	}
	aM = bL
	bM = J
co:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(aJ == 2) != 0 {
		goto cp
	}
	dc = aM
cq:
	hc = m.G1
	if hc == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hm = m.G1
	if hm == 1 {
		l = bH
		n = e
		o = d
		p = c
		q = Q
		r = v
		s = x
		t = 3
		goto a
	}
	de = dd
	goto ac
b8:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 12
	gL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(bI)))
	gN = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aI = gM
	J = gO
	c8 = gN
	goto b9
i:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = bP
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bN
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = j
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 12
	dd = 0
	goto v
ca:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	aJ = gV
	goto cb
cc:
	gX = m.G0
	bJ = gX - 32
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = 1610612736
	j = bJ
	goto cd
ce:
	if aI != 0 {
		aK = aI
		goto u
	}
	c9 = 25404065
	if J == 0 {
		aK = c9
		goto u
	}
	bK = c9
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		bN = bK
		bO = J
		bP = 0
		goto i
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	g3 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g3
	g4 = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(g4)
	aL = j + 4
	goto ck
cl:
	m.StepsLeft = b - 1
	g6 = Fn9477(m, aL)
	a = m.M
	b = m.StepsLeft
	db = 1
	g7 = m.G1
	if g7 == db {
		bN = aL
		bO = J
		bP = db
		goto i
	}
	bL = g6
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bL
	aM = j + 4
	bM = j + 30
	goto co
cp:
	m.StepsLeft = b - 1
	ha = Fn9451(m, 28507696, aM, bM)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		bN = aM
		bO = bM
		bP = 2
		goto i
	}
	dc = ha
	goto cq
cr:
	m.G0 = j + 32
	dd = dc
	goto v
ad:
	df = c & 12
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != 0 {
		L = R
		y = dg
		B = df
		b4 = aa
		goto ai
	}
	dh = dg
	di = df
	goto ae
ag:
	dj = 0
	hp = m.G1
	if hp == 2 {
		goto cs
	}
	aN = 25208770
	K = 36
	dk = dj
ct:
	hx = m.G1
	if hx == 2 {
		goto cu
	}
	aO = dj
cv:
	hE = m.G1
	if hE == 0 {
		goto cw
	}
	k = dk
cx:
	hG = m.G1
	if hG == 0 {
		goto cy
	}
	bX = aN
cz:
	hH = m.G1
	dm = 0
	if base.B2i32(hH == dm)|base.B2i32(aO == dm) != 0 {
		goto cA
	}
cB:
	hJ = m.G1
	if hJ == 0 {
		goto cC
	}
	aP = bX
w:
	hK = m.G1
	if hK == 0 {
		goto cD
	}
	aQ = aP
cE:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(aO == 1) != 0 {
		goto cF
	}
	bY = aQ
cG:
	hQ = m.G1
	if hQ == 0 {
		goto cH
	}
	aR = bY
	bZ = K
cI:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(aO == 2) != 0 {
		goto cJ
	}
	do = aR
cK:
	hU = m.G1
	if hU == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h4 = m.G1
	if h4 == 1 {
		l = bR
		n = e
		o = d
		p = c
		q = bS
		r = bT
		s = bU
		t = 4
		goto a
	}
	dq = dp
	goto ah
cs:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 12
	ht = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(bV)))
	hv = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	aN = hu
	K = hw
	dk = hv
	goto ct
j:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = b2
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b0
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = k
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 12
	dp = 0
	goto x
cu:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	aO = hD
	goto cv
cw:
	hF = m.G0
	bW = hF - 32
	m.G0 = bW
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = 1610612736
	k = bW
	goto cx
cy:
	if aN != 0 {
		aP = aN
		goto w
	}
	dl = 25404065
	if K == 0 {
		aP = dl
		goto w
	}
	bX = dl
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		b0 = bX
		b1 = K
		b2 = 0
		goto j
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K
	hL = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hL
	hM = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+30)) = uint16(hM)
	aQ = k + 4
	goto cE
cF:
	m.StepsLeft = b - 1
	hO = Fn9477(m, aQ)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hP = m.G1
	if hP == dn {
		b0 = aQ
		b1 = K
		b2 = dn
		goto j
	}
	bY = hO
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bY
	aR = k + 4
	bZ = k + 30
	goto cI
cJ:
	m.StepsLeft = b - 1
	hS = Fn9451(m, 28507696, aR, bZ)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		b0 = aR
		b1 = bZ
		b2 = 2
		goto j
	}
	do = hS
	goto cK
cL:
	m.G0 = k + 32
	dp = do
	goto x
aj:
	h6 = *(*int32)(unsafe.Add(a, _consts[82]))
	C = base.B2i32(b4 != h6)
	goto ak
al:
	if C != 0 {
		cb = e
		cc = d
		goto as
	}
	aS = e - 1
	ab = d + 4
	goto am
an:
	b5 = 0
	h9 = m.G1
	if h9 == 2 {
		goto cM
	}
	N = aS
	aU = ab
	dr = b5
	b6 = b5
cN:
	ij = m.G1
	if ij == 2 {
		goto cO
	}
	b7 = b5
cP:
	iq = m.G1
	if iq == 0 {
		goto cQ
	}
	aV = dr
cR:
	is = m.G1
	ds = 0
	if base.B2i32(is == ds)|base.B2i32(b7 == ds) != 0 {
		goto cS
	}
	z = aV
cT:
	iv = m.G1
	if iv != 0 {
		goto cU
	}
	b8 = base.B2i32(N <= 0)
cV:
	iw = m.G1
	if iw == 0 {
		goto cW
	}
cX:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(b7 == 1) != 0 {
		goto cY
	}
cZ:
	iz = m.G1
	if iz == 0 {
		goto c0
	}
k:
	iA = m.G1
	if iA == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iK = m.G1
	if iK == 1 {
		l = L
		n = aS
		o = ab
		p = c
		q = y
		r = B
		s = C
		t = 5
		goto a
	}
	ac = b9
	goto ao
cM:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 16
	id = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(aT)))
	ig = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	N = ie
	aU = ii
	dr = ig
	b6 = ih
	goto cN
y:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = dx
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = dw
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 16
	b9 = 0
	goto l
cO:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	b7 = ip
	goto cP
cQ:
	ir = *(*int32)(unsafe.Add(a, _consts[47]))
	aV = ir
	goto cR
cS:
	m.StepsLeft = b - 1
	it = Fn3964(m, aV, N)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		dv = aV
		dw = b6
		dx = 0
		goto y
	}
	z = it
	goto cT
cU:
	b8 = b6
	goto cV
cW:
	if b8 != 0 {
		goto k
	}
	if aU == 0 {
		goto k
	}
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn3968(m, z, 0, N, aU, z)
	a = m.M
	b = m.StepsLeft
	dt = 1
	iy = m.G1
	if iy == dt {
		dv = z
		dw = b8
		dx = dt
		goto y
	}
	goto cZ
c0:
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if du&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(z+12))) = N
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = du&-4161537 | N<<15
	b9 = z
	goto l
c1:
	b9 = z
	goto l
ap:
	m.StepsLeft = b - 1
	iM = Fn5097(m, L, ar, y, ac, B)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		l = L
		n = ac
		o = ab
		p = c
		q = y
		r = B
		s = C
		t = 6
		goto a
	}
	ca = iM
	goto aq
at:
	cd = 0
	iQ = m.G1
	if iQ == 2 {
		goto c2
	}
	ae = L
	aX = ar
	aY = y
	dy = cd
	ce = cd
c3:
	i0 = m.G1
	if i0 == 2 {
		goto c4
	}
	S = cd
c5:
	i7 = m.G1
	if i7 == 0 {
		goto c6
	}
	aZ = dy
c7:
	i9 = m.G1
	dz = 0
	if base.B2i32(i9 == dz)|base.B2i32(S == dz) != 0 {
		goto c8
	}
	D = aZ
c9:
	jc = m.G1
	if jc == 0 {
		goto da
	}
	T = ce
db:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(S == 1) != 0 {
		goto dc
	}
	a0 = ae
dd:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(S == 2) != 0 {
		goto de
	}
	cf = a0
df:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(S == 3) != 0 {
		goto dg
	}
	cg = cf
dh:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(S == 4) != 0 {
		goto di
	}
	dB = cg
dj:
	jq = m.G1
	if jq == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jA = m.G1
	if jA == 1 {
		l = L
		n = cb
		o = cc
		p = c
		q = y
		r = B
		s = C
		t = 7
		goto a
	}
	dD = dC
	goto au
c2:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 20
	iU = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(ad)))
	iW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = iV
	aX = iZ
	aY = iW
	dy = iX
	ce = iY
	goto c3
b:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ai
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = ah
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 20
	dC = 0
	goto z
c4:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	S = i6
	goto c5
c6:
	i8 = *(*int32)(unsafe.Add(a, _consts[83]))
	aZ = i8
	goto c7
c8:
	m.StepsLeft = b - 1
	ja = Fn7591(m, aZ)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		af = ae
		ag = aZ
		ah = ce
		ai = 0
		goto b
	}
	D = ja
	goto c9
da:
	jd = *(*int32)(unsafe.Add(a, _consts[84]))
	T = jd
	goto db
dc:
	m.StepsLeft = b - 1
	jf = Fn5095(m, T, ae, aX, aY)
	a = m.M
	b = m.StepsLeft
	dA = 1
	jg = m.G1
	if jg == dA {
		af = ae
		ag = D
		ah = T
		ai = dA
		goto b
	}
	a0 = jf
	goto dd
de:
	m.StepsLeft = b - 1
	ji = Fn10661(m, D, 3601, a0)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		af = a0
		ag = D
		ah = T
		ai = 2
		goto b
	}
	cf = ji
	goto df
dg:
	m.StepsLeft = b - 1
	jl = Fn10661(m, D, 3537, 2)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		af = cf
		ag = D
		ah = T
		ai = 3
		goto b
	}
	cg = jl
	goto dh
di:
	m.StepsLeft = b - 1
	jo = Fn5096(m, D, aX, aY)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		af = cg
		ag = D
		ah = T
		ai = 4
		goto b
	}
	dB = jo
	goto dj
dk:
	dC = dB
	goto z
av:
	al = L
	goto aw
ax:
	dE = jB
	goto ay
az:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(f == 8) != 0 {
		goto dl
	}
dm:
	goto aA
dl:
	m.StepsLeft = b - 1
	Fn11044(m)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		l = al
		n = a1
		o = ak
		p = c
		q = y
		r = B
		s = C
		t = 8
		goto a
	}
	goto dm
aB:
	jG = m.G1
	if jG == 2 {
		goto dn
	}
	ch = ak
do:
	jN = m.G1
	jO = m.G1
	if jO == 2 {
		goto dp
	}
	dF = 0
dq:
	if base.B2i32(jN == 0)|base.B2i32(dF == 0) != 0 {
		goto dr
	}
ds:
	jW = m.G1
	if jW == 0 {
		goto dt
	}
du:
	j7 = m.G1
	if j7 == 1 {
		l = al
		n = a1
		o = ak
		p = c
		q = y
		r = B
		s = C
		t = 9
		goto a
	}
	goto aC
dn:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	ch = jM
	goto do
dv:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	dG = 4
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + dG
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = ch
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + dG
	goto du
dp:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	dF = jU
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn5234(m, ch, 6, 10)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		goto dv
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ka = *(*int32)(unsafe.Add(a, _consts[15]))
	a2 = ka
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5036(m, a2, 25235314, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		l = a2
		n = ci
		o = cj
		p = c
		q = ck
		r = cl
		s = cm
		t = 10
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	kf = *(*int32)(unsafe.Add(a, _consts[15]))
	if w == 0 {
		goto A
	}
	if w&3 != 0 {
		goto A
	}
	ap = w + 4
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a4 == 0 {
		goto dw
	}
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if kg&8220 != 0 {
		goto dx
	}
	dK = a4
dy:
	co = dK
dz:
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	cp = co
	a5 = kf
	goto aL
A:
	switch w {
	case 0:
		ap = 28506244
		goto c
	default:
	case 2:
		goto dA
	case 6:
		goto dB
	}
	if w&1 != 0 {
		goto dC
	}
	dI = 28507740
dD:
	ap = dI
	goto c
dB:
	ap = 28506240
	goto c
dA:
	ap = 28506236
	goto c
dC:
	dI = 28506172
	goto dD
dw:
	co = 0
	goto dz
dx:
	dJ = a4
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(dJ+20)))
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	if kh&8220 != 0 {
		dJ = cn
		goto dE
	}
	dK = cn
	goto dy
aM:
	m.StepsLeft = b - 1
	Fn5036(m, a5, 25235002, O)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		l = cp
		n = am
		o = an
		p = a5
		q = w
		r = O
		s = ao
		t = 11
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	cq = a6 + 84
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	dR = km | 2
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(dR)
	dS = dR
	dT = cq
	goto aR
aS:
	cr = 0
	ko = m.G1
	if ko == 2 {
		goto dF
	}
	P = a6
	U = cr
dG:
	kv = m.G1
	if kv == 2 {
		goto dH
	}
	a7 = cr
dI:
	kC = m.G1
	if kC == 0 {
		goto dJ
	}
	dV = cr
dK:
	kE = m.G1
	if kE == 0 {
		goto dL
	}
	a8 = U
dM:
	kF = m.G1
	dW = 0
	if base.B2i32(kF == dW)|base.B2i32(a7 == dW) != 0 {
		goto dN
	}
dO:
	kH = m.G1
	if kH == 0 {
		goto dP
	}
	cs = a8
dQ:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(a7 == 1) != 0 {
		goto dR
	}
dS:
	kK = m.G1
	if kK == 0 {
		goto dT
	}
	dY = cs
dU:
	kL = m.G1
	if kL == 0 {
		goto dV
	}
dW:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(a7 == 2) != 0 {
		goto dX
	}
dY:
	kS = m.G1
	if kS == 0 {
		goto dZ
	}
d0:
	k2 = m.G1
	if k2 == 1 {
		l = a6
		n = dS
		o = dM
		p = dT
		q = dO
		r = dP
		s = dQ
		t = 12
		goto a
	}
	goto aT
dF:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 8
	ks = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(dU)))
	ku = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	P = kt
	U = ku
	goto dG
m:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = cu
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = P
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = ct
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 8
	goto d0
dH:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	a7 = kB
	goto dI
dJ:
	m.StepsLeft = b - 1
	kD = Fn5585(m)
	a = m.M
	b = m.StepsLeft
	dV = kD
	goto dK
dL:
	if dV != 0 {
		cs = U
		goto dQ
	}
	if 2 <= uint32(U) {
		dY = U
		goto dU
	}
	a8 = U ^ 1
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn10792(m, P, a8)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		ct = a8
		cu = 0
		goto m
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	m.StepsLeft = b - 1
	Fn5066(m, 25329074, 0)
	a = m.M
	b = m.StepsLeft
	dX = 1
	kJ = m.G1
	if kJ == dX {
		ct = cs
		cu = dX
		goto m
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	kM = 2
	*(*uint8)(unsafe.Add(a, uint32(P+84))) = uint8(kM)
	kN = *(*int32)(unsafe.Add(a, uint32(P+28)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN+16)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO+216)))
	*(*int32)(unsafe.Add(a, uint32(P+76))) = kP
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn10793(m, P, 6)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		ct = dY
		cu = 2
		goto m
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12184(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bF, bG, bH, bI, bJ, f, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, H, ay, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bW int32
	var bX, bY, bZ, b0, b1, b2, p, b3, O, t, b4, P, az, b5, aA, b6 int32
	var aB, aC, bb, bc, bd, be, Q, R, q, g, c, S, T, d, U, V int32
	var I, W, b7, aD, b8, aE, bf, bg, J, aF, aG, b9, K, r, u, ca int32
	var bh, v, bi, X, bj, j, L, cb, bk, bl, bm, bn, cc, Y, aH, aI int32
	var aJ, aK, aL, cd, bo, ce, cf, Z, l, bp, n, e, o, cg, aa, ch int32
	var bq, br, ci, ab, aM, cj, bs, ck, cl, s, bt, cm, cn, w, bu, co int32
	var cp, cq, cr, aN, bv, cs, ac, aO, ct, cu, cv, ad, aP, aQ, aR, aS int32
	var aT, cw, ae, cx, bw, bx, by, aU, cy, cz, af, ag, ah, aV, cA, cB int32
	var cC, bz, aW, aX, bA, cD, bB, ai, aj, ak, al, am, an, ao, N, ap int32
	var cE, cF, cG, bC, aq, ar, bD, bE, as, k, at, au, av, cH, aY, aw int32
	var cI, ax, aZ, cJ, a0, cK, x, y, z, A, B, C, D, E, F, G int32
	var cL, cM, cN, cO, cP, cQ, h, cR, cS, cT int32
	i = 0
	bF = m.G1
	if bF == 2 {
		goto h
	}
	H = l0
	ay = l1
	a1 = i
	a2 = i
	a3 = i
	a4 = i
	a5 = i
	a6 = i
	a7 = i
	a8 = i
	a9 = i
	ba = i
i:
	bW = m.G1
	if bW == 2 {
		goto j
	}
	p = i
k:
	b3 = m.G1
	if b3 == 0 {
		goto l
	}
	bb = a1
	bc = a2
	bd = a4
	be = a7
	Q = a9
	R = ba
m:
	q = H
	g = ay
	c = bb
	S = bc
	T = a3
	d = bd
	U = a5
	V = a6
	I = be
	W = a8
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	bg = S
	J = T
	aF = U
	aG = W
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	Y = q
	aH = bg
	aI = J
	aJ = aF
	aK = V
	aL = aG
q:
	cd = m.G1
	bo = 0
	if base.B2i32(cd == bo)|base.B2i32(p == bo) != 0 {
		goto r
	}
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	Z = Y
	l = aH
	bp = aI
	n = aJ
	e = aK
	o = aL
u:
	cg = m.G1
	if cg != 0 {
		goto v
	}
	aa = base.B2i32(1114111 < uint32(e))
w:
	ch = m.G1
	if ch == 0 {
		goto x
	}
	ab = Z
	aM = aa
y:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
A:
	cl = m.G1
	if cl == 0 {
		goto B
	}
	s = ab
	bt = aM
C:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto D
	}
	w = base.B2i32(127 < uint32(e))
E:
	if w != 0 {
		goto F
	}
	bu = 1
G:
	if bu != 0 {
		goto H
	}
I:
	cr = m.G1
	if cr == 0 {
		goto J
	}
	ac = s
	aO = w
K:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 3) != 0 {
		goto L
	}
M:
	cv = m.G1
	if cv == 0 {
		goto N
	}
	ad = ac
	aP = l
	aQ = aO
	aR = n
	aS = e
	aT = o
O:
	cw = m.G1
	if cw != 0 {
		goto P
	}
	ae = base.B2i32(c == d) | I
Q:
	cx = m.G1
	if cx == 0 {
		goto R
	}
	af = ad
	ag = g
	ah = c
	aV = ae
S:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(p == 4) != 0 {
		goto T
	}
U:
	cC = m.G1
	if cC == 0 {
		goto V
	}
	bz = af
	aW = ag
	aX = ah
	bA = aV
W:
	cD = m.G1
	if cD == 0 {
		goto X
	}
	ai = bz
	aj = aW
	ak = aX
	al = aP
	am = aQ
	an = bA
	ao = aR
	N = aS
	ap = aT
c:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(p == 5) != 0 {
		goto Y
	}
	bC = am
Z:
	aq = ai
	ar = aj
	bD = ak
	bE = al
	as = bC
	k = an
	at = ao
	au = N
	av = ap
aa:
	cH = m.G1
	if cH == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 48
	bJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = bK
	ay = bV
	a1 = bL
	a2 = bM
	a3 = bO
	a4 = bN
	a5 = bP
	a6 = bQ
	a7 = bR
	a8 = bS
	a9 = bT
	ba = bU
	goto i
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = G
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = R
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 48
	m.StepsLeft = b
	return 0
j:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	p = b2
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = *(*int32)(unsafe.Add(a, uint32(H+4)))
	b4 = base.B2i32(uint32(t) <= uint32(O))
	if uint32(t) <= uint32(O) {
		aB = O
		aC = b4
		goto d
	}
	P = O
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 5 <= uint32(az-9) {
		goto ad
	}
ae:
	aA = P + 1
	b6 = base.B2i32(t != aA)
	if t != aA {
		P = aA
		goto ac
	}
	aB = t
	aC = b6
d:
	bb = aB
	bc = aC
	bd = t
	be = 1
	Q = H + 20
	R = H + 12
	goto m
ad:
	b5 = base.B2i32(az != 32)
	if az != 32 {
		aB = P
		aC = b5
		goto d
	}
	goto ae
n:
	aD = d - c
	b8 = base.B2i32(uint32(d) < uint32(aD))
	aE = 0
	if uint32(d) < uint32(aD) {
		goto af
	}
	bf = aD
ag:
	bg = b8
	J = bf
	aF = aE
	aG = aE
	goto o
af:
	bf = aE
	goto ag
p:
	K = aF
	r = aG
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = r + 1
	ca = base.B2i32(u == 0)
	if u == 0 {
		bl = r
		bm = J
		bn = ca
		goto ai
	}
	bh = base.B2i32(r != J)
	if bh == 0 {
		goto aj
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+r))))
	bi = v - 48
	if uint32(bi&255) <= 9 {
		X = bi
		goto e
	}
	if uint32((v-97)&255) <= 5 {
		goto ak
	}
	if 5 < uint32((v-65)&255) {
		j = r
		L = v
		goto f
	}
	X = v - 55
e:
	bj = K<<4 + X
	if uint32(X) < 16 {
		K = bj
		r = u
		goto ah
	}
	j = r
	L = bj
f:
	cb = base.B2i32(j == 0)
	if j == 0 {
		ad = q
		aP = j
		aQ = cb
		aR = L
		aS = K
		aT = u
		goto O
	}
	bk = base.B2i32(uint32(j) < 7)
	if uint32(j) < 7 {
		Z = q
		l = j
		bp = bk
		n = L
		e = K
		o = u
		goto u
	}
	bl = j
	bm = bk
	bn = L
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = cc
	aH = bl
	aI = bm
	aJ = bn
	aK = K
	aL = u
	goto q
aj:
	j = J
	L = bh
	goto f
ak:
	X = v - 87
	goto e
r:
	m.StepsLeft = b - 1
	Fn12172(m, Y, 251)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		x = Y
		y = g
		z = c
		A = aH
		B = aI
		C = d
		D = aJ
		E = aK
		F = aL
		G = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return 0
v:
	aa = bp
	goto w
x:
	if aa == 0 {
		goto al
	}
	br = aa
am:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = ci
	aM = br
	goto y
al:
	bq = base.B2i32(e&-2048 != 55296)
	if e&-2048 != 55296 {
		s = Z
		bt = bq
		goto C
	}
	br = bq
	goto am
z:
	m.StepsLeft = b - 1
	Fn12172(m, ab, 251)
	a = m.M
	b = m.StepsLeft
	bs = 1
	ck = m.G1
	if ck == bs {
		x = ab
		y = g
		z = c
		A = l
		B = aM
		C = d
		D = n
		E = e
		F = o
		G = bs
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return 0
D:
	w = bt
	goto E
F:
	bu = cm
	goto G
H:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(p == 2) != 0 {
		goto an
	}
ao:
	cq = m.G1
	if cq == 0 {
		aq = s
		ar = g
		bD = c
		bE = l
		as = w
		k = d
		at = n
		au = e
		av = o
		goto aa
	}
	goto I
an:
	m.StepsLeft = b - 1
	Fn11580(m, Q, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		x = s
		y = g
		z = c
		A = l
		B = w
		C = d
		D = n
		E = e
		F = o
		G = 2
		goto a
	}
	goto ao
J:
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if aN == 0 {
		goto ap
	}
	bv = base.B2i32(aN == 27879584)
	if aN == 27879584 {
		ai = s
		aj = g
		ak = c
		al = l
		am = bv
		an = d
		ao = n
		N = e
		ap = o
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = cs
	aO = bv
	goto K
ap:
	*(*int32)(unsafe.Add(a, uint32(R))) = 27879584
	ai = s
	aj = g
	ak = c
	al = l
	am = w
	an = d
	ao = n
	N = e
	ap = o
	goto c
L:
	m.StepsLeft = b - 1
	Fn12172(m, ac, 257)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		x = ac
		y = g
		z = c
		A = l
		B = aO
		C = d
		D = n
		E = e
		F = o
		G = 3
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return 0
P:
	ae = d
	goto Q
R:
	if ae == 0 {
		goto aq
	}
	by = ae
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	cy = *(*int32)(unsafe.Add(a, uint32(aU+20)))
	cz = *(*int32)(unsafe.Add(a, uint32(aU+24)))
	af = cz
	ag = cy
	ah = aU
	aV = by
	goto S
aq:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bx = base.B2i32(bw == 125)
	if bw == 125 {
		bz = ad
		aW = g
		aX = c
		bA = bx
		goto W
	}
	by = bx
	goto ar
T:
	m.StepsLeft = b - 1
	Fn12177(m, ah, ag, af, 25175511, 20)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		x = af
		y = ag
		z = ah
		A = aP
		B = aQ
		C = aV
		D = aR
		E = aS
		F = aT
		G = 4
		goto a
	}
	goto U
V:
	m.StepsLeft = b
	return 0
X:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + bB
	m.StepsLeft = b
	return bB
Y:
	m.StepsLeft = b - 1
	cF = Fn11590(m, Q, N)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		C = an
		D = ao
		E = N
		F = ap
		G = 5
		goto a
	}
	bC = cF
	goto Z
ab:
	aY = 0
	aw = bD + bE
	cI = base.B2i32(uint32(k) <= uint32(aw))
	if uint32(k) <= uint32(aw) {
		q = aq
		g = ar
		c = aw
		S = cI
		T = as
		d = k
		U = at
		V = au
		I = aY
		W = av
		goto b
	}
	ax = aw
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if 5 <= uint32(aZ-9) {
		goto at
	}
g:
	a0 = ax + 1
	cK = base.B2i32(uint32(a0) < uint32(k))
	if uint32(a0) < uint32(k) {
		ax = a0
		goto as
	}
	q = aq
	g = ar
	c = k
	S = cK
	T = as
	d = k
	U = at
	V = au
	I = aY
	W = av
	goto b
at:
	cJ = base.B2i32(aZ != 32)
	if aZ != 32 {
		q = aq
		g = ar
		c = ax
		S = cJ
		T = as
		d = k
		U = at
		V = au
		I = aY
		W = av
		goto b
	}
	goto g
	goto g
}
func Fn12282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dQ, dR, dS, dT, dU, u, dV, dW, dX, dY, dZ, d0, d1, d2, X int32
	var H, e, p, b3, b4, b5, b6, d3, d4, d5, d6, d7, d8, d9, c, ea int32
	var eb, I, B, aP, ec, aQ, ed, C, x, ee, b7, aR, ef, eg, eh, ei int32
	var ej, b8, ek, el, aS, aT, em, en, eo, ep, eq, er, es, aU, et, b9 int32
	var eu, ev, J, ew, ex, ey, ca, ez, cb, eA, cc, cd, eB, eC, eD, eE int32
	var eF, eG, ce, eH, eI, eJ, cf, eK, K, eL, eM, Y, Z, eN, cg, eO int32
	var eP, eQ, eR, eS, aa, eT, eU, eV, eW, aV, ab, ac, ch, eX, eY, eZ int32
	var e0, e1, e2, e3, aW, e4, e5, ci, L, e6, cj, e7, e8, aX, e9, aY int32
	var fa, aZ, fb, fc, ck, fd, cl, cm, fe, ff, fg, fh, fi, fj, ad, fk int32
	var fl, fm, cn, co, fn, a0, fo, y, r, a1, fp, fq, fr, f, fs, ft int32
	var N, cp, fu, a2, fv, fw, fx, fy, fz, cq, fA, fB, a3, cr, fC, a4 int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, cs, fL, fM, a5, fN, ct, fO, fP int32
	var a6, fQ, fR, fS, fT, fU, fV, cu, fW, fX, fY, cv, fZ, a7, f0, a8 int32
	var f1, f2, f3, ae, f4, cw, f5, f6, f7, f8, f9, cx, ga, gb, af, cy int32
	var gc, a9, gd, ge, gf, gg, gh, gi, gj, gk, cz, gl, gm, ba, gn, cA int32
	var cB, cC, gp, gq, cD, gr, gs, gt, gu, gv, gw, cE, gx, gy, gz, cF int32
	var gA, cG, cH, ag, gB, gC, gD, ah, q, gE, cI, gF, gG, gH, gI, gJ int32
	var ai, gK, gL, gM, gN, aj, bb, bc, cJ, gO, gP, gQ, gR, gS, gT, gU int32
	var cK, gV, gW, bd, gX, cL, gY, gZ, cM, g0, g1, g2, g3, g4, g5, g6 int32
	var ak, g7, g8, g9, cN, ha, v, hb, hc, hd, z, d, he, hf, al, hg int32
	var cO, hh, hi, hj, hk, hl, be, hm, hn, ho, bf, bg, cP, hp, hq, hr int32
	var hs, ht, hu, hv, bh, hw, hx, O, hy, am, an, hz, cQ, hA, hB, cR int32
	var hC, ao, hD, bi, hE, hF, cS, hG, cT, cU, hH, hI, hJ, hK, hL, hM int32
	var bj, hN, hO, hP, cV, hQ, A, hR, hS, cW, hT, hU, ap, P, D, hV int32
	var cX, hW, hX, hY, hZ, h0, aq, h1, h2, h3, h4, ar, bk, bl, cY, h5 int32
	var h6, h7, h8, h9, ia, ib, cZ, ic, id, bm, ie, c0, ig, ih, c1, ii int32
	var ij, ik, il, im, in, io, as, ip, iq, ir, c2, is, Q, it, iu, iv int32
	var at, iw, ix, iy, iz, iA, iB, bn, iC, iD, iE, au, bo, av, iF, iG int32
	var iH, iI, iJ, iK, iL, bp, iM, c3, iN, iO, iP, c4, iQ, iR, c5, iS int32
	var iT, iU, iV, iW, iX, bq, iY, iZ, i0, c6, i1, c7, i2, aw, c8, br int32
	var bs, i3, i4, ax, i5, c9, i6, i7, i8, i9, ja, bt, jb, jc, jd, bu int32
	var bv, da, je, jf, jg, jh, ji, jj, jk, bw, jl, jm, R, jn, ay, az int32
	var jo, db, jp, jq, dc, jr, aA, js, bx, jt, ju, dd, jv, de, df, jw int32
	var jx, jy, jz, jA, jB, by, jC, jD, jE, dg, jF, bz, jG, S, dh, T int32
	var bA, jH, jI, E, jJ, di, jK, jL, jM, jN, jO, bB, jP, jQ, jR, bC int32
	var bD, dj, jS, jT, jU, jV, jW, jX, jY, bE, jZ, j0, U, j1, aB, aC int32
	var j2, dk, j3, j4, dl, j5, aD, j6, bF, j7, j8, dm, j9, dn, do, ka int32
	var kb, kc, kd, ke, kf, bG, kg, kh, ki, dp, kj, F, kk, kl, km, aE int32
	var kn, dq, ko, kp, kq, kr, ks, bH, kt, ku, kv, aF, bI, aG, kw, kx int32
	var ky, kz, kA, kB, kC, bJ, kD, dr, kE, kF, kG, ds, kH, kI, dt, kJ int32
	var kK, kL, kM, kN, kO, bK, kP, kQ, kR, du, kS, dv, kT, aH, dw, bL int32
	var bM, kU, kV, aI, kW, dx, kX, kY, kZ, k0, k1, bN, k2, k3, k4, bO int32
	var bP, dy, k5, k6, k7, k8, k9, la, lb, bQ, lc, ld, V, le, aJ, aK int32
	var lf, dz, lg, lh, dA, li, aL, lj, bR, lk, ll, dB, lm, dC, dD, ln int32
	var lo, lp, lq, lr, ls, bS, lt, lu, lv, dE, lw, bT, lx, bU, dF, dG int32
	var bV, ly, lz, bW, lA, dH, lB, lC, lD, lE, lF, bX, lG, lH, lI, bY int32
	var bZ, dI, lJ, lK, lL, lM, lN, lO, lP, b0, lQ, lR, W, lS, aM, aN int32
	var lT, dJ, lU, lV, dK, lW, aO, lX, b1, lY, lZ, dL, l4, dM, dN, l5 int32
	var l6, l7, l8, l9, ma, b2, mb, mc, md, dO, me, dP, s, t, mf, g int32
	var h, i, j, k, l, n, o, mg, mh, mi, mj, mk, ml, w, mm, mn int32
	var mo int32
	_, _ = iP, kG
	G = 0
	dQ = m.G1
	if dQ == 2 {
		goto z
	}
	X = l0
	H = l1
	e = l2
	p = l3
	b3 = G
	b4 = G
	b5 = G
	b6 = G
A:
	d3 = m.G1
	if d3 == 2 {
		goto B
	}
	c = G
C:
	ea = m.G1
	if ea == 0 {
		goto D
	}
	I = b3
	B = b4
	aP = b5
E:
	ec = m.G1
	if ec == 0 {
		goto F
	}
	C = aP
	x = b6
G:
	ee = m.G1
	b7 = 0
	if base.B2i32(ee == b7)|base.B2i32(c == b7) != 0 {
		goto H
	}
	K = I
I:
	eL = m.G1
	if eL == 0 {
		goto J
	}
	Y = H
	Z = B
K:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	a0 = K
M:
	fo = m.G1
	if fo == 0 {
		s = a0
		t = Z
		goto b
	}
	y = Y
	r = a0
	a1 = Z
N:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(c == 2) != 0 {
		goto O
	}
	f = C
P:
	fs = m.G1
	ft = m.G1
	if ft != 0 {
		goto Q
	}
	N = base.B2i32(f != 2)
R:
	if N != 0 {
		goto S
	}
	cp = 1
T:
	if cp != 0 {
		goto U
	}
	a8 = N
V:
	f1 = m.G1
	if f1 == 0 {
		goto W
	}
	ae = y
X:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 4) != 0 {
		goto Y
	}
	cG = a8
Z:
	cH = ae
	ag = cG
aa:
	gB = m.G1
	if gB == 0 {
		goto ab
	}
	ah = cH
	q = x
ac:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 5) != 0 {
		goto ad
	}
	v = ah
ae:
	hb = m.G1
	if hb == 0 {
		goto af
	}
	z = r
	d = ag
ag:
	he = m.G1
	if he == 0 {
		goto ah
	}
	al = z
ai:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(c == 6) != 0 {
		goto aj
	}
	A = al
ak:
	hR = m.G1
	if hR == 0 {
		goto al
	}
	ap = v
	P = e
	D = p
am:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(c == 7) != 0 {
		goto an
	}
	Q = ap
ao:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(c == 8) != 0 {
		goto ap
	}
	at = P
aq:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(c == 9) != 0 {
		goto ar
	}
	c7 = Q
as:
	i2 = m.G1
	if i2 == 0 {
		s = A
		t = d
		goto b
	}
	aw = c7
	c8 = at
	br = D
	bs = A
at:
	i3 = m.G1
	if i3 == 0 {
		goto au
	}
	ax = c8
av:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(c == 10) != 0 {
		goto aw
	}
	bz = bs
ax:
	jG = m.G1
	if jG == 0 {
		s = bz
		t = d
		goto b
	}
	S = aw
	dh = ax
	T = br
	bA = bz
ay:
	jH = m.G1
	if jH == 0 {
		goto az
	}
	E = dh
aA:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(c == 11) != 0 {
		goto aB
	}
	F = bA
aC:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(c == 12) != 0 {
		goto aD
	}
	aE = S
aE:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(c == 13) != 0 {
		goto aF
	}
	dv = aE
aG:
	kT = m.G1
	if kT == 0 {
		s = F
		t = d
		goto b
	}
	aH = dv
	dw = E
	bL = T
	bM = F
aH:
	kU = m.G1
	if kU == 0 {
		goto aI
	}
	aI = dw
aJ:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(c == 14) != 0 {
		goto aK
	}
	bT = bM
aL:
	lx = m.G1
	if lx == 0 {
		s = bT
		t = d
		goto b
	}
	bU = aH
	dF = aI
	dG = bL
	bV = bT
aM:
	ly = m.G1
	if ly == 0 {
		goto aN
	}
	bW = dF
aO:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(c == 15) != 0 {
		goto aP
	}
	dP = bV
aQ:
	s = dP
	t = d
b:
	mf = m.G1
	if mf == 0 {
		goto aR
	}
aS:
	m.StepsLeft = b
	return
z:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 32
	dU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	dW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	X = dV
	H = d2
	e = dW
	p = dX
	b3 = dY
	b4 = dZ
	b5 = d0
	b6 = d1
	goto A
a:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = o
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 32
	m.StepsLeft = b
	return
B:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	c = d9
	goto C
D:
	eb = *(*int32)(unsafe.Add(a, uint32(H+276)))
	I = 2
	B = 0
	aP = base.B2i32(eb == 0)
	goto E
F:
	if aP != 0 {
		s = I
		t = B
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+46))))
	ed = base.B2i32(aQ == 0)
	if aQ == 0 {
		s = I
		t = B
		goto b
	}
	C = aQ
	x = ed
	goto G
H:
	aR = 0
	ef = m.G1
	if ef == 2 {
		goto aT
	}
	aS = aR
	aT = aR
aU:
	em = m.G1
	if em == 2 {
		goto aV
	}
	aU = aR
aW:
	et = m.G1
	b9 = 0
	if base.B2i32(et == b9)|base.B2i32(aU == b9) != 0 {
		goto aX
	}
	J = aS
aY:
	ew = m.G1
	if ew == 0 {
		goto aZ
	}
a0:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aU == 1) != 0 {
		goto a1
	}
	cb = aT
a2:
	eA = m.G1
	if eA == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eK = m.G1
	if eK == 1 {
		g = H
		h = e
		i = p
		j = I
		k = B
		l = C
		n = x
		o = 0
		goto a
	}
	K = cf
	goto I
aT:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(b8)))
	el = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aS = ek
	aT = el
	goto aU
d:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cd
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cc
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aT
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 8
	cf = 0
	goto c
aV:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aU = es
	goto aW
aX:
	m.StepsLeft = b - 1
	eu = Fn5775(m, 12)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		cc = aS
		cd = 0
		goto d
	}
	J = eu
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(J))) = 4398046511104
	goto a0
a1:
	m.StepsLeft = b - 1
	ey = Fn5775(m, 1024)
	a = m.M
	b = m.StepsLeft
	ca = 1
	ez = m.G1
	if ez == ca {
		cc = J
		cd = ca
		goto d
	}
	cb = ey
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cb
	cf = J
	goto c
J:
	if K != 0 {
		y = H
		r = K
		a1 = B
		goto N
	}
	eM = *(*int32)(unsafe.Add(a, _consts[85]))
	Y = eM
	Z = 1
	goto K
L:
	cg = 0
	eO = m.G1
	if eO == 2 {
		goto a4
	}
	aV = Y
	ab = 25167778
	ac = 25
	ch = cg
a5:
	eX = m.G1
	if eX == 2 {
		goto a6
	}
	aW = cg
a7:
	e4 = m.G1
	if e4 == 0 {
		goto a8
	}
	L = ch
a9:
	e6 = m.G1
	cj = 0
	if base.B2i32(e6 == cj)|base.B2i32(aW == cj) != 0 {
		goto ba
	}
	aX = ab
bb:
	e9 = m.G1
	if e9 == 0 {
		goto bc
	}
	aY = aX
bd:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aW == 1) != 0 {
		goto be
	}
	ck = ac
bf:
	fd = m.G1
	if fd == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	co = 1
	fn = m.G1
	if fn == co {
		g = Y
		h = e
		i = p
		j = K
		k = Z
		l = C
		n = x
		o = co
		goto a
	}
	a0 = cn
	goto M
a4:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aa)))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aV = eT
	ab = eW
	ac = eU
	ch = eV
	goto a5
f:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cm
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = L
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	cn = 0
	goto e
a6:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aW = e3
	goto a7
a8:
	e5 = m.G0
	ci = e5 - 16
	m.G0 = ci
	L = ci
	goto a9
ba:
	m.StepsLeft = b - 1
	e7 = Fn9495(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		cl = ab
		cm = 0
		goto f
	}
	aX = e7
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aX
	aY = L + 12
	goto bd
be:
	aZ = 1
	m.StepsLeft = b - 1
	fb = Fn7613(m, aZ, aY, aV)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == aZ {
		cl = aY
		cm = aZ
		goto f
	}
	ck = fb
	goto bf
bg:
	m.G0 = L + 16
	cn = ck
	goto e
O:
	m.StepsLeft = b - 1
	fq = Fn11652(m, y, r, C)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		g = y
		h = e
		i = p
		j = r
		k = a1
		l = C
		n = x
		o = 2
		goto a
	}
	f = fq
	goto P
Q:
	N = a1
	goto R
S:
	cp = fs
	goto T
U:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(c == 3) != 0 {
		goto bh
	}
	a7 = N
bi:
	f0 = m.G1
	if f0 == 0 {
		cH = y
		ag = a7
		goto aa
	}
	a8 = a7
	goto V
bh:
	a2 = 0
	fv = m.G1
	if fv == 2 {
		goto bj
	}
	a3 = a2
	cr = a2
bk:
	fC = m.G1
	if fC != 0 {
		goto bl
	}
	a4 = 0
bm:
	fD = m.G1
	fE = m.G1
	if fE == 2 {
		goto bn
	}
	cs = a2
bo:
	if base.B2i32(fD == 0)|base.B2i32(cs == 0) != 0 {
		goto bp
	}
	a5 = a3
bq:
	fN = m.G1
	if fN == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fZ = m.G1
	if fZ == 1 {
		g = y
		h = e
		i = p
		j = r
		k = N
		l = f
		n = x
		o = 3
		goto a
	}
	a7 = cv
	goto bi
bj:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 8
	fz = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cq)))
	fB = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	a3 = fB
	cr = fA
	goto bk
bs:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = a4
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = a3
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 8
	cv = 0
	goto g
bl:
	a4 = cr
	goto bm
bn:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cs = fK
	goto bo
bp:
	m.StepsLeft = b - 1
	fL = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bs
	}
	a5 = fL
	goto bq
br:
	if a5 < 0 {
		a6 = a4
		goto h
	}
	ct = a5 & 16777215
	fO = *(*int32)(unsafe.Add(a, _consts[56]))
	if fO <= ct {
		a6 = 0
		goto h
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ct<<4)+uint32(_consts[57])))
	a6 = fP
h:
	cv = a6
	goto g
W:
	f2 = *(*int32)(unsafe.Add(a, uint32(y+336)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	ae = f3
	goto X
Y:
	cw = 0
	f5 = m.G1
	if f5 == 2 {
		goto bt
	}
	af = ae
	cy = cw
bu:
	gc = m.G1
	if gc != 0 {
		goto bv
	}
	a9 = 0
bw:
	gd = m.G1
	ge = m.G1
	if ge == 2 {
		goto bx
	}
	cz = cw
by:
	if base.B2i32(gd == 0)|base.B2i32(cz == 0) != 0 {
		goto bz
	}
	ba = af
bA:
	gn = m.G1
	if gn == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gA = m.G1
	if gA == 1 {
		g = ae
		h = e
		i = p
		j = r
		k = a8
		l = f
		n = x
		o = 4
		goto a
	}
	cG = cF
	goto Z
bC:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = af
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = a9
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	cF = 0
	goto i
bt:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 8
	f9 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(cx)))
	gb = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	af = ga
	cy = gb
	goto bu
bv:
	a9 = cy
	goto bw
bx:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cz = gk
	goto by
bz:
	m.StepsLeft = b - 1
	gl = Fn4562(m, af)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bC
	}
	ba = gl
	goto bA
bB:
	cA = 0
	if cA < ba {
		goto bD
	}
	cB = cA
bE:
	cC = cB & 16777215
	gp = *(*int32)(unsafe.Add(a, _consts[56]))
	if cC < gp {
		goto bF
	}
	cD = a9
bG:
	cF = cD
	goto i
bD:
	cB = ba
	goto bE
bF:
	gq = *(*int32)(unsafe.Add(a, uint32(cC<<4)+uint32(_consts[57])))
	cD = gq
	goto bG
ab:
	gC = *(*int32)(unsafe.Add(a, uint32(r+8)))
	gD = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = gC
	q = gD
	goto ac
ad:
	cI = 0
	gF = m.G1
	if gF == 2 {
		goto bH
	}
	aj = ah
	bb = q
	bc = ag
	cJ = cI
bI:
	gO = m.G1
	if gO == 2 {
		goto bJ
	}
	cK = cI
bK:
	gV = m.G1
	if gV == 0 {
		goto bL
	}
	bd = cJ
bM:
	gX = m.G1
	cL = 0
	if base.B2i32(gX == cL)|base.B2i32(cK == cL) != 0 {
		goto bN
	}
	cM = aj
bO:
	g0 = m.G1
	if g0 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ha = m.G1
	if ha == 1 {
		g = ah
		h = e
		i = p
		j = r
		k = ag
		l = f
		n = q
		o = 5
		goto a
	}
	v = cN
	goto ae
bH:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 16
	gJ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(ai)))
	gL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = gK
	bb = gL
	bc = gM
	cJ = gN
	goto bI
bQ:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bd
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 16
	cN = 0
	goto j
bJ:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cK = gU
	goto bK
bL:
	gW = *(*int32)(unsafe.Add(a, _consts[14]))
	bd = gW
	goto bM
bN:
	m.StepsLeft = b - 1
	gY = Fn9473(m, bd, aj, bb, bc)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto bQ
	}
	cM = gY
	goto bO
bP:
	cN = cM
	goto j
af:
	hc = *(*int32)(unsafe.Add(a, uint32(r+8)))
	hd = *(*int32)(unsafe.Add(a, uint32(r+4)))
	m.StepsLeft = b - 1
	Fn5800(m, hc, hd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, r, 12)
	a = m.M
	b = m.StepsLeft
	z = 2
	d = 1
	goto ag
ah:
	switch f {
	case 0:
	case 1:
		aw = v
		c8 = e
		br = p
		bs = z
		goto at
	case 2:
		S = v
		dh = e
		T = p
		bA = z
		goto ay
	case 3:
		aH = v
		dw = e
		bL = p
		bM = z
		goto aH
	case 4:
		bU = v
		dF = e
		dG = p
		bV = z
		goto aM
	default:
		s = z
		t = d
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, _consts[86]))
	al = hf
	goto ai
aj:
	cO = 0
	hh = m.G1
	if hh == 2 {
		goto bR
	}
	bf = al
	bg = v
	cP = cO
bS:
	hp = m.G1
	if hp == 2 {
		goto bT
	}
	bh = cO
bU:
	hw = m.G1
	if hw == 0 {
		goto bV
	}
	am = bg
	an = cP
bW:
	hz = m.G1
	cQ = 0
	if base.B2i32(hz == cQ)|base.B2i32(bh == cQ) != 0 {
		goto bX
	}
	cR = am
bY:
	hC = m.G1
	if hC != 0 {
		goto bZ
	}
	ao = an + 8
b0:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(bh == 1) != 0 {
		goto b1
	}
	cS = ao
b2:
	hG = m.G1
	if hG == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hQ = m.G1
	if hQ == 1 {
		g = v
		h = e
		i = p
		j = al
		k = d
		l = f
		n = q
		o = 6
		goto a
	}
	A = cV
	goto ak
bR:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 12
	hl = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(be)))
	hn = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bf = hm
	bg = ho
	cP = hn
	goto bS
l:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = cU
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = an
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 12
	cV = 0
	goto k
bT:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	bh = hv
	goto bU
bV:
	hx = m.G0
	O = hx - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bg
	m.StepsLeft = b - 1
	hy = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = hy
	am = O + 8
	an = O
	goto bW
bX:
	m.StepsLeft = b - 1
	hA = Fn9568(m, am)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		cT = am
		cU = 0
		goto l
	}
	cR = hA
	goto bY
bZ:
	ao = cR
	goto b0
b1:
	bi = 1
	m.StepsLeft = b - 1
	hE = Fn7613(m, bi, ao, bf)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == bi {
		cT = ao
		cU = bi
		goto l
	}
	cS = hE
	goto b2
b3:
	m.G0 = an + 16
	cV = cS
	goto k
al:
	if p == 0 {
		goto b4
	}
	cW = p
b5:
	hT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	hU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ap = hT
	P = hU
	D = cW
	goto am
b4:
	hS = *(*int32)(unsafe.Add(a, _consts[25]))
	cW = hS
	goto b5
an:
	cX = 0
	hW = m.G1
	if hW == 2 {
		goto b6
	}
	ar = ap
	bk = P
	bl = D
	cY = cX
b7:
	h5 = m.G1
	if h5 == 2 {
		goto b8
	}
	cZ = cX
b9:
	ic = m.G1
	if ic == 0 {
		goto ca
	}
	bm = cY
cb:
	ie = m.G1
	c0 = 0
	if base.B2i32(ie == c0)|base.B2i32(cZ == c0) != 0 {
		goto cc
	}
	c1 = ar
cd:
	ii = m.G1
	if ii == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	is = m.G1
	if is == 1 {
		g = ap
		h = P
		i = D
		j = A
		k = d
		l = f
		n = q
		o = 7
		goto a
	}
	Q = c2
	goto ao
b6:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 16
	h0 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	h2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = h1
	bk = h2
	bl = h3
	cY = h4
	goto b7
cf:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bm
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 16
	c2 = 0
	goto m
b8:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	cZ = ib
	goto b9
ca:
	id = *(*int32)(unsafe.Add(a, _consts[14]))
	bm = id
	goto cb
cc:
	m.StepsLeft = b - 1
	ig = Fn9473(m, bm, ar, bk, bl)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		goto cf
	}
	c1 = ig
	goto cd
ce:
	c2 = c1
	goto m
ap:
	m.StepsLeft = b - 1
	iu = Fn9946(m, 25246394, 5)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		g = Q
		h = P
		i = D
		j = A
		k = d
		l = f
		n = q
		o = 8
		goto a
	}
	at = iu
	goto aq
ar:
	ix = m.G1
	if ix == 2 {
		goto cg
	}
	au = A
	bo = at
	av = Q
ch:
	iF = m.G1
	if iF == 2 {
		goto ci
	}
	bp = 0
cj:
	iM = m.G1
	c3 = 0
	if base.B2i32(iM == c3)|base.B2i32(bp == c3) != 0 {
		goto ck
	}
cl:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(bp == 1) != 0 {
		goto cm
	}
cn:
	iR = m.G1
	if iR == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i1 = m.G1
	if i1 == 1 {
		g = Q
		h = at
		i = D
		j = A
		k = d
		l = f
		n = q
		o = 9
		goto a
	}
	c7 = c6
	goto as
cg:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 12
	iB = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(bn)))
	iD = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	au = iC
	bo = iD
	av = iE
	goto ch
o:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = c5
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = au
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = av
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 12
	c6 = 0
	goto n
ci:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	bp = iL
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn10658(m, au)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		c5 = 0
		goto o
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	iP = Fn10662(m, au, bo, av)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	iQ = m.G1
	if iQ == c4 {
		c5 = c4
		goto o
	}
	goto cn
co:
	c6 = av
	goto n
au:
	i4 = *(*int32)(unsafe.Add(a, _consts[15]))
	ax = i4
	goto av
aw:
	c9 = 0
	i6 = m.G1
	if i6 == 2 {
		goto cp
	}
	bu = ax
	bv = aw
	da = c9
cq:
	je = m.G1
	if je == 2 {
		goto cr
	}
	bw = c9
cs:
	jl = m.G1
	if jl == 0 {
		goto ct
	}
	ay = bv
	az = da
cu:
	jo = m.G1
	db = 0
	if base.B2i32(jo == db)|base.B2i32(bw == db) != 0 {
		goto cv
	}
	dc = ay
cw:
	jr = m.G1
	if jr != 0 {
		goto cx
	}
	aA = az + 8
cy:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(bw == 1) != 0 {
		goto cz
	}
	dd = aA
cA:
	jv = m.G1
	if jv == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jF = m.G1
	if jF == 1 {
		g = aw
		h = ax
		i = br
		j = bs
		k = d
		l = f
		n = q
		o = 10
		goto a
	}
	bz = dg
	goto ax
cp:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 12
	ja = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(bt)))
	jc = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = jb
	bv = jd
	da = jc
	goto cq
q:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = df
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = az
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 12
	dg = 0
	goto p
cr:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	bw = jk
	goto cs
ct:
	jm = m.G0
	R = jm - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bv
	m.StepsLeft = b - 1
	jn = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = jn
	ay = R + 8
	az = R
	goto cu
cv:
	m.StepsLeft = b - 1
	jp = Fn9568(m, ay)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		de = ay
		df = 0
		goto q
	}
	dc = jp
	goto cw
cx:
	aA = dc
	goto cy
cz:
	bx = 1
	m.StepsLeft = b - 1
	jt = Fn7613(m, bx, aA, bu)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == bx {
		de = aA
		df = bx
		goto q
	}
	dd = jt
	goto cA
cB:
	m.G0 = az + 16
	dg = dd
	goto p
az:
	jI = *(*int32)(unsafe.Add(a, _consts[87]))
	E = jI
	goto aA
aB:
	di = 0
	jK = m.G1
	if jK == 2 {
		goto cC
	}
	bC = E
	bD = S
	dj = di
cD:
	jS = m.G1
	if jS == 2 {
		goto cE
	}
	bE = di
cF:
	jZ = m.G1
	if jZ == 0 {
		goto cG
	}
	aB = bD
	aC = dj
cH:
	j2 = m.G1
	dk = 0
	if base.B2i32(j2 == dk)|base.B2i32(bE == dk) != 0 {
		goto cI
	}
	dl = aB
cJ:
	j5 = m.G1
	if j5 != 0 {
		goto cK
	}
	aD = aC + 8
cL:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(bE == 1) != 0 {
		goto cM
	}
	dm = aD
cN:
	j9 = m.G1
	if j9 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kj = m.G1
	if kj == 1 {
		g = S
		h = E
		i = T
		j = bA
		k = d
		l = f
		n = q
		o = 11
		goto a
	}
	F = dp
	goto aC
cC:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 12
	jO = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(bB)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = jP
	bD = jR
	dj = jQ
	goto cD
s:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = do
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bC
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aC
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 12
	dp = 0
	goto r
cE:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	bE = jY
	goto cF
cG:
	j0 = m.G0
	U = j0 - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bD
	m.StepsLeft = b - 1
	j1 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = j1
	aB = U + 8
	aC = U
	goto cH
cI:
	m.StepsLeft = b - 1
	j3 = Fn9568(m, aB)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		dn = aB
		do = 0
		goto s
	}
	dl = j3
	goto cJ
cK:
	aD = dl
	goto cL
cM:
	bF = 1
	m.StepsLeft = b - 1
	j7 = Fn7613(m, bF, aD, bC)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == bF {
		dn = aD
		do = bF
		goto s
	}
	dm = j7
	goto cN
cO:
	m.G0 = aC + 16
	dp = dm
	goto r
aD:
	m.StepsLeft = b - 1
	kl = Fn9946(m, 25246394, 5)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		g = S
		h = E
		i = T
		j = F
		k = d
		l = f
		n = q
		o = 12
		goto a
	}
	aE = kl
	goto aE
aF:
	dq = 2
	ko = m.G1
	if ko == dq {
		goto cP
	}
	aF = F
	bI = aE
	aG = dq
cQ:
	kw = m.G1
	if kw == 2 {
		goto cR
	}
	bJ = 0
cS:
	kD = m.G1
	dr = 0
	if base.B2i32(kD == dr)|base.B2i32(bJ == dr) != 0 {
		goto cT
	}
cU:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(bJ == 1) != 0 {
		goto cV
	}
cW:
	kI = m.G1
	if kI == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kS = m.G1
	if kS == 1 {
		g = aE
		h = E
		i = T
		j = F
		k = d
		l = f
		n = q
		o = 13
		goto a
	}
	dv = du
	goto aG
cP:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 12
	ks = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(bH)))
	ku = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	aF = kt
	bI = ku
	aG = kv
	goto cQ
u:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = dt
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aF
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aG
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 12
	du = 0
	goto t
cR:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	bJ = kC
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn10658(m, aF)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		dt = 0
		goto u
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	kG = Fn10662(m, aF, bI, aG)
	a = m.M
	b = m.StepsLeft
	ds = 1
	kH = m.G1
	if kH == ds {
		dt = ds
		goto u
	}
	goto cW
cX:
	du = aG
	goto t
aI:
	kV = *(*int32)(unsafe.Add(a, _consts[88]))
	aI = kV
	goto aJ
aK:
	dx = 0
	kX = m.G1
	if kX == 2 {
		goto cY
	}
	bO = aI
	bP = aH
	dy = dx
cZ:
	k5 = m.G1
	if k5 == 2 {
		goto c0
	}
	bQ = dx
c1:
	lc = m.G1
	if lc == 0 {
		goto c2
	}
	aJ = bP
	aK = dy
c3:
	lf = m.G1
	dz = 0
	if base.B2i32(lf == dz)|base.B2i32(bQ == dz) != 0 {
		goto c4
	}
	dA = aJ
c5:
	li = m.G1
	if li != 0 {
		goto c6
	}
	aL = aK + 8
c7:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(bQ == 1) != 0 {
		goto c8
	}
	dB = aL
c9:
	lm = m.G1
	if lm == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lw = m.G1
	if lw == 1 {
		g = aH
		h = aI
		i = bL
		j = bM
		k = d
		l = f
		n = q
		o = 14
		goto a
	}
	bT = dE
	goto aL
cY:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 12
	k1 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(k1)))
	k2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	k3 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = k2
	bP = k4
	dy = k3
	goto cZ
w:
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = dD
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 4
	ls = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aK
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 12
	dE = 0
	goto v
c0:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	bQ = lb
	goto c1
c2:
	ld = m.G0
	V = ld - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bP
	m.StepsLeft = b - 1
	le = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = le
	aJ = V + 8
	aK = V
	goto c3
c4:
	m.StepsLeft = b - 1
	lg = Fn9568(m, aJ)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		dC = aJ
		dD = 0
		goto w
	}
	dA = lg
	goto c5
c6:
	aL = dA
	goto c7
c8:
	bR = 1
	m.StepsLeft = b - 1
	lk = Fn7613(m, bR, aL, bO)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == bR {
		dC = aL
		dD = bR
		goto w
	}
	dB = lk
	goto c9
da:
	m.G0 = aK + 16
	dE = dB
	goto v
aN:
	lz = *(*int32)(unsafe.Add(a, _consts[89]))
	bW = lz
	goto aO
aP:
	dH = 0
	lB = m.G1
	if lB == 2 {
		goto db
	}
	bY = bW
	bZ = bU
	dI = dH
dc:
	lJ = m.G1
	if lJ == 2 {
		goto dd
	}
	b0 = dH
de:
	lQ = m.G1
	if lQ == 0 {
		goto df
	}
	aM = bZ
	aN = dI
dg:
	lT = m.G1
	dJ = 0
	if base.B2i32(lT == dJ)|base.B2i32(b0 == dJ) != 0 {
		goto dh
	}
	dK = aM
di:
	lW = m.G1
	if lW != 0 {
		goto dj
	}
	aO = aN + 8
dk:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(b0 == 1) != 0 {
		goto dl
	}
	dL = aO
dm:
	l4 = m.G1
	if l4 == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	me = m.G1
	if me == 1 {
		g = bU
		h = bW
		i = dG
		j = bV
		k = d
		l = f
		n = q
		o = 15
		goto a
	}
	dP = dO
	goto aQ
db:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 12
	lF = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(bX)))
	lH = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = lG
	bZ = lI
	dI = lH
	goto dc
y:
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = dN
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 4
	ma = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = aN
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 12
	dO = 0
	goto x
dd:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 4
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	b0 = lP
	goto de
df:
	lR = m.G0
	W = lR - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bZ
	m.StepsLeft = b - 1
	lS = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = lS
	aM = W + 8
	aN = W
	goto dg
dh:
	m.StepsLeft = b - 1
	lU = Fn9568(m, aM)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		dM = aM
		dN = 0
		goto y
	}
	dK = lU
	goto di
dj:
	aO = dK
	goto dk
dl:
	b1 = 1
	m.StepsLeft = b - 1
	lY = Fn7613(m, b1, aO, bY)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == b1 {
		dM = aO
		dN = b1
		goto y
	}
	dL = lY
	goto dm
dn:
	m.G0 = aN + 16
	dO = dL
	goto x
aR:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	goto aS
}
