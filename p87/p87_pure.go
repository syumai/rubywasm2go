package p87

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p77"
	"unsafe"
)

func Fn464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cb, cc, cd, ce, cf, A, cg, ch, ci, cj, ck, cl, cm, cn, g int32
	var f, bu, U, V, W, G, bv, co, cp, cq, cr, cs, ct, cu, h, cv int32
	var cw, bw, L, e, cx, cy, bx, by, ax, aV, X, cz, Y, bz, aW, aX int32
	var aY, cA, bA, cB, cC, bB, aZ, cD, bC, cE, a0, cF, bD, Z, ay, cG int32
	var bE, a1, cH, bF, bG, az, aA, d, cI, a2, cJ, cK, cL, cM, cN, aa int32
	var cO, cP, cQ, cR, cS, a3, a4, aB, bH, bI, cT, cU, cV, cW, cX, cY int32
	var cZ, bJ, c0, c1, a5, bK, c2, c3, c4, a6, a7, c5, bL, c6, c7, bM int32
	var c8, c9, da, db, dc, dd, de, ab, df, dg, dh, bN, bO, di, c, dj int32
	var bP, s, aC, N, H, dk, dl, w, dm, bQ, bR, a8, aD, O, dn, aE int32
	var a9, ba, do, dp, dq, bS, dr, ds, bb, bc, t, ac, aF, dt, bd, be int32
	var du, dv, aG, dw, dx, dy, dz, dA, bT, v, bU, ad, P, dB, dC, x int32
	var dD, bV, bW, bf, B, C, dE, aH, bg, bh, dF, dG, dH, bX, dI, dJ int32
	var I, dK, bY, aI, aJ, D, dL, bi, bj, dM, dN, bk, dO, Q, dP, bl int32
	var aK, bm, dQ, dR, aL, J, K, y, z, dS, dT, bZ, b0, aM, ae, bn int32
	var af, dU, aN, bo, bp, dV, dW, dX, bq, dY, b1, dZ, b2, u, d0, d1 int32
	var d2, br, bs, b3, d3, ag, b4, b5, b6, bt, b7, d4, R, ah, ai, aj int32
	var ak, al, d5, d6, d7, am, an, ao, S, ap, aq, d8, d9, ea, ar, as int32
	var at, T, au, av, eb, ec, ed, aw, aO, aP, aQ, aR, aS, aT, aU, ee int32
	var ef, eg, i, j, k, l, n, o, p, q, r, eh, ei, ej, ek, el int32
	var em, E, en, eo, ep int32
	var b8, b9, eq, er, ca, es int64
	var et float32
	F = 0
	cb = m.G1
	if cb == 2 {
		goto l
	}
	g = l0
	f = l1
	bu = F
	U = F
	V = F
	W = F
	G = F
	bv = F
m:
	co = m.G1
	if co == 2 {
		goto n
	}
	h = F
o:
	cv = m.G1
	if cv == 0 {
		goto p
	}
	L = bu
	e = bv
q:
	cx = m.G1
	if cx == 0 {
		goto r
	}
	ax = L
	aV = U
	X = V
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	aX = aV
	aY = W
u:
	cA = m.G1
	bA = 0
	if base.B2i32(cA == bA)|base.B2i32(h == bA) != 0 {
		goto v
	}
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	bB = aX
	aZ = aY
y:
	cD = m.G1
	if cD == 0 {
		goto z
	}
	az = g
	aA = ax
	d = bB
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	c = X
C:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	s = az
	aC = aA
	N = aZ
	H = G
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	a8 = aC
	aD = N
	O = H
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	ba = a8
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
K:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	bS = ba
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	t = s
	ac = bS
	aF = aD
O:
	dt = m.G1
	if dt == 0 {
		goto P
	}
	be = aF
Q:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
S:
	aG = be
h:
	dw = m.G1
	if dw == 0 {
		goto T
	}
	v = t
	bU = ac
	ad = aG
	P = O
U:
	dB = m.G1
	if dB == 0 {
		goto V
	}
	bf = bU
	B = ad
	C = P
W:
	dE = m.G1
	if dE == 0 {
		goto X
	}
	bh = bf
Y:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
aa:
	dH = m.G1
	if dH == 0 {
		goto ab
	}
	bX = bh
ac:
	dI = m.G1
	if dI == 0 {
		goto ad
	}
	aI = v
	aJ = bX
	D = d
ae:
	dL = m.G1
	if dL == 0 {
		goto af
	}
	bj = aJ
ag:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 5) != 0 {
		goto ah
	}
ai:
	bk = bj
i:
	dO = m.G1
	if dO == 0 {
		goto aj
	}
	aK = aI
	bm = bk
ak:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 6) != 0 {
		goto al
	}
am:
	aL = aK
	J = bm
	K = D
	y = B
	z = C
c:
	dS = m.G1
	if dS == 0 {
		goto an
	}
	aM = aL
	ae = J
	bn = K
	af = c
ao:
	dU = m.G1
	if dU == 0 {
		goto ap
	}
	bp = bn
aq:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(h == 7) != 0 {
		goto ar
	}
as:
	dX = m.G1
	if dX == 0 {
		goto at
	}
	bq = bp
au:
	dY = m.G1
	if dY == 0 {
		goto av
	}
	u = aM
aw:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 8) != 0 {
		goto ax
	}
ay:
	d2 = m.G1
	if d2 == 0 {
		goto az
	}
	R = u
	ah = ae
	ai = bq
	aj = af
	ak = y
	al = z
d:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 9) != 0 {
		goto aA
	}
aB:
	d7 = m.G1
	if d7 == 0 {
		goto aC
	}
	am = R
	an = ah
	ao = ai
	S = aj
	ap = ak
	aq = al
e:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 10) != 0 {
		goto aD
	}
aE:
	ea = m.G1
	if ea == 0 {
		goto aF
	}
	ar = am
	as = an
	at = ao
	T = S
	au = ap
	av = aq
f:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 11) != 0 {
		goto aG
	}
aH:
	ed = m.G1
	if ed == 0 {
		goto aI
	}
	aw = ar
	aO = f
	aP = as
	aQ = at
	aR = T
	aS = au
	aT = av
	aU = e
g:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 12) != 0 {
		goto aJ
	}
aK:
	eg = m.G1
	if eg == 0 {
		goto aL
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
	A = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(A)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g = cg
	f = cn
	bu = ch
	U = ci
	V = cj
	W = ck
	G = cl
	bv = cm
	goto m
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = r
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = q
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 32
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
	h = cu
	goto o
p:
	cw = m.G0
	bw = cw - 16
	m.G0 = bw
	L = base.B2i32(g == 0)
	e = bw
	goto q
r:
	if L != 0 {
		R = g
		ah = L
		ai = U
		aj = V
		ak = W
		al = G
		goto d
	}
	if g&3 != 0 {
		R = g
		ah = L
		ai = U
		aj = V
		ak = W
		al = G
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if cy&31 != 12 {
		R = g
		ah = L
		ai = U
		aj = V
		ak = W
		al = G
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	by = bx & -2
	ax = by
	aV = by
	X = bx
	goto s
t:
	Y = aV
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(Y == 17210948)
	if Y == 17210948 {
		bB = Y
		aZ = bz
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if aW != 0 {
		Y = aW
		goto aM
	}
	aX = aW
	aY = bz
	goto u
v:
	m.StepsLeft = b - 1
	Fn4999(m, ax, 17210948)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		i = g
		j = f
		k = ax
		l = aX
		n = X
		o = aY
		p = G
		q = e
		r = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bC = g + 20
	if X&1 == 0 {
		goto aN
	}
	a0 = bC
aO:
	cF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if g == 0 {
		goto j
	}
	if g&3 != 0 {
		goto j
	}
	Z = g + 4
b:
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ay == 0 {
		goto aP
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if cG&8220 != 0 {
		goto aQ
	}
	bF = ay
aR:
	bG = bF
aS:
	az = bG
	aA = cF
	d = a0
	goto A
aN:
	cE = *(*int32)(unsafe.Add(a, uint32(bC)))
	a0 = cE
	goto aO
j:
	switch g {
	case 0:
		Z = 20116356
		goto b
	default:
	case 2:
		goto aT
	case 6:
		goto aU
	}
	if g&1 != 0 {
		goto aV
	}
	bD = 20117852
aW:
	Z = bD
	goto b
aU:
	Z = 20116352
	goto b
aT:
	Z = 20116348
	goto b
aV:
	bD = 20116284
	goto aW
aP:
	bG = 0
	goto aS
aQ:
	bE = ay
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if cH&8220 != 0 {
		bE = a1
		goto aX
	}
	bF = a1
	goto aR
B:
	a2 = 0
	cJ = m.G1
	if cJ == 2 {
		goto aY
	}
	a3 = az
	a4 = 36
	aB = 17210948
	bH = a2
	bI = a2
aZ:
	cT = m.G1
	if cT == 2 {
		goto a0
	}
	bJ = a2
a1:
	c0 = m.G1
	if c0 == 0 {
		goto a2
	}
	a6 = bH
	a7 = bI
a3:
	c5 = m.G1
	bL = 0
	if base.B2i32(c5 == bL)|base.B2i32(bJ == bL) != 0 {
		goto a4
	}
	bM = aB
a5:
	c8 = m.G1
	if c8 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bO = 1
	di = m.G1
	if di == bO {
		i = az
		j = f
		k = aA
		l = d
		n = X
		o = aZ
		p = G
		q = e
		r = bO
		goto a
	}
	c = bN
	goto C
aY:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 20
	cN = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a3 = cO
	a4 = cP
	aB = cQ
	bH = cS
	bI = cR
	goto aZ
a7:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a3
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = a6
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 20
	bN = 0
	goto k
a0:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bJ = cZ
	goto a1
a2:
	c1 = m.G0
	a5 = c1 - 16
	m.G0 = a5
	m.StepsLeft = b - 1
	bK = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bK
	c2 = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+328)))
	a6 = c4
	a7 = a5
	goto a3
a4:
	m.StepsLeft = b - 1
	c6 = Fn5533(m, a6, a3, a4, aB)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto a7
	}
	bM = c6
	goto a5
a6:
	m.G0 = a7 + 16
	bN = bM
	goto k
D:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = c + 20
	aC = aA & 128
	N = bP
	H = bP & 1
	goto E
F:
	if aC != 0 {
		v = s
		bU = aC
		ad = N
		P = H
		goto U
	}
	if H == 0 {
		goto a8
	}
	w = s
a9:
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 5335732447000657921
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = b8
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = b8
	*(*int64)(unsafe.Add(a, uint32(w))) = 131
	if c == 0 {
		am = s
		an = w
		ao = d
		S = c
		ap = N
		aq = H
		goto e
	}
	if c&3 != 0 {
		am = s
		an = w
		ao = d
		S = c
		ap = N
		aq = H
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if dm&31 != 12 {
		am = s
		an = w
		ao = d
		S = c
		ap = N
		aq = H
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bR = bQ & -2
	a8 = bR
	aD = bR
	O = bQ
	goto G
a8:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	w = dl
	goto a9
H:
	aE = a8
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 17210948 {
		bS = aE
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if a9 != 0 {
		aE = a9
		goto ba
	}
	ba = a9
	goto I
J:
	m.StepsLeft = b - 1
	Fn4999(m, aD, 17210948)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		i = s
		j = f
		k = ba
		l = d
		n = c
		o = aD
		p = O
		q = e
		r = 2
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if O&1 == 0 {
		goto bb
	}
	bb = s
bc:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = bc
	t = bb
	ac = bc
	aF = base.B2i32(bc == 0)
	goto O
bb:
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = ds
	goto bc
P:
	if aF != 0 {
		aG = aF
		goto h
	}
	bd = ac & 3
	if bd != 0 {
		aG = bd
		goto h
	}
	be = bd
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5526(m, c, ac)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = t
		j = f
		k = ac
		l = d
		n = c
		o = be
		p = O
		q = e
		r = 3
		goto a
	}
	goto S
T:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = dx
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 0
	et = *(*float32)(unsafe.Add(a, uint32(d)+12))
	*(*float32)(unsafe.Add(a, uint32(t)+12)) = et
	dy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = dz & 66977792
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = dA | 130
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	aL = t
	J = bT
	K = d
	y = aG
	z = O
	goto c
V:
	if P == 0 {
		goto bd
	}
	x = v
be:
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 5335732447000657921
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = b9
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = b9
	*(*int64)(unsafe.Add(a, uint32(x))) = 131
	if c == 0 {
		ar = v
		as = x
		at = d
		T = c
		au = ad
		av = P
		goto f
	}
	if c&3 != 0 {
		ar = v
		as = x
		at = d
		T = c
		au = ad
		av = P
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD&31 != 12 {
		ar = v
		as = x
		at = d
		T = c
		au = ad
		av = P
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = bV & -2
	bf = bW
	B = bW
	C = bV
	goto W
bd:
	dC = *(*int32)(unsafe.Add(a, uint32(v)))
	x = dC
	goto be
X:
	aH = bf
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 17210948 {
		bX = aH
		goto ac
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aH)+52))
	if bg != 0 {
		aH = bg
		goto bf
	}
	bh = bg
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4999(m, B, 17210948)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		i = v
		j = f
		k = bh
		l = d
		n = c
		o = B
		p = C
		q = e
		r = 4
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if C&1 == 0 {
		goto bg
	}
	I = v
bh:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = dK
	eq = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = er
	ca = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = ca
	es = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(I))) = es
	bY = base.I32_wrap_i64(ca)
	aI = I
	aJ = base.B2i32(bY == 0)
	D = bY
	goto ae
bg:
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	I = dJ
	goto bh
af:
	if aJ != 0 {
		bk = aJ
		goto i
	}
	bi = D & 3
	if bi != 0 {
		bk = bi
		goto i
	}
	bj = bi
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5526(m, c, D)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = aI
		j = f
		k = bj
		l = D
		n = c
		o = B
		p = C
		q = e
		r = 5
		goto a
	}
	goto ai
aj:
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	dP = base.B2i32(Q == 0)
	if Q == 0 {
		aL = Q
		J = dP
		K = D
		y = B
		z = C
		goto c
	}
	bl = Q & 3
	if bl != 0 {
		aL = Q
		J = bl
		K = D
		y = B
		z = C
		goto c
	}
	aK = Q
	bm = bl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5526(m, c, aK)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		i = aK
		j = f
		k = bm
		l = D
		n = c
		o = B
		p = C
		q = e
		r = 6
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if c == 0 {
		aw = c
		aO = f
		aP = J
		aQ = K
		aR = c
		aS = y
		aT = z
		aU = e
		goto g
	}
	if c&3 != 0 {
		aw = c
		aO = f
		aP = J
		aQ = K
		aR = c
		aS = y
		aT = z
		aU = e
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if dT&31 != 12 {
		aw = c
		aO = f
		aP = J
		aQ = K
		aR = c
		aS = y
		aT = z
		aU = e
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = bZ & -2
	aM = c
	ae = b0
	bn = b0
	af = bZ
	goto ao
ap:
	aN = bn
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 17210948 {
		bq = aN
		goto au
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	if bo != 0 {
		aN = bo
		goto bi
	}
	bp = bo
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4999(m, ae, 17210948)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = aM
		j = f
		k = ae
		l = bp
		n = af
		o = y
		p = z
		q = e
		r = 7
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	b1 = aM + 20
	if af&1 != 0 {
		goto bj
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = dZ
bk:
	u = b2
	goto aw
bj:
	b2 = b1
	goto bk
ax:
	m.StepsLeft = b - 1
	Fn455(m, u)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		i = u
		j = f
		k = ae
		l = bq
		n = af
		o = y
		p = z
		q = e
		r = 8
		goto a
	}
	goto ay
az:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if br&2 == 0 {
		goto bl
	}
	bt = br
bm:
	if bt&128 != 0 {
		goto bn
	}
	b7 = -133
bo:
	*(*int32)(unsafe.Add(a, uint32(u))) = bt & b7
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = f
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	m.StepsLeft = b
	return d4
bl:
	bs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b3 = 63
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ag = bs&b3 - d3 + int32(uint32(bs)>>12)&31*3600 + int32(uint32(bs)>>6)&b3*60
	b4 = 86400
	if 86399 < uint32(ag) {
		goto bp
	}
	b5 = ag
bq:
	if ag < 0 {
		goto br
	}
	b6 = b5
bs:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = b6
	bt = br | 2
	goto bm
bp:
	b5 = ag - b4
	goto bq
br:
	b6 = ag + b4
	goto bs
bn:
	b7 = -13
	goto bo
aA:
	m.StepsLeft = b - 1
	Fn5000(m, R, 16872165)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = R
		j = f
		k = ah
		l = ai
		n = aj
		o = ak
		p = al
		q = e
		r = 9
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn5000(m, S, 16872165)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		i = am
		j = f
		k = an
		l = ao
		n = S
		o = ap
		p = aq
		q = e
		r = 10
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn5000(m, T, 16872165)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		i = ar
		j = f
		k = as
		l = at
		n = T
		o = au
		p = av
		q = e
		r = 11
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn5000(m, aw, 16872165)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = aw
		j = aO
		k = aP
		l = aQ
		n = aR
		o = aS
		p = aT
		q = aU
		r = 12
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn617(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, bH, bI, bJ, bK, bL, s, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var ag, ah, aX, I, J, at, aY, B, d, bV, bW, bX, bY, bZ, b0, b1 int32
	var C, b2, b3, au, D, n, b4, aZ, a0, a1, b5, b6, av, b7, b8, a2 int32
	var b9, ai, k, ca, cb, a3, cc, q, cd, X, ce, cf, a4, a5, aw, aj int32
	var K, cg, Y, a6, ax, ay, az, ch, ci, cj, a7, a8, ck, a9, cl, E int32
	var cm, ba, cn, b, r, l, u, co, v, w, cp, cq, cr, cs, bb, Z int32
	var aA, bc, aa, ak, ct, cu, o, al, cv, cw, cx, x, y, cy, cz, cA int32
	var bd, ab, aB, be, ac, am, cB, cC, aC, bf, aD, z, bg, bh, cD, bi int32
	var aE, bj, an, bk, ad, aF, ae, cE, bl, cF, bm, cG, bn, cH, bo, ao int32
	var bp, aG, bq, br, aH, aI, bs, cI, bt, bu, bv, bw, aJ, aK, aL, bx int32
	var aM, aN, F, A, cJ, L, ap, cK, by, bz, af, aq, cL, bA, G, aO int32
	var H, cM, cN, cO, N, cP, cQ, ar, bB, bC, bD, cR, bE, bF, j, e int32
	var f, g, h, i, cS, bG, cT, aP, cU, cV, cW, aQ, cX, aR, as, aS int32
	var aT, aU, aV, aW, cY, cZ, c0, O, P, Q, R, S, T, U, V, W int32
	var c1, c2, c3, c4, c5, c6, t, c7, c8, c9 int32
	var da int64
	p = 0
	bH = m.G1
	if bH == 2 {
		goto i
	}
	ag = l0
	ah = p
	aX = p
	I = p
	J = p
	at = p
	aY = p
	B = p
	d = p
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	C = p
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	D = aX
	n = aY
n:
	b4 = m.G1
	aZ = 0
	if base.B2i32(b4 == aZ)|base.B2i32(C == aZ) != 0 {
		goto o
	}
p:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	ai = ag
	k = at
r:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(C == 1) != 0 {
		goto s
	}
	q = ah
t:
	cd = m.G1
	if cd != 0 {
		goto u
	}
	X = q & 3
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	aw = X
	aj = I
	K = J
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	ay = aw
	az = D
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(C == 2) != 0 {
		goto A
	}
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	a7 = ay
	a8 = az
D:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	b = a7
	r = a8
	l = aj
	u = B
F:
	co = m.G1
	if co == 0 {
		goto G
	}
	bx = q
	aM = r
	aN = l
	F = K
	A = d
H:
	cJ = m.G1
	if cJ == 0 {
		goto I
	}
	G = bx
	aO = aM
	H = aN
J:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(C == 3) != 0 {
		goto K
	}
	N = aO
L:
	cP = m.G1
	if cP == 0 {
		goto M
	}
	bB = G
	bC = N
	bD = H
N:
	cR = m.G1
	if cR == 0 {
		goto O
	}
P:
	j = b
	e = bB
	f = bC
	g = bD
	h = F
	i = A
a:
	cS = m.G1
	if cS == 0 {
		goto Q
	}
	aP = j
R:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(C == 4) != 0 {
		goto S
	}
	aQ = aP
T:
	cX = m.G1
	if cX == 0 {
		goto U
	}
	aR = aQ
	as = e
	aS = f
	aT = g
	aU = h
	aV = u
	aW = i
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(C == 5) != 0 {
		goto V
	}
W:
	c0 = m.G1
	if c0 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 36
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ag = bM
	ah = bU
	aX = bN
	I = bO
	J = bP
	at = bQ
	aY = bR
	B = bS
	d = bT
	goto j
b:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = W
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = V
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 36
	m.StepsLeft = c
	return 0
k:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	C = b1
	goto l
m:
	b3 = m.G0
	au = b3 - 32
	m.G0 = au
	D = au + 24
	n = au
	goto n
o:
	a0 = 0
	a1 = 1
	m.StepsLeft = c - 1
	Fn555(m, D, ag, a0, a1)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == a1 {
		O = ag
		P = ah
		Q = D
		R = I
		S = J
		T = at
		U = B
		V = d
		W = a0
		goto b
	}
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = av
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a2 = 9
	b9 = base.I32_div_u_s(b8*a2+17, a2)
	ai = b9
	k = av
	goto r
s:
	m.StepsLeft = c - 1
	cb = Fn556(m, ai)
	a = m.M
	c = m.StepsLeft
	a3 = 1
	cc = m.G1
	if cc == a3 {
		O = ai
		P = ah
		Q = D
		R = I
		S = J
		T = k
		U = B
		V = d
		W = a3
		goto b
	}
	q = cb
	goto t
u:
	X = ai
	goto v
w:
	if X != 0 {
		aR = X
		as = q
		aS = D
		aT = I
		aU = J
		aV = B
		aW = d
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if cf&31 != 12 {
		aR = X
		as = q
		aS = D
		aT = I
		aU = J
		aV = B
		aW = d
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a5 = a4 & -2
	aw = a5
	aj = a4
	K = a5
	goto x
y:
	Y = aw
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = base.B2i32(Y == 17222656)
	if Y == 17222656 {
		a7 = Y
		a8 = a6
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if ax != 0 {
		Y = ax
		goto Y
	}
	ay = ax
	az = a6
	goto z
A:
	m.StepsLeft = c - 1
	Fn4999(m, K, 17222656)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		O = ay
		P = q
		Q = az
		R = aj
		S = K
		T = k
		U = B
		V = d
		W = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a9 = q + 20
	if aj&1 == 0 {
		goto Z
	}
	E = a9
aa:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	cm = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+12)) = uint16(cm)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = q
	ba = 16
	cn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b = E
	r = cn
	l = k + ba
	u = E + ba
	goto F
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(a9)))
	E = cl
	goto aa
G:
	if r == 0 {
		goto ab
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < o {
		goto ac
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	y = base.I32_extend16_s(x)
	switch x {
	case 0:
		goto ad
	case 1:
		goto d
	case 2:
		goto ae
	case 3:
		goto e
	default:
	}
	switch x - 65533 {
	case 0:
		goto e
	default:
	case 2:
		goto d
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if 0 < y {
		goto af
	}
	bd = -2
ag:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bd)
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = base.B2i32(uint32(aB) < uint32(ab))
	if uint32(aB) < uint32(ab) {
		goto ah
	}
	ac = ab
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	am = ac << 2
	if am == 0 {
		j = am
		e = ac
		f = be
		g = l
		h = ab
		i = d
		goto a
	}
	base.MemoryCopy(m, u, l, am)
	j = am
	e = ac
	f = be
	g = l
	h = ab
	i = d
	goto a
ab:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	w = base.I32_extend16_s(v)
	switch v {
	case 0:
		goto aj
	case 1:
		goto f
	case 2:
		goto ak
	case 3:
		goto g
	default:
	}
	switch v - 65533 {
	case 0:
		goto g
	default:
	case 2:
		goto f
	}
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	if 0 < w {
		goto al
	}
	bb = -2
am:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bb)
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = base.B2i32(uint32(aA) < uint32(Z))
	if uint32(aA) < uint32(Z) {
		goto an
	}
	aa = Z
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ak = aa << 2
	if ak == 0 {
		j = ak
		e = aa
		f = bc
		g = l
		h = Z
		i = d
		goto a
	}
	base.MemoryCopy(m, u, l, ak)
	j = ak
	e = aa
	f = bc
	g = l
	h = Z
	i = d
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < w {
		goto ap
	}
	cu = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cu)
	j = b
	e = v
	f = r
	g = l
	h = w
	i = d
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < w {
		goto aq
	}
	cr = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cr)
	j = b
	e = v
	f = r
	g = l
	h = w
	i = d
	goto a
aj:
	cp = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	j = b
	e = v
	f = r
	g = l
	h = w
	i = d
	goto a
aq:
	cq = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cq)
	j = b
	e = v
	f = r
	g = l
	h = w
	i = d
	goto a
al:
	bb = 2
	goto am
an:
	aa = aA
	goto ao
ap:
	ct = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ct)
	j = b
	e = v
	f = r
	g = l
	h = w
	i = d
	goto a
ar:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	bf = al - o
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(bf) < uint32(aD) {
		goto as
	}
	z = aD
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	bg = int32(*(*int16)(unsafe.Add(a, uint32(k)+12)))
	if bg <= 0 {
		goto au
	}
	bh = 2
av:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bh)
	cD = base.B2i32(z == 0)
	if z == 0 {
		aJ = cD
		aK = aD
		aL = aC
		goto h
	}
	bi = z & 3
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 4 <= uint32(z) {
		goto aw
	}
	bp = aE
	aG = aC
ax:
	bq = 2
	br = 16
	aH = aG<<(uint(bq)%32) + b + br
	aI = k + bp<<(uint(bq)%32) + br
	bs = bi
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cI
	bt = 4
	bu = aH + bt
	bv = aI + bt
	bw = bs - 1
	if bw != 0 {
		aH = bu
		aI = bv
		bs = bw
		goto ay
	}
	aJ = bu
	aK = bv
	aL = aG
h:
	bx = aJ
	aM = z
	aN = aK
	F = aL
	A = bg
	goto H
ac:
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(o) < uint32(al) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	cv = int32(*(*int16)(unsafe.Add(a, uint32(k)+12)))
	if !(0 < cv) {
		cx = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cx)
		j = b
		e = o
		f = r
		g = al
		h = K
		i = d
		goto a
	}
	cw = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cw)
	j = b
	e = o
	f = r
	g = al
	h = K
	i = d
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < y {
		goto az
	}
	cC = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cC)
	j = b
	e = o
	f = y
	g = l
	h = x
	i = d
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < y {
		goto aA
	}
	cA = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cA)
	j = b
	e = o
	f = y
	g = l
	h = x
	i = d
	goto a
ad:
	cy = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cy)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	j = b
	e = o
	f = y
	g = l
	h = x
	i = d
	goto a
aA:
	cz = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cz)
	j = b
	e = o
	f = y
	g = l
	h = x
	i = d
	goto a
af:
	bd = 2
	goto ag
ah:
	ac = aB
	goto ai
az:
	cB = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cB)
	j = b
	e = o
	f = y
	g = l
	h = x
	i = d
	goto a
as:
	z = bf
	goto at
au:
	bh = -2
	goto av
aw:
	bj = 0
	an = bj
	bk = p
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ad = b + an
	aF = 16
	ae = an + (k + aE<<2)
	cE = *(*int32)(unsafe.Add(a, uint32(ae+aF)))
	*(*int32)(unsafe.Add(a, uint32(ad+aF))) = cE
	bl = 20
	cF = *(*int32)(unsafe.Add(a, uint32(ae+bl)))
	*(*int32)(unsafe.Add(a, uint32(ad+bl))) = cF
	bm = 24
	cG = *(*int32)(unsafe.Add(a, uint32(ae+bm)))
	*(*int32)(unsafe.Add(a, uint32(ad+bm))) = cG
	bn = 28
	cH = *(*int32)(unsafe.Add(a, uint32(ae+bn)))
	*(*int32)(unsafe.Add(a, uint32(ad+bn))) = cH
	bo = an + aF
	ao = bk - 4
	if bj-z&-4 != ao {
		an = bo
		bk = ao
		goto aB
	}
	if bi == 0 {
		aJ = bo
		aK = ad
		aL = ae
		goto h
	}
	bp = aE - ao
	aG = 0 - ao
	goto ax
I:
	L = aM
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if L == 0 {
		bB = L
		bC = L
		bD = aN
		goto N
	}
	ap = L - 1
	cK = *(*int32)(unsafe.Add(a, uint32(u+ap<<2)))
	if cK == 0 {
		L = ap
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	by = 1
	bz = b + 12
aD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = by - 1
	aq = bz + 4
	cL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cL == 0 {
		by = af
		bz = aq
		goto aD
	}
	if af == 0 {
		j = b
		e = af
		f = ap
		g = aq
		h = F
		i = A
		goto a
	}
	bA = af + ap + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	G = af
	aO = bA
	H = aq
	goto J
K:
	m.StepsLeft = c - 1
	cN = Fn561(m, b, G)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		O = b
		P = G
		Q = aO
		R = H
		S = F
		T = k
		U = u
		V = A
		W = 3
		goto b
	}
	N = cN
	goto L
M:
	if N == 0 {
		j = b
		e = G
		f = N
		g = H
		h = F
		i = A
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = cQ << 2
	if ar == 0 {
		j = ar
		e = G
		f = N
		g = H
		h = F
		i = A
		goto a
	}
	base.MemoryCopy(m, u, H, ar)
	j = ar
	e = G
	f = N
	g = H
	h = F
	i = A
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	if A <= bE {
		goto aE
	}
	bF = 1
aF:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bF)
	goto P
aE:
	bF = -1
	goto aF
Q:
	bG = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bG
	cT = *(*int32)(unsafe.Add(a, uint32(bG)))
	da = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n))) = da
	aP = cT
	goto R
S:
	m.StepsLeft = c - 1
	cV = Fn646(m, n)
	a = m.M
	c = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		O = aP
		P = e
		Q = f
		R = g
		S = h
		T = k
		U = u
		V = i
		W = 4
		goto b
	}
	aQ = cV
	goto T
U:
	m.G0 = n + 32
	m.StepsLeft = c
	return aQ
V:
	m.StepsLeft = c - 1
	Fn5000(m, as, 16852811)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		O = aR
		P = as
		Q = aS
		R = aT
		S = aU
		T = k
		U = aV
		V = aW
		W = 5
		goto b
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bz, bA, bB, bC, bD, A, bE, bF, bG, bH, bI, bJ, bK, bL, l int32
	var f, G, aJ, aK, aL, am, an, bM, bN, bO, bP, bQ, bR, bS, p, bT int32
	var bU, ao, X, r, q, bV, aM, aN, aO, bW, bX, ap, bY, bZ, aP, aQ int32
	var aR, Y, Z, o, b0, aS, b1, b2, b3, c, b4, B, b5, b6, O, b7 int32
	var aT, b8, b9, ca, aq, cb, aa, cc, cd, ce, ar, cf, aU, cg, ch, P int32
	var ci, aV, cj, ck, cl, as, cm, ab, cn, co, cp, at, cq, aW, H, ac int32
	var cr, au, ad, cs, ct, cu, Q, cv, cw, cx, cy, av, cz, I, ae, aX int32
	var cA, aw, af, cB, cC, cD, R, cE, cF, cG, cH, ax, cI, aY, aZ, a0 int32
	var cJ, a1, J, S, K, cK, cL, cM, ay, cN, a2, d, az, cO, a3, L int32
	var e, n, C, T, a4, a5, a6, a7, N, a8, ag, a9, ah, ai, aj, ba int32
	var aA, U, ak, V, W, bb, bc, aB, bd, aC, aD, aE, aF, be, bf, g int32
	var h, i, j, k, bg, D, aG, aH, bh, bi, bj, cP, bk, bl, bm, bn int32
	var bo, bp, bq, cQ, br, cR, cS, cT, cU, cV, bs, cW, cX, aI, al, cY int32
	var cZ, c0, c1, c2, c3, c4, bt, c5, c6, bu, c7, bv, c8, c9, da, db int32
	var dc, dd, de, df, bw, dg, dh, di, dj, dk, bx, dl, by, s, dm, t int32
	var u, v, w, x, y, z, dn, do, dp, dq, dr, ds, E, dt, du, dv int32
	F = 0
	bz = m.G1
	if bz == 2 {
		goto g
	}
	l = l0
	f = l1
	G = l2
	aJ = F
	aK = F
	aL = F
	am = F
	an = F
h:
	bM = m.G1
	if bM == 2 {
		goto i
	}
	p = F
j:
	bT = m.G1
	if bT == 0 {
		goto k
	}
	X = aJ
	r = aK
	q = aL
l:
	bV = m.G1
	aM = 0
	if base.B2i32(bV == aM)|base.B2i32(p == aM) != 0 {
		goto m
	}
n:
	bX = m.G1
	if bX == 0 {
		goto o
	}
	Y = X
	Z = am
	o = an
p:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	c = Z
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	B = Y
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
	O = B
x:
	b7 = m.G1
	if O != 0 {
		goto y
	}
	aT = 1
z:
	if aT != 0 {
		goto A
	}
	aa = O
B:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
	ar = aa
D:
	cf = m.G1
	if cf == 0 {
		s = ar
		goto c
	}
	aU = ar
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	P = aU
G:
	ci = m.G1
	if P != 0 {
		goto H
	}
	aV = 1
I:
	if aV != 0 {
		goto J
	}
	ab = P
K:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 5) != 0 {
		goto L
	}
	at = l
M:
	cq = m.G1
	if cq == 0 {
		goto N
	}
	H = at
	ac = ab
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	ad = r
Q:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(p == 6) != 0 {
		goto R
	}
	Q = ac
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
U:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(p == 7) != 0 {
		goto V
	}
	av = Q
W:
	cz = m.G1
	if cz == 0 {
		s = av
		goto c
	}
	I = H
	ae = av
	aX = ad
X:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	af = aX
Z:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(p == 8) != 0 {
		goto aa
	}
	R = ae
ab:
	cE = m.G1
	if cE == 0 {
		goto ac
	}
ad:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(p == 9) != 0 {
		goto ae
	}
	ax = R
af:
	cI = m.G1
	if cI == 0 {
		s = ax
		goto c
	}
	aY = I
	aZ = ax
	a0 = af
ag:
	cJ = m.G1
	if cJ != 0 {
		goto ah
	}
	a1 = G
ai:
	J = aY
	S = aZ
	K = a1
d:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(p == 10) != 0 {
		goto aj
	}
	ay = S
ak:
	cN = m.G1
	if cN == 0 {
		s = ay
		goto c
	}
	a2 = J
	d = ay
	az = K
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	D = a2
	aG = f
	aH = d
	bh = az
	bi = c
	bj = o
an:
	cP = m.G1
	if cP == 0 {
		goto ao
	}
ap:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(p == 11) != 0 {
		goto aq
	}
ar:
	dk = m.G1
	if dk == 0 {
		goto as
	}
at:
	bx = 1
	dl = m.G1
	if dl != 0 {
		goto au
	}
	by = D<<(uint(bx)%32) | bx
av:
	s = by
c:
	dm = m.G1
	if dm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = bE
	f = bL
	G = bF
	aJ = bG
	aK = bH
	aL = bI
	am = bJ
	an = bK
	goto h
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = y
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 32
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
	p = bS
	goto j
k:
	bU = m.G0
	ao = bU - 32
	m.G0 = ao
	X = ao + 24
	r = 0
	q = ao
	goto l
m:
	aN = 0
	aO = 1
	m.StepsLeft = b - 1
	Fn555(m, X, l, aN, aO)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == aO {
		t = l
		u = f
		v = X
		w = r
		x = am
		y = an
		z = aN
		goto b
	}
	goto n
o:
	ap = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ap
	bY = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aP = bZ * 9
	aQ = 32
	if uint32(aQ) < uint32(aP) {
		goto ax
	}
	aR = aQ
ay:
	Y = ap
	Z = aR
	o = q + 24
	goto p
ax:
	aR = aP
	goto ay
q:
	m.StepsLeft = b - 1
	Fn555(m, o, f, Z, 0)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b1 = m.G1
	if b1 == aS {
		t = l
		u = f
		v = Y
		w = r
		x = Z
		y = o
		z = aS
		goto b
	}
	goto r
s:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	c = b3
	goto t
u:
	if c != 0 {
		a2 = l
		d = Y
		az = r
		goto al
	}
	B = G - 42
	goto v
w:
	switch B {
	case 0:
	default:
		J = l
		S = B
		K = r
		goto d
	case 18, 20:
		aY = l
		aZ = B
		a0 = r
		goto ag
	case 19:
		aU = B
		goto E
	case 29:
		H = l
		ac = B
		goto O
	case 34:
		I = l
		ae = B
		aX = r
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = b6
	goto x
y:
	aT = b7
	goto z
A:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(p == 2) != 0 {
		goto az
	}
	aq = O
aA:
	cb = m.G1
	if cb == 0 {
		goto aB
	}
aC:
	aa = aq
	goto B
az:
	m.StepsLeft = b - 1
	b9 = Fn9860(m, 16942274, 3)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		t = l
		u = f
		v = O
		w = r
		x = c
		y = o
		z = 2
		goto b
	}
	aq = b9
	goto aA
aB:
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	goto aC
C:
	m.StepsLeft = b - 1
	cd = Fn7303(m, l, f, aa)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		t = l
		u = f
		v = aa
		w = r
		x = c
		y = o
		z = 3
		goto b
	}
	ar = cd
	goto D
F:
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	P = ch
	goto G
H:
	aV = ci
	goto I
J:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(p == 4) != 0 {
		goto aD
	}
	as = P
aE:
	cm = m.G1
	if cm == 0 {
		goto aF
	}
aG:
	ab = as
	goto K
aD:
	m.StepsLeft = b - 1
	ck = Fn9860(m, 16943507, 2)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		t = l
		u = f
		v = P
		w = r
		x = c
		y = o
		z = 4
		goto b
	}
	as = ck
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[1])) = as
	goto aG
L:
	m.StepsLeft = b - 1
	co = Fn7303(m, l, f, ab)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		t = l
		u = f
		v = ab
		w = r
		x = c
		y = o
		z = 5
		goto b
	}
	at = co
	goto M
N:
	if at&-3 != 0 {
		goto aH
	}
	aW = 0
aI:
	s = aW
	goto c
aH:
	aW = 6
	goto aI
P:
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	if au != 0 {
		J = H
		S = ac
		K = au
		goto d
	}
	ad = au
	goto Q
R:
	m.StepsLeft = b - 1
	ct = Fn9860(m, 16943409, 2)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		t = H
		u = f
		v = ac
		w = ad
		x = c
		y = o
		z = 6
		goto b
	}
	Q = ct
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	goto U
V:
	m.StepsLeft = b - 1
	cx = Fn7304(m, H, f, Q)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		t = H
		u = f
		v = Q
		w = ad
		x = c
		y = o
		z = 7
		goto b
	}
	av = cx
	goto W
Y:
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	if aw != 0 {
		J = I
		S = ae
		K = aw
		goto d
	}
	af = aw
	goto Z
aa:
	m.StepsLeft = b - 1
	cC = Fn9860(m, 16943510, 2)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		t = I
		u = f
		v = ae
		w = af
		x = c
		y = o
		z = 8
		goto b
	}
	R = cC
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[3])) = R
	goto ad
ae:
	m.StepsLeft = b - 1
	cG = Fn7304(m, I, f, R)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		t = I
		u = f
		v = R
		w = af
		x = c
		y = o
		z = 9
		goto b
	}
	ax = cG
	goto af
ah:
	a1 = a0
	goto ai
aj:
	m.StepsLeft = b - 1
	cL = Fn7304(m, J, f, K)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		t = J
		u = f
		v = S
		w = K
		x = c
		y = o
		z = 10
		goto b
	}
	ay = cL
	goto ak
am:
	a3 = 999
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if L == 0 {
		g = a3
		h = d
		i = az
		j = c
		k = o
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if e == 0 {
		g = a3
		h = d
		i = e
		j = c
		k = o
		goto a
	}
	n = base.I32_extend16_s(L)
	C = base.I32_extend16_s(e)
	if base.B2i32(L != 65533)&base.B2i32(L != 3) == 0 {
		goto aJ
	}
	if base.B2i32(e != 65533)&base.B2i32(e != 3) == 0 {
		goto aK
	}
	if base.B2i32(L != 65535)&base.B2i32(L != 1) == 0 {
		goto aL
	}
	if 0 < n {
		goto aM
	}
	N = -1
aN:
	if e == 1 {
		g = N
		h = d
		i = e
		j = c
		k = n
		goto a
	}
	if e == 65535 {
		g = N
		h = d
		i = e
		j = c
		k = n
		goto a
	}
	if n <= 0 {
		goto e
	}
	if 0 < C {
		goto e
	}
	g = 1
	h = d
	i = e
	j = c
	k = n
a:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = q + 24
	if g == 999 {
		goto aO
	}
	D = g
	aG = G - 42
	aH = h
	bh = i
	bi = j
	bj = k
	goto an
aJ:
	if base.B2i32(e != 65533)&base.B2i32(e != 3) != 0 {
		goto aP
	}
	T = n - C
aQ:
	if 0 < T {
		g = 1
		h = d
		i = e
		j = c
		k = T
		goto a
	}
	if T != 0 {
		goto aR
	}
	a4 = 0
aS:
	g = a4
	h = d
	i = e
	j = c
	k = T
	goto a
aP:
	T = n
	goto aQ
aR:
	a4 = -1
	goto aS
aK:
	if C < 0 {
		goto aT
	}
	a5 = -1
aU:
	g = a5
	h = d
	i = e
	j = c
	k = n
	goto a
aT:
	a5 = 1
	goto aU
aL:
	a6 = 0
	if e == 1 {
		g = a6
		h = d
		i = e
		j = c
		k = n
		goto a
	}
	if e == 65535 {
		g = a6
		h = d
		i = e
		j = c
		k = n
		goto a
	}
	if 0 < C {
		goto aV
	}
	a7 = 1
aW:
	g = a7
	h = d
	i = e
	j = c
	k = n
	goto a
aV:
	a7 = -1
	goto aW
aM:
	N = 1
	goto aN
e:
	if 0 < n {
		goto aX
	}
	if !(C <= 0) {
		g = -1
		h = d
		i = e
		j = c
		k = n
		goto a
	}
aX:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag < a8 {
		g = N
		h = d
		i = ag
		j = c
		k = n
		goto a
	}
	if a8 < ag {
		goto aY
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ah) < uint32(ai) {
		goto aZ
	}
	aj = ai
a0:
	if aj == 0 {
		aC = d
		aD = aj
		aE = c
		aF = n
		goto f
	}
	ba = 16
	aA = c + ba
	U = d + ba
	ak = aj
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(W) < uint32(V) {
		g = N
		h = U
		i = ak
		j = V
		k = W
		goto a
	}
	if uint32(W) <= uint32(V) {
		goto a2
	}
	if 0 < C {
		goto a3
	}
	bd = 1
a4:
	g = bd
	h = U
	i = ak
	j = V
	k = W
	goto a
aY:
	if C <= 0 {
		goto a5
	}
	a9 = -1
a6:
	g = a9
	h = d
	i = ag
	j = c
	k = n
	goto a
a5:
	a9 = 1
	goto a6
f:
	if uint32(ai) <= uint32(ah) {
		goto a7
	}
	if 0 < C {
		goto a8
	}
	bf = 1
a9:
	g = bf
	h = aC
	i = aD
	j = aE
	k = aF
	goto a
aZ:
	aj = ah
	goto a0
a2:
	bb = 4
	bc = U + bb
	aB = ak - 1
	if aB == 0 {
		aC = bc
		aD = aB
		aE = V
		aF = W
		goto f
	}
	aA = aA + bb
	U = bc
	ak = aB
	goto a1
a3:
	bd = -1
	goto a4
a7:
	if uint32(ai) < uint32(ah) {
		goto ba
	}
	be = 0
bb:
	g = be
	h = aC
	i = aD
	j = aE
	k = aF
	goto a
ba:
	be = N
	goto bb
a8:
	bf = -1
	goto a9
aO:
	if G == 42 {
		goto bc
	}
	bg = 0
bd:
	s = bg
	goto c
bc:
	bg = 2
	goto bd
ao:
	switch aG {
	case 0:
		goto at
	default:
	case 18:
		goto be
	case 19:
		goto bf
	case 20:
		goto bg
	case 29:
		goto bh
	case 34:
		goto bi
	}
	goto ap
be:
	s = D >> 31 & 6
	goto c
bi:
	bp = 0
	if D <= bp {
		goto bj
	}
	bq = bp
bk:
	s = bq
	goto c
bg:
	bn = 0
	if bn < D {
		goto bl
	}
	bo = bn
bm:
	s = bo
	goto c
bh:
	bl = 0
	if bl <= D {
		goto bn
	}
	bm = bl
bo:
	s = bm
	goto c
bf:
	if D != 0 {
		goto bp
	}
	bk = 6
bq:
	s = bk
	goto c
bp:
	bk = 0
	goto bq
bn:
	bm = 6
	goto bo
bl:
	bo = 6
	goto bm
bj:
	bq = 6
	goto bk
aq:
	br = 0
	cR = m.G1
	if cR == 2 {
		goto br
	}
	aI = 16975170
	al = br
bs:
	cY = m.G1
	if cY == 2 {
		goto bt
	}
	bt = br
bu:
	c5 = m.G1
	if c5 == 0 {
		goto bv
	}
bw:
	c7 = m.G1
	bv = 0
	if base.B2i32(c7 == bv)|base.B2i32(bt == bv) != 0 {
		goto bx
	}
by:
	c9 = m.G1
	if c9 == 0 {
		goto bz
	}
bA:
	dj = m.G1
	if dj == 1 {
		t = D
		u = aG
		v = aH
		w = bh
		x = bi
		y = bj
		z = 11
		goto b
	}
	goto ar
br:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bs)))
	cX = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	aI = cW
	al = cX
	goto bs
bB:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aI
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = al
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto bA
bt:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bt = c4
	goto bu
bv:
	c6 = m.G0
	bu = c6 - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = al
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn4987(m, aI, al)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto bB
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	by = aH
	goto av
aw:
	m.G0 = q + 32
	m.StepsLeft = b
	return s
}
func Fn992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, bY, bZ, b0, b1, b2, h, b3, b4, b5, b6, b7, b8, b9, b, d int32
	var i, aW, aX, aY, H, ca, cb, cc, cd, ce, cf, cg, j, ch, ci, aZ int32
	var cj, o, z, f, ck, a0, cl, a1, cm, a2, cn, co, A, cp, ab, cq int32
	var cr, a3, a4, I, cs, a5, ct, J, ac, ad, a6, cu, ae, a7, af, a8 int32
	var ag, cv, cw, B, cx, cy, a9, cz, cA, ah, cB, K, ba, cC, bb, bc int32
	var cD, bd, L, ai, cE, be, aj, N, O, cF, cG, bf, cH, P, cI, ak int32
	var al, am, cJ, bg, an, bh, p, k, q, cK, bi, cL, ao, cM, bj, ap int32
	var C, cN, cO, cP, aq, cQ, Q, cR, cS, bk, bl, bm, bn, D, r, cT int32
	var R, cU, ar, cV, bo, as, g, cW, cX, cY, at, cZ, au, bp, av, aw int32
	var S, c0, bq, br, c1, ax, ay, c2, T, U, az, bs, c3, aA, bt, aB int32
	var bu, aC, c4, c5, E, c6, c7, bv, c8, c9, V, da, db, W, bw, aD int32
	var aE, dc, bx, dd, de, aF, df, by, aG, bz, dg, bA, aH, X, dh, di int32
	var aI, bB, bC, bD, bE, aJ, bF, dj, bG, dk, aK, aL, dl, Y, Z, F int32
	var bH, dm, aM, bI, aN, bJ, aO, dn, do, G, dp, dq, bK, dr, ds, aP int32
	var dt, aa, bL, aQ, aR, du, bM, dv, dw, aS, dx, bN, bO, dy, aT, l int32
	var dz, dA, bP, dB, dC, bQ, dD, dE, bR, bS, dF, dG, bT, aU, dH, dI int32
	var aV, dJ, bU, bV, e, dK, s, t, u, v, w, dL, dM, dN, dO, dP int32
	var dQ, n, dR, dS, dT int32
	var dU, dV, bW, bX, x, dW, dX, dY, dZ int64
	y = 0
	bY = m.G1
	if bY == 2 {
		goto i
	}
	b = l0
	d = l1
	i = l2
	aW = y
	aX = y
	aY = y
	H = y
j:
	ca = m.G1
	if ca == 2 {
		goto k
	}
	j = y
l:
	ch = m.G1
	if ch == 0 {
		goto m
	}
	o = aW
	z = aX
	f = aY
n:
	ck = m.G1
	if z != 0 {
		goto o
	}
	a0 = 1
p:
	if a0 != 0 {
		goto q
	}
	L = o
	ai = z
r:
	cE = m.G1
	if L != 0 {
		goto s
	}
	be = 1
t:
	if be == 0 {
		ak = L
		al = ai
		am = H
		goto c
	}
	aj = L
	N = ai
	O = H
u:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	P = aj
w:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	ak = P
	al = N
	am = O
c:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	p = ak
	k = al
	q = am
z:
	cK = m.G1
	if q != 0 {
		goto A
	}
	bi = 1
B:
	if bi == 0 {
		aT = p
		l = k
		goto d
	}
	cL = m.G1
	if cL == 0 {
		goto C
	}
	ap = i
	C = p
D:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aq = ap
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	bk = aq
	bl = C
	bm = k
H:
	bn = bk
	D = bl
	r = bm
I:
	cT = m.G1
	if cT != 0 {
		goto J
	}
	R = D - 13
K:
	cU = m.G1
	if cU == 0 {
		goto L
	}
	as = R
	g = D
M:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
	at = as
O:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	av = at
	aw = r
	S = q
Q:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	ax = av
	ay = aw
S:
	c2 = m.G1
	if c2 == 0 {
		goto T
	}
	aD = ax
	aE = ay
U:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(j == 4) != 0 {
		goto V
	}
	aF = g
W:
	df = m.G1
	if df == 0 {
		e = aF
		goto a
	}
	by = aD
	aG = aF
	bz = aE
X:
	dg = m.G1
	if dg == 0 {
		goto Y
	}
	bA = by
	aH = aG
	X = bz
Z:
	dh = m.G1
	if dh == 0 {
		goto aa
	}
	bD = bA
	bE = aH
	aJ = X
	bF = S
ab:
	dj = m.G1
	if dj == 0 {
		goto ac
	}
	aK = bD
	aL = bE
ad:
	dl = m.G1
	if dl == 0 {
		goto ae
	}
	aQ = aL
	aR = aJ
af:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 5) != 0 {
		goto ag
	}
	aS = aQ
ah:
	dx = m.G1
	if dx == 0 {
		e = aS
		goto a
	}
	bN = aS
	bO = aR
ai:
	dy = m.G1
	if dy == 0 {
		goto aj
	}
	aT = bN
	l = bO
d:
	dz = m.G1
	if dz == 0 {
		goto ak
	}
	bT = aT
	aU = l
al:
	dH = m.G1
	if dH == 0 {
		goto am
	}
	bV = bT
an:
	e = bV
a:
	dK = m.G1
	if dK == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 28
	b2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = b3
	d = b9
	i = b4
	aW = b5
	aX = b6
	aY = b7
	H = b8
	goto j
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = w
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = v
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 28
	m.StepsLeft = c
	return 0
k:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	j = cg
	goto l
m:
	ci = m.G0
	aZ = ci - 32
	m.G0 = aZ
	cj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	o = cj
	z = base.B2i32(i == 0)
	f = aZ
	goto n
o:
	a0 = ck
	goto p
q:
	cl = m.G1
	if o != 0 {
		goto ap
	}
	a1 = 1
aq:
	if a1 == 0 {
		ab = o
		goto e
	}
	cm = m.G1
	a2 = 0
	if base.B2i32(cm == a2)|base.B2i32(j == a2) != 0 {
		goto ar
	}
	A = o
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
	ab = A
e:
	cq = m.G1
	if cq != 0 {
		goto au
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a3 = cr
av:
	a4 = ab
	I = a3
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	L = a4
	ai = I
	goto r
ap:
	a1 = cl
	goto aq
ar:
	m.StepsLeft = c - 1
	cn = Fn1348(m, b)
	a = m.M
	c = m.StepsLeft
	co = m.G1
	if co == 1 {
		s = i
		t = o
		u = z
		v = H
		w = 0
		goto b
	}
	A = cn
	goto as
at:
	if A != 0 {
		ab = A
		goto e
	}
	a4 = A
	I = 0
	goto aw
au:
	a3 = z
	goto av
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if a5 == ct {
		goto ay
	}
	K = a5
az:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = K + 12
	ba = *(*int32)(unsafe.Add(a, uint32(I)+24))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ba
	dU = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cC + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bc = bb + 40
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	cD = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = base.B2i32(cD == 2)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	aj = bd
	N = bc
	O = ba
	goto u
aA:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ay:
	J = b + 208
	ac = b + 216
	ad = b + 212
	a6 = 0
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = cu - ae
	if 1073741822 < a7 {
		ah = a6
		goto f
	}
	af = 1
	a8 = a7 << (uint(af) % 32)
	if uint32(a8) <= uint32(af) {
		goto aB
	}
	ag = a8
aC:
	if ae != 0 {
		goto aD
	}
	m.StepsLeft = c - 1
	cw = Fn12589(m, ag)
	a = m.M
	c = m.StepsLeft
	B = cw
aE:
	if B == 0 {
		ah = a6
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = B + (cx - cy)
	a9 = 1
	cz = *(*int32)(unsafe.Add(a, uint32(ad)))
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = B + (cz-cA)<<(uint(a9)%32)
	*(*int32)(unsafe.Add(a, uint32(J))) = B
	ah = a9
f:
	if ah == 0 {
		goto aA
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	K = cB
	goto az
aB:
	ag = af
	goto aC
aD:
	m.StepsLeft = c - 1
	cv = Fn12595(m, ae, ag)
	a = m.M
	c = m.StepsLeft
	B = cv
	goto aE
s:
	be = cE
	goto t
v:
	m.StepsLeft = c - 1
	cG = Fn1348(m, b)
	a = m.M
	c = m.StepsLeft
	bf = 1
	cH = m.G1
	if cH == bf {
		s = i
		t = aj
		u = N
		v = O
		w = bf
		goto b
	}
	P = cG
	goto w
x:
	if P != 0 {
		ak = P
		al = N
		am = O
		goto c
	}
	e = 0
	goto a
y:
	bg = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if an == bg {
		e = bg
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	p = bh
	k = an
	q = base.B2i32(bh == 13)
	goto z
A:
	bi = cK
	goto B
C:
	if i != 0 {
		bn = i
		D = p
		r = k
		goto I
	}
	if p != 15 {
		bT = p
		aU = k
		goto al
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k + 40
	cM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bj = cM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	ap = bj
	C = ao
	goto D
E:
	m.StepsLeft = c - 1
	cO = Fn1348(m, b)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		s = ap
		t = C
		u = k
		v = q
		w = 2
		goto b
	}
	aq = cO
	goto F
G:
	if aq == 0 {
		e = C
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cR = base.B2i32(Q == 0)
	if Q == 0 {
		e = C
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	bk = cR
	bl = cS
	bm = Q
	goto H
J:
	R = bn
	goto K
L:
	switch R {
	case 0:
		aT = D
		l = r
		goto d
	default:
		bD = R
		bE = D
		aJ = r
		bF = q
		goto ab
	case 3:
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r + 40
	cV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bo = cV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	as = bo
	g = ar
	goto M
N:
	m.StepsLeft = c - 1
	cX = Fn1348(m, b)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		s = as
		t = g
		u = r
		v = q
		w = 3
		goto b
	}
	at = cX
	goto O
P:
	if at == 0 {
		e = g
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if au == 0 {
		e = g
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bp
	aw = au
	S = base.B2i32(17 < uint32(bp))
	goto Q
R:
	if S == 0 {
		goto aF
	}
aG:
	br = *(*int32)(unsafe.Add(a, uint32(b)+200))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ax = base.B2i32(br != c1)
	ay = br
	goto S
aF:
	bq = int32(1) << (uint(av) % 32) & 172032
	if bq != 0 {
		bA = bq
		aH = g
		X = aw
		goto Z
	}
	goto aG
T:
	if ax == 0 {
		goto aH
	}
	W = ay
aI:
	*(*int32)(unsafe.Add(a, uint32(W))) = 21
	bw = W + 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bw
	aD = bw
	aE = W
	goto U
aH:
	T = b + 192
	U = b + 200
	az = b + 196
	bs = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	bt = c3 - aA
	if 1073741822 < bt {
		V = bs
		goto g
	}
	aB = 1
	bu = bt << (uint(aB) % 32)
	if uint32(bu) <= uint32(aB) {
		goto aJ
	}
	aC = bu
aK:
	if aA != 0 {
		goto aL
	}
	m.StepsLeft = c - 1
	c5 = Fn12589(m, aC)
	a = m.M
	c = m.StepsLeft
	E = c5
aM:
	if E == 0 {
		V = bs
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(U)))
	c7 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = E + (c6 - c7)
	bv = 1
	c8 = *(*int32)(unsafe.Add(a, uint32(az)))
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(az))) = E + (c8-c9)<<(uint(bv)%32)
	*(*int32)(unsafe.Add(a, uint32(T))) = E
	V = bv
g:
	da = base.B2i32(V == 0)
	if V == 0 {
		by = da
		aG = g
		bz = U
		goto X
	}
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	W = db
	goto aI
aJ:
	aC = aB
	goto aK
aL:
	m.StepsLeft = c - 1
	c4 = Fn12595(m, aA, aC)
	a = m.M
	c = m.StepsLeft
	E = c4
	goto aM
V:
	bx = 0
	m.StepsLeft = c - 1
	dd = Fn988(m, b, d, bx, bx)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		s = aD
		t = g
		u = aE
		v = S
		w = 4
		goto b
	}
	aF = dd
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = aG
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 21
	di = *(*int32)(unsafe.Add(a, uint32(X)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = di
	dV = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dV
	m.StepsLeft = c - 1
	aI = Fn12589(m, 1)
	a = m.M
	c = m.StepsLeft
	if aI != 0 {
		bB = 0
		*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bB)
		*(*int64)(unsafe.Add(a, uint32(d))) = 6
		bW = *(*int64)(unsafe.Add(a, uint32(f)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bW
		bC = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = bC
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = bW
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = bC
		bX = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = aH
	goto a
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aK = base.B2i32(bG != dk)
	aL = bG
	goto ad
ae:
	if aK == 0 {
		goto aN
	}
	aa = aL
	bL = aJ
aO:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 22
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aa + 4
	aQ = aa
	aR = bL
	goto af
aN:
	Y = b + 192
	Z = b + 200
	F = b + 196
	bH = 0
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	bI = dm - aM
	if 1073741822 < bI {
		aP = bH
		goto h
	}
	aN = 1
	bJ = bI << (uint(aN) % 32)
	if uint32(bJ) <= uint32(aN) {
		goto aP
	}
	aO = bJ
aQ:
	if aM != 0 {
		goto aR
	}
	m.StepsLeft = c - 1
	do = Fn12589(m, aO)
	a = m.M
	c = m.StepsLeft
	G = do
aS:
	if G == 0 {
		aP = bH
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = G + (dp - dq)
	bK = 1
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	ds = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + (dr-ds)<<(uint(bK)%32)
	*(*int32)(unsafe.Add(a, uint32(Y))) = G
	aP = bK
h:
	if aP == 0 {
		bN = Z
		bO = F
		goto ai
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = dt
	bL = F
	goto aO
aP:
	aO = aN
	goto aQ
aR:
	m.StepsLeft = c - 1
	dn = Fn12595(m, aM, aO)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto aS
ag:
	bM = 0
	m.StepsLeft = c - 1
	dv = Fn988(m, b, d, bM, bM)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		s = aK
		t = aQ
		u = aR
		v = bF
		w = 5
		goto b
	}
	aS = dv
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ak:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bP = dA - 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bP
	dB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dB - 12
	dC = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dC
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bQ
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = x
	dD = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dD
	dW = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dW
	dE = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dE
	dX = *(*int64)(unsafe.Add(a, uint32(l)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR + 40
	bS = 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dF + bS
	dG = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(dG == 2)
	e = bS
	goto a
am:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aV = dI - 12
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aV
	dJ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	dY = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	dZ = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16861524
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977643
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bU
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bU
	bV = 0
	goto an
ao:
	m.G0 = f + 32
	m.StepsLeft = c
	return e
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, eS, eT, eU, eV, eW, x, eX, eY, eZ, e0, e1, e2, e3, e4, E int32
	var F, o, cT, cU, bt, cV, t, e5, e6, e7, e8, e9, fa, fb, e, fc int32
	var fd, cW, cX, at, au, r, fe, cY, ff, bu, bv, cZ, fg, c0, T, av int32
	var G, bw, d, fh, fi, c1, fj, fk, c2, p, fl, c3, aw, bx, fm, fn int32
	var fo, c4, fp, c5, c, fq, c6, by, H, fr, ax, fs, bz, ft, fu, fv int32
	var fw, fx, c7, fy, fz, ay, c8, fA, fB, fC, fD, fE, fF, fG, c9, fH int32
	var da, I, db, fI, fJ, fK, dc, fL, fM, bA, fN, dd, fO, fP, fQ, fR int32
	var fS, fT, fU, de, fV, fW, fX, df, fY, dg, fZ, f0, az, f1, f2, f3 int32
	var f4, U, f5, aA, f6, f7, f8, f9, ga, aB, gb, gc, gd, ge, y, V int32
	var af, dh, gf, gg, gh, gi, gj, gk, gl, bB, gm, W, gn, gp, di, dj int32
	var dk, aC, aD, gq, bC, dl, gr, dm, gs, gt, gu, dn, gv, do, aE, aF int32
	var gw, gx, bD, gy, dp, gz, gA, dq, dr, ds, dt, gB, gC, gD, gE, gF int32
	var gG, aG, gH, gI, gJ, du, gK, X, gL, bE, aH, gM, gN, dv, dw, dx int32
	var u, bF, aI, gO, aJ, gP, gQ, gR, gS, gT, aK, gU, gV, gW, gX, z int32
	var Y, ag, dy, gY, gZ, g0, g1, g2, g3, g4, bG, g5, Z, g6, g7, dz int32
	var dA, dB, aL, aM, g8, bH, dC, g9, dD, ha, hb, hc, dE, hd, dF, aN int32
	var aO, he, hf, bI, hg, dG, hh, hi, dH, dI, dJ, dK, hj, hk, hl, hm int32
	var hn, ho, aP, hp, hq, hr, dL, hs, q, ht, dM, aQ, hu, hv, dN, aa int32
	var s, hw, ab, hx, dO, hy, bJ, hz, hA, hB, hC, hD, bK, hE, hF, hG int32
	var aR, bL, dP, hH, hI, hJ, hK, hL, hM, hN, dQ, hO, hP, bM, hQ, dR int32
	var dS, hR, hS, dT, hT, hU, hV, hW, hX, hY, hZ, bN, h0, h1, h2, dU int32
	var h3, bO, h4, ah, h5, h6, h7, bP, h8, ac, A, h9, bQ, bR, bS, aS int32
	var ia, ib, dV, ic, bT, id, bU, ai, J, K, L, ad, ie, dW, ig, aT int32
	var ih, ii, ij, ik, il, aU, im, in, io, ip, aV, bV, bW, dX, iq, ir int32
	var is, it, iu, iv, iw, dY, ix, iy, iz, bX, bY, iA, dZ, iB, iC, d0 int32
	var iD, iE, iF, iG, iH, iI, iJ, aW, iK, iL, iM, d1, iN, bZ, iO, aX int32
	var iP, iQ, iR, b0, iS, v, aj, B, ak, d2, iT, b1, d3, aY, w, iU int32
	var iV, iW, d4, iX, iY, aZ, iZ, i0, i1, i2, i3, i4, d5, i5, i6, al int32
	var am, i7, i8, i9, ja, jb, jc, jd, b2, je, d6, jf, d7, d8, jg, jh int32
	var d9, ji, b3, jj, jk, b4, jl, jm, ea, jn, jo, eb, ec, ed, jp, jq int32
	var jr, js, jt, ju, ee, jv, jw, jx, jy, jz, ef, jA, jB, an, eg, eh int32
	var jC, ei, a0, jD, ao, ej, ek, el, C, N, O, P, Q, R, jE, ap int32
	var a1, a2, a3, a4, a5, a6, jF, em, jG, jH, jI, jJ, jK, b5, jL, jM int32
	var jN, a7, b6, b7, jO, jP, jQ, jR, jS, jT, jU, b8, jV, en, jW, jX int32
	var b9, jY, eo, jZ, j0, ep, eq, j1, j2, j3, j4, j5, j6, ca, j7, j8 int32
	var j9, ka, kb, cb, cc, cd, ce, cf, cg, ch, kc, kd, a8, ke, kf, kg int32
	var er, ci, cj, ck, cl, cm, cn, kh, ki, a9, kj, kk, kl, es, co, cp int32
	var cq, cr, cs, ct, km, kn, ba, ko, kp, kq, et, cu, cv, cw, cx, cy int32
	var cz, kr, ks, bb, kt, ku, kv, cA, bc, bd, be, bf, bg, bh, kw, kx int32
	var bi, ky, kz, kA, eu, bj, bk, bl, bm, aq, bn, kB, bo, kC, bp, kD int32
	var kE, kF, kG, kH, ar, kI, kJ, kK, kL, kM, cB, bq, ev, cC, ew, kN int32
	var kO, kP, kQ, kR, kS, kT, cD, kU, ex, cE, cF, cG, kV, ey, kW, kX int32
	var ae, kY, ez, kZ, k0, eA, cH, k1, eB, k2, k3, eC, eD, eE, k4, k5 int32
	var k6, k7, k8, k9, as, la, lb, lc, eF, ld, br, le, lf, lg, lh, li int32
	var lj, eG, lk, ll, bs, cI, lm, ln, lo, lp, lq, lr, ls, cJ, lt, eH int32
	var lu, lv, cK, lw, eI, lx, ly, eJ, eK, lz, lA, lB, lC, lD, lE, eL int32
	var lF, lG, lH, lI, lJ, cL, cM, cN, cO, cP, cQ, cR, lK, eM, lL, lM int32
	var lN, lO, lP, lQ, lR, eN, lS, lT, lU, lV, lW, lX, lY, eO, lZ, l3 int32
	var cS, l4, eP, eQ, l5, l6, l7, l8, l9, ma, mb, eR, mc, md, me, mf int32
	var mg, mh, mi, f, g, h, i, j, k, l, n, mj, mk, ml, mm, mn int32
	var mo, D, mp, mq, mr int32
	_ = jm
	S = 0
	eS = m.G1
	if eS == 2 {
		goto v
	}
	E = l0
	F = l1
	o = l2
	cT = S
	cU = S
	bt = S
	cV = S
	t = S
w:
	e5 = m.G1
	if e5 == 2 {
		goto x
	}
	e = S
y:
	fc = m.G1
	if fc == 0 {
		goto z
	}
	at = cT
	au = cU
	r = cV
A:
	fe = m.G1
	if fe == 0 {
		goto B
	}
	T = E
	av = F
	G = at
	bw = au
	d = bt
C:
	fh = m.G1
	if fh|av == 0 {
		p = T >> 1
		goto D
	}
	fi = m.G1
	c1 = 0
	if base.B2i32(fi == c1)|base.B2i32(e == c1) != 0 {
		goto E
	}
	c2 = av
F:
	p = c2
D:
	fl = m.G1
	if fl == 0 {
		goto G
	}
	aw = T
	bx = bw
H:
	fm = m.G1
	if fm|aw != 0 {
		goto I
	}
	c = d >> 1
J:
	fq = m.G1
	if fq == 0 {
		goto K
	}
	by = aw
	H = G
L:
	fr = m.G1
	if fr == 0 {
		goto M
	}
	ax = by
N:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	dg = ax
P:
	fZ = m.G1
	if fZ == 0 {
		goto Q
	}
	az = dg
R:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	f3 = m.G1
	if f3 == 0 {
		goto U
	}
	U = az
V:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	X = H
X:
	gL = m.G1
	if gL == 0 {
		goto Y
	}
	dv = U
	dw = X
	dx = t
Z:
	u = dv
	bF = dw
	aI = dx
aa:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	q = bF
ac:
	ht = m.G1
	if ht == 0 {
		goto ad
	}
	aa = o
	s = aI
ae:
	hw = m.G1
	if hw == 0 {
		goto af
	}
	ab = p
ag:
	hx = m.G1
	if ab != 0 {
		goto ah
	}
	dO = 1
ai:
	if dO != 0 {
		goto aj
	}
	ah = u
ak:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
	bP = ab
am:
	h8 = m.G1
	if h8 == 0 {
		C = ah
		N = bP
		O = aa
		P = q
		Q = d
		R = s
		goto b
	}
	ac = ah
	A = bP
an:
	h9 = m.G1
	if h9 == 0 {
		goto ao
	}
	bS = aa
	aS = d
ap:
	ia = m.G1
	if ia == 0 {
		goto aq
	}
	ai = ac
	J = A
	K = bS
	L = q
	ad = aS
ar:
	ie = m.G1
	if J != 0 {
		goto as
	}
	dW = 1
at:
	if dW != 0 {
		goto au
	}
	aX = ai
av:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
	b0 = aX
ax:
	iS = m.G1
	if iS == 0 {
		C = b0
		N = J
		O = K
		P = L
		Q = ad
		R = s
		goto b
	}
	v = b0
	aj = J
	B = K
	ak = L
	d2 = ad
ay:
	iT = m.G1
	if iT == 0 {
		goto az
	}
	aY = d2
	w = s
aA:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
	d4 = aj
aC:
	iX = m.G1
	if iX == 0 {
		goto aD
	}
	aZ = d4
aE:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(e == 11) != 0 {
		goto aF
	}
aG:
	jz = m.G1
	if jz == 0 {
		goto aH
	}
	ej = aZ
	ek = ak
	el = aY
aI:
	C = v
	N = ej
	O = B
	P = ek
	Q = el
	R = w
b:
	jE = m.G1
	if jE == 0 {
		goto aJ
	}
	ap = C
	a1 = N
	a2 = O
	a3 = P
	a4 = c
	a5 = Q
	a6 = R
f:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(e == 12) != 0 {
		goto aK
	}
aL:
	kb = m.G1
	if kb == 0 {
		goto aM
	}
	cb = ap
	cc = a1
	cd = a2
	ce = a3
	cf = a4
	cg = a5
	ch = a6
aN:
	kc = m.G1
	if kc == 0 {
		goto aO
	}
	a8 = cb
aP:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
aR:
	kg = m.G1
	if kg == 0 {
		goto aS
	}
	er = a8
	ci = cc
	cj = cd
	ck = ce
	cl = cf
	cm = cg
	cn = ch
aT:
	kh = m.G1
	if kh == 0 {
		goto aU
	}
	a9 = er
aV:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(e == 14) != 0 {
		goto aW
	}
aX:
	kl = m.G1
	if kl == 0 {
		goto aY
	}
	es = a9
	co = ci
	cp = cj
	cq = ck
	cr = cl
	cs = cm
	ct = cn
aZ:
	km = m.G1
	if km == 0 {
		goto a0
	}
	ba = es
a1:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
a3:
	kq = m.G1
	if kq == 0 {
		goto a4
	}
	et = ba
	cu = co
	cv = cp
	cw = cq
	cx = cr
	cy = cs
	cz = ct
a5:
	kr = m.G1
	if kr == 0 {
		goto a6
	}
	bb = et
a7:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(e == 16) != 0 {
		goto a8
	}
a9:
	kv = m.G1
	if kv == 0 {
		goto ba
	}
	cA = bb
	bc = cu
	bd = cv
	be = cw
	bf = cx
	bg = cy
	bh = cz
g:
	kw = m.G1
	if kw == 0 {
		goto bb
	}
	bi = cA
bc:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(e == 17) != 0 {
		goto bd
	}
be:
	kA = m.G1
	if kA == 0 {
		goto bf
	}
	eu = bi
	bj = bc
	bk = bd
	bl = be
	bm = bf
	aq = bg
	bn = bh
bg:
	kB = m.G1
	if kB == 0 {
		goto bh
	}
	bo = eu
bi:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(e == 18) != 0 {
		goto bj
	}
	br = bo
bk:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(e == 19) != 0 {
		goto bl
	}
bm:
	lJ = m.G1
	if lJ == 0 {
		goto bn
	}
	cL = br
	cM = bj
	cN = bk
	cO = bl
	cP = bm
	cQ = aq
	cR = bn
h:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(e == 20) != 0 {
		goto bo
	}
bp:
	mi = m.G1
	if mi == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 32
	eW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(x)))
	eY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	E = eX
	F = e4
	o = eY
	cT = eZ
	cU = e0
	bt = e1
	cV = e2
	t = e3
	goto w
a:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = n
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 32
	m.StepsLeft = b
	return 0
x:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	e = fb
	goto y
z:
	fd = m.G0
	cW = fd - 32
	m.G0 = cW
	cX = 2
	at = cX
	au = base.B2i32(E < cX)
	r = cW
	goto A
B:
	if au != 0 {
		ap = E
		a1 = F
		a2 = o
		a3 = at
		a4 = au
		a5 = bt
		a6 = t
		goto f
	}
	cY = base.B2i32(E == 2)
	if cY == 0 {
		goto br
	}
	bu = at
	bv = 1
bs:
	cZ = base.B2i32(bv == 0)
	if bv == 0 {
		ap = E
		a1 = F
		a2 = o
		a3 = bu
		a4 = cZ
		a5 = cY
		a6 = t
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(F)))
	T = c0
	av = base.B2i32(c0&1 == 0)
	G = bu
	bw = cZ
	d = fg
	goto C
br:
	ff = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bu = ff
	bv = base.B2i32(E == 3)
	goto bs
E:
	m.StepsLeft = b - 1
	fj = Fn7322(m, T)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		f = T
		g = av
		h = o
		i = G
		j = bw
		k = d
		l = t
		n = 0
		goto a
	}
	c2 = fj
	goto F
G:
	c3 = base.B2i32(p < 0)
	if p < 0 {
		cb = T
		cc = p
		cd = o
		ce = G
		cf = c3
		cg = d
		ch = t
		goto aN
	}
	aw = base.B2i32(d&1 == 0)
	bx = c3
	goto H
I:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(e == 1) != 0 {
		goto bt
	}
	c5 = bx
bu:
	c = c5
	goto J
bt:
	m.StepsLeft = b - 1
	fo = Fn7322(m, d)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	fp = m.G1
	if fp == c4 {
		f = aw
		g = p
		h = o
		i = G
		j = bx
		k = d
		l = t
		n = c4
		goto a
	}
	c5 = fo
	goto bu
K:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = G
	c6 = 2
	by = c6
	H = base.B2i32(G == c6)
	goto L
M:
	if H != 0 {
		u = by
		bF = H
		aI = t
		goto aa
	}
	ax = r + 28
	goto N
O:
	bz = 0
	ft = m.G1
	if ft == 2 {
		goto bv
	}
	ay = ax
	c8 = bz
bw:
	fA = m.G1
	if fA == 2 {
		goto bx
	}
	c9 = bz
by:
	fH = m.G1
	if fH == 0 {
		goto bz
	}
	I = c8
	db = bz
bA:
	fI = m.G1
	if fI == 0 {
		goto bB
	}
bC:
	fK = m.G1
	dc = 0
	if base.B2i32(fK == dc)|base.B2i32(c9 == dc) != 0 {
		goto bD
	}
	bA = I
bE:
	fN = m.G1
	if fN == 0 {
		goto bF
	}
bG:
	dd = bA
bH:
	fO = m.G1
	if fO == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fY = m.G1
	if fY == 1 {
		f = ax
		g = p
		h = o
		i = H
		j = c
		k = d
		l = t
		n = 2
		goto a
	}
	dg = df
	goto P
bv:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 8
	fx = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(c7)))
	fz = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	ay = fy
	c8 = fz
	goto bw
bJ:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ay
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = I
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	df = 0
	goto i
bx:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	c9 = fG
	goto by
bz:
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = da
	db = base.B2i32(da == 0)
	goto bA
bB:
	if db != 0 {
		goto j
	}
	if I&3 != 0 {
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if fJ&31 == 5 {
		dd = I
		goto bH
	}
j:
	goto bC
bD:
	m.StepsLeft = b - 1
	fL = Fn7537(m, I, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bJ
	}
	bA = fL
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA
	goto bG
bI:
	df = dd
	goto i
Q:
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	az = f0
	goto R
S:
	m.StepsLeft = b - 1
	Fn9432(m, az)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		f = az
		g = p
		h = o
		i = H
		j = c
		k = d
		l = t
		n = 3
		goto a
	}
	goto T
U:
	f4 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	U = f4
	goto V
W:
	aA = 0
	f6 = m.G1
	if f6 == 2 {
		goto bK
	}
	y = o
	V = 17353756
	af = aA
	dh = aA
bL:
	gf = m.G1
	if gf == 2 {
		goto bM
	}
	bB = aA
bN:
	gm = m.G1
	if gm != 0 {
		goto bO
	}
	W = base.B2i32(y == 0)
bP:
	gn = m.G1
	if gn == 0 {
		goto bQ
	}
	dk = aA
	aC = af
	aD = W
bR:
	gq = m.G1
	if gq == 0 {
		goto bS
	}
bT:
	gr = m.G1
	dm = 0
	if base.B2i32(gr == dm)|base.B2i32(bB == dm) != 0 {
		goto bU
	}
bV:
	gt = m.G1
	if gt == 0 {
		goto bW
	}
bX:
	gu = m.G1
	if gu == 0 {
		goto bY
	}
	aE = aC
	aF = aD
c:
	gw = m.G1
	if gw == 0 {
		goto bZ
	}
	bD = V
b0:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(bB == 1) != 0 {
		goto b1
	}
b2:
	gA = m.G1
	if gA == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gK = m.G1
	if gK == 1 {
		f = U
		g = p
		h = o
		i = H
		j = c
		k = d
		l = t
		n = 4
		goto a
	}
	X = du
	goto X
bK:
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
	y = gb
	V = gc
	af = ge
	dh = gd
	goto bL
l:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = dt
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = y
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = dr
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 16
	du = 0
	goto k
bM:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bB = gl
	goto bN
bO:
	W = dh
	goto bP
bQ:
	if W != 0 {
		aE = af
		aF = W
		goto c
	}
	if y&3 != 0 {
		aE = af
		aF = W
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(y)))
	if gp&31 != 12 {
		aE = af
		aF = W
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(y+16)))
	dj = di & -2
	dk = dj
	aC = di
	aD = dj
	goto bR
bS:
	bC = dk
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == bC {
		goto bX
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bC+52)))
	if dl != 0 {
		bC = dl
		goto b4
	}
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn4999(m, aD, V)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		dq = V
		dr = aC
		ds = aD
		dt = 0
		goto l
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	dn = y + 20
	if aC&1 != 0 {
		goto b5
	}
	gv = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = gv
b6:
	du = do
	goto k
b5:
	do = dn
	goto b6
bZ:
	gx = *(*int32)(unsafe.Add(a, uint32(V)))
	bD = gx
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn5000(m, y, bD)
	a = m.M
	b = m.StepsLeft
	dp = 1
	gz = m.G1
	if gz == dp {
		dq = bD
		dr = aE
		ds = aF
		dt = dp
		goto l
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bE = base.B2i32(X == 0)
	if X == 0 {
		er = U
		ci = p
		cj = o
		ck = X
		cl = c
		cm = d
		cn = bE
		goto aT
	}
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	gM = base.B2i32(aH == U)
	if aH == U {
		es = gM
		co = p
		cp = o
		cq = aH
		cr = c
		cs = d
		ct = bE
		goto aZ
	}
	gN = *(*int32)(unsafe.Add(a, uint32(r)+28))
	dv = gN
	dw = aH
	dx = bE
	goto Z
ab:
	aJ = 0
	gP = m.G1
	if gP == 2 {
		goto b7
	}
	z = o
	Y = 17353756
	ag = aJ
	dy = aJ
b8:
	gY = m.G1
	if gY == 2 {
		goto b9
	}
	bG = aJ
ca:
	g5 = m.G1
	if g5 != 0 {
		goto cb
	}
	Z = base.B2i32(z == 0)
cc:
	g6 = m.G1
	if g6 == 0 {
		goto cd
	}
	dB = aJ
	aL = ag
	aM = Z
ce:
	g8 = m.G1
	if g8 == 0 {
		goto cf
	}
cg:
	g9 = m.G1
	dD = 0
	if base.B2i32(g9 == dD)|base.B2i32(bG == dD) != 0 {
		goto ch
	}
ci:
	hb = m.G1
	if hb == 0 {
		goto cj
	}
ck:
	hc = m.G1
	if hc == 0 {
		goto cl
	}
	aN = aL
	aO = aM
d:
	he = m.G1
	if he == 0 {
		goto cm
	}
	bI = Y
cn:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(bG == 1) != 0 {
		goto co
	}
cp:
	hi = m.G1
	if hi == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hs = m.G1
	if hs == 1 {
		f = u
		g = p
		h = o
		i = bF
		j = c
		k = d
		l = aI
		n = 5
		goto a
	}
	q = dL
	goto ac
b7:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 16
	gT = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(aK)))
	gV = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	z = gU
	Y = gV
	ag = gX
	dy = gW
	goto b8
n:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = dK
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = z
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dI
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 16
	dL = 0
	goto m
b9:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	bG = g4
	goto ca
cb:
	Z = dy
	goto cc
cd:
	if Z != 0 {
		aN = ag
		aO = Z
		goto d
	}
	if z&3 != 0 {
		aN = ag
		aO = Z
		goto d
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if g7&31 != 12 {
		aN = ag
		aO = Z
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dA = dz & -2
	dB = dA
	aL = dz
	aM = dA
	goto ce
cf:
	bH = dB
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == bH {
		goto ck
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bH+52)))
	if dC != 0 {
		bH = dC
		goto cr
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn4999(m, aM, Y)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		dH = Y
		dI = aL
		dJ = aM
		dK = 0
		goto n
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	dE = z + 20
	if aL&1 != 0 {
		goto cs
	}
	hd = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = hd
ct:
	dL = dF
	goto m
cs:
	dF = dE
	goto ct
cm:
	hf = *(*int32)(unsafe.Add(a, uint32(Y)))
	bI = hf
	goto cn
co:
	m.StepsLeft = b - 1
	Fn5000(m, z, bI)
	a = m.M
	b = m.StepsLeft
	dG = 1
	hh = m.G1
	if hh == dG {
		dH = bI
		dI = aN
		dJ = aO
		dK = dG
		goto n
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if q == 0 {
		et = u
		cu = p
		cv = o
		cw = q
		cx = c
		cy = d
		cz = aI
		goto a5
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	aQ = base.B2i32(dM&1 == 0)
	if dM&1 == 0 {
		cA = u
		bc = p
		bd = o
		be = q
		bf = c
		bg = d
		bh = aQ
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(o)+20))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+16)))
	if hv&1 == 0 {
		cA = u
		bc = p
		bd = o
		be = q
		bf = c
		bg = d
		bh = aQ
		goto g
	}
	dN = base.B2i32(c < 0)
	if c < 0 {
		eu = u
		bj = p
		bk = dN
		bl = q
		bm = c
		aq = d
		bn = aQ
		goto bg
	}
	aa = dN
	s = aQ
	goto ae
af:
	if p != 0 {
		ac = u
		A = p
		goto an
	}
	ab = base.B2i32(u != 2)
	goto ag
ah:
	dO = hx
	goto ai
aj:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(e == 6) != 0 {
		goto cu
	}
	bO = u
cv:
	h4 = m.G1
	if h4 == 0 {
		C = bO
		N = ab
		O = aa
		P = q
		Q = d
		R = s
		goto b
	}
	ah = bO
	goto ak
cu:
	bJ = 0
	hz = m.G1
	if hz == 2 {
		goto cw
	}
	aR = 17014558
	bL = bJ
	dP = bJ
cx:
	hH = m.G1
	if hH == 2 {
		goto cy
	}
	dQ = bJ
cz:
	hO = m.G1
	if hO == 0 {
		goto cA
	}
	bM = dP
cB:
	hQ = m.G1
	dR = 0
	if base.B2i32(hQ == dR)|base.B2i32(dQ == dR) != 0 {
		goto cC
	}
	dT = aR
cD:
	hT = m.G1
	if hT == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h3 = m.G1
	if h3 == 1 {
		f = u
		g = ab
		h = aa
		i = q
		j = c
		k = d
		l = s
		n = 6
		goto a
	}
	bO = dU
	goto cv
cw:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 12
	hD = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(bK)))
	hF = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	aR = hE
	bL = hF
	dP = hG
	goto cx
cF:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = dS
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aR
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	dU = 0
	goto o
cy:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dQ = hN
	goto cz
cA:
	hP = *(*int32)(unsafe.Add(a, _consts[4]))
	bM = hP
	goto cB
cC:
	dS = 0
	m.StepsLeft = b - 1
	hR = Fn9419(m, bM, aR, bL, dS)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cF
	}
	dT = hR
	goto cD
cE:
	dU = dT
	goto o
al:
	m.StepsLeft = b - 1
	h6 = Fn9391(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		f = ah
		g = ab
		h = aa
		i = q
		j = c
		k = d
		l = s
		n = 7
		goto a
	}
	bP = h6
	goto am
ao:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if bQ == 2 {
		cL = ac
		cM = A
		cN = bQ
		cO = q
		cP = c
		cQ = d
		cR = s
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if bR <= c {
		cL = ac
		cM = A
		cN = bR
		cO = q
		cP = c
		cQ = d
		cR = s
		goto h
	}
	bS = bR
	aS = base.B2i32(ac != 2)
	goto ap
aq:
	if aS != 0 {
		v = ac
		aj = A
		B = bS
		ak = q
		d2 = aS
		goto ay
	}
	ib = *(*int32)(unsafe.Add(a, _consts[5]))
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	ic = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	bT = ic - c
	id = base.B2i32(A < bT)
	if A < bT {
		goto cG
	}
	bU = bT
cH:
	ai = ib
	J = base.B2i32(0 < bU)
	K = bU
	L = dV
	ad = id
	goto ar
cG:
	bU = A
	goto cH
as:
	dW = ie
	goto at
au:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 8) != 0 {
		goto cI
	}
	bZ = ai
cJ:
	iO = m.G1
	if iO == 0 {
		C = bZ
		N = J
		O = K
		P = L
		Q = ad
		R = s
		goto b
	}
	aX = bZ
	goto av
cI:
	aT = 0
	ih = m.G1
	if ih == 2 {
		goto cK
	}
	aV = aT
	bV = aT
	bW = ai
	dX = aT
cL:
	iq = m.G1
	if iq == 2 {
		goto cM
	}
	dY = aT
cN:
	ix = m.G1
	if ix == 0 {
		goto cO
	}
	bX = bW
	bY = dX
cP:
	iA = m.G1
	dZ = 0
	if base.B2i32(iA == dZ)|base.B2i32(dY == dZ) != 0 {
		goto cQ
	}
	d0 = aV
cR:
	iD = m.G1
	if iD == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iN = m.G1
	if iN == 1 {
		f = ai
		g = J
		h = K
		i = L
		j = c
		k = ad
		l = s
		n = 8
		goto a
	}
	bZ = d1
	goto cJ
cK:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 16
	il = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(aU)))
	in = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	io = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = im
	bV = in
	bW = io
	dX = ip
	goto cL
cT:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bY
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 16
	d1 = 0
	goto p
cM:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	dY = iw
	goto cN
cO:
	iy = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	iz = Fn4480(m, bW)
	a = m.M
	b = m.StepsLeft
	bX = iz
	bY = iy
	goto cP
cQ:
	m.StepsLeft = b - 1
	iB = Fn9419(m, bY, aV, bV, bX)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cT
	}
	d0 = iB
	goto cR
cS:
	d1 = d0
	goto p
aw:
	m.StepsLeft = b - 1
	iQ = Fn1459(m, L, c, K, aX)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		f = aX
		g = J
		h = K
		i = L
		j = c
		k = ad
		l = s
		n = 9
		goto a
	}
	b0 = iQ
	goto ax
az:
	b1 = B - c
	if aj < b1 {
		goto cU
	}
	d3 = b1
cV:
	aY = b1
	w = d3
	goto aA
cU:
	d3 = aj
	goto cV
aB:
	m.StepsLeft = b - 1
	iV = Fn9391(m, v, w)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		f = v
		g = aj
		h = B
		i = ak
		j = c
		k = aY
		l = w
		n = 10
		goto a
	}
	d4 = iV
	goto aC
aD:
	iY = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = iY
	goto aE
aF:
	i0 = m.G1
	if i0 == 2 {
		goto cW
	}
	al = v
	am = aZ
cX:
	i7 = m.G1
	if i7 == 2 {
		goto cY
	}
	b2 = 0
cZ:
	je = m.G1
	if am != 0 {
		goto c0
	}
	d6 = 1
c1:
	if d6 != 0 {
		goto c2
	}
	b3 = al
c3:
	jj = m.G1
	if jj == 0 {
		goto c4
	}
	b4 = am
c5:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(b2 == 1) != 0 {
		goto c6
	}
c7:
	jo = m.G1
	if jo == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jy = m.G1
	if jy == 1 {
		f = v
		g = aZ
		h = B
		i = ak
		j = c
		k = aY
		l = w
		n = 11
		goto a
	}
	goto aG
cW:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 8
	i4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(d5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	al = i5
	am = i6
	goto cX
q:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = ed
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eb
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = ec
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 8
	goto e
cY:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	b2 = jd
	goto cZ
c0:
	d6 = je
	goto c1
c2:
	jf = m.G1
	d7 = 0
	if base.B2i32(jf == d7)|base.B2i32(b2 == d7) != 0 {
		goto c8
	}
	d9 = al
c9:
	ji = m.G1
	if ji == 0 {
		goto e
	}
	b3 = d9
	goto c3
c8:
	d8 = 0
	m.StepsLeft = b - 1
	jg = Fn4516(m, al, d8)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		eb = al
		ec = am
		ed = d8
		goto q
	}
	d9 = jg
	goto c9
c4:
	jk = *(*int32)(unsafe.Add(a, uint32(am+68)))
	b4 = jk & 16777215
	goto c5
c6:
	m.StepsLeft = b - 1
	jm = Fn4516(m, b3, b4)
	a = m.M
	b = m.StepsLeft
	ea = 1
	jn = m.G1
	if jn == ea {
		eb = b3
		ec = b4
		ed = ea
		goto q
	}
	goto c7
aH:
	ef = v + 16
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if jA&32 != 0 {
		goto da
	}
	an = ef
db:
	eg = *(*int32)(unsafe.Add(a, uint32(ak)))
	eh = eg + 16
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+1)))
	ei = 0
	a0 = base.B2i32(jC&32 == ei)
	if a0 == ei {
		goto dc
	}
	ao = eh
dd:
	if B == c {
		C = v
		N = an
		O = B
		P = ao
		Q = a0
		R = w
		goto b
	}
	if w == 0 {
		C = v
		N = an
		O = B
		P = ao
		Q = a0
		R = w
		goto b
	}
	base.MemoryCopy(m, an, ao+c, w)
	ej = an
	ek = ao
	el = a0
	goto aI
da:
	jB = *(*int32)(unsafe.Add(a, uint32(ef)))
	an = jB
	goto db
dc:
	jD = *(*int32)(unsafe.Add(a, uint32(eh)))
	ao = jD
	goto dd
aJ:
	m.G0 = r + 32
	m.StepsLeft = b
	return C
aK:
	em = 2
	jG = m.G1
	if jG == em {
		goto de
	}
	a7 = ap
	b6 = em
	b7 = 3
df:
	jO = m.G1
	if jO == 2 {
		goto dg
	}
	b8 = 0
dh:
	jV = m.G1
	en = 0
	if base.B2i32(jV == en)|base.B2i32(b8 == en) != 0 {
		goto di
	}
	b9 = a7
dj:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(b8 == 1) != 0 {
		goto dk
	}
dl:
	j0 = m.G1
	if j0 == 0 {
		goto dm
	}
dn:
	ka = m.G1
	if ka == 1 {
		f = ap
		g = a1
		h = a2
		i = a3
		j = a4
		k = a5
		l = a6
		n = 12
		goto a
	}
	goto aL
de:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 12
	jK = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(b5)))
	jM = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	a7 = jL
	b6 = jM
	b7 = jN
	goto df
r:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = eq
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ep
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b7
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 12
	goto dn
dg:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	b8 = jU
	goto dh
di:
	m.StepsLeft = b - 1
	jW = Fn10703(m, a7, b6, b7)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		ep = a7
		eq = 0
		goto r
	}
	b9 = jW
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn5130(m, b9)
	a = m.M
	b = m.StepsLeft
	eo = 1
	jZ = m.G1
	if jZ == eo {
		ep = b9
		eq = eo
		goto r
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	kd = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = kd
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4959(m, a8, 16998085, r)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		f = a8
		g = cc
		h = cd
		i = ce
		j = cf
		k = cg
		l = ch
		n = 13
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ki = *(*int32)(unsafe.Add(a, _consts[7]))
	a9 = ki
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4959(m, a9, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		f = a9
		g = ci
		h = cj
		i = ck
		j = cl
		k = cm
		l = cn
		n = 14
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	kn = *(*int32)(unsafe.Add(a, _consts[6]))
	ba = kn
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4959(m, ba, 16860572, 0)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		f = ba
		g = co
		h = cp
		i = cq
		j = cr
		k = cs
		l = ct
		n = 15
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ks = *(*int32)(unsafe.Add(a, _consts[7]))
	bb = ks
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4959(m, bb, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		f = bb
		g = cu
		h = cv
		i = cw
		j = cx
		k = cy
		l = cz
		n = 16
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	kx = *(*int32)(unsafe.Add(a, _consts[7]))
	bi = kx
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4959(m, bi, 16862960, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		f = bi
		g = bc
		h = bd
		i = be
		j = bf
		k = bg
		l = bh
		n = 17
		goto a
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aq
	bo = r + 16
	goto bi
bj:
	bp = 0
	kD = m.G1
	if kD == 2 {
		goto do
	}
	cB = 16997140
	bq = bo
	ev = bp
	cC = bp
	ew = bp
dp:
	kN = m.G1
	if kN == 2 {
		goto dq
	}
	cD = bp
dr:
	kU = m.G1
	if kU == 0 {
		goto ds
	}
	cF = ev
	cG = ew
dt:
	kV = m.G1
	ey = 0
	if base.B2i32(kV == ey)|base.B2i32(cD == ey) != 0 {
		goto du
	}
	ae = cF
dv:
	kY = m.G1
	if kY == 0 {
		goto dw
	}
	cH = cC
dx:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(cD == 1) != 0 {
		goto dy
	}
dz:
	k3 = m.G1
	if k3 == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ld = m.G1
	if ld == 1 {
		f = bo
		g = bj
		h = bk
		i = bl
		j = bm
		k = aq
		l = bn
		n = 18
		goto a
	}
	br = eF
	goto bk
do:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 20
	kH = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(ar)))
	kJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	kM = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cB = kI
	bq = kM
	ev = kJ
	cC = kK
	ew = kL
	goto dp
t:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = eE
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cB
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = cG
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 20
	eF = 0
	goto s
dq:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	cD = kT
	goto dr
ds:
	ex = m.G0
	cE = ex - 16
	m.G0 = cE
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = bq
	cF = ex
	cG = cE
	goto dt
du:
	m.StepsLeft = b - 1
	kW = Fn9426(m, 120)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		eC = cF
		eD = cC
		eE = 0
		goto t
	}
	ae = kW
	goto dv
dw:
	ez = ae + 16
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if kZ&32 != 0 {
		goto dB
	}
	eA = ez
dC:
	cH = eA
	goto dx
dB:
	k0 = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = k0
	goto dC
dy:
	m.StepsLeft = b - 1
	Fn9277(m, ae, cH, cB, bq)
	a = m.M
	b = m.StepsLeft
	eB = 1
	k2 = m.G1
	if k2 == eB {
		eC = ae
		eD = cH
		eE = eB
		goto t
	}
	goto dz
dA:
	m.G0 = cG + 16
	eF = ae
	goto s
bl:
	lf = m.G1
	if lf == 2 {
		goto dD
	}
	bs = 28
	cI = br
dE:
	lm = m.G1
	if lm == 2 {
		goto dF
	}
	cJ = 0
dG:
	lt = m.G1
	eH = 0
	if base.B2i32(lt == eH)|base.B2i32(cJ == eH) != 0 {
		goto dH
	}
	cK = bs
dI:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(cJ == 1) != 0 {
		goto dJ
	}
dK:
	ly = m.G1
	if ly == 0 {
		goto dL
	}
dM:
	lI = m.G1
	if lI == 1 {
		f = br
		g = bj
		h = bk
		i = bl
		j = bm
		k = aq
		l = bn
		n = 19
		goto a
	}
	goto bm
dD:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 8
	lj = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(eG)))
	ll = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	bs = lk
	cI = ll
	goto dE
u:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = eK
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eJ
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = cI
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 8
	goto dM
dF:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	cJ = ls
	goto dG
dH:
	m.StepsLeft = b - 1
	lu = Fn5087(m, bs, cI)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		eJ = bs
		eK = 0
		goto u
	}
	cK = lu
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn5130(m, cK)
	a = m.M
	b = m.StepsLeft
	eI = 1
	lx = m.G1
	if lx == eI {
		eJ = cK
		eK = eI
		goto u
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	eM = 0
	lL = m.G1
	if lL == 2 {
		goto dN
	}
	eN = eM
dO:
	lS = m.G1
	if lS == 2 {
		goto dP
	}
	eO = eM
dQ:
	lZ = m.G1
	if lZ == 0 {
		goto dR
	}
	cS = eN
dS:
	l4 = m.G1
	eP = 0
	if base.B2i32(l4 == eP)|base.B2i32(eO == eP) != 0 {
		goto dT
	}
dU:
	l6 = m.G1
	if l6 == 0 {
		goto dV
	}
dW:
	mh = m.G1
	if mh == 1 {
		f = cL
		g = cM
		h = cN
		i = cO
		j = cP
		k = cQ
		l = cR
		n = 20
		goto a
	}
	goto bp
dN:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	eN = lR
	goto dO
dX:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = eQ
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	eR = 4
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + eR
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = cS
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + eR
	goto dW
dP:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	eO = lY
	goto dQ
dR:
	l3 = *(*int32)(unsafe.Add(a, _consts[8]))
	cS = l3
	goto dS
dT:
	eQ = 0
	m.StepsLeft = b - 1
	Fn4959(m, cS, 16903252, eQ)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		goto dX
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var i, z, a5, a6, H, X, Y, Z, a7, I, a8, J, aa, ab, a9, ba int32
	var K, ac, ad, ae, bb, bc, af, s, p, t, L, ag, ah, q, ai, aj int32
	var ak, al, am, bd, A, u, e, be, v, bf, w, bg, x, y, bh, an int32
	var bi, B, bj, bk, bl, bm, ao, bn, C, bo, bp, bq, br, ap, bs, D int32
	var bt, bu, bv, bw, aq, bx, E, by, bz, bA, bB, ar, as, at, au, r int32
	var av, aw, ax, ay, bC, bD, bE, bF, bG, az, b, c, d, bH, aA, bI int32
	var aB, bJ, aC, bK, aD, bL, aE, bM, aF, bN, aG, bO, aH, bP, aI, bQ int32
	var aJ, bR, aK, bS, aL, bT, aM, bU, aN, bV, aO, bW, aP, bX, aQ, bY int32
	var aR, bZ, aS, b0, N, O, F, P, f, aT, b1, k, j, b2, g, aU int32
	var b3, b4, aV, b5, b6, aW, b7, b8, aX, b9, ca, aY, cb, cc, aZ, cd int32
	var ce, a0, a1, cf, cg, a2, a3, Q, G, l, n, ch, ci, R, cj, a4 int32
	var ck, S, cl, cm, T, cn, co, U, cp, cq, V, cr, cs, W, ct, cu int32
	var o int32
	i = 0
	if l1 == i {
		goto f
	}
	z = l0 ^ -1
	if 23 <= uint32(l2) {
		goto g
	}
	N = z
	O = l1
	F = l2
h:
	if 8 <= uint32(F) {
		goto i
	}
	G = N
	l = O
	n = F
j:
	if n == 0 {
		o = G
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ci = *(*int32)(unsafe.Add(a, uint32((ch^G)&255<<2)+uint32(_consts[9])))
	R = ci ^ int32(uint32(G)>>8)
	if n == 1 {
		o = R
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a4 = 2
	ck = *(*int32)(unsafe.Add(a, uint32((cj^R)&255<<(uint(a4)%32))+uint32(_consts[9])))
	S = ck ^ int32(uint32(R)>>8)
	if n == a4 {
		o = S
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cm = *(*int32)(unsafe.Add(a, uint32((cl^S)&255<<2)+uint32(_consts[9])))
	T = cm ^ int32(uint32(S)>>8)
	if n == 3 {
		o = T
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	co = *(*int32)(unsafe.Add(a, uint32((cn^T)&255<<2)+uint32(_consts[9])))
	U = co ^ int32(uint32(T)>>8)
	if n == 4 {
		o = U
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cq = *(*int32)(unsafe.Add(a, uint32((cp^U)&255<<2)+uint32(_consts[9])))
	V = cq ^ int32(uint32(U)>>8)
	if n == 5 {
		o = V
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cs = *(*int32)(unsafe.Add(a, uint32((cr^V)&255<<2)+uint32(_consts[9])))
	W = cs ^ int32(uint32(V)>>8)
	if n == 6 {
		o = W
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cu = *(*int32)(unsafe.Add(a, uint32((ct^W)&255<<2)+uint32(_consts[9])))
	o = cu ^ int32(uint32(W)>>8)
a:
	m.StepsLeft = h
	return o ^ -1
f:
	m.StepsLeft = h
	return 0
g:
	if l1&3 == 0 {
		s = z
		p = l1
		t = l2
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a6 = *(*int32)(unsafe.Add(a, uint32((a5^z)&255<<2)+uint32(_consts[9])))
	H = a6 ^ int32(uint32(z)>>8)
	X = 1
	Y = l1 + X
	Z = l2 - X
	if Z == 0 {
		goto c
	}
	if Y&3 == 0 {
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	I = 2
	a8 = *(*int32)(unsafe.Add(a, uint32((a7^H)&255<<(uint(I)%32))+uint32(_consts[9])))
	J = a8 ^ int32(uint32(H)>>8)
	aa = l1 + I
	ab = l2 - I
	if ab == 0 {
		goto d
	}
	if aa&3 == 0 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ba = *(*int32)(unsafe.Add(a, uint32((a9^J)&255<<2)+uint32(_consts[9])))
	K = ba ^ int32(uint32(J)>>8)
	ac = 3
	ad = l1 + ac
	ae = l2 - ac
	if ae == 0 {
		goto e
	}
	if ad&3 == 0 {
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bc = *(*int32)(unsafe.Add(a, uint32((bb^K)&255<<2)+uint32(_consts[9])))
	af = 4
	s = bc ^ int32(uint32(K)>>8)
	p = l1 + af
	t = l2 - af
b:
	L = base.I32_div_u_s(t, int32(20))
	ag = L - 1
	if ag == 0 {
		goto k
	}
	ah = s
	q = p
	ai = i
	aj = i
	ak = i
	al = i
	am = ag
l:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	A = bd ^ ah
	u = 22
	e = 1020
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[10])))
	v = 14
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[11])))
	w = 6
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(w)%32))&e)+uint32(_consts[12])))
	x = 255
	y = 2
	bh = *(*int32)(unsafe.Add(a, uint32(A&x<<(uint(y)%32))+uint32(_consts[13])))
	an = be ^ (bf ^ (bg ^ bh))
	bi = *(*int32)(unsafe.Add(a, uint32(q+16)))
	B = bi ^ al
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[10])))
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[11])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[12])))
	bm = *(*int32)(unsafe.Add(a, uint32(B&x<<(uint(y)%32))+uint32(_consts[13])))
	ao = bj ^ (bk ^ (bl ^ bm))
	bn = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bn ^ ak
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[10])))
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[11])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[12])))
	br = *(*int32)(unsafe.Add(a, uint32(C&x<<(uint(y)%32))+uint32(_consts[13])))
	ap = bo ^ (bp ^ (bq ^ br))
	bs = *(*int32)(unsafe.Add(a, uint32(q+8)))
	D = bs ^ ai
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[10])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[11])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[12])))
	bw = *(*int32)(unsafe.Add(a, uint32(D&x<<(uint(y)%32))+uint32(_consts[13])))
	aq = bt ^ (bu ^ (bv ^ bw))
	bx = *(*int32)(unsafe.Add(a, uint32(q+4)))
	E = bx ^ aj
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[10])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(v)%32))&e)+uint32(_consts[11])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[12])))
	bB = *(*int32)(unsafe.Add(a, uint32(E&x<<(uint(y)%32))+uint32(_consts[13])))
	ar = by ^ (bz ^ (bA ^ bB))
	as = am - 1
	if as != 0 {
		ah = an
		q = q + 20
		ai = aq
		aj = ar
		ak = ap
		al = ao
		am = as
		goto l
	}
	at = 20
	au = an
	r = p + L*at - at
	av = aq
	aw = ar
	ax = ap
	ay = ao
m:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	az = bG ^ au
	b = 8
	c = 255
	d = 2
	bH = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[9])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[9])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[9])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[9])))
	aD = bF ^ (bK ^ aw) ^ int32(uint32(aC)>>(uint(b)%32))
	bL = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[9])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[9])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[9])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[9])))
	aH = bE ^ (bO ^ av) ^ int32(uint32(aG)>>(uint(b)%32))
	bP = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[9])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[9])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[9])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[9])))
	aL = bD ^ (bS ^ ax) ^ int32(uint32(aK)>>(uint(b)%32))
	bT = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[9])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[9])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[9])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[9])))
	aP = bC ^ (bW ^ ay) ^ int32(uint32(aO)>>(uint(b)%32))
	bX = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[9])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[9])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[9])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[9])))
	N = int32(uint32(aS)>>(uint(b)%32)) ^ b0
	O = r + 20
	F = t + L*-20
	goto h
c:
	s = H
	p = Y
	t = Z
	goto b
d:
	s = J
	p = aa
	t = ab
	goto b
e:
	s = K
	p = ad
	t = ae
	goto b
k:
	au = s
	r = p
	av = i
	aw = i
	ax = i
	ay = i
	goto m
i:
	P = N
	f = O
	aT = F
n:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = 255
	j = 2
	b2 = *(*int32)(unsafe.Add(a, uint32((b1^P)&k<<(uint(j)%32))+uint32(_consts[9])))
	g = 8
	aU = b2 ^ int32(uint32(P)>>(uint(g)%32))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b4 = *(*int32)(unsafe.Add(a, uint32((b3^aU)&k<<(uint(j)%32))+uint32(_consts[9])))
	aV = int32(uint32(aU)>>(uint(g)%32)) ^ b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	b6 = *(*int32)(unsafe.Add(a, uint32((b5^aV)&k<<(uint(j)%32))+uint32(_consts[9])))
	aW = int32(uint32(aV)>>(uint(g)%32)) ^ b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b8 = *(*int32)(unsafe.Add(a, uint32((b7^aW)&k<<(uint(j)%32))+uint32(_consts[9])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	ca = *(*int32)(unsafe.Add(a, uint32((b9^aX)&k<<(uint(j)%32))+uint32(_consts[9])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cc = *(*int32)(unsafe.Add(a, uint32((cb^aY)&k<<(uint(j)%32))+uint32(_consts[9])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cc
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	ce = *(*int32)(unsafe.Add(a, uint32((cd^aZ)&k<<(uint(j)%32))+uint32(_consts[9])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ ce
	a1 = 7
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	cg = *(*int32)(unsafe.Add(a, uint32((cf^a0)&k<<(uint(j)%32))+uint32(_consts[9])))
	a2 = int32(uint32(a0)>>(uint(g)%32)) ^ cg
	a3 = f + g
	Q = aT - g
	if uint32(a1) < uint32(Q) {
		P = a2
		f = a3
		aT = Q
		goto n
	}
	G = a2
	l = a3
	n = Q
	goto j
}
func Fn2564(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, cy, cz, cA, cB, cC, f, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var d, aP, bm, H, bn, aa, ab, bo, I, cM, cN, cO, cP, cQ, cR, cS int32
	var e, cT, cU, bp, bq, cV, ac, aQ, D, cW, J, cX, cY, ad, K, L int32
	var cZ, br, c0, c1, N, ae, c2, bs, c3, c4, af, c5, bt, bu, bv, bw int32
	var bx, by, bz, bA, c6, c7, aR, aS, aT, O, c8, c9, da, bB, bC, bD int32
	var ag, aU, ah, ai, aj, db, dc, bE, dd, ak, de, bF, P, al, bG, bH int32
	var aV, df, bI, bJ, E, Q, am, dg, dh, R, di, dj, an, dk, dl, dm int32
	var bK, bL, aW, dn, bM, bN, bO, aX, aY, aZ, do, dp, z, b, ao, a0 int32
	var w, x, dq, bP, dr, ds, dt, ap, A, B, du, dv, dw, aq, dx, dy int32
	var dz, bQ, ar, S, dA, dB, as, dC, dD, dE, T, dF, bR, a1, dG, bS int32
	var dH, bT, bU, a2, a3, dI, bV, y, dJ, bW, at, a4, dK, bX, dL, bY int32
	var au, a5, dM, dN, bZ, b0, b1, b2, C, av, U, V, b3, b4, dO, b5 int32
	var F, G, dP, dQ, aw, dR, dS, ax, dT, dU, dV, a6, dW, dX, b6, dY int32
	var dZ, b7, b8, b9, ca, a7, d0, d1, ay, d2, d3, d4, d5, d6, cb, cc int32
	var az, W, d7, cd, aA, ce, cf, cg, ch, d8, d9, ci, aB, a8, a9, ba int32
	var bb, bc, ea, cj, ck, cl, cm, bd, be, bf, bg, eb, cn, ec, ed, aC int32
	var aD, ee, ef, eg, co, cp, cq, cr, aE, aF, aG, eh, cs, ct, X, aH int32
	var Y, ei, ej, aI, ek, el, em, en, bh, eo, ep, aJ, eq, er, aK, es int32
	var et, eu, bi, ev, ew, ex, ey, ez, cu, cv, cw, eA, eB, bj, eC, eD int32
	var aL, eE, g, h, i, j, k, l, n, o, p, eF, eG, eH, eI, eJ int32
	var eK, q, eL, eM, eN int32
	var cx, eO, eP, aM, aN, eQ, Z, aO, bk, bl, v, t, r, s int64
	_, _, _, _, _ = dX, dY, el, ew, ey
	u = 0
	cx = 0
	cy = m.G1
	if cy == 2 {
		goto f
	}
	d = l0
	aP = u
	bm = u
	H = u
	bn = u
	aa = u
	ab = u
	bo = u
	I = u
	aM = cx
	aN = cx
g:
	cM = m.G1
	if cM == 2 {
		goto h
	}
	e = u
i:
	cT = m.G1
	if cT == 0 {
		goto j
	}
	ac = bm
	aQ = bn
	D = bo
k:
	cW = m.G1
	if cW == 0 {
		goto l
	}
	ad = aP
	K = ac
	L = aQ
m:
	cZ = m.G1
	if cZ == 0 {
		goto n
	}
	N = ad
	ae = H
o:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(e == bs) != 0 {
		goto p
	}
	af = ae
q:
	c5 = m.G1
	if c5 == 0 {
		goto r
	}
	bv = K
	bw = L
s:
	bx = N
	by = bv
	bz = af
	bA = bw
t:
	c6 = m.G1
	if c6 == 0 {
		goto u
	}
v:
	aR = bx
	aS = by
	aT = bz
	O = bA
c:
	c8 = m.G1
	if c8 == 0 {
		goto w
	}
	ag = aR
	aU = aS
	ah = aT
	ai = aa
	aj = ab
	Z = aM
	aO = aN
x:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	ak = aU
z:
	de = m.G1
	if de == 0 {
		goto A
	}
	bF = ag
	P = ak
	al = ah
	bG = O
	bH = ai
	aV = aj
	bk = Z
	bl = aO
B:
	df = m.G1
	if df == 0 {
		goto C
	}
	E = bF
	Q = bG
	am = bH
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	R = am
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	an = Q
H:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	bK = E
J:
	bL = bK
	aW = an
K:
	dn = m.G1
	if dn == 0 {
		goto L
	}
	bO = bL
M:
	aX = bO
	aY = aW
	aZ = R
d:
	do = m.G1
	if do == 0 {
		goto N
	}
	z = aX
	b = P
	ao = al
	a0 = aY
	w = aZ
	x = aV
	v = bk
	t = bl
O:
	dq = m.G1
	if dq == 0 {
		goto P
	}
	ap = ao
	A = a0
	B = I
Q:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	aq = ap
S:
	dx = m.G1
	if dx == 0 {
		goto T
	}
	ar = z
	S = aq
U:
	dA = m.G1
	if dA == 0 {
		goto V
	}
	as = ar
W:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
	T = as
Y:
	dF = m.G1
	if dF == 0 {
		goto Z
	}
	bT = T
	bU = S
aa:
	a2 = bT
	a3 = bU
e:
	dI = m.G1
	if dI == 0 {
		goto ab
	}
	bV = a2
	y = a3
ac:
	dJ = m.G1
	if dJ == 0 {
		goto ad
	}
	at = d
	a4 = bV
ae:
	dK = m.G1
	if dK == 0 {
		goto af
	}
	au = a4
	a5 = w
ag:
	dM = m.G1
	if dM == 0 {
		goto ah
	}
	b0 = at
	b1 = au
	b2 = A
ai:
	C = b0
	av = b1
	U = b2
	V = a5
	b3 = x
	b4 = B
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dO = m.G1
	if dO == 0 {
		goto ak
	}
	F = b3
	G = b4
al:
	dP = m.G1
	if dP == 0 {
		goto am
	}
	aw = av
an:
	dR = m.G1
	if dR == 0 {
		goto ao
	}
	ax = aw
ap:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 5) != 0 {
		goto aq
	}
	a6 = ax
ar:
	dW = m.G1
	if dW == 0 {
		goto as
	}
	b8 = a6
	b9 = V
at:
	ca = b8
	a7 = b9
au:
	d0 = m.G1
	if d0 == 0 {
		goto av
	}
	ay = ca
aw:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 6) != 0 {
		goto ax
	}
ay:
	d4 = m.G1
	if d4 == 0 {
		goto az
	}
	cb = ay
	cc = a7
aA:
	az = cb
	W = cc
aB:
	d7 = m.G1
	if d7 == 0 {
		goto aC
	}
	cf = C
	cg = U
	ch = F
aD:
	d8 = m.G1
	if d8 == 0 {
		goto aE
	}
	ci = cf
aF:
	aB = ci
	a8 = az
	a9 = cg
	ba = W
	bb = ch
	bc = G
aG:
	ea = m.G1
	if ea == 0 {
		goto aH
	}
	ck = aB
aI:
	cl = ck
	cm = a8
	bd = a9
	be = ba
	bf = bb
	bg = bc
aJ:
	eb = m.G1
	if eb == 0 {
		goto aK
	}
	aC = cl
	aD = cm
aL:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 7) != 0 {
		goto aM
	}
	co = aC
aN:
	cp = co
	cq = aD
	cr = bd
	aE = be
	aF = bf
	aG = bg
aO:
	eh = m.G1
	if eh == 0 {
		goto aP
	}
	X = cp
	aH = cq
	Y = cr
aQ:
	ei = m.G1
	if ei == 0 {
		goto aR
	}
	aI = aH
aS:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 8) != 0 {
		goto aT
	}
aU:
	en = m.G1
	if en == 0 {
		goto aV
	}
aW:
	bh = aI
aX:
	eo = m.G1
	if eo == 0 {
		goto aY
	}
	aJ = X
aZ:
	eq = m.G1
	if eq == 0 {
		goto a0
	}
	aK = aJ
a1:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 9) != 0 {
		goto a2
	}
	bi = aK
a3:
	ev = m.G1
	if ev == 0 {
		goto a4
	}
	cv = bi
a5:
	cw = cv
a6:
	eA = m.G1
	if eA == 0 {
		goto a7
	}
	bj = cw
a8:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 10) != 0 {
		goto a9
	}
ba:
	aL = y
b:
	eE = m.G1
	if eE == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 52
	cC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	eO = *(*int64)(unsafe.Add(a, uint32(f)+36))
	eP = *(*int64)(unsafe.Add(a, uint32(f)+44))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = cD
	aP = cL
	bm = cE
	H = cG
	bn = cF
	aa = cH
	ab = cI
	bo = cJ
	I = cK
	aM = eO
	aN = eP
	goto g
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = p
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(q)+44)) = s
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 52
	m.StepsLeft = c
	return 0
h:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	e = cS
	goto i
j:
	cU = m.G0
	bp = cU - 16
	m.G0 = bp
	bq = 0
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ac = base.B2i32(cV == bq)
	aQ = bq
	D = bp
	goto k
l:
	if ac != 0 {
		aR = aP
		aS = ac
		aT = H
		O = aQ
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if 4 <= uint32(J) {
		goto bc
	}
bd:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	ad = cY
	K = J
	L = 2
	goto m
bc:
	cX = base.B2i32(J != 5)
	if J != 5 {
		aR = cX
		aS = J
		aT = H
		O = 2
		goto c
	}
	goto bd
n:
	if ad != 0 {
		bx = ad
		by = K
		bz = H
		bA = L
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+64))
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+28))
	N = br
	ae = c1
	goto o
p:
	m.StepsLeft = c - 1
	c3 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, N, 4)
	a = m.M
	c = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		g = d
		h = N
		i = K
		j = ae
		k = L
		l = aa
		n = ab
		o = I
		r = aM
		s = aN
		p = 0
		goto a
	}
	af = c3
	goto q
r:
	if af != 0 {
		bF = N
		P = K
		al = af
		bG = L
		bH = aa
		aV = ab
		bk = aM
		bl = aN
		goto B
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bt != 0 {
		goto be
	}
	bu = 0
bf:
	bv = bt
	bw = bu
	goto s
be:
	bu = 2
	goto bf
u:
	c7 = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(c7)
	goto v
w:
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+176))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+236))
	da = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bD = bC + 120
	ag = bB
	aU = bC
	ah = bD
	ai = da
	aj = c9
	Z = base.I64_extend_i32_u(bD)
	aO = eQ
	goto x
y:
	m.StepsLeft = c - 1
	dc = Fn2174(m, Z)
	a = m.M
	c = m.StepsLeft
	bE = 1
	dd = m.G1
	if dd == bE {
		g = d
		h = ag
		i = aU
		j = ah
		k = O
		l = ai
		n = aj
		o = I
		r = Z
		s = aO
		p = bE
		goto a
	}
	ak = dc
	goto z
A:
	if ak != 0 {
		z = ag
		b = ak
		ao = ah
		a0 = O
		w = ai
		x = aj
		v = Z
		t = aO
		goto O
	}
	aL = 7
	goto b
C:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	E = bI
	Q = bJ
	am = base.B2i32(bJ == 0)
	goto D
E:
	if am != 0 {
		aX = E
		aY = Q
		aZ = am
		goto d
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	R = dh
	goto F
G:
	if R != 0 {
		bL = E
		aW = Q
		goto K
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	an = dj
	goto H
I:
	m.StepsLeft = c - 1
	dl = m.T0[an].(func(*base.Module, int32, int32) int32)(m, E, P)
	a = m.M
	c = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = d
		h = E
		i = P
		j = al
		k = an
		l = R
		n = aV
		o = I
		r = bk
		s = bl
		p = 2
		goto a
	}
	bK = dl
	goto J
L:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	bN = base.B2i32(bM == 5)
	if bM == 5 {
		aX = bN
		aY = aW
		aZ = R
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(P)
	bO = bN
	goto M
N:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dp)
	aL = al
	goto b
P:
	if ao != 0 {
		goto bg
	}
bh:
	bP = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dr = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(dr)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	ds = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(ds)
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 524294
	dt = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ap = bP
	A = D + 12
	B = dt
	goto Q
bg:
	base.MemoryFill(m, b, int32(0), ao)
	goto bh
R:
	m.StepsLeft = c - 1
	dv = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, z, x, ap, 524294, A)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		g = d
		h = z
		i = b
		j = ap
		k = A
		l = w
		n = x
		o = B
		r = v
		s = t
		p = 3
		goto a
	}
	aq = dv
	goto S
T:
	if aq != 0 {
		bV = z
		y = aq
		goto ac
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	if dy&1 != 0 {
		goto bi
	}
bj:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = bQ
	S = base.B2i32(bQ == 0)
	goto U
bi:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(dz)
	goto bj
V:
	if S != 0 {
		a2 = ar
		a3 = S
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	as = dB
	goto W
X:
	m.StepsLeft = c - 1
	dD = m.T0[as].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		g = d
		h = as
		i = b
		j = S
		k = A
		l = w
		n = x
		o = B
		r = v
		s = t
		p = 4
		goto a
	}
	T = dD
	goto Y
Z:
	bR = 0
	a1 = base.B2i32(T&1024 == bR)
	if a1 == bR {
		goto bk
	}
bl:
	bS = base.B2i32(T&4096 == 0)
	if T&4096 == 0 {
		a2 = bS
		a3 = a1
		goto e
	}
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(dH)
	bT = bS
	bU = a1
	goto aa
bk:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(dG)
	goto bl
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = b
	aL = 0
	goto b
ad:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	at = bW
	a4 = base.B2i32(bW == 2)
	goto ae
af:
	if a4 == 0 {
		goto bm
	}
bn:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = base.B2i32(bY <= 0)
	a5 = bY
	goto ag
bm:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	dL = base.B2i32(bX == 0)
	if bX == 0 {
		cl = at
		cm = dL
		bd = A
		be = w
		bf = x
		bg = B
		goto aJ
	}
	goto bn
ah:
	if au != 0 {
		aB = at
		a8 = au
		a9 = A
		ba = a5
		bb = x
		bc = B
		goto aG
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bZ = 0
	b0 = bZ
	b1 = dN
	b2 = bZ
	goto ai
ak:
	b5 = *(*int32)(unsafe.Add(a, uint32(C+av)))
	F = b5
	G = base.B2i32(b5 == 0)
	goto al
am:
	if G != 0 {
		az = av
		W = V
		goto aB
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = base.B2i32(dQ == 0)
	goto an
ao:
	if aw != 0 {
		ca = aw
		a7 = V
		goto au
	}
	dS = *(*int32)(unsafe.Add(a, _consts[15]))
	ax = dS
	goto ap
aq:
	m.StepsLeft = c - 1
	dU = m.T0[ax].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		g = C
		h = ax
		i = b
		j = y
		k = U
		l = V
		n = F
		o = G
		r = v
		s = t
		p = 5
		goto a
	}
	a6 = dU
	goto ar
as:
	dX = 20090600
	b6 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = b6 - a6
	dY = 20090636
	dZ = *(*int32)(unsafe.Add(a, _consts[17]))
	b7 = dZ - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = b7
	b8 = b7
	b9 = b6
	goto at
av:
	d1 = *(*int32)(unsafe.Add(a, _consts[18]))
	ay = d1
	goto aw
ax:
	m.StepsLeft = c - 1
	m.T0[ay].(func(*base.Module, int32))(m, F)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		g = C
		h = ay
		i = b
		j = y
		k = U
		l = a7
		n = F
		o = G
		r = v
		s = t
		p = 6
		goto a
	}
	goto ay
az:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cb = d6
	cc = d5
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(C+az))) = 0
	cd = C + 4
	aA = U + 1
	ce = base.B2i32(aA < W)
	if aA < W {
		C = cd
		av = az
		U = aA
		V = W
		b3 = ce
		b4 = G
		goto aj
	}
	cf = cd
	cg = aA
	ch = ce
	goto aD
aE:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	ci = d9
	goto aF
aH:
	cj = base.B2i32(aB&255 == 2)
	if aB&255 == 2 {
		cp = cj
		cq = a8
		cr = a9
		aE = ba
		aF = bb
		aG = bc
		goto aO
	}
	ck = cj
	goto aI
aK:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(cn)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	aC = cn
	aD = ed
	goto aL
aM:
	m.StepsLeft = c - 1
	ef = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aC, 0)
	a = m.M
	c = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		g = aC
		h = aD
		i = b
		j = y
		k = bd
		l = be
		n = bf
		o = bg
		r = v
		s = t
		p = 7
		goto a
	}
	co = ef
	goto aN
aP:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	X = cs
	aH = ct
	Y = base.B2i32(ct == 0)
	goto aQ
aR:
	if Y != 0 {
		bh = aH
		goto aX
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = ej
	goto aS
aT:
	m.StepsLeft = c - 1
	el = m.T0[aI].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	c = m.StepsLeft
	em = m.G1
	if em == 1 {
		g = X
		h = aI
		i = b
		j = y
		k = Y
		l = aE
		n = aF
		o = aG
		r = v
		s = t
		p = 8
		goto a
	}
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	goto aW
aY:
	ep = *(*int32)(unsafe.Add(a, _consts[14]))
	aJ = base.B2i32(ep == 0)
	goto aZ
a0:
	if aJ != 0 {
		cw = aJ
		goto a6
	}
	er = *(*int32)(unsafe.Add(a, _consts[15]))
	aK = er
	goto a1
a2:
	m.StepsLeft = c - 1
	et = m.T0[aK].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = aK
		h = bh
		i = b
		j = y
		k = Y
		l = aE
		n = aF
		o = aG
		r = v
		s = t
		p = 9
		goto a
	}
	bi = et
	goto a3
a4:
	ew = 20090600
	ex = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ex - bi
	ey = 20090636
	ez = *(*int32)(unsafe.Add(a, _consts[17]))
	cu = ez - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = cu
	cv = cu
	goto a5
a7:
	eB = *(*int32)(unsafe.Add(a, _consts[18]))
	bj = eB
	goto a8
a9:
	m.StepsLeft = c - 1
	m.T0[bj].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		g = bj
		h = bh
		i = b
		j = y
		k = Y
		l = aE
		n = aF
		o = aG
		r = v
		s = t
		p = 10
		goto a
	}
	goto ba
bb:
	m.G0 = D + 16
	m.StepsLeft = c
	return aL
}
func Fn2605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, dF, dG, dH, dI, dJ, j, dK, dL, dM, dN, dO, dP, dQ, dR, c int32
	var ao, Q, bK, bL, bM, bd, be, dS, dT, dU, dV, dW, dX, dY, k, dZ int32
	var d0, d, ap, bN, d1, bO, bP, bQ, d2, d3, d4, d5, R, i, d6, S int32
	var bf, d7, bR, bg, bS, aq, bT, bU, d8, bV, bW, bX, bY, bZ, b0, d9 int32
	var ea, ar, as, bh, at, b1, bi, b2, au, bj, b3, b4, bk, b5, b6, av int32
	var b7, bl, eb, bm, ec, b8, b9, e, ca, bn, ed, ee, cb, cc, ef, eg int32
	var cd, ce, eh, ei, cf, cg, ej, ek, ch, ci, el, em, cj, ck, en, eo int32
	var cl, cm, ep, eq, cn, co, er, es, bo, cp, cq, bp, bq, cr, aw, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, ax, br, D, T, h, I, l, et int32
	var ay, eu, bs, cB, ev, cC, ew, ex, n, az, U, ey, cD, ez, eA, aA int32
	var eB, eC, V, eD, cE, cF, eE, eF, aB, aC, eG, eH, cG, eI, cH, cI int32
	var aD, W, eJ, bt, cJ, cK, cL, aE, cM, cN, aF, eK, cO, eL, eM, aG int32
	var aH, eN, eO, eP, cP, bu, X, Y, Z, eQ, eR, J, aI, eS, eT, cQ int32
	var eU, eV, aJ, K, aa, eW, eX, eY, aK, eZ, e0, aL, ab, e1, cR, cS int32
	var e2, e3, aM, aN, e4, e5, e6, cT, cU, cV, ac, e7, cW, ad, bv, aO int32
	var ae, aP, aQ, e8, cX, e9, fa, aR, aS, fb, fc, fd, bw, fe, bx, cY int32
	var cZ, c0, c1, c2, c3, ff, fg, c4, o, c5, aT, c6, aU, af, ag, fh int32
	var c7, fi, fj, aV, G, fk, fl, fm, aW, fn, aX, aY, aZ, fo, fp, c8 int32
	var fq, fr, a0, a1, E, fs, ft, fu, a2, fv, c9, by, ah, fw, da, db int32
	var fx, fy, a3, a4, fz, fA, fB, dc, dd, de, ai, fC, fD, df, dg, dh int32
	var bz, aj, bA, a5, fE, di, fF, fG, bB, bC, fH, fI, fJ, dj, p, fK int32
	var s, t, u, v, w, x, y, z, fL, fM, fN, fO, fP, fQ, q, fR int32
	var fS, fT int32
	var dk, fU, fV, fW, f, bD, dl, dm, dn, do, dp, bE, F, ak, g, dq int64
	var L, dr, ds, dt, a6, bF, bG, a7, du, N, a8, dv, al, a9, dw, dx int64
	var dy, ba, am, bb, bH, dz, dA, dB, r, H, bI, dC, O, dD, an, dE int64
	var bc, bJ, A, B, C int64
	P = 0
	dk = 0
	dF = m.G1
	if dF == 2 {
		goto g
	}
	c = l0
	ao = l1
	Q = l2
	f = l3
	bK = P
	bL = P
	bM = P
	bd = P
	bD = dk
	dl = dk
	be = P
h:
	dS = m.G1
	if dS == 2 {
		goto i
	}
	k = P
j:
	dZ = m.G1
	if dZ == 0 {
		goto k
	}
	ax = ao
	br = Q
	D = bK
	T = bL
	h = bM
	I = bd
	bE = bD
	F = dl
	l = be
l:
	et = m.G1
	if et == 0 {
		goto m
	}
	bs = ax
	cB = br
	g = bE
n:
	ev = m.G1
	if ev == 0 {
		goto o
	}
	n = bs
	az = cB
	U = T
	L = F
p:
	ey = m.G1
	cD = 0
	if base.B2i32(ey == cD)|base.B2i32(k == cD) != 0 {
		goto q
	}
	aA = az
r:
	eB = m.G1
	if eB == 0 {
		goto s
	}
	V = aA
t:
	eD = m.G1
	if eD == 0 {
		goto u
	}
	aB = U
	aC = I
v:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	cH = V
x:
	cI = aB
	aD = aC
	W = cH
y:
	eJ = m.G1
	if eJ != 0 {
		goto z
	}
	bt = base.B2i32(n == 24)
	if n == 24 {
		bu = n
		X = W
		bG = f
		Y = bt
		Z = aD
		a7 = L
		goto c
	}
	if W != 0 {
		bu = n
		X = W
		bG = f
		Y = bt
		Z = aD
		a7 = L
		goto c
	}
	dr = base.I64_extend32_s(L)
	cJ = 24 - n
	ds = dr + f
	cK = bt
	dt = dr
	cL = n + D
A:
	aE = cJ
	a6 = ds
	cM = cK
	cN = aD
	bF = dt
	aF = cL
B:
	eK = m.G1
	if eK == 0 {
		goto C
	}
	aG = cM
	aH = cN
D:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
	cP = aE
F:
	bu = aF
	X = cP
	bG = a6
	Y = aG
	Z = aH
	a7 = bF
c:
	eQ = m.G1
	if eQ == 0 {
		goto G
	}
	J = bu
	aI = X
	N = bG
H:
	eS = m.G1
	if eS == 0 {
		goto I
	}
	aJ = aI
	al = N
	K = Y
	aa = Z
	a9 = a7
J:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
	aK = aJ
L:
	eZ = m.G1
	if eZ == 0 {
		goto M
	}
	aL = J
	ab = aK
N:
	e1 = m.G1
	if e1 == 0 {
		goto O
	}
	aM = aa
	aN = l
P:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
	cT = ab
R:
	cU = aM
	cV = aN
	ac = cT
S:
	e7 = m.G1
	if e7 == 0 {
		goto T
	}
	dx = al
	cW = h
	dy = g
U:
	ad = aL
	bv = ac
	ba = dx
	aO = K
	ae = cW
	aP = cU
	am = dy
	bb = a9
	aQ = cV
d:
	e8 = m.G1
	if e8 == 0 {
		goto V
	}
	aR = c
	aS = bv
W:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
	bw = aS
Y:
	fe = m.G1
	if fe == 0 {
		p = bw
		goto a
	}
	bx = aR
	cY = ad
	cZ = bw
	bH = ba
	c0 = aO
	c1 = ae
	c2 = aP
	dz = am
	dA = bb
	c3 = aQ
Z:
	ff = m.G1
	if ff == 0 {
		goto aa
	}
	c4 = cZ
	dB = dz
ab:
	o = bx
	c5 = cY
	aT = c4
	r = bH
	c6 = c0
	aU = c1
	af = c2
	H = dB
	bI = dA
	ag = c3
ac:
	fh = m.G1
	if fh == 0 {
		goto ad
	}
	aV = c5
	G = c6
ae:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(k == 6) != 0 {
		goto af
	}
	aW = aT
ag:
	fn = m.G1
	if fn == 0 {
		goto ah
	}
	aX = aV
	aY = aW
	aZ = aU
	O = bI
ai:
	fo = m.G1
	if fo == 0 {
		goto aj
	}
	a0 = aX
	a1 = aY
	E = aZ
	an = H
ak:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(k == 7) != 0 {
		goto al
	}
	a2 = a1
am:
	fv = m.G1
	if fv == 0 {
		goto an
	}
	by = a0
	ah = a2
ao:
	fw = m.G1
	if fw == 0 {
		goto ap
	}
	a3 = by
	a4 = G
aq:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(k == 8) != 0 {
		goto ar
	}
	dc = ah
as:
	dd = a3
	de = a4
	ai = dc
at:
	fC = m.G1
	if fC == 0 {
		goto au
	}
	df = dd
	dg = ai
	dE = r
	dh = E
av:
	bz = df
	aj = dg
	bc = dE
	bA = de
	a5 = dh
	bJ = an
e:
	fE = m.G1
	if fE == 0 {
		goto aw
	}
	bB = o
	bC = bz
ax:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(k == 9) != 0 {
		goto ay
	}
	dj = aj
az:
	p = dj
a:
	fK = m.G1
	if fK == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 56
	dJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	dL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fU = *(*int64)(unsafe.Add(a, uint32(j)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(j)+32))
	fV = *(*int64)(unsafe.Add(a, uint32(j)+36))
	fW = *(*int64)(unsafe.Add(a, uint32(j)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+52))
	dR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = dK
	ao = dR
	Q = dL
	f = fU
	bK = dM
	bL = dN
	bM = dO
	bd = dP
	bD = fV
	dl = fW
	be = dQ
	goto h
b:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = z
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(q)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = y
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 56
	m.StepsLeft = b
	return 0
i:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	k = dY
	goto j
k:
	d0 = m.G0
	d = d0 - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(Q)
	bN = 8
	d1 = int32(uint32(Q) >> (uint(bN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(d1)
	bO = 16
	bP = int32(uint32(Q) >> (uint(bO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(bP)
	bQ = 24
	d2 = int32(uint32(Q) >> (uint(bQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(d2)
	d3 = int32(uint32(ap) >> (uint(bN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(d3)
	d4 = int32(uint32(ap) >> (uint(bO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(d4)
	d5 = int32(uint32(ap) >> (uint(bQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(d5)
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if d6 == 0 {
		goto aB
	}
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dn
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dn
	cx = i
	cy = bP
	cz = bd
	do = bD
	cA = be
aC:
	dp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ax = base.B2i32(dp <= f)
	br = cx
	D = d
	T = cy
	h = R
	I = cz
	bE = do
	F = dp
	l = cA
	goto l
aB:
	dm = *(*int64)(unsafe.Add(a, uint32(i)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dm
	S = i + 76
	bf = *(*int32)(unsafe.Add(a, uint32(i)+80))
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+76))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+65)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR != 0 {
		goto aD
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = bg
	bW = d8
aE:
	bX = bV + (bf + d7)
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = bX
	bY = bW + bf
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = bY + bX
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	b0 = 0
	if S == b0 {
		goto aF
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(S)))
	ar = d9
	as = ea
aG:
	bh = R + bZ
	if base.B2i32(bR == 0) == 0 {
		goto aH
	}
	if bZ&63 != 0 {
		goto aI
	}
	e = R
	ca = as
	bn = ar
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = ee + (ca + bn)
	cc = ed + bn + cb
	ef = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eg = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cd = cb + eg + cc
	ce = cc + ef + cd
	eh = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ei = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cf = cd + ei + ce
	cg = ce + eh + cf
	ej = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ek = *(*int32)(unsafe.Add(a, uint32(e+24)))
	ch = cf + ek + cg
	ci = cg + ej + ch
	el = *(*int32)(unsafe.Add(a, uint32(e+36)))
	em = *(*int32)(unsafe.Add(a, uint32(e+32)))
	cj = ch + em + ci
	ck = ci + el + cj
	en = *(*int32)(unsafe.Add(a, uint32(e+44)))
	eo = *(*int32)(unsafe.Add(a, uint32(e+40)))
	cl = cj + eo + ck
	cm = ck + en + cl
	ep = *(*int32)(unsafe.Add(a, uint32(e+52)))
	eq = *(*int32)(unsafe.Add(a, uint32(e+48)))
	cn = cl + eq + cm
	co = cm + ep + cn
	er = *(*int32)(unsafe.Add(a, uint32(e+60)))
	es = *(*int32)(unsafe.Add(a, uint32(e+56)))
	bo = cn + es + co
	cp = co + er + bo
	cq = e - -64
	if uint32(cq) < uint32(bh) {
		e = cq
		ca = bo
		bn = cp
		goto aJ
	}
	bp = bo
	bq = cp
f:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	cr = *(*int32)(unsafe.Add(a, uint32(i)+76))
	aw = 16711935
	cs = 8
	ct = base.I32_rotr(cr&aw, cs)
	cu = 24
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ct | base.I32_rotr(cr, cu)&aw
	cv = *(*int32)(unsafe.Add(a, uint32(i)+80))
	cw = base.I32_rotr(cv, cu) & aw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_rotr(cv&aw, cs) | cw
	cx = cw
	cy = ct
	cz = bY
	do = dm
	cA = bf
	goto aC
aD:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = 16711935
	bT = 8
	bU = 24
	bV = base.I32_rotr(bg, bU)&aq | base.I32_rotr(bg&aq, bT)
	bW = base.I32_rotr(bS&aq, bT) | base.I32_rotr(bS, bU)&aq
	goto aE
aF:
	ar = b0
	as = 0
	goto aG
aH:
	at = R
	b1 = as
	bi = ar
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = 16711935
	bj = 8
	b3 = 24
	b4 = *(*int32)(unsafe.Add(a, uint32(at)))
	bk = b1 + bi + (base.I32_rotr(b4&au, bj) | base.I32_rotr(b4, b3)&au)
	b5 = base.I32_rotr(b2&au, bj) | base.I32_rotr(b2, b3)&au + bi + bk
	b6 = at + bj
	if uint32(b6) < uint32(bh) {
		at = b6
		b1 = bk
		bi = b5
		goto aK
	}
	bp = bk
	bq = b5
	goto f
aI:
	av = R
	b7 = as
	bl = ar
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(av)))
	bm = eb + (b7 + bl)
	ec = *(*int32)(unsafe.Add(a, uint32(av+4)))
	b8 = bm + (ec + bl)
	b9 = av + 8
	if uint32(b9) < uint32(bh) {
		av = b9
		b7 = bm
		bl = b8
		goto aL
	}
	bp = bm
	bq = b8
	goto f
m:
	if ax != 0 {
		bx = c
		cY = ax
		cZ = br
		bH = f
		c0 = T
		c1 = h
		c2 = I
		dz = bE
		dA = F
		c3 = l
		goto Z
	}
	ak = f + 24
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eu = base.B2i32(ak+base.I64_extend_i32_s(ay) < F)
	if ak+base.I64_extend_i32_s(ay) < F {
		o = c
		c5 = eu
		aT = ay
		r = f
		c6 = T
		aU = h
		af = I
		H = ak
		bI = F
		ag = l
		goto ac
	}
	bs = base.B2i32(F <= ak)
	cB = ay
	g = ak
	goto n
o:
	if bs != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
		ew = *(*int32)(unsafe.Add(a, uint32(cC)))
		ex = *(*int32)(unsafe.Add(a, uint32(ew)+12))
		dq = F - f
		n = base.I32_wrap_i64(dq)
		az = cC
		U = ex
		L = dq
		goto p
	}
	aE = 24
	a6 = f
	cM = T
	cN = I
	bF = F
	aF = D
	goto B
q:
	m.StepsLeft = b - 1
	ez = m.T0[U].(func(*base.Module, int32, int32, int32, int64) int32)(m, az, D, n, f)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		s = c
		t = n
		u = az
		A = f
		v = U
		w = h
		x = I
		B = g
		C = L
		y = l
		z = 0
		goto b
	}
	aA = ez
	goto r
s:
	if aA != 0 {
		p = aA
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = eC & 3
	goto t
u:
	cE = 0
	if V == cE {
		cI = U
		aD = I
		W = cE
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(cF)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+20))
	aB = cF
	aC = eF
	goto v
w:
	m.StepsLeft = b - 1
	eH = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, aB, V)
	a = m.M
	b = m.StepsLeft
	cG = 1
	eI = m.G1
	if eI == cG {
		s = c
		t = n
		u = V
		A = f
		v = aB
		w = h
		x = aC
		B = g
		C = L
		y = l
		z = cG
		goto b
	}
	cH = eH
	goto x
z:
	cJ = W
	ds = f
	cK = cI
	dt = L
	cL = n
	goto A
C:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cO)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	aG = cO
	aH = eM
	goto D
E:
	m.StepsLeft = b - 1
	eO = m.T0[aH].(func(*base.Module, int32, int32, int32, int64) int32)(m, aG, aF, aE, a6)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		s = c
		t = aF
		u = aE
		A = a6
		v = aG
		w = h
		x = aH
		B = g
		C = bF
		y = l
		z = 2
		goto b
	}
	cP = eO
	goto F
G:
	if X != 0 {
		p = X
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(c)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = eR
	aI = base.B2i32(du <= g)
	N = du
	goto H
I:
	if aI != 0 {
		ad = J
		bv = aI
		ba = N
		aO = Y
		ae = h
		aP = Z
		am = g
		bb = a7
		aQ = l
		goto d
	}
	a8 = base.I64_extend_i32_s(J) + g
	eT = base.B2i32(a8 < N)
	if a8 < N {
		ad = J
		bv = eT
		ba = N
		aO = Y
		ae = h
		aP = Z
		am = g
		bb = a8
		aQ = l
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	dv = N - g
	aJ = cQ
	al = dv
	K = base.I32_wrap_i64(dv)
	aa = eV
	a9 = a8
	goto J
K:
	m.StepsLeft = b - 1
	eX = m.T0[aa].(func(*base.Module, int32, int32, int32, int64) int32)(m, aJ, h, K, g)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		s = c
		t = J
		u = aJ
		A = al
		v = K
		w = h
		x = aa
		B = g
		C = a9
		y = l
		z = 3
		goto b
	}
	aK = eX
	goto L
M:
	if aK != 0 {
		p = aK
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = J - K
	ab = e0 & 3
	goto N
O:
	cR = 0
	if ab == cR {
		cU = aa
		cV = l
		ac = cR
		goto S
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(cS)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	aM = e3
	aN = cS
	goto P
Q:
	m.StepsLeft = b - 1
	e5 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, aN, ab)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		s = c
		t = aL
		u = ab
		A = al
		v = K
		w = h
		x = aM
		B = g
		C = a9
		y = aN
		z = 4
		goto b
	}
	cT = e5
	goto R
T:
	if aL == 0 {
		p = ac
		goto a
	}
	if ac != 0 {
		p = ac
		goto a
	}
	dw = base.I64_extend32_s(al)
	dx = dw
	cW = K + h
	dy = g + dw
	goto U
V:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(cX)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	aR = cX
	aS = fa
	goto W
X:
	m.StepsLeft = b - 1
	fc = m.T0[aS].(func(*base.Module, int32, int32, int32, int64) int32)(m, aR, ae, ad, am)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		s = aR
		t = ad
		u = aS
		A = ba
		v = aO
		w = ae
		x = aP
		B = am
		C = bb
		y = aQ
		z = 5
		goto b
	}
	bw = fc
	goto Y
aa:
	fg = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	c4 = fg
	dB = bH + 24
	goto ab
ad:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(c7)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	aV = c7
	G = fj
	goto ae
af:
	m.StepsLeft = b - 1
	fl = m.T0[G].(func(*base.Module, int32, int32, int32, int64) int32)(m, aV, aU, aT, H)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		s = o
		t = aV
		u = aT
		A = r
		v = G
		w = aU
		x = af
		B = H
		C = bI
		y = ag
		z = 6
		goto b
	}
	aW = fl
	goto ag
ah:
	if aW != 0 {
		p = aW
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aX = base.B2i32(dC <= r)
	aY = 24
	aZ = D
	O = dC
	goto ai
aj:
	if aX != 0 {
		bz = aX
		aj = aY
		bc = r
		bA = G
		a5 = aZ
		bJ = H
		goto e
	}
	fp = base.B2i32(H < O)
	if H < O {
		bz = fp
		aj = aY
		bc = r
		bA = G
		a5 = aZ
		bJ = H
		goto e
	}
	dD = O - r
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(c8)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	a0 = fr
	a1 = c8
	E = base.I32_wrap_i64(dD)
	an = dD
	goto ak
al:
	m.StepsLeft = b - 1
	ft = m.T0[a0].(func(*base.Module, int32, int32, int32, int64) int32)(m, a1, D, E, r)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		s = o
		t = a0
		u = a1
		A = r
		v = G
		w = E
		x = af
		B = an
		C = O
		y = ag
		z = 7
		goto b
	}
	a2 = ft
	goto am
an:
	if a2 != 0 {
		p = a2
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	by = c9
	ah = c9 & 3
	goto ao
ap:
	da = 0
	if ah == da {
		dd = by
		de = G
		ai = da
		goto at
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(db)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+20))
	a3 = db
	a4 = fy
	goto aq
ar:
	m.StepsLeft = b - 1
	fA = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, a3, ah)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		s = o
		t = a3
		u = ah
		A = r
		v = a4
		w = E
		x = af
		B = an
		C = O
		y = ag
		z = 8
		goto b
	}
	dc = fA
	goto as
au:
	fD = base.B2i32(E == 24)
	if E == 24 {
		p = ai
		goto a
	}
	if ai != 0 {
		p = ai
		goto a
	}
	df = fD
	dg = 24 - E
	dE = base.I64_extend32_s(an) + r
	dh = D + E
	goto av
aw:
	di = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(di)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	bB = di
	bC = fG
	goto ax
ay:
	m.StepsLeft = b - 1
	fI = m.T0[bC].(func(*base.Module, int32, int32, int32, int64) int32)(m, bB, a5, aj, bc)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		s = bB
		t = bC
		u = aj
		A = bc
		v = bA
		w = a5
		x = af
		B = bJ
		C = O
		y = ag
		z = 9
		goto b
	}
	dj = fI
	goto az
aA:
	m.G0 = D + 32
	m.StepsLeft = b
	return p
}
func Fn2640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cn, co, cp, cq, cr, r, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, c, t, u, A, v, be, bf, aM, bg, B, cC, cD, cE, cF, cG int32
	var cH, cI, d, cJ, bh, bi, bj, H, cK, bk, ag, Q, cL, bl, cM, cN int32
	var ah, q, cO, bm, cP, cQ, ai, cR, bn, cS, aN, R, cT, S, cU, bo int32
	var cV, w, cW, aO, aj, cX, ak, D, I, E, cY, cZ, c0, bp, c1, aP int32
	var bq, c2, br, bs, aQ, aR, c3, c4, T, U, V, W, X, Y, Z, c5 int32
	var bt, aS, aa, ab, aT, p, e, al, c6, bu, aU, am, c7, bv, c8, bw int32
	var an, aV, c9, da, bx, by, bz, bA, bB, ac, ao, F, ad, bC, db, bD int32
	var J, K, dc, dd, ap, de, df, aq, dg, dh, di, aW, dj, dk, bE, dl int32
	var dm, bF, bG, bH, bI, aX, dn, do, ar, dp, dq, dr, ds, dt, bJ, bK int32
	var as, ae, du, bL, at, bM, bN, bO, bP, dv, dw, bQ, bR, aY, aZ, af int32
	var a0, a1, dx, bS, bT, bU, a2, a3, bV, a4, a5, dy, bW, dz, dA, au int32
	var av, dB, dC, dD, bX, bY, x, bZ, b0, y, z, dE, b1, b2, aw, L int32
	var N, dF, dG, ax, dH, dI, dJ, b3, dK, b4, dL, ay, dM, b5, az, aA int32
	var dN, b6, dO, dP, dQ, b7, b8, aB, O, aC, dR, dS, aD, dT, dU, dV int32
	var b9, ca, dW, aE, cb, a6, aF, dX, dY, a7, P, a8, dZ, cc, aG, C int32
	var d0, d1, aH, d2, d3, aI, d4, d5, d6, a9, d7, d8, d9, ea, eb, cd int32
	var ce, cf, ba, ec, ed, aJ, ee, ef, cg, bb, eg, eh, aK, ei, ej, aL int32
	var ek, el, em, bc, en, eo, ep, eq, er, ch, ci, cj, ck, es, et, bd int32
	var eu, ev, cl, ew, f, g, h, i, j, k, l, n, o, ex, ey, ez int32
	var eA, eB, eC, s, eD, eE, eF int32
	var cm int64
	_, _, _, _, _, _ = dk, dl, d8, ea, eo, eq
	G = 0
	cn = m.G1
	if cn == 2 {
		goto e
	}
	c = l0
	t = l1
	u = l2
	A = l3
	v = l4
	be = G
	bf = G
	aM = G
	bg = G
	B = G
f:
	cC = m.G1
	if cC == 2 {
		goto g
	}
	d = G
h:
	cJ = m.G1
	if cJ == 0 {
		goto i
	}
	bj = be
	H = bg
j:
	cK = m.G1
	if cK == 0 {
		goto k
	}
	ag = bj
	Q = bf
l:
	cL = m.G1
	if cL == 0 {
		goto m
	}
	ah = ag
	q = aM
n:
	cO = m.G1
	bm = 0
	if base.B2i32(cO == bm)|base.B2i32(d == bm) != 0 {
		goto o
	}
	ai = ah
p:
	cR = m.G1
	if cR == 0 {
		goto q
	}
	aN = ai
	R = Q
r:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	w = aN
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	ak = t
	D = u
	I = A
	E = v
v:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	bp = ak
x:
	c1 = m.G1
	if c1 == 0 {
		goto y
	}
	aQ = bp
	aR = R
z:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	T = aQ
	U = D
	V = I
	W = E
	X = w
	Y = aR
	Z = q
b:
	c5 = m.G1
	if c5 != 0 {
		goto C
	}
	bt = 0
D:
	aS = T
	aa = U
	ab = V
	aT = W
	p = bt
	e = Y
	al = Z
c:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	aU = aS
	am = aT
F:
	c7 = m.G1
	if c7 == 0 {
		goto G
	}
	an = aU
	aV = al
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	by = aa
	bz = ab
	bA = am
J:
	bB = an
	ac = by
	ao = bz
	F = bA
	ad = aV
	bC = B
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	if db == 0 {
		goto L
	}
	J = bB
	K = bC
M:
	dc = m.G1
	if dc == 0 {
		goto N
	}
	ap = ao
O:
	de = m.G1
	if de == 0 {
		goto P
	}
	aq = ap
Q:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
	aW = aq
S:
	dj = m.G1
	if dj == 0 {
		goto T
	}
	bG = aW
	bH = ad
U:
	bI = bG
	aX = bH
V:
	dn = m.G1
	if dn == 0 {
		goto W
	}
	ar = bI
X:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
Z:
	dr = m.G1
	if dr == 0 {
		goto aa
	}
	bJ = ar
	bK = aX
ab:
	as = bJ
	ae = bK
ac:
	du = m.G1
	if du == 0 {
		goto ad
	}
	bN = J
	bO = ac
	bP = F
ae:
	dv = m.G1
	if dv == 0 {
		goto af
	}
	bQ = bP
ag:
	bR = bN
	aY = bO
	aZ = as
	af = bQ
	a0 = ae
	a1 = K
ah:
	dx = m.G1
	if dx == 0 {
		goto ai
	}
	bT = bR
aj:
	bU = bT
	a2 = aY
	a3 = aZ
	bV = af
	a4 = a0
	a5 = a1
ak:
	dy = m.G1
	if dy == 0 {
		goto al
	}
	au = bU
	av = bV
am:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
	bX = au
ao:
	bY = bX
	x = a2
	bZ = a3
	b0 = av
	y = a4
	z = a5
ap:
	dE = m.G1
	if dE == 0 {
		goto aq
	}
	aw = bY
	L = bZ
	N = b0
ar:
	dF = m.G1
	if dF == 0 {
		goto as
	}
	ax = aw
at:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
	b3 = ax
av:
	dK = m.G1
	if dK == 0 {
		goto aw
	}
ax:
	b4 = b3
ay:
	dL = m.G1
	if dL != 0 {
		goto az
	}
	ay = base.B2i32(e == 0)
aA:
	dM = m.G1
	if dM == 0 {
		goto aB
	}
	az = ay
	aA = N
aC:
	dN = m.G1
	if az != 0 {
		goto aD
	}
	b6 = 1
aE:
	if b6 != 0 {
		goto aF
	}
aG:
	dQ = m.G1
	if dQ == 0 {
		goto aH
	}
	aB = az
	O = L
	aC = aA
aI:
	dR = m.G1
	if dR == 0 {
		goto aJ
	}
	aD = aB
aK:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 9) != 0 {
		goto aL
	}
	b9 = aD
aM:
	ca = b9
aN:
	dW = m.G1
	if dW == 0 {
		goto aO
	}
	a6 = ca
	aF = aC
aP:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(d == 10) != 0 {
		goto aQ
	}
aR:
	a7 = a6
	P = O
	a8 = aF
d:
	dZ = m.G1
	if dZ == 0 {
		goto aS
	}
	aG = a7
	C = a8
aT:
	d0 = m.G1
	if d0 == 0 {
		goto aU
	}
	aH = aG
aV:
	d2 = m.G1
	if d2 == 0 {
		goto aW
	}
	aI = aH
aX:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 11) != 0 {
		goto aY
	}
	a9 = P
aZ:
	d7 = m.G1
	if d7 == 0 {
		goto a0
	}
	ce = aI
a1:
	cf = ce
	ba = a9
a2:
	ec = m.G1
	if ec == 0 {
		goto a3
	}
	aJ = cf
a4:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 12) != 0 {
		goto a5
	}
a6:
	cg = aJ
	bb = ba
a7:
	eg = m.G1
	if eg == 0 {
		goto a8
	}
	aK = cg
a9:
	ei = m.G1
	if ei == 0 {
		goto ba
	}
	aL = aK
bb:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 13) != 0 {
		goto bc
	}
	bc = C
bd:
	en = m.G1
	if en == 0 {
		goto be
	}
	ci = aL
bf:
	cj = ci
	ck = bc
bg:
	es = m.G1
	if es == 0 {
		goto bh
	}
	bd = cj
bi:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 14) != 0 {
		goto bj
	}
bk:
	cl = p
bl:
	ew = m.G1
	if ew == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 40
	cr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = cs
	t = cB
	u = ct
	A = cu
	v = cv
	be = cw
	bf = cx
	aM = cy
	bg = cz
	B = cA
	goto f
a:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = o
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = n
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 40
	m.StepsLeft = b
	return 0
g:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	d = cI
	goto h
i:
	bh = m.G0
	bi = bh - 16
	m.G0 = bi
	bj = bh
	H = bi
	goto j
k:
	if c != 0 {
		bk = 0
		ag = base.B2i32(v == bk)
		Q = bk
		goto l
	}
	cl = 0
	goto bl
m:
	if ag != 0 {
		T = t
		U = u
		V = A
		W = v
		X = ag
		Y = Q
		Z = aM
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bl)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+28))
	ah = cN
	q = bl
	goto n
o:
	m.StepsLeft = b - 1
	cP = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, q, 4)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		f = t
		g = u
		h = A
		i = v
		j = ah
		k = Q
		l = q
		n = B
		o = 0
		goto a
	}
	ai = cP
	goto p
q:
	if ai != 0 {
		aS = t
		aa = u
		ab = A
		aT = v
		p = ai
		e = Q
		al = q
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if bn == 0 {
		goto bn
	}
bo:
	aN = bn
	R = 0
	goto r
bn:
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(cS)
	goto bo
s:
	S = 0
	m.StepsLeft = b - 1
	cU = Fn2471(m, c, t, S, S, S, u, A, v, S, S)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cV = m.G1
	if cV == bo {
		f = t
		g = u
		h = A
		i = v
		j = aN
		k = R
		l = q
		n = B
		o = bo
		goto a
	}
	w = cU
	goto t
u:
	if w != 0 {
		aS = t
		aa = u
		ab = A
		aT = v
		p = w
		e = R
		al = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = -1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aj != 0 {
		cX = *(*int32)(unsafe.Add(a, uint32(aj)+40))
		ak = H + 12
		D = cX
		I = aj
		E = aO
		goto v
	}
	T = t
	U = u
	V = aj
	W = aO
	X = w
	Y = 1
	Z = q
	goto b
w:
	m.StepsLeft = b - 1
	cZ = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, E, 10, ak)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		f = ak
		g = D
		h = I
		i = E
		j = w
		k = R
		l = q
		n = B
		o = 2
		goto a
	}
	bp = cZ
	goto x
y:
	aP = 1
	bq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c2 = base.B2i32(bq != aP)
	if bq != aP {
		T = c2
		U = D
		V = I
		W = E
		X = w
		Y = aP
		Z = q
		goto b
	}
	br = 0
	cm = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bs = base.B2i32(cm < 0)
	if cm < 0 {
		T = bs
		U = D
		V = I
		W = E
		X = w
		Y = br
		Z = q
		goto b
	}
	aQ = bs
	aR = br
	goto z
A:
	m.StepsLeft = b - 1
	Fn2606(m, c, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		f = aQ
		g = D
		h = I
		i = E
		j = w
		k = aR
		l = q
		n = B
		o = 3
		goto a
	}
	goto B
C:
	bt = X
	goto D
E:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	aU = base.B2i32(bu == 2)
	am = bu
	goto F
G:
	if aU == 0 {
		goto bp
	}
bq:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = base.B2i32(bw <= 0)
	aV = bw
	goto H
bp:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	c8 = base.B2i32(bv == 0)
	if bv == 0 {
		bU = c8
		a2 = aa
		a3 = ab
		bV = am
		a4 = al
		a5 = B
		goto ak
	}
	goto bq
I:
	if an != 0 {
		bR = an
		aY = aa
		aZ = ab
		af = am
		a0 = aV
		a1 = B
		goto ah
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = 0
	by = bx
	bz = da
	bA = bx
	goto J
L:
	bD = *(*int32)(unsafe.Add(a, uint32(ao+F)))
	J = bD
	K = base.B2i32(bD == 0)
	goto M
N:
	if K != 0 {
		as = ao
		ae = ad
		goto ac
	}
	dd = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = base.B2i32(dd == 0)
	goto O
P:
	if ap != 0 {
		bI = ap
		aX = ad
		goto V
	}
	df = *(*int32)(unsafe.Add(a, _consts[15]))
	aq = df
	goto Q
R:
	m.StepsLeft = b - 1
	dh = m.T0[aq].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		f = J
		g = ac
		h = aq
		i = F
		j = p
		k = e
		l = ad
		n = K
		o = 4
		goto a
	}
	aW = dh
	goto S
T:
	dk = 20090600
	bE = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bE - aW
	dl = 20090636
	dm = *(*int32)(unsafe.Add(a, _consts[17]))
	bF = dm - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = bF
	bG = bF
	bH = bE
	goto U
W:
	do = *(*int32)(unsafe.Add(a, _consts[18]))
	ar = do
	goto X
Y:
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		f = J
		g = ac
		h = ar
		i = F
		j = p
		k = e
		l = aX
		n = K
		o = 5
		goto a
	}
	goto Z
aa:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bJ = dt
	bK = ds
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(as+F))) = 0
	bL = F + 4
	at = ac + 1
	bM = base.B2i32(at < ae)
	if at < ae {
		bB = bM
		ac = at
		ao = as
		F = bL
		ad = ae
		bC = K
		goto K
	}
	bN = bM
	bO = at
	bP = bL
	goto ae
af:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	bQ = dw
	goto ag
ai:
	bS = base.B2i32(af&255 == 2)
	if af&255 == 2 {
		bY = bS
		x = aY
		bZ = aZ
		b0 = af
		y = a0
		z = a1
		goto ap
	}
	bT = bS
	goto aj
al:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(bW)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+64))
	au = dA
	av = bW
	goto am
an:
	m.StepsLeft = b - 1
	dC = m.T0[au].(func(*base.Module, int32, int32) int32)(m, av, e)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		f = au
		g = a2
		h = a3
		i = av
		j = p
		k = e
		l = a4
		n = a5
		o = 6
		goto a
	}
	bX = dC
	goto ao
aq:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aw = base.B2i32(b2 == 0)
	L = b2
	N = b1
	goto ar
as:
	if aw != 0 {
		b4 = aw
		goto ay
	}
	dG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ax = dG
	goto at
au:
	m.StepsLeft = b - 1
	dI = m.T0[ax].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		f = ax
		g = x
		h = L
		i = N
		j = p
		k = e
		l = y
		n = z
		o = 7
		goto a
	}
	b3 = dI
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	goto ax
az:
	ay = b4
	goto aA
aB:
	if ay != 0 {
		a7 = ay
		P = L
		a8 = N
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[19]))
	az = base.B2i32(b5 == 0)
	aA = b5
	goto aC
aD:
	b6 = dN
	goto aE
aF:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(d == 8) != 0 {
		goto br
	}
bs:
	goto aG
br:
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = az
		g = x
		h = L
		i = aA
		j = p
		k = e
		l = y
		n = z
		o = 8
		goto a
	}
	goto bs
aH:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+28))
	aB = base.B2i32(b8 == 0)
	O = b8
	aC = b7
	goto aI
aJ:
	if aB != 0 {
		ca = aB
		goto aN
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aD = dS
	goto aK
aL:
	m.StepsLeft = b - 1
	dU = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, aC, aD, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		f = aD
		g = x
		h = O
		i = aC
		j = p
		k = e
		l = y
		n = z
		o = 9
		goto a
	}
	b9 = dU
	goto aM
aO:
	aE = *(*int32)(unsafe.Add(a, _consts[20]))
	cb = base.B2i32(aE == 0)
	if aE == 0 {
		a7 = cb
		P = O
		a8 = aE
		goto d
	}
	a6 = cb
	aF = aE
	goto aP
aQ:
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = a6
		g = x
		h = O
		i = aF
		j = p
		k = e
		l = y
		n = z
		o = 10
		goto a
	}
	goto aR
aS:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = base.B2i32(cc == 0)
	C = cc
	goto aT
aU:
	if aG != 0 {
		cg = aG
		bb = P
		goto a7
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[14]))
	aH = base.B2i32(d1 == 0)
	goto aV
aW:
	if aH != 0 {
		cf = aH
		ba = P
		goto a2
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[15]))
	aI = d3
	goto aX
aY:
	m.StepsLeft = b - 1
	d5 = m.T0[aI].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		f = aI
		g = x
		h = P
		i = C
		j = p
		k = e
		l = y
		n = z
		o = 11
		goto a
	}
	a9 = d5
	goto aZ
a0:
	d8 = 20090600
	d9 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = d9 - a9
	ea = 20090636
	eb = *(*int32)(unsafe.Add(a, _consts[17]))
	cd = eb - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = cd
	ce = cd
	goto a1
a3:
	ed = *(*int32)(unsafe.Add(a, _consts[18]))
	aJ = ed
	goto a4
a5:
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		f = aJ
		g = x
		h = ba
		i = C
		j = p
		k = e
		l = y
		n = z
		o = 12
		goto a
	}
	goto a6
a8:
	eh = *(*int32)(unsafe.Add(a, _consts[14]))
	aK = base.B2i32(eh == 0)
	goto a9
ba:
	if aK != 0 {
		cj = aK
		ck = C
		goto bg
	}
	ej = *(*int32)(unsafe.Add(a, _consts[15]))
	aL = ej
	goto bb
bc:
	m.StepsLeft = b - 1
	el = m.T0[aL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		f = aL
		g = x
		h = bb
		i = C
		j = p
		k = e
		l = y
		n = z
		o = 13
		goto a
	}
	bc = el
	goto bd
be:
	eo = 20090600
	ep = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ep - bc
	eq = 20090636
	er = *(*int32)(unsafe.Add(a, _consts[17]))
	ch = er - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = ch
	ci = ch
	goto bf
bh:
	et = *(*int32)(unsafe.Add(a, _consts[18]))
	bd = et
	goto bi
bj:
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		f = bd
		g = x
		h = bb
		i = ck
		j = p
		k = e
		l = y
		n = z
		o = 14
		goto a
	}
	goto bk
bm:
	m.G0 = H + 16
	m.StepsLeft = b
	return cl
}
func Fn2956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, cp, cq, cr, cs, ct, v, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, S, ab, i, w, aS, aT, u, bf, bg, aU, bh, cF, cG, cH int32
	var cI, cJ, cK, cL, g, cM, cN, T, bi, c, U, ac, cO, bj, bk, cP int32
	var cQ, f, cR, cS, cT, ap, aV, cU, bl, cV, cW, d, bm, cX, cY, cZ int32
	var c0, c1, bn, bo, aq, ad, c2, c3, c4, ar, c5, as, c6, c7, at, c8 int32
	var c9, au, da, bp, db, dc, bq, br, av, ae, N, dd, bs, de, O, aw int32
	var df, dg, dh, x, di, dj, bt, bu, aW, aX, dk, bv, V, af, ax, bw int32
	var bx, dl, by, bz, bA, dm, bB, bC, bD, bE, bF, bG, bH, aY, aZ, e int32
	var ag, A, dn, do, bI, C, ay, dp, dq, dr, ds, bJ, h, H, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, az, dF, dG, aA, dH, dI int32
	var dJ, a0, dK, dL, dM, dN, dO, bK, bL, bM, dP, dQ, aB, dR, dS, y int32
	var P, Q, D, E, dT, aC, dU, dV, dW, dX, dY, ah, dZ, d0, d1, d2 int32
	var d3, I, ai, bN, a1, aD, d4, d5, d6, d7, d8, d9, ea, a2, eb, ec int32
	var aE, ed, bO, ee, bP, bQ, a3, ef, bR, eg, eh, bS, J, ei, a4, ej int32
	var ek, a5, bT, bU, bV, el, bW, bX, a6, aF, bY, em, en, eo, bZ, ep int32
	var aG, aH, b0, b1, eq, er, b2, es, b3, et, a7, eu, ev, aj, b4, b5 int32
	var b6, b7, b8, b9, ew, ex, ey, ez, eA, eB, ak, eC, eD, eE, eF, eG int32
	var ca, aI, a8, eH, eI, eJ, eK, eL, cb, al, aJ, W, eM, eN, eO, aK int32
	var eP, eQ, eR, eS, eT, eU, a9, eV, am, eW, eX, eY, eZ, e0, X, e1 int32
	var e2, e3, e4, e5, e6, K, R, aL, cc, cd, ce, e7, e8, e9, fa, fb int32
	var fc, fd, aM, fe, aN, ff, fg, fh, fi, cf, fj, an, aO, aP, cg, fk int32
	var ch, fl, ci, cj, fm, fn, ba, fo, aQ, fp, ck, fq, Y, cl, cm, fr int32
	var fs, aR, ft, cn, fu, fv, fw, bb, fx, co, fy, bc, bd, be, fz, fA int32
	var fB, fC, fD, fE, Z, fF, fG, fH, fI, fJ, j, k, l, n, o, p int32
	var q, r, s, fK, fL, fM, fN, fO, fP, z, fQ, fR, fS int32
	var fT, L, F, ao, B, G, t int64
	_, _ = dL, dN
	aa = 0
	cp = m.G1
	if cp == 2 {
		goto j
	}
	S = l0
	ab = l1
	i = l2
	w = l3
	aS = l4
	aT = l5
	u = l6
	bf = aa
	bg = aa
	aU = aa
	bh = aa
	L = 0
k:
	cF = m.G1
	if cF == 2 {
		goto l
	}
	g = aa
m:
	cM = m.G1
	if cM == 0 {
		goto n
	}
	c = bf
	U = bg
	ac = bh
o:
	cO = m.G1
	bj = 0
	if base.B2i32(cO == bj)|base.B2i32(g == bj) != 0 {
		goto p
	}
	f = aU
q:
	cR = m.G1
	if cR == 0 {
		goto r
	}
	ap = S
	aV = ab
s:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	cW = m.G1
	if cW == 0 {
		goto c
	}
	d = ap
	bm = aV
v:
	cX = m.G1
	if cX == 0 {
		goto w
	}
	aq = bm
	ad = ac
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	ar = aq
z:
	c5 = m.G1
	if c5 != 0 {
		goto A
	}
	as = base.B2i32(u == 0)
B:
	c6 = m.G1
	if c6 == 0 {
		goto C
	}
	at = as
D:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	au = at
G:
	da = m.G1
	if ar != 0 {
		goto H
	}
	bp = 1
I:
	if bp == 0 {
		goto c
	}
	db = m.G1
	if db == 0 {
		goto J
	}
	av = ar
	ae = u
	N = ad
K:
	dd = m.G1
	if dd == 0 {
		goto L
	}
	O = av
	aw = au
	ao = L
M:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	x = aw
O:
	di = m.G1
	if di == 0 {
		goto P
	}
	bE = O
	bF = w
	bG = ae
	bH = N
Q:
	aY = bE
	aZ = bF
	e = bG
	ag = x
	A = bH
	B = ao
g:
	dn = m.G1
	if dn == 0 {
		goto R
	}
	C = aY
	ay = aZ
S:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
U:
	dr = m.G1
	if dr == 0 {
		goto V
	}
	h = ay
	H = ag
W:
	dt = m.G1
	if dt == 0 {
		goto X
	}
Y:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
aa:
	dC = m.G1
	if dC == 0 {
		y = C
		P = h
		Q = e
		D = H
		E = A
		G = B
		goto b
	}
h:
	dD = m.G1
	if dD == 0 {
		goto ab
	}
	az = h
ac:
	dF = m.G1
	if dF == 0 {
		goto ad
	}
	aA = az
ae:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
	a0 = aA
ag:
	dK = m.G1
	if dK == 0 {
		goto ah
	}
	bL = a0
ai:
	bM = bL
aj:
	dP = m.G1
	if dP == 0 {
		goto ak
	}
	aB = bM
al:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
an:
	y = C
	P = aB
	Q = e
	D = H
	E = A
	G = B
b:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
ap:
	eG = m.G1
	if eG == 0 {
		goto aq
	}
	aI = P
	a8 = Q
ar:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(g == 10) != 0 {
		goto as
	}
at:
	eJ = m.G1
	if eJ == 0 {
		goto au
	}
	al = i
	aJ = aI
	W = a8
av:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 11) != 0 {
		goto aw
	}
	aK = aJ
ax:
	eP = m.G1
	if eP == 0 {
		goto ay
	}
az:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(g == 12) != 0 {
		goto aA
	}
aB:
	eT = m.G1
	if eT == 0 {
		goto aC
	}
	a9 = y
aD:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 13) != 0 {
		goto aE
	}
c:
	fJ = m.G1
	if fJ == 0 {
		goto aF
	}
aG:
	m.StepsLeft = b
	return
j:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 52
	ct = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+36))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+40))
	fT = *(*int64)(unsafe.Add(a, uint32(v)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	S = cu
	ab = cE
	i = cv
	w = cw
	aS = cx
	aT = cy
	u = cz
	bf = cA
	bg = cB
	aU = cD
	bh = cC
	L = fT
	goto k
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = s
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(z)+44)) = t
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 52
	m.StepsLeft = b
	return
l:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	g = cL
	goto m
n:
	cN = m.G0
	T = cN - 176
	m.G0 = T
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = bi
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = bi
	c = T
	U = T + 76
	ac = T + 72
	goto o
p:
	bk = 1
	m.StepsLeft = b - 1
	cP = Fn3179(m, S, ab, U, ac, bk)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == bk {
		j = S
		k = ab
		l = i
		n = w
		o = u
		p = U
		q = aU
		r = ac
		t = L
		s = 0
		goto a
	}
	f = cP
	goto q
r:
	if f != 0 {
		d = S
		bm = ab
		goto v
	}
	cS = base.B2i32(u == 0)
	if u == 0 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(S)))
	ap = cT
	aV = cS
	goto s
t:
	m.StepsLeft = b - 1
	Fn2166(m, ap, u)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cV = m.G1
	if cV == bl {
		j = ap
		k = aV
		l = i
		n = w
		o = u
		p = U
		q = f
		r = ac
		t = L
		s = bl
		goto a
	}
	goto u
w:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	if c1 == bn {
		goto aH
	}
	bo = 327684
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c + 80
	aq = c + 140
	ad = bn
	goto x
aH:
	bo = 65540
	goto aI
y:
	m.StepsLeft = b - 1
	c3 = Fn2983(m, aq, u)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = d
		k = aq
		l = i
		n = w
		o = u
		p = U
		q = f
		r = ad
		t = L
		s = 2
		goto a
	}
	ar = c3
	goto z
A:
	as = U
	goto B
C:
	if as != 0 {
		au = as
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	at = c7
	goto D
E:
	m.StepsLeft = b - 1
	Fn2166(m, at, u)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = d
		k = ar
		l = i
		n = w
		o = u
		p = at
		q = f
		r = ad
		t = L
		s = 3
		goto a
	}
	goto F
H:
	bp = da
	goto I
J:
	if w != 0 {
		bq = 0
		br = *(*int32)(unsafe.Add(a, uint32(w)))
		av = base.B2i32(br == bq)
		ae = bq
		N = br
		goto K
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	y = dc
	P = w
	Q = u
	D = au
	E = ad
	G = L
	goto b
L:
	if av != 0 {
		aY = av
		aZ = w
		e = ae
		ag = au
		A = N
		B = L
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bs
	aw = de
	ao = base.I64_extend_i32_u(bs) + 1
	goto M
N:
	m.StepsLeft = b - 1
	dg = Fn2190(m, aw, ao)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = d
		k = O
		l = i
		n = w
		o = ae
		p = aw
		q = f
		r = N
		t = ao
		s = 4
		goto a
	}
	x = dg
	goto O
P:
	dj = base.B2i32(x == 0)
	if x == 0 {
		aY = O
		aZ = dj
		e = ae
		ag = x
		A = N
		B = ao
		goto g
	}
	bt = 0
	bu = base.B2i32(O == bt)
	if bu == bt {
		goto aJ
	}
aK:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(O+x))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	dk = int32(*(*int8)(unsafe.Add(a, uint32(aX)+uint32(_consts[21]))))
	bv = base.B2i32(aW <= dk)
	if bv == aW {
		goto aL
	}
	bB = bv
	bC = bu
	bD = N
aM:
	bE = bB
	bF = bC
	bG = x
	bH = bD
	goto Q
aJ:
	base.MemoryCopy(m, x, N, O)
	goto aK
aL:
	if aX == 91 {
		goto aN
	}
	V = aX
aO:
	af = x
	ax = 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ax+x))))
	if bw == V {
		goto aQ
	}
	by = bw
	bz = ax
aR:
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(by)
	bA = 1
	af = af + bA
	ax = bz + bA
	goto aP
aN:
	V = 93
	goto aO
aS:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dm)
	bB = af
	bC = V
	bD = V
	goto aM
aQ:
	bx = ax + 1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(x+bx))))
	if V != dl {
		goto aS
	}
	by = V
	bz = bx
	goto aR
R:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	bI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = do
	C = bI
	ay = c + 48
	goto S
T:
	m.StepsLeft = b - 1
	Fn2990(m, d, 16971471, ay)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = d
		k = C
		l = i
		n = ay
		o = e
		p = ag
		q = f
		r = A
		t = B
		s = 5
		goto a
	}
	goto U
V:
	ds = base.B2i32(e == 0)
	if e == 0 {
		y = C
		P = ds
		Q = e
		D = ag
		E = A
		G = B
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	h = bJ
	H = base.B2i32(bJ == 0)
	goto W
X:
	if H != 0 {
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(du) <= uint32(e) {
		goto aT
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(dv) <= uint32(e) {
		goto aU
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(e) < uint32(dx)) {
		dy = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = dy
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = e
		y = C
		P = h
		Q = e
		D = H
		E = A
		G = B
		goto b
	}
aT:
	dz = *(*int32)(unsafe.Add(a, uint32(h)+552))
	if dz == 0 {
		goto h
	}
	goto Y
aU:
	dw = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = e
	y = C
	P = h
	Q = e
	D = H
	E = A
	G = B
	goto b
Z:
	m.StepsLeft = b - 1
	Fn2165(m, h, e)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = d
		k = C
		l = i
		n = h
		o = e
		p = H
		q = f
		r = A
		t = B
		s = 6
		goto a
	}
	goto aa
ab:
	dE = *(*int32)(unsafe.Add(a, _consts[14]))
	az = base.B2i32(dE == 0)
	goto ac
ad:
	if az != 0 {
		bM = az
		goto aj
	}
	dG = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = dG
	goto ae
af:
	m.StepsLeft = b - 1
	dI = m.T0[aA].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		j = d
		k = C
		l = i
		n = aA
		o = e
		p = H
		q = f
		r = A
		t = B
		s = 7
		goto a
	}
	a0 = dI
	goto ag
ah:
	dL = 20090600
	dM = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = dM - a0
	dN = 20090636
	dO = *(*int32)(unsafe.Add(a, _consts[17]))
	bK = dO - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = bK
	bL = bK
	goto ai
ak:
	dQ = *(*int32)(unsafe.Add(a, _consts[18]))
	aB = dQ
	goto al
am:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		j = d
		k = C
		l = i
		n = aB
		o = e
		p = H
		q = f
		r = A
		t = B
		s = 8
		goto a
	}
	goto an
ao:
	aC = 0
	dU = m.G1
	if dU == 2 {
		goto aV
	}
	I = d
	ai = f
	bN = aC
	a1 = aC
	aD = aC
aW:
	d4 = m.G1
	if d4 == 2 {
		goto aX
	}
	a2 = aC
aY:
	eb = m.G1
	if eb == 0 {
		goto aZ
	}
	aE = bN
a0:
	ed = m.G1
	if ed == 0 {
		goto a1
	}
	a3 = aE
a2:
	ef = m.G1
	bR = 0
	if base.B2i32(ef == bR)|base.B2i32(a2 == bR) != 0 {
		goto a3
	}
	bS = a3
a4:
	J = bS
a5:
	ei = m.G1
	if ei == 0 {
		goto a6
	}
	a6 = I
	aF = a1
	bY = aD
a7:
	em = m.G1
	en = m.G1
	if en != 0 {
		goto a8
	}
	if a6 != 0 {
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+108))
	ep = *(*int32)(unsafe.Add(a, uint32(J)+112))
	aG = bZ
	aH = eo
	b0 = base.B2i32(bZ < ep)
a9:
	if b0 != 0 {
		goto ba
	}
	b1 = 1
bb:
	if b1 != 0 {
		goto bc
	}
	a7 = aG
bd:
	eu = m.G1
	if eu == 0 {
		goto be
	}
d:
	eF = m.G1
	if eF == 1 {
		j = d
		k = y
		l = i
		n = P
		o = Q
		p = D
		q = f
		r = E
		t = G
		s = 9
		goto a
	}
	goto ap
aV:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	I = dZ
	ai = d3
	bN = d0
	a1 = d1
	aD = d2
	goto aW
i:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = b9
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = b5
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = b8
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 20
	goto d
aX:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	a2 = ea
	goto aY
aZ:
	ec = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aE = ec
	goto a0
a1:
	if aE != 0 {
		J = aE
		goto a5
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)+112))
	if bO == 0 {
		goto bf
	}
	bQ = bO
bg:
	a3 = bQ
	goto a2
bf:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(I)+27)))
	bP = ee | 128
	*(*uint16)(unsafe.Add(a, uint32(I)+27)) = uint16(bP)
	bQ = bP
	goto bg
a3:
	m.StepsLeft = b - 1
	eg = Fn2390(m, I)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		b5 = I
		b6 = a3
		b7 = a1
		b8 = aD
		b9 = 0
		goto i
	}
	bS = eg
	goto a4
a6:
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)+60))
	if a4 == 0 {
		goto bh
	}
	ej = *(*int32)(unsafe.Add(a, uint32(I)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	a5 = ek + 12
	bT = -1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = bT + 1
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	el = base.B2i32(a4 != bV)
	if a4 != bV {
		a5 = a5 + 16
		bT = bU
		goto bi
	}
	bW = bU
	bX = el
bj:
	a6 = base.B2i32(J == 0)
	aF = bW
	bY = bX
	goto a7
bh:
	bW = -32768
	bX = aD
	goto bj
a8:
	aG = a6
	aH = bY
	b0 = ai
	goto a9
ba:
	b1 = em
	goto bb
bc:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(a2 == 1) != 0 {
		goto bk
	}
	b3 = aG
bl:
	et = m.G1
	if et == 0 {
		goto d
	}
	a7 = b3
	goto bd
bk:
	m.StepsLeft = b - 1
	er = Fn2405(m, J, 148, aH, aF, 0)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	es = m.G1
	if es == b2 {
		b5 = aG
		b6 = J
		b7 = aF
		b8 = aH
		b9 = b2
		goto i
	}
	b3 = er
	goto bl
be:
	*(*int32)(unsafe.Add(a, uint32(J)+108)) = a7 + 1
	ev = *(*int32)(unsafe.Add(a, uint32(J)+104))
	aj = ev + a7*20
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aj))) = 148
	goto d
aq:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19
	aI = c + 16
	a8 = ca
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2990(m, d, 16930392, aI)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = d
		k = y
		l = i
		n = aI
		o = a8
		p = D
		q = f
		r = E
		t = G
		s = 10
		goto a
	}
	goto at
au:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+204))
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	al = eL - cb
	aJ = eK
	W = cb
	goto av
aw:
	m.StepsLeft = b - 1
	eN = Fn3175(m, aJ, W, al)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		j = d
		k = y
		l = al
		n = aJ
		o = W
		p = D
		q = f
		r = E
		t = G
		s = 11
		goto a
	}
	aK = eN
	goto ax
ay:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2990(m, d, 16873965, c)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		j = d
		k = y
		l = al
		n = aK
		o = W
		p = D
		q = f
		r = E
		t = G
		s = 12
		goto a
	}
	goto aB
aC:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a9 = eU
	goto aD
aE:
	am = 0
	eW = m.G1
	if eW == 2 {
		goto bm
	}
	K = d
	R = a9
	aL = 4
	cc = am
	cd = am
	ce = am
bn:
	e7 = m.G1
	if e7 == 2 {
		goto bo
	}
	aM = am
bp:
	fe = m.G1
	if fe != 0 {
		goto bq
	}
	aN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aN == 0 {
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(fg+R<<4)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	cf = *(*int32)(unsafe.Add(a, uint32(aN)+108))
	fj = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	an = aN
	aO = cf
	aP = fi + 1
	cg = base.B2i32(cf < fj)
br:
	fk = m.G1
	ch = 0
	if cg&base.B2i32(fk == ch) == ch {
		goto bs
	}
	aQ = an
bt:
	fp = m.G1
	if fp == 0 {
		goto bu
	}
	cl = aQ
bv:
	cm = cl
bw:
	fr = m.G1
	if fr == 0 {
		goto bx
	}
	aR = cm
by:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aM == 1) != 0 {
		goto bz
	}
bA:
	fv = m.G1
	if fv == 0 {
		goto bB
	}
	bb = K
bC:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(aM == 2) != 0 {
		goto bD
	}
e:
	fI = m.G1
	if fI == 1 {
		j = d
		k = a9
		l = al
		n = aK
		o = W
		p = D
		q = f
		r = E
		t = G
		s = 13
		goto a
	}
	goto c
bm:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 24
	e0 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	K = e1
	R = e2
	aL = e3
	cc = e4
	cd = e6
	ce = e5
	goto bn
f:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = be
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bc
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aO
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 24
	goto e
bo:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	aM = fd
	goto bp
bq:
	an = cc
	aO = cd
	aP = ce
	cg = am
	goto br
bs:
	fl = m.G1
	ci = 0
	if base.B2i32(fl == ci)|base.B2i32(aM == ci) != 0 {
		goto bE
	}
	ba = an
bF:
	fo = m.G1
	if fo == 0 {
		cm = ba
		goto bw
	}
	aQ = ba
	goto bt
bE:
	cj = 1
	m.StepsLeft = b - 1
	fm = Fn2405(m, an, 101, R, cj, aP)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == cj {
		bc = K
		bd = an
		be = 0
		goto f
	}
	ba = fm
	goto bF
bu:
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(aQ)+108)) = aO + ck
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	Y = fq + aO*20
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(Y))) = 101
	cl = Y
	goto bv
bx:
	fs = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aR = fs
	goto by
bz:
	m.StepsLeft = b - 1
	Fn2992(m, aR, R, 0, aL)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fu = m.G1
	if fu == cn {
		bc = K
		bd = aR
		be = cn
		goto f
	}
	goto bA
bB:
	if R == 1 {
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bb = fw
	goto bC
bD:
	co = 1
	m.StepsLeft = b - 1
	Fn2992(m, bb, co, 0, aL)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == co {
		bc = bb
		bd = aR
		be = 2
		goto f
	}
	goto e
aF:
	m.G0 = c + 176
	goto aG
}
func Fn3162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ck, cl, cm, cn, co, h, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, r, t, l, aI, y, bb, bc, N, bd, O, be, bf, cB int32
	var cC, cD, cE, cF, cG, cH, z, cI, cJ, bg, cK, bh, P, e, d, Q int32
	var cL, aJ, aK, ak, cM, cN, al, am, aL, aM, cO, cP, bi, bj, cQ, an int32
	var aN, cR, bk, cS, cT, ao, cU, ap, A, c, R, aq, cV, bl, ar, as int32
	var cW, B, n, f, bm, cX, bn, cY, bo, bp, cZ, bq, br, C, D, bs int32
	var c0, bt, c1, c2, c3, at, au, aO, aP, bu, c4, bv, c5, bw, s, aQ int32
	var c6, aR, bx, k, c7, av, c8, aw, c9, by, ax, da, aS, E, bz, bA int32
	var bB, bC, aT, bD, bE, bF, aU, bG, bH, db, S, aV, F, ay, dc, az int32
	var dd, aA, de, aB, df, aW, G, bI, bJ, bK, bL, aX, bM, bN, bO, aY int32
	var bP, bQ, dg, T, bR, bS, aZ, bT, bU, dh, di, a0, aC, bV, a1, dj int32
	var aD, bW, dk, a2, U, V, a3, dl, bX, bY, bZ, dm, b0, b1, b2, dn int32
	var b3, W, H, I, do, X, J, Y, a4, b4, b5, b6, b7, dp, K, a5 int32
	var Z, j, L, dq, dr, b8, ds, a6, dt, b9, du, ca, dv, cb, aE, g int32
	var dw, dx, dy, dz, dA, dB, cc, cd, a7, dC, dD, dE, a8, dF, dG, aF int32
	var dH, dI, aG, dJ, dK, dL, a9, dM, dN, dO, dP, dQ, ce, cf, cg, ch int32
	var dR, dS, ba, dT, dU, dV, u, v, w, dW, ci, o, p, dX, aa, ab int32
	var ac, ad, ae, af, ag, ah, dY, dZ, d0, d1, d2, d3, i, d4, d5, d6 int32
	var cj int32
	var d7, ai, aH, x, aj int64
	_, _ = dN, dP
	q = 0
	ck = m.G1
	if ck == 2 {
		goto l
	}
	r = l0
	t = l1
	l = l2
	aI = l3
	y = l4
	bb = q
	bc = q
	N = q
	bd = q
	O = q
	be = q
	bf = q
	ai = 0
m:
	cB = m.G1
	if cB == 2 {
		goto n
	}
	z = q
o:
	cI = m.G1
	if cI == 0 {
		goto p
	}
	P = bb
	e = bd
	d = be
	Q = bf
q:
	cL = m.G1
	if cL == 0 {
		goto r
	}
	an = P
	aN = bc
	aH = ai
s:
	cR = m.G1
	bk = 0
	if base.B2i32(cR == bk)|base.B2i32(z == bk) != 0 {
		goto t
	}
	ao = aN
u:
	cU = m.G1
	if cU == 0 {
		goto v
	}
w:
	ap = y
	A = an
	c = ao
	R = N
	aq = O
	x = aH
j:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	ar = ap
	as = aq
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	K = t
	a5 = ar
	Z = A
	j = R
	L = as
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
	a6 = a5
C:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(z == 1) != 0 {
		goto D
	}
E:
	ca = a6
F:
	dv = m.G1
	if dv == 0 {
		goto G
	}
	aE = r
	g = ca
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	a7 = aE
J:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(z == 2) != 0 {
		goto K
	}
L:
	dE = m.G1
	if dE == 0 {
		o = j
		p = d
		goto a
	}
	a8 = a7
k:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	aF = a8
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	aG = aF
P:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(z == 3) != 0 {
		goto Q
	}
	a9 = g
R:
	dM = m.G1
	if dM == 0 {
		goto S
	}
	cf = aG
T:
	cg = cf
	ch = a9
U:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	ba = cg
W:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(z == 4) != 0 {
		goto X
	}
Y:
	dV = m.G1
	if dV == 0 {
		o = j
		p = d
		goto a
	}
	u = j
	v = L
	w = d
b:
	dW = m.G1
	if dW == 0 {
		goto Z
	}
	ci = u
aa:
	o = ci
	p = w
a:
	dX = m.G1
	if dX == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 56
	co = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+44))
	d7 = *(*int64)(unsafe.Add(a, uint32(h)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = cp
	t = cA
	l = cq
	aI = cr
	y = cs
	bb = ct
	bc = cu
	N = cv
	bd = cw
	O = cx
	be = cy
	bf = cz
	ai = d7
	goto m
c:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ah
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = Q
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = aj
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 56
	m.StepsLeft = b
	return 0
n:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	z = cH
	goto o
p:
	cJ = m.G0
	bg = cJ - 16
	m.G0 = bg
	cK = *(*int32)(unsafe.Add(a, uint32(l)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+20))
	P = base.B2i32(bh != 1)
	e = bh
	d = bg
	Q = cK
	goto q
r:
	if P == 0 {
		goto ac
	}
	if y == 0 {
		goto ad
	}
	bj = e << 2
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	an = cQ
	aN = bj
	aH = base.I64_extend_i32_u(bj)
	goto s
ac:
	aJ = 0
	aK = int32(*(*int16)(unsafe.Add(a, uint32(t)+32)))
	if aK < aJ {
		ap = aK
		A = P
		c = aJ
		R = N
		aq = O
		x = ai
		goto j
	}
	ak = 0
	if Q == ak {
		o = ak
		p = d
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+aK*12)))
	al = cN
	am = Q
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if aL == aM {
		goto af
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[22]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[22]))))
	if cO != cP {
		ap = al
		A = am
		c = aJ
		R = ak
		aq = aM
		x = ai
		goto j
	}
ag:
	bi = 1
	al = al + bi
	am = am + bi
	goto ae
af:
	if aL == 0 {
		o = ak
		p = d
		goto a
	}
	goto ag
ad:
	ap = y
	A = P
	c = 0
	R = N
	aq = O
	x = ai
	goto j
t:
	m.StepsLeft = b - 1
	cS = Fn2190(m, an, aH)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aa = r
		ab = t
		ac = y
		ad = an
		ae = aN
		af = N
		ag = O
		aj = aH
		ah = 0
		goto c
	}
	ao = cS
	goto u
v:
	if ao != 0 {
		*(*int32)(unsafe.Add(a, uint32(y))) = ao
		goto w
	}
	o = 1
	p = d
	goto a
x:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = base.B2i32(bl == 0)
	as = bl
	goto y
z:
	if ar == 0 {
		goto ah
	}
	b4 = ar
	b5 = A
	b6 = as
ai:
	b7 = 1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	K = dp & b7
	a5 = b4
	Z = b5
	j = b7
	L = b6
	goto A
ah:
	B = A
	n = R
	f = as
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	cX = base.B2i32(e != bm)
	if e != bm {
		X = cX
		J = B
		Y = n
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	cY = base.B2i32(bn == 0)
	if bn == 0 {
		X = cY
		J = B
		Y = n
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bo != 0 {
		X = bo
		J = B
		Y = n
		goto d
	}
	if Q != 0 {
		goto ak
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(f)+55)))
	cZ = base.B2i32(bp&3 != 2)
	if bp&3 != 2 {
		X = cZ
		J = B
		Y = n
		goto d
	}
	if c == 0 {
		u = n
		v = f
		w = d
		goto b
	}
	if e <= 0 {
		u = n
		v = f
		w = d
		goto b
	}
	bq = e & 3
	br = 0
	if 4 <= uint32(e) {
		goto al
	}
	au = br
am:
	aO = c + au<<2
	aP = l + au<<3 + 36
	bu = bq
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = c4
	bv = bu - 1
	if bv != 0 {
		aO = aO + 4
		aP = aP + 8
		bu = bv
		goto an
	}
	u = au
	v = f
	w = d
	goto b
ao:
	b4 = X
	b5 = J
	b6 = a4
	goto ai
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a4 != 0 {
		B = J
		n = Y
		f = a4
		goto aj
	}
	goto ao
e:
	do = base.B2i32(e == I)
	if e == I {
		u = H
		v = f
		w = d
		goto b
	}
	X = do
	J = W
	Y = H
	goto d
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = n
	s = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(c5+s<<1))))
	if aQ < 0 {
		W = aQ
		H = bw
		I = s
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aR = c6 + aQ*12
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+10)))
	if bx&512 != 0 {
		goto ar
	}
	aZ = 0
as:
	if aZ != 0 {
		goto at
	}
	bT = 19320333
au:
	bU = s << 2
	dh = *(*int32)(unsafe.Add(a, uint32(f)+32))
	di = *(*int32)(unsafe.Add(a, uint32(bU+dh)))
	a0 = bT
	aC = di
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bV == a1 {
		goto aw
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[22]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[22]))))
	if b2 != dn {
		W = aC
		H = b2
		I = s
		goto e
	}
ax:
	b3 = 1
	a0 = a0 + b3
	aC = aC + b3
	goto av
ak:
	if base.B2i32(e <= 0) == 0 {
		goto ap
	}
	W = B
	H = n
	I = 0
	goto e
al:
	C = c
	D = l
	bs = br
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D+36)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	bt = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(D+44)))
	*(*int32)(unsafe.Add(a, uint32(C+bt))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(D+52)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(D+60)))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = c3
	at = bs + bt
	if e&2147483644 != at {
		C = C + 16
		D = D + 32
		bs = at
		goto ay
	}
	if bq == 0 {
		u = at
		v = f
		w = d
		goto b
	}
	au = at
	goto am
ar:
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	if k&3 == 0 {
		E = k
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c7 == 0 {
		goto az
	}
	av = k + 1
	if av&3 == 0 {
		E = av
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if c8 == 0 {
		S = av
		goto g
	}
	aw = k + 2
	if aw&3 == 0 {
		E = aw
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c9 == 0 {
		S = aw
		goto g
	}
	by = 3
	ax = k + by
	if ax&by == 0 {
		E = ax
		goto f
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if da == 0 {
		S = ax
		goto g
	}
	aS = k + 4
	if aS&3 != 0 {
		S = aS
		goto g
	}
	E = aS
f:
	bz = E - 5
	bA = E - 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 4
	bC = bz + bB
	aT = bA + bB
	bD = *(*int32)(unsafe.Add(a, uint32(aT)))
	bE = -2139062144
	if (16843008-bD|bD)&bE == bE {
		bz = bC
		bA = aT
		goto aA
	}
	bF = bC
	aU = aT
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 1
	bH = bF + bG
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if db != 0 {
		bF = bH
		aU = aU + bG
		goto aB
	}
	S = bH
g:
	aV = S - k
aC:
	F = k + aV
	if bx&4 != 0 {
		goto aD
	}
	bS = F
aE:
	aZ = bS + 1
	goto as
az:
	aV = 0
	goto aC
aD:
	ay = F + 1
	if ay&3 == 0 {
		G = ay
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dc == 0 {
		goto aF
	}
	az = F + 2
	if az&3 == 0 {
		G = az
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dd == 0 {
		T = az
		goto i
	}
	cj = 3
	aA = F + cj
	if aA&cj == 0 {
		G = aA
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if de == 0 {
		T = aA
		goto i
	}
	aB = F + 4
	if aB&3 == 0 {
		G = aB
		goto h
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if df == 0 {
		T = aB
		goto i
	}
	aW = F + 5
	if aW&3 != 0 {
		T = aW
		goto i
	}
	G = aW
h:
	bI = G - 5
	bJ = G - 4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 4
	bL = bI + bK
	aX = bJ + bK
	bM = *(*int32)(unsafe.Add(a, uint32(aX)))
	bN = -2139062144
	if (16843008-bM|bM)&bN == bN {
		bI = bL
		bJ = aX
		goto aG
	}
	bO = bL
	aY = aX
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = bO + bP
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if dg != 0 {
		bO = bQ
		aY = aY + bP
		goto aH
	}
	T = bQ
i:
	bR = T - ay
aI:
	bS = aV + (bR + k) + 1
	goto aE
aF:
	bR = 0
	goto aI
at:
	bT = aZ
	goto au
aw:
	if a1 != 0 {
		goto ax
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aR)))
	aD = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = l + 36 + aD<<3
	dk = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	a2 = dk
	U = dj
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if V == a3 {
		goto aL
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[22]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[22]))))
	dm = base.B2i32(bY != bZ)
	if bY != bZ {
		goto aM
	}
aN:
	b0 = 1
	a2 = a2 + b0
	U = U + b0
	goto aK
aO:
	W = U
	H = dm
	I = s
	goto e
aM:
	b1 = aD + 1
	if b1 != e {
		aD = b1
		goto aJ
	}
	goto aO
aL:
	if a3 != 0 {
		goto aN
	}
	if c != 0 {
		goto aP
	}
aQ:
	if e == aD {
		W = U
		H = V
		I = s
		goto e
	}
	bX = s + 1
	if bX != e {
		bw = V
		s = bX
		goto aq
	}
	u = V
	v = f
	w = d
	goto b
aP:
	dl = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(c+bU))) = dl
	goto aQ
B:
	if K != 0 {
		ca = a5
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l)))
	b8 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	a6 = b8
	goto C
D:
	m.StepsLeft = b - 1
	Fn2234(m, r, 16981852, d)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	du = m.G1
	if du == b9 {
		aa = r
		ab = K
		ac = a6
		ad = Z
		ae = c
		af = j
		ag = L
		aj = x
		ah = b9
		goto c
	}
	goto E
G:
	if c == 0 {
		o = j
		p = d
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = base.B2i32(cb == 0)
	g = cb
	goto H
I:
	if aE != 0 {
		a8 = aE
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(dx) <= uint32(c) {
		goto aR
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(dy) <= uint32(c) {
		goto aS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(c) < uint32(dA)) {
		dB = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = dB
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = c
		o = j
		p = d
		goto a
	}
aR:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+552))
	cd = base.B2i32(cc == 0)
	if cc == 0 {
		a8 = cd
		goto k
	}
	a7 = cd
	goto J
aS:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = c
	o = j
	p = d
	goto a
K:
	m.StepsLeft = b - 1
	Fn2165(m, g, c)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aa = a7
		ab = K
		ac = g
		ad = Z
		ae = c
		af = j
		ag = L
		aj = x
		ah = 2
		goto c
	}
	goto L
M:
	dG = *(*int32)(unsafe.Add(a, _consts[14]))
	aF = base.B2i32(dG == 0)
	goto N
O:
	if aF != 0 {
		cg = aF
		ch = g
		goto U
	}
	dI = *(*int32)(unsafe.Add(a, _consts[15]))
	aG = dI
	goto P
Q:
	m.StepsLeft = b - 1
	dK = m.T0[aG].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		aa = aG
		ab = K
		ac = g
		ad = Z
		ae = c
		af = j
		ag = L
		aj = x
		ah = 3
		goto c
	}
	a9 = dK
	goto R
S:
	dN = 20090600
	dO = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = dO - a9
	dP = 20090636
	dQ = *(*int32)(unsafe.Add(a, _consts[17]))
	ce = dQ - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = ce
	cf = ce
	goto T
V:
	dS = *(*int32)(unsafe.Add(a, _consts[18]))
	ba = dS
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aa = ba
		ab = K
		ac = ch
		ad = Z
		ae = c
		af = j
		ag = L
		aj = x
		ah = 4
		goto c
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(aI))) = v
	ci = 0
	goto aa
ab:
	m.G0 = p + 16
	m.StepsLeft = b
	return o
}
func Fn3413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dn, do, dp, dq, dr, j, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, e, am, o, bG, bH, bI, bJ, an, Q, ay, dC, dD, dE, dF, dG int32
	var dH, dI, k, dJ, bK, bL, bM, H, az, aW, dK, bN, dL, dM, bO, aX int32
	var aY, aZ, dN, bP, bQ, dO, dP, bR, dQ, dR, bS, h, a0, c, dS, bT int32
	var R, a1, dT, dU, dV, bU, bV, bW, bX, a2, a3, a4, dW, dX, dY, dZ int32
	var d0, d1, bY, d2, d3, aA, aB, d4, d5, d6, d7, d8, d9, ea, eb, bZ int32
	var ec, ed, b0, ee, ef, eg, eh, ei, ej, ek, el, b1, em, en, eo, a5 int32
	var b2, ep, b3, U, ao, d, eq, aC, V, a6, er, b4, b5, b6, aD, I int32
	var aE, es, b7, b8, et, a7, b9, a8, a9, ba, bb, eu, ca, ev, ew, cb int32
	var ex, ey, cc, bc, f, J, K, ez, p, cd, eA, eB, ce, eC, cf, bd int32
	var be, bf, eD, eE, eF, eG, eH, eI, cg, eJ, eK, aF, aG, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, ch, eT, eU, ci, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, cj, e3, e4, e5, bg, e6, ck, W, X, Y, i, F, g, e7, bh int32
	var e8, cl, cm, e9, fa, ap, q, L, fb, aH, fc, cn, fd, fe, bi, ff int32
	var co, bj, fg, cp, bk, fh, fi, fj, r, fk, Z, fl, bl, fm, cq, fn int32
	var fo, fp, fq, fr, cr, fs, ft, aa, bm, fu, fv, fw, fx, fy, fz, fA int32
	var bn, fB, fC, cs, fD, aq, ct, cu, fE, cv, fF, fG, fH, fI, fJ, bo int32
	var fK, cw, fL, l, bp, fM, fN, fO, fP, cx, fQ, cy, bq, fR, cz, fS int32
	var fT, cA, cB, ar, fU, cC, cD, cE, cF, fV, fW, fX, fY, fZ, f0, cG int32
	var f1, f2, f3, f4, f5, cH, br, f6, bs, ab, aI, ac, ad, N, as, f7 int32
	var cI, bt, cJ, cK, cL, cM, bu, bv, cN, aJ, cO, cP, cQ, cR, aK, cS int32
	var at, cT, au, bw, cU, S, bx, cV, by, cW, cX, cY, cZ, bz, bA, aL int32
	var c0, c1, c2, c3, c4, av, c5, bB, bC, ae, f8, c6, c7, c8, c9, da int32
	var bD, db, dc, dd, de, df, dg, dh, di, aw, af, ag, ah, ai, aj, T int32
	var O, f9, aM, ga, gb, gc, aN, aO, ax, aP, aQ, aR, aS, ak, gd, ge int32
	var aT, gf, gg, aU, gh, gi, gj, bE, gk, gl, gm, gn, gp, dj, dk, dl int32
	var dm, gq, gr, bF, gs, gt, s, t, u, v, w, x, y, z, A, B int32
	var C, gu, gv, gw, gx, gy, gz, n, gA, gB, gC int32
	var gD, P, D, al, aV, E int64
	_, _ = gl, gn
	G = 0
	dn = m.G1
	if dn == 2 {
		goto o
	}
	e = l0
	am = l1
	o = l2
	bG = G
	bH = G
	bI = G
	bJ = G
	an = G
	Q = G
	ay = G
	P = 0
p:
	dC = m.G1
	if dC == 2 {
		goto q
	}
	k = G
r:
	dJ = m.G1
	if dJ == 0 {
		goto s
	}
	H = bG
	az = bH
	aW = bI
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	aY = aW
	aZ = bJ
v:
	dN = m.G1
	bP = 0
	if base.B2i32(dN == bP)|base.B2i32(k == bP) != 0 {
		goto w
	}
	bR = aZ
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	bS = H
z:
	h = bS
	a0 = aY
	c = bR
i:
	dS = m.G1
	if dS == 0 {
		goto A
	}
	R = az
	a1 = a0
B:
	dT = m.G1
	if dT == 0 {
		goto C
	}
	a3 = R
	a4 = a1
D:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(k == 1) != 0 {
		goto E
	}
	b3 = a4
F:
	U = h
	ao = a3
	d = b3
d:
	eq = m.G1
	if eq == 0 {
		goto G
	}
	aC = am
	V = ao
	a6 = ay
H:
	er = m.G1
	if er == 0 {
		goto I
	}
	aD = aC
	I = U
	aE = an
J:
	es = m.G1
	if es == 0 {
		goto K
	}
	a9 = aD
	ba = aE
	bb = a6
L:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(k == 2) != 0 {
		goto M
	}
	cb = bb
N:
	ex = m.G1
	if ex == 0 {
		goto O
	}
	cc = I
P:
	bc = a9
	f = cc
	J = ba
	K = cb
j:
	ez = m.G1
	if ez == 0 {
		goto Q
	}
	be = bc
	bf = o
R:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
	ck = V
T:
	W = be
	X = bf
	Y = f
	i = ck
	F = J
	g = K
c:
	e7 = m.G1
	if e7 != 0 {
		goto U
	}
	bh = base.B2i32(c == 0)
V:
	e8 = m.G1
	if e8 == 0 {
		goto W
	}
	ap = bh
	q = X
	L = Y
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
	aH = Q
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(k == 4) != 0 {
		goto aa
	}
	bi = ap
ab:
	ff = m.G1
	if ff == 0 {
		goto ac
	}
	co = bi
	bj = aH
ad:
	fg = m.G1
	if fg == 0 {
		goto ae
	}
	bk = co
	D = P
af:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(k == 5) != 0 {
		goto ag
	}
	r = bj
ah:
	fk = m.G1
	if fk != 0 {
		goto ai
	}
	Z = base.B2i32(r == 0)
aj:
	fl = m.G1
	if Z|fl == 0 {
		goto ak
	}
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(k == 6) != 0 {
		goto al
	}
am:
	f5 = m.G1
	if f5 == 0 {
		goto an
	}
	br = L
ao:
	f6 = m.G1
	if f6 == 0 {
		goto ap
	}
	dc = Z
	dd = q
	de = br
	df = i
	dg = d
	dh = c
	di = F
aq:
	aw = dc
	af = dd
	ag = de
	ah = df
	ai = dg
	aj = dh
	T = di
	O = r
	al = D
e:
	f9 = m.G1
	if f9 != 0 {
		goto ar
	}
	aM = T - O
as:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(k == 7) != 0 {
		goto at
	}
au:
	gc = m.G1
	if gc == 0 {
		goto av
	}
	aN = aM
	aO = af
	ax = ag
	aP = ah
	aQ = ai
	aR = aj
	aS = T
	ak = O
	aV = al
k:
	gd = m.G1
	if gd == 0 {
		goto aw
	}
	aT = e
ax:
	gf = m.G1
	if gf == 0 {
		goto ay
	}
	aU = aT
az:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(k == 8) != 0 {
		goto aA
	}
	bE = ax
aB:
	gk = m.G1
	if gk == 0 {
		goto aC
	}
	dk = aU
aD:
	dl = dk
	dm = bE
aE:
	gq = m.G1
	if gq == 0 {
		goto aF
	}
	bF = dl
aG:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(k == 9) != 0 {
		goto aH
	}
f:
	m.StepsLeft = b
	return
o:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 48
	dr = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	du = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+36))
	gD = *(*int64)(unsafe.Add(a, uint32(j)+40))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = ds
	am = dB
	o = dt
	bG = du
	bH = dv
	bI = dw
	bJ = dx
	an = dy
	Q = dz
	ay = dA
	P = gD
	goto p
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = C
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = E
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 48
	m.StepsLeft = b
	return
q:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	k = dI
	goto r
s:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+16)))
	bM = 514
	H = bK
	az = bL
	aW = base.B2i32(bL&bM != bM)
	goto t
u:
	if aW != 0 {
		goto aI
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	dL = base.B2i32(bN != 1)
	if bN == 1 {
		dM = *(*int32)(unsafe.Add(a, uint32(H)+8))
		h = H
		a0 = dL
		c = dM
		goto i
	}
aI:
	bO = 0
	aX = az & 1
	if aX != 0 {
		h = H
		a0 = aX
		c = bO
		goto i
	}
	aY = aX
	aZ = bO
	goto v
w:
	bQ = 1
	m.StepsLeft = b - 1
	dO = Fn2183(m, H, bQ)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bQ {
		s = e
		t = am
		u = o
		v = H
		w = az
		x = aY
		y = aZ
		z = an
		A = Q
		B = ay
		E = P
		C = 0
		goto a
	}
	bR = dO
	goto x
y:
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	bS = dR
	goto z
A:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	R = bT
	a1 = base.B2i32(bT&2 == 0)
	goto B
C:
	if a1 != 0 {
		goto aJ
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if dU == 1 {
		dV = *(*int32)(unsafe.Add(a, uint32(h)+12))
		U = h
		ao = R
		d = dV
		goto d
	}
aJ:
	if R&16 != 0 {
		goto aK
	}
	bX = 0
	a2 = R & 1
	if a2 != 0 {
		U = h
		ao = a2
		d = bX
		goto d
	}
	a3 = a2
	a4 = bX
	goto D
aK:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bV = base.B2i32(R&1024 == 0)
	if R&1024 == 0 {
		U = h
		ao = bV
		d = bU
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	U = bW
	ao = bV
	d = bU + bW
	goto d
E:
	dX = m.G1
	if dX == 2 {
		goto aL
	}
	aA = h
	aB = 1
aM:
	d4 = m.G1
	d5 = m.G1
	if d5 == 2 {
		goto aN
	}
	bZ = 0
aO:
	if base.B2i32(d4 == 0)|base.B2i32(bZ == 0) != 0 {
		goto aP
	}
	b0 = aB
aQ:
	ee = m.G1
	if ee == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b2 = 1
	ep = m.G1
	if ep == b2 {
		s = e
		t = am
		u = o
		v = h
		w = a3
		x = a4
		y = c
		z = an
		A = Q
		B = ay
		E = P
		C = b2
		goto a
	}
	b3 = a5
	goto F
aL:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aA = d2
	aB = d3
	goto aM
aS:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aA
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aB
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	a5 = 0
	goto g
aN:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bZ = eb
	goto aO
aP:
	m.StepsLeft = b - 1
	ec = Fn2183(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aS
	}
	b0 = ec
	goto aQ
aR:
	if b0 != 0 {
		ef = *(*int32)(unsafe.Add(a, uint32(aA)+12))
		a5 = ef
		goto g
	}
	a5 = 0
	goto g
G:
	aC = base.B2i32(am != 2)
	V = 0
	a6 = 17014558
	goto H
I:
	if aC != 0 {
		W = aC
		X = o
		Y = U
		i = V
		F = an
		g = a6
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4)+16)))
	b6 = 514
	aD = b5
	I = b4
	aE = base.B2i32(b5&b6 != b6)
	goto J
K:
	if aE != 0 {
		a7 = aE
		goto l
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+18)))
	b8 = base.B2i32(b7 != 1)
	if b7 != 1 {
		a7 = b8
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bc = aD
	f = I
	J = b8
	K = et
	goto j
l:
	b9 = 0
	a8 = aD & 1
	if a8 != 0 {
		bc = a8
		f = I
		J = a7
		K = b9
		goto j
	}
	a9 = a8
	ba = a7
	bb = b9
	goto L
M:
	ca = 1
	m.StepsLeft = b - 1
	ev = Fn2183(m, I, ca)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == ca {
		s = e
		t = a9
		u = o
		v = I
		w = V
		x = d
		y = c
		z = ba
		A = Q
		B = bb
		E = P
		C = 2
		goto a
	}
	cb = ev
	goto N
O:
	ey = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cc = ey
	goto P
Q:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if p&2 == 0 {
		goto aT
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	eA = base.B2i32(cd != 1)
	if cd == 1 {
		eB = *(*int32)(unsafe.Add(a, uint32(f)+12))
		W = eA
		X = p
		Y = f
		i = eB
		F = J
		g = K
		goto c
	}
aT:
	if p&16 != 0 {
		goto aU
	}
	bd = p & 1
	if bd != 0 {
		W = bd
		X = p
		Y = f
		i = V
		F = J
		g = K
		goto c
	}
	be = bd
	bf = p
	goto R
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eC = base.B2i32(p&1024 == 0)
	if p&1024 == 0 {
		W = eC
		X = p
		Y = f
		i = ce
		F = J
		g = K
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	W = cf
	X = p
	Y = f
	i = ce + cf
	F = J
	g = K
	goto c
S:
	eE = m.G1
	if eE == 2 {
		goto aV
	}
	aF = f
	aG = 1
aW:
	eL = m.G1
	eM = m.G1
	if eM == 2 {
		goto aX
	}
	ch = 0
aY:
	if base.B2i32(eL == 0)|base.B2i32(ch == 0) != 0 {
		goto aZ
	}
	ci = aG
a0:
	eV = m.G1
	if eV == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e6 = m.G1
	if e6 == 1 {
		s = e
		t = be
		u = bf
		v = f
		w = V
		x = d
		y = c
		z = J
		A = Q
		B = K
		E = P
		C = 3
		goto a
	}
	ck = bg
	goto T
aV:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 8
	eI = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	eK = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aF = eJ
	aG = eK
	goto aW
a2:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aF
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aG
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	bg = 0
	goto h
aX:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	ch = eS
	goto aY
aZ:
	m.StepsLeft = b - 1
	eT = Fn2183(m, aF, aG)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto a2
	}
	ci = eT
	goto a0
a1:
	if ci != 0 {
		eW = *(*int32)(unsafe.Add(a, uint32(aF)+12))
		bg = eW
		goto h
	}
	bg = 0
	goto h
U:
	bh = W
	goto V
W:
	if bh != 0 {
		goto f
	}
	if g == 0 {
		goto f
	}
	cl = base.I32_div_s(d, int32(2))
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+128))
	ap = base.B2i32(cl < fa)
	q = cm
	L = cl
	goto X
Y:
	if ap != 0 {
		co = ap
		bj = Q
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 18
	aH = 0
	goto Z
aa:
	cn = 1
	m.StepsLeft = b - 1
	fd = Fn2238(m, q, 16863410, -1, cn, 0)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == cn {
		s = e
		t = ap
		u = q
		v = L
		w = i
		x = d
		y = c
		z = F
		A = aH
		B = g
		E = P
		C = 4
		goto a
	}
	bi = fd
	goto ab
ac:
	aw = bi
	af = q
	ag = L
	ah = i
	ai = d
	aj = c
	T = 0
	O = aH
	al = P
	goto e
ae:
	cp = L + 1
	bk = cp
	D = base.I64_extend_i32_s(cp)
	goto af
ag:
	m.StepsLeft = b - 1
	fi = Fn2174(m, D)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		s = e
		t = bk
		u = q
		v = L
		w = i
		x = d
		y = c
		z = F
		A = bj
		B = g
		E = D
		C = 5
		goto a
	}
	r = fi
	goto ah
ai:
	Z = bk
	goto aj
ak:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bl != 0 {
		br = bl
		goto ao
	}
	aw = Z
	af = q
	ag = bl
	ah = i
	ai = d
	aj = c
	T = r
	O = r
	al = D
	goto e
al:
	cq = 0
	fn = m.G1
	if fn == 2 {
		goto a3
	}
	aa = e
	bm = cq
a4:
	fu = m.G1
	if fu == 2 {
		goto a5
	}
	bn = cq
a6:
	fB = m.G1
	fC = m.G1
	if fC != 0 {
		goto a7
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+17)))
	aq = cs
	ct = base.B2i32(fD&144 == 0)
a8:
	if ct != 0 {
		goto a9
	}
	cu = 1
ba:
	if cu != 0 {
		goto bb
	}
bc:
	fI = m.G1
	if fI == 0 {
		goto bd
	}
be:
	bo = aq
bf:
	fK = m.G1
	if fK == 0 {
		goto bg
	}
	l = aa
	bp = bo
bh:
	fM = m.G1
	if fM == 0 {
		goto bi
	}
	bq = bp
bj:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(bn == 1) != 0 {
		goto bk
	}
bl:
	fT = m.G1
	if fT == 0 {
		goto bm
	}
b:
	f4 = m.G1
	if f4 == 1 {
		s = e
		t = Z
		u = q
		v = L
		w = i
		x = d
		y = c
		z = F
		A = r
		B = g
		E = D
		C = 6
		goto a
	}
	goto am
a3:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ft = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	aa = fs
	bm = ft
	goto a4
m:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cF
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cE
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	goto b
a5:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bn = fA
	goto a6
a7:
	aq = bm
	ct = bm
	goto a8
a9:
	cu = fB
	goto ba
bb:
	fE = m.G1
	cv = 0
	if base.B2i32(fE == cv)|base.B2i32(bn == cv) != 0 {
		goto bn
	}
bo:
	fG = m.G1
	if fG == 0 {
		goto bp
	}
	goto bc
bn:
	m.StepsLeft = b - 1
	Fn2239(m, aq)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		cD = aa
		cE = aq
		cF = 0
		goto m
	}
	goto bo
bp:
	fH = *(*int32)(unsafe.Add(a, uint32(aa)))
	bo = fH
	goto bf
bd:
	fJ = 1
	*(*uint16)(unsafe.Add(a, uint32(aq)+16)) = uint16(fJ)
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = 7
	cw = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	l = cw
	bp = fL
	goto bh
bi:
	if bp != 0 {
		goto b
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+84)))
	if fN != 0 {
		goto b
	}
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, uint32(l)+220))
	if 0 < fP {
		goto bq
	}
br:
	cx = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+332)) = uint16(cx)
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+328))
	*(*int32)(unsafe.Add(a, uint32(l)+328)) = fQ + 1
	cy = *(*int32)(unsafe.Add(a, uint32(l)+288))
	if cy == cx {
		goto b
	}
	bq = cy
	goto bj
bq:
	*(*int32)(unsafe.Add(a, uint32(l)+320)) = 1
	goto br
bk:
	m.StepsLeft = b - 1
	Fn2234(m, bq, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fS = m.G1
	if fS == cz {
		cD = l
		cE = bq
		cF = cz
		goto m
	}
	goto bl
bm:
	cA = *(*int32)(unsafe.Add(a, uint32(l)+288))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = 7
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+164))
	if cB == 0 {
		goto b
	}
	ar = cB
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 7
	fU = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = fU + 1
	cC = *(*int32)(unsafe.Add(a, uint32(ar)+164))
	if cC != 0 {
		ar = cC
		goto bs
	}
	goto b
an:
	cH = 0
	aw = Z
	af = q
	ag = L
	ah = i
	ai = d
	aj = c
	T = cH
	O = cH
	al = D
	goto e
ap:
	bs = q
	ab = br
	aI = d
	ac = c
	ad = r
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ac + 1
	as = ab & 255
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[21]))))
	if f7&8 == 0 {
		goto bt
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[21]))))
	if f8&8 == 0 {
		aN = as
		aO = ae
		ax = ab
		aP = N
		aQ = aI
		aR = ac
		aS = ad
		ak = r
		aV = D
		goto k
	}
	c6 = 25
	c7 = 31
	c8 = 9
	c9 = (ae<<(uint(c6)%32)>>(uint(c7)%32)&c8+ae)&15 | (ab+as<<(uint(c6)%32)>>(uint(c7)%32)&c8)<<4
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(c9)
	da = ad + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	db = ac + 2
	if bD != 0 {
		bs = ae
		ab = bD
		ac = db
		ad = da
		goto n
	}
	dc = c9
	dd = ae
	de = bD
	df = N
	dg = aI
	dh = db
	di = da
	goto aq
bt:
	if uint32(ab&255) < 192 {
		goto bu
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[23]))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if -65 < bt {
		goto bv
	}
	cJ = bt
	cK = cI
	cL = N
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = cJ&63 | cK<<6
	bu = cL + 1
	bv = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	if bv < -64 {
		cJ = bv
		cK = cM
		cL = bu
		goto bw
	}
	cN = bv
	aJ = cM
	cO = bu
bx:
	cP = 65533
	if aJ&-2048 == 55296 {
		goto by
	}
	cQ = aJ
bz:
	if uint32(aJ) < 128 {
		goto bA
	}
	cR = cQ
bB:
	aK = cR
	cS = cN
	at = cO
bC:
	cT = cS
	au = g
	bw = N
	cU = aI
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i+g) <= uint32(au) {
		aN = aK
		aO = cT
		ax = au
		aP = bw
		aQ = cU
		aR = at
		aS = ad
		ak = r
		aV = D
		goto k
	}
	S = au + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if uint32(bx) < 192 {
		goto bE
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[23]))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if -65 < by {
		goto bF
	}
	cW = cV
	cX = S
	cY = by
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = cY&63 | cW<<6
	bz = cX + 1
	bA = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	if bA < -64 {
		cW = cZ
		cX = bz
		cY = bA
		goto bG
	}
	aL = cZ
	c0 = bz
	c1 = bA
bH:
	c2 = 65533
	if aL&-2048 == 55296 {
		goto bI
	}
	c3 = aL
bJ:
	if uint32(aL) < 128 {
		goto bK
	}
	c4 = c3
bL:
	av = c4
	c5 = c0
	bB = c1
bM:
	if aK != av {
		cT = av
		au = c5
		bw = bB
		cU = S
		goto bD
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bC != 0 {
		bs = av
		ab = bC
		aI = S
		ac = at
		goto n
	}
	aw = aK
	af = av
	ag = bC
	ah = bB
	ai = S
	aj = at
	T = ad
	O = r
	al = D
	goto e
bu:
	aK = as
	cS = bs
	at = N
	goto bC
bv:
	cN = bt
	aJ = cI
	cO = N
	goto bx
by:
	cQ = cP
	goto bz
bA:
	cR = cP
	goto bB
bE:
	av = bx
	c5 = S
	bB = bw
	goto bM
bF:
	aL = cV
	c0 = S
	c1 = by
	goto bH
bI:
	c3 = c2
	goto bJ
bK:
	c4 = c2
	goto bL
ar:
	aM = aw
	goto as
at:
	m.StepsLeft = b - 1
	Fn2323(m, e, O, aM, 0, 1353)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		s = e
		t = aM
		u = af
		v = ag
		w = ah
		x = ai
		y = aj
		z = T
		A = O
		B = g
		E = al
		C = 7
		goto a
	}
	goto au
av:
	m.StepsLeft = b
	return
aw:
	ge = *(*int32)(unsafe.Add(a, _consts[14]))
	aT = base.B2i32(ge == 0)
	goto ax
ay:
	if aT != 0 {
		dl = aT
		dm = ax
		goto aE
	}
	gg = *(*int32)(unsafe.Add(a, _consts[15]))
	aU = gg
	goto az
aA:
	m.StepsLeft = b - 1
	gi = m.T0[aU].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		s = aU
		t = aN
		u = aO
		v = ax
		w = aP
		x = aQ
		y = aR
		z = aS
		A = ak
		B = g
		E = aV
		C = 8
		goto a
	}
	bE = gi
	goto aB
aC:
	gl = 20090600
	gm = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = gm - bE
	gn = 20090636
	gp = *(*int32)(unsafe.Add(a, _consts[17]))
	dj = gp - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = dj
	dk = dj
	goto aD
aF:
	gr = *(*int32)(unsafe.Add(a, _consts[18]))
	bF = gr
	goto aG
aH:
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		s = bF
		t = aN
		u = aO
		v = dm
		w = aP
		x = aQ
		y = aR
		z = aS
		A = ak
		B = g
		E = aV
		C = 9
		goto a
	}
	goto f
	goto f
}
func Fn3602(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, b3, b4, b5, b6, b7, s, b8, b9, ca, cb, cc, cd, ce, cf, c int32
	var bc, aA, aB, L, X, bd, be, cg, ch, ci, cj, ck, cl, cm, g, cn int32
	var co, bf, bg, aC, N, O, cp, cq, cr, cs, bh, Y, ct, aD, cu, aE int32
	var D, bi, cv, cw, cx, bj, bk, bl, Z, aF, aG, bm, bn, aH, aI, cy int32
	var aJ, aK, aL, cz, aa, aM, aN, P, F, cA, ab, cB, cC, bo, bp, t int32
	var aO, d, cD, bq, cE, cF, ac, cG, cH, Q, ad, cI, cJ, br, bs, bt int32
	var cK, ae, aP, cL, aQ, cM, cN, bu, E, af, cO, bv, aR, bw, bx, aS int32
	var cP, cQ, ag, cR, cS, cT, G, cU, by, cV, bz, bA, x, R, cW, cX int32
	var cY, bB, bC, bD, cZ, aT, bE, bF, c0, aU, S, ah, aV, ai, c1, bG int32
	var c2, T, y, bH, aW, c3, c4, aj, c5, c6, c7, ak, c8, aX, bI, c9 int32
	var da, db, dc, dd, de, bJ, U, aY, al, H, df, am, dg, dh, di, dj int32
	var dk, aZ, dl, a0, dm, dn, a1, do, dp, an, i, dq, dr, ds, a2, dt int32
	var du, dv, ao, ap, dw, V, dx, dy, e, aq, v, dz, bK, dA, dB, dC int32
	var I, dD, dE, dF, J, dG, a3, dH, dI, bL, dJ, bM, a4, dK, a5, dL int32
	var dM, dN, dO, dP, bN, dQ, dR, f, ar, dS, dT, dU, dV, dW, dX, dY int32
	var bO, dZ, d0, as, bP, d1, d2, bQ, at, d3, bR, d4, a6, a7, a8, d5 int32
	var bS, d6, d7, bT, d8, d9, ea, eb, ec, ed, ee, ef, bU, eg, eh, ei int32
	var a9, ej, K, ek, el, au, em, en, eo, av, ep, eq, er, es, bV, et int32
	var eu, bW, bX, ev, ba, ew, bY, z, ex, j, k, l, n, o, p, ey int32
	var ez, eA, eB, eC, eD, u, eE, eF, eG int32
	var bZ, eH, eI, aw, ax, eJ, eK, A, h, ay, b0, eL, bb, az, eM, W int64
	var b1, B, C, eN, b2, q, r int64
	w = 0
	bZ = 0
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	c = l0
	bc = w
	aA = w
	aB = w
	L = w
	aw = bZ
	X = w
	ax = bZ
	bd = w
	be = w
n:
	cg = m.G1
	if cg == 2 {
		goto o
	}
	g = w
p:
	cn = m.G1
	if cn == 0 {
		goto q
	}
	aC = bc
	N = bd
	O = be
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	aa = aC
	aM = aA
	aN = aB
	P = L
	F = X
t:
	cA = m.G1
	if cA == 0 {
		goto u
	}
	t = aa
	aO = aM
	d = aN
	A = aw
	h = ax
v:
	cD = m.G1
	bq = 0
	if base.B2i32(cD == bq)|base.B2i32(g == bq) != 0 {
		goto w
	}
	ac = aO
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	Q = ac
	ad = P
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	ae = Q
	aP = ad
B:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	bu = ae
D:
	E = bu
	af = aP
d:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	bw = af
F:
	bx = E
	aS = bw
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto H
	}
	ag = bx
I:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	G = ag
K:
	cU = m.G1
	if cU == 0 {
		goto L
	}
	bA = aS
M:
	x = G
	R = bA
c:
	cW = m.G1
	if cW == 0 {
		goto N
	}
	aU = t
	S = x
	ah = d
	aV = R
	bb = A
	ai = F
	az = h
g:
	c1 = m.G1
	if c1 == 0 {
		goto O
	}
	T = aU
	y = ah
	W = bb
P:
	bH = S
	aW = aV
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if c3 == 0 {
		goto R
	}
	aj = bH
S:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	ak = aj
U:
	c8 = m.G1
	if c8 == 0 {
		goto V
	}
	bI = aW
W:
	c9 = m.G1
	if c9 == 0 {
		goto X
	}
	bJ = T
	U = ak
	aY = y
	al = bI
	B = W
	H = ai
	C = az
Y:
	df = m.G1
	if df != 0 {
		goto Z
	}
	am = O - 3
aa:
	dg = m.G1
	if dg == 0 {
		goto ab
	}
ac:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	aZ = U
ae:
	dl = m.G1
	if dl == 0 {
		z = aZ
		goto b
	}
	a0 = aZ
af:
	dm = m.G1
	if dm == 0 {
		goto ag
	}
	an = am
	i = aY
ah:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
	a2 = a0
aj:
	dt = m.G1
	if dt == 0 {
		goto ak
	}
	ao = an
	ap = a2
al:
	dw = m.G1
	if dw == 0 {
		goto am
	}
	e = ao
	aq = ap
	v = al
an:
	dz = m.G1
	if aq != 0 {
		goto ao
	}
	bK = 1
ap:
	if bK != 0 {
		goto aq
	}
ar:
	dC = m.G1
	if dC != 0 {
		goto as
	}
	I = 0
at:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
	J = H
av:
	dG = m.G1
	if dG == 0 {
		goto aw
	}
	a4 = e
ax:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 8) != 0 {
		goto ay
	}
	K = a4
az:
	ek = m.G1
	if ek == 0 {
		goto aA
	}
	au = I
aB:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 9) != 0 {
		goto aC
	}
	av = au
aD:
	ep = m.G1
	if ep == 0 {
		goto aE
	}
aF:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(g == 10) != 0 {
		goto aG
	}
	bV = i
aH:
	et = m.G1
	if et == 0 {
		goto aI
	}
	bW = K
	bX = av
aJ:
	ev = m.G1
	if ev == 0 {
		goto aK
	}
aL:
	ba = bX
h:
	ew = m.G1
	if ew != 0 {
		goto aM
	}
	bY = 0
aN:
	z = bY
b:
	ex = m.G1
	if ex == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 48
	b7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eH = *(*int64)(unsafe.Add(a, uint32(s)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+28))
	eI = *(*int64)(unsafe.Add(a, uint32(s)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+44))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = b8
	bc = cf
	aA = ce
	aB = b9
	L = ca
	aw = eH
	X = cb
	ax = eI
	bd = cc
	be = cd
	goto n
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = p
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = O
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 48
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
	g = cm
	goto p
q:
	co = m.G0
	bf = co - 16
	m.G0 = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = base.B2i32(bg != 1)
	N = bf
	O = bg
	goto r
s:
	if aC == 0 {
		goto aP
	}
	bm = aA
	bn = aB
	aH = L
	aI = X
aQ:
	cy = base.B2i32(2 < O)
	if 2 < O {
		bJ = cy
		U = bm
		aY = bn
		al = aH
		B = aw
		H = aI
		C = ax
		goto Y
	}
	aJ = aH
	aK = aI
i:
	aL = 0
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aa = base.B2i32(cz&32 == aL)
	aM = aL
	aN = aL
	P = aJ
	F = aK
	goto t
aP:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+60))
	if cs == 0 {
		aJ = L
		aK = X
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if Y <= 0 {
		aJ = L
		aK = Y
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	aD = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct+aD<<2)))
	aE = cu + 20
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if D == 0 {
		Z = D
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if bi == 0 {
		Z = D
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if cv != 0 {
		goto aT
	}
	bl = D
aU:
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 0
	Z = bl
e:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if aF != 0 {
		aE = aF
		goto aS
	}
	aG = aD + 1
	if Y != aG {
		aD = aG
		goto aR
	}
	bm = Z
	bn = aF
	aH = aG
	aI = Y
	goto aQ
aT:
	cw = *(*int32)(unsafe.Add(a, uint32(D)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	bj = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	bk = base.B2i32(bj == 0)
	if bj == 0 {
		Z = bk
		goto e
	}
	bl = bk
	goto aU
u:
	if aa != 0 {
		aU = aa
		S = aM
		ah = aN
		aV = P
		bb = aw
		ai = F
		az = ax
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eJ = *(*int64)(unsafe.Add(a, uint32(bp)+24))
	eK = *(*int64)(unsafe.Add(a, uint32(c)+40))
	t = ab
	aO = bo
	d = bp
	A = eK
	h = eJ
	goto v
w:
	m.StepsLeft = b - 1
	cE = Fn3605(m, t, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = t
		k = aO
		l = d
		n = P
		q = A
		o = F
		r = h
		p = 0
		goto a
	}
	ac = cE
	goto x
y:
	if ac != 0 {
		x = ac
		R = P
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = 0
	ad = cH
	goto z
A:
	if ad != 0 {
		E = Q
		af = ad
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(d)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cJ == 0 {
		goto aV
	}
	bs = base.B2i32(ay <= h)
	if ay <= h {
		E = Q
		af = bs
		goto d
	}
	bt = bs
aW:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = cK
	aP = bt
	goto B
aV:
	br = base.B2i32(ay < h)
	if ay < h {
		bt = br
		goto aW
	}
	E = Q
	af = br
	goto d
C:
	aQ = 1
	m.StepsLeft = b - 1
	cM = m.T0[ae].(func(*base.Module, int32, int32, int32, int64) int32)(m, t, d, aQ, h)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == aQ {
		j = t
		k = ae
		l = d
		n = aP
		q = A
		o = F
		r = h
		p = aQ
		goto a
	}
	bu = cM
	goto D
E:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = base.B2i32(bv == 0)
	if bv == 0 {
		x = E
		R = aR
		goto c
	}
	if E != 0 {
		x = E
		R = aR
		goto c
	}
	bw = aR
	goto F
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = cQ
	goto I
J:
	m.StepsLeft = b - 1
	cS = m.T0[ag].(func(*base.Module, int32, int32, int32, int64) int32)(m, t, d, 0, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = t
		k = ag
		l = d
		n = aS
		q = A
		o = F
		r = h
		p = 2
		goto a
	}
	G = cS
	goto K
L:
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cV = base.B2i32(by == 0)
	if by == 0 {
		x = G
		R = cV
		goto c
	}
	bz = base.B2i32(G == 0)
	if G == 0 {
		bx = G
		aS = bz
		goto G
	}
	bA = bz
	goto M
N:
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cX == 0 {
		goto aX
	}
	if A <= b0 {
		goto j
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
j:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bB = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	bC = 0
	if x == bC {
		goto aZ
	}
	bD = bC
a0:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aT = cZ & -111
	bE = aT | 78
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	c0 = base.B2i32(bF == 0)
	if bF == 0 {
		aU = c0
		S = x
		ah = bD
		aV = aT
		bb = A
		ai = bE
		az = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aT | 79
	z = x
	goto b
aX:
	if A < b0 {
		goto aY
	}
	goto j
aZ:
	eL = *(*int64)(unsafe.Add(a, uint32(bB)+24))
	bD = base.B2i32(h != eL)
	goto a0
O:
	if S|ah != 0 {
		z = S
		goto b
	}
	eM = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	c2 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	T = bG
	y = c2
	W = eM
	goto P
R:
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aj = c4
	goto S
T:
	m.StepsLeft = b - 1
	c6 = m.T0[aj].(func(*base.Module, int32, int32, int32, int64) int32)(m, T, y, 0, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		j = T
		k = aj
		l = y
		n = aW
		q = W
		o = ai
		r = az
		p = 3
		goto a
	}
	ak = c6
	goto U
V:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if aX != 0 {
		bH = ak
		aW = aX
		goto Q
	}
	bI = aX
	goto W
X:
	b1 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	da = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if da == 0 {
		goto a1
	}
	if W <= b1 {
		goto k
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 1
k:
	db = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	de = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dd | de | 78
	z = ak
	goto b
a1:
	if W < b1 {
		goto a2
	}
	goto k
Z:
	am = bJ
	goto aa
ab:
	switch am {
	case 0:
		goto a3
	case 1:
	default:
		a0 = U
		goto af
	}
	goto ac
a3:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dh | 1
	ba = U
	goto h
ad:
	m.StepsLeft = b - 1
	dj = Fn3606(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = am
		k = U
		l = aY
		n = al
		q = B
		o = H
		r = C
		p = 4
		goto a
	}
	aZ = dj
	goto ae
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	do = *(*int32)(unsafe.Add(a, uint32(a1)+108))
	*(*int32)(unsafe.Add(a, uint32(a1)+108)) = do + 1
	dp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	an = dp
	i = a1
	goto ah
ai:
	m.StepsLeft = b - 1
	dr = Fn2222(m, an)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		j = an
		k = a0
		l = i
		n = al
		q = B
		o = H
		r = C
		p = 5
		goto a
	}
	a2 = dr
	goto aj
ak:
	du = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = du - 1
	dv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ao = dv
	ap = base.B2i32(a2 == 100)
	goto al
am:
	if ap != 0 {
		bW = ao
		bX = ap
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ao | 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dx = base.B2i32(V == 0)
	if V == 0 {
		ba = dx
		goto h
	}
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	eN = *(*int64)(unsafe.Add(a, uint32(V)+136))
	e = V
	aq = base.B2i32(eN <= 0)
	v = dy
	goto an
ao:
	bK = dz
	goto ap
aq:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 6) != 0 {
		goto a4
	}
a5:
	goto ar
a4:
	m.StepsLeft = b - 1
	Fn2231(m, v, e)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = e
		k = aq
		l = i
		n = v
		q = B
		o = H
		r = C
		p = 6
		goto a
	}
	goto a5
as:
	I = aq
	goto at
au:
	m.StepsLeft = b - 1
	dE = Fn2232(m, e)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		j = e
		k = I
		l = i
		n = v
		q = B
		o = H
		r = C
		p = 7
		goto a
	}
	J = dE
	goto av
aw:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a3
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+151)) = uint8(dH)
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b2
	dI = 65282
	*(*uint16)(unsafe.Add(a, uint32(e)+148)) = uint16(dI)
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = b2
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a3
	if J == a3 {
		goto a6
	}
	bM = e
a7:
	a4 = bM
	goto ax
a6:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+83)))
	dJ = base.B2i32(bL == 0)
	if bL == 0 {
		z = I
		goto b
	}
	bM = dJ
	goto a7
ay:
	a5 = 0
	dL = m.G1
	if dL == 2 {
		goto a8
	}
	f = v
	ar = J
a9:
	dS = m.G1
	if dS == 2 {
		goto ba
	}
	bO = a5
bb:
	dZ = m.G1
	if dZ == 0 {
		goto bc
	}
	as = a5
	bP = a5
bd:
	d1 = m.G1
	if d1 == 0 {
		goto be
	}
	a8 = ar
bf:
	d5 = m.G1
	bS = 0
	if base.B2i32(d5 == bS)|base.B2i32(bO == bS) != 0 {
		goto bg
	}
bh:
	d7 = m.G1
	if d7 == 0 {
		goto bi
	}
	bT = a8
bj:
	d8 = m.G1
	if d8 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ej = m.G1
	if ej == 1 {
		j = a4
		k = I
		l = i
		n = v
		q = B
		o = J
		r = C
		p = 8
		goto a
	}
	K = a9
	goto az
a8:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	dR = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	f = dQ
	ar = dR
	goto a9
bl:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = f
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = a8
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	a9 = 0
	goto f
ba:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bO = dY
	goto bb
bc:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	as = d0
	bP = base.B2i32(ar == 3082)
	goto bd
be:
	if bP|as&255 == 0 {
		bT = ar
		goto bj
	}
	d2 = base.B2i32(as&255 == 0)
	if as&255 == 0 {
		a7 = d2
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if bQ != 0 {
		a7 = bQ
		goto l
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = at
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(at)
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+328))
	bR = d3 - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = bR
	if bR == at {
		goto bm
	}
	a6 = at
bn:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(a6)
	a7 = a6
l:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	a8 = a7
	goto bf
bm:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	a6 = d4
	goto bn
bg:
	m.StepsLeft = b - 1
	Fn2242(m, f, 7)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bl
	}
	goto bh
bi:
	a9 = 7
	goto f
bk:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	a9 = bT & d9
	goto f
aA:
	if K == 0 {
		z = I
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	au = el
	goto aB
aC:
	m.StepsLeft = b - 1
	en = Fn2245(m, au)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		j = K
		k = au
		l = i
		n = v
		q = B
		o = J
		r = C
		p = 9
		goto a
	}
	av = en
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	goto aF
aG:
	m.StepsLeft = b - 1
	er = Fn2195(m, 16819720, N)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		j = K
		k = av
		l = i
		n = v
		q = B
		o = J
		r = C
		p = 10
		goto a
	}
	bV = er
	goto aH
aI:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = bV
	z = K
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bW | 4
	goto aL
aM:
	bY = ba
	goto aN
aO:
	m.G0 = N + 16
	m.StepsLeft = b
	return z
}
func Fn3609(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c7, c8, c9, da, db, f, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, aF, c, aG, aH, bk, bX, bl, bm, bn, bY, bZ, b0 int32
	var bo, dp, dq, dr, ds, dt, du, dv, r, dw, b1, b2, b3, S, l, dx int32
	var b4, b5, b6, n, b7, d, b8, o, p, e, j, dy, b9, dz, aI, h int32
	var dA, dB, ca, dC, bp, dD, dE, au, dF, cb, dG, cc, dH, dI, aJ, dJ int32
	var cd, bq, dK, ce, br, dL, dM, cf, dN, x, dO, aK, cg, dP, dQ, aL int32
	var aM, aN, dR, dS, aO, dT, dU, dV, bs, dW, dX, dY, dZ, d0, ch, ci int32
	var cj, bt, d1, d2, aP, d3, d4, av, bu, bv, bw, d5, bx, by, y, d6 int32
	var d7, ck, cl, cm, cn, co, T, s, U, V, W, t, X, d8, bz, cp int32
	var d9, ea, eb, cq, bA, aQ, Y, aR, aS, aT, z, ac, ec, cr, aU, ed int32
	var ad, cs, ct, cu, cv, cw, cx, ee, cy, bB, bC, bD, Z, ae, ef, u int32
	var cz, aV, eg, eh, ei, ej, ek, el, bE, cA, aw, em, ax, en, cB, eo int32
	var ep, af, ay, ag, eq, aW, aX, er, es, et, aY, eu, cC, bF, cD, cE int32
	var ev, aZ, a0, ew, ex, ey, ah, ez, cF, cG, eA, cH, bG, bH, cI, bI int32
	var eB, bJ, eC, bK, cJ, eD, eE, eF, a1, cK, eG, eH, eI, bL, eJ, cL int32
	var cM, eK, a2, cN, eL, eM, eN, bM, eO, a3, a4, a5, a6, a7, az, eP int32
	var eQ, cO, cP, aA, ai, v, aj, ak, al, am, aa, an, eR, bN, eS, eT int32
	var a8, eU, eV, a9, eW, eX, eY, bO, eZ, e0, e1, e2, e3, cQ, cR, cS int32
	var e4, e5, bP, e6, e7, e8, A, B, C, D, E, F, G, H, I, J int32
	var e9, fa, fb, fc, fd, fe, g, ff, fg, fh int32
	var cT, fi, fj, fk, i, bQ, q, bR, aB, aC, K, bS, cU, ab, ba, cV int64
	var cW, cX, cY, bb, ao, bT, cZ, ap, bc, fl, bd, c0, aq, L, be, c1 int64
	var N, bU, O, bf, c2, bg, bV, c3, w, bW, c4, c5, aD, c6, aE, bh int64
	var bi, bj, ar, as, at, P, Q, R int64
	_, _, _, _ = dX, dZ, e0, e2
	k = 0
	cT = 0
	c7 = m.G1
	if c7 == 2 {
		goto m
	}
	aF = l0
	i = l1
	c = l2
	aG = l3
	aH = l4
	bk = k
	bX = k
	bl = k
	bm = k
	bn = k
	bQ = cT
	bY = k
	bZ = k
	q = cT
	b0 = k
	bo = k
n:
	dp = m.G1
	if dp == 2 {
		goto o
	}
	r = k
p:
	dw = m.G1
	if dw == 0 {
		goto q
	}
	b3 = bX
	S = bZ
	l = b0
r:
	dx = m.G1
	if dx == 0 {
		goto s
	}
	b4 = b3
	b5 = bY
	b6 = bo
t:
	n = aF
	b7 = bk
	d = b4
	b8 = bl
	o = bm
	p = bn
	bR = bQ
	e = b5
	j = b6
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if dy == 0 {
		goto v
	}
	aI = b7
	h = b8
w:
	dA = m.G1
	if dA == 0 {
		goto x
	}
	bp = aI
	aC = bR
y:
	dD = m.G1
	if dD == 0 {
		goto z
	}
	au = bp
A:
	dF = m.G1
	if au != 0 {
		goto B
	}
	cb = 1
C:
	if cb == 0 {
		bq = au
		goto e
	}
	dG = m.G1
	cc = 0
	if base.B2i32(dG == cc)|base.B2i32(r == cc) != 0 {
		goto D
	}
	aJ = au
E:
	dJ = m.G1
	if dJ == 0 {
		goto F
	}
	bq = aJ
e:
	dK = m.G1
	if dK == 0 {
		goto G
	}
	br = bq
	K = aC
H:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(r == 1) != 0 {
		goto I
	}
	x = br
J:
	dO = m.G1
	if dO == 0 {
		goto K
	}
	aL = o
	aM = p
	aN = j
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	aO = aL
N:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(r == 2) != 0 {
		goto O
	}
	bs = aM
P:
	dW = m.G1
	if dW == 0 {
		goto Q
	}
	ci = aO
R:
	cj = ci
	bt = bs
S:
	d1 = m.G1
	if d1 == 0 {
		goto T
	}
	aP = cj
U:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(r == 3) != 0 {
		goto V
	}
W:
	av = x
	bu = aP
	bv = bt
	bS = K
	bw = aN
f:
	d5 = m.G1
	if d5 == 0 {
		goto X
	}
	ck = d
	cl = h
	cm = bu
	cn = bv
	co = e
Y:
	T = av
	s = ck
	U = cl
	V = cm
	W = cn
	ab = bS
	t = co
	X = bw
c:
	d8 = m.G1
	if d8 == 0 {
		goto Z
	}
	cp = n
aa:
	d9 = m.G1
	if d9 == 0 {
		goto ab
	}
	bA = cp
	aQ = T
	Y = s
	aR = U
	aS = V
	aT = W
	ba = ab
	z = t
	ac = X
g:
	ec = m.G1
	if ec == 0 {
		goto ac
	}
	aU = bA
ad:
	ed = m.G1
	if ed == 0 {
		goto ae
	}
	ad = aS
	cs = aT
	cV = ba
af:
	ct = aU
	cW = i
	cu = aQ
	cv = aR
	cw = cs
	cX = cV
	cx = S
	cY = q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = m.G1
	if ee != 0 {
		goto ah
	}
	cy = 0
ai:
	bB = ct
	bb = cW
	bC = cu
	bD = cv
	Z = cw
	ao = cX
	ae = cy
	bT = cY
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto aj
	}
	af = bB
	N = bb
	ay = bC
	ag = bD
	bU = ao
	O = bT
ak:
	eq = m.G1
	if eq == 0 {
		goto al
	}
	aW = Z
	bf = bU
	aX = ae
am:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(r == 4) != 0 {
		goto an
	}
	aY = ay
ao:
	eu = m.G1
	if aY != 0 {
		goto ap
	}
	cC = 1
aq:
	if cC == 0 {
		bB = af
		bb = N
		bC = aY
		bD = ag
		Z = aW
		ao = bf
		ae = aX
		bT = O
		goto h
	}
	bF = aY
	cD = aW
	c2 = bf
	cE = aX
ar:
	ev = m.G1
	if ev == 0 {
		goto as
	}
	aZ = cD
	bg = c2
	a0 = cE
at:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(r == 5) != 0 {
		goto au
	}
	ah = af
av:
	ez = m.G1
	if ez == 0 {
		goto aw
	}
	cG = bF
ax:
	eA = m.G1
	if eA == 0 {
		goto ay
	}
az:
	cH = ah
	bV = N
	bG = cG
	bH = ag
	cI = aZ
	c3 = bg
	bI = a0
	w = O
aA:
	eB = m.G1
	if eB == 0 {
		goto aB
	}
	a3 = cH
	bh = bV
	a4 = bG
	a5 = bH
	a6 = ad
	a7 = cI
	bi = c3
	az = bI
	bj = w
i:
	eP = m.G1
	if eP == 0 {
		goto aC
	}
	cP = a3
aD:
	aA = cP
	ar = bh
	ai = a4
	v = Y
	aj = a5
	ak = a6
	al = a7
	as = bi
	am = z
	aa = az
	at = bj
	an = ac
b:
	eR = m.G1
	if eR != 0 {
		goto aE
	}
	bN = base.B2i32(v == l+16)
aF:
	eS = m.G1
	if eS == 0 {
		goto aG
	}
	a8 = bN
aH:
	eU = m.G1
	if eU == 0 {
		goto aI
	}
	a9 = a8
aJ:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(r == 6) != 0 {
		goto aK
	}
	bO = a9
aL:
	eZ = m.G1
	if eZ == 0 {
		goto aM
	}
	cR = bO
aN:
	cS = cR
aO:
	e4 = m.G1
	if e4 == 0 {
		goto aP
	}
	bP = cS
aQ:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(r == 7) != 0 {
		goto aR
	}
j:
	e8 = m.G1
	if e8 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 76
	db = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	de = *(*int32)(unsafe.Add(a, uint32(f)+16))
	df = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	di = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fi = *(*int64)(unsafe.Add(a, uint32(f)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+56))
	fj = *(*int64)(unsafe.Add(a, uint32(f)+60))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+68))
	do = *(*int32)(unsafe.Add(a, uint32(f)+72))
	fk = *(*int64)(unsafe.Add(a, uint32(f)+4))
	aF = dc
	i = fk
	c = dd
	aG = de
	aH = df
	bk = dg
	bX = dh
	bl = di
	bm = dj
	bn = dl
	bQ = fi
	bY = dk
	bZ = dm
	q = fj
	b0 = dn
	bo = do
	goto n
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = J
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = I
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 76
	m.StepsLeft = b
	return 0
o:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	r = dv
	goto p
q:
	b1 = m.G0
	b2 = b1 - 112
	m.G0 = b2
	b3 = b1
	S = 0
	l = b2
	goto r
s:
	if aF != 0 {
		b4 = l + 16
		b5 = 0
		b6 = 4
		goto t
	}
	bA = aF
	aQ = bk
	Y = l + 16
	aR = bl
	aS = bm
	aT = bn
	ba = bQ
	z = 0
	ac = bo
	goto g
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+16)))
	aI = dz
	h = b9
	goto w
x:
	if aI != 0 {
		T = aI
		s = d
		U = h
		V = o
		W = p
		ab = bR
		t = e
		X = j
		goto c
	}
	aB = *(*int64)(unsafe.Add(a, uint32(h)))
	dB = base.B2i32(aB != i)
	if aB != i {
		T = dB
		s = d
		U = h
		V = o
		W = p
		ab = aB
		t = e
		X = j
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dC = base.B2i32(ca == 0)
	if ca == 0 {
		T = dC
		s = d
		U = h
		V = o
		W = p
		ab = aB
		t = e
		X = j
		goto c
	}
	bp = base.B2i32(e == j)
	aC = aB
	goto y
z:
	if bp != 0 {
		dE = *(*int32)(unsafe.Add(a, _consts[24]))
		au = dE
		goto A
	}
	av = d
	bu = o
	bv = p
	bS = aC
	bw = j
	goto f
B:
	cb = dF
	goto C
D:
	m.StepsLeft = b - 1
	dH = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		A = n
		P = i
		B = au
		C = d
		D = h
		E = o
		F = p
		Q = aC
		G = e
		H = S
		R = q
		I = j
		J = 0
		goto a
	}
	aJ = dH
	goto E
F:
	cd = base.B2i32(aJ == 0)
	if aJ == 0 {
		bq = cd
		goto e
	}
	aA = n
	ar = i
	ai = cd
	v = d
	aj = h
	ak = o
	al = p
	as = aC
	am = e
	aa = 7
	at = q
	an = j
	goto b
G:
	ce = e * 48
	br = ce
	K = base.I64_extend_i32_u(ce)
	goto H
I:
	m.StepsLeft = b - 1
	dM = Fn2174(m, K)
	a = m.M
	b = m.StepsLeft
	cf = 1
	dN = m.G1
	if dN == cf {
		A = n
		P = i
		B = br
		C = d
		D = h
		E = o
		F = p
		Q = K
		G = e
		H = S
		R = q
		I = j
		J = cf
		goto a
	}
	x = dM
	goto J
K:
	if x == 0 {
		goto aT
	}
	aK = e * 24
	if aK != 0 {
		goto aU
	}
aV:
	cg = e << 1
	dP = base.B2i32(d == l+16)
	if d == l+16 {
		av = x
		bu = dP
		bv = aK
		bS = K
		bw = cg
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[14]))
	aL = base.B2i32(dQ == 0)
	aM = aK
	aN = cg
	goto L
aT:
	aA = n
	ar = i
	ai = x
	v = d
	aj = h
	ak = o
	al = p
	as = K
	am = e
	aa = 7
	at = q
	an = j
	goto b
aU:
	base.MemoryCopy(m, x, d, aK)
	goto aV
M:
	if aL != 0 {
		cj = aL
		bt = aM
		goto S
	}
	dS = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = dS
	goto N
O:
	m.StepsLeft = b - 1
	dU = m.T0[aO].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		A = n
		P = i
		B = x
		C = d
		D = h
		E = aO
		F = aM
		Q = K
		G = e
		H = S
		R = q
		I = aN
		J = 2
		goto a
	}
	bs = dU
	goto P
Q:
	dX = 20090600
	dY = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = dY - bs
	dZ = 20090636
	d0 = *(*int32)(unsafe.Add(a, _consts[17]))
	ch = d0 - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = ch
	ci = ch
	goto R
T:
	d2 = *(*int32)(unsafe.Add(a, _consts[18]))
	aP = d2
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		A = n
		P = i
		B = x
		C = d
		D = h
		E = aP
		F = bt
		Q = K
		G = e
		H = S
		R = q
		I = aN
		J = 3
		goto a
	}
	goto W
X:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	by = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = e*24 + av
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(y))) = bx
	m.StepsLeft = b - 1
	d6 = Fn3707(m, bx, by, y+8, y+16)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		goto aW
	}
aX:
	ck = av
	cl = y
	cm = by
	cn = bx
	co = e + 1
	goto Y
aW:
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+13)) = uint8(d7)
	goto aX
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if bz != 0 {
		n = bz
		b7 = T
		d = s
		b8 = U
		o = V
		p = W
		bR = ab
		e = t
		j = X
		goto u
	}
	cp = bz
	goto aa
ab:
	ea = base.B2i32(t != 1)
	if t != 1 {
		bA = ea
		aQ = T
		Y = s
		aR = U
		aS = V
		aT = W
		ba = ab
		z = t
		ac = X
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = eb
	cq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cq
	aA = cq
	ar = i
	ai = T
	v = s
	aj = U
	ak = V
	al = W
	as = ab
	am = t
	aa = 0
	at = q
	an = X
	goto b
ac:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cr
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	aU = base.B2i32(z <= cr)
	goto ad
ae:
	if aU != 0 {
		a3 = aU
		bh = i
		a4 = aQ
		a5 = aR
		a6 = aS
		a7 = aT
		bi = ba
		az = S
		bj = q
		goto i
	}
	ad = Y + 16
	cs = 0
	cV = -1
	goto af
ah:
	cy = cx
	goto ai
aj:
	u = ad
	cZ = bb
	cz = z
	ap = 9223372036854775807
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = u - 3
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if eg != 0 {
		aq = cZ
		L = ap
		goto d
	}
	bc = *(*int64)(unsafe.Add(a, uint32(u)))
	if bc == ao {
		goto aZ
	}
	bd = bc
a0:
	if bd < ap {
		goto a1
	}
	c0 = ap
a2:
	aq = bd
	L = c0
d:
	bE = cz - 1
	if bE != 0 {
		u = u + 24
		cZ = aq
		cz = bE
		ap = L
		goto aY
	}
	cA = (Z | base.B2i32(L == 9223372036854775807)) & 1
	if cA != 0 {
		a3 = cA
		bh = aq
		a4 = aV
		a5 = bE
		a6 = ad
		a7 = Z
		bi = ao
		az = ae
		bj = L
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = em + 15
	en = base.B2i32(uint32(ax) <= uint32(aw))
	if uint32(ax) <= uint32(aw) {
		cH = aw
		bV = aq
		bG = en
		bH = ax
		cI = Z
		c3 = ao
		bI = ae
		w = L
		goto aA
	}
	if aw != 0 {
		goto a3
	}
	cB = 64
a4:
	be = base.I64_extend_i32_s(cB)
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = be << 1
	if uint64(be) < uint64(base.I64_extend_i32_u(ax)) {
		be = c1
		goto a5
	}
	eo = *(*int32)(unsafe.Add(a, _consts[24]))
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	af = ep
	N = be
	ay = eo
	ag = ax
	bU = c1
	O = L
	goto ak
aZ:
	eh = *(*int32)(unsafe.Add(a, uint32(u-16)))
	ei = *(*int32)(unsafe.Add(a, uint32(u-12)))
	m.StepsLeft = b - 1
	ej = Fn3707(m, eh, ei, u-8, u)
	a = m.M
	b = m.StepsLeft
	if ej != 0 {
		goto a6
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if el != 0 {
		aq = bc
		L = ap
		goto d
	}
	fl = *(*int64)(unsafe.Add(a, uint32(u)))
	bd = fl
	goto a0
a6:
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(ek)
	aq = bc
	L = ap
	goto d
a1:
	c0 = bd
	goto a2
a3:
	cB = aw
	goto a4
al:
	if ay != 0 {
		bF = ay
		cD = Z
		c2 = bU
		cE = ae
		goto ar
	}
	aW = 1
	bf = O
	aX = 7
	goto am
an:
	m.StepsLeft = b - 1
	es = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		A = af
		P = N
		B = ay
		C = Y
		D = ag
		E = ad
		F = aW
		Q = bf
		G = z
		H = aX
		R = O
		I = ac
		J = 4
		goto a
	}
	aY = es
	goto ao
ap:
	cC = eu
	goto aq
as:
	aZ = 1
	bg = O
	a0 = 7
	goto at
au:
	m.StepsLeft = b - 1
	ex = Fn2177(m, af, N)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		A = af
		P = N
		B = bF
		C = Y
		D = ag
		E = ad
		F = aZ
		Q = bg
		G = z
		H = a0
		R = O
		I = ac
		J = 5
		goto a
	}
	ah = ex
	goto av
aw:
	cF = base.B2i32(ah == 0)
	if ah == 0 {
		bB = ah
		bb = N
		bC = cF
		bD = ag
		Z = aZ
		ao = bg
		ae = a0
		bT = O
		goto h
	}
	cG = cF
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(N)
	goto az
aB:
	bJ = l + 8
	bW = *(*int64)(unsafe.Add(a, uint32(bJ)))
	if bW <= w {
		goto a7
	}
a8:
	ct = bJ
	cW = bV
	cu = bG
	cv = bH
	cw = 0
	cX = w
	cx = bI
	cY = w
	goto ag
a7:
	c4 = 9223372032559808512
	c5 = w & c4
	if c5 == bW&c4 {
		goto a9
	}
	bK = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cJ + bK
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(cJ+eD))) = uint8(bK)
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = eE + eF
	aD = w >> 32
	if uint64(aD) <= 127 {
		goto ba
	}
	if uint64(aD) <= 16383 {
		goto bb
	}
	m.StepsLeft = b - 1
	eI = Fn3668(m, a1, aD)
	a = m.M
	b = m.StepsLeft
	bL = eI
k:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = eJ + bL
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cL
	cM = cL
	c6 = c5
bc:
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = eK + cM
	aE = w - c6 + 2
	if uint64(aE) <= 127 {
		goto bd
	}
	if uint64(aE) <= 16383 {
		goto be
	}
	m.StepsLeft = b - 1
	eN = Fn3668(m, a2, aE)
	a = m.M
	b = m.StepsLeft
	bM = eN
l:
	*(*int64)(unsafe.Add(a, uint32(bJ))) = w
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eO + bM
	goto a8
a9:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = eC
	c6 = bW
	goto bc
ba:
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(aD)
	bL = bK
	goto k
bb:
	cK = base.I32_wrap_i64(aD)
	eG = cK & 127
	*(*uint8)(unsafe.Add(a, uint32(a1)+1)) = uint8(eG)
	eH = int32(uint32(cK)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(eH)
	bL = 2
	goto k
bd:
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(aE)
	bM = 1
	goto l
be:
	cN = base.I32_wrap_i64(aE)
	eL = cN & 127
	*(*uint8)(unsafe.Add(a, uint32(a2)+1)) = uint8(eL)
	eM = int32(uint32(cN)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(eM)
	bM = 2
	goto l
aC:
	if az != 0 {
		aA = a3
		ar = bh
		ai = a4
		v = Y
		aj = a5
		ak = a6
		al = a7
		as = bi
		am = z
		aa = az
		at = bj
		an = ac
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = eQ
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cO
	cP = cO
	goto aD
aE:
	bN = aA
	goto aF
aG:
	if bN != 0 {
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, _consts[14]))
	a8 = base.B2i32(eT == 0)
	goto aH
aI:
	if a8 != 0 {
		cS = a8
		goto aO
	}
	eV = *(*int32)(unsafe.Add(a, _consts[15]))
	a9 = eV
	goto aJ
aK:
	m.StepsLeft = b - 1
	eX = m.T0[a9].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		A = a9
		P = ar
		B = ai
		C = v
		D = aj
		E = ak
		F = al
		Q = as
		G = am
		H = aa
		R = at
		I = an
		J = 6
		goto a
	}
	bO = eX
	goto aL
aM:
	e0 = 20090600
	e1 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = e1 - bO
	e2 = 20090636
	e3 = *(*int32)(unsafe.Add(a, _consts[17]))
	cQ = e3 - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = cQ
	cR = cQ
	goto aN
aP:
	e5 = *(*int32)(unsafe.Add(a, _consts[18]))
	bP = e5
	goto aQ
aR:
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		A = bP
		P = ar
		B = ai
		C = v
		D = aj
		E = ak
		F = al
		Q = as
		G = am
		H = aa
		R = at
		I = an
		J = 7
		goto a
	}
	goto j
aS:
	m.G0 = l + 112
	m.StepsLeft = b
	return aa
}
func Fn3678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cW, cX, cY, cZ, c0, i, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, d, e, ab, bP, a5, N, k, E, F, bQ, db, dc, dd, de, df int32
	var dg, dh, l, di, dj, bR, dk, ay, f, dl, n, bS, dm, az, dn, aA int32
	var do, bT, aB, dp, a6, O, bU, bV, bW, bX, a7, bY, bZ, b0, a8, b1 int32
	var b2, dq, ac, b3, b4, dr, o, G, ad, ds, b5, dt, b6, du, dv, aC int32
	var dw, b7, aD, dx, dy, dz, b8, dA, aE, dB, b9, a9, ba, dC, ca, c int32
	var dD, cb, aF, dE, cc, cd, H, aG, bb, dF, P, bc, aH, aI, bd, dG int32
	var ce, aJ, cf, cg, ch, be, bf, bg, bh, dH, bi, bj, bk, ci, bl, bm int32
	var aK, cj, aL, g, dI, bn, ck, aM, bo, dJ, bp, ae, cl, aN, dK, cm int32
	var cn, dL, co, cp, bq, aO, dM, cq, cr, af, br, dN, dO, dP, bs, dQ int32
	var ag, ah, Q, R, S, dR, cs, dS, dT, dU, aP, dV, ct, aQ, dW, cu int32
	var bt, dX, dY, dZ, aR, d0, cv, cw, bu, d1, aS, ai, aj, ak, al, d2 int32
	var d3, d4, d5, I, bv, h, T, cx, d6, aT, bw, bx, am, by, cy, cz int32
	var J, bz, bA, cA, cB, cC, aU, cD, d7, cE, cF, cG, aV, an, cH, cI int32
	var bB, bC, bD, bE, cJ, cK, cL, cM, cN, aW, C, U, V, W, X, Y int32
	var d8, d9, aX, ea, eb, aY, ec, ed, ee, bF, ef, eg, eh, ei, ej, cO int32
	var cP, cQ, bG, ek, el, aZ, em, en, eo, cR, a0, D, a1, Z, ao, ap int32
	var aq, ar, as, K, ep, bH, eq, a2, a3, er, es, a4, et, eu, ev, bI int32
	var ew, ex, ey, ez, eA, cS, cT, cU, cV, eB, eC, bJ, eD, eE, bK, bL int32
	var eF, p, q, r, s, t, u, v, w, x, y, z, eG, eH, eI, eJ int32
	var eK, eL, j, eM, eN, eO int32
	var eP, at, au, bM, L, av, bN, aw, bO, eQ, eR, aa, ax, A int64
	_, _, _, _ = eg, ei, ex, ez
	B = 0
	cW = m.G1
	if cW == 2 {
		goto o
	}
	d = l0
	e = l1
	ab = l2
	bP = B
	a5 = B
	N = B
	k = B
	E = B
	F = B
	at = 0
	bQ = B
p:
	db = m.G1
	if db == 2 {
		goto q
	}
	l = B
r:
	di = m.G1
	if di == 0 {
		goto s
	}
	ay = bP
	f = bQ
t:
	dl = m.G1
	if dl == 0 {
		goto u
	}
	o = ab
	G = ay
	ad = a5
v:
	ds = m.G1
	if ad != 0 {
		goto w
	}
	b5 = 1
x:
	if b5 != 0 {
		goto y
	}
	aD = ad
z:
	dx = m.G1
	if dx != 0 {
		goto A
	}
	au = base.I64_extend_i32_s(o) + 1
B:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	aE = N
D:
	dB = m.G1
	if aE != 0 {
		goto E
	}
	b9 = 1
F:
	if b9 == 0 {
		ca = aD
		c = aE
		L = au
		goto G
	}
	a9 = aD
	ba = aE
	bM = au
H:
	dC = m.G1
	if dC == 0 {
		goto I
	}
	ca = a9
	c = ba
	L = bM
G:
	dD = m.G1
	if dD == 0 {
		goto J
	}
	bl = o
	bm = G
	aK = ca
	cj = k
	aL = E
	g = F
K:
	dI = m.G1
	if dI == 0 {
		goto L
	}
	ag = bl
	ah = bm
	Q = aK
	R = cj
	S = aL
M:
	dR = m.G1
	if ah != 0 {
		goto N
	}
	cs = 1
O:
	if cs != 0 {
		goto P
	}
	aQ = ah
Q:
	dW = m.G1
	if dW == 0 {
		goto R
	}
	bt = ag
	av = L
S:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 3) != 0 {
		goto T
	}
	aR = bt
U:
	d0 = m.G1
	if aR != 0 {
		goto V
	}
	cv = 1
W:
	if cv == 0 {
		I = aR
		bv = aQ
		h = Q
		T = R
		cx = S
		bO = av
		goto X
	}
	cw = aR
	bu = aQ
	bN = av
Y:
	d1 = m.G1
	if d1 == 0 {
		goto Z
	}
	aS = cw
	ai = bu
	aj = Q
	ak = R
	al = S
	aw = bN
f:
	d2 = m.G1
	if d2 == 0 {
		goto aa
	}
ab:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(l == 4) != 0 {
		goto ac
	}
ad:
	d5 = m.G1
	if d5 == 0 {
		goto ae
	}
	I = aS
	bv = ai
	h = aj
	T = ak
	cx = al
	bO = aw
X:
	d6 = m.G1
	if d6 == 0 {
		goto af
	}
	cK = d
	cL = bv
	cM = cx
	cN = g
ag:
	aW = cK
	C = I
	U = cL
	V = h
	W = T
	X = cM
	Y = cN
	aa = bO
d:
	d8 = m.G1
	if d8 == 0 {
		goto ah
	}
	aX = aW
ai:
	ea = m.G1
	if ea == 0 {
		goto aj
	}
	aY = aX
ak:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(l == 5) != 0 {
		goto al
	}
	bF = U
am:
	ef = m.G1
	if ef == 0 {
		goto an
	}
	cP = aY
ao:
	cQ = cP
	bG = bF
ap:
	ek = m.G1
	if ek == 0 {
		goto aq
	}
	aZ = cQ
ar:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(l == 6) != 0 {
		goto as
	}
at:
	eo = m.G1
	if C != 0 {
		goto au
	}
	cR = 1
av:
	if cR == 0 {
		bK = C
		bL = f
		goto g
	}
	a0 = aZ
	D = e
	a1 = C
	Z = bG
	ao = V
	ap = c
	aq = W
	ar = X
	as = Y
	ax = aa
	K = f
e:
	ep = m.G1
	if ep == 0 {
		goto aw
	}
	a2 = a0
	a3 = a1
ax:
	er = m.G1
	if er == 0 {
		goto ay
	}
	a4 = a2
az:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 7) != 0 {
		goto aA
	}
	bI = Z
aB:
	ew = m.G1
	if ew == 0 {
		goto aC
	}
	cT = a4
aD:
	cU = cT
	cV = bI
aE:
	eB = m.G1
	if eB == 0 {
		goto aF
	}
	bJ = cU
aG:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(l == 8) != 0 {
		goto aH
	}
aI:
	bK = a3
	bL = K
g:
	eF = m.G1
	if eF == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 48
	c0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	eP = *(*int64)(unsafe.Add(a, uint32(i)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	da = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = c1
	e = da
	ab = c2
	bP = c3
	a5 = c4
	N = c5
	k = c6
	E = c7
	F = c8
	at = eP
	bQ = c9
	goto p
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = z
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = y
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 48
	m.StepsLeft = b
	return 0
q:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	l = dh
	goto r
s:
	dj = m.G0
	bR = dj - 16
	m.G0 = bR
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = dk
	f = bR
	goto t
u:
	if ay != 0 {
		a0 = d
		D = e
		a1 = ab
		Z = ay
		ao = a5
		ap = N
		aq = k
		ar = E
		as = F
		ax = at
		K = f
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bS < 0 {
		goto aK
	}
	b4 = bS
aL:
	dr = *(*int32)(unsafe.Add(a, _consts[24]))
	o = b4
	G = n
	ad = dr
	goto v
aK:
	if n&3 == 0 {
		O = n
		goto b
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dm == 0 {
		goto aM
	}
	az = n + 1
	if az&3 == 0 {
		O = az
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dn == 0 {
		ac = az
		goto c
	}
	aA = n + 2
	if aA&3 == 0 {
		O = aA
		goto b
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if do == 0 {
		ac = aA
		goto c
	}
	bT = 3
	aB = n + bT
	if aB&bT == 0 {
		O = aB
		goto b
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dp == 0 {
		ac = aB
		goto c
	}
	a6 = n + 4
	if a6&3 != 0 {
		ac = a6
		goto c
	}
	O = a6
b:
	bU = O - 5
	bV = O - 4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 4
	bX = bU + bW
	a7 = bV + bW
	bY = *(*int32)(unsafe.Add(a, uint32(a7)))
	bZ = -2139062144
	if (16843008-bY|bY)&bZ == bZ {
		bU = bX
		bV = a7
		goto aN
	}
	b0 = bX
	a8 = a7
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 1
	b2 = b0 + b1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if dq != 0 {
		b0 = b2
		a8 = a8 + b1
		goto aO
	}
	ac = b2
c:
	b3 = ac - n
aP:
	b4 = b3
	goto aL
aM:
	b3 = 0
	goto aP
w:
	b5 = ds
	goto x
y:
	dt = m.G1
	b6 = 0
	if base.B2i32(dt == b6)|base.B2i32(l == b6) != 0 {
		goto aQ
	}
	aC = ad
aR:
	dw = m.G1
	if aC != 0 {
		goto aS
	}
	b7 = 1
aT:
	if b7 == 0 {
		a9 = aC
		ba = N
		bM = at
		goto H
	}
	aD = aC
	goto z
aQ:
	m.StepsLeft = b - 1
	du = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		p = d
		q = e
		r = o
		s = G
		t = ad
		u = N
		v = k
		w = E
		x = F
		A = at
		y = f
		z = 0
		goto a
	}
	aC = du
	goto aR
aS:
	b7 = dw
	goto aT
A:
	au = at
	goto B
C:
	m.StepsLeft = b - 1
	dz = Fn2174(m, au)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	dA = m.G1
	if dA == b8 {
		p = d
		q = e
		r = o
		s = G
		t = aD
		u = N
		v = k
		w = E
		x = F
		A = au
		y = f
		z = b8
		goto a
	}
	aE = dz
	goto D
E:
	b9 = dB
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	a0 = d
	D = e
	a1 = o
	Z = G
	ao = a9
	ap = ba
	aq = k
	ar = E
	as = F
	ax = bM
	K = f
	goto e
J:
	cb = 0
	aF = base.B2i32(o == cb)
	if aF == cb {
		goto aU
	}
aV:
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(dE)
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cc != 0 {
		a0 = d
		D = e
		a1 = cc
		Z = G
		ao = aF
		ap = c
		aq = k
		ar = E
		as = F
		ax = L
		K = f
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch H - 34 {
	case 0, 5:
		goto h
	case 1, 2, 3, 4:
		bi = H
		bj = aF
		bk = k
		goto i
	default:
	}
	switch H - 91 {
	case 0, 5:
		goto h
	default:
		bi = H
		bj = aF
		bk = k
	}
i:
	ci = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	bl = base.B2i32(0 < ci)
	bm = bi
	aK = bj
	cj = bk
	aL = cd
	g = ci
	goto K
aU:
	base.MemoryCopy(m, c, G, o)
	goto aV
h:
	aG = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dF = base.B2i32(bb == aG)
	if bb == aG {
		be = aG
		bf = H
		bg = dF
		bh = k
		goto j
	}
	if H == 91 {
		goto aW
	}
	P = H
aX:
	bc = bb
	aH = aG
	aI = 1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = aI + 1
	if P != bc&255 {
		goto aZ
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c+bd))))
	if P != dG {
		be = aH
		bf = aI
		bg = P
		bh = bd
		goto j
	}
	ce = P
	aJ = aI + 2
a0:
	cf = aH + c
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(ce)
	cg = aH + 1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+c))))
	if ch != 0 {
		bc = ch
		aH = cg
		aI = aJ
		goto aY
	}
	be = cg
	bf = aJ
	bg = P
	bh = cf
j:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(be+c))) = uint8(dH)
	bi = bf
	bj = bg
	bk = bh
	goto i
aW:
	P = 93
	goto aX
aZ:
	ce = bc
	aJ = bd
	goto a0
L:
	if bl == 0 {
		goto a1
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	ck = aK
	aM = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn+aM<<2)))
	dJ = base.B2i32(bo == 0)
	if bo == 0 {
		cp = dJ
		bq = ck
		goto k
	}
	bp = bo
	ae = c
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if cl == aN {
		goto a4
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[22]))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[22]))))
	dL = base.B2i32(cm != cn)
	if cm != cn {
		cp = ae
		bq = dL
		goto k
	}
a5:
	co = 1
	bp = bp + co
	ae = ae + co
	goto a3
l:
	dN = base.B2i32(af == g)
	if af == g {
		aS = dN
		ai = cq
		aj = cr
		ak = af
		al = br
		aw = L
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, _consts[24]))
	if e != 0 {
		goto a6
	}
	bs = 0
a7:
	dQ = base.I32_div_s(bs+3, int32(2))
	ag = dQ
	ah = dO
	Q = bs
	R = af
	S = br
	goto M
a1:
	cq = bm
	cr = aK
	af = 0
	br = aL
	goto l
a8:
	aS = dM
	ai = cp
	aj = bq
	ak = aO
	al = bn
	aw = L
	goto f
k:
	aO = aM + 1
	dM = base.B2i32(aO != g)
	if aO != g {
		ck = bq
		aM = aO
		goto a2
	}
	goto a8
a4:
	dK = base.B2i32(aN == 0)
	if aN == 0 {
		cq = ae
		cr = dK
		af = aM
		br = bn
		goto l
	}
	goto a5
a6:
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = dP
	goto a7
N:
	cs = dR
	goto O
P:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(l == 2) != 0 {
		goto a9
	}
	aP = ah
ba:
	dV = m.G1
	if aP != 0 {
		goto bb
	}
	ct = 1
bc:
	if ct == 0 {
		cw = ag
		bu = aP
		bN = L
		goto Y
	}
	aQ = aP
	goto Q
a9:
	m.StepsLeft = b - 1
	dT = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		p = d
		q = e
		r = ag
		s = ah
		t = Q
		u = c
		v = R
		w = S
		x = g
		A = L
		y = f
		z = 2
		goto a
	}
	aP = dT
	goto ba
bb:
	ct = dV
	goto bc
R:
	cu = ag << 3
	bt = cu
	av = base.I64_extend_i32_u(cu)
	goto S
T:
	m.StepsLeft = b - 1
	dY = Fn2177(m, e, av)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		p = d
		q = e
		r = bt
		s = aQ
		t = Q
		u = c
		v = R
		w = S
		x = g
		A = av
		y = f
		z = 3
		goto a
	}
	aR = dY
	goto U
V:
	cv = d0
	goto W
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	aW = d
	C = 0
	U = bu
	V = Q
	W = R
	X = S
	Y = g
	aa = bN
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3675(m, d, 16816541, f)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		p = d
		q = e
		r = aS
		s = ai
		t = aj
		u = c
		v = ak
		w = al
		x = g
		A = aw
		y = f
		z = 4
		goto a
	}
	goto ad
ae:
	aW = d
	C = 0
	U = ai
	V = aj
	W = ak
	X = al
	Y = g
	aa = aw
	goto d
af:
	aT = I + 4
	bw = 0
	if h <= bw {
		J = bw
		bz = bv
		goto m
	}
	bx = bw
	am = aT
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	if T == by {
		aW = by
		C = I
		U = am
		V = h
		W = T
		X = aT
		Y = g
		aa = bO
		goto d
	}
	if T < by {
		J = bx
		bz = am
		goto m
	}
	cy = am + 4
	cz = bx + 1
	if cz != h {
		bx = cz
		am = cy
		goto bd
	}
	J = h
	bz = cy
m:
	if h <= J {
		bD = bz
		bE = g
		goto n
	}
	bA = (h - J) & 3
	cA = 0
	cB = base.B2i32(bA == cA)
	if cB == cA {
		goto be
	}
	cG = cB
	aV = h
bf:
	if 4294967292 < uint32(J-h) {
		bD = cG
		bE = aV
		goto n
	}
	an = I + aV<<2 + 4
	cH = aV
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 4
	eQ = *(*int64)(unsafe.Add(a, uint32(an-8)))
	*(*int64)(unsafe.Add(a, uint32(an-cI))) = eQ
	bB = an - 16
	eR = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(an-12))) = eR
	bC = cH - cI
	if J < bC {
		an = bB
		cH = bC
		goto bg
	}
	bD = bB
	bE = bC
n:
	*(*int32)(unsafe.Add(a, uint32(I))) = h + 1
	cJ = aT + J<<2
	*(*int32)(unsafe.Add(a, uint32(cJ))) = T
	cK = cJ
	cL = bD
	cM = aT
	cN = bE
	goto ag
be:
	cC = bA
	aU = h<<2 + I
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 4
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU+cD))) = d7
	cE = aU - cD
	cF = cC - 1
	if cF != 0 {
		cC = cF
		aU = cE
		goto bh
	}
	cG = cE
	aV = h - bA
	goto bf
ah:
	d9 = *(*int32)(unsafe.Add(a, _consts[14]))
	aX = base.B2i32(d9 == 0)
	goto ai
aj:
	if aX != 0 {
		cQ = aX
		bG = U
		goto ap
	}
	eb = *(*int32)(unsafe.Add(a, _consts[15]))
	aY = eb
	goto ak
al:
	m.StepsLeft = b - 1
	ed = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		p = aY
		q = e
		r = C
		s = U
		t = V
		u = c
		v = W
		w = X
		x = Y
		A = aa
		y = f
		z = 5
		goto a
	}
	bF = ed
	goto am
an:
	eg = 20090600
	eh = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = eh - bF
	ei = 20090636
	ej = *(*int32)(unsafe.Add(a, _consts[17]))
	cO = ej - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = cO
	cP = cO
	goto ao
aq:
	el = *(*int32)(unsafe.Add(a, _consts[18]))
	aZ = el
	goto ar
as:
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		p = aZ
		q = e
		r = C
		s = bG
		t = V
		u = c
		v = W
		w = X
		x = Y
		A = aa
		y = f
		z = 6
		goto a
	}
	goto at
au:
	cR = eo
	goto av
aw:
	bH = 0
	if D == bH {
		bK = bH
		bL = K
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, _consts[14]))
	a2 = base.B2i32(eq == 0)
	a3 = bH
	goto ax
ay:
	if a2 != 0 {
		cU = a2
		cV = Z
		goto aE
	}
	es = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = es
	goto az
aA:
	m.StepsLeft = b - 1
	eu = m.T0[a4].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		p = a4
		q = D
		r = a3
		s = Z
		t = ao
		u = ap
		v = aq
		w = ar
		x = as
		A = ax
		y = K
		z = 7
		goto a
	}
	bI = eu
	goto aB
aC:
	ex = 20090600
	ey = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ey - bI
	ez = 20090636
	eA = *(*int32)(unsafe.Add(a, _consts[17]))
	cS = eA - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = cS
	cT = cS
	goto aD
aF:
	eC = *(*int32)(unsafe.Add(a, _consts[18]))
	bJ = eC
	goto aG
aH:
	m.StepsLeft = b - 1
	m.T0[bJ].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		p = bJ
		q = D
		r = a3
		s = cV
		t = ao
		u = ap
		v = aq
		w = ar
		x = as
		A = ax
		y = K
		z = 8
		goto a
	}
	goto aI
aJ:
	m.G0 = bL + 16
	m.StepsLeft = b
	return bK
}
func Fn3724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, dJ, dK, dL, dM, dN, g, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var f, n, aF, aG, b7, bq, br, bs, bt, dX, dY, dZ, d0, d1, d2, d3 int32
	var o, d4, d5, aH, d6, b8, b9, ca, I, cb, J, K, aI, ai, d7, d8 int32
	var aj, d9, cc, ea, cd, eb, ec, aJ, ed, ce, bu, ee, ef, eg, cf, eh int32
	var aK, ei, cg, bv, ej, ch, ab, ek, ak, aL, el, em, en, al, eo, ep int32
	var eq, ci, er, cj, ck, cl, cm, cn, d, p, q, es, co, cp, cq, bw int32
	var L, aM, et, F, e, cr, eu, ac, bx, am, cs, ev, an, ct, ew, cu int32
	var ao, cv, by, cw, cx, cy, cz, ex, ey, ap, ez, eA, cA, eB, cB, bz int32
	var eC, aN, cC, cD, cE, G, cF, bA, cG, bB, bC, ad, eD, c, eE, ae int32
	var bD, aq, cH, eF, ar, cI, eG, cJ, as, cK, bE, cL, cM, cN, cO, eH int32
	var eI, at, eJ, eK, cP, eL, eM, cQ, cR, aO, H, j, E, eN, eO, aP int32
	var eP, eQ, aQ, eR, eS, eT, bF, eU, eV, eW, eX, eY, cS, cT, cU, bG int32
	var eZ, e0, aR, e1, e2, bH, au, e3, e4, e5, e6, bI, e7, cV, cW, bJ int32
	var e8, bK, bL, bM, bN, bO, bP, e9, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var fa, aS, aT, aU, aV, aW, aX, aY, fb, fc, c5, aZ, a0, a1, av, aw int32
	var a2, a3, fd, N, ax, a4, ay, k, az, O, fe, c6, a5, bQ, ff, c7 int32
	var c8, c9, af, aA, aB, da, fg, db, a6, P, fh, fi, a7, fj, fk, a8 int32
	var fl, fm, fn, bR, fo, fp, fq, fr, fs, dc, dd, de, bS, ft, fu, a9 int32
	var fv, fw, fx, fy, df, dg, aC, fz, dh, ba, di, dj, dk, dl, dm, bb int32
	var bT, bU, bV, fA, fB, bc, fC, fD, bd, fE, fF, fG, bW, fH, fI, fJ int32
	var fK, fL, dn, do, dp, dq, fM, fN, bX, fO, fP, fQ, r, s, t, u int32
	var v, w, x, y, z, fR, fS, fT, fU, fV, fW, h, fX, fY, fZ int32
	var be, f0, f1, f2, f3, bY, bZ, b0, b1, dr, ds, dt, Q, R, S, bf int64
	var aD, b2, b3, bg, i, du, dv, dw, T, U, l, dx, f4, dy, dz, f5 int64
	var f6, dA, dB, ag, b4, dC, f7, dD, dE, f8, f9, aE, V, bh, ga, gb int64
	var ah, b5, b6, dF, dG, dH, dI, bi, bj, bk, bl, bm, bn, bo, bp, W int64
	var X, Y, Z, A, B, C, D int64
	_, _, _, _, _, _ = eV, eX, fp, fr, fI, fK
	aa = 0
	be = 0
	dJ = m.G1
	if dJ == 2 {
		goto i
	}
	f = l0
	n = l1
	aF = l2
	aG = l3
	b7 = aa
	bq = aa
	br = aa
	bs = aa
	bt = aa
	bY = be
	bZ = be
	b0 = be
	b1 = be
j:
	dX = m.G1
	if dX == 2 {
		goto k
	}
	o = aa
l:
	d4 = m.G1
	if d4 == 0 {
		goto m
	}
	aH = b7
n:
	d6 = m.G1
	if d6 == 0 {
		goto o
	}
	b8 = aG
	b9 = bq
	ca = br
	dr = bY
	ds = bZ
	dt = b0
p:
	I = b8
	cb = aH
	J = b9
	K = ca
	aI = bs
	ai = bt
	Q = dr
	R = ds
	S = dt
	bf = b1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto r
	}
	aj = cb
s:
	d9 = m.G1
	if aj != 0 {
		goto t
	}
	cc = 1
u:
	if cc != 0 {
		goto v
	}
	bu = aj
w:
	ee = m.G1
	if ee != 0 {
		goto x
	}
	aD = Q&4294967264 | 8
y:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	aK = bu
A:
	ei = m.G1
	if aK != 0 {
		goto B
	}
	cg = 1
C:
	if cg == 0 {
		ab = aK
		b3 = aD
		goto D
	}
	bv = aK
	b2 = aD
E:
	ej = m.G1
	if ej == 0 {
		goto F
	}
	ab = bv
	b3 = b2
D:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	aL = aI
H:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	al = ai
J:
	eo = m.G1
	if eo == 0 {
		goto K
	}
	ck = K
	cl = aL
	cm = al
L:
	cn = ab
	d = ck
	p = cl
	q = cm
	i = b3
M:
	es = m.G1
	if es == 0 {
		goto N
	}
	bw = I
	L = cn
	aM = J
	T = Q
	U = R
	l = S
O:
	et = m.G1
	if et == 0 {
		goto P
	}
	cD = n
	cE = bw
	G = L
	cF = aM
	dA = U
Q:
	bA = cD
	cG = cE
	bB = cF
	bC = p
	ad = q
	dB = T
	ag = dA
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = m.G1
	if eD == 0 {
		goto S
	}
	aO = bA
	H = cG
	j = bB
	E = bC
	aE = dB
	V = ag
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	aP = aO
V:
	eP = m.G1
	if eP == 0 {
		goto W
	}
	aQ = aP
X:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(o == 3) != 0 {
		goto Y
	}
	bF = ad
Z:
	eU = m.G1
	if eU == 0 {
		goto aa
	}
	cT = aQ
ab:
	cU = cT
	bG = bF
ac:
	eZ = m.G1
	if eZ == 0 {
		goto ad
	}
	aR = cU
ae:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(o == 4) != 0 {
		goto af
	}
ag:
	bH = aR
	au = bG
ah:
	e3 = m.G1
	if e3 == 0 {
		goto ai
	}
	ah = aE
aj:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(o == 5) != 0 {
		goto ak
	}
	bI = bH
al:
	e7 = m.G1
	if e7 == 0 {
		goto am
	}
	bJ = bI
an:
	e8 = m.G1
	if e8 == 0 {
		N = bJ
		ax = H
		a4 = G
		ay = j
		k = d
		az = E
		O = au
		W = ah
		X = V
		Y = l
		Z = i
		goto b
	}
	bK = bJ
	bL = H
	bM = G
	bN = j
	bO = E
	bP = au
	b5 = ah
	b6 = V
ao:
	e9 = m.G1
	if d != 0 {
		goto ap
	}
	cX = 1
aq:
	if cX == 0 {
		N = bK
		ax = bL
		a4 = bM
		ay = bN
		k = d
		az = bO
		O = bP
		W = b5
		X = b6
		Y = l
		Z = i
		goto b
	}
	cY = bK
	cZ = bL
	c0 = bM
	c1 = bN
	c2 = d
	c3 = bO
	c4 = bP
	dF = b5
	dG = b6
	dH = l
	dI = i
ar:
	fa = m.G1
	if fa == 0 {
		goto as
	}
	aS = cY
	aT = cZ
	aU = c0
	aV = c1
	aW = c2
	aX = c3
	aY = c4
	bi = dF
	bj = dG
	bk = dH
	bl = dI
c:
	fb = m.G1
	if fb == 0 {
		goto at
	}
	c5 = aV
au:
	aZ = aS
	a0 = aT
	a1 = aU
	av = c5
	aw = aW
	a2 = aX
	a3 = aY
	bm = bi
	bn = bj
	bo = bk
	bp = bl
f:
	fd = m.G1
	if fd == 0 {
		goto av
	}
	N = aZ
	ax = a0
	a4 = a1
	ay = av
	k = aw
	az = a2
	O = a3
	W = bm
	X = bn
	Y = bo
	Z = bp
b:
	fe = m.G1
	if fe == 0 {
		goto aw
	}
	a5 = f
	bQ = a4
ax:
	ff = m.G1
	if ff == 0 {
		goto ay
	}
	c7 = ax
	c8 = ay
az:
	c9 = a5
	af = c7
	aA = bQ
	aB = c8
	da = az
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = m.G1
	if fg == 0 {
		goto aB
	}
	a6 = c9
	P = da
aC:
	fh = m.G1
	if fh == 0 {
		goto aD
	}
	a7 = a6
aE:
	fj = m.G1
	if fj == 0 {
		goto aF
	}
	a8 = a7
aG:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(o == 6) != 0 {
		goto aH
	}
	bR = aA
aI:
	fo = m.G1
	if fo == 0 {
		goto aJ
	}
	dd = a8
aK:
	de = dd
	bS = bR
aL:
	ft = m.G1
	if ft == 0 {
		goto aM
	}
	a9 = de
aN:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(o == 7) != 0 {
		goto aO
	}
aP:
	fx = m.G1
	if fx == 0 {
		goto aQ
	}
	df = bS
aR:
	dg = a9
	aC = df
aS:
	fz = m.G1
	if fz == 0 {
		goto aT
	}
	dj = dg
	dk = af
	dl = aB
aU:
	dm = dj
	bb = dk
	bT = aC
	bU = dl
	bV = P
aV:
	fA = m.G1
	if fA == 0 {
		goto aW
	}
	bc = dm
aX:
	fC = m.G1
	if fC == 0 {
		goto aY
	}
	bd = bc
aZ:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(o == 8) != 0 {
		goto a0
	}
	bW = bb
a1:
	fH = m.G1
	if fH == 0 {
		goto a2
	}
	do = bd
a3:
	dp = do
	dq = bW
a4:
	fM = m.G1
	if fM == 0 {
		goto a5
	}
	bX = dp
a6:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(o == 9) != 0 {
		goto a7
	}
a8:
	fQ = m.G1
	if fQ == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 68
	dN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	dP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+28))
	f0 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+40))
	f1 = *(*int64)(unsafe.Add(a, uint32(g)+44))
	f2 = *(*int64)(unsafe.Add(a, uint32(g)+52))
	f3 = *(*int64)(unsafe.Add(a, uint32(g)+60))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = dO
	n = dW
	aF = dP
	aG = dQ
	b7 = dR
	bq = dS
	br = dT
	bs = dU
	bt = dV
	bY = f0
	bZ = f1
	b0 = f2
	b1 = f3
	goto j
a:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = z
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+60)) = D
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 68
	m.StepsLeft = b
	return 0
k:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	o = d3
	goto l
m:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	aH = d5
	goto n
o:
	if aH != 0 {
		cY = n
		cZ = aG
		c0 = aH
		c1 = bq
		c2 = br
		c3 = bs
		c4 = bt
		dF = bY
		dG = bZ
		dH = b0
		dI = b1
		goto ar
	}
	b8 = 8
	b9 = 1
	ca = 0
	dr = 32
	ds = base.I64_extend_i32_s(aG) + base.I64_extend_i32_u(aF)<<37 + 68719476736
	dt = 0
	goto p
r:
	d8 = *(*int32)(unsafe.Add(a, _consts[24]))
	aj = d8
	goto s
t:
	cc = d9
	goto u
v:
	ea = m.G1
	cd = 0
	if base.B2i32(ea == cd)|base.B2i32(o == cd) != 0 {
		goto ba
	}
	aJ = aj
bb:
	ed = m.G1
	if aJ != 0 {
		goto bc
	}
	ce = 1
bd:
	if ce == 0 {
		bv = aJ
		b2 = bf
		goto E
	}
	bu = aJ
	goto w
ba:
	m.StepsLeft = b - 1
	eb = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		r = f
		s = n
		t = I
		u = aj
		v = J
		w = K
		x = aI
		y = ai
		A = Q
		B = R
		C = S
		D = bf
		z = 0
		goto a
	}
	aJ = eb
	goto bb
bc:
	ce = ed
	goto bd
x:
	aD = bf
	goto y
z:
	m.StepsLeft = b - 1
	eg = Fn2177(m, K, aD)
	a = m.M
	b = m.StepsLeft
	cf = 1
	eh = m.G1
	if eh == cf {
		r = f
		s = n
		t = I
		u = bu
		v = J
		w = K
		x = aI
		y = ai
		A = Q
		B = R
		C = S
		D = aD
		z = cf
		goto a
	}
	aK = eg
	goto A
B:
	cg = ei
	goto C
F:
	ch = 7
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ch
	cn = bv
	d = K
	p = ch
	q = 0
	i = b2
	goto M
G:
	ak = I + ab
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(ak))) = bg
	aL = ak
	goto H
I:
	m.StepsLeft = b - 1
	em = Fn3709(m, f, R)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		r = f
		s = n
		t = I
		u = ab
		v = J
		w = K
		x = aL
		y = ai
		A = Q
		B = R
		C = S
		D = b3
		z = 2
		goto a
	}
	al = em
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(aL))) = al
	if al != 0 {
		goto be
	}
	ci = 0
bf:
	*(*int32)(unsafe.Add(a, uint32(ab))) = J
	if uint64(S) <= 31 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 267
	cj = 7
bh:
	ck = ab
	cl = cj
	cm = ci
	goto L
be:
	ep = *(*int32)(unsafe.Add(a, uint32(al)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	ci = (eq ^ -1) & 1
	goto bf
bg:
	er = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cj = er
	goto bh
N:
	du = S + 1
	co = J + 1
	dv = Q + 32
	cp = I + 32
	dw = R + 2147483648
	cq = base.B2i32(p|q == 0)
	if p|q == 0 {
		I = cp
		cb = cq
		J = co
		K = d
		aI = p
		ai = q
		Q = dv
		R = dw
		S = du
		bf = i
		goto q
	}
	bw = cp
	L = cq
	aM = co
	T = dv
	U = dw
	l = du
	goto O
P:
	if p != 0 {
		bK = n
		bL = bw
		bM = L
		bN = aM
		bO = p
		bP = q
		b5 = T
		b6 = U
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto bi
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if aN != 0 {
		aZ = n
		a0 = F
		a1 = L
		av = aN
		aw = d
		a2 = p
		a3 = q
		bm = T
		bn = U
		bo = l
		bp = i
		goto f
	}
	cC = base.B2i32(F <= 0)
	if F <= 0 {
		aZ = cC
		a0 = F
		a1 = L
		av = aN
		aw = d
		a2 = p
		a3 = q
		bm = T
		bn = U
		bo = l
		bp = i
		goto f
	}
	cD = cC
	cE = F
	G = d + 8
	cF = aN
	dA = base.I64_extend_i32_u(F)
	goto Q
bi:
	if F <= 0 {
		aS = n
		aT = F
		aU = L
		aV = aM
		aW = d
		aX = p
		aY = q
		bi = T
		bj = U
		bk = l
		bl = i
		goto c
	}
	e = d + 8
	cr = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = m.G0
	ac = eu - 16
	m.G0 = ac
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(ao)+1)))
	by = cv & 255
	if 0 <= cv {
		goto bl
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(ao)+2)))
	cx = cw & 255
	if 0 <= cw {
		goto bm
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(ao)+3)))
	if 0 <= cy {
		goto bn
	}
	cz = 1
	m.StepsLeft = b - 1
	ex = Fn3701(m, ao+cz, ac+8)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ey & 2147483647
	ap = (ex + cz) & 255
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	m.StepsLeft = b - 1
	ez = Fn3701(m, ap+ao, e+24)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = ez + eA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cA
g:
	m.G0 = ac + 16
	cB = e + 32
	bz = cr + 1
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bz < eC {
		e = cB
		cr = bz
		goto bj
	}
	aS = n
	aT = cB
	aU = L
	aV = bz
	aW = d
	aX = p
	aY = q
	bi = T
	bj = U
	bk = l
	bl = i
	goto c
bo:
	dx = 2147483393
	f4 = int64(*(*int32)(unsafe.Add(a, uint32(e)+16)))
	dy = f4 + base.I64_extend_i32_s(an+1)
	if dx <= dy {
		goto bp
	}
	dz = dy
bq:
	*(*uint32)(unsafe.Add(a, uint32(e)+16)) = uint32(dz)
	m.StepsLeft = b - 1
	eB = Fn3701(m, ct, ac+8)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	f6 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f5 + f6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eB + am + an
	goto g
bk:
	cs = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if am < cs {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto g
br:
	ev = *(*int32)(unsafe.Add(a, uint32(bx)))
	an = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = an + (ev + am)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if ew != 0 {
		goto bo
	}
	cu = an + 1
	if am-cs+cu != 0 {
		an = cu
		goto bt
	}
	goto bs
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = by
	ap = 2
	goto d
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = by<<7&16256 | cx
	ap = 3
	goto d
bn:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cx<<7&16256 | by<<14&2080768 | cy
	ap = 4
	goto d
bp:
	dz = dx
	goto bq
S:
	b4 = ag - 1
	c = G + base.I32_wrap_i64(b4)<<5
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G0
	ae = eE - 16
	m.G0 = ae
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	as = *(*int32)(unsafe.Add(a, uint32(bD)))
	cK = int32(*(*int8)(unsafe.Add(a, uint32(as)+1)))
	bE = cK & 255
	if 0 <= cK {
		goto bw
	}
	cL = int32(*(*int8)(unsafe.Add(a, uint32(as)+2)))
	cM = cL & 255
	if 0 <= cL {
		goto bx
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(as)+3)))
	if 0 <= cN {
		goto by
	}
	cO = 1
	m.StepsLeft = b - 1
	eH = Fn3701(m, as+cO, ae+8)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eI & 2147483647
	at = (eH + cO) & 255
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	m.StepsLeft = b - 1
	eJ = Fn3701(m, at+as, c+24)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = eJ + eK
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cP
h:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = ae + 16
	if eM == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if uint64(ag) < 2 {
		aS = bA
		aT = c
		aU = G
		aV = bB
		aW = d
		aX = bC
		aY = ad
		bi = ag
		bj = b4
		bk = l
		bl = i
		goto c
	}
	cQ = c - 32
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aO = base.B2i32(cR == 0)
	H = c
	j = cQ
	E = cR
	aE = ag
	V = b4
	goto T
bz:
	dC = 2147483393
	f7 = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	dD = f7 + base.I64_extend_i32_s(ar+1)
	if dC <= dD {
		goto bA
	}
	dE = dD
bB:
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(dE)
	m.StepsLeft = b - 1
	eL = Fn3701(m, cI, ae+8)
	a = m.M
	b = m.StepsLeft
	f8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	f9 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f8 + f9
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eL + aq + ar
	goto h
bv:
	cH = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if aq < cH {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto h
bC:
	eF = *(*int32)(unsafe.Add(a, uint32(bD)))
	ar = 0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = ar + (eF + aq)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if eG != 0 {
		goto bz
	}
	cJ = ar + 1
	if aq-cH+cJ != 0 {
		ar = cJ
		goto bE
	}
	goto bD
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bE
	at = 2
	goto e
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bE<<7&16256 | cM
	at = 3
	goto e
by:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cM<<7&16256 | bE<<14&2080768 | cN
	at = 4
	goto e
bA:
	dE = dC
	goto bB
U:
	if aO != 0 {
		bH = aO
		au = ad
		goto ah
	}
	eO = *(*int32)(unsafe.Add(a, _consts[14]))
	aP = base.B2i32(eO == 0)
	goto V
W:
	if aP != 0 {
		cU = aP
		bG = ad
		goto ac
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[15]))
	aQ = eQ
	goto X
Y:
	m.StepsLeft = b - 1
	eS = m.T0[aQ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		r = f
		s = aQ
		t = H
		u = G
		v = j
		w = d
		x = E
		y = ad
		A = aE
		B = V
		C = l
		D = i
		z = 3
		goto a
	}
	bF = eS
	goto Z
aa:
	eV = 20090600
	eW = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = eW - bF
	eX = 20090636
	eY = *(*int32)(unsafe.Add(a, _consts[17]))
	cS = eY - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = cS
	cT = cS
	goto ab
ad:
	e0 = *(*int32)(unsafe.Add(a, _consts[18]))
	aR = e0
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		r = f
		s = aR
		t = H
		u = G
		v = j
		w = d
		x = E
		y = bG
		A = aE
		B = V
		C = l
		D = i
		z = 4
		goto a
	}
	goto ag
ai:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(j))) = bh
	ga = int64(*(*int32)(unsafe.Add(a, uint32(H)+16)))
	gb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	ah = ga + (gb<<37 + aE<<31) + 64424509440
	goto aj
ak:
	m.StepsLeft = b - 1
	e5 = Fn3709(m, f, ah)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		r = f
		s = bH
		t = H
		u = G
		v = j
		w = d
		x = E
		y = au
		A = ah
		B = V
		C = l
		D = i
		z = 5
		goto a
	}
	bI = e5
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	cV = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cW = base.B2i32(cV == 0)
	if cV == 0 {
		bA = cW
		cG = H
		bB = j
		bC = E
		ad = au
		dB = ah
		ag = V
		goto R
	}
	bJ = cW
	goto an
ap:
	cX = e9
	goto aq
as:
	m.StepsLeft = b
	return 0
at:
	fc = *(*int32)(unsafe.Add(a, uint32(f)+44))
	c5 = fc
	goto au
av:
	if av != 0 {
		N = aZ
		ax = a0
		a4 = a1
		ay = av
		k = aw
		az = a2
		O = a3
		W = bm
		X = bn
		Y = bo
		Z = bp
		goto b
	}
	m.StepsLeft = b
	return aw
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = base.B2i32(c6 <= 0)
	bQ = c6
	goto ax
ay:
	if a5 != 0 {
		dm = a5
		bb = ax
		bT = bQ
		bU = ay
		bV = az
		goto aV
	}
	c7 = k + 8
	c8 = 0
	goto az
aB:
	db = *(*int32)(unsafe.Add(a, uint32(af)))
	a6 = base.B2i32(db == 0)
	P = db
	goto aC
aD:
	if a6 != 0 {
		dg = a6
		aC = aA
		goto aS
	}
	fi = *(*int32)(unsafe.Add(a, _consts[14]))
	a7 = base.B2i32(fi == 0)
	goto aE
aF:
	if a7 != 0 {
		de = a7
		bS = aA
		goto aL
	}
	fk = *(*int32)(unsafe.Add(a, _consts[15]))
	a8 = fk
	goto aG
aH:
	m.StepsLeft = b - 1
	fm = m.T0[a8].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		r = a8
		s = N
		t = af
		u = aA
		v = aB
		w = k
		x = P
		y = O
		A = W
		B = X
		C = Y
		D = Z
		z = 6
		goto a
	}
	bR = fm
	goto aI
aJ:
	fp = 20090600
	fq = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = fq - bR
	fr = 20090636
	fs = *(*int32)(unsafe.Add(a, _consts[17]))
	dc = fs - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = dc
	dd = dc
	goto aK
aM:
	fu = *(*int32)(unsafe.Add(a, _consts[18]))
	a9 = fu
	goto aN
aO:
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		r = a9
		s = N
		t = af
		u = bS
		v = aB
		w = k
		x = P
		y = O
		A = W
		B = X
		C = Y
		D = Z
		z = 7
		goto a
	}
	goto aP
aQ:
	fy = *(*int32)(unsafe.Add(a, uint32(k)))
	df = fy
	goto aR
aT:
	dh = af + 32
	ba = aB + 1
	di = base.B2i32(ba < aC)
	if ba < aC {
		c9 = di
		af = dh
		aA = aC
		aB = ba
		da = P
		goto aA
	}
	dj = di
	dk = dh
	dl = ba
	goto aU
aW:
	fB = *(*int32)(unsafe.Add(a, _consts[14]))
	bc = base.B2i32(fB == 0)
	goto aX
aY:
	if bc != 0 {
		dp = bc
		dq = bb
		goto a4
	}
	fD = *(*int32)(unsafe.Add(a, _consts[15]))
	bd = fD
	goto aZ
a0:
	m.StepsLeft = b - 1
	fF = m.T0[bd].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		r = bd
		s = N
		t = bb
		u = bT
		v = bU
		w = k
		x = bV
		y = O
		A = W
		B = X
		C = Y
		D = Z
		z = 8
		goto a
	}
	bW = fF
	goto a1
a2:
	fI = 20090600
	fJ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = fJ - bW
	fK = 20090636
	fL = *(*int32)(unsafe.Add(a, _consts[17]))
	dn = fL - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = dn
	do = dn
	goto a3
a5:
	fN = *(*int32)(unsafe.Add(a, _consts[18]))
	bX = fN
	goto a6
a7:
	m.StepsLeft = b - 1
	m.T0[bX].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		r = bX
		s = N
		t = dq
		u = bT
		v = bU
		w = k
		x = bV
		y = O
		A = W
		B = X
		C = Y
		D = Z
		z = 9
		goto a
	}
	goto a8
a9:
	m.StepsLeft = b
	return 0
}
func Fn4022(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e9, fa, fb, fc, fd, d, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, x, a1, cW, S, T, b5, U, V, as, D, E int32
	var cX, F, G, fs, ft, fu, fv, fw, fx, fy, h, fz, cY, cZ, b6, a2 int32
	var fA, c0, fB, fC, c, fD, fE, O, at, fF, c1, fG, a3, fH, fI, fJ int32
	var fK, fL, W, fM, fN, fO, fP, fQ, fR, X, a4, a5, c2, c3, c4, fS int32
	var fT, fU, fV, fW, fX, fY, b7, fZ, f0, a6, c5, c6, f1, f2, f3, a7 int32
	var au, b8, f4, c7, c8, f5, f6, H, f7, f8, c9, Y, b9, a8, ca, f9 int32
	var da, db, dc, dd, ga, de, df, dg, dh, di, gb, dj, gc, gd, dk, dl int32
	var dm, dn, do, ge, gf, gg, gh, gi, gj, Z, gk, gl, gm, dp, dq, gn int32
	var cb, gp, cc, gq, dr, av, gr, cd, gs, gt, gu, gv, gw, aa, gx, gy int32
	var gz, gA, gB, gC, ce, a9, ba, bb, ds, dt, gD, gE, gF, gG, gH, gI int32
	var gJ, cf, gK, gL, cg, du, gM, gN, gO, bc, bd, ch, gP, dv, dw, gQ int32
	var gR, I, gS, gT, dx, be, bf, ci, gU, dy, dz, dA, gV, dB, dC, dD int32
	var dE, gW, dF, gX, gY, dG, dH, dI, dJ, gZ, g0, g1, g2, g3, g4, ab int32
	var g5, g6, g7, dK, g8, aw, g9, dL, dM, bg, bh, ha, hb, hc, cj, hd int32
	var dN, dO, dP, e, he, ck, hf, cl, bi, cm, ax, hg, cn, dQ, hh, co int32
	var ay, bj, bk, az, hi, dR, cp, dS, J, dT, K, P, ac, bl, dU, dV int32
	var dW, dX, y, hj, dY, hk, hl, dZ, hm, d0, d1, d2, d3, z, A, d4 int32
	var ad, d5, hn, aA, d6, ho, hp, d7, d8, d9, hq, bm, bn, bo, bp, hr int32
	var hs, ht, bq, hu, ea, eb, hv, ec, ed, ee, B, ef, ae, eg, hw, eh int32
	var cq, af, hx, ei, hy, hz, ej, ek, el, br, bs, hA, hB, hC, cr, hD int32
	var bt, bu, aB, hE, hF, bv, bw, bx, hG, hH, hI, by, hJ, em, en, bz int32
	var aC, aD, aE, hK, hL, cs, bA, ct, aF, aG, cu, ag, bB, ah, ai, hM int32
	var hN, eo, bC, cv, cw, hO, cx, hP, hQ, hR, hS, hT, cy, hU, hV, hW int32
	var cz, ep, cA, hX, hY, hZ, h0, h1, h2, h3, cB, h4, h5, bD, h6, eq int32
	var h7, h8, aH, h9, er, ia, ib, es, cC, ic, id, et, ie, ig, eu, ev int32
	var ew, ih, ii, ij, ik, il, im, cD, in, io, ip, ex, iq, aj, ir, ey int32
	var ak, aI, L, bE, ez, aJ, eA, Q, is, eB, bF, bG, it, eC, iu, iv int32
	var iw, eD, eE, eF, eG, eH, al, aK, N, am, eI, eJ, ix, bH, iy, iz int32
	var iA, eK, eL, iB, cE, R, iC, bI, iD, iE, iF, iG, iH, aL, iI, iJ int32
	var iK, iL, iM, i, cF, eM, eN, aM, iN, iO, iP, iQ, iR, iS, iT, bJ int32
	var iU, eO, cG, an, bK, aN, iV, iW, eP, eQ, cH, aO, aP, iX, bL, cI int32
	var cJ, iY, eR, iZ, i0, eS, i1, eT, i2, eU, bM, bN, i3, i4, eV, i5 int32
	var cK, i6, aQ, bO, bP, bQ, i7, i8, i9, cL, cM, cN, cO, cP, ja, jb int32
	var jc, jd, je, jf, aR, jg, jh, ji, eW, jj, cQ, jk, jl, aS, eX, jm int32
	var jn, jo, eY, cR, jp, bR, aT, aU, bS, cS, bT, jq, jr, bU, js, bV int32
	var jt, ju, jv, jw, jx, aV, jy, jz, jA, jB, jC, C, ao, aW, eZ, aX int32
	var jD, jE, jF, jG, jH, jI, jJ, aY, jK, ap, jL, jM, e0, e1, cT, aq int32
	var ar, jN, bW, cU, cV, jO, e2, jP, jQ, e3, jR, e4, jS, e5, bX, jT int32
	var jU, e6, jV, aZ, jW, jX, jY, jZ, bY, bZ, b0, j0, j1, j2, b1, b2 int32
	var b3, b4, j3, j4, j5, j6, j7, j8, a0, j9, ka, kb, e7, kc, e8, kd int32
	var ke, j, k, l, n, o, p, q, r, s, t, u, v, w, kf, kg int32
	var kh, ki, kj, kk, f, kl, km, kn int32
	_ = id
	g = 0
	e9 = m.G1
	if e9 == 2 {
		goto w
	}
	x = l0
	a1 = l1
	cW = g
	S = g
	T = g
	b5 = g
	U = g
	V = g
	as = g
	D = g
	E = g
	cX = g
	F = g
	G = g
x:
	fs = m.G1
	if fs == 2 {
		goto y
	}
	h = g
z:
	fz = m.G1
	if fz == 0 {
		goto A
	}
	b6 = cW
	a2 = cX
B:
	fA = m.G1
	c0 = 0
	if base.B2i32(fA == c0)|base.B2i32(h == c0) != 0 {
		goto C
	}
	c = b5
D:
	fD = m.G1
	if fD == 0 {
		goto E
	}
	O = a1
	at = b6
F:
	fF = m.G1
	if at != 0 {
		goto G
	}
	c1 = 1
H:
	if c1 != 0 {
		goto I
	}
	cc = as
J:
	gq = m.G1
	if gq == 0 {
		goto K
	}
	av = at
L:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	aw = cc
N:
	g9 = m.G1
	if g9 == 0 {
		goto O
	}
	bg = O
	bh = S
P:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	cj = av
R:
	hd = m.G1
	if hd == 0 {
		goto S
	}
T:
	dN = bg
	dO = cj
	dP = bh
	e = aw
U:
	he = m.G1
	if he == 0 {
		goto V
	}
	bi = dN
	cm = dO
	ax = dP
W:
	hg = m.G1
	if hg == 0 {
		goto X
	}
	ay = cm
	bj = T
	bk = U
	az = V
Y:
	hi = m.G1
	if hi == 0 {
		goto Z
	}
	dS = ay
	J = az
	dT = D
	K = E
	P = F
	ac = G
aa:
	bl = bi
	dU = dS
	dV = ax
	dW = bj
	dX = bk
	y = dT
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = m.G1
	if hj == 0 {
		goto ac
	}
	d1 = bl
	d2 = dU
	d3 = dV
	z = dW
ad:
	A = d1
	d4 = d2
	ad = d3
	d5 = dX
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = m.G1
	if hn == 0 {
		goto af
	}
	bm = A
	bn = d4
	bo = ad
	bp = d5
ag:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(h == 4) != 0 {
		goto ah
	}
	bq = bn
ai:
	hu = m.G1
	if hu == 0 {
		goto aj
	}
	eb = bq
ak:
	hv = m.G1
	if hv == 0 {
		goto al
	}
	ed = bm
	ee = bo
am:
	B = ed
	ef = eb
	ae = ee
	eg = bp
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = m.G1
	if hw == 0 {
		goto ao
	}
	cq = ef
	af = eg
ap:
	hx = m.G1
	if hx == 0 {
		goto aq
	}
	br = cq
	bs = af
ar:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 5) != 0 {
		goto as
	}
	cr = B
at:
	hD = m.G1
	if hD == 0 {
		bz = cr
		aC = br
		aD = ae
		aE = bs
		goto e
	}
	bt = cr
	bu = br
	aB = bs
k:
	hE = m.G1
	if hE == 0 {
		goto au
	}
	bv = bt
	bw = bu
	bx = ae
av:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
	by = bw
ax:
	hJ = m.G1
	if hJ == 0 {
		goto ay
	}
	en = by
az:
	bz = bv
	aC = en
	aD = bx
	aE = aB
e:
	hK = m.G1
	if hK == 0 {
		goto aA
	}
	cs = bz
	bA = aC
	ct = aD
	aF = z
	aG = aE
	cu = J
	ag = y
	bB = K
	ah = P
	ai = ac
l:
	hM = m.G1
	if hM == 0 {
		goto aB
	}
	bC = cs
	cv = ct
	cw = cu
aC:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(h == 7) != 0 {
		goto aD
	}
	aj = bC
aE:
	ir = m.G1
	if ir == 0 {
		goto aF
	}
	ey = aj
	ak = bA
	aI = bB
aG:
	L = ey
	bE = cv
	ez = aF
	aJ = c
	eA = aG
	Q = cw
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = m.G1
	if is == 0 {
		goto aI
	}
	bF = ez
	bG = eA
aJ:
	it = m.G1
	if it == 0 {
		goto aK
	}
	eF = L
	eG = bE
	eH = bF
	al = bG
	aK = Q
aL:
	N = eF
	am = eG
	eI = eH
	eJ = aJ
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = m.G1
	if ix == 0 {
		goto aN
	}
	cE = eI
	R = eJ
aO:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(h == 8) != 0 {
		goto aP
	}
	cQ = cE
aQ:
	jk = m.G1
	jl = m.G1
	if jl != 0 {
		goto aR
	}
	aS = base.B2i32(cQ == 0)
aS:
	if aS != 0 {
		goto aT
	}
	eX = 1
aU:
	if eX != 0 {
		goto aV
	}
	cR = R
aW:
	jp = m.G1
	if jp == 0 {
		goto aX
	}
	bR = N
	aT = am
	aU = aS
	bS = cR
	cS = al
	bT = aK
m:
	jq = m.G1
	if jq == 0 {
		goto aY
	}
	bU = cS
aZ:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(h == 10) != 0 {
		goto a0
	}
	e8 = bU
a1:
	kd = m.G1
	if kd == 0 {
		goto a2
	}
b:
	ke = m.G1
	if ke == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 56
	fd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = fe
	a1 = fr
	cW = ff
	S = fg
	T = fh
	b5 = fj
	U = fi
	V = fk
	as = fl
	D = fm
	E = fn
	cX = fo
	F = fp
	G = fq
	goto x
a:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = w
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = v
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 56
	m.StepsLeft = b
	return 0
y:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	h = fy
	goto z
A:
	cY = m.G0
	cZ = cY - 16
	m.G0 = cZ
	b6 = cY
	a2 = cZ
	goto B
C:
	m.StepsLeft = b - 1
	fB = Fn7537(m, a1, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		j = a1
		k = b6
		l = S
		n = T
		o = b5
		p = U
		q = V
		r = as
		s = D
		t = E
		u = F
		v = G
		w = 0
		goto a
	}
	c = fB
	goto D
E:
	fE = *(*int32)(unsafe.Add(a, _consts[25]))
	O = fE
	at = 0
	goto F
G:
	c1 = fF
	goto H
I:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(h == 1) != 0 {
		goto a4
	}
	cb = as
a5:
	gp = m.G1
	if gp == 0 {
		dN = O
		dO = at
		dP = S
		e = cb
		goto U
	}
	cc = cb
	goto J
a4:
	a3 = 0
	fH = m.G1
	if fH == 2 {
		goto a6
	}
	X = O
	a4 = 8199
	a5 = 24
	c2 = a3
	c3 = a3
	c4 = a3
a7:
	fS = m.G1
	if fS == 2 {
		goto a8
	}
	b7 = a3
a9:
	fZ = m.G1
	if fZ == 0 {
		goto ba
	}
	a7 = c2
	au = c3
	b8 = c4
bb:
	f4 = m.G1
	c7 = 0
	if base.B2i32(f4 == c7)|base.B2i32(b7 == c7) != 0 {
		goto bc
	}
	H = a5
bd:
	f7 = m.G1
	f8 = m.G1
	if f8 != 0 {
		goto be
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if H&3 != 0 {
		b9 = X
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if Y&31 != 26 {
		b9 = Y
		goto f
	}
	if Y&127002 == 53274 {
		b9 = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y & -131078
	db = Y
	dc = c9
	dd = au
bf:
	ga = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	de = db
	df = dc
	dg = dd
	dh = base.B2i32(ga&64 == 0)
bg:
	if dh != 0 {
		goto bh
	}
	di = 1
bi:
	if di != 0 {
		goto bj
	}
bk:
	gd = m.G1
	if gd == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dq = 1
	gn = m.G1
	if gn == dq {
		j = O
		k = at
		l = S
		n = T
		o = c
		p = U
		q = V
		r = as
		s = D
		t = E
		u = F
		v = G
		w = dq
		goto a
	}
	cb = dp
	goto a5
a6:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 24
	fL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(W)))
	fN = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = fM
	a4 = fR
	a5 = fN
	c2 = fO
	c3 = fP
	c4 = fQ
	goto a7
o:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = do
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = b8
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 24
	dp = 0
	goto n
a8:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	b7 = fY
	goto a9
ba:
	f0 = m.G0
	a6 = f0 - 16
	m.G0 = a6
	m.StepsLeft = b - 1
	c5 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = c5
	c6 = 12
	f1 = *(*int32)(unsafe.Add(a, uint32(c5+28)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+c6)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+328)))
	a7 = a6
	au = f3
	b8 = a6 + c6
	goto bb
bc:
	c8 = 1
	m.StepsLeft = b - 1
	f5 = Fn5519(m, au, X, a4, c8, a5, b8)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == c8 {
		dk = X
		dl = a4
		dm = a5
		dn = au
		do = 0
		goto o
	}
	H = f5
	goto bd
be:
	de = X
	df = a4
	dg = au
	dh = X
	goto bg
f:
	a8 = int32(uint32(c9-12) >> 2)
	ca = 127
	f9 = base.B2i32(uint32(a8) < uint32(ca))
	if uint32(a8) < uint32(ca) {
		goto bm
	}
	da = ca
bn:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = da<<19 | 1610612736
	db = b9
	dc = a8
	dd = f9
	goto bf
bm:
	da = a8
	goto bn
bh:
	di = f7
	goto bi
bj:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(b7 == 1) != 0 {
		goto bo
	}
bp:
	goto bk
bo:
	m.StepsLeft = b - 1
	Fn5520(m, H)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gc = m.G1
	if gc == dj {
		dk = de
		dl = df
		dm = H
		dn = dg
		do = dj
		goto o
	}
	goto bp
bl:
	m.G0 = a7 + 16
	dp = H
	goto n
K:
	dr = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dr
	av = dr
	goto L
M:
	cd = 0
	gs = m.G1
	if gs == 2 {
		goto bq
	}
	ce = av
	a9 = O
	ba = 7
	bb = 24
	ds = cd
	dt = cd
br:
	gD = m.G1
	if gD == 2 {
		goto bs
	}
	cf = cd
bt:
	gK = m.G1
	if gK == 0 {
		goto bu
	}
	bc = ce
	bd = ds
	ch = dt
bv:
	gP = m.G1
	dv = 0
	if base.B2i32(gP == dv)|base.B2i32(cf == dv) != 0 {
		goto bw
	}
	I = bc
bx:
	gS = m.G1
	gT = m.G1
	if gT != 0 {
		goto by
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if I&3 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if be&31 != 26 {
		goto g
	}
	if be&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = be & -131078
	dz = be
	dA = dx
bz:
	gV = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	dB = dz
	dC = dA
	dD = base.B2i32(gV&64 == 0)
bA:
	if dD != 0 {
		goto bB
	}
	dE = 1
bC:
	if dE != 0 {
		goto bD
	}
bE:
	gY = m.G1
	if gY == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g8 = m.G1
	if g8 == 1 {
		j = O
		k = av
		l = S
		n = T
		o = c
		p = U
		q = V
		r = cc
		s = D
		t = E
		u = F
		v = G
		w = 2
		goto a
	}
	aw = dK
	goto N
bq:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 24
	gw = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(aa)))
	gy = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ce = gx
	a9 = gC
	ba = gy
	bb = gz
	ds = gA
	dt = gB
	goto br
q:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = dJ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = dG
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ch
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 24
	dK = 0
	goto p
bs:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cf = gJ
	goto bt
bu:
	gL = m.G0
	cg = gL - 16
	m.G0 = cg
	du = 12
	gM = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM+du)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN+328)))
	bc = gO
	bd = cg
	ch = cg + du
	goto bv
bw:
	dw = 1
	m.StepsLeft = b - 1
	gQ = Fn5519(m, bc, a9, ba, dw, bb, ch)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == dw {
		dG = bc
		dH = ba
		dI = bb
		dJ = 0
		goto q
	}
	I = gQ
	goto bx
by:
	dB = ba
	dC = bb
	dD = a9
	goto bA
g:
	bf = int32(uint32(dx-12) >> 2)
	ci = 127
	gU = base.B2i32(uint32(bf) < uint32(ci))
	if uint32(bf) < uint32(ci) {
		goto bG
	}
	dy = ci
bH:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = dy<<19 | 1610612736
	dz = gU
	dA = bf
	goto bz
bG:
	dy = bf
	goto bH
bB:
	dE = gS
	goto bC
bD:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(cf == 1) != 0 {
		goto bI
	}
bJ:
	goto bE
bI:
	m.StepsLeft = b - 1
	Fn5520(m, I)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gX = m.G1
	if gX == dF {
		dG = I
		dH = dB
		dI = dC
		dJ = dF
		goto q
	}
	goto bJ
bF:
	m.G0 = bd + 16
	dK = I
	goto p
O:
	dL = aw + 20
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = aw + 12
	*(*int64)(unsafe.Add(a, uint32(dM))) = 0
	bg = dL
	bh = dM
	goto P
Q:
	m.StepsLeft = b - 1
	hb = Fn5619(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		j = bg
		k = av
		l = bh
		n = T
		o = c
		p = U
		q = V
		r = aw
		s = D
		t = E
		u = F
		v = G
		w = 3
		goto a
	}
	cj = hb
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = cj
	goto T
V:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if ck&8192 != 0 {
		goto bK
	}
	hf = *(*int32)(unsafe.Add(a, uint32(x+12)))
	cl = hf
bL:
	bi = ck
	cm = base.B2i32(cl == 0)
	ax = cl
	goto W
bK:
	cl = int32(uint32(ck)>>15) & 127
	goto bL
X:
	if cm != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = cn & 8192
	if dQ != 0 {
		goto bM
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	co = hh
bN:
	if co == 0 {
		goto b
	}
	ay = co
	bj = cn
	bk = dQ
	az = base.B2i32(16 < ax)
	goto Y
bM:
	co = int32(uint32(cn)>>15) & 127
	goto bN
Z:
	if az != 0 {
		cs = bi
		bA = ay
		ct = ax
		aF = bj
		aG = bk
		cu = az
		ag = D
		bB = E
		ah = F
		ai = G
		goto l
	}
	dR = base.B2i32(16 < ay)
	if 16 < ay {
		cs = bi
		bA = dR
		ct = ax
		aF = bj
		aG = bk
		cu = az
		ag = D
		bB = E
		ah = F
		ai = G
		goto l
	}
	cp = 12
	dS = dR
	J = c + cp
	dT = 0
	K = e + cp
	P = x + cp
	ac = x + 20
	goto aa
ac:
	dY = bl & 8192
	if dY == 0 {
		goto bO
	}
	if int32(uint32(bl)>>15)&127 <= y {
		goto b
	}
	dZ = P
bP:
	hm = *(*int32)(unsafe.Add(a, uint32(dZ+y<<2)))
	d0 = 0
	d1 = d0
	d2 = dY
	d3 = d0
	z = hm
	goto ad
bO:
	hk = *(*int32)(unsafe.Add(a, uint32(P)))
	if hk <= y {
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ac)))
	dZ = hl
	goto bP
af:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&8192 == 0 {
		goto bQ
	}
	d7 = base.B2i32(uint32(int32(uint32(aA)>>15)&127) <= uint32(A))
	if uint32(int32(uint32(aA)>>15)&127) <= uint32(A) {
		bz = A
		aC = J
		aD = ad
		aE = d7
		goto e
	}
	d8 = J
	d9 = d7
bR:
	hq = *(*int32)(unsafe.Add(a, uint32(d8+ad)))
	bm = A + 1
	bn = hq
	bo = ad + 4
	bp = d9
	goto ag
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	ho = base.B2i32(d6 <= A)
	if d6 <= A {
		bz = A
		aC = ho
		aD = ad
		aE = aA
		goto e
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d8 = hp
	d9 = aA
	goto bR
ah:
	m.StepsLeft = b - 1
	hs = Fn3969(m, z, bn)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		j = bm
		k = bn
		l = bo
		n = z
		o = c
		p = bp
		q = J
		r = e
		s = y
		t = K
		u = P
		v = ac
		w = 4
		goto a
	}
	bq = hs
	goto ai
aj:
	ea = base.B2i32(bq == 0)
	if bq == 0 {
		A = bm
		d4 = ea
		ad = bo
		d5 = bp
		goto ae
	}
	eb = ea
	goto ak
al:
	ec = 0
	ed = ec
	ee = ec
	goto am
ao:
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = eh & 8192
	af = eh
	goto ap
aq:
	if cq == 0 {
		goto bS
	}
	ej = base.B2i32(uint32(B) < uint32(int32(uint32(af)>>15)&127))
	if uint32(B) < uint32(int32(uint32(af)>>15)&127) {
		bt = B
		bu = K
		aB = ej
		goto k
	}
	ek = K
	el = ej
bT:
	br = ek
	bs = el
	goto ar
bS:
	ei = *(*int32)(unsafe.Add(a, uint32(K)))
	hy = base.B2i32(ei <= B)
	if ei <= B {
		ek = hy
		el = af
		goto bT
	}
	hz = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bt = B
	bu = hz
	aB = af
	goto k
as:
	m.StepsLeft = b - 1
	hB = Fn3907(m, e, z)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		j = B
		k = br
		l = ae
		n = z
		o = c
		p = bs
		q = J
		r = e
		s = y
		t = K
		u = P
		v = ac
		w = 5
		goto a
	}
	cr = hB
	goto at
au:
	hF = *(*int32)(unsafe.Add(a, uint32(bu+ae)))
	bv = bt + 1
	bw = hF
	bx = ae + 4
	goto av
aw:
	m.StepsLeft = b - 1
	hH = Fn3969(m, z, bw)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		j = bv
		k = bw
		l = bx
		n = z
		o = c
		p = aB
		q = J
		r = e
		s = y
		t = K
		u = P
		v = ac
		w = 6
		goto a
	}
	by = hH
	goto ax
ay:
	em = base.B2i32(by == 0)
	if by == 0 {
		B = bv
		ef = em
		ae = bx
		eg = aB
		goto an
	}
	en = em
	goto az
aA:
	hL = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = hL
	dU = aC
	dV = aD
	dW = z
	dX = aE
	y = y + 1
	goto ab
aB:
	if aG != 0 {
		goto bU
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eo = hN
bV:
	bC = eo
	cv = 0
	cw = c + 12
	goto aC
bU:
	eo = int32(uint32(aF)>>15) & 127
	goto bV
aD:
	cx = 0
	hP = m.G1
	if hP == 2 {
		goto bW
	}
	cz = bC
	ep = cx
	cA = cx
bX:
	hX = m.G1
	if hX == 2 {
		goto bY
	}
	cB = cx
bZ:
	h4 = m.G1
	if h4 == 0 {
		goto b0
	}
	bD = ep
b1:
	h6 = m.G1
	eq = 0
	if base.B2i32(h6 == eq)|base.B2i32(cB == eq) != 0 {
		goto b2
	}
	aH = bD
b3:
	h9 = m.G1
	if h9 == 0 {
		goto b4
	}
	cC = cA
b5:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(cB == 1) != 0 {
		goto b6
	}
b7:
	ig = m.G1
	if ig == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iq = m.G1
	if iq == 1 {
		j = bC
		k = bA
		l = cv
		n = aF
		o = c
		p = aG
		q = cw
		r = e
		s = ag
		t = bB
		u = ah
		v = ai
		w = 7
		goto a
	}
	aj = ex
	goto aE
bW:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 12
	hT = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(cy)))
	hV = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	cz = hU
	ep = hW
	cA = hV
	goto bX
s:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ew
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cz
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = ev
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 12
	ex = 0
	goto r
bY:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	cB = h3
	goto bZ
b0:
	h5 = *(*int32)(unsafe.Add(a, _consts[28]))
	bD = h5
	goto b1
b2:
	m.StepsLeft = b - 1
	h7 = Fn5532(m, bD, 24, 19472476)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		eu = bD
		ev = cA
		ew = 0
		goto s
	}
	aH = h7
	goto b3
b4:
	er = aH + 20
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(aH+16))))
	if ia&1 != 0 {
		goto b9
	}
	ib = *(*int32)(unsafe.Add(a, uint32(er)))
	es = ib
ca:
	cC = es
	goto b5
b9:
	es = er
	goto ca
b6:
	m.StepsLeft = b - 1
	id = Fn9337(m, cC, 19472548, cz)
	a = m.M
	b = m.StepsLeft
	et = 1
	ie = m.G1
	if ie == et {
		eu = aH
		ev = cC
		ew = et
		goto s
	}
	goto b7
b8:
	ex = aH
	goto r
aF:
	if aj == 0 {
		goto t
	}
	if aj&3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 0
t:
	ey = 0
	ak = aj
	aI = c + 20
	goto aG
aI:
	eB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bF = eB & 8192
	bG = eB
	goto aJ
aK:
	if bF == 0 {
		goto cb
	}
	iw = base.B2i32(uint32(L) < uint32(int32(uint32(bG)>>15)&127))
	if uint32(L) < uint32(int32(uint32(bG)>>15)&127) {
		bR = L
		aT = bE
		aU = Q
		bS = aJ
		cS = iw
		bT = Q
		goto m
	}
	eD = Q
cc:
	eE = 0
	eF = eE
	eG = eE
	eH = eD
	al = x + 12
	aK = x + 20
	goto aL
cb:
	eC = *(*int32)(unsafe.Add(a, uint32(Q)))
	iu = base.B2i32(eC <= L)
	if eC <= L {
		eD = bF
		goto cc
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aI)))
	bR = L
	aT = bE
	aU = iv
	bS = aJ
	cS = iu
	bT = Q
	goto m
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if bH&8192 == 0 {
		goto cd
	}
	iA = base.B2i32(uint32(int32(uint32(bH)>>15)&127) <= uint32(N))
	if uint32(int32(uint32(bH)>>15)&127) <= uint32(N) {
		goto b
	}
	eK = iA
	eL = al
ce:
	iB = *(*int32)(unsafe.Add(a, uint32(am+eL)))
	cE = eK
	R = iB
	goto aO
cd:
	iy = *(*int32)(unsafe.Add(a, uint32(al)))
	if iy <= N {
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aK)))
	eK = bH
	eL = iz
	goto ce
aP:
	bI = 0
	iD = m.G1
	if iD == 2 {
		goto cf
	}
	i = ak
	cF = R
	eM = bI
	eN = bI
	aM = bI
cg:
	iN = m.G1
	if iN == 2 {
		goto ch
	}
	bJ = bI
ci:
	iU = m.G1
	if iU == 0 {
		goto cj
	}
	an = cF
	bK = eM
	aN = eN
ck:
	iV = m.G1
	if iV == 0 {
		goto cl
	}
	cH = an
	aO = aN
	aP = aM
cm:
	iX = m.G1
	if iX == 0 {
		goto cn
	}
	cJ = cH
co:
	iY = m.G1
	eR = 0
	if base.B2i32(iY == eR)|base.B2i32(bJ == eR) != 0 {
		goto cp
	}
cq:
	i0 = m.G1
	if i0 == 0 {
		goto cr
	}
	eS = cJ
cs:
	i1 = m.G1
	if i1 == 0 {
		goto ct
	}
	bM = i
	bN = eS
cu:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(bJ == 1) != 0 {
		goto cv
	}
	cK = bM
cw:
	i6 = m.G1
	if i6 == 0 {
		goto cx
	}
	aQ = cK
	bO = bN
	bP = aO
	bQ = aP
h:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(bJ == 2) != 0 {
		goto cy
	}
cz:
	i9 = m.G1
	if i9 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jj = m.G1
	if jj == 1 {
		j = N
		k = ak
		l = am
		n = cE
		o = R
		p = al
		q = aK
		r = e
		s = ag
		t = aI
		u = ah
		v = ai
		w = 8
		goto a
	}
	cQ = eW
	goto aQ
cf:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 20
	iH = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(aL)))
	iJ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	i = iI
	cF = iM
	eM = iJ
	eN = iK
	aM = iL
	goto cg
i:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = cP
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cL
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = cO
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 20
	eW = 0
	goto u
ch:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	bJ = iT
	goto ci
cj:
	eO = m.G0
	cG = eO - 16
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = cF
	an = base.B2i32(i == 0)
	bK = cG
	aN = eO
	goto ck
cl:
	if an != 0 {
		aQ = i
		bO = an
		bP = aN
		bQ = aM
		goto h
	}
	if i&3 != 0 {
		aQ = i
		bO = an
		bP = aN
		bQ = aM
		goto h
	}
	iW = *(*int32)(unsafe.Add(a, uint32(i)))
	if iW&31 != 12 {
		aQ = i
		bO = an
		bP = aN
		bQ = aM
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, uint32(i+16)))
	eQ = eP & -2
	cH = eQ
	aO = eQ
	aP = eP
	goto cm
cn:
	bL = cH
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL == 19472476 {
		eS = bL
		goto cs
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bL+52)))
	if cI != 0 {
		bL = cI
		goto cB
	}
	cJ = cI
	goto co
cp:
	m.StepsLeft = b - 1
	Fn4999(m, aO, 19472476)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		cL = i
		cM = cJ
		cN = aO
		cO = aP
		cP = 0
		goto i
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	eT = i + 20
	if aP&1 != 0 {
		goto cC
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = i2
cD:
	bM = eU
	bN = bK + 12
	goto cu
cC:
	eU = eT
	goto cD
cv:
	m.StepsLeft = b - 1
	i4 = Fn9350(m, bM, bN)
	a = m.M
	b = m.StepsLeft
	eV = 1
	i5 = m.G1
	if i5 == eV {
		cL = bM
		cM = bN
		cN = aO
		cO = aP
		cP = eV
		goto i
	}
	cK = i4
	goto cw
cx:
	m.G0 = bK + 16
	eW = base.B2i32(cK != 0)
	goto u
cy:
	m.StepsLeft = b - 1
	Fn5000(m, aQ, 16796398)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		cL = aQ
		cM = bO
		cN = bP
		cO = bQ
		cP = 2
		goto i
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aS = cQ
	goto aS
aT:
	eX = jk
	goto aU
aV:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 9) != 0 {
		goto cE
	}
	eY = R
cF:
	cR = eY
	goto aW
cE:
	m.StepsLeft = b - 1
	jn = Fn3907(m, e, R)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		j = N
		k = ak
		l = am
		n = aS
		o = R
		p = al
		q = aK
		r = e
		s = ag
		t = aI
		u = ah
		v = ai
		w = 9
		goto a
	}
	eY = jn
	goto cF
aX:
	N = N + 1
	am = am + 4
	eI = aS
	eJ = cR
	goto aM
aY:
	jr = *(*int32)(unsafe.Add(a, uint32(aT+aU)))
	bU = jr
	goto aZ
a0:
	bV = 0
	jt = m.G1
	if jt == 2 {
		goto cG
	}
	C = ak
	ao = bU
	aW = bV
	eZ = bV
	aX = bV
cH:
	jD = m.G1
	if jD == 2 {
		goto cI
	}
	aY = bV
cJ:
	jK = m.G1
	if jK != 0 {
		goto cK
	}
	ap = base.B2i32(C == 0)
cL:
	jL = m.G1
	if jL == 0 {
		goto cM
	}
	cT = aW
	aq = ap
	ar = aX
cN:
	jN = m.G1
	if jN == 0 {
		goto cO
	}
	cV = cT
cP:
	jO = m.G1
	e2 = 0
	if base.B2i32(jO == e2)|base.B2i32(aY == e2) != 0 {
		goto cQ
	}
cR:
	jQ = m.G1
	if jQ == 0 {
		goto cS
	}
	e3 = cV
cT:
	jR = m.G1
	if jR == 0 {
		goto cU
	}
	bX = e3
cV:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(aY == 1) != 0 {
		goto cW
	}
	aZ = bX
cX:
	jW = m.G1
	if jW == 0 {
		goto cY
	}
cZ:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(aY == 2) != 0 {
		goto c0
	}
c:
	jZ = m.G1
	if jZ == 0 {
		goto c1
	}
	bY = aZ
	bZ = aq
	b0 = ar
j:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(aY == 3) != 0 {
		goto c2
	}
c3:
	j2 = m.G1
	if j2 == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kc = m.G1
	if kc == 1 {
		j = bR
		k = ak
		l = aT
		n = aU
		o = bS
		p = bU
		q = bT
		r = e
		s = ag
		t = aI
		u = ah
		v = ai
		w = 10
		goto a
	}
	e8 = e7
	goto a1
cG:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 20
	jx = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(aV)))
	jz = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	C = jy
	ao = jC
	aW = jz
	eZ = jA
	aX = jB
	goto cH
d:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = b4
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = C
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = b3
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 20
	e7 = 0
	goto v
cI:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	aY = jJ
	goto cJ
cK:
	ap = eZ
	goto cL
cM:
	if ap != 0 {
		bY = aW
		bZ = ap
		b0 = aX
		goto j
	}
	if C&3 != 0 {
		bY = aW
		bZ = ap
		b0 = aX
		goto j
	}
	jM = *(*int32)(unsafe.Add(a, uint32(C)))
	if jM&31 != 12 {
		bY = aW
		bZ = ap
		b0 = aX
		goto j
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	e1 = e0 & -2
	cT = e1
	aq = e1
	ar = e0
	goto cN
cO:
	bW = cT
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW == 19472476 {
		e3 = bW
		goto cT
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bW+52)))
	if cU != 0 {
		bW = cU
		goto c5
	}
	cV = cU
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn4999(m, aq, 19472476)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		b1 = cV
		b2 = aq
		b3 = ar
		b4 = 0
		goto d
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	e4 = C + 20
	if ar&1 != 0 {
		goto c6
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = jS
c7:
	bX = e5
	goto cV
c6:
	e5 = e4
	goto c7
cW:
	m.StepsLeft = b - 1
	jU = Fn9347(m, bX, ao)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	jV = m.G1
	if jV == e6 {
		b1 = bX
		b2 = aq
		b3 = ar
		b4 = e6
		goto d
	}
	aZ = jU
	goto cX
cY:
	if aZ != 0 {
		goto c
	}
	if ao == 0 {
		goto c
	}
	if ao&3 != 0 {
		goto c
	}
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn5526(m, C, ao)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		b1 = aZ
		b2 = aq
		b3 = ar
		b4 = 2
		goto d
	}
	goto c
c1:
	e7 = base.B2i32(aZ == 0)
	goto v
c2:
	m.StepsLeft = b - 1
	Fn5000(m, C, 16796398)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		b1 = bY
		b2 = bZ
		b3 = b0
		b4 = 3
		goto d
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	L = bR + 1
	bE = aT + 4
	ez = aU
	aJ = bS
	eA = e8
	Q = bT
	goto aH
a3:
	m.G0 = a2 + 16
	m.StepsLeft = b
	return e
}
func Fn4314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fW, fX, fY, fZ, f0, D, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var t, u, W, dt, aj, du, P, z, v, ga, gb, gc, gd, ge, gf, gg int32
	var d, gh, dv, dw, bM, c, gi, dx, aL, gj, gk, gl, gm, gn, ak, gp int32
	var gq, gr, gs, gt, Q, al, dy, dz, dA, gu, gv, gw, gx, gy, gz, gA int32
	var aM, gB, gC, dB, dC, am, aN, an, gD, dD, gE, dE, gF, gG, aO, gH int32
	var gI, gJ, aP, bN, gK, X, gL, gM, dF, gN, bO, gO, dG, gP, gQ, gR int32
	var dH, gS, bP, gT, dI, aQ, gU, bQ, bR, bS, gV, gW, gX, gY, gZ, g0 int32
	var ao, g1, g2, g3, dJ, g4, bT, g5, g6, ap, dK, g7, g8, g9, ha, hb int32
	var hc, dL, hd, he, aR, bU, hf, hg, hh, hi, hj, hk, hl, hm, dM, dN int32
	var bV, hn, ho, dO, hp, hq, hr, hs, ht, hu, hv, dP, hw, hx, hy, dQ int32
	var dR, hz, w, hA, bW, hB, bX, dS, aS, dT, dU, dV, aT, hC, bY, aq int32
	var hD, bZ, dW, hE, hF, b0, dX, hG, hH, b1, dY, hI, hJ, dZ, aU, hK int32
	var b2, b3, d0, ar, aV, hL, d1, b4, hM, d2, b5, aW, b6, aX, b7, b8 int32
	var b9, hN, hO, hP, A, E, y, p, ca, aY, hQ, cb, hR, d3, cc, hS int32
	var cd, hT, hU, hV, hW, hX, d4, hY, hZ, d5, d6, h0, h1, h2, h3, h4 int32
	var h5, h6, d7, h7, h8, d8, h9, aZ, a0, ia, ib, d9, a1, ic, ea, id int32
	var ie, eb, ce, ig, ih, ii, ij, ik, il, im, ec, in, io, ip, ed, iq int32
	var F, ir, is, it, iu, ee, Y, a2, iv, cf, iw, a3, as, at, ix, iy int32
	var iz, a4, iA, ef, iB, eg, eh, Z, a5, a6, a7, iC, ei, ej, ek, el int32
	var a8, R, S, a9, iD, ba, iE, em, cg, iF, en, ch, iG, eo, ep, eq int32
	var bb, iH, ci, au, iI, cj, er, iJ, iK, ck, es, iL, iM, cl, et, iN int32
	var iO, eu, bc, iP, cm, ev, av, aw, bd, iQ, aa, iR, iS, iT, iU, iV int32
	var ab, iW, iX, iY, iZ, i0, i1, B, ew, cn, ex, co, cp, i2, i3, i4 int32
	var i5, i6, i7, i8, cq, i9, ja, ey, jb, cr, ax, jc, ez, cs, jd, eA int32
	var je, jf, ac, jg, jh, ji, jj, eB, ad, ct, jk, eC, jl, be, cu, cv int32
	var jm, jn, eD, jo, eE, jp, jq, eF, ay, eG, jr, eH, cw, js, eI, eJ int32
	var eK, eL, eM, jt, ju, jv, jw, jx, jy, ae, jz, jA, jB, eN, jC, cx int32
	var jD, eO, bf, cy, jE, jF, jG, I, J, bg, cz, af, K, q, r, jH int32
	var eP, eQ, eR, bh, az, jI, bi, jJ, jK, jL, jM, jN, bj, jO, jP, jQ int32
	var jR, bk, eS, eT, eU, jS, jT, jU, jV, jW, jX, jY, cA, jZ, j0, cB int32
	var bl, bm, cC, j1, eV, j2, j3, bn, j4, j5, eW, eX, j6, j7, eY, j8 int32
	var eZ, e0, j9, e1, e2, ka, kb, kc, kd, ke, kf, bo, kg, kh, ki, e3 int32
	var kj, cD, kk, bp, kl, cE, aA, km, cF, e4, kn, ko, cG, e5, kp, kq int32
	var cH, e6, kr, ks, e7, bq, kt, cI, cJ, br, cK, ku, kv, kw, C, s int32
	var x, cL, kx, ky, kz, o, kA, kB, aB, kC, e8, kD, kE, kF, cM, kG int32
	var cN, kH, T, kI, kJ, kK, G, kL, kM, kN, bs, L, kO, bt, kP, cO int32
	var aC, kQ, cP, e9, kR, kS, cQ, fa, kT, kU, cR, fb, kV, kW, fc, bu int32
	var kX, cS, fd, U, kY, kZ, k0, fe, k1, k2, k3, k4, k5, bv, k6, k7 int32
	var k8, k9, bw, V, bx, ff, la, lb, lc, ld, le, lf, lg, cT, lh, li int32
	var fg, aD, lj, fh, lk, ll, lm, ln, cU, lo, lp, fi, cV, lq, cW, lr int32
	var ls, lt, fj, fk, fl, lu, lv, lw, lx, ly, lz, by, lA, lB, lC, lD int32
	var lE, lF, aE, lG, fm, lH, lI, lJ, cX, lK, bz, lL, bA, lM, fn, lN int32
	var lO, fo, fp, fq, fr, cY, fs, ft, fu, fv, lP, fw, aF, bB, N, cZ int32
	var c0, c1, c2, lQ, bC, lR, c3, aG, lS, c4, fx, lT, lU, c5, fy, lV int32
	var lW, c6, fz, lX, lY, fA, bD, c7, c8, fB, lZ, l3, ag, fC, aH, bE int32
	var l4, fD, c9, l5, fE, da, bF, db, l6, l7, l8, fF, ah, dc, dd, bG int32
	var de, df, dg, l9, bH, ma, dh, aI, mb, di, fG, mc, md, dj, fH, me int32
	var mf, dk, fI, mg, mh, fJ, bI, dl, dm, fK, mi, mj, ai, bJ, mk, ml int32
	var mm, fL, aJ, fM, dn, fN, fO, fP, fQ, mn, bK, mo, do, aK, mp, dp int32
	var fR, mq, mr, dq, fS, ms, mt, dr, fT, mu, mv, fU, bL, mw, ds, fV int32
	var mx, my, mz, e, f, g, h, i, j, k, l, n, mA, mB, mC, mD int32
	var mE, mF, H, mG, mH, mI int32
	_ = lr
	O = 0
	fW = m.G1
	if fW == 2 {
		goto P
	}
	t = l0
	u = l1
	W = l2
	dt = O
	aj = O
	du = O
	P = O
	z = O
	v = O
Q:
	ga = m.G1
	if ga == 2 {
		goto R
	}
	d = O
S:
	gh = m.G1
	if gh == 0 {
		goto T
	}
	bM = dt
	c = du
U:
	gi = m.G1
	dx = 0
	if base.B2i32(gi == dx)|base.B2i32(d == dx) != 0 {
		goto V
	}
	bT = bM
W:
	g5 = m.G1
	g6 = m.G1
	if g6 != 0 {
		goto X
	}
	ap = base.B2i32(bT == 0)
Y:
	if ap != 0 {
		goto Z
	}
	dK = 1
aa:
	if dK != 0 {
		goto ab
	}
	I = t
	J = u
	bg = W
	cz = ap
	af = aj
	K = P
	q = z
	r = v
ac:
	jH = m.G1
	if jH == 0 {
		goto ad
	}
	bh = bg
	az = cz
ae:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(d == 7) != 0 {
		goto af
	}
	cD = I
ag:
	kk = m.G1
	if kk == 0 {
		goto ah
	}
	br = cD
	cK = J
ai:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
ak:
	kw = m.G1
	if kw == 0 {
		goto al
	}
	C = br
	s = cK
	x = bh
	cL = az
am:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(d == 9) != 0 {
		goto an
	}
	o = cL
ao:
	kA = m.G1
	if kA == 0 {
		goto ap
	}
	aB = af
aq:
	kC = m.G1
	if aB != 0 {
		goto ar
	}
	e8 = 1
as:
	if e8 != 0 {
		goto at
	}
	cN = aB
au:
	kH = m.G1
	if kH != 0 {
		goto av
	}
	T = o + 4
aw:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(d == 11) != 0 {
		goto ax
	}
	G = cN
ay:
	kL = m.G1
	if kL == 0 {
		goto az
	}
aA:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(d == 12) != 0 {
		goto aB
	}
aC:
	bs = G
	L = T
f:
	kO = m.G1
	if kO == 0 {
		goto aD
	}
	U = bs
aE:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(d == 13) != 0 {
		goto aF
	}
aG:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(d == 14) != 0 {
		goto aH
	}
aI:
	lE = m.G1
	if lE == 0 {
		goto aJ
	}
	aE = C
aK:
	lG = m.G1
	if aE != 0 {
		goto aL
	}
	fm = 1
aM:
	if fm != 0 {
		goto aN
	}
	bz = aE
aO:
	lL = m.G1
	if lL != 0 {
		goto aP
	}
	bA = c + 108
aQ:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(d == 16) != 0 {
		goto aR
	}
	fo = bz
aS:
	fp = fo
	fq = bA
	fr = x
	cY = o
	fs = U
	ft = L
	fu = q
	fv = r
aT:
	lP = m.G1
	if lP == 0 {
		goto aU
	}
	fw = fp
	aF = fq
	bB = fr
	N = cY
	cZ = fs
	c0 = ft
	c1 = fu
	c2 = fv
aV:
	lQ = m.G1
	if lQ == 0 {
		goto aW
	}
	bF = fw
	db = aF
aX:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(d == 17) != 0 {
		goto aY
	}
aZ:
	l8 = m.G1
	if l8 == 0 {
		goto a0
	}
	fF = bF
	ah = db
	dc = bB
	dd = N
	bG = cZ
	de = c0
	df = c1
	dg = c2
a1:
	l9 = m.G1
	if l9 == 0 {
		goto a2
	}
	bJ = fF
a3:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(d == 18) != 0 {
		goto a4
	}
a5:
	mm = m.G1
	if mm == 0 {
		goto a6
	}
	fL = bJ
	aJ = ah
	fM = dc
	dn = dd
	fN = bG
	fO = de
	fP = df
	fQ = dg
a7:
	mn = m.G1
	if mn == 0 {
		goto a8
	}
a9:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(d == 19) != 0 {
		goto ba
	}
bb:
	mz = m.G1
	if mz == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 36
	f0 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(D)))
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t = f1
	u = f9
	W = f2
	dt = f3
	aj = f4
	du = f5
	P = f6
	z = f7
	v = f8
	goto Q
a:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = n
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = l
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 36
	m.StepsLeft = b
	return 0
R:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	d = gg
	goto S
T:
	dv = m.G0
	dw = dv - 112
	m.G0 = dw
	bM = dv
	c = dw
	goto U
V:
	aL = 0
	gj = m.G1
	if gj == 2 {
		goto bd
	}
	Q = t
	al = u
	dy = aL
	dz = aL
	dA = aL
be:
	gu = m.G1
	if gu == 2 {
		goto bf
	}
	aM = aL
bg:
	gB = m.G1
	if gB == 0 {
		goto bh
	}
	am = dy
	aN = dz
	an = dA
bi:
	gD = m.G1
	if aN != 0 {
		goto bj
	}
	dD = 1
bk:
	if dD == 0 {
		aQ = am
		goto g
	}
	gE = m.G1
	dE = 0
	if base.B2i32(gE == dE)|base.B2i32(aM == dE) != 0 {
		goto bl
	}
	aO = aN
bm:
	gH = m.G1
	if gH == 0 {
		goto bn
	}
	aP = am
	bN = aO
bo:
	gK = m.G1
	if gK == 0 {
		goto bp
	}
	X = aP
bq:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(aM == 1) != 0 {
		goto br
	}
	bO = bN
bs:
	gO = m.G1
	if bO != 0 {
		goto bt
	}
	dG = 1
bu:
	if dG == 0 {
		bP = X
		goto k
	}
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(aM == 2) != 0 {
		goto bv
	}
	dH = Q
bw:
	gS = m.G1
	if dH|gS == 0 {
		aQ = X
		goto g
	}
	bP = X
k:
	gT = m.G1
	if gT != 0 {
		goto bx
	}
	dI = 6
by:
	aQ = dI
g:
	gU = m.G1
	if gU == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g4 = m.G1
	if g4 == 1 {
		e = t
		f = u
		g = W
		h = bM
		i = aj
		j = P
		k = z
		l = v
		n = 0
		goto a
	}
	bT = dJ
	goto W
bd:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 20
	gn = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(ak)))
	gq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Q = gp
	al = gt
	dy = gq
	dz = gr
	dA = gs
	goto be
h:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = bS
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = Q
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = an
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 20
	dJ = 0
	goto l
bf:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	aM = gA
	goto bg
bh:
	gC = m.G0
	dB = gC - 16
	m.G0 = dB
	dC = 0
	am = dC
	aN = base.B2i32(Q == dC)
	an = dB
	goto bi
bj:
	dD = gD
	goto bk
bl:
	m.StepsLeft = b - 1
	gF = Fn10625(m, Q, al, an)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		bQ = am
		bR = aN
		bS = 0
		goto h
	}
	aO = gF
	goto bm
bn:
	gI = base.B2i32(aO == 0)
	if aO == 0 {
		aQ = am
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aP = base.B2i32(gJ != 10)
	bN = gI
	goto bo
bp:
	if aP != 0 {
		bP = aP
		goto k
	}
	X = 0
	goto bq
br:
	m.StepsLeft = b - 1
	gM = Fn10605(m, Q, al, 0)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gN = m.G1
	if gN == dF {
		bQ = X
		bR = bN
		bS = dF
		goto h
	}
	bO = gM
	goto bs
bt:
	dG = gO
	goto bu
bv:
	m.StepsLeft = b - 1
	gQ = Fn10603(m, Q, al)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		bQ = X
		bR = bO
		bS = 2
		goto h
	}
	dH = gQ
	goto bw
bx:
	dI = bP
	goto by
bz:
	m.G0 = an + 16
	dJ = aQ
	goto l
X:
	ap = bT
	goto Y
Z:
	dK = g5
	goto aa
ab:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(d == 1) != 0 {
		goto bA
	}
	w = ap
bB:
	hA = m.G1
	if hA != 0 {
		goto bC
	}
	bW = base.B2i32(w == 0)
bD:
	hB = m.G1
	if hB == 0 {
		goto bE
	}
	aW = t
	b6 = u
	aX = W
	b7 = w
	b8 = bW
	b9 = P
bF:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 2) != 0 {
		goto bG
	}
bH:
	hP = m.G1
	if hP == 0 {
		goto bI
	}
	A = aW
	E = b6
	y = aX
	p = b7
	ca = b8
	aY = b9
bJ:
	hQ = m.G1
	if hQ != 0 {
		goto bK
	}
	cb = base.B2i32(ca&65536 == 0)
bL:
	hR = m.G1
	if hR == 0 {
		goto bM
	}
	cc = cb
bN:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(d == 3) != 0 {
		goto bO
	}
	F = aY
bP:
	ir = m.G1
	if ir == 0 {
		goto bQ
	}
	Y = cc
	a2 = z
bR:
	iv = m.G1
	if iv == 0 {
		goto bS
	}
	a3 = F
	as = a2
	at = v
bT:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(d == 4) != 0 {
		goto bU
	}
	a4 = a3
bV:
	iA = m.G1
	if iA == 0 {
		goto bW
	}
	eg = Y
	eh = a4
bX:
	Z = eg
	a5 = eh
	a6 = as
	a7 = at
i:
	iC = m.G1
	if iC != 0 {
		goto bY
	}
	ei = p + 16
	if Z != 0 {
		goto bZ
	}
	ej = ei
b0:
	ek = ei
	el = ej
b1:
	a8 = ek
	R = a6
	S = a7
	a9 = el
m:
	iD = m.G1
	if iD == 0 {
		goto b2
	}
	av = E
	aw = a9
	bd = a8
b3:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 5) != 0 {
		goto b4
	}
	cx = p
b5:
	jD = m.G1
	if jD == 0 {
		goto b6
	}
	bf = A
	cy = cx
b7:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(d == 6) != 0 {
		goto b8
	}
b9:
	jG = m.G1
	if jG == 0 {
		goto ca
	}
	I = bf
	J = av
	bg = y
	cz = cy
	af = aw
	K = bd
	q = R
	r = S
	goto ac
bA:
	g8 = m.G1
	if g8 == 2 {
		goto cb
	}
	aR = t
	bU = u
cc:
	hf = m.G1
	hg = m.G1
	if hg == 2 {
		goto cd
	}
	dM = 0
ce:
	if base.B2i32(hf == 0)|base.B2i32(dM == 0) != 0 {
		goto cf
	}
	dO = aR
cg:
	hp = m.G1
	if hp == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dR = 1
	hz = m.G1
	if hz == dR {
		e = t
		f = u
		g = W
		h = ap
		i = aj
		j = P
		k = z
		l = v
		n = dR
		goto a
	}
	w = dQ
	goto bB
cb:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 8
	hc = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(dL)))
	he = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	aR = hd
	bU = he
	goto cc
ci:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = bV
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = aR
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = bU
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 8
	dQ = 0
	goto n
cd:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	dM = hm
	goto ce
cf:
	dN = 1
	bV = 0
	m.StepsLeft = b - 1
	hn = Fn10614(m, aR, bU, dN, bV, bV)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == dN {
		goto ci
	}
	dO = hn
	goto cg
ch:
	dQ = dO
	goto n
bC:
	bW = aj
	goto bD
bE:
	if bW != 0 {
		aS = P
		goto o
	}
	if w&3 != 0 {
		aS = P
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	dS = base.B2i32(bX&31 == 2)
	if bX&31 == 2 {
		A = t
		E = u
		y = W
		p = w
		ca = bX
		aY = dS
		goto bJ
	}
	aS = dS
o:
	dT = *(*int32)(unsafe.Add(a, _consts[29]))
	dU = *(*int32)(unsafe.Add(a, _consts[30]))
	dV = base.B2i32(dU == t)
	if dU == t {
		fw = t
		aF = u
		bB = dT
		N = w
		cZ = dV
		c0 = aS
		c1 = z
		c2 = v
		goto aV
	}
	aT = 0
	hC = m.G0
	bY = hC - 16
	if 174 < uint32(u) {
		goto cj
	}
	aq = u
ck:
	if aq == 0 {
		b2 = aT
		goto p
	}
	hD = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(hD) <= uint32(aq) {
		b2 = aT
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bZ
	dW = bZ + 20
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+16))))
	if hE&1 == 0 {
		goto cl
	}
	b0 = dW
cm:
	dX = int32(uint32(aq) >> 9)
	hG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(hG) <= uint32(dX) {
		aU = aT
		goto q
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(hH+dX<<2)))
	if b1 == 0 {
		aU = aT
		goto q
	}
	dY = b1 + 20
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b1+16))))
	if hI&1 == 0 {
		goto cn
	}
	dZ = dY
co:
	aU = dZ + aq&511<<3 + 8
q:
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bY + 12
	if aU == 0 {
		goto cp
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	b2 = hK
p:
	b3 = b2
cq:
	if w == 0 {
		goto r
	}
	if w&3 != 0 {
		goto r
	}
	ar = w + 4
d:
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aV == 0 {
		goto cr
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if hL&8220 != 0 {
		goto cs
	}
	d2 = aV
ct:
	b5 = d2
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	aW = c + 48
	b6 = b3
	aX = dT
	b7 = b5
	b8 = dV
	b9 = aS
	goto bF
cj:
	aq = int32(uint32(u) >> 4)
	goto ck
cl:
	hF = *(*int32)(unsafe.Add(a, uint32(dW)))
	b0 = hF
	goto cm
cn:
	hJ = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = hJ
	goto co
cp:
	b3 = 0
	goto cq
r:
	switch w {
	case 0:
		ar = 20116356
		goto d
	default:
	case 2:
		goto cv
	case 6:
		goto cw
	}
	if w&1 != 0 {
		goto cx
	}
	d0 = 20117852
cy:
	ar = d0
	goto d
cw:
	ar = 20116352
	goto d
cv:
	ar = 20116348
	goto d
cx:
	d0 = 20116284
	goto cy
cr:
	b5 = 0
	goto cu
cs:
	d1 = aV
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d1+20)))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	if hM&8220 != 0 {
		d1 = b4
		goto cz
	}
	d2 = b4
	goto ct
bG:
	m.StepsLeft = b - 1
	Fn4959(m, aX, 16976684, aW)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		e = aW
		f = b6
		g = aX
		h = b7
		i = b8
		j = b9
		k = z
		l = v
		n = 2
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	cb = ca
	goto bL
bM:
	if cb == 0 {
		goto cA
	}
cB:
	a8 = aY
	R = z
	S = v
	a9 = p + 16
	goto m
cC:
	cc = d3
	goto bN
cA:
	d3 = *(*int32)(unsafe.Add(a, uint32(p+96)))
	if d3 != 0 {
		goto cC
	}
	goto cB
bO:
	cd = 0
	hT = m.G1
	if hT == 2 {
		goto cD
	}
	d5 = cd
	d6 = cd
cE:
	h0 = m.G1
	if h0 == 2 {
		goto cF
	}
	d7 = cd
cG:
	h7 = m.G1
	if h7 == 0 {
		goto cH
	}
	aZ = d5
	a0 = d6
cI:
	ia = m.G1
	if ia == 0 {
		goto cJ
	}
	a1 = aZ
cK:
	ic = m.G1
	ea = 0
	if base.B2i32(ic == ea)|base.B2i32(d7 == ea) != 0 {
		goto cL
	}
	eb = a1
cM:
	ce = eb
s:
	ig = m.G1
	if ig == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iq = m.G1
	if iq == 1 {
		e = A
		f = E
		g = y
		h = p
		i = cc
		j = aY
		k = z
		l = v
		n = 3
		goto a
	}
	F = ed
	goto bP
cD:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 8
	hX = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(d4)))
	hZ = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	d5 = hY
	d6 = hZ
	goto cE
cO:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = 0
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = a1
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = a0
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 8
	ed = 0
	goto t
cF:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	d7 = h6
	goto cG
cH:
	h8 = m.G0
	d8 = h8 - 16
	m.G0 = d8
	h9 = *(*int32)(unsafe.Add(a, _consts[33]))
	aZ = h9
	a0 = d8
	goto cI
cJ:
	if aZ == 0 {
		goto cP
	}
	ib = *(*int32)(unsafe.Add(a, _consts[34]))
	if ib == 0 {
		ce = aZ
		goto s
	}
	m.StepsLeft = b - 1
	d9 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = d9
	a1 = d9
	goto cK
cP:
	ce = 20100480
	goto s
cL:
	m.StepsLeft = b - 1
	id = Fn11049(m, a1)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto cO
	}
	eb = id
	goto cM
cN:
	m.G0 = a0 + 16
	ed = ce
	goto t
bQ:
	if F == 0 {
		goto u
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(F+72))))
	if is != 0 {
		goto u
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(F+73))))
	if it == 0 {
		a8 = F
		R = z
		S = v
		a9 = p + 16
		goto m
	}
u:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ee = 0
	Y = ee
	a2 = base.B2i32(iu&1 == ee)
	goto bR
bS:
	if a2 != 0 {
		Z = Y
		a5 = F
		a6 = a2
		a7 = v
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p+96)))
	if cf == 0 {
		Z = Y
		a5 = F
		a6 = cf
		a7 = v
		goto i
	}
	iw = *(*int32)(unsafe.Add(a, uint32(F)))
	a3 = iw
	as = cf
	at = c + 108
	goto bT
bU:
	m.StepsLeft = b - 1
	iy = Fn9298(m, as, a3, at)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		e = A
		f = E
		g = y
		h = p
		i = Y
		j = a3
		k = as
		l = at
		n = 4
		goto a
	}
	a4 = iy
	goto bV
bW:
	ef = base.B2i32(a4 == 0)
	if a4 == 0 {
		Z = Y
		a5 = ef
		a6 = as
		a7 = at
		goto i
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eg = iB
	eh = ef
	goto bX
bY:
	ek = a5
	el = Z
	goto b1
bZ:
	ej = Z
	goto b0
b2:
	ba = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if ba == 0 {
		goto cQ
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if iE&8220 != 0 {
		goto cR
	}
	en = ba
cS:
	ch = en
cT:
	iG = base.B2i32(ch == y)
	if ch == y {
		fp = A
		fq = E
		fr = y
		cY = p
		fs = iG
		ft = a8
		fu = R
		fv = S
		goto aT
	}
	eo = *(*int32)(unsafe.Add(a, _consts[29]))
	ep = *(*int32)(unsafe.Add(a, _consts[30]))
	eq = base.B2i32(ep == A)
	if ep == A {
		fF = A
		ah = E
		dc = y
		dd = p
		bG = eo
		de = eq
		df = R
		dg = S
		goto a1
	}
	bb = 0
	iH = m.G0
	ci = iH - 16
	if 174 < uint32(E) {
		goto cU
	}
	au = E
cV:
	if au == 0 {
		cm = bb
		goto v
	}
	iI = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(iI) <= uint32(au) {
		cm = bb
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = cj
	er = cj + 20
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cj+16))))
	if iJ&1 == 0 {
		goto cW
	}
	ck = er
cX:
	es = int32(uint32(au) >> 9)
	iL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if uint32(iL) <= uint32(es) {
		bc = bb
		goto w
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(iM+es<<2)))
	if cl == 0 {
		bc = bb
		goto w
	}
	et = cl + 20
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(cl+16))))
	if iN&1 == 0 {
		goto cY
	}
	eu = et
cZ:
	bc = eu + au&511<<3 + 8
w:
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ci + 12
	if bc == 0 {
		goto c0
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	cm = iP
v:
	ev = cm
c1:
	av = ev
	aw = eo
	bd = eq
	goto b3
cQ:
	ch = 0
	goto cT
cR:
	em = ba
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(em+20)))
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if iF&8220 != 0 {
		em = cg
		goto c2
	}
	en = cg
	goto cS
cU:
	au = int32(uint32(E) >> 4)
	goto cV
cW:
	iK = *(*int32)(unsafe.Add(a, uint32(er)))
	ck = iK
	goto cX
cY:
	iO = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = iO
	goto cZ
c0:
	ev = 0
	goto c1
b4:
	aa = 0
	iR = m.G1
	if iR == 2 {
		goto c3
	}
	B = p
	ew = aa
	cn = aa
	ex = aa
	co = aa
	cp = aa
c4:
	i2 = m.G1
	if i2 == 2 {
		goto c5
	}
	cq = aa
c6:
	i9 = m.G1
	if i9 == 0 {
		goto c7
	}
	cr = ew
	ax = ex
c8:
	jc = m.G1
	if jc == 0 {
		goto c9
	}
	cs = cr
da:
	jd = m.G1
	eA = 0
	if base.B2i32(jd == eA)|base.B2i32(cq == eA) != 0 {
		goto db
	}
	ac = cs
dc:
	jg = m.G1
	if jg == 0 {
		goto dd
	}
	ad = cn
	ct = co
de:
	jk = m.G1
	if jk == 0 {
		goto df
	}
	be = ac
	cu = ct
	cv = cp
dg:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(cq == 1) != 0 {
		goto dh
	}
	eE = be
di:
	jp = m.G1
	if jp == 0 {
		goto dj
	}
	eF = ad
dk:
	ay = eF
j:
	if ay != 0 {
		goto dl
	}
	eG = B + 16
dm:
	jr = m.G1
	if jr != 0 {
		goto dn
	}
	eH = eG
do:
	cw = eH
x:
	js = m.G1
	if js == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jC = m.G1
	if jC == 1 {
		e = A
		f = av
		g = y
		h = p
		i = aw
		j = bd
		k = R
		l = S
		n = 5
		goto a
	}
	cx = eN
	goto b5
c3:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 24
	iV = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(ab)))
	iX = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	i1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	B = iW
	ew = i1
	cn = iX
	ex = iY
	co = iZ
	cp = i0
	goto c4
z:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = eM
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = eK
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = eL
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 24
	eN = 0
	goto y
c5:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	cq = i8
	goto c6
c7:
	ja = m.G0
	ey = ja - 16
	m.G0 = ey
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	cr = base.B2i32(jb&1 == 0)
	ax = ey
	goto c8
c9:
	if cr == 0 {
		goto dq
	}
dr:
	cw = B + 16
	goto x
ds:
	cs = ez
	goto da
dq:
	ez = *(*int32)(unsafe.Add(a, uint32(B+96)))
	if ez != 0 {
		goto ds
	}
	goto dr
db:
	m.StepsLeft = b - 1
	je = Fn4224(m)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		eI = cs
		eJ = cn
		eK = co
		eL = cp
		eM = 0
		goto z
	}
	ac = je
	goto dc
dd:
	if ac == 0 {
		goto A
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(ac+72))))
	if jh != 0 {
		goto A
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(ac+73))))
	if ji == 0 {
		cw = B + 16
		goto x
	}
A:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	eB = 0
	ad = eB
	ct = base.B2i32(jj&1 == eB)
	goto de
df:
	if ct != 0 {
		ay = ad
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(B+96)))
	if eC == 0 {
		ay = ad
		goto j
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ac)))
	be = jl
	cu = eC
	cv = ax + 12
	goto dg
dh:
	m.StepsLeft = b - 1
	jn = Fn9298(m, cu, be, cv)
	a = m.M
	b = m.StepsLeft
	eD = 1
	jo = m.G1
	if jo == eD {
		eI = be
		eJ = ad
		eK = cu
		eL = cv
		eM = eD
		goto z
	}
	eE = jn
	goto di
dj:
	if eE == 0 {
		ay = ad
		goto j
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	eF = jq
	goto dk
dl:
	eG = ay
	goto dm
dn:
	eH = B
	goto do
dp:
	m.G0 = ax + 16
	eN = cw
	goto y
b6:
	eO = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eO
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = A
	bf = c + 80
	cy = eO
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn4959(m, aw, 16976965, bf)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		e = bf
		f = av
		g = y
		h = cy
		i = aw
		j = bd
		k = R
		l = S
		n = 6
		goto a
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if bg != 0 {
		C = I
		s = J
		x = bg
		cL = cz
		goto am
	}
	eP = *(*int32)(unsafe.Add(a, _consts[6]))
	eQ = *(*int32)(unsafe.Add(a, _consts[30]))
	eR = base.B2i32(eQ == I)
	if eQ == I {
		fL = I
		aJ = J
		fM = eR
		dn = eP
		fN = af
		fO = K
		fP = q
		fQ = r
		goto a7
	}
	bh = eR
	az = eP
	goto ae
af:
	bi = 0
	jJ = m.G1
	if jJ == 2 {
		goto dt
	}
	bk = I
	eS = bi
	eT = bi
	eU = bi
du:
	jS = m.G1
	if jS == 2 {
		goto dv
	}
	cA = bi
dw:
	jZ = m.G1
	if jZ == 0 {
		goto dx
	}
	bl = eS
	bm = eT
	cC = eU
dy:
	j1 = m.G1
	eV = 0
	if base.B2i32(j1 == eV)|base.B2i32(cA == eV) != 0 {
		goto dz
	}
	bn = bk
dA:
	j4 = m.G1
	j5 = m.G1
	if j5 != 0 {
		goto dB
	}
	eW = base.B2i32(bn == 2)
dC:
	if eW != 0 {
		goto dD
	}
	eX = 1
dE:
	if eX != 0 {
		goto dF
	}
	e0 = bl
dG:
	j9 = m.G1
	if j9 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kj = m.G1
	if kj == 1 {
		e = I
		f = J
		g = bh
		h = az
		i = af
		j = K
		k = q
		l = r
		n = 7
		goto a
	}
	cD = e3
	goto ag
dt:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 16
	jN = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(bj)))
	jP = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bk = jO
	eS = jQ
	eT = jR
	eU = jP
	goto du
C:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = e2
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = e1
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bl
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 16
	e3 = 0
	goto B
dv:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	cA = jY
	goto dw
dx:
	j0 = m.G0
	cB = j0 - 16
	m.G0 = cB
	bl = 2
	bm = cB + 15
	cC = cB
	goto dy
dz:
	m.StepsLeft = b - 1
	j2 = Fn10462(m, bk, bm, 4850)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		e1 = bk
		e2 = 0
		goto C
	}
	bn = j2
	goto dA
dB:
	eW = bm
	goto dC
dD:
	eX = j4
	goto dE
dF:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(cA == 1) != 0 {
		goto dI
	}
	eZ = bl
dJ:
	e0 = eZ
	goto dG
dI:
	m.StepsLeft = b - 1
	j7 = Fn9428(m, bn)
	a = m.M
	b = m.StepsLeft
	eY = 1
	j8 = m.G1
	if j8 == eY {
		e1 = bn
		e2 = eY
		goto C
	}
	eZ = j7
	goto dJ
dH:
	m.G0 = cC + 16
	e3 = e0
	goto B
ah:
	bp = 0
	kl = m.G0
	cE = kl - 16
	if 174 < uint32(J) {
		goto dK
	}
	aA = J
dL:
	if aA == 0 {
		cI = bp
		goto D
	}
	km = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(km) <= uint32(aA) {
		cI = bp
		goto D
	}
	cF = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = cF
	e4 = cF + 20
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(cF+16))))
	if kn&1 == 0 {
		goto dM
	}
	cG = e4
dN:
	e5 = int32(uint32(aA) >> 9)
	kp = *(*int32)(unsafe.Add(a, uint32(cG)))
	if uint32(kp) <= uint32(e5) {
		bq = bp
		goto E
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(kq+e5<<2)))
	if cH == 0 {
		bq = bp
		goto E
	}
	e6 = cH + 20
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(cH+16))))
	if kr&1 == 0 {
		goto dO
	}
	e7 = e6
dP:
	bq = e7 + aA&511<<3 + 8
E:
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = cE + 12
	if bq == 0 {
		goto dQ
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	cI = kt
D:
	cJ = cI
dR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cD
	br = c + 16
	cK = cJ
	goto ai
dK:
	aA = int32(uint32(J) >> 4)
	goto dL
dM:
	ko = *(*int32)(unsafe.Add(a, uint32(e4)))
	cG = ko
	goto dN
dO:
	ks = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = ks
	goto dP
dQ:
	cJ = 0
	goto dR
aj:
	m.StepsLeft = b - 1
	Fn4959(m, az, 16981140, br)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		e = br
		f = cK
		g = bh
		h = az
		i = af
		j = K
		k = q
		l = r
		n = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	ky = Fn4294(m, x, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		e = C
		f = s
		g = x
		h = cL
		i = af
		j = K
		k = q
		l = r
		n = 9
		goto a
	}
	o = ky
	goto ao
ap:
	kB = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = base.B2i32(kB&31 != 2)
	goto aq
ar:
	e8 = kC
	goto as
at:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(d == 10) != 0 {
		goto dS
	}
	cM = aB
dT:
	kG = m.G1
	if kG == 0 {
		bs = cM
		L = K
		goto f
	}
	cN = cM
	goto au
dS:
	m.StepsLeft = b - 1
	kE = Fn4309(m, o)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		e = C
		f = s
		g = x
		h = o
		i = aB
		j = K
		k = q
		l = r
		n = 10
		goto a
	}
	cM = kE
	goto dT
av:
	T = K
	goto aw
ax:
	m.StepsLeft = b - 1
	kJ = Fn4311(m, o)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		e = C
		f = s
		g = x
		h = o
		i = cN
		j = T
		k = q
		l = r
		n = 11
		goto a
	}
	G = kJ
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(T))) = G
	if G == 0 {
		bs = G
		L = T
		goto f
	}
	if G&3 != 0 {
		bs = G
		L = T
		goto f
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5526(m, o, G)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		e = C
		f = s
		g = x
		h = o
		i = G
		j = T
		k = q
		l = r
		n = 12
		goto a
	}
	goto aC
aD:
	bt = 0
	kP = m.G0
	cO = kP - 16
	if 174 < uint32(s) {
		goto dU
	}
	aC = s
dV:
	if aC == 0 {
		cS = bt
		goto F
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(kQ) <= uint32(aC) {
		cS = bt
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = cP
	e9 = cP + 20
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(cP+16))))
	if kR&1 == 0 {
		goto dW
	}
	cQ = e9
dX:
	fa = int32(uint32(aC) >> 9)
	kT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if uint32(kT) <= uint32(fa) {
		bu = bt
		goto G
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(kU+fa<<2)))
	if cR == 0 {
		bu = bt
		goto G
	}
	fb = cR + 20
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cR+16))))
	if kV&1 == 0 {
		goto dY
	}
	fc = fb
dZ:
	bu = fc + aC&511<<3 + 8
G:
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cO + 12
	if bu == 0 {
		goto d0
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	cS = kX
F:
	fd = cS
d1:
	U = fd
	goto aE
dU:
	aC = int32(uint32(s) >> 4)
	goto dV
dW:
	kS = *(*int32)(unsafe.Add(a, uint32(e9)))
	cQ = kS
	goto dX
dY:
	kW = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = kW
	goto dZ
d0:
	fd = 0
	goto d1
aF:
	m.StepsLeft = b - 1
	Fn10466(m, o, C, U)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		e = C
		f = s
		g = x
		h = o
		i = U
		j = L
		k = q
		l = r
		n = 13
		goto a
	}
	goto aG
aH:
	fe = 0
	k1 = m.G1
	if k1 == 2 {
		goto d2
	}
	bw = C
	V = s
	bx = o
	ff = fe
d3:
	la = m.G1
	if la == 2 {
		goto d4
	}
	cT = fe
d5:
	lh = m.G1
	if lh == 0 {
		goto d6
	}
	aD = ff
d7:
	lj = m.G1
	fh = 0
	if base.B2i32(lj == fh)|base.B2i32(cT == fh) != 0 {
		goto d8
	}
d9:
	ll = m.G1
	if ll == 0 {
		goto ea
	}
	cU = bx
eb:
	lo = m.G1
	if lo == 0 {
		goto ec
	}
	cV = V
ed:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(cT == 1) != 0 {
		goto ee
	}
H:
	lt = m.G1
	if lt == 0 {
		goto ef
	}
I:
	lD = m.G1
	if lD == 1 {
		e = C
		f = s
		g = x
		h = o
		i = U
		j = L
		k = q
		l = r
		n = 14
		goto a
	}
	goto aI
d2:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 16
	k5 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	k7 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = k6
	V = k7
	bx = k8
	ff = k9
	goto d3
J:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = fl
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bw
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = aD
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 16
	goto I
d4:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	cT = lg
	goto d5
d6:
	li = m.G0
	fg = li - 16
	m.G0 = fg
	aD = fg
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn10597(m, bw, V, bx)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		fj = V
		fk = bx
		fl = 0
		goto J
	}
	goto d9
ea:
	lm = *(*int32)(unsafe.Add(a, _consts[35]))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm+200))))
	cU = base.B2i32(ln&1 == 0)
	goto eb
ec:
	if cU != 0 {
		goto H
	}
	if V&1 != 0 {
		goto eg
	}
	m.StepsLeft = b - 1
	lp = Fn9868(m, V)
	a = m.M
	b = m.StepsLeft
	fi = lp
eh:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fi
	cV = aD + 12
	goto ed
eg:
	fi = V<<8 | 14
	goto eh
ee:
	cW = 1
	m.StepsLeft = b - 1
	lr = Fn10821(m, bw, 2929, cW, cV)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == cW {
		fj = cV
		fk = cU
		fl = cW
		goto J
	}
	goto H
ef:
	m.G0 = aD + 16
	goto I
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o
	lF = *(*int32)(unsafe.Add(a, _consts[36]))
	aE = lF
	goto aK
aL:
	fm = lG
	goto aM
aN:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(d == 15) != 0 {
		goto ei
	}
	cX = aE
ej:
	lK = m.G1
	if lK == 0 {
		goto ek
	}
el:
	bz = cX
	goto aO
ei:
	m.StepsLeft = b - 1
	lI = Fn9860(m, 16898055, 9)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		e = aE
		f = s
		g = x
		h = o
		i = U
		j = L
		k = q
		l = r
		n = 15
		goto a
	}
	cX = lI
	goto ej
ek:
	*(*int32)(unsafe.Add(a, _consts[36])) = cX
	goto el
aP:
	bA = s
	goto aQ
aR:
	fn = 1
	m.StepsLeft = b - 1
	lN = Fn10821(m, x, bz, fn, bA)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == fn {
		e = bz
		f = bA
		g = x
		h = o
		i = U
		j = L
		k = q
		l = r
		n = 16
		goto a
	}
	fo = lN
	goto aS
aU:
	m.G0 = c + 112
	m.StepsLeft = b
	return cY
aW:
	bC = 0
	lR = m.G0
	c3 = lR - 16
	if 174 < uint32(aF) {
		goto em
	}
	aG = aF
en:
	if aG == 0 {
		ag = bC
		goto b
	}
	lS = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(lS) <= uint32(aG) {
		ag = bC
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = c4
	fx = c4 + 20
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(c4+16))))
	if lT&1 == 0 {
		goto eo
	}
	c5 = fx
ep:
	fy = int32(uint32(aG) >> 9)
	lV = *(*int32)(unsafe.Add(a, uint32(c5)))
	if uint32(lV) <= uint32(fy) {
		bD = bC
		goto K
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(lW+fy<<2)))
	if c6 == 0 {
		bD = bC
		goto K
	}
	fz = c6 + 20
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(c6+16))))
	if lX&1 == 0 {
		goto eq
	}
	fA = fz
er:
	bD = fA + aG&511<<3 + 8
K:
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = c3 + 12
	c7 = 0
	if bD == c7 {
		ag = c7
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if c8 == 0 {
		ag = c7
		goto b
	}
	fB = c8 + 16
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+1)))
	if lZ&32 == 0 {
		ag = fB
		goto b
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(fB)))
	ag = l3
b:
	if N == 0 {
		goto L
	}
	if N&3 != 0 {
		goto L
	}
	aH = N + 4
e:
	bE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bE == 0 {
		goto es
	}
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if l4&8220 != 0 {
		goto et
	}
	fE = bE
eu:
	da = fE
ev:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = da
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	bF = c + 32
	db = da
	goto aX
em:
	aG = int32(uint32(aF) >> 4)
	goto en
eo:
	lU = *(*int32)(unsafe.Add(a, uint32(fx)))
	c5 = lU
	goto ep
eq:
	lY = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = lY
	goto er
L:
	switch N {
	case 0:
		aH = 20116356
		goto e
	default:
	case 2:
		goto ew
	case 6:
		goto ex
	}
	if N&1 != 0 {
		goto ey
	}
	fC = 20117852
ez:
	aH = fC
	goto e
ex:
	aH = 20116352
	goto e
ew:
	aH = 20116348
	goto e
ey:
	fC = 20116284
	goto ez
es:
	da = 0
	goto ev
et:
	fD = bE
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(fD+20)))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	if l5&8220 != 0 {
		fD = c9
		goto eA
	}
	fE = c9
	goto eu
aY:
	m.StepsLeft = b - 1
	Fn4959(m, bB, 16976659, bF)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		e = bF
		f = db
		g = bB
		h = N
		i = cZ
		j = c0
		k = c1
		l = c2
		n = 17
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	bH = 0
	ma = m.G0
	dh = ma - 16
	if 174 < uint32(ah) {
		goto eB
	}
	aI = ah
eC:
	if aI == 0 {
		ai = bH
		goto c
	}
	mb = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(mb) <= uint32(aI) {
		ai = bH
		goto c
	}
	di = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = di
	fG = di + 20
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(di+16))))
	if mc&1 == 0 {
		goto eD
	}
	dj = fG
eE:
	fH = int32(uint32(aI) >> 9)
	me = *(*int32)(unsafe.Add(a, uint32(dj)))
	if uint32(me) <= uint32(fH) {
		bI = bH
		goto M
	}
	mf = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	dk = *(*int32)(unsafe.Add(a, uint32(mf+fH<<2)))
	if dk == 0 {
		bI = bH
		goto M
	}
	fI = dk + 20
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(dk+16))))
	if mg&1 == 0 {
		goto eF
	}
	fJ = fI
eG:
	bI = fJ + aI&511<<3 + 8
M:
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = dh + 12
	dl = 0
	if bI == dl {
		ai = dl
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if dm == 0 {
		ai = dl
		goto c
	}
	fK = dm + 16
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	if mi&32 == 0 {
		ai = fK
		goto c
	}
	mj = *(*int32)(unsafe.Add(a, uint32(fK)))
	ai = mj
c:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	bJ = c - -64
	goto a3
eB:
	aI = int32(uint32(ah) >> 4)
	goto eC
eD:
	md = *(*int32)(unsafe.Add(a, uint32(fG)))
	dj = md
	goto eE
eF:
	mh = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = mh
	goto eG
a4:
	m.StepsLeft = b - 1
	Fn4959(m, bG, 16812984, bJ)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		e = bJ
		f = ah
		g = dc
		h = dd
		i = bG
		j = de
		k = df
		l = dg
		n = 18
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	bK = 0
	mo = m.G0
	do = mo - 16
	if 174 < uint32(aJ) {
		goto eH
	}
	aK = aJ
eI:
	if aK == 0 {
		ds = bK
		goto N
	}
	mp = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(mp) <= uint32(aK) {
		ds = bK
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = dp
	fR = dp + 20
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+16))))
	if mq&1 == 0 {
		goto eJ
	}
	dq = fR
eK:
	fS = int32(uint32(aK) >> 9)
	ms = *(*int32)(unsafe.Add(a, uint32(dq)))
	if uint32(ms) <= uint32(fS) {
		bL = bK
		goto O
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dq+4)))
	dr = *(*int32)(unsafe.Add(a, uint32(mt+fS<<2)))
	if dr == 0 {
		bL = bK
		goto O
	}
	fT = dr + 20
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(dr+16))))
	if mu&1 == 0 {
		goto eL
	}
	fU = fT
eM:
	bL = fU + aK&511<<3 + 8
O:
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = do + 12
	if bL == 0 {
		goto eN
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	ds = mw
N:
	fV = ds
eO:
	*(*int32)(unsafe.Add(a, uint32(c))) = fV
	goto a9
eH:
	aK = int32(uint32(aJ) >> 4)
	goto eI
eJ:
	mr = *(*int32)(unsafe.Add(a, uint32(fR)))
	dq = mr
	goto eK
eL:
	mv = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = mv
	goto eM
eN:
	fV = 0
	goto eO
ba:
	m.StepsLeft = b - 1
	Fn4959(m, dn, 16981221, c)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		e = fL
		f = aJ
		g = fM
		h = dn
		i = fN
		j = fO
		k = fP
		l = fQ
		n = 19
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, db, dc, dd, de, df, A, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var q, D, x, bR, bS, bT, r, y, bU, dp, dq, dr, ds, dt, du, dv int32
	var e, dw, dx, bV, bW, bX, bY, am, bZ, t, H, dy, dz, a2, s, dA int32
	var b0, dB, b1, dC, an, a3, a4, dD, b2, b3, dE, dF, O, a5, P, dG int32
	var b4, a6, U, b5, dH, a7, a8, V, dI, b6, dJ, dK, Q, ao, ap, b7 int32
	var dL, aq, dM, a9, dN, ba, b8, b9, W, X, R, bb, Y, dO, ca, dP int32
	var ar, as, cb, cc, at, dQ, cd, bc, au, av, aw, ax, ay, dR, S, az int32
	var aA, ce, Z, dS, cf, bd, dT, dU, dV, cg, ch, ci, cj, ck, be, bf int32
	var bg, bh, bi, bj, dW, aa, aB, aC, aD, aE, aF, dX, dY, dZ, d0, d1 int32
	var d2, d3, cl, d4, d5, bk, aG, d6, d7, d8, d9, ea, eb, ec, cm, ed int32
	var ee, cn, ef, co, eg, eh, ei, ej, ek, el, em, en, cp, eo, ep, eq int32
	var er, es, cq, bl, bm, bn, bo, bp, et, eu, aH, ev, ew, ex, B, I int32
	var E, bq, J, K, ey, ez, br, bs, eA, eB, eC, eD, eE, eF, eG, eH int32
	var aI, eI, eJ, eK, eL, eM, eN, eO, eP, cr, bt, eQ, eR, cs, eS, eT int32
	var eU, eV, eW, eX, ct, eY, eZ, e0, e1, e2, cu, e3, bu, e4, bv, cv int32
	var bw, bx, aJ, by, bz, bA, e5, cw, aK, aL, cx, aM, aN, aO, e6, ab int32
	var e7, ac, e8, e9, fa, fb, fc, aP, fd, fe, ff, fg, aQ, cy, cz, cA int32
	var fh, fi, fj, fk, fl, fm, fn, cB, fo, fp, bB, cC, cD, cE, cF, cG int32
	var fq, aR, fr, cH, aS, cI, aT, fs, cJ, ft, cK, cL, cM, cN, cO, fu int32
	var bC, bD, fv, cP, bE, fw, fx, fy, fz, fA, fB, fC, fD, aU, fE, fF int32
	var fG, fH, fI, cQ, cR, bF, cS, cT, cU, fJ, cV, cW, d, u, ad, f int32
	var p, ae, af, fK, cX, fL, ag, bG, fM, cY, cZ, c0, T, ah, fN, fO int32
	var c1, bH, aV, fP, fQ, fR, bI, fS, aW, ai, fT, fU, aj, fV, aX, fW int32
	var fX, fY, bJ, fZ, bK, bL, f0, aY, f1, f2, f3, z, f4, ak, f5, bM int32
	var bN, bO, f6, f7, c, v, w, f8, f9, ga, c2, c3, gb, gc, gd, aZ int32
	var ge, gf, L, gg, c4, c5, a0, bP, gh, gi, gj, c6, a1, gk, gl, F int32
	var gm, c7, gn, gp, bQ, gq, c8, gr, al, gs, c9, gt, da, gu, gv, gw int32
	var gx, gy, gz, gA, gB, N, gC, g, h, i, j, k, l, n, o, gD int32
	var gE, gF, gG, gH, gI, C, gJ, gK, gL int32
	G = 0
	db = m.G1
	if db == 2 {
		goto t
	}
	q = l0
	D = l1
	x = l2
	bR = G
	bS = G
	bT = G
	r = G
	y = G
	bU = G
u:
	dp = m.G1
	if dp == 2 {
		goto v
	}
	e = G
w:
	dw = m.G1
	if dw == 0 {
		goto x
	}
	am = bR
	bZ = bS
	t = bT
	H = bU
y:
	dy = m.G1
	if dy == 0 {
		goto z
	}
	an = q
	a3 = am
	a4 = bZ
A:
	dD = m.G1
	b2 = 0
	if base.B2i32(dD == b2)|base.B2i32(e == b2) != 0 {
		goto B
	}
C:
	dF = m.G1
	if dF == 0 {
		goto D
	}
	O = an
	a5 = a3
	P = a4
h:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	a7 = O
	a8 = D
	V = a5
F:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
H:
	dK = m.G1
	if dK == 0 {
		N = V
		goto b
	}
	Q = a7
	ao = a8
	ap = V
	b7 = P
I:
	dL = m.G1
	if dL == 0 {
		goto J
	}
	b8 = b7
	b9 = y
K:
	W = Q
	X = ao
	R = ap
	bb = b8
	Y = b9
i:
	dO = m.G1
	if dO == 0 {
		goto L
	}
	ar = W
	as = X
	cb = R
	cc = bb
	at = Y
M:
	dQ = m.G1
	if dQ == 0 {
		goto N
	}
	au = ar
	av = as
	aw = cb
	ax = cc
	ay = at
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	S = au
	az = av
	aA = aw
	ce = ax
	Z = ay
Q:
	dS = m.G1
	if dS == 0 {
		goto R
	}
	bd = ce
S:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 2) != 0 {
		goto T
	}
U:
	dV = m.G1
	if dV == 0 {
		goto V
	}
	cj = bd
	ck = r
W:
	be = S
	bf = az
	bg = aA
	bh = cj
	bi = ck
	bj = Z
X:
	dW = m.G1
	if dW == 0 {
		goto Y
	}
	aa = be
	aB = bf
	aC = bg
	aD = bh
	aE = bi
	aF = bj
j:
	dX = m.G1
	if dX == 0 {
		goto Z
	}
aa:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 3) != 0 {
		goto ab
	}
ac:
	es = m.G1
	if es == 0 {
		goto ad
	}
	cq = aa
	bl = aB
	bm = aC
	bn = aD
	bo = aE
	bp = aF
ae:
	et = m.G1
	if et == 0 {
		goto af
	}
	aH = cq
ag:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
ai:
	ex = m.G1
	if ex == 0 {
		goto aj
	}
	B = aH
	I = bl
	E = bm
	bq = bn
	J = bo
	K = bp
k:
	ey = m.G1
	if ey == 0 {
		goto ak
	}
	bs = bq
al:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
	bu = bs
an:
	e4 = m.G1
	if e4 == 0 {
		goto ao
	}
	cv = bu
ap:
	bw = B
	bx = I
	aJ = E
	by = cv
	bz = J
	bA = K
l:
	e5 = m.G1
	if e5 != 0 {
		goto aq
	}
	cw = aJ
ar:
	aK = bw
	aL = bx
	cx = aJ
	aM = cw
	aN = bz
	aO = bA
as:
	e6 = m.G1
	if e6 != 0 {
		goto at
	}
	ab = H + 12
au:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 6) != 0 {
		goto av
	}
aw:
	fI = m.G1
	if fI == 0 {
		goto ax
	}
	cQ = aK
	cR = aL
	bF = ab
	cS = aM
	cT = aN
	cU = aO
ay:
	fJ = m.G1
	if fJ == 0 {
		goto az
	}
	cV = cS
	cW = t
aA:
	d = cQ
	u = cR
	ad = bF
	f = cV
	p = cW
	ae = cT
	af = cU
d:
	fK = m.G1
	if fK == 0 {
		goto aB
	}
	ag = ad
	bG = ae
aC:
	fM = m.G1
	if fM|bG == 0 {
		goto aD
	}
	T = bG
	ah = af
aE:
	fN = m.G1
	if fN == 0 {
		goto aF
	}
	bH = ag
	aV = ah
aG:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 7) != 0 {
		goto aH
	}
	bI = bH
aI:
	fS = m.G1
	if fS == 0 {
		c = bI
		v = T
		w = aV
		goto c
	}
	aW = bI
	ai = aV
e:
	fT = m.G1
	if fT == 0 {
		goto aJ
	}
	aj = aW
aK:
	fV = m.G1
	if fV == 0 {
		goto aL
	}
	aX = ai
aM:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 8) != 0 {
		goto aN
	}
	bJ = aj
aO:
	fZ = m.G1
	if fZ == 0 {
		c = bJ
		v = T
		w = aX
		goto c
	}
	bK = bJ
	bL = aX
aP:
	f0 = m.G1
	if f0 != 0 {
		goto aQ
	}
	aY = d + 4
aR:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 9) != 0 {
		goto aS
	}
	z = bK
aT:
	f4 = m.G1
	if f4 == 0 {
		goto aU
	}
	bN = aY
	bO = bL
aV:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 10) != 0 {
		goto aW
	}
aX:
	c = z
	v = bN
	w = bO
c:
	f8 = m.G1
	f9 = m.G1
	if f9 != 0 {
		goto aY
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	c2 = base.B2i32(ga&8 == 0)
aZ:
	if c2 != 0 {
		goto a0
	}
	c3 = 1
a1:
	if c3 != 0 {
		goto a2
	}
a3:
	gd = m.G1
	if gd != 0 {
		goto a4
	}
	aZ = base.B2i32(u == 0)
a5:
	ge = m.G1
	if ge == 0 {
		goto a6
	}
	bP = aZ
a7:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(e == 12) != 0 {
		goto a8
	}
	c6 = bP
a9:
	a1 = c6
f:
	gk = m.G1
	if gk == 0 {
		goto ba
	}
	al = a1
bb:
	gs = m.G1
	if al != 0 {
		goto bc
	}
	c9 = 1
bd:
	if c9 != 0 {
		goto be
	}
bf:
	gz = m.G1
	if base.B2i32(gz == 0)&base.B2i32(x == 10) != 0 {
		N = c
		goto b
	}
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 15) != 0 {
		goto bg
	}
bh:
	N = c
b:
	gC = m.G1
	if gC == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 36
	df = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	dh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	di = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(A)+32))
	do = *(*int32)(unsafe.Add(a, uint32(A)+4))
	q = dg
	D = do
	x = dh
	bR = di
	bS = dj
	bT = dk
	r = dl
	y = dm
	bU = dn
	goto u
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = o
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = H
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 36
	m.StepsLeft = b
	return 0
v:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	e = dv
	goto w
x:
	dx = m.G0
	bV = dx - 16
	m.G0 = bV
	bW = 0
	bX = base.B2i32(q&3 != bW)
	bY = base.B2i32(q == bW)
	am = bY
	bZ = bX
	t = bX | bY
	H = bV
	goto y
z:
	if t == 0 {
		goto bj
	}
	a2 = base.I32_rotl(q, int32(31))
	switch a2 {
	case 0, 1, 3:
		O = q
		a5 = am
		P = a2
		goto h
	default:
	case 5:
		ar = q
		as = D
		cb = am
		cc = a2
		at = y
		goto M
	}
	s = q&1 | 20
bk:
	dA = base.B2i32(21 < uint32(s))
	if 21 < uint32(s) {
		W = q
		X = D
		R = s
		bb = dA
		Y = y
		goto i
	}
	b0 = int32(1) << (uint(s) % 32) & 917504
	if b0 != 0 {
		O = q
		a5 = s
		P = b0
		goto h
	}
	dB = base.B2i32(s == 5)
	if s == 5 {
		Q = q
		ao = D
		ap = s
		b7 = dB
		goto I
	}
	b1 = base.B2i32(int32(1)<<(uint(s)%32)&3146768 == 0)
	if int32(1)<<(uint(s)%32)&3146768 == 0 {
		W = q
		X = D
		R = s
		bb = b1
		Y = y
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, _consts[29]))
	an = dC
	a3 = s
	a4 = b1
	goto A
bj:
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	s = dz & 31
	goto bk
B:
	b3 = 0
	m.StepsLeft = b - 1
	Fn4959(m, an, 16838548, b3)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		g = an
		h = D
		i = a3
		j = a4
		k = t
		l = r
		n = y
		o = b3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b4 = 20116348
	switch O {
	case 0:
		goto bl
	default:
		aa = O
		aB = D
		aC = b4
		aD = P
		aE = r
		aF = y
		goto j
	case 2:
		a6 = b4
	case 6:
		goto bm
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(a6)))
	b5 = base.B2i32(U == 2)
	if U == 2 {
		aa = O
		aB = b5
		aC = U
		aD = P
		aE = r
		aF = y
		goto j
	}
	dH = base.B2i32(x == 10)
	if x == 10 {
		N = U
		goto b
	}
	a7 = dH
	a8 = b5
	V = U
	goto F
bm:
	a6 = 20116352
	goto m
bl:
	a6 = 20116356
	goto m
G:
	m.StepsLeft = b - 1
	Fn4322(m, V, x, 0)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	dJ = m.G1
	if dJ == b6 {
		g = a7
		h = a8
		i = V
		j = P
		k = t
		l = r
		n = y
		o = b6
		goto a
	}
	goto H
J:
	if t == 0 {
		goto bn
	}
	a9 = y
bo:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	ba = dN & 32
	if ba != 0 {
		cq = Q
		bl = ao
		bm = ap
		bn = ba
		bo = r
		bp = a9
		goto ae
	}
	b8 = ba
	b9 = a9
	goto K
bn:
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	dM = base.B2i32(aq&16415 == 16389)
	if aq&16415 == 16389 {
		S = Q
		az = ao
		aA = ap
		ce = dM
		Z = aq
		goto Q
	}
	a9 = aq
	goto bo
L:
	ca = *(*int32)(unsafe.Add(a, _consts[37]))
	dP = base.B2i32(ca == 0)
	if ca == 0 {
		au = W
		av = X
		aw = R
		ax = dP
		ay = Y
		goto O
	}
	d = W
	u = X
	ad = R
	f = R
	p = 0
	ae = r
	af = Y
	goto d
N:
	cd = 22
	bc = *(*int32)(unsafe.Add(a, _consts[37]))
	if bc != 0 {
		be = ar
		bf = as
		bg = bc
		bh = cd
		bi = r
		bj = at
		goto X
	}
	aK = ar
	aL = as
	cx = bc
	aM = cd
	aN = r
	aO = at
	goto as
P:
	if t != 0 {
		bw = au
		bx = av
		aJ = aw
		by = ax
		bz = r
		bA = ay
		goto l
	}
	B = au
	I = av
	E = aw
	bq = ax
	J = r
	K = ay
	goto k
R:
	cf = Z & -16411
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	bd = cf
	goto S
T:
	m.StepsLeft = b - 1
	Fn5102(m, S)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		g = S
		h = az
		i = aA
		j = bd
		k = t
		l = r
		n = Z
		o = 2
		goto a
	}
	goto U
V:
	cg = 5
	ch = *(*int32)(unsafe.Add(a, _consts[37]))
	ci = base.B2i32(ch == 0)
	if ch == 0 {
		B = S
		I = az
		E = aA
		bq = cg
		J = ci
		K = Z
		goto k
	}
	cj = cg
	ck = ci
	goto W
Y:
	d = be
	u = bf
	ad = bg
	f = bh
	p = 0
	ae = bi
	af = bj
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(H))) = aa
	goto aa
ab:
	dZ = m.G1
	if dZ == 2 {
		goto bp
	}
	bk = 16835178
	aG = H
bq:
	d6 = m.G1
	if d6 == 2 {
		goto br
	}
	cm = 0
bs:
	ed = m.G1
	if ed == 0 {
		goto bt
	}
bu:
	ef = m.G1
	co = 0
	if base.B2i32(ef == co)|base.B2i32(cm == co) != 0 {
		goto bv
	}
bw:
	eh = m.G1
	if eh == 0 {
		goto bx
	}
by:
	er = m.G1
	if er == 1 {
		g = aa
		h = aB
		i = aC
		j = aD
		k = t
		l = aE
		n = aF
		o = 3
		goto a
	}
	goto ac
bp:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 8
	d3 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	d5 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	bk = d4
	aG = d5
	goto bq
bz:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = bk
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = aG
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 8
	goto by
br:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	cm = ec
	goto bs
bt:
	ee = m.G0
	cn = ee - 16
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = aG
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4987(m, bk, aG)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bz
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	eu = *(*int32)(unsafe.Add(a, _consts[29]))
	aH = eu
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4959(m, aH, 16838548, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		g = aH
		h = bl
		i = bm
		j = bn
		k = t
		l = bo
		n = bp
		o = 4
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	br = ez & 1
	if br != 0 {
		bw = B
		bx = I
		aJ = E
		by = br
		bz = J
		bA = K
		goto l
	}
	bs = br
	goto al
am:
	eB = m.G1
	if eB == 2 {
		goto bA
	}
	aI = B
bB:
	eI = m.G1
	eJ = m.G1
	if eJ == 2 {
		goto bC
	}
	cr = 0
bD:
	if base.B2i32(eI == 0)|base.B2i32(cr == 0) != 0 {
		goto bE
	}
	cs = aI
bF:
	eS = m.G1
	if eS == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e3 = m.G1
	if e3 == 1 {
		g = B
		h = I
		i = E
		j = bs
		k = t
		l = J
		n = K
		o = 5
		goto a
	}
	bu = cu
	goto an
bA:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aI = eH
	goto bB
bH:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = bt
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	ct = 4
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + ct
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = aI
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + ct
	cu = 0
	goto n
bC:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	cr = eP
	goto bD
bE:
	bt = 0
	m.StepsLeft = b - 1
	eQ = Fn8276(m, aI, 3922, bt, bt)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto bH
	}
	cs = eQ
	goto bF
bG:
	cu = base.B2i32(cs == 0)
	goto n
ao:
	if bu == 0 {
		goto bI
	}
	bv = *(*int32)(unsafe.Add(a, _consts[37]))
	if bv != 0 {
		cQ = B
		cR = I
		bF = E
		cS = bv
		cT = J
		cU = K
		goto ay
	}
	cv = bv
	goto ap
bI:
	d = B
	u = I
	ad = E
	f = E
	p = 0
	ae = J
	af = K
	goto d
aq:
	cw = by
	goto ar
at:
	ab = cx
	goto au
av:
	ac = 0
	e8 = m.G1
	if e8 == 2 {
		goto bJ
	}
	aQ = ab
	cy = ac
	cz = ac
	cA = ac
bK:
	fh = m.G1
	if fh == 2 {
		goto bL
	}
	cB = ac
bM:
	fo = m.G1
	if fo == 0 {
		goto bN
	}
	cH = ac
	aS = cy
	cI = cz
	aT = cA
bO:
	fs = m.G1
	if fs == 0 {
		goto bP
	}
	bD = cI
bQ:
	fv = m.G1
	cP = 0
	if base.B2i32(fv == cP)|base.B2i32(cB == cP) != 0 {
		goto bR
	}
o:
	fx = m.G1
	if fx == 0 {
		goto bS
	}
p:
	fH = m.G1
	if fH == 1 {
		g = aK
		h = aL
		i = ab
		j = aM
		k = t
		l = aN
		n = aO
		o = 6
		goto a
	}
	goto aw
bJ:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 16
	fc = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(aP)))
	fe = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = fd
	cy = fg
	cz = fe
	cA = ff
	goto bK
bT:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = bE
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aS
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	goto p
bL:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cB = fn
	goto bM
bN:
	fp = m.G0
	bB = fp - 16
	m.G0 = bB
	cC = *(*int32)(unsafe.Add(a, _consts[35]))
	cD = *(*int32)(unsafe.Add(a, _consts[37]))
	if cD != 0 {
		aR = cD
		goto q
	}
	m.StepsLeft = b - 1
	cE = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = cE
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	if cG == cF {
		aR = cF
		goto q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	aR = fq
q:
	fr = *(*int32)(unsafe.Add(a, uint32(cC+44)))
	cH = base.B2i32(aR != fr)
	aS = bB
	cI = aR
	aT = cC
	goto bO
bP:
	if cH == 0 {
		goto bU
	}
	cL = *(*int32)(unsafe.Add(a, _consts[37]))
	if cL != 0 {
		bC = cL
		goto r
	}
	m.StepsLeft = b - 1
	cM = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cM
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(cM+28)))
	if cO == cN {
		bC = cN
		goto r
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cO+12)))
	bC = fu
r:
	bD = bC
	goto bQ
bU:
	cJ = aT + 48
	ft = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = ft + 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK
	goto o
bR:
	bE = 0
	m.StepsLeft = b - 1
	Fn11339(m, bD, aT, bE, bE, aQ)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto bT
	}
	goto o
bS:
	m.G0 = aS + 16
	goto p
ax:
	d = aK
	u = aL
	ad = ab
	f = aM
	p = 1
	ae = aN
	af = aO
	goto d
az:
	cV = bF
	cW = 1
	goto aA
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fL = *(*int32)(unsafe.Add(a, uint32(cX)))
	ag = cX
	bG = base.B2i32(fL&8223 != 8194)
	goto aC
aD:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(ag+68)))
	c0 = base.B2i32(cZ == d)
	if cZ == d {
		c = ag
		v = c0
		w = cY
		goto c
	}
	T = c0
	ah = cY
	goto aE
aF:
	if p != 0 {
		aW = ag
		ai = ah
		goto e
	}
	fO = base.B2i32(x == 10)
	if x == 10 {
		aW = fO
		ai = ah
		goto e
	}
	c1 = base.B2i32(f == 2)
	if f == 2 {
		aW = c1
		ai = ah
		goto e
	}
	bH = c1
	aV = 1
	goto aG
aH:
	m.StepsLeft = b - 1
	fQ = Fn4311(m, d)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		g = d
		h = u
		i = bH
		j = f
		k = p
		l = T
		n = aV
		o = 7
		goto a
	}
	bI = fQ
	goto aI
aJ:
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = base.B2i32(fU&31 != 2)
	goto aK
aL:
	if aj != 0 {
		bK = aj
		bL = ai
		goto aP
	}
	aX = 0
	goto aM
aN:
	m.StepsLeft = b - 1
	fX = Fn4309(m, d)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = d
		h = u
		i = aj
		j = f
		k = p
		l = T
		n = aX
		o = 8
		goto a
	}
	bJ = fX
	goto aO
aQ:
	aY = T
	goto aR
aS:
	m.StepsLeft = b - 1
	f2 = Fn4311(m, d)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		g = d
		h = u
		i = bK
		j = f
		k = p
		l = aY
		n = bL
		o = 9
		goto a
	}
	z = f2
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(aY))) = z
	ak = 0
	f5 = base.B2i32(z == ak)
	if z == ak {
		c = z
		v = f5
		w = ak
		goto c
	}
	bM = z & 3
	if bM != 0 {
		c = z
		v = bM
		w = ak
		goto c
	}
	bN = bM
	bO = ak
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5526(m, d, z)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		g = d
		h = u
		i = z
		j = f
		k = p
		l = bN
		n = bO
		o = 10
		goto a
	}
	goto aX
aY:
	c2 = v
	goto aZ
a0:
	c3 = f8
	goto a1
a2:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 11) != 0 {
		goto bV
	}
bW:
	goto a3
bV:
	m.StepsLeft = b - 1
	Fn10463(m, c)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		g = d
		h = u
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 11
		goto a
	}
	goto bW
a4:
	aZ = u
	goto a5
a6:
	if aZ != 0 {
		a1 = aZ
		goto f
	}
	gf = base.B2i32(f != 2)
	if f != 2 {
		a1 = gf
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if L == 0 {
		a0 = L
		goto g
	}
	if L&3 != 0 {
		a0 = L
		goto g
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if gg&32 == 0 {
		a0 = L
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(L+68)))
	c5 = base.B2i32(c == c4)
	if c == c4 {
		a1 = c5
		goto f
	}
	a0 = c5
g:
	bP = a0
	goto a7
a8:
	m.StepsLeft = b - 1
	gi = Fn4309(m, c)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		g = d
		h = bP
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 12
		goto a
	}
	c6 = gi
	goto a9
ba:
	gl = *(*int32)(unsafe.Add(a, _consts[37]))
	if base.B2i32(gl == 0)&p != 0 {
		goto bX
	}
bY:
	al = base.B2i32(w == 0)
	goto bb
bX:
	F = *(*int32)(unsafe.Add(a, _consts[35]))
	gm = *(*int32)(unsafe.Add(a, uint32(F+184)))
	c7 = *(*int32)(unsafe.Add(a, uint32(F+44)))
	if gm != c7 {
		goto s
	}
	gn = *(*int32)(unsafe.Add(a, uint32(F+188)))
	gp = *(*int32)(unsafe.Add(a, uint32(F+48)))
	if gn != gp {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9966(m, F, c7)
	a = m.M
	b = m.StepsLeft
s:
	bQ = F + 48
	gq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	c8 = gq - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c8
	*(*int32)(unsafe.Add(a, uint32(H+12))) = c8
	gr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if gr == 0 {
		goto bZ
	}
b0:
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(F+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, F+40)
	a = m.M
	b = m.StepsLeft
	goto b0
bc:
	c9 = gs
	goto bd
be:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 13) != 0 {
		goto b1
	}
b2:
	gv = m.G1
	if gv == 0 {
		goto b3
	}
b4:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 14) != 0 {
		goto b5
	}
b6:
	gy = m.G1
	if gy == 0 {
		N = c
		goto b
	}
	goto bf
b1:
	da = 1
	m.StepsLeft = b - 1
	Fn4322(m, c, x, da)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == da {
		g = d
		h = al
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 13
		goto a
	}
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	if c == 0 {
		N = c
		goto b
	}
	if c&3 != 0 {
		N = c
		goto b
	}
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn5526(m, d, c)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		g = d
		h = al
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 14
		goto a
	}
	goto b6
bg:
	m.StepsLeft = b - 1
	Fn4322(m, c, x, 0)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		g = d
		h = al
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 15
		goto a
	}
	goto bh
bi:
	m.G0 = H + 16
	m.StepsLeft = b
	return N
}
func Fn4630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, fK, fL, fM, fN, fO, P, fP, fQ, fR, fS, fT, fU, fV, ab, aM int32
	var q, dn, do, aN, b5, fW, fX, fY, fZ, f0, f1, f2, e, f3, f4, dp int32
	var c, aO, f5, f6, D, f7, dq, b6, dr, f8, f9, aP, ds, dt, ga, du int32
	var gb, b7, b8, b9, gc, dv, gd, dw, dx, ge, gf, gg, gh, gi, ca, gj int32
	var gk, gl, aQ, cb, cc, gm, gn, gp, gq, gr, gs, gt, cd, gu, dy, gv int32
	var gw, ce, gx, dz, gy, gz, dA, dB, gA, gB, gC, gD, gE, gF, cf, gG int32
	var gH, gI, gJ, gK, cg, ch, ci, cj, gL, u, ac, dC, dD, gM, aR, f int32
	var g, gN, gO, dE, gP, ck, gQ, Q, gR, gS, dF, gT, dG, gU, t, gV int32
	var dH, dI, gW, E, gX, dJ, dK, aS, aT, aU, gY, gZ, g0, cl, g1, s int32
	var d, r, g2, aV, g3, dL, dM, g4, g5, aW, g6, dN, g7, g8, g9, ha int32
	var hb, cm, hc, hd, he, ap, cn, dO, hf, hg, hh, hi, hj, hk, hl, dP int32
	var hm, aq, hn, dQ, dR, ho, hp, aX, hq, dS, hr, hs, aY, ht, hu, hv int32
	var hw, hx, hy, co, hz, hA, hB, cp, hC, aZ, hD, hE, ar, hF, hG, hH int32
	var U, hI, cq, hJ, hK, hL, hM, hN, cr, hO, hP, hQ, F, cs, dT, hR int32
	var hS, hT, hU, hV, hW, hX, dU, hY, hZ, dV, ad, h0, dW, dX, h1, h2 int32
	var N, h3, h4, h5, ct, dY, cu, dZ, d0, d1, d2, d3, ae, d4, d5, d6 int32
	var d7, h6, h7, h8, h9, ia, ib, cv, ic, id, ie, d8, ig, w, ih, ii int32
	var ij, ik, d9, ea, cw, il, cx, eb, cy, ec, im, a0, in, cz, io, ip int32
	var ed, iq, ee, ir, V, R, cA, is, a1, it, iu, iv, iw, ix, af, iy int32
	var iz, iA, iB, iC, iD, cB, a2, cC, as, cD, ef, iE, iF, iG, iH, iI int32
	var iJ, iK, cE, iL, iM, W, cF, a3, cG, at, iN, eg, cH, iO, eh, ei int32
	var iP, iQ, cI, iR, ej, cJ, cK, iS, iT, ek, iU, el, iV, em, en, eo int32
	var ep, iW, iX, iY, iZ, i0, i1, ag, i2, i3, i4, eq, i5, er, i6, es int32
	var i7, et, eu, cL, au, i8, i9, av, ja, jb, a4, jc, jd, je, jf, jg int32
	var a5, jh, ji, jj, ev, ew, ex, jk, jl, jm, jn, jo, jp, jq, cM, jr int32
	var js, cN, ey, jt, a6, a7, cO, ju, ez, jv, jw, S, jx, cP, jy, jz int32
	var jA, eA, jB, jC, eB, eC, eD, jD, jE, jF, jG, jH, jI, a8, jJ, jK int32
	var jL, eE, jM, cQ, jN, eF, jO, eG, jP, aw, a9, ba, jQ, eH, bb, jR int32
	var jS, jT, jU, jV, jW, eI, jX, jY, bc, cR, jZ, j0, j1, j2, j3, j4 int32
	var j5, j6, eJ, j7, j8, eK, j9, ka, kb, kc, kd, ke, kf, eL, kg, kh int32
	var ki, eM, kj, cS, kk, ax, eN, kl, cT, km, cU, bd, kn, ko, kp, cV int32
	var kq, eO, be, eP, eQ, kr, eR, ks, eS, eT, eU, x, G, bf, y, kt int32
	var ku, kv, bg, kw, kx, cW, ky, cX, kz, kA, kB, kC, kD, bh, kE, kF int32
	var kG, kH, ah, X, eV, eW, kI, kJ, kK, kL, kM, kN, kO, ay, kP, kQ int32
	var eX, z, bi, kR, eY, kS, eZ, kT, kU, cY, kV, H, kW, az, kX, kY int32
	var kZ, k0, e0, k1, cZ, k2, aA, k3, bj, bk, k4, e1, k5, k6, k7, k8 int32
	var bl, k9, e2, la, lb, e3, c0, lc, bm, bn, bo, bp, ld, le, lf, lg int32
	var lh, li, bq, lj, lk, ll, e4, lm, br, ln, c1, lo, lp, lq, lr, ls int32
	var bs, lt, lu, lv, lw, ai, Y, e5, e6, lx, ly, lz, lA, lB, lC, lD int32
	var aB, lE, lF, e7, A, bt, lG, e8, lH, e9, lI, lJ, c2, lK, I, lL int32
	var aC, lM, lN, lO, lP, fa, lQ, c3, lR, aD, lS, bu, bv, lT, fb, lU int32
	var lV, lW, lX, bw, lY, fc, lZ, l3, fd, c4, l4, bx, by, bz, bA, l5 int32
	var l6, l7, l8, l9, ma, bB, mb, mc, md, fe, me, aj, mf, c5, mg, mh int32
	var mi, mj, mk, bC, ml, mm, mn, mo, ak, Z, ff, fg, mp, mq, mr, ms int32
	var mt, mu, mv, aE, mw, mx, fh, B, bD, my, fi, mz, fj, mA, mB, c6 int32
	var mC, J, mD, aF, mE, mF, mG, mH, fk, mI, c7, mJ, aG, mK, bE, bF int32
	var mL, fl, mM, mN, mO, mP, bG, mQ, fm, mR, mS, fn, c8, mT, bH, bI int32
	var bJ, bK, mU, mV, mW, mX, mY, mZ, bL, m0, m1, m2, fo, m3, bM, m4 int32
	var m5, m6, bN, m7, fp, m8, m9, na, nb, nc, c9, nd, ne, nf, al, aH int32
	var fq, ng, nh, ni, nj, nk, nl, nm, bO, nn, fr, no, bP, fs, np, ft int32
	var nq, nr, da, ns, K, nt, bQ, nu, nv, nw, nx, fu, ny, db, nz, am int32
	var nA, nB, nC, fv, nD, dc, dd, de, nE, nF, nG, nH, nI, nJ, df, nK int32
	var nL, nM, bR, nN, dg, nO, dh, nP, nQ, nR, nS, nT, bS, nU, nV, nW int32
	var nX, an, aa, fw, fx, nY, nZ, n0, n1, n2, n3, n4, aI, n5, n6, fy int32
	var C, bT, n7, fz, n8, fA, n9, oa, di, ob, L, oc, aJ, od, oe, of int32
	var og, fB, oh, dj, oi, aK, oj, bU, bV, ok, fC, ol, om, on, oo, bW int32
	var op, fD, oq, or, fE, dk, os, bX, bY, bZ, b0, ot, ou, ov, ow, ox int32
	var oy, b1, oz, oA, oB, fF, oC, fG, aL, oD, h, i, j, k, l, n int32
	var o, oE, oF, oG, oH, oI, oJ, T, oK, oL, oM int32
	var oN, dl, fH, v, oO, oP, b2, oQ, dm, b3, fI, O, p float64
	var fJ, b4, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0 int64
	ao = 0
	fK = m.G1
	if fK == 2 {
		goto M
	}
	ab = l0
	aM = l1
	q = l2
	dn = ao
	do = ao
	dl = float64(0)
	aN = ao
	b5 = ao
N:
	fW = m.G1
	if fW == 2 {
		goto O
	}
	e = ao
P:
	f3 = m.G1
	if f3 == 0 {
		goto Q
	}
	c = dn
	aO = do
R:
	f5 = m.G1
	if f5|aO == 0 {
		goto S
	}
	gd = m.G1
	dw = 0
	if base.B2i32(gd == dw)|base.B2i32(e == dw) != 0 {
		goto T
	}
U:
	gK = m.G1
	if gK == 0 {
		goto V
	}
	cg = ab
	ch = aM
	ci = aO
	cj = aN
s:
	gL = m.G1
	if gL == 0 {
		goto W
	}
X:
	u = cg
	ac = ch
	dC = ci
	v = dl
	dD = cj
Y:
	gM = m.G1
	if gM == 0 {
		goto Z
	}
	aR = dC
	f = dD
	g = b5
aa:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 1) != 0 {
		goto ab
	}
	ck = aR
ac:
	gQ = m.G1
	if gQ != 0 {
		goto ad
	}
	Q = base.B2i32(ck&-3 == 0)
ae:
	gR = m.G1
	if gR == 0 {
		goto af
	}
	aS = ac
	aT = q
	aU = Q
ag:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(e == 2) != 0 {
		goto ah
	}
	cl = aS
ai:
	g1 = m.G1
	if g1 == 0 {
		x = u
		G = cl
		bf = aT
		y = aU
		O = v
		goto t
	}
	s = cl
	d = aT
	r = aU
b:
	g2 = m.G1
	if g2 != 0 {
		goto aj
	}
	aV = base.B2i32(d == 0)
ak:
	g3 = m.G1
	if g3 == 0 {
		goto al
	}
	aW = aV
am:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(e == 3) != 0 {
		goto an
	}
	aZ = aW
ao:
	hD = m.G1
	if hD == 0 {
		goto ap
	}
	ar = aZ
aq:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(e == 4) != 0 {
		goto ar
	}
as:
	hH = m.G1
	if hH == 0 {
		eu = ar
		cL = s
		au = r
		goto at
	}
	U = ar
c:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(e == 5) != 0 {
		goto au
	}
	w = s
av:
	ih = m.G1
	if ih == 0 {
		goto aw
	}
ax:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(e == 6) != 0 {
		goto ay
	}
az:
	ik = m.G1
	if ik == 0 {
		goto aA
	}
	R = U
	cA = r
aB:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(e == 7) != 0 {
		goto aC
	}
	er = w
aD:
	i6 = m.G1
	if i6 == 0 {
		goto aE
	}
	et = R
aF:
	eu = et
	cL = er
	au = cA
at:
	i8 = m.G1
	if i8 == 0 {
		goto aG
	}
	av = eu
aH:
	ja = m.G1
	if ja == 0 {
		goto aI
	}
	b2 = v
aJ:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(e == 8) != 0 {
		goto aK
	}
	cQ = av
aL:
	jN = m.G1
	if jN == 0 {
		aL = cQ
		goto d
	}
	eF = cQ
	b3 = b2
aM:
	jO = m.G1
	if jO == 0 {
		goto aN
	}
	aw = eF
	a9 = cL
	ba = d
aO:
	jQ = m.G1
	if jQ == 0 {
		goto aP
	}
	bb = a9
aQ:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(e == 9) != 0 {
		goto aR
	}
	cS = aw
aS:
	kk = m.G1
	if kk == 0 {
		goto aT
	}
aU:
	ax = cS
	eN = bb
aV:
	kl = m.G1
	if kl == 0 {
		goto aW
	}
	cU = eN
	bd = ba
aX:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(e == 10) != 0 {
		goto aY
	}
	cV = ax
aZ:
	kq = m.G1
	if kq == 0 {
		aL = cV
		goto d
	}
	eO = cV
	be = cU
	eP = bd
	eQ = au
	fI = b3
a0:
	kr = m.G1
	if kr == 0 {
		goto a1
	}
	eT = be
	eU = eP
a2:
	x = eO
	G = eT
	bf = eU
	y = eQ
	O = fI
t:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(e == 11) != 0 {
		goto a3
	}
	bg = bf
a4:
	kw = m.G1
	if kw == 0 {
		goto a5
	}
	cW = bg
a6:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(e == 12) != 0 {
		goto a7
	}
	br = cW
a8:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(e == 13) != 0 {
		goto a9
	}
	aj = br
ba:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(e == 14) != 0 {
		goto bb
	}
	bM = G
bc:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(e == 15) != 0 {
		goto bd
	}
	bN = bM
be:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(e == 16) != 0 {
		goto bf
	}
	dg = bN
bg:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(e == 17) != 0 {
		goto bh
	}
	fG = x
bi:
	aL = fG
d:
	oD = m.G1
	if oD == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 36
	fO = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(P)))
	fQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(P)+16))
	oN = *(*float64)(unsafe.Add(a, uint32(P)+20))
	fT = *(*int32)(unsafe.Add(a, uint32(P)+28))
	fU = *(*int32)(unsafe.Add(a, uint32(P)+32))
	fV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ab = fP
	aM = fV
	q = fQ
	dn = fR
	do = fS
	dl = oN
	aN = fT
	b5 = fU
	goto N
a:
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = o
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + 4
	oJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(T)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = n
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 36
	m.StepsLeft = b
	return 0
O:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	e = f2
	goto P
Q:
	f4 = m.G0
	dp = f4 + -64
	m.G0 = dp
	c = dp
	aO = base.B2i32(2 <= uint32(ab))
	goto R
S:
	if ab != 0 {
		goto bk
	}
	D = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	f7 = m.G0
	dq = 16
	b6 = f7 - dq
	m.G0 = b6
	m.StepsLeft = b - 1
	dr = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dr
	f8 = *(*int32)(unsafe.Add(a, uint32(dr+8)))
	m.StepsLeft = b - 1
	f9 = Fn10684(m, f8)
	a = m.M
	b = m.StepsLeft
	m.G0 = b6 + dq
	aP = base.B2i32(f9 != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 10
	ds = 0
	dt = base.B2i32(D == ds)
	if dt == ds {
		goto bm
	}
	du = dt
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	cg = D
	ch = aP
	ci = du
	cj = aN
	goto s
bk:
	f6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	D = f6
	goto bl
bo:
	gb = *(*int32)(unsafe.Add(a, uint32(D)))
	b7 = gb & 31
	b8 = 4
	b9 = base.B2i32(b7 == b8)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b9
	gc = base.B2i32(b7 != b8)
	if b7 != b8 {
		cg = D
		ch = aP
		ci = gc
		cj = b9
		goto s
	}
	dv = D + 12
	fH = *(*float64)(unsafe.Add(a, uint32(dv)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = fH
	u = D
	ac = aP
	dC = dv
	v = fH
	dD = b9
	goto Y
bm:
	ga = base.B2i32(D&3 == 0)
	if D&3 == 0 {
		goto bo
	}
	du = ga
	goto bn
T:
	dx = 0
	ge = m.G1
	if ge == 2 {
		goto bp
	}
	aQ = ab
	cb = dx
	cc = 1
bq:
	gm = m.G1
	if gm == 2 {
		goto br
	}
	cd = dx
bs:
	gu = m.G1
	dy = 0
	if base.B2i32(gu == dy)|base.B2i32(cd == dy) != 0 {
		goto bt
	}
	ce = aQ
bu:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(cd == 1) != 0 {
		goto bv
	}
bw:
	gz = m.G1
	if gz == 0 {
		goto bx
	}
by:
	gJ = m.G1
	if gJ == 1 {
		h = ab
		i = aM
		j = q
		k = aO
		p = dl
		l = aN
		n = b5
		o = 0
		goto a
	}
	goto U
bp:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 12
	gi = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(ca)))
	gk = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	aQ = gj
	cb = gk
	cc = gl
	goto bq
u:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = dB
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = dA
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = cc
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 12
	goto by
br:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	cd = gt
	goto bs
bt:
	m.StepsLeft = b - 1
	gv = Fn10703(m, aQ, cb, cc)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		dA = aQ
		dB = 0
		goto u
	}
	ce = gv
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn5130(m, ce)
	a = m.M
	b = m.StepsLeft
	dz = 1
	gy = m.G1
	if gy == dz {
		dA = ce
		dB = dz
		goto u
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fJ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fJ
	goto X
Z:
	aR = c + 20
	f = c + 16
	g = c + 12
	goto aa
ab:
	m.StepsLeft = b - 1
	gO = Fn8469(m, q, aR, f, g)
	a = m.M
	b = m.StepsLeft
	dE = 1
	gP = m.G1
	if gP == dE {
		h = u
		i = ac
		j = q
		k = aR
		p = v
		l = f
		n = g
		o = dE
		goto a
	}
	ck = gO
	goto ac
ad:
	Q = ck
	goto ae
af:
	if Q != 0 {
		s = ac
		d = q
		r = Q
		goto b
	}
	if ac != 0 {
		s = ac
		d = q
		r = Q
		goto b
	}
	if u&1 != 0 {
		goto v
	}
	gS = base.B2i32(u == 0)
	if u == 0 {
		s = gS
		d = q
		r = Q
		goto b
	}
	dF = u & 2
	if dF != 0 {
		s = dF
		d = q
		r = Q
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(u)))
	if gT&31 == 10 {
		goto v
	}
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	gU = base.B2i32(dG&31 != 15)
	if dG&31 != 15 {
		s = gU
		d = q
		r = Q
		goto b
	}
v:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t&1 == 0 {
		goto bz
	}
bA:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E&1 != 0 {
		eO = u
		be = E
		eP = q
		eQ = t
		fI = v
		goto a0
	}
	if E == 0 {
		s = E
		d = q
		r = t
		goto b
	}
	if E&2 != 0 {
		s = E
		d = q
		r = t
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(E)))
	if gX&31 != 10 {
		s = E
		d = q
		r = t
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dK = base.B2i32(dJ == 0)
	if dJ == 0 {
		x = u
		G = E
		bf = dK
		y = t
		O = v
		goto t
	}
	aS = E
	aT = dK
	aU = t
	goto ag
bz:
	gV = base.B2i32(t == 0)
	if t == 0 {
		s = gV
		d = q
		r = t
		goto b
	}
	dH = t & 2
	if dH != 0 {
		s = dH
		d = q
		r = t
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	gW = base.B2i32(dI&31 != 10)
	if dI&31 != 10 {
		s = gW
		d = q
		r = t
		goto b
	}
	goto bA
ah:
	m.StepsLeft = b - 1
	gZ = Fn4176(m, aS, 3)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		h = u
		i = aS
		j = aT
		k = aU
		p = v
		l = f
		n = g
		o = 2
		goto a
	}
	cl = gZ
	goto ai
aj:
	aV = u
	goto ak
al:
	if aV != 0 {
		U = aV
		goto c
	}
	dL = d & 3
	if dL != 0 {
		U = dL
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	g4 = base.B2i32(dM&31 != 8)
	if dM&31 != 8 {
		U = g4
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aW = g5
	goto am
an:
	dN = 0
	g7 = m.G1
	if g7 == 2 {
		goto bB
	}
	ap = aW
	cn = 3169
	dO = dN
bC:
	hf = m.G1
	if hf == 2 {
		goto bD
	}
	dP = dN
bE:
	hm = m.G1
	if hm == 0 {
		goto bF
	}
	aq = dO
bG:
	hn = m.G1
	dQ = 0
	if base.B2i32(hn == dQ)|base.B2i32(dP == dQ) != 0 {
		goto bH
	}
	aX = ap
bI:
	hq = m.G1
	if hq == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hC = m.G1
	if hC == 1 {
		h = aW
		i = s
		j = d
		k = r
		p = v
		l = f
		n = g
		o = 3
		goto a
	}
	aZ = cp
	goto ao
bB:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 12
	hb = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(cm)))
	hd = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	he = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	ap = hc
	cn = hd
	dO = he
	goto bC
bK:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = dR
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ap
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = aq
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 12
	cp = 0
	goto k
bD:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	dP = hl
	goto bE
bF:
	if ap != 0 {
		aq = 0
		goto bG
	}
	cp = 1
	goto k
bH:
	dR = 0
	m.StepsLeft = b - 1
	ho = Fn10728(m, ap, cn, dR)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		goto bK
	}
	aX = ho
	goto bI
bJ:
	if aX == 0 {
		aY = aq
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	if dS == 0 {
		aY = aq
		goto l
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if hr&15 == 7 {
		aY = aq
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = int32(uint32(hs)>>20) & 1
l:
	cp = aY
	goto k
ap:
	hE = base.B2i32(aZ == 0)
	if aZ == 0 {
		U = hE
		goto c
	}
	ar = c + 24
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5864(m, d, 2245, ar)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		h = ar
		i = s
		j = d
		k = r
		p = v
		l = f
		n = g
		o = 4
		goto a
	}
	goto as
au:
	cq = 0
	hJ = m.G1
	if hJ == 2 {
		goto bL
	}
	F = 10
	cs = cq
	dT = cq
bM:
	hR = m.G1
	if hR == 2 {
		goto bN
	}
	dU = cq
bO:
	hY = m.G1
	if hY == 0 {
		goto bP
	}
	ad = dT
bQ:
	h0 = m.G1
	dW = 0
	if base.B2i32(h0 == dW)|base.B2i32(dU == dW) != 0 {
		goto bR
	}
	N = cs
bS:
	h3 = m.G1
	if h3 == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ig = m.G1
	if ig == 1 {
		h = U
		i = s
		j = d
		k = r
		p = v
		l = f
		n = g
		o = 5
		goto a
	}
	w = d8
	goto av
bL:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 12
	hN = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(cr)))
	hP = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	F = hO
	cs = hQ
	dT = hP
	goto bM
bU:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = dX
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = F
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = ad
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 12
	d8 = 0
	goto w
bN:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dU = hX
	goto bO
bP:
	hZ = m.G0
	dV = hZ - 16
	m.G0 = dV
	ad = dV
	goto bQ
bR:
	dX = 0
	m.StepsLeft = b - 1
	h1 = Fn3887(m, dX, F)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto bU
	}
	N = h1
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = N
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if h4&32 != 0 {
		goto bV
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(N+20)))
	ct = h5
bW:
	if F == 0 {
		goto x
	}
	dY = F & 7
	if dY == 0 {
		goto bX
	}
	cu = ct
	dZ = dY
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = 2
	d0 = cu + 4
	d1 = dZ - 1
	if d1 != 0 {
		cu = d0
		dZ = d1
		goto bY
	}
	d2 = d0
	d3 = F & -8
bZ:
	if uint32(F) < 8 {
		goto x
	}
	ae = d2
	d4 = d3
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ae))) = b4
	*(*int64)(unsafe.Add(a, uint32(ae+24))) = b4
	*(*int64)(unsafe.Add(a, uint32(ae+16))) = b4
	d5 = 8
	*(*int64)(unsafe.Add(a, uint32(ae+d5))) = b4
	d6 = d4 - d5
	if d6 != 0 {
		ae = ae + 32
		d4 = d6
		goto b0
	}
x:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ad + 12
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if d7&8192 != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(N+12))) = F
b2:
	m.G0 = ad + 16
	d8 = N
	goto w
bV:
	ct = N + 12
	goto bW
bX:
	d2 = ct
	d3 = F
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(N))) = d7&-4161537 | F<<15
	goto b2
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3925(m, w, 2)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		h = U
		i = w
		j = d
		k = r
		p = v
		l = f
		n = g
		o = 6
		goto a
	}
	goto az
aA:
	d9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ea = d9 & 2048
	if ea != 0 {
		goto b3
	}
	cw = 0
	il = m.G0
	cx = il - 16
	m.G0 = cx
	eb = *(*int32)(unsafe.Add(a, _consts[37]))
	if eb == cw {
		goto b4
	}
	a0 = eb
b5:
	if a0 != 0 {
		goto b6
	}
b7:
	cz = a0
y:
	m.StepsLeft = b - 1
	io = Fn5502(m, cz)
	a = m.M
	b = m.StepsLeft
	ed = io
b8:
	m.StepsLeft = b - 1
	Fn5627(m, ed, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = cx + 16
	iq = *(*int32)(unsafe.Add(a, uint32(w)))
	ee = iq
b9:
	if ee&8192 != 0 {
		goto ca
	}
	ir = *(*int32)(unsafe.Add(a, uint32(w+20)))
	V = ir
cb:
	oR = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(V))) = oV
	R = V
	cA = ea
	goto aB
b3:
	ee = d9
	goto b9
cc:
	ip = *(*int32)(unsafe.Add(a, uint32(a0+328)))
	ed = ip
	goto b8
b4:
	m.StepsLeft = b - 1
	cy = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = cy
	if cy == 0 {
		cz = cw
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(cy+28)))
	if ec == 0 {
		cz = cw
		goto y
	}
	im = *(*int32)(unsafe.Add(a, uint32(ec+12)))
	a0 = im
	goto b5
b6:
	in = *(*int32)(unsafe.Add(a, _consts[38]))
	if in == 0 {
		goto cc
	}
	goto b7
ca:
	V = w + 12
	goto cb
aC:
	a1 = 0
	it = m.G1
	if it == 2 {
		goto cd
	}
	cB = d
	a2 = 3169
	cC = a1
	as = 2246
	cD = w
	ef = a1
ce:
	iE = m.G1
	if iE == 2 {
		goto cf
	}
	cE = a1
cg:
	iL = m.G1
	if iL == 0 {
		goto ch
	}
	a3 = cB
	cG = cC
	at = ef
ci:
	iN = m.G1
	if a3 != 0 {
		goto cj
	}
	eg = 1
ck:
	cH = 0
	iO = m.G1
	if base.B2i32(iO == cH)|base.B2i32(cE == cH) != 0 {
		goto cl
	}
	eh = cH
cm:
	if eh != 0 {
		goto cn
	}
	cI = cG
co:
	iR = m.G1
	if iR == 0 {
		goto cp
	}
	cJ = a3
	cK = a2
cq:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(cE == 1) != 0 {
		goto cr
	}
	el = as
cs:
	iV = m.G1
	if iV == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	i5 = m.G1
	if i5 == 1 {
		h = R
		i = w
		j = d
		k = cA
		p = v
		l = f
		n = g
		o = 7
		goto a
	}
	er = eq
	goto aD
cd:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 24
	ix = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = *(*int32)(unsafe.Add(a, uint32(af)))
	iz = *(*int32)(unsafe.Add(a, uint32(af)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(af)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iC = *(*int32)(unsafe.Add(a, uint32(af)+16))
	iD = *(*int32)(unsafe.Add(a, uint32(af)+20))
	cB = iy
	a2 = iz
	cC = iA
	as = iB
	cD = iC
	ef = iD
	goto ce
A:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = ep
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = em
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = at
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 24
	eq = 0
	goto z
cf:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	cE = iK
	goto cg
ch:
	iM = m.G0
	W = iM - 32
	m.G0 = W
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = cF
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cB
	a3 = base.B2i32(as == cF)
	cG = cF
	at = W
	goto ci
cj:
	eg = iN
	goto ck
cl:
	eh = eg
	goto cm
cn:
	ei = 0
	m.StepsLeft = b - 1
	iP = Fn7965(m, as, cD, ei, -1)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		em = a3
		en = a2
		eo = cG
		ep = ei
		goto A
	}
	cI = iP
	goto co
cp:
	ej = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = ej
	cJ = at + 8
	cK = ej
	goto cq
cr:
	m.StepsLeft = b - 1
	iT = Fn10944(m, 4949, cJ, cI, cK)
	a = m.M
	b = m.StepsLeft
	ek = 1
	iU = m.G1
	if iU == ek {
		em = cJ
		en = cK
		eo = cI
		ep = ek
		goto A
	}
	el = iT
	goto cs
ct:
	m.G0 = at + 32
	eq = el
	goto z
aE:
	oW = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o0
	es = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = es
	i7 = *(*int32)(unsafe.Add(a, uint32(es)))
	et = i7
	goto aF
aG:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	av = base.B2i32(i9 == 0)
	goto aH
aI:
	if av != 0 {
		eF = av
		b3 = v
		goto aM
	}
	oO = *(*float64)(unsafe.Add(a, uint32(c)+40))
	oP = *(*float64)(unsafe.Add(a, uint32(c)+48))
	b2 = base.F64_add(oO, oP)
	goto aJ
aK:
	a4 = 0
	jc = m.G1
	if jc == 2 {
		goto cu
	}
	dm = b2
	ev = a4
	ew = a4
	ex = a4
cv:
	jk = m.G1
	if jk == 2 {
		goto cw
	}
	cM = a4
cx:
	jr = m.G1
	if jr == 0 {
		goto cy
	}
	a6 = ev
	a7 = ew
	cO = ex
cz:
	ju = m.G1
	ez = 0
	if base.B2i32(ju == ez)|base.B2i32(cM == ez) != 0 {
		goto cA
	}
	S = a6
cB:
	jx = m.G1
	if jx == 0 {
		goto cC
	}
	cP = a7
cD:
	jy = m.G1
	if jy == 0 {
		goto cE
	}
cF:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(cM == 1) != 0 {
		goto cG
	}
e:
	jC = m.G1
	if jC == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	jM = m.G1
	if jM == 1 {
		h = av
		i = cL
		j = d
		k = au
		p = b2
		l = f
		n = g
		o = 8
		goto a
	}
	cQ = eE
	goto aL
cu:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 20
	jg = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(jg)))
	oQ = *(*float64)(unsafe.Add(a, uint32(a5)))
	jh = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	dm = oQ
	ev = jj
	ew = jh
	ex = ji
	goto cv
C:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = eD
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*float64)(unsafe.Add(a, uint32(a8))) = dm
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = cO
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 20
	eE = 0
	goto B
cw:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	cM = jq
	goto cx
cy:
	js = m.G0
	cN = js - 16
	m.G0 = cN
	m.StepsLeft = b - 1
	ey = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = ey
	jt = *(*int32)(unsafe.Add(a, _consts[39]))
	a6 = ey
	a7 = jt
	cO = cN
	goto cz
cA:
	m.StepsLeft = b - 1
	jv = Fn5521(m, a6, a7, 4, 20)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		eB = a6
		eC = a7
		eD = 0
		goto C
	}
	S = jv
	goto cB
cC:
	*(*float64)(unsafe.Add(a, uint32(S+12))) = dm
	cP = base.B2i32(S == 0)
	goto cD
cE:
	if cP != 0 {
		goto e
	}
	if S&3 != 0 {
		goto e
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if jz&8 != 0 {
		goto e
	}
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn10463(m, S)
	a = m.M
	b = m.StepsLeft
	eA = 1
	jB = m.G1
	if jB == eA {
		eB = S
		eC = cP
		eD = eA
		goto C
	}
	goto e
cH:
	m.G0 = cO + 16
	eE = S
	goto B
aN:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = jP
	a9 = base.B2i32(eG == 0)
	ba = eG
	goto aO
aP:
	if a9 != 0 {
		ax = aw
		eN = a9
		goto aV
	}
	eH = 1
	bb = ba<<(uint(eH)%32) | eH
	goto aQ
aR:
	jS = m.G1
	if jS == 2 {
		goto cI
	}
	bc = bb
	cR = aw
cJ:
	jZ = m.G1
	j0 = m.G1
	if j0 == 2 {
		goto cK
	}
	eJ = 0
cL:
	if base.B2i32(jZ == 0)|base.B2i32(eJ == 0) != 0 {
		goto cM
	}
	eK = bc
cN:
	j9 = m.G1
	if j9 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	kj = m.G1
	if kj == 1 {
		h = aw
		i = bb
		j = ba
		k = au
		p = b3
		l = f
		n = g
		o = 9
		goto a
	}
	cS = eM
	goto aS
cI:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 8
	jW = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(eI)))
	jY = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	bc = jX
	cR = jY
	goto cJ
cP:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = 0
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bc
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = cR
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 8
	eM = 0
	goto D
cK:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	eJ = j6
	goto cL
cM:
	m.StepsLeft = b - 1
	j7 = Fn7340(m, bc, cR)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		goto cP
	}
	eK = j7
	goto cN
cO:
	eM = eK
	goto D
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cS
	goto aU
aW:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	km = base.B2i32(cT == 10)
	if cT == 10 {
		aL = ax
		goto d
	}
	cU = km
	bd = cT
	goto aX
aY:
	m.StepsLeft = b - 1
	ko = Fn8534(m, bd, ax)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		h = ax
		i = cU
		j = bd
		k = au
		p = b3
		l = f
		n = g
		o = 10
		goto a
	}
	cV = ko
	goto aZ
a1:
	eR = be - 2
	ks = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ks != 0 {
		goto cQ
	}
	eS = be
cR:
	eT = eS
	eU = eR
	goto a2
cQ:
	eS = eR
	goto cR
a3:
	m.StepsLeft = b - 1
	ku = Fn7379(m, G, y)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		h = x
		i = G
		j = bf
		k = y
		p = O
		l = f
		n = g
		o = 11
		goto a
	}
	bg = ku
	goto a4
a5:
	kx = base.B2i32(bg == 0)
	if bg == 0 {
		aL = x
		goto d
	}
	cW = kx
	goto a6
a7:
	cX = 0
	kz = m.G1
	if kz == 2 {
		goto cS
	}
	ah = G
	X = y
	eV = cX
	eW = cX
cT:
	kI = m.G1
	if kI == 2 {
		goto cU
	}
	ay = cX
cV:
	kP = m.G1
	if kP == 0 {
		goto cW
	}
	z = eV
	bi = eW
cX:
	kR = m.G1
	if bi != 0 {
		goto cY
	}
	eY = 1
cZ:
	if eY != 0 {
		goto c0
	}
	H = ah
c1:
	kW = m.G1
	if kW != 0 {
		goto c2
	}
	az = base.B2i32(H == 0)
c3:
	kX = m.G1
	if kX == 0 {
		goto c4
	}
c5:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(ay == 1) != 0 {
		goto c6
	}
	cZ = H
c7:
	k2 = m.G1
	if k2 == 0 {
		c0 = cZ
		goto E
	}
	aA = cZ
m:
	k3 = m.G1
	if k3 == 0 {
		goto c8
	}
	bj = aA
	bk = X
c9:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(ay == 2) != 0 {
		goto da
	}
db:
	k6 = m.G1
	if k6 == 0 {
		goto dc
	}
	bl = bj
dd:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(ay == 3) != 0 {
		goto de
	}
	e3 = bl
df:
	c0 = e3
E:
	lc = m.G1
	if lc == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	lm = m.G1
	if lm == 1 {
		h = x
		i = G
		j = cW
		k = y
		p = O
		l = f
		n = g
		o = 12
		goto a
	}
	br = e4
	goto a8
cS:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 16
	kD = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(bh)))
	kF = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ah = kE
	X = kH
	eV = kF
	eW = kG
	goto cT
f:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = bp
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = bo
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 16
	e4 = 0
	goto F
cU:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	ay = kO
	goto cV
cW:
	kQ = m.G0
	eX = kQ - 16
	m.G0 = eX
	z = eX
	bi = base.B2i32(ah&1 == 0)
	goto cX
cY:
	eY = kR
	goto cZ
c0:
	kS = m.G1
	eZ = 0
	if base.B2i32(kS == eZ)|base.B2i32(ay == eZ) != 0 {
		goto dh
	}
	cY = ah
di:
	kV = m.G1
	if kV == 0 {
		c0 = cY
		goto E
	}
	H = cY
	goto c1
dh:
	m.StepsLeft = b - 1
	kT = Fn7341(m, ah, X)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		bm = ah
		bn = X
		bo = bi
		bp = 0
		goto f
	}
	cY = kT
	goto di
c2:
	az = bi
	goto c3
c4:
	if az != 0 {
		aA = H
		goto m
	}
	if H&2 != 0 {
		aA = H
		goto m
	}
	kY = *(*int32)(unsafe.Add(a, uint32(H)))
	if kY&31 != 10 {
		aA = H
		goto m
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	k0 = Fn4176(m, H, X)
	a = m.M
	b = m.StepsLeft
	e0 = 1
	k1 = m.G1
	if k1 == e0 {
		bm = H
		bn = X
		bo = az
		bp = e0
		goto f
	}
	cZ = k0
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	bj = z + 12
	bk = z + 8
	goto c9
da:
	e1 = 1
	m.StepsLeft = b - 1
	Fn7301(m, bj, bk, e1)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == e1 {
		bm = bj
		bn = bk
		bo = az
		bp = 2
		goto f
	}
	goto db
dc:
	k7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bl = k8
	goto dd
de:
	e2 = 1
	m.StepsLeft = b - 1
	la = Fn10737(m, bl, 45, e2, z)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == e2 {
		bm = bl
		bn = bk
		bo = az
		bp = 3
		goto f
	}
	e3 = la
	goto df
dg:
	m.G0 = z + 16
	e4 = c0
	goto F
a9:
	c1 = 0
	lo = m.G1
	if lo == 2 {
		goto dj
	}
	ai = br
	Y = 3
	e5 = c1
	e6 = c1
dk:
	lx = m.G1
	if lx == 2 {
		goto dl
	}
	aB = c1
dm:
	lE = m.G1
	if lE == 0 {
		goto dn
	}
	A = e5
	bt = e6
do:
	lG = m.G1
	if bt != 0 {
		goto dp
	}
	e8 = 1
dq:
	if e8 != 0 {
		goto dr
	}
	I = ai
ds:
	lL = m.G1
	if lL != 0 {
		goto dt
	}
	aC = base.B2i32(I == 0)
du:
	lM = m.G1
	if lM == 0 {
		goto dv
	}
dw:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(aB == 1) != 0 {
		goto dx
	}
	c3 = I
dy:
	lR = m.G1
	if lR == 0 {
		c4 = c3
		goto G
	}
	aD = c3
n:
	lS = m.G1
	if lS == 0 {
		goto dz
	}
	bu = aD
	bv = Y
dA:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(aB == 2) != 0 {
		goto dB
	}
dC:
	lV = m.G1
	if lV == 0 {
		goto dD
	}
	bw = bu
dE:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(aB == 3) != 0 {
		goto dF
	}
	fd = bw
dG:
	c4 = fd
G:
	l4 = m.G1
	if l4 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	me = m.G1
	if me == 1 {
		h = x
		i = G
		j = br
		k = y
		p = O
		l = f
		n = g
		o = 13
		goto a
	}
	aj = fe
	goto ba
dj:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 16
	ls = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(bs)))
	lu = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ai = lt
	Y = lw
	e5 = lu
	e6 = lv
	goto dk
g:
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bA
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 4
	ma = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = bz
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 16
	fe = 0
	goto H
dl:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	aB = lD
	goto dm
dn:
	lF = m.G0
	e7 = lF - 16
	m.G0 = e7
	A = e7
	bt = base.B2i32(ai&1 == 0)
	goto do
dp:
	e8 = lG
	goto dq
dr:
	lH = m.G1
	e9 = 0
	if base.B2i32(lH == e9)|base.B2i32(aB == e9) != 0 {
		goto dI
	}
	c2 = ai
dJ:
	lK = m.G1
	if lK == 0 {
		c4 = c2
		goto G
	}
	I = c2
	goto ds
dI:
	m.StepsLeft = b - 1
	lI = Fn7340(m, ai, Y)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		bx = ai
		by = Y
		bz = bt
		bA = 0
		goto g
	}
	c2 = lI
	goto dJ
dt:
	aC = bt
	goto du
dv:
	if aC != 0 {
		aD = I
		goto n
	}
	if I&2 != 0 {
		aD = I
		goto n
	}
	lN = *(*int32)(unsafe.Add(a, uint32(I)))
	if lN&31 != 10 {
		aD = I
		goto n
	}
	goto dw
dx:
	m.StepsLeft = b - 1
	lP = Fn4171(m, I, Y)
	a = m.M
	b = m.StepsLeft
	fa = 1
	lQ = m.G1
	if lQ == fa {
		bx = I
		by = Y
		bz = aC
		bA = fa
		goto g
	}
	c3 = lP
	goto dy
dz:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Y
	bu = A + 12
	bv = A + 8
	goto dA
dB:
	fb = 1
	m.StepsLeft = b - 1
	Fn7301(m, bu, bv, fb)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == fb {
		bx = bu
		by = bv
		bz = aC
		bA = 2
		goto g
	}
	goto dC
dD:
	lW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bw = lX
	goto dE
dF:
	fc = 1
	m.StepsLeft = b - 1
	lZ = Fn10737(m, bw, 43, fc, A)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == fc {
		bx = bw
		by = bv
		bz = aC
		bA = 3
		goto g
	}
	fd = lZ
	goto dG
dH:
	m.G0 = A + 16
	fe = c4
	goto H
bb:
	c5 = 0
	mg = m.G1
	if mg == 2 {
		goto dK
	}
	ak = G
	Z = y
	ff = c5
	fg = c5
dL:
	mp = m.G1
	if mp == 2 {
		goto dM
	}
	aE = c5
dN:
	mw = m.G1
	if mw == 0 {
		goto dO
	}
	B = ff
	bD = fg
dP:
	my = m.G1
	if bD != 0 {
		goto dQ
	}
	fi = 1
dR:
	if fi != 0 {
		goto dS
	}
	J = ak
dT:
	mD = m.G1
	if mD != 0 {
		goto dU
	}
	aF = base.B2i32(J == 0)
dV:
	mE = m.G1
	if mE == 0 {
		goto dW
	}
dX:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(aE == 1) != 0 {
		goto dY
	}
	c7 = J
dZ:
	mJ = m.G1
	if mJ == 0 {
		c8 = c7
		goto I
	}
	aG = c7
o:
	mK = m.G1
	if mK == 0 {
		goto d0
	}
	bE = aG
	bF = Z
d1:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(aE == 2) != 0 {
		goto d2
	}
d3:
	mN = m.G1
	if mN == 0 {
		goto d4
	}
	bG = bE
d5:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(aE == 3) != 0 {
		goto d6
	}
	fn = bG
d7:
	c8 = fn
I:
	mT = m.G1
	if mT == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m3 = m.G1
	if m3 == 1 {
		h = x
		i = G
		j = aj
		k = y
		p = O
		l = f
		n = g
		o = 14
		goto a
	}
	bM = fo
	goto bc
dK:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 16
	mk = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(mk)))
	ml = *(*int32)(unsafe.Add(a, uint32(bC)))
	mm = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ak = ml
	Z = mo
	ff = mm
	fg = mn
	goto dL
h:
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = bK
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 4
	mZ = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bJ
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 16
	fo = 0
	goto J
dM:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 4
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	aE = mv
	goto dN
dO:
	mx = m.G0
	fh = mx - 16
	m.G0 = fh
	B = fh
	bD = base.B2i32(ak&1 == 0)
	goto dP
dQ:
	fi = my
	goto dR
dS:
	mz = m.G1
	fj = 0
	if base.B2i32(mz == fj)|base.B2i32(aE == fj) != 0 {
		goto d9
	}
	c6 = ak
ea:
	mC = m.G1
	if mC == 0 {
		c8 = c6
		goto I
	}
	J = c6
	goto dT
d9:
	m.StepsLeft = b - 1
	mA = Fn7340(m, ak, Z)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		bH = ak
		bI = Z
		bJ = bD
		bK = 0
		goto h
	}
	c6 = mA
	goto ea
dU:
	aF = bD
	goto dV
dW:
	if aF != 0 {
		aG = J
		goto o
	}
	if J&2 != 0 {
		aG = J
		goto o
	}
	mF = *(*int32)(unsafe.Add(a, uint32(J)))
	if mF&31 != 10 {
		aG = J
		goto o
	}
	goto dX
dY:
	m.StepsLeft = b - 1
	mH = Fn4171(m, J, Z)
	a = m.M
	b = m.StepsLeft
	fk = 1
	mI = m.G1
	if mI == fk {
		bH = J
		bI = Z
		bJ = aF
		bK = fk
		goto h
	}
	c7 = mH
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	bE = B + 12
	bF = B + 8
	goto d1
d2:
	fl = 1
	m.StepsLeft = b - 1
	Fn7301(m, bE, bF, fl)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == fl {
		bH = bE
		bI = bF
		bJ = aF
		bK = 2
		goto h
	}
	goto d3
d4:
	mO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bG = mP
	goto d5
d6:
	fm = 1
	m.StepsLeft = b - 1
	mR = Fn10737(m, bG, 43, fm, B)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == fm {
		bH = bG
		bI = bF
		bJ = aF
		bK = 3
		goto h
	}
	fn = mR
	goto d7
d8:
	m.G0 = B + 16
	fo = c8
	goto J
bd:
	m.StepsLeft = b - 1
	m5 = Fn7334(m, aj, bM)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		h = x
		i = bM
		j = aj
		k = y
		p = O
		l = f
		n = g
		o = 15
		goto a
	}
	bN = m5
	goto be
bf:
	fp = 0
	m8 = m.G1
	if m8 == 2 {
		goto eb
	}
	al = bN
	aH = 5
	fq = fp
ec:
	ng = m.G1
	if ng == 2 {
		goto ed
	}
	bO = fp
ee:
	nn = m.G1
	fr = 1
	no = m.G1
	if no != 0 {
		goto ef
	}
	bP = base.B2i32(al&fr == 0)
eg:
	if bP != 0 {
		goto eh
	}
	fs = fr
ei:
	if fs != 0 {
		goto ej
	}
	K = al
ek:
	nt = m.G1
	if nt != 0 {
		goto el
	}
	bQ = base.B2i32(K == 0)
em:
	nu = m.G1
	if nu == 0 {
		goto en
	}
eo:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(bO == 1) != 0 {
		goto ep
	}
	db = K
eq:
	nz = m.G1
	if nz == 0 {
		goto er
	}
	am = db
p:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(bO == 2) != 0 {
		goto es
	}
	fv = am
et:
	nD = m.G1
	if nD == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	nN = m.G1
	if nN == 1 {
		h = x
		i = bN
		j = aj
		k = y
		p = O
		l = f
		n = g
		o = 16
		goto a
	}
	dg = bR
	goto bg
eb:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 12
	nc = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(c9)))
	ne = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	al = nd
	aH = nf
	fq = ne
	goto ec
q:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = de
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = dd
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 12
	bR = 0
	goto i
ed:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	bO = nm
	goto ee
ef:
	bP = fq
	goto eg
eh:
	fs = nn
	goto ei
ej:
	np = m.G1
	ft = 0
	if base.B2i32(np == ft)|base.B2i32(bO == ft) != 0 {
		goto ev
	}
	da = al
ew:
	ns = m.G1
	if ns == 0 {
		goto ex
	}
	K = da
	goto ek
ev:
	m.StepsLeft = b - 1
	nq = Fn7333(m, al, aH, 3697)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		dc = al
		dd = bP
		de = 0
		goto q
	}
	da = nq
	goto ew
ex:
	bR = da
	goto i
el:
	bQ = bP
	goto em
en:
	if bQ != 0 {
		am = K
		goto p
	}
	if K&2 != 0 {
		am = K
		goto p
	}
	nv = *(*int32)(unsafe.Add(a, uint32(K)))
	if nv&31 != 10 {
		am = K
		goto p
	}
	goto eo
ep:
	m.StepsLeft = b - 1
	nx = Fn4183(m, K, aH)
	a = m.M
	b = m.StepsLeft
	fu = 1
	ny = m.G1
	if ny == fu {
		dc = K
		dd = bQ
		de = fu
		goto q
	}
	db = nx
	goto eq
er:
	bR = db
	goto i
es:
	m.StepsLeft = b - 1
	nB = Fn7366(m, am, aH)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		dc = am
		dd = bQ
		de = 2
		goto q
	}
	fv = nB
	goto et
eu:
	bR = fv
	goto i
bh:
	dh = 0
	nP = m.G1
	if nP == 2 {
		goto ey
	}
	an = dg
	aa = x
	fw = dh
	fx = dh
ez:
	nY = m.G1
	if nY == 2 {
		goto eA
	}
	aI = dh
eB:
	n5 = m.G1
	if n5 == 0 {
		goto eC
	}
	C = fw
	bT = fx
eD:
	n7 = m.G1
	if bT != 0 {
		goto eE
	}
	fz = 1
eF:
	if fz != 0 {
		goto eG
	}
	L = an
eH:
	oc = m.G1
	if oc != 0 {
		goto eI
	}
	aJ = base.B2i32(L == 0)
eJ:
	od = m.G1
	if od == 0 {
		goto eK
	}
eL:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(aI == 1) != 0 {
		goto eM
	}
	dj = L
eN:
	oi = m.G1
	if oi == 0 {
		dk = dj
		goto K
	}
	aK = dj
r:
	oj = m.G1
	if oj == 0 {
		goto eO
	}
	bU = aK
	bV = aa
eP:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(aI == 2) != 0 {
		goto eQ
	}
eR:
	om = m.G1
	if om == 0 {
		goto eS
	}
	bW = bU
eT:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(aI == 3) != 0 {
		goto eU
	}
	fE = bW
eV:
	dk = fE
K:
	os = m.G1
	if os == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	oC = m.G1
	if oC == 1 {
		h = x
		i = dg
		j = aj
		k = y
		p = O
		l = f
		n = g
		o = 17
		goto a
	}
	fG = fF
	goto bi
ey:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 16
	nT = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(bS)))
	nV = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	nX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	an = nU
	aa = nX
	fw = nV
	fx = nW
	goto ez
j:
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = b0
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 4
	oy = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = bX
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = bZ
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 16
	fF = 0
	goto L
eA:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	aI = n4
	goto eB
eC:
	n6 = m.G0
	fy = n6 - 16
	m.G0 = fy
	C = fy
	bT = base.B2i32(an&1 == 0)
	goto eD
eE:
	fz = n7
	goto eF
eG:
	n8 = m.G1
	fA = 0
	if base.B2i32(n8 == fA)|base.B2i32(aI == fA) != 0 {
		goto eX
	}
	di = an
eY:
	ob = m.G1
	if ob == 0 {
		dk = di
		goto K
	}
	L = di
	goto eH
eX:
	m.StepsLeft = b - 1
	n9 = Fn7340(m, an, aa)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		bX = an
		bY = aa
		bZ = bT
		b0 = 0
		goto j
	}
	di = n9
	goto eY
eI:
	aJ = bT
	goto eJ
eK:
	if aJ != 0 {
		aK = L
		goto r
	}
	if L&2 != 0 {
		aK = L
		goto r
	}
	oe = *(*int32)(unsafe.Add(a, uint32(L)))
	if oe&31 != 10 {
		aK = L
		goto r
	}
	goto eL
eM:
	m.StepsLeft = b - 1
	og = Fn4171(m, L, aa)
	a = m.M
	b = m.StepsLeft
	fB = 1
	oh = m.G1
	if oh == fB {
		bX = L
		bY = aa
		bZ = aJ
		b0 = fB
		goto j
	}
	dj = og
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	bU = C + 12
	bV = C + 8
	goto eP
eQ:
	fC = 1
	m.StepsLeft = b - 1
	Fn7301(m, bU, bV, fC)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == fC {
		bX = bU
		bY = bV
		bZ = aJ
		b0 = 2
		goto j
	}
	goto eR
eS:
	on = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = on
	oo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bW = oo
	goto eT
eU:
	fD = 1
	m.StepsLeft = b - 1
	oq = Fn10737(m, bW, 43, fD, C)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == fD {
		bX = bW
		bY = bV
		bZ = aJ
		b0 = 3
		goto j
	}
	fE = oq
	goto eV
eW:
	m.G0 = C + 16
	fF = dk
	goto L
bj:
	m.G0 = c - -64
	m.StepsLeft = b
	return aL
}
func Fn5362(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, fg, fh, fi, fj, fk, F, fl, fm, fn, fo, fp, fq, fr, fs, b0 int32
	var c6, c7, o, b1, q, p, r, ft, fu, fv, fw, fx, fy, fz, d, fA int32
	var c8, aV, aW, b2, c, fB, c9, aX, fC, fD, fE, fF, fG, b3, fH, fI int32
	var fJ, ae, da, db, fK, fL, fM, fN, fO, fP, fQ, af, fR, fS, dc, dd int32
	var J, de, ag, fT, fU, fV, df, fW, fX, b4, fY, aY, fZ, ah, f0, f1 int32
	var dg, f2, aZ, f3, dh, f4, a0, f5, f6, f7, b5, f8, b6, f9, ga, gb int32
	var a1, a2, a3, gc, gd, ge, gf, gg, gh, b7, gi, gj, gk, di, gl, ai int32
	var gm, dj, R, A, gn, gp, dk, gq, aj, a4, gr, a5, gs, gt, gu, gv int32
	var gw, a6, gx, gy, gz, gA, a7, b8, dl, dm, gB, gC, gD, gE, gF, gG int32
	var gH, dn, gI, gJ, gK, b9, ca, gL, do, gM, gN, dp, gO, gP, gQ, gR int32
	var gS, gT, gU, a8, gV, gW, gX, dq, dr, gY, a9, gZ, ds, dt, g0, g1 int32
	var ba, g2, g3, ak, g4, du, g5, g6, g7, g8, g9, cb, ha, hb, hc, t int32
	var K, cc, hd, he, hf, hg, hh, hi, hj, S, hk, dv, hl, hm, cd, hn int32
	var ho, bb, hp, hq, dw, hr, dx, hs, ht, bc, hu, hv, hw, dy, hx, ce int32
	var al, bd, hy, hz, hA, hB, cf, hC, hD, hE, hF, hG, am, an, ao, hH int32
	var hI, hJ, hK, hL, hM, cg, hN, hO, hP, dz, hQ, ap, hR, dA, dB, hS int32
	var hT, dC, ch, be, hU, hV, hW, ci, hX, hY, dD, aq, dE, cj, hZ, dF int32
	var h0, dG, dH, dI, dJ, bf, ck, T, h1, h2, h3, bg, h4, h5, dK, h6 int32
	var ar, bh, h7, bi, h8, h9, ia, ib, ic, bj, id, ie, ig, ih, bk, cl int32
	var dL, dM, ii, ij, ik, il, im, in, io, dN, ip, iq, ir, cm, cn, is int32
	var dO, it, iu, dP, iv, iw, ix, iy, iz, iA, iB, bl, iC, iD, iE, dQ int32
	var iF, bm, iG, dR, iH, iI, bn, iJ, iK, bo, iL, dS, iM, iN, iO, iP int32
	var iQ, co, iR, iS, iT, u, L, cp, iU, iV, iW, iX, iY, iZ, i0, U int32
	var i1, dT, i2, i3, cq, i4, i5, bp, i6, i7, dU, i8, dV, i9, ja, bq int32
	var jb, jc, jd, dW, je, cr, as, br, jf, jg, jh, ji, cs, jj, jk, jl int32
	var jm, jn, at, au, av, jo, jp, jq, jr, js, jt, ct, ju, jv, jw, dX int32
	var jx, cu, jy, cv, bs, aw, jz, bt, jA, cw, jB, jC, jD, jE, jF, cx int32
	var jG, jH, jI, bu, cy, cz, jJ, jK, jL, jM, jN, jO, jP, cA, jQ, dY int32
	var jR, jS, bv, jT, jU, dZ, jV, d0, jW, jX, d1, d2, jY, jZ, j0, j1 int32
	var j2, j3, cB, j4, j5, j6, d3, j7, G, j8, cC, j9, ka, bw, kb, kc int32
	var kd, v, ke, kf, d4, kg, ax, bx, kh, d5, ki, kj, kk, kl, km, d6 int32
	var kn, ko, by, d7, kp, kq, kr, ks, kt, ku, kv, d8, kw, kx, cD, ky int32
	var d9, cE, kz, kA, ea, kB, kC, kD, kE, kF, kG, kH, eb, kI, kJ, kK int32
	var ec, kL, n, kM, kN, kO, ed, kP, ee, y, ef, eg, H, eh, w, z int32
	var kQ, bz, kR, kS, ei, ej, D, cF, kT, ek, kU, kV, ay, kW, el, kX int32
	var kY, kZ, cG, k0, az, k1, cH, k2, k3, k4, k5, k6, aA, k7, k8, k9 int32
	var la, lb, bA, cI, cJ, cK, cL, lc, ld, le, lf, lg, lh, li, lj, em int32
	var en, lk, ll, eo, lm, ln, lo, lp, lq, lr, ls, aB, lt, lu, lv, ep int32
	var lw, cM, lx, bB, ly, cN, lz, lA, lB, lC, lD, eq, lE, lF, bC, er int32
	var lG, lH, lI, lJ, lK, lL, lM, es, lN, et, N, eu, lO, lP, lQ, ev int32
	var lR, lS, cO, lT, ew, lU, lV, lW, lX, lY, lZ, l1, ex, l2, l3, l4 int32
	var ey, l5, ez, l6, l7, eA, bD, cP, l8, bE, l9, ma, mb, mc, md, bF int32
	var me, mf, mg, mh, s, eB, eC, aC, mi, mj, mk, ml, mm, mn, mo, V int32
	var mp, mq, eD, eE, bG, cQ, mr, eF, cR, ms, eG, mt, mu, B, mv, bH int32
	var mw, bI, eH, eI, aD, cS, mx, my, eJ, mz, aE, mA, mB, mC, bJ, bK int32
	var mD, mE, mF, eK, O, W, X, Y, mG, mH, mI, bL, mJ, mK, mL, eL int32
	var mM, aF, aG, aH, aI, aJ, mN, mO, mP, mQ, mR, mS, bM, mT, mU, mV int32
	var eM, mW, Z, mX, mY, bN, mZ, m0, bO, m1, eN, m2, m3, m4, m5, m6 int32
	var aK, m7, m8, m9, na, nb, aL, C, P, cT, eO, nc, nd, ne, nf, ng int32
	var nh, ni, aa, nj, eP, nk, nl, eQ, bP, nm, eR, eS, cU, nn, eT, cV int32
	var no, np, eU, nq, ab, eV, nr, ns, ac, nt, eW, nu, nv, nw, nx, bQ int32
	var ny, nz, nA, eX, eY, nB, eZ, nC, nD, nE, nF, nG, aM, aN, aO, aP int32
	var nH, nI, nJ, nK, nL, nM, aQ, nN, nO, nP, nQ, nR, e0, nS, nT, e1 int32
	var bR, bS, nU, nV, nW, bT, nX, e2, e3, cW, nY, nZ, e4, cX, n0, n1 int32
	var bU, n2, e5, n3, n4, n5, n6, n7, cY, n8, n9, oa, x, Q, cZ, ob int32
	var oc, od, oe, of, og, oh, ad, oi, e6, oj, ok, c0, ol, om, bV, on int32
	var oo, e7, op, e8, oq, or, bW, os, ot, ou, e9, ov, c1, aR, bX, ow int32
	var ox, oy, oz, c2, oA, oB, oC, oD, oE, aS, aT, aU, oF, oG, oH, oI int32
	var oJ, oK, c3, oL, oM, oN, fa, oO, c4, oP, bY, c5, oQ, oR, oS, fb int32
	var fc, oT, oU, fd, fe, oV, ff, bZ, oW, e, f, g, h, i, j, k int32
	var l, oX, oY, oZ, o0, o1, o2, I, o3, o4, o5 int32
	_, _ = nC, nF
	E = 0
	fg = m.G1
	if fg == 2 {
		goto H
	}
	b0 = l0
	c6 = E
	c7 = E
	o = E
	b1 = E
	q = E
	p = E
	r = E
I:
	ft = m.G1
	if ft == 2 {
		goto J
	}
	d = E
K:
	fA = m.G1
	if fA == 0 {
		goto L
	}
	aW = b0
	b2 = c6
	c = c7
M:
	fB = m.G1
	c9 = 0
	if base.B2i32(fB == c9)|base.B2i32(d == c9) != 0 {
		goto N
	}
	ai = aW
O:
	gm = m.G1
	if gm == 0 {
		goto P
	}
	R = b2
	A = b1
Q:
	gn = m.G1
	if gn == 0 {
		goto R
	}
	aj = ai
	a4 = R
S:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(d == 1) != 0 {
		goto T
	}
	a9 = a4
U:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
	ba = aj
W:
	g2 = m.G1
	if g2 == 0 {
		goto X
	}
	ak = a9
Y:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
	ap = ba
aa:
	hR = m.G1
	if hR == 0 {
		goto ab
	}
	ch = ap
	be = A
ac:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	ci = ch
ae:
	hX = m.G1
	if hX == 0 {
		goto af
	}
	aq = ci
	dE = ak
	cj = be
ag:
	hZ = m.G1
	if hZ == 0 {
		goto ah
	}
	dJ = dE
ai:
	bf = aq
	ck = dJ
	T = cj
aj:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(d == 5) != 0 {
		goto ak
	}
	bg = bf
al:
	h4 = m.G1
	if h4 == 0 {
		goto am
	}
	ar = bg
	bh = ck
an:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(d == 6) != 0 {
		goto ao
	}
	bm = bh
ap:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
	bn = ar
ar:
	iJ = m.G1
	if iJ == 0 {
		goto as
	}
	bo = bm
at:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
	cu = bn
av:
	jy = m.G1
	if jy == 0 {
		bZ = cu
		goto l
	}
	cv = cu
	bs = bo
	aw = T
q:
	jz = m.G1
	if jz != 0 {
		goto aw
	}
	bt = c + 4
ax:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(d == 9) != 0 {
		goto ay
	}
	G = bt
az:
	j8 = m.G1
	if j8 == 0 {
		goto aA
	}
	cC = bs
aB:
	j9 = m.G1
	if j9 == 0 {
		goto aC
	}
	bw = cC
aD:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(d == 10) != 0 {
		goto aE
	}
	v = r
aF:
	ke = m.G1
	if ke == 0 {
		goto aG
	}
	ax = bw
	bx = aw
aH:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(d == 11) != 0 {
		goto aI
	}
	n = q
aJ:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(d == 12) != 0 {
		goto aK
	}
	ed = ax
aL:
	kP = m.G1
	if kP == 0 {
		goto aM
	}
	y = ed
	ef = bx
	eg = p
aN:
	H = G
	eh = o
	w = ef
	z = eg
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = m.G1
	if kQ == 0 {
		goto aP
	}
	D = H
	cF = eh
aQ:
	kT = m.G1
	if kT == 0 {
		goto aR
	}
	ay = cF
aS:
	kW = m.G1
	if ay != 0 {
		goto aT
	}
	el = 1
aU:
	if el != 0 {
		goto aV
	}
	az = ay
aW:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(d == 14) != 0 {
		goto aX
	}
	cM = D
aY:
	lx = m.G1
	if lx == 0 {
		goto aZ
	}
	bB = cM
a0:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(d == 15) != 0 {
		goto a1
	}
	ez = bB
a2:
	l6 = m.G1
	if l6 == 0 {
		goto a3
	}
	eA = ez
a4:
	bD = eA
	cP = az
a5:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(d == 16) != 0 {
		goto a6
	}
	Z = bD
a7:
	mX = m.G1
	if mX == 0 {
		goto a8
	}
	bN = cP
a9:
	mZ = m.G1
	if mZ == 0 {
		goto ba
	}
	bO = bN
bb:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(d == 17) != 0 {
		goto bc
	}
bd:
	nR = m.G1
	if nR == 0 {
		goto be
	}
	bR = Z
	bS = bO
bf:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(d == 18) != 0 {
		goto bg
	}
	bT = bR
bh:
	nX = m.G1
	if bT != 0 {
		goto bi
	}
	e2 = 1
bj:
	if e2 == 0 {
		e4 = bT
		cX = bS
		goto bk
	}
	e3 = bT
	cW = bS
bl:
	nY = m.G1
	if nY == 0 {
		goto bm
	}
	e4 = e3
	cX = cW
bk:
	n0 = m.G1
	if n0 == 0 {
		goto bn
	}
	bU = e4
bo:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(d == 19) != 0 {
		goto bp
	}
	c4 = bU
bq:
	oP = m.G1
	if oP == 0 {
		bZ = c4
		goto l
	}
	bY = c4
	c5 = cX
r:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(d == 20) != 0 {
		goto br
	}
	fb = bY
bs:
	fc = fb
bt:
	oT = m.G1
	if oT == 0 {
		goto bu
	}
	fd = fc
bv:
	fe = fd
bw:
	oV = m.G1
	if oV != 0 {
		goto bx
	}
	ff = 0
by:
	bZ = ff
l:
	oW = m.G1
	if oW == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 32
	fk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(F)))
	fm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(F)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(F)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b0 = fl
	c6 = fs
	c7 = fm
	o = fn
	b1 = fo
	q = fp
	p = fq
	r = fr
	goto I
a:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = l
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = k
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 32
	m.StepsLeft = b
	return 0
J:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	d = fz
	goto K
L:
	c8 = m.G0
	aV = c8 - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = b0
	aW = aV + 8
	b2 = c8
	c = aV
	goto M
N:
	aX = 0
	fC = m.G1
	if fC == 2 {
		goto bA
	}
	ae = aW
	da = aX
	db = aX
bB:
	fK = m.G1
	if fK == 2 {
		goto bC
	}
	af = aX
bD:
	fR = m.G1
	if fR == 0 {
		goto bE
	}
	J = da
	de = aX
	ag = db
bF:
	fT = m.G1
	if fT == 0 {
		goto bG
	}
bH:
	fV = m.G1
	df = 0
	if base.B2i32(fV == df)|base.B2i32(af == df) != 0 {
		goto bI
	}
	b4 = J
bJ:
	fY = m.G1
	if fY == 0 {
		goto bK
	}
bL:
	aY = b4
bM:
	fZ = m.G1
	if fZ != 0 {
		goto bN
	}
	ah = ag + 12
bO:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(af == 1) != 0 {
		goto bP
	}
	aZ = aY
bQ:
	f3 = m.G1
	if f3 == 0 {
		goto bR
	}
	a0 = aZ
bS:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(af == 2) != 0 {
		goto bT
	}
bU:
	f7 = m.G1
	if f7 == 0 {
		goto bV
	}
	b5 = a0
bW:
	f8 = m.G1
	if f8 == 0 {
		goto bX
	}
	b6 = b5
bY:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(af == 3) != 0 {
		goto bZ
	}
b0:
	gb = m.G1
	if gb == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gl = m.G1
	if gl == 1 {
		e = aW
		f = b2
		g = o
		h = b1
		i = q
		j = p
		k = r
		l = 0
		goto a
	}
	ai = di
	goto O
bA:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 12
	fG = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(b3)))
	fI = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	ae = fH
	da = fI
	db = fJ
	goto bB
g:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = a3
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = a1
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = ag
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 12
	di = 0
	goto s
bC:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	af = fQ
	goto bD
bE:
	fS = m.G0
	dc = fS - 16
	m.G0 = dc
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = dd
	de = base.B2i32(dd == 0)
	ag = dc
	goto bF
bG:
	if de != 0 {
		goto t
	}
	if J&3 != 0 {
		goto t
	}
	fU = *(*int32)(unsafe.Add(a, uint32(J)))
	if fU&31 == 5 {
		aY = J
		goto bM
	}
t:
	goto bH
bI:
	m.StepsLeft = b - 1
	fW = Fn7537(m, J, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		a1 = ae
		a2 = J
		a3 = 0
		goto g
	}
	b4 = fW
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4
	goto bL
bN:
	ah = ae
	goto bO
bP:
	m.StepsLeft = b - 1
	f1 = Fn9492(m, aY, ah)
	a = m.M
	b = m.StepsLeft
	dg = 1
	f2 = m.G1
	if f2 == dg {
		a1 = ah
		a2 = aY
		a3 = dg
		goto g
	}
	aZ = f1
	goto bQ
bR:
	if aZ != 0 {
		b5 = aZ
		goto bW
	}
	dh = *(*int32)(unsafe.Add(a, _consts[6]))
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if f4 != 0 {
		b6 = dh
		goto bY
	}
	a0 = dh
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4959(m, a0, 16868703, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		a1 = ah
		a2 = a0
		a3 = 2
		goto g
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.G0 = ag + 16
	di = b5
	goto s
bZ:
	m.StepsLeft = b - 1
	Fn4959(m, b6, 16831989, 0)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		a1 = ah
		a2 = b6
		a3 = 3
		goto g
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	R = dj - 46
	A = dj
	goto Q
R:
	switch R {
	case 0:
		aq = ai
		dE = R
		cj = A
		goto ag
	case 1:
		bf = ai
		ck = R
		T = A
		goto aj
	default:
	}
	gp = base.B2i32(A != 126)
	if A != 126 {
		cv = gp
		bs = R
		aw = A
		goto q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(dk+12)))
	aj = dk
	a4 = gq
	goto S
T:
	a5 = 0
	gs = m.G1
	if gs == 2 {
		goto b2
	}
	a7 = a5
	b8 = a4
	dl = a5
	dm = a5
b3:
	gB = m.G1
	if gB == 2 {
		goto b4
	}
	dn = a5
b5:
	gI = m.G1
	if gI == 0 {
		goto b6
	}
	b9 = dl
	ca = dm
b7:
	gL = m.G1
	do = 0
	if base.B2i32(gL == do)|base.B2i32(dn == do) != 0 {
		goto b8
	}
	dp = a7
b9:
	gO = m.G1
	if gO == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dr = 1
	gY = m.G1
	if gY == dr {
		e = aj
		f = a4
		g = o
		h = A
		i = q
		j = p
		k = r
		l = dr
		goto a
	}
	a9 = dq
	goto U
b2:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 16
	gw = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(a6)))
	gy = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = gx
	b8 = gy
	dl = gA
	dm = gz
	goto b3
cb:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 0
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = b9
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 16
	dq = 0
	goto u
b4:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	dn = gH
	goto b5
b6:
	gJ = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	gK = Fn4536(m)
	a = m.M
	b = m.StepsLeft
	b9 = gJ
	ca = gK
	goto b7
b8:
	m.StepsLeft = b - 1
	gM = Fn9388(m, b9, a7, b8, ca)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		goto cb
	}
	dp = gM
	goto b9
ca:
	dq = dp
	goto u
V:
	ds = 2
	dt = 0
	m.StepsLeft = b - 1
	g0 = Fn5338(m, aj, ds, dt, dt, a9)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		e = aj
		f = a9
		g = o
		h = A
		i = q
		j = p
		k = r
		l = ds
		goto a
	}
	ba = g0
	goto W
X:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = g3
	goto Y
Z:
	du = 0
	g5 = m.G1
	if g5 == 2 {
		goto cc
	}
	t = ba
	K = ak
	cc = du
cd:
	hd = m.G1
	if hd == 2 {
		goto ce
	}
	S = du
cf:
	hk = m.G1
	dv = 0
	if base.B2i32(hk == dv)|base.B2i32(S == dv) != 0 {
		goto cg
	}
	cd = cc
ch:
	hn = m.G1
	if hn|cd&-3 == 0 {
		goto ci
	}
	bb = cd
cj:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(S == 1) != 0 {
		goto ck
	}
	dx = bb
cl:
	hs = m.G1
	if hs == 0 {
		goto cm
	}
	bc = dx
cn:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(S == 2) != 0 {
		goto co
	}
	dy = bc
cp:
	hx = m.G1
	if hx == 0 {
		goto cq
	}
	al = K
	bd = dy
cr:
	hy = m.G1
	if hy == 0 {
		goto cs
	}
ct:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(S == 3) != 0 {
		goto cu
	}
m:
	hB = m.G1
	if hB != 0 {
		goto cv
	}
	cf = base.B2i32(t == 0)
cw:
	hC = m.G1
	if hC == 0 {
		goto cx
	}
cy:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(S == 4) != 0 {
		goto cz
	}
h:
	hG = m.G1
	if hG == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hQ = m.G1
	if hQ == 1 {
		e = ba
		f = ak
		g = o
		h = A
		i = q
		j = p
		k = r
		l = 3
		goto a
	}
	ap = dz
	goto aa
cc:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 12
	g9 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(cb)))
	hb = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	t = ha
	K = hc
	cc = hb
	goto cd
b:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = ao
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = t
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = an
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 12
	dz = 0
	goto v
ce:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	S = hj
	goto cf
cg:
	m.StepsLeft = b - 1
	hl = Fn4484(m, K)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		am = K
		an = cc
		ao = 0
		goto b
	}
	cd = hl
	goto ch
ci:
	m.StepsLeft = b - 1
	ho = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	bb = ho
	goto cj
ck:
	m.StepsLeft = b - 1
	hq = Fn4516(m, t, bb)
	a = m.M
	b = m.StepsLeft
	dw = 1
	hr = m.G1
	if hr == dw {
		am = K
		an = bb
		ao = dw
		goto b
	}
	dx = hq
	goto cl
cm:
	ht = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bc = ht
	goto cn
co:
	m.StepsLeft = b - 1
	hv = Fn9391(m, t, bc)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		am = K
		an = bc
		ao = 2
		goto b
	}
	dy = hv
	goto cp
cq:
	m.StepsLeft = b - 1
	ce = Fn7494(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t+4))) = ce
	al = ce
	bd = base.B2i32(ce == 0)
	goto cr
cs:
	if bd != 0 {
		goto m
	}
	if al&3 != 0 {
		goto m
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn5526(m, t, al)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		am = al
		an = bd
		ao = 3
		goto b
	}
	goto m
cv:
	cf = al
	goto cw
cx:
	if cf != 0 {
		goto h
	}
	if t&3 != 0 {
		goto h
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if hD&8 != 0 {
		goto h
	}
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn10463(m, t)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		am = cf
		an = bd
		ao = 4
		goto b
	}
	goto h
cA:
	dz = t
	goto v
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	dA = ap + 16
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	hS = base.B2i32(dB&32 == 0)
	if dB&32 == 0 {
		goto cB
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = hT
cC:
	ch = hS
	be = dC
	goto ac
cB:
	dC = dA
	goto cC
ad:
	m.StepsLeft = b - 1
	hV = Fn5356(m, be)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		e = ch
		f = ak
		g = o
		h = be
		i = q
		j = p
		k = r
		l = 4
		goto a
	}
	ci = hV
	goto ae
af:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ci != 0 {
		goto cD
	}
	dD = 0
cE:
	bZ = dD
	goto l
cD:
	dD = hY
	goto cE
ah:
	dF = 1
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+dF))))
	if h0 == 46 {
		goto cF
	}
	dG = dF
cG:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG+aq))))
	dI = base.B2i32(dH != 47)
	if dH != 47 {
		cv = aq
		bs = dI
		aw = cj
		goto q
	}
	dJ = dI
	goto ai
cF:
	dG = 2
	goto cG
ak:
	m.StepsLeft = b - 1
	h2 = Fn5356(m, bf)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		e = bf
		f = ck
		g = o
		h = T
		i = q
		j = p
		k = r
		l = 5
		goto a
	}
	bg = h2
	goto al
am:
	h5 = base.B2i32(bg == 0)
	if bg == 0 {
		fe = h5
		goto bw
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	ar = dK
	bh = h6
	goto an
ao:
	bi = 0
	h8 = m.G1
	if h8 == 2 {
		goto cH
	}
	bk = bi
	cl = bh
	dL = bi
	dM = bi
cI:
	ii = m.G1
	if ii == 2 {
		goto cJ
	}
	dN = bi
cK:
	ip = m.G1
	if ip == 0 {
		goto cL
	}
	cm = dL
	cn = dM
cM:
	is = m.G1
	dO = 0
	if base.B2i32(is == dO)|base.B2i32(dN == dO) != 0 {
		goto cN
	}
	dP = bk
cO:
	iv = m.G1
	if iv == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iF = m.G1
	if iF == 1 {
		e = ar
		f = bh
		g = o
		h = T
		i = q
		j = p
		k = r
		l = 6
		goto a
	}
	bm = dQ
	goto ap
cH:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 16
	ic = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(bj)))
	ie = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = id
	cl = ie
	dL = ih
	dM = ig
	goto cI
cQ:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cm
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 16
	dQ = 0
	goto w
cJ:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dN = io
	goto cK
cL:
	iq = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	ir = Fn4536(m)
	a = m.M
	b = m.StepsLeft
	cm = iq
	cn = ir
	goto cM
cN:
	m.StepsLeft = b - 1
	it = Fn9388(m, cm, bk, cl, cn)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto cQ
	}
	dP = it
	goto cO
cP:
	dQ = dP
	goto w
aq:
	dR = 0
	m.StepsLeft = b - 1
	iH = Fn5338(m, ar, 2, dR, dR, bm)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		e = ar
		f = bm
		g = o
		h = T
		i = q
		j = p
		k = r
		l = 7
		goto a
	}
	bn = iH
	goto ar
as:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = iK
	goto at
au:
	dS = 0
	iM = m.G1
	if iM == 2 {
		goto cR
	}
	u = bn
	L = bo
	cp = dS
cS:
	iU = m.G1
	if iU == 2 {
		goto cT
	}
	U = dS
cU:
	i1 = m.G1
	dT = 0
	if base.B2i32(i1 == dT)|base.B2i32(U == dT) != 0 {
		goto cV
	}
	cq = cp
cW:
	i4 = m.G1
	if i4|cq&-3 == 0 {
		goto cX
	}
	bp = cq
cY:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(U == 1) != 0 {
		goto cZ
	}
	dV = bp
c0:
	i9 = m.G1
	if i9 == 0 {
		goto c1
	}
	bq = dV
c2:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(U == 2) != 0 {
		goto c3
	}
	dW = bq
c4:
	je = m.G1
	if je == 0 {
		goto c5
	}
	as = L
	br = dW
c6:
	jf = m.G1
	if jf == 0 {
		goto c7
	}
c8:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(U == 3) != 0 {
		goto c9
	}
n:
	ji = m.G1
	if ji != 0 {
		goto da
	}
	cs = base.B2i32(u == 0)
db:
	jj = m.G1
	if jj == 0 {
		goto dc
	}
dd:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(U == 4) != 0 {
		goto de
	}
i:
	jn = m.G1
	if jn == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jx = m.G1
	if jx == 1 {
		e = bn
		f = bo
		g = o
		h = T
		i = q
		j = p
		k = r
		l = 8
		goto a
	}
	cu = dX
	goto av
cR:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 12
	iQ = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(co)))
	iS = *(*int32)(unsafe.Add(a, uint32(co)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(co)+4))
	u = iR
	L = iT
	cp = iS
	goto cS
c:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = av
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = u
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = au
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	dX = 0
	goto x
cT:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	U = i0
	goto cU
cV:
	m.StepsLeft = b - 1
	i2 = Fn4484(m, L)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		at = L
		au = cp
		av = 0
		goto c
	}
	cq = i2
	goto cW
cX:
	m.StepsLeft = b - 1
	i5 = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	bp = i5
	goto cY
cZ:
	m.StepsLeft = b - 1
	i7 = Fn4516(m, u, bp)
	a = m.M
	b = m.StepsLeft
	dU = 1
	i8 = m.G1
	if i8 == dU {
		at = L
		au = bp
		av = dU
		goto c
	}
	dV = i7
	goto c0
c1:
	ja = *(*int32)(unsafe.Add(a, uint32(u+12)))
	bq = ja
	goto c2
c3:
	m.StepsLeft = b - 1
	jc = Fn9391(m, u, bq)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		at = L
		au = bq
		av = 2
		goto c
	}
	dW = jc
	goto c4
c5:
	m.StepsLeft = b - 1
	cr = Fn7494(m, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u+4))) = cr
	as = cr
	br = base.B2i32(cr == 0)
	goto c6
c7:
	if br != 0 {
		goto n
	}
	if as&3 != 0 {
		goto n
	}
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn5526(m, u, as)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		at = as
		au = br
		av = 3
		goto c
	}
	goto n
da:
	cs = as
	goto db
dc:
	if cs != 0 {
		goto i
	}
	if u&3 != 0 {
		goto i
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if jk&8 != 0 {
		goto i
	}
	goto dd
de:
	m.StepsLeft = b - 1
	Fn10463(m, u)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		at = cs
		au = br
		av = 4
		goto c
	}
	goto i
df:
	dX = u
	goto x
aw:
	bt = cv
	goto ax
ay:
	cw = 0
	jB = m.G1
	if jB == 2 {
		goto dg
	}
	bu = bt
	cy = cw
	cz = cw
dh:
	jJ = m.G1
	if jJ == 2 {
		goto di
	}
	cA = cw
dj:
	jQ = m.G1
	dY = 0
	if base.B2i32(jQ == dY)|base.B2i32(cA == dY) != 0 {
		goto dk
	}
	bv = cy
dl:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(cA == 1) != 0 {
		goto dm
	}
	d0 = cz
dn:
	jW = m.G1
	if jW == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	j7 = m.G1
	if j7 == 1 {
		e = bt
		f = bs
		g = o
		h = aw
		i = q
		j = p
		k = r
		l = 9
		goto a
	}
	G = d3
	goto az
dg:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 12
	jF = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(cx)))
	jH = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	bu = jG
	cy = jI
	cz = jH
	goto dh
z:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = d2
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = bu
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = cz
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 12
	d3 = 0
	goto y
di:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	cA = jP
	goto dj
dk:
	m.StepsLeft = b - 1
	jR = Fn4225(m)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		d1 = cy
		d2 = 0
		goto z
	}
	bv = jR
	goto dl
dm:
	m.StepsLeft = b - 1
	jU = Fn7107(m, bv)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	jV = m.G1
	if jV == dZ {
		d1 = bv
		d2 = dZ
		goto z
	}
	d0 = jU
	goto dn
do:
	if bu != 0 {
		goto dp
	}
dq:
	d3 = d0
	goto y
dp:
	jX = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = jX
	goto dq
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	cC = base.B2i32(G == 0)
	goto aB
aC:
	if cC != 0 {
		fc = G
		goto bt
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = ka
	goto aD
aE:
	m.StepsLeft = b - 1
	kc = Fn5359(m, bw)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		e = G
		f = bw
		g = o
		h = aw
		i = q
		j = p
		k = r
		l = 10
		goto a
	}
	v = kc
	goto aF
aG:
	kf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(kf+12)))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = d4 + kg + 2
	bx = d4
	goto aH
aI:
	d5 = 0
	ki = m.G1
	if ki == 2 {
		goto dr
	}
	by = ax
	d7 = d5
ds:
	kp = m.G1
	if kp == 2 {
		goto dt
	}
	d8 = d5
du:
	kw = m.G1
	if kw == 0 {
		goto dv
	}
	cD = d7
dw:
	ky = m.G1
	d9 = 0
	if base.B2i32(ky == d9)|base.B2i32(d8 == d9) != 0 {
		goto dx
	}
	ea = by
dy:
	kB = m.G1
	if kB == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kL = m.G1
	if kL == 1 {
		e = G
		f = ax
		g = o
		h = bx
		i = q
		j = p
		k = v
		l = 11
		goto a
	}
	n = ec
	goto aJ
dr:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 8
	km = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(d6)))
	ko = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	by = kn
	d7 = ko
	goto ds
dA:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = cE
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = by
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = cD
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 8
	ec = 0
	goto A
dt:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	d8 = kv
	goto du
dv:
	m.StepsLeft = b - 1
	kx = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	cD = kx
	goto dw
dx:
	cE = 0
	m.StepsLeft = b - 1
	kz = Fn9388(m, cE, cE, by, cD)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto dA
	}
	ea = kz
	goto dy
dz:
	ec = ea
	goto A
aK:
	m.StepsLeft = b - 1
	kN = Fn4516(m, n, 2)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		e = G
		f = ax
		g = o
		h = bx
		i = n
		j = p
		k = v
		l = 12
		goto a
	}
	ed = kN
	goto aL
aM:
	ee = 0
	y = n + 16
	ef = ee
	eg = ee
	goto aN
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if bz&8192 == 0 {
		goto dB
	}
	if uint32(int32(uint32(bz)>>15)&127) <= uint32(w) {
		bY = H
		c5 = bz
		goto r
	}
	ei = H + 12
dC:
	ej = *(*int32)(unsafe.Add(a, uint32(ei+z)))
	D = ej
	cF = base.B2i32(ej == 0)
	goto aQ
dB:
	kR = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if kR <= w {
		bY = H
		c5 = bz
		goto r
	}
	kS = *(*int32)(unsafe.Add(a, uint32(H+20)))
	ei = kS
	goto dC
aR:
	if cF != 0 {
		goto B
	}
	if D&3 != 0 {
		goto B
	}
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	kU = base.B2i32(ek&31 == 5)
	if ek&31 == 5 {
		bD = D
		cP = kU
		goto a5
	}
B:
	kV = *(*int32)(unsafe.Add(a, _consts[40]))
	ay = kV
	goto aS
aT:
	el = kW
	goto aU
aV:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(d == 13) != 0 {
		goto dD
	}
	cG = ay
dE:
	k0 = m.G1
	if k0 == 0 {
		goto dF
	}
dG:
	az = cG
	goto aW
dD:
	m.StepsLeft = b - 1
	kY = Fn9860(m, 16857283, 7)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		e = D
		f = y
		g = ay
		h = w
		i = n
		j = z
		k = v
		l = 13
		goto a
	}
	cG = kY
	goto dE
dF:
	*(*int32)(unsafe.Add(a, _consts[40])) = cG
	goto dG
aX:
	cH = 0
	k2 = m.G1
	if k2 == 2 {
		goto dH
	}
	bA = D
	cI = az
	cJ = cH
	cK = cH
	cL = D
dI:
	lc = m.G1
	ld = m.G1
	if ld == 2 {
		goto dJ
	}
	em = cH
dK:
	if base.B2i32(lc == 0)|base.B2i32(em == 0) != 0 {
		goto dL
	}
	eo = bA
dM:
	lm = m.G1
	if lm == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	lw = m.G1
	if lw == 1 {
		e = D
		f = y
		g = az
		h = w
		i = n
		j = z
		k = v
		l = 14
		goto a
	}
	cM = ep
	goto aY
dH:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 20
	k6 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	k8 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	la = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	bA = k7
	cI = k8
	cJ = k9
	cK = la
	cL = lb
	goto dI
dO:
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = en
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 4
	ls = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = cL
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 20
	ep = 0
	goto C
dJ:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	em = lj
	goto dK
dL:
	en = 0
	m.StepsLeft = b - 1
	lk = Fn10752(m, bA, cI, cJ, cK, cL, en)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		goto dO
	}
	eo = lk
	goto dM
dN:
	ep = eo
	goto C
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cM
	bB = c + 12
	goto a0
a1:
	cN = 0
	lz = m.G1
	if lz == 2 {
		goto dP
	}
	bC = bB
	er = cN
dQ:
	lG = m.G1
	if lG == 2 {
		goto dR
	}
	es = cN
dS:
	lN = m.G1
	if lN == 0 {
		goto dT
	}
	N = er
	eu = cN
dU:
	lO = m.G1
	if lO == 0 {
		goto dV
	}
dW:
	lQ = m.G1
	ev = 0
	if base.B2i32(lQ == ev)|base.B2i32(es == ev) != 0 {
		goto dX
	}
	cO = N
dY:
	lT = m.G1
	if lT == 0 {
		goto dZ
	}
d0:
	ew = cO
d1:
	lU = m.G1
	if lU == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	l5 = m.G1
	if l5 == 1 {
		e = bB
		f = y
		g = az
		h = w
		i = n
		j = z
		k = v
		l = 15
		goto a
	}
	ez = ey
	goto a2
dP:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 8
	lD = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(eq)))
	lF = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	bC = lE
	er = lF
	goto dQ
d3:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = 0
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l1 = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bC
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = N
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + 8
	ey = 0
	goto D
dR:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	es = lM
	goto dS
dT:
	et = *(*int32)(unsafe.Add(a, uint32(bC)))
	N = et
	eu = base.B2i32(et == 0)
	goto dU
dV:
	if eu != 0 {
		goto E
	}
	if N&3 != 0 {
		goto E
	}
	lP = *(*int32)(unsafe.Add(a, uint32(N)))
	if lP&31 == 5 {
		ew = N
		goto d1
	}
E:
	goto dW
dX:
	m.StepsLeft = b - 1
	lR = Fn7537(m, N, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		goto d3
	}
	cO = lR
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO
	goto d0
d2:
	ey = ew
	goto D
a3:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eA = l7
	goto a4
a6:
	bE = 0
	l9 = m.G1
	if l9 == 2 {
		goto d4
	}
	s = bD
	eB = bE
	eC = bE
	aC = bE
d5:
	mi = m.G1
	if mi == 2 {
		goto d6
	}
	V = bE
d7:
	mp = m.G1
	if mp == 0 {
		goto d8
	}
	bG = eB
	cQ = eC
d9:
	mr = m.G1
	if bG != 0 {
		goto ea
	}
	eF = 1
eb:
	cR = 0
	ms = m.G1
	if base.B2i32(ms == cR)|base.B2i32(V == cR) != 0 {
		goto ec
	}
	eG = cR
ed:
	if eG != 0 {
		goto ee
	}
	B = cQ
ef:
	mv = m.G1
	if mv != 0 {
		goto eg
	}
	bH = base.B2i32(B&-3 == 0)
eh:
	mw = m.G1
	if mw == 0 {
		goto ei
	}
	aD = bH
	cS = aC
ej:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(V == 1) != 0 {
		goto ek
	}
	aE = cS
el:
	mA = m.G1
	if mA == 0 {
		goto em
	}
	bJ = aD
	bK = B
en:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(V == 2) != 0 {
		goto eo
	}
	eK = s
ep:
	O = eK
	W = bJ
	X = bK
	Y = aE
j:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(V == 3) != 0 {
		goto eq
	}
	bL = O
er:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(V == 4) != 0 {
		goto es
	}
	eL = bL
et:
	mM = m.G1
	if mM == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	mW = m.G1
	if mW == 1 {
		e = bD
		f = y
		g = cP
		h = w
		i = n
		j = z
		k = v
		l = 16
		goto a
	}
	Z = eM
	goto a7
d4:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 16
	md = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(md)))
	me = *(*int32)(unsafe.Add(a, uint32(bF)))
	mf = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	mg = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	s = me
	eB = mh
	eC = mg
	aC = mf
	goto d5
d:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = aJ
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aF
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aI
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 16
	eM = 0
	goto F
d6:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 4
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	V = mo
	goto d7
d8:
	mq = *(*int32)(unsafe.Add(a, uint32(s)))
	eD = 127
	eE = int32(uint32(mq)>>22) & eD
	bG = base.B2i32(eE != eD)
	cQ = eE
	goto d9
ea:
	eF = mr
	goto eb
ec:
	eG = eF
	goto ed
ee:
	m.StepsLeft = b - 1
	mt = Fn4484(m, s)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		aF = s
		aG = bG
		aH = cQ
		aI = aC
		aJ = 0
		goto d
	}
	B = mt
	goto ef
eg:
	bH = bG
	goto eh
ei:
	if bH != 0 {
		O = s
		W = bH
		X = B
		Y = aC
		goto j
	}
	m.StepsLeft = b - 1
	bI = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	if bI == B {
		O = s
		W = bI
		X = B
		Y = aC
		goto j
	}
	m.StepsLeft = b - 1
	eH = Fn4546(m)
	a = m.M
	b = m.StepsLeft
	eI = base.B2i32(eH == 0)
	if eH == 0 {
		O = s
		W = bI
		X = B
		Y = eI
		goto j
	}
	aD = bI
	cS = eI
	goto ej
ek:
	m.StepsLeft = b - 1
	my = Fn9409(m, s)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	mz = m.G1
	if mz == eJ {
		aF = s
		aG = aD
		aH = B
		aI = cS
		aJ = eJ
		goto d
	}
	aE = my
	goto el
em:
	if aE != 0 {
		O = s
		W = aD
		X = B
		Y = aE
		goto j
	}
	m.StepsLeft = b - 1
	mB = Fn4491(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mC = Fn4491(m, aD)
	a = m.M
	b = m.StepsLeft
	bJ = mC
	bK = mB
	goto en
eo:
	m.StepsLeft = b - 1
	mE = Fn9434(m, s, bK, bJ)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		aF = s
		aG = bJ
		aH = bK
		aI = aE
		aJ = 2
		goto d
	}
	eK = mE
	goto ep
eq:
	m.StepsLeft = b - 1
	mH = Fn5318(m, O)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		aF = O
		aG = W
		aH = X
		aI = Y
		aJ = 3
		goto d
	}
	bL = mH
	goto er
es:
	m.StepsLeft = b - 1
	mK = Fn9441(m, bL)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		aF = bL
		aG = W
		aH = X
		aI = Y
		aJ = 4
		goto d
	}
	eL = mK
	goto et
eu:
	eM = eL
	goto F
a8:
	mY = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	bN = base.B2i32(mY == 0)
	goto a9
ba:
	if bN != 0 {
		e3 = Z
		cW = bN
		goto bl
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = m0
	goto bb
bc:
	eN = 0
	m2 = m.G1
	if m2 == 2 {
		goto ev
	}
	aL = bO
	C = Z
	P = n
	cT = v
	eO = eN
ew:
	nc = m.G1
	if nc == 2 {
		goto ex
	}
	aa = eN
ey:
	nj = m.G1
	if nj == 0 {
		goto ez
	}
	bP = eO
eA:
	nm = m.G1
	if nm|cT == 0 {
		goto eB
	}
	cU = cT
eC:
	nn = m.G1
	eT = 0
	if base.B2i32(nn == eT)|base.B2i32(aa == eT) != 0 {
		goto eD
	}
	eU = aL
eE:
	nq = m.G1
	if nq == 0 {
		goto o
	}
	ab = eU
	eV = cU
eF:
	nr = m.G1
	if nr == 0 {
		goto eG
	}
	ac = eV
eH:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(aa == 1) != 0 {
		goto eI
	}
eJ:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(aa == 2) != 0 {
		goto eK
	}
	bQ = C
eL:
	ny = m.G1
	nz = m.G1
	if nz != 0 {
		goto eM
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bP-1))))
	eX = base.B2i32(nA == 47)
eN:
	if eX != 0 {
		goto eO
	}
	eY = 1
eP:
	if eY != 0 {
		goto eQ
	}
eR:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(aa == 4) != 0 {
		goto eS
	}
o:
	nQ = m.G1
	if nQ == 1 {
		e = Z
		f = y
		g = bO
		h = w
		i = n
		j = z
		k = v
		l = 17
		goto a
	}
	goto bd
ev:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 20
	m6 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(m6)))
	m7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	m8 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	m9 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	na = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	nb = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = m7
	C = nb
	P = m8
	cT = m9
	eO = na
	goto ew
e:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = aP
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = bP
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 20
	goto o
ex:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 4
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	aa = ni
	goto ey
ez:
	eP = C + 16
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if nk&32 != 0 {
		goto eT
	}
	eQ = eP
eU:
	bP = eQ
	goto eA
eT:
	nl = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = nl
	goto eU
eB:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	eS = base.B2i32(eR != 126)
	if eR != 126 {
		ab = aL
		eV = eS
		goto eF
	}
	cU = eS
	goto eC
eD:
	cV = 0
	m.StepsLeft = b - 1
	no = Fn5338(m, aL, C, cV, cV, P)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		aM = aL
		aN = C
		aO = cU
		aP = cV
		goto e
	}
	eU = no
	goto eE
eG:
	ns = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ac = ns
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn9429(m, P, 0)
	a = m.M
	b = m.StepsLeft
	eW = 1
	nu = m.G1
	if nu == eW {
		aM = ab
		aN = C
		aO = ac
		aP = eW
		goto e
	}
	goto eJ
eK:
	m.StepsLeft = b - 1
	nw = Fn9523(m, P, C)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		aM = ab
		aN = C
		aO = ac
		aP = 2
		goto e
	}
	bQ = nw
	goto eL
eM:
	eX = bQ
	goto eN
eO:
	eY = ny
	goto eP
eQ:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(aa == 3) != 0 {
		goto eV
	}
eW:
	goto eR
eV:
	eZ = 1
	m.StepsLeft = b - 1
	nC = Fn9433(m, P, 16953678, eZ)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == eZ {
		aM = ab
		aN = bQ
		aO = ac
		aP = 3
		goto e
	}
	goto eW
eS:
	m.StepsLeft = b - 1
	nF = Fn9523(m, P, ab)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		aM = ab
		aN = bQ
		aO = ac
		aP = 4
		goto e
	}
	goto o
be:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	nS = base.B2i32(e0&32 == 0)
	if e0&32 == 0 {
		goto eX
	}
	nT = *(*int32)(unsafe.Add(a, uint32(y)))
	e1 = nT
eY:
	bR = e1
	bS = nS
	goto bf
eX:
	e1 = y
	goto eY
bg:
	m.StepsLeft = b - 1
	nV = Fn5356(m, bR)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		e = bR
		f = y
		g = bS
		h = w
		i = n
		j = z
		k = v
		l = 18
		goto a
	}
	bT = nV
	goto bh
bi:
	e2 = nX
	goto bj
bm:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = nZ
	eh = cW
	w = w + 1
	z = z + 4
	goto aO
bn:
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = n1
	goto bo
bp:
	e5 = 0
	n3 = m.G1
	if n3 == 2 {
		goto eZ
	}
	x = n
	Q = bU
	cZ = e5
e0:
	ob = m.G1
	if ob == 2 {
		goto e1
	}
	ad = e5
e2:
	oi = m.G1
	e6 = 0
	if base.B2i32(oi == e6)|base.B2i32(ad == e6) != 0 {
		goto e3
	}
	c0 = cZ
e4:
	ol = m.G1
	if ol|c0&-3 == 0 {
		goto e5
	}
	bV = c0
e6:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(ad == 1) != 0 {
		goto e7
	}
	e8 = bV
e8:
	oq = m.G1
	if oq == 0 {
		goto e9
	}
	bW = e8
fa:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(ad == 2) != 0 {
		goto fb
	}
	e9 = bW
fc:
	ov = m.G1
	if ov == 0 {
		goto fd
	}
	aR = Q
	bX = e9
fe:
	ow = m.G1
	if ow == 0 {
		goto ff
	}
fg:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(ad == 3) != 0 {
		goto fh
	}
p:
	oz = m.G1
	if oz != 0 {
		goto fi
	}
	c2 = base.B2i32(x == 0)
fj:
	oA = m.G1
	if oA == 0 {
		goto fk
	}
fl:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(ad == 4) != 0 {
		goto fm
	}
k:
	oE = m.G1
	if oE == 0 {
		goto fn
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oO = m.G1
	if oO == 1 {
		e = bU
		f = y
		g = cX
		h = w
		i = n
		j = z
		k = v
		l = 19
		goto a
	}
	c4 = fa
	goto bq
eZ:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 12
	n7 = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(n7)))
	n8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	n9 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	oa = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	x = n8
	Q = oa
	cZ = n9
	goto e0
f:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = aU
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = x
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = aT
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 12
	fa = 0
	goto G
e1:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 4
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	ad = oh
	goto e2
e3:
	m.StepsLeft = b - 1
	oj = Fn4484(m, Q)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		aS = Q
		aT = cZ
		aU = 0
		goto f
	}
	c0 = oj
	goto e4
e5:
	m.StepsLeft = b - 1
	om = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	bV = om
	goto e6
e7:
	m.StepsLeft = b - 1
	oo = Fn4516(m, x, bV)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	op = m.G1
	if op == e7 {
		aS = Q
		aT = bV
		aU = e7
		goto f
	}
	e8 = oo
	goto e8
e9:
	or = *(*int32)(unsafe.Add(a, uint32(x+12)))
	bW = or
	goto fa
fb:
	m.StepsLeft = b - 1
	ot = Fn9391(m, x, bW)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		aS = Q
		aT = bW
		aU = 2
		goto f
	}
	e9 = ot
	goto fc
fd:
	m.StepsLeft = b - 1
	c1 = Fn7494(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x+4))) = c1
	aR = c1
	bX = base.B2i32(c1 == 0)
	goto fe
ff:
	if bX != 0 {
		goto p
	}
	if aR&3 != 0 {
		goto p
	}
	goto fg
fh:
	m.StepsLeft = b - 1
	Fn5526(m, x, aR)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		aS = aR
		aT = bX
		aU = 3
		goto f
	}
	goto p
fi:
	c2 = aR
	goto fj
fk:
	if c2 != 0 {
		goto k
	}
	if x&3 != 0 {
		goto k
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if oB&8 != 0 {
		goto k
	}
	goto fl
fm:
	m.StepsLeft = b - 1
	Fn10463(m, x)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		aS = c2
		aT = bX
		aU = 4
		goto f
	}
	goto k
fn:
	fa = x
	goto G
br:
	m.StepsLeft = b - 1
	oR = Fn9391(m, n, 0)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		e = bY
		f = y
		g = c5
		h = w
		i = n
		j = z
		k = v
		l = 20
		goto a
	}
	fb = oR
	goto bs
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	oU = *(*int32)(unsafe.Add(a, uint32(c)))
	fd = oU
	goto bv
bx:
	ff = fe
	goto by
bz:
	m.G0 = c + 16
	m.StepsLeft = b
	return bZ
}
func Fn5549(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, gf, gg, gh, gi, gj, k, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var cG, cH, cI, cJ, cK, y, l, as, z, gu, gv, gw, gx, gy, gz, gA int32
	var h, gB, gC, at, a8, cL, a9, cM, gD, au, gE, av, gF, gG, cN, gH int32
	var gI, gJ, gK, cO, gL, cP, gM, R, cQ, gN, ba, gO, cR, bb, aw, bc int32
	var c, i, gP, cS, cT, gQ, bd, ax, ay, gR, cU, az, be, gS, cV, bf int32
	var gT, gU, gV, gW, gX, aA, gY, gZ, g0, g1, bg, bh, aB, cW, g2, g3 int32
	var g4, g5, g6, g7, g8, cX, g9, ha, S, bi, bj, hb, cY, bk, hc, hd int32
	var cZ, he, hf, hg, hh, hi, hj, hk, aC, hl, hm, hn, c0, ho, c1, hp int32
	var bl, bm, c2, c3, c4, c5, hq, c6, c7, hr, c8, hs, c9, T, U, J int32
	var da, ht, bn, db, aD, hu, dc, hv, hw, hx, V, hy, dd, bo, hz, bp int32
	var aE, hA, de, hB, hC, hD, df, dg, hE, dh, di, bq, aF, dj, dk, hF int32
	var hG, hH, br, bs, dl, hI, dm, hJ, hK, dn, hL, do, bt, dp, bu, dq int32
	var hM, hN, dr, bv, ds, bw, dt, hO, hP, du, bx, dv, by, dw, hQ, hR int32
	var dx, bz, dy, bA, dz, hS, hT, dA, bB, dB, bC, dC, hU, hV, dD, bD int32
	var dE, W, dF, dG, hW, hX, dH, bE, dI, X, dJ, dK, hY, hZ, dL, bF int32
	var dM, Y, dN, dO, h0, h1, dP, bG, dQ, Z, dR, dS, h2, h3, dT, bH int32
	var dU, aa, dV, dW, h4, h5, dX, dY, h6, h7, dZ, h8, h9, d0, ia, ib int32
	var aG, aH, d1, d2, d3, d4, ic, bI, id, d5, d6, d7, d8, ie, bJ, d9 int32
	var ig, ea, ih, bK, eb, aI, aJ, K, ii, aK, ij, bL, ik, il, im, in int32
	var io, ec, ip, iq, ed, ee, ir, is, it, iu, iv, iw, ix, bM, iy, iz int32
	var bN, aL, A, iA, ef, iB, iC, bO, iD, bP, iE, bQ, iF, eg, iG, iH int32
	var eh, ei, iI, iJ, iK, iL, iM, iN, ej, iO, iP, iQ, iR, iS, iT, ek int32
	var el, em, en, eo, iU, ep, eq, L, aM, N, iV, iW, iX, aN, iY, er int32
	var iZ, aO, i0, i1, i2, i3, i4, aP, i5, i6, i7, i8, ab, es, et, eu int32
	var i9, ja, jb, jc, jd, je, jf, ev, jg, jh, ac, bR, ji, jj, ew, jk int32
	var e, bS, bT, jl, aQ, bU, jm, ex, jn, jo, bV, bW, jp, ey, ez, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, aR, jz, jA, jB, jC, jD, bX, aS int32
	var eA, eB, eC, eD, F, bY, eE, bZ, O, B, b0, jE, eF, jF, b1, b2 int32
	var jG, eG, eH, b3, G, aT, D, jH, eI, d, eJ, H, jI, jJ, ad, jK int32
	var jL, I, jM, eK, jN, n, jO, jP, b4, eL, b5, jQ, jR, b6, eM, b7 int32
	var jS, jT, b8, eN, b9, aU, jU, jV, aV, eO, eP, P, eQ, jW, eR, jX int32
	var eS, eT, eU, eV, ca, cb, aW, ae, jY, jZ, j0, j1, j2, aX, j3, eW int32
	var eX, g, f, j4, aY, eY, eZ, e0, j5, j6, e1, aZ, a0, af, j7, e2 int32
	var cc, j8, cd, ce, cf, cg, ch, ci, cj, j9, e3, ka, kb, kc, kd, ke int32
	var e4, kf, kg, ck, a1, kh, ki, kj, kk, kl, km, kn, e5, ko, kp, e6 int32
	var kq, e7, kr, ks, kt, ku, kv, kw, kx, ky, e8, kz, kA, kB, kC, kD int32
	var a2, e9, fa, fb, fc, fd, fe, kE, kF, ff, fg, kG, fh, fi, cl, a3 int32
	var fj, fk, kH, kI, kJ, cm, cn, fl, kK, fm, kL, kM, fn, kN, fo, co int32
	var fp, cp, fq, kO, kP, fr, cq, fs, cr, ft, kQ, kR, fu, cs, fv, ct int32
	var fw, kS, kT, fx, cu, fy, cv, fz, kU, kV, fA, cw, fB, cx, fC, kW int32
	var kX, fD, cy, fE, ag, fF, fG, kY, kZ, fH, cz, fI, ah, fJ, fK, k0 int32
	var k1, fL, cA, fM, ai, fN, fO, k2, k3, fP, cB, fQ, aj, fR, fS, k4 int32
	var k5, fT, cC, fU, ak, fV, fW, k6, k7, fX, fY, k8, k9, la, lb, al int32
	var a4, am, an, ao, ap, aq, lc, a5, ld, le, lf, fZ, lg, f0, a6, a7 int32
	var lh, f1, li, lj, lk, ll, lm, f2, cD, ln, cE, lo, f3, f4, lp, o int32
	var p, q, r, s, t, u, v, lq, lr, ls, lt, lu, lv, w, lw, lx int32
	var ly int32
	var lz, E, lA, lB, f5, lC, f6, lD, f7, f8, f9, ga, gb, Q, lE, cF int64
	var gc, C, gd, ge, ar, x int64
	j = 0
	gf = m.G1
	if gf == 2 {
		goto v
	}
	cG = j
	cH = j
	cI = j
	cJ = j
	cK = j
	y = j
	l = j
	as = j
	E = 0
	z = j
w:
	gu = m.G1
	if gu == 2 {
		goto x
	}
	h = j
y:
	gB = m.G1
	if gB == 0 {
		goto z
	}
	bb = cG
	aw = cH
	bc = cI
	c = cJ
	i = cK
A:
	gP = m.G1
	if gP == 0 {
		goto B
	}
	bd = bb
	ax = aw
	ay = bc
C:
	gR = m.G1
	if ay != 0 {
		goto D
	}
	cU = 1
E:
	if cU != 0 {
		goto F
	}
	c4 = bd
	c5 = ay
G:
	hq = m.G1
	if hq == 0 {
		goto H
	}
	c9 = c4
	T = ax
	U = as
I:
	J = c9
	da = c5
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = m.G1
	if ht == 0 {
		goto K
	}
	aD = da
L:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(h == 1) != 0 {
		goto M
	}
N:
	hw = m.G1
	if hw == 0 {
		goto O
	}
	V = aD
P:
	hy = m.G1
	if hy == 0 {
		goto Q
	}
	bp = J
	aE = T
R:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 2) != 0 {
		goto S
	}
T:
	hC = m.G1
	if hC == 0 {
		goto U
	}
	aI = bp
	aJ = aE
	K = U
V:
	ii = m.G1
	if ii == 0 {
		goto W
	}
	aK = aJ
X:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
	Q = E
Z:
	iS = m.G1
	if iS == 0 {
		goto aa
	}
	el = aK
	em = V
ab:
	en = el
	eo = em
	C = Q
ac:
	iU = m.G1
	if iU == 0 {
		goto ad
	}
	L = aI
	aM = en
	N = eo
ae:
	iV = m.G1
	if iV == 0 {
		goto af
	}
	aN = aM
ag:
	iY = m.G1
	if aN != 0 {
		goto ah
	}
	er = 1
ai:
	if er != 0 {
		goto aj
	}
ak:
	jD = m.G1
	if jD == 0 {
		goto al
	}
	eB = aN
	eC = y
	eD = l
	F = z
am:
	bY = L
	eE = eB
	bZ = N
	O = eC
	B = eD
	b0 = K
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = m.G1
	if jE == 0 {
		goto ao
	}
	b3 = bY
	G = eE
	aT = bZ
	D = b0
ap:
	jH = m.G1
	if aT != 0 {
		goto aq
	}
	eI = 1
ar:
	if eI != 0 {
		goto as
	}
	aZ = b3
	a0 = aT
	af = O
at:
	j7 = m.G1
	if j7 == 0 {
		goto au
	}
	cc = B
av:
	j8 = m.G1
	if j8 == 0 {
		al = aZ
		a4 = G
		am = a0
		an = af
		ao = cc
		ap = D
		ar = C
		aq = F
		goto e
	}
	cd = aZ
	ce = G
	cf = a0
	cg = af
	ch = cc
	ci = D
	cj = F
aw:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(h == 7) != 0 {
		goto ax
	}
ay:
	kD = m.G1
	if kD == 0 {
		goto az
	}
	a2 = cd
	e9 = ce
	fa = cf
	fb = cg
	fc = ch
	fd = ci
	ge = C
	fe = cj
aA:
	kE = m.G1
	if kE == 0 {
		goto aB
	}
	al = a2
	a4 = e9
	am = fa
	an = fb
	ao = fc
	ap = fd
	ar = ge
	aq = fe
e:
	lc = m.G1
	if lc != 0 {
		goto aC
	}
	a5 = i + 4
aD:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
aF:
	lf = m.G1
	if lf == 0 {
		goto aG
	}
	f0 = al
	a6 = a5
aH:
	a7 = f0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = m.G1
	if lh == 0 {
		goto aJ
	}
aK:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(h == 9) != 0 {
		goto aL
	}
aM:
	lk = m.G1
	if lk == 0 {
		goto aN
	}
aO:
	lm = m.G1
	if lm == 0 {
		goto aP
	}
i:
	lp = m.G1
	if lp == 0 {
		goto aQ
	}
aR:
	m.StepsLeft = b
	return
v:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 44
	gj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	gl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	gr = *(*int32)(unsafe.Add(a, uint32(k)+28))
	gs = *(*int32)(unsafe.Add(a, uint32(k)+40))
	lz = *(*int64)(unsafe.Add(a, uint32(k)+32))
	gt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cG = gk
	cH = gt
	cI = gl
	cJ = gm
	cK = gn
	y = gp
	l = gq
	as = gr
	E = lz
	z = gs
	goto w
b:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = v
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = u
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 44
	m.StepsLeft = b
	return
x:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	h = gA
	goto y
z:
	gC = m.G0
	at = gC - 16
	m.G0 = at
	a8 = 0
	cL = *(*int32)(unsafe.Add(a, _consts[37]))
	if cL == a8 {
		goto aS
	}
	au = cL
aT:
	if au != 0 {
		goto aU
	}
aV:
	av = au
j:
	gF = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if gF == 1 {
		goto aW
	}
aX:
	if av == 0 {
		goto aY
	}
	cO = av + 328
aZ:
	gL = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = gL
a0:
	R = cP
a1:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = R
	cQ = R + 476
	gN = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 1
	ba = R + 16
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	cR = gO | 32
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(cR)
	bb = ba
	aw = gN
	bc = cR
	c = R
	i = at
	goto A
a2:
	gM = *(*int32)(unsafe.Add(a, uint32(au+328)))
	R = gM
	goto a1
aS:
	a9 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a9
	if a9 == 0 {
		av = a8
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	if cM == 0 {
		av = a8
		goto j
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cM+12)))
	au = gD
	goto aT
aU:
	gE = *(*int32)(unsafe.Add(a, _consts[38]))
	if gE == 0 {
		goto a2
	}
	goto aV
aW:
	gG = *(*int32)(unsafe.Add(a, _consts[35]))
	cN = gG + 616
	gH = *(*int32)(unsafe.Add(a, uint32(cN)))
	if gH != 0 {
		cO = cN
		goto aZ
	}
	goto aX
aY:
	gI = *(*int32)(unsafe.Add(a, _consts[35]))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI+32)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ+328)))
	cP = gK
	goto a0
B:
	if aw != 0 {
		a2 = bb
		e9 = aw
		fa = bc
		fb = y
		fc = l
		fd = as
		ge = E
		fe = z
		goto aA
	}
	cS = c + 556
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	gQ = *(*int32)(unsafe.Add(a, uint32(cT+12)))
	bd = cT
	ax = cS
	ay = base.B2i32(gQ == 0)
	goto C
D:
	cU = gR
	goto E
F:
	az = bd
	be = ay
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = m.G1
	cV = 0
	if base.B2i32(gS == cV)|base.B2i32(h == cV) != 0 {
		goto a4
	}
	c1 = az
a5:
	hp = m.G1
	if hp == 0 {
		goto a6
	}
	c2 = c1
	c3 = be
a7:
	c4 = c2
	c5 = c3
	goto G
a4:
	bf = 0
	gT = m.G1
	if gT == 2 {
		goto a8
	}
	bg = az
	bh = 2730
	aB = bf
	cW = bf
a9:
	g2 = m.G1
	if g2 == 2 {
		goto ba
	}
	cX = bf
bb:
	g9 = m.G1
	if g9 == 0 {
		goto bc
	}
	bi = bh
	bj = cW
bd:
	hb = m.G1
	cY = 0
	if base.B2i32(hb == cY)|base.B2i32(cX == cY) != 0 {
		goto be
	}
	cZ = aB
bf:
	he = m.G1
	if he == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ho = m.G1
	if ho == 1 {
		o = az
		p = ax
		q = be
		r = y
		s = l
		t = as
		x = E
		u = z
		v = 0
		goto b
	}
	c1 = c0
	goto a5
a8:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 16
	gX = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(aA)))
	gZ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	bg = gY
	bh = gZ
	aB = g0
	cW = g1
	goto a9
bh:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bk
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bj
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	c0 = 0
	goto k
ba:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	cX = g8
	goto bb
bc:
	ha = m.G0
	S = ha - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bh
	bi = S + 8
	bj = S
	goto bd
be:
	bk = 0
	m.StepsLeft = b - 1
	hc = Fn9318(m, bg, 4364, bk, bi, bk)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto bh
	}
	cZ = hc
	goto bf
bg:
	m.G0 = bj + 16
	c0 = cZ
	goto k
a6:
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	if bm != 0 {
		az = bl
		be = bm
		goto a3
	}
	c2 = bl
	c3 = bm
	goto a7
H:
	c6 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c6
	c7 = c6 + 20
	hr = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = hr | 2
	c8 = c + 552
	hs = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = hs
	T = c8
	U = 0
	goto I
K:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = bn
	db = base.B2i32(J == bn)
	if J == bn {
		V = db
		goto P
	}
	aD = db
	goto L
M:
	m.StepsLeft = b - 1
	Fn5551(m, c, J)
	a = m.M
	b = m.StepsLeft
	dc = 1
	hv = m.G1
	if hv == dc {
		o = J
		p = T
		q = aD
		r = y
		s = l
		t = U
		x = E
		u = z
		v = dc
		goto b
	}
	goto N
O:
	hx = *(*int32)(unsafe.Add(a, uint32(T)))
	J = hx
	da = aD
	goto J
Q:
	dd = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dd
	bo = dd + 20
	hz = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = hz & -3
	bp = bo
	aE = i + 8
	goto R
S:
	de = 1
	m.StepsLeft = b - 1
	Fn5552(m, aE, de)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == de {
		o = bp
		p = aE
		q = V
		r = y
		s = l
		t = U
		x = E
		u = z
		v = 2
		goto b
	}
	goto T
U:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	if hD == 1 {
		goto bi
	}
bj:
	dn = c + 1340
	hL = *(*int32)(unsafe.Add(a, uint32(dn)))
	if hL == 0 {
		goto l
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(c+88))) = do
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	bt = c + 80
	dp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dp != bt {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(c+176))) = 0
	bv = c + 168
	ds = *(*int32)(unsafe.Add(a, uint32(bv)))
	if ds != bv {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(c+264))) = 0
	bx = c + 256
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dv != bx {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(c+352))) = 0
	bz = c + 344
	dy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if dy != bz {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(c+440))) = 0
	bB = c + 432
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dB == bB {
		goto l
	}
	bC = dB
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = bC - 24
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	hV = hU & 254
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(hV)
	dD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dD != bB {
		bC = dD
		goto bs
	}
l:
	bD = c + 80
	dE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dE != bD {
		goto bt
	}
bu:
	bE = c + 168
	dI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dI != bE {
		goto bv
	}
bw:
	bF = c + 256
	dM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dM != bF {
		goto bx
	}
by:
	bG = c + 344
	dQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dQ != bG {
		goto bz
	}
bA:
	bH = c + 432
	dU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dU != bH {
		goto bB
	}
bC:
	dY = c + 16
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(dY))))
	h7 = h6 & 65532
	*(*uint16)(unsafe.Add(a, uint32(dY))) = uint16(h7)
	dZ = c + 16
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	h9 = h8 | 8
	*(*uint16)(unsafe.Add(a, uint32(dZ))) = uint16(h9)
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d0
	ia = *(*int32)(unsafe.Add(a, _consts[37]))
	if ia == d0 {
		goto bD
	}
	bK = U
bE:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bK
	eb = c + 672
	lA = *(*int64)(unsafe.Add(a, uint32(eb)))
	aI = eb
	aJ = base.B2i32(lA == 0)
	K = bK
	goto V
bi:
	df = c + 480
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	if dg != 0 {
		goto bF
	}
bG:
	dl = *(*int32)(unsafe.Add(a, uint32(c+1328)))
	if dl != 0 {
		goto bH
	}
bI:
	hI = 0
	*(*uint8)(unsafe.Add(a, uint32(c+1400))) = uint8(hI)
	dm = c + 16
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(dm))))
	hK = hJ & 65532
	*(*uint16)(unsafe.Add(a, uint32(dm))) = uint16(hK)
	goto bj
bF:
	hE = *(*int32)(unsafe.Add(a, uint32(c+488)))
	dh = c + 484
	di = c + 496
	bq = hE
	aF = dg
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == 1 {
		goto bK
	}
	br = aF
	bs = bq - 1
bL:
	if br != 0 {
		bq = bs
		aF = br
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c+488))) = bs
	goto bG
bK:
	dj = aF + 2000
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	hF = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = hF
	*(*int32)(unsafe.Add(a, uint32(dh))) = aF
	*(*int32)(unsafe.Add(a, uint32(df))) = dk
	hG = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = hG + 1
	hH = *(*int32)(unsafe.Add(a, uint32(c+492)))
	br = dk
	bs = hH
	goto bL
bH:
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	goto bI
bk:
	bu = dp
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = bu - 24
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	hN = hM & 254
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(hN)
	dr = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dr != bt {
		bu = dr
		goto bM
	}
	goto bl
bm:
	bw = ds
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = bw - 24
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	hP = hO & 254
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(hP)
	du = *(*int32)(unsafe.Add(a, uint32(bw)))
	if du != bv {
		bw = du
		goto bN
	}
	goto bn
bo:
	by = dv
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = by - 24
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	hR = hQ & 254
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(hR)
	dx = *(*int32)(unsafe.Add(a, uint32(by)))
	if dx != bx {
		by = dx
		goto bO
	}
	goto bp
bq:
	bA = dy
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = bA - 24
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	hT = hS & 254
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(hT)
	dA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dA != bz {
		bA = dA
		goto bP
	}
	goto br
bt:
	W = dE
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = 0
	base.MemoryFill(m, W+1800, dF, int32(256))
	base.MemoryFill(m, W+264, dF, int32(1024))
	dG = W - 24
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	hX = hW & 249
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(hX)
	dH = *(*int32)(unsafe.Add(a, uint32(W)))
	if dH != bD {
		W = dH
		goto bQ
	}
	goto bu
bv:
	X = dI
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = 0
	base.MemoryFill(m, X+1800, dJ, int32(256))
	base.MemoryFill(m, X+264, dJ, int32(1024))
	dK = X - 24
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	hZ = hY & 249
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(hZ)
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	if dL != bE {
		X = dL
		goto bR
	}
	goto bw
bx:
	Y = dM
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = 0
	base.MemoryFill(m, Y+1800, dN, int32(256))
	base.MemoryFill(m, Y+264, dN, int32(1024))
	dO = Y - 24
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	h1 = h0 & 249
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(h1)
	dP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dP != bF {
		Y = dP
		goto bS
	}
	goto by
bz:
	Z = dQ
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = 0
	base.MemoryFill(m, Z+1800, dR, int32(256))
	base.MemoryFill(m, Z+264, dR, int32(1024))
	dS = Z - 24
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	h3 = h2 & 249
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(h3)
	dT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dT != bG {
		Z = dT
		goto bT
	}
	goto bA
bB:
	aa = dU
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = 0
	base.MemoryFill(m, aa+1800, dV, int32(256))
	base.MemoryFill(m, aa+264, dV, int32(1024))
	dW = aa - 24
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	h5 = h4 & 249
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(h5)
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dX != bH {
		aa = dX
		goto bU
	}
	goto bC
bD:
	ib = m.G0
	aG = ib - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, _consts[35]))
	d1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if d1 != 0 {
		bI = d1
		goto m
	}
	m.StepsLeft = b - 1
	d2 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = d2
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(d2+28)))
	if d4 == d3 {
		bI = d3
		goto m
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d4+12)))
	bI = ic
m:
	id = *(*int32)(unsafe.Add(a, uint32(aH+44)))
	if bI != id {
		goto bV
	}
bW:
	d9 = aH + 48
	ig = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = ig + 1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ea
	m.G0 = aG + 16
	ih = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = ih
	goto bE
bV:
	d5 = *(*int32)(unsafe.Add(a, _consts[37]))
	if d5 != 0 {
		bJ = d5
		goto n
	}
	m.StepsLeft = b - 1
	d6 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = d6
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(d6+28)))
	if d8 == d7 {
		bJ = d7
		goto n
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d8+12)))
	bJ = ie
n:
	m.StepsLeft = b - 1
	Fn9947(m, aH+40)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH+44))) = bJ
	goto bW
W:
	if aJ != 0 {
		en = aJ
		eo = V
		C = E
		goto ac
	}
	aK = c + 680
	goto X
Y:
	bL = 0
	ik = m.G1
	if ik == 2 {
		goto bX
	}
	ed = bL
	ee = bL
bY:
	ir = m.G1
	if ir == 2 {
		goto bZ
	}
	bM = bL
b0:
	iy = m.G1
	if iy == 0 {
		goto b1
	}
	aL = ed
	A = ee
b2:
	iA = m.G1
	ef = 0
	if base.B2i32(iA == ef)|base.B2i32(bM == ef) != 0 {
		goto b3
	}
	bO = aL
b4:
	iD = m.G1
	if iD != 0 {
		goto b5
	}
	bP = base.B2i32(bO == 0)
b6:
	iE = m.G1
	if iE == 0 {
		goto b7
	}
	bQ = bP
b8:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(bM == 1) != 0 {
		goto b9
	}
o:
	iH = m.G1
	if iH == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iR = m.G1
	if iR == 1 {
		o = aI
		p = aK
		q = V
		r = y
		s = l
		t = K
		x = E
		u = z
		v = 3
		goto b
	}
	Q = gb
	goto Z
bX:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 8
	io = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(ec)))
	iq = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ed = iq
	ee = ip
	goto bY
q:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = ei
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = A
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = eh
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 8
	gb = 0
	goto p
bZ:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	bM = ix
	goto b0
b1:
	iz = m.G0
	bN = iz - 32
	m.G0 = bN
	aL = bN + 16
	A = bN
	goto b2
b3:
	m.StepsLeft = b - 1
	iB = Fn12331(m, 20056096, aL)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		eh = aL
		ei = 0
		goto q
	}
	bO = iB
	goto b4
b5:
	bP = bO
	goto b6
b7:
	if bP != 0 {
		goto o
	}
	bQ = A + 16
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn10219(m, bQ)
	a = m.M
	b = m.StepsLeft
	eg = 1
	iG = m.G1
	if iG == eg {
		eh = bQ
		ei = eg
		goto q
	}
	goto o
ca:
	lB = *(*int64)(unsafe.Add(a, uint32(A)+16))
	f5 = 0
	m.StepsLeft = b - 1
	Fn12614(m, A, lB, f5, 1000000000, f5)
	a = m.M
	b = m.StepsLeft
	lC = int64(*(*int32)(unsafe.Add(a, uint32(A)+24)))
	f6 = *(*int64)(unsafe.Add(a, uint32(A)))
	lD = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + 32
	f7 = lC + f6
	f8 = -1
	if uint64(f7) < uint64(f6) {
		goto cb
	}
	f9 = f7
cc:
	if lD != 0 {
		goto cd
	}
	ga = f9
ce:
	gb = ga
	goto p
cb:
	f9 = f8
	goto cc
cd:
	ga = f8
	goto ce
aa:
	*(*int64)(unsafe.Add(a, uint32(aK))) = Q
	lE = *(*int64)(unsafe.Add(a, uint32(aI)))
	cF = Q - lE
	iT = base.B2i32(uint64(Q) < uint64(cF))
	ek = c + 688
	if uint64(Q) < uint64(cF) {
		goto cf
	}
	gc = cF
cg:
	*(*int64)(unsafe.Add(a, uint32(ek))) = gc
	el = iT
	em = ek
	goto ab
cf:
	gc = 0
	goto cg
ad:
	ep = c + 16
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(ep))))
	L = ep
	aM = eq
	N = eq & 64
	goto ae
af:
	if N != 0 {
		cd = L
		ce = aM
		cf = N
		cg = y
		ch = l
		ci = K
		cj = z
		goto aw
	}
	iW = aM | 64
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(iW)
	iX = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	aN = base.B2i32(iX&8 == 0)
	goto ag
ah:
	er = iY
	goto ai
aj:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(h == 4) != 0 {
		goto ch
	}
ci:
	goto ak
ch:
	aO = 0
	i0 = m.G1
	if i0 == 2 {
		goto cj
	}
	ab = 134217728
	es = aO
	et = aO
	eu = aO
ck:
	i9 = m.G1
	if i9 == 2 {
		goto cl
	}
	ev = aO
cm:
	jg = m.G1
	if jg == 0 {
		goto cn
	}
	e = es
	bS = et
	bT = eu
co:
	jl = m.G1
	if jl == 0 {
		goto cp
	}
	bV = ab
	bW = bT
cq:
	jp = m.G1
	ey = 0
	if base.B2i32(jp == ey)|base.B2i32(ev == ey) != 0 {
		goto cr
	}
c:
	jr = m.G1
	if jr == 0 {
		goto cs
	}
r:
	jC = m.G1
	if jC == 1 {
		o = L
		p = aN
		q = N
		r = y
		s = l
		t = K
		x = C
		u = z
		v = 4
		goto b
	}
	goto ci
cj:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 16
	i4 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	i6 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	ab = i5
	es = i6
	et = i8
	eu = i7
	goto ck
ct:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = ez
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bV
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bS
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 16
	goto r
cl:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	ev = jf
	goto cm
cn:
	jh = m.G0
	ac = jh - 48
	m.G0 = ac
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bR
	ji = *(*int32)(unsafe.Add(a, _consts[37]))
	if ji == bR {
		goto cu
	}
	ew = bR
cv:
	jk = *(*int32)(unsafe.Add(a, _consts[43]))
	e = ac
	bS = ew
	bT = base.B2i32(jk&ab == 0)
	goto co
cu:
	m.StepsLeft = b - 1
	Fn11340(m, ac+4)
	a = m.M
	b = m.StepsLeft
	jj = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ew = jj
	goto cv
cp:
	if bT != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ
	bU = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if bU == 0 {
		goto c
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	ex = *(*int32)(unsafe.Add(a, uint32(jm+16)))
	jn = *(*int32)(unsafe.Add(a, uint32(ex+524)))
	if jn&ab == 0 {
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = gd
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = jo
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = gd
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	bV = e + 4
	bW = ex + 520
	goto cq
cr:
	ez = 0
	m.StepsLeft = b - 1
	Fn11358(m, bV, bW, ez)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto ct
	}
	goto c
cs:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bS
	js = *(*int32)(unsafe.Add(a, _consts[37]))
	if js == 0 {
		goto cw
	}
cx:
	m.G0 = e + 48
	goto r
cw:
	m.StepsLeft = b - 1
	Fn11341(m, e+4)
	a = m.M
	b = m.StepsLeft
	goto cx
al:
	bX = c + 524
	aS = *(*int32)(unsafe.Add(a, uint32(bX)))
	eA = base.B2i32(aS == 0)
	if aS == 0 {
		al = L
		a4 = eA
		am = N
		an = aS
		ao = l
		ap = K
		ar = C
		aq = bX
		goto e
	}
	eB = eA
	eC = aS
	eD = 0
	F = bX
	goto am
ao:
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	jF = base.B2i32(uint32(eF) <= uint32(B))
	if uint32(eF) <= uint32(B) {
		al = bY
		a4 = jF
		am = bZ
		an = O
		ao = B
		ap = b0
		ar = C
		aq = F
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O+B<<2+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(b1+18))))
	eG = int32(*(*int16)(unsafe.Add(a, uint32(b1+16))))
	eH = jG*eG + b2
	b3 = b2
	G = eG
	aT = base.B2i32(uint32(eH) <= uint32(b2))
	D = eH
	goto ap
aq:
	eI = jH
	goto ar
as:
	d = b3
	eJ = aT
	H = O
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = m.G1
	if jI == 0 {
		goto cz
	}
	ad = eJ
cA:
	jK = m.G1
	if jK == 0 {
		goto cB
	}
	aW = ad
	ae = H
cC:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(h == 5) != 0 {
		goto cD
	}
cE:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(h == 6) != 0 {
		goto cF
	}
	aX = aW
cG:
	j3 = m.G1
	if j3 == 0 {
		goto cH
	}
	eX = aX
cI:
	g = eX
	f = ae
a:
	j4 = m.G1
	if j4 == 0 {
		goto cJ
	}
	eZ = d
	e0 = g
cK:
	j5 = m.G1
	if j5 != 0 {
		goto cL
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(F)))
	e1 = j6
cM:
	aZ = eZ
	a0 = e0
	af = e1
	goto at
cz:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = jJ & 31
	goto cA
cB:
	switch ad {
	case 0:
		g = ad
		f = H
		goto a
	default:
	case 11, 20:
		ca = ad
		cb = H
		goto s
	case 12:
		goto cN
	}
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	eV = base.B2i32(eU == 0)
	if eU == 0 {
		g = eV
		f = H
		goto a
	}
	ca = eV
	cb = H
s:
	aW = ca
	ae = cb
	goto cC
cN:
	jL = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if jL != 0 {
		n = H
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	jM = base.B2i32(I == 0)
	if I == 0 {
		g = jM
		f = I
		goto a
	}
	if I&1 != 0 {
		n = I
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	jN = base.B2i32(eK == 0)
	if eK == 0 {
		g = jN
		f = I
		goto a
	}
	n = I
t:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	jO = *(*int32)(unsafe.Add(a, uint32(d)))
	if jO&31 != 12 {
		goto f
	}
	jP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b4 = jP & -2
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 == 19480624 {
		b5 = 6
		goto cP
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b4+52)))
	if eL != 0 {
		b4 = eL
		goto cO
	}
f:
	b5 = 0
cP:
	if b5 != 0 {
		g = b5
		f = n
		goto a
	}
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if jQ&31 != 12 {
		goto g
	}
	jR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b6 = jR & -2
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 == 19475808 {
		b7 = 6
		goto cR
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b6+52)))
	if eM != 0 {
		b6 = eM
		goto cQ
	}
g:
	b7 = 0
cR:
	if b7 != 0 {
		g = b7
		f = n
		goto a
	}
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)))
	if jS&31 != 12 {
		goto h
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b8 = jT & -2
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b8 == 19357236 {
		b9 = 6
		goto cT
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b8+52)))
	if eN != 0 {
		b8 = eN
		goto cS
	}
h:
	b9 = 0
cT:
	if b9 != 0 {
		g = b9
		f = n
		goto a
	}
	aU = 0
	if d == aU {
		P = aU
		goto d
	}
	if d&3 != 0 {
		P = aU
		goto d
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d)))
	if jU&31 != 12 {
		P = aU
		goto d
	}
	jV = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aV = jV & -2
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = base.B2i32(aV == 19466520)
	if aV == 19466520 {
		P = eO
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aV+52)))
	if eP != 0 {
		aV = eP
		goto cU
	}
	P = eO
d:
	if P != 0 {
		g = P
		f = n
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[45]))
	jW = base.B2i32(d == eQ)
	if d == eQ {
		g = jW
		f = n
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, _consts[46]))
	jX = base.B2i32(d == eR)
	if d == eR {
		g = jX
		f = n
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, _consts[47]))
	eT = base.B2i32(d == eS)
	if d == eS {
		g = eT
		f = n
		goto a
	}
	ca = eT
	cb = n
	goto s
cD:
	m.StepsLeft = b - 1
	Fn5555(m, d)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		o = d
		p = G
		q = aW
		r = ae
		s = B
		t = D
		x = C
		u = F
		v = 5
		goto b
	}
	goto cE
cF:
	m.StepsLeft = b - 1
	j1 = Fn5556(m, c, d)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		o = d
		p = G
		q = aW
		r = ae
		s = B
		t = D
		x = C
		u = F
		v = 6
		goto b
	}
	aX = j1
	goto cG
cH:
	eW = base.B2i32(aX == 0)
	if aX == 0 {
		g = eW
		f = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	eX = eW
	goto cI
cJ:
	aY = d + G
	eY = base.B2i32(uint32(aY) < uint32(D))
	if uint32(aY) < uint32(D) {
		d = aY
		eJ = eY
		H = f
		goto cy
	}
	eZ = aY
	e0 = eY
	goto cK
cL:
	e1 = f
	goto cM
au:
	e2 = B + 1
	if af != 0 {
		bY = aZ
		eE = G
		bZ = a0
		O = af
		B = e2
		b0 = D
		goto an
	}
	cc = e2
	goto av
ax:
	e3 = 0
	ka = m.G1
	if ka == 2 {
		goto cV
	}
	ck = 16953270
	a1 = e3
cW:
	kh = m.G1
	if kh == 2 {
		goto cX
	}
	e5 = e3
cY:
	ko = m.G1
	if ko == 0 {
		goto cZ
	}
c0:
	kq = m.G1
	e7 = 0
	if base.B2i32(kq == e7)|base.B2i32(e5 == e7) != 0 {
		goto c1
	}
c2:
	ks = m.G1
	if ks == 0 {
		goto c3
	}
c4:
	kC = m.G1
	if kC == 1 {
		o = cd
		p = ce
		q = cf
		r = cg
		s = ch
		t = ci
		x = C
		u = cj
		v = 7
		goto b
	}
	goto ay
cV:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 8
	ke = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = *(*int32)(unsafe.Add(a, uint32(e4)))
	kg = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	ck = kf
	a1 = kg
	goto cW
c5:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = 0
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ck
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = a1
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 8
	goto c4
cX:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 4
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	e5 = kn
	goto cY
cZ:
	kp = m.G0
	e6 = kp - 16
	m.G0 = e6
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = a1
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn4987(m, ck, a1)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		goto c5
	}
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	if kF == 1 {
		goto c6
	}
c7:
	fn = c + 1340
	kN = *(*int32)(unsafe.Add(a, uint32(fn)))
	if kN == 0 {
		goto u
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(c+88))) = fo
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	co = c + 80
	fp = *(*int32)(unsafe.Add(a, uint32(co)))
	if fp != co {
		goto c8
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(c+176))) = 0
	cq = c + 168
	fs = *(*int32)(unsafe.Add(a, uint32(cq)))
	if fs != cq {
		goto da
	}
db:
	*(*int32)(unsafe.Add(a, uint32(c+264))) = 0
	cs = c + 256
	fv = *(*int32)(unsafe.Add(a, uint32(cs)))
	if fv != cs {
		goto dc
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(c+352))) = 0
	cu = c + 344
	fy = *(*int32)(unsafe.Add(a, uint32(cu)))
	if fy != cu {
		goto de
	}
df:
	*(*int32)(unsafe.Add(a, uint32(c+440))) = 0
	cw = c + 432
	fB = *(*int32)(unsafe.Add(a, uint32(cw)))
	if fB == cw {
		goto u
	}
	cx = fB
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = cx - 24
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	kX = kW & 254
	*(*uint8)(unsafe.Add(a, uint32(fC))) = uint8(kX)
	fD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if fD != cw {
		cx = fD
		goto dg
	}
u:
	cy = c + 80
	fE = *(*int32)(unsafe.Add(a, uint32(cy)))
	if fE != cy {
		goto dh
	}
di:
	cz = c + 168
	fI = *(*int32)(unsafe.Add(a, uint32(cz)))
	if fI != cz {
		goto dj
	}
dk:
	cA = c + 256
	fM = *(*int32)(unsafe.Add(a, uint32(cA)))
	if fM != cA {
		goto dl
	}
dm:
	cB = c + 344
	fQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if fQ != cB {
		goto dn
	}
do:
	cC = c + 432
	fU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if fU != cC {
		goto dp
	}
dq:
	fY = c + 16
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	k9 = k8 & 65532
	*(*uint16)(unsafe.Add(a, uint32(fY))) = uint16(k9)
	la = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	lb = la | 8
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(lb)
	goto i
c6:
	ff = c + 480
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg != 0 {
		goto dr
	}
ds:
	fl = *(*int32)(unsafe.Add(a, uint32(c+1328)))
	if fl != 0 {
		goto dt
	}
du:
	kK = 0
	*(*uint8)(unsafe.Add(a, uint32(c+1400))) = uint8(kK)
	fm = c + 16
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(fm))))
	kM = kL & 65532
	*(*uint16)(unsafe.Add(a, uint32(fm))) = uint16(kM)
	goto c7
dr:
	kG = *(*int32)(unsafe.Add(a, uint32(c+488)))
	fh = c + 484
	fi = c + 496
	cl = kG
	a3 = fg
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl == 1 {
		goto dw
	}
	cm = a3
	cn = cl - 1
dx:
	if cm != 0 {
		cl = cn
		a3 = cm
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c+488))) = cn
	goto ds
dw:
	fj = a3 + 2000
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	kH = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = kH
	*(*int32)(unsafe.Add(a, uint32(fh))) = a3
	*(*int32)(unsafe.Add(a, uint32(ff))) = fk
	kI = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = kI + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(c+492)))
	cm = fk
	cn = kJ
	goto dx
dt:
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	goto du
c8:
	cp = fp
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = cp - 24
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	kP = kO & 254
	*(*uint8)(unsafe.Add(a, uint32(fq))) = uint8(kP)
	fr = *(*int32)(unsafe.Add(a, uint32(cp)))
	if fr != co {
		cp = fr
		goto dy
	}
	goto c9
da:
	cr = fs
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = cr - 24
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	kR = kQ & 254
	*(*uint8)(unsafe.Add(a, uint32(ft))) = uint8(kR)
	fu = *(*int32)(unsafe.Add(a, uint32(cr)))
	if fu != cq {
		cr = fu
		goto dz
	}
	goto db
dc:
	ct = fv
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = ct - 24
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	kT = kS & 254
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(kT)
	fx = *(*int32)(unsafe.Add(a, uint32(ct)))
	if fx != cs {
		ct = fx
		goto dA
	}
	goto dd
de:
	cv = fy
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = cv - 24
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	kV = kU & 254
	*(*uint8)(unsafe.Add(a, uint32(fz))) = uint8(kV)
	fA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fA != cu {
		cv = fA
		goto dB
	}
	goto df
dh:
	ag = fE
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = 0
	base.MemoryFill(m, ag+1800, fF, int32(256))
	base.MemoryFill(m, ag+264, fF, int32(1024))
	fG = ag - 24
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	kZ = kY & 249
	*(*uint8)(unsafe.Add(a, uint32(fG))) = uint8(kZ)
	fH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fH != cy {
		ag = fH
		goto dC
	}
	goto di
dj:
	ah = fI
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = 0
	base.MemoryFill(m, ah+1800, fJ, int32(256))
	base.MemoryFill(m, ah+264, fJ, int32(1024))
	fK = ah - 24
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	k1 = k0 & 249
	*(*uint8)(unsafe.Add(a, uint32(fK))) = uint8(k1)
	fL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fL != cz {
		ah = fL
		goto dD
	}
	goto dk
dl:
	ai = fM
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = 0
	base.MemoryFill(m, ai+1800, fN, int32(256))
	base.MemoryFill(m, ai+264, fN, int32(1024))
	fO = ai - 24
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	k3 = k2 & 249
	*(*uint8)(unsafe.Add(a, uint32(fO))) = uint8(k3)
	fP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fP != cA {
		ai = fP
		goto dE
	}
	goto dm
dn:
	aj = fQ
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = 0
	base.MemoryFill(m, aj+1800, fR, int32(256))
	base.MemoryFill(m, aj+264, fR, int32(1024))
	fS = aj - 24
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	k5 = k4 & 249
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(k5)
	fT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fT != cB {
		aj = fT
		goto dF
	}
	goto do
dp:
	ak = fU
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = 0
	base.MemoryFill(m, ak+1800, fV, int32(256))
	base.MemoryFill(m, ak+264, fV, int32(1024))
	fW = ak - 24
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	k7 = k6 & 249
	*(*uint8)(unsafe.Add(a, uint32(fW))) = uint8(k7)
	fX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fX != cC {
		ak = fX
		goto dG
	}
	goto dq
aC:
	a5 = a4
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5557(m, c, 3, a5)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		o = al
		p = a5
		q = am
		r = an
		s = ao
		t = ap
		x = ar
		u = aq
		v = 8
		goto b
	}
	goto aF
aG:
	fZ = c + 552
	lg = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = lg
	a6 = fZ
	goto aH
aJ:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = f1
	if a7 == f1 {
		goto aO
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5551(m, c, a7)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		o = a7
		p = a6
		q = am
		r = an
		s = ao
		t = ap
		x = ar
		u = aq
		v = 9
		goto b
	}
	goto aM
aN:
	ll = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = ll
	goto aI
aP:
	f2 = c + 556
	cD = *(*int32)(unsafe.Add(a, uint32(f2)))
	ln = *(*int32)(unsafe.Add(a, uint32(cD+20)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if 5 <= uint32(cE) {
		goto dH
	}
	f3 = 0
dI:
	m.StepsLeft = b - 1
	Fn5720(m, ln, int32(int64(f3)+int64(int32(12)<<(uint(cE)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, cD, 24)
	a = m.M
	b = m.StepsLeft
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(c+476))) = f4
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4
	goto i
dH:
	lo = *(*int32)(unsafe.Add(a, uint32(cE<<3)+uint32(_consts[48])))
	f3 = lo << 2
	goto dI
aQ:
	m.G0 = i + 16
	goto aR
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ed, ee, ef, eg, eh, A, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, f, aj, d, e, cG, I, cH, J, ak, x, es, et, eu, ev, ew int32
	var ex, ey, h, ez, cI, cJ, c, K, eA, cK, eB, eC, eD, eE, eF, eG int32
	var eH, al, eI, eJ, eK, eL, eM, eN, eO, eP, cL, eQ, eR, cM, eS, eT int32
	var eU, eV, eW, eX, cN, eY, eZ, e0, e1, e2, cO, e3, am, e4, cP, e5 int32
	var e6, e7, e8, e9, cQ, fa, fb, an, cR, fc, fd, fe, ff, fg, fh, fi int32
	var cS, fj, fk, ao, fl, fm, ap, fn, cT, cU, fo, fp, cV, fq, cW, cX int32
	var fr, fs, ft, fu, fv, fw, cY, fx, fy, fz, cZ, c0, fA, g, fB, P int32
	var fC, fD, c1, c2, a5, aq, Q, fE, Z, c3, a6, a7, a8, fF, fG, fH int32
	var c4, c5, fI, a9, fJ, c6, B, ar, v, fK, fL, fM, aa, fN, R, c7 int32
	var c8, ba, w, fO, fP, bb, c9, da, fQ, fR, bc, L, u, fS, db, fT int32
	var fU, fV, ab, fW, fX, dc, dd, bd, as, N, fY, at, be, bf, fZ, f0 int32
	var f1, de, f2, f3, df, au, O, f4, f5, f6, av, f7, f8, dg, dh, di int32
	var dj, y, C, f9, aw, z, ga, gb, gc, ax, gd, ge, gf, ay, gg, gh int32
	var gi, F, gj, dk, bg, gk, dl, gl, gm, gn, gp, gq, gr, gs, G, gt int32
	var gu, gv, gw, gx, gy, gz, bh, gA, bi, gB, gC, dm, dn, do, bj, gD int32
	var dp, gE, gF, gG, dq, gH, gI, dr, gJ, gK, gL, gM, gN, ds, gO, gP int32
	var gQ, gR, gS, dt, gT, bk, gU, gV, S, gW, du, gX, gY, gZ, g0, g1 int32
	var g2, g3, az, g4, g5, g6, g7, g8, g9, ha, aA, hb, dv, hc, dw, hd int32
	var he, aB, hf, dx, dy, hg, hh, bl, hi, dz, hj, hk, hl, bm, hm, hn int32
	var ho, bn, bo, hp, hq, hr, hs, ht, dA, hu, hv, hw, hx, hy, hz, hA int32
	var hB, aC, hC, hD, hE, hF, hG, aD, hH, hI, hJ, hK, aE, bp, dB, bq int32
	var hL, hM, hN, hO, hP, hQ, hR, aF, hS, hT, aG, hU, dC, br, T, U int32
	var V, hV, D, hW, dD, dE, aH, ac, aI, bs, hX, aJ, bt, bu, hY, dF int32
	var hZ, h0, bv, h1, dG, h2, aK, h3, bw, dH, dI, bx, dJ, dK, dL, h4 int32
	var dM, by, bz, bA, h5, h6, aL, h7, dN, h8, h9, ad, aM, aN, aO, ia int32
	var ib, ic, bB, bC, bD, bE, bF, id, ie, ig, ih, ii, ij, aP, ik, il int32
	var im, dO, in, bG, io, bH, bI, dP, aQ, aR, ip, bJ, iq, ir, is, it int32
	var iu, W, iv, iw, ix, iy, iz, iA, bK, bL, bM, aS, dQ, dR, iB, iC int32
	var iD, iE, iF, iG, iH, dS, iI, iJ, bN, dT, bO, bP, iK, dU, iL, iM int32
	var dV, iN, iO, iP, iQ, iR, iS, iT, X, iU, iV, iW, dW, iX, dX, bQ int32
	var aT, bR, bS, bT, bU, iY, Y, ae, af, ag, ah, ai, iZ, i0, i1, dY int32
	var bV, bW, bX, bY, bZ, i2, i3, aU, i4, i5, i6, b0, aV, aW, aX, aY int32
	var aZ, i7, i8, a0, i9, ja, jb, a1, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, jc, jd, je, dZ, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var jf, jg, a2, jh, ji, jj, d0, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, jk, jl, a3, jm, jn, jo, d1, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, jp, jq, a4, jr, js, jt, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ju, jv, cF, jw, jx, jy, i, j, k, l, n, o, p int32
	var q, r, s, t, jz, jA, jB, jC, jD, jE, E, jF, jG, jH int32
	H = 0
	ed = m.G1
	if ed == 2 {
		goto p
	}
	f = l0
	aj = l1
	d = l2
	e = l3
	cG = H
	I = H
	cH = H
	J = H
	ak = H
	x = H
q:
	es = m.G1
	if es == 2 {
		goto r
	}
	h = H
s:
	ez = m.G1
	if ez == 0 {
		goto t
	}
	c = cG
	K = cH
u:
	eA = m.G1
	cK = 0
	if base.B2i32(eA == cK)|base.B2i32(h == cK) != 0 {
		goto v
	}
	am = aj
w:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	g = ak
y:
	fB = m.G1
	if fB != 0 {
		goto z
	}
	P = base.B2i32(f == 0)
A:
	fC = m.G1
	if fC == 0 {
		goto B
	}
	a5 = P
	aq = K
	Q = J
C:
	fE = m.G1
	if fE == 0 {
		goto D
	}
	a7 = a5
	a8 = I
E:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
G:
	fH = m.G1
	if fH == 0 {
		goto H
	}
	c4 = a7
	c5 = a8
I:
	fI = m.G1
	if fI == 0 {
		goto J
	}
	B = c4
	ar = c5
	v = aq
K:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	aa = ar
M:
	fN = m.G1
	if fN == 0 {
		goto N
	}
	ba = aa
	w = Q
O:
	fO = m.G1
	if fO == 0 {
		goto P
	}
	L = ba
	u = x
Q:
	fS = m.G1
	db = 0
	if u&base.B2i32(fS == db) == db {
		goto R
	}
	dj = f
	y = B
	C = L
S:
	f9 = m.G1
	if f9 == 0 {
		goto T
	}
	aw = dj
	z = v
U:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
	ax = aw
W:
	gd = m.G1
	if gd == 0 {
		goto X
	}
	ay = ax
Y:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(h == 8) != 0 {
		goto Z
	}
	F = w
aa:
	gj = m.G1
	if gj == 0 {
		goto ab
	}
	bg = ay
ac:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 9) != 0 {
		goto ad
	}
	bk = bg
ae:
	gU = m.G1
	if gU == 0 {
		goto af
	}
	S = bk
ag:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(h == 10) != 0 {
		goto ah
	}
ai:
	hA = m.G1
	if hA == 0 {
		goto aj
	}
ak:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(h == 11) != 0 {
		goto al
	}
	bG = S
am:
	io = m.G1
	if io == 0 {
		goto an
	}
	aQ = bG
	aR = y
ao:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(h == 12) != 0 {
		goto ap
	}
	dX = aR
aq:
	bQ = aQ
	aT = dX
	bR = C
	bS = z
	bT = F
	bU = u
g:
	iY = m.G1
	if iY == 0 {
		goto ar
	}
	Y = bQ
	ae = aT
	af = bR
	ag = bS
	ah = bT
	ai = bU
b:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(h == 13) != 0 {
		goto as
	}
at:
	i1 = m.G1
	if i1 == 0 {
		goto au
	}
	dY = Y
	bV = ae
	bW = af
	bX = ag
	bY = ah
	bZ = ai
av:
	i2 = m.G1
	if i2 == 0 {
		goto aw
	}
	aU = dY
ax:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(h == 14) != 0 {
		goto ay
	}
az:
	i6 = m.G1
	if i6 == 0 {
		goto aA
	}
	b0 = aU
	aV = bV
	aW = bW
	aX = bX
	aY = bY
	aZ = bZ
h:
	i7 = m.G1
	if i7 == 0 {
		goto aB
	}
	a0 = b0
aC:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(h == 15) != 0 {
		goto aD
	}
aE:
	jb = m.G1
	if jb == 0 {
		goto aF
	}
	a1 = a0
	b1 = aV
	b2 = d
	b3 = e
	b4 = h
	b5 = c
	b6 = aW
	b7 = aX
	b8 = aY
	b9 = g
	ca = aZ
aG:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(b4 == 16) != 0 {
		goto aH
	}
aI:
	je = m.G1
	if je == 0 {
		goto aJ
	}
	dZ = a1
	cb = b1
	cc = b2
	cd = b3
	ce = b4
	cf = b5
	cg = b6
	ch = b7
	ci = b8
	cj = b9
	ck = ca
aK:
	jf = m.G1
	if jf == 0 {
		goto aL
	}
	a2 = dZ
aM:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(ce == 17) != 0 {
		goto aN
	}
aO:
	jj = m.G1
	if jj == 0 {
		goto aP
	}
	d0 = a2
	cl = cb
	cm = cc
	cn = cd
	co = ce
	cp = cf
	cq = cg
	cr = ch
	cs = ci
	ct = cj
	cu = ck
aQ:
	jk = m.G1
	if jk == 0 {
		goto aR
	}
	a3 = d0
aS:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(co == 18) != 0 {
		goto aT
	}
aU:
	jo = m.G1
	if jo == 0 {
		goto aV
	}
	d1 = a3
	cv = cl
	cw = cm
	cx = cn
	cy = co
	cz = cp
	cA = cq
	cB = cr
	cC = cs
	cD = ct
	cE = cu
aW:
	jp = m.G1
	if jp == 0 {
		goto aX
	}
	a4 = d1
aY:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(cy == 19) != 0 {
		goto aZ
	}
a0:
	jt = m.G1
	if jt == 0 {
		goto a1
	}
	d2 = a4
	d3 = cv
	d4 = cw
	d5 = cx
	d6 = cy
	d7 = cz
	d8 = cA
	d9 = cB
	ea = cC
	eb = cD
	ec = cE
a2:
	ju = m.G1
	if ju == 0 {
		goto a3
	}
	cF = d2
a4:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(d6 == 20) != 0 {
		goto a5
	}
a6:
	jy = m.G1
	if jy == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 40
	eh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(A)))
	ej = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(A)+12))
	el = *(*int32)(unsafe.Add(a, uint32(A)+16))
	em = *(*int32)(unsafe.Add(a, uint32(A)+20))
	en = *(*int32)(unsafe.Add(a, uint32(A)+24))
	eo = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ep = *(*int32)(unsafe.Add(a, uint32(A)+32))
	eq = *(*int32)(unsafe.Add(a, uint32(A)+36))
	er = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f = ei
	aj = er
	d = ej
	e = ek
	cG = el
	I = em
	cH = en
	J = eo
	ak = ep
	x = eq
	goto q
a:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = t
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = s
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 40
	m.StepsLeft = b
	return 0
r:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	h = ey
	goto s
t:
	cI = m.G0
	cJ = cI - 32
	m.G0 = cJ
	c = cJ
	K = cI
	goto u
v:
	eB = m.G1
	if eB == 2 {
		goto a8
	}
	al = aj
a9:
	eI = m.G1
	eJ = m.G1
	if eJ == 2 {
		goto ba
	}
	cL = 0
bb:
	if base.B2i32(eI == 0)|base.B2i32(cL == 0) != 0 {
		goto bc
	}
	cM = al
bd:
	eS = m.G1
	if eS == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e3 = m.G1
	if e3 == 1 {
		i = f
		j = aj
		k = d
		l = e
		n = c
		o = I
		p = K
		q = J
		r = ak
		s = x
		t = 0
		goto a
	}
	am = cO
	goto w
a8:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	al = eH
	goto a9
bf:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	cN = 4
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + cN
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = al
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + cN
	cO = 0
	goto i
ba:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	cL = eP
	goto bb
bc:
	m.StepsLeft = b - 1
	eQ = Fn7537(m, al, 11, 16924137, 3441)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto bf
	}
	cM = eQ
	goto bd
be:
	cO = cM
	goto i
x:
	cP = 0
	e5 = m.G1
	if e5 == 2 {
		goto bg
	}
	an = am
	cR = cP
bh:
	fc = m.G1
	if fc == 2 {
		goto bi
	}
	cS = cP
bj:
	fj = m.G1
	if fj == 0 {
		goto bk
	}
	ao = cR
bl:
	fl = m.G1
	if fl == 0 {
		goto bm
	}
	ap = an
bn:
	fn = m.G1
	cT = 0
	if base.B2i32(fn == cT)|base.B2i32(cS == cT) != 0 {
		goto bo
	}
bp:
	fp = m.G1
	if fp == 0 {
		goto bq
	}
	cV = ap
br:
	fq = m.G1
	if fq == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c0 = 1
	fA = m.G1
	if fA == c0 {
		i = f
		j = am
		k = d
		l = e
		n = c
		o = I
		p = K
		q = J
		r = ak
		s = x
		t = c0
		goto a
	}
	g = cZ
	goto y
bg:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(cQ)))
	fb = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	an = fa
	cR = fb
	goto bh
bt:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cU
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ap
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = ao
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 8
	cZ = 0
	goto j
bi:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	cS = fi
	goto bj
bk:
	fk = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ao = fk
	goto bl
bm:
	if ao != 0 {
		cV = an
		goto br
	}
	fm = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = fm
	goto bn
bo:
	cU = 0
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16849150, cU)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bt
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	cW = *(*int32)(unsafe.Add(a, uint32(ao - -64)))
	if cW != 0 {
		goto bu
	}
	cX = cV
bv:
	cZ = cX
	goto j
bu:
	cX = cW
	goto bv
z:
	P = am
	goto A
B:
	if P != 0 {
		Y = f
		ae = P
		af = I
		ag = K
		ah = J
		ai = x
		goto b
	}
	if f&3 != 0 {
		Y = f
		ae = P
		af = I
		ag = K
		ah = J
		ai = x
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if fD&31 != 12 {
		Y = f
		ae = P
		af = I
		ag = K
		ah = J
		ai = x
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	c2 = c1 & -2
	a5 = c2
	aq = c2
	Q = c1
	goto C
D:
	Z = a5
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = base.B2i32(Z == 19360848)
	if Z == 19360848 {
		c4 = Z
		c5 = c3
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if a6 != 0 {
		Z = a6
		goto bw
	}
	a7 = a6
	a8 = c3
	goto E
F:
	m.StepsLeft = b - 1
	Fn4999(m, aq, 19360848)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = f
		j = a7
		k = d
		l = e
		n = c
		o = a8
		p = aq
		q = Q
		r = g
		s = x
		t = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a9 = f + 20
	if Q&1 != 0 {
		goto bx
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	c6 = fJ
by:
	B = c6
	ar = c + 16
	v = a9
	goto K
bx:
	c6 = a9
	goto by
L:
	m.StepsLeft = b - 1
	fL = Fn6516(m, B, ar, c)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		i = f
		j = B
		k = d
		l = e
		n = c
		o = ar
		p = v
		q = Q
		r = g
		s = x
		t = 3
		goto a
	}
	aa = fL
	goto M
N:
	if aa == 0 {
		dY = f
		bV = B
		bW = aa
		bX = v
		bY = Q
		bZ = x
		goto av
	}
	R = d + e
	if uint32(R) < uint32(d) {
		b0 = f
		aV = B
		aW = aa
		aX = v
		aY = R
		aZ = x
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	c8 = base.B2i32(uint32(c7) < uint32(R))
	if uint32(c7) < uint32(R) {
		b0 = f
		aV = B
		aW = c8
		aX = v
		aY = R
		aZ = x
		goto h
	}
	ba = c8
	w = R
	goto O
P:
	if e == 0 {
		goto bz
	}
	fP = m.G0
	bb = fP - 16
	m.G0 = bb
	m.StepsLeft = b - 1
	c9 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	fQ = *(*int32)(unsafe.Add(a, uint32(da+248)))
	if fQ == 0 {
		goto bA
	}
	bc = 2
bB:
	m.G0 = bb + 16
	L = bc
	u = base.B2i32(bc == 2)
	goto Q
bz:
	bQ = f
	aT = 1
	bR = ba
	bS = v
	bT = w
	bU = x
	goto g
bA:
	fR = *(*int32)(unsafe.Add(a, uint32(da+244)))
	bc = fR
	goto bB
R:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(h == 4) != 0 {
		goto bC
	}
	ab = B
bD:
	fW = m.G1
	if fW == 0 {
		goto bE
	}
	bd = f
	as = ab
	N = L
bF:
	fY = m.G1
	if fY == 0 {
		goto bG
	}
	bf = bd
bH:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 5) != 0 {
		goto bI
	}
bJ:
	f1 = m.G1
	if f1 == 0 {
		goto bK
	}
	de = bf
bL:
	f2 = m.G1
	if f2 == 0 {
		goto bM
	}
	au = de
	O = as
bN:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(h == 6) != 0 {
		goto bO
	}
	av = au
bP:
	f7 = m.G1
	if f7 == 0 {
		goto bQ
	}
	di = av
bR:
	dj = di
	y = O
	C = N
	goto S
bC:
	m.StepsLeft = b - 1
	fU = Fn9079(m, L, g, f, d, e)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		i = f
		j = B
		k = d
		l = e
		n = c
		o = L
		p = v
		q = w
		r = g
		s = u
		t = 4
		goto a
	}
	ab = fU
	goto bD
bE:
	if ab != 10 {
		bQ = f
		aT = ab
		bR = L
		bS = v
		bT = w
		bU = u
		goto g
	}
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	if fX&31 != 12 {
		a1 = f
		b1 = ab
		b2 = d
		b3 = e
		b4 = h
		b5 = c
		b6 = L
		b7 = v
		b8 = w
		b9 = g
		ca = u
		goto aG
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dd = dc & -2
	bd = dd
	as = dc
	N = dd
	goto bF
bG:
	at = bd
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 19360848 {
		de = at
		goto bL
	}
	be = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if be != 0 {
		at = be
		goto bS
	}
	bf = be
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4999(m, N, 19360848)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = bf
		j = as
		k = d
		l = e
		n = c
		o = N
		p = v
		q = w
		r = g
		s = u
		t = 5
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	if as&1 != 0 {
		goto bT
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(v)))
	df = f3
bU:
	au = c + 16
	O = df
	goto bN
bT:
	df = v
	goto bU
bO:
	m.StepsLeft = b - 1
	f5 = Fn6516(m, O, au, c)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		i = au
		j = O
		k = d
		l = e
		n = c
		o = N
		p = v
		q = w
		r = g
		s = u
		t = 6
		goto a
	}
	av = f5
	goto bP
bQ:
	f8 = base.B2i32(av == 0)
	if av == 0 {
		dZ = f8
		cb = O
		cc = d
		cd = e
		ce = h
		cf = c
		cg = N
		ch = v
		ci = w
		cj = g
		ck = u
		goto aK
	}
	dg = *(*int32)(unsafe.Add(a, uint32(O+4)))
	dh = base.B2i32(uint32(dg) < uint32(w))
	if uint32(dg) < uint32(w) {
		d0 = dh
		cl = O
		cm = d
		cn = e
		co = h
		cp = c
		cq = N
		cr = v
		cs = w
		ct = g
		cu = u
		goto aQ
	}
	di = dh
	goto bR
T:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	aw = c + 16
	z = c + 12
	goto U
V:
	m.StepsLeft = b - 1
	gb = Fn6516(m, y, aw, z)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		i = aw
		j = y
		k = d
		l = e
		n = c
		o = C
		p = z
		q = w
		r = g
		s = u
		t = 7
		goto a
	}
	ax = gb
	goto W
X:
	ge = base.B2i32(ax == 0)
	if ax == 0 {
		d1 = ge
		cv = y
		cw = d
		cx = e
		cy = h
		cz = c
		cA = C
		cB = z
		cC = w
		cD = g
		cE = u
		goto aW
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = gf
	goto Y
Z:
	m.StepsLeft = b - 1
	gh = Fn6204(m, g)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		i = ay
		j = y
		k = d
		l = e
		n = c
		o = C
		p = z
		q = w
		r = g
		s = u
		t = 8
		goto a
	}
	F = gh
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	dk = ay + d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	bg = dk
	goto ac
ad:
	dl = 0
	gl = m.G1
	if gl == 2 {
		goto bV
	}
	G = g
bW:
	gt = m.G1
	if gt == 2 {
		goto bX
	}
	bh = dl
bY:
	gA = m.G1
	if gA != 0 {
		goto bZ
	}
	bi = base.B2i32(G == 0)
b0:
	gB = m.G1
	gC = m.G1
	if gC != 0 {
		goto b1
	}
	if bi != 0 {
		goto c
	}
	if G&3 != 0 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(G)))
	if dm&2048 != 0 {
		goto c
	}
	dn = base.B2i32(dm&16415 != 16389)
b2:
	if dn != 0 {
		goto b3
	}
	do = 1
b4:
	bj = 0
	gD = m.G1
	if base.B2i32(gD == bj)|base.B2i32(bh == bj) != 0 {
		goto b5
	}
	dp = bj
b6:
	if dp != 0 {
		goto b7
	}
b8:
	gF = m.G1
	if gF == 0 {
		goto b9
	}
c:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bh == 1) != 0 {
		goto ca
	}
cb:
	gI = m.G1
	if gI == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gT = m.G1
	if gT == 1 {
		i = bg
		j = y
		k = d
		l = e
		n = c
		o = C
		p = z
		q = F
		r = g
		s = u
		t = 9
		goto a
	}
	bk = dt
	goto ae
bV:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	G = gs
	goto bW
l:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = dr
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	ds = 4
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + ds
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = G
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + ds
	dt = 0
	goto k
bX:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	bh = gz
	goto bY
bZ:
	bi = dl
	goto b0
b1:
	dn = bi
	goto b2
b3:
	do = gB
	goto b4
b5:
	dp = do
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn9432(m, G)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		dr = 0
		goto l
	}
	goto b8
b9:
	dt = G
	goto k
ca:
	m.StepsLeft = b - 1
	Fn5100(m, G)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gH = m.G1
	if gH == dq {
		dr = dq
		goto l
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	gV = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	S = gV
	goto ag
ah:
	du = 0
	gX = m.G1
	if gX == 2 {
		goto cd
	}
	az = S
ce:
	g4 = m.G1
	if g4 == 2 {
		goto cf
	}
	aA = du
cg:
	hb = m.G1
	if hb != 0 {
		goto ch
	}
	dv = base.B2i32(az == 0)
ci:
	hc = m.G1
	if hc == 0 {
		goto cj
	}
	aB = az
ck:
	hf = m.G1
	dx = 0
	if base.B2i32(hf == dx)|base.B2i32(aA == dx) != 0 {
		goto cl
	}
cm:
	hh = m.G1
	if hh == 0 {
		goto cn
	}
	bl = aB
co:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(aA == 1) != 0 {
		goto cp
	}
cq:
	hk = m.G1
	if hk == 0 {
		goto cr
	}
	bm = bl
cs:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(aA == 2) != 0 {
		goto ct
	}
cu:
	ho = m.G1
	if ho == 0 {
		goto cv
	}
m:
	hz = m.G1
	if hz == 1 {
		i = S
		j = y
		k = d
		l = e
		n = c
		o = C
		p = z
		q = F
		r = g
		s = u
		t = 10
		goto a
	}
	goto ai
cd:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	az = g3
	goto ce
d:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = bo
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	dA = 4
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + dA
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bn
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + dA
	goto m
cf:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	aA = ha
	goto cg
ch:
	dv = du
	goto ci
cj:
	if dv != 0 {
		he = *(*int32)(unsafe.Add(a, _consts[7]))
		aB = he
		goto ck
	}
	dw = *(*int32)(unsafe.Add(a, uint32(az+8)))
	hd = base.B2i32(dw < 0)
	if dw < 0 {
		bl = hd
		goto co
	}
	goto m
cl:
	dy = 0
	m.StepsLeft = b - 1
	Fn4959(m, aB, 16849150, dy)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		bn = aB
		bo = dy
		goto d
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	m.StepsLeft = b - 1
	Fn10060(m)
	a = m.M
	b = m.StepsLeft
	dz = 1
	hj = m.G1
	if hj == dz {
		bn = bl
		bo = dz
		goto d
	}
	goto cq
cr:
	hl = *(*int32)(unsafe.Add(a, _consts[7]))
	bm = hl
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn4959(m, bm, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		bn = bm
		bo = 2
		goto d
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3246
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	goto ak
al:
	aC = 0
	hC = m.G1
	if hC == 2 {
		goto cw
	}
	aE = y
	bp = aC
	dB = aC
	bq = aC
cx:
	hL = m.G1
	if hL == 2 {
		goto cy
	}
	aF = aC
cz:
	hS = m.G1
	if hS == 0 {
		goto cA
	}
	aG = dB
cB:
	hU = m.G1
	if aG != 0 {
		goto cC
	}
	dC = 1
cD:
	if dC != 0 {
		goto cE
	}
	bx = aE
	dJ = bp
	dK = aG
	dL = bq
cF:
	h4 = m.G1
	if h4 == 0 {
		goto cG
	}
	dM = bx
	by = dJ
	bz = dK
	bA = dL
cH:
	h5 = m.G1
	if h5 == 0 {
		goto cI
	}
	aL = dM
cJ:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(aF == 1) != 0 {
		goto cK
	}
cL:
	h9 = m.G1
	if h9 == 0 {
		goto cM
	}
	ad = aL
	aM = by
	aN = bz
	aO = bA
e:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(aF == 2) != 0 {
		goto cN
	}
cO:
	ic = m.G1
	if ic == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	in = m.G1
	if in == 1 {
		i = S
		j = y
		k = d
		l = e
		n = c
		o = C
		p = z
		q = F
		r = g
		s = u
		t = 11
		goto a
	}
	bG = dO
	goto am
cw:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 16
	hG = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(aD)))
	hI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = hH
	bp = hK
	dB = hI
	bq = hJ
	goto cx
f:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = bF
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bC
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 16
	dO = 0
	goto n
cy:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aF = hR
	goto cz
cA:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aE+9))))
	aG = base.B2i32(hT&2 == 0)
	goto cB
cC:
	dC = hU
	goto cD
cE:
	br = aE
	T = bp
	U = aG
	V = bq
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = m.G1
	if hV == 0 {
		goto cR
	}
	aH = br
	ac = T
	aI = U
	bs = V
cS:
	hX = m.G1
	if hX == 0 {
		goto cT
	}
	bu = bs
cU:
	hY = m.G1
	dF = 0
	if base.B2i32(hY == dF)|base.B2i32(aF == dF) != 0 {
		goto cV
	}
cW:
	h0 = m.G1
	if h0 == 0 {
		goto cX
	}
	bv = bu
cY:
	h1 = m.G1
	if h1 == 0 {
		goto cZ
	}
	dH = aH
	dI = aI
c0:
	bx = dH
	dJ = ac
	dK = dI
	dL = bv
	goto cF
cR:
	D = *(*int32)(unsafe.Add(a, uint32(br+12)))
	if D == 2 {
		dM = D
		by = T
		bz = U
		bA = V
		goto cH
	}
	if D == 0 {
		ad = D
		aM = T
		aN = U
		aO = V
		goto e
	}
	if D&3 != 0 {
		ad = D
		aM = T
		aN = U
		aO = V
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(D)))
	if hW&31 != 12 {
		ad = D
		aM = T
		aN = U
		aO = V
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(D+16)))
	dE = dD & -2
	aH = D
	ac = dD
	aI = dE
	bs = dE
	goto cS
cT:
	aJ = bs
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 19360848 {
		bv = aJ
		goto cY
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aJ+52)))
	if bt != 0 {
		aJ = bt
		goto c1
	}
	bu = bt
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn4999(m, aI, 19360848)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		bB = aH
		bC = ac
		bD = aI
		bE = bu
		bF = 0
		goto f
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	dG = aH + 20
	if ac&1 == 0 {
		goto c2
	}
	aK = dG
c3:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+9))))
	bw = h3 & 2
	if bw != 0 {
		br = aK
		T = ac
		U = bw
		V = bv
		goto cQ
	}
	dH = aK
	dI = bw
	goto c0
c2:
	h2 = *(*int32)(unsafe.Add(a, uint32(dG)))
	aK = h2
	goto c3
cG:
	dO = bx
	goto n
cI:
	h6 = *(*int32)(unsafe.Add(a, _consts[49]))
	aL = h6
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn4959(m, aL, 16987112, 0)
	a = m.M
	b = m.StepsLeft
	dN = 1
	h8 = m.G1
	if h8 == dN {
		bB = aL
		bC = by
		bD = bz
		bE = bA
		bF = dN
		goto f
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	Fn5000(m, ad, 16829921)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		bB = ad
		bC = aM
		bD = aN
		bE = aO
		bF = 2
		goto f
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bH = bG + 16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI == -1 {
		d2 = bH
		d3 = bI
		d4 = d
		d5 = e
		d6 = h
		d7 = c
		d8 = C
		d9 = z
		ea = F
		eb = g
		ec = u
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI + 1
	dP = c + 16
	aQ = dP
	aR = dP
	goto ao
ap:
	bJ = 0
	iq = m.G1
	if iq == 2 {
		goto c4
	}
	bK = 3243
	bL = aQ
	bM = 3244
	aS = aR
	dQ = bJ
	dR = bJ
c5:
	iB = m.G1
	if iB == 2 {
		goto c6
	}
	dS = bJ
c7:
	iI = m.G1
	if iI == 0 {
		goto c8
	}
	bO = dQ
	bP = dR
c9:
	iK = m.G1
	dU = 0
	if base.B2i32(iK == dU)|base.B2i32(dS == dU) != 0 {
		goto da
	}
	dV = aS
db:
	iN = m.G1
	if iN == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iX = m.G1
	if iX == 1 {
		i = aQ
		j = aR
		k = d
		l = e
		n = c
		o = C
		p = z
		q = F
		r = g
		s = u
		t = 12
		goto a
	}
	dX = dW
	goto aq
c4:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 24
	iu = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(W)))
	iw = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(W)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bK = iv
	bL = iw
	bM = ix
	aS = iy
	dQ = iA
	dR = iz
	goto c5
dd:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = 0
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bO
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 24
	dW = 0
	goto o
c6:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	dS = iH
	goto c7
c8:
	iJ = m.G0
	bN = iJ - 16
	m.G0 = bN
	m.StepsLeft = b - 1
	dT = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dT
	bO = dT
	bP = bN
	goto c9
da:
	m.StepsLeft = b - 1
	iL = Fn5173(m, bO, bK, bL, bM, aS)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		goto dd
	}
	dV = iL
	goto db
dc:
	m.G0 = bP + 16
	dW = dV
	goto o
ar:
	m.G0 = c + 32
	m.StepsLeft = b
	return aT
as:
	m.StepsLeft = b - 1
	Fn5000(m, Y, 16829921)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		i = Y
		j = ae
		k = d
		l = e
		n = c
		o = af
		p = ag
		q = ah
		r = g
		s = ai
		t = 13
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	i3 = *(*int32)(unsafe.Add(a, _consts[49]))
	aU = i3
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4959(m, aU, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		i = aU
		j = bV
		k = d
		l = e
		n = c
		o = bW
		p = bX
		q = bY
		r = g
		s = bZ
		t = 14
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	i8 = *(*int32)(unsafe.Add(a, _consts[6]))
	a0 = i8
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4959(m, a0, 16986384, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		i = a0
		j = aV
		k = d
		l = e
		n = c
		o = aW
		p = aX
		q = aY
		r = g
		s = aZ
		t = 15
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn5000(m, a1, 16829921)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		i = a1
		j = b1
		k = b2
		l = b3
		n = b5
		o = b6
		p = b7
		q = b8
		r = b9
		s = ca
		t = 16
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	jg = *(*int32)(unsafe.Add(a, _consts[49]))
	a2 = jg
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4959(m, a2, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		i = a2
		j = cb
		k = cc
		l = cd
		n = cf
		o = cg
		p = ch
		q = ci
		r = cj
		s = ck
		t = 17
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	jl = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = jl
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4959(m, a3, 16986384, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		i = a3
		j = cl
		k = cm
		l = cn
		n = cp
		o = cq
		p = cr
		q = cs
		r = ct
		s = cu
		t = 18
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	jq = *(*int32)(unsafe.Add(a, _consts[49]))
	a4 = jq
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4959(m, a4, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		i = a4
		j = cv
		k = cw
		l = cx
		n = cz
		o = cA
		p = cB
		q = cC
		r = cD
		s = cE
		t = 19
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	jv = *(*int32)(unsafe.Add(a, _consts[50]))
	cF = jv
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4959(m, cF, 16986020, 0)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		i = cF
		j = d3
		k = d4
		l = d5
		n = d7
		o = d8
		p = d9
		q = ea
		r = eb
		s = ec
		t = 20
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bP, bQ, bR, bS, bT, e, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, f, A, ac, F, L, d, a6, a7, a8, a9, ba, bb, b6 int32
	var b7, b8, b9, ca, cb, cc, h, cd, ce, bc, ad, D, bd, i, ae, aB int32
	var y, be, cf, aC, af, cg, bf, ag, ah, N, aD, bg, bh, bi, bj, ai int32
	var aE, aF, aG, ch, aH, aj, ci, bk, ak, aI, al, am, cj, an, aJ, bl int32
	var ck, bm, O, P, cl, cm, B, Q, ao, n, c, R, cn, bn, co, ap int32
	var cp, bo, aq, ar, aK, S, cq, bp, bq, cr, cs, G, ct, aL, aM, br int32
	var aN, aO, T, cu, aP, cv, cw, U, cx, bs, as, o, V, j, bt, at int32
	var bu, cy, cz, cA, aQ, bv, bw, bx, cB, by, bz, bA, cC, au, z, W int32
	var k, cD, bB, cE, bC, cF, cG, H, cH, aR, aS, cI, av, aT, l, cJ int32
	var bD, cK, cL, I, cM, aU, aw, aV, cN, bE, cO, cP, J, cQ, aW, ax int32
	var aX, cR, bF, cS, cT, X, cU, bG, aY, Y, E, Z, ay, cV, cW, cX int32
	var az, cY, bH, bI, cZ, c0, K, c1, aZ, a0, aA, a1, aa, c2, bJ, c3 int32
	var c4, ab, c5, bK, a2, a3, a4, a5, bL, bM, bN, bO, c6, c7, c8, p int32
	var q, r, s, t, u, v, w, x, c9, da, db, dc, dd, de, g, df int32
	var dg, dh int32
	_ = cj
	C = 0
	bP = m.G1
	if bP == 2 {
		goto e
	}
	f = l0
	A = l1
	ac = l2
	F = l3
	L = l4
	d = l5
	a6 = C
	a7 = C
	a8 = C
	a9 = C
	ba = C
	bb = C
f:
	b6 = m.G1
	if b6 == 2 {
		goto g
	}
	h = C
h:
	cd = m.G1
	if cd == 0 {
		goto i
	}
	B = a6
	Q = a7
	ao = a8
	n = a9
	c = ba
	R = bb
j:
	cn = m.G1
	if cn == 0 {
		goto k
	}
	aq = A
	ar = ac
	aK = Q
	S = ao
l:
	cq = m.G1
	bp = 0
	if base.B2i32(cq == bp)|base.B2i32(h == bp) != 0 {
		goto m
	}
	G = R
n:
	ct = m.G1
	if ct == 0 {
		goto o
	}
	aN = aq
	aO = d
	T = aK
p:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	U = B
r:
	cx = m.G1
	if cx == 0 {
		goto s
	}
	as = aN
	o = ar
	V = aO
	j = U
	bt = T
	at = S
	bu = G
t:
	cy = m.G1
	if cy == 0 {
		goto u
	}
	au = as
	z = L
	W = bt
	k = bu
v:
	cD = m.G1
	if W != 0 {
		goto w
	}
	bB = 1
x:
	if bB != 0 {
		goto y
	}
	aY = au
	Y = V
	E = j
	Z = W
	ay = at
z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 6) != 0 {
		goto A
	}
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	az = aY
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 7) != 0 {
		goto E
	}
	K = ay
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	aA = az
	a1 = Y
	aa = Z
H:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 8) != 0 {
		goto I
	}
	ab = E
J:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	a2 = aA
	a3 = o
	a4 = z
	a5 = a1
	bL = ab
	bM = aa
	bN = K
	bO = k
L:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 9) != 0 {
		goto M
	}
b:
	c8 = m.G1
	if c8 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
e:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 48
	bT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bU
	A = b5
	ac = bV
	F = bW
	L = bX
	d = bY
	a6 = bZ
	a7 = b0
	a8 = b2
	a9 = b1
	ba = b3
	bb = b4
	goto f
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = x
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = w
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 48
	m.StepsLeft = b
	return
g:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	h = cc
	goto h
i:
	ce = m.G0
	bc = 112
	ad = ce - bc
	m.G0 = ad
	D = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	bd = 8
	i = *(*int32)(unsafe.Add(a, uint32(A+bd)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+60)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae+bd)))
	y = *(*int32)(unsafe.Add(a, uint32(d+bc)))
	be = aB + y<<2
	cf = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(cf) <= uint32(i) {
		goto P
	}
	bj = y - 8
	if uint32(y) < uint32(bj) {
		goto Q
	}
	ai = bj
R:
	aE = y
	aF = be - 4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aE) <= uint32(ai) {
		aH = ai
		goto d
	}
	aG = aE - 1
	ch = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(i) < uint32(ch) {
		aE = aG
		aF = aF - 4
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = aG
	O = D + aG
	P = ai
c:
	cl = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	B = O
	Q = cm - 37
	ao = P
	n = cl
	c = ad
	R = i
	goto j
d:
	aj = ad + 104
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	bk = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	ak = 0
	aI = ci - 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(uint32(aI-ak)>>1) + ak
	am = *(*int32)(unsafe.Add(a, uint32(bk+al<<2)))
	if i == am {
		goto U
	}
	cj = base.B2i32(uint32(am) < uint32(i))
	if uint32(am) < uint32(i) {
		goto V
	}
	an = ak
W:
	if uint32(am) < uint32(i) {
		goto X
	}
	aJ = al - 1
Y:
	if uint32(an) <= uint32(aJ) {
		ak = an
		aI = aJ
		goto T
	}
	bl = an - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl + D
	ck = *(*int32)(unsafe.Add(a, uint32(bk+bl<<2)))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = i - ck
Z:
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bm - D
	O = bm
	P = aH
	goto c
P:
	aC = y + 1
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(aC) < uint32(af) {
		goto aa
	}
ab:
	O = D + y
	P = af
	goto c
ac:
	bf = y + 9
	if uint32(bf) < uint32(af) {
		goto ad
	}
	ag = af
ae:
	if uint32(ag) <= uint32(aC) {
		aH = ag
		goto d
	}
	ah = ag - 1
	N = y
	aD = y<<2 + aB + 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(i) < uint32(bg) {
		goto ag
	}
	if bg == i {
		goto ah
	}
	bi = N + 1
	if ah != bi {
		N = bi
		aD = aD + 4
		goto af
	}
	aH = ah
	goto d
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(aC<<2+aB)))
	if uint32(cg) <= uint32(i) {
		goto ac
	}
	goto ab
ad:
	ag = bf
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = N
	O = D + N
	P = ah
	goto c
ah:
	bh = N + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bh
	O = D + bh
	P = ah
	goto c
Q:
	ai = 0
	goto R
U:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = D + al
	goto Z
V:
	an = al + 1
	goto W
X:
	aJ = aI
	goto Y
k:
	switch Q {
	case 0:
		as = A
		o = ac
		V = d
		j = B
		bt = Q
		at = ao
		bu = R
		goto t
	default:
		a2 = A
		a3 = ac
		a4 = L
		a5 = d
		bL = B
		bM = Q
		bN = ao
		bO = R
		goto L
	case 5:
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d+84)))
	co = *(*int32)(unsafe.Add(a, uint32(A+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(bn+co<<2-4)))
	if ap&1 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	cp = Fn9868(m, ap)
	a = m.M
	b = m.StepsLeft
	bo = cp
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6
	aq = c + 16
	ar = bn
	aK = ap
	S = bo
	goto l
ai:
	bo = ap<<8 | 14
	goto aj
m:
	bq = 1
	m.StepsLeft = b - 1
	cr = Fn6655(m, f, B, n, 7, bq, aq)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == bq {
		p = aq
		q = ar
		r = L
		s = d
		t = B
		u = aK
		v = S
		w = R
		x = 0
		goto a
	}
	G = cr
	goto n
o:
	aL = F + 12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(aL))) = G
	br = aM + 4
	*(*int32)(unsafe.Add(a, uint32(br))) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	aN = br
	aO = aM
	T = aL
	goto p
q:
	aP = 1
	m.StepsLeft = b - 1
	cv = Fn6655(m, f, B, n, 37, aP, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == aP {
		p = aN
		q = ar
		r = L
		s = aO
		t = B
		u = T
		v = S
		w = G
		x = aP
		goto a
	}
	U = cv
	goto r
s:
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = bs
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = U
	goto b
u:
	cz = *(*int32)(unsafe.Add(a, uint32(V+84)))
	cA = *(*int32)(unsafe.Add(a, uint32(as+20)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cz+cA<<2-4)))
	bv = 0
	bw = base.B2i32(aQ&1 == bv)
	if bw == bv {
		goto ak
	}
	m.StepsLeft = b - 1
	cB = Fn9868(m, aQ)
	a = m.M
	b = m.StepsLeft
	by = bw
	bz = cB
al:
	bA = as + 16
	cC = *(*int32)(unsafe.Add(a, uint32(bA)))
	au = bA
	z = by
	W = cC
	k = bz
	goto v
ak:
	bx = aQ << 8
	by = bx
	bz = bx | 14
	goto al
w:
	bB = cD
	goto x
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 2) != 0 {
		goto am
	}
	H = at
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	av = au
	aT = V
	l = W
ap:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 3) != 0 {
		goto aq
	}
	I = H
ar:
	cM = m.G1
	if cM == 0 {
		goto as
	}
	aw = av
	aV = aT
at:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(h == 4) != 0 {
		goto au
	}
	J = I
av:
	cQ = m.G1
	if cQ == 0 {
		goto aw
	}
	ax = aw
	aX = aV
ax:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 5) != 0 {
		goto ay
	}
	X = j
az:
	cU = m.G1
	if cU == 0 {
		goto aA
	}
	aY = ax
	Y = aX
	E = X
	Z = l
	ay = J
	goto z
am:
	bC = 0
	m.StepsLeft = b - 1
	cF = Fn6652(m, f, j, n, 9, bC, bC)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = au
		q = o
		r = z
		s = V
		t = j
		u = W
		v = at
		w = k
		x = 2
		goto a
	}
	H = cF
	goto an
ao:
	aR = F + 12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(aR))) = H
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = H
	cI = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cI
	av = c - -64
	aT = aS
	l = aR
	goto ap
aq:
	bD = 1
	m.StepsLeft = b - 1
	cK = Fn6655(m, f, j, n, 7, bD, av)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == bD {
		p = av
		q = o
		r = z
		s = aT
		t = j
		u = l
		v = H
		w = k
		x = 3
		goto a
	}
	I = cK
	goto ar
as:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = aU
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 6
	aw = c + 48
	aV = aU
	goto at
au:
	bE = 1
	m.StepsLeft = b - 1
	cO = Fn6655(m, f, j, n, 7, bE, aw)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == bE {
		p = aw
		q = o
		r = z
		s = aV
		t = j
		u = l
		v = I
		w = k
		x = 4
		goto a
	}
	J = cO
	goto av
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	ax = c + 32
	aX = aW
	goto ax
ay:
	bF = 1
	m.StepsLeft = b - 1
	cS = Fn6655(m, f, j, n, 37, bF, ax)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == bF {
		p = ax
		q = o
		r = z
		s = aX
		t = j
		u = l
		v = J
		w = k
		x = 5
		goto a
	}
	X = cS
	goto az
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	*(*int32)(unsafe.Add(a, uint32(bG+4))) = X
	goto b
A:
	m.StepsLeft = b - 1
	Fn6721(m, f, Z, o, F, 0, Y)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = aY
		q = o
		r = z
		s = Y
		t = E
		u = Z
		v = ay
		w = k
		x = 6
		goto a
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	az = c + 96
	goto D
E:
	bH = 7
	bI = 1
	m.StepsLeft = b - 1
	cZ = Fn6655(m, f, E, n, bH, bI, az)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == bI {
		p = az
		q = o
		r = z
		s = Y
		t = E
		u = Z
		v = ay
		w = k
		x = bH
		goto a
	}
	K = cZ
	goto F
G:
	aZ = F + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = a0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = K
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k
	aA = c + 80
	a1 = a0
	aa = aZ
	goto H
I:
	bJ = 1
	m.StepsLeft = b - 1
	c3 = Fn6655(m, f, E, n, 37, bJ, aA)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == bJ {
		p = aA
		q = o
		r = z
		s = a1
		t = E
		u = aa
		v = K
		w = k
		x = 8
		goto a
	}
	ab = c3
	goto J
K:
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = bK
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = ab
	goto b
M:
	m.StepsLeft = b - 1
	Fn6700(m, f, a2, a3, a4, a5)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		p = a2
		q = a3
		r = a4
		s = a5
		t = bL
		u = bM
		v = bN
		w = bO
		x = 9
		goto a
	}
	goto b
N:
	m.G0 = c + 112
	goto O
}
func Fn6962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cg, ch, ci, cj, ck, c, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, h, f, i, d, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, aa, cA, cB, cC, cD, cE, cF, cG, l, cH, cI, x int32
	var y, bd, j, ab, F, n, be, cJ, aC, ac, cK, bf, ad, G, H, aD int32
	var aE, bg, bh, aF, cL, bi, I, ae, aG, cM, aH, bj, cN, aI, aJ, af int32
	var cO, bk, ag, aK, ah, ai, cP, aj, aL, bl, cQ, bm, J, K, L, cR int32
	var ak, al, cS, bn, bo, cT, aM, am, bp, bq, cU, aN, br, bs, bt, an int32
	var aO, aP, aQ, o, aR, k, N, ao, O, cV, bu, cW, cX, P, cY, bv int32
	var bw, aS, bx, cZ, ap, aT, aU, aV, c0, by, bz, bA, Q, B, R, bB int32
	var bC, c1, c2, bD, c3, C, D, c4, bE, c5, bF, c6, c7, c8, c9, da int32
	var bG, aq, bH, bI, bJ, bK, bL, bM, S, T, U, z, db, dc, V, bN int32
	var dd, bO, de, df, ar, dg, dh, di, A, dj, dk, bP, bQ, aW, dl, dm int32
	var dn, W, do, bR, bS, aX, bT, bU, dp, dq, X, as, at, au, dr, ds int32
	var dt, av, bV, aY, aZ, a0, du, dv, bW, aw, dw, dx, dy, Y, dz, bX int32
	var bY, a1, bZ, b0, b1, b2, ax, b3, b4, b5, b6, dA, b7, dB, b8, b9 int32
	var ca, ay, az, aA, Z, aB, cb, dC, dD, dE, cc, dF, E, cd, ce, dG int32
	var dH, dI, dJ, dK, dL, a2, cf, dM, dN, p, q, r, s, t, u, v int32
	var w, dO, dP, dQ, dR, dS, dT, e, dU, dV, dW int32
	_ = cP
	g = 0
	cg = m.G1
	if cg == 2 {
		goto h
	}
	h = l0
	f = l1
	i = l2
	d = l3
	a3 = g
	a4 = g
	a5 = g
	a6 = g
	a7 = g
	a8 = g
	a9 = g
	ba = g
	bb = g
	bc = g
	aa = g
i:
	cA = m.G1
	if cA == 2 {
		goto j
	}
	l = g
k:
	cH = m.G1
	if cH == 0 {
		goto l
	}
	an = a3
	aO = a4
	aP = a5
	aQ = a6
	o = a7
	aR = a8
	k = a9
	N = ba
	ao = bb
	O = bc
m:
	cV = m.G1
	bu = 0
	if base.B2i32(cV == bu)|base.B2i32(l == bu) != 0 {
		goto n
	}
	P = an
o:
	cY = m.G1
	if cY == 0 {
		goto p
	}
	ap = P
	aT = aO
	aU = aP
	aV = aQ
q:
	c0 = m.G1
	if c0 == 0 {
		goto r
	}
	bz = ap
	bA = aT
	Q = aV
s:
	B = bz
	R = bA
	bB = aU
	bC = aa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if c1 == 0 {
		goto u
	}
	C = bB
	D = bC
v:
	c4 = m.G1
	bE = 0
	if D&base.B2i32(c4 == bE) == bE {
		goto w
	}
x:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
e:
	da = m.G1
	if da == 0 {
		goto z
	}
	bJ = B
	bK = R
	bL = C
A:
	bM = bJ
	S = bK
	T = bL
	U = Q
	z = D
B:
	db = m.G1
	dc = m.G1
	if dc != 0 {
		goto C
	}
	V = base.B2i32(aR == 0)
D:
	if V != 0 {
		goto E
	}
	bN = 1
F:
	if bN != 0 {
		goto G
	}
	av = f
	bV = V
	aY = S
	aZ = T
	a0 = U
H:
	du = m.G1
	if du == 0 {
		goto I
	}
	aw = bV
J:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(l == 6) != 0 {
		goto K
	}
	Y = aw
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	b0 = aY
	b1 = aZ
	b2 = a0
N:
	ax = av
	b3 = Y
	b4 = b0
	b5 = b1
	b6 = b2
O:
	dA = m.G1
	if dA == 0 {
		goto P
	}
	b9 = b3
	ca = b4
	ay = b6
	az = k
Q:
	aA = ax
	Z = b9
	aB = ca
	cb = b5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto S
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ay)))
	cc = *(*int32)(unsafe.Add(a, uint32(Z+dE)))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	E = cc
	cd = base.B2i32(dF != 128)
T:
	if cd != 0 {
		goto U
	}
	ce = 1
V:
	if ce != 0 {
		goto W
	}
X:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 8) != 0 {
		goto Y
	}
f:
	dL = m.G1
	if dL == 0 {
		goto Z
	}
b:
	dN = m.G1
	if dN == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
h:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 60
	ck = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = cl
	f = cz
	i = cm
	d = cn
	a3 = co
	a4 = cp
	a5 = cq
	a6 = cr
	a7 = cs
	a8 = ct
	a9 = cu
	ba = cv
	bb = cw
	bc = cx
	aa = cy
	goto i
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = w
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = v
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 60
	m.StepsLeft = b
	return
j:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	l = cG
	goto k
l:
	cI = m.G0
	x = cI - 48
	m.G0 = x
	y = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	bd = 8
	j = *(*int32)(unsafe.Add(a, uint32(f+bd)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+60)))
	F = *(*int32)(unsafe.Add(a, uint32(ab+bd)))
	n = *(*int32)(unsafe.Add(a, uint32(d+112)))
	be = F + n<<2
	cJ = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(cJ) <= uint32(j) {
		goto ac
	}
	bi = n - 8
	if uint32(n) < uint32(bi) {
		goto ad
	}
	I = bi
ae:
	ae = n
	aG = be - 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = base.B2i32(uint32(ae) <= uint32(I))
	if uint32(ae) <= uint32(I) {
		aI = cM
		aJ = I
		goto d
	}
	aH = ae - 1
	bj = *(*int32)(unsafe.Add(a, uint32(aG)))
	cN = base.B2i32(uint32(j) < uint32(bj))
	if uint32(j) < uint32(bj) {
		ae = aH
		aG = aG - 4
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = aH
	J = cN
	K = I
	L = aH + y
c:
	cR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(f+24)))
	cS = base.B2i32(al == ak)
	if al == ak {
		aM = cS
		am = ak
		goto g
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	bo = base.B2i32(bn != 140)
	if bn != 140 {
		aM = bo
		am = ak
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(al+24)))
	aM = bo
	am = base.B2i32(cT != 0)
g:
	bp = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bq = f + 16
	cU = *(*int32)(unsafe.Add(a, uint32(bq)))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = cU<<(uint(aN)%32) | aN
	br = 3
	if bp != 0 {
		goto ag
	}
	bs = aN
ah:
	if am != 0 {
		goto ai
	}
	bt = bs
aj:
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = bt
	an = x + 32
	aO = aM
	aP = J
	aQ = K
	o = x
	aR = am
	k = bq
	N = L
	ao = bp
	O = cR
	goto m
d:
	af = x + 40
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	bk = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	ag = 0
	aK = cO - 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(uint32(aK-ag)>>1) + ag
	ai = *(*int32)(unsafe.Add(a, uint32(bk+ah<<2)))
	if j == ai {
		goto al
	}
	cP = base.B2i32(uint32(ai) < uint32(j))
	if uint32(ai) < uint32(j) {
		goto am
	}
	aj = ag
an:
	if uint32(ai) < uint32(j) {
		goto ao
	}
	aL = ah - 1
ap:
	if uint32(aj) <= uint32(aL) {
		ag = aj
		aK = aL
		goto ak
	}
	bl = aj - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = bl + y
	cQ = *(*int32)(unsafe.Add(a, uint32(bk+bl<<2)))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = j - cQ
aq:
	bm = *(*int32)(unsafe.Add(a, uint32(x)+40))
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bm - y
	J = aI
	K = aJ
	L = bm
	goto c
ac:
	aC = n + 1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(aC) < uint32(ac) {
		goto ar
	}
as:
	J = F
	K = ac
	L = n + y
	goto c
at:
	bf = n + 9
	if uint32(bf) < uint32(ac) {
		goto au
	}
	ad = ac
av:
	if uint32(ad) <= uint32(aC) {
		aI = F
		aJ = ad
		goto d
	}
	G = ad - 1
	H = n
	aD = F + n<<2 + 4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(j) < uint32(aE) {
		goto ax
	}
	bg = base.B2i32(aE != j)
	if bg == 0 {
		goto ay
	}
	aF = H + 1
	cL = base.B2i32(G != aF)
	if G != aF {
		H = aF
		aD = aD + 4
		goto aw
	}
	aI = cL
	aJ = G
	goto d
ar:
	cK = *(*int32)(unsafe.Add(a, uint32(aC<<2+F)))
	if uint32(cK) <= uint32(j) {
		goto at
	}
	goto as
au:
	ad = bf
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = H
	J = aE
	K = G
	L = H + y
	goto c
ay:
	bh = H + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bh
	J = bg
	K = G
	L = bh + y
	goto c
ad:
	I = 0
	goto ae
al:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = y + ah
	goto aq
am:
	aj = ah + 1
	goto an
ao:
	aL = aK
	goto ap
ag:
	bs = br
	goto ah
ai:
	bt = br
	goto aj
n:
	m.StepsLeft = b - 1
	cW = Fn6655(m, h, N, O, 49, 2, an)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		p = f
		q = an
		r = aO
		s = aP
		t = aQ
		u = k
		v = aa
		w = 0
		goto a
	}
	P = cW
	goto o
p:
	bv = P + 8
	bw = i + 12
	aS = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aS
	*(*int32)(unsafe.Add(a, uint32(bw))) = P
	bx = aS + 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = P
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = base.B2i32(cZ == 0)
	aT = bx
	aU = aS
	aV = bv
	goto q
r:
	if ap != 0 {
		bM = ap
		S = aT
		T = aU
		U = aV
		z = aa
		goto B
	}
	by = 0
	bz = by
	bA = by
	Q = f + 20
	goto s
u:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	bD = *(*int32)(unsafe.Add(a, uint32(c2+B)))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	C = bD
	D = base.B2i32(c3 != 128)
	goto v
w:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(l == 1) != 0 {
		goto az
	}
aA:
	c7 = m.G1
	if c7 == 0 {
		goto e
	}
	goto x
az:
	m.StepsLeft = b - 1
	Fn6968(m, h, C, i, d)
	a = m.M
	b = m.StepsLeft
	bF = 1
	c6 = m.G1
	if c6 == bF {
		p = f
		q = B
		r = R
		s = C
		t = Q
		u = k
		v = D
		w = bF
		goto a
	}
	goto aA
y:
	m.StepsLeft = b - 1
	Fn6962(m, h, C, i, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		p = f
		q = B
		r = R
		s = C
		t = Q
		u = k
		v = D
		w = 2
		goto a
	}
	goto e
z:
	bG = B + 4
	aq = R + 1
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	bI = base.B2i32(uint32(aq) < uint32(bH))
	if uint32(aq) < uint32(bH) {
		B = bG
		R = aq
		bB = bI
		bC = D
		goto t
	}
	bJ = bG
	bK = aq
	bL = bI
	goto A
C:
	V = bM
	goto D
E:
	bN = db
	goto F
G:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	ar = f
aC:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(l == 3) != 0 {
		goto aD
	}
aE:
	di = m.G1
	if di == 0 {
		goto b
	}
	A = ar
aF:
	dj = m.G1
	if dj == 0 {
		goto aG
	}
	aW = V
aH:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 4) != 0 {
		goto aI
	}
	W = aW
aJ:
	do = m.G1
	if do == 0 {
		goto aK
	}
	X = W
	as = S
	at = T
	au = U
aL:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 5) != 0 {
		goto aM
	}
aN:
	dt = m.G1
	if dt == 0 {
		ax = A
		b3 = X
		b4 = as
		b5 = at
		b6 = au
		goto O
	}
	av = A
	bV = X
	aY = as
	aZ = at
	a0 = au
	goto H
aB:
	if ao != 0 {
		A = f
		goto aF
	}
	bO = 24
	de = *(*int32)(unsafe.Add(a, uint32(f+bO)))
	df = *(*int32)(unsafe.Add(a, uint32(de+bO)))
	ar = df
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn6968(m, h, ar, i, d)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		p = ar
		q = V
		r = S
		s = T
		t = U
		u = k
		v = z
		w = 3
		goto a
	}
	goto aE
aG:
	dk = *(*int32)(unsafe.Add(a, uint32(A+28)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 7
	bP = 1
	bQ = dk<<(uint(bP)%32) | bP
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	aW = bQ
	goto aH
aI:
	m.StepsLeft = b - 1
	dm = Fn6655(m, h, N, O, 49, 2, o)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		p = A
		q = aW
		r = S
		s = T
		t = U
		u = k
		v = z
		w = 4
		goto a
	}
	W = dm
	goto aJ
aK:
	bR = W + 8
	bS = i + 12
	aX = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aX
	*(*int32)(unsafe.Add(a, uint32(bS))) = W
	bT = aX + 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = W
	bU = 24
	dp = *(*int32)(unsafe.Add(a, uint32(A+bU)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+bU)))
	X = dq
	as = bT
	at = aX
	au = bR
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn6968(m, h, X, i, d)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		p = A
		q = X
		r = as
		s = at
		t = au
		u = k
		v = z
		w = 5
		goto a
	}
	goto aN
I:
	if ao == 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(av+28)))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 5
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dv<<(uint(bW)%32) | bW
	aw = o + 16
	goto J
K:
	m.StepsLeft = b - 1
	dx = Fn6655(m, h, N, O, 49, 2, aw)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		p = av
		q = aw
		r = aY
		s = aZ
		t = a0
		u = k
		v = z
		w = 6
		goto a
	}
	Y = dx
	goto L
M:
	bX = Y + 8
	bY = i + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = a1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Y
	bZ = a1 + 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Y
	b0 = bZ
	b1 = a1
	b2 = bX
	goto N
P:
	b7 = ax + 28
	dB = *(*int32)(unsafe.Add(a, uint32(b7)))
	if dB == 0 {
		goto b
	}
	b8 = 0
	b9 = b8
	ca = b8
	ay = ax + 32
	az = b7
	goto Q
S:
	E = cb
	cd = aA
	goto T
U:
	ce = dC
	goto V
W:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(l == 7) != 0 {
		goto aO
	}
aP:
	dI = m.G1
	if dI == 0 {
		goto f
	}
	goto X
aO:
	m.StepsLeft = b - 1
	Fn6968(m, h, E, i, d)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		p = aA
		q = Z
		r = aB
		s = E
		t = ay
		u = az
		v = z
		w = 7
		goto a
	}
	goto aP
Y:
	m.StepsLeft = b - 1
	Fn6962(m, h, E, i, d)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		p = aA
		q = Z
		r = aB
		s = E
		t = ay
		u = az
		v = z
		w = 8
		goto a
	}
	goto f
Z:
	a2 = aB + 1
	cf = *(*int32)(unsafe.Add(a, uint32(az)))
	dM = base.B2i32(uint32(a2) < uint32(cf))
	if uint32(a2) < uint32(cf) {
		aA = dM
		Z = Z + 4
		aB = a2
		cb = E
		goto R
	}
	goto b
aa:
	m.G0 = o + 48
	goto ab
}
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, gJ, gK, gL, gM, gN, B, gO, gP, gQ, gR, gS, gT, gU, t, v int32
	var dI, dJ, bJ, bK, bL, gV, gW, gX, gY, gZ, g0, g1, d, g2, g3, dK int32
	var az, c, g4, bM, dL, g5, dM, bN, dN, g6, dO, dP, bO, bP, Z, aA int32
	var g7, dQ, bQ, g8, g9, ha, hb, hc, dR, hd, he, I, dS, hf, hg, hh int32
	var hi, hj, hk, hl, bR, hm, dT, aB, dU, hn, aC, ho, dV, hp, hq, bS int32
	var hr, aa, dW, hs, ht, bT, hu, hv, dX, hw, dY, hx, dZ, d0, d1, hy int32
	var hz, hA, hB, hC, hD, d2, hE, hF, hG, bU, hH, bV, hI, bW, d3, d4 int32
	var aD, bX, bY, bZ, b0, hJ, hK, hL, hM, hN, hO, b1, hP, hQ, hR, aE int32
	var b2, b3, hS, hT, hU, hV, hW, hX, hY, b4, hZ, d5, h0, h1, b5, h2 int32
	var d6, h3, h4, d7, d8, h5, h6, h7, h8, h9, ia, b6, ib, ic, id, d9 int32
	var ie, ig, ab, q, C, b7, b8, ih, ea, w, e, ii, eb, ec, ij, ed int32
	var ik, b9, ca, cb, x, il, cc, im, in, io, ip, iq, cd, ir, is, it int32
	var u, ee, ef, iu, iv, iw, ix, iy, iz, iA, ac, iB, iC, eg, aF, J int32
	var iD, iE, iF, ad, iG, eh, iH, ei, iI, iJ, ce, iK, ae, iL, ej, iM int32
	var ek, iN, cf, iO, aG, iP, iQ, iR, el, iS, iT, em, aH, en, iU, iV int32
	var iW, eo, iX, aI, aJ, aK, iY, iZ, i0, i1, i2, i3, cg, i4, i5, i6 int32
	var ep, i7, ch, i8, ci, i9, aL, cj, ja, jb, jc, ck, jd, eq, je, aM int32
	var f, jf, af, jg, jh, ji, jj, jk, K, jl, jm, jn, jo, jp, jq, aN int32
	var aO, cl, cm, cn, co, jr, js, jt, ju, jv, jw, jx, cp, jy, er, jz int32
	var jA, aP, jB, jC, es, cq, et, eu, ev, y, ag, aQ, cr, ew, ex, jD int32
	var ey, jE, jF, jG, ez, cs, jH, eA, eB, eC, eD, eE, eF, eG, jI, jJ int32
	var jK, jL, jM, jN, L, jO, jP, jQ, eH, jR, ct, jS, aR, jT, jU, jV int32
	var aS, jW, N, jX, jY, jZ, j0, j1, O, j2, j3, j4, j5, j6, j7, P int32
	var cu, eI, eJ, aT, aU, j8, j9, ka, kb, kc, kd, ke, aV, kf, kg, eK int32
	var eL, aW, ah, kh, eM, ki, kj, aX, kk, ai, kl, km, eN, kn, aY, ko int32
	var eO, cv, cw, kp, kq, kr, ks, kt, eP, eQ, ku, kv, kw, cx, cy, cz int32
	var cA, cB, kx, ky, kz, kA, kB, kC, Q, kD, kE, kF, kG, kH, cC, eR int32
	var R, aZ, D, a0, kI, eS, cD, kJ, kK, kL, kM, kN, kO, eT, kP, kQ int32
	var cE, a1, kR, kS, kT, kU, kV, kW, kX, eU, kY, kZ, eV, k0, eW, k1 int32
	var k2, k3, k4, k5, k6, k7, k8, eX, k9, la, lb, lc, ld, eY, le, eZ int32
	var cF, lf, e0, e1, e2, e3, e4, lg, lh, li, e5, a2, a3, S, lj, cG int32
	var lk, ll, lm, ln, lo, aj, lp, lq, lr, ls, lt, a4, a5, cH, cI, cJ int32
	var lu, lv, lw, lx, ly, lz, lA, cK, lB, e6, e7, lC, lD, ak, lE, lF int32
	var e8, e9, lG, lH, fa, lI, fb, fc, lJ, fd, fe, lK, lL, lM, lN, lO int32
	var lP, al, lQ, lR, lS, ff, lT, a6, lU, am, lV, a7, E, lW, cL, lX int32
	var lY, lZ, a8, a9, l3, l4, fg, an, ba, ao, l5, l6, l7, bb, l8, l9 int32
	var ma, fh, ap, aq, T, mb, fi, mc, md, me, mf, mg, cM, mh, mi, mj int32
	var bc, F, fj, mk, ml, mm, mn, mo, mp, mq, bd, mr, ms, cN, r, mt int32
	var fk, cO, mu, fl, mv, mw, be, mx, my, mz, bf, mA, mB, fm, mC, cP int32
	var mD, bg, cQ, mE, mF, mG, fn, mH, cR, cS, cT, mI, mJ, mK, mL, mM int32
	var mN, cU, mO, mP, mQ, fo, mR, bh, mS, mT, U, mU, fp, fq, mV, mW int32
	var mX, mY, mZ, bi, m0, m1, m2, m3, bj, bk, bl, cV, m4, m5, m6, m7 int32
	var m8, m9, na, cW, nb, fr, nc, nd, cX, fs, ne, cY, nf, ng, ft, nh int32
	var fu, ni, fv, fw, fx, nj, nk, nl, nm, nn, no, bm, np, nq, nr, fy int32
	var ns, z, nt, bn, bo, nu, nv, nw, fz, nx, ny, nz, ar, G, bp, nA int32
	var cZ, nB, nC, nD, nE, nF, c0, nG, nH, nI, o, fA, fB, nJ, nK, nL int32
	var nM, nN, nO, nP, c1, nQ, nR, nS, nT, nU, nV, nW, fC, nX, fD, nY int32
	var fE, bq, br, nZ, n0, bs, n1, fF, n2, fG, n3, fH, c2, c3, n4, n5 int32
	var c4, n6, fI, n7, fJ, fK, fL, fM, n8, n9, oa, ob, oc, od, c5, oe int32
	var of, og, oh, oi, c6, fN, bt, bu, oj, c7, ok, ol, om, on, oo, c8 int32
	var op, oq, or, A, fO, c9, os, ot, ou, ov, ow, ox, oy, as, oz, oA int32
	var bv, oB, fP, oC, oD, s, oE, fQ, oF, oG, fR, at, oH, oI, fS, oJ int32
	var oK, bw, oL, oM, oN, oO, oP, oQ, oR, oS, bx, by, bz, bA, oT, oU int32
	var oV, oW, oX, oY, da, oZ, o0, o1, fT, o2, bB, o3, bC, o4, o5, o6 int32
	var o7, o8, db, o9, pa, pb, V, fU, fV, pc, pd, pe, pf, pg, ph, pi int32
	var fW, pj, pk, pl, fX, pm, dc, dd, fY, pn, po, de, pp, fZ, f0, pq int32
	var pr, ps, pt, pu, pv, pw, px, py, df, pz, pA, pB, pC, pD, f1, W int32
	var au, av, pE, aw, pF, dg, pG, pH, pI, pJ, pK, dh, pL, pM, pN, p int32
	var f2, f3, pO, pP, pQ, pR, pS, pT, pU, di, pV, pW, pX, pY, pZ, p0 int32
	var p1, f4, p2, f5, p3, f6, bD, bE, p4, p5, bF, p6, f7, p7, f8, p8 int32
	var f9, dj, dk, p9, qa, dl, qb, ga, qc, gb, gc, gd, ge, qd, qe, qf int32
	var qg, qh, qi, dm, qj, qk, ql, qm, qn, bG, qo, qp, qq, qr, qs, dn int32
	var qt, qu, qv, X, gf, gg, qw, qx, qy, qz, qA, qB, qC, gh, qD, qE int32
	var qF, gi, qG, do, dp, gj, qH, qI, dq, qJ, gk, gl, qK, qL, qM, qN int32
	var qO, qP, qQ, qR, qS, dr, qT, qU, qV, qW, qX, gm, qY, ds, qZ, q0 int32
	var q1, q2, q3, q4, q5, q6, dt, q7, q8, q9, ra, rb, rc, rd, re, gn int32
	var rf, rg, rh, ri, rj, rk, rl, gp, rm, rn, ro, rp, rq, rr, rs, bH int32
	var du, dv, dw, dx, rt, gq, ru, rv, rw, rx, ry, dy, rz, rA, rB, bI int32
	var dz, dA, rC, rD, rE, rF, rG, rH, rI, dB, rJ, gr, rK, rL, dC, rM int32
	var gs, rN, rO, gt, gu, rP, rQ, rR, rS, rT, rU, dD, rV, rW, rX, rY int32
	var rZ, gv, gw, gx, dE, gy, r0, dF, r1, r2, r3, r4, r5, gz, r6, r7 int32
	var ax, gA, r8, r9, sa, sb, sc, sd, se, dG, sf, sg, gB, ay, gC, sh int32
	var si, gD, sj, sk, sl, sm, dH, sn, gE, so, sp, gF, gG, sq, sr, ss int32
	var st, su, sv, gH, sw, sx, sy, sz, sA, g, h, i, j, k, l, n int32
	var sB, sC, sD, sE, sF, sG, H, sH, sI, sJ int32
	var gI int64
	_, _, _ = oQ, pq, qK
	Y = 0
	gJ = m.G1
	if gJ == 2 {
		goto M
	}
	t = l0
	v = l1
	dI = l2
	dJ = Y
	bJ = Y
	bK = Y
	bL = Y
N:
	gV = m.G1
	if gV == 2 {
		goto O
	}
	d = Y
P:
	g2 = m.G1
	if g2 == 0 {
		goto Q
	}
	az = dI
	c = dJ
R:
	g4 = m.G1
	if g4 == 0 {
		goto S
	}
	bO = az
	bP = bJ
	Z = bK
	aA = bL
T:
	g7 = m.G1
	dQ = 0
	if base.B2i32(g7 == dQ)|base.B2i32(d == dQ) != 0 {
		goto U
	}
	bV = bP
V:
	hI = m.G1
	if hI == 0 {
		goto W
	}
	d3 = t
	d4 = bO
X:
	aD = d3
	bX = d4
	bY = bV
	bZ = Z
	b0 = aA
Y:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(d == 1) != 0 {
		goto Z
	}
aa:
	ig = m.G1
	if ig == 0 {
		goto ab
	}
	ab = aD
	q = bX
	C = bY
	b7 = bZ
	b8 = b0
l:
	ih = m.G1
	if ih == 0 {
		goto ac
	}
	w = b7
	e = b8
ad:
	ii = m.G1
	if ii == 0 {
		goto ae
	}
	cb = ab
	x = C
af:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 2) != 0 {
		goto ag
	}
	ch = cb
ah:
	i8 = m.G1
	if i8 == 0 {
		goto ai
	}
	aL = ch
	cj = v
aj:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 3) != 0 {
		goto ak
	}
	ck = aL
al:
	jd = m.G1
	if jd == 0 {
		goto am
	}
	aM = ck
	f = cj
an:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(d == 4) != 0 {
		goto ao
	}
	ct = aM
ap:
	jS = m.G1
	if jS == 0 {
		goto aq
	}
	aR = ct
ar:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(d == 5) != 0 {
		goto as
	}
at:
	jV = m.G1
	if jV != 0 {
		goto au
	}
	aS = c + 24
av:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(d == 6) != 0 {
		goto aw
	}
ax:
	kH = m.G1
	if kH == 0 {
		goto ay
	}
	R = aS
	aZ = q
	D = x
	a0 = w
az:
	kI = m.G1
	if kI == 0 {
		goto aA
	}
	cD = aZ
aB:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
aD:
	ld = m.G1
	if ld == 0 {
		goto aE
	}
	eY = cD
aF:
	le = m.G1
	if le != 0 {
		goto aG
	}
	eZ = 1
aH:
	cF = eZ
aI:
	lf = m.G1
	if lf == 0 {
		goto aJ
	}
	e2 = D
aK:
	e3 = cF
	e4 = e2
aL:
	lg = m.G1
	if lg == 0 {
		goto aM
	}
	a2 = e3
	a3 = e4
	S = a0
aN:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d == 8) != 0 {
		goto aO
	}
	a6 = a2
aP:
	lU = m.G1
	if lU != 0 {
		goto aQ
	}
	am = base.B2i32(a6 != 2)
aR:
	lV = m.G1
	if lV == 0 {
		goto aS
	}
	a7 = R
	E = a6
aT:
	lW = m.G1
	if lW == 0 {
		goto aU
	}
	an = a7
	ba = am
	ao = S
aV:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(d == 9) != 0 {
		goto aW
	}
	bb = ba
aX:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(d == 10) != 0 {
		goto aY
	}
	fh = an
aZ:
	ap = fh
	aq = bb
	T = ao
e:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(d == 11) != 0 {
		goto a0
	}
	bh = ap
a1:
	mS = m.G1
	if mS == 0 {
		goto a2
	}
	U = aq
a3:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(d == 12) != 0 {
		goto a4
	}
	z = T
a5:
	nt = m.G1
	if nt == 0 {
		goto a6
	}
	bn = bh
	bo = E
a7:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(d == 13) != 0 {
		goto a8
	}
	fz = bn
a9:
	nx = m.G1
	if nx == 0 {
		goto ba
	}
	ar = fz
	G = bo
	bp = U
bb:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(d == 14) != 0 {
		goto bc
	}
bd:
	oi = m.G1
	if oi == 0 {
		goto be
	}
	bt = ar
	bu = bp
bf:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(d == 15) != 0 {
		goto bg
	}
	bB = bt
bh:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(d == 16) != 0 {
		goto bi
	}
bj:
	pD = m.G1
	if pD == 0 {
		goto bk
	}
	f1 = bB
	W = G
	au = bu
	av = z
bl:
	pE = m.G1
	if pE != 0 {
		goto bm
	}
	aw = c + 24
bn:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(d == 17) != 0 {
		goto bo
	}
bp:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(d == 18) != 0 {
		goto bq
	}
br:
	qX = m.G1
	if qX == 0 {
		goto bs
	}
	ds = aw
bt:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(d == 19) != 0 {
		goto bu
	}
bv:
	rs = m.G1
	if rs == 0 {
		goto bw
	}
	bH = ds
	du = f
	dv = W
	dw = au
	dx = av
bx:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(d == 20) != 0 {
		goto by
	}
bz:
	rZ = m.G1
	if rZ == 0 {
		goto bA
	}
	gv = bH
	gw = du
	gx = dv
	dE = dw
	gy = dx
bB:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(d == 21) != 0 {
		goto bC
	}
bD:
	sA = m.G1
	if sA == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 28
	gN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(B)))
	gP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = gO
	v = gU
	dI = gP
	dJ = gQ
	bJ = gR
	bK = gS
	bL = gT
	goto N
a:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = n
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = l
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 28
	m.StepsLeft = b
	return 0
O:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	d = g1
	goto P
Q:
	g3 = m.G0
	dK = g3 - 240
	m.G0 = dK
	az = base.B2i32(t <= 0)
	c = dK
	goto R
S:
	if az != 0 {
		aD = t
		bX = az
		bY = bJ
		bZ = bK
		b0 = bL
		goto Y
	}
	bM = 2
	dL = *(*int32)(unsafe.Add(a, uint32(t<<(uint(bM)%32)+v-4)))
	g5 = m.G0
	dM = 16
	bN = g5 - dM
	m.G0 = bN
	m.StepsLeft = b - 1
	dN = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dN
	g6 = *(*int32)(unsafe.Add(a, uint32(dN+8)))
	m.StepsLeft = b - 1
	dO = Fn10683(m, g6)
	a = m.M
	b = m.StepsLeft
	m.G0 = bN + dM
	dP = base.B2i32(dO == 0)
	if dO == 0 {
		ab = t
		q = t
		C = bM
		b7 = dL
		b8 = dP
		goto l
	}
	bO = t
	bP = bM
	Z = dL
	aA = dP
	goto T
U:
	bQ = 0
	g8 = m.G1
	if g8 == 2 {
		goto bF
	}
	I = Z
	dS = bQ
bG:
	hf = m.G1
	if hf == 2 {
		goto bH
	}
	bR = bQ
bI:
	hm = m.G1
	if hm == 0 {
		goto bJ
	}
	aB = dS
	dU = bQ
bK:
	hn = m.G1
	if hn == 0 {
		goto bL
	}
	aC = aB
bM:
	ho = m.G1
	dV = 0
	if base.B2i32(ho == dV)|base.B2i32(bR == dV) != 0 {
		goto bN
	}
	bS = I
bO:
	hr = m.G1
	if hr == 0 {
		goto bP
	}
	aa = bS
	dW = aC
bQ:
	hs = m.G1
	if hs == 0 {
		goto bR
	}
	bT = dW
bS:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bR == 1) != 0 {
		goto bT
	}
	dY = aa
bU:
	hx = m.G1
	if hx == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	hH = m.G1
	if hH == 1 {
		g = t
		h = v
		i = bO
		j = bP
		k = Z
		l = aA
		n = 0
		goto a
	}
	bV = bU
	goto V
bF:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 8
	hc = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(dR)))
	he = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	I = hd
	dS = he
	goto bG
m:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = d1
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = dZ
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 8
	bU = 0
	goto f
bH:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	bR = hl
	goto bI
bJ:
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = dT
	dU = dT & 32768
	goto bK
bL:
	if dU != 0 {
		aa = I
		dW = aB
		goto bQ
	}
	aC = int32(uint32(aB)>>16) & 15
	goto bM
bN:
	m.StepsLeft = b - 1
	hp = Fn5876(m, I, aC)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		dZ = I
		d0 = aC
		d1 = 0
		goto m
	}
	bS = hp
	goto bO
bP:
	bU = bS
	goto f
bR:
	ht = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bT = ht
	goto bS
bT:
	m.StepsLeft = b - 1
	hv = Fn5876(m, aa, bT)
	a = m.M
	b = m.StepsLeft
	dX = 1
	hw = m.G1
	if hw == dX {
		dZ = aa
		d0 = bT
		d1 = dX
		goto m
	}
	dY = hv
	goto bU
bV:
	bU = dY
	goto f
W:
	bW = t - 1
	if bW != 0 {
		ab = t
		q = bW
		C = bV
		b7 = Z
		b8 = aA
		goto l
	}
	d3 = 0
	d4 = bW
	goto X
Z:
	hK = m.G1
	if hK == 2 {
		goto bW
	}
	aE = aD
	b2 = 1
	b3 = -1
bX:
	hS = m.G1
	if hS == 2 {
		goto bY
	}
	b4 = 0
bZ:
	hZ = m.G1
	d5 = 0
	if base.B2i32(hZ == d5)|base.B2i32(b4 == d5) != 0 {
		goto b0
	}
	b5 = aE
b1:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(b4 == 1) != 0 {
		goto b2
	}
b3:
	h4 = m.G1
	if h4 == 0 {
		goto b4
	}
b5:
	d9 = 1
	ie = m.G1
	if ie == d9 {
		g = aD
		h = v
		i = bX
		j = bY
		k = bZ
		l = b0
		n = d9
		goto a
	}
	goto aa
bW:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 12
	hO = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(b1)))
	hQ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	aE = hP
	b2 = hQ
	b3 = hR
	goto bX
n:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = d8
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = d7
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b3
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto b5
bY:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	b4 = hY
	goto bZ
b0:
	m.StepsLeft = b - 1
	h0 = Fn10703(m, aE, b2, b3)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		d7 = aE
		d8 = 0
		goto n
	}
	b5 = h0
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5130(m, b5)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	h3 = m.G1
	if h3 == d6 {
		d7 = b5
		d8 = d6
		goto n
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ea
	w = ea
	e = base.B2i32(uint32(q) <= 1)
	goto ad
ae:
	if e != 0 {
		b9 = ab
		ca = C
		goto o
	}
	eb = 2
	if C == eb {
		goto b6
	}
	ec = 1
b7:
	if uint32(ec) < uint32(q) {
		bH = ab
		du = v
		dv = q
		dw = C
		dx = w
		goto bx
	}
	ij = base.B2i32(q != 2)
	if q != 2 {
		b9 = ij
		ca = C
		goto o
	}
	ed = v + 4
	ik = *(*int32)(unsafe.Add(a, uint32(ed)))
	b9 = ed
	ca = ik
o:
	cb = b9
	x = ca
	goto af
b6:
	ec = eb
	goto b7
ag:
	cc = 0
	im = m.G1
	if im == 2 {
		goto b8
	}
	u = w
	ee = cc
	ef = cc
b9:
	iu = m.G1
	if iu == 2 {
		goto ca
	}
	ac = cc
cb:
	iB = m.G1
	if iB == 0 {
		goto cc
	}
	aF = ee
	J = ef
cd:
	iD = m.G1
	if iD == 0 {
		goto ce
	}
	ad = aF
cf:
	iG = m.G1
	if ad != 0 {
		goto cg
	}
	eh = 1
ch:
	if eh != 0 {
		goto ci
	}
	ae = ad
cj:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(ac == 1) != 0 {
		goto ck
	}
	cf = u
cl:
	iO = m.G1
	if iO == 0 {
		goto cm
	}
	aG = cf
cn:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(ac == 2) != 0 {
		goto co
	}
	el = aG
cp:
	iS = m.G1
	if iS == 0 {
		goto cq
	}
	em = el
cr:
	aH = em
	en = ae
cs:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(ac == 3) != 0 {
		goto ct
	}
	eo = aH
cu:
	iX = m.G1
	if iX == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i7 = m.G1
	if i7 == 1 {
		g = cb
		h = v
		i = q
		j = x
		k = w
		l = e
		n = 2
		goto a
	}
	ch = ep
	goto ah
b8:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(cd)))
	is = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	it = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	u = ir
	ee = it
	ef = is
	goto b9
b:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = aK
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aI
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = J
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	ep = 0
	goto p
ca:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	ac = iA
	goto cb
cc:
	iC = m.G0
	eg = iC - 16
	m.G0 = eg
	aF = base.B2i32(u == 0)
	J = eg
	goto cd
ce:
	if aF != 0 {
		goto q
	}
	if u&3 != 0 {
		goto q
	}
	iE = *(*int32)(unsafe.Add(a, uint32(u)))
	if iE&31 == 5 {
		aH = u
		en = aF
		goto cs
	}
q:
	iF = *(*int32)(unsafe.Add(a, _consts[40]))
	ad = iF
	goto cf
cg:
	eh = iG
	goto ch
ci:
	iH = m.G1
	ei = 0
	if base.B2i32(iH == ei)|base.B2i32(ac == ei) != 0 {
		goto cw
	}
	ce = ad
cx:
	iK = m.G1
	if iK == 0 {
		goto cy
	}
cz:
	ae = ce
	goto cj
cw:
	m.StepsLeft = b - 1
	iI = Fn9860(m, 16857283, 7)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		aI = u
		aJ = ad
		aK = 0
		goto b
	}
	ce = iI
	goto cx
cy:
	*(*int32)(unsafe.Add(a, _consts[40])) = ce
	goto cz
ck:
	ej = 0
	m.StepsLeft = b - 1
	iM = Fn10918(m, u, ae, ej, ej, u)
	a = m.M
	b = m.StepsLeft
	ek = 1
	iN = m.G1
	if iN == ek {
		aI = u
		aJ = ae
		aK = ek
		goto b
	}
	cf = iM
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cf
	aG = J + 12
	goto cn
co:
	m.StepsLeft = b - 1
	iQ = Fn9482(m, aG)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		aI = aG
		aJ = ae
		aK = 2
		goto b
	}
	el = iQ
	goto cp
cq:
	iT = *(*int32)(unsafe.Add(a, uint32(J)+12))
	em = iT
	goto cr
ct:
	m.StepsLeft = b - 1
	iV = Fn5317(m, aH)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		aI = aH
		aJ = en
		aK = 3
		goto b
	}
	eo = iV
	goto cu
cv:
	m.G0 = J + 16
	ep = eo
	goto p
ai:
	ci = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ci
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aL = i9
	cj = ci
	goto aj
ak:
	m.StepsLeft = b - 1
	jb = Fn9387(m, aL)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		g = aL
		h = cj
		i = q
		j = x
		k = w
		l = e
		n = 3
		goto a
	}
	ck = jb
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ck
	eq = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eq
	je = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aM = je
	f = eq
	goto an
ao:
	af = 0
	jg = m.G1
	if jg == 2 {
		goto cA
	}
	aN = f
	aO = aM
	cl = af
	cm = af
	cn = af
	co = af
cB:
	jr = m.G1
	if jr == 2 {
		goto cC
	}
	cp = af
cD:
	jy = m.G1
	er = 0
	if base.B2i32(jy == er)|base.B2i32(cp == er) != 0 {
		goto cE
	}
	aP = cm
cF:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto cG
	}
	es = aN + 8
	cq = *(*int32)(unsafe.Add(a, uint32(es)))
	et = 28
	eu = cq - et
	ev = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	y = cq
	ag = ev
	aQ = eu
	cr = es
	ew = base.B2i32(uint32(ev+et) < uint32(eu))
cH:
	if ew != 0 {
		goto cI
	}
	ex = 1
cJ:
	if ex != 0 {
		goto cK
	}
cL:
	jG = m.G1
	if jG == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jR = m.G1
	if jR == 1 {
		g = aM
		h = f
		i = q
		j = x
		k = w
		l = e
		n = 4
		goto a
	}
	ct = eH
	goto ap
cA:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 24
	jk = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(K)))
	jm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(K)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(K)+20))
	jq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aN = jl
	aO = jq
	cl = jm
	cm = jn
	cn = jo
	co = jp
	goto cB
s:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = eG
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = eB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = eC
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = eF
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 24
	eH = 0
	goto r
cC:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 4
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	cp = jx
	goto cD
cE:
	m.StepsLeft = b - 1
	jz = Fn7001(m, aO)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		eB = aN
		eC = aO
		eD = cl
		eE = cm
		eF = co
		eG = 0
		goto s
	}
	aP = jz
	goto cF
cG:
	y = aN
	ag = aO
	aQ = cl
	cr = co
	ew = cn
	goto cH
cI:
	ex = jB
	goto cJ
cK:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(cp == 1) != 0 {
		goto cN
	}
cO:
	jF = m.G1
	if jF == 0 {
		goto cP
	}
	goto cL
cN:
	m.StepsLeft = b - 1
	Fn10700(m)
	a = m.M
	b = m.StepsLeft
	ey = 1
	jE = m.G1
	if jE == ey {
		eB = y
		eC = ag
		eD = aQ
		eE = aP
		eF = cr
		eG = ey
		goto s
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	ez = 8
	gI = 0
	*(*int64)(unsafe.Add(a, uint32(y-ez))) = gI
	cs = 12
	jH = *(*int32)(unsafe.Add(a, uint32(y+cs)))
	eA = ag + ez
	*(*int32)(unsafe.Add(a, uint32(eA))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(ag))) = gI
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	*(*int32)(unsafe.Add(a, uint32(y-cs))) = eA
	*(*int32)(unsafe.Add(a, uint32(y-20))) = aP
	*(*int32)(unsafe.Add(a, uint32(y-24))) = ag + cs
	*(*int32)(unsafe.Add(a, uint32(cr))) = aQ
	*(*int32)(unsafe.Add(a, uint32(y-16))) = jH
	eH = aP
	goto r
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ct
	aR = c + 188
	goto ar
as:
	m.StepsLeft = b - 1
	Fn7027(m, aR, x)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		g = aR
		h = f
		i = q
		j = x
		k = w
		l = e
		n = 5
		goto a
	}
	goto at
au:
	aS = aR
	goto av
aw:
	N = 0
	jX = m.G1
	if jX == 2 {
		goto cQ
	}
	P = aS
	cu = N
	eI = N
	eJ = N
	aT = N
	aU = N
cR:
	j8 = m.G1
	if j8 == 2 {
		goto cS
	}
	aV = N
cT:
	kf = m.G1
	if kf == 0 {
		goto cU
	}
	aW = eI
	ah = eJ
cV:
	kh = m.G1
	eM = 0
	if base.B2i32(kh == eM)|base.B2i32(aV == eM) != 0 {
		goto cW
	}
	aX = cu
cX:
	kk = m.G1
	if kk == 0 {
		goto cY
	}
	ai = P
cZ:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(aV == 1) != 0 {
		goto c0
	}
	aY = aX
c1:
	ko = m.G1
	if ko == 0 {
		goto c2
	}
	cv = aT
	cw = aU
c3:
	kp = m.G1
	if kp == 0 {
		goto c4
	}
c5:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(aV == 2) != 0 {
		goto c6
	}
c7:
	ks = m.G1
	if ks == 0 {
		goto c8
	}
c9:
	kt = m.G1
	if kt != 0 {
		goto da
	}
	eP = 1
db:
	eQ = eP
dc:
	ku = m.G1
	if ku == 0 {
		goto dd
	}
t:
	kv = m.G1
	if kv == 0 {
		goto de
	}
u:
	kG = m.G1
	if kG == 1 {
		g = aS
		h = f
		i = q
		j = x
		k = w
		l = e
		n = 6
		goto a
	}
	goto ax
cQ:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 24
	j1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(O)))
	j3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	j6 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	j7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = j2
	cu = j7
	eI = j3
	eJ = j4
	aT = j5
	aU = j6
	goto cR
g:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = cB
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = cA
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 24
	goto u
cS:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	aV = ke
	goto cT
cU:
	kg = m.G0
	eK = kg - 16
	m.G0 = eK
	eL = 0
	base.MemoryFill(m, P, eL, int32(160))
	aW = eL
	ah = eK
	goto cV
cW:
	m.StepsLeft = b - 1
	ki = Fn11466(m)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		cx = P
		cy = cu
		cz = aT
		cA = aU
		cB = 0
		goto g
	}
	aX = ki
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	ai = P + 8
	goto cZ
c0:
	m.StepsLeft = b - 1
	km = Fn11723(m)
	a = m.M
	b = m.StepsLeft
	eN = 1
	kn = m.G1
	if kn == eN {
		cx = ai
		cy = aX
		cz = aT
		cA = aU
		cB = eN
		goto g
	}
	aY = km
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY
	m.StepsLeft = b - 1
	eO = Fn7006(m)
	a = m.M
	b = m.StepsLeft
	cv = eO + 1
	cw = eO
	goto c3
c4:
	switch cv {
	case 0:
		goto t
	case 1:
		eQ = aW
		goto dc
	case 2:
		goto c9
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn4989(m, 16905096, ah)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		cx = ai
		cy = aY
		cz = cv
		cA = cw
		cB = 2
		goto g
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	eP = aW
	goto db
dd:
	m.StepsLeft = b - 1
	Fn11731(m, aY, eQ)
	a = m.M
	b = m.StepsLeft
	goto t
de:
	kw = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	Fn11730(m, kw, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + 16
	goto u
ay:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+188)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = int32(uint32(cC)>>9) & 1
	eR = base.I32_extend16_s(cC<<8) >> 14
	R = cC
	aZ = 0
	D = eR & 65535
	a0 = eR
	goto az
aA:
	switch D {
	case 0:
		cF = aZ
		goto aI
	case 1:
		eY = aZ
		goto aF
	default:
	}
	eS = base.B2i32(D == 65535)
	if D == 65535 {
		e3 = eS
		e4 = D
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	cD = eS
	goto aB
aC:
	kK = m.G1
	if kK == 2 {
		goto df
	}
	cE = 16905230
	a1 = c
dg:
	kR = m.G1
	if kR == 2 {
		goto dh
	}
	eU = 0
di:
	kY = m.G1
	if kY == 0 {
		goto dj
	}
dk:
	k0 = m.G1
	eW = 0
	if base.B2i32(k0 == eW)|base.B2i32(eU == eW) != 0 {
		goto dl
	}
dm:
	k2 = m.G1
	if k2 == 0 {
		goto dn
	}
do:
	lc = m.G1
	if lc == 1 {
		g = R
		h = f
		i = cD
		j = D
		k = a0
		l = e
		n = 7
		goto a
	}
	goto aD
df:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 8
	kO = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(kO)))
	kP = *(*int32)(unsafe.Add(a, uint32(eT)))
	kQ = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	cE = kP
	a1 = kQ
	goto dg
dp:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = 0
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cE
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = a1
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 8
	goto do
dh:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	eU = kX
	goto di
dj:
	kZ = m.G0
	eV = kZ - 16
	m.G0 = eV
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = a1
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn4987(m, cE, a1)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		goto dp
	}
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	eZ = eY
	goto aH
aJ:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cF != 0 {
		goto dq
	}
	e1 = -1
dr:
	*(*uint8)(unsafe.Add(a, uint32(e0+45))) = uint8(e1)
	e2 = e0
	goto aK
dq:
	e1 = 1
	goto dr
aM:
	lh = *(*int32)(unsafe.Add(a, uint32(c)+196))
	li = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if li != 0 {
		goto ds
	}
	e5 = 0
dt:
	a2 = c + 24
	a3 = lh
	S = e5
	goto aN
ds:
	e5 = c + 20
	goto dt
aO:
	cG = 0
	lk = m.G1
	if lk == 2 {
		goto du
	}
	a4 = a2
	a5 = a3
	cH = S
	cI = cG
	cJ = cG
dv:
	lu = m.G1
	if lu == 2 {
		goto dw
	}
	cK = cG
dx:
	lB = m.G1
	e6 = 0
	if base.B2i32(lB == e6)|base.B2i32(cK == e6) != 0 {
		goto dy
	}
	ak = cI
dz:
	lE = m.G1
	lF = m.G1
	if lF != 0 {
		goto dA
	}
	e8 = base.B2i32(ak != 2)
dB:
	if e8 != 0 {
		goto dC
	}
	e9 = 1
dD:
	if e9 != 0 {
		goto dE
	}
	fc = ak
dF:
	lJ = m.G1
	if lJ == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lT = m.G1
	if lT == 1 {
		g = R
		h = f
		i = a2
		j = a3
		k = S
		l = e
		n = 8
		goto a
	}
	a6 = ff
	goto aP
du:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 20
	lo = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = *(*int32)(unsafe.Add(a, uint32(aj)))
	lq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	lt = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a4 = lp
	a5 = lt
	cH = lq
	cI = lr
	cJ = ls
	goto dv
w:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = fe
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a4
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = fd
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = cJ
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 20
	ff = 0
	goto v
dw:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	cK = lA
	goto dx
dy:
	e7 = 0
	m.StepsLeft = b - 1
	lC = Fn6768(m, a4, a5, e7)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		fd = cI
		fe = e7
		goto w
	}
	ak = lC
	goto dz
dA:
	e8 = cJ
	goto dB
dC:
	e9 = lE
	goto dD
dE:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(cK == 1) != 0 {
		goto dH
	}
	fb = ak
dI:
	fc = fb
	goto dF
dH:
	m.StepsLeft = b - 1
	lH = Fn6771(m, a4, a5, cH)
	a = m.M
	b = m.StepsLeft
	fa = 1
	lI = m.G1
	if lI == fa {
		fd = ak
		fe = fa
		goto w
	}
	fb = lH
	goto dI
dG:
	ff = fc
	goto v
aQ:
	am = a3
	goto aR
aS:
	if am != 0 {
		f1 = R
		W = a6
		au = am
		av = S
		goto bl
	}
	a7 = base.B2i32(R&512 == 0)
	E = c + 56
	goto aT
aU:
	if a7 != 0 {
		ap = a7
		aq = am
		T = S
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	lX = *(*int32)(unsafe.Add(a, uint32(c)+96))
	lY = *(*int32)(unsafe.Add(a, uint32(lX+380)))
	lZ = *(*int32)(unsafe.Add(a, _consts[35]))
	a8 = *(*int32)(unsafe.Add(a, uint32(lZ+560)))
	a9 = lY - 1
	if a9 < 0 {
		ap = a8
		aq = a9
		T = cL
		goto e
	}
	if a8&-3 == 0 {
		ap = a8
		aq = a9
		T = cL
		goto e
	}
	l3 = *(*int32)(unsafe.Add(a, _consts[35]))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3+572)))
	if l4&8 != 0 {
		goto dJ
	}
	fg = a9
dK:
	an = a8
	ba = fg
	ao = cL
	goto aV
dJ:
	fg = 0
	goto dK
aW:
	m.StepsLeft = b - 1
	l6 = Fn10190(m, ba)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		g = an
		h = f
		i = E
		j = ba
		k = ao
		l = e
		n = 9
		goto a
	}
	bb = l6
	goto aX
aY:
	m.StepsLeft = b - 1
	l9 = Fn5910(m, an, ao, bb)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		g = an
		h = f
		i = E
		j = bb
		k = ao
		l = e
		n = 10
		goto a
	}
	fh = l9
	goto aZ
a0:
	fi = 0
	mc = m.G1
	if mc == 2 {
		goto dL
	}
	bc = 16941797
	F = 6
	fj = fi
dM:
	mk = m.G1
	if mk == 2 {
		goto dN
	}
	bd = fi
dO:
	mr = m.G1
	if mr == 0 {
		goto dP
	}
	r = fj
dQ:
	mt = m.G1
	if mt == 0 {
		goto dR
	}
	cO = bc
dS:
	mu = m.G1
	fl = 0
	if base.B2i32(mu == fl)|base.B2i32(bd == fl) != 0 {
		goto dT
	}
dU:
	mw = m.G1
	if mw == 0 {
		goto dV
	}
	be = cO
x:
	mx = m.G1
	if mx == 0 {
		goto dW
	}
	bf = be
dX:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(bd == 1) != 0 {
		goto dY
	}
	cP = bf
dZ:
	mD = m.G1
	if mD == 0 {
		goto d0
	}
	bg = cP
	cQ = F
d1:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(bd == 2) != 0 {
		goto d2
	}
	fn = bg
d3:
	mH = m.G1
	if mH == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mR = m.G1
	if mR == 1 {
		g = ap
		h = f
		i = E
		j = aq
		k = T
		l = e
		n = 11
		goto a
	}
	bh = fo
	goto a1
dL:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 12
	mg = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(cM)))
	mi = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	bc = mh
	F = mj
	fj = mi
	goto dM
h:
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = cT
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 4
	mN = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cR
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = r
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 12
	fo = 0
	goto y
dN:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	bd = mq
	goto dO
dP:
	ms = m.G0
	cN = ms - 32
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = 1610612736
	r = cN
	goto dQ
dR:
	if bc != 0 {
		be = bc
		goto x
	}
	fk = 17014558
	if F == 0 {
		be = fk
		goto x
	}
	cO = fk
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn4995(m, 16909577, 755, 16820398, 16952808)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		cR = cO
		cS = F
		cT = 0
		goto h
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	my = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = my
	mz = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+30)) = uint16(mz)
	bf = r + 4
	goto dX
dY:
	m.StepsLeft = b - 1
	mB = Fn9392(m, bf)
	a = m.M
	b = m.StepsLeft
	fm = 1
	mC = m.G1
	if mC == fm {
		cR = bf
		cS = F
		cT = fm
		goto h
	}
	cP = mB
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = cP
	bg = r + 4
	cQ = r + 30
	goto d1
d2:
	m.StepsLeft = b - 1
	mF = Fn9366(m, 20117808, bg, cQ)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		cR = bg
		cS = cQ
		cT = 2
		goto h
	}
	fn = mF
	goto d3
d4:
	m.G0 = r + 32
	fo = fn
	goto y
a2:
	mT = *(*int32)(unsafe.Add(a, uint32(c)+196))
	U = mT
	goto a3
a4:
	fp = 2
	fq = 0
	mV = m.G1
	if mV == fp {
		goto d5
	}
	bj = fp
	bk = U
	bl = 1
	cV = fq
d6:
	m4 = m.G1
	if m4 == 2 {
		goto d7
	}
	cW = fq
d8:
	nb = m.G1
	fr = 0
	if base.B2i32(nb == fr)|base.B2i32(cW == fr) != 0 {
		goto d9
	}
	cX = cV
ea:
	if bl != 0 {
		goto eb
	}
	fs = 1
ec:
	ne = m.G1
	if ne != 0 {
		goto ed
	}
	cY = fs
ee:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(cW == 1) != 0 {
		goto ef
	}
	fu = bj
eg:
	ni = m.G1
	if ni == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ns = m.G1
	if ns == 1 {
		g = bh
		h = f
		i = E
		j = U
		k = T
		l = e
		n = 12
		goto a
	}
	z = fy
	goto a5
d5:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 16
	mZ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	m1 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	m2 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = m0
	bk = m3
	bl = m1
	cV = m2
	goto d6
A:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = fx
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bj
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = fw
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 16
	fy = 0
	goto z
d7:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	cW = na
	goto d8
d9:
	m.StepsLeft = b - 1
	nc = Fn4486(m, bk)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		fv = bl
		fw = cV
		fx = 0
		goto A
	}
	cX = nc
	goto ea
eb:
	fs = 2
	goto ec
ed:
	cY = bl
	goto ee
ef:
	m.StepsLeft = b - 1
	ng = Fn5345(m, bj, bk, cX, cY)
	a = m.M
	b = m.StepsLeft
	ft = 1
	nh = m.G1
	if nh == ft {
		fv = cY
		fw = cX
		fx = ft
		goto A
	}
	fu = ng
	goto eg
eh:
	fy = fu
	goto z
a6:
	*(*int64)(unsafe.Add(a, uint32(c)+228)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+220)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 188
	bn = c + 200
	bo = c + 16
	goto a7
a8:
	m.StepsLeft = b - 1
	nv = Fn5172(m, 3371, bn, bo)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		g = bn
		h = f
		i = bo
		j = U
		k = z
		l = e
		n = 13
		goto a
	}
	fz = nv
	goto a9
ba:
	ny = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+200))
	ar = nz
	G = ny
	bp = c + 24
	goto bb
bc:
	cZ = 0
	nB = m.G1
	if nB == 2 {
		goto ei
	}
	o = bp
	fA = cZ
	fB = cZ
ej:
	nJ = m.G1
	if nJ == 2 {
		goto ek
	}
	c1 = cZ
el:
	nQ = m.G1
	if nQ == 0 {
		goto em
	}
	bq = fA
	br = fB
en:
	nZ = m.G1
	if nZ == 0 {
		goto eo
	}
	bs = br
ep:
	n1 = m.G1
	fF = 0
	if base.B2i32(n1 == fF)|base.B2i32(c1 == fF) != 0 {
		goto eq
	}
er:
	fG = bs
es:
	n3 = m.G1
	if n3 == 0 {
		goto et
	}
	c2 = bq
	c3 = fG
eu:
	n4 = m.G1
	if n4 == 0 {
		goto ev
	}
	c4 = o
ew:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(c1 == 1) != 0 {
		goto ex
	}
i:
	oh = m.G1
	if oh == 1 {
		g = ar
		h = f
		i = G
		j = bp
		k = z
		l = e
		n = 14
		goto a
	}
	goto bd
ei:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 12
	nF = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(nF)))
	nG = *(*int32)(unsafe.Add(a, uint32(c0)))
	nH = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	o = nG
	fA = nI
	fB = nH
	goto ej
B:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = fM
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = fJ
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = fK
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 12
	goto i
ek:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	c1 = nP
	goto el
em:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(o+152))))
	if nR != 1 {
		goto C
	}
	nS = *(*int32)(unsafe.Add(a, uint32(o+116)))
	nT = *(*int32)(unsafe.Add(a, uint32(o+72)))
	m.StepsLeft = b - 1
	nU = Fn11792(m, nT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, nS, nU<<2)
	a = m.M
	b = m.StepsLeft
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(o+128))))
	if nV != 1 {
		goto C
	}
	nW = *(*int32)(unsafe.Add(a, uint32(o+120)))
	m.StepsLeft = b - 1
	Fn5623(m, nW)
	a = m.M
	b = m.StepsLeft
C:
	fC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if fC != 0 {
		goto ey
	}
ez:
	nX = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn11468(m, nX)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if fD != 0 {
		goto eA
	}
eB:
	nY = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	Fn11724(m, nY)
	a = m.M
	b = m.StepsLeft
	fE = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bq = fE
	br = base.B2i32(fE == 0)
	goto en
ey:
	m.StepsLeft = b - 1
	Fn11834(m, fC)
	a = m.M
	b = m.StepsLeft
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn12126(m, fD)
	a = m.M
	b = m.StepsLeft
	goto eB
eo:
	if br != 0 {
		fG = br
		goto es
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bs = n0
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn9447(m, bs, bq)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		fJ = o
		fK = bq
		fL = bs
		fM = 0
		goto B
	}
	goto er
et:
	fH = *(*int32)(unsafe.Add(a, uint32(o+20)))
	c2 = fH
	c3 = base.B2i32(fH == 0)
	goto eu
ev:
	if c3 != 0 {
		goto i
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	c4 = n5
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn9447(m, c4, c2)
	a = m.M
	b = m.StepsLeft
	fI = 1
	n7 = m.G1
	if n7 == fI {
		fJ = c4
		fK = c2
		fL = c3
		fM = fI
		goto B
	}
	goto i
be:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c6 != 0 {
		gv = ar
		gw = f
		gx = G
		dE = c6
		gy = z
		goto bB
	}
	if G != 0 {
		goto eC
	}
	fN = ar
eD:
	bt = fN
	bu = c6
	goto bf
eC:
	fN = 0
	goto eD
bg:
	c7 = 0
	ok = m.G1
	if ok == 2 {
		goto eE
	}
	A = bt
	fO = c7
	c9 = c7
eF:
	os = m.G1
	if os == 2 {
		goto eG
	}
	as = c7
eH:
	oz = m.G1
	if oz == 0 {
		goto eI
	}
	bv = fO
eJ:
	oB = m.G1
	fP = 0
	if base.B2i32(oB == fP)|base.B2i32(as == fP) != 0 {
		goto eK
	}
	s = bv
eL:
	oE = m.G1
	if oE == 0 {
		goto eM
	}
	at = c9
eN:
	oH = m.G1
	if oH == 0 {
		goto eO
	}
eP:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(as == 1) != 0 {
		goto eQ
	}
j:
	oK = m.G1
	if oK != 0 {
		goto eR
	}
	bw = base.B2i32(s == 0)
eS:
	oL = m.G1
	if oL == 0 {
		goto eT
	}
eU:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(as == 2) != 0 {
		goto eV
	}
c:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(as == 3) != 0 {
		goto eW
	}
eX:
	oS = m.G1
	if oS == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	o2 = m.G1
	if o2 == 1 {
		g = bt
		h = f
		i = G
		j = bu
		k = z
		l = e
		n = 15
		goto a
	}
	bB = fT
	goto bh
eE:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 12
	oo = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(oo)))
	op = *(*int32)(unsafe.Add(a, uint32(c8)))
	oq = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	or = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	A = op
	fO = or
	c9 = oq
	goto eF
d:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = bA
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bx
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = bz
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 12
	fT = 0
	goto D
eG:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	as = oy
	goto eH
eI:
	oA = *(*int32)(unsafe.Add(a, _consts[52]))
	bv = oA
	goto eJ
eK:
	m.StepsLeft = b - 1
	oC = Fn5532(m, bv, 4, 19367060)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		bx = A
		by = bv
		bz = c9
		bA = 0
		goto d
	}
	s = oC
	goto eL
eM:
	fQ = s + 20
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if oF&1 != 0 {
		goto eZ
	}
	oG = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = oG
e0:
	*(*int32)(unsafe.Add(a, uint32(fR))) = A
	at = base.B2i32(A == 0)
	goto eN
eZ:
	fR = fQ
	goto e0
eO:
	if at != 0 {
		goto j
	}
	if A&3 != 0 {
		goto j
	}
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn5526(m, s, A)
	a = m.M
	b = m.StepsLeft
	fS = 1
	oJ = m.G1
	if oJ == fS {
		bx = A
		by = s
		bz = at
		bA = fS
		goto d
	}
	goto j
eR:
	bw = A
	goto eS
eT:
	if bw != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if oM&8 != 0 {
		goto c
	}
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn10463(m, s)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		bx = bw
		by = s
		bz = at
		bA = 2
		goto d
	}
	goto c
eW:
	m.StepsLeft = b - 1
	oQ = Fn8232(m, s)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		bx = bw
		by = s
		bz = at
		bA = 3
		goto d
	}
	goto eX
eY:
	fT = s
	goto D
bi:
	bC = 0
	o4 = m.G1
	if o4 == 2 {
		goto e1
	}
	V = f
	fU = bC
	fV = bC
e2:
	pc = m.G1
	if pc == 2 {
		goto e3
	}
	fW = bC
e4:
	pj = m.G1
	if pj == 0 {
		goto e5
	}
	dc = fU
	dd = fV
	fY = bC
e6:
	pn = m.G1
	if pn == 0 {
		goto e7
	}
	de = V
e8:
	pp = m.G1
	fZ = 0
	if base.B2i32(pp == fZ)|base.B2i32(fW == fZ) != 0 {
		goto e9
	}
E:
	ps = m.G1
	if ps == 0 {
		goto fa
	}
F:
	pC = m.G1
	if pC == 1 {
		g = bB
		h = f
		i = G
		j = bu
		k = z
		l = e
		n = 16
		goto a
	}
	goto bj
e1:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 12
	o8 = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(db)))
	pa = *(*int32)(unsafe.Add(a, uint32(db)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(db)+8))
	V = o9
	fU = pb
	fV = pa
	goto e2
fb:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = f0
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(df))) = de
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = dc
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 12
	goto F
e3:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 4
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	fW = pi
	goto e4
e5:
	pk = *(*int32)(unsafe.Add(a, uint32(V+16)))
	pl = *(*int32)(unsafe.Add(a, uint32(V+20)))
	fX = V + 8
	pm = *(*int32)(unsafe.Add(a, uint32(fX)))
	dc = pm
	dd = fX
	fY = base.B2i32(pk&(pl^-1) == 0)
	goto e6
e7:
	if fY != 0 {
		goto E
	}
	po = *(*int32)(unsafe.Add(a, uint32(V+28)))
	de = po
	goto e8
e9:
	f0 = 0
	m.StepsLeft = b - 1
	pq = Fn9944(m, de, f0)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		goto fb
	}
	goto E
fa:
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 28
	goto F
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = c + 184
	m.G0 = c + 240
	m.StepsLeft = b
	return bB
bm:
	aw = f1
	goto bn
bo:
	dg = 0
	pG = m.G1
	if pG == 2 {
		goto fc
	}
	p = aw
	f2 = dg
	f3 = dg
fd:
	pO = m.G1
	if pO == 2 {
		goto fe
	}
	di = dg
ff:
	pV = m.G1
	if pV == 0 {
		goto fg
	}
	bD = f2
	bE = f3
fh:
	p4 = m.G1
	if p4 == 0 {
		goto fi
	}
	bF = bE
fj:
	p6 = m.G1
	f7 = 0
	if base.B2i32(p6 == f7)|base.B2i32(di == f7) != 0 {
		goto fk
	}
fl:
	f8 = bF
fm:
	p8 = m.G1
	if p8 == 0 {
		goto fn
	}
	dj = bD
	dk = f8
fo:
	p9 = m.G1
	if p9 == 0 {
		goto fp
	}
	dl = p
fq:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(di == 1) != 0 {
		goto fr
	}
k:
	qm = m.G1
	if qm == 1 {
		g = aw
		h = f
		i = W
		j = au
		k = av
		l = e
		n = 17
		goto a
	}
	goto bp
fc:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 12
	pK = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(pK)))
	pL = *(*int32)(unsafe.Add(a, uint32(dh)))
	pM = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	p = pL
	f2 = pN
	f3 = pM
	goto fd
G:
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = ge
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 4
	qi = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = gb
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = gc
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 12
	goto k
fe:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	di = pU
	goto ff
fg:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(p+152))))
	if pW != 1 {
		goto H
	}
	pX = *(*int32)(unsafe.Add(a, uint32(p+116)))
	pY = *(*int32)(unsafe.Add(a, uint32(p+72)))
	m.StepsLeft = b - 1
	pZ = Fn11792(m, pY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, pX, pZ<<2)
	a = m.M
	b = m.StepsLeft
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+128))))
	if p0 != 1 {
		goto H
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(p+120)))
	m.StepsLeft = b - 1
	Fn5623(m, p1)
	a = m.M
	b = m.StepsLeft
H:
	f4 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if f4 != 0 {
		goto fs
	}
ft:
	p2 = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn11468(m, p2)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if f5 != 0 {
		goto fu
	}
fv:
	p3 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	m.StepsLeft = b - 1
	Fn11724(m, p3)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	bD = f6
	bE = base.B2i32(f6 == 0)
	goto fh
fs:
	m.StepsLeft = b - 1
	Fn11834(m, f4)
	a = m.M
	b = m.StepsLeft
	goto ft
fu:
	m.StepsLeft = b - 1
	Fn12126(m, f5)
	a = m.M
	b = m.StepsLeft
	goto fv
fi:
	if bE != 0 {
		f8 = bE
		goto fm
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	bF = p5
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn9447(m, bF, bD)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		gb = p
		gc = bD
		gd = bF
		ge = 0
		goto G
	}
	goto fl
fn:
	f9 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	dj = f9
	dk = base.B2i32(f9 == 0)
	goto fo
fp:
	if dk != 0 {
		goto k
	}
	qa = *(*int32)(unsafe.Add(a, uint32(p+16)))
	dl = qa
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn9447(m, dl, dj)
	a = m.M
	b = m.StepsLeft
	ga = 1
	qc = m.G1
	if qc == ga {
		gb = dl
		gc = dj
		gd = dk
		ge = ga
		goto G
	}
	goto k
bq:
	bG = 0
	qo = m.G1
	if qo == 2 {
		goto fw
	}
	X = f
	gf = bG
	gg = bG
fx:
	qw = m.G1
	if qw == 2 {
		goto fy
	}
	gh = bG
fz:
	qD = m.G1
	if qD == 0 {
		goto fA
	}
	do = gf
	dp = gg
	gj = bG
fB:
	qH = m.G1
	if qH == 0 {
		goto fC
	}
	dq = X
fD:
	qJ = m.G1
	gk = 0
	if base.B2i32(qJ == gk)|base.B2i32(gh == gk) != 0 {
		goto fE
	}
I:
	qM = m.G1
	if qM == 0 {
		goto fF
	}
J:
	qW = m.G1
	if qW == 1 {
		g = aw
		h = f
		i = W
		j = au
		k = av
		l = e
		n = 18
		goto a
	}
	goto br
fw:
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr - 12
	qs = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(qs)))
	qt = *(*int32)(unsafe.Add(a, uint32(dn)))
	qu = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	X = qt
	gf = qv
	gg = qu
	goto fx
fG:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = gl
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 4
	qS = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = do
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 12
	goto J
fy:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	gh = qC
	goto fz
fA:
	qE = *(*int32)(unsafe.Add(a, uint32(X+16)))
	qF = *(*int32)(unsafe.Add(a, uint32(X+20)))
	gi = X + 8
	qG = *(*int32)(unsafe.Add(a, uint32(gi)))
	do = qG
	dp = gi
	gj = base.B2i32(qE&(qF^-1) == 0)
	goto fB
fC:
	if gj != 0 {
		goto I
	}
	qI = *(*int32)(unsafe.Add(a, uint32(X+28)))
	dq = qI
	goto fD
fE:
	gl = 0
	m.StepsLeft = b - 1
	qK = Fn9944(m, dq, gl)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		goto fG
	}
	goto I
fF:
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 28
	goto J
bs:
	gm = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = gm
	qY = *(*int32)(unsafe.Add(a, uint32(gm)))
	ds = qY
	goto bt
bu:
	q0 = m.G1
	if q0 == 2 {
		goto fH
	}
	dt = W
fI:
	q7 = m.G1
	q8 = m.G1
	if q8 == 2 {
		goto fJ
	}
	gn = 0
fK:
	if base.B2i32(q7 == 0)|base.B2i32(gn == 0) != 0 {
		goto fL
	}
fM:
	rg = m.G1
	if rg == 0 {
		goto fN
	}
fO:
	rr = m.G1
	if rr == 1 {
		g = ds
		h = f
		i = W
		j = au
		k = av
		l = e
		n = 19
		goto a
	}
	goto bv
fH:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 4
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	dt = q6
	goto fI
fP:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = 0
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	gp = 4
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + gp
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = dt
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + gp
	goto fO
fJ:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 4
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	gn = re
	goto fK
fL:
	m.StepsLeft = b - 1
	Fn5154(m, dt, 6, 10)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		goto fP
	}
	goto fM
fN:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	gq = 2
	ru = m.G1
	if ru == gq {
		goto fQ
	}
	bI = bH
	dz = 1
	dA = gq
fR:
	rC = m.G1
	if rC == 2 {
		goto fS
	}
	dB = 0
fT:
	rJ = m.G1
	gr = 0
	if base.B2i32(rJ == gr)|base.B2i32(dB == gr) != 0 {
		goto fU
	}
	dC = bI
fV:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(dB == 1) != 0 {
		goto fW
	}
fX:
	rO = m.G1
	if rO == 0 {
		goto fY
	}
fZ:
	rY = m.G1
	if rY == 1 {
		g = bH
		h = du
		i = dv
		j = dw
		k = dx
		l = e
		n = 20
		goto a
	}
	goto bz
fQ:
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx - 12
	ry = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(ry)))
	rz = *(*int32)(unsafe.Add(a, uint32(dy)))
	rA = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	rB = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	bI = rz
	dz = rA
	dA = rB
	goto fR
K:
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = gu
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 4
	rU = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = gt
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = dA
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 12
	goto fZ
fS:
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF - 4
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	dB = rI
	goto fT
fU:
	m.StepsLeft = b - 1
	rK = Fn10703(m, bI, dz, dA)
	a = m.M
	b = m.StepsLeft
	rL = m.G1
	if rL == 1 {
		gt = bI
		gu = 0
		goto K
	}
	dC = rK
	goto fV
fW:
	m.StepsLeft = b - 1
	Fn5130(m, dC)
	a = m.M
	b = m.StepsLeft
	gs = 1
	rN = m.G1
	if rN == gs {
		gt = dC
		gu = gs
		goto K
	}
	goto fX
fY:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	dF = 0
	r1 = m.G1
	if r1 == 2 {
		goto f0
	}
	ax = dE
	gA = dF
f1:
	r8 = m.G1
	if r8 == 2 {
		goto f2
	}
	dG = dF
f3:
	sf = m.G1
	if sf == 0 {
		goto f4
	}
	ay = gA
	gC = dF
f5:
	sh = m.G1
	if sh == 0 {
		goto f6
	}
f7:
	si = m.G1
	gD = 0
	if base.B2i32(si == gD)|base.B2i32(dG == gD) != 0 {
		goto f8
	}
f9:
	sk = m.G1
	if sk == 0 {
		goto ga
	}
gb:
	sl = m.G1
	if sl == 0 {
		goto gc
	}
	dH = ay
gd:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(dG == 1) != 0 {
		goto ge
	}
gf:
	sp = m.G1
	if sp == 0 {
		goto gg
	}
gh:
	sz = m.G1
	if sz == 1 {
		g = gv
		h = gw
		i = gx
		j = dE
		k = gy
		l = e
		n = 21
		goto a
	}
	goto bD
f0:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 8
	r5 = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(r5)))
	r6 = *(*int32)(unsafe.Add(a, uint32(gz)))
	r7 = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	ax = r6
	gA = r7
	goto f1
L:
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = gG
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 4
	sv = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = ax
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = gF
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 8
	goto gh
f2:
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb - 4
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	dG = se
	goto f3
f4:
	sg = m.G0
	gB = sg - 16
	m.G0 = gB
	ay = gB
	gC = base.B2i32(4294967287 < uint32(ax-9))
	goto f5
f6:
	if gC != 0 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn4989(m, 16906043, ay)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		gF = ay
		gG = 0
		goto L
	}
	goto f9
ga:
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	m.StepsLeft = b - 1
	sm = Fn5140(m)
	a = m.M
	b = m.StepsLeft
	dH = sm
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn5165(m, dH, ax)
	a = m.M
	b = m.StepsLeft
	gE = 1
	so = m.G1
	if so == gE {
		gF = dH
		gG = gE
		goto L
	}
	goto gf
gg:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, eo, ep, eq, er, es, q, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, n, t, j, l, g, ae, z, cp, Z, an, cq, cr int32
	var cs, eG, eH, eI, eJ, eK, eL, eM, y, eN, eO, ct, cu, eP, eQ, cv int32
	var ao, d, k, af, eR, bi, aa, eS, aF, bj, eT, bk, cw, bl, cx, cy int32
	var cz, cA, o, cB, U, aG, eU, eV, aH, eW, ap, eX, cC, eY, eZ, aq int32
	var e0, cD, bm, e1, aI, cE, bn, bo, bp, bq, e2, aJ, cF, cG, br, bs int32
	var e3, bt, cH, aK, cI, e4, aL, e5, ag, bu, e6, e7, cJ, e8, ar, e9 int32
	var aM, as, at, bv, fa, fb, bw, h, fc, aN, bx, cK, fd, by, cL, bz int32
	var cM, cN, cO, cP, cQ, V, aO, fe, ff, aP, fg, au, fh, fi, fj, av int32
	var fk, cR, bA, fl, aQ, cS, bB, bC, bD, bE, fm, ah, cT, cU, bF, bG int32
	var fn, aR, fo, aS, cV, fp, aT, fq, ai, bH, fr, fs, ft, aw, fu, aU int32
	var aV, aW, fv, cW, s, A, B, u, fw, bI, cX, cY, cZ, bJ, bK, fx int32
	var fy, fz, c0, c, p, f, i, e, fA, c1, c2, aX, ax, fB, fC, c3 int32
	var ay, fD, c4, c5, c6, c7, c8, aY, aZ, a0, a1, aj, ak, al, fE, c9 int32
	var fF, W, fG, fH, fI, fJ, fK, C, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, v, az, bL, a2, bM, da, db, dc, bN, fU, fV, fW, fX, fY, fZ int32
	var f0, bO, f1, f2, dd, f3, f4, f5, de, df, f6, f7, a3, a4, bP, bQ int32
	var f8, dg, f9, ga, dh, gb, di, gc, gd, dj, ge, gf, gg, a5, bR, bS int32
	var bT, gh, gi, dk, gj, dl, gk, dm, dn, do, dp, dq, gl, gm, gn, gp int32
	var gq, gr, D, gs, gt, gu, gv, gw, gx, dr, a6, gy, ds, dt, aA, ab int32
	var E, gz, du, gA, X, gB, gC, gD, gE, gF, F, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, w, aB, bU, a7, bV, dv, dw, dx, bW, gP, gQ, gR int32
	var gS, gT, gU, gV, bX, gW, gX, dy, gY, gZ, g0, dz, dA, g1, g2, a8 int32
	var a9, bY, bZ, g3, dB, g4, g5, dC, g6, dD, g7, g8, dE, g9, ha, hb int32
	var ba, b0, b1, b2, hc, hd, dF, he, dG, hf, dH, dI, dJ, dK, dL, hg int32
	var hh, hi, hj, hk, hl, G, hm, hn, ho, hp, hq, hr, dM, dN, hs, ac int32
	var am, aC, bb, ht, hu, hv, hw, hx, hy, b3, hz, hA, hB, bc, b4, b5 int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, dO, dP, hK, hL, dQ, hM, hN, hO int32
	var hP, hQ, hR, hS, b6, hT, hU, hV, dR, hW, aD, hX, dS, dT, bd, dU int32
	var dV, hY, dW, hZ, dX, dY, b7, b8, b9, ca, cb, cc, h0, cd, ce, dZ int32
	var d0, d1, d2, d3, cf, h1, d4, d5, h2, d6, h3, ad, h4, h5, h6, h7 int32
	var h8, H, h9, ia, ib, ic, id, ie, ig, ih, ii, x, aE, cg, be, ch int32
	var d7, d8, d9, ci, ij, ik, il, im, in, io, ip, cj, iq, ir, ea, is int32
	var it, iu, eb, ec, iv, iw, bf, bg, ck, cl, ix, ed, iy, iz, ee, iA int32
	var ef, iB, iC, eg, iD, iE, iF, bh, cm, cn, co, iG, iH, eh, iI, ei int32
	var iJ, ej, ek, el, em, en, iK, iL, iM, iN, iO, iP, I, iQ, iR, iS int32
	var iT, iU, J, K, L, N, O, P, Q, R, S, T, iV, iW, iX, iY int32
	var iZ, i0, r, i1, i2, i3 int32
	Y = 0
	eo = m.G1
	if eo == 2 {
		goto q
	}
	n = l0
	t = l1
	j = l2
	l = l3
	g = l4
	ae = l5
	z = l6
	cp = Y
	Z = Y
	an = Y
	cq = Y
	cr = Y
	cs = Y
r:
	eG = m.G1
	if eG == 2 {
		goto s
	}
	y = Y
t:
	eN = m.G1
	if eN == 0 {
		goto u
	}
	ao = cp
	d = cq
	k = cr
	af = cs
v:
	eR = m.G1
	if eR == 0 {
		goto w
	}
	cy = ae
	cz = ao
	cA = Z
	o = an
x:
	cB = cy
	U = cz
	aG = cA
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = m.G1
	if eU == 0 {
		goto z
	}
	aH = cB
A:
	eW = m.G1
	if eW == 0 {
		goto B
	}
	ap = aH
C:
	eX = m.G1
	cC = 0
	if base.B2i32(eX == cC)|base.B2i32(y == cC) != 0 {
		goto D
	}
	aq = aG
E:
	e0 = m.G1
	if e0 == 0 {
		goto F
	}
	cD = ap
	bm = aq
G:
	e1 = m.G1
	if e1 == 0 {
		goto H
	}
	bo = cD
	bp = U
	bq = bm
I:
	e2 = m.G1
	if e2 == 0 {
		c = bo
		p = bp
		f = bq
		i = o
		e = d
		goto a
	}
	aJ = bo
	cF = bp
	cG = bq
J:
	br = cF
	bs = cG
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = m.G1
	if e3 == 0 {
		goto L
	}
	ag = br
	bu = bs
M:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(y == 1) != 0 {
		goto N
	}
	ar = bu
O:
	e9 = m.G1
	if e9 == 0 {
		goto P
	}
	aM = aJ
	as = ag
	at = ar
	bv = o
Q:
	fa = m.G1
	if fa == 0 {
		goto R
	}
	bw = aM
	h = bv
S:
	fc = m.G1
	if fc == 0 {
		goto T
	}
	cN = bw
	cO = as
	cP = at
U:
	cQ = cN
	V = cO
	aO = cP
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = m.G1
	if fe == 0 {
		goto W
	}
	aP = cQ
X:
	fg = m.G1
	if fg == 0 {
		goto Y
	}
	au = aP
Z:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(y == 2) != 0 {
		goto aa
	}
	av = aO
ab:
	fk = m.G1
	if fk == 0 {
		goto ac
	}
	cR = au
	bA = av
ad:
	fl = m.G1
	if fl == 0 {
		goto ae
	}
	bC = cR
	bD = V
	bE = bA
af:
	fm = m.G1
	if fm == 0 {
		s = bC
		A = bD
		B = bE
		u = h
		goto c
	}
	ah = bC
	cT = bD
	cU = bE
ag:
	bF = cT
	bG = cU
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto ai
	}
	ai = bF
	bH = bG
aj:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(y == 3) != 0 {
		goto ak
	}
	aw = bH
al:
	fu = m.G1
	if fu == 0 {
		goto am
	}
	aU = ah
	aV = ai
	aW = aw
d:
	fv = m.G1
	if fv != 0 {
		goto an
	}
	cW = 2
ao:
	s = cW
	A = aV
	B = aW
	u = h
c:
	fw = m.G1
	if fw == 0 {
		goto ap
	}
	bJ = A
	bK = B
aq:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(y == 4) != 0 {
		goto ar
	}
	c0 = d
as:
	c = s
	p = bJ
	f = bK
	i = u
	e = c0
a:
	fA = m.G1
	if fA == 0 {
		goto at
	}
	aX = z
	ax = p
au:
	fB = m.G1
	if fB == 0 {
		goto av
	}
	a1 = g
	aj = aX
	ak = e
	al = k
aw:
	fE = m.G1
	if a1 != 0 {
		goto ax
	}
	c9 = 1
ay:
	if c9 != 0 {
		goto az
	}
aA:
	gx = m.G1
	if gx == 0 {
		goto aB
	}
	a6 = a1
aC:
	gy = m.G1
	if gy == 0 {
		goto aD
	}
	aA = a6
	ab = c
	E = ax
aE:
	gz = m.G1
	if aA != 0 {
		goto aF
	}
	du = 1
aG:
	if du != 0 {
		goto aH
	}
aI:
	hr = m.G1
	if hr == 0 {
		goto aJ
	}
	ac = n
	am = aA
	aC = aj
	bb = f
aK:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(y == 7) != 0 {
		goto aL
	}
	aD = bb
aM:
	hX = m.G1
	if hX == 0 {
		goto aN
	}
	dX = ac
	dY = E
aO:
	b7 = dX
	b8 = am
	b9 = ab
	ca = aC
	cb = dY
	cc = aD
g:
	h0 = m.G1
	if h0 == 0 {
		goto aP
	}
	cd = b7
	ce = b8
	dZ = b9
	d0 = ca
	d1 = cb
	d2 = cc
	d3 = ak
	cf = al
aQ:
	h1 = m.G1
	if h1 == 0 {
		goto aR
	}
	d6 = dZ
aS:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(y == 8) != 0 {
		goto aT
	}
e:
	iU = m.G1
	if iU == 0 {
		goto aU
	}
aV:
	m.StepsLeft = b
	return
q:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 52
	es = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(q)))
	eu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(q)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(q)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(q)+32))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+36))
	eC = *(*int32)(unsafe.Add(a, uint32(q)+40))
	eD = *(*int32)(unsafe.Add(a, uint32(q)+44))
	eE = *(*int32)(unsafe.Add(a, uint32(q)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = et
	t = eF
	j = eu
	l = ev
	g = ew
	ae = ex
	z = ey
	cp = ez
	Z = eA
	an = eB
	cq = eC
	cr = eD
	cs = eE
	goto r
b:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = T
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = af
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 52
	m.StepsLeft = b
	return
s:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	y = eM
	goto t
u:
	eO = m.G0
	ct = eO - 16
	m.G0 = ct
	cu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if eP != 0 {
		goto aW
	}
	cv = 1
aX:
	ao = base.B2i32(g != cu)
	d = cv
	k = cu
	af = ct
	goto v
aW:
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	cv = eQ
	goto aX
w:
	if ao != 0 {
		aM = ae
		as = ao
		at = Z
		bv = an
		goto Q
	}
	if ae != 0 {
		c = ae
		p = ao
		f = Z
		i = an
		e = d
		goto a
	}
	bi = base.B2i32(d == 0)
	if d == 0 {
		c = ae
		p = bi
		f = Z
		i = an
		e = d
		goto a
	}
	aa = j + l
	eS = *(*int32)(unsafe.Add(a, _consts[5]))
	if eS == g {
		goto aY
	}
	cx = base.B2i32(uint32(j) < uint32(aa))
	if cx == 0 {
		goto aZ
	}
	cy = cx
	cz = j
	cA = l
	o = aa
	goto x
aY:
	if uint32(aa) <= uint32(j) {
		goto a0
	}
	aF = j
	bj = l
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if eT < 0 {
		goto a2
	}
	bk = 1
	cw = aF + bk
	bl = bj - bk
	if bl != 0 {
		aF = cw
		bj = bl
		goto a1
	}
	c = bk
	p = cw
	f = bl
	i = aa
	e = d
	goto a
a0:
	c = 1
	p = bi
	f = Z
	i = aa
	e = d
	goto a
a2:
	c = 2
	p = aF
	f = bj
	i = aa
	e = d
	goto a
aZ:
	c = 1
	p = bi
	f = Z
	i = aa
	e = d
	goto a
z:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aH = base.B2i32(0 <= eV)
	goto A
B:
	if aH != 0 {
		cD = aH
		bm = aG
		goto G
	}
	ap = 3
	goto C
D:
	m.StepsLeft = b - 1
	eY = Fn4528(m, U, o, g)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		J = n
		K = g
		L = ap
		N = z
		O = U
		P = aG
		Q = o
		R = d
		S = k
		T = 0
		goto b
	}
	aq = eY
	goto E
F:
	if aq <= 0 {
		c = ap
		p = U
		f = aq
		i = o
		e = d
		goto a
	}
	aJ = ap
	cF = U
	cG = aq
	goto J
H:
	aI = 1
	cE = U + aI
	bn = bm - aI
	if bn != 0 {
		cB = aI
		U = cE
		aG = bn
		goto y
	}
	bo = aI
	bp = cE
	bq = bn
	goto I
L:
	bt = br + bs
	cH = base.B2i32(uint32(bt) < uint32(o))
	if cH == 0 {
		goto a3
	}
	aK = bt
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	e4 = base.B2i32(cI < 0)
	if cI < 0 {
		goto a5
	}
	aL = aK + 1
	e5 = base.B2i32(o != aL)
	if o != aL {
		aK = aL
		goto a4
	}
	c = 2
	p = aL
	f = e5
	i = o
	e = d
	goto a
a3:
	c = 2
	p = bt
	f = cH
	i = o
	e = d
	goto a
a5:
	ag = aK
	bu = e4
	goto M
N:
	m.StepsLeft = b - 1
	e7 = Fn4528(m, ag, o, g)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	e8 = m.G1
	if e8 == cJ {
		J = n
		K = g
		L = aJ
		N = z
		O = ag
		P = bu
		Q = o
		R = d
		S = k
		T = cJ
		goto b
	}
	ar = e7
	goto O
P:
	if ar <= 0 {
		c = aJ
		p = ag
		f = ar
		i = o
		e = d
		goto a
	}
	br = ag
	bs = ar
	goto K
R:
	if aM != 0 {
		s = aM
		A = as
		B = at
		u = bv
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = base.B2i32(fb != g)
	h = j + l
	goto S
T:
	if bw == 0 {
		goto a6
	}
	cM = base.B2i32(uint32(j) < uint32(h))
	if cM == 0 {
		goto a7
	}
	cN = cM
	cO = j
	cP = l
	goto U
a6:
	if uint32(h) <= uint32(j) {
		goto a8
	}
	aN = j
	bx = l
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	fd = base.B2i32(cK < 0)
	if cK < 0 {
		aU = fd
		aV = aN
		aW = bx
		goto d
	}
	by = 1
	cL = aN + by
	bz = bx - by
	if bz != 0 {
		aN = cL
		bx = bz
		goto a9
	}
	s = by
	A = cL
	B = bz
	u = h
	goto c
a8:
	s = 1
	A = as
	B = at
	u = h
	goto c
a7:
	s = 1
	A = as
	B = at
	u = h
	goto c
W:
	ff = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aP = base.B2i32(0 <= ff)
	goto X
Y:
	if aP != 0 {
		cR = aP
		bA = aO
		goto ad
	}
	au = 3
	goto Z
aa:
	m.StepsLeft = b - 1
	fi = Fn4528(m, V, h, g)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		J = n
		K = g
		L = au
		N = z
		O = V
		P = aO
		Q = h
		R = d
		S = k
		T = 2
		goto b
	}
	av = fi
	goto ab
ac:
	if av <= 0 {
		s = au
		A = V
		B = av
		u = h
		goto c
	}
	ah = au
	cT = V
	cU = av
	goto ag
ae:
	aQ = 1
	cS = V + aQ
	bB = bA - aQ
	if bB != 0 {
		cQ = aQ
		V = cS
		aO = bB
		goto V
	}
	bC = aQ
	bD = cS
	bE = bB
	goto af
ai:
	aR = bF + bG
	fo = base.B2i32(uint32(h) <= uint32(aR))
	if uint32(h) <= uint32(aR) {
		aU = ah
		aV = aR
		aW = fo
		goto d
	}
	aS = aR
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	fp = base.B2i32(cV < 0)
	if cV < 0 {
		goto bb
	}
	aT = aS + 1
	fq = base.B2i32(h != aT)
	if h != aT {
		aS = aT
		goto ba
	}
	aU = ah
	aV = aT
	aW = fq
	goto d
bb:
	ai = aS
	bH = fp
	goto aj
ak:
	m.StepsLeft = b - 1
	fs = Fn4528(m, ai, h, g)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		J = n
		K = g
		L = ah
		N = z
		O = ai
		P = bH
		Q = h
		R = d
		S = k
		T = 3
		goto b
	}
	aw = fs
	goto al
am:
	if aw <= 0 {
		s = ah
		A = ai
		B = aw
		u = h
		goto c
	}
	bF = ai
	bG = aw
	goto ah
an:
	cW = aU
	goto ao
ap:
	if d != 0 {
		c = s
		p = A
		f = B
		i = u
		e = d
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	cX = base.B2i32(s != 1)
	if s != 1 {
		cZ = bI
		goto h
	}
	cY = base.B2i32(bI == k)
	if bI == k {
		cZ = cY
		goto h
	}
	c = 1
	p = cY
	f = cX
	i = u
	e = 0
	goto a
h:
	bJ = cZ
	bK = cX
	goto aq
ar:
	m.StepsLeft = b - 1
	fy = Fn7881(m, t)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		J = n
		K = g
		L = s
		N = z
		O = bJ
		P = bK
		Q = u
		R = d
		S = k
		T = 4
		goto b
	}
	c0 = fy
	goto as
at:
	c1 = 0
	c2 = base.B2i32(z == c1)
	if c2 == c1 {
		goto bc
	}
bd:
	aX = base.B2i32(c == 1)
	ax = c2
	goto au
bc:
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	goto bd
av:
	if aX != 0 {
		ay = aX
		goto i
	}
	fC = base.B2i32(g == k)
	if g == k {
		ay = fC
		goto i
	}
	c3 = base.B2i32(e != 1)
	if e != 1 {
		cd = n
		ce = g
		dZ = c
		d0 = c3
		d1 = ax
		d2 = f
		d3 = e
		cf = k
		goto aQ
	}
	ay = c3
i:
	switch e {
	case 0:
		aY = ay
		aZ = e
		a0 = k
		goto f
	case 1:
		goto be
	case 2:
		goto bf
	default:
	}
	c7 = 0
	if l <= c7 {
		goto bg
	}
	c8 = c7
bh:
	aY = ay
	aZ = c8
	a0 = k
f:
	a1 = base.B2i32(0 <= l)
	aj = aY
	ak = aZ
	al = a0
	goto aw
bf:
	c5 = 2
	if uint32(c-1) < uint32(c5) {
		goto bi
	}
	c6 = c
bj:
	aY = ay
	aZ = c6
	a0 = k
	goto f
be:
	fD = base.B2i32(c == 1)
	if c == 1 {
		goto bk
	}
	c4 = g
bl:
	aY = fD
	aZ = c
	a0 = c4
	goto f
bk:
	c4 = k
	goto bl
bi:
	c6 = c5
	goto bj
bg:
	c8 = e
	goto bh
ax:
	c9 = fE
	goto ay
az:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(y == 5) != 0 {
		goto bm
	}
bn:
	gw = m.G1
	if gw == 0 {
		goto e
	}
	goto aA
bm:
	W = 0
	fG = m.G1
	if fG == 2 {
		goto bo
	}
	v = n
	az = W
	bL = 16967278
	a2 = W
	bM = W
	da = W
	db = W
	dc = W
	bN = W
bp:
	fU = m.G1
	if fU == 2 {
		goto bq
	}
	bO = W
br:
	f1 = m.G1
	if f1 == 0 {
		goto bs
	}
	a3 = az
	a4 = da
	bP = db
	bQ = dc
bt:
	f8 = m.G1
	dg = 0
	if base.B2i32(f8 == dg)|base.B2i32(bO == dg) != 0 {
		goto bu
	}
	dh = a3
bv:
	gb = m.G1
	if gb == 0 {
		goto bw
	}
	a5 = v
	bR = dh
	bS = bM
	bT = bN
bx:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bO == 1) != 0 {
		goto by
	}
	dl = a5
bz:
	gk = m.G1
	if gk == 0 {
		goto bA
	}
j:
	gv = m.G1
	if gv == 1 {
		J = n
		K = a1
		L = c
		N = aj
		O = ax
		P = f
		Q = i
		R = ak
		S = al
		T = 5
		goto b
	}
	goto bn
bo:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 36
	fK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	fM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = fL
	az = fT
	bL = fM
	a2 = fN
	bM = fO
	da = fP
	db = fQ
	dc = fR
	bN = fS
	goto bp
k:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = dq
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dm
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bQ
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = dp
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 36
	goto j
bq:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bO = f0
	goto br
bs:
	f2 = m.G0
	dd = f2 - 16
	m.G0 = dd
	if az != 0 {
		goto bB
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(v+40)))
	f5 = *(*int32)(unsafe.Add(a, uint32(v+36)))
	de = f4 - f5
	df = v + 144
bC:
	f6 = *(*int32)(unsafe.Add(a, uint32(df)))
	f7 = *(*int32)(unsafe.Add(a, uint32(v+180)))
	a3 = f7
	a4 = dd
	bP = de
	bQ = f6
	goto bt
bB:
	f3 = *(*int32)(unsafe.Add(a, uint32(az+12)))
	de = f3
	df = az + 8
	goto bC
bu:
	m.StepsLeft = b - 1
	f9 = Fn6198(m, a3)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		dm = v
		dn = a3
		do = bM
		dp = bN
		dq = 0
		goto k
	}
	dh = f9
	goto bv
bw:
	di = v + 240
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	gd = gc | 4096
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(gd)
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = a2
	dj = v + 260
	ge = *(*int32)(unsafe.Add(a, uint32(dj)))
	gf = *(*int32)(unsafe.Add(a, uint32(v+152)))
	gg = *(*int32)(unsafe.Add(a, uint32(v+156)))
	a5 = gg
	bR = dj
	bS = ge
	bT = gf
	goto bx
by:
	m.StepsLeft = b - 1
	gi = Fn4958(m, bS, bT, bQ, bP, a5, bL, a2)
	a = m.M
	b = m.StepsLeft
	dk = 1
	gj = m.G1
	if gj == dk {
		dm = a5
		dn = bR
		do = bS
		dp = bT
		dq = dk
		goto k
	}
	dl = gi
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dl
	m.G0 = a4 + 16
	goto j
aB:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	a6 = base.B2i32(l == dr)
	goto aC
aD:
	if a6 != 0 {
		b7 = n
		b8 = a6
		b9 = c
		ca = aj
		cb = ax
		cc = f
		goto g
	}
	ds = t + 8
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aA = base.B2i32(dt <= l^2147483647)
	ab = ds
	E = dt
	goto aE
aF:
	du = gz
	goto aG
aH:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(y == 6) != 0 {
		goto bD
	}
bE:
	hq = m.G1
	if hq == 0 {
		b7 = n
		b8 = aA
		b9 = ab
		ca = aj
		cb = E
		cc = f
		goto g
	}
	goto aI
bD:
	X = 0
	gB = m.G1
	if gB == 2 {
		goto bF
	}
	w = n
	aB = X
	bU = 16863176
	a7 = X
	bV = X
	dv = X
	dw = X
	dx = X
	bW = X
bG:
	gP = m.G1
	if gP == 2 {
		goto bH
	}
	bX = X
bI:
	gW = m.G1
	if gW == 0 {
		goto bJ
	}
	a8 = aB
	a9 = dv
	bY = dw
	bZ = dx
bK:
	g3 = m.G1
	dB = 0
	if base.B2i32(g3 == dB)|base.B2i32(bX == dB) != 0 {
		goto bL
	}
	dC = a8
bM:
	g6 = m.G1
	if g6 == 0 {
		goto bN
	}
	ba = w
	b0 = dC
	b1 = bV
	b2 = bW
bO:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bX == 1) != 0 {
		goto bP
	}
	dG = ba
bQ:
	hf = m.G1
	if hf == 0 {
		goto bR
	}
l:
	hp = m.G1
	if hp == 1 {
		J = n
		K = aA
		L = ab
		N = aj
		O = E
		P = f
		Q = i
		R = ak
		S = al
		T = 6
		goto b
	}
	goto bE
bF:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 36
	gF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(F)))
	gH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(F)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(F)+24))
	gM = *(*int32)(unsafe.Add(a, uint32(F)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(F)+32))
	gO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	w = gG
	aB = gO
	bU = gH
	a7 = gI
	bV = gJ
	dv = gK
	dw = gL
	dx = gM
	bW = gN
	goto bG
m:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = dL
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = bZ
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = dK
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 36
	goto l
bH:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	bX = gV
	goto bI
bJ:
	gX = m.G0
	dy = gX - 16
	m.G0 = dy
	if aB != 0 {
		goto bS
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(w+40)))
	g0 = *(*int32)(unsafe.Add(a, uint32(w+36)))
	dz = gZ - g0
	dA = w + 144
bT:
	g1 = *(*int32)(unsafe.Add(a, uint32(dA)))
	g2 = *(*int32)(unsafe.Add(a, uint32(w+180)))
	a8 = g2
	a9 = dy
	bY = dz
	bZ = g1
	goto bK
bS:
	gY = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	dz = gY
	dA = aB + 8
	goto bT
bL:
	m.StepsLeft = b - 1
	g4 = Fn6198(m, a8)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		dH = w
		dI = a8
		dJ = bV
		dK = bW
		dL = 0
		goto m
	}
	dC = g4
	goto bM
bN:
	dD = w + 240
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	g8 = g7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(g8)
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a7
	dE = w + 260
	g9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	ha = *(*int32)(unsafe.Add(a, uint32(w+152)))
	hb = *(*int32)(unsafe.Add(a, uint32(w+156)))
	ba = hb
	b0 = dE
	b1 = g9
	b2 = ha
	goto bO
bP:
	m.StepsLeft = b - 1
	hd = Fn4958(m, b1, b2, bZ, bY, ba, bU, a7)
	a = m.M
	b = m.StepsLeft
	dF = 1
	he = m.G1
	if he == dF {
		dH = ba
		dI = b0
		dJ = b1
		dK = b2
		dL = dF
		goto m
	}
	dG = hd
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b0))) = dG
	m.G0 = a9 + 16
	goto l
aJ:
	dM = l + E
	dN = t + 12
	hs = *(*int32)(unsafe.Add(a, uint32(dN)))
	ac = hs
	am = dM
	aC = dN
	bb = dM + 1
	goto aK
aL:
	hu = m.G1
	if hu == 2 {
		goto bU
	}
	bc = ac
	b4 = bb
	b5 = 1
bV:
	hC = m.G1
	hD = m.G1
	if hD == 2 {
		goto bW
	}
	dO = 0
bX:
	if base.B2i32(hC == 0)|base.B2i32(dO == 0) != 0 {
		goto bY
	}
	dQ = bc
bZ:
	hM = m.G1
	if hM == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hW = m.G1
	if hW == 1 {
		J = ac
		K = am
		L = ab
		N = aC
		O = E
		P = bb
		Q = i
		R = ak
		S = al
		T = 7
		goto b
	}
	aD = dR
	goto aM
bU:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 12
	hy = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(b3)))
	hA = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	bc = hz
	b4 = hA
	b5 = hB
	goto bV
b1:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = dP
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = bc
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b5
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	dR = 0
	goto n
bW:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	dO = hJ
	goto bX
bY:
	dP = 0
	m.StepsLeft = b - 1
	hK = Fn5718(m, bc, b4, b5, dP)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto b1
	}
	dQ = hK
	goto bZ
b0:
	dR = dQ
	goto n
aN:
	*(*int32)(unsafe.Add(a, uint32(ab))) = am
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if l != 0 {
		goto b2
	}
	dV = E
b3:
	*(*int32)(unsafe.Add(a, uint32(ab))) = am
	hY = *(*int32)(unsafe.Add(a, uint32(aC)))
	dW = am + hY
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(hZ)
	dX = dW
	dY = dV
	goto aO
b2:
	dS = -1
	if uint32(ac+E) < uint32(j) {
		goto b4
	}
	dT = j - ac
b5:
	if uint32(j) < uint32(ac) {
		goto b6
	}
	bd = dT
b7:
	if bd == -1 {
		goto b8
	}
	dU = aD + bd
b9:
	base.MemoryCopy(m, E+aD, dU, l)
	dV = bd
	goto b3
b4:
	dT = dS
	goto b5
b6:
	bd = dS
	goto b7
b8:
	dU = j
	goto b9
aP:
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	*(*int32)(unsafe.Add(a, uint32(t+4))) = al
	goto e
aR:
	d4 = 4
	d5 = *(*int32)(unsafe.Add(a, uint32(cf+d4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ce+d4)))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(af))) = d5
	d6 = d5
	goto aS
aT:
	ad = 0
	h4 = m.G1
	if h4 == 2 {
		goto ca
	}
	x = cd
	aE = ad
	cg = 16814738
	be = af
	ch = ad
	d7 = ad
	d8 = ad
	d9 = ad
	ci = ad
cb:
	ij = m.G1
	if ij == 2 {
		goto cc
	}
	cj = ad
cd:
	iq = m.G1
	if iq == 0 {
		goto ce
	}
	bf = aE
	bg = d7
	ck = d8
	cl = d9
cf:
	ix = m.G1
	ed = 0
	if base.B2i32(ix == ed)|base.B2i32(cj == ed) != 0 {
		goto cg
	}
	ee = bf
ch:
	iA = m.G1
	if iA == 0 {
		goto ci
	}
	bh = x
	cm = ee
	cn = ch
	co = ci
cj:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(cj == 1) != 0 {
		goto ck
	}
	ei = bh
cl:
	iJ = m.G1
	if iJ == 0 {
		goto cm
	}
o:
	iT = m.G1
	if iT == 1 {
		J = cd
		K = ce
		L = d6
		N = d0
		O = d1
		P = d2
		Q = i
		R = d3
		S = cf
		T = 8
		goto b
	}
	goto e
ca:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 36
	h8 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(H)))
	ia = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(H)+16))
	id = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(H)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ih = *(*int32)(unsafe.Add(a, uint32(H)+32))
	ii = *(*int32)(unsafe.Add(a, uint32(H)+4))
	x = h9
	aE = ii
	cg = ia
	be = ib
	ch = ic
	d7 = id
	d8 = ie
	d9 = ig
	ci = ih
	goto cb
p:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = en
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = el
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = em
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 36
	goto o
cc:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	cj = ip
	goto cd
ce:
	ir = m.G0
	ea = ir - 16
	m.G0 = ea
	if aE != 0 {
		goto cn
	}
	it = *(*int32)(unsafe.Add(a, uint32(x+40)))
	iu = *(*int32)(unsafe.Add(a, uint32(x+36)))
	eb = it - iu
	ec = x + 144
co:
	iv = *(*int32)(unsafe.Add(a, uint32(ec)))
	iw = *(*int32)(unsafe.Add(a, uint32(x+180)))
	bf = iw
	bg = ea
	ck = eb
	cl = iv
	goto cf
cn:
	is = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	eb = is
	ec = aE + 8
	goto co
cg:
	m.StepsLeft = b - 1
	iy = Fn6198(m, bf)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		ej = x
		ek = bf
		el = ch
		em = ci
		en = 0
		goto p
	}
	ee = iy
	goto ch
ci:
	ef = x + 240
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(ef))))
	iC = iB | 4096
	*(*uint16)(unsafe.Add(a, uint32(ef))) = uint16(iC)
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = be
	eg = x + 260
	iD = *(*int32)(unsafe.Add(a, uint32(eg)))
	iE = *(*int32)(unsafe.Add(a, uint32(x+152)))
	iF = *(*int32)(unsafe.Add(a, uint32(x+156)))
	bh = iF
	cm = eg
	cn = iD
	co = iE
	goto cj
ck:
	m.StepsLeft = b - 1
	iH = Fn4958(m, cn, co, cl, ck, bh, cg, be)
	a = m.M
	b = m.StepsLeft
	eh = 1
	iI = m.G1
	if iI == eh {
		ej = bh
		ek = cm
		el = cn
		em = co
		en = eh
		goto p
	}
	ei = iH
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(cm))) = ei
	m.G0 = bg + 16
	goto o
aU:
	m.G0 = af + 16
	goto aV
}
func Fn8312(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dn, do, dp, dq, dr, C, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var c, o, b2, U, at, r, s, b3, t, dB, dC, dD, dE, dF, dG, dH int32
	var d, dI, dJ, b4, au, ab, dK, b5, dL, b6, dM, av, dN, b7, bq, dO int32
	var dP, aw, dQ, b8, ax, ay, dR, b9, dS, V, br, dT, dU, ca, dV, az int32
	var dW, D, dX, dY, dZ, cb, d0, cc, d1, cd, ce, E, J, d2, cf, K int32
	var W, L, X, O, bs, d3, d4, d5, bt, d6, aA, aB, d7, d8, d9, ea int32
	var cg, aC, bu, aD, aE, aF, eb, ec, ac, ed, ee, ef, aG, aH, aI, aJ int32
	var aK, aL, eg, eh, ch, ad, aM, ei, ci, bv, ej, cj, ck, aN, ae, ek int32
	var aO, el, em, en, eo, ep, aP, eq, er, es, et, bw, cl, cm, cn, eu int32
	var ev, ew, ex, ey, ez, eA, bx, eB, eC, by, eD, aQ, aR, bz, aS, eE int32
	var co, eF, eG, aT, eH, eI, cp, cq, eJ, eK, cr, eL, cs, ct, eM, cu int32
	var cv, eN, eO, eP, eQ, eR, eS, aU, eT, eU, eV, cw, eW, aV, eX, eY int32
	var eZ, e0, v, q, cx, w, cy, x, y, z, e1, cz, aW, p, e2, e3 int32
	var cA, e4, cB, e5, aX, e6, e7, e8, e9, aY, fa, fb, fc, fd, aZ, fe int32
	var ff, fg, fh, af, fi, fj, fk, bA, fl, fm, a0, fn, fo, fp, cC, bB int32
	var fq, fr, a1, fs, ft, fu, cD, bC, fv, fw, a2, fx, fy, fz, A, F int32
	var cE, cF, cG, cH, cI, N, fA, cJ, cK, B, bD, u, bE, ag, fB, fC int32
	var fD, fE, fF, fG, fH, fI, a3, fJ, fK, fL, fM, fN, fO, fP, cL, fQ int32
	var cM, fR, a4, cN, a5, fS, cO, fT, fU, cP, fV, fW, fX, fY, fZ, f0 int32
	var cQ, f1, f2, f3, f4, f5, bF, f6, Y, cR, f7, a6, f8, f9, ga, gb int32
	var cS, a7, gc, bG, a8, P, Q, gd, cT, ge, bH, gf, gg, gh, gi, gj int32
	var bI, gk, gl, gm, ah, cU, cV, gn, gp, gq, gr, gs, gt, gu, cW, gv int32
	var cX, gw, a9, ba, gx, cY, bJ, gy, gz, R, gA, bK, cZ, gB, c0, c1 int32
	var gC, gD, gE, gF, gG, gH, bL, gI, gJ, gK, c2, gL, c3, bb, gM, c4 int32
	var gN, gO, gP, gQ, gR, bM, gS, gT, gU, S, bN, c5, gV, gW, gX, gY int32
	var gZ, g0, g1, bO, g2, g3, bc, bd, be, g4, c6, c7, g5, g6, bf, g7 int32
	var g8, g9, c8, ha, hb, bP, hc, c9, hd, he, da, db, hf, hg, hh, hi int32
	var hj, hk, bQ, hl, hm, hn, dc, ho, ai, hp, hq, hr, aj, bg, bR, bS int32
	var bT, bU, bV, bW, hs, ht, hu, dd, hv, de, bh, ak, bX, bi, bj, bk int32
	var bl, al, hw, hx, bm, hy, hz, Z, aa, am, an, ao, ap, aq, ar, hA int32
	var bY, hB, hC, hD, hE, hF, bn, hG, hH, hI, hJ, G, as, bo, df, hK int32
	var hL, hM, hN, hO, hP, hQ, bZ, hR, hS, dg, T, dh, hT, hU, hV, hW int32
	var hX, hY, di, dj, hZ, h0, h1, b0, h2, b1, h3, h4, dk, dl, h5, h6 int32
	var h7, h8, h9, ia, bp, ib, ic, id, ie, ig, e, f, g, h, i, j int32
	var k, l, n, ih, ii, ij, ik, il, im, H, in, io, ip int32
	var dm int64
	I = 0
	dn = m.G1
	if dn == 2 {
		goto s
	}
	c = l0
	o = l1
	b2 = I
	U = I
	at = I
	r = I
	s = I
	b3 = I
	t = I
t:
	dB = m.G1
	if dB == 2 {
		goto u
	}
	d = I
v:
	dI = m.G1
	if dI == 0 {
		goto w
	}
	au = b2
	ab = b3
x:
	dK = m.G1
	if dK == 0 {
		goto y
	}
	av = au
z:
	dN = m.G1
	b7 = 0
	if base.B2i32(dN == b7)|base.B2i32(d == b7) != 0 {
		goto A
	}
	aw = U
B:
	dQ = m.G1
	if aw != 0 {
		goto C
	}
	b8 = 1
D:
	if b8 == 0 {
		V = av
		br = aw
		goto E
	}
	ax = av
	ay = aw
e:
	dR = m.G1
	if dR == 0 {
		goto F
	}
	V = ax
	br = ay
E:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
	az = br
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	D = at
J:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	cb = V
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	E = cb
	J = az
N:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	cf = E
	K = s
	W = t
P:
	L = cf
	X = J
	O = D
	bs = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	aA = X
	aB = bs
S:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
U:
	d9 = m.G1
	if d9 == 0 {
		goto V
	}
	cg = L
	aC = aA
	bu = O
	aD = aB
	aE = K
	aF = W
W:
	eb = m.G1
	if eb == 0 {
		goto X
	}
	ac = cg
Y:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 4) != 0 {
		goto Z
	}
aa:
	ef = m.G1
	if ef == 0 {
		bh = c
		ak = o
		bX = ac
		bi = aC
		bj = aD
		bk = aE
		bl = aF
		al = c + 12
		goto h
	}
	aG = ac
	aH = aC
	aI = bu
	aJ = aD
	aK = aE
	aL = aF
ab:
	eg = m.G1
	if eg == 0 {
		goto ac
	}
	aN = c
	ae = o
ad:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 5) != 0 {
		goto ae
	}
	aV = aN
af:
	eX = m.G1
	if eX == 0 {
		goto ag
	}
ah:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 6) != 0 {
		goto ai
	}
aj:
	e0 = m.G1
	if e0 == 0 {
		goto ak
	}
	v = aV
	q = ae
	cx = aG
	w = aH
	cy = aI
	x = aJ
	y = aK
	z = aL
al:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	aW = cx
	p = cy
an:
	e2 = m.G1
	if e2 == 0 {
		goto ao
	}
	aX = aW
ap:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
ar:
	e8 = m.G1
	if e8 == 0 {
		goto as
	}
	aY = aX
at:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
av:
	fc = m.G1
	if fc == 0 {
		goto aw
	}
	aZ = aY
ax:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 9) != 0 {
		goto ay
	}
az:
	fg = m.G1
	if fg == 0 {
		goto aA
	}
	af = aZ
aB:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 10) != 0 {
		goto aC
	}
aD:
	fk = m.G1
	if fk == 0 {
		bh = v
		ak = q
		bX = af
		bi = w
		bj = x
		bk = y
		bl = z
		al = p + 128
		goto h
	}
	bA = af
aE:
	fl = m.G1
	if fl == 0 {
		goto aF
	}
	a0 = v
aG:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 11) != 0 {
		goto aH
	}
aI:
	fp = m.G1
	if fp == 0 {
		goto aJ
	}
	cC = a0
	bB = bA
aK:
	fq = m.G1
	if fq == 0 {
		goto aL
	}
	a1 = cC
aM:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 12) != 0 {
		goto aN
	}
aO:
	fu = m.G1
	if fu == 0 {
		goto aP
	}
	cD = a1
	bC = bB
aQ:
	fv = m.G1
	if fv == 0 {
		goto aR
	}
	a2 = cD
aS:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 13) != 0 {
		goto aT
	}
aU:
	fz = m.G1
	if fz == 0 {
		goto aV
	}
	A = a2
	F = q
	cE = bC
	cF = w
	cG = p
	cH = x
	cI = y
	N = z
aW:
	fA = m.G1
	if fA == 0 {
		goto aX
	}
	cJ = cE
	cK = cG
aY:
	B = cJ
	bD = cF
	u = cK
	bE = cH
	ag = cI
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 14) != 0 {
		goto a0
	}
	Y = bD
a1:
	cR = 1
	f7 = m.G1
	if f7 != 0 {
		goto a2
	}
	a6 = base.B2i32(Y&cR == 0)
a3:
	f8 = m.G1
	if a6|f8 == 0 {
		a7 = Y >> (uint(cR) % 32)
		goto a4
	}
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 15) != 0 {
		goto a5
	}
	cS = Y
a6:
	a7 = cS
a4:
	gc = m.G1
	if gc == 0 {
		goto a7
	}
	a8 = a7
	P = a6
	Q = ag
a8:
	gd = m.G1
	if Q != 0 {
		goto a9
	}
	cT = 1
ba:
	if cT != 0 {
		goto bb
	}
	bb = a8
bc:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 17) != 0 {
		goto bd
	}
	ai = bb
be:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(d == 18) != 0 {
		goto bf
	}
bg:
	hr = m.G1
	if hr == 0 {
		goto bh
	}
	aj = A
	bg = F
	bR = B
	bS = ai
	bT = u
	bU = P
	bV = Q
	bW = N
bi:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(d == 19) != 0 {
		goto bj
	}
	dd = bR
bk:
	hv = m.G1
	if hv != 0 {
		goto bl
	}
	de = aj + 12
bm:
	bh = aj
	ak = bg
	bX = dd
	bi = bS
	bj = bU
	bk = bV
	bl = bW
	al = de
h:
	hw = m.G1
	if hw == 0 {
		goto bn
	}
	bm = bX
bo:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(d == 20) != 0 {
		goto bp
	}
bq:
	Z = bh
	aa = ak
	am = bm
	an = bi
	ao = al
	ap = bj
	aq = bk
	ar = bl
c:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 21) != 0 {
		goto br
	}
f:
	ig = m.G1
	if ig == 0 {
		goto bs
	}
bt:
	m.StepsLeft = b
	return
s:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 36
	dr = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(C)))
	dt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	du = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(C)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(C)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(C)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = ds
	o = dA
	b2 = dt
	U = du
	at = dv
	r = dw
	s = dx
	b3 = dy
	t = dz
	goto t
a:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = n
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = l
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 36
	m.StepsLeft = b
	return
u:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	d = dH
	goto v
w:
	dJ = m.G0
	b4 = dJ - 16
	m.G0 = b4
	au = base.B2i32(c == 0)
	ab = b4
	goto x
y:
	if au != 0 {
		ax = au
		ay = U
		goto e
	}
	b5 = c & 3
	if b5 != 0 {
		ax = b5
		ay = U
		goto e
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	b6 = dL & 1
	if b6 != 0 {
		ax = b6
		ay = U
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(o)))
	av = dM
	goto z
A:
	bq = 0
	m.StepsLeft = b - 1
	dO = Fn8276(m, c, 3922, bq, bq)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		e = c
		f = o
		g = av
		h = U
		i = at
		j = r
		k = s
		l = t
		n = bq
		goto a
	}
	aw = dO
	goto B
C:
	b8 = dQ
	goto D
F:
	b9 = o + 8
	dS = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = dS + 1
	goto f
G:
	m.StepsLeft = b - 1
	dU = Fn9298(m, V, c, 0)
	a = m.M
	b = m.StepsLeft
	ca = 1
	dV = m.G1
	if dV == ca {
		e = c
		f = o
		g = V
		h = br
		i = at
		j = r
		k = s
		l = t
		n = ca
		goto a
	}
	az = dU
	goto H
I:
	if az != 0 {
		goto f
	}
	D = 0
	goto J
K:
	m.StepsLeft = b - 1
	dY = Fn9301(m, V, c, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		e = c
		f = o
		g = V
		h = az
		i = D
		j = r
		k = s
		l = t
		n = 2
		goto a
	}
	cb = dY
	goto L
M:
	cc = o + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = d1 + cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ce&31 - cd
	J = ce
	goto N
O:
	switch E {
	case 0, 4:
		Z = c
		aa = o
		am = E
		an = J
		ao = D
		ap = r
		aq = s
		ar = t
		goto c
	default:
		aG = E
		aH = J
		aI = D
		aJ = r
		aK = s
		aL = t
		goto ab
	case 6:
	case 7:
		aj = c
		bg = o
		bR = E
		bS = J
		bT = D
		bU = r
		bV = s
		bW = t
		goto bi
	case 8:
		A = c
		F = o
		cE = E
		cF = J
		cG = D
		cH = r
		cI = s
		N = t
		goto aW
	case 10:
		v = c
		q = o
		cx = E
		w = J
		cy = D
		x = r
		y = s
		z = t
		goto al
	case 12:
		cg = E
		aC = J
		bu = D
		aD = r
		aE = s
		aF = t
		goto W
	}
	cf = 0
	K = c + 12
	W = c + 20
	goto P
R:
	if X&8192 == 0 {
		goto bu
	}
	if uint32(int32(uint32(X)>>15)&127) <= uint32(L) {
		Z = c
		aa = o
		am = L
		an = X
		ao = O
		ap = K
		aq = K
		ar = W
		goto c
	}
	bt = K
bv:
	d6 = *(*int32)(unsafe.Add(a, uint32(O+bt)))
	aA = d6
	aB = bt
	goto S
bu:
	d4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if d4 <= L {
		Z = c
		aa = o
		am = L
		an = X
		ao = O
		ap = bs
		aq = K
		ar = W
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	bt = d5
	goto bv
T:
	m.StepsLeft = b - 1
	Fn8312(m, aA, o)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		e = c
		f = o
		g = L
		h = aA
		i = O
		j = aB
		k = K
		l = W
		n = 3
		goto a
	}
	goto U
V:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	L = L + 1
	X = ea
	O = O + 4
	bs = aB
	goto Q
X:
	ec = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = ec
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8312(m, ac, o)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		e = c
		f = o
		g = ac
		h = aC
		i = bu
		j = aD
		k = aE
		l = aF
		n = 4
		goto a
	}
	goto aa
ac:
	eh = *(*int32)(unsafe.Add(a, _consts[53]))
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	ad = c + 4
d:
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aM == 0 {
		goto bw
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if ei&8220 != 0 {
		goto bx
	}
	cj = aM
by:
	ck = cj
bz:
	aN = ck
	ae = eh
	goto ad
i:
	switch c {
	case 0:
		ad = 20116356
		goto d
	default:
	case 2:
		goto bA
	case 6:
		goto bB
	}
	if c&1 != 0 {
		goto bC
	}
	ch = 20117852
bD:
	ad = ch
	goto d
bB:
	ad = 20116352
	goto d
bA:
	ad = 20116348
	goto d
bC:
	ch = 20116284
	goto bD
bw:
	ck = 0
	goto bz
bx:
	ci = aM
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ci+20)))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if ej&8220 != 0 {
		ci = bv
		goto bE
	}
	cj = bv
	goto by
ae:
	aO = 0
	el = m.G1
	if el == 2 {
		goto bF
	}
	bw = aN
	cl = aO
	cm = aO
	cn = aO
bG:
	eu = m.G1
	if eu == 2 {
		goto bH
	}
	bx = aO
bI:
	eB = m.G1
	if eB == 0 {
		goto bJ
	}
	aQ = bw
	aR = cl
	bz = cm
	aS = cn
bK:
	eE = m.G1
	co = 0
	if base.B2i32(eE == co)|base.B2i32(bx == co) != 0 {
		goto bL
	}
	aT = aQ
bM:
	eH = m.G1
	eI = m.G1
	if eI != 0 {
		goto bN
	}
	cp = base.B2i32(aT == 2)
bO:
	if cp != 0 {
		goto bP
	}
	cq = 1
bQ:
	if cq != 0 {
		goto bR
	}
	ct = aR
bS:
	eM = m.G1
	if eM == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eW = m.G1
	if eW == 1 {
		e = aN
		f = ae
		g = aG
		h = aH
		i = aI
		j = aJ
		k = aK
		l = aL
		n = 5
		goto a
	}
	aV = cw
	goto af
bF:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	er = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	es = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	bw = eq
	cl = es
	cm = et
	cn = er
	goto bG
k:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cv
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cu
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aS
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	cw = 0
	goto j
bH:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bx = eA
	goto bI
bJ:
	eC = m.G0
	by = eC - 16
	m.G0 = by
	m.StepsLeft = b - 1
	eD = Fn7493(m, bw)
	a = m.M
	b = m.StepsLeft
	aQ = eD
	aR = 2
	bz = by
	aS = by + 15
	goto bK
bL:
	m.StepsLeft = b - 1
	eF = Fn10462(m, aQ, aS, 4850)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		cu = aQ
		cv = 0
		goto k
	}
	aT = eF
	goto bM
bN:
	cp = aS
	goto bO
bP:
	cq = eH
	goto bQ
bR:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(bx == 1) != 0 {
		goto bU
	}
	cs = aR
bV:
	ct = cs
	goto bS
bU:
	m.StepsLeft = b - 1
	eK = Fn9428(m, aT)
	a = m.M
	b = m.StepsLeft
	cr = 1
	eL = m.G1
	if eL == cr {
		cu = aT
		cv = cr
		goto k
	}
	cs = eK
	goto bV
bT:
	m.G0 = bz + 16
	cw = ct
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4959(m, ae, 16798427, ab)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		e = aV
		f = ae
		g = aG
		h = aH
		i = aI
		j = aJ
		k = aK
		l = aL
		n = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cz = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aW = base.B2i32(cz == 0)
	p = cz
	goto an
ao:
	if aW != 0 {
		bA = aW
		goto aE
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	cA = e3 & -3
	if cA != 0 {
		cC = v
		bB = cA
		goto aK
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(p+144)))
	cB = e4 & -3
	if cB != 0 {
		cD = v
		bC = cB
		goto aQ
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	aX = e5
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn8312(m, aX, q)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		e = v
		f = q
		g = aX
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 7
		goto a
	}
	goto ar
as:
	e9 = *(*int32)(unsafe.Add(a, uint32(p+80)))
	aY = e9
	goto at
au:
	m.StepsLeft = b - 1
	Fn8312(m, aY, q)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = v
		f = q
		g = aY
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 8
		goto a
	}
	goto av
aw:
	fd = *(*int32)(unsafe.Add(a, uint32(p+120)))
	aZ = fd
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn8312(m, aZ, q)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		e = v
		f = q
		g = aZ
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 9
		goto a
	}
	goto az
aA:
	fh = *(*int32)(unsafe.Add(a, uint32(p+108)))
	af = fh
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn8312(m, af, q)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = v
		f = q
		g = af
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 10
		goto a
	}
	goto aD
aF:
	fm = *(*int32)(unsafe.Add(a, _consts[53]))
	a0 = fm
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4959(m, a0, 16923989, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = a0
		f = q
		g = bA
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 11
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	fr = *(*int32)(unsafe.Add(a, _consts[53]))
	a1 = fr
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4959(m, a1, 16923950, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		e = a1
		f = q
		g = bB
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 12
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	fw = *(*int32)(unsafe.Add(a, _consts[53]))
	a2 = fw
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4959(m, a2, 16899560, 0)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		e = a2
		f = q
		g = bC
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 13
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	cJ = 1
	cK = 1073741824
	goto aY
a0:
	fC = m.G1
	if fC == 2 {
		goto bW
	}
	a3 = A
bX:
	fJ = m.G1
	if fJ == 2 {
		goto bY
	}
	cL = 0
bZ:
	fQ = m.G1
	if fQ == 0 {
		goto b0
	}
	a5 = a3
b1:
	fS = m.G1
	cO = 0
	if base.B2i32(fS == cO)|base.B2i32(cL == cO) != 0 {
		goto b2
	}
	cP = a5
b3:
	fV = m.G1
	if fV == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f6 = m.G1
	if f6 == 1 {
		e = A
		f = F
		g = B
		h = bD
		i = u
		j = bE
		k = ag
		l = N
		n = 14
		goto a
	}
	Y = bF
	goto a1
bW:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	a3 = fI
	goto bX
b5:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + cQ
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = a5
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + cQ
	bF = 0
	goto g
bY:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	cL = fP
	goto bZ
b0:
	cM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cM&1040384 != 0 {
		goto b6
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a3+16)))
	a4 = fR
b7:
	if 0 <= a4+1073741824 {
		goto b8
	}
	a5 = a4
	goto b1
b6:
	a4 = int32(uint32(cM)>>13) & 127
	goto b7
b8:
	cN = 1
	bF = a4<<(uint(cN)%32) | cN
	goto g
b2:
	m.StepsLeft = b - 1
	fT = Fn4118(m, a5)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto b5
	}
	cP = fT
	goto b3
b4:
	bF = cP
	goto g
a2:
	a6 = bE
	goto a3
a5:
	m.StepsLeft = b - 1
	ga = Fn7322(m, Y)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = A
		f = F
		g = B
		h = Y
		i = u
		j = a6
		k = ag
		l = N
		n = 15
		goto a
	}
	cS = ga
	goto a6
a7:
	bG = u - 1073741824
	if a7 <= bG {
		Z = A
		aa = F
		am = B
		an = a7
		ao = u
		ap = bG
		aq = ag
		ar = N
		goto c
	}
	a8 = B
	P = bG
	Q = base.B2i32(0 <= u)
	goto a8
a9:
	cT = gd
	goto ba
bb:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(d == 16) != 0 {
		goto b9
	}
	c3 = a8
ca:
	bb = c3
	goto bc
b9:
	bH = 0
	gf = m.G1
	if gf == 2 {
		goto cb
	}
	ah = P
	cU = bH
	cV = bH
cc:
	gn = m.G1
	if gn == 2 {
		goto cd
	}
	cW = bH
ce:
	gv = m.G1
	if gv == 0 {
		goto cf
	}
	a9 = cU
	ba = cV
cg:
	gx = m.G1
	cY = 0
	if base.B2i32(gx == cY)|base.B2i32(cW == cY) != 0 {
		goto ch
	}
	R = a9
ci:
	gA = m.G1
	if gA == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gL = m.G1
	if gL == 1 {
		e = A
		f = F
		g = B
		h = a8
		i = u
		j = P
		k = Q
		l = N
		n = 16
		goto a
	}
	c3 = c2
	goto ca
cb:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 12
	gj = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(bI)))
	gl = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	ah = gk
	cU = gl
	cV = gm
	goto cc
ck:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = ba
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 12
	c2 = 0
	goto l
cd:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cW = gu
	goto ce
cf:
	cX = ah >> 31
	gw = *(*int32)(unsafe.Add(a, _consts[54]))
	a9 = gw
	ba = cX ^ ah - cX
	goto cg
ch:
	bJ = 1
	m.StepsLeft = b - 1
	gy = Fn4097(m, a9, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == bJ {
		goto ck
	}
	R = gy
	goto ci
cj:
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if bK&16384 != 0 {
		goto cl
	}
	gB = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = ba
	c0 = bK
	c1 = 1
cm:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = c1
	if ah < 0 {
		goto cn
	}
co:
	c2 = R
	goto l
cl:
	cZ = bK&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	c0 = cZ
	c1 = ba
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(R))) = c0 & -8193
	goto co
bd:
	c4 = 0
	gN = m.G1
	if gN == 2 {
		goto cp
	}
	S = A
	bN = bb
	c5 = c4
cq:
	gV = m.G1
	if gV == 2 {
		goto cr
	}
	bO = c4
cs:
	g2 = m.G1
	if g2 == 0 {
		goto ct
	}
	bd = bN
	be = c5
cu:
	g4 = m.G1
	c6 = 0
	if base.B2i32(g4 == c6)|base.B2i32(bO == c6) != 0 {
		goto cv
	}
	bf = bd
cw:
	g7 = m.G1
	if g7 == 0 {
		goto cx
	}
	bP = bf
cy:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bO == 1) != 0 {
		goto cz
	}
cA:
	he = m.G1
	if he == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ho = m.G1
	if ho == 1 {
		e = A
		f = F
		g = B
		h = bb
		i = u
		j = P
		k = Q
		l = N
		n = 17
		goto a
	}
	ai = dc
	goto be
cp:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bM)))
	gT = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	S = gS
	bN = gU
	c5 = gT
	goto cq
n:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = db
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = S
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = be
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 12
	dc = 0
	goto m
cr:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	bO = g1
	goto cs
ct:
	g3 = m.G0
	bc = g3 - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = bN
	bd = bc + 12
	be = bc
	goto cu
cv:
	c7 = 0
	m.StepsLeft = b - 1
	g5 = Fn9803(m, S, bd, c7)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		da = bd
		db = c7
		goto n
	}
	bf = g5
	goto cw
cx:
	if !(0 <= bf) {
		hb = *(*int32)(unsafe.Add(a, uint32(be)+12))
		bP = hb
		goto cy
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(S)+1)))
	if g8&4064 != 0 {
		goto cC
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(S+20)))
	c8 = g9
cD:
	ha = *(*int32)(unsafe.Add(a, uint32(c8+bf<<2)))
	m.G0 = be + 16
	dc = ha
	goto m
cC:
	c8 = S + 16
	goto cD
cz:
	m.StepsLeft = b - 1
	Fn9804(m, S, bP)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	hd = m.G1
	if hd == c9 {
		da = bP
		db = c9
		goto n
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	Fn8312(m, ai, F)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		e = A
		f = F
		g = B
		h = ai
		i = u
		j = P
		k = Q
		l = N
		n = 18
		goto a
	}
	goto bg
bh:
	B = B + 2
	bD = ai
	u = u + 1
	bE = P
	ag = Q
	goto aZ
bj:
	m.StepsLeft = b - 1
	ht = Fn5862(m, aj, 3934, bg)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		e = aj
		f = bg
		g = bR
		h = bS
		i = bT
		j = bU
		k = bV
		l = bW
		n = 19
		goto a
	}
	dd = ht
	goto bk
bl:
	de = bT
	goto bm
bn:
	hx = *(*int32)(unsafe.Add(a, uint32(al)))
	bm = hx
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn8312(m, bm, ak)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		e = bh
		f = ak
		g = bm
		h = bi
		i = al
		j = bj
		k = bk
		l = bl
		n = 20
		goto a
	}
	goto bq
br:
	bY = 0
	hB = m.G1
	if hB == 2 {
		goto cE
	}
	G = Z
	as = 3935
	bo = aa
	df = bY
cF:
	hK = m.G1
	if hK == 2 {
		goto cG
	}
	bZ = bY
cH:
	hR = m.G1
	if hR == 0 {
		goto cI
	}
	T = df
	dh = bY
cJ:
	hT = m.G1
	if hT == 0 {
		goto cK
	}
cL:
	hY = m.G1
	di = 0
	if base.B2i32(hY == di)|base.B2i32(bZ == di) != 0 {
		goto cM
	}
cN:
	h0 = m.G1
	if h0 == 0 {
		goto o
	}
p:
	h1 = m.G1
	if h1 == 0 {
		goto cO
	}
	b0 = as
cP:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(bZ == 1) != 0 {
		goto cQ
	}
o:
	h4 = m.G1
	if h4 == 0 {
		goto cR
	}
q:
	ie = m.G1
	if ie == 1 {
		e = Z
		f = aa
		g = am
		h = an
		i = ao
		j = ap
		k = aq
		l = ar
		n = 21
		goto a
	}
	goto f
cE:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 16
	hF = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bn)))
	hH = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	G = hG
	as = hH
	bo = hI
	df = hJ
	goto cF
r:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = dl
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = G
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = T
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 16
	goto q
cG:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	bZ = hQ
	goto cH
cI:
	hS = m.G0
	dg = hS - 16
	m.G0 = dg
	T = dg
	dh = base.B2i32(G == 0)
	goto cJ
cK:
	if dh != 0 {
		goto b
	}
	if G&3 != 0 {
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(G)))
	if hU&30 != 2 {
		goto b
	}
	dm = *(*int64)(unsafe.Add(a, uint32(G+80)))
	if dm == 0 {
		goto cS
	}
	m.StepsLeft = b - 1
	hX = Fn4284(m, dm)
	a = m.M
	b = m.StepsLeft
	if hX == 0 {
		goto p
	}
b:
	goto cL
cS:
	hV = *(*int32)(unsafe.Add(a, _consts[37]))
	if hV != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	hW = Fn8244(m)
	a = m.M
	b = m.StepsLeft
	if hW != 0 {
		goto b
	}
	goto p
cM:
	dj = 1
	m.StepsLeft = b - 1
	Fn10556(m, G, as, bo, dj)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == dj {
		dk = as
		dl = 0
		goto r
	}
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = G
	b0 = T + 4
	goto cP
cQ:
	b1 = 1
	m.StepsLeft = b - 1
	Fn10556(m, G, 4878, b0, b1)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == b1 {
		dk = b0
		dl = b1
		goto r
	}
	goto o
cR:
	m.G0 = T + 16
	goto q
bs:
	m.G0 = ab + 16
	goto bt
}
func Fn8350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, dA, dB, dC, dD, dE, r, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var f, w, C, q, aO, Z, bL, bM, aP, dO, dP, dQ, dR, dS, dT, dU int32
	var g, dV, bN, bO, d, aQ, dW, bP, aR, dX, dY, dZ, d0, d1, aS, d2 int32
	var d3, d4, D, aT, aU, d5, d6, d7, d8, d9, ea, eb, aa, ec, bQ, ed int32
	var ee, H, ef, eg, bR, eh, ab, ei, ej, bS, bT, ek, el, em, aV, aW int32
	var aX, en, eo, ep, eq, er, es, aY, et, eu, ev, bU, ew, e, ex, ey int32
	var ac, E, ez, eA, bV, eB, aZ, eC, eD, I, bW, eE, a0, eF, eG, eH int32
	var eI, eJ, J, eK, eL, eM, eN, eO, a1, a2, ad, bX, bY, eP, eQ, eR int32
	var eS, eT, eU, eV, bZ, eW, eX, a3, b0, eY, eZ, e0, a4, a5, e1, b1 int32
	var e2, e3, b2, e4, e5, e6, e7, e8, e9, fa, K, fb, fc, fd, b3, fe int32
	var u, ff, a6, fg, fh, b4, L, ae, fi, fj, fk, x, af, ag, a7, a8 int32
	var c, p, fl, fm, fn, s, fo, fp, fq, a9, fr, fs, ft, fu, fv, b5 int32
	var fw, fx, ba, bb, fy, fz, fA, fB, fC, fD, fE, bc, fF, b6, fG, fH int32
	var bd, fI, fJ, b7, fK, F, fL, b8, b9, fM, fN, fO, fP, fQ, fR, ca int32
	var fS, fT, fU, cb, fV, be, fW, cc, ah, fX, cd, fY, fZ, f0, f1, f2 int32
	var ce, f3, f4, ai, bf, f5, f6, f7, f8, f9, ga, gb, gc, cf, gd, ge int32
	var cg, gf, gg, gh, gi, gj, gk, gl, ch, gm, gn, gp, ci, gq, cj, gr int32
	var ck, bg, cl, bh, y, gs, aj, gt, ak, gu, gv, gw, gx, gy, bi, gz int32
	var gA, gB, N, cm, cn, gC, gD, gE, gF, gG, gH, gI, O, gJ, gK, co int32
	var cp, z, cq, P, gL, gM, gN, cr, gO, gP, bj, gQ, al, gR, Q, gS int32
	var gT, cs, gU, am, gV, ct, gW, an, gX, gY, gZ, bk, g0, bl, g1, g2 int32
	var g3, ao, ap, aq, g4, g5, g6, g7, g8, g9, bm, ha, hb, hc, cu, hd int32
	var cv, he, hf, ar, hg, cw, hh, hi, hj, hk, hl, cx, hm, hn, as, cy int32
	var ho, bn, hp, hq, hr, hs, ht, hu, hv, hw, cz, hx, hy, bo, hz, cA int32
	var hA, hB, bp, hC, hD, hE, hF, hG, hH, cB, hI, hJ, hK, cC, hL, G int32
	var hM, hN, hO, bq, hP, at, au, hQ, cD, hR, hS, hT, hU, hV, cE, hW int32
	var hX, A, cF, hY, hZ, h0, h1, h2, h3, h4, cG, h5, h6, br, h7, h8 int32
	var bs, h9, cH, cI, ia, ib, cJ, cK, ic, id, ie, ig, ih, ii, ij, cL int32
	var ik, il, im, cM, in, R, io, ip, iq, S, cN, ir, B, is, it, iu int32
	var iv, iw, cO, av, ix, iy, bt, iz, iA, cP, aw, iB, T, iC, iD, iE int32
	var iF, iG, ax, iH, iI, iJ, iK, ay, cQ, cR, cS, iL, iM, iN, iO, iP int32
	var iQ, iR, cT, iS, iT, bu, cU, cV, cW, cX, cY, iU, az, iV, cZ, aA int32
	var c0, aB, iW, c1, iX, c2, c3, c4, c5, c6, iY, bv, bw, iZ, c7, bx int32
	var i0, i1, i2, i3, i4, i5, i6, i7, aC, i8, i9, ja, jb, jc, jd, c8 int32
	var c9, v, je, da, jf, jg, by, jh, db, ji, dc, bz, jj, dd, de, jk int32
	var jl, U, bA, jm, df, jn, jo, jp, jq, jr, js, jt, dg, ju, jv, jw int32
	var jx, jy, jz, jA, dh, jB, jC, jD, jE, di, bB, dj, jF, dk, bC, aD int32
	var jG, dl, jH, jI, jJ, jK, jL, jM, jN, dm, jO, jP, jQ, jR, jS, dn int32
	var jT, V, jU, jV, jW, jX, do, jY, jZ, dp, dq, aE, aF, aG, j0, j1 int32
	var W, aH, j2, j3, j4, aI, j5, dr, j6, j7, j8, j9, ka, bD, kb, kc int32
	var kd, aJ, aK, ds, ke, kf, kg, kh, ki, kj, kk, bE, kl, aL, km, kn int32
	var aM, ko, dt, kp, kq, du, kr, dv, ks, kt, dw, dx, ku, kv, kw, kx int32
	var ky, kz, bF, kA, kB, kC, kD, kE, bG, aN, bH, bI, bJ, kF, kG, kH int32
	var bK, kI, kJ, kK, h, i, j, k, l, n, o, kL, kM, kN, kO, kP int32
	var kQ, t, kR, kS, kT int32
	var kU, kV, kW, dy, kX, dz, kY, X int64
	_, _, _ = iA, jd, kp
	Y = 0
	dA = m.G1
	if dA == 2 {
		goto x
	}
	f = l0
	w = l1
	C = l2
	q = l3
	aO = l4
	Z = l5
	bL = Y
	bM = Y
	aP = Y
y:
	dO = m.G1
	if dO == 2 {
		goto z
	}
	g = Y
A:
	dV = m.G1
	if dV == 0 {
		goto B
	}
	d = bL
	aQ = bM
C:
	dW = m.G1
	bP = 0
	if base.B2i32(dW == bP)|base.B2i32(g == bP) != 0 {
		goto D
	}
	e = aP
E:
	ex = m.G1
	if ex == 0 {
		goto F
	}
	ac = Z
	E = aQ
G:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	aZ = ac
I:
	eC = m.G1
	eD = m.G1
	if eD != 0 {
		goto J
	}
	I = base.B2i32(aZ == 0)
K:
	if I != 0 {
		goto L
	}
	bW = 1
M:
	if bW != 0 {
		goto N
	}
	dp = f
	dq = w
	aE = q
	aF = I
	aG = E
O:
	j0 = m.G1
	if j0 == 0 {
		goto P
	}
	W = dp
	aH = dq
Q:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(g == 15) != 0 {
		goto R
	}
	aI = aH
S:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(g == 16) != 0 {
		goto T
	}
U:
	kE = m.G1
	if kE == 0 {
		goto V
	}
	bG = W
	aN = aI
	bH = aE
	bI = aF
	bJ = aG
d:
	kF = m.G1
	if kF == 0 {
		goto W
	}
	bK = bG
X:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(g == 17) != 0 {
		goto Y
	}
Z:
	kK = m.G1
	if kK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 36
	dE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(r)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(r)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = dF
	w = dN
	C = dG
	q = dH
	aO = dI
	Z = dJ
	bL = dK
	bM = dL
	aP = dM
	goto y
a:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = o
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = n
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 36
	m.StepsLeft = b
	return 0
z:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	g = dU
	goto A
B:
	bN = m.G0
	bO = bN - 32
	m.G0 = bO
	d = bO
	aQ = bN
	goto C
D:
	aR = 0
	dX = m.G1
	if dX == 2 {
		goto ab
	}
	D = Z
	aT = aR
	aU = aR
ac:
	d5 = m.G1
	if d5 == 2 {
		goto ad
	}
	aa = aR
ae:
	ec = m.G1
	bQ = 0
	if base.B2i32(ec == bQ)|base.B2i32(aa == bQ) != 0 {
		goto af
	}
	H = aT
ag:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aa == 1) != 0 {
		goto ah
	}
	ab = D
ai:
	ei = m.G1
	ej = m.G1
	if ej != 0 {
		goto aj
	}
	bS = base.B2i32(ab == 2)
ak:
	if bS != 0 {
		goto al
	}
	bT = 1
am:
	if bT != 0 {
		goto an
	}
ao:
	em = m.G1
	if em == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ew = m.G1
	if ew == 1 {
		h = f
		i = w
		j = q
		k = Z
		l = aQ
		n = aP
		o = 0
		goto a
	}
	e = bU
	goto E
ab:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 12
	d1 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	D = d2
	aT = d4
	aU = d3
	goto ac
c:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aX
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aU
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bU = 0
	goto e
ad:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aa = eb
	goto ae
af:
	m.StepsLeft = b - 1
	ed = Fn11009(m, D)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aV = D
		aW = aT
		aX = 0
		goto c
	}
	H = ed
	goto ag
ah:
	m.StepsLeft = b - 1
	eg = Fn7949(m, D)
	a = m.M
	b = m.StepsLeft
	bR = 1
	eh = m.G1
	if eh == bR {
		aV = D
		aW = H
		aX = bR
		goto c
	}
	ab = eg
	goto ai
aj:
	bS = aU
	goto ak
al:
	bT = ei
	goto am
an:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(aa == 2) != 0 {
		goto aq
	}
ar:
	goto ao
aq:
	m.StepsLeft = b - 1
	Fn7950(m, H, ab)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		aV = ab
		aW = H
		aX = 2
		goto c
	}
	goto ar
ap:
	bU = H
	goto e
F:
	ey = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ey
	kU = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = kV
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	ac = d + 8
	E = d + 4
	goto G
H:
	m.StepsLeft = b - 1
	eA = Fn11012(m, e, 2, ac, E)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eB = m.G1
	if eB == bV {
		h = f
		i = w
		j = q
		k = ac
		l = E
		n = e
		o = bV
		goto a
	}
	aZ = eA
	goto I
J:
	I = aZ
	goto K
L:
	bW = eC
	goto M
N:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(g == 2) != 0 {
		goto as
	}
	u = I
at:
	ff = m.G1
	if ff == 0 {
		goto au
	}
	L = w
	ae = E
av:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(g == 3) != 0 {
		goto aw
	}
ax:
	fk = m.G1
	if fk == 0 {
		goto ay
	}
	a8 = L
	c = u
	p = ae
az:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 4) != 0 {
		goto aA
	}
	s = a8
aB:
	fo = m.G1
	if fo == 0 {
		goto aC
	}
aD:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(g == 5) != 0 {
		goto aE
	}
	be = s
aF:
	fW = m.G1
	if fW == 0 {
		goto aG
	}
	ah = be
aH:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(g == 6) != 0 {
		goto aI
	}
	cj = ah
aJ:
	gr = m.G1
	if gr == 0 {
		goto aK
	}
	bh = cj
	y = q
aL:
	gs = m.G1
	if gs == 0 {
		goto aM
	}
	aj = bh
aN:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(g == 7) != 0 {
		goto aO
	}
	cv = aj
aP:
	he = m.G1
	if he == 0 {
		goto aQ
	}
	ar = cv
aR:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(g == 8) != 0 {
		goto aS
	}
	G = ar
aT:
	hM = m.G1
	if hM == 0 {
		goto aU
	}
	at = G
	au = y
aV:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(g == 9) != 0 {
		goto aW
	}
	R = at
aX:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(g == 10) != 0 {
		goto aY
	}
aZ:
	iq = m.G1
	if iq == 0 {
		goto a0
	}
a1:
	S = R
	cN = au
a2:
	ir = m.G1
	if ir != 0 {
		goto a3
	}
	B = base.B2i32(C == 0)
a4:
	is = m.G1
	if is == 0 {
		goto a5
	}
a6:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(g == 11) != 0 {
		goto a7
	}
a8:
	iv = m.G1
	if iv == 0 {
		goto a9
	}
	cO = S
ba:
	av = cO
f:
	ix = m.G1
	if ix == 0 {
		goto bb
	}
	bt = av
bc:
	iz = m.G1
	if iz == 0 {
		goto bd
	}
	aw = bt
be:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(g == 12) != 0 {
		goto bf
	}
bg:
	jc = m.G1
	if jc == 0 {
		goto bh
	}
	dc = aw
bi:
	bz = dc
g:
	jj = m.G1
	if jj == 0 {
		goto bj
	}
	U = f
	bA = bz
bk:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(g == 13) != 0 {
		goto bl
	}
	V = bA
bm:
	jU = m.G1
	if jU == 0 {
		goto bn
	}
bo:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(g == 14) != 0 {
		goto bp
	}
	do = U
bq:
	jY = m.G1
	if jY == 0 {
		goto br
	}
	dp = do
	dq = V
	aE = B
	aF = c
	aG = p
	goto O
as:
	a0 = 0
	eF = m.G1
	if eF == 2 {
		goto bs
	}
	a1 = w
	a2 = 336
	ad = 19466520
	bX = a0
	bY = a0
bt:
	eP = m.G1
	if eP == 2 {
		goto bu
	}
	bZ = a0
bv:
	eW = m.G1
	if eW == 0 {
		goto bw
	}
	a4 = bX
	a5 = bY
bx:
	e1 = m.G1
	b1 = 0
	if base.B2i32(e1 == b1)|base.B2i32(bZ == b1) != 0 {
		goto by
	}
	b2 = ad
bz:
	e4 = m.G1
	if e4 == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fe = m.G1
	if fe == 1 {
		h = f
		i = w
		j = q
		k = I
		l = E
		n = e
		o = 2
		goto a
	}
	u = b3
	goto at
bs:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 20
	eJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(J)))
	eL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(J)+16))
	a1 = eK
	a2 = eL
	ad = eM
	bX = eO
	bY = eN
	goto bt
bB:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = a4
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 20
	b3 = 0
	goto h
bu:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bZ = eV
	goto bv
bw:
	eX = m.G0
	a3 = eX - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	b0 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = b0
	eY = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+12)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+328)))
	a4 = e0
	a5 = a3
	goto bx
by:
	m.StepsLeft = b - 1
	e2 = Fn5533(m, a4, a1, a2, ad)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bB
	}
	b2 = e2
	goto bz
bA:
	m.G0 = a5 + 16
	b3 = b2
	goto h
au:
	a6 = u + 20
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if fg&1 != 0 {
		goto bC
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a6)))
	b4 = fh
bD:
	L = b4
	ae = a6
	goto av
bC:
	b4 = a6
	goto bD
aw:
	m.StepsLeft = b - 1
	Fn8231(m, u)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		h = f
		i = L
		j = q
		k = u
		l = ae
		n = e
		o = 3
		goto a
	}
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int64)(unsafe.Add(a, uint32(L+280))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	x = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	af = x + 108
	*(*int32)(unsafe.Add(a, uint32(x+112))) = af
	ag = x + 100
	*(*int32)(unsafe.Add(a, uint32(x+104))) = ag
	a7 = x + 72
	*(*int32)(unsafe.Add(a, uint32(x+76))) = a7
	*(*int32)(unsafe.Add(a, uint32(ag))) = ag
	*(*int32)(unsafe.Add(a, uint32(af))) = af
	*(*int32)(unsafe.Add(a, uint32(a7))) = a7
	a8 = af
	c = x
	p = ag
	goto az
aA:
	m.StepsLeft = b - 1
	fm = Fn5695(m, 12)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		h = f
		i = a8
		j = q
		k = c
		l = p
		n = e
		o = 4
		goto a
	}
	s = fm
	goto aB
aC:
	fp = 256
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(fp)
	*(*int32)(unsafe.Add(a, uint32(c+68))) = s
	*(*int32)(unsafe.Add(a, uint32(s))) = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = s
	goto aD
aE:
	a9 = 0
	fr = m.G1
	if fr == 2 {
		goto bE
	}
	ba = a9
	bb = a9
bF:
	fy = m.G1
	if fy == 2 {
		goto bG
	}
	bc = a9
bH:
	fF = m.G1
	b6 = 0
	if base.B2i32(fF == b6)|base.B2i32(bc == b6) != 0 {
		goto bI
	}
	bd = bb
bJ:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(bc == 1) != 0 {
		goto bK
	}
	F = ba
bL:
	fL = m.G1
	if fL == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fV = m.G1
	if fV == 1 {
		h = f
		i = s
		j = q
		k = c
		l = p
		n = e
		o = 5
		goto a
	}
	be = cb
	goto aF
bE:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(b5)))
	fx = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ba = fw
	bb = fx
	goto bF
j:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = b9
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ba
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 8
	cb = 0
	goto i
bG:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bc = fE
	goto bH
bI:
	m.StepsLeft = b - 1
	fG = Fn5695(m, 48)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		b8 = bb
		b9 = 0
		goto j
	}
	bd = fG
	goto bJ
bK:
	m.StepsLeft = b - 1
	fJ = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	fK = m.G1
	if fK == b7 {
		b8 = bd
		b9 = b7
		goto j
	}
	F = fJ
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bd
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 19474032
	*(*int64)(unsafe.Add(a, uint32(F))) = 770
	cb = F
	goto i
aG:
	*(*int32)(unsafe.Add(a, uint32(c+120))) = 10
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(c+92))) = cc
	*(*int32)(unsafe.Add(a, uint32(c+80))) = cc
	*(*int32)(unsafe.Add(a, uint32(c+84))) = be
	ah = c + 36
	goto aH
aI:
	cd = 0
	fY = m.G1
	if fY == 2 {
		goto bN
	}
	ai = ah
	bf = cd
bO:
	f5 = m.G1
	f6 = m.G1
	if f6 == 2 {
		goto bP
	}
	cf = cd
bQ:
	if base.B2i32(f5 == 0)|base.B2i32(cf == 0) != 0 {
		goto bR
	}
	cg = ai
bS:
	gf = m.G1
	if gf == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gq = m.G1
	if gq == 1 {
		h = f
		i = ah
		j = q
		k = c
		l = p
		n = e
		o = 6
		goto a
	}
	cj = ci
	goto aJ
bN:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 8
	f2 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	f4 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ai = f3
	bf = f4
	goto bO
bU:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ai
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = bf
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 8
	ci = 0
	goto k
bP:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cf = gc
	goto bQ
bR:
	m.StepsLeft = b - 1
	gd = Fn9282(m, ai, 19474032, bf)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto bU
	}
	cg = gd
	goto bS
bT:
	ci = cg
	goto k
aK:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 0
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(c+240))) = uint8(ck)
	*(*int64)(unsafe.Add(a, uint32(c+168))) = 0
	bg = c + 160
	*(*int32)(unsafe.Add(a, uint32(c+164))) = bg
	*(*int32)(unsafe.Add(a, uint32(c+236))) = ck
	*(*int32)(unsafe.Add(a, uint32(bg))) = bg
	cl = 2
	bh = cl
	y = base.B2i32(q == cl)
	goto aL
aM:
	if y != 0 {
		S = bh
		cN = y
		goto a2
	}
	aj = d + 8
	goto aN
aO:
	ak = 0
	gu = m.G1
	if gu == 2 {
		goto bV
	}
	N = aj
	cm = ak
	cn = ak
bW:
	gC = m.G1
	if gC == 2 {
		goto bX
	}
	O = ak
bY:
	gJ = m.G1
	if gJ == 0 {
		goto bZ
	}
	z = cm
	cq = ak
	P = cn
b0:
	gL = m.G1
	if gL == 0 {
		goto b1
	}
b2:
	gN = m.G1
	cr = 0
	if base.B2i32(gN == cr)|base.B2i32(O == cr) != 0 {
		goto b3
	}
	bj = z
b4:
	gQ = m.G1
	if gQ == 0 {
		goto b5
	}
b6:
	al = bj
b7:
	gR = m.G1
	if gR != 0 {
		goto b8
	}
	Q = P + 12
b9:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(O == 1) != 0 {
		goto ca
	}
	am = al
cb:
	gV = m.G1
	if gV == 0 {
		goto cc
	}
	an = am
cd:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(O == 2) != 0 {
		goto ce
	}
cf:
	gZ = m.G1
	if gZ == 0 {
		goto cg
	}
	bk = an
ch:
	g0 = m.G1
	if g0 == 0 {
		goto ci
	}
	bl = bk
cj:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(O == 3) != 0 {
		goto ck
	}
cl:
	g3 = m.G1
	if g3 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hd = m.G1
	if hd == 1 {
		h = f
		i = aj
		j = y
		k = c
		l = p
		n = e
		o = 7
		goto a
	}
	cv = cu
	goto aP
bV:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 12
	gy = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bi)))
	gA = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	N = gz
	cm = gA
	cn = gB
	goto bW
b:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = aq
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ao
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = P
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 12
	cu = 0
	goto l
bX:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	O = gI
	goto bY
bZ:
	gK = m.G0
	co = gK - 16
	m.G0 = co
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	z = cp
	cq = base.B2i32(cp == 0)
	P = co
	goto b0
b1:
	if cq != 0 {
		goto m
	}
	if z&3 != 0 {
		goto m
	}
	gM = *(*int32)(unsafe.Add(a, uint32(z)))
	if gM&31 == 5 {
		al = z
		goto b7
	}
m:
	goto b2
b3:
	m.StepsLeft = b - 1
	gO = Fn7537(m, z, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		ao = N
		ap = z
		aq = 0
		goto b
	}
	bj = gO
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	goto b6
b8:
	Q = N
	goto b9
ca:
	m.StepsLeft = b - 1
	gT = Fn9492(m, al, Q)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gU = m.G1
	if gU == cs {
		ao = Q
		ap = al
		aq = cs
		goto b
	}
	am = gT
	goto cb
cc:
	if am != 0 {
		bk = am
		goto ch
	}
	ct = *(*int32)(unsafe.Add(a, _consts[6]))
	gW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if gW != 0 {
		bl = ct
		goto cj
	}
	an = ct
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16868703, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		ao = Q
		ap = an
		aq = 2
		goto b
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	m.G0 = P + 16
	cu = bk
	goto l
ck:
	m.StepsLeft = b - 1
	Fn4959(m, bl, 16831989, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		ao = Q
		ap = bl
		aq = 3
		goto b
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	hf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = hf
	goto aR
aS:
	cw = 0
	hh = m.G1
	if hh == 2 {
		goto cn
	}
	as = ar
	cy = cw
co:
	ho = m.G1
	if ho != 0 {
		goto cp
	}
	bn = 0
cq:
	hp = m.G1
	hq = m.G1
	if hq == 2 {
		goto cr
	}
	cz = cw
cs:
	if base.B2i32(hp == 0)|base.B2i32(cz == 0) != 0 {
		goto ct
	}
	bo = as
cu:
	hz = m.G1
	if hz == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hL = m.G1
	if hL == 1 {
		h = f
		i = ar
		j = y
		k = c
		l = p
		n = e
		o = 8
		goto a
	}
	G = cC
	goto aT
cw:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = 0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = as
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = bn
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 8
	cC = 0
	goto n
cn:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 8
	hl = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(cx)))
	hn = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	as = hm
	cy = hn
	goto co
cp:
	bn = cy
	goto cq
cr:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	cz = hw
	goto cs
ct:
	m.StepsLeft = b - 1
	hx = Fn4484(m, as)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto cw
	}
	bo = hx
	goto cu
cv:
	if bo < 0 {
		bp = bn
		goto o
	}
	cA = bo & 16777215
	hA = *(*int32)(unsafe.Add(a, _consts[58]))
	if hA <= cA {
		bp = 0
		goto o
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cA<<4)+uint32(_consts[59])))
	bp = hB
o:
	cC = bp
	goto n
aU:
	hN = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if hN != 1 {
		bG = f
		aN = G
		bH = y
		bI = c
		bJ = p
		goto d
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(G+71))))
	bq = hO & 1
	if bq != 0 {
		bG = f
		aN = G
		bH = bq
		bI = c
		bJ = p
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = hP
	au = bq
	goto aV
aW:
	cD = 0
	hR = m.G1
	if hR == 2 {
		goto cx
	}
	A = at
	cF = cD
cy:
	hY = m.G1
	if hY == 2 {
		goto cz
	}
	cG = cD
cA:
	h5 = m.G1
	if h5 == 0 {
		goto cB
	}
	br = cF
cC:
	h7 = m.G1
	if h7 == 0 {
		goto cD
	}
	bs = br
cE:
	h9 = m.G1
	cH = 0
	if base.B2i32(h9 == cH)|base.B2i32(cG == cH) != 0 {
		goto cF
	}
	cJ = A
cG:
	cK = cJ
cH:
	ic = m.G1
	if ic == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	in = m.G1
	if in == 1 {
		h = f
		i = at
		j = au
		k = c
		l = p
		n = e
		o = 9
		goto a
	}
	R = cM
	goto aX
cx:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 8
	hV = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(cE)))
	hX = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	A = hW
	cF = hX
	goto cy
cJ:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = 0
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = A
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = bs
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 8
	cM = 0
	goto p
cz:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	cG = h4
	goto cA
cB:
	h6 = *(*int32)(unsafe.Add(a, uint32(A)))
	br = base.B2i32(h6&18432 == 2048)
	goto cC
cD:
	if br != 0 {
		cK = A
		goto cH
	}
	m.StepsLeft = b - 1
	h8 = Fn7494(m, A)
	a = m.M
	b = m.StepsLeft
	bs = h8
	goto cE
cF:
	cI = 1
	m.StepsLeft = b - 1
	ia = Fn9395(m, bs, A, cI)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == cI {
		goto cJ
	}
	cJ = ia
	goto cG
cI:
	cM = cK
	goto p
aY:
	m.StepsLeft = b - 1
	Fn8231(m, R)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		h = f
		i = R
		j = au
		k = c
		l = p
		n = e
		o = 10
		goto a
	}
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	goto a1
a3:
	B = cN
	goto a4
a5:
	if B != 0 {
		av = S
		goto f
	}
	if C&3 != 0 {
		av = S
		goto f
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn8231(m, C)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		h = f
		i = S
		j = B
		k = c
		l = p
		n = e
		o = 11
		goto a
	}
	goto a8
a9:
	iw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cO = iw
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(c+256))) = av
	*(*int32)(unsafe.Add(a, uint32(c+260))) = C
	iy = *(*int32)(unsafe.Add(a, _consts[37]))
	bt = base.B2i32(iy == 0)
	goto bc
bd:
	if bt != 0 {
		aw = d + 8
		goto be
	}
	iA = 20082952
	kW = *(*int64)(unsafe.Add(a, _consts[60]))
	dy = kW + 1
	*(*int64)(unsafe.Add(a, _consts[60])) = dy
	cP = c + 8
	*(*int64)(unsafe.Add(a, uint32(cP))) = dy
	bz = cP
	goto g
bf:
	T = 0
	iC = m.G1
	if iC == 2 {
		goto cK
	}
	ay = aw
	cQ = T
	cR = T
	cS = T
cL:
	iL = m.G1
	if iL == 2 {
		goto cM
	}
	cT = T
cN:
	iS = m.G1
	if iS == 0 {
		goto cO
	}
	cZ = T
	aA = cQ
	c0 = cR
	aB = cS
cP:
	iW = m.G1
	if iW == 0 {
		goto cQ
	}
	bw = c0
cR:
	iZ = m.G1
	c7 = 0
	if base.B2i32(iZ == c7)|base.B2i32(cT == c7) != 0 {
		goto cS
	}
q:
	i1 = m.G1
	if i1 == 0 {
		goto cT
	}
r:
	jb = m.G1
	if jb == 1 {
		h = f
		i = aw
		j = B
		k = c
		l = p
		n = e
		o = 12
		goto a
	}
	goto bg
cK:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 16
	iG = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(ax)))
	iI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = iH
	cQ = iK
	cR = iI
	cS = iJ
	goto cL
cU:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = bx
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ay
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aA
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 16
	goto r
cM:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 4
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	cT = iR
	goto cN
cO:
	iT = m.G0
	bu = iT - 16
	m.G0 = bu
	cU = *(*int32)(unsafe.Add(a, _consts[35]))
	cV = *(*int32)(unsafe.Add(a, _consts[37]))
	if cV != 0 {
		az = cV
		goto s
	}
	m.StepsLeft = b - 1
	cW = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cW
	cX = 0
	cY = *(*int32)(unsafe.Add(a, uint32(cW+28)))
	if cY == cX {
		az = cX
		goto s
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	az = iU
s:
	iV = *(*int32)(unsafe.Add(a, uint32(cU+44)))
	cZ = base.B2i32(az != iV)
	aA = bu
	c0 = az
	aB = cU
	goto cP
cQ:
	if cZ == 0 {
		goto cV
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[37]))
	if c3 != 0 {
		bv = c3
		goto t
	}
	m.StepsLeft = b - 1
	c4 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = c4
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(c4+28)))
	if c6 == c5 {
		bv = c5
		goto t
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c6+12)))
	bv = iY
t:
	bw = bv
	goto cR
cV:
	c1 = aB + 48
	iX = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = iX + 1
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	*(*int32)(unsafe.Add(a, uint32(ay))) = c2
	goto q
cS:
	bx = 0
	m.StepsLeft = b - 1
	Fn11339(m, bw, aB, bx, bx, ay)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		goto cU
	}
	goto q
cT:
	m.G0 = aA + 16
	goto r
bh:
	jd = 20082952
	kX = *(*int64)(unsafe.Add(a, _consts[60]))
	dz = kX + 1
	*(*int64)(unsafe.Add(a, _consts[60])) = dz
	*(*int64)(unsafe.Add(a, uint32(c+8))) = dz
	c8 = *(*int32)(unsafe.Add(a, _consts[37]))
	if c8 != 0 {
		bz = c8
		goto g
	}
	c9 = d + 8
	v = *(*int32)(unsafe.Add(a, _consts[35]))
	je = *(*int32)(unsafe.Add(a, uint32(v+184)))
	da = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if je != da {
		goto u
	}
	jf = *(*int32)(unsafe.Add(a, uint32(v+188)))
	jg = *(*int32)(unsafe.Add(a, uint32(v+48)))
	if jf != jg {
		goto u
	}
	m.StepsLeft = b - 1
	Fn9966(m, v, da)
	a = m.M
	b = m.StepsLeft
u:
	by = v + 48
	jh = *(*int32)(unsafe.Add(a, uint32(by)))
	db = jh - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = db
	*(*int32)(unsafe.Add(a, uint32(c9))) = db
	ji = *(*int32)(unsafe.Add(a, uint32(by)))
	if ji == 0 {
		goto cW
	}
cX:
	dc = c9
	goto bi
cW:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, v+40)
	a = m.M
	b = m.StepsLeft
	goto cX
bj:
	dd = 312
	de = c + dd
	jk = *(*int32)(unsafe.Add(a, uint32(f+28)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk+12)))
	kY = *(*int64)(unsafe.Add(a, uint32(jl+dd)))
	*(*int64)(unsafe.Add(a, uint32(de))) = kY
	U = c + 328
	bA = de
	goto bk
bl:
	df = 0
	jn = m.G1
	if jn == 2 {
		goto cY
	}
	dg = df
cZ:
	ju = m.G1
	if ju == 2 {
		goto c0
	}
	dh = df
c1:
	jB = m.G1
	if jB == 0 {
		goto c2
	}
	aD = dg
c3:
	jG = m.G1
	dl = 0
	if base.B2i32(jG == dl)|base.B2i32(dh == dl) != 0 {
		goto c4
	}
c5:
	jI = m.G1
	if jI == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jT = m.G1
	if jT == 1 {
		h = U
		i = bA
		j = B
		k = c
		l = p
		n = e
		o = 13
		goto a
	}
	V = dn
	goto bm
cY:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	dg = jt
	goto cZ
c7:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	dm = 4
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + dm
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = aD
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + dm
	dn = 0
	goto v
c0:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	dh = jA
	goto c1
c2:
	jC = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if jC == 0 {
		goto c8
	}
c9:
	jE = *(*int32)(unsafe.Add(a, _consts[62]))
	if jE == 0 {
		goto da
	}
db:
	m.StepsLeft = b - 1
	bC = Fn12594(m, 1, 1408)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto dc
	}
dd:
	aD = bC
	goto c3
c8:
	jD = 1
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(jD)
	goto c9
da:
	m.StepsLeft = b - 1
	Fn9949(m, 20111776)
	a = m.M
	b = m.StepsLeft
	X = 0
	*(*int64)(unsafe.Add(a, _consts[63])) = X
	di = 20111784
	*(*int32)(unsafe.Add(a, _consts[64])) = di
	*(*int32)(unsafe.Add(a, _consts[65])) = di
	*(*int64)(unsafe.Add(a, _consts[66])) = X
	*(*int64)(unsafe.Add(a, _consts[67])) = X
	*(*int64)(unsafe.Add(a, _consts[68])) = X
	*(*int32)(unsafe.Add(a, _consts[69])) = -1
	*(*int64)(unsafe.Add(a, _consts[70])) = X
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = bB
	m.StepsLeft = b - 1
	dj = Fn12458(m, 30)
	a = m.M
	b = m.StepsLeft
	if bB < dj {
		goto de
	}
	dk = bB
df:
	*(*int32)(unsafe.Add(a, _consts[62])) = 20111776
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(dk)
	goto db
de:
	jF = base.I32_rem_u_s(int32(65536), dj)
	dk = base.B2i32(jF == 0)
	goto df
dc:
	m.StepsLeft = b - 1
	Fn9949(m, bC+1352)
	a = m.M
	b = m.StepsLeft
	goto dd
c4:
	m.StepsLeft = b - 1
	Fn5510(m, aD)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		goto c7
	}
	goto c5
c6:
	dn = aD
	goto v
bn:
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	*(*int32)(unsafe.Add(a, uint32(V+1404))) = c
	goto bo
bp:
	m.StepsLeft = b - 1
	jW = Fn10054(m, c, aO, e)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		h = U
		i = V
		j = B
		k = c
		l = p
		n = e
		o = 14
		goto a
	}
	do = jW
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 4
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.G0 = d + 32
	m.StepsLeft = b
	return jZ
P:
	j1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = j1
	aH = d + 8
	goto Q
R:
	m.StepsLeft = b - 1
	j3 = Fn8277(m, aH)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		h = W
		i = aH
		j = aE
		k = aF
		l = aG
		n = e
		o = 15
		goto a
	}
	aI = j3
	goto S
T:
	dr = 0
	j6 = m.G1
	if j6 == 2 {
		goto dg
	}
	aJ = W
	aK = aI
	ds = dr
dh:
	ke = m.G1
	if ke == 2 {
		goto di
	}
	bE = dr
dj:
	kl = m.G1
	if kl != 0 {
		goto dk
	}
	aL = base.B2i32(aK == 2)
dl:
	km = m.G1
	if km == 0 {
		goto dm
	}
	aM = aL
dn:
	ko = m.G1
	dt = 0
	if base.B2i32(ko == dt)|base.B2i32(bE == dt) != 0 {
		goto do
	}
dp:
	du = aM
dq:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(bE == 1) != 0 {
		goto dr
	}
ds:
	kt = m.G1
	if kt == 0 {
		goto dt
	}
du:
	kD = m.G1
	if kD == 1 {
		h = W
		i = aI
		j = aE
		k = aF
		l = aG
		n = e
		o = 16
		goto a
	}
	goto U
dg:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 12
	ka = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(bD)))
	kc = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	aJ = kb
	aK = kc
	ds = kd
	goto dh
w:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = dx
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aJ
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = dw
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 12
	goto du
di:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	bE = kk
	goto dj
dk:
	aL = ds
	goto dl
dm:
	if aL != 0 {
		du = aL
		goto dq
	}
	kn = *(*int32)(unsafe.Add(a, _consts[73]))
	aM = kn
	goto dn
do:
	m.StepsLeft = b - 1
	kp = Fn10564(m, aJ, aM, aK)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		dw = aM
		dx = 0
		goto w
	}
	goto dp
dr:
	m.StepsLeft = b - 1
	Fn5130(m, aJ)
	a = m.M
	b = m.StepsLeft
	dv = 1
	ks = m.G1
	if ks == dv {
		dw = du
		dx = dv
		goto w
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	kG = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = kG
	kH = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = kH
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4959(m, bK, 16963378, d)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		h = bK
		i = aN
		j = bH
		k = bI
		l = bJ
		n = e
		o = 17
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cp, cq, cr, cs, ct, h, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, l, e, d, n, a6, a7, a8, a9, q, r, cE, cF, cG, cH, cI int32
	var cJ, cK, o, cL, cM, ba, bb, cN, i, p, f, g, cO, G, bc, bd int32
	var aB, aC, aD, cP, cQ, S, T, cR, be, cS, cT, U, cU, C, aE, V int32
	var bf, bg, W, E, bh, aF, bi, bj, bk, bl, bm, bn, cV, X, H, bo int32
	var bp, aG, aH, cW, cX, Y, Z, cY, cZ, bq, c0, aa, c1, br, aI, bs int32
	var I, aJ, ab, c2, J, c3, c4, ac, ad, ae, c5, c6, c7, F, c8, aK int32
	var c9, aL, bt, bu, bv, bw, da, bx, by, aM, bz, bA, db, bB, dc, af int32
	var bC, bD, bE, bF, bG, dd, bH, bI, bJ, bK, bL, ag, bM, bN, bO, ah int32
	var ai, K, bP, bQ, L, bR, de, aN, bS, df, aj, ak, N, dg, bT, dh int32
	var di, dj, bU, dk, dl, dm, bV, bW, aO, al, O, dn, aP, am, bX, bY int32
	var bZ, b0, do, D, an, b1, b2, aQ, ao, aR, aS, dp, b3, dq, dr, ap int32
	var aq, ds, dt, du, ar, dv, aT, aU, b4, dw, b5, b6, as, at, b7, au int32
	var aV, av, aW, aX, dx, dy, b8, dz, aw, aY, dA, dB, dC, aZ, dD, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, dE, j, P, ch, ci, a0, Q, a1, a2 int32
	var dF, cj, ax, R, dG, ck, dH, dI, dJ, ay, dK, dL, dM, az, dN, dO int32
	var cl, cm, dP, cn, a3, dQ, dR, a4, dS, dT, dU, a5, dV, aA, dW, co int32
	var c, dX, s, t, u, v, w, x, y, z, A, dY, dZ, d0, d1, d2 int32
	var d3, k, d4, d5, d6 int32
	B = 0
	cp = m.G1
	if cp == 2 {
		goto d
	}
	l = l0
	e = l1
	d = l2
	n = l3
	a6 = B
	a7 = B
	a8 = B
	a9 = B
	q = B
	r = B
e:
	cE = m.G1
	if cE == 2 {
		goto f
	}
	o = B
g:
	cL = m.G1
	if cL == 0 {
		goto h
	}
	i = a6
	p = a7
	f = a8
	g = a9
i:
	cO = m.G1
	if cO == 0 {
		goto j
	}
k:
	G = l
	bc = n
	bd = i
	aB = p
	aC = q
	aD = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto m
	}
	S = bc
	T = bd
n:
	cR = m.G1
	be = 0
	if base.B2i32(cR == be)|base.B2i32(o == be) != 0 {
		goto o
	}
	U = T
p:
	cU = m.G1
	if cU == 0 {
		goto q
	}
	bi = G
	bj = S
	bk = U
	bl = aB
	bm = aC
	bn = aD
r:
	cV = m.G1
	if cV == 0 {
		goto s
	}
	X = bi
	H = bj
	bo = bk
	bp = bl
	aG = bm
	aH = bn
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	Y = bo
	Z = bp
v:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	aa = Y
x:
	c1 = m.G1
	if c1 == 0 {
		goto y
	}
	br = Z
z:
	aI = X
	bs = aa
	I = br
	aJ = aG
	ab = aH
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	ac = aI
	ad = bs
	ae = aJ
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	F = ad
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	bu = I
	bv = ae
	bw = ab
G:
	da = m.G1
	if da == 0 {
		c = F
		goto a
	}
	bx = ac
	by = F
	aM = bu
	bz = bv
	bA = bw
H:
	db = m.G1
	if db == 0 {
		goto I
	}
	af = bx
	bC = H
	bD = by
	bE = aM
	bF = bz
	bG = bA
J:
	dd = m.G1
	if dd == 0 {
		goto K
	}
	bL = af
	ag = e
	bM = bC
	bN = bD
	bO = f
	ah = bF
L:
	ai = bL
	K = bM
	bP = bN
	bQ = bE
	L = bO
	bR = bG
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto N
	}
	aj = bP
	ak = bQ
	N = bR
O:
	dg = m.G1
	if N != 0 {
		goto P
	}
	bT = 1
Q:
	if bT != 0 {
		goto R
	}
	aO = ai
	al = ak
	O = L
S:
	dn = m.G1
	if dn == 0 {
		goto T
	}
	bY = aO
	bZ = K
	b0 = aj
U:
	do = m.G1
	if do == 0 {
		goto V
	}
	D = bY
	an = ag
	b1 = bZ
	b2 = b0
	aQ = al
	ao = O
	aR = ah
	aS = N
W:
	dp = m.G1
	if dp == 0 {
		goto X
	}
	ap = b1
	aq = b2
Y:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
	ar = aq
aa:
	dv = m.G1
	if dv == 0 {
		goto ab
	}
	as = D
	at = an
	b7 = ap
	au = ar
	aV = aQ
	av = ao
	aW = aR
	aX = aS
ac:
	dx = m.G1
	if dx == 0 {
		goto ad
	}
	aw = as
	aY = b7
ae:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(o == 5) != 0 {
		goto af
	}
	aZ = au
ag:
	dD = m.G1
	if dD == 0 {
		c = aZ
		goto a
	}
	b9 = aw
	ca = at
	cb = aY
	cc = aZ
	cd = aV
	ce = av
	cf = aW
	cg = aX
ah:
	dE = m.G1
	if dE == 0 {
		goto ai
	}
	j = b9
	P = ca
	ch = cb
	ci = cc
	a0 = cd
	Q = ce
	a1 = cf
	a2 = cg
aj:
	dF = m.G1
	if dF == 0 {
		goto ak
	}
	ax = ch
	R = ci
al:
	dG = m.G1
	if dG == 0 {
		goto am
	}
	ay = ax
an:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 6) != 0 {
		goto ao
	}
	az = R
ap:
	dN = m.G1
	if dN == 0 {
		goto aq
	}
	cn = ay
	a3 = az
ar:
	dQ = m.G1
	if dQ == 0 {
		goto as
	}
	a4 = j
at:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(o == 7) != 0 {
		goto au
	}
	a5 = a3
av:
	dV = m.G1
	if dV == 0 {
		c = a5
		goto a
	}
	aA = a5
c:
	dW = m.G1
	if dW != 0 {
		goto aw
	}
	co = -1
ax:
	c = co
a:
	dX = m.G1
	if dX == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 40
	ct = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = cu
	e = cD
	d = cv
	n = cw
	a6 = cx
	a7 = cy
	a8 = cz
	a9 = cA
	q = cB
	r = cC
	goto e
b:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = A
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = z
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 40
	m.StepsLeft = b
	return 0
f:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	o = cK
	goto g
h:
	cM = m.G0
	ba = cM - 16
	m.G0 = ba
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	i = bb
	p = cN
	f = n + 1
	g = ba
	goto i
j:
	switch p {
	case 0:
		af = l
		bC = n
		bD = i
		bE = p
		bF = q
		bG = r
		goto J
	case 1, 2, 3:
		b9 = l
		ca = e
		cb = n
		cc = i
		cd = p
		ce = f
		cf = q
		cg = r
		goto ah
	default:
		aA = i
		goto c
	case 5:
		D = l
		an = e
		b1 = n
		b2 = i
		aQ = p
		ao = f
		aR = q
		aS = r
		goto W
	case 6:
		j = l
		P = e
		ch = n
		ci = i
		a0 = p
		Q = f
		a1 = q
		a2 = r
		goto aj
	case 7:
		c = i
		goto a
	case 8:
	case 9:
		X = l
		H = n
		bo = i
		bp = p
		aG = q
		aH = r
		goto t
	case 10:
		as = l
		at = e
		b7 = n
		au = i
		aV = p
		av = f
		aW = q
		aX = r
		goto ac
	}
	goto k
m:
	cQ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	S = cQ
	T = g + 12
	goto n
o:
	m.StepsLeft = b - 1
	cS = Fn8811(m, S, e, T, f)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		s = G
		t = e
		u = S
		v = T
		w = aB
		x = f
		y = aC
		z = aD
		A = 0
		goto b
	}
	U = cS
	goto p
q:
	if U != 0 {
		c = U
		goto a
	}
	C = -1
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == C {
		goto az
	}
	bf = aE + V
aA:
	bg = base.B2i32(V == -1)
	if V == -1 {
		goto aB
	}
	W = bf
aC:
	if uint32(aE^-1) < uint32(V) {
		goto aD
	}
	E = W
aE:
	bh = base.B2i32(E < 0)
	if E < 0 {
		c = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	aF = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aF != 0 {
		G = aF
		bc = E
		bd = C
		aB = bh
		aC = W
		aD = bg
		goto l
	}
	bi = aF
	bj = E
	bk = C
	bl = bh
	bm = W
	bn = bg
	goto r
az:
	bf = C
	goto aA
aB:
	W = C
	goto aC
aD:
	E = C
	goto aE
s:
	c = 0
	goto a
u:
	cX = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = cX
	Z = g + 12
	goto v
w:
	m.StepsLeft = b - 1
	cZ = Fn8811(m, Y, e, Z, f)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c0 = m.G1
	if c0 == bq {
		s = X
		t = e
		u = H
		v = Y
		w = Z
		x = f
		y = aG
		z = aH
		A = bq
		goto b
	}
	aa = cZ
	goto x
y:
	if aa != 0 {
		c = aa
		goto a
	}
	br = 0
	goto z
B:
	J = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	c3 = base.B2i32(J == 0)
	if J == 0 {
		bx = J
		by = c3
		aM = I
		bz = aJ
		bA = ab
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ac = J
	ad = c4
	ae = g + 8
	goto C
D:
	m.StepsLeft = b - 1
	c6 = Fn8811(m, ad, e, ae, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		s = ac
		t = e
		u = H
		v = ad
		w = I
		x = f
		y = ae
		z = ab
		A = 2
		goto b
	}
	F = c6
	goto E
F:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aK != c9 {
		goto aF
	}
	aL = I
aG:
	bt = base.B2i32(F == 0)
	if F == 0 {
		aI = ac
		bs = F
		I = aL
		aJ = bt
		ab = aK
		goto A
	}
	bu = aL
	bv = bt
	bw = aK
	goto G
aF:
	aL = 1
	goto aG
I:
	if aM == 0 {
		dc = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(d))) = dc
		c = 0
		goto a
	}
	if H != 0 {
		goto aH
	}
	bB = -2
aI:
	c = bB
	goto a
aH:
	bB = -1
	goto aI
K:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(af+4)))
	bJ = af + 8
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(bK) <= uint32(bI) {
		c = bH
		goto a
	}
	bL = 0
	ag = e + 60
	bM = bI
	bN = bH
	bO = bK
	ah = bJ
	goto L
N:
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	bS = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	df = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	aj = aN
	ak = bS
	N = base.B2i32(bS == df)
	goto O
P:
	bT = dg
	goto Q
R:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(o == 3) != 0 {
		goto aJ
	}
	bU = ak
aK:
	dk = m.G1
	if dk != 0 {
		goto aL
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ah)))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = dl
	bW = dm
aM:
	aO = bW
	al = bU
	O = bV
	goto S
aJ:
	m.StepsLeft = b - 1
	di = Fn8822(m, K, L, aj)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		s = ai
		t = ag
		u = K
		v = aj
		w = ak
		x = L
		y = ah
		z = N
		A = 3
		goto b
	}
	bU = di
	goto aK
aL:
	bV = L
	bW = ai
	goto aM
T:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	am = K + al
	bX = base.B2i32(uint32(am) < uint32(O))
	if uint32(am) < uint32(O) {
		ai = aP
		K = am
		bP = bX
		bQ = al
		L = O
		bR = N
		goto M
	}
	bY = aP
	bZ = am
	b0 = bX
	goto U
V:
	c = 0
	goto a
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(D+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if b3 != dq {
		aA = b3
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ap = dr
	aq = g + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	dt = Fn8811(m, ap, an, aq, ao)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		s = D
		t = an
		u = ap
		v = aq
		w = aQ
		x = ao
		y = aR
		z = aS
		A = 4
		goto b
	}
	ar = dt
	goto aa
ab:
	if ar != 0 {
		c = ar
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if aT != 0 {
		goto aN
	}
	b6 = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	c = 0
	goto a
aN:
	aU = -1
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dw = base.I32_div_u_s(aU, aT)
	if uint32(dw) <= uint32(b4) {
		c = aU
		goto a
	}
	b5 = aT * b4
	if b5 < 0 {
		c = aU
		goto a
	}
	b6 = b5
	goto aO
ad:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(as+4))))
	b8 = dy & 128
	if b8 != 0 {
		aA = au
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(as+20)))
	aw = dz
	aY = b8
	goto ae
af:
	m.StepsLeft = b - 1
	dB = Fn8811(m, aw, at, d, av)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		s = aw
		t = at
		u = aY
		v = au
		w = aV
		x = av
		y = aW
		z = aX
		A = 5
		goto b
	}
	aZ = dB
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = 0
	goto a
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if base.I32_popcnt(cj) == 1 {
		ax = base.I32_ctz(cj)
		R = 0
		goto al
	}
	c = 0
	goto a
am:
	switch ax {
	case 0:
	case 1, 2, 3:
		cn = ax
		a3 = R
		goto ar
	default:
		c = R
		goto a
	}
	ck = 4
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(j+ck))))
	if dH&ck == 0 {
		dJ = *(*int32)(unsafe.Add(a, uint32(j+24)))
		ay = dJ
		goto an
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j+36)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	c = 0
	goto a
ao:
	m.StepsLeft = b - 1
	dL = Fn8811(m, ay, P, d, Q)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		s = j
		t = P
		u = ay
		v = R
		w = a0
		x = Q
		y = a1
		z = a2
		A = 6
		goto b
	}
	az = dL
	goto ap
aq:
	if az != 0 {
		c = az
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j+36))) = dO
	cl = 4
	cm = j + cl
	dP = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = dP | cl
	c = 0
	goto a
as:
	dR = *(*int32)(unsafe.Add(a, uint32(j+24)))
	a4 = dR
	goto at
au:
	m.StepsLeft = b - 1
	dT = Fn8811(m, a4, P, d, Q)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		s = a4
		t = P
		u = cn
		v = a3
		w = a0
		x = Q
		y = a1
		z = a2
		A = 7
		goto b
	}
	a5 = dT
	goto av
aw:
	co = aA
	goto ax
ay:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
}
func Fn9052(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aV, aW, aX, aY, aZ, ah, a0, a1, aa, g, a2, a3, a4, a5, a6 int32
	var a7, a8, c, a9, ai, ba, bb, x, bc, bd, be, aj, bf, y, bg, bh int32
	var bi, bj, z, bk, bl, bm, bn, A, bo, bp, bq, br, B, bs, bt, bu int32
	var bv, C, bw, bx, by, bz, D, bA, bB, ak, bC, bD, E, bE, bF, al int32
	var bG, bH, F, bI, bJ, bK, bL, G, bM, bN, bO, bP, H, bQ, bR, bS int32
	var bT, I, bU, bV, bW, bX, J, bY, bZ, b0, b1, K, b2, b3, b4, b5 int32
	var L, b6, b7, b8, b9, N, ca, cb, cc, cd, O, ce, cf, cg, ch, ab int32
	var ci, cj, P, ck, cl, cm, cn, co, cp, cq, cr, Q, cs, ct, cu, cv int32
	var cw, cx, cy, cz, am, an, cA, cB, ao, cC, cD, cE, cF, cG, cH, ap int32
	var cI, cJ, cK, cL, cM, aq, cN, k, cO, cP, ar, cQ, cR, cS, cT, cU int32
	var as, cV, cW, h, R, cX, cY, cZ, c0, c1, c2, c3, S, c4, at, c5 int32
	var au, av, c6, l, aw, T, ax, c7, ay, c8, c9, da, az, db, dc, dd int32
	var de, ac, df, dg, dh, ad, ae, di, dj, dk, dl, dm, dn, aA, do, dp int32
	var dq, dr, ds, dt, n, du, dv, dw, j, dx, dy, dz, dA, U, dB, dC int32
	var dD, dE, dF, dG, dH, dI, o, dJ, dK, dL, dM, dN, dO, dP, aB, dQ int32
	var dR, aC, dS, dT, dU, dV, dW, dX, aD, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, V, d6, d7, d8, d9, ea, eb, ec, ed, W, ee, ef, eg, eh, ei int32
	var ej, ek, el, aE, aF, em, en, aG, eo, ep, eq, er, es, et, aH, eu int32
	var ev, ew, ex, ey, aI, ez, p, eA, eB, aJ, eC, eD, eE, eF, eG, eH int32
	var eI, i, eJ, eK, eL, eM, eN, eO, eP, af, eQ, aK, eR, eS, eT, q int32
	var aL, X, aM, eU, aN, eV, eW, eX, aO, eY, eZ, aP, e0, e1, e2, e3 int32
	var e4, aQ, e5, e6, e7, e8, e9, fa, fb, fc, r, fd, fe, ff, s, fg int32
	var fh, fi, fj, t, fk, fl, fm, u, fn, fo, fp, fq, v, fr, fs, ft int32
	var Y, fu, fv, fw, fx, ag, fy, fz, fA, fB, fC, fD, fE, fF, w, fG int32
	var fH, fI, fJ, fK, fL, fM, aR, fN, fO, aS, fP, fQ, fR, fS, fT, fU int32
	var aT, fV, fW, fX, fY, fZ, f0, d, e, f, f1, f2, f3, f4, f5, f6 int32
	var aU, f7, f8, f9 int32
	Z = 0
	aV = m.G1
	if aV == 2 {
		goto l
	}
	aa = Z
	g = Z
m:
	a2 = m.G1
	if a2 == 2 {
		goto n
	}
	c = Z
o:
	a9 = m.G1
	ai = 0
	if base.B2i32(a9 == ai)|base.B2i32(c == ai) != 0 {
		goto p
	}
	x = aa
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
s:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(c == 1) != 0 {
		goto t
	}
	y = x
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
w:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(c == 2) != 0 {
		goto x
	}
	z = y
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(c == 3) != 0 {
		goto B
	}
	A = z
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
E:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(c == 4) != 0 {
		goto F
	}
	B = A
G:
	bs = m.G1
	if bs == 0 {
		goto H
	}
I:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(c == 5) != 0 {
		goto J
	}
	C = B
K:
	bw = m.G1
	if bw == 0 {
		goto L
	}
M:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(c == 6) != 0 {
		goto N
	}
	D = C
O:
	bA = m.G1
	if bA == 0 {
		goto P
	}
Q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(c == 7) != 0 {
		goto R
	}
	E = D
S:
	bE = m.G1
	if bE == 0 {
		goto T
	}
U:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(c == 8) != 0 {
		goto V
	}
	F = E
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
Y:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(c == 9) != 0 {
		goto Z
	}
	G = F
aa:
	bM = m.G1
	if bM == 0 {
		goto ab
	}
ac:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(c == 10) != 0 {
		goto ad
	}
	H = G
ae:
	bQ = m.G1
	if bQ == 0 {
		goto af
	}
ag:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(c == 11) != 0 {
		goto ah
	}
	I = H
ai:
	bU = m.G1
	if bU == 0 {
		goto aj
	}
ak:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(c == 12) != 0 {
		goto al
	}
	J = I
am:
	bY = m.G1
	if bY == 0 {
		goto an
	}
ao:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(c == 13) != 0 {
		goto ap
	}
	K = J
aq:
	b2 = m.G1
	if b2 == 0 {
		goto ar
	}
as:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(c == 14) != 0 {
		goto at
	}
	L = K
au:
	b6 = m.G1
	if b6 == 0 {
		goto av
	}
aw:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(c == 15) != 0 {
		goto ax
	}
	N = L
ay:
	ca = m.G1
	if ca == 0 {
		goto az
	}
aA:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(c == 16) != 0 {
		goto aB
	}
	O = N
aC:
	ce = m.G1
	if ce == 0 {
		goto aD
	}
aE:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(c == 17) != 0 {
		goto aF
	}
	ab = O
aG:
	ci = m.G1
	if ci == 0 {
		goto aH
	}
	P = ab
aI:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(c == 18) != 0 {
		goto aJ
	}
	k = P
aK:
	cO = m.G1
	if cO == 0 {
		goto aL
	}
aM:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(c == 19) != 0 {
		goto aN
	}
aO:
	ds = m.G1
	if ds == 0 {
		goto aP
	}
	n = k
aQ:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(c == 20) != 0 {
		goto aR
	}
	j = g
aS:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 21) != 0 {
		goto aT
	}
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	U = n
aW:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(c == 22) != 0 {
		goto aX
	}
aY:
	d4 = m.G1
	if d4 == 0 {
		goto aZ
	}
	V = U
a0:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(c == 23) != 0 {
		goto a1
	}
	p = V
a2:
	eA = m.G1
	if eA == 0 {
		goto a3
	}
a4:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(c == 24) != 0 {
		goto a5
	}
a6:
	fb = m.G1
	if fb == 0 {
		goto a7
	}
	r = p
a8:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 25) != 0 {
		goto a9
	}
	s = j
ba:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(c == 26) != 0 {
		goto bb
	}
bc:
	fi = m.G1
	if fi == 0 {
		goto bd
	}
	t = r
be:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 27) != 0 {
		goto bf
	}
	u = s
bg:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(c == 28) != 0 {
		goto bh
	}
bi:
	fp = m.G1
	if fp == 0 {
		goto bj
	}
	v = t
bk:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 29) != 0 {
		goto bl
	}
	Y = u
bm:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(c == 30) != 0 {
		goto bn
	}
bo:
	fw = m.G1
	if fw == 0 {
		goto bp
	}
	ag = v
bq:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(c == 31) != 0 {
		goto br
	}
bs:
	m.StepsLeft = b
	return
l:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aa = a0
	g = a1
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = d
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = e
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 8
	m.StepsLeft = b
	return
n:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c = a8
	goto o
p:
	m.StepsLeft = b - 1
	ba = Fn9860(m, 16873173, 5)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		d = aa
		e = g
		f = 0
		goto a
	}
	x = ba
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[74])) = x
	goto s
t:
	m.StepsLeft = b - 1
	be = Fn9860(m, 16873154, 15)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bf = m.G1
	if bf == aj {
		d = x
		e = g
		f = aj
		goto a
	}
	y = be
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[75])) = y
	goto w
x:
	m.StepsLeft = b - 1
	bi = Fn9860(m, 16855466, 5)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		d = y
		e = g
		f = 2
		goto a
	}
	z = bi
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[76])) = z
	goto A
B:
	m.StepsLeft = b - 1
	bm = Fn9860(m, 16853689, 7)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		d = z
		e = g
		f = 3
		goto a
	}
	A = bm
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[77])) = A
	goto E
F:
	m.StepsLeft = b - 1
	bq = Fn9860(m, 16894373, 5)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		d = A
		e = g
		f = 4
		goto a
	}
	B = bq
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[78])) = B
	goto I
J:
	m.StepsLeft = b - 1
	bu = Fn9860(m, 16834031, 12)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		d = B
		e = g
		f = 5
		goto a
	}
	C = bu
	goto K
L:
	*(*int32)(unsafe.Add(a, _consts[79])) = C
	goto M
N:
	m.StepsLeft = b - 1
	by = Fn9860(m, 16794728, 12)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		d = C
		e = g
		f = 6
		goto a
	}
	D = by
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[80])) = D
	goto Q
R:
	ak = 7
	m.StepsLeft = b - 1
	bC = Fn9860(m, 16904618, ak)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		d = D
		e = g
		f = ak
		goto a
	}
	E = bC
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[81])) = E
	goto U
V:
	al = 8
	m.StepsLeft = b - 1
	bG = Fn9860(m, 16904168, al)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		d = E
		e = g
		f = al
		goto a
	}
	F = bG
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[82])) = F
	goto Y
Z:
	m.StepsLeft = b - 1
	bK = Fn9860(m, 16868945, 8)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		d = F
		e = g
		f = 9
		goto a
	}
	G = bK
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[83])) = G
	goto ac
ad:
	m.StepsLeft = b - 1
	bO = Fn9860(m, 16868910, 9)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		d = G
		e = g
		f = 10
		goto a
	}
	H = bO
	goto ae
af:
	*(*int32)(unsafe.Add(a, _consts[84])) = H
	goto ag
ah:
	m.StepsLeft = b - 1
	bS = Fn9860(m, 16794783, 7)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		d = H
		e = g
		f = 11
		goto a
	}
	I = bS
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[85])) = I
	goto ak
al:
	m.StepsLeft = b - 1
	bW = Fn9860(m, 16797423, 9)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		d = I
		e = g
		f = 12
		goto a
	}
	J = bW
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[86])) = J
	goto ao
ap:
	m.StepsLeft = b - 1
	b0 = Fn9860(m, 16873170, 8)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		d = J
		e = g
		f = 13
		goto a
	}
	K = b0
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[87])) = K
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn9860(m, 16866011, 15)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		d = K
		e = g
		f = 14
		goto a
	}
	L = b4
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[88])) = L
	goto aw
ax:
	m.StepsLeft = b - 1
	b8 = Fn9860(m, 16794791, 23)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		d = L
		e = g
		f = 15
		goto a
	}
	N = b8
	goto ay
az:
	*(*int32)(unsafe.Add(a, _consts[89])) = N
	goto aA
aB:
	m.StepsLeft = b - 1
	cc = Fn9860(m, 16788244, 15)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		d = N
		e = g
		f = 16
		goto a
	}
	O = cc
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[90])) = O
	goto aE
aF:
	m.StepsLeft = b - 1
	cg = Fn9860(m, 16831297, 5)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		d = O
		e = g
		f = 17
		goto a
	}
	ab = cg
	goto aG
aH:
	*(*int32)(unsafe.Add(a, _consts[91])) = ab
	cj = *(*int32)(unsafe.Add(a, _consts[30]))
	P = cj
	goto aI
aJ:
	cl = m.G1
	if cl == 2 {
		goto bt
	}
	Q = P
bu:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto bv
	}
	am = 0
bw:
	if base.B2i32(cs == 0)|base.B2i32(am == 0) != 0 {
		goto bx
	}
	ao = Q
by:
	cC = m.G1
	if cC == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cN = m.G1
	if cN == 1 {
		d = P
		e = g
		f = 18
		goto a
	}
	k = aq
	goto aK
bt:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	Q = cr
	goto bu
bA:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = an
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + ap
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Q
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + ap
	aq = 0
	goto g
bv:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	am = cz
	goto bw
bx:
	an = 0
	m.StepsLeft = b - 1
	cA = Fn4294(m, Q, an)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto bA
	}
	ao = cA
	goto by
bz:
	aq = ao
	goto g
aL:
	*(*int32)(unsafe.Add(a, _consts[92])) = k
	goto aM
aN:
	ar = 0
	cQ = m.G1
	if cQ == 2 {
		goto bB
	}
	h = k
	R = 4237
bC:
	cX = m.G1
	if cX == 2 {
		goto bD
	}
	S = ar
bE:
	c4 = m.G1
	if c4 != 0 {
		goto bF
	}
	at = base.B2i32(h == 0)
bG:
	c5 = m.G1
	if c5 == 0 {
		goto bH
	}
bI:
	c7 = m.G1
	ay = 0
	if base.B2i32(c7 == ay)|base.B2i32(S == ay) != 0 {
		goto bJ
	}
bK:
	c9 = m.G1
	if c9 == 0 {
		goto h
	}
d:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(S == 1) != 0 {
		goto bL
	}
bM:
	dc = m.G1
	if dc == 0 {
		goto bN
	}
bO:
	dd = m.G1
	if dd == 0 {
		goto bP
	}
	ac = h
bQ:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(S == 2) != 0 {
		goto bR
	}
bS:
	dh = m.G1
	if dh == 0 {
		goto bT
	}
h:
	dr = m.G1
	if dr == 1 {
		d = k
		e = g
		f = 19
		goto a
	}
	goto aO
bB:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	cW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	h = cV
	R = cW
	goto bC
e:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ae
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ad
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = R
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	goto h
bD:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	S = c3
	goto bE
bF:
	at = ar
	goto bG
bH:
	if at != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if au&31 != 2 {
		goto d
	}
	av = 8194
	if au&av == av {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(h+68))) = R
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	l = c6
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = l | 131072
	if l != aw {
		goto bV
	}
bW:
	goto bI
bV:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == T {
		goto bX
	}
	ax = T
bY:
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if T != l {
		l = T
		goto bU
	}
	goto bW
bX:
	ax = aw
	goto bY
bJ:
	m.StepsLeft = b - 1
	Fn4283(m, h, 4927, R)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		ad = h
		ae = 0
		goto e
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4962(m, h, 2)
	a = m.M
	b = m.StepsLeft
	az = 1
	db = m.G1
	if db == az {
		ad = h
		ae = az
		goto e
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	de = *(*int32)(unsafe.Add(a, _consts[29]))
	ac = de
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn4959(m, ac, 16803876, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		ad = ac
		ae = 2
		goto e
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	dt = *(*int32)(unsafe.Add(a, _consts[92]))
	n = dt
	goto aQ
aR:
	m.StepsLeft = b - 1
	dv = Fn9860(m, 16850424, 4)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		d = n
		e = g
		f = 20
		goto a
	}
	j = dv
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4361(m, n, j, 4238, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		d = n
		e = j
		f = 21
		goto a
	}
	goto aU
aV:
	dA = *(*int32)(unsafe.Add(a, _consts[92]))
	U = dA
	goto aW
aX:
	dC = m.G1
	if dC == 2 {
		goto bZ
	}
	o = U
b0:
	dJ = m.G1
	if dJ == 2 {
		goto b1
	}
	aB = 0
b2:
	dQ = m.G1
	if dQ == 0 {
		goto b3
	}
b4:
	dR = m.G1
	aC = 0
	if base.B2i32(dR == aC)|base.B2i32(aB == aC) != 0 {
		goto b5
	}
c:
	d3 = m.G1
	if d3 == 1 {
		d = U
		e = j
		f = 22
		goto a
	}
	goto aY
bZ:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	o = dI
	goto b0
b6:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + aD
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = o
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + aD
	goto c
b1:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aB = dP
	goto b2
b3:
	if o == 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn10974(m, o)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto b6
	}
	goto c
aZ:
	d5 = *(*int32)(unsafe.Add(a, _consts[30]))
	V = d5
	goto a0
a1:
	d7 = m.G1
	if d7 == 2 {
		goto b7
	}
	W = V
b8:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto b9
	}
	aE = 0
ca:
	if base.B2i32(ee == 0)|base.B2i32(aE == 0) != 0 {
		goto cb
	}
	aG = W
cc:
	eo = m.G1
	if eo == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ez = m.G1
	if ez == 1 {
		d = V
		e = j
		f = 23
		goto a
	}
	p = aI
	goto a2
b7:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	W = ed
	goto b8
ce:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = aF
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + aH
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = W
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + aH
	aI = 0
	goto i
b9:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aE = el
	goto ca
cb:
	aF = 0
	m.StepsLeft = b - 1
	em = Fn4294(m, W, aF)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto ce
	}
	aG = em
	goto cc
cd:
	aI = aG
	goto i
a3:
	*(*int32)(unsafe.Add(a, _consts[93])) = p
	goto a4
a5:
	aJ = 0
	eC = m.G1
	if eC == 2 {
		goto cf
	}
	i = p
cg:
	eJ = m.G1
	if eJ == 2 {
		goto ch
	}
	af = aJ
ci:
	eQ = m.G1
	if eQ != 0 {
		goto cj
	}
	aK = base.B2i32(i == 0)
ck:
	eR = m.G1
	if eR == 0 {
		goto cl
	}
cm:
	eU = m.G1
	aN = 0
	if base.B2i32(eU == aN)|base.B2i32(af == aN) != 0 {
		goto cn
	}
co:
	eW = m.G1
	if eW == 0 {
		goto j
	}
f:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(af == 1) != 0 {
		goto cp
	}
cq:
	eZ = m.G1
	if eZ == 0 {
		goto cr
	}
j:
	fa = m.G1
	if fa == 1 {
		d = p
		e = j
		f = 24
		goto a
	}
	goto a6
cf:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	i = eI
	goto cg
k:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = aP
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + aQ
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = i
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + aQ
	goto j
ch:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	af = eP
	goto ci
cj:
	aK = aJ
	goto ck
cl:
	if aK != 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if eS&31 != 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i+68))) = -1
	eT = *(*int32)(unsafe.Add(a, uint32(i)))
	q = eT
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = q | 131072
	if q != aL {
		goto ct
	}
cu:
	goto cm
ct:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == X {
		goto cv
	}
	aM = X
cw:
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if q != X {
		q = X
		goto cs
	}
	goto cu
cv:
	aM = aL
	goto cw
cn:
	m.StepsLeft = b - 1
	Fn4283(m, i, 4927, -1)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		aP = 0
		goto k
	}
	goto co
cp:
	m.StepsLeft = b - 1
	Fn4962(m, i, 2)
	a = m.M
	b = m.StepsLeft
	aO = 1
	eY = m.G1
	if eY == aO {
		aP = aO
		goto k
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fc = *(*int32)(unsafe.Add(a, _consts[93]))
	r = fc
	goto a8
a9:
	m.StepsLeft = b - 1
	fe = Fn9860(m, 16940306, 6)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		d = r
		e = j
		f = 25
		goto a
	}
	s = fe
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4361(m, r, s, 4239, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		d = r
		e = s
		f = 26
		goto a
	}
	goto bc
bd:
	fj = *(*int32)(unsafe.Add(a, _consts[93]))
	t = fj
	goto be
bf:
	m.StepsLeft = b - 1
	fl = Fn9860(m, 16873562, 5)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		d = t
		e = s
		f = 27
		goto a
	}
	u = fl
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4361(m, t, u, 4240, -1)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		d = t
		e = u
		f = 28
		goto a
	}
	goto bi
bj:
	fq = *(*int32)(unsafe.Add(a, _consts[93]))
	v = fq
	goto bk
bl:
	m.StepsLeft = b - 1
	fs = Fn9860(m, 16829795, 8)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		d = v
		e = u
		f = 29
		goto a
	}
	Y = fs
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4361(m, v, Y, 4241, 0)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		d = v
		e = Y
		f = 30
		goto a
	}
	goto bo
bp:
	fx = *(*int32)(unsafe.Add(a, _consts[93]))
	ag = fx
	goto bq
br:
	fz = m.G1
	if fz == 2 {
		goto cx
	}
	w = ag
cy:
	fG = m.G1
	if fG == 2 {
		goto cz
	}
	aR = 0
cA:
	fN = m.G1
	if fN == 0 {
		goto cB
	}
cC:
	fO = m.G1
	aS = 0
	if base.B2i32(fO == aS)|base.B2i32(aR == aS) != 0 {
		goto cD
	}
b:
	f0 = m.G1
	if f0 == 1 {
		d = ag
		e = Y
		f = 31
		goto a
	}
	goto bs
cx:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	w = fF
	goto cy
cE:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + aT
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = w
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + aT
	goto b
cz:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	aR = fM
	goto cA
cB:
	if w == 0 {
		goto b
	}
	if w&3 != 0 {
		goto b
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn10974(m, w)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto cE
	}
	goto b
	goto b
}
func Fn9431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, df, dg, dh, di, dj, d, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, b, Q, w, a2, V, r, R, am, an int32
	var W, X, Y, i, s, n, j, dA, dB, dC, dD, dE, dF, dG, t, dH int32
	var dI, Z, bP, dJ, bQ, aa, dK, dL, dM, dN, dO, ab, dP, dQ, dR, dS int32
	var dT, h, bR, bS, a3, a4, dU, dV, dW, dX, dY, dZ, d0, ao, d1, bT int32
	var ap, aq, d2, bU, d3, bV, d4, d5, u, d6, ar, a5, as, at, d7, bW int32
	var bX, au, av, d8, bY, d9, ea, bZ, eb, b0, a6, ec, ed, b1, ee, b2 int32
	var b3, a7, a8, ef, eg, eh, ei, b4, x, ej, b5, a9, ba, bb, bc, bd int32
	var ek, el, em, en, eo, ep, ac, eq, er, es, et, eu, ev, b6, ew, ex int32
	var b7, aw, ax, ay, ey, b8, b9, az, aA, ez, ca, eA, eB, eC, cb, aB int32
	var eD, cc, cd, eE, eF, be, eG, eH, ce, cf, y, f, cg, eI, bf, bg int32
	var eJ, ch, bh, ci, eK, bi, cj, eL, eM, ck, eN, bj, aC, S, o, v int32
	var p, bk, eO, cl, bl, aD, k, eP, cm, bm, cn, co, l, T, aE, eQ int32
	var aF, cp, bn, bo, cq, eR, bp, cr, eS, eT, bq, cs, br, aG, bs, ad int32
	var eU, aH, ae, eV, eW, eX, eY, eZ, aI, e0, e1, e2, e3, z, ct, cu int32
	var aJ, e4, e5, e6, e7, e8, e9, fa, aK, fb, fc, cv, fd, bt, q, cw int32
	var fe, cx, bu, aL, ff, bv, fg, cy, fh, fi, aM, fj, fk, cz, fl, bw int32
	var fm, cA, cB, fn, fo, fp, bx, by, bz, fq, fr, fs, ft, fu, fv, aN int32
	var fw, fx, fy, cC, fz, af, fA, aO, fB, bA, cD, cE, fC, bB, cF, cG int32
	var fD, fE, cH, aP, fF, ag, cI, cJ, cK, cL, fG, cM, fH, cN, fI, bC int32
	var ah, ai, aj, ak, al, fJ, cO, cP, aQ, aR, fK, cQ, fL, fM, fN, cR int32
	var aS, fO, cS, cT, fP, fQ, bD, cU, fR, cV, cW, cX, bE, fS, aT, aU int32
	var fT, fU, fV, bF, fW, aV, aW, aX, aY, aZ, a0, a1, fX, fY, fZ, cY int32
	var U, bG, bH, bI, bJ, bK, bL, bM, f0, cZ, c0, bN, c1, c2, f1, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, f2, f3, bO, f4, f5, f6, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, f7, f8, f9 int32
	var ga, gb, gc, e, gd, ge, gf int32
	var dc, dd, de int64
	g = 0
	df = m.G1
	if df == 2 {
		goto t
	}
	b = l0
	Q = l1
	w = l2
	a2 = l3
	V = g
	r = g
	R = g
	am = g
	an = g
	W = g
	X = g
	Y = g
	i = g
	s = g
	n = g
	j = g
u:
	dA = m.G1
	if dA == 2 {
		goto v
	}
	t = g
w:
	dH = m.G1
	dI = m.G1
	if dI != 0 {
		goto x
	}
	Z = base.B2i32(a2 == 0)
y:
	if Z != 0 {
		goto z
	}
	bP = 1
A:
	if bP != 0 {
		goto B
	}
C:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(t == 1) != 0 {
		goto D
	}
h:
	ex = m.G1
	if ex == 0 {
		goto E
	}
	aw = Z
	ax = am
	ay = an
F:
	ey = m.G1
	if ey == 0 {
		goto G
	}
	az = aw
	aA = ay
H:
	ez = m.G1
	if aA != 0 {
		goto I
	}
	ca = 1
J:
	if ca != 0 {
		goto K
	}
	aB = az
L:
	eD = m.G1
	if eD == 0 {
		goto M
	}
	ce = aB
	cf = ax
N:
	y = ce
	f = cf
	cg = aA
O:
	eI = m.G1
	if eI == 0 {
		goto P
	}
	aC = y
	S = V
	o = cg
	v = W
	p = X
	bk = Y
Q:
	eO = m.G1
	if eO == 0 {
		goto R
	}
	bl = aC
	aD = R
	k = bk
S:
	eP = m.G1
	if eP == 0 {
		goto T
	}
	l = bl
	T = S
	aE = aD
U:
	eQ = m.G1
	if eQ == 0 {
		goto V
	}
	br = T
	aG = r
	bs = aE
	ad = s
W:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(t == 3) != 0 {
		goto X
	}
	af = i
Y:
	fA = m.G1
	if fA == 0 {
		goto Z
	}
	ag = br
	cI = aG
	cJ = bs
	cK = af
	cL = ad
aa:
	fG = m.G1
	if fG == 0 {
		goto ab
	}
	bC = cI
	ah = cJ
	ai = cK
	aj = cL
	ak = n
	al = j
ac:
	fJ = m.G1
	if fJ == 0 {
		goto ad
	}
	aQ = ag
	aR = bC
ae:
	fK = m.G1
	if aR != 0 {
		goto af
	}
	cQ = 1
ag:
	if cQ != 0 {
		goto ah
	}
	aS = aQ
ai:
	fO = m.G1
	if fO == 0 {
		goto aj
	}
	cV = aS
	cW = aR
ak:
	cX = cV
	bE = cW
al:
	fS = m.G1
	if fS == 0 {
		goto am
	}
	aT = cX
	aU = bE
an:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(t == 5) != 0 {
		goto ao
	}
	bF = aT
ap:
	fW = m.G1
	if fW == 0 {
		goto aq
	}
ar:
	aV = bF
	aW = aU
	aX = ah
	aY = ai
	aZ = aj
	a0 = ak
	a1 = al
i:
	fX = m.G1
	if fX == 0 {
		goto as
	}
	cY = l
at:
	U = cY
	bG = aV
	bH = aW
	bI = aX
	bJ = aY
	bK = aZ
	bL = a0
	bM = a1
j:
	f0 = m.G1
	if f0 == 0 {
		goto au
	}
	c3 = U
	c4 = bG
	c5 = bH
	c6 = bI
	c7 = k
	c8 = bJ
	c9 = bK
	da = bL
	db = bM
av:
	f2 = m.G1
	if f2 == 0 {
		goto aw
	}
	bO = b
ax:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(t == 6) != 0 {
		goto ay
	}
az:
	f6 = m.G1
	if f6 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + -64
	dj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	do = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	du = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = dk
	Q = dz
	w = dl
	a2 = dm
	V = dn
	r = dp
	R = do
	am = dq
	an = dr
	W = ds
	X = dt
	Y = du
	i = dv
	s = dw
	n = dx
	j = dy
	goto u
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = P
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = O
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - -64
	m.StepsLeft = c
	return 0
v:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	t = dG
	goto w
x:
	Z = a2
	goto y
z:
	bP = dH
	goto A
B:
	dJ = m.G1
	bQ = 0
	if base.B2i32(dJ == bQ)|base.B2i32(t == bQ) != 0 {
		goto aB
	}
aC:
	eu = m.G1
	if eu == 0 {
		goto h
	}
	goto C
aB:
	aa = 0
	dK = m.G1
	if dK == 2 {
		goto aD
	}
	h = b
	bR = aa
	bS = aa
	a3 = aa
	a4 = aa
aE:
	dU = m.G1
	if dU == 2 {
		goto aF
	}
	ao = aa
aG:
	d1 = m.G1
	if d1 == 0 {
		goto aH
	}
	ap = bR
	aq = bS
aI:
	d2 = m.G1
	if aq != 0 {
		goto aJ
	}
	bU = 1
aK:
	if bU == 0 {
		x = ap
		goto b
	}
	d3 = m.G1
	bV = 0
	if base.B2i32(d3 == bV)|base.B2i32(ao == bV) != 0 {
		goto aL
	}
aM:
	d5 = m.G1
	if d5 == 0 {
		goto aN
	}
	ar = ap
	a5 = aq
	as = a3
	at = a4
aO:
	d7 = m.G1
	if d7 == 0 {
		goto aP
	}
	au = ar
	av = a5
aQ:
	d8 = m.G1
	if av != 0 {
		goto aR
	}
	bY = 1
aS:
	if bY != 0 {
		goto aT
	}
	a6 = au
aU:
	ec = m.G1
	if ec == 0 {
		goto aV
	}
	b2 = a6
	b3 = av
aW:
	a7 = b2
	a8 = b3
aX:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(ao == 2) != 0 {
		goto aY
	}
aZ:
	eh = m.G1
	if eh == 0 {
		goto a0
	}
	b4 = a7
a1:
	x = b4
b:
	ej = m.G1
	b5 = 3145728
	if base.B2i32(ej == 0)&base.B2i32(x&b5 == b5) != 0 {
		goto a2
	}
k:
	et = m.G1
	if et == 1 {
		A = b
		B = Z
		C = V
		D = r
		E = R
		F = am
		G = an
		H = W
		I = X
		J = Y
		K = i
		L = s
		N = n
		O = j
		P = 0
		goto a
	}
	goto aC
aD:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(ab)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h = dP
	bR = dT
	bS = dQ
	a3 = dR
	a4 = dS
	goto aE
d:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bd
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bc
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 20
	goto k
aF:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ao = d0
	goto aG
aH:
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = bT
	aq = base.B2i32(bT&1074288640 == 0)
	goto aI
aJ:
	bU = d2
	goto aK
aL:
	m.StepsLeft = c - 1
	Fn9394(m, h)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		a9 = ap
		ba = aq
		bb = a3
		bc = a4
		bd = 0
		goto d
	}
	goto aM
aN:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u&8192 == 0 {
		x = u
		goto b
	}
	if h == 0 {
		x = u
		goto b
	}
	if h&3 != 0 {
		x = u
		goto b
	}
	if u&1073745920 == 0 {
		x = u
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ar = u
	a5 = 1
	as = d6
	at = base.B2i32(uint32(u&532676608) < 12582912)
	goto aO
aP:
	if at != 0 {
		a7 = ar
		a8 = a5
		goto aX
	}
	bW = 127
	bX = int32(uint32(ar)>>22) & bW
	au = bX
	av = base.B2i32(bX != bW)
	goto aQ
aR:
	bY = d8
	goto aS
aT:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ao == 1) != 0 {
		goto a3
	}
	b0 = au
a4:
	a6 = b0
	goto aU
a3:
	m.StepsLeft = c - 1
	ea = Fn4484(m, h)
	a = m.M
	c = m.StepsLeft
	bZ = 1
	eb = m.G1
	if eb == bZ {
		a9 = au
		ba = av
		bb = as
		bc = at
		bd = bZ
		goto d
	}
	b0 = ea
	goto a4
aV:
	m.StepsLeft = c - 1
	ed = Fn4491(m, a6)
	a = m.M
	c = m.StepsLeft
	b1 = ed + 12
	ee = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = b1
	b3 = ee
	goto aW
aY:
	m.StepsLeft = c - 1
	Fn9378(m, h, as, 0, a8)
	a = m.M
	c = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		a9 = a7
		ba = a8
		bb = as
		bc = at
		bd = 2
		goto d
	}
	goto aZ
a0:
	ei = *(*int32)(unsafe.Add(a, uint32(h)))
	b4 = ei
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(h))) = x & -3145729
	goto k
D:
	m.StepsLeft = c - 1
	Fn9432(m, b)
	a = m.M
	c = m.StepsLeft
	b6 = 1
	ew = m.G1
	if ew == b6 {
		A = b
		B = Z
		C = V
		D = r
		E = R
		F = am
		G = an
		H = W
		I = X
		J = Y
		K = i
		L = s
		N = n
		O = j
		P = b6
		goto a
	}
	goto h
E:
	if w != 0 {
		b7 = *(*int32)(unsafe.Add(a, uint32(b)))
		aw = b7
		ax = 1
		ay = base.B2i32(uint32(b7&532676608) < 12582912)
		goto F
	}
	m.StepsLeft = c
	return 0
G:
	if ay != 0 {
		y = aw
		f = ax
		cg = ay
		goto O
	}
	b8 = 127
	b9 = int32(uint32(aw)>>22) & b8
	az = b9
	aA = base.B2i32(b9 != b8)
	goto H
I:
	ca = ez
	goto J
K:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(t == 2) != 0 {
		goto a5
	}
	cb = az
a6:
	aB = cb
	goto L
a5:
	m.StepsLeft = c - 1
	eB = Fn4484(m, b)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		A = b
		B = az
		C = V
		D = r
		E = R
		F = ax
		G = aA
		H = W
		I = X
		J = Y
		K = i
		L = s
		N = n
		O = j
		P = 2
		goto a
	}
	cb = eB
	goto a6
M:
	cc = 0
	if aB < cc {
		be = cc
		goto l
	}
	cd = aB & 16777215
	eE = *(*int32)(unsafe.Add(a, _consts[58]))
	if eE <= cd {
		be = 0
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[59])))
	be = eF
l:
	eG = *(*int32)(unsafe.Add(a, uint32(be+12)))
	eH = *(*int32)(unsafe.Add(a, uint32(b)))
	ce = eH
	cf = eG
	goto N
P:
	bf = b + 16
	bg = y & 8192
	if bg != 0 {
		goto a7
	}
	ch = bf
a8:
	bh = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bg == 0 {
		goto a9
	}
	if y&1073745920 != 0 {
		bj = bh
		goto m
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bj = eN
m:
	aC = base.B2i32(w^2147483647 < bh)
	S = bj
	o = bf
	v = bh
	p = ch
	bk = bg
	goto Q
a7:
	eJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	ch = eJ
	goto a8
a9:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	if y&31 != 26 {
		goto c
	}
	if y&118810 == 53274 {
		goto c
	}
	if y&131072 != 0 {
		goto ba
	}
	ci = 1610612736
bb:
	bi = ci
bc:
	cj = 66584576
	if bi&cj != cj {
		goto bd
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL+16))))
	ck = eM
be:
	bj = ck - f - 16
	goto m
c:
	eK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bi = eK
	goto bc
ba:
	ci = 1879048193
	goto bb
bd:
	ck = int32(uint32(bi)>>17)&508 + 12
	goto be
R:
	if aC != 0 {
		c3 = aC
		c4 = S
		c5 = r
		c6 = R
		c7 = bk
		c8 = i
		c9 = s
		da = n
		db = j
		goto av
	}
	cl = w + v
	bl = p
	aD = base.B2i32(cl <= S)
	k = cl
	goto S
T:
	if aD != 0 {
		U = bl
		bG = S
		bH = r
		bI = aD
		bJ = i
		bK = s
		bL = n
		bM = j
		goto j
	}
	if k < 1073741823-f {
		goto bf
	}
	cn = k
bg:
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	l = cn
	T = co
	aE = co & 8192
	goto U
bf:
	cm = S
bh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bm = f + cm<<1
	if bm < k {
		cm = bm
		goto bh
	}
	cn = bm
	goto bg
V:
	if aE != 0 {
		ag = T
		cI = r
		cJ = aE
		cK = i
		cL = s
		goto aa
	}
	aF = l + f
	cp = 0
	bn = b & 3
	bo = base.B2i32(b == cp) | base.B2i32(bn != cp)
	if bo != 0 {
		goto e
	}
	if T&31 != 26 {
		goto e
	}
	if T&118810 == 53274 {
		goto e
	}
	if T&131072 != 0 {
		goto bi
	}
	cq = 1610612736
bj:
	bp = cq
bk:
	cr = 66584576
	if bp&cr != cr {
		goto bl
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(eS+16))))
	bq = eT
bm:
	cs = base.B2i32(aF <= bq-16)
	if aF <= bq-16 {
		aV = cs
		aW = bo
		aX = aF
		aY = i
		aZ = bn
		a0 = n
		a1 = j
		goto i
	}
	br = cs
	aG = bo
	bs = aF
	ad = bn
	goto W
e:
	eR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bp = eR
	goto bk
bi:
	cq = 1879048193
	goto bj
bl:
	bq = int32(uint32(bp)>>17)&508 + 12
	goto bm
X:
	aH = 1
	ae = 0
	eV = m.G1
	if eV == 2 {
		goto bn
	}
	z = l
	ct = ae
	cu = ae
	aJ = ae
bo:
	e4 = m.G1
	if e4 == 2 {
		goto bp
	}
	aK = ae
bq:
	fb = m.G1
	if fb == 0 {
		goto br
	}
	bt = ct
	q = cu
	cw = ae
	dd = 0
bs:
	fe = m.G1
	if fe == 0 {
		goto bt
	}
	bv = aJ
bu:
	fg = m.G1
	cy = 0
	if base.B2i32(fg == cy)|base.B2i32(aK == cy) != 0 {
		goto bv
	}
bw:
	fi = m.G1
	if fi == 0 {
		goto bx
	}
	aM = bv
by:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aK == 1) != 0 {
		goto bz
	}
	bw = z
bA:
	fm = m.G1
	if fm == 0 {
		goto bB
	}
	cA = bw
	cB = aM
bC:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(aK == 2) != 0 {
		goto bD
	}
bE:
	fp = m.G1
	if fp == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fz = m.G1
	if fz == 1 {
		A = b
		B = l
		C = br
		D = aG
		E = bs
		F = f
		G = o
		H = v
		I = p
		J = k
		K = i
		L = ad
		N = n
		O = j
		P = 3
		goto a
	}
	af = cC
	goto Y
bn:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 16
	eZ = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	z = e0
	ct = e3
	cu = e1
	aJ = e2
	goto bo
f:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bz
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bx
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bt
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 16
	cC = 0
	goto n
bp:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	aK = fa
	goto bq
br:
	fc = m.G0
	cv = fc - 32
	m.G0 = cv
	dc = base.I64_extend_i32_u(z) * base.I64_extend_i32_u(aH)
	fd = *(*int32)(unsafe.Add(a, _consts[6]))
	bt = fd
	q = cv
	cw = base.I32_wrap_i64(int64(uint64(dc) >> 32))
	dd = dc
	goto bs
bt:
	if cw != 0 {
		aL = aJ
		goto o
	}
	de = base.I64_extend_i32_u(aH) * base.I64_extend_i32_u(f)
	if base.I32_wrap_i64(int64(uint64(de)>>32)) != 0 {
		aL = aJ
		goto o
	}
	cx = base.I32_wrap_i64(dd)
	bu = cx + base.I32_wrap_i64(de)
	if uint32(cx) <= uint32(bu) {
		aM = bu
		goto by
	}
	aL = bu
o:
	m.StepsLeft = c - 1
	ff = Fn5505(m)
	a = m.M
	c = m.StepsLeft
	if ff != 0 {
		cA = z
		cB = aL
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(q+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	bv = aL
	goto bu
bv:
	m.StepsLeft = c - 1
	Fn5506(m, bt, 16891817, q)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		bx = z
		by = bv
		bz = 0
		goto f
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.StepsLeft = c - 1
	fk = Fn5695(m, aM)
	a = m.M
	c = m.StepsLeft
	cz = 1
	fl = m.G1
	if fl == cz {
		bx = z
		by = aM
		bz = cz
		goto f
	}
	bw = fk
	goto bA
bB:
	m.G0 = q + 32
	cC = bw
	goto n
bD:
	m.StepsLeft = c - 1
	Fn5507(m)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bx = cA
		by = cB
		bz = 2
		goto f
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if aO&8192 != 0 {
		goto bG
	}
	bA = o
bH:
	cD = b + 12
	if aG != 0 {
		goto g
	}
	if aO&31 != 26 {
		goto g
	}
	if aO&127002 == 53274 {
		goto g
	}
	if aO&131072 != 0 {
		goto bI
	}
	cE = 1610612736
bJ:
	bB = cE
bK:
	cF = *(*int32)(unsafe.Add(a, uint32(cD)))
	cG = 66584576
	if bB&cG != cG {
		goto bL
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(fD+16))))
	cH = fE
bM:
	aP = cH - 16
	if aP == 0 {
		goto p
	}
	if aP == 0 {
		goto p
	}
	base.MemoryCopy(m, af, bA, aP)
p:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = cF
	*(*int32)(unsafe.Add(a, uint32(b+16))) = af
	if b == 0 {
		goto q
	}
	if ad != 0 {
		goto q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fF&-405505 | 8192
q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	aV = aP
	aW = cF
	aX = bA
	aY = af
	aZ = ad
	a0 = cD
	a1 = j
	goto i
bG:
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = fB
	goto bH
g:
	fC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bB = fC
	goto bK
bI:
	cE = 1879048193
	goto bJ
bL:
	cH = int32(uint32(bB)>>17)&508 + 12
	goto bM
ab:
	cM = b + 16
	fH = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = b + 20
	fI = *(*int32)(unsafe.Add(a, uint32(cN)))
	bC = 1
	ah = fH
	ai = fI
	aj = cN
	ak = cM
	al = base.B2i32(uint32(ag&532676608) < 12582912)
	goto ac
ad:
	if al != 0 {
		cX = ag
		bE = bC
		goto al
	}
	cO = 127
	cP = int32(uint32(ag)>>22) & cO
	aQ = cP
	aR = base.B2i32(cP != cO)
	goto ae
af:
	cQ = fK
	goto ag
ah:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(t == 4) != 0 {
		goto bN
	}
	cR = aQ
bO:
	aS = cR
	goto ai
bN:
	m.StepsLeft = c - 1
	fM = Fn4484(m, b)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		A = b
		B = l
		C = aQ
		D = aR
		E = ah
		F = f
		G = o
		H = v
		I = p
		J = k
		K = ai
		L = aj
		N = ak
		O = al
		P = 4
		goto a
	}
	cR = fM
	goto bO
aj:
	cS = 0
	if aS < cS {
		bD = cS
		goto r
	}
	cT = aS & 16777215
	fP = *(*int32)(unsafe.Add(a, _consts[58]))
	if fP <= cT {
		bD = 0
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cT<<4)+uint32(_consts[59])))
	bD = fQ
r:
	cU = bD + 12
	fR = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = cU
	cW = fR
	goto ak
am:
	aT = l + f
	aU = bE + ai
	goto an
ao:
	m.StepsLeft = c - 1
	fU = Fn5715(m, ah, aT, aU)
	a = m.M
	c = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		A = b
		B = l
		C = aT
		D = aU
		E = ah
		F = f
		G = o
		H = v
		I = p
		J = k
		K = ai
		L = aj
		N = ak
		O = al
		P = 5
		goto a
	}
	bF = fU
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(aj))) = l
	*(*int32)(unsafe.Add(a, uint32(ak))) = bF
	goto ar
as:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if fY&32 != 0 {
		fZ = *(*int32)(unsafe.Add(a, uint32(o)))
		cY = fZ
		goto at
	}
	U = o
	bG = aV
	bH = aW
	bI = aX
	bJ = aY
	bK = aZ
	bL = a0
	bM = a1
	goto j
au:
	if w != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	c2 = U + k
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(f1)
	if f < 2 {
		goto s
	}
	if f == 0 {
		goto s
	}
	base.MemoryFill(m, c2, int32(0), f)
s:
	m.StepsLeft = c
	return b
bP:
	cZ = -1
	if uint32(v+p) < uint32(Q) {
		goto bR
	}
	c0 = Q - p
bS:
	if uint32(Q) < uint32(p) {
		goto bT
	}
	bN = c0
bU:
	if bN == -1 {
		goto bV
	}
	c1 = bN + U
bW:
	base.MemoryCopy(m, U+v, c1, w)
	goto bQ
bR:
	c0 = cZ
	goto bS
bT:
	bN = cZ
	goto bU
bV:
	c1 = Q
	goto bW
aw:
	f3 = *(*int32)(unsafe.Add(a, _consts[6]))
	bO = f3
	goto ax
ay:
	m.StepsLeft = c - 1
	Fn4959(m, bO, 16863176, 0)
	a = m.M
	c = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		A = bO
		B = c3
		C = c4
		D = c5
		E = c6
		F = f
		G = o
		H = v
		I = p
		J = c7
		K = c8
		L = c9
		N = da
		O = db
		P = 6
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9554(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, eq, er, es, et, eu, G, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, Q, cq, cr, bu, al, aE, cs, bv, bw, bx, aF, am int32
	var an, eI, eJ, eK, eL, eM, eN, eO, k, eP, eQ, ct, eR, cu, cv, aG int32
	var by, e, eS, cw, bz, eT, cx, eU, eV, X, eW, cy, cz, cA, eX, eY int32
	var bA, eZ, cB, cC, e0, bB, cD, bC, Y, aH, d, f, aI, e1, Z, e2 int32
	var e3, e4, e5, e6, ao, e7, e8, e9, fa, fb, aJ, cE, cF, cG, cH, fc int32
	var fd, fe, ff, fg, fh, fi, aK, fj, fk, cI, cJ, cK, bD, fl, fm, ap int32
	var aq, ar, aL, fn, cL, aM, fo, cM, fp, fq, as, fr, cN, aa, cO, fs int32
	var cP, aN, ft, fu, cQ, fv, ab, fw, bE, fx, aO, fy, fz, bF, fA, fB int32
	var cR, fC, bG, bH, bI, bJ, fD, fE, fF, fG, fH, fI, at, fJ, fK, fL int32
	var cS, cT, fM, c, fN, fO, fP, fQ, cU, aP, p, q, fR, cV, l, n int32
	var P, aQ, bK, cW, au, fS, r, fT, fU, fV, av, fW, aR, fX, aS, fY int32
	var aT, fZ, f0, f1, cX, cY, f2, cZ, aU, bL, bM, c0, c1, c2, c3, aw int32
	var ac, c4, ax, c5, f3, f4, aV, aW, f5, bN, f6, f7, f8, f9, ga, ad int32
	var gb, gc, gd, ge, gf, gg, S, aX, bO, aY, c6, c7, gh, gi, gj, gk int32
	var gl, gm, gn, c8, gp, gq, c9, aZ, H, gr, da, db, gs, dc, bP, bQ int32
	var bR, gt, dd, gu, gv, bS, gw, gx, gy, bT, gz, gA, gB, gC, gD, gE int32
	var gF, ae, gG, gH, gI, de, gJ, df, gK, a0, gL, a1, gM, a2, gN, a3 int32
	var gO, bU, af, dg, dh, di, dj, bV, dk, dl, dm, bW, dn, do, gP, ay int32
	var dp, a4, ag, gQ, gR, gS, dq, gT, dr, a5, bX, bY, bZ, b0, gU, h int32
	var ds, b1, i, dt, gV, gW, L, a6, a7, gX, gY, gZ, j, g0, g1, du int32
	var T, g2, a8, g3, g4, g5, dv, dw, dx, g6, dy, a9, ba, bb, g7, b2 int32
	var g8, g9, ha, hb, hc, ah, hd, he, hf, hg, hh, hi, U, bc, b3, bd int32
	var dz, dA, hj, hk, hl, hm, hn, ho, hp, dB, hq, hr, dC, be, I, hs int32
	var dD, dE, ht, dF, b4, b5, b6, hu, dG, hv, hw, b7, hx, hy, hz, b8 int32
	var hA, hB, hC, hD, hE, hF, hG, ai, hH, hI, hJ, dH, hK, dI, hL, bf int32
	var hM, bg, hN, bh, hO, bi, hP, b9, aj, dJ, dK, dL, dM, ca, dN, dO int32
	var dP, cb, dQ, dR, hQ, az, dS, bj, aA, hR, hS, hT, cc, hU, dT, dU int32
	var dV, hV, dW, o, g, J, hW, aB, hX, bk, hY, hZ, h0, dX, dY, cd int32
	var h1, h2, bl, h3, bm, h4, dZ, bn, h5, ce, ak, d0, d1, d2, d3, cf int32
	var d4, d5, d6, cg, d7, d8, h6, aC, d9, bo, h7, h8, h9, ea, eb, ec int32
	var ed, ee, ia, ef, N, O, V, bp, W, ib, eg, bq, ic, br, id, ie int32
	var ig, ch, ci, cj, ck, cl, cm, cn, ih, eh, ei, ii, ij, ik, il, im int32
	var ej, in, io, R, bs, ip, iq, ir, is, it, iu, iv, aD, iw, co, ix int32
	var iy, ek, el, em, cp, iz, en, iA, iB, iC, eo, iD, iE, iF, iG, iH int32
	var iI, iJ, bt, iK, iL, iM, iN, iO, iP, ep, iQ, iR, iS, iT, iU, iV int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, iW, iX, iY int32
	var iZ, i0, i1, K, i2, i3, i4 int32
	_, _ = ie, iC
	F = 0
	eq = m.G1
	if eq == 2 {
		goto v
	}
	Q = l0
	cq = F
	cr = F
	bu = F
	al = F
	aE = F
	cs = F
	bv = F
	bw = F
	bx = F
	aF = F
	am = F
	an = F
w:
	eI = m.G1
	if eI == 2 {
		goto x
	}
	k = F
y:
	eP = m.G1
	if eP == 0 {
		goto z
	}
	aG = cq
	by = cr
	e = cs
A:
	eS = m.G1
	if aG != 0 {
		goto B
	}
	cw = 1
C:
	bz = 0
	eT = m.G1
	if base.B2i32(eT == bz)|base.B2i32(k == bz) != 0 {
		goto D
	}
	cx = bz
E:
	if cx != 0 {
		goto F
	}
	X = by
G:
	eW = m.G1
	if eW == 0 {
		goto H
	}
	bC = Q
	Y = aG
	aH = bu
	d = bv
	f = bw
	aI = bx
I:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(k == 1) != 0 {
		goto J
	}
	c = aE
K:
	fN = m.G1
	if fN == 0 {
		goto L
	}
	aP = bC
	p = aI
	q = aF
M:
	fR = m.G1
	if fR == 0 {
		goto N
	}
	cV = aP
	l = am
	n = an
O:
	P = cV
	aQ = Y
	bK = X
	cW = aH
	au = al
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = m.G1
	if fS != 0 {
		goto Q
	}
	r = aQ
R:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(k == 2) != 0 {
		goto S
	}
	av = bK
T:
	fW = m.G1
	if fW != 0 {
		goto U
	}
	aR = base.B2i32(0 < av)
V:
	fX = m.G1
	if fX == 0 {
		goto W
	}
	aS = aR
X:
	fY = m.G1
	if fY == 0 {
		goto Y
	}
	aT = aS
Z:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(k == 3) != 0 {
		goto aa
	}
	cX = aT
ab:
	cY = cX
ac:
	f2 = m.G1
	if f2 == 0 {
		goto ad
	}
	c1 = P
	c2 = cY
	c3 = av
	aw = au
ae:
	ac = c1
	c4 = c2
	ax = c3
	c5 = r
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = m.G1
	if f3 == 0 {
		goto ag
	}
	aV = c4
	aW = c5
ah:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(k == 4) != 0 {
		goto ai
	}
	df = aV
aj:
	gK = m.G1
	if gK == 0 {
		goto ak
	}
	a4 = df
	ag = aW
al:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(k == 5) != 0 {
		goto am
	}
	dq = a4
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	bY = ac
	bZ = dq
	b0 = ax
ap:
	gU = m.G1
	if gU == 0 {
		N = bY
		O = bZ
		V = b0
		bp = ag
		W = aw
		goto j
	}
	h = bY
	ds = bZ
	b1 = b0
	i = ag
	dt = aw
aq:
	gV = m.G1
	if gV == 0 {
		goto ar
	}
	L = ds
	a6 = b1
	a7 = dt
as:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(k == 6) != 0 {
		goto at
	}
	j = a7
au:
	g0 = m.G1
	if g0 == 0 {
		goto av
	}
	T = a6
aw:
	g2 = m.G1
	if g2 == 0 {
		goto ax
	}
	a8 = i
ay:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(k == 7) != 0 {
		goto az
	}
	dv = h
aA:
	dw = dv
	dx = a8
aB:
	g6 = m.G1
	if g6 == 0 {
		goto aC
	}
	ba = dw
	bb = dx
aD:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(k == 8) != 0 {
		goto aE
	}
	dI = ba
aF:
	hL = m.G1
	if hL == 0 {
		goto aG
	}
	bj = dI
	aA = bb
aH:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(k == 9) != 0 {
		goto aI
	}
	cc = bj
aJ:
	hU = m.G1
	if hU == 0 {
		eb = cc
		ec = T
		ed = aA
		ee = j
		goto aK
	}
	dT = cc
	dU = T
	dV = aA
aL:
	hV = m.G1
	if hV != 0 {
		goto aM
	}
	dW = 16941208
aN:
	o = dT
	g = dW
	J = dV
b:
	hW = m.G1
	if hW != 0 {
		goto aO
	}
	aB = base.B2i32(uint32(J) <= uint32(o))
aP:
	hX = m.G1
	if hX == 0 {
		goto aQ
	}
	bk = J
aR:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(k == 10) != 0 {
		goto aS
	}
	dX = o
aT:
	dY = dX
	cd = bk
aU:
	h1 = m.G1
	if h1 == 0 {
		goto aV
	}
	bo = dY
aW:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(k == 11) != 0 {
		goto aX
	}
	ea = bo
aY:
	eb = ea
	ec = g
	ed = cd
	ee = aB
aK:
	ia = m.G1
	if ia != 0 {
		goto aZ
	}
	ef = L
a0:
	N = ef
	O = L
	V = ec
	bp = ed
	W = ee
j:
	ib = m.G1
	if ib == 0 {
		goto a1
	}
	bq = bp
a2:
	ic = m.G1
	if ic == 0 {
		goto a3
	}
	br = O
a4:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(k == 12) != 0 {
		goto a5
	}
a6:
	ch = N
	ci = br
	cj = V
	ck = bq
	cl = W
	cm = l
	cn = n
n:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(k == 13) != 0 {
		goto a7
	}
a8:
	iU = m.G1
	if iU == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 52
	eu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(G)))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(G)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(G)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(G)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(G)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(G)+40))
	eF = *(*int32)(unsafe.Add(a, uint32(G)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(G)+48))
	eH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Q = ev
	cq = eH
	cr = ew
	bu = ex
	al = ey
	aE = eA
	cs = ez
	bv = eB
	bw = eC
	bx = eD
	aF = eE
	am = eF
	an = eG
	goto w
a:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = E
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = D
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 52
	m.StepsLeft = b
	return 0
x:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	k = eO
	goto y
z:
	eQ = m.G0
	ct = eQ - 48
	m.G0 = ct
	eR = *(*int32)(unsafe.Add(a, uint32(Q)))
	cu = 127
	cv = int32(uint32(eR)>>22) & cu
	aG = base.B2i32(cv != cu)
	by = cv
	e = ct
	goto A
B:
	cw = eS
	goto C
D:
	cx = cw
	goto E
F:
	m.StepsLeft = b - 1
	eU = Fn4484(m, Q)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		s = Q
		t = aG
		u = by
		v = bu
		w = al
		x = aE
		y = bv
		z = bw
		A = bx
		B = aF
		C = am
		D = an
		E = 0
		goto a
	}
	X = eU
	goto G
H:
	cy = Q + 16
	cz = 0
	if X < cz {
		bA = cz
		goto o
	}
	cA = X & 16777215
	eX = *(*int32)(unsafe.Add(a, _consts[58]))
	if eX <= cA {
		bA = 0
		goto o
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cA<<4)+uint32(_consts[59])))
	bA = eY
o:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	cB = 0
	cC = base.B2i32(eZ&32 == cB)
	if cC == cB {
		goto ba
	}
	bB = cy
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bC = cD
	Y = bB
	aH = cC
	d = bB + cD
	f = bA
	aI = 0
	goto I
ba:
	e0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	bB = e0
	goto bb
J:
	Z = 0
	e2 = m.G1
	if e2 == 2 {
		goto bc
	}
	aJ = Z
	cE = Z
	cF = Z
	cG = Z
	cH = Z
bd:
	fc = m.G1
	if fc == 2 {
		goto be
	}
	aK = Z
bf:
	fj = m.G1
	if fj == 0 {
		goto bg
	}
	ap = cE
	aq = cF
	ar = cG
	aL = cH
bh:
	fn = m.G1
	if fn == 0 {
		goto bi
	}
	aM = aJ
bj:
	fo = m.G1
	cM = 0
	if base.B2i32(fo == cM)|base.B2i32(aK == cM) != 0 {
		goto bk
	}
	as = ap
bl:
	fr = m.G1
	if fr == 0 {
		goto bm
	}
	aa = aM
	cO = as
bn:
	fs = m.G1
	if fs == 0 {
		goto bo
	}
	aN = cO
bp:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aK == 1) != 0 {
		goto bq
	}
	ab = aN
br:
	fw = m.G1
	if fw == 0 {
		goto bs
	}
	bE = aq
bt:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(aK == 2) != 0 {
		goto bu
	}
	bF = aa
bv:
	fA = m.G1
	if fA == 0 {
		goto bw
	}
bx:
	cR = ab
by:
	fC = m.G1
	if fC == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cT = 1
	fM = m.G1
	if fM == cT {
		s = bC
		t = Y
		u = X
		v = aH
		w = al
		x = aE
		y = d
		z = f
		A = aI
		B = aF
		C = am
		D = an
		E = cT
		goto a
	}
	c = cS
	goto K
bc:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aJ = e7
	cE = fb
	cF = e8
	cG = e9
	cH = fa
	goto bd
k:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bJ
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bG
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = aL
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 20
	cS = 0
	goto p
be:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aK = fi
	goto bf
bg:
	fk = m.G0
	cI = fk - 16
	m.G0 = cI
	cJ = aJ + 17
	cK = 24
	if uint32(cK) < uint32(cJ) {
		goto bA
	}
	bD = cK
bB:
	m.StepsLeft = b - 1
	fl = Fn5675(m, bD)
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = base.B2i32(fl == 0)
	aq = bD
	ar = cI
	aL = fm
	goto bh
bA:
	bD = cJ
	goto bB
bi:
	if ap != 0 {
		aa = aJ
		cO = ap
		goto bn
	}
	m.StepsLeft = b - 1
	cL = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cL
	aM = cL
	goto bj
bk:
	m.StepsLeft = b - 1
	fp = Fn5521(m, aM, aL, 5, aq)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		bG = aM
		bH = ap
		bI = aq
		bJ = 0
		goto k
	}
	as = fp
	goto bl
bm:
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(as+16))) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(as+12))) = cN
	cR = as
	goto by
bo:
	m.StepsLeft = b - 1
	cP = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cP
	aN = cP
	goto bp
bq:
	m.StepsLeft = b - 1
	fu = Fn5521(m, aN, aL, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fv = m.G1
	if fv == cQ {
		bG = aa
		bH = aN
		bI = aq
		bJ = cQ
		goto k
	}
	ab = fu
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = aa
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = 0
	bE = ab + 16
	goto bt
bu:
	aO = 1
	m.StepsLeft = b - 1
	fy = Fn5723(m, aO, aa, aO, aO)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == aO {
		bG = aa
		bH = ab
		bI = bE
		bJ = 2
		goto k
	}
	bF = fy
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fB)
	goto bx
bz:
	m.G0 = ar + 16
	cS = cR
	goto p
L:
	fO = *(*int32)(unsafe.Add(a, uint32(f+72)))
	fP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if fP == 1 {
		goto bC
	}
	cU = aI
bD:
	aP = base.B2i32(uint32(d) <= uint32(Y))
	p = cU
	q = fO & 1
	goto M
bC:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	cU = base.B2i32(fQ&1 == 0)
	goto bD
N:
	if aP != 0 {
		ch = aP
		ci = Y
		cj = X
		ck = aH
		cl = al
		cm = am
		cn = an
		goto n
	}
	cV = Y
	l = f + 20
	n = f + 12
	goto O
Q:
	r = cW
	goto R
S:
	m.StepsLeft = b - 1
	fU = Fn4528(m, r, d, f)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		s = P
		t = aQ
		u = bK
		v = r
		w = au
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 2
		goto a
	}
	av = fU
	goto T
U:
	aR = aQ
	goto V
W:
	if aR != 0 {
		h = P
		ds = aR
		b1 = av
		i = r
		dt = au
		goto aq
	}
	aS = base.B2i32(uint32(r) <= uint32(P))
	goto X
Y:
	if aS != 0 {
		cY = aS
		goto ac
	}
	aT = r - P
	goto Z
aa:
	m.StepsLeft = b - 1
	f0 = Fn9431(m, c, P, aT, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		s = P
		t = aT
		u = av
		v = r
		w = au
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 3
		goto a
	}
	cX = f0
	goto ab
ad:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = r + cZ
	bL = d - r
	if uint32(d) < uint32(aU) {
		goto bE
	}
	bM = cZ
bF:
	if bM == 0 {
		goto bG
	}
	if uint32(aU) < uint32(d) {
		goto bH
	}
	c0 = d
bI:
	c1 = r
	c2 = bM
	c3 = r - c0
	aw = bL
	goto ae
bE:
	bM = bL
	goto bF
bG:
	N = P
	O = r
	V = aU
	bp = r
	W = bL
	goto j
bH:
	c0 = aU
	goto bI
ag:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f4
	aV = e + 20
	aW = e + 16
	goto ah
ai:
	bN = 0
	f6 = m.G1
	if f6 == 2 {
		goto bJ
	}
	S = aV
	aX = 13
	bO = 16916325
	aY = aW
	c6 = bN
	c7 = bN
bK:
	gh = m.G1
	if gh == 2 {
		goto bL
	}
	c8 = bN
bM:
	gp = m.G1
	if gp == 0 {
		goto bN
	}
	aZ = c6
	H = c7
bO:
	gr = m.G1
	if gr == 0 {
		goto bP
	}
	bQ = aX
	bR = aZ
bQ:
	gt = m.G1
	dd = 0
	if base.B2i32(gt == dd)|base.B2i32(c8 == dd) != 0 {
		goto bR
	}
	bS = bR
bS:
	gw = m.G1
	if gw == 0 {
		goto bT
	}
bU:
	bT = bS
q:
	gz = m.G1
	if gz == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gJ = m.G1
	if gJ == 1 {
		s = ac
		t = aV
		u = ax
		v = aW
		w = aw
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 4
		goto a
	}
	df = de
	goto aj
bJ:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 24
	ga = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(ad)))
	gc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	S = gb
	aX = gc
	bO = gd
	aY = ge
	c6 = gg
	c7 = gf
	goto bK
bW:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = S
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = bR
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 24
	de = 0
	goto r
bL:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	c8 = gn
	goto bM
bN:
	gq = m.G0
	c9 = gq - 32
	m.G0 = c9
	aZ = base.B2i32(S == 0)
	H = c9
	goto bO
bP:
	if aZ == 0 {
		goto bX
	}
	db = aZ
bY:
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = S
	gs = 520
	*(*uint16)(unsafe.Add(a, uint32(H)+12)) = uint16(gs)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 4361
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = dc
	if S != 0 {
		goto bZ
	}
	bP = dc
b0:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bP
	bQ = H + 4
	bR = db
	goto bQ
bX:
	da = -1
	if aX <= 0 {
		bT = da
		goto q
	}
	db = da
	goto bY
bZ:
	bP = aX - 1
	goto b0
bR:
	m.StepsLeft = b - 1
	gu = Fn9275(m, bQ, bO, aY)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto bW
	}
	bS = gu
	goto bS
bT:
	if S == 0 {
		bT = bS
		goto q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(gx))) = uint8(gy)
	goto bU
bV:
	m.G0 = H + 32
	de = bT
	goto r
ak:
	a0 = e + 20
	if a0&3 == 0 {
		af = a0
		goto c
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if gL == 0 {
		goto b1
	}
	a1 = e + 21
	if a1&3 == 0 {
		af = a1
		goto c
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gM == 0 {
		ay = a1
		goto d
	}
	a2 = e + 22
	if a2&3 == 0 {
		af = a2
		goto c
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if gN == 0 {
		ay = a2
		goto d
	}
	a3 = e + 23
	if a3&3 == 0 {
		af = a3
		goto c
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if gO == 0 {
		ay = a3
		goto d
	}
	bU = e + 24
	if bU&3 != 0 {
		ay = bU
		goto d
	}
	af = bU
c:
	dg = af - 5
	dh = af - 4
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = 4
	dj = dg + di
	bV = dh + di
	dk = *(*int32)(unsafe.Add(a, uint32(bV)))
	dl = -2139062144
	if (16843008-dk|dk)&dl == dl {
		dg = dj
		dh = bV
		goto b2
	}
	dm = dj
	bW = bV
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 1
	do = dm + dn
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if gP != 0 {
		dm = do
		bW = bW + dn
		goto b3
	}
	ay = do
d:
	dp = ay - a0
b4:
	a4 = e + 20
	ag = dp
	goto al
b1:
	dp = 0
	goto b4
am:
	m.StepsLeft = b - 1
	gR = Fn9431(m, c, a4, ag, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		s = ac
		t = a4
		u = ax
		v = ag
		w = aw
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 5
		goto a
	}
	dq = gR
	goto an
ao:
	dr = 1
	a5 = ac + dr
	bX = ax + dr
	if bX != 0 {
		ac = a5
		c4 = a5
		ax = bX
		c5 = ag
		goto af
	}
	bY = a5
	bZ = a5
	b0 = bX
	goto ap
ar:
	gW = *(*int32)(unsafe.Add(a, uint32(l)))
	L = b1 + i
	a6 = 16951115
	a7 = gW
	goto as
at:
	m.StepsLeft = b - 1
	gY = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, i, d, f)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		s = h
		t = L
		u = a6
		v = i
		w = a7
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 6
		goto a
	}
	j = gY
	goto au
av:
	switch j {
	case 0:
		o = h
		g = a6
		J = i
		goto b
	case 1, 2, 3, 4, 5, 6, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto b5
	case 7:
		goto b6
	case 8:
		goto b7
	case 9:
		goto b8
	case 10:
		goto b9
	case 11:
		goto ca
	case 12:
		goto cb
	case 13:
		goto cc
	case 27:
		goto cd
	default:
	}
	g1 = base.B2i32(j == 127)
	if j == 127 {
		dT = h
		dU = g1
		dV = i
		goto aL
	}
b5:
	du = p & base.B2i32(uint32(j-32) < 95)
	if du != 0 {
		N = h
		O = L
		V = du
		bp = i
		W = j
		goto j
	}
	T = base.B2i32(uint32(i) <= uint32(h))
	goto aw
cd:
	o = h
	g = 16891713
	J = i
	goto b
b6:
	o = h
	g = 16911504
	J = i
	goto b
b7:
	o = h
	g = 16910524
	J = i
	goto b
ca:
	o = h
	g = 16783970
	J = i
	goto b
cb:
	o = h
	g = 16864508
	J = i
	goto b
b8:
	o = h
	g = 16799696
	J = i
	goto b
cc:
	o = h
	g = 16832098
	J = i
	goto b
b9:
	o = h
	g = 16847734
	J = i
	goto b
ax:
	if T != 0 {
		dw = h
		dx = i
		goto aB
	}
	a8 = i - h
	goto ay
az:
	m.StepsLeft = b - 1
	g4 = Fn9431(m, c, h, a8, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		s = h
		t = L
		u = T
		v = a8
		w = j
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 7
		goto a
	}
	dv = g4
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if q != 0 {
		goto ce
	}
	if uint32(j) < 256 {
		goto cf
	}
	dy = 16777316
cg:
	a9 = dy
l:
	ba = a9
	bb = e + 34
	goto aD
ce:
	if uint32(j) <= 126 {
		goto ch
	}
	if !(uint32(j) <= 65535) {
		a9 = 16777323
		goto l
	}
ci:
	a9 = 16916311
	goto l
ch:
	if uint32(j) < 32 {
		goto ci
	}
	a9 = 16910090
	goto l
cf:
	dy = 16916325
	goto cg
aE:
	b2 = 0
	g8 = m.G1
	if g8 == 2 {
		goto cj
	}
	U = bb
	bc = 13
	b3 = ba
	bd = e
	dz = b2
	dA = b2
ck:
	hj = m.G1
	if hj == 2 {
		goto cl
	}
	dB = b2
cm:
	hq = m.G1
	if hq == 0 {
		goto cn
	}
	be = dz
	I = dA
co:
	hs = m.G1
	if hs == 0 {
		goto cp
	}
	b5 = bc
	b6 = be
cq:
	hu = m.G1
	dG = 0
	if base.B2i32(hu == dG)|base.B2i32(dB == dG) != 0 {
		goto cr
	}
	b7 = b6
cs:
	hx = m.G1
	if hx == 0 {
		goto ct
	}
cu:
	b8 = b7
s:
	hA = m.G1
	if hA == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hK = m.G1
	if hK == 1 {
		s = ba
		t = L
		u = T
		v = bb
		w = j
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 8
		goto a
	}
	dI = dH
	goto aF
cj:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 24
	hc = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(ah)))
	he = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	U = hd
	bc = he
	b3 = hf
	bd = hg
	dz = hi
	dA = hh
	goto ck
cw:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = U
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = b6
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 24
	dH = 0
	goto t
cl:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	dB = hp
	goto cm
cn:
	hr = m.G0
	dC = hr - 32
	m.G0 = dC
	be = base.B2i32(U == 0)
	I = dC
	goto co
cp:
	if be == 0 {
		goto cx
	}
	dE = be
cy:
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = U
	ht = 520
	*(*uint16)(unsafe.Add(a, uint32(I)+12)) = uint16(ht)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 4361
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = dF
	if U != 0 {
		goto cz
	}
	b4 = dF
cA:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b4
	b5 = I + 4
	b6 = dE
	goto cq
cx:
	dD = -1
	if bc <= 0 {
		b8 = dD
		goto s
	}
	dE = dD
	goto cy
cz:
	b4 = bc - 1
	goto cA
cr:
	m.StepsLeft = b - 1
	hv = Fn9275(m, b5, b3, bd)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto cw
	}
	b7 = hv
	goto cs
ct:
	if U == 0 {
		b8 = b7
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(hz)
	goto cu
cv:
	m.G0 = I + 32
	dH = b8
	goto t
aG:
	bf = e + 34
	if bf&3 == 0 {
		aj = bf
		goto e
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if hM == 0 {
		goto cB
	}
	bg = e + 35
	if bg&3 == 0 {
		aj = bg
		goto e
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if hN == 0 {
		az = bg
		goto f
	}
	bh = e + 36
	if bh&3 == 0 {
		aj = bh
		goto e
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if hO == 0 {
		az = bh
		goto f
	}
	bi = e + 37
	if bi&3 == 0 {
		aj = bi
		goto e
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if hP == 0 {
		az = bi
		goto f
	}
	b9 = e + 38
	if b9&3 != 0 {
		az = b9
		goto f
	}
	aj = b9
e:
	dJ = aj - 5
	dK = aj - 4
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 4
	dM = dJ + dL
	ca = dK + dL
	dN = *(*int32)(unsafe.Add(a, uint32(ca)))
	dO = -2139062144
	if (16843008-dN|dN)&dO == dO {
		dJ = dM
		dK = ca
		goto cC
	}
	dP = dM
	cb = ca
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = 1
	dR = dP + dQ
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if hQ != 0 {
		dP = dR
		cb = cb + dQ
		goto cD
	}
	az = dR
f:
	dS = az - bf
cE:
	bj = e + 34
	aA = dS
	goto aH
cB:
	dS = 0
	goto cE
aI:
	m.StepsLeft = b - 1
	hS = Fn9433(m, c, bj, aA)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		s = bj
		t = L
		u = T
		v = aA
		w = j
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 9
		goto a
	}
	cc = hS
	goto aJ
aM:
	dW = dU
	goto aN
aO:
	aB = j
	goto aP
aQ:
	if aB != 0 {
		dY = o
		cd = J
		goto aU
	}
	bk = J - o
	goto aR
aS:
	m.StepsLeft = b - 1
	hZ = Fn9431(m, c, o, bk, 0)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		s = o
		t = L
		u = g
		v = bk
		w = aB
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 10
		goto a
	}
	dX = hZ
	goto aT
aV:
	if g&3 == 0 {
		ak = g
		goto g
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h2 == 0 {
		goto cF
	}
	bl = g + 1
	if bl&3 == 0 {
		ak = bl
		goto g
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if h3 == 0 {
		aC = bl
		goto h
	}
	bm = g + 2
	if bm&3 == 0 {
		ak = bm
		goto g
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if h4 == 0 {
		aC = bm
		goto h
	}
	dZ = 3
	bn = g + dZ
	if bn&dZ == 0 {
		ak = bn
		goto g
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if h5 == 0 {
		aC = bn
		goto h
	}
	ce = g + 4
	if ce&3 != 0 {
		aC = ce
		goto h
	}
	ak = ce
g:
	d0 = ak - 5
	d1 = ak - 4
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = 4
	d3 = d0 + d2
	cf = d1 + d2
	d4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	d5 = -2139062144
	if (16843008-d4|d4)&d5 == d5 {
		d0 = d3
		d1 = cf
		goto cG
	}
	d6 = d3
	cg = cf
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = 1
	d8 = d6 + d7
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if h6 != 0 {
		d6 = d8
		cg = cg + d7
		goto cH
	}
	aC = d8
h:
	d9 = aC - g
cI:
	bo = d9
	goto aW
cF:
	d9 = 0
	goto cI
aX:
	m.StepsLeft = b - 1
	h8 = Fn9431(m, c, g, bo, 0)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		s = bo
		t = L
		u = g
		v = cd
		w = aB
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 11
		goto a
	}
	ea = h8
	goto aY
aZ:
	ef = eb
	goto a0
a1:
	eg = base.B2i32(uint32(O) < uint32(d))
	if uint32(O) < uint32(d) {
		P = N
		aQ = O
		bK = V
		cW = eg
		au = W
		goto P
	}
	bq = eg
	goto a2
a3:
	if uint32(O) <= uint32(N) {
		ch = N
		ci = O
		cj = V
		ck = bq
		cl = W
		cm = l
		cn = n
		goto n
	}
	br = O - N
	goto a4
a5:
	m.StepsLeft = b - 1
	ie = Fn9431(m, c, N, br, 0)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		s = N
		t = br
		u = V
		v = bq
		w = W
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 12
		goto a
	}
	goto a6
a7:
	eh = 2
	ei = 0
	ii = m.G1
	if ii == eh {
		goto cJ
	}
	R = c
	bs = eh
cK:
	ip = m.G1
	if ip == 2 {
		goto cL
	}
	aD = ei
cM:
	iw = m.G1
	if iw != 0 {
		goto cN
	}
	co = base.B2i32(R == 0)
cO:
	ix = m.G1
	iy = m.G1
	if iy != 0 {
		goto cP
	}
	if co != 0 {
		goto m
	}
	if R&3 != 0 {
		goto m
	}
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if ek&2048 != 0 {
		goto m
	}
	el = base.B2i32(ek&16415 != 16389)
cQ:
	if el != 0 {
		goto cR
	}
	em = 1
cS:
	cp = 0
	iz = m.G1
	if base.B2i32(iz == cp)|base.B2i32(aD == cp) != 0 {
		goto cT
	}
	en = cp
cU:
	if en != 0 {
		goto cV
	}
cW:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(aD == 1) != 0 {
		goto cX
	}
cY:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(aD == 2) != 0 {
		goto cZ
	}
c0:
	iG = m.G1
	if iG == 0 {
		goto u
	}
m:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(aD == 3) != 0 {
		goto c1
	}
c2:
	iJ = m.G1
	if iJ == 0 {
		goto c3
	}
u:
	iT = m.G1
	if iT == 1 {
		s = ch
		t = ci
		u = cj
		v = ck
		w = cl
		x = c
		y = d
		z = f
		A = p
		B = q
		C = cm
		D = cn
		E = 13
		goto a
	}
	goto a8
cJ:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 8
	im = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(ej)))
	io = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	R = in
	bs = io
	goto cK
i:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = bt
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = R
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = bs
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 8
	goto u
cL:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	aD = iv
	goto cM
cN:
	co = ei
	goto cO
cP:
	el = co
	goto cQ
cR:
	em = ix
	goto cS
cT:
	en = em
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn9432(m, R)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		bt = 0
		goto i
	}
	goto cW
cX:
	m.StepsLeft = b - 1
	iC = Fn4508(m, bs)
	a = m.M
	b = m.StepsLeft
	eo = 1
	iD = m.G1
	if iD == eo {
		bt = eo
		goto i
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn4515(m, R, bs)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		bt = 2
		goto i
	}
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5100(m, R)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		bt = 3
		goto i
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	iV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = iV&-3145729 | 1048576
	m.G0 = e + 48
	m.StepsLeft = b
	return c
}
func Fn9812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ex, ey, ez, eA, eB, C, eC, eD, eE, eF, eG, eH, eI, eJ, D int32
	var t, Q, cs, ct, bc, cu, v, eK, eL, eM, eN, eO, eP, eQ, c, eR int32
	var eS, bd, cv, an, W, u, eT, eU, eV, cw, be, cx, eW, eX, X, ao int32
	var eY, cy, eZ, cz, bf, e0, e1, e2, e3, e4, cA, e5, e6, R, cB, e7 int32
	var e8, e9, fa, fb, fc, fd, bg, fe, cC, ap, cD, ff, aq, fg, cE, fh int32
	var fi, bh, fj, Y, cF, fk, fl, bi, fm, fn, cG, fo, cH, fp, cI, cJ int32
	var cK, fq, fr, fs, ft, fu, fv, cL, fw, fx, fy, bj, fz, ar, fA, cM int32
	var E, F, fB, G, cN, fC, cO, cP, cQ, S, as, Z, at, fD, cR, au int32
	var fE, bk, fF, fG, fH, fI, fJ, cS, fK, fL, cT, bl, fM, fN, fO, fP int32
	var fQ, fR, fS, bm, fT, fU, av, fV, cU, fW, fX, w, fY, fZ, bn, f0 int32
	var f1, cV, f2, f3, f4, cW, cX, cY, f5, f6, f7, f8, f9, ga, cZ, gb int32
	var gc, gd, c0, c1, ge, aw, gf, c2, aa, ab, ax, ay, az, gg, c3, c4 int32
	var x, H, aA, A, l, gh, aB, gi, gj, aC, gk, gl, ac, gm, c5, gn int32
	var gp, gq, bo, gr, bp, gs, c6, gt, aD, gu, c7, gv, gw, c8, gx, aE int32
	var c9, gy, bq, da, db, aF, aG, gz, br, gA, gB, gC, gD, gE, dc, gF int32
	var gG, dd, bs, gH, gI, gJ, gK, gL, gM, gN, bt, gO, gP, aH, gQ, de int32
	var gR, gS, y, gT, gU, bu, gV, gW, df, gX, gY, gZ, dg, dh, di, g0 int32
	var g1, g2, g3, g4, g5, dj, g6, g7, g8, dk, g9, q, ha, bv, dl, dm int32
	var L, I, dn, bw, hb, hc, aI, hd, bx, he, hf, hg, hh, hi, by, hj int32
	var hk, hl, n, do, dp, hm, hn, ho, hp, hq, hr, hs, aJ, ht, hu, dq int32
	var aK, ad, hv, aL, hw, bz, hx, dr, hy, bA, bB, hz, ds, hA, hB, aM int32
	var hC, aN, hD, hE, dt, hF, du, aO, bC, hG, bD, dv, hH, hI, bE, hJ int32
	var hK, hL, bF, bG, bH, hM, hN, hO, hP, hQ, hR, bI, hS, hT, hU, dw int32
	var hV, r, hW, hX, dx, aP, bJ, hY, hZ, h0, h1, h2, h3, dy, h4, h5 int32
	var aQ, bK, h6, h7, h8, h9, ia, ib, ic, id, dz, dA, ie, ig, dB, ih int32
	var dC, ii, ij, ik, il, im, in, dD, io, ip, iq, dE, ir, bL, is, bM int32
	var ae, it, iu, iv, dF, iw, dG, aR, dH, aS, bN, ix, iy, aT, aU, iz int32
	var iA, iB, dI, bO, aV, bP, iC, iD, aW, iE, iF, iG, af, ag, z, N int32
	var k, o, iH, iI, iJ, s, iK, dJ, aX, iL, dK, iM, bQ, bR, iN, iO int32
	var ah, iP, iQ, iR, iS, iT, iU, iV, iW, aY, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, dL, dM, i5, i6, dN, i7, i8, i9, ja, jb, jc, dO, jd, je int32
	var jf, jg, jh, dP, ji, T, jj, jk, aZ, jl, dQ, jm, jn, jo, jp, jq int32
	var bS, jr, js, jt, U, dR, bT, ju, jv, jw, jx, jy, jz, jA, a0, jB int32
	var jC, ai, jD, dS, jE, dT, jF, jG, bU, jH, V, jI, a1, jJ, jK, dU int32
	var jL, O, jM, bV, jN, jO, jP, jQ, bW, bX, bY, bZ, jR, jS, jT, jU int32
	var jV, jW, b0, jX, jY, jZ, b1, j0, b2, j1, j2, j3, p, j4, j5, dV int32
	var b3, dW, j6, j7, dX, b4, a2, J, B, j8, j9, ka, kb, kc, aj, dY int32
	var kd, ke, kf, kg, kh, ki, kj, kk, a3, kl, km, kn, ko, kp, kq, kr int32
	var ks, dZ, kt, ku, d0, kv, kw, kx, ky, kz, kA, d1, kB, kC, kD, kE int32
	var kF, d2, kG, a4, kH, kI, b5, kJ, b6, kK, kL, kM, kN, kO, a5, kP int32
	var kQ, kR, kS, ak, b7, d3, d4, kT, kU, kV, kW, kX, kY, kZ, b8, k0 int32
	var k1, b9, k2, k3, al, a6, a7, k4, d5, k5, d6, k6, k7, ca, k8, cb int32
	var k9, d7, a8, cc, la, cd, lb, lc, d8, ld, d9, ea, eb, ec, le, lf int32
	var lg, lh, li, lj, a9, lk, ll, lm, ed, ln, ee, lo, lp, ef, ce, eg int32
	var lq, lr, am, ls, eh, lt, cf, lu, lv, lw, lx, ly, cg, lz, lA, lB int32
	var ba, ch, ci, lC, lD, lE, lF, lG, lH, lI, lJ, ei, cj, lK, lL, ej int32
	var lM, lN, lO, lP, lQ, lR, lS, ck, lT, lU, lV, ek, lW, el, em, lX int32
	var cl, en, eo, ep, eq, er, lY, es, lZ, l3, l4, l5, l6, cm, l7, l8 int32
	var l9, bb, cn, co, ma, mb, mc, md, me, mf, mg, cp, mh, et, mi, mj int32
	var cq, mk, eu, ml, mm, ev, ew, mn, mo, mp, mq, mr, ms, cr, mt, mu int32
	var mv, mw, mx, d, e, f, g, h, i, j, my, mz, mA, mB, mC, mD int32
	var K, mE, mF, mG int32
	_, _ = f1, gW
	P = 0
	ex = m.G1
	if ex == 2 {
		goto C
	}
	D = l0
	t = l1
	Q = l2
	cs = P
	ct = P
	bc = P
	cu = P
	v = P
D:
	eK = m.G1
	if eK == 2 {
		goto E
	}
	c = P
F:
	eR = m.G1
	if eR == 0 {
		goto G
	}
	an = cs
	W = ct
	u = cu
H:
	eT = m.G1
	if eT == 0 {
		goto I
	}
	X = an
	ao = bc
J:
	eY = m.G1
	if ao != 0 {
		goto K
	}
	cy = 1
L:
	if cy == 0 {
		E = D
		F = W
		goto m
	}
	eZ = m.G1
	cz = 0
	if base.B2i32(eZ == cz)|base.B2i32(c == cz) != 0 {
		goto M
	}
	ar = W
N:
	fA = m.G1
	if fA == 0 {
		goto O
	}
	E = D
	F = ar
m:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	S = E
	as = X
	Z = F
	at = ao
Q:
	fD = m.G1
	if fD == 0 {
		goto R
	}
	au = t
S:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(c == 1) != 0 {
		goto T
	}
	aw = as
U:
	gf = m.G1
	if gf == 0 {
		goto V
	}
	aa = S
	ab = au
	ax = aw
	ay = Z
	az = at
b:
	gg = m.G1
	if gg == 0 {
		goto W
	}
	c3 = aa
	c4 = ab
X:
	x = c3
	H = c4
	aA = ax
	A = ay
	l = az
c:
	gh = m.G1
	if gh != 0 {
		goto Y
	}
	aB = base.B2i32(A == 2)
Z:
	gi = m.G1
	if gi == 0 {
		goto aa
	}
	aC = aB
ab:
	gk = m.G1
	if gk == 0 {
		goto ac
	}
	ac = aC
ad:
	gm = m.G1
	if ac != 0 {
		goto ae
	}
	c5 = 1
af:
	if c5 != 0 {
		goto ag
	}
	bp = ac
ah:
	gs = m.G1
	if gs == 0 {
		goto ai
	}
aj:
	c6 = bp
ak:
	gt = m.G1
	if gt != 0 {
		goto al
	}
	aD = u + 28
am:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(c == 3) != 0 {
		goto an
	}
	c8 = A
ao:
	gx = m.G1
	if gx == 0 {
		goto ap
	}
	da = aD
	db = c8
aq:
	aF = da
	aG = db
n:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(c == 4) != 0 {
		goto ar
	}
	q = aF
as:
	ha = m.G1
	if ha == 0 {
		goto at
	}
	dm = aG
au:
	L = x
	I = H
	dn = dm
	bw = v
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = m.G1
	if hb == 0 {
		goto aw
	}
	aI = dn
ax:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(c == 5) != 0 {
		goto ay
	}
	r = aI
az:
	hW = m.G1
	if hW == 0 {
		goto aA
	}
	bJ = bw
aB:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(c == 6) != 0 {
		goto aC
	}
	bL = bJ
aD:
	is = m.G1
	if is == 0 {
		goto aE
	}
	ae = bL
aF:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(c == 7) != 0 {
		goto aG
	}
	dF = r
aH:
	iw = m.G1
	if iw == 0 {
		goto aI
	}
	aS = dF
	bN = ae
aJ:
	ix = m.G1
	if ix == 0 {
		goto aK
	}
	aT = L
	aU = I
aL:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 8) != 0 {
		goto aM
	}
aN:
	iB = m.G1
	if iB == 0 {
		goto aO
	}
	dI = aT
	bO = aU
	aV = aS
	bP = bN
aP:
	iC = m.G1
	if iC == 0 {
		goto aQ
	}
	aW = dI
aR:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(c == 9) != 0 {
		goto aS
	}
aT:
	iG = m.G1
	if iG == 0 {
		goto aU
	}
	af = aW
	ag = bO
	z = q
	N = aV
	k = l
	o = bP
d:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(c == 10) != 0 {
		goto aV
	}
	s = ag
aW:
	iK = m.G1
	if iK == 0 {
		goto aX
	}
	aX = af
aY:
	iL = m.G1
	if iL == 0 {
		goto aZ
	}
	bR = aX
a0:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(c == 11) != 0 {
		goto a1
	}
a2:
	ah = bR
e:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(c == 12) != 0 {
		goto a3
	}
	T = N
a4:
	jj = m.G1
	if jj == 0 {
		goto a5
	}
	aZ = ah
a6:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(c == 13) != 0 {
		goto a7
	}
	b2 = aZ
a8:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(c == 14) != 0 {
		goto a9
	}
	p = s
ba:
	j4 = m.G1
	if j4 == 0 {
		goto bb
	}
	a2 = b2
	J = z
	B = T
bc:
	j8 = m.G1
	if j8 == 0 {
		goto bd
	}
be:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(c == 15) != 0 {
		goto bf
	}
f:
	kb = m.G1
	kc = m.G1
	if kc != 0 {
		goto bg
	}
	aj = base.B2i32(k == 2)
bh:
	if aj != 0 {
		goto bi
	}
	dY = 1
bj:
	if dY != 0 {
		goto bk
	}
	b5 = aj
bl:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(c == 18) != 0 {
		goto bm
	}
	ee = b5
bn:
	lo = m.G1
	if lo == 0 {
		goto bo
	}
	am = ee
bp:
	ls = m.G1
	if am != 0 {
		goto bq
	}
	eh = 1
br:
	if eh != 0 {
		goto bs
	}
	em = am
bt:
	lX = m.G1
	if lX == 0 {
		goto bu
	}
	cl = em
	en = p
	eo = J
	ep = B
	eq = k
	er = o
bv:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(c == 20) != 0 {
		goto bw
	}
bx:
	mx = m.G1
	if mx == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 32
	eB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	eD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(C)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(C)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = eC
	t = eJ
	Q = eD
	cs = eE
	ct = eF
	bc = eG
	cu = eH
	v = eI
	goto D
a:
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = j
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 4
	mD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = i
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 32
	m.StepsLeft = b
	return 0
E:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	c = eQ
	goto F
G:
	eS = m.G0
	bd = eS - 32
	m.G0 = bd
	cv = 2
	*(*int32)(unsafe.Add(a, uint32(bd)+28)) = cv
	an = base.B2i32(D <= 0)
	W = cv
	u = bd
	goto H
I:
	if an != 0 {
		S = D
		as = an
		Z = W
		at = bc
		goto Q
	}
	eU = *(*int32)(unsafe.Add(a, uint32(D<<2+t-4)))
	eV = m.G0
	cw = 16
	be = eV - cw
	m.G0 = be
	m.StepsLeft = b - 1
	cx = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cx
	eW = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	m.StepsLeft = b - 1
	eX = Fn10683(m, eW)
	a = m.M
	b = m.StepsLeft
	m.G0 = be + cw
	X = eU
	ao = base.B2i32(eX == 0)
	goto J
K:
	cy = eY
	goto L
M:
	bf = 0
	e0 = m.G1
	if e0 == 2 {
		goto bz
	}
	R = X
	cB = bf
bA:
	e7 = m.G1
	if e7 == 2 {
		goto bB
	}
	bg = bf
bC:
	fe = m.G1
	if fe == 0 {
		goto bD
	}
	ap = cB
	cD = bf
bE:
	ff = m.G1
	if ff == 0 {
		goto bF
	}
	aq = ap
bG:
	fg = m.G1
	cE = 0
	if base.B2i32(fg == cE)|base.B2i32(bg == cE) != 0 {
		goto bH
	}
	bh = R
bI:
	fj = m.G1
	if fj == 0 {
		goto bJ
	}
	Y = bh
	cF = aq
bK:
	fk = m.G1
	if fk == 0 {
		goto bL
	}
	bi = cF
bM:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bg == 1) != 0 {
		goto bN
	}
	cH = Y
bO:
	fp = m.G1
	if fp == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fz = m.G1
	if fz == 1 {
		d = D
		e = t
		f = X
		g = W
		h = ao
		i = v
		j = 0
		goto a
	}
	ar = bj
	goto N
bz:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	R = e5
	cB = e6
	goto bA
o:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = cK
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cI
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = cJ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 8
	bj = 0
	goto g
bB:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bg = fd
	goto bC
bD:
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	ap = cC
	cD = cC & 32768
	goto bE
bF:
	if cD != 0 {
		Y = R
		cF = ap
		goto bK
	}
	aq = int32(uint32(ap)>>16) & 15
	goto bG
bH:
	m.StepsLeft = b - 1
	fh = Fn5876(m, R, aq)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		cI = R
		cJ = aq
		cK = 0
		goto o
	}
	bh = fh
	goto bI
bJ:
	bj = bh
	goto g
bL:
	fl = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	bi = fl
	goto bM
bN:
	m.StepsLeft = b - 1
	fn = Fn5876(m, Y, bi)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fo = m.G1
	if fo == cG {
		cI = Y
		cJ = bi
		cK = cG
		goto o
	}
	cH = fn
	goto bO
bP:
	bj = cH
	goto g
O:
	cM = D - 1
	if cM != 0 {
		E = cM
		F = ar
		goto m
	}
	x = 0
	H = t
	aA = X
	A = ar
	l = 2
	goto c
P:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	cN = base.B2i32(G&255 != 14)
	if cN == 0 {
		goto bQ
	}
	fC = base.B2i32(G == 0)
	if G == 0 {
		aa = E
		ab = t
		ax = fC
		ay = F
		az = G
		goto b
	}
	cO = G & 3
	if cO != 0 {
		aa = E
		ab = t
		ax = cO
		ay = F
		az = G
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	cQ = base.B2i32(cP&31 != 20)
	if cP&31 != 20 {
		aa = E
		ab = t
		ax = cQ
		ay = F
		az = G
		goto b
	}
	x = E
	H = t
	aA = cQ
	A = F
	l = 2
	goto c
bQ:
	x = E
	H = t
	aA = cN
	A = F
	l = 2
	goto c
R:
	cR = base.B2i32(S < 0)
	if S < 0 {
		cl = S
		en = cR
		eo = as
		ep = Z
		eq = at
		er = v
		goto bv
	}
	au = cR
	goto S
T:
	bk = 0
	fF = m.G1
	if fF == 2 {
		goto bR
	}
	cT = bk
	bl = bk
bS:
	fM = m.G1
	if fM == 2 {
		goto bT
	}
	bm = bk
bU:
	fT = m.G1
	if fT == 0 {
		goto bV
	}
	av = cT
bW:
	fV = m.G1
	cU = 0
	if base.B2i32(fV == cU)|base.B2i32(bm == cU) != 0 {
		goto bX
	}
	w = av
bY:
	fY = m.G1
	if fY == 0 {
		goto bZ
	}
	bn = bl
b0:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(bm == 1) != 0 {
		goto b1
	}
b2:
	f3 = m.G1
	if f3 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c1 = 1
	ge = m.G1
	if ge == c1 {
		d = S
		e = au
		f = as
		g = Z
		h = at
		i = v
		j = c1
		goto a
	}
	aw = c0
	goto U
bR:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(cS)))
	fL = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = fK
	bl = fL
	goto bS
q:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = cY
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cW
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = cX
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 8
	c0 = 0
	goto p
bT:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	bm = fS
	goto bU
bV:
	fU = *(*int32)(unsafe.Add(a, _consts[94]))
	av = fU
	goto bW
bX:
	m.StepsLeft = b - 1
	fW = Fn5522(m, av, 8, 40)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		cW = av
		cX = bl
		cY = 0
		goto q
	}
	w = fW
	goto bY
bZ:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 2
	fZ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = fZ | 16777216
	bn = w + 16
	goto b0
b1:
	m.StepsLeft = b - 1
	f1 = Fn9282(m, bn, 19359888, 0)
	a = m.M
	b = m.StepsLeft
	cV = 1
	f2 = m.G1
	if f2 == cV {
		cW = w
		cX = bn
		cY = cV
		goto q
	}
	goto b2
b3:
	f4 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f4 | 32768
	m.StepsLeft = b - 1
	Fn5528(m, w)
	a = m.M
	b = m.StepsLeft
	c0 = w
	goto p
V:
	c2 = aw + 4
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	af = c2
	ag = au
	z = aw
	N = Z
	k = 2
	o = v
	goto d
W:
	c3 = aa - 1
	c4 = ab + 4
	goto X
Y:
	aB = aA
	goto Z
aa:
	if aB != 0 {
		aF = aB
		aG = A
		goto n
	}
	gj = *(*int32)(unsafe.Add(a, _consts[95]))
	aC = gj
	goto ab
ac:
	if aC != 0 {
		c6 = aC
		goto ak
	}
	gl = *(*int32)(unsafe.Add(a, _consts[96]))
	ac = gl
	goto ad
ae:
	c5 = gm
	goto af
ag:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(c == 2) != 0 {
		goto b4
	}
	bo = ac
b5:
	gr = m.G1
	if gr == 0 {
		goto b6
	}
b7:
	bp = bo
	goto ah
b4:
	m.StepsLeft = b - 1
	gp = Fn9860(m, 16794250, 12)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		d = x
		e = H
		f = ac
		g = A
		h = l
		i = v
		j = 2
		goto a
	}
	bo = gp
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[96])) = bo
	goto b7
ai:
	*(*int32)(unsafe.Add(a, _consts[95])) = bp
	goto aj
al:
	aD = c6
	goto am
an:
	c7 = 1
	m.StepsLeft = b - 1
	gv = Fn4375(m, A, 20117888, 0, c7, aD)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == c7 {
		d = x
		e = H
		f = aD
		g = A
		h = l
		i = v
		j = 3
		goto a
	}
	c8 = gv
	goto ao
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+28))
	c9 = base.B2i32(aE != 10)
	if aE != 10 {
		goto b8
	}
	bq = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = bq
	da = c9
	db = bq
	goto aq
b8:
	gy = base.B2i32(aE&-3 == 0)
	if aE&-3 == 0 {
		aF = c9
		aG = gy
		goto n
	}
	bq = 6
	goto b9
ar:
	br = 0
	gA = m.G1
	if gA == 2 {
		goto ca
	}
	dd = br
	bs = br
cb:
	gH = m.G1
	if gH == 2 {
		goto cc
	}
	bt = br
cd:
	gO = m.G1
	if gO == 0 {
		goto ce
	}
	aH = dd
cf:
	gQ = m.G1
	de = 0
	if base.B2i32(gQ == de)|base.B2i32(bt == de) != 0 {
		goto cg
	}
	y = aH
ch:
	gT = m.G1
	if gT == 0 {
		goto ci
	}
	bu = bs
cj:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(bt == 1) != 0 {
		goto ck
	}
cl:
	gY = m.G1
	if gY == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g9 = m.G1
	if g9 == 1 {
		d = x
		e = H
		f = aF
		g = aG
		h = l
		i = v
		j = 4
		goto a
	}
	q = dk
	goto as
ca:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 8
	gE = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(dc)))
	gG = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	dd = gF
	bs = gG
	goto cb
s:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = di
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dg
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = dh
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 8
	dk = 0
	goto r
cc:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	bt = gN
	goto cd
ce:
	gP = *(*int32)(unsafe.Add(a, _consts[94]))
	aH = gP
	goto cf
cg:
	m.StepsLeft = b - 1
	gR = Fn5522(m, aH, 8, 40)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		dg = aH
		dh = bs
		di = 0
		goto s
	}
	y = gR
	goto ch
ci:
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 2
	gU = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = gU | 16777216
	bu = y + 16
	goto cj
ck:
	m.StepsLeft = b - 1
	gW = Fn9282(m, bu, 19359888, 0)
	a = m.M
	b = m.StepsLeft
	df = 1
	gX = m.G1
	if gX == df {
		dg = y
		dh = bu
		di = df
		goto s
	}
	goto cl
cm:
	gZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = gZ | 32768
	m.StepsLeft = b - 1
	Fn5528(m, y)
	a = m.M
	b = m.StepsLeft
	dk = y
	goto r
at:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bv
	dl = base.B2i32(x <= bv)
	if x <= bv {
		af = x
		ag = H
		z = q
		N = dl
		k = l
		o = v
		goto d
	}
	dm = dl
	goto au
aw:
	hc = *(*int32)(unsafe.Add(a, uint32(I)))
	aI = hc
	goto ax
ay:
	bx = 0
	he = m.G1
	if he == 2 {
		goto cn
	}
	n = aI
	do = bx
	dp = bx
co:
	hm = m.G1
	if hm == 2 {
		goto cp
	}
	aJ = bx
cq:
	ht = m.G1
	if ht == 0 {
		goto cr
	}
	aK = do
	ad = dp
cs:
	hv = m.G1
	if hv == 0 {
		goto ct
	}
	aL = aK
cu:
	hw = m.G1
	if hw == 0 {
		goto cv
	}
	bB = aL
cw:
	hz = m.G1
	ds = 0
	if base.B2i32(hz == ds)|base.B2i32(aJ == ds) != 0 {
		goto cx
	}
	aM = bB
cy:
	hC = m.G1
	if base.B2i32(hC == 0)&base.B2i32(aM == 2) != 0 {
		bD = n
		dv = aM
		goto cz
	}
	aN = aM
cA:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aJ == 1) != 0 {
		goto cB
	}
	du = n
cC:
	aO = du
	bC = aN
t:
	hG = m.G1
	if hG == 0 {
		goto cD
	}
	bD = aO
	dv = bC
cz:
	hH = m.G1
	if hH == 0 {
		goto cE
	}
	bE = bD
cF:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(aJ == 2) != 0 {
		goto cG
	}
cH:
	hL = m.G1
	if hL == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hV = m.G1
	if hV == 1 {
		d = L
		e = I
		f = q
		g = aI
		h = l
		i = bw
		j = 5
		goto a
	}
	r = dw
	goto az
cn:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(by)))
	hk = *(*int32)(unsafe.Add(a, uint32(by)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(by)+4))
	n = hj
	do = hl
	dp = hk
	goto co
h:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = bH
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = ad
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 12
	dw = 0
	goto u
cp:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	aJ = hs
	goto cq
cr:
	hu = m.G0
	dq = hu - 16
	m.G0 = dq
	aK = base.B2i32(n&255 == 14)
	ad = dq
	goto cs
ct:
	if aK != 0 {
		aO = n
		bC = aK
		goto t
	}
	aL = base.B2i32(n == 0)
	goto cu
cv:
	if aL != 0 {
		bA = aL
		goto i
	}
	bz = n & 3
	if bz != 0 {
		bA = bz
		goto i
	}
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if hx&31 == 20 {
		aO = n
		bC = bz
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	hy = base.B2i32(dr&31 != 5)
	if dr&31 != 5 {
		bA = hy
		goto i
	}
	aN = n
	goto cA
i:
	bB = bA
	goto cw
cx:
	m.StepsLeft = b - 1
	hA = Fn7540(m, n, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		bF = n
		bG = bB
		bH = 0
		goto h
	}
	aM = hA
	goto cy
cB:
	m.StepsLeft = b - 1
	hE = Fn9867(m, aN)
	a = m.M
	b = m.StepsLeft
	dt = 1
	hF = m.G1
	if hF == dt {
		bF = n
		bG = aN
		bH = dt
		goto h
	}
	du = hE
	goto cC
cD:
	m.G0 = ad + 16
	dw = aO
	goto u
cE:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bD
	hI = *(*int32)(unsafe.Add(a, _consts[29]))
	bE = hI
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn4959(m, bE, 16861360, ad)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		bF = bE
		bG = dv
		bH = 2
		goto h
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if r&255 == 14 {
		goto cJ
	}
	hX = *(*int32)(unsafe.Add(a, uint32(r+20)))
	dx = hX
cK:
	aP = base.B2i32(dx&14 == 8)
cL:
	if aP != 0 {
		aS = r
		bN = aP
		goto aJ
	}
	bJ = aP
	goto aB
cJ:
	if uint32(r) < 44800 {
		aP = 0
		goto cL
	}
	dx = int32(uint32(r) >> 8)
	goto cK
aC:
	hZ = m.G1
	if hZ == 2 {
		goto cM
	}
	aQ = q
	bK = r
cN:
	h6 = m.G1
	h7 = m.G1
	if h7 == 2 {
		goto cO
	}
	dz = 0
cP:
	if base.B2i32(h6 == 0)|base.B2i32(dz == 0) != 0 {
		goto cQ
	}
	dB = aQ
cR:
	ih = m.G1
	if ih == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ir = m.G1
	if ir == 1 {
		d = L
		e = I
		f = q
		g = r
		h = l
		i = bJ
		j = 6
		goto a
	}
	bL = dE
	goto aD
cM:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	h5 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	aQ = h4
	bK = h5
	goto cN
cT:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = dA
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aQ
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = bK
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 8
	dE = 0
	goto v
cO:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	dz = id
	goto cP
cQ:
	dA = 0
	m.StepsLeft = b - 1
	ie = Fn5893(m, aQ, bK, dA)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cT
	}
	dB = ie
	goto cR
cS:
	if dB != 0 {
		goto cU
	}
	dC = 0
cV:
	dE = dC
	goto v
cU:
	dC = 6
	goto cV
aE:
	bM = bL & -3
	if bM != 0 {
		dI = L
		bO = I
		aV = r
		bP = bM
		goto aP
	}
	ae = bM
	goto aF
aG:
	m.StepsLeft = b - 1
	iu = Fn5910(m, q, r, 6)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		d = L
		e = I
		f = q
		g = r
		h = l
		i = ae
		j = 7
		goto a
	}
	dF = iu
	goto aH
aI:
	dG = I + 4
	aR = L - 1
	dH = base.B2i32(aR == 0)
	if aR == 0 {
		af = aR
		ag = dG
		z = q
		N = dH
		k = l
		o = ae
		goto d
	}
	L = aR
	I = dG
	dn = dH
	bw = ae
	goto av
aK:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aS
	iy = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = iy
	aU = u + 16
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4959(m, aT, 16997329, aU)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		d = aT
		e = aU
		f = q
		g = aS
		h = l
		i = bN
		j = 8
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	iD = *(*int32)(unsafe.Add(a, _consts[6]))
	aW = iD
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4959(m, aW, 16997357, u)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		d = aW
		e = bO
		f = q
		g = aV
		h = l
		i = bP
		j = 9
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	iI = Fn5921(m, z)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		d = af
		e = ag
		f = z
		g = N
		h = k
		i = o
		j = 10
		goto a
	}
	s = iI
	goto aW
aX:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(s+4))) = dJ
	aX = base.B2i32(s == dJ)
	goto aY
aZ:
	if aX != 0 {
		ah = aX
		goto e
	}
	dK = s & 3
	if dK != 0 {
		ah = dK
		goto e
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bQ = iM & 8
	if bQ != 0 {
		ah = bQ
		goto e
	}
	bR = bQ
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn10463(m, s)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		d = bR
		e = s
		f = z
		g = N
		h = k
		i = o
		j = 11
		goto a
	}
	goto a2
a3:
	iQ = m.G1
	if iQ == 2 {
		goto cW
	}
	aY = Q
cX:
	iX = m.G1
	iY = m.G1
	if iY == 2 {
		goto cY
	}
	dL = 0
cZ:
	if base.B2i32(iX == 0)|base.B2i32(dL == 0) != 0 {
		goto c0
	}
	dN = aY
c1:
	i7 = m.G1
	if i7 == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ji = m.G1
	if ji == 1 {
		d = ah
		e = s
		f = z
		g = N
		h = k
		i = o
		j = 12
		goto a
	}
	T = dP
	goto a4
cW:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	aY = iW
	goto cX
c3:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	dO = 4
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + dO
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = aY
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + dO
	dP = 0
	goto w
cY:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	dL = i4
	goto cZ
c0:
	dM = 1
	m.StepsLeft = b - 1
	i5 = Fn4294(m, aY, dM)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == dM {
		goto c3
	}
	dN = i5
	goto c1
c2:
	dP = dN
	goto w
a5:
	jk = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aZ = jk
	goto a6
a7:
	dQ = 0
	jm = m.G1
	if jm == 2 {
		goto c4
	}
	U = T
	dR = aZ
	bT = dQ
c5:
	ju = m.G1
	if ju == 2 {
		goto c6
	}
	a0 = dQ
c7:
	jB = m.G1
	if jB == 0 {
		goto c8
	}
	ai = dR
c9:
	jD = m.G1
	if ai != 0 {
		goto da
	}
	dS = 1
db:
	if dS != 0 {
		goto dc
	}
	V = U
dd:
	jI = m.G1
	if jI != 0 {
		goto de
	}
	a1 = V + 4
df:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(a0 == 1) != 0 {
		goto dg
	}
	O = ai
dh:
	jM = m.G1
	if jM == 0 {
		goto di
	}
	bV = a1
dj:
	jN = m.G1
	if jN == 0 {
		goto dk
	}
dl:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(a0 == 2) != 0 {
		goto dm
	}
j:
	jQ = m.G1
	if jQ == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j0 = m.G1
	if j0 == 1 {
		d = aZ
		e = s
		f = z
		g = T
		h = k
		i = o
		j = 13
		goto a
	}
	b2 = b1
	goto a8
c4:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 12
	jq = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(bS)))
	js = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	U = jr
	dR = jt
	bT = js
	goto c5
l:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = bZ
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bW
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bY
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 12
	b1 = 0
	goto k
c6:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	a0 = jA
	goto c7
c8:
	jC = *(*int32)(unsafe.Add(a, uint32(U)))
	ai = base.B2i32(jC&31 != 2)
	goto c9
da:
	dS = jD
	goto db
dc:
	jE = m.G1
	dT = 0
	if base.B2i32(jE == dT)|base.B2i32(a0 == dT) != 0 {
		goto do
	}
	bU = U
dp:
	jH = m.G1
	if jH == 0 {
		goto dq
	}
	V = bU
	goto dd
do:
	m.StepsLeft = b - 1
	jF = Fn4309(m, U)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		bW = U
		bX = ai
		bY = bT
		bZ = 0
		goto l
	}
	bU = jF
	goto dp
dq:
	b1 = bU
	goto k
de:
	a1 = bT
	goto df
dg:
	m.StepsLeft = b - 1
	jK = Fn4311(m, V)
	a = m.M
	b = m.StepsLeft
	dU = 1
	jL = m.G1
	if jL == dU {
		bW = V
		bX = ai
		bY = a1
		bZ = dU
		goto l
	}
	O = jK
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(a1))) = O
	bV = base.B2i32(O == 0)
	goto dj
dk:
	if bV != 0 {
		goto j
	}
	if O&3 != 0 {
		goto j
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn5526(m, V, O)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		bW = V
		bX = O
		bY = bV
		bZ = 2
		goto l
	}
	goto j
dn:
	b1 = O
	goto k
a9:
	m.StepsLeft = b - 1
	j2 = Fn9792(m, T, s)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		d = b2
		e = s
		f = z
		g = T
		h = k
		i = o
		j = 14
		goto a
	}
	p = j2
	goto ba
bb:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if j5&1 != 0 {
		goto dr
	}
	dV = 96
ds:
	b3 = *(*int32)(unsafe.Add(a, uint32(p+dV)))
	dW = b3 + 20
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+16))))
	if j6&1 != 0 {
		goto dt
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = j7
du:
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(dX+8))) = b4
	a2 = b3
	J = base.B2i32(b4 == 0)
	B = b4
	goto bc
dr:
	dV = 104
	goto ds
dt:
	dX = dW
	goto du
bd:
	if J != 0 {
		goto f
	}
	if B&3 != 0 {
		goto f
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5526(m, a2, B)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		d = a2
		e = p
		f = J
		g = B
		h = k
		i = o
		j = 15
		goto a
	}
	goto f
bg:
	aj = a2
	goto bh
bi:
	dY = kb
	goto bj
bk:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(c == 16) != 0 {
		goto dv
	}
	a4 = aj
dw:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(c == 17) != 0 {
		goto dx
	}
dy:
	b5 = a4
	goto bl
dv:
	ke = m.G1
	if ke == 2 {
		goto dz
	}
	a3 = k
dA:
	kl = m.G1
	km = m.G1
	if km == 2 {
		goto dB
	}
	dZ = 0
dC:
	if base.B2i32(kl == 0)|base.B2i32(dZ == 0) != 0 {
		goto dD
	}
	d0 = a3
dE:
	kv = m.G1
	if kv == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kG = m.G1
	if kG == 1 {
		d = aj
		e = p
		f = J
		g = B
		h = k
		i = o
		j = 16
		goto a
	}
	a4 = d2
	goto dw
dz:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	a3 = kk
	goto dA
dG:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = 0
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	d1 = 4
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + d1
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = a3
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + d1
	d2 = 0
	goto x
dB:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	dZ = ks
	goto dC
dD:
	m.StepsLeft = b - 1
	kt = Fn7537(m, a3, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto dG
	}
	d0 = kt
	goto dE
dF:
	d2 = d0
	goto x
dx:
	m.StepsLeft = b - 1
	Fn9789(m, Q, a4, p)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		d = a4
		e = p
		f = J
		g = B
		h = k
		i = o
		j = 17
		goto a
	}
	goto dy
bm:
	b6 = 0
	kK = m.G1
	if kK == 2 {
		goto dH
	}
	ak = Q
	b7 = p
	d3 = b6
	d4 = b6
dI:
	kT = m.G1
	if kT == 2 {
		goto dJ
	}
	b8 = b6
dK:
	k0 = m.G1
	if k0 == 0 {
		goto dL
	}
	al = b7
	a6 = d3
	a7 = d4
dM:
	k4 = m.G1
	if al != 0 {
		goto dN
	}
	d5 = 1
dO:
	if d5 != 0 {
		goto dP
	}
	cb = al
dQ:
	k9 = m.G1
	if k9 == 0 {
		goto dR
	}
	a8 = ak
	cc = a6
dS:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(b8 == 1) != 0 {
		goto dT
	}
	d8 = a8
dU:
	ld = m.G1
	if ld == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ln = m.G1
	if ln == 1 {
		d = b5
		e = p
		f = J
		g = B
		h = k
		i = o
		j = 18
		goto a
	}
	ee = ed
	goto bn
dH:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 16
	kO = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(kO)))
	kP = *(*int32)(unsafe.Add(a, uint32(a5)))
	kQ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ak = kP
	b7 = kS
	d3 = kQ
	d4 = kR
	goto dI
z:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = ec
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = d9
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a7
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 16
	ed = 0
	goto y
dJ:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	b8 = kZ
	goto dK
dL:
	k1 = m.G0
	b9 = k1 - 16
	m.G0 = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = b7
	k2 = *(*int32)(unsafe.Add(a, _consts[30]))
	k3 = *(*int32)(unsafe.Add(a, _consts[36]))
	al = k3
	a6 = k2
	a7 = b9
	goto dM
dN:
	d5 = k4
	goto dO
dP:
	k5 = m.G1
	d6 = 0
	if base.B2i32(k5 == d6)|base.B2i32(b8 == d6) != 0 {
		goto dW
	}
	ca = al
dX:
	k8 = m.G1
	if k8 == 0 {
		goto dY
	}
dZ:
	cb = ca
	goto dQ
dW:
	m.StepsLeft = b - 1
	k6 = Fn9860(m, 16898055, 9)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		d9 = ak
		ea = al
		eb = a6
		ec = 0
		goto z
	}
	ca = k6
	goto dX
dY:
	*(*int32)(unsafe.Add(a, _consts[36])) = ca
	goto dZ
dR:
	if ak != 0 {
		goto d0
	}
	d7 = a6
d1:
	a8 = d7
	cc = a7 + 12
	goto dS
d0:
	d7 = ak
	goto d1
dT:
	cd = 1
	m.StepsLeft = b - 1
	lb = Fn10821(m, a8, cb, cd, cc)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == cd {
		d9 = a8
		ea = cb
		eb = cc
		ec = cd
		goto z
	}
	d8 = lb
	goto dU
dV:
	m.G0 = a7 + 16
	ed = d8
	goto y
bo:
	lp = m.G0
	ef = 16
	ce = lp - ef
	m.G0 = ce
	m.StepsLeft = b - 1
	eg = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = eg
	lq = *(*int32)(unsafe.Add(a, uint32(eg+8)))
	m.StepsLeft = b - 1
	lr = Fn10684(m, lq)
	a = m.M
	b = m.StepsLeft
	m.G0 = ce + ef
	am = base.B2i32(base.B2i32(lr != 0) == 0)
	goto bp
bq:
	eh = ls
	goto br
bs:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(c == 19) != 0 {
		goto d2
	}
	el = am
d3:
	em = el
	goto bt
d2:
	cf = 0
	lu = m.G1
	if lu == 2 {
		goto d4
	}
	ba = cf
	ch = cf
	ci = p
d5:
	lC = m.G1
	lD = m.G1
	if lD == 2 {
		goto d6
	}
	ei = cf
d7:
	if base.B2i32(lC == 0)|base.B2i32(ei == 0) != 0 {
		goto d8
	}
	ej = ba
d9:
	lM = m.G1
	if lM == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lW = m.G1
	if lW == 1 {
		d = am
		e = p
		f = J
		g = B
		h = k
		i = o
		j = 19
		goto a
	}
	el = ek
	goto d3
d4:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 12
	ly = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(cg)))
	lA = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	ba = lz
	ch = lA
	ci = lB
	goto d5
eb:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = cj
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ba
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ci
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 12
	ek = 0
	goto A
d6:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	ei = lJ
	goto d7
d8:
	cj = 0
	m.StepsLeft = b - 1
	lK = Fn10960(m, ba, ch, ci, cj, cj)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		goto eb
	}
	ej = lK
	goto d9
ea:
	ek = ej
	goto A
bu:
	m.G0 = u + 32
	m.StepsLeft = b
	return p
bw:
	es = 0
	lZ = m.G1
	if lZ == 2 {
		goto ec
	}
	bb = cl
	cn = es
	co = -1
ed:
	ma = m.G1
	if ma == 2 {
		goto ee
	}
	cp = es
ef:
	mh = m.G1
	et = 0
	if base.B2i32(mh == et)|base.B2i32(cp == et) != 0 {
		goto eg
	}
	cq = bb
eh:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(cp == 1) != 0 {
		goto ei
	}
ej:
	mm = m.G1
	if mm == 0 {
		goto ek
	}
el:
	mw = m.G1
	if mw == 1 {
		d = cl
		e = en
		f = eo
		g = ep
		h = eq
		i = er
		j = 20
		goto a
	}
	goto bx
ec:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 12
	l6 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	l8 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	bb = l7
	cn = l8
	co = l9
	goto ed
B:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = ew
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ev
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = co
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 12
	goto el
ee:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	cp = mg
	goto ef
eg:
	m.StepsLeft = b - 1
	mi = Fn10703(m, bb, cn, co)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		ev = bb
		ew = 0
		goto B
	}
	cq = mi
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn5130(m, cq)
	a = m.M
	b = m.StepsLeft
	eu = 1
	ml = m.G1
	if ml == eu {
		ev = cq
		ew = eu
		goto B
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ds, dt, du, dv, dw, A, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, c, d, r, b4, B, aX, v, t, b5, x, dH, dI, dJ, dK, dL int32
	var dM, dN, f, dO, b6, b7, aY, L, dP, b8, aZ, dQ, dR, dS, dT, dU int32
	var b9, dV, dW, ca, cb, dX, dY, dZ, d0, d1, d2, d3, cc, d4, d5, cd int32
	var d6, ap, aq, d7, d8, ce, ar, d9, cf, ea, eb, cg, a0, ec, ed, ee int32
	var ef, eg, eh, ei, ch, ej, ek, el, ci, em, a1, en, eo, G, e, ep int32
	var cj, eq, a2, er, es, et, eu, ev, a3, ew, ex, ey, R, ck, cl, ez int32
	var eA, eB, eC, eD, eE, eF, a4, eG, eH, a5, eI, eJ, eK, eL, as, a6 int32
	var eM, cm, eN, eO, a7, eP, eQ, cn, eR, eS, co, cp, eT, eU, eV, eW int32
	var eX, eY, a8, eZ, e0, e1, cq, e2, e3, e4, cr, cs, a9, e5, e6, e7 int32
	var at, e8, H, e9, ct, cu, S, fa, fb, fc, fd, fe, u, ff, fg, fh int32
	var y, fi, fj, au, fk, fl, fm, T, fn, fo, U, cv, fp, av, fq, fr int32
	var fs, ft, fu, V, fv, fw, fx, fy, fz, ba, bb, aw, cw, cx, fA, fB int32
	var fC, fD, fE, fF, fG, cy, fH, fI, bc, cz, fJ, fK, fL, bd, be, fM int32
	var cA, fN, fO, cB, fP, fQ, fR, fS, fT, fU, fV, W, fW, fX, fY, cC int32
	var fZ, D, f0, cD, f1, f2, bf, ax, I, f3, bg, bh, f4, f5, bi, f6 int32
	var cE, bj, f7, X, ay, f8, f9, ga, bk, gb, bl, bm, az, bn, bo, gc int32
	var aA, gd, ge, gf, gg, gh, aB, gi, gj, gk, gl, J, O, Y, cF, gm int32
	var gn, gp, gq, gr, gs, gt, bp, gu, P, gv, gw, cG, cH, cI, aC, aD int32
	var gx, bq, cJ, gy, cK, gz, gA, gB, cL, gC, cM, aE, aF, gD, gE, br int32
	var gF, cN, gG, gH, cO, cP, cQ, cR, gI, gJ, gK, gL, gM, gN, aG, gO int32
	var gP, gQ, cS, gR, cT, bs, bt, z, E, bu, gS, aH, gT, gU, gV, gW int32
	var gX, Z, gY, gZ, g0, g1, g2, bv, bw, aI, cU, cV, g3, g4, g5, g6 int32
	var g7, g8, g9, cW, ha, hb, bx, cX, hc, hd, he, by, bz, hf, cY, hg int32
	var hh, cZ, hi, hj, hk, hl, hm, hn, ho, aa, hp, hq, hr, c0, hs, s int32
	var ht, c1, hu, hv, bA, w, aJ, hw, bB, bC, hx, hy, aK, hz, aL, hA int32
	var bD, bE, hB, hC, bF, hD, bG, ab, K, hE, hF, hG, hH, N, hI, hJ int32
	var hK, hL, bH, bI, aM, ac, ad, hM, bJ, bK, hN, hO, bL, hP, hQ, c2 int32
	var hR, hS, bM, aN, bN, hT, c3, hU, hV, c4, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, hW, bX, ae, c5, aO, aP, aQ, aR, aS, aT, hX, hY, af int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, aU, h7, h8, h9, ia, ib, ic, id int32
	var ie, c6, ig, ih, c7, ii, ij, ik, il, im, in, c8, io, ip, iq, ir int32
	var is, c9, it, aV, iu, iv, iw, ix, ag, ah, Q, ai, aj, ak, al, am int32
	var an, iy, da, iz, iA, iB, iC, iD, bY, iE, iF, iG, ao, bZ, db, iH int32
	var iI, iJ, iK, iL, iM, iN, b0, iO, iP, aW, dc, iQ, dd, de, iR, iS int32
	var iT, iU, b1, iV, df, iW, iX, dg, dh, iY, iZ, i0, i1, i2, i3, b2 int32
	var i4, i5, i6, i7, i8, di, dj, dk, dl, dm, dn, do, dp, dq, i9, ja int32
	var b3, jb, jc, jd, g, h, i, j, k, l, n, o, p, q, je, jf int32
	var jg, jh, ji, jj, C, jk, jl, jm int32
	var dr int64
	F = 0
	ds = m.G1
	if ds == 2 {
		goto w
	}
	c = l0
	d = l1
	r = l2
	b4 = F
	B = F
	aX = F
	v = F
	t = F
	b5 = F
	x = F
x:
	dH = m.G1
	if dH == 2 {
		goto y
	}
	f = F
z:
	dO = m.G1
	if dO == 0 {
		goto A
	}
	aY = b4
	L = b5
B:
	dP = m.G1
	b8 = 0
	if base.B2i32(dP == b8)|base.B2i32(f == b8) != 0 {
		goto C
	}
	a1 = aY
D:
	en = m.G1
	if en == 0 {
		goto E
	}
	G = a1
	e = aX
F:
	ep = m.G1
	if G != 0 {
		goto G
	}
	cj = 1
H:
	if cj != 0 {
		goto I
	}
	bX = c
	ae = d
	c5 = r
	aO = G
	aP = B
	aQ = e
	aR = v
	aS = t
	aT = x
J:
	hX = m.G1
	if hX == 0 {
		goto K
	}
	af = c5
L:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(f == 18) != 0 {
		goto M
	}
	aV = bX
N:
	iu = m.G1
	if iu == 0 {
		goto O
	}
P:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(f == 19) != 0 {
		goto Q
	}
R:
	ix = m.G1
	if ix == 0 {
		goto S
	}
	ag = aV
	ah = ae
	Q = af
	ai = aO
	aj = aP
	ak = aQ
	al = aR
	am = aS
	an = aT
b:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(f == 20) != 0 {
		goto T
	}
U:
	i8 = m.G1
	if i8 == 0 {
		goto V
	}
	di = ag
	dj = ah
	dk = Q
	dl = ai
	dm = aj
	dn = ak
	do = al
	dp = am
	dq = an
W:
	i9 = m.G1
	if i9 == 0 {
		goto X
	}
	b3 = di
Y:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(f == 21) != 0 {
		goto Z
	}
aa:
	jd = m.G1
	if jd == 0 {
		goto ab
	}
	m.StepsLeft = b
	return
w:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 40
	dw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(A)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = dx
	d = dG
	r = dy
	b4 = dz
	B = dB
	aX = dA
	v = dC
	t = dD
	b5 = dE
	x = dF
	goto x
a:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = q
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 40
	m.StepsLeft = b
	return
y:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	f = dN
	goto z
A:
	b6 = m.G0
	b7 = b6 - 16
	m.G0 = b7
	aY = b6
	L = b7
	goto B
C:
	aZ = 0
	dQ = m.G1
	if dQ == 2 {
		goto ac
	}
	ca = aZ
	cb = aZ
ad:
	dX = m.G1
	if dX == 2 {
		goto ae
	}
	cc = aZ
af:
	d4 = m.G1
	if d4 == 0 {
		goto ag
	}
	ap = ca
	aq = cb
ah:
	d7 = m.G1
	if d7 == 0 {
		goto ai
	}
	ar = ap
aj:
	d9 = m.G1
	cf = 0
	if base.B2i32(d9 == cf)|base.B2i32(cc == cf) != 0 {
		goto ak
	}
	cg = ar
al:
	a0 = cg
f:
	ec = m.G1
	if ec == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	em = m.G1
	if em == 1 {
		g = c
		h = d
		i = r
		j = aY
		k = B
		l = aX
		n = v
		o = t
		p = x
		q = 0
		goto a
	}
	a1 = ci
	goto D
ac:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	dW = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ca = dV
	cb = dW
	goto ad
an:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ar
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = aq
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	ci = 0
	goto g
ae:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	cc = d3
	goto af
ag:
	d5 = m.G0
	cd = d5 - 16
	m.G0 = cd
	d6 = *(*int32)(unsafe.Add(a, _consts[33]))
	ap = d6
	aq = cd
	goto ah
ai:
	if ap == 0 {
		goto ao
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[34]))
	if d8 == 0 {
		a0 = ap
		goto f
	}
	m.StepsLeft = b - 1
	ce = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ce
	ar = ce
	goto aj
ao:
	a0 = 20100480
	goto f
ak:
	m.StepsLeft = b - 1
	ea = Fn11049(m, ar)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto an
	}
	cg = ea
	goto al
am:
	m.G0 = aq + 16
	ci = a0
	goto g
E:
	eo = *(*int32)(unsafe.Add(a, uint32(a1)))
	G = base.B2i32(base.B2i32(d&14 == 10)&base.B2i32(174 < uint32(d)) == 0)
	e = eo
	goto F
G:
	cj = ep
	goto H
I:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 1) != 0 {
		goto ap
	}
aq:
	e3 = m.G1
	if e3 == 0 {
		goto ar
	}
	a9 = G
as:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 2) != 0 {
		goto at
	}
	at = a9
au:
	e8 = m.G1
	if e8 != 0 {
		goto av
	}
	H = base.B2i32(at == 0)
aw:
	e9 = m.G1
	if H|e9 == 0 {
		goto ax
	}
	S = at
ay:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 3) != 0 {
		goto az
	}
aA:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 4) != 0 {
		goto aB
	}
	u = x
aC:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(f == 5) != 0 {
		goto aD
	}
	y = r
aE:
	fi = m.G1
	if fi == 0 {
		goto aF
	}
	au = S
aG:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 6) != 0 {
		goto aH
	}
	T = H
aI:
	fn = m.G1
	fo = m.G1
	if fo != 0 {
		goto aJ
	}
	U = base.B2i32(T != 2)
aK:
	if U != 0 {
		goto aL
	}
	cv = 1
aM:
	if cv != 0 {
		goto aN
	}
	bl = y
	bm = U
	az = T
	bn = v
	bo = t
aO:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 10) != 0 {
		goto aP
	}
	cT = bn
aQ:
	bs = bl
	bt = bm
	z = az
	E = cT
	bu = bo
aR:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 11) != 0 {
		goto aS
	}
	s = bt
aT:
	ht = m.G1
	if ht == 0 {
		goto aU
	}
	w = bs
	aJ = bu
aV:
	hw = m.G1
	if hw == 0 {
		goto aW
	}
	bC = aJ
aX:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 12) != 0 {
		goto aY
	}
aZ:
	aK = bC
h:
	hz = m.G1
	if hz == 0 {
		goto a0
	}
	aL = e
a1:
	hA = m.G1
	if hA == 0 {
		goto a2
	}
	bE = aL
a3:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(f == 13) != 0 {
		goto a4
	}
a5:
	bF = bE
i:
	hD = m.G1
	if hD == 0 {
		goto a6
	}
	ab = bF
	K = aK
a7:
	hE = m.G1
	if hE == 0 {
		goto a8
	}
a9:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 14) != 0 {
		goto ba
	}
c:
	hH = m.G1
	if hH == 0 {
		goto bb
	}
	N = ab
bc:
	hI = m.G1
	if hI == 0 {
		goto bd
	}
be:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 15) != 0 {
		goto bf
	}
d:
	hL = m.G1
	if hL == 0 {
		goto bg
	}
	aM = w
	ac = z
	ad = E
bh:
	hM = m.G1
	if hM == 0 {
		goto bi
	}
	bK = aM
bj:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(f == 16) != 0 {
		goto bk
	}
bl:
	bL = bK
j:
	hP = m.G1
	if hP == 0 {
		goto bm
	}
	aN = d
	bN = bL
bn:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(f == 17) != 0 {
		goto bo
	}
	c4 = c
bp:
	bO = c4
	bP = aN
	bQ = bN
	bR = s
	bS = ac
	bT = N
	bU = ad
	bV = K
	bW = u
k:
	hW = m.G1
	if hW == 0 {
		goto bq
	}
	bX = bO
	ae = bP
	c5 = bQ
	aO = bR
	aP = bS
	aQ = bT
	aR = bU
	aS = bV
	aT = bW
	goto J
ap:
	a2 = 0
	er = m.G1
	if er == 2 {
		goto br
	}
	R = c
	ck = a2
	cl = a2
bs:
	ez = m.G1
	if ez == 2 {
		goto bt
	}
	a4 = a2
bu:
	eG = m.G1
	if eG == 0 {
		goto bv
	}
	as = ck
	a6 = cl
bw:
	eM = m.G1
	cm = 0
	if base.B2i32(eM == cm)|base.B2i32(a4 == cm) != 0 {
		goto bx
	}
	a7 = R
by:
	eP = m.G1
	if eP == 0 {
		goto bz
	}
bA:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(a4 == 1) != 0 {
		goto bB
	}
bC:
	eS = m.G1
	if eS == 0 {
		goto bD
	}
l:
	cq = 1
	e2 = m.G1
	if e2 == cq {
		g = c
		h = d
		i = r
		j = G
		k = B
		l = e
		n = v
		o = t
		p = x
		q = cq
		goto a
	}
	goto aq
br:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(a3)))
	ex = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	R = ew
	ck = ey
	cl = ex
	goto bs
m:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = cp
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = co
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a6
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	goto l
bt:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	a4 = eF
	goto bu
bv:
	eH = m.G0
	a5 = eH - 16
	m.G0 = a5
	dr = *(*int64)(unsafe.Add(a, uint32(R+80)))
	if dr == 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	eK = Fn4284(m, dr)
	a = m.M
	b = m.StepsLeft
	if eK == 0 {
		goto n
	}
o:
	m.G0 = a5 + 16
	goto l
n:
	eL = *(*int32)(unsafe.Add(a, _consts[97]))
	as = a5
	a6 = eL
	goto bw
bE:
	eI = *(*int32)(unsafe.Add(a, _consts[37]))
	if eI != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	eJ = Fn8244(m)
	a = m.M
	b = m.StepsLeft
	if eJ != 0 {
		goto o
	}
	goto n
bx:
	m.StepsLeft = b - 1
	eN = Fn4287(m, R)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		co = R
		cp = 0
		goto m
	}
	a7 = eN
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(as))) = a7
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4959(m, a6, 16820918, as)
	a = m.M
	b = m.StepsLeft
	cn = 1
	eR = m.G1
	if eR == cn {
		co = a7
		cp = cn
		goto m
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if r == 0 {
		ag = c
		ah = d
		Q = r
		ai = G
		aj = B
		ak = e
		al = v
		am = t
		an = x
		goto b
	}
	if r&3 != 0 {
		ag = c
		ah = d
		Q = r
		ai = G
		aj = B
		ak = e
		al = v
		am = t
		an = x
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if e4&31 != 5 {
		ag = c
		ah = d
		Q = r
		ai = G
		aj = B
		ak = e
		al = v
		am = t
		an = x
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(r+12)))
	cs = base.B2i32(cr == 0)
	if cr == 0 {
		di = c
		dj = d
		dk = r
		dl = cs
		dm = B
		dn = e
		do = v
		dp = t
		dq = x
		goto W
	}
	a9 = cs
	goto as
at:
	m.StepsLeft = b - 1
	e6 = Fn10596(m, c, d)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		g = c
		h = d
		i = r
		j = a9
		k = B
		l = e
		n = v
		o = t
		p = x
		q = 2
		goto a
	}
	at = e6
	goto au
av:
	H = B
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(at+8)))
	cu = base.B2i32(ct != 10)
	if ct != 10 {
		bO = c
		bP = d
		bQ = r
		bR = cu
		bS = H
		bT = e
		bU = v
		bV = t
		bW = x
		goto k
	}
	S = cu
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10597(m, c, d, 10)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		g = c
		h = d
		i = r
		j = S
		k = H
		l = e
		n = v
		o = t
		p = x
		q = 3
		goto a
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	fd = Fn10596(m, c, d)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = c
		h = d
		i = r
		j = S
		k = H
		l = e
		n = v
		o = t
		p = x
		q = 4
		goto a
	}
	u = fd
	goto aC
aD:
	m.StepsLeft = b - 1
	fg = Fn9387(m, r)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		g = c
		h = d
		i = r
		j = S
		k = H
		l = e
		n = v
		o = t
		p = u
		q = 5
		goto a
	}
	y = fg
	goto aE
aF:
	fj = *(*int32)(unsafe.Add(a, _consts[98]))
	au = fj
	goto aG
aH:
	m.StepsLeft = b - 1
	fl = Fn5894(m, au, y)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		g = c
		h = d
		i = y
		j = au
		k = H
		l = e
		n = v
		o = t
		p = u
		q = 6
		goto a
	}
	T = fl
	goto aI
aJ:
	U = au
	goto aK
aL:
	cv = fn
	goto aM
aN:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 7) != 0 {
		goto bF
	}
	D = T
bG:
	f0 = m.G1
	if f0 == 0 {
		goto bH
	}
	ax = U
	I = v
bI:
	f3 = m.G1
	if f3 == 0 {
		goto bJ
	}
	bh = ax
bK:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 8) != 0 {
		goto bL
	}
bM:
	bi = bh
p:
	f6 = m.G1
	if f6 == 0 {
		goto bN
	}
	X = bi
	ay = t
bO:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(f == 9) != 0 {
		goto bP
	}
	bk = y
bQ:
	gb = m.G1
	if gb == 0 {
		bs = bk
		bt = X
		z = D
		E = I
		bu = ay
		goto aR
	}
	bl = bk
	bm = X
	az = D
	bn = I
	bo = ay
	goto aO
bF:
	av = 0
	fq = m.G1
	if fq == 2 {
		goto bR
	}
	ba = av
	bb = 24
	aw = 19480008
	cw = av
	cx = av
bS:
	fA = m.G1
	if fA == 2 {
		goto bT
	}
	cy = av
bU:
	fH = m.G1
	if fH == 0 {
		goto bV
	}
	bd = cw
	be = cx
bW:
	fM = m.G1
	cA = 0
	if base.B2i32(fM == cA)|base.B2i32(cy == cA) != 0 {
		goto bX
	}
	cB = aw
bY:
	fP = m.G1
	if fP == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fZ = m.G1
	if fZ == 1 {
		g = c
		h = d
		i = y
		j = U
		k = T
		l = e
		n = v
		o = t
		p = u
		q = 7
		goto a
	}
	D = cC
	goto bG
bR:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 20
	fu = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(V)))
	fw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ba = fv
	bb = fw
	aw = fx
	cw = fz
	cx = fy
	goto bS
b0:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bd
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	cC = 0
	goto q
bT:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cy = fG
	goto bU
bV:
	fI = m.G0
	bc = fI - 16
	m.G0 = bc
	m.StepsLeft = b - 1
	cz = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cz
	fJ = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+12)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK+328)))
	bd = fL
	be = bc
	goto bW
bX:
	m.StepsLeft = b - 1
	fN = Fn5533(m, bd, ba, bb, aw)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto b0
	}
	cB = fN
	goto bY
bZ:
	m.G0 = be + 16
	cC = cB
	goto q
bH:
	cD = D + 20
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if f1&1 == 0 {
		goto b1
	}
	bf = cD
b2:
	*(*int32)(unsafe.Add(a, uint32(bf))) = y
	ax = base.B2i32(y == 0)
	I = bf
	goto bI
b1:
	f2 = *(*int32)(unsafe.Add(a, uint32(cD)))
	bf = f2
	goto b2
bJ:
	if ax != 0 {
		bi = ax
		goto p
	}
	bg = y & 3
	if bg != 0 {
		bi = bg
		goto p
	}
	bh = bg
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5526(m, D, y)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		g = c
		h = d
		i = y
		j = bh
		k = D
		l = e
		n = I
		o = t
		p = u
		q = 8
		goto a
	}
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 2
	cE = I + 20
	bj = I + 16
	*(*int32)(unsafe.Add(a, uint32(cE))) = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = bj
	f7 = *(*int32)(unsafe.Add(a, _consts[98]))
	X = f7
	ay = cE
	goto bO
bP:
	m.StepsLeft = b - 1
	f9 = Fn5910(m, X, y, D)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		g = c
		h = d
		i = y
		j = X
		k = D
		l = e
		n = I
		o = ay
		p = u
		q = 9
		goto a
	}
	bk = f9
	goto bQ
aP:
	aA = 0
	gd = m.G1
	if gd == 2 {
		goto b3
	}
	J = az
	O = 19480008
	Y = aA
	cF = aA
b4:
	gm = m.G1
	if gm == 2 {
		goto b5
	}
	bp = aA
b6:
	gu = m.G1
	if gu != 0 {
		goto b7
	}
	P = base.B2i32(J == 0)
b8:
	gv = m.G1
	if gv == 0 {
		goto b9
	}
	cI = aA
	aC = Y
	aD = P
ca:
	gx = m.G1
	if gx == 0 {
		goto cb
	}
cc:
	gy = m.G1
	cK = 0
	if base.B2i32(gy == cK)|base.B2i32(bp == cK) != 0 {
		goto cd
	}
ce:
	gA = m.G1
	if gA == 0 {
		goto cf
	}
cg:
	gB = m.G1
	if gB == 0 {
		goto ch
	}
	aE = aC
	aF = aD
e:
	gD = m.G1
	if gD == 0 {
		goto ci
	}
	br = O
cj:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bp == 1) != 0 {
		goto ck
	}
cl:
	gH = m.G1
	if gH == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gR = m.G1
	if gR == 1 {
		g = c
		h = d
		i = bl
		j = bm
		k = az
		l = e
		n = bn
		o = bo
		p = u
		q = 10
		goto a
	}
	cT = cS
	goto aQ
b3:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 16
	gh = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	gj = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = gi
	O = gj
	Y = gl
	cF = gk
	goto b4
s:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cR
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = J
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cP
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 16
	cS = 0
	goto r
b5:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	bp = gt
	goto b6
b7:
	P = cF
	goto b8
b9:
	if P != 0 {
		aE = Y
		aF = P
		goto e
	}
	if J&3 != 0 {
		aE = Y
		aF = P
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(J)))
	if gw&31 != 12 {
		aE = Y
		aF = P
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(J+16)))
	cH = cG & -2
	cI = cH
	aC = cG
	aD = cH
	goto ca
cb:
	bq = cI
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == bq {
		goto cg
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bq+52)))
	if cJ != 0 {
		bq = cJ
		goto cn
	}
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn4999(m, aD, O)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		cO = O
		cP = aC
		cQ = aD
		cR = 0
		goto s
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	cL = J + 20
	if aC&1 != 0 {
		goto co
	}
	gC = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = gC
cp:
	cS = cM
	goto r
co:
	cM = cL
	goto cp
ci:
	gE = *(*int32)(unsafe.Add(a, uint32(O)))
	br = gE
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn5000(m, J, br)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gG = m.G1
	if gG == cN {
		cO = br
		cP = aE
		cQ = aF
		cR = cN
		goto s
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	aH = 0
	gT = m.G1
	if gT == 2 {
		goto cq
	}
	bv = aH
	bw = 44
	aI = 19479944
	cU = aH
	cV = aH
cr:
	g3 = m.G1
	if g3 == 2 {
		goto cs
	}
	cW = aH
ct:
	ha = m.G1
	if ha == 0 {
		goto cu
	}
	by = cU
	bz = cV
cv:
	hf = m.G1
	cY = 0
	if base.B2i32(hf == cY)|base.B2i32(cW == cY) != 0 {
		goto cw
	}
	cZ = aI
cx:
	hi = m.G1
	if hi == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hs = m.G1
	if hs == 1 {
		g = c
		h = d
		i = bs
		j = bt
		k = z
		l = e
		n = E
		o = bu
		p = u
		q = 11
		goto a
	}
	s = c0
	goto aT
cq:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 20
	gX = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(Z)))
	gZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	bv = gY
	bw = gZ
	aI = g0
	cU = g2
	cV = g1
	goto cr
cz:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = by
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 20
	c0 = 0
	goto t
cs:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	cW = g9
	goto ct
cu:
	hb = m.G0
	bx = hb - 16
	m.G0 = bx
	m.StepsLeft = b - 1
	cX = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cX
	hc = *(*int32)(unsafe.Add(a, uint32(cX+28)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc+12)))
	he = *(*int32)(unsafe.Add(a, uint32(hd+328)))
	by = he
	bz = bx
	goto cv
cw:
	m.StepsLeft = b - 1
	hg = Fn5533(m, by, bv, bw, aI)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		goto cz
	}
	cZ = hg
	goto cx
cy:
	m.G0 = bz + 16
	c0 = cZ
	goto t
aU:
	c1 = s + 20
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if hu&1 == 0 {
		goto cA
	}
	bA = c1
cB:
	*(*int32)(unsafe.Add(a, uint32(bA+12))) = e
	w = bA
	aJ = base.B2i32(e == 0)
	goto aV
cA:
	hv = *(*int32)(unsafe.Add(a, uint32(c1)))
	bA = hv
	goto cB
aW:
	if aJ != 0 {
		aK = aJ
		goto h
	}
	bB = e & 3
	if bB != 0 {
		aK = bB
		goto h
	}
	bC = bB
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5526(m, s, e)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = e
		n = E
		o = bC
		p = u
		q = 12
		goto a
	}
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(w+16))) = c
	aL = base.B2i32(c == 0)
	goto a1
a2:
	if aL != 0 {
		bF = aL
		goto i
	}
	bD = c & 3
	if bD != 0 {
		bF = bD
		goto i
	}
	bE = bD
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5526(m, s, c)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = bE
		n = E
		o = aK
		p = u
		q = 13
		goto a
	}
	goto a5
a6:
	bG = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = bG
	ab = bG
	K = base.B2i32(bG == 0)
	goto a7
a8:
	if K != 0 {
		goto c
	}
	if ab&3 != 0 {
		goto c
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5526(m, s, ab)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = ab
		n = E
		o = K
		p = u
		q = 14
		goto a
	}
	goto c
bb:
	*(*int64)(unsafe.Add(a, uint32(w+28))) = 10
	*(*int32)(unsafe.Add(a, uint32(w+24))) = d
	*(*int32)(unsafe.Add(a, uint32(w+8))) = z
	N = base.B2i32(z == 0)
	goto bc
bd:
	if N != 0 {
		goto d
	}
	if z&3 != 0 {
		goto d
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5526(m, s, z)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = N
		n = E
		o = K
		p = u
		q = 15
		goto a
	}
	goto d
bg:
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 16
	bH = E + 20
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(w+4))) = bI
	*(*int32)(unsafe.Add(a, uint32(u+12))) = s
	*(*int32)(unsafe.Add(a, uint32(bI))) = w
	*(*int32)(unsafe.Add(a, uint32(bH))) = w
	aM = base.B2i32(s == 0)
	ac = bH
	ad = bI
	goto bh
bi:
	if aM != 0 {
		bL = aM
		goto j
	}
	bJ = s & 3
	if bJ != 0 {
		bL = bJ
		goto j
	}
	bK = bJ
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5526(m, c, s)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		g = c
		h = d
		i = bK
		j = s
		k = ac
		l = N
		n = ad
		o = K
		p = u
		q = 16
		goto a
	}
	goto bl
bm:
	hQ = *(*int32)(unsafe.Add(a, _consts[35]))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(hQ+200))))
	hR = base.B2i32(c2&1 == 0)
	if c2&1 == 0 {
		bO = c
		bP = d
		bQ = hR
		bR = s
		bS = ac
		bT = N
		bU = ad
		bV = K
		bW = u
		goto k
	}
	if d&1 != 0 {
		goto cC
	}
	m.StepsLeft = b - 1
	hS = Fn9868(m, d)
	a = m.M
	b = m.StepsLeft
	bM = hS
cD:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bM
	aN = L + 12
	bN = bM
	goto bn
cC:
	bM = d<<8 | 14
	goto cD
bo:
	c3 = 1
	m.StepsLeft = b - 1
	hU = Fn10821(m, c, 2929, c3, aN)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == c3 {
		g = c
		h = aN
		i = bN
		j = s
		k = ac
		l = N
		n = ad
		o = K
		p = u
		q = 17
		goto a
	}
	c4 = hU
	goto bp
bq:
	m.G0 = L + 16
	m.StepsLeft = b
	return
K:
	hY = *(*int32)(unsafe.Add(a, _consts[99]))
	af = hY
	goto L
M:
	h0 = m.G1
	if h0 == 2 {
		goto cE
	}
	aU = ae
cF:
	h7 = m.G1
	h8 = m.G1
	if h8 == 2 {
		goto cG
	}
	c6 = 0
cH:
	if base.B2i32(h7 == 0)|base.B2i32(c6 == 0) != 0 {
		goto cI
	}
	c7 = aU
cJ:
	ii = m.G1
	if ii == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	it = m.G1
	if it == 1 {
		g = bX
		h = ae
		i = af
		j = aO
		k = aP
		l = aQ
		n = aR
		o = aS
		p = aT
		q = 18
		goto a
	}
	aV = c9
	goto N
cE:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	aU = h6
	goto cF
cL:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	c8 = 4
	*(*int32)(unsafe.Add(a, uint32(il))) = in + c8
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = aU
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + c8
	c9 = 0
	goto u
cG:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	c6 = ie
	goto cH
cI:
	m.StepsLeft = b - 1
	ig = Fn9571(m, aU)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		goto cL
	}
	c7 = ig
	goto cJ
cK:
	c9 = c7
	goto u
O:
	*(*int32)(unsafe.Add(a, uint32(L))) = aV
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4959(m, af, 16997871, L)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		g = aV
		h = ae
		i = af
		j = aO
		k = aP
		l = aQ
		n = aR
		o = aS
		p = aT
		q = 19
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	da = 0
	iz = m.G1
	if iz == 2 {
		goto cM
	}
	ao = Q
	bZ = 5
	db = da
cN:
	iH = m.G1
	if iH == 2 {
		goto cO
	}
	b0 = da
cP:
	iO = m.G1
	iP = m.G1
	if iP != 0 {
		goto cQ
	}
	aW = base.B2i32(ao != 10)
cR:
	if aW != 0 {
		goto cS
	}
	dc = 1
cT:
	if dc != 0 {
		goto cU
	}
cV:
	iT = m.G1
	if iT == 0 {
		goto cW
	}
	b1 = aW
cX:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(b0 == 1) != 0 {
		goto cY
	}
cZ:
	iX = m.G1
	if iX == 0 {
		goto c0
	}
c1:
	i7 = m.G1
	if i7 == 1 {
		g = ag
		h = ah
		i = Q
		j = ai
		k = aj
		l = ak
		n = al
		o = am
		p = an
		q = 20
		goto a
	}
	goto U
cM:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(bY)))
	iF = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	ao = iE
	bZ = iF
	db = iG
	goto cN
v:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dh
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ao
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = dg
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	goto c1
cO:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	b0 = iN
	goto cP
cQ:
	aW = db
	goto cR
cS:
	dc = iO
	goto cT
cU:
	iQ = m.G1
	dd = 0
	if base.B2i32(iQ == dd)|base.B2i32(b0 == dd) != 0 {
		goto c2
	}
c3:
	iS = m.G1
	if iS == 0 {
		goto c4
	}
	goto cV
c2:
	de = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, de)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		dg = aW
		dh = de
		goto v
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	iU = Fn5003(m, ao)
	a = m.M
	b = m.StepsLeft
	b1 = iU
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn5002(m, ao, b1, bZ)
	a = m.M
	b = m.StepsLeft
	df = 1
	iW = m.G1
	if iW == df {
		dg = b1
		dh = df
		goto v
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ja = *(*int32)(unsafe.Add(a, _consts[6]))
	b3 = ja
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4959(m, b3, 16878604, 0)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		g = b3
		h = dj
		i = dk
		j = dl
		k = dm
		l = dn
		n = do
		o = dp
		p = dq
		q = 21
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, cs, ct, cu, cv, cw, d, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, w, h, i, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, Q, bk, cO, cP, cQ, cR, cS, cT, cU int32
	var C, cV, bl, R, bm, S, bn, T, cW, cX, bo, bp, bq, br, bs, bt int32
	var bu, l, cY, U, V, cZ, c0, W, c1, X, bv, bw, bx, by, bz, g int32
	var Y, D, j, f, x, E, n, Z, aa, k, bA, o, q, ab, c2, bB int32
	var ac, ad, ae, F, bC, bD, c3, bE, c4, G, H, y, z, r, c5, bF int32
	var c6, c7, I, bG, c8, c9, da, af, ag, ah, bH, bI, bJ, bK, s, bL int32
	var bM, ai, bN, aj, ak, bO, bP, bQ, bR, db, bS, bT, dc, dd, al, bU int32
	var bV, de, t, A, bW, bX, bY, bZ, am, an, ao, b0, ap, aq, J, p int32
	var b1, K, ar, u, df, dg, dh, di, as, b2, b3, v, b4, b5, at, b6 int32
	var b7, au, b8, b9, av, ca, cb, aw, ax, ay, az, aA, dj, cc, dk, dl int32
	var dm, dn, do, cd, dp, dq, aB, ce, dr, ds, dt, du, dv, dw, dx, cf int32
	var dy, dz, L, dA, aC, aD, dB, cg, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var ch, dK, dL, dM, ci, dN, dO, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, dP, cj, dQ, dR, dS, dT, dU, dV, dW, ck, dX, dY int32
	var dZ, d0, d1, d2, d3, cl, d4, d5, cm, cn, aR, d6, co, cp, d7, d8 int32
	var d9, ea, eb, ec, ed, cq, ee, ef, eg, eh, ei, ej, ek, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, el, em, en, eo, ep int32
	var eq, e, er, es, et int32
	var a6, B, cr, N, eu, O, a7, P int64
	c = 0
	cs = m.G1
	if cs == 2 {
		goto f
	}
	w = l0
	h = l1
	i = l2
	a8 = c
	a9 = c
	ba = c
	bb = c
	bc = c
	bd = c
	be = c
	bf = c
	bg = c
	bh = c
	bi = c
	bj = c
	Q = c
	bk = c
g:
	cO = m.G1
	if cO == 2 {
		goto h
	}
	C = c
i:
	cV = m.G1
	if cV == 0 {
		goto j
	}
	g = a8
	Y = c
	D = a9
	j = ba
	f = bb
	x = bc
	E = bd
	n = be
	Z = bf
	aa = bg
	k = bh
	bA = c
	o = bi
	q = bj
	ab = bk
k:
	c2 = m.G1
	if c2 == 0 {
		goto l
	}
	G = D
	H = x
	y = E
	z = aa
	r = Q
m:
	c5 = m.G1
	bF = 0
	if base.B2i32(c5 == bF)|base.B2i32(C == bF) != 0 {
		goto n
	}
o:
	c7 = m.G1
	if c7 == 0 {
		goto p
	}
	aw = G
	ax = H
	ay = y
	az = z
	aA = r
q:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(C == 1) != 0 {
		goto r
	}
s:
	dO = m.G1
	if dO == 0 {
		goto t
	}
	aE = h
	aF = g
	aG = aw
	aH = j
	aI = f
	aJ = ax
	aK = ay
	aL = n
	aM = az
	aN = k
	aO = o
	aP = q
	aQ = aA
b:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(C == 2) != 0 {
		goto u
	}
v:
	ek = m.G1
	if ek == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 68
	cw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = cx
	h = cN
	i = cy
	a8 = cz
	a9 = cA
	ba = cB
	bb = cC
	bc = cD
	bd = cE
	be = cF
	bf = cG
	bg = cH
	bh = cI
	bi = cJ
	bj = cK
	Q = cL
	bk = cM
	goto g
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = a5
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ab
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 68
	m.StepsLeft = b
	return 0
h:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	C = cU
	goto i
j:
	bl = m.G0
	R = 4
	bm = *(*int32)(unsafe.Add(a, uint32(h+R)))
	S = 16
	bn = *(*int32)(unsafe.Add(a, uint32(i+S)))
	T = bm - bn<<2
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bo = *(*int32)(unsafe.Add(a, uint32(cX+R)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(i+R)))
	br = 8
	bs = *(*int32)(unsafe.Add(a, uint32(bq+br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+br)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+S)))
	a6 = *(*int64)(unsafe.Add(a, uint32(bu+S)))
	l = base.I32_wrap_i64(a6)
	if l&1 == 0 {
		goto x
	}
	X = 2
	bv = base.I32_wrap_i64(int64(uint64(a6)>>32)) & 255 << (uint(X) % 32)
	bw = int32(uint32(l) >> 24)
	bx = bw
	by = bv + (bw<<(uint(X)%32) + T + base.I32_wrap_i64(int64(uint64(a6)>>56))<<(uint(X)%32)) + int32(uint32(l)>>8)&4
	bz = bv
y:
	g = bp
	Y = T
	D = base.B2i32(1073741824 <= uint32(bp))
	j = bx
	f = bu
	x = bl
	E = bt
	n = bn
	Z = by
	aa = bz
	k = bs
	bA = bo
	o = bm
	q = bq
	ab = bl
	goto k
x:
	cY = *(*int32)(unsafe.Add(a, uint32(l+32)))
	U = 0
	V = l + 24
	if V == U {
		W = U
		goto c
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if cZ&48 == 0 {
		W = U
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = c0
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bx = c1
	by = cY<<2 + T - W<<2
	bz = V
	goto y
l:
	if D != 0 {
		aw = D
		ax = x
		ay = E
		az = aa
		aA = Q
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E+8)))
	ac = g + j
	ad = n - ac
	ae = g << 2
	F = x - (ae+15)&-16
	m.G0 = F
	if g == 0 {
		goto d
	}
	if ae == 0 {
		goto d
	}
	bC = 2
	base.MemoryCopy(m, F, Y+j<<(uint(bC)%32)+ad<<(uint(bC)%32), ae)
d:
	bD = 28
	c3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bE = 2
	c4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(h-bD) <= uint32(c3<<(uint(bE)%32)+Y+c4<<(uint(bE)%32)+bD) {
		aE = h
		aF = g
		aG = F
		aH = j
		aI = f
		aJ = x
		aK = ad
		aL = n
		aM = bB
		aN = k
		aO = o
		aP = q
		aQ = ac
		goto b
	}
	G = F
	H = bA + 8
	y = ad
	z = bB
	r = ac
	goto m
n:
	m.StepsLeft = b - 1
	Fn11147(m, w, z, k, G, g, H, Z)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aS = h
		aT = g
		aU = G
		aV = j
		aW = f
		aX = H
		aY = y
		aZ = n
		a0 = z
		a1 = k
		a2 = o
		a3 = q
		a4 = r
		a5 = 0
		goto a
	}
	goto o
p:
	B = *(*int64)(unsafe.Add(a, uint32(f+16)))
	I = base.I32_wrap_i64(B)
	cr = B & 1
	if cr == 0 {
		goto z
	}
	bG = f + 17
A:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if c8&2 != 0 {
		goto B
	}
	al = 0
	a7 = B
	bU = k
C:
	bV = base.I32_wrap_i64(a7)
	if bV&1 == 0 {
		goto D
	}
	t = base.I32_wrap_i64(int64(uint64(a7)>>40)) & 255
E:
	A = 8
	bW = *(*int32)(unsafe.Add(a, uint32(q+A)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+A)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+A)))
	bZ = 16
	am = *(*int32)(unsafe.Add(a, uint32(bX+bZ)))
	an = 4
	ao = h + an
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i+bZ)))
	aq = 2
	J = b0 - ap<<(uint(aq)%32)
	*(*int32)(unsafe.Add(a, uint32(ao))) = J - an
	p = *(*int32)(unsafe.Add(a, uint32(w+A)))
	b1 = 28
	K = p - b1
	ar = *(*int32)(unsafe.Add(a, uint32(f+A)))
	u = J + ar<<(uint(aq)%32)
	df = *(*int32)(unsafe.Add(a, uint32(am+an)))
	if uint32(K) <= uint32(u+df<<(uint(aq)%32)+b1) {
		aE = K
		aF = am
		aG = ao
		aH = p
		aI = u
		aJ = al
		aK = J
		aL = t
		aM = z
		aN = bU
		aO = ap
		aP = bY
		aQ = r
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i+8)))
	dh = *(*int32)(unsafe.Add(a, uint32(i+12)))
	di = *(*int32)(unsafe.Add(a, uint32(am)))
	as = ar - t
	if as <= 0 {
		goto e
	}
	b2 = as & 7
	if uint32(t-ar) <= 4294967288 {
		goto F
	}
	b6 = 0
G:
	b7 = 2
	au = b0 + (t<<2 + b6<<(uint(b7)%32) - ap<<(uint(b7)%32))
	b8 = b2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 2
	b9 = b8 - 1
	if b9 != 0 {
		au = au + 4
		b8 = b9
		goto H
	}
e:
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	av = 8
	ca = u + av
	*(*int32)(unsafe.Add(a, uint32(ca))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(u+4))) = dg
	*(*int64)(unsafe.Add(a, uint32(p-av))) = 0
	cb = 12
	*(*int32)(unsafe.Add(a, uint32(p-cb))) = ca
	*(*int32)(unsafe.Add(a, uint32(p-20))) = bY
	*(*int32)(unsafe.Add(a, uint32(p-24))) = u + cb
	*(*int32)(unsafe.Add(a, uint32(K))) = di + al<<2
	*(*int32)(unsafe.Add(a, uint32(p-16))) = dh
	*(*int32)(unsafe.Add(a, uint32(w+av))) = K
	m.G0 = ab
	m.StepsLeft = b
	return 10
z:
	bG = I
	goto A
B:
	if cr == 0 {
		goto I
	}
	af = int32(uint32(I) >> 24)
	ag = base.I32_wrap_i64(int64(uint64(B) >> 56))
J:
	ah = ag - y
	if 0 < ah {
		goto K
	}
	O = B
	bQ = k
L:
	bR = base.I32_wrap_i64(O)
	if bR&1 == 0 {
		goto M
	}
	bS = base.I32_wrap_i64(int64(uint64(O) >> 56))
N:
	bT = 2
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	dd = *(*int32)(unsafe.Add(a, uint32((bS^-1)<<(uint(bT)%32)+dc+y<<(uint(bT)%32))))
	al = dd
	a7 = O
	bU = bQ
	goto C
I:
	c9 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	da = *(*int32)(unsafe.Add(a, uint32(I+12)))
	af = c9
	ag = da
	goto J
K:
	bH = ah & 7
	bI = 0
	if uint32(n-(ag+j+g)) <= 4294967288 {
		goto O
	}
	bN = bI
P:
	aj = 2
	ak = o + (bN<<(uint(aj)%32) + af<<(uint(aj)%32) - r<<(uint(aj)%32))
	bO = bH
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	bP = bO - 1
	if bP != 0 {
		ak = ak + 4
		bO = bP
		goto Q
	}
R:
	eu = *(*int64)(unsafe.Add(a, uint32(f+16)))
	O = eu
	bQ = bI
	goto L
O:
	bJ = 2
	bK = 0
	s = o + (af<<(uint(bJ)%32) - r<<(uint(bJ)%32))
	bL = bK
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 8589934594
	*(*int64)(unsafe.Add(a, uint32(s))) = N
	*(*int64)(unsafe.Add(a, uint32(s+24))) = N
	*(*int64)(unsafe.Add(a, uint32(s+16))) = N
	bM = 8
	*(*int64)(unsafe.Add(a, uint32(s+bM))) = N
	ai = bL - bM
	if bK-ah&2147483640 != ai {
		s = s + 32
		bL = ai
		goto S
	}
	if bH == 0 {
		goto R
	}
	bN = 0 - ai
	goto P
M:
	db = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	bS = db
	goto N
D:
	de = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	t = de
	goto E
F:
	b3 = 0
	v = J + t<<2
	b4 = b3
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 8589934594
	*(*int64)(unsafe.Add(a, uint32(v))) = P
	*(*int64)(unsafe.Add(a, uint32(v+24))) = P
	*(*int64)(unsafe.Add(a, uint32(v+16))) = P
	b5 = 8
	*(*int64)(unsafe.Add(a, uint32(v+b5))) = P
	at = b4 - b5
	if at != b3-as&2147483640 {
		v = v + 32
		b4 = at
		goto T
	}
	if b2 == 0 {
		goto e
	}
	b6 = 0 - at
	goto G
r:
	cc = 0
	dk = m.G1
	if dk == 2 {
		goto U
	}
	aB = 4
	ce = cc
V:
	dr = m.G1
	if dr == 2 {
		goto W
	}
	cf = cc
X:
	dy = m.G1
	if dy == 0 {
		goto Y
	}
	aC = aB
	aD = ce
Z:
	dB = m.G1
	cg = 0
	if base.B2i32(dB == cg)|base.B2i32(cf == cg) != 0 {
		goto aa
	}
ab:
	dD = m.G1
	if dD == 0 {
		goto ac
	}
ad:
	ci = 1
	dN = m.G1
	if dN == ci {
		aS = h
		aT = g
		aU = aw
		aV = j
		aW = f
		aX = ax
		aY = ay
		aZ = n
		a0 = az
		a1 = k
		a2 = o
		a3 = q
		a4 = aA
		a5 = ci
		goto a
	}
	goto s
U:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 8
	do = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(cd)))
	dq = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	aB = dp
	ce = dq
	goto V
ae:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aC
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = aD
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	goto ad
W:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	cf = dx
	goto X
Y:
	dz = m.G0
	L = dz - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = g
	dA = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = dA
	aD = L
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4959(m, aC, 16960390, aD)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cj = 0
	dQ = m.G1
	if dQ == 2 {
		goto af
	}
	ck = cj
ag:
	dX = m.G1
	if dX == 2 {
		goto ah
	}
	cl = cj
ai:
	d4 = m.G1
	if d4 == 0 {
		goto aj
	}
	aR = ck
ak:
	d6 = m.G1
	co = 0
	if base.B2i32(d6 == co)|base.B2i32(cl == co) != 0 {
		goto al
	}
am:
	d8 = m.G1
	if d8 == 0 {
		goto an
	}
ao:
	ej = m.G1
	if ej == 1 {
		aS = aE
		aT = aF
		aU = aG
		aV = aH
		aW = aI
		aX = aJ
		aY = aK
		aZ = aL
		a0 = aM
		a1 = aN
		a2 = aO
		a3 = aP
		a4 = aQ
		a5 = 2
		goto a
	}
	goto v
af:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	ck = dW
	goto ag
ap:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	cq = 4
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + cq
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = aR
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + cq
	goto ao
ah:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	cl = d3
	goto ai
aj:
	d5 = m.G0
	cm = d5 - 16
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = cn
	aR = cn
	goto ak
al:
	cp = 1
	m.StepsLeft = b - 1
	Fn10695(m, aR, cp)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == cp {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, c1, c2, c3, c4, c5, e, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, d, g, h, n, T, bx, aK, aL, by, K int32
	var bz, U, V, W, X, dl, dm, dn, do, dp, dq, dr, L, ds, dt, bA int32
	var du, Y, b, Z, dv, bB, dw, dx, dy, bC, bD, dz, dA, bE, dB, aM int32
	var dC, dD, dE, dF, N, aa, bF, bG, dG, bH, bI, dH, bJ, bK, ab, aN int32
	var aO, aP, ac, ad, bL, bM, aQ, aR, ae, aS, aT, aU, aV, dI, bN, dJ int32
	var bO, bP, bQ, bR, F, O, bS, i, z, bT, bU, j, P, dK, bV, bW int32
	var k, p, o, dL, aW, aX, dM, bX, bY, bZ, dN, b0, Q, q, A, dO int32
	var dP, dQ, G, B, b1, af, dR, aY, b2, ag, dS, ah, dT, R, S, b3 int32
	var b4, b5, dU, b6, dV, ai, aj, ak, dW, al, dX, dY, dZ, d0, d1, H int32
	var d2, d3, d4, d5, d6, d7, am, aZ, a0, a1, a2, b7, d8, d9, ea, eb int32
	var ec, ed, ee, b8, ef, b9, C, ca, eg, eh, a3, cb, cc, an, ei, cd int32
	var ej, ek, ce, D, el, em, en, eo, ep, eq, er, es, I, et, eu, ev int32
	var cf, cg, ew, a4, ex, ch, ci, a5, a6, a7, a8, ey, ao, ap, aq, ar int32
	var ez, cj, eA, eB, eC, eD, eE, eF, eG, ck, eH, eI, eJ, eK, eL, eM int32
	var eN, cl, eO, eP, J, a9, eQ, cm, eR, eS, eT, eU, eV, eW, eX, eY int32
	var cn, eZ, e0, e1, e2, e3, e4, e5, ba, co, cp, cq, e6, as, bb, bc int32
	var cr, cs, ct, cu, cv, r, s, t, w, u, e7, cw, at, cx, cy, cz int32
	var cA, cB, cC, bd, cD, cE, cF, cG, cH, cI, cJ, e8, cK, e9, cL, be int32
	var fa, cM, fb, cN, bf, fc, fd, cO, fe, bg, bh, bi, bj, bk, bl, cP int32
	var bm, bn, bo, cQ, ff, bp, fg, fh, fi, fj, fk, x, fl, fm, fn, fo int32
	var fp, fq, fr, fs, au, bq, br, bs, bt, bu, bv, cR, ft, fu, fv, fw int32
	var fx, fy, fz, cS, fA, cT, E, cU, fB, fC, bw, cV, cW, av, fD, cX int32
	var fE, fF, cY, v, fG, fH, fI, fJ, fK, fL, fM, fN, y, fO, fP, fQ int32
	var cZ, fR, c0, fS, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, fT, fU, fV, fW, fX, fY, f, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int64
	_ = eR
	l = 0
	c1 = m.G1
	if c1 == 2 {
		goto p
	}
	d = l0
	g = l1
	h = l2
	n = l3
	T = l4
	bx = l
	aK = l
	aL = l
	by = l
	K = l
	bz = l
	U = l
	V = l
	W = l
	X = l
q:
	dl = m.G1
	if dl == 2 {
		goto r
	}
	L = l
s:
	ds = m.G1
	if ds == 0 {
		goto t
	}
	Y = bx
	b = by
	Z = bz
u:
	dv = m.G1
	bB = 0
	if base.B2i32(dv == bB)|base.B2i32(L == bB) != 0 {
		goto v
	}
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	ae = Y
	aS = aK
	aT = aL
	aU = K
	aV = Z
y:
	dI = m.G1
	if dI == 0 {
		goto z
	}
	bP = aT
	bQ = U
	bR = V
	F = W
	O = X
A:
	bS = ae
	i = aS
	z = bP
	bT = aU
	bU = aV
	j = bQ
	P = bR
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dK = m.G1
	if dK == 0 {
		goto C
	}
	k = bS
	p = bT
	o = bU
D:
	dL = m.G1
	if dL == 0 {
		goto E
	}
	ai = p
	aj = o
	ak = j
F:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(L == 1) != 0 {
		goto G
	}
	a4 = k
H:
	ex = m.G1
	if ex == 0 {
		goto I
	}
	ci = ak
J:
	a5 = a4
	a6 = ai
	a7 = aj
	a8 = ci
K:
	ey = m.G1
	if ey == 0 {
		goto L
	}
	ao = a5
	ap = a6
	aq = a7
	ar = a8
d:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(L == 2) != 0 {
		goto M
	}
N:
	e5 = m.G1
	if e5 == 0 {
		goto O
	}
	ba = ao
	co = ap
	cp = aq
	cq = ar
P:
	e6 = m.G1
	if e6 == 0 {
		goto Q
	}
	ct = ba
	cu = i
	cv = co
R:
	r = ct
	s = cu
	t = cv
	w = cp
	u = cq
a:
	e7 = m.G1
	if e7 == 0 {
		goto S
	}
	cz = z
	cA = w
	cB = P
T:
	cC = r
	bd = s
	cD = cz
	cE = t
	cF = cA
	cG = u
	cH = cB
	cI = F
	cJ = O
U:
	e8 = m.G1
	if e8 == 0 {
		goto V
	}
	bi = d
	bj = g
	bk = h
	bl = n
	cP = cC
	bm = cD
	bn = cE
	bo = cG
	cQ = cH
W:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(L == 3) != 0 {
		goto X
	}
	c0 = bm
Y:
	fS = m.G1
	if fS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 60
	c5 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	da = *(*int32)(unsafe.Add(a, uint32(e)+20))
	db = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+32))
	de = *(*int32)(unsafe.Add(a, uint32(e)+36))
	df = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+48))
	di = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = c6
	g = dk
	h = c7
	n = c8
	T = c9
	bx = da
	aK = db
	aL = dc
	by = dd
	K = df
	bz = de
	U = dg
	V = dh
	W = di
	X = dj
	goto q
c:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = aJ
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aI
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 60
	m.StepsLeft = c
	return 0
r:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	L = dr
	goto s
t:
	dt = m.G0
	bA = dt + -64
	m.G0 = bA
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = d + 156
	b = bA
	Z = du
	goto u
v:
	m.StepsLeft = c - 1
	Fn11574(m, Y, Z, h)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aw = d
		ax = g
		ay = h
		az = n
		aA = Y
		aB = aK
		aC = aL
		aD = K
		aE = Z
		aF = U
		aG = V
		aH = W
		aI = X
		aJ = 0
		goto c
	}
	goto w
x:
	if n == 0 {
		goto aa
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(d+172)))
	bD = dy - bC
	if g == 0 {
		aM = bD
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = bD
	aa = dz - bC
f:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if bF == 0 {
		ab = aa
		aN = N
		aO = K
		aP = 1
		goto g
	}
	bG = 4
	dG = *(*int32)(unsafe.Add(a, uint32(h+bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(dG+bF<<2-bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	dH = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	bJ = bI + dH
	if uint32(N) < uint32(bJ) {
		goto ab
	}
	bK = N
ac:
	ab = aa
	aN = bK
	aO = bI
	aP = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN - ab
	if T != 0 {
		goto ad
	}
	ac = 50
ae:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+477))))
	bL = base.B2i32(ad == 1)
	if bL == 0 {
		goto af
	}
	aQ = ac | 4
	aR = bL
h:
	ae = aP
	aS = aQ
	aT = ad
	aU = aO
	aV = aR
	goto y
e:
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	if dC == 0 {
		goto ag
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+8)))
	N = aM
	aa = dF
	goto f
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(d+172)))
	dB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = dA - bE
	aa = dB - bE
	goto f
aa:
	if g != 0 {
		goto ah
	}
	aM = 0
	goto e
ag:
	ab = 0
	aN = aM
	aO = K
	aP = 1
	goto g
ab:
	bK = bJ
	goto ac
ad:
	ac = 114
	goto ae
af:
	bM = base.B2i32(ad != 255)
	if ad != 255 {
		aQ = ac
		aR = bM
		goto h
	}
	aQ = ac | 8
	aR = bM
	goto h
z:
	if ae != 0 {
		cC = ae
		bd = aS
		cD = aT
		cE = aU
		cF = aV
		cG = U
		cH = V
		cI = W
		cJ = X
		goto U
	}
	bN = h + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = 0
	bP = bO
	bQ = dJ
	bR = bO
	F = d + 28
	O = bN
	goto A
C:
	bV = *(*int32)(unsafe.Add(a, uint32(z+j)))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	k = bV
	p = bW
	o = bW - 48
	goto D
E:
	switch o {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		ao = k
		ap = p
		aq = o
		ar = j
		goto d
	case 3:
		a5 = k
		a6 = p
		a7 = o
		a8 = j
		goto K
	case 38:
		ba = k
		co = p
		cp = o
		cq = j
		goto P
	case 39, 40:
		goto ak
	default:
	}
	switch p - 142 {
	case 0:
		goto al
	default:
		ao = k
		ap = p
		aq = o
		ar = j
		goto d
	case 2, 9:
	}
ak:
	dU = *(*int32)(unsafe.Add(a, uint32(F)))
	b6 = dU + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = b6
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	f2 = *(*int64)(unsafe.Add(a, uint32(k+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f2
	ai = dV
	aj = b + 32
	ak = b6
	goto F
aj:
	r = k
	s = i & 65473
	t = p
	w = o
	u = j
	goto a
i:
	A = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if A == 0 {
		R = A
		S = Q
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if dO != 1 {
		R = A
		S = Q
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	if dP&8 != 0 {
		R = A
		S = Q
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(A+20)))
	G = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if G == 0 {
		R = G
		S = Q
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if B != 86 {
		goto am
	}
	b2 = 2
	ag = G + b2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dS&b2 == 0 {
		goto an
	}
	if q&2 == 0 {
		ah = q
		goto j
	}
	ah = q&-13 | 8
j:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dT&32 == 0 {
		b3 = ag
		b4 = ah
		b5 = B
		goto k
	}
	r = ag
	s = ah
	t = B
	w = o
	u = j
	goto a
ao:
	bZ = i & -17
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if dN&4 != 0 {
		goto ap
	}
	b0 = bZ
aq:
	Q = bZ
	q = b0
	goto i
al:
	aW = k + 2
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	dM = aX&65485 | 18
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(dM)
	bX = i & -3
	if aX&16 != 0 {
		goto ar
	}
	bY = bX
as:
	r = aX
	s = bY
	t = bX
	w = aW
	u = j
	goto a
ai:
	if T != 0 {
		goto ao
	}
	Q = p
	q = i & 65519
	goto i
ar:
	bY = i
	goto as
ap:
	b0 = i
	goto aq
k:
	r = b3
	s = b4 & 65503
	t = b5
	w = o
	u = j
	goto a
b:
	b3 = R
	b4 = q & 65521
	b5 = S
	goto k
am:
	if B != 142 {
		R = G
		S = B
		goto b
	}
	b1 = 2
	af = G + b1
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	aY = dR&65485 | 18
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(aY)
	if q&b1 == 0 {
		r = af
		s = q
		t = B
		w = aY
		u = j
		goto a
	}
	r = af
	s = q&-13 | 8
	t = B
	w = aY
	u = j
	goto a
an:
	ah = q & 65521
	goto j
G:
	al = 0
	dX = m.G1
	if dX == 2 {
		goto at
	}
	am = ai
	aZ = ak
	a0 = al
	a1 = aj
	a2 = k
	b7 = al
au:
	d8 = m.G1
	if d8 == 2 {
		goto av
	}
	b8 = al
aw:
	ef = m.G1
	if ef == 0 {
		goto ax
	}
	C = b7
	ca = al
ay:
	eg = m.G1
	if eg == 0 {
		goto az
	}
aA:
	ei = m.G1
	cd = 0
	if base.B2i32(ei == cd)|base.B2i32(b8 == cd) != 0 {
		goto aB
	}
	ce = C
aC:
	D = ce
aD:
	el = m.G1
	if el == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cg = 1
	ew = m.G1
	if ew == cg {
		aw = d
		ax = g
		ay = h
		az = n
		aA = k
		aB = i
		aC = z
		aD = ai
		aE = aj
		aF = ak
		aG = P
		aH = F
		aI = O
		aJ = cg
		goto c
	}
	a4 = cf
	goto H
at:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	am = d2
	aZ = d7
	a0 = d3
	a1 = d4
	a2 = d5
	b7 = d6
	goto au
aF:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(I))) = am
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = C
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 24
	cf = 0
	goto l
av:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b8 = ee
	goto aw
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	C = b9
	ca = base.B2i32(b9 == 0)
	goto ay
az:
	if ca != 0 {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(C+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cb = eh - a3
	cc = C + a3
	an = (-12 - cc) & 3
	if uint32(cb) < uint32(an) {
		goto m
	}
	if !(uint32(cb-an) < 20) {
		*(*int32)(unsafe.Add(a, uint32(C+8))) = an + a3 + 20
		D = an + (cc + 12)
		goto aD
	}
m:
	goto aA
aB:
	m.StepsLeft = c - 1
	ej = Fn11465(m, am, 20, 4)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aF
	}
	ce = ej
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(a0)
	em = 51
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(em)
	f3 = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = f3
	cf = D
	goto l
I:
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(ch+z))) = a4
	ci = ch
	goto J
L:
	r = a5
	s = i & 65473
	t = a6
	w = a7
	u = a8
	goto a
M:
	cj = 0
	eA = m.G1
	if eA == 2 {
		goto aG
	}
	ck = cj
aH:
	eH = m.G1
	if eH == 2 {
		goto aI
	}
	cl = cj
aJ:
	eO = m.G1
	if eO == 0 {
		goto aK
	}
	a9 = ck
aL:
	eQ = m.G1
	cm = 0
	if base.B2i32(eQ == cm)|base.B2i32(cl == cm) != 0 {
		goto aM
	}
aN:
	eT = m.G1
	if eT == 0 {
		goto aO
	}
aP:
	e4 = m.G1
	if e4 == 1 {
		aw = d
		ax = g
		ay = h
		az = n
		aA = ao
		aB = i
		aC = z
		aD = ap
		aE = aq
		aF = ar
		aG = P
		aH = F
		aI = O
		aJ = 2
		goto c
	}
	goto N
aG:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	ck = eG
	goto aH
aQ:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cn = 4
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + cn
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = a9
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + cn
	goto aP
aI:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	cl = eN
	goto aJ
aK:
	eP = m.G0
	J = eP - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 5241
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 16870540
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 16909505
	*(*int32)(unsafe.Add(a, uint32(J))) = 16983646
	a9 = J
	goto aL
aM:
	m.StepsLeft = c - 1
	eR = Fn12531(m, 20085344, 17012581, a9)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto aQ
	}
	goto aN
aO:
	m.StepsLeft = c - 1
	Fn12384(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ba+2))))
	if as&16 != 0 {
		goto aR
	}
	bb = i & -17
aS:
	if as&2 != 0 {
		goto aT
	}
	bc = bb & -15
aU:
	cr = bc & -33
	if as&32 != 0 {
		goto aV
	}
	cs = cr
aW:
	ct = as
	cu = cs
	cv = cr
	goto R
aR:
	bb = i
	goto aS
aT:
	bc = bb
	goto aU
aV:
	cs = bc
	goto aW
S:
	cw = z + 4
	at = P + 1
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = base.B2i32(uint32(at) < uint32(cx))
	if uint32(at) < uint32(cx) {
		bS = r
		i = s
		z = cw
		bT = t
		bU = cy
		j = u
		P = at
		goto B
	}
	cz = cw
	cA = cy
	cB = at
	goto T
V:
	cK = d + 28
	e9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	be = 0
	if g != 0 {
		goto aX
	}
	cN = be
	bf = be
aY:
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	if n != 0 {
		goto aZ
	}
	bg = 0
	bh = be
a0:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(h)))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f6
	bi = b + 8
	bj = b + 16
	bk = b + 24
	bl = bd & 65535
	cP = bg
	bm = bh
	bn = fc
	bo = cL
	cQ = bf
	goto W
aX:
	fa = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	fb = *(*int32)(unsafe.Add(a, uint32(d+172)))
	cN = cM - fb
	bf = fa - cM
	goto aY
aZ:
	fd = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(n+4)))
	fe = *(*int32)(unsafe.Add(a, uint32(d+172)))
	bg = fd - cO
	bh = cO - fe
	goto a0
X:
	bp = 0
	fg = m.G1
	if fg == 2 {
		goto a1
	}
	au = bn
	bq = bo
	br = bl
	bs = bk
	bt = bj
	bu = bi
	bv = b
	cR = bp
a2:
	ft = m.G1
	if ft == 2 {
		goto a3
	}
	cS = bp
a4:
	fA = m.G1
	if fA == 0 {
		goto a5
	}
	E = cR
	cU = bp
a6:
	fB = m.G1
	if fB == 0 {
		goto a7
	}
a8:
	fD = m.G1
	cX = 0
	if base.B2i32(fD == cX)|base.B2i32(cS == cX) != 0 {
		goto a9
	}
	cY = E
ba:
	v = cY
bb:
	fG = m.G1
	if fG == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fR = m.G1
	if fR == 1 {
		aw = bi
		ax = bj
		ay = bk
		az = bl
		aA = cP
		aB = bd
		aC = bm
		aD = bn
		aE = cF
		aF = bo
		aG = cQ
		aH = cI
		aI = cJ
		aJ = 3
		goto c
	}
	c0 = cZ
	goto Y
a1:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 32
	fk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	fm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(x)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(x)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(x)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	au = fl
	bq = fs
	br = fm
	bs = fn
	bt = fo
	bu = fp
	bv = fq
	cR = fr
	goto a2
bd:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = E
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 32
	cZ = 0
	goto n
a3:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cS = fz
	goto a4
a5:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	E = cT
	cU = base.B2i32(cT == 0)
	goto a6
a7:
	if cU != 0 {
		goto o
	}
	fC = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(E+8)))
	cV = fC - bw
	cW = E + bw
	av = (-12 - cW) & 3
	if uint32(cV) < uint32(av) {
		goto o
	}
	if !(uint32(cV-av) < 40) {
		*(*int32)(unsafe.Add(a, uint32(E+8))) = av + bw + 40
		v = av + (cW + 12)
		goto bb
	}
o:
	goto a8
a9:
	m.StepsLeft = c - 1
	fE = Fn11465(m, au, 40, 4)
	a = m.M
	c = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bd
	}
	cY = fE
	goto ba
bc:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bq
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(br)
	fH = 86
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(fH)
	f8 = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gb
	cZ = v
	goto n
Z:
	m.G0 = b - -64
	m.StepsLeft = c
	return c0
}
func Fn12446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, du, dv, dw, dx, dy, g, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, v, I, bC, bD, bE, bF, bG, bH, bI, bJ, aB, bK int32
	var bL, dM, dN, dO, dP, dQ, dR, dS, bM, dT, bN, bO, bP, c, dU, bQ int32
	var bR, aa, ab, aC, dV, bS, aD, bT, bU, bV, bW, ac, bX, bY, bZ, b0 int32
	var b1, b2, aE, b3, ad, h, ae, d, Q, r, l, s, af, w, dW, b4 int32
	var dX, e, aF, dY, aG, b5, dZ, b6, b7, b8, d0, aH, aI, b9, R, ca int32
	var S, cb, cc, T, cd, x, aJ, ce, aK, cf, cg, ch, aL, aM, ci, aN int32
	var cj, ag, ck, t, aO, cl, p, ah, d1, d2, cm, d3, d4, d5, cn, co int32
	var d6, ai, y, cp, aP, d7, aQ, f, n, k, J, d8, cq, d9, ea, cr int32
	var aj, eb, ak, al, z, ec, cs, am, ed, ee, ef, eg, eh, K, ei, ej int32
	var ek, el, em, en, U, aR, aS, ct, cu, an, eo, ep, eq, er, es, et int32
	var eu, ao, ev, ew, cv, ap, V, ex, W, ey, cw, cx, ez, eA, aT, eB int32
	var aq, cy, eC, eD, ar, as, eE, eF, cz, eG, cA, at, cB, cC, eH, cD int32
	var aU, aV, eI, eJ, au, eK, eL, eM, cE, cF, eN, aW, aX, aY, aZ, eO int32
	var eP, eQ, eR, eS, eT, L, eU, eV, eW, cG, eX, A, eY, cH, eZ, cI int32
	var cJ, cK, X, e0, N, e1, a0, cL, cM, a1, cN, a2, e2, a3, cO, cP int32
	var a4, e3, cQ, cR, e4, q, av, e5, a5, e6, a6, a7, e7, cS, cT, a8 int32
	var e8, a9, cU, cV, cW, cX, ba, cY, e9, cZ, fa, c0, bb, c1, fb, fc int32
	var c2, bc, bd, fd, be, fe, bf, ff, bg, fg, bh, O, c3, c4, c5, c6 int32
	var bi, c7, c8, c9, bj, da, db, fh, Y, bk, aw, bl, dc, ax, fi, dd int32
	var de, df, dg, dh, di, bm, dj, dk, Z, ay, bn, dl, fj, fk, P, bo int32
	var dm, bp, dn, fl, bq, br, bs, bt, bu, bv, bw, bx, fm, do, dp, dq int32
	var B, C, D, E, F, G, u, H, fn, by, bz, dr, fo, az, aA, fp int32
	var ds, bA, bB, fq, dt, o, fr, fs, ft, fu, fv, fw, fx, i, fy, fz int32
	var fA int32
	j = 0
	du = m.G1
	if du == 2 {
		goto v
	}
	v = l0
	I = l1
	bC = j
	bD = j
	bE = j
	bF = j
	bG = j
	bH = j
	bI = j
	bJ = j
	aB = j
	bK = j
	bL = j
w:
	dM = m.G1
	if dM == 2 {
		goto x
	}
	bM = j
y:
	dT = m.G1
	if dT == 0 {
		goto z
	}
	bP = bD
	c = bE
A:
	dU = m.G1
	if dU == 0 {
		goto B
	}
	ab = bP
	aC = bG
C:
	dV = m.G1
	if dV == 0 {
		goto D
	}
	bX = bC
	bY = ab
	bZ = bF
	b0 = aC
	b1 = bH
	b2 = bI
	aE = bJ
	b3 = bK
E:
	ad = v
	h = bX
	ae = bY
	d = bZ
	Q = b0
	r = b1
	l = b2
	s = aB
	af = b3
	w = bL
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto F
	}
	e = ad
	aF = ae
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	p = aF
	ah = Q
I:
	d1 = m.G1
	if d1 == 0 {
		goto J
	}
	aQ = e
	f = h
	n = ah
	k = s
	J = w
K:
	d8 = m.G1
	if d8 == 0 {
		goto L
	}
	al = aQ
	z = J
M:
	ec = m.G1
	cs = 0
	if base.B2i32(ec == cs)|base.B2i32(bM == cs) != 0 {
		goto N
	}
	A = al
O:
	eY = m.G1
	if eY == 0 {
		goto P
	}
	cJ = A
Q:
	cK = cJ
	X = z
R:
	e0 = m.G1
	if e0 == 0 {
		goto S
	}
	cP = cK
	a4 = X
T:
	e3 = m.G1
	if e3 == 0 {
		goto U
	}
	q = cP
	av = a4
V:
	e5 = m.G1
	if e5 == 0 {
		goto W
	}
	cV = q
	cW = f
	cX = n
	ba = k
	cY = av
X:
	e9 = m.G1
	if e9 == 0 {
		goto Y
	}
	bs = cV
	bt = cW
	bu = d
	bv = cX
	bw = ba
	bx = cY
k:
	fm = m.G1
	if fm == 0 {
		goto Z
	}
	dp = bu
	dq = r
aa:
	B = bs
	C = bt
	D = dp
	E = bv
	F = dq
	G = l
	u = bw
	H = bx
c:
	fn = m.G1
	if fn == 0 {
		goto ab
	}
	az = B
	aA = u
h:
	fp = m.G1
	if fp != 0 {
		goto ac
	}
	ds = 20306292
ad:
	bA = az
	bB = ds
l:
	fq = m.G1
	if fq == 0 {
		goto ae
	}
	dt = bA
af:
	o = dt
a:
	fr = m.G1
	if fr == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 52
	dy = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+44))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = dz
	I = dL
	bC = dA
	bD = dB
	bE = dC
	bF = dD
	bG = dE
	bH = dF
	bI = dG
	bJ = dH
	aB = dI
	bK = dJ
	bL = dK
	goto w
ah:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = z
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 52
	m.StepsLeft = b
	return 0
x:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bM = dS
	goto y
z:
	bN = m.G0
	bO = bN - 8208
	m.G0 = bO
	bP = bN
	c = bO
	goto A
B:
	if v == 0 {
		goto ai
	}
	bQ = 4097
	m.StepsLeft = b - 1
	bR = Fn12558(m, v, 0, bQ)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto aj
	}
	aa = bQ
ak:
	if aa == 0 {
		goto al
	}
	ab = aa
	aC = base.B2i32(4096 <= uint32(aa))
	goto C
ai:
	*(*int32)(unsafe.Add(a, _consts[100])) = 28
	o = 0
	goto a
aj:
	aa = bR - v
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[100])) = 44
	o = 0
	goto a
D:
	if aC != 0 {
		az = v
		aA = aB
		goto h
	}
	bS = 4096 - ab
	aD = ab + 1
	bT = 0
	bU = base.B2i32(aD == bT)
	if bU == bT {
		goto am
	}
	bW = bU
an:
	ac = 0
	bX = bS
	bY = aD
	bZ = ac
	b0 = bW
	b1 = ac
	b2 = ac
	aE = c - 1
	b3 = ac
	goto E
am:
	bV = bS + (c + 4096)
	base.MemoryCopy(m, bV, v, aD)
	bW = bV
	goto an
F:
	b4 = h + (c + 4096)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	e = b4
	aF = base.B2i32(dX != 47)
	goto G
H:
	if aF == 0 {
		goto ao
	}
	if e&3 == 0 {
		x = e
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b9 == 0 {
		goto ap
	}
	if b9 != 47 {
		goto aq
	}
	aO = e
m:
	cl = aO - e
	p = cl
	ah = base.B2i32(r|cl == 0)
	goto I
ao:
	aG = 1
	b5 = h + aG
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b5+(c+4096)))))
	b6 = 47
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b6)
	if dZ != b6 {
		aH = e
		aI = aG
		goto n
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	b8 = base.B2i32(b7 == 47)
	if b7 == 47 {
		aH = b8
		aI = aG
		goto n
	}
	d0 = 47
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(d0)
	aH = b8
	aI = 2
n:
	B = aH
	C = b5
	D = aI
	E = Q
	F = 0
	G = 0
	u = s
	H = w
	goto c
b:
	aO = t
	goto m
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	ce = -2139062144
	if (16843008-aJ|aJ)&ce != ce {
		aN = x
		goto o
	}
	aK = x
	cf = aJ
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = cf ^ 791621423
	ch = -2139062144
	if (16843008-cg|cg)&ch != ch {
		aN = aK
		goto o
	}
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	ci = -2139062144
	if (16843008-aM|aM)&ci == ci {
		aK = aL
		cf = aM
		goto ar
	}
	aN = aL
o:
	cj = aN - 1
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = cj + 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ck == 0 {
		t = ag
		goto b
	}
	if ck != 47 {
		cj = ag
		goto as
	}
	t = ag
	goto b
aq:
	R = e + 1
	if R&3 == 0 {
		goto at
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ca == 0 {
		t = R
		goto b
	}
	if ca == 47 {
		t = R
		goto b
	}
	S = e + 2
	if S&3 == 0 {
		goto au
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cb == 0 {
		t = S
		goto b
	}
	if cb == 47 {
		t = S
		goto b
	}
	cc = 3
	T = e + cc
	if T&cc == 0 {
		goto av
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cd == 0 {
		t = T
		goto b
	}
	if cd == 47 {
		t = T
		goto b
	}
	x = e + 4
	goto d
ap:
	aO = e
	goto m
at:
	x = R
	goto d
au:
	x = S
	goto d
av:
	x = T
	goto d
J:
	if ah != 0 {
		cV = e
		cW = h
		cX = ah
		ba = s
		cY = w
		goto X
	}
	d2 = base.B2i32(p != 1)
	if p != 1 {
		goto aw
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	d3 = base.B2i32(cm != 46)
	if cm == 46 {
		B = d3
		C = h + 1
		D = d
		E = d2
		F = r
		G = l
		u = s
		H = w
		goto c
	}
aw:
	if d == 0 {
		ai = h
		y = p
		goto p
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+d-1))))
	if d4 == 47 {
		ai = h
		y = p
		goto p
	}
	d5 = base.B2i32(h == 0)
	if h == 0 {
		az = d5
		aA = s
		goto h
	}
	cn = 1
	co = h - cn
	d6 = 47
	*(*uint8)(unsafe.Add(a, uint32(co+(c+4096)))) = uint8(d6)
	ai = co
	y = p + cn
p:
	cp = 20306292
	aP = y + d
	if 4095 < uint32(aP) {
		bA = y
		bB = cp
		goto l
	}
	if y != 0 {
		goto ax
	}
ay:
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aP))) = uint8(d7)
	aQ = base.B2i32(p != 2)
	f = y + ai
	n = aP
	k = cp
	J = 1
	goto K
ax:
	base.MemoryCopy(m, c+d, c+4096+ai, y)
	goto ay
L:
	if aQ != 0 {
		ak = J
		goto i
	}
	cq = f + (c + 4096)
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(cq-2))))
	if d9 != 46 {
		ak = J
		goto i
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(cq-1))))
	if ea != 46 {
		ak = J
		goto i
	}
	cr = base.B2i32(uint32(l*3) < uint32(d))
	if cr == 0 {
		goto az
	}
	aj = 0
	eb = base.B2i32(r == aj)
	if r == aj {
		cK = eb
		X = aj
		goto R
	}
	ak = aj
i:
	al = c + 4096
	z = ak
	goto M
az:
	B = cr
	C = f
	D = n
	E = n
	F = r
	G = l + 1
	u = k
	H = J
	goto c
N:
	am = 0
	ed = m.G1
	if ed == 2 {
		goto aA
	}
	U = c
	aR = al
	aS = f
	ct = am
	cu = am
	an = am
aB:
	eo = m.G1
	if eo == 2 {
		goto aC
	}
	ao = am
aD:
	ev = m.G1
	if ev == 0 {
		goto aE
	}
	ap = ct
	V = cu
aF:
	ex = m.G1
	if ex == 0 {
		goto aG
	}
	W = ap
aH:
	ey = m.G1
	cw = 0
	if base.B2i32(ey == cw)|base.B2i32(ao == cw) != 0 {
		goto aI
	}
	aT = U
aJ:
	eB = m.G1
	if eB == 0 {
		at = aT
		cB = W
		cC = an
		goto aK
	}
	aq = aT
	cy = W
aL:
	eC = m.G1
	if eC == 0 {
		goto aM
	}
	ar = cy
	as = an
aN:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(ao == 1) != 0 {
		goto aO
	}
	cA = aq
aP:
	at = cA
	cB = ar
	cC = as
aK:
	eH = m.G1
	if eH == 0 {
		goto aQ
	}
	aU = cB
	aV = cC
aR:
	eI = m.G1
	if eI == 0 {
		goto aS
	}
	au = aU
aT:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ao == 2) != 0 {
		goto aU
	}
	cE = au
aV:
	cF = cE
aW:
	eN = m.G1
	if eN == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eX = m.G1
	if eX == 1 {
		goto ah
	}
	A = cG
	goto O
aA:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 24
	eh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(K)))
	ej = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(K)+12))
	el = *(*int32)(unsafe.Add(a, uint32(K)+16))
	em = *(*int32)(unsafe.Add(a, uint32(K)+20))
	en = *(*int32)(unsafe.Add(a, uint32(K)+4))
	U = ei
	aR = en
	aS = ej
	ct = ek
	cu = el
	an = em
	goto aB
j:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aZ
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aW
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aY
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 24
	cG = 0
	goto q
aC:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ao = eu
	goto aD
aE:
	ew = m.G0
	cv = ew - 16
	m.G0 = cv
	ap = 0
	V = cv
	goto aF
aG:
	if ap != 0 {
		aq = U
		cy = ap
		goto aL
	}
	W = V + 12
	goto aH
aI:
	cx = 1
	m.StepsLeft = b - 1
	ez = Fn12404(m, U, W, 20306324, 20306328, cx)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == cx {
		aW = U
		aX = W
		aY = an
		aZ = 0
		goto j
	}
	aT = ez
	goto aJ
aM:
	eD = *(*int32)(unsafe.Add(a, _consts[101]))
	ar = V + 12
	as = eD
	goto aN
aO:
	m.StepsLeft = b - 1
	eF = Fn12431(m, aq, ar, 20306324, as)
	a = m.M
	b = m.StepsLeft
	cz = 1
	eG = m.G1
	if eG == cz {
		aW = aq
		aX = ar
		aY = as
		aZ = cz
		goto j
	}
	cA = eF
	goto aP
aQ:
	cD = -1
	aU = cD
	aV = base.B2i32(at != cD)
	goto aR
aS:
	if aV != 0 {
		eJ = *(*int32)(unsafe.Add(a, _consts[102]))
		au = eJ
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 44
	cF = aU
	goto aW
aU:
	m.StepsLeft = b - 1
	eL = Fn12387(m, at, au, aR, aS)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aW = at
		aX = au
		aY = aV
		aZ = 2
		goto j
	}
	cE = eL
	goto aV
aX:
	m.G0 = V + 16
	cG = cF
	goto q
P:
	if A == f {
		bA = A
		bB = k
		goto l
	}
	if A == 0 {
		goto aY
	}
	if 0 <= A {
		q = A
		av = z
		goto V
	}
	cH = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[100]))
	if eZ != 28 {
		o = cH
		goto a
	}
	if z != 0 {
		cP = cH
		a4 = z
		goto T
	}
	cI = base.B2i32(d == 0)
	if d == 0 {
		bs = cI
		bt = f
		bu = d
		bv = n
		bw = k
		bx = z
		goto k
	}
	cJ = cI
	goto Q
aY:
	*(*int32)(unsafe.Add(a, _consts[100])) = 44
	o = 0
	goto a
S:
	N = d
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(N+aE))))
	if e1 != 47 {
		goto a0
	}
	a1 = 0
	cN = base.B2i32(N != 1)
	if cN == a1 {
		goto a1
	}
	a2 = N - 1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e2 == 47 {
		goto a2
	}
	a3 = a2
a3:
	if N != 2 {
		goto a4
	}
	cO = a3
a5:
	B = a2
	C = f
	D = cO
	E = a3
	F = a1
	G = l
	u = k
	H = X
	goto c
a0:
	a0 = N - 1
	cL = 0
	cM = base.B2i32(a0 == cL)
	if cM == cL {
		N = a0
		goto aZ
	}
	bs = cM
	bt = f
	bu = a0
	bv = n
	bw = k
	bx = X
	goto k
a1:
	B = cN
	C = f
	D = 1
	E = n
	F = a1
	G = l
	u = k
	H = X
	goto c
a2:
	a3 = 2
	goto a3
a4:
	cO = a2
	goto a5
U:
	if p != 0 {
		goto a6
	}
	cQ = d
a7:
	cR = f + (c + 4096)
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	B = cR
	C = f
	D = cQ
	E = n
	F = e4
	G = l
	u = k
	H = a4
	goto c
a6:
	cQ = n
	goto a7
W:
	a5 = af + 1
	if a5 == 40 {
		goto a8
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(q+c+4095))))
	if e6 == 47 {
		goto a9
	}
	cS = n
	cT = f
ba:
	a8 = cT - q
	e8 = base.B2i32(q == 0)
	if q == 0 {
		ad = q
		h = a8
		ae = e8
		Q = cS
		s = k
		af = a5
		w = av
		goto g
	}
	a9 = c + 4096
	cU = a8 + a9
	base.MemoryCopy(m, cU, a9, q)
	ad = q
	h = a8
	ae = a9
	Q = cU
	s = k
	af = a5
	w = av
	goto g
a8:
	*(*int32)(unsafe.Add(a, _consts[100])) = 32
	o = 0
	goto a
a9:
	a6 = f
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = a6 + 1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(c+4096)))))
	if e7 == 47 {
		a6 = a7
		goto bb
	}
	cS = a7
	cT = a7 - 1
	goto ba
Y:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(cZ)
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fa == 47 {
		bp = d
		goto r
	}
	c0 = c + 4096
	bb = *(*int32)(unsafe.Add(a, _consts[103]))
	if c0 == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	fb = Fn12576(m, bb)
	a = m.M
	b = m.StepsLeft
	if 4097 < uint32(fb+1) {
		goto bd
	}
	m.StepsLeft = b - 1
	fc = Fn12571(m, c0, bb)
	a = m.M
	b = m.StepsLeft
	c2 = fc
be:
	bc = c2
s:
	if bc == 0 {
		o = cZ
		goto a
	}
	bd = c + 4096
	if bd&3 == 0 {
		O = bd
		goto e
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))))
	if fd == 0 {
		goto bf
	}
	be = c + 4097
	if be&3 == 0 {
		O = be
		goto e
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))))
	if fe == 0 {
		Y = be
		goto f
	}
	bf = c + 4098
	if bf&3 == 0 {
		O = bf
		goto e
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
	if ff == 0 {
		Y = bf
		goto f
	}
	bg = c + 4099
	if bg&3 == 0 {
		O = bg
		goto e
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	if fg == 0 {
		Y = bg
		goto f
	}
	bh = c + 4100
	if bh&3 != 0 {
		Y = bh
		goto f
	}
	O = bh
e:
	c3 = O - 5
	c4 = O - 4
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = 4
	c6 = c3 + c5
	bi = c4 + c5
	c7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	c8 = -2139062144
	if (16843008-c7|c7)&c8 == c8 {
		c3 = c6
		c4 = bi
		goto bg
	}
	c9 = c6
	bj = bi
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 1
	db = c9 + da
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if fh != 0 {
		c9 = db
		bj = bj + da
		goto bh
	}
	Y = db
f:
	bk = Y - bd
bi:
	if l == 0 {
		goto bj
	}
	aw = bk
	bl = 0
	dc = l
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(aw) {
		goto bl
	}
	df = aw
bm:
	dg = df
	dh = 0
bn:
	di = bl + 2
	if uint32(di) < uint32(d) {
		goto bo
	}
	bm = di
bp:
	dj = dg + dh
	dk = dc - 1
	if dk != 0 {
		aw = dj
		bl = bm
		dc = dk
		goto bk
	}
	Z = dj
	ay = bm
bq:
	bn = d - ay
	if ay == d {
		P = Z
		goto t
	}
	dl = Z + (c + 4096)
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(dl-1))))
	if fj == 47 {
		P = Z
		goto t
	}
	fk = 47
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(fk)
	P = Z + 1
t:
	bo = bn + P
	if uint32(bo-4095) < 4294963200 {
		az = bn
		aA = ba
		goto h
	}
	dm = bn + 1
	if dm != 0 {
		goto br
	}
bs:
	if P == 0 {
		bp = bo
		goto r
	}
	base.MemoryCopy(m, c, c+4096, P)
	bp = bo
r:
	if I != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	fl = Fn12576(m, c)
	a = m.M
	b = m.StepsLeft
	bq = fl + 1
	m.StepsLeft = b - 1
	br = Fn12589(m, bq)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto u
	}
	if bq == 0 {
		goto u
	}
	base.MemoryCopy(m, br, c, bq)
u:
	o = br
	goto a
bc:
	m.StepsLeft = b - 1
	c1 = Fn12573(m, bb)
	a = m.M
	b = m.StepsLeft
	if c1 != 0 {
		c2 = c1
		goto be
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 48
	bc = 0
	goto s
bd:
	*(*int32)(unsafe.Add(a, _consts[100])) = 68
	bc = 0
	goto s
bf:
	bk = 0
	goto bi
bj:
	Z = bk
	ay = 0
	goto bq
bl:
	ax = aw
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c+4095+ax))))
	if fi == 47 {
		dg = ax
		dh = -1
		goto bn
	}
	dd = 1
	de = ax - dd
	if uint32(dd) < uint32(de) {
		ax = de
		goto bu
	}
	df = 1
	goto bm
bo:
	bm = bl + 3
	goto bp
br:
	base.MemoryCopy(m, P+c, ay+c, dm)
	goto bs
bt:
	dn = bp + 1
	if dn != 0 {
		base.MemoryCopy(m, I, c, dn)
		o = I
		goto a
	}
	o = I
	goto a
Z:
	do = 0
	dp = do
	dq = do
	goto aa
ab:
	by = C
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = by + 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(by+(c+4096)))))
	fo = base.B2i32(dr == 47)
	if dr == 47 {
		by = bz
		goto bv
	}
	ad = fo
	h = bz - 1
	ae = bz
	d = D
	Q = E
	r = F
	l = G
	s = u
	w = H
	goto g
ac:
	ds = aA
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 37
	dt = 0
	goto af
ag:
	m.G0 = c + 8208
	m.StepsLeft = b
	return o
}
