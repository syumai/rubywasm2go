package p88

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p78"
	"math"
	"unsafe"
)

func Fn373(m *base.Module, l0 int32, l1 int32) int32 {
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
	bz = base.B2i32(Y == 17199780)
	if Y == 17199780 {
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
	Fn4012(m, ax, 17199780)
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
		Z = 18723716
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
	bD = 18725212
aW:
	Z = bD
	goto b
aU:
	Z = 18723712
	goto b
aT:
	Z = 18723708
	goto b
aV:
	bD = 18723644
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
	aB = 17199780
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
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bK
	c2 = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+328)))
	a6 = c4
	a7 = a5
	goto a3
a4:
	m.StepsLeft = b - 1
	c6 = Fn4467(m, a6, a3, a4, aB)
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
	if aE == 17199780 {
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
	Fn4012(m, aD, 17199780)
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
	Fn4460(m, c, ac)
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
	if aH == 17199780 {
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
	Fn4012(m, B, 17199780)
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
	Fn4460(m, c, D)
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
	Fn4460(m, c, aK)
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
	if aN == 17199780 {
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
	Fn4012(m, ae, 17199780)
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
	Fn365(m, u)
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
	Fn4013(m, R, 16871255)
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
	Fn4013(m, S, 16871255)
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
	Fn4013(m, T, 16871255)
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
	Fn4013(m, aw, 16871255)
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
func Fn480(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, hz, hA, hB, hC, hD, Z, hE, hF, hG, hH, hI, hJ, aS, eG, eH int32
	var aa, q, r, hK, hL, hM, hN, hO, hP, hQ, f, hR, hS, cB, aT, c int32
	var hT, eI, eJ, eK, hU, hV, cC, hW, hX, G, p, hY, ao, cD, cE, aU int32
	var hZ, aV, h0, h1, h2, h3, h4, aW, h5, h6, h7, eL, eM, eN, h8, h9 int32
	var ia, ib, ic, id, ie, cF, ig, ih, cG, eO, ii, aX, aY, cH, ij, eP int32
	var ik, il, H, im, cI, in, io, ip, eQ, iq, ir, eR, eS, eT, is, it int32
	var iu, iv, iw, ix, aZ, iy, iz, iA, eU, eV, iB, cJ, iC, cK, a0, iD int32
	var a1, iE, iF, iG, iH, iI, a2, iJ, iK, iL, eW, eX, eY, iM, iN, iO int32
	var iP, iQ, iR, iS, cL, iT, iU, cM, eZ, iV, a3, a4, cN, iW, e0, iX int32
	var iY, I, iZ, cO, i0, i1, i2, e1, i3, i4, e2, e3, e4, i5, i6, i7 int32
	var i8, i9, ja, a5, jb, jc, jd, e5, je, cP, jf, cQ, a6, jg, a7, jh int32
	var ji, jj, jk, jl, a8, jm, jn, jo, e6, e7, e8, jp, jq, jr, js, jt int32
	var ju, jv, cR, jw, jx, cS, e9, jy, a9, ba, cT, jz, fa, jA, jB, J int32
	var jC, cU, jD, jE, jF, fb, jG, jH, fc, fd, fe, jI, jJ, jK, jL, jM int32
	var jN, bb, jO, jP, jQ, ff, jR, cV, jS, fg, fh, jT, bc, ap, jU, bd int32
	var jV, jW, jX, jY, jZ, be, j0, j1, j2, fi, fj, fk, j3, j4, j5, j6 int32
	var j7, j8, j9, cW, ka, kb, cX, fl, kc, bf, bg, cY, kd, fm, ke, kf int32
	var K, kg, cZ, kh, ki, kj, fn, kk, kl, fo, fp, fq, km, kn, ko, kp int32
	var kq, kr, bh, ks, kt, ku, fr, kv, c0, kw, u, c1, kx, fs, aq, d int32
	var e, ky, kz, kA, ft, c2, c3, c4, bi, kB, bj, kC, kD, kE, kF, kG int32
	var bk, kH, kI, kJ, kK, bl, c5, fu, fv, kL, kM, kN, kO, kP, kQ, kR int32
	var fw, kS, kT, kU, c6, c7, kV, fx, kW, kX, fy, kY, kZ, k0, k1, k2 int32
	var k3, k4, bm, k5, k6, k7, fz, k8, ar, k9, fA, la, lb, fB, lc, ld int32
	var A, L, le, fC, lf, lg, lh, c8, li, fD, fE, c9, fF, da, lj, bn int32
	var lk, ll, lm, ln, lo, bo, lp, lq, lr, fG, fH, fI, ls, lt, lu, lv int32
	var lw, lx, ly, db, lz, lA, dc, fJ, lB, bp, bq, dd, lC, fK, lD, lE int32
	var N, lF, de, lG, lH, lI, fL, lJ, lK, fM, fN, fO, lL, lM, lN, lO int32
	var lP, lQ, br, lR, lS, lT, fP, lU, df, lV, dg, dh, s, lW, lX, fQ int32
	var di, fR, lY, lZ, l1, bs, bt, l2, fS, l3, l4, l5, l6, l7, dj, l8 int32
	var l9, ma, bu, bv, fT, mb, mc, md, me, mf, mg, mh, fU, mi, mj, fV int32
	var as, mk, fW, ml, mm, dk, mn, mo, mp, mq, fX, mr, ms, fY, dl, mt int32
	var mu, mv, mw, mx, my, dm, mz, mA, mB, fZ, mC, bw, mD, bx, mE, mF int32
	var f0, dn, f1, mG, mH, mI, by, at, mJ, do, mK, mL, mM, mN, mO, au int32
	var mP, mQ, mR, mS, mT, v, av, O, f2, ae, mU, mV, mW, mX, mY, mZ int32
	var m0, aw, m1, ax, m2, m3, dp, dq, m4, f3, m5, m6, af, m7, f4, m8 int32
	var P, ay, m9, na, nb, f5, nc, nd, f6, ne, dr, nf, ng, bz, nh, ni int32
	var nj, f7, f8, nk, az, bA, bB, nl, nm, nn, bC, bD, bE, bF, no, np int32
	var nq, nr, ns, nt, aA, nu, nv, nw, bG, nx, ds, ny, bH, bI, nz, dt int32
	var nA, nB, nC, nD, nE, du, nF, nG, nH, bJ, f9, ga, nI, nJ, nK, nL int32
	var nM, nN, nO, bK, nP, nQ, dv, Q, bL, nR, gb, nS, nT, ag, nU, nV int32
	var bM, nW, nX, bN, bO, nY, gc, nZ, n0, aB, ah, n1, n2, bP, n3, n4 int32
	var n5, dw, dx, n6, dy, dz, dA, dB, n7, n8, n9, oa, ob, oc, dC, od int32
	var oe, of, gd, og, dD, oh, dE, ge, gf, ai, oi, oj, aC, gg, ok, bQ int32
	var ol, om, on, oo, op, bR, oq, or, os, gh, gi, gj, ot, ou, ov, ow int32
	var ox, oy, oz, dF, oA, oB, dG, gk, oC, bS, bT, dH, oD, gl, oE, oF int32
	var R, oG, dI, oH, oI, oJ, gm, oK, oL, gn, gp, gq, oM, oN, oO, oP int32
	var oQ, oR, bU, oS, oT, oU, gr, oV, dJ, oW, dK, oX, bV, oY, oZ, o0 int32
	var o1, o2, bW, o3, o4, o5, gs, gt, gu, o6, o7, o8, o9, pa, pb, pc int32
	var dL, pd, pe, dM, gv, pf, bX, bY, dN, pg, gw, ph, pi, S, pj, dO int32
	var pk, pl, pm, gx, pn, po, gy, gz, gA, pp, pq, pr, ps, pt, pu, bZ int32
	var pv, pw, px, gB, py, dP, pz, dQ, dR, w, pA, pB, gC, dS, gD, pC int32
	var pD, pE, b0, b1, pF, gE, pG, pH, pI, pJ, pK, dT, pL, pM, pN, b2 int32
	var b3, gF, pO, pP, pQ, pR, pS, pT, pU, gG, pV, pW, gH, aD, pX, gI int32
	var pY, pZ, dU, p0, p1, p2, p3, gJ, p4, p5, gK, dV, p6, p7, p8, p9 int32
	var qa, qb, dW, qc, qd, qe, gL, qf, b4, qg, b5, qh, qi, gM, dX, gN int32
	var qj, qk, ql, b6, aE, qm, dY, qn, qo, qp, qq, qr, aF, qs, qt, qu int32
	var qv, qw, x, aG, T, gO, aj, qx, qy, qz, qA, qB, qC, qD, aH, qE int32
	var aI, qF, qG, dZ, d0, qH, gP, qI, qJ, ak, qK, gQ, qL, U, aJ, qM int32
	var qN, qO, gR, qP, qQ, gS, qR, d1, qS, qT, b7, qU, qV, qW, gT, gU int32
	var qX, aK, b8, b9, qY, qZ, q0, ca, cb, cc, cd, q1, q2, q3, q4, q5 int32
	var q6, aL, q7, q8, q9, ce, ra, d2, rb, cf, cg, rc, d3, rd, re, rf int32
	var rg, rh, d4, ri, rj, rk, ch, gV, gW, rl, rm, rn, ro, rp, rq, rr int32
	var ci, rs, rt, d5, V, cj, ru, gX, rv, rw, al, rx, ry, ck, rz, rA int32
	var cl, cm, rB, gY, rC, rD, aM, am, rE, rF, cn, rG, rH, rI, d6, d7 int32
	var rJ, d8, d9, ea, eb, rK, rL, rM, rN, rO, rP, ec, rQ, rR, rS, gZ int32
	var rT, ed, rU, ee, g0, g1, aN, rV, rW, aO, g2, rX, co, rY, rZ, r0 int32
	var r1, r2, cp, r3, r4, r5, g3, g4, g5, r6, r7, r8, r9, sa, sb, sc int32
	var ef, sd, se, eg, g6, sf, cq, cr, eh, sg, g7, sh, si, W, sj, ei int32
	var sk, sl, sm, g8, sn, so, g9, ha, hb, sp, sq, sr, ss, st, su, cs int32
	var sv, sw, sx, hc, sy, ej, sz, ek, sA, ct, sB, sC, sD, sE, sF, cu int32
	var sG, sH, sI, hd, he, hf, sJ, sK, sL, sM, sN, sO, sP, el, sQ, sR int32
	var em, hg, sS, cv, cw, en, sT, hh, sU, sV, X, sW, eo, sX, sY, sZ int32
	var hi, s0, s1, hj, hk, hl, s2, s3, s4, s5, s6, s7, cx, s8, s9, ta int32
	var hm, tb, hn, y, B, C, D, E, tc, ho, ep, eq, er, es, td, te int32
	var cy, tf, tg, th, hp, hq, hr, hs, ht, ti, tj, et, eu, tk, tl, tm int32
	var g, h, i, j, k, l, n, tn, to, tp, tq, tr, ts, ab, tt, tu int32
	var tv int32
	var tw, ev, Y, hu, tx, hv, aP, ty, ew, cz, tz, ex, cA, tA, ey, hw float64
	var hx, an, tB, ez, ac, aQ, aR, tC, eA, t, tD, eB, tE, eC, z, tF float64
	var eD, tG, eE, F, eF, hy, o float64
	_, _, _ = lh, na, qN
	ad = 0
	hz = m.G1
	if hz == 2 {
		goto Z
	}
	aS = l0
	eG = ad
	eH = ad
	aa = ad
	q = ad
	r = ad
	ev = float64(0)
aa:
	hK = m.G1
	if hK == 2 {
		goto ab
	}
	f = ad
ac:
	hR = m.G1
	if hR == 0 {
		goto ad
	}
	aT = eG
	c = eH
ae:
	hT = m.G1
	eI = 0
	if base.B2i32(hT == eI)|base.B2i32(f == eI) != 0 {
		goto af
	}
ag:
	hV = m.G1
	if hV == 0 {
		goto ah
	}
	G = aS
	p = aT
	Y = ev
ai:
	hY = m.G1
	if hY == 0 {
		goto aj
	}
	cE = G
	aU = aa
	aP = Y
ak:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(f == 1) != 0 {
		goto al
	}
	cJ = cE
am:
	iC = m.G1
	if iC == 0 {
		y = cJ
		B = p
		C = aU
		D = q
		E = r
		F = aP
		goto b
	}
	cK = cJ
	a0 = aU
	cz = aP
an:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(f == 2) != 0 {
		goto ao
	}
	cP = cK
ap:
	jf = m.G1
	if jf == 0 {
		y = cP
		B = p
		C = a0
		D = q
		E = r
		F = cz
		goto b
	}
	cQ = cP
	a6 = a0
	cA = cz
aq:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(f == 3) != 0 {
		goto ar
	}
	cV = cQ
as:
	jS = m.G1
	if jS == 0 {
		y = cV
		B = p
		C = a6
		D = q
		E = r
		F = cA
		goto b
	}
	fg = cV
	fh = a6
	hw = cA
at:
	jT = m.G1
	if jT != 0 {
		goto au
	}
	hx = float64(0)
av:
	bc = fg
	ap = fh
	an = hx
t:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(f == 4) != 0 {
		goto aw
	}
	c0 = bc
ax:
	kw = m.G1
	if kw == 0 {
		y = c0
		B = p
		C = ap
		D = q
		E = r
		F = an
		goto b
	}
	u = c0
	c1 = ap
	ac = an
u:
	kx = m.G1
	if kx == 0 {
		goto ay
	}
	aq = c1
	d = q
	e = r
az:
	ky = m.G1
	if ky == 0 {
		goto aA
	}
	c4 = p
	bi = aq
aB:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(f == 5) != 0 {
		goto aC
	}
	ar = c4
aD:
	k9 = m.G1
	if k9 == 0 {
		goto aE
	}
	A = ar
	L = bi
aF:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(f == 6) != 0 {
		goto aG
	}
aH:
	lg = m.G1
	if lg == 0 {
		goto aI
	}
	da = u
	aR = ac
aJ:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(f == 7) != 0 {
		goto aK
	}
	df = da
aL:
	lV = m.G1
	if lV == 0 {
		y = df
		B = A
		C = L
		D = d
		E = e
		F = aR
		goto b
	}
	dg = df
	dh = A
	s = L
	t = aR
v:
	lW = m.G1
	if lW == 0 {
		goto aM
	}
	bs = dg
	bt = dh
aN:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(f == 8) != 0 {
		goto aO
	}
	bw = bs
aP:
	mD = m.G1
	if mD != 0 {
		goto aQ
	}
	bx = base.B2i32(bw != 2)
aR:
	mE = m.G1
	if mE == 0 {
		goto aS
	}
	by = bw
	at = bx
aT:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(f == 9) != 0 {
		goto aU
	}
	ds = by
aV:
	ny = m.G1
	if ny == 0 {
		gf = ds
		ai = at
		goto aW
	}
	bH = ds
	bI = at
aX:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(f == 10) != 0 {
		goto aY
	}
	dD = bH
aZ:
	oh = m.G1
	if oh == 0 {
		goto a0
	}
	ge = dD
a1:
	gf = ge
	ai = bI
aW:
	oi = m.G1
	oj = m.G1
	if oj != 0 {
		goto a2
	}
	aC = base.B2i32(0 <= d)
a3:
	if aC != 0 {
		goto a4
	}
	gg = 1
a5:
	if gg != 0 {
		goto a6
	}
	dK = aC
a7:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(f == 12) != 0 {
		goto a8
	}
	dP = dK
a9:
	pz = m.G1
	if pz == 0 {
		y = dP
		B = ai
		C = s
		D = d
		E = e
		F = t
		goto b
	}
	dQ = dP
	dR = ai
	w = s
	z = t
w:
	pA = m.G1
	if pA == 0 {
		goto ba
	}
	b0 = dQ
	b1 = dR
bb:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(f == 13) != 0 {
		goto bc
	}
	b4 = b0
bd:
	qg = m.G1
	if qg != 0 {
		goto be
	}
	b5 = base.B2i32(b4 != 2)
bf:
	qh = m.G1
	if qh == 0 {
		goto bg
	}
	b6 = b4
	aE = b5
bh:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(f == 14) != 0 {
		goto bi
	}
	d2 = b6
bj:
	rb = m.G1
	if rb == 0 {
		g1 = d2
		aN = aE
		goto bk
	}
	cf = d2
	cg = aE
bl:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(f == 15) != 0 {
		goto bm
	}
	ed = cf
bn:
	rU = m.G1
	if rU == 0 {
		goto bo
	}
	g0 = ed
bp:
	g1 = g0
	aN = cg
bk:
	rV = m.G1
	rW = m.G1
	if rW != 0 {
		goto bq
	}
	aO = base.B2i32(0 <= d)
br:
	if aO != 0 {
		goto bs
	}
	g2 = 1
bt:
	if g2 != 0 {
		goto bu
	}
	ek = aO
bv:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(f == 17) != 0 {
		goto bw
	}
	hn = ek
bx:
	y = hn
	B = aN
	C = w
	D = d
	E = e
	F = z
b:
	tc = m.G1
	if tc == 0 {
		goto by
	}
	ho = y
	ep = B
	eq = C
	er = D
	es = E
	eF = F
bz:
	td = m.G1
	if td == 0 {
		goto bA
	}
	cy = ho
bB:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(f == 18) != 0 {
		goto bC
	}
bD:
	th = m.G1
	if th == 0 {
		goto bE
	}
	hp = cy
	hq = ep
	hr = eq
	hs = er
	ht = es
	hy = eF
bF:
	ti = m.G1
	if ti == 0 {
		goto bG
	}
	et = hp
	eu = c
bH:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(f == 19) != 0 {
		goto bI
	}
bJ:
	tm = m.G1
	if tm == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 32
	hD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(Z)))
	hF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	tw = *(*float64)(unsafe.Add(a, uint32(Z)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	hI = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	hJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aS = hE
	eG = hJ
	eH = hF
	aa = hG
	q = hH
	r = hI
	ev = tw
	goto aa
a:
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(to))) = n
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr + 4
	ts = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(ab)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = l
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + 32
	m.StepsLeft = b
	return 0
ab:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	f = hQ
	goto ac
ad:
	hS = m.G0
	cB = hS - 48
	m.G0 = cB
	aT = cB + 40
	c = cB
	goto ae
af:
	eJ = 0
	eK = 1
	m.StepsLeft = b - 1
	Fn514(m, aT, aS, eJ, eK)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == eK {
		g = aS
		h = aT
		i = c
		j = aa
		k = q
		l = r
		o = ev
		n = eJ
		goto a
	}
	goto ag
ah:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cC
	hW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hW
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(cC)+12)))
	G = cC
	p = hX
	Y = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ai
aj:
	switch p {
	case 0:
		bc = G
		ap = aa
		an = Y
		goto t
	case 1:
		fg = G
		fh = aa
		hw = Y
		goto at
	case 2:
		u = G
		c1 = aa
		ac = Y
		goto u
	case 3:
		cK = G
		a0 = aa
		cz = Y
		goto an
	default:
	}
	ao = p - 65533
	switch ao {
	case 0:
		cQ = G
		a6 = ao
		cA = Y
		goto aq
	default:
		u = G
		c1 = ao
		ac = Y
		goto u
	case 2:
	}
	hu = *(*float64)(unsafe.Add(a, _consts[2]))
	cD = base.F64_eq(hu, float64(0))
	if cD != 0 {
		bc = cD
		ap = ao
		an = hu
		goto t
	}
	tx = *(*float64)(unsafe.Add(a, _consts[3]))
	hv = base.F64_mul(tx, math.Float64frombits(uint64(0x8000000000000000)))
	*(*float64)(unsafe.Add(a, _consts[2])) = hv
	cE = cD
	aU = ao
	aP = hv
	goto ak
al:
	aV = 0
	h0 = m.G1
	if h0 == 2 {
		goto bL
	}
	ew = aP
	eL = aV
	eM = aV
	eN = aV
bM:
	h8 = m.G1
	if h8 == 2 {
		goto bN
	}
	cF = aV
bO:
	ig = m.G1
	if ig == 0 {
		goto bP
	}
	aX = eL
	aY = eM
	cH = eN
bQ:
	ij = m.G1
	eP = 0
	if base.B2i32(ij == eP)|base.B2i32(cF == eP) != 0 {
		goto bR
	}
	H = aX
bS:
	im = m.G1
	if im == 0 {
		goto bT
	}
	cI = aY
bU:
	in = m.G1
	if in == 0 {
		goto bV
	}
bW:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(cF == 1) != 0 {
		goto bX
	}
c:
	ir = m.G1
	if ir == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eV = 1
	iB = m.G1
	if iB == eV {
		g = cE
		h = p
		i = c
		j = aU
		k = q
		l = r
		o = aP
		n = eV
		goto a
	}
	cJ = eU
	goto am
bL:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 20
	h4 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(h4)))
	ty = *(*float64)(unsafe.Add(a, uint32(aW)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ew = ty
	eL = h7
	eM = h5
	eN = h6
	goto bM
y:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = eT
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*float64)(unsafe.Add(a, uint32(aZ))) = ew
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = eS
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = cH
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	eU = 0
	goto x
bN:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	cF = ie
	goto bO
bP:
	ih = m.G0
	cG = ih - 16
	m.G0 = cG
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = eO
	ii = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = eO
	aY = ii
	cH = cG
	goto bQ
bR:
	m.StepsLeft = b - 1
	ik = Fn4455(m, aX, aY, 4, 20)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		eR = aX
		eS = aY
		eT = 0
		goto y
	}
	H = ik
	goto bS
bT:
	*(*float64)(unsafe.Add(a, uint32(H+12))) = ew
	cI = base.B2i32(H == 0)
	goto bU
bV:
	if cI != 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if io&8 != 0 {
		goto c
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn8424(m, H)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	iq = m.G1
	if iq == eQ {
		eR = H
		eS = cI
		eT = eQ
		goto y
	}
	goto c
bY:
	m.G0 = cH + 16
	eU = H
	goto x
ao:
	a1 = 0
	iE = m.G1
	if iE == 2 {
		goto bZ
	}
	ex = math.Float64frombits(uint64(0x7ff0000000000000))
	eW = a1
	eX = a1
	eY = a1
b0:
	iM = m.G1
	if iM == 2 {
		goto b1
	}
	cL = a1
b2:
	iT = m.G1
	if iT == 0 {
		goto b3
	}
	a3 = eW
	a4 = eX
	cN = eY
b4:
	iW = m.G1
	e0 = 0
	if base.B2i32(iW == e0)|base.B2i32(cL == e0) != 0 {
		goto b5
	}
	I = a3
b6:
	iZ = m.G1
	if iZ == 0 {
		goto b7
	}
	cO = a4
b8:
	i0 = m.G1
	if i0 == 0 {
		goto b9
	}
ca:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(cL == 1) != 0 {
		goto cb
	}
d:
	i4 = m.G1
	if i4 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	je = m.G1
	if je == 1 {
		g = cK
		h = p
		i = c
		j = a0
		k = q
		l = r
		o = cz
		n = 2
		goto a
	}
	cP = e5
	goto ap
bZ:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 20
	iI = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(iI)))
	tz = *(*float64)(unsafe.Add(a, uint32(a2)))
	iJ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	ex = tz
	eW = iL
	eX = iJ
	eY = iK
	goto b0
A:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = e4
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*float64)(unsafe.Add(a, uint32(a5))) = ex
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = e3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = cN
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 20
	e5 = 0
	goto z
b1:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	cL = iS
	goto b2
b3:
	iU = m.G0
	cM = iU - 16
	m.G0 = cM
	eZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = eZ
	iV = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = eZ
	a4 = iV
	cN = cM
	goto b4
b5:
	m.StepsLeft = b - 1
	iX = Fn4455(m, a3, a4, 4, 20)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		e2 = a3
		e3 = a4
		e4 = 0
		goto A
	}
	I = iX
	goto b6
b7:
	*(*float64)(unsafe.Add(a, uint32(I+12))) = ex
	cO = base.B2i32(I == 0)
	goto b8
b9:
	if cO != 0 {
		goto d
	}
	if I&3 != 0 {
		goto d
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if i1&8 != 0 {
		goto d
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn8424(m, I)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	i3 = m.G1
	if i3 == e1 {
		e2 = I
		e3 = cO
		e4 = e1
		goto A
	}
	goto d
cc:
	m.G0 = cN + 16
	e5 = I
	goto z
ar:
	a7 = 0
	jh = m.G1
	if jh == 2 {
		goto cd
	}
	ey = math.Float64frombits(uint64(0xfff0000000000000))
	e6 = a7
	e7 = a7
	e8 = a7
ce:
	jp = m.G1
	if jp == 2 {
		goto cf
	}
	cR = a7
cg:
	jw = m.G1
	if jw == 0 {
		goto ch
	}
	a9 = e6
	ba = e7
	cT = e8
ci:
	jz = m.G1
	fa = 0
	if base.B2i32(jz == fa)|base.B2i32(cR == fa) != 0 {
		goto cj
	}
	J = a9
ck:
	jC = m.G1
	if jC == 0 {
		goto cl
	}
	cU = ba
cm:
	jD = m.G1
	if jD == 0 {
		goto cn
	}
co:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(cR == 1) != 0 {
		goto cp
	}
e:
	jH = m.G1
	if jH == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	jR = m.G1
	if jR == 1 {
		g = cQ
		h = p
		i = c
		j = a6
		k = q
		l = r
		o = cA
		n = 3
		goto a
	}
	cV = ff
	goto as
cd:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 20
	jl = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(jl)))
	tA = *(*float64)(unsafe.Add(a, uint32(a8)))
	jm = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	jo = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ey = tA
	e6 = jo
	e7 = jm
	e8 = jn
	goto ce
C:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = fe
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*float64)(unsafe.Add(a, uint32(bb))) = ey
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = fd
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = cT
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 20
	ff = 0
	goto B
cf:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	cR = jv
	goto cg
ch:
	jx = m.G0
	cS = jx - 16
	m.G0 = cS
	e9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = e9
	jy = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = e9
	ba = jy
	cT = cS
	goto ci
cj:
	m.StepsLeft = b - 1
	jA = Fn4455(m, a9, ba, 4, 20)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		fc = a9
		fd = ba
		fe = 0
		goto C
	}
	J = jA
	goto ck
cl:
	*(*float64)(unsafe.Add(a, uint32(J+12))) = ey
	cU = base.B2i32(J == 0)
	goto cm
cn:
	if cU != 0 {
		goto e
	}
	if J&3 != 0 {
		goto e
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if jE&8 != 0 {
		goto e
	}
	goto co
cp:
	m.StepsLeft = b - 1
	Fn8424(m, J)
	a = m.M
	b = m.StepsLeft
	fb = 1
	jG = m.G1
	if jG == fb {
		fc = J
		fd = cU
		fe = fb
		goto C
	}
	goto e
cq:
	m.G0 = cT + 16
	ff = J
	goto B
au:
	hx = hw
	goto av
aw:
	bd = 0
	jV = m.G1
	if jV == 2 {
		goto cr
	}
	ez = an
	fi = bd
	fj = bd
	fk = bd
cs:
	j3 = m.G1
	if j3 == 2 {
		goto ct
	}
	cW = bd
cu:
	ka = m.G1
	if ka == 0 {
		goto cv
	}
	bf = fi
	bg = fj
	cY = fk
cw:
	kd = m.G1
	fm = 0
	if base.B2i32(kd == fm)|base.B2i32(cW == fm) != 0 {
		goto cx
	}
	K = bf
cy:
	kg = m.G1
	if kg == 0 {
		goto cz
	}
	cZ = bg
cA:
	kh = m.G1
	if kh == 0 {
		goto cB
	}
cC:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(cW == 1) != 0 {
		goto cD
	}
f:
	kl = m.G1
	if kl == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	kv = m.G1
	if kv == 1 {
		g = bc
		h = p
		i = c
		j = ap
		k = q
		l = r
		o = an
		n = 4
		goto a
	}
	c0 = fr
	goto ax
cr:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 20
	jZ = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(jZ)))
	tB = *(*float64)(unsafe.Add(a, uint32(be)))
	j0 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(be)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ez = tB
	fi = j2
	fj = j0
	fk = j1
	goto cs
E:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = fq
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*float64)(unsafe.Add(a, uint32(bh))) = ez
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = fo
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = fp
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = cY
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 20
	fr = 0
	goto D
ct:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	cW = j9
	goto cu
cv:
	kb = m.G0
	cX = kb - 16
	m.G0 = cX
	fl = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = fl
	kc = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = fl
	bg = kc
	cY = cX
	goto cw
cx:
	m.StepsLeft = b - 1
	ke = Fn4455(m, bf, bg, 4, 20)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		fo = bf
		fp = bg
		fq = 0
		goto E
	}
	K = ke
	goto cy
cz:
	*(*float64)(unsafe.Add(a, uint32(K+12))) = ez
	cZ = base.B2i32(K == 0)
	goto cA
cB:
	if cZ != 0 {
		goto f
	}
	if K&3 != 0 {
		goto f
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if ki&8 != 0 {
		goto f
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn8424(m, K)
	a = m.M
	b = m.StepsLeft
	fn = 1
	kk = m.G1
	if kk == fn {
		fo = K
		fp = cZ
		fq = fn
		goto E
	}
	goto f
cE:
	m.G0 = cY + 16
	fr = K
	goto D
ay:
	fs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aq = fs
	d = base.I32_extend16_s(p)
	e = base.B2i32(35 < fs)
	goto az
aA:
	if e != 0 {
		dg = u
		dh = p
		s = aq
		t = ac
		goto v
	}
	if aq < -35 {
		dQ = u
		dR = p
		w = aq
		z = ac
		goto w
	}
	if p == 3 {
		c2 = p
		c3 = 32
		goto F
	}
	kz = base.B2i32(p == 65533)
	if p == 65533 {
		c2 = kz
		c3 = 32
		goto F
	}
	kA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ft = kA * 9
	c2 = ft
	c3 = ft + 25
F:
	c4 = c2
	bi = c3
	goto aB
aC:
	bj = 0
	kC = m.G1
	if kC == 2 {
		goto cF
	}
	bl = bj
	c5 = bi
	fu = bj
	fv = bj
cG:
	kL = m.G1
	if kL == 2 {
		goto cH
	}
	fw = bj
cI:
	kS = m.G1
	if kS == 0 {
		goto cJ
	}
	c6 = fu
	c7 = fv
cK:
	kV = m.G1
	fx = 0
	if base.B2i32(kV == fx)|base.B2i32(fw == fx) != 0 {
		goto cL
	}
	fy = bl
cM:
	kY = m.G1
	if kY == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	k8 = m.G1
	if k8 == 1 {
		g = u
		h = c4
		i = c
		j = bi
		k = d
		l = e
		o = ac
		n = 5
		goto a
	}
	ar = fz
	goto aD
cF:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 16
	kG = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(bk)))
	kI = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bl = kH
	c5 = kI
	fu = kK
	fv = kJ
	goto cG
cO:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = 0
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = c6
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 16
	fz = 0
	goto G
cH:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	fw = kR
	goto cI
cJ:
	kT = *(*int32)(unsafe.Add(a, _consts[4]))
	kU = *(*int32)(unsafe.Add(a, _consts[5]))
	c6 = kU
	c7 = kT
	goto cK
cL:
	m.StepsLeft = b - 1
	kW = Fn7520(m, c6, bl, c5, c7)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		goto cO
	}
	fy = kW
	goto cM
cN:
	fz = fy
	goto G
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ar
	fA = ar + 16
	la = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if la&32 != 0 {
		goto cP
	}
	fB = fA
cQ:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+12))
	A = fB
	L = ld
	goto aF
cP:
	lb = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = lb
	goto cQ
aG:
	fC = 0
	m.StepsLeft = b - 1
	Fn520(m, u, A, L, fC, fC)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		g = u
		h = A
		i = c
		j = L
		k = d
		l = e
		o = ac
		n = 6
		goto a
	}
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 32
	lh = 18889076
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = c8
	m.StepsLeft = b - 1
	aQ = Fn8406(m, A, c8)
	a = m.M
	b = m.StepsLeft
	li = *(*int32)(unsafe.Add(a, _consts[6]))
	fD = base.B2i32(li != 68)
	if fD == c8 {
		goto cR
	}
	fF = fD
cS:
	da = fF
	aR = aQ
	goto aJ
cR:
	fE = base.F64_eq(aQ, float64(0))
	if fE != 0 {
		dQ = fE
		dR = A
		w = L
		z = aQ
		goto w
	}
	c9 = base.F64_eq(base.F64_abs(aQ), math.Float64frombits(uint64(0x7ff0000000000000)))
	if c9 != 0 {
		dg = c9
		dh = A
		s = L
		t = aQ
		goto v
	}
	fF = c9
	goto cS
aK:
	bn = 0
	lk = m.G1
	if lk == 2 {
		goto cT
	}
	eA = aR
	fG = bn
	fH = bn
	fI = bn
cU:
	ls = m.G1
	if ls == 2 {
		goto cV
	}
	db = bn
cW:
	lz = m.G1
	if lz == 0 {
		goto cX
	}
	bp = fG
	bq = fH
	dd = fI
cY:
	lC = m.G1
	fK = 0
	if base.B2i32(lC == fK)|base.B2i32(db == fK) != 0 {
		goto cZ
	}
	N = bp
c0:
	lF = m.G1
	if lF == 0 {
		goto c1
	}
	de = bq
c2:
	lG = m.G1
	if lG == 0 {
		goto c3
	}
c4:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(db == 1) != 0 {
		goto c5
	}
g:
	lK = m.G1
	if lK == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	lU = m.G1
	if lU == 1 {
		g = da
		h = A
		i = c
		j = L
		k = d
		l = e
		o = aR
		n = 7
		goto a
	}
	df = fP
	goto aL
cT:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 20
	lo = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(lo)))
	tC = *(*float64)(unsafe.Add(a, uint32(bo)))
	lp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	lr = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	eA = tC
	fG = lr
	fH = lp
	fI = lq
	goto cU
I:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = fO
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	lQ = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*float64)(unsafe.Add(a, uint32(br))) = eA
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fN
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = dd
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 20
	fP = 0
	goto H
cV:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	db = ly
	goto cW
cX:
	lA = m.G0
	dc = lA - 16
	m.G0 = dc
	fJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = fJ
	lB = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = fJ
	bq = lB
	dd = dc
	goto cY
cZ:
	m.StepsLeft = b - 1
	lD = Fn4455(m, bp, bq, 4, 20)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		fM = bp
		fN = bq
		fO = 0
		goto I
	}
	N = lD
	goto c0
c1:
	*(*float64)(unsafe.Add(a, uint32(N+12))) = eA
	de = base.B2i32(N == 0)
	goto c2
c3:
	if de != 0 {
		goto g
	}
	if N&3 != 0 {
		goto g
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if lH&8 != 0 {
		goto g
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn8424(m, N)
	a = m.M
	b = m.StepsLeft
	fL = 1
	lJ = m.G1
	if lJ == fL {
		fM = N
		fN = de
		fO = fL
		goto I
	}
	goto g
c6:
	m.G0 = dd + 16
	fP = N
	goto H
aM:
	lX = m.G0
	fQ = 16
	di = lX - fQ
	m.G0 = di
	fR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = fR
	lY = *(*int32)(unsafe.Add(a, uint32(fR+28)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY+8)))
	m.G0 = di + fQ
	l1 = *(*int32)(unsafe.Add(a, _consts[7]))
	bs = lZ
	bt = l1
	goto aN
aO:
	fS = 0
	l3 = m.G1
	if l3 == 2 {
		goto c7
	}
	bu = bs
	bv = bt
	fT = fS
c8:
	mb = m.G1
	if mb == 2 {
		goto c9
	}
	fU = fS
da:
	mi = m.G1
	if mi == 0 {
		goto db
	}
	as = fT
dc:
	mk = m.G1
	fW = 0
	if base.B2i32(mk == fW)|base.B2i32(fU == fW) != 0 {
		goto dd
	}
	dk = bu
de:
	mn = m.G1
	if mn == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	mC = m.G1
	if mC == 1 {
		g = bs
		h = bt
		i = c
		j = s
		k = d
		l = e
		o = t
		n = 8
		goto a
	}
	bw = fZ
	goto aP
c7:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 12
	l7 = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(l7)))
	l8 = *(*int32)(unsafe.Add(a, uint32(dj)))
	l9 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	ma = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	bu = l8
	bv = l9
	fT = ma
	goto c8
dg:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = 0
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 4
	my = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bu
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = as
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 12
	fZ = 0
	goto J
c9:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	fU = mh
	goto da
db:
	mj = m.G0
	fV = mj - 16
	m.G0 = fV
	as = fV
	goto dc
dd:
	m.StepsLeft = b - 1
	ml = Fn4014(m, bu, 18088032)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		goto dg
	}
	dk = ml
	goto de
df:
	if bv == 3249 {
		goto dh
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dk+24)))
	fX = *(*int32)(unsafe.Add(a, uint32(mq+48)))
	if fX == 0 {
		dl = 2
		goto K
	}
	m.StepsLeft = b - 1
	mr = Fn7967(m, fX, bv, as+12)
	a = m.M
	b = m.StepsLeft
	ms = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if mr != 0 {
		goto di
	}
	fY = 2
dj:
	dl = fY
K:
	m.G0 = as + 16
	fZ = dl
	goto J
dh:
	mo = *(*int32)(unsafe.Add(a, uint32(dk+24)))
	mp = *(*int32)(unsafe.Add(a, uint32(mo+52)))
	dl = mp
	goto K
di:
	fY = ms
	goto dj
aQ:
	bx = bt
	goto aR
aS:
	if bx != 0 {
		bH = bw
		bI = bx
		goto aX
	}
	mF = m.G0
	f0 = 16
	dn = mF - f0
	m.G0 = dn
	f1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = f1
	mG = *(*int32)(unsafe.Add(a, uint32(f1+28)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG+8)))
	m.G0 = dn + f0
	mI = *(*int32)(unsafe.Add(a, _consts[7]))
	by = mH
	at = mI
	goto aT
aU:
	do = 0
	mK = m.G1
	if mK == 2 {
		goto dk
	}
	v = by
	av = at
	O = 1
	f2 = do
	ae = do
dl:
	mU = m.G1
	if mU == 2 {
		goto dm
	}
	aw = do
dn:
	m1 = m.G1
	if m1 != 0 {
		goto do
	}
	ax = base.B2i32(v == 0)
dp:
	m2 = m.G1
	if m2 == 0 {
		goto dq
	}
	dq = ax
dr:
	m4 = m.G1
	f3 = 0
	if base.B2i32(m4 == f3)|base.B2i32(aw == f3) != 0 {
		goto ds
	}
	af = dq
dt:
	m7 = m.G1
	if m7 == 0 {
		goto du
	}
	P = v
	ay = ae
dv:
	m9 = m.G1
	if m9|ay == 0 {
		goto dw
	}
	nb = m.G1
	if P != 0 {
		goto dx
	}
	f5 = 1
dy:
	if f5 != 0 {
		goto dz
	}
	bz = P
dA:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(aw == 2) != 0 {
		goto dB
	}
	f7 = bz
dC:
	f8 = f7
dD:
	nk = m.G1
	if nk == 0 {
		goto dE
	}
	az = f8
	bA = af
	bB = ay
p:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(aw == 3) != 0 {
		goto dF
	}
dG:
	nn = m.G1
	if nn == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	nx = m.G1
	if nx == 1 {
		g = by
		h = at
		i = c
		j = s
		k = d
		l = e
		o = t
		n = 9
		goto a
	}
	ds = bG
	goto aV
dk:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 20
	mO = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(au)))
	mQ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(au)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	v = mP
	av = mT
	O = mQ
	f2 = mR
	ae = mS
	goto dl
i:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = bF
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bC
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bE
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 20
	bG = 0
	goto h
dm:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	aw = m0
	goto dn
do:
	ax = f2
	goto dp
dq:
	if ax != 0 {
		az = v
		bA = ax
		bB = ae
		goto p
	}
	if v&3 != 0 {
		az = v
		bA = ax
		bB = ae
		goto p
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	dp = m3 & 8
	if dp != 0 {
		az = v
		bA = dp
		bB = ae
		goto p
	}
	dq = dp
	goto dr
ds:
	m.StepsLeft = b - 1
	m5 = Fn4014(m, v, 18088032)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		bC = v
		bD = dq
		bE = ae
		bF = 0
		goto i
	}
	af = m5
	goto dt
du:
	f4 = *(*int32)(unsafe.Add(a, uint32(af+24)))
	if av != 3249 {
		m8 = *(*int32)(unsafe.Add(a, uint32(f4+48)))
		P = m8
		ay = base.B2i32(O != 2)
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(f4+52))) = O
	bG = O
	goto h
dw:
	if P == 0 {
		f8 = P
		goto dD
	}
	m.StepsLeft = b - 1
	na = Fn7970(m, P, av)
	a = m.M
	b = m.StepsLeft
	bG = O
	goto h
dx:
	f5 = nb
	goto dy
dz:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(aw == 1) != 0 {
		goto dI
	}
	dr = P
dJ:
	nf = m.G1
	if nf == 0 {
		goto dK
	}
dL:
	bz = dr
	goto dA
dI:
	m.StepsLeft = b - 1
	nd = Fn7962(m, 0)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	ne = m.G1
	if ne == f6 {
		bC = P
		bD = af
		bE = ay
		bF = f6
		goto i
	}
	dr = nd
	goto dJ
dK:
	ng = *(*int32)(unsafe.Add(a, uint32(af+24)))
	*(*int32)(unsafe.Add(a, uint32(ng+48))) = dr
	goto dL
dB:
	m.StepsLeft = b - 1
	ni = Fn7968(m, bz, av, O)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		bC = bz
		bD = af
		bE = ay
		bF = 2
		goto i
	}
	f7 = ni
	goto dC
dE:
	bG = O
	goto h
dF:
	m.StepsLeft = b - 1
	Fn4095(m, az)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		bC = az
		bD = bA
		bE = bB
		bF = 3
		goto i
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	dt = 0
	nA = m.G1
	if nA == 2 {
		goto dM
	}
	bJ = bH
	f9 = dt
	ga = dt
dN:
	nI = m.G1
	if nI == 2 {
		goto dO
	}
	bK = dt
dP:
	nP = m.G1
	if nP == 0 {
		goto dQ
	}
	Q = f9
	bL = ga
dR:
	nR = m.G1
	gb = 0
	if base.B2i32(nR == gb)|base.B2i32(bK == gb) != 0 {
		goto dS
	}
	ag = bJ
dT:
	nU = m.G1
	if nU == 0 {
		goto dU
	}
	bM = bL
dV:
	nW = m.G1
	if nW == 0 {
		goto dW
	}
	bN = ag
	bO = Q
dX:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(bK == 1) != 0 {
		goto dY
	}
dZ:
	n0 = m.G1
	if n0 == 0 {
		goto d0
	}
	aB = bN
	ah = bO
d1:
	n1 = m.G1
	if n1 == 0 {
		goto d2
	}
	bP = aB
d3:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(bK == 2) != 0 {
		goto d4
	}
d5:
	n5 = m.G1
	if n5 == 0 {
		goto d6
	}
	dw = bP
	dx = ah
L:
	n6 = m.G1
	if n6 == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	og = m.G1
	if og == 1 {
		g = bH
		h = bI
		i = c
		j = s
		k = d
		l = e
		o = t
		n = 10
		goto a
	}
	dD = gd
	goto aZ
dM:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 12
	nE = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(du)))
	nG = *(*int32)(unsafe.Add(a, uint32(du)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(du)+4))
	bJ = nF
	f9 = nH
	ga = nG
	goto dN
q:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = dB
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 4
	oc = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dy
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = dA
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 12
	gd = 0
	goto M
dO:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 4
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	bK = nO
	goto dP
dQ:
	nQ = m.G0
	dv = nQ - 32
	m.G0 = dv
	Q = dv
	bL = dv + 28
	goto dR
dS:
	m.StepsLeft = b - 1
	nS = Fn5919(m, bJ, bL)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		dy = bJ
		dz = Q
		dA = bL
		dB = 0
		goto q
	}
	ag = nS
	goto dT
dU:
	nV = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	bM = base.B2i32(nV == 0)
	goto dV
dW:
	if bM != 0 {
		aB = ag
		ah = Q
		goto d1
	}
	if 4294934527 < uint32(ag) {
		dw = ag
		dx = Q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ag
	nX = *(*int32)(unsafe.Add(a, _consts[8]))
	bN = nX
	bO = Q + 16
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn3986(m, bN, 16976058, bO)
	a = m.M
	b = m.StepsLeft
	gc = 1
	nZ = m.G1
	if nZ == gc {
		dy = bN
		dz = bO
		dA = bM
		dB = gc
		goto q
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	if uint32(aB) < 65536 {
		dw = aB
		dx = ah
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB
	n2 = *(*int32)(unsafe.Add(a, _consts[8]))
	bP = n2
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn3986(m, bP, 16976111, ah)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		dy = bP
		dz = ah
		dA = bM
		dB = 2
		goto q
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.G0 = dx + 32
	gd = dw & 65535
	goto M
a0:
	dE = dD & 1
	if dE != 0 {
		ho = dE
		ep = bI
		eq = s
		er = d
		es = e
		eF = t
		goto bz
	}
	ge = dE
	goto a1
a2:
	aC = gf
	goto a3
a4:
	gg = oi
	goto a5
a6:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(f == 11) != 0 {
		goto d8
	}
	dJ = aC
d9:
	oW = m.G1
	if oW == 0 {
		y = dJ
		B = ai
		C = s
		D = d
		E = e
		F = t
		goto b
	}
	dK = dJ
	goto a7
d8:
	bQ = 0
	ol = m.G1
	if ol == 2 {
		goto ea
	}
	eB = math.Float64frombits(uint64(0xfff0000000000000))
	gh = bQ
	gi = bQ
	gj = bQ
eb:
	ot = m.G1
	if ot == 2 {
		goto ec
	}
	dF = bQ
ed:
	oA = m.G1
	if oA == 0 {
		goto ee
	}
	bS = gh
	bT = gi
	dH = gj
ef:
	oD = m.G1
	gl = 0
	if base.B2i32(oD == gl)|base.B2i32(dF == gl) != 0 {
		goto eg
	}
	R = bS
eh:
	oG = m.G1
	if oG == 0 {
		goto ei
	}
	dI = bT
ej:
	oH = m.G1
	if oH == 0 {
		goto ek
	}
el:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(dF == 1) != 0 {
		goto em
	}
j:
	oL = m.G1
	if oL == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	oV = m.G1
	if oV == 1 {
		g = aC
		h = ai
		i = c
		j = s
		k = d
		l = e
		o = t
		n = 11
		goto a
	}
	dJ = gr
	goto d9
ea:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 20
	op = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(op)))
	tD = *(*float64)(unsafe.Add(a, uint32(bR)))
	oq = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	or = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	os = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	eB = tD
	gh = os
	gi = oq
	gj = or
	goto eb
O:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = gq
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*float64)(unsafe.Add(a, uint32(bU))) = eB
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = gp
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = dH
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 20
	gr = 0
	goto N
ec:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 4
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	dF = oz
	goto ed
ee:
	oB = m.G0
	dG = oB - 16
	m.G0 = dG
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = gk
	oC = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = gk
	bT = oC
	dH = dG
	goto ef
eg:
	m.StepsLeft = b - 1
	oE = Fn4455(m, bS, bT, 4, 20)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		gn = bS
		gp = bT
		gq = 0
		goto O
	}
	R = oE
	goto eh
ei:
	*(*float64)(unsafe.Add(a, uint32(R+12))) = eB
	dI = base.B2i32(R == 0)
	goto ej
ek:
	if dI != 0 {
		goto j
	}
	if R&3 != 0 {
		goto j
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if oI&8 != 0 {
		goto j
	}
	goto el
em:
	m.StepsLeft = b - 1
	Fn8424(m, R)
	a = m.M
	b = m.StepsLeft
	gm = 1
	oK = m.G1
	if oK == gm {
		gn = R
		gp = dI
		gq = gm
		goto O
	}
	goto j
en:
	m.G0 = dH + 16
	gr = R
	goto N
a8:
	bV = 0
	oY = m.G1
	if oY == 2 {
		goto eo
	}
	eC = math.Float64frombits(uint64(0x7ff0000000000000))
	gs = bV
	gt = bV
	gu = bV
ep:
	o6 = m.G1
	if o6 == 2 {
		goto eq
	}
	dL = bV
er:
	pd = m.G1
	if pd == 0 {
		goto es
	}
	bX = gs
	bY = gt
	dN = gu
et:
	pg = m.G1
	gw = 0
	if base.B2i32(pg == gw)|base.B2i32(dL == gw) != 0 {
		goto eu
	}
	S = bX
ev:
	pj = m.G1
	if pj == 0 {
		goto ew
	}
	dO = bY
ex:
	pk = m.G1
	if pk == 0 {
		goto ey
	}
ez:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(dL == 1) != 0 {
		goto eA
	}
k:
	po = m.G1
	if po == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	py = m.G1
	if py == 1 {
		g = dK
		h = ai
		i = c
		j = s
		k = d
		l = e
		o = t
		n = 12
		goto a
	}
	dP = gB
	goto a9
eo:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 20
	o2 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(o2)))
	tE = *(*float64)(unsafe.Add(a, uint32(bW)))
	o3 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	o4 = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	o5 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	eC = tE
	gs = o5
	gt = o3
	gu = o4
	goto ep
Q:
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = gA
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 4
	pu = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*float64)(unsafe.Add(a, uint32(bZ))) = eC
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = dN
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 20
	gB = 0
	goto P
eq:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	dL = pc
	goto er
es:
	pe = m.G0
	dM = pe - 16
	m.G0 = dM
	gv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = gv
	pf = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = gv
	bY = pf
	dN = dM
	goto et
eu:
	m.StepsLeft = b - 1
	ph = Fn4455(m, bX, bY, 4, 20)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		gy = bX
		gz = bY
		gA = 0
		goto Q
	}
	S = ph
	goto ev
ew:
	*(*float64)(unsafe.Add(a, uint32(S+12))) = eC
	dO = base.B2i32(S == 0)
	goto ex
ey:
	if dO != 0 {
		goto k
	}
	if S&3 != 0 {
		goto k
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if pl&8 != 0 {
		goto k
	}
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn8424(m, S)
	a = m.M
	b = m.StepsLeft
	gx = 1
	pn = m.G1
	if pn == gx {
		gy = S
		gz = dO
		gA = gx
		goto Q
	}
	goto k
eB:
	m.G0 = dN + 16
	gB = S
	goto P
ba:
	pB = m.G0
	gC = 16
	dS = pB - gC
	m.G0 = dS
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = gD
	pC = *(*int32)(unsafe.Add(a, uint32(gD+28)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC+8)))
	m.G0 = dS + gC
	pE = *(*int32)(unsafe.Add(a, _consts[7]))
	b0 = pD
	b1 = pE
	goto bb
bc:
	gE = 0
	pG = m.G1
	if pG == 2 {
		goto eC
	}
	b2 = b0
	b3 = b1
	gF = gE
eD:
	pO = m.G1
	if pO == 2 {
		goto eE
	}
	gG = gE
eF:
	pV = m.G1
	if pV == 0 {
		goto eG
	}
	aD = gF
eH:
	pX = m.G1
	gI = 0
	if base.B2i32(pX == gI)|base.B2i32(gG == gI) != 0 {
		goto eI
	}
	dU = b2
eJ:
	p0 = m.G1
	if p0 == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	qf = m.G1
	if qf == 1 {
		g = b0
		h = b1
		i = c
		j = w
		k = d
		l = e
		o = z
		n = 13
		goto a
	}
	b4 = gL
	goto bd
eC:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 12
	pK = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(pK)))
	pL = *(*int32)(unsafe.Add(a, uint32(dT)))
	pM = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	b2 = pL
	b3 = pM
	gF = pN
	goto eD
eL:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = 0
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 4
	qb = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = b2
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = aD
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 12
	gL = 0
	goto R
eE:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	gG = pU
	goto eF
eG:
	pW = m.G0
	gH = pW - 16
	m.G0 = gH
	aD = gH
	goto eH
eI:
	m.StepsLeft = b - 1
	pY = Fn4014(m, b2, 18088032)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		goto eL
	}
	dU = pY
	goto eJ
eK:
	if b3 == 3249 {
		goto eM
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(dU+24)))
	gJ = *(*int32)(unsafe.Add(a, uint32(p3+48)))
	if gJ == 0 {
		dV = 2
		goto S
	}
	m.StepsLeft = b - 1
	p4 = Fn7967(m, gJ, b3, aD+12)
	a = m.M
	b = m.StepsLeft
	p5 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if p4 != 0 {
		goto eN
	}
	gK = 2
eO:
	dV = gK
S:
	m.G0 = aD + 16
	gL = dV
	goto R
eM:
	p1 = *(*int32)(unsafe.Add(a, uint32(dU+24)))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1+52)))
	dV = p2
	goto S
eN:
	gK = p5
	goto eO
be:
	b5 = b1
	goto bf
bg:
	if b5 != 0 {
		cf = b4
		cg = b5
		goto bl
	}
	qi = m.G0
	gM = 16
	dX = qi - gM
	m.G0 = dX
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = gN
	qj = *(*int32)(unsafe.Add(a, uint32(gN+28)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj+8)))
	m.G0 = dX + gM
	ql = *(*int32)(unsafe.Add(a, _consts[7]))
	b6 = qk
	aE = ql
	goto bh
bi:
	dY = 0
	qn = m.G1
	if qn == 2 {
		goto eP
	}
	x = b6
	aG = aE
	T = 1
	gO = dY
	aj = dY
eQ:
	qx = m.G1
	if qx == 2 {
		goto eR
	}
	aH = dY
eS:
	qE = m.G1
	if qE != 0 {
		goto eT
	}
	aI = base.B2i32(x == 0)
eU:
	qF = m.G1
	if qF == 0 {
		goto eV
	}
	d0 = aI
eW:
	qH = m.G1
	gP = 0
	if base.B2i32(qH == gP)|base.B2i32(aH == gP) != 0 {
		goto eX
	}
	ak = d0
eY:
	qK = m.G1
	if qK == 0 {
		goto eZ
	}
	U = x
	aJ = aj
e0:
	qM = m.G1
	if qM|aJ == 0 {
		goto e1
	}
	qO = m.G1
	if U != 0 {
		goto e2
	}
	gR = 1
e3:
	if gR != 0 {
		goto e4
	}
	b7 = U
e5:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(aH == 2) != 0 {
		goto e6
	}
	gT = b7
e7:
	gU = gT
e8:
	qX = m.G1
	if qX == 0 {
		goto e9
	}
	aK = gU
	b8 = ak
	b9 = aJ
r:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(aH == 3) != 0 {
		goto fa
	}
fb:
	q0 = m.G1
	if q0 == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ra = m.G1
	if ra == 1 {
		g = b6
		h = aE
		i = c
		j = w
		k = d
		l = e
		o = z
		n = 14
		goto a
	}
	d2 = ce
	goto bj
eP:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 20
	qr = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(aF)))
	qt = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	qv = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	qw = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	x = qs
	aG = qw
	T = qt
	gO = qu
	aj = qv
	goto eQ
m:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = cd
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = cc
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 20
	ce = 0
	goto l
eR:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 4
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	aH = qD
	goto eS
eT:
	aI = gO
	goto eU
eV:
	if aI != 0 {
		aK = x
		b8 = aI
		b9 = aj
		goto r
	}
	if x&3 != 0 {
		aK = x
		b8 = aI
		b9 = aj
		goto r
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	dZ = qG & 8
	if dZ != 0 {
		aK = x
		b8 = dZ
		b9 = aj
		goto r
	}
	d0 = dZ
	goto eW
eX:
	m.StepsLeft = b - 1
	qI = Fn4014(m, x, 18088032)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		ca = x
		cb = d0
		cc = aj
		cd = 0
		goto m
	}
	ak = qI
	goto eY
eZ:
	gQ = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	if aG != 3249 {
		qL = *(*int32)(unsafe.Add(a, uint32(gQ+48)))
		U = qL
		aJ = base.B2i32(T != 2)
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(gQ+52))) = T
	ce = T
	goto l
e1:
	if U == 0 {
		gU = U
		goto e8
	}
	m.StepsLeft = b - 1
	qN = Fn7970(m, U, aG)
	a = m.M
	b = m.StepsLeft
	ce = T
	goto l
e2:
	gR = qO
	goto e3
e4:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(aH == 1) != 0 {
		goto fd
	}
	d1 = U
fe:
	qS = m.G1
	if qS == 0 {
		goto ff
	}
fg:
	b7 = d1
	goto e5
fd:
	m.StepsLeft = b - 1
	qQ = Fn7962(m, 0)
	a = m.M
	b = m.StepsLeft
	gS = 1
	qR = m.G1
	if qR == gS {
		ca = U
		cb = ak
		cc = aJ
		cd = gS
		goto m
	}
	d1 = qQ
	goto fe
ff:
	qT = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	*(*int32)(unsafe.Add(a, uint32(qT+48))) = d1
	goto fg
e6:
	m.StepsLeft = b - 1
	qV = Fn7968(m, b7, aG, T)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		ca = b7
		cb = ak
		cc = aJ
		cd = 2
		goto m
	}
	gT = qV
	goto e7
e9:
	ce = T
	goto l
fa:
	m.StepsLeft = b - 1
	Fn4095(m, aK)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		ca = aK
		cb = b8
		cc = b9
		cd = 3
		goto m
	}
	goto fb
fc:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	d3 = 0
	rd = m.G1
	if rd == 2 {
		goto fh
	}
	ch = cf
	gV = d3
	gW = d3
fi:
	rl = m.G1
	if rl == 2 {
		goto fj
	}
	ci = d3
fk:
	rs = m.G1
	if rs == 0 {
		goto fl
	}
	V = gV
	cj = gW
fm:
	ru = m.G1
	gX = 0
	if base.B2i32(ru == gX)|base.B2i32(ci == gX) != 0 {
		goto fn
	}
	al = ch
fo:
	rx = m.G1
	if rx == 0 {
		goto fp
	}
	ck = cj
fq:
	rz = m.G1
	if rz == 0 {
		goto fr
	}
	cl = al
	cm = V
fs:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(ci == 1) != 0 {
		goto ft
	}
fu:
	rD = m.G1
	if rD == 0 {
		goto fv
	}
	aM = cl
	am = cm
fw:
	rE = m.G1
	if rE == 0 {
		goto fx
	}
	cn = aM
fy:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(ci == 2) != 0 {
		goto fz
	}
fA:
	rI = m.G1
	if rI == 0 {
		goto fB
	}
	d6 = cn
	d7 = am
T:
	rJ = m.G1
	if rJ == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	rT = m.G1
	if rT == 1 {
		g = cf
		h = cg
		i = c
		j = w
		k = d
		l = e
		o = z
		n = 15
		goto a
	}
	ed = gZ
	goto bn
fh:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 12
	rh = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(rh)))
	ri = *(*int32)(unsafe.Add(a, uint32(d4)))
	rj = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	rk = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	ch = ri
	gV = rk
	gW = rj
	goto fi
s:
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = eb
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 4
	rP = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = d8
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = ea
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 12
	gZ = 0
	goto U
fj:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 4
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	ci = rr
	goto fk
fl:
	rt = m.G0
	d5 = rt - 32
	m.G0 = d5
	V = d5
	cj = d5 + 28
	goto fm
fn:
	m.StepsLeft = b - 1
	rv = Fn5919(m, ch, cj)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		d8 = ch
		d9 = V
		ea = cj
		eb = 0
		goto s
	}
	al = rv
	goto fo
fp:
	ry = *(*int32)(unsafe.Add(a, uint32(V)+28))
	ck = base.B2i32(ry == 0)
	goto fq
fr:
	if ck != 0 {
		aM = al
		am = V
		goto fw
	}
	if 4294934527 < uint32(al) {
		d6 = al
		d7 = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = al
	rA = *(*int32)(unsafe.Add(a, _consts[8]))
	cl = rA
	cm = V + 16
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn3986(m, cl, 16976058, cm)
	a = m.M
	b = m.StepsLeft
	gY = 1
	rC = m.G1
	if rC == gY {
		d8 = cl
		d9 = cm
		ea = ck
		eb = gY
		goto s
	}
	goto fu
fv:
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	if uint32(aM) < 65536 {
		d6 = aM
		d7 = am
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM
	rF = *(*int32)(unsafe.Add(a, _consts[8]))
	cn = rF
	goto fy
fz:
	m.StepsLeft = b - 1
	Fn3986(m, cn, 16976111, am)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		d8 = cn
		d9 = am
		ea = ck
		eb = 2
		goto s
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	m.G0 = d7 + 32
	gZ = d6 & 65535
	goto U
bo:
	ee = ed & 4
	if ee != 0 {
		hp = ee
		hq = cg
		hr = w
		hs = d
		ht = e
		hy = z
		goto bF
	}
	g0 = ee
	goto bp
bq:
	aO = g1
	goto br
bs:
	g2 = rV
	goto bt
bu:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(f == 16) != 0 {
		goto fD
	}
	ej = aO
fE:
	sz = m.G1
	if sz == 0 {
		y = ej
		B = aN
		C = w
		D = d
		E = e
		F = z
		goto b
	}
	ek = ej
	goto bv
fD:
	co = 0
	rY = m.G1
	if rY == 2 {
		goto fF
	}
	eD = math.Float64frombits(uint64(0x8000000000000000))
	g3 = co
	g4 = co
	g5 = co
fG:
	r6 = m.G1
	if r6 == 2 {
		goto fH
	}
	ef = co
fI:
	sd = m.G1
	if sd == 0 {
		goto fJ
	}
	cq = g3
	cr = g4
	eh = g5
fK:
	sg = m.G1
	g7 = 0
	if base.B2i32(sg == g7)|base.B2i32(ef == g7) != 0 {
		goto fL
	}
	W = cq
fM:
	sj = m.G1
	if sj == 0 {
		goto fN
	}
	ei = cr
fO:
	sk = m.G1
	if sk == 0 {
		goto fP
	}
fQ:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(ef == 1) != 0 {
		goto fR
	}
n:
	so = m.G1
	if so == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	sy = m.G1
	if sy == 1 {
		g = aO
		h = aN
		i = c
		j = w
		k = d
		l = e
		o = z
		n = 16
		goto a
	}
	ej = hc
	goto fE
fF:
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 - 20
	r2 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(r2)))
	tF = *(*float64)(unsafe.Add(a, uint32(cp)))
	r3 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	r4 = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	r5 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	eD = tF
	g3 = r5
	g4 = r3
	g5 = r4
	goto fG
W:
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = hb
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 4
	su = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*float64)(unsafe.Add(a, uint32(cs))) = eD
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = g9
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = ha
	*(*int32)(unsafe.Add(a, uint32(cs)+16)) = eh
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 20
	hc = 0
	goto V
fH:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 4
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	ef = sc
	goto fI
fJ:
	se = m.G0
	eg = se - 16
	m.G0 = eg
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = g6
	sf = *(*int32)(unsafe.Add(a, _consts[1]))
	cq = g6
	cr = sf
	eh = eg
	goto fK
fL:
	m.StepsLeft = b - 1
	sh = Fn4455(m, cq, cr, 4, 20)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		g9 = cq
		ha = cr
		hb = 0
		goto W
	}
	W = sh
	goto fM
fN:
	*(*float64)(unsafe.Add(a, uint32(W+12))) = eD
	ei = base.B2i32(W == 0)
	goto fO
fP:
	if ei != 0 {
		goto n
	}
	if W&3 != 0 {
		goto n
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if sl&8 != 0 {
		goto n
	}
	goto fQ
fR:
	m.StepsLeft = b - 1
	Fn8424(m, W)
	a = m.M
	b = m.StepsLeft
	g8 = 1
	sn = m.G1
	if sn == g8 {
		g9 = W
		ha = ei
		hb = g8
		goto W
	}
	goto n
fS:
	m.G0 = eh + 16
	hc = W
	goto V
bw:
	ct = 0
	sB = m.G1
	if sB == 2 {
		goto fT
	}
	eE = float64(0)
	hd = ct
	he = ct
	hf = ct
fU:
	sJ = m.G1
	if sJ == 2 {
		goto fV
	}
	el = ct
fW:
	sQ = m.G1
	if sQ == 0 {
		goto fX
	}
	cv = hd
	cw = he
	en = hf
fY:
	sT = m.G1
	hh = 0
	if base.B2i32(sT == hh)|base.B2i32(el == hh) != 0 {
		goto fZ
	}
	X = cv
f0:
	sW = m.G1
	if sW == 0 {
		goto f1
	}
	eo = cw
f2:
	sX = m.G1
	if sX == 0 {
		goto f3
	}
f4:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(el == 1) != 0 {
		goto f5
	}
o:
	s1 = m.G1
	if s1 == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	tb = m.G1
	if tb == 1 {
		g = ek
		h = aN
		i = c
		j = w
		k = d
		l = e
		o = z
		n = 17
		goto a
	}
	hn = hm
	goto bx
fT:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 20
	sF = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(sF)))
	tG = *(*float64)(unsafe.Add(a, uint32(cu)))
	sG = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	sH = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	sI = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	eE = tG
	hd = sI
	he = sG
	hf = sH
	goto fU
Y:
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = hl
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 4
	s7 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*float64)(unsafe.Add(a, uint32(cx))) = eE
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = hj
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = hk
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = en
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 20
	hm = 0
	goto X
fV:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 4
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	el = sP
	goto fW
fX:
	sR = m.G0
	em = sR - 16
	m.G0 = em
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = hg
	sS = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = hg
	cw = sS
	en = em
	goto fY
fZ:
	m.StepsLeft = b - 1
	sU = Fn4455(m, cv, cw, 4, 20)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		hj = cv
		hk = cw
		hl = 0
		goto Y
	}
	X = sU
	goto f0
f1:
	*(*float64)(unsafe.Add(a, uint32(X+12))) = eE
	eo = base.B2i32(X == 0)
	goto f2
f3:
	if eo != 0 {
		goto o
	}
	if X&3 != 0 {
		goto o
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if sY&8 != 0 {
		goto o
	}
	goto f4
f5:
	m.StepsLeft = b - 1
	Fn8424(m, X)
	a = m.M
	b = m.StepsLeft
	hi = 1
	s0 = m.G1
	if s0 == hi {
		hj = X
		hk = eo
		hl = hi
		goto Y
	}
	goto o
f6:
	m.G0 = en + 16
	hm = X
	goto X
by:
	m.G0 = c + 48
	m.StepsLeft = b
	return y
bA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16843424
	te = *(*int32)(unsafe.Add(a, _consts[9]))
	cy = te
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3986(m, cy, 16819530, c)
	a = m.M
	b = m.StepsLeft
	tg = m.G1
	if tg == 1 {
		g = cy
		h = ep
		i = c
		j = eq
		k = er
		l = es
		o = eF
		n = 18
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16843424
	tj = *(*int32)(unsafe.Add(a, _consts[9]))
	et = tj
	eu = c + 16
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3986(m, et, 16819530, eu)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == 1 {
		g = et
		h = hq
		i = eu
		j = hr
		k = hs
		l = ht
		o = hy
		n = 19
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, dF, dG, dH, dI, dJ, D, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var q, E, r, cu, W, cv, cw, X, ak, dT, dU, dV, dW, dX, dY, dZ int32
	var e, d0, d1, cx, d2, cy, bC, cz, d3, d4, d5, aG, aH, p, d6, cA int32
	var cB, d7, d8, d9, ea, eb, bD, ec, ed, ee, aI, aJ, cC, ef, eg, eh int32
	var ei, ej, ek, el, cD, em, en, cE, al, eo, cF, ep, eq, bE, er, es int32
	var et, eu, cG, ev, ew, cH, bF, ex, ey, ez, eA, eB, eC, bG, eD, eE int32
	var eF, cI, eG, aK, eH, aL, eI, eJ, cJ, bH, cK, eK, eL, eM, am, aM int32
	var eN, bI, eO, eP, eQ, eR, eS, an, eT, eU, eV, eW, eX, z, ao, L int32
	var cL, Y, eY, eZ, e0, e1, e2, e3, e4, ap, e5, aq, e6, e7, bJ, bK int32
	var e8, cM, e9, fa, Z, fb, cN, fc, N, ar, fd, fe, ff, cO, fg, fh int32
	var cP, fi, bL, fj, fk, aN, fl, fm, fn, cQ, cR, fo, as, aO, aP, fp int32
	var fq, fr, aQ, aR, aS, aT, fs, ft, fu, fv, fw, fx, at, fy, fz, fA int32
	var aU, cS, fB, bM, fC, aV, bN, fD, bO, fE, fF, fG, fH, fI, bP, fJ int32
	var fK, fL, aW, cT, cU, fM, fN, fO, fP, fQ, fR, fS, aX, fT, fU, bQ int32
	var O, aY, fV, cV, fW, fX, aa, fY, fZ, aZ, f0, f1, a0, a1, f2, cW int32
	var f3, f4, au, ab, f5, f6, a2, f7, f8, f9, bR, bS, ga, bT, bU, bV int32
	var bW, gb, gc, gd, ge, gf, gg, bX, gh, gi, gj, cX, gk, cY, cZ, c0 int32
	var A, gl, c1, a3, a4, gm, c2, gn, ac, bY, c3, gp, bZ, a5, b0, Q int32
	var y, c, R, v, gq, a6, gr, c4, c5, gs, a7, a8, gt, gu, gv, b1 int32
	var gw, a9, av, ad, gx, ba, gy, gz, gA, gB, c6, bb, gC, c7, b2, S int32
	var gD, bc, gE, gF, gG, gH, c8, aw, gI, bd, gJ, c9, da, gK, be, gL int32
	var gM, gN, b3, gO, bf, ax, gP, b4, gQ, gR, gS, db, s, t, u, gT int32
	var T, gU, dc, gV, gW, b5, gX, gY, dd, gZ, ae, w, g0, ay, g1, g2 int32
	var g3, g4, g5, az, g6, g7, g8, g9, ha, af, de, b6, df, ag, hb, hc int32
	var hd, he, hf, hg, hh, aA, hi, hj, dg, dh, bg, U, hk, di, hl, hm int32
	var x, hn, ah, ho, hp, dj, dk, b7, aB, aC, hq, bh, b8, b9, hr, dl int32
	var hs, ht, dm, hu, hv, ca, hw, dn, hx, cb, do, dp, hy, hz, hA, bi int32
	var bj, bk, hB, hC, hD, bl, bm, bn, bo, bp, hE, hF, hG, hH, hI, hJ int32
	var aD, hK, hL, hM, dq, hN, B, hO, hP, dr, ds, bq, cc, F, hQ, br int32
	var cd, ce, hR, hS, hT, dt, hU, du, hV, ai, hW, dv, C, d, G, hX int32
	var hY, dw, cf, hZ, h0, dx, cg, h1, h2, h3, dy, ch, ci, dz, aj, bs int32
	var dA, cj, ck, cl, h4, h5, h6, dB, V, H, I, J, h7, dC, h8, bt int32
	var h9, ia, ib, aE, ic, dD, id, ie, ig, dE, cm, ih, aF, bu, bv, bw int32
	var bx, by, bz, bA, ii, ij, ik, cn, co, cp, cq, bB, cr, cs, ct, il int32
	var im, in, f, g, h, i, j, k, l, n, o, io, ip, iq, ir, is int32
	var it, K, iu, iv, iw int32
	var ix int64
	_ = fe
	P = 0
	dF = m.G1
	if dF == 2 {
		goto u
	}
	q = l0
	E = l1
	r = l2
	cu = P
	W = P
	cv = P
	cw = P
	X = P
	ak = P
v:
	dT = m.G1
	if dT == 2 {
		goto w
	}
	e = P
x:
	d0 = m.G1
	if d0 == 0 {
		goto y
	}
	aG = cu
	aH = cv
	p = cw
z:
	d6 = m.G1
	cA = 0
	if base.B2i32(d6 == cA)|base.B2i32(e == cA) != 0 {
		goto A
	}
	aK = aG
B:
	eH = m.G1
	if eH != 0 {
		goto C
	}
	aL = base.B2i32(aK != 2)
D:
	eI = m.G1
	if eI == 0 {
		goto E
	}
	am = aK
	aM = aL
F:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	bM = aM
H:
	fC = m.G1
	if fC == 0 {
		cZ = am
		c0 = bM
		A = 3
		goto I
	}
	aV = am
	bN = bM
J:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	cY = ak
L:
	cZ = aV
	c0 = bN
	A = cY
I:
	gl = m.G1
	if gl == 0 {
		goto M
	}
	a3 = cZ
	a4 = c0
N:
	gm = m.G1
	if gm == 0 {
		goto O
	}
	Q = E
	y = a3
	c = W
	R = a4
	v = X
P:
	gq = m.G1
	if gq == 0 {
		goto Q
	}
	a6 = q
R:
	gr = m.G1
	if gr == 0 {
		goto S
	}
	a7 = a6
	a8 = Q
T:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
	b1 = A
V:
	gw = m.G1
	if gw == 0 {
		s = a7
		t = a8
		u = b1
		goto c
	}
	a9 = a7
	av = a8
	ad = b1
g:
	gx = m.G1
	if gx != 0 {
		goto W
	}
	ba = base.B2i32(c&1 == 0)
X:
	gy = m.G1
	if ba|gy != 0 {
		goto Y
	}
	bb = c >> 1
Z:
	gC = m.G1
	if gC == 0 {
		goto aa
	}
	c7 = bb
	b2 = av
	S = ad
ab:
	gD = m.G1
	if gD != 0 {
		goto ac
	}
	bc = base.B2i32(c&1 == 0)
ad:
	gE = m.G1
	if bc|gE != 0 {
		goto ae
	}
	aw = c >> 1
af:
	gI = m.G1
	if gI != 0 {
		goto ag
	}
	bd = base.B2i32(v == 0)
ah:
	gJ = m.G1
	if gJ == 0 {
		goto ai
	}
	be = bd
aj:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
	b3 = S
al:
	gO = m.G1
	if gO == 0 {
		s = aw
		t = be
		u = b3
		goto c
	}
	bf = be
	ax = b3
h:
	gP = m.G1
	if gP != 0 {
		goto am
	}
	b4 = 1
an:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 7) != 0 {
		goto ao
	}
	db = ax
ap:
	s = aw
	t = b4
	u = db
c:
	gT = m.G1
	if gT != 0 {
		goto aq
	}
	T = p + 24
ar:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 8) != 0 {
		goto as
	}
at:
	gW = m.G1
	if gW == 0 {
		goto au
	}
	ae = r
	w = v
av:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
	B = c
ax:
	hO = m.G1
	if hO == 0 {
		goto ay
	}
	bq = ae
	cc = y
	F = T
az:
	hQ = m.G1
	if hQ == 0 {
		goto aA
	}
	ce = cc
aB:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(e == 10) != 0 {
		goto aC
	}
aD:
	hT = m.G1
	if hT == 0 {
		goto aE
	}
	dt = ce
aF:
	hU = m.G1
	if hU == 0 {
		goto aG
	}
	C = bq
	d = dt
	G = B
aH:
	hX = m.G1
	if hX == 0 {
		goto aI
	}
	cj = C
	ck = G
	cl = F
aJ:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
	dB = s
aL:
	V = dB
	H = cj
	I = ck
	J = cl
b:
	h7 = m.G1
	if h7 == 0 {
		goto aM
	}
	bt = V
aN:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(e == 12) != 0 {
		goto aO
	}
	aE = d
aP:
	ic = m.G1
	if t != 0 {
		goto aQ
	}
	dD = 1
aR:
	if dD != 0 {
		goto aS
	}
	cm = aE
aT:
	ih = m.G1
	if ih == 0 {
		goto aU
	}
	aF = bt
	bu = t
	bv = H
	bw = cm
	bx = I
	by = J
	bz = w
	bA = u
l:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(e == 14) != 0 {
		goto aV
	}
aW:
	ik = m.G1
	if ik == 0 {
		goto aX
	}
	cn = aF
	co = bu
	cp = bv
	cq = bw
	bB = bx
	cr = by
	cs = bz
	ct = bA
m:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(e == 15) != 0 {
		goto aY
	}
aZ:
	in = m.G1
	if in == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 36
	dJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	dL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(D)+24))
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(D)+32))
	dS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	q = dK
	E = dS
	r = dL
	cu = dM
	W = dN
	cv = dO
	cw = dP
	X = dQ
	ak = dR
	goto v
a:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = o
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = n
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 36
	m.StepsLeft = b
	return 0
w:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	e = dZ
	goto x
y:
	d1 = m.G0
	cx = d1 - 32
	m.G0 = cx
	d2 = m.G0
	cy = 16
	bC = d2 - cy
	m.G0 = bC
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = cz
	d3 = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+8)))
	m.G0 = bC + cy
	d5 = *(*int32)(unsafe.Add(a, _consts[10]))
	aG = d4
	aH = d5
	p = cx
	goto z
A:
	cB = 0
	d7 = m.G1
	if d7 == 2 {
		goto a1
	}
	aI = aG
	aJ = aH
	cC = cB
a2:
	ef = m.G1
	if ef == 2 {
		goto a3
	}
	cD = cB
a4:
	em = m.G1
	if em == 0 {
		goto a5
	}
	al = cC
a6:
	eo = m.G1
	cF = 0
	if base.B2i32(eo == cF)|base.B2i32(cD == cF) != 0 {
		goto a7
	}
	bE = aI
a8:
	er = m.G1
	if er == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eG = m.G1
	if eG == 1 {
		f = q
		g = E
		h = r
		i = aG
		j = W
		k = aH
		l = X
		n = ak
		o = 0
		goto a
	}
	aK = cI
	goto B
a1:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bD)))
	ed = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	aI = ec
	aJ = ed
	cC = ee
	goto a2
ba:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aI
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = al
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	cI = 0
	goto n
a3:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	cD = el
	goto a4
a5:
	en = m.G0
	cE = en - 16
	m.G0 = cE
	al = cE
	goto a6
a7:
	m.StepsLeft = b - 1
	ep = Fn4014(m, aI, 18088032)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto ba
	}
	bE = ep
	goto a8
a9:
	if aJ == 3249 {
		goto bb
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bE+24)))
	cG = *(*int32)(unsafe.Add(a, uint32(eu+48)))
	if cG == 0 {
		bF = 2
		goto o
	}
	m.StepsLeft = b - 1
	ev = Fn7967(m, cG, aJ, al+12)
	a = m.M
	b = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if ev != 0 {
		goto bc
	}
	cH = 2
bd:
	bF = cH
o:
	m.G0 = al + 16
	cI = bF
	goto n
bb:
	es = *(*int32)(unsafe.Add(a, uint32(bE+24)))
	et = *(*int32)(unsafe.Add(a, uint32(es+52)))
	bF = et
	goto o
bc:
	cH = ew
	goto bd
C:
	aL = aH
	goto D
E:
	if aL != 0 {
		aV = aK
		bN = aL
		goto J
	}
	eJ = m.G0
	cJ = 16
	bH = eJ - cJ
	m.G0 = bH
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = cK
	eK = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+8)))
	m.G0 = bH + cJ
	eM = *(*int32)(unsafe.Add(a, _consts[10]))
	am = eL
	aM = eM
	goto F
G:
	bI = 0
	eO = m.G1
	if eO == 2 {
		goto be
	}
	z = am
	ao = aM
	L = 7
	cL = bI
	Y = bI
bf:
	eY = m.G1
	if eY == 2 {
		goto bg
	}
	ap = bI
bh:
	e5 = m.G1
	if e5 != 0 {
		goto bi
	}
	aq = base.B2i32(z == 0)
bj:
	e6 = m.G1
	if e6 == 0 {
		goto bk
	}
	bK = aq
bl:
	e8 = m.G1
	cM = 0
	if base.B2i32(e8 == cM)|base.B2i32(ap == cM) != 0 {
		goto bm
	}
	Z = bK
bn:
	fb = m.G1
	if fb == 0 {
		goto bo
	}
	N = z
	ar = Y
bp:
	fd = m.G1
	if fd|ar == 0 {
		goto bq
	}
	ff = m.G1
	if N != 0 {
		goto br
	}
	cO = 1
bs:
	if cO != 0 {
		goto bt
	}
	aN = N
bu:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(ap == 2) != 0 {
		goto bv
	}
	cQ = aN
bw:
	cR = cQ
bx:
	fo = m.G1
	if fo == 0 {
		goto by
	}
	as = cR
	aO = Z
	aP = ar
i:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(ap == 3) != 0 {
		goto bz
	}
bA:
	fr = m.G1
	if fr == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cS = 1
	fB = m.G1
	if fB == cS {
		f = q
		g = E
		h = r
		i = am
		j = W
		k = aM
		l = X
		n = ak
		o = cS
		goto a
	}
	bM = aU
	goto H
be:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 20
	eS = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(an)))
	eU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(an)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	z = eT
	ao = eX
	L = eU
	cL = eV
	Y = eW
	goto bf
e:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = aT
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aQ
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = aS
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 20
	aU = 0
	goto d
bg:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	ap = e4
	goto bh
bi:
	aq = cL
	goto bj
bk:
	if aq != 0 {
		as = z
		aO = aq
		aP = Y
		goto i
	}
	if z&3 != 0 {
		as = z
		aO = aq
		aP = Y
		goto i
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	bJ = e7 & 8
	if bJ != 0 {
		as = z
		aO = bJ
		aP = Y
		goto i
	}
	bK = bJ
	goto bl
bm:
	m.StepsLeft = b - 1
	e9 = Fn4014(m, z, 18088032)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		aQ = z
		aR = bK
		aS = Y
		aT = 0
		goto e
	}
	Z = e9
	goto bn
bo:
	cN = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	if ao != 3249 {
		fc = *(*int32)(unsafe.Add(a, uint32(cN+48)))
		N = fc
		ar = base.B2i32(L != 2)
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cN+52))) = L
	aU = L
	goto d
bq:
	if N == 0 {
		cR = N
		goto bx
	}
	m.StepsLeft = b - 1
	fe = Fn7970(m, N, ao)
	a = m.M
	b = m.StepsLeft
	aU = L
	goto d
br:
	cO = ff
	goto bs
bt:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(ap == 1) != 0 {
		goto bC
	}
	bL = N
bD:
	fj = m.G1
	if fj == 0 {
		goto bE
	}
bF:
	aN = bL
	goto bu
bC:
	m.StepsLeft = b - 1
	fh = Fn7962(m, 0)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fi = m.G1
	if fi == cP {
		aQ = N
		aR = Z
		aS = ar
		aT = cP
		goto e
	}
	bL = fh
	goto bD
bE:
	fk = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	*(*int32)(unsafe.Add(a, uint32(fk+48))) = bL
	goto bF
bv:
	m.StepsLeft = b - 1
	fm = Fn7968(m, aN, ao, L)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		aQ = aN
		aR = Z
		aS = ar
		aT = 2
		goto e
	}
	cQ = fm
	goto bw
by:
	aU = L
	goto d
bz:
	m.StepsLeft = b - 1
	Fn4095(m, as)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		aQ = as
		aR = aO
		aS = aP
		aT = 3
		goto e
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bO = 0
	fE = m.G1
	if fE == 2 {
		goto bG
	}
	aW = aV
	cT = bO
	cU = bO
bH:
	fM = m.G1
	if fM == 2 {
		goto bI
	}
	aX = bO
bJ:
	fT = m.G1
	if fT == 0 {
		goto bK
	}
	O = cT
	aY = cU
bL:
	fV = m.G1
	cV = 0
	if base.B2i32(fV == cV)|base.B2i32(aX == cV) != 0 {
		goto bM
	}
	aa = aW
bN:
	fY = m.G1
	if fY == 0 {
		goto bO
	}
	aZ = aY
bP:
	f0 = m.G1
	if f0 == 0 {
		goto bQ
	}
	a0 = aa
	a1 = O
bR:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aX == 1) != 0 {
		goto bS
	}
bT:
	f4 = m.G1
	if f4 == 0 {
		goto bU
	}
	au = a0
	ab = a1
bV:
	f5 = m.G1
	if f5 == 0 {
		goto bW
	}
	a2 = au
bX:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(aX == 2) != 0 {
		goto bY
	}
bZ:
	f9 = m.G1
	if f9 == 0 {
		goto b0
	}
	bR = a2
	bS = ab
p:
	ga = m.G1
	if ga == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gk = m.G1
	if gk == 1 {
		f = q
		g = E
		h = r
		i = aV
		j = W
		k = bN
		l = X
		n = ak
		o = 2
		goto a
	}
	cY = cX
	goto L
bG:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 12
	fI = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	fK = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aW = fJ
	cT = fL
	cU = fK
	goto bH
j:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = bW
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bT
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bV
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 12
	cX = 0
	goto q
bI:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	aX = fS
	goto bJ
bK:
	fU = m.G0
	bQ = fU - 32
	m.G0 = bQ
	O = bQ
	aY = bQ + 28
	goto bL
bM:
	m.StepsLeft = b - 1
	fW = Fn5919(m, aW, aY)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		bT = aW
		bU = O
		bV = aY
		bW = 0
		goto j
	}
	aa = fW
	goto bN
bO:
	fZ = *(*int32)(unsafe.Add(a, uint32(O)+28))
	aZ = base.B2i32(fZ == 0)
	goto bP
bQ:
	if aZ != 0 {
		au = aa
		ab = O
		goto bV
	}
	if 4294934527 < uint32(aa) {
		bR = aa
		bS = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aa
	f1 = *(*int32)(unsafe.Add(a, _consts[8]))
	a0 = f1
	a1 = O + 16
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn3986(m, a0, 16976058, a1)
	a = m.M
	b = m.StepsLeft
	cW = 1
	f3 = m.G1
	if f3 == cW {
		bT = a0
		bU = a1
		bV = aZ
		bW = cW
		goto j
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	if uint32(au) < 65536 {
		bR = au
		bS = ab
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au
	f6 = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = f6
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3986(m, a2, 16976111, ab)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		bT = a2
		bU = ab
		bV = aZ
		bW = 2
		goto j
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	m.G0 = bS + 32
	cX = bR & 65535
	goto q
M:
	c1 = 0
	a3 = c1
	a4 = base.B2i32(q < c1)
	goto N
O:
	if a4 != 0 {
		aF = q
		bu = E
		bv = r
		bw = a3
		bx = W
		by = a4
		bz = X
		bA = A
		goto l
	}
	c2 = 2
	if q != 0 {
		goto b2
	}
	ac = a3
	bY = c2
b3:
	if uint32(q) <= uint32(ac) {
		goto b4
	}
	c3 = ac << 2
	gp = *(*int32)(unsafe.Add(a, uint32(c3+E)))
	bZ = c3
	a5 = ac + 1
	b0 = gp
b5:
	if q != a5 {
		aF = q
		bu = E
		bv = r
		bw = bZ
		bx = bY
		by = a5
		bz = b0
		bA = A
		goto l
	}
	Q = 0
	y = bZ
	c = bY
	R = a5
	v = b0
	goto P
b2:
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	ac = 1
	bY = gn
	goto b3
b4:
	bZ = ac
	a5 = ac
	b0 = c2
	goto b5
Q:
	switch q - 1 {
	case 0:
	case 1:
		c7 = q
		b2 = Q
		S = A
		goto ab
	default:
		s = q
		t = Q
		u = A
		goto c
	}
	a6 = base.B2i32(c == 0)
	goto R
S:
	if a6 != 0 {
		a9 = a6
		av = Q
		ad = A
		goto g
	}
	c4 = c & 3
	if c4 != 0 {
		a9 = c4
		av = Q
		ad = A
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	gs = base.B2i32(c5&31 != 8)
	if c5&31 != 8 {
		a9 = gs
		av = Q
		ad = A
		goto g
	}
	a7 = 0
	a8 = 1
	goto T
U:
	m.StepsLeft = b - 1
	gu = Fn524(m, c)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		f = a7
		g = a8
		h = r
		i = y
		j = c
		k = R
		l = v
		n = A
		o = 3
		goto a
	}
	b1 = gu
	goto V
W:
	ba = a9
	goto X
Y:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 4) != 0 {
		goto b6
	}
	c6 = ba
b7:
	bb = c6
	goto Z
b6:
	m.StepsLeft = b - 1
	gA = Fn5894(m, c)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		f = ba
		g = av
		h = r
		i = y
		j = c
		k = R
		l = v
		n = ad
		o = 4
		goto a
	}
	c6 = gA
	goto b7
aa:
	s = bb
	t = base.B2i32(0 < bb)
	u = ad
	goto c
ac:
	bc = c7
	goto ad
ae:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 5) != 0 {
		goto b8
	}
	c8 = bc
b9:
	aw = c8
	goto af
b8:
	m.StepsLeft = b - 1
	gG = Fn5894(m, c)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		f = bc
		g = b2
		h = r
		i = y
		j = c
		k = R
		l = v
		n = S
		o = 5
		goto a
	}
	c8 = gG
	goto b9
ag:
	bd = b2
	goto ah
ai:
	if bd != 0 {
		bf = bd
		ax = S
		goto h
	}
	c9 = v & 3
	if c9 != 0 {
		bf = c9
		ax = S
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	gK = base.B2i32(da&31 != 8)
	if da&31 != 8 {
		bf = gK
		ax = S
		goto h
	}
	be = 1
	goto aj
ak:
	m.StepsLeft = b - 1
	gM = Fn524(m, v)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		f = aw
		g = be
		h = r
		i = y
		j = c
		k = R
		l = v
		n = S
		o = 6
		goto a
	}
	b3 = gM
	goto al
am:
	b4 = bf
	goto an
ao:
	m.StepsLeft = b - 1
	gR = Fn512(m, v)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		f = aw
		g = b4
		h = r
		i = y
		j = c
		k = R
		l = v
		n = ax
		o = 7
		goto a
	}
	db = gR
	goto ap
aq:
	T = R
	goto ar
as:
	dc = 1
	m.StepsLeft = b - 1
	Fn514(m, T, r, 0, dc)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == dc {
		f = s
		g = t
		h = r
		i = y
		j = c
		k = T
		l = v
		n = u
		o = 8
		goto a
	}
	goto at
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b5
	gX = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	dd = 9
	gZ = base.I32_div_u_s(gY*dd+17, dd)
	ae = gZ
	w = b5
	goto av
aw:
	ay = 0
	g1 = m.G1
	if g1 == 2 {
		goto ca
	}
	af = ae
	de = ay
	b6 = ay
	df = ay
	ag = ay
cb:
	hb = m.G1
	if hb == 2 {
		goto cc
	}
	aA = ay
cd:
	hi = m.G1
	if hi == 0 {
		goto ce
	}
	bg = de
	U = df
cf:
	hk = m.G1
	di = 0
	if base.B2i32(hk == di)|base.B2i32(aA == di) != 0 {
		goto cg
	}
	x = b6
ch:
	hn = m.G1
	if hn != 0 {
		goto ci
	}
	ah = base.B2i32(x == 0)
cj:
	ho = m.G1
	if ho == 0 {
		goto ck
	}
	b7 = ah
	aB = U
	aC = ag
cl:
	hq = m.G1
	if hq == 0 {
		goto cm
	}
	b9 = b7
cn:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aA == 1) != 0 {
		goto co
	}
cp:
	ht = m.G1
	if ht == 0 {
		goto cq
	}
	dm = b9
cr:
	hu = m.G1
	hv = m.G1
	if hv != 0 {
		goto cs
	}
	ca = x + 20
	if aC&1 != 0 {
		goto ct
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ca)))
	dn = hw
cu:
	*(*int32)(unsafe.Add(a, uint32(dn))) = af
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	cb = ca
	do = hx & 8
cv:
	if do != 0 {
		goto cw
	}
	dp = 1
cx:
	if dp != 0 {
		goto cy
	}
cz:
	hA = m.G1
	if hA == 0 {
		goto cA
	}
	bi = cb
	bj = aB
	bk = aC
k:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(aA == 3) != 0 {
		goto cB
	}
cC:
	hD = m.G1
	if hD == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hN = m.G1
	if hN == 1 {
		f = s
		g = t
		h = ae
		i = y
		j = c
		k = T
		l = w
		n = u
		o = 9
		goto a
	}
	B = dq
	goto ax
ca:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 20
	g5 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(az)))
	g7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(az)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(az)+8))
	af = g6
	de = g7
	b6 = ha
	df = g8
	ag = g9
	goto cb
f:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = bp
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = af
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = bo
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 20
	dq = 0
	goto r
cc:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	aA = hh
	goto cd
ce:
	hj = *(*int32)(unsafe.Add(a, _consts[11]))
	dg = 1
	if uint32(af) <= uint32(dg) {
		goto cE
	}
	dh = af
cF:
	bg = hj
	U = dh<<2 + 16
	goto cf
cE:
	dh = dg
	goto cF
cg:
	m.StepsLeft = b - 1
	hl = Fn4466(m, bg, U, 17211488)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bl = bg
		bm = b6
		bn = U
		bo = ag
		bp = 0
		goto f
	}
	x = hl
	goto ch
ci:
	ah = bg
	goto cj
ck:
	if ah != 0 {
		bi = ah
		bj = U
		bk = ag
		goto k
	}
	if x&3 != 0 {
		bi = ah
		bj = U
		bk = ag
		goto k
	}
	hp = *(*int32)(unsafe.Add(a, uint32(x)))
	if hp&31 != 12 {
		bi = ah
		bj = U
		bk = ag
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dk = dj & -2
	b7 = dk
	aB = dk
	aC = dj
	goto cl
cm:
	bh = b7
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 17211488 {
		dm = bh
		goto cr
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(bh)+52))
	if b8 != 0 {
		bh = b8
		goto cG
	}
	b9 = b8
	goto cn
co:
	m.StepsLeft = b - 1
	Fn4012(m, aB, 17211488)
	a = m.M
	b = m.StepsLeft
	dl = 1
	hs = m.G1
	if hs == dl {
		bl = b9
		bm = x
		bn = aB
		bo = aC
		bp = dl
		goto f
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	cb = dm
	do = af
	goto cv
ct:
	dn = ca
	goto cu
cw:
	dp = hu
	goto cx
cy:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(aA == 2) != 0 {
		goto cH
	}
cI:
	goto cz
cH:
	m.StepsLeft = b - 1
	Fn8424(m, x)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		bl = cb
		bm = x
		bn = aB
		bo = aC
		bp = 2
		goto f
	}
	goto cI
cA:
	dq = x
	goto r
cB:
	m.StepsLeft = b - 1
	Fn4013(m, x, 16851929)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		bl = bi
		bm = x
		bn = bj
		bo = bk
		bp = 3
		goto f
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if B&3 != 0 {
		cn = s
		co = t
		cp = ae
		cq = y
		bB = B
		cr = T
		cs = w
		ct = u
		goto m
	}
	hP = *(*int32)(unsafe.Add(a, uint32(B)))
	if hP&31 != 12 {
		cn = s
		co = t
		cp = ae
		cq = y
		bB = B
		cr = T
		cs = w
		ct = u
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ds = dr & -2
	bq = dr
	cc = ds
	F = ds
	goto az
aA:
	br = cc
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br == 17211488 {
		dt = br
		goto aF
	}
	cd = *(*int32)(unsafe.Add(a, uint32(br)+52))
	if cd != 0 {
		br = cd
		goto cJ
	}
	ce = cd
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4012(m, F, 17211488)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		f = s
		g = t
		h = bq
		i = ce
		j = B
		k = F
		l = w
		n = u
		o = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	du = B + 20
	if bq&1 == 0 {
		goto cK
	}
	ai = du
cL:
	hW = 1
	*(*uint16)(unsafe.Add(a, uint32(ai)+12)) = uint16(hW)
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = B
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	C = base.I32_extend16_s(dv)
	d = ai
	G = dv
	goto aH
cK:
	hV = *(*int32)(unsafe.Add(a, uint32(du)))
	ai = hV
	goto cL
aI:
	switch G {
	case 0:
		goto cM
	case 1:
		goto s
	case 2:
		goto cN
	case 3:
		goto t
	default:
	}
	switch G - 65533 {
	case 0:
		goto t
	default:
	case 2:
		goto s
	}
cN:
	h3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h3
	if 0 < C {
		goto cO
	}
	dy = -2
cP:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(dy)
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dz = base.B2i32(uint32(ci) < uint32(ch))
	if uint32(ci) < uint32(ch) {
		goto cQ
	}
	aj = ch
cR:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj
	bs = aj << 2
	if bs != 0 {
		goto cS
	}
cT:
	if uint32(aj*9) < 2 {
		V = s
		H = bs
		I = aj
		J = dz
		goto b
	}
	cj = bs
	ck = aj
	cl = dz
	goto aJ
s:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	dx = 0
	cg = base.B2i32(C <= dx)
	if cg == dx {
		goto cU
	}
	h2 = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(h2)
	V = cg
	H = C
	I = G
	J = F
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	dw = 0
	cf = base.B2i32(C <= dw)
	if cf == dw {
		goto cV
	}
	h0 = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(h0)
	V = cf
	H = C
	I = G
	J = F
	goto b
cM:
	hY = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(hY)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	V = s
	H = C
	I = G
	J = F
	goto b
cV:
	hZ = 3
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(hZ)
	V = cf
	H = C
	I = G
	J = F
	goto b
cU:
	h1 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(h1)
	V = cg
	H = C
	I = G
	J = F
	goto b
cO:
	dy = 2
	goto cP
cQ:
	aj = ci
	goto cR
cS:
	dA = 16
	base.MemoryCopy(m, d+dA, w+dA, bs)
	goto cT
aK:
	m.StepsLeft = b - 1
	h5 = Fn522(m, d, u, s)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		f = s
		g = t
		h = cj
		i = d
		j = ck
		k = cl
		l = w
		n = u
		o = 11
		goto a
	}
	dB = h5
	goto aL
aM:
	dC = p + 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dC
	h8 = *(*int32)(unsafe.Add(a, uint32(dC)))
	ix = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p))) = ix
	bt = h8
	goto aN
aO:
	m.StepsLeft = b - 1
	ia = Fn511(m, p)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		f = bt
		g = t
		h = H
		i = d
		j = I
		k = J
		l = w
		n = u
		o = 12
		goto a
	}
	aE = ia
	goto aP
aQ:
	dD = ic
	goto aR
aS:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 13) != 0 {
		goto cW
	}
	dE = aE
cX:
	cm = dE
	goto aT
cW:
	m.StepsLeft = b - 1
	ie = Fn468(m, aE)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		f = bt
		g = t
		h = H
		i = aE
		j = I
		k = J
		l = w
		n = u
		o = 13
		goto a
	}
	dE = ie
	goto cX
aU:
	m.G0 = p + 32
	m.StepsLeft = b
	return cm
aV:
	m.StepsLeft = b - 1
	Fn8594(m, aF, 0, 2)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		f = aF
		g = bu
		h = bv
		i = bw
		j = bx
		k = by
		l = bz
		n = bA
		o = 14
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = b - 1
	Fn4013(m, bB, 16851929)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		f = cn
		g = co
		h = cp
		i = cq
		j = bB
		k = cr
		l = cs
		n = ct
		o = 15
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn484(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, cl, cm, cn, co, cp, t, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var ar, as, bo, K, L, aO, bp, C, d, cz, cA, cB, cC, cD, cE, cF int32
	var D, cG, cH, aP, E, n, cI, bq, br, bs, cJ, cK, aQ, cL, cM, bt int32
	var cN, at, k, cO, ac, cP, cQ, cR, cS, cT, ad, cU, cV, cW, cX, cY int32
	var N, bu, aR, bv, O, cZ, c0, c1, c2, c3, c4, c5, ae, c6, c7, bw int32
	var bx, au, F, c8, by, c9, da, o, db, P, dc, dd, bz, bA, aS, af int32
	var ag, de, av, aT, aU, df, bB, dg, dh, bC, di, dj, aV, dk, bD, dl int32
	var aW, bE, bF, dm, dn, do, aw, ax, ay, dp, dq, dr, az, aA, aB, aC int32
	var aD, ds, dt, du, dv, dw, dx, ah, dy, dz, dA, bG, bH, dB, r, dC int32
	var ai, dD, dE, bI, bJ, aX, aE, Q, dF, aj, bK, aY, aZ, a0, dG, dH int32
	var dI, bL, bM, dJ, bN, dK, G, dL, bO, dM, b, s, l, v, dN, w int32
	var x, dO, dP, dQ, dR, bP, ak, a1, bQ, al, aF, dS, dT, p, aG, dU int32
	var dV, dW, y, z, dX, dY, dZ, bR, am, a2, bS, an, aH, d0, d1, a3 int32
	var bT, a4, A, bU, bV, d2, bW, a5, bX, aI, bY, ao, a6, ap, d3, bZ int32
	var d4, b0, d5, b1, d6, b2, aJ, b3, a7, b4, b5, a8, a9, b6, d7, b7 int32
	var b8, b9, ca, ba, bb, bc, cb, bd, be, H, B, d8, R, aK, d9, cc int32
	var cd, aq, aL, ea, ce, I, bf, J, eb, ec, ed, S, ee, ef, aM, cf int32
	var cg, ch, eg, ci, cj, j, e, f, g, h, i, eh, ck, ei, bg, ej int32
	var ek, el, bh, em, bi, aN, bj, bk, bl, bm, bn, en, eo, ep, T, U int32
	var V, W, X, Y, Z, aa, ab, eq, er, es, et, eu, ev, u, ew, ex int32
	var ey int32
	var ez int64
	q = 0
	cl = m.G1
	if cl == 2 {
		goto l
	}
	ar = l0
	as = q
	bo = q
	K = q
	L = q
	aO = q
	bp = q
	C = q
	d = q
m:
	cz = m.G1
	if cz == 2 {
		goto n
	}
	D = q
o:
	cG = m.G1
	if cG == 0 {
		goto p
	}
	E = bo
	n = bp
q:
	cI = m.G1
	bq = 0
	if base.B2i32(cI == bq)|base.B2i32(D == bq) != 0 {
		goto r
	}
s:
	cK = m.G1
	if cK == 0 {
		goto t
	}
	at = ar
	k = aO
u:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(D == 1) != 0 {
		goto v
	}
	r = as
w:
	dC = m.G1
	if dC != 0 {
		goto x
	}
	ai = r & 3
y:
	dD = m.G1
	if dD == 0 {
		goto z
	}
	aX = ai
	aE = K
	Q = L
A:
	dF = m.G1
	if dF == 0 {
		goto B
	}
	aZ = aX
	a0 = E
C:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(D == 2) != 0 {
		goto D
	}
E:
	dI = m.G1
	if dI == 0 {
		goto F
	}
	bL = aZ
	bM = a0
G:
	dJ = m.G1
	if dJ == 0 {
		goto H
	}
	b = bL
	s = bM
	l = aE
	v = C
I:
	dN = m.G1
	if dN == 0 {
		goto J
	}
	cb = r
	bd = s
	be = l
	H = Q
	B = d
K:
	d8 = m.G1
	if d8 == 0 {
		goto L
	}
	I = cb
	bf = bd
	J = be
M:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(D == 3) != 0 {
		goto N
	}
	S = bf
O:
	ee = m.G1
	if ee == 0 {
		goto P
	}
	cf = I
	cg = S
	ch = J
Q:
	eg = m.G1
	if eg == 0 {
		goto R
	}
S:
	j = b
	e = cf
	f = cg
	g = ch
	h = H
	i = B
a:
	eh = m.G1
	if eh == 0 {
		goto T
	}
	bg = j
U:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(D == 4) != 0 {
		goto V
	}
	bh = bg
W:
	em = m.G1
	if em == 0 {
		goto X
	}
	bi = bh
	aN = e
	bj = f
	bk = g
	bl = h
	bm = v
	bn = i
e:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(D == 5) != 0 {
		goto Y
	}
Z:
	ep = m.G1
	if ep == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 36
	cp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = cq
	as = cx
	bo = cy
	K = cr
	L = cs
	aO = ct
	bp = cu
	C = cv
	d = cw
	goto m
b:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ab
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = aa
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 36
	m.StepsLeft = c
	return 0
n:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	D = cF
	goto o
p:
	cH = m.G0
	aP = cH - 32
	m.G0 = aP
	E = aP + 24
	n = aP
	goto q
r:
	br = 0
	bs = 1
	m.StepsLeft = c - 1
	Fn514(m, E, ar, br, bs)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == bs {
		T = ar
		U = as
		V = E
		W = K
		X = L
		Y = aO
		Z = C
		aa = d
		ab = br
		goto b
	}
	goto s
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aQ
	cL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bt = 9
	cN = base.I32_div_u_s(cM*bt+17, bt)
	at = cN
	k = aQ
	goto u
v:
	ac = 0
	cP = m.G1
	if cP == 2 {
		goto ab
	}
	N = at
	bu = ac
	aR = ac
	bv = ac
	O = ac
ac:
	cZ = m.G1
	if cZ == 2 {
		goto ad
	}
	ae = ac
ae:
	c6 = m.G1
	if c6 == 0 {
		goto af
	}
	au = bu
	F = bv
ag:
	c8 = m.G1
	by = 0
	if base.B2i32(c8 == by)|base.B2i32(ae == by) != 0 {
		goto ah
	}
	o = aR
ai:
	db = m.G1
	if db != 0 {
		goto aj
	}
	P = base.B2i32(o == 0)
ak:
	dc = m.G1
	if dc == 0 {
		goto al
	}
	aS = P
	af = F
	ag = O
am:
	de = m.G1
	if de == 0 {
		goto an
	}
	aU = aS
ao:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ae == 1) != 0 {
		goto ap
	}
aq:
	dh = m.G1
	if dh == 0 {
		goto ar
	}
	bC = aU
as:
	di = m.G1
	dj = m.G1
	if dj != 0 {
		goto at
	}
	aV = o + 20
	if ag&1 != 0 {
		goto au
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aV)))
	bD = dk
av:
	*(*int32)(unsafe.Add(a, uint32(bD))) = N
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	aW = aV
	bE = dl & 8
aw:
	if bE != 0 {
		goto ax
	}
	bF = 1
ay:
	if bF != 0 {
		goto az
	}
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	aw = aW
	ax = af
	ay = ag
d:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ae == 3) != 0 {
		goto aC
	}
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bH = 1
	dB = m.G1
	if dB == bH {
		T = at
		U = as
		V = E
		W = K
		X = L
		Y = k
		Z = C
		aa = d
		ab = bH
		goto b
	}
	r = bG
	goto w
ab:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 20
	cT = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(ad)))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	N = cU
	bu = cV
	aR = cY
	bv = cW
	O = cX
	goto ac
c:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aD
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = N
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aC
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	bG = 0
	goto f
ad:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ae = c5
	goto ae
af:
	c7 = *(*int32)(unsafe.Add(a, _consts[11]))
	bw = 1
	if uint32(N) <= uint32(bw) {
		goto aF
	}
	bx = N
aG:
	au = c7
	F = bx<<2 + 16
	goto ag
aF:
	bx = bw
	goto aG
ah:
	m.StepsLeft = c - 1
	c9 = Fn4466(m, au, F, 17211488)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		az = au
		aA = aR
		aB = F
		aC = O
		aD = 0
		goto c
	}
	o = c9
	goto ai
aj:
	P = au
	goto ak
al:
	if P != 0 {
		aw = P
		ax = F
		ay = O
		goto d
	}
	if o&3 != 0 {
		aw = P
		ax = F
		ay = O
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if dd&31 != 12 {
		aw = P
		ax = F
		ay = O
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bA = bz & -2
	aS = bA
	af = bA
	ag = bz
	goto am
an:
	av = aS
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if av == 17211488 {
		bC = av
		goto as
	}
	aT = *(*int32)(unsafe.Add(a, uint32(av)+52))
	if aT != 0 {
		av = aT
		goto aH
	}
	aU = aT
	goto ao
ap:
	m.StepsLeft = c - 1
	Fn4012(m, af, 17211488)
	a = m.M
	c = m.StepsLeft
	bB = 1
	dg = m.G1
	if dg == bB {
		az = aU
		aA = o
		aB = af
		aC = ag
		aD = bB
		goto c
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aW = bC
	bE = N
	goto aw
au:
	bD = aV
	goto av
ax:
	bF = di
	goto ay
az:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(ae == 2) != 0 {
		goto aI
	}
aJ:
	goto aA
aI:
	m.StepsLeft = c - 1
	Fn8424(m, o)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		az = aW
		aA = o
		aB = af
		aC = ag
		aD = 2
		goto c
	}
	goto aJ
aB:
	bG = o
	goto f
aC:
	m.StepsLeft = c - 1
	Fn4013(m, o, 16851929)
	a = m.M
	c = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		az = aw
		aA = o
		aB = ax
		aC = ay
		aD = 3
		goto c
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ai = at
	goto y
z:
	if ai != 0 {
		bi = ai
		aN = r
		bj = E
		bk = K
		bl = L
		bm = C
		bn = d
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if dE&31 != 12 {
		bi = ai
		aN = r
		bj = E
		bk = K
		bl = L
		bm = C
		bn = d
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bJ = bI & -2
	aX = bJ
	aE = bI
	Q = bJ
	goto A
B:
	aj = aX
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bK = base.B2i32(aj == 17211488)
	if aj == 17211488 {
		bL = aj
		bM = bK
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	if aY != 0 {
		aj = aY
		goto aK
	}
	aZ = aY
	a0 = bK
	goto C
D:
	m.StepsLeft = c - 1
	Fn4012(m, Q, 17211488)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		T = aZ
		U = r
		V = a0
		W = aE
		X = Q
		Y = k
		Z = C
		aa = d
		ab = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bN = r + 20
	if aE&1 == 0 {
		goto aL
	}
	G = bN
aM:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	dL = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+12)) = uint16(dL)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = r
	bO = 16
	dM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b = G
	s = dM
	l = k + bO
	v = G + bO
	goto I
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(bN)))
	G = dK
	goto aM
J:
	if s == 0 {
		goto aN
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < p {
		goto aO
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	z = base.I32_extend16_s(y)
	switch y {
	case 0:
		goto aP
	case 1:
		goto g
	case 2:
		goto aQ
	case 3:
		goto h
	default:
	}
	switch y - 65533 {
	case 0:
		goto h
	default:
	case 2:
		goto g
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if 0 < z {
		goto aR
	}
	bR = -2
aS:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bR)
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bS = base.B2i32(uint32(a2) < uint32(am))
	if uint32(a2) < uint32(am) {
		goto aT
	}
	an = am
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	aH = an << 2
	if aH == 0 {
		j = aH
		e = an
		f = bS
		g = l
		h = am
		i = d
		goto a
	}
	base.MemoryCopy(m, v, l, aH)
	j = aH
	e = an
	f = bS
	g = l
	h = am
	i = d
	goto a
aN:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	x = base.I32_extend16_s(w)
	switch w {
	case 0:
		goto aV
	case 1:
		goto i
	case 2:
		goto aW
	case 3:
		goto j
	default:
	}
	switch w - 65533 {
	case 0:
		goto j
	default:
	case 2:
		goto i
	}
aW:
	dR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dR
	if 0 < x {
		goto aX
	}
	bP = -2
aY:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bP)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bQ = base.B2i32(uint32(a1) < uint32(ak))
	if uint32(a1) < uint32(ak) {
		goto aZ
	}
	al = ak
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	aF = al << 2
	if aF == 0 {
		j = aF
		e = al
		f = bQ
		g = l
		h = ak
		i = d
		goto a
	}
	base.MemoryCopy(m, v, l, aF)
	j = aF
	e = al
	f = bQ
	g = l
	h = ak
	i = d
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < x {
		goto a1
	}
	dT = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dT)
	j = b
	e = w
	f = s
	g = l
	h = x
	i = d
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < x {
		goto a2
	}
	dQ = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dQ)
	j = b
	e = w
	f = s
	g = l
	h = x
	i = d
	goto a
aV:
	dO = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dO)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	j = b
	e = w
	f = s
	g = l
	h = x
	i = d
	goto a
a2:
	dP = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dP)
	j = b
	e = w
	f = s
	g = l
	h = x
	i = d
	goto a
aX:
	bP = 2
	goto aY
aZ:
	al = a1
	goto a0
a1:
	dS = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dS)
	j = b
	e = w
	f = s
	g = l
	h = x
	i = d
	goto a
a3:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	bT = aG - p
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(bT) < uint32(a4) {
		goto a4
	}
	A = a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	bU = int32(*(*int16)(unsafe.Add(a, uint32(k)+12)))
	if bU <= 0 {
		goto a6
	}
	bV = 2
a7:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bV)
	d2 = base.B2i32(A == 0)
	if A == 0 {
		ba = d2
		bb = a4
		bc = a3
		goto k
	}
	bW = A & 3
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 4 <= uint32(A) {
		goto a8
	}
	b3 = a5
	a7 = a3
a9:
	b4 = 2
	b5 = 16
	a8 = a7<<(uint(b4)%32) + b + b5
	a9 = k + b3<<(uint(b4)%32) + b5
	b6 = bW
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = d7
	b7 = 4
	b8 = a8 + b7
	b9 = a9 + b7
	ca = b6 - 1
	if ca != 0 {
		a8 = b8
		a9 = b9
		b6 = ca
		goto ba
	}
	ba = b8
	bb = b9
	bc = a7
k:
	cb = ba
	bd = A
	be = bb
	H = bc
	B = bU
	goto K
aO:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(p) < uint32(aG) {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	dU = int32(*(*int16)(unsafe.Add(a, uint32(k)+12)))
	if !(0 < dU) {
		dW = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dW)
		j = b
		e = p
		f = s
		g = aG
		h = Q
		i = d
		goto a
	}
	dV = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dV)
	j = b
	e = p
	f = s
	g = aG
	h = Q
	i = d
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < z {
		goto bb
	}
	d1 = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d1)
	j = b
	e = p
	f = z
	g = l
	h = y
	i = d
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < z {
		goto bc
	}
	dZ = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dZ)
	j = b
	e = p
	f = z
	g = l
	h = y
	i = d
	goto a
aP:
	dX = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dX)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	j = b
	e = p
	f = z
	g = l
	h = y
	i = d
	goto a
bc:
	dY = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dY)
	j = b
	e = p
	f = z
	g = l
	h = y
	i = d
	goto a
aR:
	bR = 2
	goto aS
aT:
	an = a2
	goto aU
bb:
	d0 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d0)
	j = b
	e = p
	f = z
	g = l
	h = y
	i = d
	goto a
a4:
	A = bT
	goto a5
a6:
	bV = -2
	goto a7
a8:
	bX = 0
	aI = bX
	bY = q
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao = b + aI
	a6 = 16
	ap = aI + (k + a5<<2)
	d3 = *(*int32)(unsafe.Add(a, uint32(ap+a6)))
	*(*int32)(unsafe.Add(a, uint32(ao+a6))) = d3
	bZ = 20
	d4 = *(*int32)(unsafe.Add(a, uint32(ap+bZ)))
	*(*int32)(unsafe.Add(a, uint32(ao+bZ))) = d4
	b0 = 24
	d5 = *(*int32)(unsafe.Add(a, uint32(ap+b0)))
	*(*int32)(unsafe.Add(a, uint32(ao+b0))) = d5
	b1 = 28
	d6 = *(*int32)(unsafe.Add(a, uint32(ap+b1)))
	*(*int32)(unsafe.Add(a, uint32(ao+b1))) = d6
	b2 = aI + a6
	aJ = bY - 4
	if bX-A&-4 != aJ {
		aI = b2
		bY = aJ
		goto bd
	}
	if bW == 0 {
		ba = b2
		bb = ao
		bc = ap
		goto k
	}
	b3 = a5 - aJ
	a7 = 0 - aJ
	goto a9
L:
	R = bd
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if R == 0 {
		cf = R
		cg = R
		ch = be
		goto Q
	}
	aK = R - 1
	d9 = *(*int32)(unsafe.Add(a, uint32(v+aK<<2)))
	if d9 == 0 {
		R = aK
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	cc = 1
	cd = b + 12
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = cc - 1
	aL = cd + 4
	ea = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ea == 0 {
		cc = aq
		cd = aL
		goto bf
	}
	if aq == 0 {
		j = b
		e = aq
		f = aK
		g = aL
		h = H
		i = B
		goto a
	}
	ce = aq + aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	I = aq
	bf = ce
	J = aL
	goto M
N:
	m.StepsLeft = c - 1
	ec = Fn525(m, b, I)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		T = b
		U = I
		V = bf
		W = J
		X = H
		Y = k
		Z = v
		aa = B
		ab = 3
		goto b
	}
	S = ec
	goto O
P:
	if S == 0 {
		j = b
		e = I
		f = S
		g = J
		h = H
		i = B
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = ef << 2
	if aM == 0 {
		j = aM
		e = I
		f = S
		g = J
		h = H
		i = B
		goto a
	}
	base.MemoryCopy(m, v, J, aM)
	j = aM
	e = I
	f = S
	g = J
	h = H
	i = B
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci
	if B <= ci {
		goto bg
	}
	cj = 1
bh:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cj)
	goto S
bg:
	cj = -1
	goto bh
T:
	ck = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ck
	ei = *(*int32)(unsafe.Add(a, uint32(ck)))
	ez = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n))) = ez
	bg = ei
	goto U
V:
	m.StepsLeft = c - 1
	ek = Fn511(m, n)
	a = m.M
	c = m.StepsLeft
	el = m.G1
	if el == 1 {
		T = bg
		U = e
		V = f
		W = g
		X = h
		Y = k
		Z = v
		aa = i
		ab = 4
		goto b
	}
	bh = ek
	goto W
X:
	m.G0 = n + 32
	m.StepsLeft = c
	return bh
Y:
	m.StepsLeft = c - 1
	Fn4013(m, aN, 16851929)
	a = m.M
	c = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		T = bi
		U = aN
		V = bj
		W = bk
		X = bl
		Y = k
		Z = bm
		aa = bn
		ab = 5
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bR, bS, bT, bU, bV, e, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, c, t, A, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, b9, ca, cb, cc, cd, ce, cf, O, cg, aG, aH, aI, P, aJ, aK int32
	var ch, aL, aM, aN, Q, aO, aP, R, S, i, j, l, n, T, U, ci int32
	var aQ, B, V, W, aR, u, X, aS, aT, aU, Y, aV, aW, aX, aY, aZ int32
	var a0, v, Z, a1, d, a2, cj, a3, a4, aa, a5, ck, cl, a6, w, C int32
	var a7, o, a8, cm, cn, co, f, D, a9, ba, bb, bc, bd, be, ab, ac int32
	var bf, bg, bh, bi, ad, E, ae, F, p, af, q, G, cp, H, cq, cr int32
	var bj, cs, ct, cu, ag, cv, bk, bl, cw, bm, bn, ah, r, ai, cx, bo int32
	var bp, cy, x, I, cz, bq, br, y, aj, cA, bs, ak, z, J, bt, cB int32
	var cC, bu, cD, bv, cE, cF, K, al, bw, cG, bx, by, am, cH, k, cI int32
	var L, bz, bA, bB, cJ, an, ao, bC, bD, ap, bE, aq, bF, cK, ar, bG int32
	var as, bH, cL, N, at, bI, bJ, bK, au, cM, av, bL, s, cN, bM, bN int32
	var bO, bP, bQ, cO, cP, cQ, cR, cS, cT, g, cU, cV, cW int32
	h = 0
	bR = m.G1
	if bR == 2 {
		goto k
	}
	c = l0
	t = l1
	A = l2
	aw = h
	ax = h
	ay = h
	az = h
	aA = h
	aB = h
	aC = h
	aD = h
	aE = h
	aF = h
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	O = h
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	R = aw
	S = ax
	i = ay
	j = az
	l = aA
	n = aB
	T = aE
	U = aF
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	F = t
	p = R
	af = S
	q = aC
	G = aD
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	H = F
t:
	cq = m.G1
	if cq == 0 {
		goto u
	}
v:
	cr = m.G1
	bj = 0
	if base.B2i32(cr == bj)|base.B2i32(O == bj) != 0 {
		goto w
	}
x:
	ct = m.G1
	if ct == 0 {
		k = p
		goto b
	}
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	bl = H
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	ah = bl
	r = p
	ai = af
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	bp = ah
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	ak = bp
	z = r
	J = ai
	bt = n
G:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(O == 1) != 0 {
		goto H
	}
	bv = ak
I:
	cE = m.G1
	if cE == 0 {
		goto J
	}
	al = z
	bw = J
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	am = al
d:
	cH = m.G1
	if cH == 0 {
		goto M
	}
N:
	k = am
b:
	cI = m.G1
	if cI == 0 {
		goto O
	}
	bL = k
P:
	s = bL
c:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 52
	bV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bW
	t = b8
	A = bX
	aw = bY
	ax = bZ
	ay = b0
	az = b1
	aA = b2
	aB = b3
	aC = b4
	aD = b5
	aE = b6
	aF = b7
	goto l
e:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bQ
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bP
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = U
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 52
	m.StepsLeft = b
	return 0
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	O = cf
	goto n
o:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = aH * 9
	P = aI + A
	if aG <= P {
		goto R
	}
	if int32(1)<<(uint(t)%32)&98 != 0 {
		goto S
	}
	aJ = 0
T:
	if aJ == 0 {
		goto U
	}
	aM = 0
	aN = aM - P
	Q = aM
V:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = base.I32_div_u_s(Q, int32(9))
	R = aG
	S = base.B2i32(uint32(aO) <= uint32(aP))
	i = aP
	j = Q
	l = aN
	n = aO
	T = aH
	U = aI
	goto p
R:
	aN = 0
	Q = P
	goto V
S:
	aJ = base.B2i32(uint32(t) <= 6)
	goto T
U:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	ch = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ch <= aK {
		goto W
	}
	aL = 1
X:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aL)
	m.StepsLeft = b
	return 0
W:
	aL = -1
	goto X
q:
	if S != 0 {
		s = R
		goto c
	}
	aQ = c + 16
	B = aQ + i<<2
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	W = 1
	aR = j + i*-9
	u = 8 - aR
	if u <= 0 {
		v = W
		goto f
	}
	X = 7
	aS = u & X
	if uint32(X) <= uint32(i*9-j+X) {
		goto Y
	}
	aW = W
Z:
	aX = 0 - aS
	aY = aW
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY * 10
	a0 = aX + 1
	if a0 != 0 {
		aX = a0
		aY = aZ
		goto aa
	}
	v = aZ
f:
	Z = base.I32_div_u_s(V, v)
	a1 = 10
	d = base.I32_div_u_s(Z, a1)
	a2 = base.B2i32(v*Z != V)
	cj = base.I32_rem_u_s(V, v*a1)
	a3 = base.B2i32(cj == 0)
	a4 = i + 1
	if uint32(n) <= uint32(a4) {
		w = a3
		C = a2
		goto g
	}
	aa = i<<2 + c + 20
	a5 = n + (i ^ -1)
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	cl = base.I32_rem_u_s(ck, int32(1000000000))
	if cl == 0 {
		goto ac
	}
	w = 0
	C = 1
g:
	a7 = (n - a4) << 2
	if a7 != 0 {
		goto ad
	}
ae:
	o = d*-10 + Z
	switch t - 1 {
	case 0:
		goto af
	default:
		f = d
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	}
a:
	if u < 0 {
		E = f
		ae = o
		goto h
	}
	D = f
i:
	a9 = 9
	ba = i*a9 - j + a9
	bb = 7
	bc = ba & bb
	if uint32(bb) <= uint32(u) {
		goto al
	}
	bf = D
am:
	bg = bf
	bh = 0 - bc
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = bg * 10
	ad = bh + 1
	if ad != 0 {
		bg = bi
		bh = ad
		goto an
	}
	E = bi
	ae = ad
h:
	F = base.B2i32(uint32(E) < 1000000000)
	p = E
	af = ae
	q = aQ
	G = B
	goto r
Y:
	aT = u & 2147483640
	aU = W
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = aU * 100000000
	aV = aT - 8
	if aV != 0 {
		aT = aV
		aU = Y
		goto ao
	}
	if aS == 0 {
		v = Y
		goto f
	}
	aW = Y
	goto Z
ac:
	a6 = a5 - 1
	if a6 != 0 {
		aa = aa + 4
		a5 = a6
		goto ab
	}
	w = a3
	C = a2
	goto g
ad:
	base.MemoryFill(m, B+4, int32(0), a7)
	goto ae
ak:
	if 6 <= uint32(o) {
		goto ap
	}
	if o != 5 {
		f = d
		goto a
	}
	if C != 0 {
		goto aq
	}
	if aR == 0 {
		goto ar
	}
	f = d + d&1
	goto a
aj:
	if w != 0 {
		f = d
		goto a
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	f = d + int32(uint32(cn)>>15)
	goto a
ai:
	if w != 0 {
		f = d
		goto a
	}
	cm = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	f = d + base.B2i32(0 < cm)
	goto a
ah:
	a8 = 5
	f = d + (C&base.B2i32(o == a8) | base.B2i32(uint32(a8) < uint32(o)))
	goto a
ag:
	f = d + base.B2i32(4 < uint32(o))
	goto a
af:
	f = d + base.B2i32(w == 0)
	goto a
ap:
	f = d + 1
	goto a
aq:
	f = d + 1
	goto a
ar:
	if uint32(j) < 9 {
		D = d
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(B-4)))
	D = d + co&1
	goto i
al:
	bd = D
	be = ba & -8
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = bd * 100000000
	ac = be - 8
	if ac != 0 {
		bd = ab
		be = ac
		goto as
	}
	if bc == 0 {
		E = ab
		ae = ac
		goto h
	}
	bf = ab
	goto am
s:
	if F != 0 {
		bl = F
		goto A
	}
	H = base.B2i32(uint32(j) < 9)
	goto t
u:
	if H != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto v
w:
	m.StepsLeft = b - 1
	Fn536(m, c, i)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		bM = H
		bN = p
		bO = af
		bP = n
		bQ = 0
		goto e
	}
	goto x
z:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + ag
	cv = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if 0 < cv {
		goto at
	}
	bk = -2
au:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bk)
	k = p
	goto b
at:
	bk = 2
	goto au
B:
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	bm = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	bn = bm & 65535
	ah = base.B2i32(3 < uint32(bn))
	r = bn
	ai = bm
	goto C
D:
	if base.B2i32(ah == 0)&base.B2i32(r != 2) != 0 {
		am = r
		goto d
	}
	bo = r - 65533
	switch bo {
	case 0, 2:
		am = r
		goto d
	default:
	}
	bp = bo
	goto E
F:
	x = n
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		al = x
		bw = ai
		goto K
	}
	I = x - 1
	cz = *(*int32)(unsafe.Add(a, uint32(q+I<<2)))
	if cz == 0 {
		x = I
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	bq = 1
	br = c + 12
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = bq - 1
	aj = br + 4
	cA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cA == 0 {
		bq = y
		br = aj
		goto aw
	}
	if y == 0 {
		k = y
		goto b
	}
	bs = y + I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	ak = bs
	z = y
	J = aj
	bt = I
	goto G
H:
	m.StepsLeft = b - 1
	cC = Fn525(m, c, z)
	a = m.M
	b = m.StepsLeft
	bu = 1
	cD = m.G1
	if cD == bu {
		bM = ak
		bN = z
		bO = J
		bP = bt
		bQ = bu
		goto e
	}
	bv = cC
	goto I
J:
	if bv == 0 {
		k = z
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = cF << 2
	if K == 0 {
		k = K
		goto b
	}
	base.MemoryCopy(m, q, J, K)
	k = K
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bx
	if bw <= bx {
		goto ax
	}
	by = 1
ay:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(by)
	k = al
	goto b
ax:
	by = -1
	goto ay
M:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto N
O:
	L = 1
	if l <= 0 {
		s = L
		goto c
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if bz == 1 {
		s = L
		goto c
	}
	if bz == 65535 {
		s = L
		goto c
	}
	bA = 9
	bB = base.I32_div_u_s(l, bA)
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = bB + cJ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	ao = base.I32_rem_u_s(l, bA)
	if ao == 0 {
		s = L
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if U-(j+(A^-1)) != l-bB*9-l {
		goto az
	}
	bJ = bC
	bK = an
aA:
	au = bJ * 10
	if uint32(au) < 1000000000 {
		av = au
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bK + 1
	cM = base.I32_div_u_s(au, int32(1000000000))
	av = cM
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	bL = 1
	goto P
az:
	bD = bC
	ap = an
	bE = ao & 14
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = bD * 10
	if 1000000000 <= uint32(aq) {
		goto aC
	}
	ar = ap
	bG = aq
aD:
	as = bG * 10
	if 1000000000 <= uint32(as) {
		goto aE
	}
	N = as
	at = ar
aF:
	bI = bE - 2
	if bI != 0 {
		bD = N
		ap = at
		bE = bI
		goto aB
	}
	if ao&1 == 0 {
		av = N
		goto j
	}
	bJ = N
	bK = at
	goto aA
aC:
	bF = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	cK = base.I32_div_u_s(aq, int32(1000000000))
	ar = bF
	bG = cK
	goto aD
aE:
	bH = ar + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	cL = base.I32_div_u_s(as, int32(1000000000))
	N = cL
	at = bH
	goto aF
Q:
	m.StepsLeft = b
	return s
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, br, bs, bt, bu, bv, A, bw, bx, by, bz, bA, bB, bC, bD, l int32
	var f, G, aH, aI, aJ, al, am, bE, bF, bG, bH, bI, bJ, bK, p, bL int32
	var bM, an, X, r, q, bN, aK, aL, aM, bO, bP, ao, bQ, bR, aN, aO int32
	var aP, Y, Z, o, bS, aQ, bT, bU, bV, c, bW, B, bX, bY, O, bZ int32
	var aR, b0, b1, b2, ap, b3, aa, b4, b5, b6, aq, b7, aS, b8, b9, P int32
	var ca, aT, cb, cc, cd, ar, ce, ab, cf, cg, ch, as, ci, aU, H, ac int32
	var cj, at, ad, ck, cl, cm, Q, cn, co, cp, cq, au, cr, I, ae, aV int32
	var cs, av, af, ct, cu, cv, R, cw, cx, cy, cz, aw, cA, aW, aX, aY int32
	var cB, aZ, J, S, K, cC, cD, cE, ax, cF, a0, d, ay, cG, a1, L int32
	var e, n, C, T, a2, a3, a4, a5, N, a6, ag, a7, ah, ai, aj, a8 int32
	var az, U, ak, V, W, a9, ba, aA, bb, aB, aC, aD, aE, bc, bd, g int32
	var h, i, j, k, be, D, aF, aG, bf, bg, bh, cH, bi, bj, bk, bl int32
	var bm, bn, bo, cI, cJ, cK, bp, cL, bq, s, cM, t, u, v, w, x int32
	var y, z, cN, cO, cP, cQ, cR, cS, E, cT, cU, cV int32
	F = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	l = l0
	f = l1
	G = l2
	aH = F
	aI = F
	aJ = F
	al = F
	am = F
h:
	bE = m.G1
	if bE == 2 {
		goto i
	}
	p = F
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	X = aH
	r = aI
	q = aJ
l:
	bN = m.G1
	aK = 0
	if base.B2i32(bN == aK)|base.B2i32(p == aK) != 0 {
		goto m
	}
n:
	bP = m.G1
	if bP == 0 {
		goto o
	}
	Y = X
	Z = al
	o = am
p:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
r:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	c = Z
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	B = Y
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	O = B
x:
	bZ = m.G1
	if O != 0 {
		goto y
	}
	aR = 1
z:
	if aR != 0 {
		goto A
	}
	aa = O
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
	aq = aa
D:
	b7 = m.G1
	if b7 == 0 {
		s = aq
		goto c
	}
	aS = aq
E:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	P = aS
G:
	ca = m.G1
	if P != 0 {
		goto H
	}
	aT = 1
I:
	if aT != 0 {
		goto J
	}
	ab = P
K:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 5) != 0 {
		goto L
	}
	as = l
M:
	ci = m.G1
	if ci == 0 {
		goto N
	}
	H = as
	ac = ab
O:
	cj = m.G1
	if cj == 0 {
		goto P
	}
	ad = r
Q:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(p == 6) != 0 {
		goto R
	}
	Q = ac
S:
	cn = m.G1
	if cn == 0 {
		goto T
	}
U:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(p == 7) != 0 {
		goto V
	}
	au = Q
W:
	cr = m.G1
	if cr == 0 {
		s = au
		goto c
	}
	I = H
	ae = au
	aV = ad
X:
	cs = m.G1
	if cs == 0 {
		goto Y
	}
	af = aV
Z:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 8) != 0 {
		goto aa
	}
	R = ae
ab:
	cw = m.G1
	if cw == 0 {
		goto ac
	}
ad:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(p == 9) != 0 {
		goto ae
	}
	aw = R
af:
	cA = m.G1
	if cA == 0 {
		s = aw
		goto c
	}
	aW = I
	aX = aw
	aY = af
ag:
	cB = m.G1
	if cB != 0 {
		goto ah
	}
	aZ = G
ai:
	J = aW
	S = aX
	K = aZ
d:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(p == 10) != 0 {
		goto aj
	}
	ax = S
ak:
	cF = m.G1
	if cF == 0 {
		s = ax
		goto c
	}
	a0 = J
	d = ax
	ay = K
al:
	cG = m.G1
	if cG == 0 {
		goto am
	}
	D = a0
	aF = f
	aG = d
	bf = ay
	bg = c
	bh = o
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
ap:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(p == 11) != 0 {
		goto aq
	}
ar:
	cK = m.G1
	if cK == 0 {
		goto as
	}
at:
	bp = 1
	cL = m.G1
	if cL != 0 {
		goto au
	}
	bq = D<<(uint(bp)%32) | bp
av:
	s = bq
c:
	cM = m.G1
	if cM == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = bw
	f = bD
	G = bx
	aH = by
	aI = bz
	aJ = bA
	al = bB
	am = bC
	goto h
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = z
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = y
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 32
	m.StepsLeft = b
	return 0
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	p = bK
	goto j
k:
	bM = m.G0
	an = bM - 32
	m.G0 = an
	X = an + 24
	r = 0
	q = an
	goto l
m:
	aL = 0
	aM = 1
	m.StepsLeft = b - 1
	Fn514(m, X, l, aL, aM)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == aM {
		t = l
		u = f
		v = X
		w = r
		x = al
		y = am
		z = aL
		goto b
	}
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ao
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aN = bR * 9
	aO = 32
	if uint32(aO) < uint32(aN) {
		goto ax
	}
	aP = aO
ay:
	Y = ao
	Z = aP
	o = q + 24
	goto p
ax:
	aP = aN
	goto ay
q:
	m.StepsLeft = b - 1
	Fn514(m, o, f, Z, 0)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bT = m.G1
	if bT == aQ {
		t = l
		u = f
		v = Y
		w = r
		x = Z
		y = o
		z = aQ
		goto b
	}
	goto r
s:
	bV = *(*int32)(unsafe.Add(a, uint32(q)+28))
	c = bV
	goto t
u:
	if c != 0 {
		a0 = l
		d = Y
		ay = r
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
		aW = l
		aX = B
		aY = r
		goto ag
	case 19:
		aS = B
		goto E
	case 29:
		H = l
		ac = B
		goto O
	case 34:
		I = l
		ae = B
		aV = r
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, _consts[12]))
	O = bY
	goto x
y:
	aR = bZ
	goto z
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(p == 2) != 0 {
		goto az
	}
	ap = O
aA:
	b3 = m.G1
	if b3 == 0 {
		goto aB
	}
aC:
	aa = ap
	goto B
az:
	m.StepsLeft = b - 1
	b1 = Fn7932(m, 16940384, 3)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		t = l
		u = f
		v = O
		w = r
		x = c
		y = o
		z = 2
		goto b
	}
	ap = b1
	goto aA
aB:
	*(*int32)(unsafe.Add(a, _consts[12])) = ap
	goto aC
C:
	m.StepsLeft = b - 1
	b5 = Fn5878(m, l, f, aa)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		t = l
		u = f
		v = aa
		w = r
		x = c
		y = o
		z = 3
		goto b
	}
	aq = b5
	goto D
F:
	b9 = *(*int32)(unsafe.Add(a, _consts[13]))
	P = b9
	goto G
H:
	aT = ca
	goto I
J:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(p == 4) != 0 {
		goto aD
	}
	ar = P
aE:
	ce = m.G1
	if ce == 0 {
		goto aF
	}
aG:
	ab = ar
	goto K
aD:
	m.StepsLeft = b - 1
	cc = Fn7932(m, 16941617, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		t = l
		u = f
		v = P
		w = r
		x = c
		y = o
		z = 4
		goto b
	}
	ar = cc
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[13])) = ar
	goto aG
L:
	m.StepsLeft = b - 1
	cg = Fn5878(m, l, f, ab)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		t = l
		u = f
		v = ab
		w = r
		x = c
		y = o
		z = 5
		goto b
	}
	as = cg
	goto M
N:
	if as&-3 != 0 {
		goto aH
	}
	aU = 0
aI:
	s = aU
	goto c
aH:
	aU = 6
	goto aI
P:
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	if at != 0 {
		J = H
		S = ac
		K = at
		goto d
	}
	ad = at
	goto Q
R:
	m.StepsLeft = b - 1
	cl = Fn7932(m, 16941519, 2)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		t = H
		u = f
		v = ac
		w = ad
		x = c
		y = o
		z = 6
		goto b
	}
	Q = cl
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[14])) = Q
	goto U
V:
	m.StepsLeft = b - 1
	cp = Fn5879(m, H, f, Q)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		t = H
		u = f
		v = Q
		w = ad
		x = c
		y = o
		z = 7
		goto b
	}
	au = cp
	goto W
Y:
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	if av != 0 {
		J = I
		S = ae
		K = av
		goto d
	}
	af = av
	goto Z
aa:
	m.StepsLeft = b - 1
	cu = Fn7932(m, 16941620, 2)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		t = I
		u = f
		v = ae
		w = af
		x = c
		y = o
		z = 8
		goto b
	}
	R = cu
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[15])) = R
	goto ad
ae:
	m.StepsLeft = b - 1
	cy = Fn5879(m, I, f, R)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		t = I
		u = f
		v = R
		w = af
		x = c
		y = o
		z = 9
		goto b
	}
	aw = cy
	goto af
ah:
	aZ = aY
	goto ai
aj:
	m.StepsLeft = b - 1
	cD = Fn5879(m, J, f, K)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		t = J
		u = f
		v = S
		w = K
		x = c
		y = o
		z = 10
		goto b
	}
	ax = cD
	goto ak
am:
	a1 = 999
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if L == 0 {
		g = a1
		h = d
		i = ay
		j = c
		k = o
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if e == 0 {
		g = a1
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
	aF = G - 42
	aG = h
	bf = i
	bg = j
	bh = k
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
	a2 = 0
aS:
	g = a2
	h = d
	i = e
	j = c
	k = T
	goto a
aP:
	T = n
	goto aQ
aR:
	a2 = -1
	goto aS
aK:
	if C < 0 {
		goto aT
	}
	a3 = -1
aU:
	g = a3
	h = d
	i = e
	j = c
	k = n
	goto a
aT:
	a3 = 1
	goto aU
aL:
	a4 = 0
	if e == 1 {
		g = a4
		h = d
		i = e
		j = c
		k = n
		goto a
	}
	if e == 65535 {
		g = a4
		h = d
		i = e
		j = c
		k = n
		goto a
	}
	if 0 < C {
		goto aV
	}
	a5 = 1
aW:
	g = a5
	h = d
	i = e
	j = c
	k = n
	goto a
aV:
	a5 = -1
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
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag < a6 {
		g = N
		h = d
		i = ag
		j = c
		k = n
		goto a
	}
	if a6 < ag {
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
		aB = d
		aC = aj
		aD = c
		aE = n
		goto f
	}
	a8 = 16
	az = c + a8
	U = d + a8
	ak = aj
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(az)))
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
	bb = 1
a4:
	g = bb
	h = U
	i = ak
	j = V
	k = W
	goto a
aY:
	if C <= 0 {
		goto a5
	}
	a7 = -1
a6:
	g = a7
	h = d
	i = ag
	j = c
	k = n
	goto a
a5:
	a7 = 1
	goto a6
f:
	if uint32(ai) <= uint32(ah) {
		goto a7
	}
	if 0 < C {
		goto a8
	}
	bd = 1
a9:
	g = bd
	h = aB
	i = aC
	j = aD
	k = aE
	goto a
aZ:
	aj = ah
	goto a0
a2:
	a9 = 4
	ba = U + a9
	aA = ak - 1
	if aA == 0 {
		aB = ba
		aC = aA
		aD = V
		aE = W
		goto f
	}
	az = az + a9
	U = ba
	ak = aA
	goto a1
a3:
	bb = -1
	goto a4
a7:
	if uint32(ai) < uint32(ah) {
		goto ba
	}
	bc = 0
bb:
	g = bc
	h = aB
	i = aC
	j = aD
	k = aE
	goto a
ba:
	bc = N
	goto bb
a8:
	bd = -1
	goto a9
aO:
	if G == 42 {
		goto bc
	}
	be = 0
bd:
	s = be
	goto c
bc:
	be = 2
	goto bd
ao:
	switch aF {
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
	bn = 0
	if D <= bn {
		goto bj
	}
	bo = bn
bk:
	s = bo
	goto c
bg:
	bl = 0
	if bl < D {
		goto bl
	}
	bm = bl
bm:
	s = bm
	goto c
bh:
	bj = 0
	if bj <= D {
		goto bn
	}
	bk = bj
bo:
	s = bk
	goto c
bf:
	if D != 0 {
		goto bp
	}
	bi = 6
bq:
	s = bi
	goto c
bp:
	bi = 0
	goto bq
bn:
	bk = 6
	goto bo
bl:
	bm = 6
	goto bm
bj:
	bo = 6
	goto bk
aq:
	m.StepsLeft = b - 1
	Fn4006(m, 16973265, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		t = D
		u = aF
		v = aG
		w = bf
		x = bg
		y = bh
		z = 11
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bq = aG
	goto av
aw:
	m.G0 = q + 32
	m.StepsLeft = b
	return s
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cn = Fn968(m, b)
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
	cw = Fn9841(m, ag)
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
	cv = Fn9844(m, ae, ag)
	a = m.M
	c = m.StepsLeft
	B = cv
	goto aE
s:
	be = cE
	goto t
v:
	m.StepsLeft = c - 1
	cG = Fn968(m, b)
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
	cO = Fn968(m, b)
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
	cX = Fn968(m, b)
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
	c5 = Fn9841(m, aC)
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
	c4 = Fn9844(m, aA, aC)
	a = m.M
	c = m.StepsLeft
	E = c4
	goto aM
V:
	bx = 0
	m.StepsLeft = c - 1
	dd = Fn707(m, b, d, bx, bx)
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
	aI = Fn9841(m, 1)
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
	do = Fn9841(m, aO)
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
	dn = Fn9844(m, aM, aO)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto aS
ag:
	bM = 0
	m.StepsLeft = c - 1
	dv = Fn707(m, b, d, bM, bM)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16860642
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16975738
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
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, dJ, dK, dL, dM, dN, q, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, n, j, s, c, h, T, w, ck, P, cl, x, cm int32
	var cn, d1, d2, d3, d4, d5, d6, d7, v, d8, d9, co, cp, ea, eb, cq int32
	var ae, e, k, U, ec, ed, ee, cr, ef, aE, bi, eg, cs, ct, bj, cu int32
	var eh, cv, cw, cx, o, cy, L, aF, ei, ej, aG, ek, af, el, cz, em int32
	var en, ag, eo, cA, bk, ep, aH, cB, bl, bm, bn, bo, eq, aI, cC, cD int32
	var bp, bq, er, br, cE, aJ, cF, es, aK, et, V, bs, eu, ev, cG, ew int32
	var ah, ex, aL, bt, ai, Q, ey, ez, bu, eA, eB, aM, bv, cH, eC, bw int32
	var cI, bx, cJ, eD, cK, cL, cM, l, cN, N, aN, eE, eF, aO, eG, aj int32
	var eH, eI, eJ, ak, eK, cO, by, eL, aP, cP, bz, bA, bB, bC, eM, W int32
	var cQ, cR, bD, bE, eN, aQ, eO, aR, cS, eP, aS, eQ, X, bF, eR, eS int32
	var eT, al, eU, aT, aU, aV, aW, eV, cT, t, y, z, u, eW, bG, cU int32
	var cV, cW, bH, bI, eX, eY, eZ, cX, d, p, f, g, i, e0, cY, cZ int32
	var Y, R, e1, c0, c1, c2, c3, c4, aX, aY, aZ, Z, aa, e2, c5, e3 int32
	var a0, e4, e5, e6, e7, e8, am, e9, fa, fb, fc, fd, an, a1, ao, c6 int32
	var bJ, fe, ff, fg, fh, fi, fj, fk, a2, fl, fm, bK, ap, fn, c7, fo int32
	var fp, a3, fq, fr, fs, aq, a4, ft, c8, fu, fv, c9, fw, bL, fx, bM int32
	var fy, fz, da, fA, fB, fC, fD, fE, bN, bO, bP, bQ, fF, fG, fH, fI int32
	var fJ, fK, ar, fL, fM, fN, fO, fP, fQ, db, a5, fR, dc, ab, A, fS int32
	var dd, fT, a6, fU, fV, fW, fX, fY, as, fZ, f0, f1, f2, f3, at, a7 int32
	var au, de, bR, f4, f5, f6, f7, f8, f9, ga, a8, gb, gc, bS, av, gd int32
	var df, ge, gf, a9, gg, gh, gi, aw, ba, gj, dg, gk, gl, dh, gm, bT int32
	var gn, bU, gp, gq, di, gr, gs, gt, gu, gv, bV, bW, bX, bY, gw, gx int32
	var gy, gz, gA, gB, ax, gC, gD, gE, gF, gG, gH, gI, dj, bb, ac, S int32
	var gJ, gK, gL, gM, gN, gO, bZ, gP, gQ, gR, bc, b0, b1, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, dk, dl, g0, g1, dm, g2, g3, g4, g5, g6, g7 int32
	var g8, b2, g9, ha, hb, dn, hc, ad, hd, do, dp, bd, dq, dr, ds, dt int32
	var he, du, hf, dv, dw, dx, b3, b4, b5, b6, b7, hg, b8, b9, dy, dz int32
	var dA, dB, ca, hh, dC, hi, dD, hj, cb, hk, hl, hm, hn, ho, ay, hp int32
	var hq, hr, hs, ht, az, be, aA, dE, cc, hu, hv, hw, hx, hy, hz, hA int32
	var bf, hB, hC, cd, aB, hD, dF, hE, hF, bg, hG, hH, hI, aC, bh, hJ int32
	var dG, hK, hL, dH, hM, ce, hN, cf, hO, hP, dI, hQ, hR, hS, hT, hU int32
	var cg, ch, ci, cj, hV, hW, hX, hY, hZ, h0, aD, h1, h2, h3, h4, h5 int32
	var B, C, D, E, F, G, H, I, J, K, h6, h7, h8, h9, ia, ib int32
	var r, ic, id, ie int32
	_, _, _ = fA, gr, hQ
	O = 0
	dJ = m.G1
	if dJ == 2 {
		goto q
	}
	n = l0
	j = l1
	s = l2
	c = l3
	h = l4
	T = l5
	w = l6
	ck = O
	P = O
	cl = O
	x = O
	cm = O
	cn = O
r:
	d1 = m.G1
	if d1 == 2 {
		goto s
	}
	v = O
t:
	d8 = m.G1
	if d8 == 0 {
		goto u
	}
	ae = ck
	e = cl
	k = cm
	U = cn
v:
	ec = m.G1
	if ec == 0 {
		goto w
	}
	cv = T
	cw = ae
	cx = P
	o = x
x:
	cy = cv
	L = cw
	aF = cx
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = m.G1
	if ei == 0 {
		goto z
	}
	aG = cy
A:
	ek = m.G1
	if ek == 0 {
		goto B
	}
	af = aG
C:
	el = m.G1
	cz = 0
	if base.B2i32(el == cz)|base.B2i32(v == cz) != 0 {
		goto D
	}
	ag = aF
E:
	eo = m.G1
	if eo == 0 {
		goto F
	}
	cA = af
	bk = ag
G:
	ep = m.G1
	if ep == 0 {
		goto H
	}
	bm = cA
	bn = L
	bo = bk
I:
	eq = m.G1
	if eq == 0 {
		d = bm
		p = bn
		f = bo
		g = e
		i = o
		goto a
	}
	aI = bm
	cC = bn
	cD = bo
J:
	bp = cC
	bq = cD
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = m.G1
	if er == 0 {
		goto L
	}
	V = bp
	bs = bq
M:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(v == 1) != 0 {
		goto N
	}
	ah = bs
O:
	ex = m.G1
	if ex == 0 {
		goto P
	}
	aL = aI
	bt = V
	ai = ah
	Q = o
Q:
	ey = m.G1
	if ey == 0 {
		goto R
	}
	bu = aL
S:
	eA = m.G1
	if eA == 0 {
		goto T
	}
	cK = bu
	cL = bt
	cM = ai
	l = Q
U:
	cN = cK
	N = cL
	aN = cM
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	if eE == 0 {
		goto W
	}
	aO = cN
X:
	eG = m.G1
	if eG == 0 {
		goto Y
	}
	aj = aO
Z:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(v == 2) != 0 {
		goto aa
	}
	ak = aN
ab:
	eK = m.G1
	if eK == 0 {
		goto ac
	}
	cO = aj
	by = ak
ad:
	eL = m.G1
	if eL == 0 {
		goto ae
	}
	bA = cO
	bB = N
	bC = by
af:
	eM = m.G1
	if eM == 0 {
		t = bA
		y = bB
		z = bC
		u = l
		goto c
	}
	W = bA
	cQ = bB
	cR = bC
ag:
	bD = cQ
	bE = cR
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = m.G1
	if eN == 0 {
		goto ai
	}
	X = bD
	bF = bE
aj:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(v == 3) != 0 {
		goto ak
	}
	al = bF
al:
	eU = m.G1
	if eU == 0 {
		goto am
	}
	aT = W
	aU = X
	aV = al
	aW = l
d:
	eV = m.G1
	if eV != 0 {
		goto an
	}
	cT = 2
ao:
	t = cT
	y = aU
	z = aV
	u = aW
c:
	eW = m.G1
	if eW == 0 {
		goto ap
	}
	bH = y
	bI = z
aq:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(v == 4) != 0 {
		goto ar
	}
	cX = e
as:
	d = t
	p = bH
	f = bI
	g = cX
	i = u
a:
	e0 = m.G1
	if e0 == 0 {
		goto at
	}
	Y = w
	R = p
au:
	e1 = m.G1
	if e1 == 0 {
		goto av
	}
	aZ = h
	Z = g
	aa = k
aw:
	e2 = m.G1
	if aZ != 0 {
		goto ax
	}
	c5 = 1
ay:
	if c5 != 0 {
		goto az
	}
aA:
	fQ = m.G1
	if fQ == 0 {
		goto aB
	}
	a5 = aZ
aC:
	fR = m.G1
	if fR == 0 {
		goto aD
	}
	ab = a5
	A = d
aE:
	fS = m.G1
	if ab != 0 {
		goto aF
	}
	dd = 1
aG:
	if dd != 0 {
		goto aH
	}
aI:
	gH = m.G1
	if gH == 0 {
		goto aJ
	}
	bb = n
	ac = R
	S = f
aK:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(v == 7) != 0 {
		goto aL
	}
	ad = ab
aM:
	hd = m.G1
	if hd == 0 {
		goto aN
	}
	dv = bb
	dw = ad
	dx = A
aO:
	b3 = dv
	b4 = dw
	b5 = dx
	b6 = ac
	b7 = S
j:
	hg = m.G1
	if hg == 0 {
		goto aP
	}
	b8 = b3
	b9 = b4
	dy = b5
	dz = b6
	dA = b7
	dB = Z
	ca = aa
aQ:
	hh = m.G1
	if hh == 0 {
		goto aR
	}
	dD = dy
aS:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(v == 8) != 0 {
		goto aT
	}
e:
	h5 = m.G1
	if h5 == 0 {
		goto aU
	}
aV:
	m.StepsLeft = b
	return
q:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 52
	dN = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	dP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(q)+36))
	dX = *(*int32)(unsafe.Add(a, uint32(q)+40))
	dY = *(*int32)(unsafe.Add(a, uint32(q)+44))
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+48))
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = dO
	j = d0
	s = dP
	c = dQ
	h = dR
	T = dS
	w = dT
	ck = dU
	P = dV
	cl = dW
	x = dX
	cm = dY
	cn = dZ
	goto r
b:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = K
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = U
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 52
	m.StepsLeft = b
	return
s:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	v = d7
	goto t
u:
	d9 = m.G0
	co = d9 - 16
	m.G0 = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ea != 0 {
		goto aW
	}
	cq = 1
aX:
	ae = base.B2i32(h != cp)
	e = cq
	k = cp
	U = co
	goto v
aW:
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	cq = eb
	goto aX
w:
	if ae != 0 {
		aL = T
		bt = ae
		ai = P
		Q = x
		goto Q
	}
	if T != 0 {
		d = T
		p = ae
		f = P
		g = e
		i = x
		goto a
	}
	ed = base.B2i32(e == 0)
	if e == 0 {
		d = T
		p = ed
		f = P
		g = e
		i = x
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, _consts[4]))
	if h == ee {
		goto aY
	}
	cu = 1
	eh = base.B2i32(c <= 0)
	if c <= 0 {
		d = cu
		p = eh
		f = P
		g = e
		i = x
		goto a
	}
	cv = cu
	cw = s
	cx = c
	o = s + c
	goto x
aY:
	cr = 1
	ef = base.B2i32(c <= 0)
	if c <= 0 {
		d = cr
		p = ef
		f = P
		g = e
		i = x
		goto a
	}
	aE = s
	bi = c
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if eg < 0 {
		goto a0
	}
	cs = 1
	ct = aE + cs
	bj = bi - cs
	if bj != 0 {
		aE = ct
		bi = bj
		goto aZ
	}
	d = cr
	p = ct
	f = bj
	g = e
	i = x
	goto a
a0:
	d = 2
	p = aE
	f = bi
	g = e
	i = x
	goto a
z:
	ej = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aG = base.B2i32(0 <= ej)
	goto A
B:
	if aG != 0 {
		cA = aG
		bk = aF
		goto G
	}
	af = 3
	goto C
D:
	m.StepsLeft = b - 1
	em = Fn3602(m, L, o, h)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		B = n
		C = h
		D = af
		E = w
		F = L
		G = aF
		H = e
		I = o
		J = k
		K = 0
		goto b
	}
	ag = em
	goto E
F:
	if ag <= 0 {
		d = af
		p = L
		f = ag
		g = e
		i = o
		goto a
	}
	aI = af
	cC = L
	cD = ag
	goto J
H:
	aH = 1
	cB = L + aH
	bl = bk - aH
	if bl != 0 {
		cy = aH
		L = cB
		aF = bl
		goto y
	}
	bm = aH
	bn = cB
	bo = bl
	goto I
L:
	br = bp + bq
	cE = base.B2i32(uint32(br) < uint32(o))
	if cE == 0 {
		goto a1
	}
	aJ = br
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	es = base.B2i32(cF < 0)
	if cF < 0 {
		goto a3
	}
	aK = aJ + 1
	et = base.B2i32(o != aK)
	if o != aK {
		aJ = aK
		goto a2
	}
	d = 2
	p = aK
	f = et
	g = e
	i = o
	goto a
a1:
	d = 2
	p = br
	f = cE
	g = e
	i = o
	goto a
a3:
	V = aJ
	bs = es
	goto M
N:
	m.StepsLeft = b - 1
	ev = Fn3602(m, V, o, h)
	a = m.M
	b = m.StepsLeft
	cG = 1
	ew = m.G1
	if ew == cG {
		B = n
		C = h
		D = aI
		E = w
		F = V
		G = bs
		H = e
		I = o
		J = k
		K = cG
		goto b
	}
	ah = ev
	goto O
P:
	if ah <= 0 {
		d = aI
		p = V
		f = ah
		g = e
		i = o
		goto a
	}
	bp = V
	bq = ah
	goto K
R:
	if aL != 0 {
		t = aL
		y = bt
		z = ai
		u = Q
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, _consts[4]))
	bu = base.B2i32(h != ez)
	goto S
T:
	if bu == 0 {
		goto a4
	}
	cJ = 1
	eD = base.B2i32(c <= 0)
	if c <= 0 {
		t = cJ
		y = eD
		z = ai
		u = Q
		goto c
	}
	cK = cJ
	cL = s
	cM = c
	l = s + c
	goto U
a4:
	eB = base.B2i32(c <= 0)
	if c <= 0 {
		t = 1
		y = eB
		z = ai
		u = Q
		goto c
	}
	aM = s
	bv = c
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	eC = base.B2i32(cH < 0)
	if cH < 0 {
		aT = eC
		aU = aM
		aV = bv
		aW = Q
		goto d
	}
	bw = 1
	cI = aM + bw
	bx = bv - bw
	if bx != 0 {
		aM = cI
		bv = bx
		goto a5
	}
	t = bw
	y = cI
	z = bx
	u = Q
	goto c
W:
	eF = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aO = base.B2i32(0 <= eF)
	goto X
Y:
	if aO != 0 {
		cO = aO
		by = aN
		goto ad
	}
	aj = 3
	goto Z
aa:
	m.StepsLeft = b - 1
	eI = Fn3602(m, N, l, h)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		B = n
		C = h
		D = aj
		E = w
		F = N
		G = aN
		H = e
		I = l
		J = k
		K = 2
		goto b
	}
	ak = eI
	goto ab
ac:
	if ak <= 0 {
		t = aj
		y = N
		z = ak
		u = l
		goto c
	}
	W = aj
	cQ = N
	cR = ak
	goto ag
ae:
	aP = 1
	cP = N + aP
	bz = by - aP
	if bz != 0 {
		cN = aP
		N = cP
		aN = bz
		goto V
	}
	bA = aP
	bB = cP
	bC = bz
	goto af
ai:
	aQ = bD + bE
	eO = base.B2i32(uint32(l) <= uint32(aQ))
	if uint32(l) <= uint32(aQ) {
		aT = W
		aU = aQ
		aV = eO
		aW = l
		goto d
	}
	aR = aQ
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	eP = base.B2i32(cS < 0)
	if cS < 0 {
		goto a7
	}
	aS = aR + 1
	eQ = base.B2i32(l != aS)
	if l != aS {
		aR = aS
		goto a6
	}
	aT = W
	aU = aS
	aV = eQ
	aW = l
	goto d
a7:
	X = aR
	bF = eP
	goto aj
ak:
	m.StepsLeft = b - 1
	eS = Fn3602(m, X, l, h)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		B = n
		C = h
		D = W
		E = w
		F = X
		G = bF
		H = e
		I = l
		J = k
		K = 3
		goto b
	}
	al = eS
	goto al
am:
	if al <= 0 {
		t = W
		y = X
		z = al
		u = l
		goto c
	}
	bD = X
	bE = al
	goto ah
an:
	cT = aT
	goto ao
ap:
	if e != 0 {
		d = t
		p = y
		f = z
		g = e
		i = u
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	cU = base.B2i32(t != 1)
	if t != 1 {
		cW = bG
		goto k
	}
	cV = base.B2i32(bG == k)
	if bG == k {
		cW = cV
		goto k
	}
	d = 1
	p = cV
	f = cU
	g = 0
	i = u
	goto a
k:
	bH = cW
	bI = cU
	goto aq
ar:
	m.StepsLeft = b - 1
	eY = Fn902(m, j)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		B = n
		C = h
		D = t
		E = w
		F = bH
		G = bI
		H = e
		I = u
		J = k
		K = 4
		goto b
	}
	cX = eY
	goto as
at:
	cY = 0
	cZ = base.B2i32(w == cY)
	if cZ == cY {
		goto a8
	}
a9:
	Y = base.B2i32(d == 1)
	R = cZ
	goto au
a8:
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	goto a9
av:
	if Y != 0 {
		goto l
	}
	if h == k {
		goto l
	}
	if g != 1 {
		b8 = n
		b9 = h
		dy = d
		dz = R
		dA = f
		dB = g
		ca = k
		goto aQ
	}
l:
	switch g {
	case 0:
		aX = g
		aY = k
		goto f
	case 1:
		goto ba
	case 2:
		goto bb
	default:
	}
	c3 = 0
	if c <= c3 {
		goto bc
	}
	c4 = c3
bd:
	aX = c4
	aY = k
f:
	aZ = base.B2i32(0 <= c)
	Z = aX
	aa = aY
	goto aw
bb:
	c1 = 2
	if uint32(d-1) < uint32(c1) {
		goto be
	}
	c2 = d
bf:
	aX = c2
	aY = k
	goto f
ba:
	if d == 1 {
		goto bg
	}
	c0 = h
bh:
	aX = d
	aY = c0
	goto f
bg:
	c0 = k
	goto bh
be:
	c2 = c1
	goto bf
bc:
	c4 = g
	goto bd
ax:
	c5 = e2
	goto ay
az:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(v == 5) != 0 {
		goto bi
	}
bj:
	fP = m.G1
	if fP == 0 {
		goto e
	}
	goto aA
bi:
	a0 = 0
	e4 = m.G1
	if e4 == 2 {
		goto bk
	}
	an = n
	a1 = 16965373
	ao = a0
	c6 = a0
	bJ = a0
bl:
	fe = m.G1
	if fe == 2 {
		goto bm
	}
	a2 = a0
bn:
	fl = m.G1
	if fl == 0 {
		goto bo
	}
	ap = c6
bp:
	fn = m.G1
	c7 = 0
	if base.B2i32(fn == c7)|base.B2i32(a2 == c7) != 0 {
		goto bq
	}
	a3 = a1
br:
	fq = m.G1
	if fq == 0 {
		goto bs
	}
	aq = ao
	a4 = bJ
bt:
	ft = m.G1
	if aq != 0 {
		goto bu
	}
	c8 = 1
bv:
	if c8 != 0 {
		goto bw
	}
	bM = aq
bx:
	fy = m.G1
	if fy == 0 {
		goto by
	}
bz:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(a2 == 2) != 0 {
		goto bA
	}
bB:
	fC = m.G1
	if fC == 0 {
		goto bC
	}
m:
	fO = m.G1
	if fO == 1 {
		B = n
		C = aZ
		D = d
		E = Y
		F = R
		G = f
		H = Z
		I = i
		J = aa
		K = 5
		goto b
	}
	goto bj
bk:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 20
	e8 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(am)))
	fa = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(am)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = e9
	a1 = fd
	ao = fa
	c6 = fb
	bJ = fc
	goto bl
g:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bQ
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bP
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 20
	goto m
bm:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	a2 = fk
	goto bn
bo:
	fm = m.G0
	bK = fm - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = ao
	ap = bK
	goto bp
bq:
	m.StepsLeft = b - 1
	fo = Fn7441(m, a1, ao)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		bN = a1
		bO = ao
		bP = bJ
		bQ = 0
		goto g
	}
	a3 = fo
	goto br
bs:
	fr = *(*int32)(unsafe.Add(a, uint32(an)+256))
	fs = *(*int32)(unsafe.Add(a, _consts[16]))
	aq = fs
	a4 = fr
	goto bt
bu:
	c8 = ft
	goto bv
bw:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(a2 == 1) != 0 {
		goto bD
	}
	bL = aq
bE:
	fx = m.G1
	if fx == 0 {
		goto bF
	}
bG:
	bM = bL
	goto bx
bD:
	m.StepsLeft = b - 1
	fv = Fn7932(m, 16823963, 13)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fw = m.G1
	if fw == c9 {
		bN = a3
		bO = aq
		bP = a4
		bQ = c9
		goto g
	}
	bL = fv
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[16])) = bL
	goto bG
by:
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3
	goto bz
bA:
	da = 1
	m.StepsLeft = b - 1
	fA = Fn8618(m, a4, bM, da, ap)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == da {
		bN = a3
		bO = bM
		bP = a4
		bQ = 2
		goto g
	}
	goto bB
bC:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(an)+240)))
	fE = fD | 4096
	*(*uint16)(unsafe.Add(a, uint32(an)+240)) = uint16(fE)
	m.G0 = ap + 16
	goto m
aB:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	a5 = base.B2i32(c == db)
	goto aC
aD:
	if a5 != 0 {
		b3 = n
		b4 = a5
		b5 = d
		b6 = R
		b7 = f
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = base.B2i32(dc <= c^2147483647)
	A = dc
	goto aE
aF:
	dd = fS
	goto aG
aH:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(v == 6) != 0 {
		goto bH
	}
bI:
	gG = m.G1
	if gG == 0 {
		b3 = n
		b4 = ab
		b5 = A
		b6 = R
		b7 = f
		goto j
	}
	goto aI
bH:
	a6 = 0
	fU = m.G1
	if fU == 2 {
		goto bJ
	}
	at = n
	a7 = 16862285
	au = a6
	de = a6
	bR = a6
bK:
	f4 = m.G1
	if f4 == 2 {
		goto bL
	}
	a8 = a6
bM:
	gb = m.G1
	if gb == 0 {
		goto bN
	}
	av = de
bO:
	gd = m.G1
	df = 0
	if base.B2i32(gd == df)|base.B2i32(a8 == df) != 0 {
		goto bP
	}
	a9 = a7
bQ:
	gg = m.G1
	if gg == 0 {
		goto bR
	}
	aw = au
	ba = bR
bS:
	gj = m.G1
	if aw != 0 {
		goto bT
	}
	dg = 1
bU:
	if dg != 0 {
		goto bV
	}
	bU = aw
bW:
	gp = m.G1
	if gp == 0 {
		goto bX
	}
bY:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(a8 == 2) != 0 {
		goto bZ
	}
b0:
	gt = m.G1
	if gt == 0 {
		goto b1
	}
n:
	gF = m.G1
	if gF == 1 {
		B = n
		C = ab
		D = A
		E = Y
		F = R
		G = f
		H = Z
		I = i
		J = aa
		K = 6
		goto b
	}
	goto bI
bJ:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(as)))
	f0 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = fZ
	a7 = f3
	au = f0
	de = f1
	bR = f2
	goto bK
h:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = bY
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bX
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 20
	goto n
bL:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	a8 = ga
	goto bM
bN:
	gc = m.G0
	bS = gc - 16
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = au
	av = bS
	goto bO
bP:
	m.StepsLeft = b - 1
	ge = Fn7441(m, a7, au)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		bV = a7
		bW = au
		bX = bR
		bY = 0
		goto h
	}
	a9 = ge
	goto bQ
bR:
	gh = *(*int32)(unsafe.Add(a, uint32(at)+256))
	gi = *(*int32)(unsafe.Add(a, _consts[16]))
	aw = gi
	ba = gh
	goto bS
bT:
	dg = gj
	goto bU
bV:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(a8 == 1) != 0 {
		goto b2
	}
	bT = aw
b3:
	gn = m.G1
	if gn == 0 {
		goto b4
	}
b5:
	bU = bT
	goto bW
b2:
	m.StepsLeft = b - 1
	gl = Fn7932(m, 16823963, 13)
	a = m.M
	b = m.StepsLeft
	dh = 1
	gm = m.G1
	if gm == dh {
		bV = a9
		bW = aw
		bX = ba
		bY = dh
		goto h
	}
	bT = gl
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[16])) = bT
	goto b5
bX:
	*(*int32)(unsafe.Add(a, uint32(av))) = a9
	goto bY
bZ:
	di = 1
	m.StepsLeft = b - 1
	gr = Fn8618(m, ba, bU, di, av)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == di {
		bV = a9
		bW = bU
		bX = ba
		bY = 2
		goto h
	}
	goto b0
b1:
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(at)+240)))
	gv = gu | 4096
	*(*uint16)(unsafe.Add(a, uint32(at)+240)) = uint16(gv)
	m.G0 = av + 16
	goto n
aJ:
	gI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dj = c + A
	bb = dj + 1
	ac = dj
	S = gI
	goto aK
aL:
	gK = m.G1
	if gK == 2 {
		goto b6
	}
	bc = S
	b0 = bb
	b1 = 1
b7:
	gS = m.G1
	gT = m.G1
	if gT == 2 {
		goto b8
	}
	dk = 0
b9:
	if base.B2i32(gS == 0)|base.B2i32(dk == 0) != 0 {
		goto ca
	}
	dm = bc
cb:
	g2 = m.G1
	if g2 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hc = m.G1
	if hc == 1 {
		B = bb
		C = ab
		D = A
		E = Y
		F = ac
		G = S
		H = Z
		I = i
		J = aa
		K = 7
		goto b
	}
	ad = dn
	goto aM
b6:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 12
	gO = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	gQ = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	bc = gP
	b0 = gQ
	b1 = gR
	goto b7
cd:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = dl
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bc
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b1
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 12
	dn = 0
	goto o
b8:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dk = gZ
	goto b9
ca:
	dl = 0
	m.StepsLeft = b - 1
	g0 = Fn4606(m, bc, b0, b1, dl)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		goto cd
	}
	dm = g0
	goto cb
cc:
	dn = dm
	goto o
aN:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	if c != 0 {
		goto ce
	}
	ds = ad
	dt = A
cf:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	he = *(*int32)(unsafe.Add(a, uint32(j)+12))
	du = ac + he
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(hf)
	dv = du
	dw = ds
	dx = dt
	goto aO
ce:
	do = -1
	if uint32(A+S) < uint32(s) {
		goto cg
	}
	dp = s - S
ch:
	if uint32(s) < uint32(S) {
		goto ci
	}
	bd = dp
cj:
	dq = bd + ad
	if bd == -1 {
		goto ck
	}
	dr = dq
cl:
	base.MemoryCopy(m, ad+A, dr, c)
	ds = dq
	dt = bd
	goto cf
cg:
	dp = do
	goto ch
ci:
	bd = do
	goto cj
ck:
	dr = s
	goto cl
aP:
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aa
	goto e
aR:
	dC = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	dD = dC
	goto aS
aT:
	cb = 0
	hk = m.G1
	if hk == 2 {
		goto cm
	}
	az = b8
	be = 16814548
	aA = U
	dE = cb
	cc = cb
cn:
	hu = m.G1
	if hu == 2 {
		goto co
	}
	bf = cb
cp:
	hB = m.G1
	if hB == 0 {
		goto cq
	}
	aB = dE
cr:
	hD = m.G1
	dF = 0
	if base.B2i32(hD == dF)|base.B2i32(bf == dF) != 0 {
		goto cs
	}
	bg = be
ct:
	hG = m.G1
	if hG == 0 {
		goto cu
	}
	aC = aA
	bh = cc
cv:
	hJ = m.G1
	if aC != 0 {
		goto cw
	}
	dG = 1
cx:
	if dG != 0 {
		goto cy
	}
	cf = aC
cz:
	hO = m.G1
	if hO == 0 {
		goto cA
	}
cB:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(bf == 2) != 0 {
		goto cC
	}
cD:
	hS = m.G1
	if hS == 0 {
		goto cE
	}
p:
	h4 = m.G1
	if h4 == 1 {
		B = b8
		C = b9
		D = dD
		E = Y
		F = dz
		G = dA
		H = dB
		I = i
		J = ca
		K = 8
		goto b
	}
	goto e
cm:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 20
	ho = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(ay)))
	hq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = hp
	be = ht
	aA = hq
	dE = hr
	cc = hs
	goto cn
i:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = cj
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = ci
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 20
	goto p
co:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	bf = hA
	goto cp
cq:
	hC = m.G0
	cd = hC - 16
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aA
	aB = cd
	goto cr
cs:
	m.StepsLeft = b - 1
	hE = Fn7441(m, be, aA)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		cg = be
		ch = aA
		ci = cc
		cj = 0
		goto i
	}
	bg = hE
	goto ct
cu:
	hH = *(*int32)(unsafe.Add(a, uint32(az)+256))
	hI = *(*int32)(unsafe.Add(a, _consts[16]))
	aC = hI
	bh = hH
	goto cv
cw:
	dG = hJ
	goto cx
cy:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(bf == 1) != 0 {
		goto cF
	}
	ce = aC
cG:
	hN = m.G1
	if hN == 0 {
		goto cH
	}
cI:
	cf = ce
	goto cz
cF:
	m.StepsLeft = b - 1
	hL = Fn7932(m, 16823963, 13)
	a = m.M
	b = m.StepsLeft
	dH = 1
	hM = m.G1
	if hM == dH {
		cg = bg
		ch = aC
		ci = bh
		cj = dH
		goto i
	}
	ce = hL
	goto cG
cH:
	*(*int32)(unsafe.Add(a, _consts[16])) = ce
	goto cI
cA:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bg
	goto cB
cC:
	dI = 1
	m.StepsLeft = b - 1
	hQ = Fn8618(m, bh, cf, dI, aB)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == dI {
		cg = bg
		ch = cf
		ci = bh
		cj = 2
		goto i
	}
	goto cD
cE:
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(az)+240)))
	hU = hT | 4096
	*(*uint16)(unsafe.Add(a, uint32(az)+240)) = uint16(hU)
	m.G0 = aB + 16
	goto p
aU:
	m.G0 = U + 16
	goto aV
}
func Fn1965(m *base.Module, l0 int32) int32 {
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
	dc = Fn1662(m, Z)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[17]))
	aw = base.B2i32(dQ == 0)
	goto an
ao:
	if aw != 0 {
		ca = aw
		a7 = V
		goto au
	}
	dS = *(*int32)(unsafe.Add(a, _consts[18]))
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
	dX = 18697960
	b6 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = b6 - a6
	dY = 18697996
	dZ = *(*int32)(unsafe.Add(a, _consts[20]))
	b7 = dZ - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = b7
	b8 = b7
	b9 = b6
	goto at
av:
	d1 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	ep = *(*int32)(unsafe.Add(a, _consts[17]))
	aJ = base.B2i32(ep == 0)
	goto aZ
a0:
	if aJ != 0 {
		cw = aJ
		goto a6
	}
	er = *(*int32)(unsafe.Add(a, _consts[18]))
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
	ew = 18697960
	ex = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ex - bi
	ey = 18697996
	ez = *(*int32)(unsafe.Add(a, _consts[20]))
	cu = ez - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = cu
	cv = cu
	goto a5
a7:
	eB = *(*int32)(unsafe.Add(a, _consts[21]))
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
func Fn2025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cU = Fn1893(m, c, t, S, S, S, u, A, v, S, S)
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
	Fn1998(m, c, 0)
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
	dd = *(*int32)(unsafe.Add(a, _consts[17]))
	ap = base.B2i32(dd == 0)
	goto O
P:
	if ap != 0 {
		bI = ap
		aX = ad
		goto V
	}
	df = *(*int32)(unsafe.Add(a, _consts[18]))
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
	dk = 18697960
	bE = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = bE - aW
	dl = 18697996
	dm = *(*int32)(unsafe.Add(a, _consts[20]))
	bF = dm - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = bF
	bG = bF
	bH = bE
	goto U
W:
	do = *(*int32)(unsafe.Add(a, _consts[21]))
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
	b5 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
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
	d1 = *(*int32)(unsafe.Add(a, _consts[17]))
	aH = base.B2i32(d1 == 0)
	goto aV
aW:
	if aH != 0 {
		cf = aH
		ba = P
		goto a2
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[18]))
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
	d8 = 18697960
	d9 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = d9 - a9
	ea = 18697996
	eb = *(*int32)(unsafe.Add(a, _consts[20]))
	cd = eb - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = cd
	ce = cd
	goto a1
a3:
	ed = *(*int32)(unsafe.Add(a, _consts[21]))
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
	eh = *(*int32)(unsafe.Add(a, _consts[17]))
	aK = base.B2i32(eh == 0)
	goto a9
ba:
	if aK != 0 {
		cj = aK
		ck = C
		goto bg
	}
	ej = *(*int32)(unsafe.Add(a, _consts[18]))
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
	eo = 18697960
	ep = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ep - bc
	eq = 18697996
	er = *(*int32)(unsafe.Add(a, _consts[20]))
	ch = er - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = ch
	ci = ch
	goto bf
bh:
	et = *(*int32)(unsafe.Add(a, _consts[21]))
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
func Fn2089(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bV, bW, bX, bY, bZ, k, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var w, p, aP, aQ, aR, aS, aT, aU, aV, b9, ca, cb, cc, cd, ce, cf int32
	var I, cg, ch, aW, aX, aY, aZ, a0, a1, f, t, Q, R, J, av, aw int32
	var ci, a2, a3, a4, a5, S, ax, cj, a6, ck, cl, T, a7, cm, cn, co int32
	var cp, a8, K, a9, ba, cq, cr, bb, cs, ay, ct, az, cu, U, cv, V int32
	var W, cw, cx, cy, X, aA, cz, cA, cB, cC, cD, cE, g, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, bc, q, aB, bd, be, bf, bg, bh, x int32
	var aC, cP, cQ, cR, cS, cT, cU, cV, u, cW, cX, bi, cY, cZ, c0, c1 int32
	var c2, Y, d, Z, L, aa, ab, c3, bj, bk, c4, c5, ac, c6, bl, c7 int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, l, h, aD, bw, aE, e int32
	var r, i, c8, c9, ad, da, ae, db, bx, dc, dd, by, de, bz, df, af int32
	var ag, ah, dg, dh, di, ai, dj, aj, s, dk, bA, dl, dm, aF, bB, bC int32
	var dn, aG, n, aH, do, bD, dp, ak, N, dq, dr, ds, bE, aI, dt, bF int32
	var bG, bH, bI, du, bJ, bK, bL, bM, al, aJ, aK, am, dv, dw, dx, bN int32
	var y, bO, aL, an, dy, bP, v, ao, dz, dA, bQ, bR, O, dB, dC, aM int32
	var dD, dE, aN, dF, aO, dG, dH, bS, P, dI, z, A, B, C, D, E int32
	var F, G, H, dJ, dK, dL, dM, dN, dO, j, dP, dQ, dR, bT, dS, bU int32
	var ap, dT, aq, ar, as, at, au, dU, dV, dW, dX, dY, dZ, o, d0, d1 int32
	var d2 int32
	c = 0
	bV = m.G1
	if bV == 2 {
		goto g
	}
	w = l0
	p = l1
	aP = c
	aQ = c
	aR = c
	aS = c
	aT = c
	aU = c
	aV = c
h:
	b9 = m.G1
	if b9 == 2 {
		goto i
	}
	I = c
j:
	cg = m.G1
	if cg == 0 {
		goto k
	}
	f = aP
	t = aQ
	Q = aR
	R = aS
	J = aT
	av = aU
	aw = aV
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	S = w
	ax = Q
n:
	cj = m.G1
	a6 = 0
	if base.B2i32(cj == a6)|base.B2i32(I == a6) != 0 {
		goto o
	}
p:
	cl = m.G1
	if cl == 0 {
		ap = S
		goto d
	}
	T = S
	a7 = ax
q:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(p)+28))
	a8 = co + cp
	K = a8
	a9 = base.B2i32(R != a8)
s:
	if a9 != 0 {
		goto t
	}
	ba = 1
u:
	if ba != 0 {
		goto v
	}
	az = T
w:
	cu = m.G1
	if cu != 0 {
		goto x
	}
	U = base.B2i32(uint32(av+4) <= uint32(aw))
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
	V = az
	W = p
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(I == 2) != 0 {
		goto B
	}
C:
	cy = m.G1
	if cy == 0 {
		ap = V
		goto d
	}
	X = V
	aA = W
D:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(I == 3) != 0 {
		goto E
	}
	bU = X
F:
	ap = bU
d:
	dT = m.G1
	if dT == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 36
	bZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = b0
	p = b8
	aP = b1
	aQ = b2
	aR = b3
	aS = b4
	aT = b5
	aU = b6
	aV = b7
	goto h
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = au
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aw
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 36
	m.StepsLeft = b
	return 0
i:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	I = cf
	goto j
k:
	ch = m.G0
	aW = ch - 32
	m.G0 = aW
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	aY = *(*int32)(unsafe.Add(a, uint32(w)+40))
	aZ = aX + aY
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+116))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+60))
	f = aW
	t = a0
	Q = base.B2i32(uint32(a1) < uint32(aZ))
	R = aX
	J = aY
	av = aZ
	aw = a1
	goto l
m:
	if Q == 0 {
		goto H
	}
	a5 = Q
I:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 83550
	*(*int32)(unsafe.Add(a, uint32(f))) = 16837980
	S = 11
	ax = a5
	goto n
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+18)))
	a4 = base.B2i32(uint32(a2+a3) <= uint32(J))
	if uint32(a2+a3) <= uint32(J) {
		T = w
		a7 = a4
		goto q
	}
	a5 = a4
	goto I
o:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912702, f)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aq = S
		ar = p
		as = t
		at = ax
		au = 0
		goto b
	}
	goto p
r:
	K = a7
	a9 = R
	goto s
t:
	ba = cm
	goto u
v:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(I == 1) != 0 {
		goto J
	}
	ay = T
K:
	ct = m.G1
	if ct == 0 {
		ap = ay
		goto d
	}
	az = ay
	goto w
J:
	m.StepsLeft = b - 1
	cr = Fn2118(m, t, J, p, 0, K)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cs = m.G1
	if cs == bb {
		aq = T
		ar = p
		as = t
		at = K
		au = bb
		goto b
	}
	ay = cr
	goto K
x:
	U = t
	goto y
z:
	if U != 0 {
		X = az
		aA = p
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 83560
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16837980
	V = 11
	W = f + 16
	goto A
B:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912702, W)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aq = V
		ar = W
		as = U
		at = K
		au = 2
		goto b
	}
	goto C
E:
	cA = m.G1
	if cA == 2 {
		goto L
	}
	bc = 0
	q = X
	aB = c
	bd = c
	be = c
	bf = c
	bg = c
	bh = c
	x = aA
	aC = c
M:
	cP = m.G1
	if cP == 2 {
		goto N
	}
	u = c
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	Y = bc
	d = bd
	Z = be
	L = bf
	aa = bg
	ab = bh
Q:
	c3 = m.G1
	bj = 0
	if base.B2i32(c3 == bj)|base.B2i32(u == bj) != 0 {
		goto R
	}
	ac = Y
S:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	br = ac
	bs = q
	bt = Z
	bu = L
	bv = aa
	l = ab
	h = aC
U:
	aD = br
	bw = bs
	aE = aB
	e = bt
	r = bu
	i = bv
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = m.G1
	if c8 == 0 {
		goto W
	}
	ad = bw
X:
	da = m.G1
	if da == 0 {
		goto Y
	}
	ae = aD
Z:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(u == 1) != 0 {
		goto aa
	}
ab:
	dd = m.G1
	if dd == 0 {
		P = ae
		goto c
	}
	by = ae
ac:
	de = m.G1
	if de == 0 {
		goto ad
	}
	af = by
	ag = ad
	ah = aE
ae:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(u == 2) != 0 {
		goto af
	}
	ai = af
ag:
	dj = m.G1
	if dj == 0 {
		goto ah
	}
	aG = ai
	n = ag
	aH = ah
ai:
	do = m.G1
	if do == 0 {
		goto aj
	}
	ak = aG
	N = aH
ak:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(u == 3) != 0 {
		goto al
	}
am:
	ds = m.G1
	if ds == 0 {
		y = ak
		bO = N
		aL = e
		an = r
		goto an
	}
	bE = ak
	aI = N
ao:
	dt = m.G1
	if dt == 0 {
		goto ap
	}
	al = bE
	aJ = aI
	aK = e
	am = r
aq:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(u == 4) != 0 {
		goto ar
	}
	bN = al
as:
	y = bN
	bO = aJ
	aL = aK
	an = am
an:
	dy = m.G1
	if dy == 0 {
		goto at
	}
	v = n
	ao = bO
au:
	dz = m.G1
	if dz == 0 {
		goto av
	}
	aM = ao
aw:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(u == 5) != 0 {
		goto ax
	}
ay:
	aN = aM
e:
	dF = m.G1
	if dF == 0 {
		goto az
	}
aA:
	dH = m.G1
	if dH != 0 {
		goto aB
	}
	bS = 0
aC:
	P = bS
c:
	dI = m.G1
	if dI == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dS = m.G1
	if dS == 1 {
		aq = X
		ar = aA
		as = U
		at = K
		au = 3
		goto b
	}
	bU = bT
	goto F
L:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 40
	cE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = cO
	q = cF
	aB = cG
	bd = cH
	be = cI
	bf = cJ
	bg = cK
	bh = cL
	x = cN
	aC = cM
	goto M
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = H
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = G
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 40
	bT = 0
	goto f
N:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	u = cV
	goto O
P:
	cX = m.G0
	bi = cX - 32
	m.G0 = bi
	cY = *(*int32)(unsafe.Add(a, uint32(x)+28))
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+32))
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+116))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+48)))
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	Y = c2
	d = bi
	Z = cY
	L = c0
	aa = c1
	ab = cZ
	goto Q
R:
	bk = 0
	m.StepsLeft = b - 1
	c4 = Fn2118(m, L, Y, x, bk, aa)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		z = Y
		A = q
		B = aB
		C = Z
		D = L
		E = aa
		F = ab
		G = aC
		H = bk
		goto a
	}
	ac = c4
	goto S
T:
	if ac != 0 {
		P = ac
		goto c
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(q)+48)))
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+c7)))
	bn = 16711935
	bo = base.I32_rotr(bm&bn, int32(8))
	bp = *(*int32)(unsafe.Add(a, uint32(L)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+40))
	br = bo
	bs = bq
	bt = bo | base.I32_rotr(bm, int32(24))&bn
	bu = bq - 4
	bv = bl
	l = bp
	h = Z + ab
	goto U
W:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	ad = base.B2i32(uint32(e) <= uint32(c9))
	goto X
Y:
	if ad != 0 {
		by = aD
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 83517
	*(*int32)(unsafe.Add(a, uint32(d))) = 16837980
	ae = 11
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912702, d)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dc = m.G1
	if dc == bx {
		z = ae
		A = ad
		B = aE
		C = e
		D = r
		E = i
		F = l
		G = h
		H = bx
		goto a
	}
	goto ab
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	df = *(*int32)(unsafe.Add(a, uint32(bz)+220))
	af = d + 28
	ag = bz
	ah = df
	goto ae
af:
	m.StepsLeft = b - 1
	dh = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, ag, e, af, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		z = af
		A = ag
		B = ah
		C = e
		D = r
		E = i
		F = l
		G = h
		H = 2
		goto a
	}
	ai = dh
	goto ag
ah:
	if ai != 0 {
		P = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	s = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bA = base.B2i32(e != dk)
	if bA == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	dm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = dm
	if e == 1 {
		goto aF
	}
	aF = 0
aG:
	*(*uint8)(unsafe.Add(a, uint32(s)+9)) = uint8(aF)
	bB = aj
	bC = aF
aH:
	dn = *(*int32)(unsafe.Add(a, uint32(bB)+32))
	aG = base.B2i32(dn != 1)
	n = s
	aH = bC
	goto ai
aE:
	dl = *(*int32)(unsafe.Add(a, uint32(s)+72))
	bB = dl
	bC = bA
	goto aH
aF:
	aF = 100
	goto aG
aj:
	if aG == 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 83522
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16837980
	ak = 11
	N = d + 16
	goto ak
aI:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dp = base.B2i32(bD == 0)
	if bD == 0 {
		bE = dp
		aI = aH
		goto ao
	}
	goto aJ
al:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912702, N)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		z = ak
		A = n
		B = N
		C = e
		D = r
		E = i
		F = l
		G = h
		H = 3
		goto a
	}
	goto am
ap:
	if uint32(r+i) < uint32(h) {
		goto aK
	}
	du = *(*int32)(unsafe.Add(a, uint32(n)+56))
	bJ = du
	bK = aI
	bL = e
	bM = h - i
aL:
	al = bJ + 4
	aJ = bK
	aK = bL
	am = bM
	goto aq
aK:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = 16711935
	bI = base.I32_rotr(bG&bH, int32(8))
	bJ = bF
	bK = bI
	bL = bI | base.I32_rotr(bG, int32(24))&bH
	bM = r
	goto aL
ar:
	m.StepsLeft = b - 1
	dw = Fn2118(m, n, al, x, i, am)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		z = al
		A = n
		B = aJ
		C = aK
		D = am
		E = i
		F = l
		G = h
		H = 4
		goto a
	}
	bN = dw
	goto as
at:
	bP = *(*int32)(unsafe.Add(a, uint32(n)+72))
	v = bP
	ao = base.B2i32(bP == 0)
	goto au
av:
	if ao != 0 {
		aN = ao
		goto e
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	bQ = 0
	bR = base.B2i32(dA&32 == bQ)
	if bR != bQ {
		aM = bR
		goto aw
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(O)+144))
	*(*int32)(unsafe.Add(a, uint32(O)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(O)+128))
	*(*int32)(unsafe.Add(a, uint32(O)+128)) = dC - 1
	aN = O
	goto e
ax:
	m.StepsLeft = b - 1
	Fn1712(m, v)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		z = y
		A = v
		B = aM
		C = aL
		D = an
		E = i
		F = l
		G = h
		H = 5
		goto a
	}
	goto ay
az:
	if y != 0 {
		P = y
		goto c
	}
	aO = an + i
	dG = base.B2i32(aO < h)
	if aO < h {
		aD = y
		bw = dG
		aE = aN
		e = aL
		r = an
		i = aO
		goto V
	}
	goto aA
aB:
	bS = y
	goto aC
aD:
	m.G0 = d + 32
	bT = P
	goto f
G:
	m.G0 = f + 32
	m.StepsLeft = b
	return ap
}
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[24]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[24]))))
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
	cS = Fn1677(m, an, aH)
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
	bT = 17927741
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
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[24]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[24]))))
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
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[24]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[24]))))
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
	Fn1718(m, r, 16979947, d)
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
	Fn1656(m, g, c)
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
	dG = *(*int32)(unsafe.Add(a, _consts[17]))
	aF = base.B2i32(dG == 0)
	goto N
O:
	if aF != 0 {
		cg = aF
		ch = g
		goto U
	}
	dI = *(*int32)(unsafe.Add(a, _consts[18]))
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
	dN = 18697960
	dO = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = dO - a9
	dP = 18697996
	dQ = *(*int32)(unsafe.Add(a, _consts[20]))
	ce = dQ - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = ce
	cf = ce
	goto T
V:
	dS = *(*int32)(unsafe.Add(a, _consts[21]))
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
func Fn2808(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, b3, b4, b5, b6, b7, s, b8, b9, ca, cb, cc, cd, ce, cf, c int32
	var aA, bc, aB, L, X, bd, be, cg, ch, ci, cj, ck, cl, cm, g, cn int32
	var co, bf, bg, aC, N, O, cp, cq, cr, cs, bh, Y, ct, aD, cu, aE int32
	var D, bi, cv, cw, cx, bj, bk, bl, Z, aF, aG, bm, bn, aH, aI, cy int32
	var aJ, aK, aL, cz, aM, aa, aN, P, F, cA, ab, cB, cC, bo, bp, aO int32
	var t, d, cD, bq, cE, cF, ac, cG, cH, Q, ad, cI, cJ, br, bs, bt int32
	var cK, ae, aP, cL, aQ, cM, cN, bu, E, af, cO, bv, aR, bw, bx, aS int32
	var cP, cQ, ag, cR, cS, cT, G, cU, by, cV, bz, bA, x, R, cW, cX int32
	var cY, bB, bC, bD, cZ, aT, bE, bF, c0, S, aU, ah, aV, ai, c1, bG int32
	var c2, T, y, bH, aW, c3, c4, aj, c5, c6, c7, ak, c8, aX, bI, c9 int32
	var da, db, dc, dd, de, U, bJ, aY, al, H, df, am, dg, dh, di, dj int32
	var dk, aZ, dl, a0, dm, dn, a1, do, dp, an, i, dq, dr, ds, a2, dt int32
	var du, dv, ao, ap, dw, V, dx, dy, aq, e, v, dz, bK, dA, dB, dC int32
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
	aA = w
	bc = w
	aB = w
	L = w
	X = w
	bd = w
	be = w
	aw = bZ
	ax = bZ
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
	aM = aA
	aa = aC
	aN = aB
	P = L
	F = X
t:
	cA = m.G1
	if cA == 0 {
		goto u
	}
	aO = aM
	t = aa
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
	S = x
	aU = t
	ah = d
	aV = R
	ai = F
	bb = A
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
	U = ak
	bJ = T
	aY = y
	al = bI
	H = ai
	B = W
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
	ao = a2
	ap = an
al:
	dw = m.G1
	if dw == 0 {
		goto am
	}
	aq = ao
	e = ap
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
	bW = av
	bX = K
aJ:
	ev = m.G1
	if ev == 0 {
		goto aK
	}
aL:
	ba = bW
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
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eH = *(*int64)(unsafe.Add(a, uint32(s)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+28))
	eI = *(*int64)(unsafe.Add(a, uint32(s)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+40))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+44))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = b8
	aA = cf
	bc = b9
	aB = ca
	L = cb
	X = cc
	bd = cd
	be = ce
	aw = eH
	ax = eI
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
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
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
		U = bm
		bJ = cy
		aY = bn
		al = aH
		H = aI
		B = aw
		C = ax
		goto Y
	}
	aJ = aH
	aK = aI
i:
	aL = 0
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aM = aL
	aa = base.B2i32(cz&32 == aL)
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
		S = aM
		aU = aa
		ah = aN
		aV = P
		ai = F
		bb = aw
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
	aO = bo
	t = ab
	d = bp
	A = eK
	h = eJ
	goto v
w:
	m.StepsLeft = b - 1
	cE = Fn2810(m, t, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = aO
		k = t
		l = d
		n = P
		o = F
		q = A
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
		j = ae
		k = t
		l = d
		n = aP
		o = F
		q = A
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
		j = ag
		k = t
		l = d
		n = aS
		o = F
		q = A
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
		S = x
		aU = c0
		ah = bD
		aV = aT
		ai = bE
		bb = A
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
		j = aj
		k = T
		l = y
		n = aW
		o = ai
		q = W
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
	dj = Fn2811(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = U
		k = am
		l = aY
		n = al
		o = H
		q = B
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
	dr = Fn1707(m, an)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		j = a0
		k = an
		l = i
		n = al
		o = H
		q = B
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
	ao = base.B2i32(a2 == 100)
	ap = dv
	goto al
am:
	if ao != 0 {
		bW = ao
		bX = ap
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ap | 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dx = base.B2i32(V == 0)
	if V == 0 {
		ba = dx
		goto h
	}
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	eN = *(*int64)(unsafe.Add(a, uint32(V)+136))
	aq = base.B2i32(eN <= 0)
	e = V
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
	Fn1715(m, v, e)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = aq
		k = e
		l = i
		n = v
		o = H
		q = B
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
	dE = Fn1716(m, e)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		j = I
		k = e
		l = i
		n = v
		o = H
		q = B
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
		j = I
		k = a4
		l = i
		n = v
		o = J
		q = B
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
	Fn1725(m, f, 7)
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
	en = Fn1728(m, au)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		j = au
		k = K
		l = i
		n = v
		o = J
		q = B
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
	er = Fn1682(m, 16819530, N)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		j = av
		k = K
		l = i
		n = v
		o = J
		q = B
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
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bX | 4
	goto aL
aM:
	bY = ba
	goto aN
aO:
	m.G0 = N + 16
	m.StepsLeft = b
	return z
}
func Fn2868(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bR, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, b1, b2, b3, q int32
	var as, aS, at, au, av, aw, ax, b4, b5, b6, b7, b8, b9, ca, c, cb int32
	var cc, R, cd, aT, n, aU, aV, E, aW, u, d, ce, aX, aY, S, A int32
	var r, cf, cg, T, ch, ci, U, cj, aZ, ck, cl, ay, cm, cn, a0, co int32
	var cp, a1, a2, a3, a4, az, cq, cr, V, cs, a5, ct, a6, aA, cu, a7 int32
	var W, v, cv, cw, cx, w, F, cy, cz, cA, cB, cC, a8, G, X, cD int32
	var cE, cF, cG, a9, ba, cH, aB, bb, aC, cI, bc, Y, aD, cJ, bd, be int32
	var bf, bg, o, aE, cK, bh, cL, x, p, Z, cM, cN, cO, y, H, cP int32
	var cQ, cR, cS, cT, bi, I, aa, cU, cV, cW, cX, bj, bk, cY, bl, bm int32
	var J, cZ, bn, B, ab, c0, c1, ac, c2, c3, ad, c4, c5, c6, aF, c7 int32
	var c8, bo, c9, da, bp, bq, br, bs, aG, db, dc, ae, dd, de, af, K int32
	var df, bt, bu, dg, ag, dh, di, ah, dj, dk, dl, aH, dm, dn, bv, do int32
	var dp, bw, bx, by, bz, ai, dq, dr, L, ds, dt, du, bA, aI, bB, aJ int32
	var aK, aL, dv, aj, bC, bD, bE, bF, aM, bG, N, aN, O, P, Q, dw int32
	var dx, ak, dy, bH, al, C, D, dz, dA, am, dB, dC, an, dD, dE, dF int32
	var aO, dG, dH, dI, dJ, dK, bI, bJ, bK, dL, dM, ao, dN, dO, bL, dP int32
	var aP, bM, ap, dQ, dR, aq, dS, dT, ar, dU, dV, dW, aQ, dX, dY, dZ int32
	var d0, d1, bN, bO, bP, bQ, d2, d3, aR, d4, d5, e, f, g, h, i int32
	var j, k, l, d6, d7, d8, d9, ea, eb, z, ec, ed, ee int32
	_, _, _, _, _, _, _, _, _, _ = cn, co, c8, c9, dn, do, dH, dJ, dY, d0
	s = 0
	bR = m.G1
	if bR == 2 {
		goto c
	}
	q = l0
	as = s
	aS = s
	at = s
	au = s
	av = s
	aw = s
	ax = s
d:
	b4 = m.G1
	if b4 == 2 {
		goto e
	}
	c = s
f:
	cb = m.G1
	if cb == 0 {
		goto g
	}
	R = aS
h:
	cd = m.G1
	if cd == 0 {
		goto i
	}
	aT = aw
	n = ax
j:
	aU = as
	aV = R
	E = at
	aW = au
	u = av
	d = aT
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto l
	}
	S = aU
	A = aV
	r = aW
m:
	cf = m.G1
	if cf == 0 {
		goto n
	}
	T = S
o:
	ch = m.G1
	if ch == 0 {
		goto p
	}
	U = T
q:
	cj = m.G1
	aZ = 0
	if base.B2i32(cj == aZ)|base.B2i32(c == aZ) != 0 {
		goto r
	}
	ay = U
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	a2 = ay
	a3 = E
u:
	a4 = a2
	az = a3
v:
	cq = m.G1
	if cq == 0 {
		goto w
	}
	V = a4
x:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(c == 1) != 0 {
		goto y
	}
z:
	a6 = V
	aA = az
A:
	cu = m.G1
	if cu == 0 {
		goto B
	}
	W = a6
	v = A
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	w = W
	F = aA
E:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(c == 2) != 0 {
		goto F
	}
G:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	G = v
	X = F
K:
	cD = m.G1
	if cD == 0 {
		goto L
	}
M:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(c == 4) != 0 {
		goto N
	}
	a9 = G
O:
	ba = a9
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
R:
	aB = w
	bb = ba
	aC = X
S:
	cI = m.G1
	if cI == 0 {
		goto T
	}
	Y = bb
	aD = r
U:
	cJ = m.G1
	if Y != 0 {
		goto V
	}
	bd = 1
W:
	if bd != 0 {
		goto X
	}
	aI = aB
	bB = Y
	aJ = aC
	aK = aD
	aL = u
Y:
	dv = m.G1
	if dv == 0 {
		goto Z
	}
	bE = bB
	bF = d
aa:
	aM = aI
	bG = bE
	N = aJ
	aN = aK
	O = aL
	P = bF
	Q = n
ab:
	dw = m.G1
	if dw == 0 {
		goto ac
	}
	ak = bG
ad:
	dy = m.G1
	if dy == 0 {
		goto ae
	}
	al = aM
	C = ak
	D = aN
af:
	dz = m.G1
	if dz == 0 {
		goto ag
	}
	am = al
ah:
	dB = m.G1
	if dB == 0 {
		goto ai
	}
	an = am
aj:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(c == 12) != 0 {
		goto ak
	}
	aO = an
al:
	dG = m.G1
	if dG == 0 {
		goto am
	}
	bJ = aO
an:
	bK = bJ
ao:
	dL = m.G1
	if dL == 0 {
		goto ap
	}
	ao = bK
aq:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 13) != 0 {
		goto ar
	}
as:
	bL = ao
at:
	dP = m.G1
	if dP == 0 {
		goto au
	}
av:
	aP = bL
	bM = C
	ap = D
aw:
	dQ = m.G1
	if dQ == 0 {
		goto ax
	}
	aq = bM
ay:
	dS = m.G1
	if dS == 0 {
		goto az
	}
	ar = aq
aA:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 14) != 0 {
		goto aB
	}
	aQ = ap
aC:
	dX = m.G1
	if dX == 0 {
		goto aD
	}
	bO = ar
aE:
	bP = bO
	bQ = aQ
aF:
	d2 = m.G1
	if d2 == 0 {
		goto aG
	}
	aR = bP
aH:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(c == 15) != 0 {
		goto aI
	}
b:
	m.StepsLeft = b
	return
c:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 32
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	q = bW
	as = b3
	aS = bX
	at = bY
	au = bZ
	av = b0
	aw = b1
	ax = b2
	goto d
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = l
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(z))) = q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = k
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 32
	m.StepsLeft = b
	return
e:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	c = ca
	goto f
g:
	if q == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)+16))
	R = base.B2i32(cc <= 0)
	goto h
i:
	if R != 0 {
		aM = as
		bG = R
		N = at
		aN = au
		O = av
		P = aw
		Q = ax
		goto ab
	}
	aT = 0
	n = q + 20
	goto j
l:
	aX = n + d*24
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	S = base.B2i32(aY == 0)
	A = aY
	r = aX
	goto m
n:
	if S != 0 {
		a6 = S
		aA = E
		goto A
	}
	cg = *(*int32)(unsafe.Add(a, _consts[17]))
	T = base.B2i32(cg == 0)
	goto o
p:
	if T != 0 {
		a4 = T
		az = E
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, _consts[18]))
	U = ci
	goto q
r:
	m.StepsLeft = b - 1
	ck = m.T0[U].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		e = U
		f = A
		g = E
		h = r
		i = u
		j = d
		k = n
		l = 0
		goto a
	}
	ay = ck
	goto s
t:
	cn = 18697960
	a0 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = a0 - ay
	co = 18697996
	cp = *(*int32)(unsafe.Add(a, _consts[20]))
	a1 = cp - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = a1
	a2 = a1
	a3 = a0
	goto u
w:
	cr = *(*int32)(unsafe.Add(a, _consts[21]))
	V = cr
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	ct = m.G1
	if ct == a5 {
		e = V
		f = A
		g = az
		h = r
		i = u
		j = d
		k = n
		l = a5
		goto a
	}
	goto z
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	W = base.B2i32(a7 == 0)
	v = a7
	goto C
D:
	if W != 0 {
		aB = W
		bb = v
		aC = aA
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+28))
	w = cx
	F = cw
	goto E
F:
	m.StepsLeft = b - 1
	Fn2869(m, F)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		e = w
		f = v
		g = F
		h = r
		i = u
		j = d
		k = n
		l = 2
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2870(m, v)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		e = w
		f = v
		g = F
		h = r
		i = u
		j = d
		k = n
		l = 3
		goto a
	}
	goto I
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+56))
	G = a8
	X = base.B2i32(a8 == 0)
	goto K
L:
	if X != 0 {
		ba = G
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = 0
	goto M
N:
	m.StepsLeft = b - 1
	cF = Fn1858(m, G)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		e = w
		f = G
		g = X
		h = r
		i = u
		j = d
		k = n
		l = 4
		goto a
	}
	a9 = cF
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = 0
	goto R
T:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+20))
	Y = base.B2i32(bc == 0)
	aD = bc
	goto U
V:
	bd = cJ
	goto W
X:
	be = aB
	bf = Y
	bg = aC
	o = aD
	aE = u
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = m.G1
	if cK == 0 {
		goto aK
	}
	x = be
	p = bf
	Z = bg
aL:
	cM = m.G1
	if cM == 0 {
		goto aM
	}
	y = Z
	H = aE
aN:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(c == 5) != 0 {
		goto aO
	}
aP:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(c == 6) != 0 {
		goto aQ
	}
aR:
	cT = m.G1
	if cT == 0 {
		goto aS
	}
	I = x
	aa = H
aT:
	cU = m.G1
	if cU == 0 {
		goto aU
	}
aV:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(c == 7) != 0 {
		goto aW
	}
	bj = I
aX:
	bk = bj
aY:
	cY = m.G1
	if cY == 0 {
		goto aZ
	}
a0:
	bl = bk
	bm = y
	J = aa
a1:
	cZ = m.G1
	if cZ == 0 {
		goto a2
	}
	B = bl
	ab = bm
a3:
	c0 = m.G1
	if c0 == 0 {
		goto a4
	}
	ac = ab
a5:
	c2 = m.G1
	if c2 == 0 {
		goto a6
	}
	ad = ac
a7:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 8) != 0 {
		goto a8
	}
	aF = ad
a9:
	c7 = m.G1
	if c7 == 0 {
		goto ba
	}
	bq = aF
	br = J
bb:
	bs = bq
	aG = br
bc:
	db = m.G1
	if db == 0 {
		goto bd
	}
	ae = bs
be:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(c == 9) != 0 {
		goto bf
	}
bg:
	af = ae
	K = aG
bh:
	df = m.G1
	if df == 0 {
		goto bi
	}
	ag = B
bj:
	dh = m.G1
	if dh == 0 {
		goto bk
	}
	ah = ag
bl:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(c == 10) != 0 {
		goto bm
	}
	aH = ah
bn:
	dm = m.G1
	if dm == 0 {
		goto bo
	}
	bx = aH
	by = af
bp:
	bz = bx
	ai = by
bq:
	dq = m.G1
	if dq == 0 {
		goto br
	}
	L = bz
bs:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(c == 11) != 0 {
		goto bt
	}
bu:
	du = m.G1
	if du == 0 {
		goto bv
	}
	bA = o
bw:
	aI = L
	bB = p
	aJ = ai
	aK = bA
	aL = K
	goto Y
aK:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	x = bh
	p = cL
	Z = base.B2i32(bh == 0)
	goto aL
aM:
	if Z != 0 {
		bl = x
		bm = Z
		J = aE
		goto a1
	}
	cN = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+28))
	y = cO
	H = cN
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2869(m, H)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		e = x
		f = p
		g = y
		h = o
		i = H
		j = d
		k = n
		l = 5
		goto a
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2870(m, x)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		e = x
		f = p
		g = y
		h = o
		i = H
		j = d
		k = n
		l = 6
		goto a
	}
	goto aR
aS:
	bi = *(*int32)(unsafe.Add(a, uint32(y)+56))
	I = bi
	aa = base.B2i32(bi == 0)
	goto aT
aU:
	if aa != 0 {
		bk = I
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = 0
	goto aV
aW:
	m.StepsLeft = b - 1
	cW = Fn1858(m, I)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		e = I
		f = p
		g = y
		h = o
		i = aa
		j = d
		k = n
		l = 7
		goto a
	}
	bj = cW
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = 0
	goto a0
a2:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+24))
	B = bn
	ab = base.B2i32(bn == 0)
	goto a3
a4:
	if ab != 0 {
		af = ab
		K = J
		goto bh
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[17]))
	ac = base.B2i32(c1 == 0)
	goto a5
a6:
	if ac != 0 {
		bs = ac
		aG = J
		goto bc
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[18]))
	ad = c3
	goto a7
a8:
	m.StepsLeft = b - 1
	c5 = m.T0[ad].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		e = B
		f = p
		g = ad
		h = o
		i = J
		j = d
		k = n
		l = 8
		goto a
	}
	aF = c5
	goto a9
ba:
	c8 = 18697960
	bo = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = bo - aF
	c9 = 18697996
	da = *(*int32)(unsafe.Add(a, _consts[20]))
	bp = da - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = bp
	bq = bp
	br = bo
	goto bb
bd:
	dc = *(*int32)(unsafe.Add(a, _consts[21]))
	ae = dc
	goto be
bf:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		e = B
		f = p
		g = ae
		h = o
		i = aG
		j = d
		k = n
		l = 9
		goto a
	}
	goto bg
bi:
	bt = o + 24
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(bt))) = 0
	dg = *(*int32)(unsafe.Add(a, _consts[17]))
	ag = base.B2i32(dg == bu)
	goto bj
bk:
	if ag != 0 {
		bz = ag
		ai = af
		goto bq
	}
	di = *(*int32)(unsafe.Add(a, _consts[18]))
	ah = di
	goto bl
bm:
	m.StepsLeft = b - 1
	dk = m.T0[ah].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		e = ah
		f = p
		g = af
		h = o
		i = K
		j = d
		k = n
		l = 10
		goto a
	}
	aH = dk
	goto bn
bo:
	dn = 18697960
	bv = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = bv - aH
	do = 18697996
	dp = *(*int32)(unsafe.Add(a, _consts[20]))
	bw = dp - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = bw
	bx = bw
	by = bv
	goto bp
br:
	dr = *(*int32)(unsafe.Add(a, _consts[21]))
	L = dr
	goto bs
bt:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		e = L
		f = p
		g = ai
		h = o
		i = K
		j = d
		k = n
		l = 11
		goto a
	}
	goto bu
bv:
	if p != 0 {
		be = L
		bf = p
		bg = ai
		o = p
		aE = K
		goto aJ
	}
	bA = p
	goto bw
Z:
	aj = d + 1
	bC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bD = base.B2i32(aj < bC)
	if aj < bC {
		aU = aI
		aV = bD
		E = aJ
		aW = aK
		u = aL
		d = aj
		goto k
	}
	bE = bD
	bF = aj
	goto aa
ac:
	dx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ak = base.B2i32(dx <= 0)
	goto ad
ae:
	if ak != 0 {
		aP = aM
		bM = ak
		ap = aN
		goto aw
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = base.B2i32(bH == 0)
	C = bH
	D = q + 4
	goto af
ag:
	if al != 0 {
		bL = al
		goto at
	}
	dA = *(*int32)(unsafe.Add(a, _consts[17]))
	am = base.B2i32(dA == 0)
	goto ah
ai:
	if am != 0 {
		bK = am
		goto ao
	}
	dC = *(*int32)(unsafe.Add(a, _consts[18]))
	an = dC
	goto aj
ak:
	m.StepsLeft = b - 1
	dE = m.T0[an].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		e = an
		f = C
		g = N
		h = D
		i = O
		j = P
		k = Q
		l = 12
		goto a
	}
	aO = dE
	goto al
am:
	dH = 18697960
	dI = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = dI - aO
	dJ = 18697996
	dK = *(*int32)(unsafe.Add(a, _consts[20]))
	bI = dK - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = bI
	bJ = bI
	goto an
ap:
	dM = *(*int32)(unsafe.Add(a, _consts[21]))
	ao = dM
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		e = ao
		f = C
		g = N
		h = D
		i = O
		j = P
		k = Q
		l = 13
		goto a
	}
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	goto av
ax:
	dR = *(*int32)(unsafe.Add(a, _consts[17]))
	aq = base.B2i32(dR == 0)
	goto ay
az:
	if aq != 0 {
		bP = aq
		bQ = ap
		goto aF
	}
	dT = *(*int32)(unsafe.Add(a, _consts[18]))
	ar = dT
	goto aA
aB:
	m.StepsLeft = b - 1
	dV = m.T0[ar].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		e = aP
		f = ar
		g = N
		h = ap
		i = O
		j = P
		k = Q
		l = 14
		goto a
	}
	aQ = dV
	goto aC
aD:
	dY = 18697960
	dZ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = dZ - aQ
	d0 = 18697996
	d1 = *(*int32)(unsafe.Add(a, _consts[20]))
	bN = d1 - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = bN
	bO = bN
	goto aE
aG:
	d3 = *(*int32)(unsafe.Add(a, _consts[21]))
	aR = d3
	goto aH
aI:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		e = aP
		f = aR
		g = N
		h = bQ
		i = O
		j = P
		k = Q
		l = 15
		goto a
	}
	goto b
	goto b
}
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bQ = B
	at = 0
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
	K = f
	ax = aa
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
	bQ = c9
	at = eP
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
		K = f
		ax = at
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bS < 0 {
		goto aK
	}
	b4 = bS
aL:
	dr = *(*int32)(unsafe.Add(a, _consts[25]))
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
	du = Fn1661(m)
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
		y = f
		A = at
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
	dz = Fn1662(m, au)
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
		y = f
		A = au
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
	K = f
	ax = bM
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
		K = f
		ax = L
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
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[24]))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[24]))))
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
	dO = *(*int32)(unsafe.Add(a, _consts[25]))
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
	dT = Fn1661(m)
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
		y = f
		A = L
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
	dY = Fn1665(m, e, av)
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
		y = f
		A = av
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
	Fn2871(m, d, 16816351, f)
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
		y = f
		A = aw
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
	d9 = *(*int32)(unsafe.Add(a, _consts[17]))
	aX = base.B2i32(d9 == 0)
	goto ai
aj:
	if aX != 0 {
		cQ = aX
		bG = U
		goto ap
	}
	eb = *(*int32)(unsafe.Add(a, _consts[18]))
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
		y = f
		A = aa
		z = 5
		goto a
	}
	bF = ed
	goto am
an:
	eg = 18697960
	eh = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = eh - bF
	ei = 18697996
	ej = *(*int32)(unsafe.Add(a, _consts[20]))
	cO = ej - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = cO
	cP = cO
	goto ao
aq:
	el = *(*int32)(unsafe.Add(a, _consts[21]))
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
		y = f
		A = aa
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
	eq = *(*int32)(unsafe.Add(a, _consts[17]))
	a2 = base.B2i32(eq == 0)
	a3 = bH
	goto ax
ay:
	if a2 != 0 {
		cU = a2
		cV = Z
		goto aE
	}
	es = *(*int32)(unsafe.Add(a, _consts[18]))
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
		y = K
		A = ax
		z = 7
		goto a
	}
	bI = eu
	goto aB
aC:
	ex = 18697960
	ey = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ey - bI
	ez = 18697996
	eA = *(*int32)(unsafe.Add(a, _consts[20]))
	cS = eA - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = cS
	cT = cS
	goto aD
aF:
	eC = *(*int32)(unsafe.Add(a, _consts[21]))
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
		y = K
		A = ax
		z = 8
		goto a
	}
	goto aI
aJ:
	m.G0 = bL + 16
	m.StepsLeft = b
	return bK
}
func Fn2915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d8 = *(*int32)(unsafe.Add(a, _consts[25]))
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
	eb = Fn1661(m)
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
	eg = Fn1665(m, K, aD)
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
	em = Fn2903(m, f, R)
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
	ex = Fn2895(m, ao+cz, ac+8)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ey & 2147483647
	ap = (ex + cz) & 255
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	m.StepsLeft = b - 1
	ez = Fn2895(m, ap+ao, e+24)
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
	eB = Fn2895(m, ct, ac+8)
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
	eH = Fn2895(m, as+cO, ae+8)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eI & 2147483647
	at = (eH + cO) & 255
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	m.StepsLeft = b - 1
	eJ = Fn2895(m, at+as, c+24)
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
	eL = Fn2895(m, cI, ae+8)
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
	eO = *(*int32)(unsafe.Add(a, _consts[17]))
	aP = base.B2i32(eO == 0)
	goto V
W:
	if aP != 0 {
		cU = aP
		bG = ad
		goto ac
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[18]))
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
	eV = 18697960
	eW = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = eW - bF
	eX = 18697996
	eY = *(*int32)(unsafe.Add(a, _consts[20]))
	cS = eY - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = cS
	cT = cS
	goto ab
ad:
	e0 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	e5 = Fn2903(m, f, ah)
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
	fi = *(*int32)(unsafe.Add(a, _consts[17]))
	a7 = base.B2i32(fi == 0)
	goto aE
aF:
	if a7 != 0 {
		de = a7
		bS = aA
		goto aL
	}
	fk = *(*int32)(unsafe.Add(a, _consts[18]))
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
	fp = 18697960
	fq = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = fq - bR
	fr = 18697996
	fs = *(*int32)(unsafe.Add(a, _consts[20]))
	dc = fs - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = dc
	dd = dc
	goto aK
aM:
	fu = *(*int32)(unsafe.Add(a, _consts[21]))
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
	fB = *(*int32)(unsafe.Add(a, _consts[17]))
	bc = base.B2i32(fB == 0)
	goto aX
aY:
	if bc != 0 {
		dp = bc
		dq = bb
		goto a4
	}
	fD = *(*int32)(unsafe.Add(a, _consts[18]))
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
	fI = 18697960
	fJ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = fJ - bW
	fK = 18697996
	fL = *(*int32)(unsafe.Add(a, _consts[20]))
	dn = fL - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = dn
	do = dn
	goto a3
a5:
	fN = *(*int32)(unsafe.Add(a, _consts[21]))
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
func Fn3339(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, eb, ec, ed, ee, ef, ac, eg, eh, ei, ej, ek, C, cH, cI, cJ int32
	var aB, el, em, en, eo, ep, eq, er, d, es, cK, et, eu, cL, bP, aC int32
	var N, D, ev, aD, cM, cN, cO, bQ, aE, cP, ew, aF, ad, ex, cQ, bR int32
	var ey, ez, E, eA, cR, eB, cS, c, bS, bT, eC, eD, cT, eE, bU, eF int32
	var cU, cV, cW, y, bV, O, eG, eH, aG, eI, bW, eJ, eK, P, eL, cX int32
	var eM, bX, cY, cZ, c0, aH, bY, aI, eN, eO, eP, Q, eQ, aJ, eR, bZ int32
	var c1, b0, eS, eT, eU, c2, k, eV, c3, aK, ae, eW, b1, af, aL, eX int32
	var eY, eZ, b2, e0, ag, c4, ah, e1, e2, aM, e3, b3, e4, e5, B, e6 int32
	var c5, e7, b4, b5, e8, e9, fa, b6, fb, aN, c6, c7, c8, c9, aO, b7 int32
	var fc, da, db, ai, b8, fd, fe, aP, ff, b9, fg, fh, R, fi, dc, fj int32
	var ca, dd, aQ, F, l, fk, fl, fm, aR, fn, de, fo, fp, fq, fr, fs int32
	var cb, ft, fu, fv, S, aj, df, fw, fx, fy, fz, fA, fB, fC, aS, fD int32
	var dg, fE, aT, dh, fF, di, fG, fH, cc, fI, s, fJ, aU, fK, fL, fM int32
	var fN, dj, fO, cd, fP, T, fQ, fR, fS, dk, fT, ce, cf, cg, fU, fV int32
	var fW, fX, fY, fZ, ch, f0, f1, f2, aV, f3, aW, f4, ci, f5, f6, f7 int32
	var f8, f9, aX, ga, gb, gc, gd, U, G, dl, dm, ge, gf, gg, gh, gi int32
	var gj, gk, ak, gl, gm, dn, n, aY, gn, do, gp, dp, gq, gr, cj, gs int32
	var t, gt, al, gu, gv, gw, gx, dq, gy, ck, gz, am, gA, aZ, a0, gB int32
	var gC, gD, gE, gF, a1, gG, dr, gH, gI, ds, cl, gJ, a2, a3, a4, a5 int32
	var gK, gL, gM, gN, gO, gP, a6, gQ, gR, gS, dt, gT, H, gU, gV, gW int32
	var a7, gX, gY, gZ, cm, g0, g1, cn, du, z, V, co, g2, cp, g3, g4 int32
	var g5, g6, g7, a8, g8, g9, ha, hb, W, I, dv, dw, hc, hd, he, hf int32
	var hg, hh, hi, an, hj, hk, dx, o, a9, hl, dy, hm, dz, hn, ho, cq int32
	var hp, u, hq, ao, hr, hs, ht, hu, dA, hv, cr, hw, ap, hx, ba, bb int32
	var hy, hz, hA, hB, hC, bc, hD, dB, hE, hF, dC, cs, hG, bd, be, bf int32
	var bg, hH, hI, hJ, hK, hL, hM, bh, hN, hO, hP, dD, hQ, bi, hR, ct int32
	var hS, hT, hU, hV, hW, bj, hX, hY, hZ, h0, X, J, dE, dF, h1, h2 int32
	var h3, h4, h5, h6, h7, aq, h8, h9, dG, p, bk, ia, dH, ib, dI, ic int32
	var id, cu, ie, v, ig, ar, ih, ii, ij, ik, dJ, il, cv, im, as, in int32
	var bl, bm, io, ip, iq, ir, is, bn, it, dK, iu, iv, dL, cw, iw, bo int32
	var bp, bq, br, ix, iy, iz, iA, iB, iC, bs, iD, iE, iF, dM, iG, Y int32
	var iH, cx, iI, iJ, iK, iL, iM, bt, iN, iO, iP, iQ, Z, K, dN, dO int32
	var iR, iS, iT, iU, iV, iW, iX, at, iY, iZ, dP, q, bu, i0, dQ, i1 int32
	var dR, i2, i3, cy, i4, w, i5, au, i6, i7, i8, i9, dS, ja, cz, jb int32
	var av, jc, bv, bw, jd, je, jf, jg, jh, bx, ji, dT, jj, jk, dU, cA int32
	var jl, by, bz, bA, bB, jm, jn, jo, jp, jq, jr, bC, js, jt, ju, dV int32
	var jv, aw, jw, cB, jx, jy, jz, jA, jB, bD, jC, jD, jE, jF, aa, L int32
	var dW, dX, jG, jH, jI, jJ, jK, jL, jM, ax, jN, jO, dY, r, bE, jP int32
	var dZ, jQ, d0, jR, jS, cC, jT, x, jU, ay, jV, jW, jX, jY, d1, jZ int32
	var cD, j0, az, j1, bF, bG, j2, j3, j4, j5, j6, bH, j7, d2, j8, j9 int32
	var d3, cE, ka, bI, bJ, bK, bL, kb, kc, kd, ke, kf, kg, bM, kh, ki int32
	var kj, d4, kk, bN, kl, km, kn, cF, ko, d5, d6, kp, e, f, g, h int32
	var i, j, kq, kr, ks, kt, ku, kv, aA, kw, kx, ky int32
	var kz, kA, A, cG, d7, d8, d9, bO, ea int64
	ab = 0
	eb = m.G1
	if eb == 2 {
		goto z
	}
	C = l0
	cH = ab
	cI = ab
	cJ = ab
	aB = ab
A:
	el = m.G1
	if el == 2 {
		goto B
	}
	d = ab
C:
	es = m.G1
	if es == 0 {
		goto D
	}
	aC = cH
	N = cI
	D = cJ
E:
	ev = m.G1
	if ev == 0 {
		goto F
	}
	aF = C
	ad = aC
G:
	ex = m.G1
	cQ = 0
	if base.B2i32(ex == cQ)|base.B2i32(d == cQ) != 0 {
		goto H
	}
	E = N
I:
	eA = m.G1
	if eA == 0 {
		goto J
	}
	c = aF
	bS = ad
	bT = E
K:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 1) != 0 {
		goto L
	}
	bU = bS
M:
	eF = m.G1
	if eF == 0 {
		goto N
	}
	y = bU
	bV = bT
	O = aB
O:
	eG = m.G1
	if eG == 0 {
		goto P
	}
	aG = bV
Q:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 2) != 0 {
		goto R
	}
	P = aG
S:
	eL = m.G1
	if eL == 0 {
		goto T
	}
	cZ = D
	c0 = O
U:
	aH = P
	bY = cZ
	aI = c0
V:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 3) != 0 {
		goto W
	}
	Q = aH
X:
	eQ = m.G1
	if eQ != 0 {
		goto Y
	}
	aJ = base.B2i32(Q&1 == 0)
Z:
	eR = m.G1
	if aJ|eR == 0 {
		goto aa
	}
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
	c2 = Q
ac:
	k = c2
ad:
	eV = m.G1
	if eV == 0 {
		goto ae
	}
	aK = aJ
	ae = aI
af:
	eW = m.G1
	if eW == 0 {
		goto ag
	}
	af = y
	aL = aK
ah:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 5) != 0 {
		goto ai
	}
	b2 = ae
aj:
	e0 = m.G1
	if e0 == 0 {
		c9 = af
		aO = aL
		b7 = b2
		goto ak
	}
	ag = af
	c4 = aL
	ah = b2
al:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	aM = c4
an:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(d == 6) != 0 {
		goto ao
	}
	B = aM
ap:
	e6 = m.G1
	if e6 == 0 {
		goto aq
	}
	b5 = ah
ar:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
	b6 = b5
at:
	fb = m.G1
	if fb == 0 {
		goto au
	}
	c7 = ag
	c8 = B
av:
	c9 = c7
	aO = c8
	b7 = b6
ak:
	fc = m.G1
	if fc == 0 {
		goto aw
	}
	db = c9
	ai = aO
	b8 = b7
ax:
	fd = m.G1
	if fd == 0 {
		goto ay
	}
	aP = db
az:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	R = aP
aB:
	fi = m.G1
	if fi == 0 {
		goto aC
	}
	dd = ai
aD:
	aQ = R
	F = dd
	l = b8
aE:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 9) != 0 {
		goto aF
	}
	aR = aQ
aG:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
	aW = aR
aI:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
	H = aW
aK:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(d == 12) != 0 {
		goto aL
	}
	a7 = k
aM:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 13) != 0 {
		goto aN
	}
	cm = F
aO:
	g0 = m.G1
	g1 = m.G1
	if g1 != 0 {
		goto aP
	}
	cn = base.B2i32(cm == 0)
aQ:
	if cn != 0 {
		goto aR
	}
	du = 1
aS:
	if du != 0 {
		goto aT
	}
	d6 = H
aU:
	kp = m.G1
	if kp == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 20
	ef = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)))
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	C = eg
	cH = ek
	cI = eh
	cJ = ei
	aB = ej
	goto A
a:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = j
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = e
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = i
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 20
	m.StepsLeft = b
	return 0
B:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	d = er
	goto C
D:
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	if cK&16384 == 0 {
		goto aW
	}
	cL = C + 12
	bP = int32(uint32(cK)>>15) & 511
aX:
	aC = bP
	N = cL
	D = base.B2i32(2 < uint32(bP))
	goto E
aW:
	et = *(*int32)(unsafe.Add(a, uint32(C+16)))
	eu = *(*int32)(unsafe.Add(a, uint32(C+12)))
	cL = et
	bP = eu
	goto aX
F:
	if D != 0 {
		c = C
		bS = aC
		bT = N
		goto K
	}
	switch aC - 1 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
		A = 0
	}
o:
	if 9007199254740992 <= uint64(A) {
		goto a0
	}
	bQ = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i64_u(A)))
	aE = bQ - base.B2i32(uint64(A) < uint64(base.I64_extend_i32_u(bQ*bQ)))
a1:
	if uint32(aE) <= 1073741823 {
		goto a2
	}
	ew = *(*int32)(unsafe.Add(a, _consts[26]))
	aF = ew
	ad = aE
	goto G
aY:
	kA = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	A = kA
	goto o
aZ:
	kz = *(*int64)(unsafe.Add(a, uint32(N)))
	A = kz
	goto o
a0:
	aD = 1
	cM = base.I32_wrap_i64(base.I64_clz(A))
	cN = int32(int64(aD<<(uint(int32(uint32(cM)>>(uint(aD)%32))^31)%32)) | int64(base.I32_wrap_i64(int64(uint64(A)>>(uint(base.I64_extend_i32_u(int32(uint32(64-cM)>>(uint(aD)%32))+aD))%64)))))
	cG = base.I64_extend_i32_u(cN)
	d7 = base.I64_div_u_s(A, cG)
	if uint64(d7) < uint64(cG) {
		goto a3
	}
	cO = cN
a4:
	aE = cO
	goto a1
a3:
	d8 = cG
	d9 = d7
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int64(uint64(d8+d9) >> 1)
	ea = base.I64_div_u_s(A, bO)
	if uint64(ea) < uint64(bO) {
		d8 = bO
		d9 = ea
		goto a5
	}
	cO = base.I32_wrap_i64(bO)
	goto a4
a2:
	cP = 1
	m.StepsLeft = b
	return aE<<(uint(cP)%32) | cP
H:
	bR = 1
	m.StepsLeft = b - 1
	ey = Fn3245(m, aF, bR, bR)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bR {
		e = aF
		f = ad
		g = N
		h = D
		i = aB
		j = 0
		goto a
	}
	E = ey
	goto I
J:
	cR = *(*int32)(unsafe.Add(a, uint32(E)))
	if cR&16384 != 0 {
		goto a6
	}
	eB = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = ad
	cS = 1
a7:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = cS
	m.StepsLeft = b
	return E
a6:
	*(*int32)(unsafe.Add(a, uint32(E))) = cR&-16744449 | 32768
	cS = ad
	goto a7
L:
	m.StepsLeft = b - 1
	eD = Fn3335(m, c)
	a = m.M
	b = m.StepsLeft
	cT = 1
	eE = m.G1
	if eE == cT {
		e = c
		f = bS
		g = bT
		h = D
		i = aB
		j = cT
		goto a
	}
	bU = eD
	goto M
N:
	cU = 1
	cV = base.I32_div_s(bU>>(uint(cU)%32), int32(4))
	cW = cV << (uint(cU) % 32)
	y = cV
	bV = base.B2i32(1073741823 < uint32(cW))
	O = cW
	goto O
P:
	if bV != 0 {
		eH = *(*int32)(unsafe.Add(a, _consts[26]))
		aG = eH
		goto Q
	}
	aH = y<<2 | 1
	bY = D
	aI = O
	goto V
R:
	bW = 1
	m.StepsLeft = b - 1
	eJ = Fn3245(m, aG, bW, bW)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bW {
		e = c
		f = y
		g = aG
		h = D
		i = O
		j = 2
		goto a
	}
	P = eJ
	goto S
T:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if cX&16384 != 0 {
		goto a8
	}
	eM = *(*int32)(unsafe.Add(a, uint32(P+16)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = O
	bX = 1
a9:
	cY = P + 12
	*(*int32)(unsafe.Add(a, uint32(cY))) = bX
	cZ = cY
	c0 = bX
	goto U
a8:
	*(*int32)(unsafe.Add(a, uint32(P))) = cX&-16744449 | 32768
	bX = O
	goto a9
W:
	m.StepsLeft = b - 1
	eO = Fn5956(m, c, aH)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		e = c
		f = y
		g = aH
		h = bY
		i = aI
		j = 3
		goto a
	}
	Q = eO
	goto X
Y:
	aJ = bY
	goto Z
aa:
	bZ = 1
	c1 = Q >> (uint(bZ) % 32)
	b0 = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(c1)))
	k = (b0-base.B2i32(uint32(c1) < uint32(b0*b0)))<<(uint(bZ)%32) | bZ
	goto ad
ab:
	m.StepsLeft = b - 1
	eT = Fn3339(m, Q)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		e = c
		f = y
		g = Q
		h = aJ
		i = aI
		j = 4
		goto a
	}
	c2 = eT
	goto ac
ae:
	c3 = y - 1
	aK = base.B2i32(1073741823 < uint32(c3))
	ae = c3
	goto af
ag:
	if aK != 0 {
		ag = y
		c4 = aK
		ah = ae
		goto al
	}
	b1 = 1
	af = ae<<(uint(b1)%32) | b1
	aL = y + b1
	goto ah
ai:
	m.StepsLeft = b - 1
	eY = Fn5955(m, k, af)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		e = c
		f = af
		g = k
		h = aL
		i = ae
		j = 5
		goto a
	}
	b2 = eY
	goto aj
am:
	e2 = *(*int32)(unsafe.Add(a, _consts[26]))
	aM = e2
	goto an
ao:
	b3 = 1
	m.StepsLeft = b - 1
	e4 = Fn3245(m, aM, b3, b3)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == b3 {
		e = c
		f = ag
		g = k
		h = aM
		i = ah
		j = 6
		goto a
	}
	B = e4
	goto ap
aq:
	c5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if c5&16384 != 0 {
		goto ba
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = ah
	b4 = 1
bb:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = b4
	b5 = b4
	goto ar
ba:
	*(*int32)(unsafe.Add(a, uint32(B))) = c5&-16744449 | 32768
	b4 = ah
	goto bb
as:
	m.StepsLeft = b - 1
	e9 = Fn5955(m, k, B)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		e = c
		f = ag
		g = k
		h = B
		i = b5
		j = 7
		goto a
	}
	b6 = e9
	goto at
au:
	aN = ag + 1
	c6 = base.B2i32(1073741823 < uint32(aN))
	if 1073741823 < uint32(aN) {
		db = c6
		ai = aN
		b8 = b6
		goto ax
	}
	c7 = c6
	c8 = aN
	goto av
aw:
	da = 1
	aQ = aO<<(uint(da)%32) | da
	F = aO
	l = b7
	goto aE
ay:
	fe = *(*int32)(unsafe.Add(a, _consts[26]))
	aP = fe
	goto az
aA:
	b9 = 1
	m.StepsLeft = b - 1
	fg = Fn3245(m, aP, b9, b9)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == b9 {
		e = c
		f = aP
		g = k
		h = ai
		i = b8
		j = 8
		goto a
	}
	R = fg
	goto aB
aC:
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	if dc&16384 != 0 {
		goto bc
	}
	fj = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = ai
	ca = 1
bd:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = ca
	dd = ca
	goto aD
bc:
	*(*int32)(unsafe.Add(a, uint32(R))) = dc&-16744449 | 32768
	ca = ai
	goto bd
aF:
	m.StepsLeft = b - 1
	fl = Fn5956(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		e = c
		f = aQ
		g = k
		h = F
		i = l
		j = 9
		goto a
	}
	aR = fl
	goto aG
aH:
	de = 0
	fo = m.G1
	if fo == 2 {
		goto be
	}
	S = aR
	aj = k
	df = de
bf:
	fw = m.G1
	if fw == 2 {
		goto bg
	}
	aS = de
bh:
	fD = m.G1
	dg = 1
	fE = m.G1
	if fE != 0 {
		goto bi
	}
	aT = base.B2i32(S&dg == 0)
bj:
	if aT != 0 {
		goto bk
	}
	dh = dg
bl:
	if dh != 0 {
		goto bm
	}
	s = S
bn:
	fJ = m.G1
	if fJ != 0 {
		goto bo
	}
	aU = base.B2i32(s == 0)
bp:
	fK = m.G1
	if fK == 0 {
		goto bq
	}
br:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(aS == 1) != 0 {
		goto bs
	}
	cd = s
bt:
	fP = m.G1
	if fP == 0 {
		goto bu
	}
	T = cd
h:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(aS == 2) != 0 {
		goto bv
	}
	dk = T
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f3 = m.G1
	if f3 == 1 {
		e = c
		f = aR
		g = k
		h = F
		i = l
		j = 10
		goto a
	}
	aW = aV
	goto aI
be:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(cb)))
	fu = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	S = ft
	aj = fv
	df = fu
	goto bf
i:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cg
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ce
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = cf
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	aV = 0
	goto b
bg:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aS = fC
	goto bh
bi:
	aT = df
	goto bj
bk:
	dh = fD
	goto bl
bm:
	fF = m.G1
	di = 0
	if base.B2i32(fF == di)|base.B2i32(aS == di) != 0 {
		goto by
	}
	cc = S
bz:
	fI = m.G1
	if fI == 0 {
		goto bA
	}
	s = cc
	goto bn
by:
	m.StepsLeft = b - 1
	fG = Fn5905(m, S, aj, 3697)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		ce = S
		cf = aT
		cg = 0
		goto i
	}
	cc = fG
	goto bz
bA:
	aV = cc
	goto b
bo:
	aU = aT
	goto bp
bq:
	if aU != 0 {
		T = s
		goto h
	}
	if s&2 != 0 {
		T = s
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(s)))
	if fL&31 != 10 {
		T = s
		goto h
	}
	goto br
bs:
	m.StepsLeft = b - 1
	fN = Fn3314(m, s, aj)
	a = m.M
	b = m.StepsLeft
	dj = 1
	fO = m.G1
	if fO == dj {
		ce = s
		cf = aU
		cg = dj
		goto i
	}
	cd = fN
	goto bt
bu:
	aV = cd
	goto b
bv:
	m.StepsLeft = b - 1
	fR = Fn5936(m, T, aj)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		ce = T
		cf = aU
		cg = 2
		goto i
	}
	dk = fR
	goto bw
bx:
	aV = dk
	goto b
aJ:
	ci = 0
	f5 = m.G1
	if f5 == 2 {
		goto bB
	}
	U = l
	G = aW
	dl = ci
	dm = ci
bC:
	ge = m.G1
	if ge == 2 {
		goto bD
	}
	ak = ci
bE:
	gl = m.G1
	if gl == 0 {
		goto bF
	}
	n = dl
	aY = dm
bG:
	gn = m.G1
	if aY != 0 {
		goto bH
	}
	do = 1
bI:
	if do != 0 {
		goto bJ
	}
	t = U
bK:
	gt = m.G1
	if gt != 0 {
		goto bL
	}
	al = base.B2i32(t == 0)
bM:
	gu = m.G1
	if gu == 0 {
		goto bN
	}
bO:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(ak == 1) != 0 {
		goto bP
	}
	ck = t
bQ:
	gz = m.G1
	if gz == 0 {
		cl = ck
		goto p
	}
	am = ck
j:
	gA = m.G1
	if gA == 0 {
		goto bR
	}
	aZ = am
	a0 = G
bS:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(ak == 2) != 0 {
		goto bT
	}
bU:
	gD = m.G1
	if gD == 0 {
		goto bV
	}
	a1 = aZ
bW:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(ak == 3) != 0 {
		goto bX
	}
	ds = a1
bY:
	cl = ds
p:
	gJ = m.G1
	if gJ == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gT = m.G1
	if gT == 1 {
		e = c
		f = aW
		g = k
		h = F
		i = l
		j = 11
		goto a
	}
	H = dt
	goto aK
bB:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 16
	f9 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aX)))
	gb = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	U = ga
	G = gd
	dl = gb
	dm = gc
	goto bC
c:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = a5
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a4
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 16
	dt = 0
	goto q
bD:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ak = gk
	goto bE
bF:
	gm = m.G0
	dn = gm - 16
	m.G0 = dn
	n = dn
	aY = base.B2i32(U&1 == 0)
	goto bG
bH:
	do = gn
	goto bI
bJ:
	gp = m.G1
	dp = 0
	if base.B2i32(gp == dp)|base.B2i32(ak == dp) != 0 {
		goto b0
	}
	cj = U
b1:
	gs = m.G1
	if gs == 0 {
		cl = cj
		goto p
	}
	t = cj
	goto bK
b0:
	m.StepsLeft = b - 1
	gq = Fn5911(m, U, G)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		a2 = U
		a3 = G
		a4 = aY
		a5 = 0
		goto c
	}
	cj = gq
	goto b1
bL:
	al = aY
	goto bM
bN:
	if al != 0 {
		am = t
		goto j
	}
	if t&2 != 0 {
		am = t
		goto j
	}
	gv = *(*int32)(unsafe.Add(a, uint32(t)))
	if gv&31 != 10 {
		am = t
		goto j
	}
	goto bO
bP:
	m.StepsLeft = b - 1
	gx = Fn3302(m, t, G)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gy = m.G1
	if gy == dq {
		a2 = t
		a3 = G
		a4 = al
		a5 = dq
		goto c
	}
	ck = gx
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	aZ = n + 12
	a0 = n + 8
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5876(m, aZ, a0)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		a2 = aZ
		a3 = a0
		a4 = al
		a5 = 2
		goto c
	}
	goto bU
bV:
	gE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a1 = gF
	goto bW
bX:
	dr = 1
	m.StepsLeft = b - 1
	gH = Fn8618(m, a1, 43, dr, n)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == dr {
		a2 = a1
		a3 = a0
		a4 = al
		a5 = 3
		goto c
	}
	ds = gH
	goto bY
bZ:
	m.G0 = n + 16
	dt = cl
	goto q
aL:
	m.StepsLeft = b - 1
	gV = Fn5906(m, H, H)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		e = c
		f = H
		g = k
		h = F
		i = l
		j = 12
		goto a
	}
	a7 = gV
	goto aM
aN:
	m.StepsLeft = b - 1
	gY = Fn5948(m, a7, c)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		e = c
		f = H
		g = a7
		h = F
		i = l
		j = 13
		goto a
	}
	cm = gY
	goto aO
aP:
	cn = cm
	goto aQ
aR:
	du = g0
	goto aS
aT:
	z = H
	V = a7
	co = cn
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(d == 14) != 0 {
		goto b3
	}
	bi = co
b4:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 15) != 0 {
		goto b5
	}
	Y = bi
b6:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(d == 16) != 0 {
		goto b7
	}
	aw = V
b8:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(d == 17) != 0 {
		goto b9
	}
	bN = z
ca:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(d == 18) != 0 {
		goto cb
	}
	cF = Y
cc:
	ko = m.G1
	if cF != 0 {
		goto cd
	}
	d5 = 1
ce:
	if d5 == 0 {
		z = bN
		V = aw
		co = cF
		goto b2
	}
	d6 = bN
	goto aU
b3:
	cp = 0
	g3 = m.G1
	if g3 == 2 {
		goto cf
	}
	W = z
	I = z
	dv = cp
	dw = cp
cg:
	hc = m.G1
	if hc == 2 {
		goto ch
	}
	an = cp
ci:
	hj = m.G1
	if hj == 0 {
		goto cj
	}
	o = dv
	a9 = dw
ck:
	hl = m.G1
	if a9 != 0 {
		goto cl
	}
	dy = 1
cm:
	if dy != 0 {
		goto cn
	}
	u = W
co:
	hq = m.G1
	if hq != 0 {
		goto cp
	}
	ao = base.B2i32(u == 0)
cq:
	hr = m.G1
	if hr == 0 {
		goto cr
	}
cs:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(an == 1) != 0 {
		goto ct
	}
	cr = u
cu:
	hw = m.G1
	if hw == 0 {
		cs = cr
		goto r
	}
	ap = cr
k:
	hx = m.G1
	if hx == 0 {
		goto cv
	}
	ba = ap
	bb = I
cw:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(an == 2) != 0 {
		goto cx
	}
cy:
	hA = m.G1
	if hA == 0 {
		goto cz
	}
	bc = ba
cA:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(an == 3) != 0 {
		goto cB
	}
	dC = bc
cC:
	cs = dC
r:
	hG = m.G1
	if hG == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hQ = m.G1
	if hQ == 1 {
		e = c
		f = z
		g = V
		h = co
		i = l
		j = 14
		goto a
	}
	bi = dD
	goto b4
cf:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 16
	g7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	W = g8
	I = hb
	dv = g9
	dw = ha
	goto cg
d:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = bg
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bd
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bf
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 16
	dD = 0
	goto s
ch:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	an = hi
	goto ci
cj:
	hk = m.G0
	dx = hk - 16
	m.G0 = dx
	o = dx
	a9 = base.B2i32(W&1 == 0)
	goto ck
cl:
	dy = hl
	goto cm
cn:
	hm = m.G1
	dz = 0
	if base.B2i32(hm == dz)|base.B2i32(an == dz) != 0 {
		goto cE
	}
	cq = W
cF:
	hp = m.G1
	if hp == 0 {
		cs = cq
		goto r
	}
	u = cq
	goto co
cE:
	m.StepsLeft = b - 1
	hn = Fn5911(m, W, I)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		bd = W
		be = I
		bf = a9
		bg = 0
		goto d
	}
	cq = hn
	goto cF
cp:
	ao = a9
	goto cq
cr:
	if ao != 0 {
		ap = u
		goto k
	}
	if u&2 != 0 {
		ap = u
		goto k
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)))
	if hs&31 != 10 {
		ap = u
		goto k
	}
	goto cs
ct:
	m.StepsLeft = b - 1
	hu = Fn3302(m, u, I)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hv = m.G1
	if hv == dA {
		bd = u
		be = I
		bf = ao
		bg = dA
		goto d
	}
	cr = hu
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	ba = o + 12
	bb = o + 8
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn5876(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		bd = ba
		be = bb
		bf = ao
		bg = 2
		goto d
	}
	goto cy
cz:
	hB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = hC
	goto cA
cB:
	dB = 1
	m.StepsLeft = b - 1
	hE = Fn8618(m, bc, 43, dB, o)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == dB {
		bd = bc
		be = bb
		bf = ao
		bg = 3
		goto d
	}
	dC = hE
	goto cC
cD:
	m.G0 = o + 16
	dD = cs
	goto s
b5:
	ct = 0
	hS = m.G1
	if hS == 2 {
		goto cG
	}
	X = bi
	J = 3
	dE = ct
	dF = ct
cH:
	h1 = m.G1
	if h1 == 2 {
		goto cI
	}
	aq = ct
cJ:
	h8 = m.G1
	if h8 == 0 {
		goto cK
	}
	p = dE
	bk = dF
cL:
	ia = m.G1
	if bk != 0 {
		goto cM
	}
	dH = 1
cN:
	if dH != 0 {
		goto cO
	}
	v = X
cP:
	ig = m.G1
	if ig != 0 {
		goto cQ
	}
	ar = base.B2i32(v == 0)
cR:
	ih = m.G1
	if ih == 0 {
		goto cS
	}
cT:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(aq == 1) != 0 {
		goto cU
	}
	cv = v
cV:
	im = m.G1
	if im == 0 {
		cw = cv
		goto t
	}
	as = cv
l:
	in = m.G1
	if in == 0 {
		goto cW
	}
	bl = as
	bm = J
cX:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(aq == 2) != 0 {
		goto cY
	}
cZ:
	iq = m.G1
	if iq == 0 {
		goto c0
	}
	bn = bl
c1:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(aq == 3) != 0 {
		goto c2
	}
	dL = bn
c3:
	cw = dL
t:
	iw = m.G1
	if iw == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iG = m.G1
	if iG == 1 {
		e = c
		f = z
		g = V
		h = bi
		i = l
		j = 15
		goto a
	}
	Y = dM
	goto b6
cG:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 16
	hW = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(bj)))
	hY = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	X = hX
	J = h0
	dE = hY
	dF = hZ
	goto cH
e:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = br
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bq
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 16
	dM = 0
	goto u
cI:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aq = h7
	goto cJ
cK:
	h9 = m.G0
	dG = h9 - 16
	m.G0 = dG
	p = dG
	bk = base.B2i32(X&1 == 0)
	goto cL
cM:
	dH = ia
	goto cN
cO:
	ib = m.G1
	dI = 0
	if base.B2i32(ib == dI)|base.B2i32(aq == dI) != 0 {
		goto c5
	}
	cu = X
c6:
	ie = m.G1
	if ie == 0 {
		cw = cu
		goto t
	}
	v = cu
	goto cP
c5:
	m.StepsLeft = b - 1
	ic = Fn5912(m, X, J)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		bo = X
		bp = J
		bq = bk
		br = 0
		goto e
	}
	cu = ic
	goto c6
cQ:
	ar = bk
	goto cR
cS:
	if ar != 0 {
		as = v
		goto l
	}
	if v&2 != 0 {
		as = v
		goto l
	}
	ii = *(*int32)(unsafe.Add(a, uint32(v)))
	if ii&31 != 10 {
		as = v
		goto l
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	ik = Fn3307(m, v, J)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	il = m.G1
	if il == dJ {
		bo = v
		bp = J
		bq = ar
		br = dJ
		goto e
	}
	cv = ik
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	bl = p + 12
	bm = p + 8
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn5876(m, bl, bm)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		bo = bl
		bp = bm
		bq = ar
		br = 2
		goto e
	}
	goto cZ
c0:
	ir = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bn = is
	goto c1
c2:
	dK = 1
	m.StepsLeft = b - 1
	iu = Fn8618(m, bn, 45, dK, p)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == dK {
		bo = bn
		bp = bm
		bq = ar
		br = 3
		goto e
	}
	dL = iu
	goto c3
c4:
	m.G0 = p + 16
	dM = cw
	goto u
b7:
	cx = 0
	iI = m.G1
	if iI == 2 {
		goto c7
	}
	Z = V
	K = Y
	dN = cx
	dO = cx
c8:
	iR = m.G1
	if iR == 2 {
		goto c9
	}
	at = cx
da:
	iY = m.G1
	if iY == 0 {
		goto db
	}
	q = dN
	bu = dO
dc:
	i0 = m.G1
	if bu != 0 {
		goto dd
	}
	dQ = 1
de:
	if dQ != 0 {
		goto df
	}
	w = Z
dg:
	i5 = m.G1
	if i5 != 0 {
		goto dh
	}
	au = base.B2i32(w == 0)
di:
	i6 = m.G1
	if i6 == 0 {
		goto dj
	}
dk:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(at == 1) != 0 {
		goto dl
	}
	cz = w
dm:
	jb = m.G1
	if jb == 0 {
		cA = cz
		goto v
	}
	av = cz
m:
	jc = m.G1
	if jc == 0 {
		goto dn
	}
	bv = av
	bw = K
do:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(at == 2) != 0 {
		goto dp
	}
dq:
	jf = m.G1
	if jf == 0 {
		goto dr
	}
	bx = bv
ds:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(at == 3) != 0 {
		goto dt
	}
	dU = bx
du:
	cA = dU
v:
	jl = m.G1
	if jl == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jv = m.G1
	if jv == 1 {
		e = c
		f = z
		g = V
		h = Y
		i = l
		j = 16
		goto a
	}
	aw = dV
	goto b8
c7:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(bt)))
	iO = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	Z = iN
	K = iQ
	dN = iO
	dO = iP
	goto c8
f:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = bB
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = by
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = bA
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 16
	dV = 0
	goto w
c9:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	at = iX
	goto da
db:
	iZ = m.G0
	dP = iZ - 16
	m.G0 = dP
	q = dP
	bu = base.B2i32(Z&1 == 0)
	goto dc
dd:
	dQ = i0
	goto de
df:
	i1 = m.G1
	dR = 0
	if base.B2i32(i1 == dR)|base.B2i32(at == dR) != 0 {
		goto dw
	}
	cy = Z
dx:
	i4 = m.G1
	if i4 == 0 {
		cA = cy
		goto v
	}
	w = cy
	goto dg
dw:
	m.StepsLeft = b - 1
	i2 = Fn5912(m, Z, K)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		by = Z
		bz = K
		bA = bu
		bB = 0
		goto f
	}
	cy = i2
	goto dx
dh:
	au = bu
	goto di
dj:
	if au != 0 {
		av = w
		goto m
	}
	if w&2 != 0 {
		av = w
		goto m
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if i7&31 != 10 {
		av = w
		goto m
	}
	goto dk
dl:
	m.StepsLeft = b - 1
	i9 = Fn3307(m, w, K)
	a = m.M
	b = m.StepsLeft
	dS = 1
	ja = m.G1
	if ja == dS {
		by = w
		bz = K
		bA = au
		bB = dS
		goto f
	}
	cz = i9
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = K
	bv = q + 12
	bw = q + 8
	goto do
dp:
	m.StepsLeft = b - 1
	Fn5876(m, bv, bw)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		by = bv
		bz = bw
		bA = au
		bB = 2
		goto f
	}
	goto dq
dr:
	jg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bx = jh
	goto ds
dt:
	dT = 1
	m.StepsLeft = b - 1
	jj = Fn8618(m, bx, 45, dT, q)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == dT {
		by = bx
		bz = bw
		bA = au
		bB = 3
		goto f
	}
	dU = jj
	goto du
dv:
	m.G0 = q + 16
	dV = cA
	goto w
b9:
	cB = 0
	jx = m.G1
	if jx == 2 {
		goto dy
	}
	aa = z
	L = 3
	dW = cB
	dX = cB
dz:
	jG = m.G1
	if jG == 2 {
		goto dA
	}
	ax = cB
dB:
	jN = m.G1
	if jN == 0 {
		goto dC
	}
	r = dW
	bE = dX
dD:
	jP = m.G1
	if bE != 0 {
		goto dE
	}
	dZ = 1
dF:
	if dZ != 0 {
		goto dG
	}
	x = aa
dH:
	jU = m.G1
	if jU != 0 {
		goto dI
	}
	ay = base.B2i32(x == 0)
dJ:
	jV = m.G1
	if jV == 0 {
		goto dK
	}
dL:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(ax == 1) != 0 {
		goto dM
	}
	cD = x
dN:
	j0 = m.G1
	if j0 == 0 {
		cE = cD
		goto x
	}
	az = cD
n:
	j1 = m.G1
	if j1 == 0 {
		goto dO
	}
	bF = az
	bG = L
dP:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(ax == 2) != 0 {
		goto dQ
	}
dR:
	j4 = m.G1
	if j4 == 0 {
		goto dS
	}
	bH = bF
dT:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(ax == 3) != 0 {
		goto dU
	}
	d3 = bH
dV:
	cE = d3
x:
	ka = m.G1
	if ka == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kk = m.G1
	if kk == 1 {
		e = c
		f = z
		g = aw
		h = Y
		i = l
		j = 17
		goto a
	}
	bN = d4
	goto ca
dy:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 16
	jB = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(jB)))
	jC = *(*int32)(unsafe.Add(a, uint32(bD)))
	jD = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	aa = jC
	L = jF
	dW = jD
	dX = jE
	goto dz
g:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = bL
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bI
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = bK
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 16
	d4 = 0
	goto y
dA:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	ax = jM
	goto dB
dC:
	jO = m.G0
	dY = jO - 16
	m.G0 = dY
	r = dY
	bE = base.B2i32(aa&1 == 0)
	goto dD
dE:
	dZ = jP
	goto dF
dG:
	jQ = m.G1
	d0 = 0
	if base.B2i32(jQ == d0)|base.B2i32(ax == d0) != 0 {
		goto dX
	}
	cC = aa
dY:
	jT = m.G1
	if jT == 0 {
		cE = cC
		goto x
	}
	x = cC
	goto dH
dX:
	m.StepsLeft = b - 1
	jR = Fn5912(m, aa, L)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		bI = aa
		bJ = L
		bK = bE
		bL = 0
		goto g
	}
	cC = jR
	goto dY
dI:
	ay = bE
	goto dJ
dK:
	if ay != 0 {
		az = x
		goto n
	}
	if x&2 != 0 {
		az = x
		goto n
	}
	jW = *(*int32)(unsafe.Add(a, uint32(x)))
	if jW&31 != 10 {
		az = x
		goto n
	}
	goto dL
dM:
	m.StepsLeft = b - 1
	jY = Fn3307(m, x, L)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	jZ = m.G1
	if jZ == d1 {
		bI = x
		bJ = L
		bK = ay
		bL = d1
		goto g
	}
	cD = jY
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	bF = r + 12
	bG = r + 8
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn5876(m, bF, bG)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		bI = bF
		bJ = bG
		bK = ay
		bL = 2
		goto g
	}
	goto dR
dS:
	j5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bH = j6
	goto dT
dU:
	d2 = 1
	m.StepsLeft = b - 1
	j8 = Fn8618(m, bH, 45, d2, r)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == d2 {
		bI = bH
		bJ = bG
		bK = ay
		bL = 3
		goto g
	}
	d3 = j8
	goto dV
dW:
	m.G0 = r + 16
	d4 = cE
	goto y
cb:
	m.StepsLeft = b - 1
	km = Fn5948(m, aw, c)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		e = c
		f = bN
		g = aw
		h = Y
		i = l
		j = 18
		goto a
	}
	cF = km
	goto cc
cd:
	d5 = ko
	goto ce
aV:
	m.StepsLeft = b
	return d6
}
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c2, c3, c4, c5, c6, A, c7, c8, c9, da, db, dc, dd, de, df int32
	var q, D, x, bO, bP, bQ, r, y, bR, dg, dh, di, dj, dk, dl, dm int32
	var e, dn, do, bS, bT, bU, bV, al, bW, t, G, dp, dq, a1, s, dr int32
	var bX, ds, bY, dt, am, a2, a3, du, bZ, b0, dv, dw, N, a4, O, dx int32
	var b1, a5, T, b2, dy, a6, a7, U, dz, b3, dA, dB, P, an, ao, b4 int32
	var dC, ap, dD, a8, dE, a9, b5, b6, V, W, Q, ba, X, dF, b7, dG int32
	var aq, ar, b8, b9, as, dH, ca, bb, at, au, av, aw, ax, dI, R, ay int32
	var az, cb, Y, dJ, cc, bc, dK, dL, dM, cd, ce, cf, cg, ch, bd, be int32
	var bf, bg, bh, bi, dN, Z, aA, aB, aC, aD, aE, dO, dP, dQ, dR, ci int32
	var bj, bk, bl, bm, bn, dS, dT, aF, dU, dV, dW, B, H, E, bo, I int32
	var J, dX, dY, bp, bq, dZ, d0, d1, d2, d3, d4, d5, d6, aG, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, cj, br, ef, eg, ck, eh, ei, ej, ek, el int32
	var em, cl, en, eo, ep, eq, er, cm, es, bs, et, bt, cn, bu, bv, aH int32
	var bw, bx, by, eu, co, aI, aJ, cp, aK, aL, aM, ev, aa, ew, ab, ex int32
	var ey, ez, eA, eB, aN, eC, eD, eE, eF, aO, cq, cr, cs, eG, eH, eI int32
	var eJ, eK, eL, eM, ct, eN, eO, bz, cu, cv, cw, cx, cy, eP, aP, eQ int32
	var cz, aQ, cA, aR, eR, cB, eS, cC, cD, cE, cF, cG, eT, bA, bB, eU int32
	var cH, eV, eW, eX, eY, eZ, e0, e1, e2, aS, e3, e4, e5, e6, e7, cI int32
	var cJ, bC, cK, cL, cM, e8, cN, cO, d, u, ac, f, p, ad, ae, e9 int32
	var cP, fa, af, bD, fb, cQ, cR, cS, S, ag, fc, fd, cT, bE, aT, fe int32
	var ff, fg, bF, fh, aU, ah, fi, fj, ai, fk, aV, fl, fm, fn, bG, fo int32
	var bH, bI, fp, aW, fq, fr, fs, z, ft, aj, fu, bJ, bK, bL, fv, fw int32
	var c, v, w, fx, fy, fz, cU, cV, fA, fB, fC, aX, fD, fE, K, fF int32
	var cW, cX, aY, bM, fG, fH, fI, cY, aZ, fJ, fK, a0, fL, fM, bN, fN int32
	var cZ, fO, ak, fP, c0, fQ, c1, fR, fS, fT, fU, fV, fW, fX, fY, L int32
	var fZ, g, h, i, j, k, l, n, o, f0, f1, f2, f3, f4, f5, C int32
	var f6, f7, f8 int32
	F = 0
	c2 = m.G1
	if c2 == 2 {
		goto s
	}
	q = l0
	D = l1
	x = l2
	bO = F
	bP = F
	bQ = F
	r = F
	y = F
	bR = F
t:
	dg = m.G1
	if dg == 2 {
		goto u
	}
	e = F
v:
	dn = m.G1
	if dn == 0 {
		goto w
	}
	al = bO
	bW = bP
	t = bQ
	G = bR
x:
	dp = m.G1
	if dp == 0 {
		goto y
	}
	am = q
	a2 = al
	a3 = bW
z:
	du = m.G1
	bZ = 0
	if base.B2i32(du == bZ)|base.B2i32(e == bZ) != 0 {
		goto A
	}
B:
	dw = m.G1
	if dw == 0 {
		goto C
	}
	N = am
	a4 = a2
	O = a3
h:
	dx = m.G1
	if dx == 0 {
		goto D
	}
	a6 = N
	a7 = D
	U = a4
E:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
G:
	dB = m.G1
	if dB == 0 {
		L = U
		goto b
	}
	P = a6
	an = a7
	ao = U
	b4 = O
H:
	dC = m.G1
	if dC == 0 {
		goto I
	}
	b5 = b4
	b6 = y
J:
	V = P
	W = an
	Q = ao
	ba = b5
	X = b6
i:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	aq = V
	ar = W
	b8 = Q
	b9 = ba
	as = X
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
	at = aq
	au = ar
	av = b8
	aw = b9
	ax = as
N:
	dI = m.G1
	if dI == 0 {
		goto O
	}
	R = at
	ay = au
	az = av
	cb = aw
	Y = ax
P:
	dJ = m.G1
	if dJ == 0 {
		goto Q
	}
	bc = cb
R:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
T:
	dM = m.G1
	if dM == 0 {
		goto U
	}
	cg = bc
	ch = r
V:
	bd = R
	be = ay
	bf = az
	bg = cg
	bh = ch
	bi = Y
W:
	dN = m.G1
	if dN == 0 {
		goto X
	}
	Z = bd
	aA = be
	aB = bf
	aC = bg
	aD = bh
	aE = bi
j:
	dO = m.G1
	if dO == 0 {
		goto Y
	}
Z:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 3) != 0 {
		goto aa
	}
ab:
	dR = m.G1
	if dR == 0 {
		goto ac
	}
	ci = Z
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
ad:
	dS = m.G1
	if dS == 0 {
		goto ae
	}
	aF = ci
af:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 4) != 0 {
		goto ag
	}
ah:
	dW = m.G1
	if dW == 0 {
		goto ai
	}
	B = aF
	H = bj
	E = bk
	bo = bl
	I = bm
	J = bn
k:
	dX = m.G1
	if dX == 0 {
		goto aj
	}
	bq = bo
ak:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
	bs = bq
am:
	et = m.G1
	if et == 0 {
		goto an
	}
	cn = bs
ao:
	bu = B
	bv = H
	aH = E
	bw = cn
	bx = I
	by = J
l:
	eu = m.G1
	if eu != 0 {
		goto ap
	}
	co = aH
aq:
	aI = bu
	aJ = bv
	cp = aH
	aK = co
	aL = bx
	aM = by
ar:
	ev = m.G1
	if ev != 0 {
		goto as
	}
	aa = G + 12
at:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 6) != 0 {
		goto au
	}
av:
	e7 = m.G1
	if e7 == 0 {
		goto aw
	}
	cI = aI
	cJ = aJ
	bC = aa
	cK = aK
	cL = aL
	cM = aM
ax:
	e8 = m.G1
	if e8 == 0 {
		goto ay
	}
	cN = cK
	cO = t
az:
	d = cI
	u = cJ
	ac = bC
	f = cN
	p = cO
	ad = cL
	ae = cM
d:
	e9 = m.G1
	if e9 == 0 {
		goto aA
	}
	af = ac
	bD = ad
aB:
	fb = m.G1
	if fb|bD == 0 {
		goto aC
	}
	S = bD
	ag = ae
aD:
	fc = m.G1
	if fc == 0 {
		goto aE
	}
	bE = af
	aT = ag
aF:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 7) != 0 {
		goto aG
	}
	bF = bE
aH:
	fh = m.G1
	if fh == 0 {
		c = bF
		v = S
		w = aT
		goto c
	}
	aU = bF
	ah = aT
e:
	fi = m.G1
	if fi == 0 {
		goto aI
	}
	ai = aU
aJ:
	fk = m.G1
	if fk == 0 {
		goto aK
	}
	aV = ah
aL:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 8) != 0 {
		goto aM
	}
	bG = ai
aN:
	fo = m.G1
	if fo == 0 {
		c = bG
		v = S
		w = aV
		goto c
	}
	bH = bG
	bI = aV
aO:
	fp = m.G1
	if fp != 0 {
		goto aP
	}
	aW = d + 4
aQ:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 9) != 0 {
		goto aR
	}
	z = bH
aS:
	ft = m.G1
	if ft == 0 {
		goto aT
	}
	bK = aW
	bL = bI
aU:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 10) != 0 {
		goto aV
	}
aW:
	c = z
	v = bK
	w = bL
c:
	fx = m.G1
	fy = m.G1
	if fy != 0 {
		goto aX
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cU = base.B2i32(fz&8 == 0)
aY:
	if cU != 0 {
		goto aZ
	}
	cV = 1
a0:
	if cV != 0 {
		goto a1
	}
a2:
	fC = m.G1
	if fC != 0 {
		goto a3
	}
	aX = base.B2i32(u == 0)
a4:
	fD = m.G1
	if fD == 0 {
		goto a5
	}
	bM = aX
a6:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(e == 12) != 0 {
		goto a7
	}
	cY = bM
a8:
	aZ = cY
f:
	fJ = m.G1
	if fJ == 0 {
		goto a9
	}
	ak = aZ
ba:
	fP = m.G1
	if ak != 0 {
		goto bb
	}
	c0 = 1
bc:
	if c0 != 0 {
		goto bd
	}
be:
	fW = m.G1
	if base.B2i32(fW == 0)&base.B2i32(x == 10) != 0 {
		L = c
		goto b
	}
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 15) != 0 {
		goto bf
	}
bg:
	L = c
b:
	fZ = m.G1
	if fZ == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 36
	c6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	da = *(*int32)(unsafe.Add(a, uint32(A)+16))
	db = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+28))
	de = *(*int32)(unsafe.Add(a, uint32(A)+32))
	df = *(*int32)(unsafe.Add(a, uint32(A)+4))
	q = c7
	D = df
	x = c8
	bO = c9
	bP = da
	bQ = db
	r = dc
	y = dd
	bR = de
	goto t
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = o
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = G
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 36
	m.StepsLeft = b
	return 0
u:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	e = dm
	goto v
w:
	do = m.G0
	bS = do - 16
	m.G0 = bS
	bT = 0
	bU = base.B2i32(q&3 != bT)
	bV = base.B2i32(q == bT)
	al = bV
	bW = bU
	t = bU | bV
	G = bS
	goto x
y:
	if t == 0 {
		goto bi
	}
	a1 = base.I32_rotl(q, int32(31))
	switch a1 {
	case 0, 1, 3:
		N = q
		a4 = al
		O = a1
		goto h
	default:
	case 5:
		aq = q
		ar = D
		b8 = al
		b9 = a1
		as = y
		goto L
	}
	s = q&1 | 20
bj:
	dr = base.B2i32(21 < uint32(s))
	if 21 < uint32(s) {
		V = q
		W = D
		Q = s
		ba = dr
		X = y
		goto i
	}
	bX = int32(1) << (uint(s) % 32) & 917504
	if bX != 0 {
		N = q
		a4 = s
		O = bX
		goto h
	}
	ds = base.B2i32(s == 5)
	if s == 5 {
		P = q
		an = D
		ao = s
		b4 = ds
		goto H
	}
	bY = base.B2i32(int32(1)<<(uint(s)%32)&3146768 == 0)
	if int32(1)<<(uint(s)%32)&3146768 == 0 {
		V = q
		W = D
		Q = s
		ba = bY
		X = y
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, _consts[29]))
	am = dt
	a2 = s
	a3 = bY
	goto z
bi:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	s = dq & 31
	goto bj
A:
	b0 = 0
	m.StepsLeft = b - 1
	Fn3986(m, am, 16837695, b0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = am
		h = D
		i = a2
		j = a3
		k = t
		l = r
		n = y
		o = b0
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b1 = 18723708
	switch N {
	case 0:
		goto bk
	default:
		Z = N
		aA = D
		aB = b1
		aC = O
		aD = r
		aE = y
		goto j
	case 2:
		a5 = b1
	case 6:
		goto bl
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(a5)))
	b2 = base.B2i32(T == 2)
	if T == 2 {
		Z = N
		aA = b2
		aB = T
		aC = O
		aD = r
		aE = y
		goto j
	}
	dy = base.B2i32(x == 10)
	if x == 10 {
		L = T
		goto b
	}
	a6 = dy
	a7 = b2
	U = T
	goto E
bl:
	a5 = 18723712
	goto m
bk:
	a5 = 18723716
	goto m
F:
	m.StepsLeft = b - 1
	Fn3423(m, U, x, 0)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dA = m.G1
	if dA == b3 {
		g = a6
		h = a7
		i = U
		j = O
		k = t
		l = r
		n = y
		o = b3
		goto a
	}
	goto G
I:
	if t == 0 {
		goto bm
	}
	a8 = y
bn:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	a9 = dE & 32
	if a9 != 0 {
		ci = P
		bj = an
		bk = ao
		bl = a9
		bm = r
		bn = a8
		goto ad
	}
	b5 = a9
	b6 = a8
	goto J
bm:
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	dD = base.B2i32(ap&16415 == 16389)
	if ap&16415 == 16389 {
		R = P
		ay = an
		az = ao
		cb = dD
		Y = ap
		goto P
	}
	a8 = ap
	goto bn
K:
	b7 = *(*int32)(unsafe.Add(a, _consts[27]))
	dG = base.B2i32(b7 == 0)
	if b7 == 0 {
		at = V
		au = W
		av = Q
		aw = dG
		ax = X
		goto N
	}
	d = V
	u = W
	ac = Q
	f = Q
	p = 0
	ad = r
	ae = X
	goto d
M:
	ca = 22
	bb = *(*int32)(unsafe.Add(a, _consts[27]))
	if bb != 0 {
		bd = aq
		be = ar
		bf = bb
		bg = ca
		bh = r
		bi = as
		goto W
	}
	aI = aq
	aJ = ar
	cp = bb
	aK = ca
	aL = r
	aM = as
	goto ar
O:
	if t != 0 {
		bu = at
		bv = au
		aH = av
		bw = aw
		bx = r
		by = ax
		goto l
	}
	B = at
	H = au
	E = av
	bo = aw
	I = r
	J = ax
	goto k
Q:
	cc = Y & -16411
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	bc = cc
	goto R
S:
	m.StepsLeft = b - 1
	Fn4098(m, R)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		g = R
		h = ay
		i = az
		j = bc
		k = t
		l = r
		n = Y
		o = 2
		goto a
	}
	goto T
U:
	cd = 5
	ce = *(*int32)(unsafe.Add(a, _consts[27]))
	cf = base.B2i32(ce == 0)
	if ce == 0 {
		B = R
		H = ay
		E = az
		bo = cd
		I = cf
		J = Y
		goto k
	}
	cg = cd
	ch = cf
	goto V
X:
	d = bd
	u = be
	ac = bf
	f = bg
	p = 0
	ad = bh
	ae = bi
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4006(m, 16834986, G)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		g = Z
		h = aA
		i = aB
		j = aC
		k = t
		l = aD
		n = aE
		o = 3
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dT = *(*int32)(unsafe.Add(a, _consts[29]))
	aF = dT
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3986(m, aF, 16837695, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		g = aF
		h = bj
		i = bk
		j = bl
		k = t
		l = bm
		n = bn
		o = 4
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	bp = dY & 1
	if bp != 0 {
		bu = B
		bv = H
		aH = E
		bw = bp
		bx = I
		by = J
		goto l
	}
	bq = bp
	goto ak
al:
	d0 = m.G1
	if d0 == 2 {
		goto bo
	}
	aG = B
bp:
	d7 = m.G1
	d8 = m.G1
	if d8 == 2 {
		goto bq
	}
	cj = 0
br:
	if base.B2i32(d7 == 0)|base.B2i32(cj == 0) != 0 {
		goto bs
	}
	ck = aG
bt:
	eh = m.G1
	if eh == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	es = m.G1
	if es == 1 {
		g = B
		h = H
		i = E
		j = bq
		k = t
		l = I
		n = J
		o = 5
		goto a
	}
	bs = cm
	goto am
bo:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aG = d6
	goto bp
bv:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = br
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	cl = 4
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + cl
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aG
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + cl
	cm = 0
	goto n
bq:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	cj = ee
	goto br
bs:
	br = 0
	m.StepsLeft = b - 1
	ef = Fn6653(m, aG, 3709, br, br)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bv
	}
	ck = ef
	goto bt
bu:
	cm = base.B2i32(ck == 0)
	goto n
an:
	if bs == 0 {
		goto bw
	}
	bt = *(*int32)(unsafe.Add(a, _consts[27]))
	if bt != 0 {
		cI = B
		cJ = H
		bC = E
		cK = bt
		cL = I
		cM = J
		goto ax
	}
	cn = bt
	goto ao
bw:
	d = B
	u = H
	ac = E
	f = E
	p = 0
	ad = I
	ae = J
	goto d
ap:
	co = bw
	goto aq
as:
	aa = cp
	goto at
au:
	ab = 0
	ex = m.G1
	if ex == 2 {
		goto bx
	}
	aO = aa
	cq = ab
	cr = ab
	cs = ab
by:
	eG = m.G1
	if eG == 2 {
		goto bz
	}
	ct = ab
bA:
	eN = m.G1
	if eN == 0 {
		goto bB
	}
	cz = ab
	aQ = cq
	cA = cr
	aR = cs
bC:
	eR = m.G1
	if eR == 0 {
		goto bD
	}
	bB = cA
bE:
	eU = m.G1
	cH = 0
	if base.B2i32(eU == cH)|base.B2i32(ct == cH) != 0 {
		goto bF
	}
o:
	eW = m.G1
	if eW == 0 {
		goto bG
	}
p:
	e6 = m.G1
	if e6 == 1 {
		g = aI
		h = aJ
		i = aa
		j = aK
		k = t
		l = aL
		n = aM
		o = 6
		goto a
	}
	goto av
bx:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 16
	eB = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aN)))
	eD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = eC
	cq = eF
	cr = eD
	cs = eE
	goto by
bH:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aQ
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	goto p
bz:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	ct = eM
	goto bA
bB:
	eO = m.G0
	bz = eO - 16
	m.G0 = bz
	cu = *(*int32)(unsafe.Add(a, _consts[28]))
	cv = *(*int32)(unsafe.Add(a, _consts[27]))
	if cv != 0 {
		aP = cv
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = cw
	cx = 0
	cy = *(*int32)(unsafe.Add(a, uint32(cw+28)))
	if cy == cx {
		aP = cx
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cy+12)))
	aP = eP
q:
	eQ = *(*int32)(unsafe.Add(a, uint32(cu+44)))
	cz = base.B2i32(aP != eQ)
	aQ = bz
	cA = aP
	aR = cu
	goto bC
bD:
	if cz == 0 {
		goto bI
	}
	cD = *(*int32)(unsafe.Add(a, _consts[27]))
	if cD != 0 {
		bA = cD
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cE
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	if cG == cF {
		bA = cF
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	bA = eT
r:
	bB = bA
	goto bE
bI:
	cB = aR + 48
	eS = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = eS + 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	*(*int32)(unsafe.Add(a, uint32(aO))) = cC
	goto o
bF:
	m.StepsLeft = b - 1
	Fn9079(m, bB, aR, aO)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bH
	}
	goto o
bG:
	m.G0 = aQ + 16
	goto p
aw:
	d = aI
	u = aJ
	ac = aa
	f = aK
	p = 1
	ad = aL
	ae = aM
	goto d
ay:
	cN = bC
	cO = 1
	goto az
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(cP)))
	af = cP
	bD = base.B2i32(fa&8223 != 8194)
	goto aB
aC:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(af+68)))
	cS = base.B2i32(cR == d)
	if cR == d {
		c = af
		v = cS
		w = cQ
		goto c
	}
	S = cS
	ag = cQ
	goto aD
aE:
	if p != 0 {
		aU = af
		ah = ag
		goto e
	}
	fd = base.B2i32(x == 10)
	if x == 10 {
		aU = fd
		ah = ag
		goto e
	}
	cT = base.B2i32(f == 2)
	if f == 2 {
		aU = cT
		ah = ag
		goto e
	}
	bE = cT
	aT = 1
	goto aF
aG:
	m.StepsLeft = b - 1
	ff = Fn3413(m, d)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		g = d
		h = u
		i = bE
		j = f
		k = p
		l = S
		n = aT
		o = 7
		goto a
	}
	bF = ff
	goto aH
aI:
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = base.B2i32(fj&31 != 2)
	goto aJ
aK:
	if ai != 0 {
		bH = ai
		bI = ah
		goto aO
	}
	aV = 0
	goto aL
aM:
	m.StepsLeft = b - 1
	fm = Fn3411(m, d)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = d
		h = u
		i = ai
		j = f
		k = p
		l = S
		n = aV
		o = 8
		goto a
	}
	bG = fm
	goto aN
aP:
	aW = S
	goto aQ
aR:
	m.StepsLeft = b - 1
	fr = Fn3413(m, d)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		g = d
		h = u
		i = bH
		j = f
		k = p
		l = aW
		n = bI
		o = 9
		goto a
	}
	z = fr
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(aW))) = z
	aj = 0
	fu = base.B2i32(z == aj)
	if z == aj {
		c = z
		v = fu
		w = aj
		goto c
	}
	bJ = z & 3
	if bJ != 0 {
		c = z
		v = bJ
		w = aj
		goto c
	}
	bK = bJ
	bL = aj
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4460(m, d, z)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		g = d
		h = u
		i = z
		j = f
		k = p
		l = bK
		n = bL
		o = 10
		goto a
	}
	goto aW
aX:
	cU = v
	goto aY
aZ:
	cV = fx
	goto a0
a1:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(e == 11) != 0 {
		goto bJ
	}
bK:
	goto a2
bJ:
	m.StepsLeft = b - 1
	Fn8424(m, c)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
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
	goto bK
a3:
	aX = u
	goto a4
a5:
	if aX != 0 {
		aZ = aX
		goto f
	}
	fE = base.B2i32(f != 2)
	if f != 2 {
		aZ = fE
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if K == 0 {
		aY = K
		goto g
	}
	if K&3 != 0 {
		aY = K
		goto g
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if fF&32 == 0 {
		aY = K
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(K+68)))
	cX = base.B2i32(c == cW)
	if c == cW {
		aZ = cX
		goto f
	}
	aY = cX
g:
	bM = aY
	goto a6
a7:
	m.StepsLeft = b - 1
	fH = Fn3411(m, c)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		g = d
		h = bM
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 12
		goto a
	}
	cY = fH
	goto a8
a9:
	fK = *(*int32)(unsafe.Add(a, _consts[27]))
	if base.B2i32(fK == 0)&p != 0 {
		goto bL
	}
bM:
	ak = base.B2i32(w == 0)
	goto ba
bL:
	a0 = *(*int32)(unsafe.Add(a, _consts[28]))
	fL = *(*int32)(unsafe.Add(a, uint32(a0+184)))
	fM = *(*int32)(unsafe.Add(a, uint32(a0+44)))
	if fL == fM {
	}
	bN = a0 + 48
	fN = *(*int32)(unsafe.Add(a, uint32(bN)))
	cZ = fN - 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = cZ
	*(*int32)(unsafe.Add(a, uint32(G+12))) = cZ
	fO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if fO == 0 {
		goto bN
	}
bO:
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(a0+44))) = 0
	goto bO
bb:
	c0 = fP
	goto bc
bd:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 13) != 0 {
		goto bP
	}
bQ:
	fS = m.G1
	if fS == 0 {
		goto bR
	}
bS:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 14) != 0 {
		goto bT
	}
bU:
	fV = m.G1
	if fV == 0 {
		L = c
		goto b
	}
	goto be
bP:
	c1 = 1
	m.StepsLeft = b - 1
	Fn3423(m, c, x, c1)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == c1 {
		g = d
		h = ak
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 13
		goto a
	}
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	if c == 0 {
		L = c
		goto b
	}
	if c&3 != 0 {
		L = c
		goto b
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4460(m, d, c)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		g = d
		h = ak
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 14
		goto a
	}
	goto bU
bf:
	m.StepsLeft = b - 1
	Fn3423(m, c, x, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = d
		h = ak
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 15
		goto a
	}
	goto bg
bh:
	m.G0 = G + 16
	m.StepsLeft = b
	return L
}
func Fn3523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bn, bo, bp, bq, br, C, bs, bt, bu, bv, bw, e, c, az, D int32
	var aA, bx, by, bz, bA, bB, bC, bD, g, bE, bF, aB, bG, L, r, bH int32
	var aC, bI, bJ, E, bK, aD, bL, bM, aE, bN, ac, bO, aF, bP, h, bQ int32
	var ad, bR, bS, bT, bU, bV, aG, bW, bX, ae, aH, bY, bZ, b0, b1, b2 int32
	var b3, b4, aI, b5, o, aJ, b6, b7, b8, t, N, aK, b9, u, aL, ca int32
	var cb, af, ag, cc, aM, aN, cd, ce, aO, cf, aP, ah, cg, ch, ci, cj int32
	var ck, cl, cm, aQ, cn, co, cp, F, cq, ai, cr, G, cs, aR, aS, aj int32
	var ct, ak, cu, cv, cw, cx, cy, aT, cz, cA, al, aU, cB, cC, cD, cE int32
	var cF, cG, cH, aV, cI, p, aW, cJ, cK, cL, v, O, aX, cM, w, aY int32
	var cN, cO, am, an, cP, aZ, a0, cQ, cR, a1, cS, a2, ao, cT, cU, cV int32
	var cW, cX, cY, cZ, a3, c0, c1, c2, H, c3, P, c4, a4, c5, c6, Q int32
	var R, c7, a5, c8, c9, ap, da, f, d, S, s, db, T, dc, U, dd int32
	var a6, de, V, aq, df, ar, dg, dh, di, dj, dk, a7, dl, dm, as, a8 int32
	var dn, do, dp, dq, dr, ds, dt, a9, du, q, ba, dv, dw, dx, x, W int32
	var bb, dy, y, bc, dz, dA, at, au, dB, bd, be, dC, dD, bf, dE, bg int32
	var av, dF, dG, dH, dI, dJ, dK, dL, bh, dM, dN, dO, I, dP, X, dQ int32
	var bi, Y, dR, dS, Z, dT, bj, dU, dV, aa, dW, bk, aw, dX, dY, ab int32
	var dZ, d0, d1, ax, d2, z, A, d3, d4, ay, d5, bl, d6, d7, bm, B int32
	var d8, i, j, k, l, n, d9, ea, eb, ec, ed, ee, J, ef, eg, eh int32
	var ei, ej, ek float64
	K = 0
	bn = m.G1
	if bn == 2 {
		goto u
	}
	e = l0
	c = l1
	az = K
	D = K
	aA = K
v:
	bx = m.G1
	if bx == 2 {
		goto w
	}
	g = K
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	L = az
	r = aA
z:
	bH = m.G1
	aC = 0
	if base.B2i32(bH == aC)|base.B2i32(g == aC) != 0 {
		goto A
	}
	E = L
B:
	bK = m.G1
	if E != 0 {
		goto C
	}
	aD = 1
D:
	if aD != 0 {
		goto E
	}
	aF = E
F:
	bP = m.G1
	if bP != 0 {
		goto G
	}
	h = 2
H:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	ai = D
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	G = ai
L:
	cs = m.G1
	if cs == 0 {
		goto M
	}
	aj = G
N:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	P = aj
P:
	c4 = m.G1
	if c4 == 0 {
		goto Q
	}
	Q = e
	R = c
R:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	ap = h
T:
	da = m.G1
	if da == 0 {
		B = ap
		goto b
	}
	f = Q
	d = R
	S = ap
	s = P
g:
	db = m.G1
	if db != 0 {
		goto U
	}
	T = d & 1
V:
	dc = m.G1
	if dc == 0 {
		goto W
	}
	U = T
X:
	dd = m.G1
	if dd == 0 {
		goto Y
	}
	aq = U
Z:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	X = aq
ab:
	dQ = m.G1
	if dQ == 0 {
		goto ac
	}
	Y = X
h:
	dR = m.G1
	if dR == 0 {
		goto ad
	}
	Z = Y
ae:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	aa = Z
ag:
	dW = m.G1
	if aa != 0 {
		goto ah
	}
	bk = 1
ai:
	if bk == 0 {
		z = f
		A = aa
		goto f
	}
	aw = aa
aj:
	dX = m.G1
	if dX == 0 {
		goto ak
	}
	ab = f
al:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	ax = aw
an:
	d2 = m.G1
	if d2 == 0 {
		B = ax
		goto b
	}
	z = ab
	A = ax
f:
	d3 = m.G1
	if d3 == 0 {
		goto ao
	}
	ay = z
ap:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 8) != 0 {
		goto aq
	}
	bm = A
ar:
	B = bm
b:
	d8 = m.G1
	if d8 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = bs
	c = bw
	az = bt
	D = bu
	aA = bv
	goto v
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = n
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = r
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
	m.StepsLeft = b
	return 0
w:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	g = bD
	goto x
y:
	bF = m.G0
	aB = bF - 32
	m.G0 = aB
	bG = *(*int32)(unsafe.Add(a, _consts[30]))
	L = bG
	r = aB
	goto z
A:
	m.StepsLeft = b - 1
	bI = Fn6068(m, c, L)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		i = e
		j = c
		k = L
		l = D
		n = 0
		goto a
	}
	E = bI
	goto B
C:
	aD = bK
	goto D
E:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 1) != 0 {
		goto at
	}
	ac = E
au:
	bO = m.G1
	if bO == 0 {
		B = ac
		goto b
	}
	aF = ac
	goto F
at:
	m.StepsLeft = b - 1
	bM = Fn5878(m, e, c, 135)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bN = m.G1
	if bN == aE {
		i = e
		j = c
		k = E
		l = D
		n = aE
		goto a
	}
	ac = bM
	goto au
G:
	h = aF
	goto H
I:
	ad = 0
	bR = m.G1
	if bR == 2 {
		goto av
	}
	ae = e
	aH = ad
aw:
	bY = m.G1
	if bY == 2 {
		goto ax
	}
	aI = ad
ay:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
	t = ae
	N = aH
	aK = ad
aA:
	b9 = m.G1
	if b9 == 0 {
		goto aB
	}
	ag = N
aC:
	cc = m.G1
	aM = 0
	if base.B2i32(cc == aM)|base.B2i32(aI == aM) != 0 {
		goto aD
	}
	aO = t
aE:
	cf = m.G1
	if cf != 0 {
		goto aF
	}
	aP = base.B2i32(aO != 0)
aG:
	ah = aP
i:
	cg = m.G1
	if cg == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cq = m.G1
	if cq == 1 {
		i = e
		j = c
		k = h
		l = D
		n = 2
		goto a
	}
	ai = F
	goto J
av:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aG)))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ae = bW
	aH = bX
	goto aw
aI:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = t
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ag
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	F = 0
	goto c
ax:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aI = b4
	goto ay
az:
	o = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	if o&1 != 0 {
		goto j
	}
	aJ = o & 2
	if o == 0 {
		goto k
	}
	if aJ != 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	switch b6&31 - 4 {
	case 0:
		goto aJ
	default:
	case 6:
		goto j
	case 11:
		goto aK
	}
k:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	t = o
	N = b8 & 32
	aK = aJ
	goto aA
aK:
	b7 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	F = base.B2i32(b7 == 1)
	goto c
aJ:
	ei = *(*float64)(unsafe.Add(a, uint32(o+12)))
	F = base.F64_eq(ei, float64(0))
	goto c
j:
	F = base.B2i32(o == 1)
	goto c
aB:
	if N != 0 {
		af = N
		goto l
	}
	u = 0
	if base.B2i32(aK == u) == base.B2i32(t == u) {
		ah = u
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	if aL == ca {
		af = u
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, _consts[32]))
	if cb == aL {
		ah = u
		goto i
	}
	af = u
l:
	ag = af
	goto aC
aD:
	aN = 1
	m.StepsLeft = b - 1
	cd = Fn8616(m, t, aN)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aN {
		goto aI
	}
	aO = cd
	goto aE
aF:
	aP = ag
	goto aG
aH:
	F = ah
	goto c
K:
	if ai == 0 {
		B = h
		goto b
	}
	G = base.B2i32(c == 0)
	goto L
M:
	if G != 0 {
		f = e
		d = c
		S = h
		s = G
		goto g
	}
	if c&3 != 0 {
		f = e
		d = c
		S = h
		s = G
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = base.B2i32(aR&31 != 14)
	if aR&31 != 14 {
		f = e
		d = c
		S = h
		s = aS
		goto g
	}
	aj = aS
	goto N
O:
	ak = 0
	cu = m.G1
	if cu == 2 {
		goto aL
	}
	al = c
	aU = ak
aM:
	cB = m.G1
	if cB == 2 {
		goto aN
	}
	aV = ak
aO:
	cI = m.G1
	if cI == 0 {
		goto aP
	}
	v = al
	O = aU
	aX = ak
aQ:
	cM = m.G1
	if cM == 0 {
		goto aR
	}
	an = O
aS:
	cP = m.G1
	aZ = 0
	if base.B2i32(cP == aZ)|base.B2i32(aV == aZ) != 0 {
		goto aT
	}
	a1 = v
aU:
	cS = m.G1
	if cS != 0 {
		goto aV
	}
	a2 = base.B2i32(a1 != 0)
aW:
	ao = a2
m:
	cT = m.G1
	if cT == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c3 = m.G1
	if c3 == 1 {
		i = e
		j = c
		k = h
		l = aj
		n = 3
		goto a
	}
	P = H
	goto P
aL:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aT)))
	cA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	al = cz
	aU = cA
	goto aM
aY:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = v
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = an
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	H = 0
	goto d
aN:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aV = cH
	goto aO
aP:
	p = *(*int32)(unsafe.Add(a, uint32(al+16)))
	if p&1 != 0 {
		goto n
	}
	aW = p & 2
	if p == 0 {
		goto o
	}
	if aW != 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	switch cJ&31 - 4 {
	case 0:
		goto aZ
	default:
	case 6:
		goto n
	case 11:
		goto a0
	}
o:
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	v = p
	O = cL & 32
	aX = aW
	goto aQ
a0:
	cK = *(*int32)(unsafe.Add(a, uint32(p+12)))
	H = base.B2i32(cK == 1)
	goto d
aZ:
	ej = *(*float64)(unsafe.Add(a, uint32(p+12)))
	H = base.F64_eq(ej, float64(0))
	goto d
n:
	H = base.B2i32(p == 1)
	goto d
aR:
	if O != 0 {
		am = O
		goto p
	}
	w = 0
	if base.B2i32(aX == w) == base.B2i32(v == w) {
		ao = w
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cN = *(*int32)(unsafe.Add(a, _consts[5]))
	if aY == cN {
		am = w
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, _consts[32]))
	if cO == aY {
		ao = w
		goto m
	}
	am = w
p:
	an = am
	goto aS
aT:
	a0 = 1
	m.StepsLeft = b - 1
	cQ = Fn8616(m, v, a0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == a0 {
		goto aY
	}
	a1 = cQ
	goto aU
aV:
	a2 = an
	goto aW
aX:
	H = ao
	goto d
Q:
	if P == 0 {
		B = h
		goto b
	}
	a4 = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(e+a4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c+a4)))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c6
	Q = c5
	R = r + 16
	goto R
S:
	a5 = 1
	m.StepsLeft = b - 1
	c8 = Fn8618(m, Q, 135, a5, R)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == a5 {
		i = Q
		j = R
		k = h
		l = P
		n = 4
		goto a
	}
	ap = c8
	goto T
U:
	T = S
	goto V
W:
	if T != 0 {
		z = f
		A = T
		goto f
	}
	U = base.B2i32(d == 0)
	goto X
Y:
	if U != 0 {
		Y = U
		goto h
	}
	a6 = d & 2
	if a6 != 0 {
		Y = a6
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	V = de&31 - 4
	switch V {
	case 0, 6, 11:
		z = f
		A = V
		goto f
	default:
		Y = V
		goto h
	case 10:
	}
	aq = V
	goto Z
aa:
	ar = 0
	dg = m.G1
	if dg == 2 {
		goto a1
	}
	as = d
	a8 = ar
a2:
	dn = m.G1
	if dn == 2 {
		goto a3
	}
	a9 = ar
a4:
	du = m.G1
	if du == 0 {
		goto a5
	}
	x = as
	W = a8
	bb = ar
a6:
	dy = m.G1
	if dy == 0 {
		goto a7
	}
	au = W
a8:
	dB = m.G1
	bd = 0
	if base.B2i32(dB == bd)|base.B2i32(a9 == bd) != 0 {
		goto a9
	}
	bf = x
ba:
	dE = m.G1
	if dE != 0 {
		goto bb
	}
	bg = base.B2i32(bf != 0)
bc:
	av = bg
q:
	dF = m.G1
	if dF == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dP = m.G1
	if dP == 1 {
		i = f
		j = d
		k = aq
		l = s
		n = 5
		goto a
	}
	X = I
	goto ab
a1:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(a7)))
	dm = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	as = dl
	a8 = dm
	goto a2
be:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = x
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = au
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	I = 0
	goto e
a3:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a9 = dt
	goto a4
a5:
	q = *(*int32)(unsafe.Add(a, uint32(as+16)))
	if q&1 != 0 {
		goto r
	}
	ba = q & 2
	if q == 0 {
		goto s
	}
	if ba != 0 {
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(q)))
	switch dv&31 - 4 {
	case 0:
		goto bf
	default:
	case 6:
		goto r
	case 11:
		goto bg
	}
s:
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	x = q
	W = dx & 32
	bb = ba
	goto a6
bg:
	dw = *(*int32)(unsafe.Add(a, uint32(q+12)))
	I = base.B2i32(dw == 1)
	goto e
bf:
	ek = *(*float64)(unsafe.Add(a, uint32(q+12)))
	I = base.F64_eq(ek, float64(0))
	goto e
r:
	I = base.B2i32(q == 1)
	goto e
a7:
	if W != 0 {
		at = W
		goto t
	}
	y = 0
	if base.B2i32(bb == y) == base.B2i32(x == y) {
		av = y
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x+4)))
	dz = *(*int32)(unsafe.Add(a, _consts[5]))
	if bc == dz {
		at = y
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, _consts[32]))
	if dA == bc {
		av = y
		goto q
	}
	at = y
t:
	au = at
	goto a8
a9:
	be = 1
	m.StepsLeft = b - 1
	dC = Fn8616(m, x, be)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == be {
		goto be
	}
	bf = dC
	goto ba
bb:
	bg = au
	goto bc
bd:
	I = av
	goto e
ac:
	bi = base.B2i32(X == 0)
	if X == 0 {
		aw = bi
		goto aj
	}
	z = f
	A = bi
	goto f
ad:
	dS = *(*int32)(unsafe.Add(a, _consts[33]))
	Z = dS
	goto ae
af:
	bj = 0
	m.StepsLeft = b - 1
	dU = Fn8618(m, d, Z, bj, bj)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		i = f
		j = d
		k = Z
		l = s
		n = 6
		goto a
	}
	aa = dU
	goto ag
ah:
	bk = dW
	goto ai
ak:
	dY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ab = dY
	goto al
am:
	m.StepsLeft = b - 1
	d0 = Fn5878(m, ab, d, 135)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		i = ab
		j = d
		k = aw
		l = s
		n = 7
		goto a
	}
	ax = d0
	goto an
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	ay = d4
	goto ap
aq:
	bl = 1
	m.StepsLeft = b - 1
	d6 = Fn8618(m, ay, 135, bl, r)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == bl {
		i = ay
		j = d
		k = A
		l = s
		n = 8
		goto a
	}
	bm = d6
	goto ar
as:
	m.G0 = r + 32
	m.StepsLeft = b
	return B
}
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, fw, fx, fy, fz, fA, P, fB, fC, fD, fE, fF, fG, fH, ab, aM int32
	var q, dg, dh, aN, b4, fI, fJ, fK, fL, fM, fN, fO, e, fP, fQ, di int32
	var c, aO, fR, fS, D, fT, dj, b5, dk, fU, fV, aP, dl, dm, fW, dn int32
	var fX, b6, b7, b8, fY, do, fZ, dp, dq, dr, f0, f1, b9, ca, cb, cc int32
	var f2, u, ac, ds, dt, f3, aQ, f, g, f4, f5, du, f6, cd, f7, Q int32
	var f8, f9, dv, ga, dw, gb, t, gc, dx, dy, gd, E, ge, dz, dA, aR int32
	var aS, aT, gf, gg, gh, ce, gi, s, d, r, gj, aU, gk, dB, dC, gl int32
	var gm, aV, gn, dD, gp, gq, gr, gs, gt, cf, gu, gv, gw, ap, cg, dE int32
	var gx, gy, gz, gA, gB, gC, gD, dF, gE, aq, gF, dG, dH, gG, gH, aW int32
	var gI, dI, gJ, gK, aX, gL, gM, gN, gO, gP, gQ, ch, gR, gS, gT, ci int32
	var gU, aY, gV, gW, ar, gX, gY, gZ, U, g0, cj, g1, g2, g3, g4, g5 int32
	var ck, g6, g7, g8, F, cl, dJ, g9, ha, hb, hc, hd, he, hf, dK, hg int32
	var hh, dL, ad, hi, dM, dN, hj, hk, N, hl, hm, hn, cm, dO, cn, dP int32
	var dQ, dR, dS, dT, ae, dU, dV, dW, dX, ho, hp, hq, hr, hs, ht, co int32
	var hu, hv, hw, dY, hx, w, hy, hz, hA, hB, dZ, d0, cp, hC, cq, d1 int32
	var cr, d2, hD, aZ, hE, cs, hF, hG, d3, hH, d4, hI, V, R, ct, hJ int32
	var a0, hK, hL, hM, hN, hO, af, hP, hQ, hR, hS, hT, hU, cu, a1, cv int32
	var as, cw, d5, hV, hW, hX, hY, hZ, h0, h1, cx, h2, h3, W, cy, a2 int32
	var cz, at, h4, d6, cA, h5, d7, d8, h6, h7, cB, h8, d9, cC, cD, h9 int32
	var ia, ea, ib, eb, ic, ec, ed, ee, ef, id, ie, ig, ih, ii, ij, ag int32
	var ik, il, im, eg, in, eh, io, ei, ip, ej, ek, cE, au, iq, ir, av int32
	var is, it, a3, iu, iv, iw, ix, iy, a4, iz, iA, iB, el, em, en, iC int32
	var iD, iE, iF, iG, iH, iI, cF, iJ, iK, cG, eo, iL, a5, a6, cH, iM int32
	var ep, iN, iO, S, iP, cI, iQ, iR, iS, eq, iT, iU, er, es, et, iV int32
	var iW, iX, iY, iZ, i0, a7, i1, i2, i3, eu, i4, cJ, i5, ev, i6, ew int32
	var i7, aw, a8, a9, i8, ex, ba, i9, ja, jb, jc, jd, je, ey, jf, jg int32
	var bb, cK, jh, ji, jj, jk, jl, jm, jn, jo, ez, jp, jq, eA, jr, js int32
	var jt, ju, jv, jw, jx, eB, jy, jz, jA, eC, jB, cL, jC, ax, eD, jD int32
	var cM, jE, cN, bc, jF, jG, jH, cO, jI, eE, bd, eF, eG, jJ, eH, jK int32
	var eI, eJ, eK, x, G, be, y, jL, jM, jN, bf, jO, jP, cP, jQ, cQ int32
	var jR, jS, jT, jU, jV, bg, jW, jX, jY, jZ, ah, X, eL, eM, j0, j1 int32
	var j2, j3, j4, j5, j6, ay, j7, j8, eN, z, bh, j9, eO, ka, eP, kb int32
	var kc, cR, kd, H, ke, az, kf, kg, kh, ki, eQ, kj, cS, kk, aA, kl int32
	var bi, bj, km, kn, ko, kp, kq, bk, kr, eR, ks, kt, eS, cT, ku, bl int32
	var bm, bn, bo, kv, kw, kx, ky, kz, kA, bp, kB, kC, kD, eT, kE, bq int32
	var kF, cU, kG, kH, kI, kJ, kK, br, kL, kM, kN, kO, ai, Y, eU, eV int32
	var kP, kQ, kR, kS, kT, kU, kV, aB, kW, kX, eW, A, bs, kY, eX, kZ int32
	var eY, k0, k1, cV, k2, I, k3, aC, k4, k5, k6, k7, eZ, k8, cW, k9 int32
	var aD, la, bt, bu, lb, lc, ld, le, lf, bv, lg, e0, lh, li, e1, cX int32
	var lj, bw, bx, by, bz, lk, ll, lm, ln, lo, lp, bA, lq, lr, ls, e2 int32
	var lt, aj, lu, cY, lv, lw, lx, ly, lz, bB, lA, lB, lC, lD, ak, Z int32
	var e3, e4, lE, lF, lG, lH, lI, lJ, lK, aE, lL, lM, e5, B, bC, lN int32
	var e6, lO, e7, lP, lQ, cZ, lR, J, lS, aF, lT, lU, lV, lW, e8, lX int32
	var c0, lY, aG, lZ, bD, bE, l3, l4, l5, l6, l7, bF, l8, e9, l9, ma int32
	var fa, c1, mb, bG, bH, bI, bJ, mc, md, me, mf, mg, mh, bK, mi, mj int32
	var mk, fb, ml, bL, mm, mn, mo, bM, mp, fc, mq, mr, ms, mt, mu, c2 int32
	var mv, mw, mx, al, aH, fd, my, mz, mA, mB, mC, mD, mE, bN, mF, fe int32
	var mG, bO, ff, mH, fg, mI, mJ, c3, mK, K, mL, bP, mM, mN, mO, mP int32
	var fh, mQ, c4, mR, am, mS, mT, mU, fi, mV, c5, c6, c7, mW, mX, mY int32
	var mZ, m0, m1, c8, m2, m3, m4, bQ, m5, c9, m6, da, m7, m8, m9, na int32
	var nb, bR, nc, nd, ne, nf, an, aa, fj, fk, ng, nh, ni, nj, nk, nl int32
	var nm, aI, nn, no, fl, C, bS, np, fm, nq, fn, nr, ns, db, nt, L int32
	var nu, aJ, nv, nw, nx, ny, fo, nz, dc, nA, aK, nB, bT, bU, nC, nD int32
	var nE, nF, nG, bV, nH, fp, nI, nJ, fq, dd, nK, bW, bX, bY, bZ, nL int32
	var nM, nN, nO, nP, nQ, b0, nR, nS, nT, fr, nU, fs, aL, nV, h, i int32
	var j, k, l, n, o, nW, nX, nY, nZ, n0, n1, T, n2, n3, n4 int32
	var n5, de, ft, v, n6, n7, b1, n8, df, b2, fu, O, p float64
	var fv, b3, n9, oa, ob, oc, od, oe, of, og, oh, oi int64
	ao = 0
	fw = m.G1
	if fw == 2 {
		goto L
	}
	ab = l0
	aM = l1
	q = l2
	dg = ao
	dh = ao
	aN = ao
	b4 = ao
	de = float64(0)
M:
	fI = m.G1
	if fI == 2 {
		goto N
	}
	e = ao
O:
	fP = m.G1
	if fP == 0 {
		goto P
	}
	c = dg
	aO = dh
Q:
	fR = m.G1
	if fR|aO == 0 {
		goto R
	}
	fZ = m.G1
	dp = 0
	if base.B2i32(fZ == dp)|base.B2i32(e == dp) != 0 {
		goto S
	}
T:
	f1 = m.G1
	if f1 == 0 {
		goto U
	}
	b9 = ab
	ca = aM
	cb = aO
	cc = aN
s:
	f2 = m.G1
	if f2 == 0 {
		goto V
	}
W:
	u = b9
	ac = ca
	ds = cb
	dt = cc
	v = de
X:
	f3 = m.G1
	if f3 == 0 {
		goto Y
	}
	aQ = ds
	f = dt
	g = b4
Z:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 1) != 0 {
		goto aa
	}
	cd = aQ
ab:
	f7 = m.G1
	if f7 != 0 {
		goto ac
	}
	Q = base.B2i32(cd&-3 == 0)
ad:
	f8 = m.G1
	if f8 == 0 {
		goto ae
	}
	aR = ac
	aS = q
	aT = Q
af:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(e == 2) != 0 {
		goto ag
	}
	ce = aR
ah:
	gi = m.G1
	if gi == 0 {
		x = u
		G = ce
		be = aS
		y = aT
		O = v
		goto t
	}
	s = ce
	d = aS
	r = aT
b:
	gj = m.G1
	if gj != 0 {
		goto ai
	}
	aU = base.B2i32(d == 0)
aj:
	gk = m.G1
	if gk == 0 {
		goto ak
	}
	aV = aU
al:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 3) != 0 {
		goto am
	}
	aY = aV
an:
	gV = m.G1
	if gV == 0 {
		goto ao
	}
	ar = aY
ap:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 4) != 0 {
		goto aq
	}
ar:
	gZ = m.G1
	if gZ == 0 {
		ek = ar
		cE = s
		au = r
		goto as
	}
	U = ar
c:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(e == 5) != 0 {
		goto at
	}
	w = s
au:
	hy = m.G1
	if hy == 0 {
		goto av
	}
aw:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 6) != 0 {
		goto ax
	}
ay:
	hB = m.G1
	if hB == 0 {
		goto az
	}
	R = U
	ct = r
aA:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 7) != 0 {
		goto aB
	}
	eh = w
aC:
	io = m.G1
	if io == 0 {
		goto aD
	}
	ej = R
aE:
	ek = ej
	cE = eh
	au = ct
as:
	iq = m.G1
	if iq == 0 {
		goto aF
	}
	av = ek
aG:
	is = m.G1
	if is == 0 {
		goto aH
	}
	b1 = v
aI:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(e == 8) != 0 {
		goto aJ
	}
	cJ = av
aK:
	i5 = m.G1
	if i5 == 0 {
		aL = cJ
		goto d
	}
	ev = cJ
	b2 = b1
aL:
	i6 = m.G1
	if i6 == 0 {
		goto aM
	}
	aw = ev
	a8 = cE
	a9 = d
aN:
	i8 = m.G1
	if i8 == 0 {
		goto aO
	}
	ba = a8
aP:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 9) != 0 {
		goto aQ
	}
	cL = aw
aR:
	jC = m.G1
	if jC == 0 {
		goto aS
	}
aT:
	ax = cL
	eD = ba
aU:
	jD = m.G1
	if jD == 0 {
		goto aV
	}
	cN = eD
	bc = a9
aW:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(e == 10) != 0 {
		goto aX
	}
	cO = ax
aY:
	jI = m.G1
	if jI == 0 {
		aL = cO
		goto d
	}
	eE = cO
	bd = cN
	eF = bc
	eG = au
	fu = b2
aZ:
	jJ = m.G1
	if jJ == 0 {
		goto a0
	}
	eJ = bd
	eK = eF
a1:
	x = eE
	G = eJ
	be = eK
	y = eG
	O = fu
t:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(e == 11) != 0 {
		goto a2
	}
	bf = be
a3:
	jO = m.G1
	if jO == 0 {
		goto a4
	}
	cP = bf
a5:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(e == 12) != 0 {
		goto a6
	}
	bq = cP
a7:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(e == 13) != 0 {
		goto a8
	}
	aj = bq
a9:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(e == 14) != 0 {
		goto ba
	}
	bL = G
bb:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(e == 15) != 0 {
		goto bc
	}
	bM = bL
bd:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(e == 16) != 0 {
		goto be
	}
	c9 = bM
bf:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(e == 17) != 0 {
		goto bg
	}
	fs = x
bh:
	aL = fs
d:
	nV = m.G1
	if nV == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 36
	fA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(P)))
	fC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(P)+16))
	n5 = *(*float64)(unsafe.Add(a, uint32(P)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(P)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+32))
	fH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ab = fB
	aM = fH
	q = fC
	dg = fD
	dh = fE
	aN = fF
	b4 = fG
	de = n5
	goto M
a:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = o
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(T)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = n
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 36
	m.StepsLeft = b
	return 0
N:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	e = fO
	goto O
P:
	fQ = m.G0
	di = fQ + -64
	m.G0 = di
	c = di
	aO = base.B2i32(2 <= uint32(ab))
	goto Q
R:
	if ab != 0 {
		goto bj
	}
	D = 1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	fT = m.G0
	dj = 16
	b5 = fT - dj
	m.G0 = b5
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = dk
	fU = *(*int32)(unsafe.Add(a, uint32(dk+8)))
	m.StepsLeft = b - 1
	fV = Fn8581(m, fU)
	a = m.M
	b = m.StepsLeft
	m.G0 = b5 + dj
	aP = base.B2i32(fV != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 10
	dl = 0
	dm = base.B2i32(D == dl)
	if dm == dl {
		goto bl
	}
	dn = dm
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	b9 = D
	ca = aP
	cb = dn
	cc = aN
	goto s
bj:
	fS = *(*int32)(unsafe.Add(a, uint32(aM)))
	D = fS
	goto bk
bn:
	fX = *(*int32)(unsafe.Add(a, uint32(D)))
	b6 = fX & 31
	b7 = 4
	b8 = base.B2i32(b6 == b7)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b8
	fY = base.B2i32(b6 != b7)
	if b6 != b7 {
		b9 = D
		ca = aP
		cb = fY
		cc = b8
		goto s
	}
	do = D + 12
	ft = *(*float64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ft
	u = D
	ac = aP
	ds = do
	dt = b8
	v = ft
	goto X
bl:
	fW = base.B2i32(D&3 == 0)
	if D&3 == 0 {
		goto bn
	}
	dn = fW
	goto bm
S:
	dq = 0
	dr = 1
	m.StepsLeft = b - 1
	Fn8594(m, ab, dq, dr)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == dr {
		h = ab
		i = aM
		j = q
		k = aO
		l = aN
		n = b4
		p = de
		o = dq
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	fv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fv
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fv
	goto W
Y:
	aQ = c + 20
	f = c + 16
	g = c + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	f5 = Fn6810(m, q, aQ, f, g)
	a = m.M
	b = m.StepsLeft
	du = 1
	f6 = m.G1
	if f6 == du {
		h = u
		i = ac
		j = q
		k = aQ
		l = f
		n = g
		p = v
		o = du
		goto a
	}
	cd = f5
	goto ab
ac:
	Q = cd
	goto ad
ae:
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
		goto u
	}
	f9 = base.B2i32(u == 0)
	if u == 0 {
		s = f9
		d = q
		r = Q
		goto b
	}
	dv = u & 2
	if dv != 0 {
		s = dv
		d = q
		r = Q
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if ga&31 == 10 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	gb = base.B2i32(dw&31 != 15)
	if dw&31 != 15 {
		s = gb
		d = q
		r = Q
		goto b
	}
u:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t&1 == 0 {
		goto bo
	}
bp:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E&1 != 0 {
		eE = u
		bd = E
		eF = q
		eG = t
		fu = v
		goto aZ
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
	ge = *(*int32)(unsafe.Add(a, uint32(E)))
	if ge&31 != 10 {
		s = E
		d = q
		r = t
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dA = base.B2i32(dz == 0)
	if dz == 0 {
		x = u
		G = E
		be = dA
		y = t
		O = v
		goto t
	}
	aR = E
	aS = dA
	aT = t
	goto af
bo:
	gc = base.B2i32(t == 0)
	if t == 0 {
		s = gc
		d = q
		r = t
		goto b
	}
	dx = t & 2
	if dx != 0 {
		s = dx
		d = q
		r = t
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	gd = base.B2i32(dy&31 != 10)
	if dy&31 != 10 {
		s = gd
		d = q
		r = t
		goto b
	}
	goto bp
ag:
	m.StepsLeft = b - 1
	gg = Fn3307(m, aR, 3)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		h = u
		i = aR
		j = aS
		k = aT
		l = f
		n = g
		p = v
		o = 2
		goto a
	}
	ce = gg
	goto ah
ai:
	aU = u
	goto aj
ak:
	if aU != 0 {
		U = aU
		goto c
	}
	dB = d & 3
	if dB != 0 {
		U = dB
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	gl = base.B2i32(dC&31 != 8)
	if dC&31 != 8 {
		U = gl
		goto c
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aV = gm
	goto al
am:
	dD = 0
	gp = m.G1
	if gp == 2 {
		goto bq
	}
	ap = aV
	cg = 3169
	dE = dD
br:
	gx = m.G1
	if gx == 2 {
		goto bs
	}
	dF = dD
bt:
	gE = m.G1
	if gE == 0 {
		goto bu
	}
	aq = dE
bv:
	gF = m.G1
	dG = 0
	if base.B2i32(gF == dG)|base.B2i32(dF == dG) != 0 {
		goto bw
	}
	aW = ap
bx:
	gI = m.G1
	if gI == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gU = m.G1
	if gU == 1 {
		h = aV
		i = s
		j = d
		k = r
		l = f
		n = g
		p = v
		o = 3
		goto a
	}
	aY = ci
	goto an
bq:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 12
	gt = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cf)))
	gv = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	ap = gu
	cg = gv
	dE = gw
	goto br
bz:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = dH
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ap
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = aq
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	ci = 0
	goto k
bs:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	dF = gD
	goto bt
bu:
	if ap != 0 {
		aq = 0
		goto bv
	}
	ci = 1
	goto k
bw:
	dH = 0
	m.StepsLeft = b - 1
	gG = Fn8611(m, ap, cg, dH)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bz
	}
	aW = gG
	goto bx
by:
	if aW == 0 {
		aX = aq
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if dI == 0 {
		aX = aq
		goto l
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if gJ&15 == 7 {
		aX = aq
		goto l
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = int32(uint32(gK)>>20) & 1
l:
	ci = aX
	goto k
ao:
	gW = base.B2i32(aY == 0)
	if aY == 0 {
		U = gW
		goto c
	}
	ar = c + 24
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4727(m, d, 2032, ar)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		h = ar
		i = s
		j = d
		k = r
		l = f
		n = g
		p = v
		o = 4
		goto a
	}
	goto ar
at:
	cj = 0
	g1 = m.G1
	if g1 == 2 {
		goto bA
	}
	F = 10
	cl = cj
	dJ = cj
bB:
	g9 = m.G1
	if g9 == 2 {
		goto bC
	}
	dK = cj
bD:
	hg = m.G1
	if hg == 0 {
		goto bE
	}
	ad = dJ
bF:
	hi = m.G1
	dM = 0
	if base.B2i32(hi == dM)|base.B2i32(dK == dM) != 0 {
		goto bG
	}
	N = cl
bH:
	hl = m.G1
	if hl == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hx = m.G1
	if hx == 1 {
		h = U
		i = s
		j = d
		k = r
		l = f
		n = g
		p = v
		o = 5
		goto a
	}
	w = dY
	goto au
bA:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 12
	g5 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	F = g6
	cl = g8
	dJ = g7
	goto bB
bJ:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = dN
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(co))) = F
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = ad
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 12
	dY = 0
	goto v
bC:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	dK = hf
	goto bD
bE:
	hh = m.G0
	dL = hh - 16
	m.G0 = dL
	ad = dL
	goto bF
bG:
	dN = 0
	m.StepsLeft = b - 1
	hj = Fn3056(m, dN, F)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto bJ
	}
	N = hj
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = N
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if hm&32 != 0 {
		goto bK
	}
	hn = *(*int32)(unsafe.Add(a, uint32(N+20)))
	cm = hn
bL:
	if F == 0 {
		goto w
	}
	dO = F & 7
	if dO == 0 {
		goto bM
	}
	cn = cm
	dP = dO
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = 2
	dQ = cn + 4
	dR = dP - 1
	if dR != 0 {
		cn = dQ
		dP = dR
		goto bN
	}
	dS = dQ
	dT = F & -8
bO:
	if uint32(F) < 8 {
		goto w
	}
	ae = dS
	dU = dT
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ae))) = b3
	*(*int64)(unsafe.Add(a, uint32(ae+24))) = b3
	*(*int64)(unsafe.Add(a, uint32(ae+16))) = b3
	dV = 8
	*(*int64)(unsafe.Add(a, uint32(ae+dV))) = b3
	dW = dU - dV
	if dW != 0 {
		ae = ae + 32
		dU = dW
		goto bP
	}
w:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ad + 12
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if dX&8192 != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(N+12))) = F
bR:
	m.G0 = ad + 16
	dY = N
	goto v
bK:
	cm = N + 12
	goto bL
bM:
	dS = cm
	dT = F
	goto bO
bQ:
	*(*int32)(unsafe.Add(a, uint32(N))) = dX&-4161537 | F<<15
	goto bR
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3088(m, w, 2)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		h = U
		i = w
		j = d
		k = r
		l = f
		n = g
		p = v
		o = 6
		goto a
	}
	goto ay
az:
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	d0 = dZ & 2048
	if d0 != 0 {
		goto bS
	}
	cp = 0
	hC = m.G0
	cq = hC - 16
	m.G0 = cq
	d1 = *(*int32)(unsafe.Add(a, _consts[27]))
	if d1 == cp {
		goto bT
	}
	aZ = d1
bU:
	if aZ != 0 {
		goto bV
	}
bW:
	cs = aZ
x:
	m.StepsLeft = b - 1
	hF = Fn4441(m, cs)
	a = m.M
	b = m.StepsLeft
	d3 = hF
bX:
	m.StepsLeft = b - 1
	Fn4536(m, d3, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = cq + 16
	hH = *(*int32)(unsafe.Add(a, uint32(w)))
	d4 = hH
bY:
	if d4&8192 != 0 {
		goto bZ
	}
	hI = *(*int32)(unsafe.Add(a, uint32(w+20)))
	V = hI
b0:
	n9 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(V))) = od
	R = V
	ct = d0
	goto aA
bS:
	d4 = dZ
	goto bY
b1:
	hG = *(*int32)(unsafe.Add(a, uint32(aZ+328)))
	d3 = hG
	goto bX
bT:
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = cr
	if cr == 0 {
		cs = cp
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	if d2 == 0 {
		cs = cp
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d2+12)))
	aZ = hD
	goto bU
bV:
	hE = *(*int32)(unsafe.Add(a, _consts[34]))
	if hE == 0 {
		goto b1
	}
	goto bW
bZ:
	V = w + 12
	goto b0
aB:
	a0 = 0
	hK = m.G1
	if hK == 2 {
		goto b2
	}
	cu = d
	a1 = 3169
	cv = a0
	as = 2033
	cw = w
	d5 = a0
b3:
	hV = m.G1
	if hV == 2 {
		goto b4
	}
	cx = a0
b5:
	h2 = m.G1
	if h2 == 0 {
		goto b6
	}
	a2 = cu
	cz = cv
	at = d5
b7:
	h4 = m.G1
	if a2 != 0 {
		goto b8
	}
	d6 = 1
b9:
	cA = 0
	h5 = m.G1
	if base.B2i32(h5 == cA)|base.B2i32(cx == cA) != 0 {
		goto ca
	}
	d7 = cA
cb:
	if d7 != 0 {
		goto cc
	}
	cB = cz
cd:
	h8 = m.G1
	if h8 == 0 {
		goto ce
	}
	cC = a2
	cD = a1
cf:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(cx == 1) != 0 {
		goto cg
	}
	eb = as
ch:
	ic = m.G1
	if ic == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	in = m.G1
	if in == 1 {
		h = R
		i = w
		j = d
		k = ct
		l = f
		n = g
		p = v
		o = 7
		goto a
	}
	eh = eg
	goto aC
b2:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 24
	hO = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(af)))
	hQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(af)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(af)+20))
	cu = hP
	a1 = hQ
	cv = hR
	as = hS
	cw = hT
	d5 = hU
	goto b3
z:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ef
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ec
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = at
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 24
	eg = 0
	goto y
b4:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	cx = h1
	goto b5
b6:
	h3 = m.G0
	W = h3 - 32
	m.G0 = W
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = cy
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cu
	a2 = base.B2i32(as == cy)
	cz = cy
	at = W
	goto b7
b8:
	d6 = h4
	goto b9
ca:
	d7 = d6
	goto cb
cc:
	d8 = 0
	m.StepsLeft = b - 1
	h6 = Fn6406(m, as, cw, d8, -1)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		ec = a2
		ed = a1
		ee = cz
		ef = d8
		goto z
	}
	cB = h6
	goto cd
ce:
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = d9
	cC = at + 8
	cD = d9
	goto cf
cg:
	m.StepsLeft = b - 1
	ia = Fn8777(m, 4736, cC, cB, cD)
	a = m.M
	b = m.StepsLeft
	ea = 1
	ib = m.G1
	if ib == ea {
		ec = cC
		ed = cD
		ee = cB
		ef = ea
		goto z
	}
	eb = ia
	goto ch
ci:
	m.G0 = at + 32
	eg = eb
	goto y
aD:
	oe = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = of
	og = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = oi
	ei = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ei
	ip = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = ip
	goto aE
aF:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+60))
	av = base.B2i32(ir == 0)
	goto aG
aH:
	if av != 0 {
		ev = av
		b2 = v
		goto aL
	}
	n6 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	n7 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	b1 = base.F64_add(n6, n7)
	goto aI
aJ:
	a3 = 0
	iu = m.G1
	if iu == 2 {
		goto cj
	}
	df = b1
	el = a3
	em = a3
	en = a3
ck:
	iC = m.G1
	if iC == 2 {
		goto cl
	}
	cF = a3
cm:
	iJ = m.G1
	if iJ == 0 {
		goto cn
	}
	a5 = el
	a6 = em
	cH = en
co:
	iM = m.G1
	ep = 0
	if base.B2i32(iM == ep)|base.B2i32(cF == ep) != 0 {
		goto cp
	}
	S = a5
cq:
	iP = m.G1
	if iP == 0 {
		goto cr
	}
	cI = a6
cs:
	iQ = m.G1
	if iQ == 0 {
		goto ct
	}
cu:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(cF == 1) != 0 {
		goto cv
	}
e:
	iU = m.G1
	if iU == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i4 = m.G1
	if i4 == 1 {
		h = av
		i = cE
		j = d
		k = au
		l = f
		n = g
		p = b1
		o = 8
		goto a
	}
	cJ = eu
	goto aK
cj:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 20
	iy = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(iy)))
	n8 = *(*float64)(unsafe.Add(a, uint32(a4)))
	iz = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	iB = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	df = n8
	el = iB
	em = iz
	en = iA
	goto ck
B:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = et
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*float64)(unsafe.Add(a, uint32(a7))) = df
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = cH
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 20
	eu = 0
	goto A
cl:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	cF = iI
	goto cm
cn:
	iK = m.G0
	cG = iK - 16
	m.G0 = cG
	eo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = eo
	iL = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = eo
	a6 = iL
	cH = cG
	goto co
cp:
	m.StepsLeft = b - 1
	iN = Fn4455(m, a5, a6, 4, 20)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		er = a5
		es = a6
		et = 0
		goto B
	}
	S = iN
	goto cq
cr:
	*(*float64)(unsafe.Add(a, uint32(S+12))) = df
	cI = base.B2i32(S == 0)
	goto cs
ct:
	if cI != 0 {
		goto e
	}
	if S&3 != 0 {
		goto e
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if iR&8 != 0 {
		goto e
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn8424(m, S)
	a = m.M
	b = m.StepsLeft
	eq = 1
	iT = m.G1
	if iT == eq {
		er = S
		es = cI
		et = eq
		goto B
	}
	goto e
cw:
	m.G0 = cH + 16
	eu = S
	goto A
aM:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = i7
	a8 = base.B2i32(ew == 0)
	a9 = ew
	goto aN
aO:
	if a8 != 0 {
		ax = aw
		eD = a8
		goto aU
	}
	ex = 1
	ba = a9<<(uint(ex)%32) | ex
	goto aP
aQ:
	ja = m.G1
	if ja == 2 {
		goto cx
	}
	bb = ba
	cK = aw
cy:
	jh = m.G1
	ji = m.G1
	if ji == 2 {
		goto cz
	}
	ez = 0
cA:
	if base.B2i32(jh == 0)|base.B2i32(ez == 0) != 0 {
		goto cB
	}
	eA = bb
cC:
	jr = m.G1
	if jr == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	jB = m.G1
	if jB == 1 {
		h = aw
		i = ba
		j = a9
		k = au
		l = f
		n = g
		p = b2
		o = 9
		goto a
	}
	cL = eC
	goto aR
cx:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 8
	je = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(ey)))
	jg = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	bb = jf
	cK = jg
	goto cy
cE:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = 0
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bb
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = cK
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 8
	eC = 0
	goto C
cz:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	ez = jo
	goto cA
cB:
	m.StepsLeft = b - 1
	jp = Fn5911(m, bb, cK)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto cE
	}
	eA = jp
	goto cC
cD:
	eC = eA
	goto C
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cL
	goto aT
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jE = base.B2i32(cM == 10)
	if cM == 10 {
		aL = ax
		goto d
	}
	cN = jE
	bc = cM
	goto aW
aX:
	m.StepsLeft = b - 1
	jG = Fn6864(m, bc, ax)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		h = ax
		i = cN
		j = bc
		k = au
		l = f
		n = g
		p = b2
		o = 10
		goto a
	}
	cO = jG
	goto aY
a0:
	eH = bd - 2
	jK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if jK != 0 {
		goto cF
	}
	eI = bd
cG:
	eJ = eI
	eK = eH
	goto a1
cF:
	eI = eH
	goto cG
a2:
	m.StepsLeft = b - 1
	jM = Fn5949(m, G, y)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		h = x
		i = G
		j = be
		k = y
		l = f
		n = g
		p = O
		o = 11
		goto a
	}
	bf = jM
	goto a3
a4:
	jP = base.B2i32(bf == 0)
	if bf == 0 {
		aL = x
		goto d
	}
	cP = jP
	goto a5
a6:
	cQ = 0
	jR = m.G1
	if jR == 2 {
		goto cH
	}
	ah = G
	X = y
	eL = cQ
	eM = cQ
cI:
	j0 = m.G1
	if j0 == 2 {
		goto cJ
	}
	ay = cQ
cK:
	j7 = m.G1
	if j7 == 0 {
		goto cL
	}
	z = eL
	bh = eM
cM:
	j9 = m.G1
	if bh != 0 {
		goto cN
	}
	eO = 1
cO:
	if eO != 0 {
		goto cP
	}
	H = ah
cQ:
	ke = m.G1
	if ke != 0 {
		goto cR
	}
	az = base.B2i32(H == 0)
cS:
	kf = m.G1
	if kf == 0 {
		goto cT
	}
cU:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(ay == 1) != 0 {
		goto cV
	}
	cS = H
cW:
	kk = m.G1
	if kk == 0 {
		cT = cS
		goto D
	}
	aA = cS
m:
	kl = m.G1
	if kl == 0 {
		goto cX
	}
	bi = aA
	bj = X
cY:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(ay == 2) != 0 {
		goto cZ
	}
c0:
	ko = m.G1
	if ko == 0 {
		goto c1
	}
	bk = bi
c2:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(ay == 3) != 0 {
		goto c3
	}
	eS = bk
c4:
	cT = eS
D:
	ku = m.G1
	if ku == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kE = m.G1
	if kE == 1 {
		h = x
		i = G
		j = cP
		k = y
		l = f
		n = g
		p = O
		o = 12
		goto a
	}
	bq = eT
	goto a7
cH:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 16
	jV = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(bg)))
	jX = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ah = jW
	X = jZ
	eL = jX
	eM = jY
	goto cI
f:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = bo
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bl
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = bn
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 16
	eT = 0
	goto E
cJ:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	ay = j6
	goto cK
cL:
	j8 = m.G0
	eN = j8 - 16
	m.G0 = eN
	z = eN
	bh = base.B2i32(ah&1 == 0)
	goto cM
cN:
	eO = j9
	goto cO
cP:
	ka = m.G1
	eP = 0
	if base.B2i32(ka == eP)|base.B2i32(ay == eP) != 0 {
		goto c6
	}
	cR = ah
c7:
	kd = m.G1
	if kd == 0 {
		cT = cR
		goto D
	}
	H = cR
	goto cQ
c6:
	m.StepsLeft = b - 1
	kb = Fn5912(m, ah, X)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		bl = ah
		bm = X
		bn = bh
		bo = 0
		goto f
	}
	cR = kb
	goto c7
cR:
	az = bh
	goto cS
cT:
	if az != 0 {
		aA = H
		goto m
	}
	if H&2 != 0 {
		aA = H
		goto m
	}
	kg = *(*int32)(unsafe.Add(a, uint32(H)))
	if kg&31 != 10 {
		aA = H
		goto m
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	ki = Fn3307(m, H, X)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	kj = m.G1
	if kj == eQ {
		bl = H
		bm = X
		bn = az
		bo = eQ
		goto f
	}
	cS = ki
	goto cW
cX:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	bi = z + 12
	bj = z + 8
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn5876(m, bi, bj)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		bl = bi
		bm = bj
		bn = az
		bo = 2
		goto f
	}
	goto c0
c1:
	kp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bk = kq
	goto c2
c3:
	eR = 1
	m.StepsLeft = b - 1
	ks = Fn8618(m, bk, 45, eR, z)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == eR {
		bl = bk
		bm = bj
		bn = az
		bo = 3
		goto f
	}
	eS = ks
	goto c4
c5:
	m.G0 = z + 16
	eT = cT
	goto E
a8:
	cU = 0
	kG = m.G1
	if kG == 2 {
		goto c8
	}
	ai = bq
	Y = 3
	eU = cU
	eV = cU
c9:
	kP = m.G1
	if kP == 2 {
		goto da
	}
	aB = cU
db:
	kW = m.G1
	if kW == 0 {
		goto dc
	}
	A = eU
	bs = eV
dd:
	kY = m.G1
	if bs != 0 {
		goto de
	}
	eX = 1
df:
	if eX != 0 {
		goto dg
	}
	I = ai
dh:
	k3 = m.G1
	if k3 != 0 {
		goto di
	}
	aC = base.B2i32(I == 0)
dj:
	k4 = m.G1
	if k4 == 0 {
		goto dk
	}
dl:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(aB == 1) != 0 {
		goto dm
	}
	cW = I
dn:
	k9 = m.G1
	if k9 == 0 {
		cX = cW
		goto F
	}
	aD = cW
n:
	la = m.G1
	if la == 0 {
		goto do
	}
	bt = aD
	bu = Y
dp:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(aB == 2) != 0 {
		goto dq
	}
dr:
	ld = m.G1
	if ld == 0 {
		goto ds
	}
	bv = bt
dt:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(aB == 3) != 0 {
		goto du
	}
	e1 = bv
dv:
	cX = e1
F:
	lj = m.G1
	if lj == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	lt = m.G1
	if lt == 1 {
		h = x
		i = G
		j = bq
		k = y
		l = f
		n = g
		p = O
		o = 13
		goto a
	}
	aj = e2
	goto a9
c8:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 16
	kK = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(br)))
	kM = *(*int32)(unsafe.Add(a, uint32(br)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(br)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ai = kL
	Y = kO
	eU = kM
	eV = kN
	goto c9
g:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = bz
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bw
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = by
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 16
	e2 = 0
	goto G
da:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	aB = kV
	goto db
dc:
	kX = m.G0
	eW = kX - 16
	m.G0 = eW
	A = eW
	bs = base.B2i32(ai&1 == 0)
	goto dd
de:
	eX = kY
	goto df
dg:
	kZ = m.G1
	eY = 0
	if base.B2i32(kZ == eY)|base.B2i32(aB == eY) != 0 {
		goto dx
	}
	cV = ai
dy:
	k2 = m.G1
	if k2 == 0 {
		cX = cV
		goto F
	}
	I = cV
	goto dh
dx:
	m.StepsLeft = b - 1
	k0 = Fn5911(m, ai, Y)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		bw = ai
		bx = Y
		by = bs
		bz = 0
		goto g
	}
	cV = k0
	goto dy
di:
	aC = bs
	goto dj
dk:
	if aC != 0 {
		aD = I
		goto n
	}
	if I&2 != 0 {
		aD = I
		goto n
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if k5&31 != 10 {
		aD = I
		goto n
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	k7 = Fn3302(m, I, Y)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	k8 = m.G1
	if k8 == eZ {
		bw = I
		bx = Y
		by = aC
		bz = eZ
		goto g
	}
	cW = k7
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Y
	bt = A + 12
	bu = A + 8
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn5876(m, bt, bu)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		bw = bt
		bx = bu
		by = aC
		bz = 2
		goto g
	}
	goto dr
ds:
	le = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = le
	lf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bv = lf
	goto dt
du:
	e0 = 1
	m.StepsLeft = b - 1
	lh = Fn8618(m, bv, 43, e0, A)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == e0 {
		bw = bv
		bx = bu
		by = aC
		bz = 3
		goto g
	}
	e1 = lh
	goto dv
dw:
	m.G0 = A + 16
	e2 = cX
	goto G
ba:
	cY = 0
	lv = m.G1
	if lv == 2 {
		goto dz
	}
	ak = G
	Z = y
	e3 = cY
	e4 = cY
dA:
	lE = m.G1
	if lE == 2 {
		goto dB
	}
	aE = cY
dC:
	lL = m.G1
	if lL == 0 {
		goto dD
	}
	B = e3
	bC = e4
dE:
	lN = m.G1
	if bC != 0 {
		goto dF
	}
	e6 = 1
dG:
	if e6 != 0 {
		goto dH
	}
	J = ak
dI:
	lS = m.G1
	if lS != 0 {
		goto dJ
	}
	aF = base.B2i32(J == 0)
dK:
	lT = m.G1
	if lT == 0 {
		goto dL
	}
dM:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(aE == 1) != 0 {
		goto dN
	}
	c0 = J
dO:
	lY = m.G1
	if lY == 0 {
		c1 = c0
		goto H
	}
	aG = c0
o:
	lZ = m.G1
	if lZ == 0 {
		goto dP
	}
	bD = aG
	bE = Z
dQ:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(aE == 2) != 0 {
		goto dR
	}
dS:
	l5 = m.G1
	if l5 == 0 {
		goto dT
	}
	bF = bD
dU:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(aE == 3) != 0 {
		goto dV
	}
	fa = bF
dW:
	c1 = fa
H:
	mb = m.G1
	if mb == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ml = m.G1
	if ml == 1 {
		h = x
		i = G
		j = aj
		k = y
		l = f
		n = g
		p = O
		o = 14
		goto a
	}
	bL = fb
	goto bb
dz:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 16
	lz = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(bB)))
	lB = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	ak = lA
	Z = lD
	e3 = lB
	e4 = lC
	goto dA
h:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = bJ
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bG
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = bI
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 16
	fb = 0
	goto I
dB:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	aE = lK
	goto dC
dD:
	lM = m.G0
	e5 = lM - 16
	m.G0 = e5
	B = e5
	bC = base.B2i32(ak&1 == 0)
	goto dE
dF:
	e6 = lN
	goto dG
dH:
	lO = m.G1
	e7 = 0
	if base.B2i32(lO == e7)|base.B2i32(aE == e7) != 0 {
		goto dY
	}
	cZ = ak
dZ:
	lR = m.G1
	if lR == 0 {
		c1 = cZ
		goto H
	}
	J = cZ
	goto dI
dY:
	m.StepsLeft = b - 1
	lP = Fn5911(m, ak, Z)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		bG = ak
		bH = Z
		bI = bC
		bJ = 0
		goto h
	}
	cZ = lP
	goto dZ
dJ:
	aF = bC
	goto dK
dL:
	if aF != 0 {
		aG = J
		goto o
	}
	if J&2 != 0 {
		aG = J
		goto o
	}
	lU = *(*int32)(unsafe.Add(a, uint32(J)))
	if lU&31 != 10 {
		aG = J
		goto o
	}
	goto dM
dN:
	m.StepsLeft = b - 1
	lW = Fn3302(m, J, Z)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	lX = m.G1
	if lX == e8 {
		bG = J
		bH = Z
		bI = aF
		bJ = e8
		goto h
	}
	c0 = lW
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	bD = B + 12
	bE = B + 8
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn5876(m, bD, bE)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		bG = bD
		bH = bE
		bI = aF
		bJ = 2
		goto h
	}
	goto dS
dT:
	l6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bF = l7
	goto dU
dV:
	e9 = 1
	m.StepsLeft = b - 1
	l9 = Fn8618(m, bF, 43, e9, B)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == e9 {
		bG = bF
		bH = bE
		bI = aF
		bJ = 3
		goto h
	}
	fa = l9
	goto dW
dX:
	m.G0 = B + 16
	fb = c1
	goto I
bc:
	m.StepsLeft = b - 1
	mn = Fn5906(m, aj, bL)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		h = x
		i = bL
		j = aj
		k = y
		l = f
		n = g
		p = O
		o = 15
		goto a
	}
	bM = mn
	goto bd
be:
	fc = 0
	mq = m.G1
	if mq == 2 {
		goto d0
	}
	al = bM
	aH = 5
	fd = fc
d1:
	my = m.G1
	if my == 2 {
		goto d2
	}
	bN = fc
d3:
	mF = m.G1
	fe = 1
	mG = m.G1
	if mG != 0 {
		goto d4
	}
	bO = base.B2i32(al&fe == 0)
d5:
	if bO != 0 {
		goto d6
	}
	ff = fe
d7:
	if ff != 0 {
		goto d8
	}
	K = al
d9:
	mL = m.G1
	if mL != 0 {
		goto ea
	}
	bP = base.B2i32(K == 0)
eb:
	mM = m.G1
	if mM == 0 {
		goto ec
	}
ed:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(bN == 1) != 0 {
		goto ee
	}
	c4 = K
ef:
	mR = m.G1
	if mR == 0 {
		goto eg
	}
	am = c4
p:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(bN == 2) != 0 {
		goto eh
	}
	fi = am
ei:
	mV = m.G1
	if mV == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m5 = m.G1
	if m5 == 1 {
		h = x
		i = bM
		j = aj
		k = y
		l = f
		n = g
		p = O
		o = 16
		goto a
	}
	c9 = bQ
	goto bf
d0:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 12
	mu = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(mu)))
	mv = *(*int32)(unsafe.Add(a, uint32(c2)))
	mw = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	al = mv
	aH = mx
	fd = mw
	goto d1
q:
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = c7
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 4
	m1 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c5
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c6
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 12
	bQ = 0
	goto i
d2:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	bN = mE
	goto d3
d4:
	bO = fd
	goto d5
d6:
	ff = mF
	goto d7
d8:
	mH = m.G1
	fg = 0
	if base.B2i32(mH == fg)|base.B2i32(bN == fg) != 0 {
		goto ek
	}
	c3 = al
el:
	mK = m.G1
	if mK == 0 {
		goto em
	}
	K = c3
	goto d9
ek:
	m.StepsLeft = b - 1
	mI = Fn5905(m, al, aH, 3697)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		c5 = al
		c6 = bO
		c7 = 0
		goto q
	}
	c3 = mI
	goto el
em:
	bQ = c3
	goto i
ea:
	bP = bO
	goto eb
ec:
	if bP != 0 {
		am = K
		goto p
	}
	if K&2 != 0 {
		am = K
		goto p
	}
	mN = *(*int32)(unsafe.Add(a, uint32(K)))
	if mN&31 != 10 {
		am = K
		goto p
	}
	goto ed
ee:
	m.StepsLeft = b - 1
	mP = Fn3314(m, K, aH)
	a = m.M
	b = m.StepsLeft
	fh = 1
	mQ = m.G1
	if mQ == fh {
		c5 = K
		c6 = bP
		c7 = fh
		goto q
	}
	c4 = mP
	goto ef
eg:
	bQ = c4
	goto i
eh:
	m.StepsLeft = b - 1
	mT = Fn5936(m, am, aH)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		c5 = am
		c6 = bP
		c7 = 2
		goto q
	}
	fi = mT
	goto ei
ej:
	bQ = fi
	goto i
bg:
	da = 0
	m7 = m.G1
	if m7 == 2 {
		goto en
	}
	an = c9
	aa = x
	fj = da
	fk = da
eo:
	ng = m.G1
	if ng == 2 {
		goto ep
	}
	aI = da
eq:
	nn = m.G1
	if nn == 0 {
		goto er
	}
	C = fj
	bS = fk
es:
	np = m.G1
	if bS != 0 {
		goto et
	}
	fm = 1
eu:
	if fm != 0 {
		goto ev
	}
	L = an
ew:
	nu = m.G1
	if nu != 0 {
		goto ex
	}
	aJ = base.B2i32(L == 0)
ey:
	nv = m.G1
	if nv == 0 {
		goto ez
	}
eA:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(aI == 1) != 0 {
		goto eB
	}
	dc = L
eC:
	nA = m.G1
	if nA == 0 {
		dd = dc
		goto J
	}
	aK = dc
r:
	nB = m.G1
	if nB == 0 {
		goto eD
	}
	bT = aK
	bU = aa
eE:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(aI == 2) != 0 {
		goto eF
	}
eG:
	nE = m.G1
	if nE == 0 {
		goto eH
	}
	bV = bT
eI:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(aI == 3) != 0 {
		goto eJ
	}
	fq = bV
eK:
	dd = fq
J:
	nK = m.G1
	if nK == 0 {
		goto eL
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	nU = m.G1
	if nU == 1 {
		h = x
		i = c9
		j = aj
		k = y
		l = f
		n = g
		p = O
		o = 17
		goto a
	}
	fs = fr
	goto bh
en:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 16
	nb = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(bR)))
	nd = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	an = nc
	aa = nf
	fj = nd
	fk = ne
	goto eo
j:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = bZ
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bW
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = bY
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 16
	fr = 0
	goto K
ep:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	aI = nm
	goto eq
er:
	no = m.G0
	fl = no - 16
	m.G0 = fl
	C = fl
	bS = base.B2i32(an&1 == 0)
	goto es
et:
	fm = np
	goto eu
ev:
	nq = m.G1
	fn = 0
	if base.B2i32(nq == fn)|base.B2i32(aI == fn) != 0 {
		goto eM
	}
	db = an
eN:
	nt = m.G1
	if nt == 0 {
		dd = db
		goto J
	}
	L = db
	goto ew
eM:
	m.StepsLeft = b - 1
	nr = Fn5911(m, an, aa)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		bW = an
		bX = aa
		bY = bS
		bZ = 0
		goto j
	}
	db = nr
	goto eN
ex:
	aJ = bS
	goto ey
ez:
	if aJ != 0 {
		aK = L
		goto r
	}
	if L&2 != 0 {
		aK = L
		goto r
	}
	nw = *(*int32)(unsafe.Add(a, uint32(L)))
	if nw&31 != 10 {
		aK = L
		goto r
	}
	goto eA
eB:
	m.StepsLeft = b - 1
	ny = Fn3302(m, L, aa)
	a = m.M
	b = m.StepsLeft
	fo = 1
	nz = m.G1
	if nz == fo {
		bW = L
		bX = aa
		bY = aJ
		bZ = fo
		goto j
	}
	dc = ny
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	bT = C + 12
	bU = C + 8
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn5876(m, bT, bU)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		bW = bT
		bX = bU
		bY = aJ
		bZ = 2
		goto j
	}
	goto eG
eH:
	nF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bV = nG
	goto eI
eJ:
	fp = 1
	m.StepsLeft = b - 1
	nI = Fn8618(m, bV, 43, fp, C)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == fp {
		bW = bV
		bX = bU
		bY = aJ
		bZ = 3
		goto j
	}
	fq = nI
	goto eK
eL:
	m.G0 = C + 16
	fr = dd
	goto K
bi:
	m.G0 = c - -64
	m.StepsLeft = b
	return aL
}
func Fn4010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ce, cf, cg, ch, ci, D, cj, ck, cl, cm, ab, ac, ad, ae, cn int32
	var co, cp, cq, cr, cs, ct, cu, aV, cv, cw, cx, cy, cz, l, cA, cB int32
	var cC, cD, cE, cF, cG, cH, r, s, aW, af, E, t, ag, ah, cI, cJ int32
	var cK, cL, cM, cN, cO, d, cP, cQ, ai, k, cR, aX, cS, cT, cU, cV int32
	var cW, aj, cX, cY, cZ, aY, aZ, a0, c0, c1, c2, c3, c4, c5, c6, a1 int32
	var c7, c8, ak, a2, a3, c9, al, a4, F, G, o, am, da, db, a5, a6 int32
	var an, dc, H, dd, a7, de, df, dg, dh, di, ao, dj, dk, dl, ap, I int32
	var a8, dm, a9, dn, do, dp, dq, dr, ds, dt, du, ba, dv, dw, aq, dx int32
	var dy, dz, dA, dB, dC, dD, ar, dE, dF, dG, dH, dI, bb, as, dJ, dK int32
	var dL, dM, dN, dO, dP, at, dQ, dR, dS, bc, dT, au, dU, av, dV, e int32
	var dW, dX, bd, dY, c, dZ, d0, aw, d1, be, d2, d3, d4, d5, d6, ax int32
	var d7, d8, d9, u, ay, bf, ea, eb, ec, ed, ee, ef, eg, bg, eh, ei int32
	var J, ej, bh, bi, ek, el, bj, em, bk, en, eo, ep, eq, er, es, az int32
	var et, eu, ev, bl, ew, bm, ex, K, ey, L, ez, bn, eA, eB, eC, eD int32
	var eE, N, eF, eG, eH, eI, aA, aB, v, bo, eJ, eK, eL, eM, eN, eO int32
	var eP, bp, eQ, eR, aC, aD, eS, bq, eT, eU, br, eV, eW, eX, eY, eZ int32
	var e0, e1, O, e2, e3, e4, bs, e5, bt, aE, e6, bu, e7, e8, e9, fa int32
	var fb, aF, fc, fd, fe, w, aG, bv, ff, fg, fh, fi, fj, fk, fl, bw int32
	var fm, fn, P, fo, bx, by, fp, fq, bz, fr, bA, fs, ft, fu, fv, fw int32
	var fx, aH, fy, fz, fA, bB, fB, bC, fC, Q, fD, bD, bE, aI, fE, bF int32
	var fF, fG, fH, fI, fJ, aJ, fK, fL, fM, x, aK, bG, fN, fO, fP, fQ int32
	var fR, fS, fT, bH, fU, fV, R, fW, bI, bJ, fX, fY, bK, fZ, bL, f0 int32
	var f1, f2, f3, f4, f5, aL, f6, f7, f8, bM, f9, bN, ga, gb, S, gc int32
	var gd, ge, y, gf, gg, gh, bO, gi, gj, gk, gl, gm, T, gn, gp, gq int32
	var gr, aM, aN, U, bP, gs, gt, gu, gv, gw, gx, gy, bQ, gz, gA, aO int32
	var aP, gB, bR, gC, gD, gE, gF, gG, gH, gI, gJ, gK, V, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, z, gT, gU, gV, gW, gX, A, gY, gZ, g0, g1 int32
	var g2, p, bS, aQ, aR, aS, g3, g4, g5, g6, g7, g8, g9, aT, ha, hb int32
	var W, hc, bT, bU, q, bV, bW, X, hd, he, hf, B, Y, hg, bX, hh int32
	var hi, bY, Z, bZ, b0, b1, b2, b3, b4, b5, b6, b7, hj, hk, aU, hl int32
	var hm, hn, ho, b8, hp, b9, ca, cb, cc, cd, hq, hr, hs, ht, hu, hv int32
	var C, hw, hx, hy, hz, hA, hB, f, g, h, i, hC, hD, hE, hF, hG int32
	var hH, n, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, aa, hT, hU int32
	var hV int32
	var hW, hX int64
	_, _, _, _, _, _ = c9, gd, gC, gQ, ho, hB
	j = 0
	ce = m.G1
	if ce == 2 {
		goto n
	}
	ab = l0
	ac = l1
	ad = l2
	ae = l3
o:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto p
	}
	aV = 0
q:
	if base.B2i32(cn == 0)|base.B2i32(aV == 0) != 0 {
		goto r
	}
s:
	hM = m.G1
	if hM == 0 {
		goto t
	}
	m.StepsLeft = b
	return
n:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	ck = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ab = cj
	ac = ck
	ad = cl
	ae = cm
	goto o
u:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ae
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 16
	m.StepsLeft = b
	return
p:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aV = cu
	goto q
r:
	cv = m.G1
	if cv == 2 {
		goto v
	}
	r = ab
	s = ac
	aW = j
	af = j
	E = ad
	t = j
	ag = ae
	ah = j
w:
	cI = m.G1
	if cI == 2 {
		goto x
	}
	d = j
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	k = aW
A:
	cR = m.G1
	aX = 0
	if base.B2i32(cR == aX)|base.B2i32(d == aX) != 0 {
		goto B
	}
	au = af
C:
	dU = m.G1
	if dU != 0 {
		goto D
	}
	av = base.B2i32(au == 0)
E:
	dV = m.G1
	if dV == 0 {
		goto F
	}
	e = av
G:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	c = s
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	aw = r
K:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	bm = aw
M:
	ex = m.G1
	if ex != 0 {
		goto N
	}
	K = base.B2i32(E == 0)
O:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	L = K
Q:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
	bt = L
S:
	aE = bt
T:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
	bC = aE
V:
	fC = m.G1
	if fC != 0 {
		goto W
	}
	Q = base.B2i32(t == 0)
X:
	fD = m.G1
	if fD == 0 {
		goto Y
	}
	aI = Q
Z:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	bN = aI
ab:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	S = bN
ad:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
af:
	y = S
d:
	gf = m.G1
	if gf == 0 {
		goto ag
	}
ah:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
al:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
c:
	hA = m.G1
	if hA == 0 {
		goto an
	}
ao:
	hL = m.G1
	if hL == 1 {
		goto u
	}
	goto s
v:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 32
	cz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	r = cA
	s = cH
	aW = cF
	af = cG
	E = cB
	t = cD
	ag = cC
	ah = cE
	goto w
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = i
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = h
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 32
	goto ao
x:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	d = cO
	goto y
z:
	cQ = m.G0
	ai = cQ - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = -1
	k = ai
	goto A
B:
	cS = m.G1
	if cS == 2 {
		goto ap
	}
	aY = j
	aZ = j
	a0 = j
aq:
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	a1 = j
as:
	c7 = m.G1
	if c7 == 0 {
		goto at
	}
	F = 0
	G = aY
	o = aZ
	am = a0
au:
	da = m.G1
	if da == 0 {
		goto av
	}
	a5 = am
aw:
	a6 = G
	an = a5
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = m.G1
	if dc == 0 {
		goto ay
	}
	H = a6
az:
	dd = m.G1
	a7 = 0
	if base.B2i32(dd == a7)|base.B2i32(a1 == a7) != 0 {
		goto aA
	}
aB:
	dI = m.G1
	if dI == 0 {
		goto aC
	}
aD:
	as = H
e:
	dJ = m.G1
	if dJ == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dT = m.G1
	if dT == 1 {
		f = r
		g = s
		h = af
		i = 0
		goto a
	}
	au = bc
	goto C
ap:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	cY = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aY = cZ
	aZ = cX
	a0 = cY
	goto aq
aF:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(at))) = o
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = H
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	bc = 0
	goto f
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a1 = c6
	goto as
at:
	c8 = m.G0
	ak = c8 - 16
	m.G0 = ak
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = 1
	c9 = 18718844
	al = *(*int32)(unsafe.Add(a, _consts[35]))
	if al != 0 {
		goto aG
	}
	a4 = a3
aH:
	*(*int32)(unsafe.Add(a, _consts[35])) = a4
	*(*int32)(unsafe.Add(a, uint32(ak))) = a2
	F = a2
	G = a3
	o = ak
	am = al
	goto au
aG:
	a4 = al
	goto aH
av:
	if am == 0 {
		goto aI
	}
	if F != 0 {
		goto aJ
	}
aK:
	a5 = 100
	goto aw
aI:
	*(*int32)(unsafe.Add(a, _consts[36])) = F
	as = G
	goto e
aJ:
	db = *(*int32)(unsafe.Add(a, _consts[36]))
	if F == db {
		as = G
		goto e
	}
	goto aK
ay:
	hW = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = hW
	hX = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(o))) = hX
	H = 0
	goto az
aA:
	de = m.G1
	if de == 2 {
		goto aL
	}
	ap = o
	I = 0
	a8 = 0
aM:
	dm = m.G1
	if dm != 0 {
		goto aN
	}
	a9 = 0
aO:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aP
	}
	ba = 0
aQ:
	if base.B2i32(dn == 0)|base.B2i32(ba == 0) != 0 {
		goto aR
	}
	aq = I
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dH = m.G1
	if dH == 1 {
		goto aF
	}
	goto aB
aU:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a9
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	goto g
aL:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)))
	dk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = dj
	I = dk
	a8 = dl
	goto aM
aN:
	a9 = a8
	goto aO
aP:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ba = du
	goto aQ
aR:
	m.StepsLeft = b - 1
	dv = Fn9689(m, ap, I)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aU
	}
	aq = dv
	goto aS
aT:
	if aq != 0 {
		goto aV
	}
aW:
	goto g
aV:
	*(*int32)(unsafe.Add(a, _consts[6])) = aq
	goto aW
aC:
	bb = an - 1
	if bb != 0 {
		a6 = H
		an = bb
		goto ax
	}
	goto aD
aE:
	m.G0 = o + 16
	bc = as
	goto f
D:
	av = au
	goto E
F:
	if av != 0 {
		goto c
	}
	e = k + 28
	goto G
H:
	m.StepsLeft = b - 1
	dX = Fn4005(m, r, s, e)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dY = m.G1
	if dY == bd {
		f = r
		g = s
		h = e
		i = bd
		goto a
	}
	c = dX
	goto I
J:
	d0 = base.B2i32(c == 0)
	if c == 0 {
		goto c
	}
	aw = d0
	goto K
L:
	be = 0
	d2 = m.G1
	if d2 == 2 {
		goto aX
	}
	u = 16992630
	ay = c
	bf = be
aY:
	ea = m.G1
	if ea == 2 {
		goto aZ
	}
	bg = be
a0:
	eh = m.G1
	if eh == 0 {
		goto a1
	}
	J = bf
a2:
	ej = m.G1
	bh = 0
	if base.B2i32(ej == bh)|base.B2i32(bg == bh) != 0 {
		goto a3
	}
	bj = u
a4:
	em = m.G1
	if em == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ew = m.G1
	if ew == 1 {
		f = aw
		g = c
		h = e
		i = 2
		goto a
	}
	bm = bl
	goto M
aX:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	u = d7
	ay = d8
	bf = d9
	goto aY
a6:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(az))) = u
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = J
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bl = 0
	goto h
aZ:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bg = eg
	goto a0
a1:
	m.StepsLeft = b - 1
	ei = Fn9833(m, u)
	a = m.M
	b = m.StepsLeft
	J = ei
	goto a2
a3:
	bi = 1
	m.StepsLeft = b - 1
	ek = Fn9807(m, u, bi, J, ay)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == bi {
		goto a6
	}
	bj = ek
	goto a4
a5:
	if bj != J {
		goto a7
	}
	bk = 0
a8:
	bl = bk
	goto h
a7:
	bk = -1
	goto a8
N:
	K = bm
	goto O
P:
	if K != 0 {
		aE = K
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	L = k + 16
	goto Q
R:
	bn = 0
	eA = m.G1
	if eA == 2 {
		goto a9
	}
	aA = c
	aB = 16943068
	v = L
	bo = bn
ba:
	eJ = m.G1
	if eJ == 2 {
		goto bb
	}
	bp = bn
bc:
	eQ = m.G1
	if eQ == 0 {
		goto bd
	}
	aD = bo
be:
	eS = m.G1
	bq = 0
	if base.B2i32(eS == bq)|base.B2i32(bp == bq) != 0 {
		goto bf
	}
	br = v
bg:
	eV = m.G1
	if eV == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e5 = m.G1
	if e5 == 1 {
		f = L
		g = c
		h = e
		i = 3
		goto a
	}
	bt = bs
	goto S
a9:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	eG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aA = eF
	aB = eG
	v = eH
	bo = eI
	goto ba
bi:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aA
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aD
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	bs = 0
	goto i
bb:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bp = eP
	goto bc
bd:
	eR = m.G0
	aC = eR - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = v
	aD = aC
	goto be
bf:
	m.StepsLeft = b - 1
	eT = Fn9670(m, aA, aB, v)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bi
	}
	br = eT
	goto bg
bh:
	m.G0 = aD + 16
	bs = br
	goto i
U:
	bu = 0
	e7 = m.G1
	if e7 == 2 {
		goto bj
	}
	w = ag
	aG = c
	bv = bu
bk:
	ff = m.G1
	if ff == 2 {
		goto bl
	}
	bw = bu
bm:
	fm = m.G1
	if fm == 0 {
		goto bn
	}
	P = bv
bo:
	fo = m.G1
	bx = 0
	if base.B2i32(fo == bx)|base.B2i32(bw == bx) != 0 {
		goto bp
	}
	bz = w
bq:
	fr = m.G1
	if fr == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fB = m.G1
	if fB == 1 {
		f = aE
		g = c
		h = e
		i = 4
		goto a
	}
	bC = bB
	goto V
bj:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 12
	fb = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(aF)))
	fd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	w = fc
	aG = fd
	bv = fe
	goto bk
bs:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = w
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = P
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	bB = 0
	goto j
bl:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bw = fl
	goto bm
bn:
	m.StepsLeft = b - 1
	fn = Fn9833(m, w)
	a = m.M
	b = m.StepsLeft
	P = fn
	goto bo
bp:
	by = 1
	m.StepsLeft = b - 1
	fp = Fn9807(m, w, by, P, aG)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == by {
		goto bs
	}
	bz = fp
	goto bq
br:
	if bz != P {
		goto bt
	}
	bA = 0
bu:
	bB = bA
	goto j
bt:
	bA = -1
	goto bu
W:
	Q = bC
	goto X
Y:
	if Q != 0 {
		y = Q
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bE = base.B2i32(bD == 0)
	if bD == 0 {
		y = bE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ah
	aI = bE
	goto Z
aa:
	bF = 0
	fF = m.G1
	if fF == 2 {
		goto bv
	}
	x = 16992742
	aK = c
	bG = bF
bw:
	fN = m.G1
	if fN == 2 {
		goto bx
	}
	bH = bF
by:
	fU = m.G1
	if fU == 0 {
		goto bz
	}
	R = bG
bA:
	fW = m.G1
	bI = 0
	if base.B2i32(fW == bI)|base.B2i32(bH == bI) != 0 {
		goto bB
	}
	bK = x
bC:
	fZ = m.G1
	if fZ == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f9 = m.G1
	if f9 == 1 {
		f = aI
		g = c
		h = e
		i = 5
		goto a
	}
	bN = bM
	goto ab
bv:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	x = fK
	aK = fL
	bG = fM
	goto bw
bE:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = x
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = R
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	bM = 0
	goto k
bx:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	bH = fT
	goto by
bz:
	m.StepsLeft = b - 1
	fV = Fn9833(m, x)
	a = m.M
	b = m.StepsLeft
	R = fV
	goto bA
bB:
	bJ = 1
	m.StepsLeft = b - 1
	fX = Fn9807(m, x, bJ, R, aK)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == bJ {
		goto bE
	}
	bK = fX
	goto bC
bD:
	if bK != R {
		goto bF
	}
	bL = 0
bG:
	bM = bL
	goto k
bF:
	bL = -1
	goto bG
ac:
	gb = *(*int32)(unsafe.Add(a, uint32(k)+24))
	S = gb
	goto ad
ae:
	m.StepsLeft = b - 1
	gd = Fn9670(m, c, t, S)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		f = S
		g = c
		h = e
		i = 6
		goto a
	}
	goto af
ag:
	gg = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(k))) = gg
	goto ah
ai:
	bO = 0
	gi = m.G1
	if gi == 2 {
		goto bH
	}
	aM = c
	aN = 17012304
	U = k
	bP = bO
bI:
	gs = m.G1
	if gs == 2 {
		goto bJ
	}
	bQ = bO
bK:
	gz = m.G1
	if gz == 0 {
		goto bL
	}
	aP = bP
bM:
	gB = m.G1
	bR = 0
	if base.B2i32(gB == bR)|base.B2i32(bQ == bR) != 0 {
		goto bN
	}
bO:
	gE = m.G1
	if gE == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gO = m.G1
	if gO == 1 {
		f = y
		g = c
		h = e
		i = 7
		goto a
	}
	goto aj
bH:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 16
	gm = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(T)))
	gp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aM = gn
	aN = gp
	U = gq
	bP = gr
	goto bI
bQ:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aP
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 16
	goto l
bJ:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bQ = gy
	goto bK
bL:
	gA = m.G0
	aO = gA - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = U
	aP = aO
	goto bM
bN:
	m.StepsLeft = b - 1
	gC = Fn9670(m, aM, aN, U)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto bQ
	}
	goto bO
bP:
	m.G0 = aP + 16
	goto l
ak:
	m.StepsLeft = b - 1
	gQ = Fn9076(m, 0, c)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		f = y
		g = c
		h = e
		i = 8
		goto a
	}
	goto al
am:
	z = 0
	gT = m.G1
	if gT == 2 {
		goto bR
	}
	p = c
	bS = z
	aQ = z
	aR = z
	aS = z
bS:
	g3 = m.G1
	if g3 == 2 {
		goto bT
	}
	aT = z
bU:
	ha = m.G1
	if ha == 0 {
		goto bV
	}
	W = bS
bW:
	hc = m.G1
	if hc == 0 {
		goto bX
	}
	bT = W
	bU = aS
bY:
	q = bT
	bV = aQ
	bW = aR
	X = bU
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = m.G1
	if hd == 0 {
		goto b0
	}
	B = bV
	Y = bW
b1:
	hg = m.G1
	bX = 0
	if base.B2i32(hg == bX)|base.B2i32(aT == bX) != 0 {
		goto b2
	}
b3:
	hi = m.G1
	if hi == 0 {
		goto b4
	}
	b1 = q
	b2 = Y
	b3 = X
b5:
	b4 = b1
	b5 = B
	b6 = b2
	b7 = b3
b6:
	hj = m.G1
	if hj == 0 {
		goto b7
	}
	aU = b4
b8:
	hl = m.G1
	if hl == 0 {
		goto b9
	}
ca:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(aT == 1) != 0 {
		goto cb
	}
b:
	hz = m.G1
	if hz == 1 {
		f = y
		g = c
		h = e
		i = 9
		goto a
	}
	goto c
bR:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 20
	gX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(A)))
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	p = gY
	bS = gZ
	aQ = g2
	aR = g0
	aS = g1
	goto bS
m:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = cd
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ca
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 20
	goto b
bT:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	aT = g9
	goto bU
bV:
	hb = *(*int32)(unsafe.Add(a, _consts[40]))
	W = base.B2i32(hb <= 0)
	goto bW
bX:
	if W != 0 {
		b4 = W
		b5 = aQ
		b6 = aR
		b7 = aS
		goto b6
	}
	bT = 18716560
	bU = 0
	goto bY
b0:
	he = *(*int32)(unsafe.Add(a, uint32(q+4)))
	hf = *(*int32)(unsafe.Add(a, uint32(q)))
	B = hf
	Y = he
	goto b1
b2:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, p, Y)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		b9 = q
		ca = B
		cb = Y
		cc = X
		cd = 0
		goto m
	}
	goto b3
b4:
	bY = q + 8
	Z = X + 1
	bZ = *(*int32)(unsafe.Add(a, _consts[40]))
	b0 = base.B2i32(Z < bZ)
	if Z < bZ {
		q = bY
		bV = B
		bW = b0
		X = Z
		goto bZ
	}
	b1 = bY
	b2 = b0
	b3 = Z
	goto b5
b7:
	hk = *(*int32)(unsafe.Add(a, _consts[41]))
	aU = base.B2i32(hk == p)
	goto b8
b9:
	if aU != 0 {
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, _consts[42]))
	if hm == p {
		goto b
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	ho = Fn9797(m, p)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	hp = m.G1
	if hp == b8 {
		b9 = aU
		ca = b5
		cb = b6
		cc = b7
		cd = b8
		goto m
	}
	goto b
an:
	m.StepsLeft = b - 1
	hB = Fn9662(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4313(m *base.Module, l0 int32) int32 {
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
	fW = Fn6087(m, J, 5, 16860535, 3377)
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
	f1 = Fn7607(m, aY, ah)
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
	dh = *(*int32)(unsafe.Add(a, _consts[43]))
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if f4 != 0 {
		b6 = dh
		goto bY
	}
	a0 = dh
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn3986(m, a0, 16867793, 0)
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
	Fn3986(m, b6, 16831799, 0)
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
	gJ = *(*int32)(unsafe.Add(a, _consts[44]))
	gK = *(*int32)(unsafe.Add(a, _consts[5]))
	b9 = gK
	ca = gJ
	goto b7
b8:
	m.StepsLeft = b - 1
	gM = Fn7520(m, b9, a7, b8, ca)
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
	g0 = Fn4295(m, aj, ds, dt, dt, a9)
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
	hl = Fn3561(m, K)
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
	ho = *(*int32)(unsafe.Add(a, _consts[45]))
	bb = ho
	goto cj
ck:
	m.StepsLeft = b - 1
	hq = Fn3590(m, t, bb)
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
	hv = Fn7521(m, t, bc)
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
	ce = Fn6050(m, K)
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
	Fn4460(m, t, al)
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
	Fn8424(m, t)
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
	hV = Fn4309(m, be)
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
	h2 = Fn4309(m, bf)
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
	iq = *(*int32)(unsafe.Add(a, _consts[44]))
	ir = *(*int32)(unsafe.Add(a, _consts[5]))
	cm = ir
	cn = iq
	goto cM
cN:
	m.StepsLeft = b - 1
	it = Fn7520(m, cm, bk, cl, cn)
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
	iH = Fn4295(m, ar, 2, dR, dR, bm)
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
	i2 = Fn3561(m, L)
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
	i5 = *(*int32)(unsafe.Add(a, _consts[45]))
	bp = i5
	goto cY
cZ:
	m.StepsLeft = b - 1
	i7 = Fn3590(m, u, bp)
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
	jc = Fn7521(m, u, bq)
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
	cr = Fn6050(m, L)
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
	Fn4460(m, u, as)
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
	Fn8424(m, u)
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
	jR = Fn3348(m)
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
	jU = Fn5715(m, bv)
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
	kc = Fn4311(m, bw)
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
	kx = *(*int32)(unsafe.Add(a, _consts[4]))
	cD = kx
	goto dw
dx:
	cE = 0
	m.StepsLeft = b - 1
	kz = Fn7520(m, cE, cE, by, cD)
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
	kN = Fn3590(m, n, 2)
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
	kV = *(*int32)(unsafe.Add(a, _consts[46]))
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
	kY = Fn7932(m, 16856401, 7)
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
	*(*int32)(unsafe.Add(a, _consts[46])) = cG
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
	lk = Fn8630(m, bA, cI, cJ, cK, cL, en)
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
	lR = Fn6087(m, N, 5, 16860535, 3377)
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
	mf = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	mh = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	s = me
	eB = mf
	eC = mh
	aC = mg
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
	mt = Fn3561(m, s)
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
	bI = *(*int32)(unsafe.Add(a, _consts[45]))
	if bI == B {
		O = s
		W = bI
		X = B
		Y = aC
		goto j
	}
	m.StepsLeft = b - 1
	eH = Fn3614(m)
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
	my = Fn7535(m, s)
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
	mB = Fn3568(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mC = Fn3568(m, aD)
	a = m.M
	b = m.StepsLeft
	bJ = mC
	bK = mB
	goto en
eo:
	m.StepsLeft = b - 1
	mE = Fn7559(m, s, bK, bJ)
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
	mH = Fn4277(m, O)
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
	mK = Fn7565(m, bL)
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
	no = Fn4295(m, aL, C, cV, cV, P)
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
	Fn7554(m, P, 0)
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
	nw = Fn7627(m, P, C)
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
	nC = Fn7558(m, P, 16951779, eZ)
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
	nF = Fn7627(m, P, ab)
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
	nV = Fn4309(m, bR)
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
	oj = Fn3561(m, Q)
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
	om = *(*int32)(unsafe.Add(a, _consts[45]))
	bV = om
	goto e6
e7:
	m.StepsLeft = b - 1
	oo = Fn3590(m, x, bV)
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
	ot = Fn7521(m, x, bW)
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
	c1 = Fn6050(m, Q)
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
	Fn4460(m, x, aR)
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
	Fn8424(m, x)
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
	oR = Fn7521(m, n, 0)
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
func Fn4490(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, c, aE, aF, aG, bJ int32
	var bK, bL, bM, bN, bO, bP, d, bQ, bR, aH, aI, bS, z, al, i, bT int32
	var bU, A, bV, aJ, bW, bX, q, bY, bZ, B, b0, b1, C, b2, aK, b3 int32
	var D, b4, aL, b5, b6, am, b7, b8, E, b9, F, ca, cb, cc, cd, ce int32
	var cf, aM, cg, k, ch, ci, cj, ck, cl, cm, cn, aN, co, aO, cp, cq int32
	var aP, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, aQ, cC, cD, cE int32
	var G, cF, H, cG, cH, aR, an, aS, aT, aU, aV, cI, aW, u, aX, cJ int32
	var I, n, cK, aY, ao, cL, cM, cN, J, cO, aZ, ap, cP, aq, cQ, cR int32
	var v, cS, cT, cU, cV, cW, cX, a0, r, cY, cZ, K, c0, c1, L, c2 int32
	var a1, a2, ar, c3, c4, c5, a3, a4, as, c6, c7, N, c8, O, c9, da int32
	var db, dc, dd, de, a5, df, l, dg, dh, di, dj, dk, dl, dm, a6, dn int32
	var a7, do, dp, a8, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, a9 int32
	var dB, dC, dD, P, dE, Q, dF, dG, ba, at, bb, bc, bd, be, dH, bf int32
	var bg, dI, R, S, dJ, T, dK, dL, dM, dN, dO, bh, dP, bi, dQ, U int32
	var V, dR, W, dS, dT, dU, dV, dW, bj, dX, bk, dY, X, Y, dZ, Z int32
	var d0, d1, d2, d3, d4, bl, d5, bm, d6, aa, ab, d7, ac, d8, d9, ea int32
	var eb, ec, bn, ed, bo, ee, ad, ae, ef, af, eg, eh, ei, ej, ek, ag int32
	var el, em, ah, en, au, av, eo, ep, ai, eq, er, bp, bq, es, aw, et int32
	var eu, ev, e, f, g, ew, ex, ey, ez, eA, eB, w, eC, eD, eE int32
	var eF, o, eG, ax, x, eH, ay, eI, az, br, bs, bt, aj, eJ, aA, bu int64
	var p, s, eK, aB, j, eL, aC, eM, aD, bv, bw, bx, ak, eN, by, bz int64
	var h int64
	_, _, _, _, _ = dL, dT, d1, d9, eh
	y = 0
	bA = m.G1
	if bA == 2 {
		goto m
	}
	c = l0
	aE = y
	aF = y
	aG = y
	o = 0
n:
	bJ = m.G1
	if bJ == 2 {
		goto o
	}
	d = y
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	z = aE
	al = aF
	i = aG
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	A = al
t:
	bV = m.G1
	aJ = 0
	if base.B2i32(bV == aJ)|base.B2i32(d == aJ) != 0 {
		goto u
	}
	q = A
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	B = z
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	C = B
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	D = C
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	ax = o
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
F:
	am = D
	x = ax
d:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	E = am
H:
	b9 = m.G1
	if b9 == 0 {
		goto I
	}
	F = E
J:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	H = F
L:
	cG = m.G1
	if cG == 0 {
		goto M
	}
	aS = H
	aT = q
	bu = x
N:
	aU = aS
	aV = aT
	p = bu
O:
	cI = m.G1
	if cI == 0 {
		goto P
	}
	I = aU
	n = aV
Q:
	cK = m.G1
	if I != 0 {
		goto R
	}
	aY = 1
S:
	if aY != 0 {
		goto T
	}
	aq = I
U:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	v = aq
X:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
Z:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 7) != 0 {
		goto ac
	}
ad:
	a0 = v
	r = n
	s = p
ae:
	cY = m.G1
	if cY == 0 {
		goto af
	}
	K = a0
ag:
	c0 = m.G1
	if c0 == 0 {
		goto ah
	}
	L = K
ai:
	c2 = m.G1
	if c2 == 0 {
		goto aj
	}
	ar = L
ak:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
	aB = s
am:
	c5 = m.G1
	if c5 == 0 {
		goto an
	}
	a4 = ar
ao:
	as = a4
	j = aB
e:
	c6 = m.G1
	if c6 == 0 {
		goto ap
	}
	N = as
aq:
	c8 = m.G1
	if c8 == 0 {
		goto ar
	}
	O = N
as:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 9) != 0 {
		goto at
	}
	Q = O
au:
	dF = m.G1
	if dF == 0 {
		goto av
	}
	bb = Q
	bc = r
aw:
	bd = bb
	be = bc
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	R = bd
	S = be
az:
	dJ = m.G1
	if dJ == 0 {
		goto aA
	}
	T = S
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
aC:
	dN = m.G1
	if dN == 0 {
		goto aD
	}
aE:
	bh = T
aF:
	dP = m.G1
	if dP == 0 {
		goto aG
	}
	U = R
	V = bh
aH:
	dR = m.G1
	if dR == 0 {
		goto aI
	}
	W = V
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
aK:
	dV = m.G1
	if dV == 0 {
		goto aL
	}
aM:
	bj = W
aN:
	dX = m.G1
	if dX == 0 {
		goto aO
	}
	X = U
	Y = bj
aP:
	dZ = m.G1
	if dZ == 0 {
		goto aQ
	}
	Z = Y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(d == 12) != 0 {
		goto aR
	}
aS:
	d3 = m.G1
	if d3 == 0 {
		goto aT
	}
aU:
	bl = Z
aV:
	d5 = m.G1
	if d5 == 0 {
		goto aW
	}
	aa = X
	ab = bl
aX:
	d7 = m.G1
	if d7 == 0 {
		goto aY
	}
	ac = ab
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 13) != 0 {
		goto aZ
	}
a0:
	eb = m.G1
	if eb == 0 {
		goto a1
	}
a2:
	bn = ac
a3:
	ed = m.G1
	if ed == 0 {
		goto a4
	}
	ad = aa
	ae = bn
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	af = ae
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 14) != 0 {
		goto a7
	}
a8:
	ej = m.G1
	if ej == 0 {
		goto a9
	}
ba:
	ag = af
bb:
	el = m.G1
	if el == 0 {
		goto bc
	}
	ah = ad
bd:
	en = m.G1
	if en == 0 {
		goto be
	}
	av = ah
bf:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 15) != 0 {
		goto bg
	}
bh:
	ai = av
k:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 16) != 0 {
		goto bi
	}
bj:
	bp = ai
	bq = ag
	bz = j
bk:
	es = m.G1
	if es != 0 {
		goto bl
	}
	aw = i + 12
bm:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 17) != 0 {
		goto bn
	}
l:
	ev = m.G1
	if ev == 0 {
		goto bo
	}
bp:
	m.StepsLeft = b
	return
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eF = *(*int64)(unsafe.Add(a, uint32(t)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bF
	aE = bI
	aF = bG
	aG = bH
	o = eF
	goto n
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = g
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = h
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 24
	m.StepsLeft = b
	return
o:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	d = bP
	goto p
q:
	bR = m.G0
	aH = bR - 48
	m.G0 = aH
	aI = c + 1400
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	z = aI
	al = bS
	i = aH
	goto r
s:
	if al == 0 {
		goto bq
	}
br:
	A = i + 12
	goto t
bq:
	bU = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if bU == 0 {
		goto l
	}
	goto br
u:
	m.StepsLeft = b - 1
	bW = Fn4659(m, c, 2, A)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		e = z
		f = A
		h = o
		g = 0
		goto a
	}
	q = bW
	goto v
w:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	B = base.B2i32(bZ != 1)
	goto x
y:
	if B != 0 {
		a0 = B
		r = q
		s = o
		goto ae
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+560)))
	C = base.B2i32(b1 == 0)
	goto z
A:
	if C != 0 {
		am = C
		x = o
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+572)))
	b3 = base.B2i32(aK == 0)
	if aK == 0 {
		am = b3
		x = o
		goto d
	}
	D = c + 696
	goto B
C:
	m.StepsLeft = b - 1
	eG = Fn8046(m)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b5 = m.G1
	if b5 == aL {
		e = D
		f = q
		h = o
		g = aL
		goto a
	}
	ax = eG
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(D))) = ax
	goto F
G:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	E = base.B2i32(b8&64 == 0)
	goto H
I:
	if E != 0 {
		aU = E
		aV = q
		p = x
		goto O
	}
	F = i + 16
	goto J
K:
	cb = m.G1
	if cb == 2 {
		goto bs
	}
	k = F
	ay = 0
bt:
	ch = m.G1
	if ch == 2 {
		goto bu
	}
	aN = 0
bv:
	co = m.G1
	if co != 0 {
		goto bw
	}
	aO = 0
bx:
	cp = m.G1
	if cp == 0 {
		goto by
	}
bz:
	cq = m.G1
	aP = 0
	if base.B2i32(cq == aP)|base.B2i32(aN == aP) != 0 {
		goto bA
	}
	az = ay
bB:
	cs = m.G1
	if cs == 0 {
		goto bC
	}
bD:
	cu = m.G1
	if cu == 0 {
		goto bE
	}
bF:
	cv = m.G1
	if cv == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cF = m.G1
	if cF == 1 {
		e = F
		f = q
		h = x
		g = 2
		goto a
	}
	H = G
	goto L
bs:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aM)))
	eH = *(*int64)(unsafe.Add(a, uint32(aM)+4))
	k = cg
	ay = eH
	goto bt
bH:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = k
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = ay
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	G = 0
	goto b
bu:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aN = cn
	goto bv
bw:
	aO = 1
	goto bx
by:
	switch aO {
	case 0:
	case 1:
		goto bD
	default:
		goto bF
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	eI = Fn9667(m)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto bH
	}
	az = eI
	goto bB
bC:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = br
	bs = 1000000000
	bt = base.I64_div_u_s(az, bs)
	*(*int64)(unsafe.Add(a, uint32(k))) = bt
	ct = base.I32_div_u_s(base.I32_wrap_i64(az-bt*bs), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(ct)
	G = 0
	goto b
bE:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(k))) = aj
	G = 0
	goto b
bG:
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	G = -1
	goto b
M:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if H != 0 {
		goto bI
	}
	aA = eJ
bJ:
	*(*int64)(unsafe.Add(a, uint32(c+728))) = aA
	aR = cH * 1000
	if H != 0 {
		goto bK
	}
	an = aR
bL:
	*(*int32)(unsafe.Add(a, uint32(c+736))) = an
	aS = an
	aT = aR
	bu = aA
	goto N
bI:
	aA = 0
	goto bJ
bK:
	an = 0
	goto bL
P:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aW
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c+452))) = u
	*(*int32)(unsafe.Add(a, uint32(c+364))) = u
	*(*int32)(unsafe.Add(a, uint32(c+276))) = u
	*(*int32)(unsafe.Add(a, uint32(c+188))) = u
	*(*int32)(unsafe.Add(a, uint32(c+100))) = u
	aX = c + 1348
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	I = base.B2i32(cJ != 1)
	n = aX
	goto Q
R:
	aY = cK
	goto S
T:
	ao = I
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 3) != 0 {
		goto bN
	}
	J = ao
bO:
	cO = m.G1
	if cO == 0 {
		goto bP
	}
	ap = J
bQ:
	cP = m.G1
	if cP == 0 {
		v = ap
		goto X
	}
	aq = ap
	goto U
bN:
	m.StepsLeft = b - 1
	cM = Fn4660(m, c, 2147483647)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		e = ao
		f = n
		h = p
		g = 3
		goto a
	}
	J = cM
	goto bO
bP:
	aZ = base.B2i32(J == 0)
	if J == 0 {
		ao = aZ
		goto bM
	}
	ap = aZ
	goto bQ
V:
	m.StepsLeft = b - 1
	Fn4662(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		e = aq
		f = n
		h = p
		g = 4
		goto a
	}
	goto W
Y:
	m.StepsLeft = b - 1
	Fn4663(m, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		e = v
		f = n
		h = p
		g = 5
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4661(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		e = v
		f = n
		h = p
		g = 6
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4664(m, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		e = v
		f = n
		h = p
		g = 7
		goto a
	}
	goto ad
af:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	K = base.B2i32(cZ == 0)
	goto ag
ah:
	if K != 0 {
		bp = K
		bq = r
		bz = s
		goto bk
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+560)))
	L = base.B2i32(c1 == 0)
	goto ai
aj:
	if L != 0 {
		as = L
		j = s
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+572)))
	a2 = base.B2i32(a1 == 0)
	if a1 == 0 {
		as = a2
		j = s
		goto e
	}
	ar = a2
	goto ak
al:
	m.StepsLeft = b - 1
	eK = Fn8046(m)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		e = ar
		f = r
		h = s
		g = 8
		goto a
	}
	aB = eK
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(c+664))) = 0
	a3 = c + 704
	*(*int64)(unsafe.Add(a, uint32(a3))) = aB
	a4 = a3
	goto ao
ap:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	N = base.B2i32(c7&64 == 0)
	goto aq
ar:
	if N != 0 {
		bd = N
		be = r
		goto ax
	}
	O = i + 16
	goto as
at:
	da = m.G1
	if da == 2 {
		goto bR
	}
	l = O
	aC = 0
bS:
	dg = m.G1
	if dg == 2 {
		goto bT
	}
	a6 = 0
bU:
	dn = m.G1
	if dn != 0 {
		goto bV
	}
	a7 = 0
bW:
	do = m.G1
	if do == 0 {
		goto bX
	}
bY:
	dp = m.G1
	a8 = 0
	if base.B2i32(dp == a8)|base.B2i32(a6 == a8) != 0 {
		goto bZ
	}
	aD = aC
b0:
	dr = m.G1
	if dr == 0 {
		goto b1
	}
b2:
	dt = m.G1
	if dt == 0 {
		goto b3
	}
b4:
	du = m.G1
	if du == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dE = m.G1
	if dE == 1 {
		e = O
		f = r
		h = j
		g = 9
		goto a
	}
	Q = P
	goto au
bR:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(a5)))
	eL = *(*int64)(unsafe.Add(a, uint32(a5)+4))
	l = df
	aC = eL
	goto bS
b6:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = l
	*(*int64)(unsafe.Add(a, uint32(a9)+4)) = aC
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	P = 0
	goto c
bT:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a6 = dm
	goto bU
bV:
	a7 = 1
	goto bW
bX:
	switch a7 {
	case 0:
	case 1:
		goto b2
	default:
		goto b4
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	eM = Fn9667(m)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto b6
	}
	aD = eM
	goto b0
b1:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bv
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bv
	bw = 1000000000
	bx = base.I64_div_u_s(aD, bw)
	*(*int64)(unsafe.Add(a, uint32(l))) = bx
	ds = base.I32_div_u_s(base.I32_wrap_i64(aD-bx*bw), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(ds)
	P = 0
	goto c
b3:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l))) = ak
	P = 0
	goto c
b5:
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	P = -1
	goto c
av:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eN = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if Q != 0 {
		goto b7
	}
	by = eN
b8:
	*(*int64)(unsafe.Add(a, uint32(c+752))) = by
	ba = dG * 1000
	if Q != 0 {
		goto b9
	}
	at = ba
ca:
	*(*int32)(unsafe.Add(a, uint32(c+760))) = at
	bb = at
	bc = ba
	goto aw
b7:
	by = 0
	goto b8
b9:
	at = 0
	goto ca
ay:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = bf
	bg = c + 88
	dI = *(*int32)(unsafe.Add(a, uint32(bg)))
	R = bg
	S = base.B2i32(dI == 0)
	goto az
aA:
	if S != 0 {
		bh = S
		goto aF
	}
	T = c + 24
	goto f
aB:
	m.StepsLeft = b - 1
	dL = Fn4665(m, c, T)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		e = R
		f = T
		h = j
		g = 10
		goto a
	}
	goto aC
aD:
	dO = *(*int32)(unsafe.Add(a, uint32(R)))
	if dO != 0 {
		goto f
	}
	goto aE
aG:
	bi = c + 176
	dQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	U = bi
	V = base.B2i32(dQ == 0)
	goto aH
aI:
	if V != 0 {
		bj = V
		goto aN
	}
	W = c + 112
	goto g
aJ:
	m.StepsLeft = b - 1
	dT = Fn4665(m, c, W)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		e = U
		f = W
		h = j
		g = 11
		goto a
	}
	goto aK
aL:
	dW = *(*int32)(unsafe.Add(a, uint32(U)))
	if dW != 0 {
		goto g
	}
	goto aM
aO:
	bk = c + 264
	dY = *(*int32)(unsafe.Add(a, uint32(bk)))
	X = bk
	Y = base.B2i32(dY == 0)
	goto aP
aQ:
	if Y != 0 {
		bl = Y
		goto aV
	}
	Z = c + 200
	goto h
aR:
	m.StepsLeft = b - 1
	d1 = Fn4665(m, c, Z)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		e = X
		f = Z
		h = j
		g = 12
		goto a
	}
	goto aS
aT:
	d4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if d4 != 0 {
		goto h
	}
	goto aU
aW:
	bm = c + 352
	d6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	aa = bm
	ab = base.B2i32(d6 == 0)
	goto aX
aY:
	if ab != 0 {
		bn = ab
		goto a3
	}
	ac = c + 288
	goto i
aZ:
	m.StepsLeft = b - 1
	d9 = Fn4665(m, c, ac)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		e = aa
		f = ac
		h = j
		g = 13
		goto a
	}
	goto a0
a1:
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ec != 0 {
		goto i
	}
	goto a2
a4:
	bo = c + 440
	ee = *(*int32)(unsafe.Add(a, uint32(bo)))
	ad = bo
	ae = base.B2i32(ee == 0)
	goto a5
a6:
	if ae != 0 {
		ag = ae
		goto bb
	}
	af = c + 376
	goto j
a7:
	m.StepsLeft = b - 1
	eh = Fn4665(m, c, af)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		e = ad
		f = af
		h = j
		g = 14
		goto a
	}
	goto a8
a9:
	ek = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ek != 0 {
		goto j
	}
	goto ba
bc:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	ah = base.B2i32(em&3 == 0)
	goto bd
be:
	if ah != 0 {
		ai = ah
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if au != 0 {
		ai = au
		goto k
	}
	av = au
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn4666(m, c)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		e = av
		f = ag
		h = j
		g = 15
		goto a
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4667(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		e = ai
		f = ag
		h = j
		g = 16
		goto a
	}
	goto bj
bl:
	aw = bp
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4482(m, c, 2, aw)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		e = aw
		f = bq
		h = bz
		g = 17
		goto a
	}
	goto l
bo:
	m.G0 = i + 48
	goto bp
}
func Fn4655(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, bc, bd, be, bf, bg, w, bh, bi, bj, bk, bl, bm, b, e, aE int32
	var aF, ag, ah, bn, bo, bp, bq, br, bs, bt, g, bu, bv, J, d, bw int32
	var aG, aH, K, L, N, bx, aI, by, aJ, bz, bA, aK, aL, O, bB, ai int32
	var q, aM, aj, B, P, bC, ak, aN, bD, al, aO, bE, C, x, D, bF int32
	var aP, bG, Q, f, bH, bI, bJ, aQ, bK, aR, bL, R, S, bM, aS, am int32
	var bN, E, F, bO, bP, aT, bQ, bR, T, p, bS, bT, bU, an, bV, U int32
	var bW, bX, bY, bZ, ao, ap, b0, b1, b2, aU, aV, u, aq, b3, aW, b4 int32
	var b5, b6, b7, G, aX, b8, aY, aZ, V, a0, a1, ar, as, at, o, b9 int32
	var ca, cb, au, av, cc, cd, ce, W, cf, a2, a3, X, cg, ch, ci, cj int32
	var ck, aw, ax, cl, cm, cn, Y, co, r, s, cp, Z, H, t, a4, cq int32
	var y, v, a5, cr, aa, cs, ct, I, ay, cu, a6, az, aA, cv, cw, cx int32
	var aB, aC, cy, cz, cA, ab, ac, ad, ae, af, cB, cC, cD, h, i, j int32
	var k, l, n, cE, cF, cG, cH, cI, cJ, z, cK, cL, cM int32
	var cN, cO int64
	var a7, cP, a8, a9, ba, aD, bb float64
	_, _ = bP, bX
	A = 0
	bc = m.G1
	if bc == 2 {
		goto h
	}
	b = l0
	e = l1
	aE = A
	aF = A
	ag = A
	ah = A
i:
	bn = m.G1
	if bn == 2 {
		goto j
	}
	g = A
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
	J = aE
	d = aF
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	K = J
	L = ag
	N = ah
o:
	bx = m.G1
	if N != 0 {
		goto p
	}
	aI = 1
q:
	if aI != 0 {
		goto r
	}
	O = L
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	C = K
	x = O
	D = N
c:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	Q = C
	f = D
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	R = Q
	S = x
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	E = R
	F = S
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	bR = m.G1
	if bR == 0 {
		goto C
	}
	T = E
	p = F
e:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	bU = m.G1
	if bU == 0 {
		goto F
	}
	U = T
G:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	ap = U
K:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	b2 = m.G1
	if b2 == 0 {
		goto N
	}
	at = ap
	o = p
O:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	cb = m.G1
	if cb == 0 {
		goto R
	}
	av = at
S:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
	W = av
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
	X = W
W:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 7) != 0 {
		goto X
	}
Y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 8) != 0 {
		goto Z
	}
aa:
	ck = m.G1
	if ck == 0 {
		goto ab
	}
	ax = X
ac:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(g == 9) != 0 {
		goto ad
	}
	Y = ax
ae:
	co = m.G1
	if co|Y == 0 {
		aB = Y
		aC = o
		goto af
	}
	r = Y
	s = o
b:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	az = r
	aA = s
ah:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 10) != 0 {
		goto ai
	}
aj:
	cx = m.G1
	if cx == 0 {
		goto ak
	}
	aB = az
	aC = aA
af:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 11) != 0 {
		goto al
	}
am:
	cA = m.G1
	if cA == 0 {
		goto an
	}
	ab = b
	ac = e
	ad = aB
	ae = aC
	af = f
d:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 12) != 0 {
		goto ao
	}
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = bh
	e = bm
	aE = bi
	aF = bj
	ag = bk
	ah = bl
	goto i
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = n
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	m.StepsLeft = c
	return 0
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	g = bt
	goto k
l:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b+1400))))
	J = base.B2i32(bv != 1)
	d = e*88 + b + 24
	goto m
n:
	if J != 0 {
		C = J
		x = ag
		D = ah
		goto c
	}
	aG = b + 508
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	K = aG
	L = aH
	N = base.B2i32(uint32(aH) < 500)
	goto o
p:
	aI = bx
	goto q
r:
	by = m.G1
	aJ = 0
	if base.B2i32(by == aJ)|base.B2i32(g == aJ) != 0 {
		goto ar
	}
as:
	bA = m.G1
	if bA != 0 {
		goto at
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aK
	aL = aK
au:
	O = aL
	goto s
ar:
	m.StepsLeft = c - 1
	Fn4657(m, b, d)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		h = b
		i = e
		j = K
		k = L
		l = N
		n = 0
		goto a
	}
	goto as
at:
	aL = L
	goto au
t:
	ai = d + 44
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	if q == 0 {
		C = q
		x = O
		D = ai
		goto c
	}
	aM = d + 36
	*(*int32)(unsafe.Add(a, uint32(aM))) = q
	aj = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(d+40))) = aj
	B = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	P = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[47])))
	bC = base.I32_div_u_s(aj-q, P)
	*(*int32)(unsafe.Add(a, uint32(b+508))) = bC + O
	ak = base.B2i32(uint32(q) < uint32(aj))
	if ak == 0 {
		goto av
	}
	al = q
aw:
	*(*int32)(unsafe.Add(a, uint32(aM))) = al + P
	aO = d + 16
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE + 1
	m.StepsLeft = c
	return al
av:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b+1400))))
	if aN != 0 {
		C = aN
		x = ak
		D = P
		goto c
	}
	bD = base.B2i32(B == 0)
	if B == 0 {
		C = bD
		x = ak
		D = P
		goto c
	}
	cN = *(*int64)(unsafe.Add(a, uint32(B+4)))
	*(*int64)(unsafe.Add(a, uint32(d+40))) = cN
	al = B
	goto aw
u:
	aP = d + 52
	bG = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = bG
	f = aP
	goto v
w:
	if Q != 0 {
		r = Q
		s = x
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d+84)))
	bJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if bJ == b {
		goto ax
	}
	aQ = 18689884
ay:
	bK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	bL = base.I32_div_u_s(bK, aR)
	R = base.B2i32(uint32(bL) <= uint32(bI))
	S = aR
	goto x
ax:
	aQ = 18689880
	goto ay
y:
	if R != 0 {
		T = R
		p = S
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if aS != 0 {
		T = aS
		p = S
		goto e
	}
	am = b + 548
	bN = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 65536
	E = am
	F = bN
	goto z
A:
	m.StepsLeft = c - 1
	bP = Fn4658(m, b, d)
	a = m.M
	c = m.StepsLeft
	aT = 1
	bQ = m.G1
	if bQ == aT {
		h = b
		i = e
		j = E
		k = F
		l = f
		n = aT
		goto a
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	r = E
	s = F
	goto b
D:
	m.StepsLeft = c - 1
	Fn4657(m, b, d)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		h = b
		i = e
		j = T
		k = p
		l = f
		n = 2
		goto a
	}
	goto E
F:
	an = d + 52
	bV = *(*int32)(unsafe.Add(a, uint32(an)))
	if bV != 0 {
		r = an
		s = p
		goto b
	}
	U = an
	goto G
H:
	m.StepsLeft = c - 1
	bX = Fn4658(m, b, d)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = b
		i = e
		j = U
		k = p
		l = f
		n = 3
		goto a
	}
	goto I
J:
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if ao != 0 {
		r = ao
		s = p
		goto b
	}
	ap = ao
	goto K
L:
	m.StepsLeft = c - 1
	Fn4551(m, b, 256)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = b
		i = e
		j = ap
		k = p
		l = f
		n = 4
		goto a
	}
	goto M
N:
	aU = *(*int32)(unsafe.Add(a, uint32(b+548)))
	if aU != 0 {
		ar = aU
		as = p
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if aV != 0 {
		ar = aV
		as = p
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+84)))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	a7 = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(a7, float64(0)) != 0 {
		goto az
	}
	if u == 0 {
		goto aA
	}
	a8 = *(*float64)(unsafe.Add(a, _consts[50]))
	b6 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a9 = base.F64_convert_i32_u(u)
	ba = base.F64_div(base.F64_convert_i32_u(u-(b6+b7)), base.F64_mul(base.F64_sub(float64(1), a7), a9))
	if base.F64_lt(a8, ba) != 0 {
		goto aB
	}
	aD = ba
aC:
	if base.F64_lt(aD, float64(1)) != 0 {
		goto aD
	}
	bb = aD
aE:
	G = base.I32_trunc_sat_f64_u(base.F64_mul(bb, a9))
g:
	aX = *(*int32)(unsafe.Add(a, _consts[51]))
	if aX != 0 {
		goto aF
	}
	V = G
aG:
	if u == V {
		goto aH
	}
	a0 = V - u
aI:
	a1 = aq * a0
	*(*int32)(unsafe.Add(a, uint32(b+548))) = a1
	ar = a1
	as = V
f:
	at = ar
	o = as
	goto O
az:
	cP = *(*float64)(unsafe.Add(a, _consts[50]))
	G = base.I32_trunc_sat_f64_u(base.F64_mul(cP, base.F64_convert_i32_u(u)))
	goto g
aA:
	b3 = *(*int32)(unsafe.Add(a, _consts[48]))
	if b3 == b {
		goto aJ
	}
	aW = 18689884
aK:
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	b5 = base.I32_div_u_s(b4, aq)
	G = b5
	goto g
aJ:
	aW = 18689880
	goto aK
aB:
	aD = a8
	goto aC
aD:
	bb = float64(1.1)
	goto aE
aF:
	b8 = base.I32_div_u_s(aX, aq)
	aY = b8 + u
	if uint32(G) < uint32(aY) {
		goto aL
	}
	aZ = aY
aM:
	V = aZ
	goto aG
aL:
	aZ = G
	goto aM
aH:
	a0 = 1
	goto aI
P:
	m.StepsLeft = c - 1
	Fn4657(m, b, d)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		h = b
		i = e
		j = at
		k = o
		l = f
		n = 5
		goto a
	}
	goto Q
R:
	au = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if au != 0 {
		r = au
		s = o
		goto b
	}
	av = au
	goto S
T:
	m.StepsLeft = c - 1
	cd = Fn4658(m, b, d)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = b
		i = e
		j = av
		k = o
		l = f
		n = 6
		goto a
	}
	W = cd
	goto U
V:
	if W != 0 {
		r = W
		s = o
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+784)))
	a3 = base.B2i32(a2 == 0)
	if a2 == 0 {
		az = a3
		aA = o
		goto ah
	}
	X = a3
	goto W
X:
	m.StepsLeft = c - 1
	Fn4551(m, b, 256)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		h = b
		i = e
		j = X
		k = o
		l = f
		n = 7
		goto a
	}
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn4657(m, b, d)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = b
		i = e
		j = X
		k = o
		l = f
		n = 8
		goto a
	}
	goto aa
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if aw != 0 {
		r = aw
		s = o
		goto b
	}
	ax = aw
	goto ac
ad:
	m.StepsLeft = c - 1
	cm = Fn4658(m, b, d)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = b
		i = e
		j = ax
		k = o
		l = f
		n = 9
		goto a
	}
	Y = cm
	goto ae
ag:
	Z = e*88 + b
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(Z+72))) = H
	t = *(*int32)(unsafe.Add(a, uint32(H)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	*(*int32)(unsafe.Add(a, uint32(Z+60))) = t
	*(*uint16)(unsafe.Add(a, uint32(H+20))) = uint16(a4)
	cq = *(*int32)(unsafe.Add(a, uint32(H+40)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	y = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(Z - -64))) = y
	v = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*int32)(unsafe.Add(a, uint32(Z+68))) = v
	a5 = b + 508
	cr = *(*int32)(unsafe.Add(a, uint32(a5)))
	aa = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[47])))
	cs = base.I32_div_u_s(y-t, aa)
	*(*int32)(unsafe.Add(a, uint32(a5))) = cr + cs
	if uint32(y) <= uint32(t) {
		goto aN
	}
	I = t
aO:
	*(*int32)(unsafe.Add(a, uint32(d+36))) = aa + I
	ay = d + 16
	cu = *(*int32)(unsafe.Add(a, uint32(ay)))
	a6 = cu + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6
	if I == 0 {
		ab = ay
		ac = a6
		ad = I
		ae = y
		af = v
		goto d
	}
	m.StepsLeft = c
	return I
aN:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b+1400))))
	if ct != 0 {
		ab = b
		ac = aa
		ad = t
		ae = y
		af = v
		goto d
	}
	if v == 0 {
		ab = b
		ac = aa
		ad = t
		ae = y
		af = v
		goto d
	}
	cO = *(*int64)(unsafe.Add(a, uint32(v+4)))
	*(*int64)(unsafe.Add(a, uint32(d+40))) = cO
	I = v
	goto aO
ai:
	m.StepsLeft = c - 1
	Fn4006(m, 16936246, 0)
	a = m.M
	c = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = b
		i = e
		j = az
		k = aA
		l = f
		n = 10
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = c - 1
	Fn4006(m, 16936163, 0)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = b
		i = e
		j = aB
		k = aC
		l = f
		n = 11
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = c - 1
	Fn4445(m)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		h = ab
		i = ac
		j = ad
		k = ae
		l = af
		n = 12
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4685(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cn, co, cp, cq, cr, t, cs, ct, cu, cv, cw, cx, cy, i, a5 int32
	var a6, j, e, f, g, cz, cA, cB, cC, cD, cE, cF, h, cG, cH, u int32
	var cI, k, c, cJ, D, E, cK, a7, cL, cM, cN, cO, cP, F, cQ, cR int32
	var cS, cT, G, ai, aj, ak, cU, cV, cW, cX, cY, cZ, c0, c1, a8, a9 int32
	var c2, c3, ba, c4, c5, c6, c7, c8, c9, da, H, db, dc, dd, bb, de int32
	var bc, df, bd, al, dg, I, dh, J, di, dj, dk, dl, dm, am, dn, do int32
	var dp, be, an, bf, dq, dr, ds, dt, du, dv, dw, bg, dx, dy, bh, bi int32
	var ao, w, bj, dz, ap, dA, bk, dB, dC, dD, dE, dF, dG, dH, dI, aq int32
	var dJ, dK, dL, bl, dM, dN, bm, bn, dO, bo, y, K, dP, L, bp, dQ int32
	var x, N, dR, ar, dS, z, O, P, dT, dU, bq, dV, dW, dX, dY, br int32
	var dZ, bs, bt, bu, bv, d0, Q, R, A, d1, B, d2, d3, d4, d5, d6 int32
	var d7, as, d8, d9, ea, at, bw, au, eb, ec, ed, ee, ef, eg, eh, bx int32
	var ei, by, av, ej, bz, ek, el, em, en, eo, ep, eq, aw, er, es, et int32
	var eu, ev, bA, ew, S, ex, bB, ey, ez, eA, eB, eC, ax, eD, eE, eF int32
	var ay, bC, az, eG, eH, eI, eJ, eK, eL, eM, bD, eN, bE, aA, bF, eO int32
	var T, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aB, eY, eZ, e0, e1, bG int32
	var e2, e3, aC, bH, U, e4, aD, bI, e5, V, aE, bJ, e6, C, aF, e7 int32
	var e8, bK, e9, fa, fb, fc, bL, fd, bM, bN, aG, aH, fe, W, ff, bO int32
	var fg, fh, fi, fj, fk, aI, fl, fm, fn, aJ, bP, aK, fo, fp, fq, fr int32
	var fs, ft, fu, bQ, fv, bR, aL, fw, bS, fx, fy, fz, fA, fB, fC, fD int32
	var aM, fE, fF, fG, fH, fI, X, aN, aO, fJ, fK, fL, fM, bT, aP, aQ int32
	var fN, Y, Z, fO, fP, fQ, fR, fS, fT, aa, fU, fV, fW, fX, ab, aR int32
	var aS, aT, fY, fZ, f0, f1, f2, f3, f4, f5, bU, bV, f6, f7, bW, f8 int32
	var f9, ga, gb, gc, gd, ge, ac, gf, gg, gh, bX, gi, bY, gj, aU, bZ int32
	var b0, gk, gl, b1, b2, b3, aV, gm, aW, b4, b5, b6, gn, aX, b7, b8 int32
	var aY, gp, b9, ca, ad, aZ, cb, cc, cd, gq, gr, gs, ce, gt, gu, a0 int32
	var ae, af, gv, gw, gx, gy, a1, cf, gz, gA, a2, cg, a3, ch, gB, ag int32
	var gC, ah, gD, gE, ci, gF, gG, gH, gI, cj, gJ, ck, gK, cl, cm, gL int32
	var gM, gN, gO, l, n, o, p, q, r, s, gP, gQ, gR, gS, gT, gU int32
	var v, gV, gW, gX int32
	var a4 int64
	_ = gw
	d = 0
	cn = m.G1
	if cn == 2 {
		goto m
	}
	i = 3
	a5 = d
	a6 = d
	j = d
	e = d
	f = d
	g = d
n:
	cz = m.G1
	if cz == 2 {
		goto o
	}
	h = d
p:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	k = a5
	c = a6
r:
	cJ = m.G1
	if cJ == 0 {
		goto s
	}
	D = i
	E = k
t:
	cK = m.G1
	a7 = 0
	if base.B2i32(cK == a7)|base.B2i32(h == a7) != 0 {
		goto u
	}
	bc = D
v:
	df = m.G1
	if df == 0 {
		goto b
	}
	bd = bc
	al = E
w:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	I = c + 12
y:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
A:
	dN = m.G1
	if dN == 0 {
		goto b
	}
	bm = I
	bn = al
B:
	dO = m.G1
	if dO == 0 {
		goto C
	}
	Q = bm
	R = bn
	A = j
D:
	d1 = m.G1
	if d1 == 0 {
		goto E
	}
	B = Q
F:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
H:
	ev = m.G1
	if ev == 0 {
		bG = B
		goto I
	}
	bA = B
J:
	ew = m.G1
	if ew != 0 {
		goto K
	}
	S = c + 12
L:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
N:
	bG = S
I:
	e2 = m.G1
	if e2 == 0 {
		goto O
	}
	bN = bG
	aG = R
	aH = A
P:
	fe = m.G1
	if fe != 0 {
		goto Q
	}
	W = c + 12
R:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
T:
	fI = m.G1
	if fI == 0 {
		goto b
	}
	X = W
	aN = aG
	aO = aH
U:
	fJ = m.G1
	if fJ == 0 {
		goto V
	}
W:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	fM = m.G1
	if fM == 0 {
		goto Z
	}
	bT = X
	aP = aN
	aQ = aO
aa:
	fN = m.G1
	if fN == 0 {
		goto ab
	}
	Y = bT
	Z = aP
ac:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
	bY = Y
ae:
	gj = m.G1
	if gj == 0 {
		goto b
	}
	aU = bY
	bZ = Z
	b0 = aQ
af:
	gk = m.G1
	if gk != 0 {
		goto ag
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aU+328)))
	b1 = gl
ah:
	b2 = bZ
	b3 = b0
	aV = b1
ai:
	gm = m.G1
	if gm == 0 {
		goto aj
	}
	aX = aV
	b7 = b2
	b8 = b3
	aY = e
ak:
	gp = m.G1
	if gp == 0 {
		goto al
	}
	b9 = aX
	ca = b7
am:
	ad = b9
	aZ = ca
	cb = b8
	cc = f
	cd = g
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = m.G1
	if gq == 0 {
		goto ao
	}
	a0 = cb
	ae = cc
	af = cd
ap:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(h == 7) != 0 {
		goto aq
	}
ar:
	gy = m.G1
	if gy == 0 {
		goto as
	}
f:
	gA = m.G1
	if gA == 0 {
		goto at
	}
b:
	gO = m.G1
	if gO == 0 {
		goto au
	}
av:
	m.StepsLeft = b
	return
m:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 28
	cr = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = cs
	a5 = cy
	a6 = ct
	j = cu
	e = cv
	f = cw
	g = cx
	goto n
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = s
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 28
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
	h = cF
	goto p
q:
	cH = m.G0
	u = cH - 48
	m.G0 = u
	cI = *(*int32)(unsafe.Add(a, _consts[28]))
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 2542
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 2543
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = a4
	*(*int64)(unsafe.Add(a, uint32(u)+36)) = a4
	k = cI
	c = u
	goto r
s:
	switch i {
	case 0:
		bT = i
		aP = k
		aQ = j
		goto aa
	case 1:
	case 2:
		bd = i
		al = k
		goto w
	case 3:
		bm = i
		bn = k
		goto B
	case 4:
		bN = i
		aG = k
		aH = j
		goto P
	default:
		X = i
		aN = k
		aO = j
		goto U
	}
	D = k + 668
	E = c + 12
	goto t
u:
	cL = m.G1
	if cL == 2 {
		goto aw
	}
	G = D
	ai = 2544
	aj = 2545
	ak = E
ax:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto ay
	}
	a8 = 0
az:
	if base.B2i32(cU == 0)|base.B2i32(a8 == 0) != 0 {
		goto aA
	}
	ba = G
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	de = m.G1
	if de == 1 {
		l = D
		n = E
		o = j
		p = e
		q = f
		r = g
		s = 0
		goto a
	}
	bc = bb
	goto v
aw:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	cR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cQ
	ai = cR
	aj = cS
	ak = cT
	goto ax
aD:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	bb = 0
	goto g
ay:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a8 = c1
	goto az
aA:
	a9 = 1
	m.StepsLeft = b - 1
	c2 = Fn7472(m, G, ai, aj, ak, a9)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a9 {
		goto aD
	}
	ba = c2
	goto aB
aC:
	bb = ba
	goto g
x:
	I = bd
	goto y
z:
	J = 0
	di = m.G1
	if di == 2 {
		goto aE
	}
	be = J
	an = 2546
	bf = J
aF:
	dq = m.G1
	if dq == 2 {
		goto aG
	}
	bg = J
aH:
	dx = m.G1
	if dx == 0 {
		goto aI
	}
	ao = be
	w = bf
	bj = J
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
	ap = an
aL:
	dA = m.G1
	bk = 0
	if base.B2i32(dA == bk)|base.B2i32(bg == bk) != 0 {
		goto aM
	}
h:
	dC = m.G1
	if dC == 0 {
		goto aN
	}
i:
	bl = 1
	dM = m.G1
	if dM == bl {
		l = I
		n = al
		o = j
		p = e
		q = f
		r = g
		s = bl
		goto a
	}
	goto A
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	do = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(am)+8))
	be = dp
	an = dn
	bf = do
	goto aF
aO:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	goto i
aG:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bg = dw
	goto aH
aI:
	dy = m.G0
	bh = dy - 16
	m.G0 = bh
	bi = *(*int32)(unsafe.Add(a, _consts[52]))
	ao = bi
	w = bh
	bj = base.B2i32(bi == 0)
	goto aJ
aK:
	if bj != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	ap = w + 8
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn7508(m, ao, 4373, ap)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aO
	}
	goto h
aN:
	m.G0 = w + 16
	goto i
C:
	bo = *(*int32)(unsafe.Add(a, _consts[27]))
	if bo == 0 {
		goto aP
	}
	x = bo
	N = j
aQ:
	dR = base.B2i32(x == 0)
	if x == 0 {
		z = x
		O = dR
		P = N
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[34]))
	if ar != 0 {
		z = x
		O = ar
		P = N
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(x+328)))
	bt = ar
	bu = N
	bv = dS
aR:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bv+16))))
	Q = base.B2i32(d0&128 == 0)
	R = bt
	A = bu
	goto D
c:
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if dT == 1 {
		goto aS
	}
aT:
	if z == 0 {
		goto aU
	}
	br = z + 328
aV:
	dZ = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dZ
aW:
	bt = O
	bu = P
	bv = bs
	goto aR
aP:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	K = 0
	dP = base.B2i32(y == K)
	if y == K {
		z = K
		O = y
		P = dP
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bp = base.B2i32(L == 0)
	if L == 0 {
		z = K
		O = L
		P = bp
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L+12)))
	x = dQ
	N = bp
	goto aQ
aS:
	dU = *(*int32)(unsafe.Add(a, _consts[28]))
	bq = dU + 616
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dV != 0 {
		br = bq
		goto aV
	}
	goto aT
aU:
	dW = *(*int32)(unsafe.Add(a, _consts[28]))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+32)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+328)))
	bs = dY
	goto aW
E:
	if Q != 0 {
		bA = Q
		goto J
	}
	B = c + 12
	goto F
G:
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	at = B
	bw = d
	au = 2580
aY:
	eb = m.G1
	if eb == 2 {
		goto aZ
	}
	bx = d
a0:
	ei = m.G1
	if ei == 0 {
		goto a1
	}
	av = bw
a2:
	ej = m.G1
	bz = 0
	if base.B2i32(ej == bz)|base.B2i32(bx == bz) != 0 {
		goto a3
	}
d:
	eu = m.G1
	if eu == 1 {
		l = B
		n = R
		o = A
		p = e
		q = f
		r = g
		s = 2
		goto a
	}
	goto H
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(as)))
	d9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = d9
	bw = ea
	au = d8
	goto aY
a4:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	goto d
aZ:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bx = eh
	goto a0
a1:
	by = *(*int32)(unsafe.Add(a, _consts[54]))
	if by == 0 {
		goto d
	}
	av = by
	goto a2
a3:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32))(m, av, at)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto a4
	}
	goto d
K:
	S = bA
	goto L
M:
	bB = 0
	ey = m.G1
	if ey == 2 {
		goto a5
	}
	ay = S
	bC = bB
	az = 2580
a6:
	eG = m.G1
	if eG == 2 {
		goto a7
	}
	bD = bB
a8:
	eN = m.G1
	if eN != 0 {
		goto a9
	}
	bE = *(*int32)(unsafe.Add(a, _consts[54]))
	aA = bE
	bF = base.B2i32(bE == 0)
ba:
	eO = m.G1
	T = 0
	eP = m.G1
	if base.B2i32(bF&base.B2i32(eO == T) == T)&(base.B2i32(eP == T)|base.B2i32(bD == T)) != 0 {
		goto bb
	}
bc:
	eR = m.G1
	if eR != 0 {
	}
bd:
	e1 = m.G1
	if e1 == 1 {
		l = S
		n = R
		o = A
		p = e
		q = f
		r = g
		s = 3
		goto a
	}
	goto N
a5:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(ax)))
	eE = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = eE
	bC = eF
	az = eD
	goto a6
be:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	goto bd
a7:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bD = eM
	goto a8
a9:
	aA = bC
	bF = d
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32))(m, aA, ay)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto be
	}
	goto bc
O:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e3 == 0 {
		goto b
	}
	aC = 0
	bH = *(*int32)(unsafe.Add(a, _consts[27]))
	if bH == aC {
		goto bf
	}
	V = bH
	aE = A
bg:
	if V != 0 {
		goto bh
	}
bi:
	C = V
	aF = aE
j:
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if e7 == 1 {
		goto bj
	}
bk:
	if C == 0 {
		goto bl
	}
	bL = C + 328
bm:
	fd = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = fd
bn:
	b2 = C
	b3 = aF
	aV = bM
	goto ai
bf:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	e4 = base.B2i32(U == 0)
	if U == 0 {
		C = aC
		aF = e4
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bI = base.B2i32(aD == 0)
	if aD == 0 {
		C = aC
		aF = bI
		goto j
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	V = e5
	aE = bI
	goto bg
bh:
	bJ = *(*int32)(unsafe.Add(a, _consts[34]))
	e6 = base.B2i32(bJ == 0)
	if bJ == 0 {
		aU = V
		bZ = e6
		b0 = aE
		goto af
	}
	goto bi
bj:
	e8 = *(*int32)(unsafe.Add(a, _consts[28]))
	bK = e8 + 616
	e9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if e9 != 0 {
		bL = bK
		goto bm
	}
	goto bk
bl:
	fa = *(*int32)(unsafe.Add(a, _consts[28]))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+32)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+328)))
	bM = fc
	goto bn
Q:
	W = bN
	goto R
S:
	bO = 0
	fg = m.G1
	if fg == 2 {
		goto bo
	}
	aJ = W
	bP = bO
	aK = 2547
bp:
	fo = m.G1
	if fo == 2 {
		goto bq
	}
	bQ = bO
br:
	fv = m.G1
	if fv == 0 {
		goto bs
	}
	aL = bP
bt:
	fw = m.G1
	bS = 0
	if base.B2i32(fw == bS)|base.B2i32(bQ == bS) != 0 {
		goto bu
	}
e:
	fH = m.G1
	if fH == 1 {
		l = W
		n = aG
		o = aH
		p = e
		q = f
		r = g
		s = 4
		goto a
	}
	goto T
bo:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 12
	fk = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(aI)))
	fm = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = fm
	bP = fn
	aK = fl
	goto bp
bv:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aK
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 12
	goto e
bq:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bQ = fu
	goto br
bs:
	bR = *(*int32)(unsafe.Add(a, _consts[55]))
	if bR == 0 {
		goto e
	}
	aL = bR
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn7508(m, aL, aK, aJ)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bv
	}
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	goto W
X:
	m.StepsLeft = b - 1
	Fn4006(m, 16905419, c)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		l = X
		n = aN
		o = aO
		p = e
		q = f
		r = g
		s = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Y = aP + 628
	Z = c + 12
	goto ac
ad:
	fP = m.G1
	if fP == 2 {
		goto bw
	}
	ab = Y
	aR = 2544
	aS = 2545
	aT = Z
bx:
	fY = m.G1
	fZ = m.G1
	if fZ == 2 {
		goto by
	}
	bU = 0
bz:
	if base.B2i32(fY == 0)|base.B2i32(bU == 0) != 0 {
		goto bA
	}
	bW = ab
bB:
	f8 = m.G1
	if f8 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gi = m.G1
	if gi == 1 {
		l = Y
		n = Z
		o = aQ
		p = e
		q = f
		r = g
		s = 6
		goto a
	}
	bY = bX
	goto ae
bw:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 16
	fT = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(aa)))
	fV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = fU
	aR = fV
	aS = fW
	aT = fX
	goto bx
bD:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aT
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 16
	bX = 0
	goto k
by:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bU = f5
	goto bz
bA:
	bV = 1
	m.StepsLeft = b - 1
	f6 = Fn7472(m, ab, aR, aS, aT, bV)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == bV {
		goto bD
	}
	bW = f6
	goto bB
bC:
	bX = bW
	goto k
ag:
	b1 = aU
	goto ah
aj:
	aW = aV + 16
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	b5 = 8
	b6 = b4 | b5
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(b6)
	gn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aX = base.B2i32(gn == 0)
	b7 = aW
	b8 = b6
	aY = b4 & b5
	goto ak
al:
	if aX != 0 {
		goto f
	}
	b9 = 4
	ca = 0
	goto am
ao:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ce = gs + ad
	gt = *(*int32)(unsafe.Add(a, uint32(ce-4)))
	gu = *(*int32)(unsafe.Add(a, uint32(ce)))
	a0 = gu
	ae = gr
	af = gt
	goto ap
aq:
	m.StepsLeft = b - 1
	gw = Fn7460(m, ae, af, a0)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		l = ad
		n = aZ
		o = a0
		p = aY
		q = ae
		r = af
		s = 7
		goto a
	}
	goto ar
as:
	a1 = aZ + 1
	cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gz = base.B2i32(uint32(a1) < uint32(cf))
	if uint32(a1) < uint32(cf) {
		ad = ad + 8
		aZ = a1
		cb = gz
		cc = ae
		cd = af
		goto an
	}
	goto f
at:
	if aY == 0 {
		goto bE
	}
bF:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn9842(m, gN)
	a = m.M
	b = m.StepsLeft
	goto b
bE:
	a2 = 0
	cg = *(*int32)(unsafe.Add(a, _consts[27]))
	if cg == a2 {
		goto bG
	}
	ag = cg
bH:
	if ag != 0 {
		goto bI
	}
bJ:
	ah = ag
l:
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if gD == 1 {
		goto bK
	}
bL:
	if ah == 0 {
		goto bM
	}
	cj = ah + 328
bN:
	gJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = gJ
bO:
	cl = ck
bP:
	cm = cl + 16
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	gM = gL & 65527
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(gM)
	goto bF
bQ:
	gK = *(*int32)(unsafe.Add(a, uint32(ag+328)))
	cl = gK
	goto bP
bG:
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a3
	if a3 == 0 {
		ah = a2
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	if ch == 0 {
		ah = a2
		goto l
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	ag = gB
	goto bH
bI:
	gC = *(*int32)(unsafe.Add(a, _consts[34]))
	if gC == 0 {
		goto bQ
	}
	goto bJ
bK:
	gE = *(*int32)(unsafe.Add(a, _consts[28]))
	ci = gE + 616
	gF = *(*int32)(unsafe.Add(a, uint32(ci)))
	if gF != 0 {
		cj = ci
		goto bN
	}
	goto bL
bM:
	gG = *(*int32)(unsafe.Add(a, _consts[28]))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+32)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH+328)))
	ck = gI
	goto bO
au:
	m.G0 = c + 48
	goto av
}
func Fn5449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	cp = Fn7938(m, ap)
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
	cr = Fn5410(m, f, B, n, 7, bq, aq)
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
	cv = Fn5410(m, f, B, n, 37, aP, c)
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
	cB = Fn7938(m, aQ)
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
	cF = Fn5407(m, f, j, n, 9, bC, bC)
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
	cI = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cI
	av = c - -64
	aT = aS
	l = aR
	goto ap
aq:
	bD = 1
	m.StepsLeft = b - 1
	cK = Fn5410(m, f, j, n, 7, bD, av)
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
	cO = Fn5410(m, f, j, n, 7, bE, aw)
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
	cS = Fn5410(m, f, j, n, 37, bF, ax)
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
	Fn5449(m, f, Z, o, F, 0, Y)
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
	cZ = Fn5410(m, f, E, n, bH, bI, az)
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
	c3 = Fn5410(m, f, E, n, 37, bJ, aA)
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
	Fn5437(m, f, a2, a3, a4, a5)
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
func Fn5616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cW = Fn5410(m, h, N, O, 49, 2, an)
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
	Fn5622(m, h, C, i, d)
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
	Fn5616(m, h, C, i, d)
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
	Fn5622(m, h, ar, i, d)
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
	dm = Fn5410(m, h, N, O, 49, 2, o)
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
	Fn5622(m, h, X, i, d)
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
	dx = Fn5410(m, h, N, O, 49, 2, aw)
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
	Fn5622(m, h, E, i, d)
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
	Fn5616(m, h, E, i, d)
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
func Fn6100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, cb, cc, cd, ce, cf, s, cg, ch, ci, cj, ck, d, e, o, j int32
	var bf, cl, cm, cn, co, cp, cq, cr, t, cs, ct, bg, aq, c, cu, F int32
	var u, ar, bh, cv, cw, bi, G, bj, as, H, at, au, cx, cy, I, cz int32
	var J, v, bk, bl, bm, bn, bo, bp, bq, br, av, K, bs, bt, bu, bv int32
	var bw, bx, aw, cA, by, bz, bA, bB, bC, bD, ax, cB, p, q, x, L int32
	var N, ay, az, aA, bE, O, P, cC, Q, R, S, aB, aC, aD, aE, y int32
	var aF, aG, z, aH, f, r, aI, cD, bF, bG, cE, cF, cG, T, g, U int32
	var V, bH, W, bI, bJ, cH, aJ, X, bK, bL, bM, bN, cI, bO, aK, cJ int32
	var aL, Y, aM, cK, Z, aa, cL, cM, cN, cO, ab, bP, ac, aN, bQ, bR int32
	var bS, cP, cQ, aO, bT, bU, bV, cR, ad, ae, cS, bW, cT, cU, k, h int32
	var cV, bX, bY, A, B, cW, aP, aQ, aR, aS, af, aT, cX, ag, ah, aU int32
	var aV, C, aW, cY, aX, cZ, c0, c1, c2, c3, ai, c4, c5, c6, c7, aY int32
	var aj, aZ, bZ, c8, c9, da, db, dc, dd, de, a0, df, dg, ak, dh, di int32
	var al, dj, b0, b1, dk, dl, D, dm, dn, do, a1, a2, dp, dq, b2, dr int32
	var b3, ds, b4, b5, b6, b7, dt, du, dv, dw, dx, dy, am, dz, dA, dB int32
	var b8, b9, dC, a3, dD, dE, a4, dF, dG, dH, a5, a6, a7, a8, a9, ba int32
	var dI, dJ, dK, dL, dM, dN, w, dO, dP, dQ int32
	var dR, an, dS, l, ao, bb, bc, i, E, ca, ap, bd, be float64
	n = 0
	cb = m.G1
	if cb == 2 {
		goto u
	}
	d = l0
	e = l1
	o = l3
	j = l4
	bf = n
	an = float64(0)
v:
	cl = m.G1
	if cl == 2 {
		goto w
	}
	t = n
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	aq = n
	c = bf
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	G = n
	bj = n
	as = aq
	H = n
	at = n
	au = n
	l = an
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	ad = d
	ae = e
	bc = l
D:
	cS = m.G1
	bW = 0
	if base.B2i32(cS == bW)|base.B2i32(t == bW) != 0 {
		goto E
	}
F:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	k = ad
	h = ae
	i = bc
a:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	bY = k
I:
	A = bY
	B = h
	E = i
b:
	cW = m.G1
	if cW != 0 {
		goto J
	}
	ca = float64(0)
K:
	aP = A
	aQ = B
	aR = o
	aS = j
	af = c
	aT = t
	ap = ca
h:
	cX = m.G1
	if cX == 0 {
		goto L
	}
	ag = aP
	ah = aQ
	aU = aR
	aV = aS
	C = af
	aW = aT
	bd = ap
M:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(aW == 1) != 0 {
		goto N
	}
	a3 = ag
O:
	dD = m.G1
	if dD == 0 {
		goto P
	}
	a4 = a3
Q:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(aW == 2) != 0 {
		goto R
	}
S:
	dH = m.G1
	if dH == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 28
	cf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dR = *(*float64)(unsafe.Add(a, uint32(s)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cg
	e = ck
	o = ch
	j = ci
	bf = cj
	an = dR
	goto v
c:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ba
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = a9
	*(*float64)(unsafe.Add(a, uint32(w)+20)) = be
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 28
	m.StepsLeft = b
	return float64(0)
w:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	t = cr
	goto x
y:
	ct = m.G0
	bg = ct - 112
	m.G0 = bg
	aq = base.B2i32(d == 0)
	c = bg
	goto z
A:
	if aq != 0 {
		A = d
		B = e
		E = an
		goto b
	}
	F = d - 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = F + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ar == 32 {
		F = u
		goto i
	}
	if 4294967290 < uint32(base.I32_extend8_s(ar)-14) {
		F = u
		goto i
	}
	bh = F + 2
	if l2 != 0 {
		goto j
	}
	if ar != 48 {
		goto j
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cv|32 == 120 {
		A = d
		B = e
		E = an
		goto b
	}
j:
	m.StepsLeft = b - 1
	dS = Fn8406(m, u, c+108)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, _consts[6]))
	if cw == 68 {
		goto U
	}
V:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+108))
	G = u
	bj = base.B2i32(bi != u)
	as = bh
	H = c + 92
	at = bi
	au = c + 101
	l = dS
	goto B
U:
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	goto V
C:
	if bj == 0 {
		goto W
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cy != 0 {
		goto X
	}
	bR = G
	bb = l
Y:
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	cP = base.B2i32(bS != 68)
	if bS != 68 {
		aP = d
		aQ = cP
		aR = o
		aS = j
		af = c
		aT = t
		ap = bb
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aO = cQ - bR
	bT = 20
	if aO < bT {
		goto Z
	}
	bU = bT
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bU
	if 20 < aO {
		goto ab
	}
	bV = 17012653
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bV
	cR = *(*int32)(unsafe.Add(a, _consts[43]))
	ad = c + 16
	ae = cR
	bc = bb
	goto D
W:
	if l2 == 0 {
		aP = d
		aQ = e
		aR = o
		aS = j
		af = c
		aT = t
		ap = l
		goto h
	}
	k = d
	h = e
	i = l
	goto a
X:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch I - 43 {
	case 0, 2:
		goto ad
	default:
	}
	J = G
	v = c + 32
	bk = I
	bl = 0
ae:
	bm = 48
	if bk&255 != bm {
		goto af
	}
	bn = 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bn)
	bo = 1
	bp = v + bo
	bq = 101
	br = 10
	av = J + bo
	K = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if K == bn {
		goto ag
	}
	bs = 120
	if base.B2i32(K != bs)&base.B2i32(K != 88) != 0 {
		p = av
		q = bp
		x = bm
		L = br
		N = bq
		goto d
	}
	bt = 120
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(bt)
	bu = 2
	bv = v + bu
	bw = 112
	bx = 16
	aw = J + bu
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cA != 48 {
		p = aw
		q = bv
		x = bt
		L = bx
		N = bw
		goto d
	}
	by = aw
	bz = bv
	bA = bx
	bB = bw
	bC = bs
ah:
	bD = by
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = bD + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cB == 48 {
		bD = ax
		goto ai
	}
	p = ax
	q = bz
	x = bC
	L = bA
	N = bB
d:
	if uint32(at) <= uint32(p) {
		Q = p
		R = q
		S = x
		goto e
	}
	if uint32(H) <= uint32(q) {
		Q = p
		R = q
		S = x
		goto e
	}
	ay = p
	az = q
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(aA)
	bE = 1
	O = az + bE
	P = ay + bE
	cC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(cC) <= uint32(P) {
		Q = P
		R = O
		S = aA
		goto e
	}
	if uint32(O) < uint32(H) {
		ay = P
		az = O
		goto aj
	}
	Q = P
	R = O
	S = aA
e:
	aB = 1
	aC = Q
	aD = R
	aE = S
	y = L
	aF = H
	aG = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = aC
	aH = aE
	f = aD
	r = aG
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aI != 95 {
		goto ak
	}
	if f == c+32 {
		goto m
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(aH&255)+uint32(_consts[57]))))
	if uint32(y) <= uint32(cD) {
		goto m
	}
	bF = z + 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	cE = int32(*(*int8)(unsafe.Add(a, uint32(bG)+uint32(_consts[57]))))
	if uint32(cE) < uint32(y) {
		T = bF
		g = bG
		goto n
	}
m:
	if l2 != 0 {
		k = d
		h = e
		i = l
		goto a
	}
o:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if cM != 48 {
		goto f
	}
al:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if cN|32 == 120 {
		A = d
		B = e
		E = l
		goto b
	}
f:
	m.StepsLeft = b - 1
	ao = Fn8406(m, c+32, c+108)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	if cO == 68 {
		goto am
	}
an:
	if l2 == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ab == 0 {
		k = d
		h = e
		i = ao
		goto a
	}
	if ab == c+32 {
		k = d
		h = e
		i = ao
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bP == 0 {
		goto p
	}
	ac = ab + 1
	aN = bP
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN&255 != 32 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ac
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bQ != 0 {
		ac = ac + 1
		aN = bQ
		goto ao
	}
p:
	bR = c + 32
	bb = ao
	goto Y
ad:
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(I)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	J = as
	v = c + 32 | 1
	bk = cz
	bl = I
	goto ae
af:
	p = J
	q = v
	x = bl
	L = 10
	N = 101
	goto d
ag:
	by = av
	bz = bp
	bA = br
	bB = bq
	bC = K
	goto ah
n:
	U = T + 1
	V = base.I32_extend8_s(g)
	if aB&1 == 0 {
		goto q
	}
	if uint32(V-91) < 4294967270 {
		goto ar
	}
	bH = V | 32
as:
	if N != bH {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch W - 43 {
	case 0, 2:
		goto at
	default:
		aJ = U
		X = f + 1
		bK = g
		bL = W
	}
au:
	bM = 10
	bN = 0
	if bL&255 != 48 {
		aB = bN
		aC = aJ
		aD = X
		aE = bK
		y = bM
		aF = au
		aG = r
		goto k
	}
	cI = 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cI)
	bO = aJ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = bO + 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cJ == 48 {
		bO = aK
		goto av
	}
	aB = bN
	aC = aK
	aD = X + 1
	aE = 48
	y = bM
	aF = au
	aG = r
	goto k
aw:
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cF)
	if l2 != 0 {
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if cG != 48 {
		goto f
	}
	goto al
ak:
	if aI == 0 {
		goto aw
	}
	T = z
	g = aI
	goto n
q:
	if base.B2i32(g != 32)&base.B2i32(uint32(V-14) < 4294967291) == 0 {
		goto ax
	}
	if g == 46 {
		goto ay
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))))
	if uint32(cK) < uint32(y) {
		Z = U
		aa = r
		goto g
	}
az:
	if l2 != 0 {
		k = d
		h = e
		i = l
		goto a
	}
	goto o
ar:
	bH = V
	goto as
at:
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(W)
	bI = 2
	bJ = T + bI
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	aJ = bJ
	X = f + bI
	bK = W
	bL = cH
	goto au
g:
	if uint32(aF) <= uint32(f) {
		z = Z
		aH = g
		r = aa
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
	z = Z
	aH = g
	f = f + 1
	r = aa
	goto l
ax:
	aL = T
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = aL + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aM == 32 {
		aL = Y
		goto r
	}
	if 4294967290 < uint32(base.I32_extend8_s(aM)-14) {
		aL = Y
		goto r
	}
	if aM == 0 {
		Z = Y
		aa = r
		goto g
	}
	if l2 != 0 {
		k = d
		h = e
		i = l
		goto a
	}
	goto o
ay:
	if r != 0 {
		goto az
	}
	Z = U
	aa = 1
	goto g
am:
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	goto an
ap:
	if uint32(base.I32_extend8_s(aN)-14) < 4294967291 {
		k = d
		h = e
		i = ao
		goto a
	}
	goto aq
Z:
	bU = aO
	goto aa
ab:
	bV = 16956521
	goto ac
E:
	m.StepsLeft = b - 1
	Fn3986(m, ae, 16883827, ad)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		a5 = ad
		a6 = ae
		a7 = o
		a8 = j
		a9 = c
		be = bc
		ba = 0
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if o != 0 {
		ag = k
		ah = h
		aU = o
		aV = j
		C = c
		aW = t
		bd = i
		goto M
	}
	bX = base.B2i32(j == 0)
	if j == 0 {
		A = bX
		B = h
		E = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	bY = bX
	goto I
J:
	ca = E
	goto K
L:
	m.G0 = af + 112
	m.StepsLeft = b
	return ap
N:
	aX = 0
	cZ = m.G1
	if cZ == 2 {
		goto aA
	}
	aY = ag
	aj = ah
	aZ = aX
	bZ = aX
aB:
	c8 = m.G1
	if c8 == 2 {
		goto aC
	}
	a0 = aX
aD:
	df = m.G1
	if df == 0 {
		goto aE
	}
	ak = bZ
aF:
	dh = m.G1
	if dh == 0 {
		goto aG
	}
	al = aY
aH:
	dj = m.G1
	b0 = 0
	if base.B2i32(dj == b0)|base.B2i32(a0 == b0) != 0 {
		goto aI
	}
aJ:
	dl = m.G1
	if dl == 0 {
		goto aK
	}
	D = al
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	a1 = aZ
	a2 = ak
aN:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(a0 == 1) != 0 {
		goto aO
	}
	b3 = D
aP:
	ds = m.G1
	if ds == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b9 = 1
	dC = m.G1
	if dC == b9 {
		a5 = ag
		a6 = ah
		a7 = aU
		a8 = aV
		a9 = C
		be = bd
		ba = b9
		goto c
	}
	a3 = b8
	goto O
aA:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aY = c4
	aj = c5
	aZ = c7
	bZ = c6
	goto aB
t:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = b7
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(am))) = b4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b5
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	b8 = 0
	goto s
aC:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a0 = de
	goto aD
aE:
	dg = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	ak = base.B2i32(dg == 1)
	goto aF
aG:
	if ak != 0 {
		D = aY
		goto aL
	}
	di = *(*int32)(unsafe.Add(a, _consts[43]))
	al = di
	goto aH
aI:
	b1 = 0
	m.StepsLeft = b - 1
	Fn3986(m, al, 16845397, b1)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		b4 = al
		b5 = aZ
		b6 = ak
		b7 = b1
		goto t
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dn = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	do = Fn9833(m, D)
	a = m.M
	b = m.StepsLeft
	a1 = do
	a2 = dn
	goto aN
aO:
	m.StepsLeft = b - 1
	dq = Fn7520(m, a2, D, a1, aj)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	dr = m.G1
	if dr == b2 {
		b4 = D
		b5 = a1
		b6 = a2
		b7 = b2
		goto t
	}
	b3 = dq
	goto aP
aQ:
	b8 = b3
	goto s
P:
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	dE = *(*int32)(unsafe.Add(a, _consts[43]))
	a4 = dE
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3986(m, a4, 16993482, C)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		a5 = a4
		a6 = ah
		a7 = aU
		a8 = aV
		a9 = C
		be = bd
		ba = 2
		goto c
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, eb, ec, ed, ee, ef, u, eg, eh, ei, ej, ek, el, em, en, eo int32
	var o, ab, T, bZ, b0, U, V, W, X, ep, eq, er, es, et, eu, ev int32
	var d, ew, b1, b2, a0, c, ex, b3, b4, ey, ez, eA, eB, eC, a1, eD int32
	var eE, eF, am, a2, b5, eG, eH, eI, eJ, eK, eL, eM, b6, eN, eO, a3 int32
	var eP, b7, b8, eQ, eR, b9, eS, eT, eU, eV, eW, eX, eY, a4, eZ, e0 int32
	var e1, ca, e2, L, e3, e4, e5, cb, e6, cc, e7, cd, e8, e9, ce, cf int32
	var fa, a5, cg, fb, an, ao, ap, fc, fd, fe, ch, ff, a6, a7, fg, aq int32
	var fh, fi, fj, fk, fl, a8, fm, fn, fo, ar, a9, ci, fp, fq, fr, fs int32
	var ft, fu, fv, cj, fw, fx, ba, fy, ck, cl, fz, fA, cm, fB, fC, fD int32
	var fE, fF, fG, fH, bb, fI, fJ, fK, cn, fL, e, fM, co, fN, cp, cq int32
	var cr, cs, D, ct, as, cu, cv, cw, fO, cx, cy, Y, v, N, at, cz int32
	var fP, O, fQ, ac, fR, cA, fS, cB, fT, fU, cC, bc, fV, cD, fW, fX int32
	var fY, fZ, f0, bd, f1, f2, f3, be, ad, bf, f4, f5, f6, f7, f8, f9 int32
	var ga, bg, gb, gc, au, gd, cE, cF, ge, gf, av, gg, gh, bh, gi, gj int32
	var cG, gk, cH, gl, cI, cJ, cK, gm, gn, gp, gq, gr, gs, bi, gt, gu int32
	var gv, cL, gw, cM, gx, cN, cO, cP, bj, P, gy, cQ, cR, cS, aw, cT int32
	var cU, ax, ay, az, gz, cV, bk, gA, gB, gC, cW, bl, ae, Z, p, q int32
	var gD, gE, aA, gF, Q, gG, gH, gI, gJ, gK, w, gL, gM, gN, gO, gP int32
	var gQ, gR, gS, gT, r, af, bm, aB, bn, cX, cY, cZ, bo, gU, gV, gW int32
	var gX, gY, gZ, g0, bp, g1, g2, c0, g3, g4, g5, c1, c2, g6, g7, aC int32
	var aD, bq, br, g8, c3, g9, ha, c4, hb, c5, hc, hd, c6, he, hf, hg int32
	var aE, bs, bt, bu, hh, hi, c7, hj, c8, hk, c9, da, db, dc, dd, hl int32
	var hm, hn, ho, hp, hq, x, hr, hs, ht, hu, hv, hw, aF, hx, hy, hz int32
	var de, hA, hB, df, E, aG, F, hC, G, dg, dh, di, dj, ag, dk, hD int32
	var aH, hE, dl, hF, hG, aI, hH, bv, bw, hI, bx, by, hJ, dm, hK, hL int32
	var dn, bz, ah, aa, hM, hN, aJ, hO, R, hP, hQ, hR, hS, hT, y, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, s, ai, bA, aK, bB, do, dp, dq int32
	var bC, h3, h4, h5, h6, h7, h8, h9, bD, ia, ib, dr, ic, id, ie, ds int32
	var dt, ig, ih, aL, aM, bE, bF, ii, du, ij, ik, dv, il, dw, im, in int32
	var dx, io, ip, iq, aN, bG, bH, bI, ir, is, dy, it, dz, iu, dA, dB int32
	var dC, dD, dE, iv, iw, ix, iy, iz, iA, z, iB, iC, iD, iE, iF, iG int32
	var aO, iH, iI, iJ, dF, iK, iL, dG, H, aP, I, iM, J, dH, dI, dJ int32
	var dK, aj, dL, iN, aQ, iO, dM, iP, iQ, aR, iR, bJ, bK, iS, bL, bM int32
	var iT, dN, iU, iV, dO, bN, ak, aS, iW, dP, bO, iX, S, iY, iZ, i0 int32
	var i1, i2, A, i3, i4, i5, i6, i7, i8, i9, ja, jb, t, al, bP, aT int32
	var bQ, dQ, dR, dS, bR, jc, jd, je, jf, jg, jh, ji, bS, jj, jk, dT int32
	var jl, jm, jn, dU, dV, jo, jp, aU, aV, bT, bU, jq, dW, jr, js, dX int32
	var jt, dY, ju, jv, dZ, jw, jx, jy, aW, bV, bW, bX, jz, jA, d0, jB int32
	var d1, jC, d2, d3, d4, d5, d6, jD, jE, jF, jG, jH, jI, B, jJ, jK int32
	var jL, jM, jN, d7, jO, aX, aY, jP, jQ, jR, bY, jS, jT, aZ, d8, jU int32
	var jV, jW, d9, jX, jY, ea, jZ, j0, f, g, h, i, j, k, l, n int32
	var j1, j2, j3, j4, j5, j6, C, j7, j8, j9 int32
	K = 0
	eb = m.G1
	if eb == 2 {
		goto o
	}
	o = l0
	ab = l1
	T = l2
	bZ = K
	b0 = K
	U = K
	V = K
	W = K
	X = K
p:
	ep = m.G1
	if ep == 2 {
		goto q
	}
	d = K
r:
	ew = m.G1
	if ew == 0 {
		goto s
	}
	a0 = bZ
	c = b0
t:
	ex = m.G1
	b3 = 0
	if base.B2i32(ex == b3)|base.B2i32(d == b3) != 0 {
		goto u
	}
	L = a0
v:
	e3 = m.G1
	if e3 == 0 {
		goto w
	}
x:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	cc = ab
z:
	e7 = m.G1
	if e7 == 0 {
		goto A
	}
	an = cc
	ao = T
	ap = L
B:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
D:
	fe = m.G1
	if fe == 0 {
		goto E
	}
	a6 = an
	a7 = ao
F:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	e = W
H:
	fM = m.G1
	if fM == 0 {
		goto I
	}
	cq = a6
	cr = ap
	cs = U
	D = V
J:
	ct = cq
	as = a7
	cu = cr
	cv = cs
	cw = X
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = m.G1
	if fO == 0 {
		goto L
	}
	cx = ct
	cy = as
M:
	Y = cx
	v = cy
	N = cu
	at = cv
	cz = cw
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = m.G1
	if fP != 0 {
		goto O
	}
	O = base.B2i32(N&D == 0)
P:
	fQ = m.G1
	if fQ == 0 {
		goto Q
	}
	ac = at
R:
	fR = m.G1
	if ac != 0 {
		goto S
	}
	cA = 1
T:
	if cA != 0 {
		goto U
	}
	bc = ac
V:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	cM = Y
X:
	gx = m.G1
	if gx == 0 {
		goto Y
	}
	bj = cM
	P = bc
Z:
	gy = m.G1
	if gy == 0 {
		goto aa
	}
	cU = bj
	ax = v
	ay = N
	az = O
ab:
	gz = m.G1
	if gz == 0 {
		goto ac
	}
	bk = cU
ad:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	cW = bk
af:
	bl = cW
	ae = ax
	Z = ay
	p = P
	q = az
b:
	gD = m.G1
	if gD == 0 {
		goto ag
	}
	aA = bl
ah:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	hv = m.G1
	if hv == 0 {
		goto ak
	}
	aF = aA
al:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
	de = aF
an:
	hA = m.G1
	if hA == 0 {
		goto ao
	}
	E = de
	aG = ae
	F = D
ap:
	hC = m.G1
	if hC == 0 {
		goto aq
	}
	dh = aG
	di = Z
ar:
	dj = dh
	ag = di
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E&ag != 0 {
		goto at
	}
	dk = 16951459
au:
	hD = m.G1
	if hD != 0 {
		goto av
	}
	aH = dk
aw:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(d == 9) != 0 {
		goto ax
	}
	aI = aH
ay:
	hH = m.G1
	if hH == 0 {
		goto az
	}
	bw = ag
aA:
	hI = m.G1
	if hI == 0 {
		bz = E
		ah = aI
		aa = bw
		goto c
	}
	bx = aI
	by = bw
aB:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(d == 10) != 0 {
		goto aC
	}
	dn = E
aD:
	bz = dn
	ah = bx
	aa = by
c:
	hM = m.G1
	if hM == 0 {
		goto aE
	}
	aJ = bz
aF:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 11) != 0 {
		goto aG
	}
aH:
	iF = m.G1
	if iF == 0 {
		goto aI
	}
	aO = aJ
aJ:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(d == 12) != 0 {
		goto aK
	}
	dF = aO
aL:
	iK = m.G1
	if iK == 0 {
		goto aM
	}
	H = dF
	aP = ah
	I = F
aN:
	iM = m.G1
	if iM == 0 {
		goto aO
	}
	dI = aP
	dJ = aa
aP:
	dK = dI
	aj = dJ
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H&aj != 0 {
		goto aR
	}
	dL = 16951459
aS:
	iN = m.G1
	if iN != 0 {
		goto aT
	}
	aQ = dL
aU:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 13) != 0 {
		goto aV
	}
	aR = aQ
aW:
	iR = m.G1
	if iR == 0 {
		goto aX
	}
	bK = aj
aY:
	iS = m.G1
	if iS == 0 {
		bN = H
		ak = aR
		aS = bK
		goto d
	}
	bL = aR
	bM = bK
aZ:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 14) != 0 {
		goto a0
	}
	dO = H
a1:
	bN = dO
	ak = bL
	aS = bM
d:
	iW = m.G1
	if iW == 0 {
		goto a2
	}
	bO = bN
a3:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 15) != 0 {
		goto a4
	}
a5:
	jN = m.G1
	if jN == 0 {
		goto a6
	}
	aX = bO
	aY = aS
a7:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(d == 16) != 0 {
		goto a8
	}
	bY = ak
a9:
	jS = m.G1
	jT = m.G1
	if jT != 0 {
		goto ba
	}
	aZ = base.B2i32(aX != bY)
bb:
	if aZ != 0 {
		goto bc
	}
	d8 = 1
bd:
	if d8 != 0 {
		goto be
	}
bf:
	jY = m.G1
	if jY == 0 {
		goto bg
	}
bh:
	m.StepsLeft = b
	return
o:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 36
	ef = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(u)))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(u)+20))
	el = *(*int32)(unsafe.Add(a, uint32(u)+24))
	em = *(*int32)(unsafe.Add(a, uint32(u)+28))
	en = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = eg
	ab = eo
	T = eh
	bZ = ei
	b0 = ej
	U = el
	V = ek
	W = em
	X = en
	goto p
a:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = n
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = l
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 36
	m.StepsLeft = b
	return
q:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	d = ev
	goto r
s:
	b1 = m.G0
	b2 = b1 + -64
	m.G0 = b2
	a0 = b1
	c = b2
	goto t
u:
	b4 = 0
	ey = m.G1
	if ey == 2 {
		goto bi
	}
	am = 16987625
	a2 = 23
	b5 = b4
bj:
	eG = m.G1
	if eG == 2 {
		goto bk
	}
	b6 = b4
bl:
	eN = m.G1
	if eN == 0 {
		goto bm
	}
	a3 = b5
bn:
	eP = m.G1
	b7 = 0
	if base.B2i32(eP == b7)|base.B2i32(b6 == b7) != 0 {
		goto bo
	}
	b9 = am
bp:
	eS = m.G1
	if eS == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e2 = m.G1
	if e2 == 1 {
		f = ab
		g = T
		h = a0
		i = U
		j = V
		k = W
		l = X
		n = 0
		goto a
	}
	L = ca
	goto v
bi:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(a1)))
	eE = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	am = eD
	a2 = eE
	b5 = eF
	goto bj
br:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = b8
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = am
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	ca = 0
	goto e
bk:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	b6 = eM
	goto bl
bm:
	eO = *(*int32)(unsafe.Add(a, _consts[5]))
	a3 = eO
	goto bn
bo:
	b8 = 0
	m.StepsLeft = b - 1
	eQ = Fn7545(m, a3, am, a2, b8)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto br
	}
	b9 = eQ
	goto bp
bq:
	ca = b9
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	goto x
y:
	m.StepsLeft = b - 1
	e5 = Fn7433(m, L, ab, T)
	a = m.M
	b = m.StepsLeft
	cb = 1
	e6 = m.G1
	if e6 == cb {
		f = ab
		g = T
		h = L
		i = U
		j = V
		k = W
		l = X
		n = cb
		goto a
	}
	cc = e5
	goto z
A:
	cd = L + 16
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if e8&32 != 0 {
		goto bs
	}
	ce = cd
bt:
	cf = *(*int32)(unsafe.Add(a, uint32(o+144)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cf
	fa = *(*int32)(unsafe.Add(a, uint32(o+40)))
	a5 = *(*int32)(unsafe.Add(a, uint32(o+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fa - a5
	cg = 48
	fb = *(*int32)(unsafe.Add(a, uint32(o+cg)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fb - a5
	an = c + cg
	ao = ce
	ap = a5
	goto B
bs:
	e9 = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = e9
	goto bt
C:
	m.StepsLeft = b - 1
	Fn6212(m, o, an, ao)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		f = an
		g = ao
		h = ap
		i = U
		j = V
		k = W
		l = X
		n = 2
		goto a
	}
	goto D
E:
	ch = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ch
	ff = *(*int32)(unsafe.Add(a, uint32(ch)))
	a6 = ff
	a7 = 0
	goto F
G:
	aq = 0
	fh = m.G1
	if fh == 2 {
		goto bu
	}
	ar = aq
	a9 = aq
	ci = aq
bv:
	fp = m.G1
	if fp == 2 {
		goto bw
	}
	cj = aq
bx:
	fw = m.G1
	if fw == 0 {
		goto by
	}
	ba = ci
bz:
	fy = m.G1
	ck = 0
	if base.B2i32(fy == ck)|base.B2i32(cj == ck) != 0 {
		goto bA
	}
	cm = ar
bB:
	fB = m.G1
	if fB == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fL = m.G1
	if fL == 1 {
		f = a6
		g = a7
		h = ap
		i = U
		j = V
		k = W
		l = X
		n = 3
		goto a
	}
	e = cn
	goto H
bu:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(a8)))
	fn = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ar = fm
	a9 = fn
	ci = fo
	goto bv
bD:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cl
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ar
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ba
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 12
	cn = 0
	goto f
bw:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cj = fv
	goto bx
by:
	fx = *(*int32)(unsafe.Add(a, _consts[5]))
	ba = fx
	goto bz
bA:
	cl = 0
	m.StepsLeft = b - 1
	fz = Fn7545(m, ba, ar, a9, cl)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bD
	}
	cm = fz
	goto bB
bC:
	cn = cm
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	co = o - -64
	fN = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = 1
	cq = co
	cr = cp
	cs = cp
	D = fN
	goto J
L:
	cx = as<<3 + 18072080
	cy = as + 1
	goto M
O:
	O = cz
	goto P
Q:
	if O != 0 {
		bj = Y
		P = at
		goto Z
	}
	ac = at & 1
	goto R
S:
	cA = fR
	goto T
U:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 4) != 0 {
		goto bE
	}
	cC = ac
bF:
	bc = cC
	goto V
bE:
	cB = 1
	m.StepsLeft = b - 1
	fT = Fn7558(m, e, 16777336, cB)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cB {
		f = Y
		g = v
		h = N
		i = ac
		j = D
		k = e
		l = O
		n = 4
		goto a
	}
	cC = fT
	goto bF
W:
	cD = 0
	fW = m.G1
	if fW == 2 {
		goto bG
	}
	be = e
	ad = Y
	bf = cD
bH:
	f4 = m.G1
	if f4 == 2 {
		goto bI
	}
	bg = cD
bJ:
	gb = m.G1
	if gb == 0 {
		goto bK
	}
	au = be
bL:
	gd = m.G1
	cE = 0
	if base.B2i32(gd == cE)|base.B2i32(bg == cE) != 0 {
		goto bM
	}
bN:
	gf = m.G1
	if gf == 0 {
		goto bO
	}
	av = au
bP:
	gg = m.G1
	if gg == 0 {
		goto bQ
	}
	bh = bf
bR:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(bg == 1) != 0 {
		goto bS
	}
	cH = av
bT:
	gl = m.G1
	if gl == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gw = m.G1
	if gw == 1 {
		f = Y
		g = v
		h = N
		i = bc
		j = D
		k = e
		l = O
		n = 5
		goto a
	}
	cM = cL
	goto X
bG:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 12
	f0 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	be = f1
	ad = f2
	bf = f3
	goto bH
h:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = cK
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cI
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cJ
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	cL = 0
	goto g
bI:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bg = ga
	goto bJ
bK:
	if ad != 0 {
		av = be
		goto bP
	}
	gc = *(*int32)(unsafe.Add(a, _consts[43]))
	au = gc
	goto bL
bM:
	cF = 0
	m.StepsLeft = b - 1
	Fn3986(m, au, 16845204, cF)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		cI = au
		cJ = bf
		cK = cF
		goto h
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.StepsLeft = b - 1
	gh = Fn9833(m, ad)
	a = m.M
	b = m.StepsLeft
	bh = gh
	goto bR
bS:
	m.StepsLeft = b - 1
	gj = Fn7558(m, av, ad, bh)
	a = m.M
	b = m.StepsLeft
	cG = 1
	gk = m.G1
	if gk == cG {
		cI = av
		cJ = bh
		cK = cG
		goto h
	}
	cH = gj
	goto bT
bU:
	cL = cH
	goto g
Y:
	cN = N << 1
	cO = 0
	cP = base.B2i32(v != 13)
	if v != 13 {
		ct = cP
		as = v
		cu = cN
		cv = cO
		cw = O
		goto K
	}
	bl = cP
	ae = v
	Z = cN
	p = cO
	q = O
	goto b
aa:
	cQ = bj + 8
	cR = 1
	cS = N << (uint(cR) % 32)
	aw = v + cR
	cT = base.B2i32(aw != 14)
	if aw != 14 {
		Y = cQ
		v = aw
		N = cS
		at = P
		cz = cT
		goto N
	}
	cU = cQ
	ax = aw
	ay = cS
	az = cT
	goto ab
ac:
	cV = base.B2i32(P&1 == 0)
	if P&1 == 0 {
		bl = cV
		ae = ax
		Z = ay
		p = P
		q = az
		goto b
	}
	bk = cV
	goto ad
ae:
	m.StepsLeft = b - 1
	gB = Fn7558(m, e, 18072068, 4)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = bk
		g = ax
		h = ay
		i = P
		j = D
		k = e
		l = az
		n = 6
		goto a
	}
	cW = gB
	goto af
ag:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gE
	aA = c + 32
	goto ah
ai:
	Q = 0
	gG = m.G1
	if gG == 2 {
		goto bV
	}
	r = o
	af = Q
	bm = 16995950
	aB = aA
	bn = Q
	cX = Q
	cY = Q
	cZ = Q
	bo = Q
bW:
	gU = m.G1
	if gU == 2 {
		goto bX
	}
	bp = Q
bY:
	g1 = m.G1
	if g1 == 0 {
		goto bZ
	}
	aC = af
	aD = cX
	bq = cY
	br = cZ
b0:
	g8 = m.G1
	c3 = 0
	if base.B2i32(g8 == c3)|base.B2i32(bp == c3) != 0 {
		goto b1
	}
	c4 = aC
b2:
	hb = m.G1
	if hb == 0 {
		goto b3
	}
	aE = r
	bs = c4
	bt = bn
	bu = bo
b4:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(bp == 1) != 0 {
		goto b5
	}
	c8 = aE
b6:
	hk = m.G1
	if hk == 0 {
		goto b7
	}
i:
	hu = m.G1
	if hu == 1 {
		f = aA
		g = ae
		h = Z
		i = p
		j = D
		k = e
		l = q
		n = 7
		goto a
	}
	goto aj
bV:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 36
	gK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(w)))
	gM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	gS = *(*int32)(unsafe.Add(a, uint32(w)+32))
	gT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	r = gL
	af = gT
	bm = gM
	aB = gN
	bn = gO
	cX = gP
	cY = gQ
	cZ = gR
	bo = gS
	goto bW
j:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = dd
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = db
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = br
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = dc
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 36
	goto i
bX:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	bp = g0
	goto bY
bZ:
	g2 = m.G0
	c0 = g2 - 16
	m.G0 = c0
	if af != 0 {
		goto b8
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(r+40)))
	g5 = *(*int32)(unsafe.Add(a, uint32(r+36)))
	c1 = g4 - g5
	c2 = r + 144
b9:
	g6 = *(*int32)(unsafe.Add(a, uint32(c2)))
	g7 = *(*int32)(unsafe.Add(a, uint32(r+180)))
	aC = g7
	aD = c0
	bq = c1
	br = g6
	goto b0
b8:
	g3 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	c1 = g3
	c2 = af + 8
	goto b9
b1:
	m.StepsLeft = b - 1
	g9 = Fn5025(m, aC)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		c9 = r
		da = aC
		db = bn
		dc = bo
		dd = 0
		goto j
	}
	c4 = g9
	goto b2
b3:
	c5 = r + 240
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	hd = hc | 4096
	*(*uint16)(unsafe.Add(a, uint32(c5))) = uint16(hd)
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	c6 = r + 260
	he = *(*int32)(unsafe.Add(a, uint32(c6)))
	hf = *(*int32)(unsafe.Add(a, uint32(r+152)))
	hg = *(*int32)(unsafe.Add(a, uint32(r+156)))
	aE = hg
	bs = c6
	bt = he
	bu = hf
	goto b4
b5:
	m.StepsLeft = b - 1
	hi = Fn3985(m, bt, bu, br, bq, aE, bm, aB)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hj = m.G1
	if hj == c7 {
		c9 = aE
		da = bs
		db = bt
		dc = bu
		dd = c7
		goto j
	}
	c8 = hi
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(bs))) = c8
	m.G0 = aD + 16
	goto i
ak:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = hw
	goto al
am:
	m.StepsLeft = b - 1
	hy = Fn7521(m, aF, 0)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		f = aF
		g = ae
		h = Z
		i = p
		j = D
		k = e
		l = q
		n = 8
		goto a
	}
	de = hy
	goto an
ao:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	df = *(*int32)(unsafe.Add(a, uint32(o+88)))
	E = df
	aG = base.B2i32(df == 0)
	F = hB
	goto ap
aq:
	if aG != 0 {
		bx = aG
		by = Z
		goto aB
	}
	G = -2147483648
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto cb
	}
cc:
	dg = base.B2i32(G == 0)
	if G == 0 {
		bz = E
		ah = dg
		aa = G
		goto c
	}
	dh = dg
	di = G
	goto ar
cb:
	if E&G == 0 {
		G = int32(uint32(G) >> 1)
		goto ca
	}
	goto cc
at:
	dk = 16949141
	goto au
av:
	aH = dj
	goto aw
ax:
	dl = 1
	m.StepsLeft = b - 1
	hF = Fn7558(m, F, aH, dl)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == dl {
		f = E
		g = aH
		h = ag
		i = p
		j = F
		k = e
		l = q
		n = 9
		goto a
	}
	aI = hF
	goto ay
az:
	bv = int32(uint32(ag) >> 1)
	if bv != 0 {
		dj = aI
		ag = bv
		goto as
	}
	bw = bv
	goto aA
aC:
	dm = 1
	m.StepsLeft = b - 1
	hK = Fn7558(m, F, 16951459, dm)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == dm {
		f = E
		g = bx
		h = by
		i = p
		j = F
		k = e
		l = q
		n = 10
		goto a
	}
	dn = hK
	goto aD
aE:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hN
	aJ = c + 16
	goto aF
aG:
	R = 0
	hP = m.G1
	if hP == 2 {
		goto cd
	}
	s = o
	ai = R
	bA = 16995756
	aK = aJ
	bB = R
	do = R
	dp = R
	dq = R
	bC = R
ce:
	h3 = m.G1
	if h3 == 2 {
		goto cf
	}
	bD = R
cg:
	ia = m.G1
	if ia == 0 {
		goto ch
	}
	aL = ai
	aM = do
	bE = dp
	bF = dq
ci:
	ii = m.G1
	du = 0
	if base.B2i32(ii == du)|base.B2i32(bD == du) != 0 {
		goto cj
	}
	dv = aL
ck:
	il = m.G1
	if il == 0 {
		goto cl
	}
	aN = s
	bG = dv
	bH = bB
	bI = bC
cm:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(bD == 1) != 0 {
		goto cn
	}
	dz = aN
co:
	iu = m.G1
	if iu == 0 {
		goto cp
	}
k:
	iE = m.G1
	if iE == 1 {
		f = aJ
		g = ah
		h = aa
		i = p
		j = F
		k = e
		l = q
		n = 11
		goto a
	}
	goto aH
cd:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 36
	hT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(y)))
	hV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(y)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(y)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	h0 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	h1 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = hU
	ai = h2
	bA = hV
	aK = hW
	bB = hX
	do = hY
	dp = hZ
	dq = h0
	bC = h1
	goto ce
l:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = dE
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(z))) = dA
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dC
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = bF
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = dD
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 36
	goto k
cf:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	bD = h9
	goto cg
ch:
	ib = m.G0
	dr = ib - 16
	m.G0 = dr
	if ai != 0 {
		goto cq
	}
	id = *(*int32)(unsafe.Add(a, uint32(s+40)))
	ie = *(*int32)(unsafe.Add(a, uint32(s+36)))
	ds = id - ie
	dt = s + 144
cr:
	ig = *(*int32)(unsafe.Add(a, uint32(dt)))
	ih = *(*int32)(unsafe.Add(a, uint32(s+180)))
	aL = ih
	aM = dr
	bE = ds
	bF = ig
	goto ci
cq:
	ic = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	ds = ic
	dt = ai + 8
	goto cr
cj:
	m.StepsLeft = b - 1
	ij = Fn5025(m, aL)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		dA = s
		dB = aL
		dC = bB
		dD = bC
		dE = 0
		goto l
	}
	dv = ij
	goto ck
cl:
	dw = s + 240
	im = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	in = im | 4096
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(in)
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aK
	dx = s + 260
	io = *(*int32)(unsafe.Add(a, uint32(dx)))
	ip = *(*int32)(unsafe.Add(a, uint32(s+152)))
	iq = *(*int32)(unsafe.Add(a, uint32(s+156)))
	aN = iq
	bG = dx
	bH = io
	bI = ip
	goto cm
cn:
	m.StepsLeft = b - 1
	is = Fn3985(m, bH, bI, bF, bE, aN, bA, aK)
	a = m.M
	b = m.StepsLeft
	dy = 1
	it = m.G1
	if it == dy {
		dA = aN
		dB = bG
		dC = bH
		dD = bI
		dE = dy
		goto l
	}
	dz = is
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(bG))) = dz
	m.G0 = aM + 16
	goto k
aI:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aO = iG
	goto aJ
aK:
	m.StepsLeft = b - 1
	iI = Fn7521(m, aO, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		f = aO
		g = ah
		h = aa
		i = p
		j = F
		k = e
		l = q
		n = 12
		goto a
	}
	dF = iI
	goto aL
aM:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dG = *(*int32)(unsafe.Add(a, uint32(o+92)))
	H = dG
	aP = base.B2i32(dG == 0)
	I = iL
	goto aN
aO:
	if aP != 0 {
		bL = aP
		bM = aa
		goto aZ
	}
	J = -2147483648
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto ct
	}
cu:
	dH = base.B2i32(J == 0)
	if J == 0 {
		bN = H
		ak = dH
		aS = J
		goto d
	}
	dI = dH
	dJ = J
	goto aP
ct:
	if H&J == 0 {
		J = int32(uint32(J) >> 1)
		goto cs
	}
	goto cu
aR:
	dL = 16949141
	goto aS
aT:
	aQ = dK
	goto aU
aV:
	dM = 1
	m.StepsLeft = b - 1
	iP = Fn7558(m, I, aQ, dM)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == dM {
		f = H
		g = aQ
		h = aj
		i = p
		j = I
		k = e
		l = q
		n = 13
		goto a
	}
	aR = iP
	goto aW
aX:
	bJ = int32(uint32(aj) >> 1)
	if bJ != 0 {
		dK = aR
		aj = bJ
		goto aQ
	}
	bK = bJ
	goto aY
a0:
	dN = 1
	m.StepsLeft = b - 1
	iU = Fn7558(m, I, 16951459, dN)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == dN {
		f = H
		g = bL
		h = bM
		i = p
		j = I
		k = e
		l = q
		n = 14
		goto a
	}
	dO = iU
	goto a1
a2:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	bO = dP
	goto a3
a4:
	S = 0
	iY = m.G1
	if iY == 2 {
		goto cv
	}
	t = o
	al = S
	bP = 16995737
	aT = c
	bQ = S
	dQ = S
	dR = S
	dS = S
	bR = S
cw:
	jc = m.G1
	if jc == 2 {
		goto cx
	}
	bS = S
cy:
	jj = m.G1
	if jj == 0 {
		goto cz
	}
	aU = al
	aV = dQ
	bT = dR
	bU = dS
cA:
	jq = m.G1
	dW = 0
	if base.B2i32(jq == dW)|base.B2i32(bS == dW) != 0 {
		goto cB
	}
	dX = aU
cC:
	jt = m.G1
	if jt == 0 {
		goto cD
	}
	aW = t
	bV = dX
	bW = bQ
	bX = bR
cE:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(bS == 1) != 0 {
		goto cF
	}
	d1 = aW
cG:
	jC = m.G1
	if jC == 0 {
		goto cH
	}
m:
	jM = m.G1
	if jM == 1 {
		f = bO
		g = ak
		h = aS
		i = p
		j = I
		k = e
		l = q
		n = 15
		goto a
	}
	goto a5
cv:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 36
	i2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(A)))
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	i8 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	i9 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ja = *(*int32)(unsafe.Add(a, uint32(A)+32))
	jb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	t = i3
	al = jb
	bP = i4
	aT = i5
	bQ = i6
	dQ = i7
	dR = i8
	dS = i9
	bR = ja
	goto cw
n:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = d6
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = d4
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = bU
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = d5
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 36
	goto m
cx:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	bS = ji
	goto cy
cz:
	jk = m.G0
	dT = jk - 16
	m.G0 = dT
	if al != 0 {
		goto cI
	}
	jm = *(*int32)(unsafe.Add(a, uint32(t+40)))
	jn = *(*int32)(unsafe.Add(a, uint32(t+36)))
	dU = jm - jn
	dV = t + 144
cJ:
	jo = *(*int32)(unsafe.Add(a, uint32(dV)))
	jp = *(*int32)(unsafe.Add(a, uint32(t+180)))
	aU = jp
	aV = dT
	bT = dU
	bU = jo
	goto cA
cI:
	jl = *(*int32)(unsafe.Add(a, uint32(al+12)))
	dU = jl
	dV = al + 8
	goto cJ
cB:
	m.StepsLeft = b - 1
	jr = Fn5025(m, aU)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		d2 = t
		d3 = aU
		d4 = bQ
		d5 = bR
		d6 = 0
		goto n
	}
	dX = jr
	goto cC
cD:
	dY = t + 240
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(dY))))
	jv = ju | 4096
	*(*uint16)(unsafe.Add(a, uint32(dY))) = uint16(jv)
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aT
	dZ = t + 260
	jw = *(*int32)(unsafe.Add(a, uint32(dZ)))
	jx = *(*int32)(unsafe.Add(a, uint32(t+152)))
	jy = *(*int32)(unsafe.Add(a, uint32(t+156)))
	aW = jy
	bV = dZ
	bW = jw
	bX = jx
	goto cE
cF:
	m.StepsLeft = b - 1
	jA = Fn3985(m, bW, bX, bU, bT, aW, bP, aT)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	jB = m.G1
	if jB == d0 {
		d2 = aW
		d3 = bV
		d4 = bW
		d5 = bX
		d6 = d0
		goto n
	}
	d1 = jA
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(bV))) = d1
	m.G0 = aV + 16
	goto m
a6:
	d7 = o + 180
	jO = *(*int32)(unsafe.Add(a, uint32(d7)))
	aX = jO
	aY = d7
	goto a7
a8:
	m.StepsLeft = b - 1
	jQ = Fn6640(m)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		f = aX
		g = ak
		h = aY
		i = p
		j = I
		k = e
		l = q
		n = 16
		goto a
	}
	bY = jQ
	goto a9
ba:
	aZ = aX
	goto bb
bc:
	d8 = jS
	goto bd
be:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(d == 17) != 0 {
		goto cK
	}
	d9 = aZ
cL:
	jX = m.G1
	if jX == 0 {
		goto cM
	}
cN:
	goto bf
cK:
	m.StepsLeft = b - 1
	jV = Fn6641(m)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		f = aZ
		g = bY
		h = aY
		i = p
		j = I
		k = e
		l = q
		n = 17
		goto a
	}
	d9 = jV
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(aY))) = d9
	goto cN
bg:
	ea = o + 240
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	j0 = jZ | 256
	*(*uint16)(unsafe.Add(a, uint32(ea))) = uint16(j0)
	m.G0 = c - -64
	goto bh
}
func Fn6488(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, b1, b2, b3, b4, b5, D, b6, b7, b8, b9, ca, cb, l, a3, T int32
	var U, a4, V, cc, cd, ce, cf, cg, ch, ci, c, cj, ck, a5, E, o int32
	var cl, cm, a6, a7, aB, ak, al, cn, W, a8, aC, aD, aE, co, a9, cp int32
	var cq, ba, bb, cr, bc, bd, cs, be, ct, bf, bg, aF, bh, bi, bj, bk int32
	var cu, cv, bl, am, bm, bn, bo, d, cw, bp, bq, F, s, G, p, cx int32
	var aG, br, t, cy, bs, X, H, cz, cA, cB, an, cC, cD, bt, cE, aH int32
	var cF, bu, cG, bv, cH, bw, cI, bx, cJ, by, Y, cK, cL, cM, aI, cN int32
	var bz, bA, e, cO, bB, aJ, u, bC, cP, bD, I, n, cQ, cR, ao, cS int32
	var cT, cU, aK, cV, bE, cW, bF, cX, bG, cY, bH, cZ, c0, bI, v, c1 int32
	var bJ, aL, c2, c3, c4, aM, c5, aN, aO, c6, w, bK, c7, c8, ap, c9 int32
	var aP, da, q, db, bL, bM, aq, aQ, J, K, dc, ar, aR, aS, dd, de int32
	var df, bN, dg, bO, aT, dh, bP, di, aU, aV, aW, dj, bQ, aX, as, aY int32
	var aZ, dk, dl, bR, at, L, x, y, dm, bS, dn, do, Z, dp, bT, dq int32
	var dr, ds, a0, dt, aa, du, dv, bU, dw, ab, N, dx, bV, dy, bW, dz int32
	var dA, a1, dB, O, dC, dD, dE, bX, au, av, dF, dG, dH, aw, dI, dJ int32
	var bY, dK, dL, a2, dM, P, ac, ad, ae, af, dN, dO, dP, Q, ag, ah int32
	var ai, aj, dQ, dR, dS, R, z, r, A, B, dT, ax, dU, dV, dW, ay int32
	var dX, dY, bZ, az, dZ, d0, d1, b0, aA, d2, f, g, h, i, j, k int32
	var d3, d4, d5, d6, d7, d8, S, d9, ea, eb int32
	C = 0
	b1 = m.G1
	if b1 == 2 {
		goto h
	}
	l = l0
	a3 = C
	T = C
	U = C
	a4 = C
	V = C
i:
	cc = m.G1
	if cc == 2 {
		goto j
	}
	c = C
k:
	cj = m.G1
	if cj == 0 {
		goto l
	}
	E = a3
	o = a4
m:
	cl = m.G1
	if cl == 0 {
		goto n
	}
	aB = E
	ak = T
	al = U
o:
	cn = m.G1
	if cn == 0 {
		goto p
	}
	aD = aB
	aE = V
q:
	co = m.G1
	a9 = 0
	if base.B2i32(co == a9)|base.B2i32(c == a9) != 0 {
		goto r
	}
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	ba = aD
	bb = aE
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	bf = l
	bg = ba
w:
	aF = bf
	bh = bg
	bi = ak
	bj = al
	bk = bb
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto y
	}
	bl = aF
z:
	am = bl
	bm = bh
	bn = bi
	bo = bj
	d = bk
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto B
	}
	F = am
	s = bm
	G = bn
	p = bo
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
E:
	aG = F
	br = s
	t = G
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy == 0 {
		goto G
	}
	X = aG
	H = br
H:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	an = X
J:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(c == 1) != 0 {
		goto K
	}
	aH = an
L:
	cF = m.G1
	if cF == 0 {
		Y = aH
		goto f
	}
	bu = aH
M:
	cG = m.G1
	if cG == 0 {
		goto N
	}
	bx = bu
O:
	cJ = m.G1
	if cJ != 0 {
		goto P
	}
	by = 0
Q:
	Y = by
f:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(c == 2) != 0 {
		goto R
	}
	aI = Y
S:
	cN = m.G1
	if cN == 0 {
		aA = aI
		goto c
	}
	bz = aI
	bA = H
	e = t
T:
	cO = m.G1
	if cO != 0 {
		goto U
	}
	bB = e
V:
	aJ = bz
	u = bB
	bC = p
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto X
	}
	I = aJ
	n = bC
Y:
	cQ = m.G1
	if cQ == 0 {
		goto Z
	}
	ao = I
aa:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(c == 3) != 0 {
		goto ab
	}
	aK = ao
ac:
	cV = m.G1
	if cV == 0 {
		v = aK
		goto ad
	}
	bE = aK
ae:
	cW = m.G1
	if cW == 0 {
		goto af
	}
	bH = bE
ag:
	cZ = m.G1
	if cZ == 0 {
		goto ah
	}
	bI = bH
ai:
	v = bI
ad:
	c1 = m.G1
	if c1 == 0 {
		goto aj
	}
	aL = u
ak:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(c == 4) != 0 {
		goto al
	}
	aM = v
am:
	c5 = m.G1
	if c5 == 0 {
		aA = aM
		goto c
	}
	aN = aM
	aO = aL
g:
	c6 = m.G1
	if c6 == 0 {
		goto an
	}
	aq = aN
	aQ = aO
	J = n
	K = d
ao:
	dc = m.G1
	if dc == 0 {
		goto ap
	}
	aS = aQ
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(c == 5) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	bN = aS
au:
	dg = m.G1
	if dg == 0 {
		goto av
	}
	aV = aq
	aW = bN
aw:
	dj = m.G1
	if dj == 0 {
		R = aV
		z = aW
		r = e
		A = J
		B = K
		goto b
	}
	bQ = aV
	aX = aW
	as = e
	aY = J
	aZ = K
ax:
	dk = m.G1
	if dk == 0 {
		goto ay
	}
	bR = bQ
	at = aX
	L = as
	x = aY
	y = aZ
az:
	dm = m.G1
	if dm == 0 {
		goto aA
	}
	Z = bR
aB:
	dp = m.G1
	if Z != 0 {
		goto aC
	}
	bT = 1
aD:
	if bT != 0 {
		goto aE
	}
	aa = Z
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
	ab = aa
	N = at
aH:
	dx = m.G1
	if ab != 0 {
		goto aI
	}
	bV = 1
aJ:
	if bV != 0 {
		goto aK
	}
	O = ab
aL:
	dC = m.G1
	if dC == 0 {
		goto aM
	}
	au = O
	av = L
aN:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(c == 8) != 0 {
		goto aO
	}
	aw = au
aP:
	dI = m.G1
	if dI == 0 {
		goto aQ
	}
aR:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(c == 9) != 0 {
		goto aS
	}
	a2 = aw
aT:
	dM = m.G1
	if dM == 0 {
		aA = a2
		goto c
	}
	P = a2
	ac = N
	ad = av
	ae = x
	af = y
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 10) != 0 {
		goto aU
	}
aV:
	dP = m.G1
	if dP == 0 {
		goto aW
	}
	Q = P
	ag = ac
	ah = ad
	ai = ae
	aj = af
e:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(c == 11) != 0 {
		goto aX
	}
aY:
	dS = m.G1
	if dS == 0 {
		goto aZ
	}
	R = Q
	z = ag
	r = ah
	A = ai
	B = aj
b:
	dT = m.G1
	if dT != 0 {
		goto a0
	}
	ax = o + 28
a1:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 12) != 0 {
		goto a2
	}
	ay = ax
a3:
	dX = m.G1
	if dX == 0 {
		goto a4
	}
	az = ay
a5:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(c == 13) != 0 {
		goto a6
	}
	b0 = az
a7:
	aA = b0
c:
	d2 = m.G1
	if d2 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 24
	b5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	l = b6
	a3 = b7
	T = cb
	U = b8
	a4 = b9
	V = ca
	goto i
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = k
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = j
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	m.StepsLeft = b
	return 0
j:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	c = ci
	goto k
l:
	ck = m.G0
	a5 = ck - 32
	m.G0 = a5
	E = base.B2i32(l == 0)
	o = a5
	goto m
n:
	if E != 0 {
		P = l
		ac = E
		ad = T
		ae = U
		af = V
		goto d
	}
	if l&3 != 0 {
		P = l
		ac = E
		ad = T
		ae = U
		af = V
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if cm&31 != 12 {
		P = l
		ac = E
		ad = T
		ae = U
		af = V
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	a7 = a6 & -2
	aB = a7
	ak = a6
	al = a7
	goto o
p:
	W = aB
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = base.B2i32(W == 18073328)
	if W == 18073328 {
		ba = W
		bb = a8
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aC != 0 {
		W = aC
		goto a9
	}
	aD = aC
	aE = a8
	goto q
r:
	m.StepsLeft = b - 1
	Fn4012(m, al, 18073328)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = l
		g = aD
		h = ak
		i = al
		j = aE
		k = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bc = l + 20
	bd = ak & 1
	if bd != 0 {
		goto ba
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = cs
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(be+16)))
	bf = ct
	bg = bd
	goto w
ba:
	be = bc
	goto bb
y:
	cv = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	bl = cv
	goto z
B:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bq = bp & 15
	F = bp
	s = bq
	G = am
	p = base.B2i32(bq == 4)
	goto C
D:
	if p != 0 {
		bz = F
		bA = s
		e = G
		goto T
	}
	switch s {
	case 0:
	default:
		R = F
		z = s
		r = G
		A = p
		B = d
		goto b
	case 6:
		bQ = F
		aX = s
		as = G
		aY = p
		aZ = d
		goto ax
	case 9:
		bR = F
		at = s
		L = G
		x = p
		y = d
		goto az
	}
	goto E
G:
	bs = aG & 15
	X = bs
	H = base.B2i32(bs == 6)
	goto H
I:
	if H != 0 {
		bu = X
		goto M
	}
	switch X {
	case 0:
		goto bc
	default:
		bx = X
		goto O
	case 4:
	}
	cB = *(*int32)(unsafe.Add(a, uint32(t+8)))
	an = cB
	goto J
bc:
	cA = *(*int32)(unsafe.Add(a, uint32(t+8)))
	Y = cA
	goto f
K:
	m.StepsLeft = b - 1
	cD = Fn6422(m, an, 0)
	a = m.M
	b = m.StepsLeft
	bt = 1
	cE = m.G1
	if cE == bt {
		f = an
		g = H
		h = t
		i = p
		j = d
		k = bt
		goto a
	}
	aH = cD
	goto L
N:
	bv = 8
	cH = *(*int32)(unsafe.Add(a, uint32(t+bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(cH+bv)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	aG = cI
	br = H
	t = bw
	goto F
P:
	by = bx
	goto Q
R:
	m.StepsLeft = b - 1
	cL = Fn5675(m, Y, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		f = Y
		g = H
		h = t
		i = p
		j = d
		k = 2
		goto a
	}
	aI = cL
	goto S
U:
	bB = bA
	goto V
X:
	bD = aJ & 15
	I = bD
	n = base.B2i32(bD == 6)
	goto Y
Z:
	if n != 0 {
		bE = I
		goto ae
	}
	switch I {
	case 0:
		bH = I
		goto ag
	default:
		aN = I
		aO = u
		goto g
	case 4:
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u+8)))
	ao = cR
	goto aa
ab:
	m.StepsLeft = b - 1
	cT = Fn6422(m, ao, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		f = ao
		g = u
		h = e
		i = n
		j = d
		k = 3
		goto a
	}
	aK = cT
	goto ac
af:
	bF = 8
	cX = *(*int32)(unsafe.Add(a, uint32(u+bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(cX+bF)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	aJ = cY
	u = bG
	bC = n
	goto W
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	bI = c0
	goto ai
aj:
	bJ = base.B2i32(v == 0)
	if v == 0 {
		aN = v
		aO = bJ
		goto g
	}
	aL = bJ
	goto ak
al:
	m.StepsLeft = b - 1
	c3 = Fn5675(m, v, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		f = v
		g = aL
		h = e
		i = n
		j = d
		k = 4
		goto a
	}
	aM = c3
	goto am
an:
	w = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bK = w + 20
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if c7&1 == 0 {
		goto bd
	}
	ap = bK
be:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if c9 != 1 {
		R = ap
		z = w
		r = e
		A = n
		B = d
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	da = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if da != 3538 {
		R = aP
		z = w
		r = e
		A = n
		B = d
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	if q == 0 {
		Q = q
		ag = w
		ah = e
		ai = n
		aj = d
		goto e
	}
	if q&3 != 0 {
		Q = q
		ag = w
		ah = e
		ai = n
		aj = d
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	if db&31 != 12 {
		Q = q
		ag = w
		ah = e
		ai = n
		aj = d
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q+16)))
	bM = bL & -2
	aq = q
	aQ = bM
	J = bL
	K = bM
	goto ao
bd:
	c8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	ap = c8
	goto be
ap:
	ar = aQ
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 18073328 {
		bN = ar
		goto au
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ar+52)))
	if aR != 0 {
		ar = aR
		goto bf
	}
	aS = aR
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4012(m, K, 18073328)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		f = aq
		g = aS
		h = e
		i = J
		j = K
		k = 5
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bO = aq + 20
	aT = J & 1
	if aT != 0 {
		goto bg
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = dh
bh:
	di = *(*int32)(unsafe.Add(a, uint32(bP+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(di+8)))
	if aU != 0 {
		am = aU
		bm = aT
		bn = e
		bo = J
		d = K
		goto A
	}
	aV = aU
	aW = aT
	goto aw
bg:
	bP = bO
	goto bh
ay:
	dl = *(*int32)(unsafe.Add(a, uint32(as+8)))
	aF = dl
	bh = aX
	bi = as
	bj = aY
	bk = aZ
	goto x
aA:
	bS = *(*int32)(unsafe.Add(a, uint32(L+8)))
	dn = base.B2i32(bS != 4)
	if bS != 4 {
		R = dn
		z = at
		r = L
		A = x
		B = y
		goto b
	}
	do = *(*int32)(unsafe.Add(a, _consts[58]))
	Z = do
	goto aB
aC:
	bT = dp
	goto aD
aE:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(c == 6) != 0 {
		goto bi
	}
	a0 = Z
bj:
	dt = m.G1
	if dt == 0 {
		goto bk
	}
bl:
	aa = a0
	goto aF
bi:
	m.StepsLeft = b - 1
	dr = Fn7932(m, 16832032, 3)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = Z
		g = at
		h = L
		i = x
		j = y
		k = 6
		goto a
	}
	a0 = dr
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[58])) = a0
	goto bl
aG:
	if aa&1 != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	dv = Fn7938(m, aa)
	a = m.M
	b = m.StepsLeft
	bU = dv
bn:
	dw = *(*int32)(unsafe.Add(a, _consts[59]))
	ab = dw
	N = bU
	goto aH
bm:
	bU = aa<<8 | 14
	goto bn
aI:
	bV = dx
	goto aJ
aK:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(c == 7) != 0 {
		goto bo
	}
	a1 = ab
bp:
	dB = m.G1
	if dB == 0 {
		goto bq
	}
br:
	O = a1
	goto aL
bo:
	bW = 1
	m.StepsLeft = b - 1
	dz = Fn7932(m, 16912652, bW)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bW {
		f = ab
		g = N
		h = L
		i = x
		j = y
		k = 7
		goto a
	}
	a1 = dz
	goto bp
bq:
	*(*int32)(unsafe.Add(a, _consts[59])) = a1
	goto br
aM:
	dD = base.B2i32(O&1 == 0)
	if O&1 == 0 {
		goto bs
	}
	bX = O<<8 | 14
bt:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = N
	au = o + 16
	av = dD
	goto aN
bs:
	m.StepsLeft = b - 1
	dE = Fn7938(m, O)
	a = m.M
	b = m.StepsLeft
	bX = dE
	goto bt
aO:
	m.StepsLeft = b - 1
	dG = Fn3058(m, 2, au)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		f = au
		g = N
		h = av
		i = x
		j = y
		k = 8
		goto a
	}
	aw = dG
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	goto aR
aS:
	bY = 1
	m.StepsLeft = b - 1
	dK = Fn3058(m, bY, o)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bY {
		f = aw
		g = N
		h = av
		i = x
		j = y
		k = 9
		goto a
	}
	a2 = dK
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4013(m, P, 16891922)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		f = P
		g = ac
		h = ad
		i = ae
		j = af
		k = 10
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	Fn4013(m, Q, 16891922)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		f = Q
		g = ag
		h = ah
		i = ai
		j = aj
		k = 11
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ax = R
	goto a1
a2:
	m.StepsLeft = b - 1
	dV = Fn6419(m, r, ax)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		f = ax
		g = z
		h = r
		i = A
		j = B
		k = 12
		goto a
	}
	ay = dV
	goto a3
a4:
	dY = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if dY != ay {
		goto bu
	}
	bZ = 0
bv:
	az = bZ ^ ay
	goto a5
bu:
	bZ = -1
	goto bv
a6:
	m.StepsLeft = b - 1
	d0 = Fn6427(m, az)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		f = az
		g = z
		h = r
		i = A
		j = B
		k = 13
		goto a
	}
	b0 = d0
	goto a7
a8:
	m.G0 = o + 32
	m.StepsLeft = b
	return aA
}
func Fn6592(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cI, cJ, cK, cL, cM, bd, cN, cO, be, ag, cP, cQ, cR, cS, cT int32
	var cU, cV, F, cW, cX, bf, u, cY, bg, cZ, c0, c1, c2, c3, G, c4 int32
	var c5, c6, c7, ah, ai, bh, bi, c8, c9, da, db, dc, dd, de, e, df int32
	var dg, aj, bj, dh, ak, bk, di, n, al, dj, bl, am, dk, dl, dm, dn int32
	var do, an, dp, dq, dr, v, bm, bn, ds, dt, du, dv, dw, dx, dy, bo int32
	var dz, dA, dB, ao, ap, dC, bp, bq, dD, dE, br, dF, dG, dH, dI, dJ int32
	var dK, dL, aq, dM, dN, dO, bs, dP, H, dQ, w, dR, dS, bt, dT, ar int32
	var dU, as, dV, dW, dX, dY, dZ, at, d0, d1, d2, x, bu, bv, d3, d4 int32
	var d5, d6, d7, d8, d9, bw, ea, eb, ec, au, av, ed, bx, by, ee, ef int32
	var bz, eg, eh, ei, ej, ek, el, em, aw, en, eo, ep, bA, eq, I, er int32
	var y, es, et, eu, ax, ev, ay, ew, ex, ey, ez, eA, az, eB, eC, eD int32
	var z, bB, bC, eE, eF, eG, eH, eI, eJ, eK, bD, eL, eM, eN, aA, aB int32
	var eO, bE, bF, eP, eQ, bG, eR, eS, eT, eU, eV, eW, eX, aC, eY, eZ int32
	var e0, bH, e1, J, e2, K, e3, e4, e5, e6, aD, e7, e8, e9, fa, fb int32
	var aE, fc, fd, fe, h, bI, bJ, ff, fg, fh, fi, fj, fk, fl, aF, fm int32
	var fn, bK, aG, L, fo, fp, N, fq, bL, fr, fs, aH, ft, fu, O, fv int32
	var bM, fw, fx, aI, fy, bN, bO, bP, bQ, fz, fA, fB, fC, fD, fE, aJ int32
	var fF, fG, fH, fI, fJ, i, j, k, fK, fL, fM, fN, fO, fP, P, fQ int32
	var fR, fS, fT, fU, fV, Q, fW, R, fX, A, fY, fZ, f0, f1, f2, S int32
	var f3, f4, f5, f6, T, bR, bS, bT, f7, f8, f9, ga, gb, gc, gd, bU int32
	var ge, gf, aK, bV, bW, bX, bY, bZ, gg, U, gh, b0, V, b1, W, gi int32
	var b2, gj, b3, b4, b5, b6, b7, gk, aL, aM, gl, b8, gm, gn, gp, gq int32
	var gr, gs, gt, gu, X, gv, gw, gx, b9, gy, ca, gz, o, gA, gB, gC int32
	var gD, gE, p, gF, gG, gH, gI, gJ, cb, cc, cd, ce, cf, gK, gL, gM int32
	var gN, gO, gP, gQ, Y, gR, gS, f, aN, cg, aO, ch, gT, Z, gU, aa int32
	var gV, gW, ci, gX, gY, gZ, g0, cj, g1, ck, g2, B, cl, cm, g3, C int32
	var ab, c, d, aP, g4, cn, g5, g6, g7, co, g8, cp, ac, ad, g9, aQ int32
	var ha, hb, hc, hd, he, q, hf, hg, hh, hi, hj, hk, aR, aS, aT, aU int32
	var cq, cr, hl, hm, hn, ho, hp, hq, hr, cs, hs, ht, aV, ct, aW, aX int32
	var hu, cu, hv, hw, hx, hy, hz, hA, hB, hC, hD, r, hE, hF, hG, cv int32
	var hH, hI, hJ, hK, s, hL, hM, aY, hN, cw, hO, cx, aZ, a0, a1, l int32
	var hP, hQ, hR, D, hS, cy, cz, a2, hT, cA, cB, a3, a4, a5, hU, hV int32
	var hW, hX, hY, hZ, t, h0, h1, h2, h3, h4, h5, h6, ae, h7, h8, a6 int32
	var h9, cC, ia, a7, a8, ib, ic, id, ie, ig, ih, cD, ii, ij, ik int32
	var il, af, im, a9, cE, ba, cF, cG, bb, cH, bc float64
	var E int64
	_, _, _ = e4, hv, hJ
	g = 0
	cI = m.G1
	if cI == 2 {
		goto s
	}
	be = l0
	ag = g
t:
	cP = m.G1
	if cP == 2 {
		goto u
	}
	F = g
v:
	cW = m.G1
	if cW == 0 {
		goto w
	}
	u = be
x:
	cY = m.G1
	bg = 0
	if base.B2i32(cY == bg)|base.B2i32(F == bg) != 0 {
		goto y
	}
z:
	fU = m.G1
	if fU == 0 {
		goto A
	}
	Q = ag
B:
	fW = m.G1
	if fW == 0 {
		goto C
	}
	R = Q
D:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(F == 1) != 0 {
		goto E
	}
F:
	ca = R
G:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(F == 2) != 0 {
		goto H
	}
I:
	h4 = m.G1
	if h4 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bd)))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	be = cN
	ag = cO
	goto t
b:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = a8
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = u
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = a7
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 8
	m.StepsLeft = b
	return 0
u:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	F = cV
	goto v
w:
	cX = m.G0
	bf = cX - 16
	m.G0 = bf
	u = bf
	goto x
y:
	cZ = m.G1
	if cZ == 2 {
		goto K
	}
	ah = g
	ai = g
	bh = g
	bi = g
L:
	c8 = m.G1
	if c8 == 2 {
		goto M
	}
	e = g
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	n = bh
	al = bi
P:
	dj = m.G1
	bl = 0
	if base.B2i32(dj == bl)|base.B2i32(e == bl) != 0 {
		goto Q
	}
	H = ah
R:
	dQ = m.G1
	if dQ != 0 {
		goto S
	}
	w = n + 12
T:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
	ar = H
V:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 2) != 0 {
		goto W
	}
	I = ar
X:
	er = m.G1
	if er != 0 {
		goto Y
	}
	y = n + 12
Z:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 3) != 0 {
		goto aa
	}
	ax = I
ab:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 4) != 0 {
		goto ac
	}
	J = ax
ad:
	e2 = m.G1
	if e2 != 0 {
		goto ae
	}
	K = n + 12
af:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
ah:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
aj:
	fJ = m.G1
	if fJ == 0 {
		goto ak
	}
d:
	fT = m.G1
	if fT == 1 {
		a7 = ag
		a8 = 0
		goto b
	}
	goto z
K:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(G)))
	c5 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = c7
	ai = c4
	bh = c5
	bi = c6
	goto L
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = k
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = al
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 16
	goto d
M:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	e = de
	goto N
O:
	dg = m.G0
	aj = 16
	bj = dg - aj
	m.G0 = bj
	dh = m.G0
	ak = dh - aj
	m.G0 = ak
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bk
	di = *(*int32)(unsafe.Add(a, uint32(bk+76)))
	m.G0 = ak + aj
	n = bj
	al = di
	goto P
Q:
	am = 0
	dk = m.G1
	if dk == 2 {
		goto al
	}
	v = 16794987
	bm = am
	bn = am
am:
	ds = m.G1
	if ds == 2 {
		goto an
	}
	bo = am
ao:
	dz = m.G1
	if dz == 0 {
		goto ap
	}
	ao = bm
	ap = bn
aq:
	dC = m.G1
	bp = 0
	if base.B2i32(dC == bp)|base.B2i32(bo == bp) != 0 {
		goto ar
	}
	br = v
as:
	dF = m.G1
	if dF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dP = m.G1
	if dP == 1 {
		i = ah
		j = ai
		k = 0
		goto a
	}
	H = bs
	goto R
al:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	dq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(an)+8))
	v = dp
	bm = dr
	bn = dq
	goto am
au:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bq
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = v
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	bs = 0
	goto e
an:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bo = dy
	goto ao
ap:
	m.StepsLeft = b - 1
	dA = Fn9833(m, v)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, _consts[44]))
	ao = dA
	ap = dB
	goto aq
ar:
	bq = 0
	m.StepsLeft = b - 1
	dD = Fn7931(m, v, ao, ap, bq)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto au
	}
	br = dD
	goto as
at:
	bs = br
	goto e
S:
	w = ai
	goto T
U:
	m.StepsLeft = b - 1
	dS = Fn4141(m, 2221, H, w)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dT = m.G1
	if dT == bt {
		i = H
		j = w
		k = bt
		goto a
	}
	ar = dS
	goto V
W:
	as = 0
	dV = m.G1
	if dV == 2 {
		goto av
	}
	x = 16846831
	bu = as
	bv = as
aw:
	d3 = m.G1
	if d3 == 2 {
		goto ax
	}
	bw = as
ay:
	ea = m.G1
	if ea == 0 {
		goto az
	}
	au = bu
	av = bv
aA:
	ed = m.G1
	bx = 0
	if base.B2i32(ed == bx)|base.B2i32(bw == bx) != 0 {
		goto aB
	}
	bz = x
aC:
	eg = m.G1
	if eg == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eq = m.G1
	if eq == 1 {
		i = ar
		j = w
		k = 2
		goto a
	}
	I = bA
	goto X
av:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(at)))
	d1 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	x = d0
	bu = d2
	bv = d1
	goto aw
aE:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = by
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = x
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = au
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	bA = 0
	goto f
ax:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bw = d9
	goto ay
az:
	m.StepsLeft = b - 1
	eb = Fn9833(m, x)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, _consts[44]))
	au = eb
	av = ec
	goto aA
aB:
	by = 0
	m.StepsLeft = b - 1
	ee = Fn7931(m, x, au, av, by)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto aE
	}
	bz = ee
	goto aC
aD:
	bA = bz
	goto f
Y:
	y = w
	goto Z
aa:
	m.StepsLeft = b - 1
	et = Fn4141(m, 2221, I, y)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = I
		j = y
		k = 3
		goto a
	}
	ax = et
	goto ab
ac:
	ay = 0
	ew = m.G1
	if ew == 2 {
		goto aF
	}
	z = 16787328
	bB = ay
	bC = ay
aG:
	eE = m.G1
	if eE == 2 {
		goto aH
	}
	bD = ay
aI:
	eL = m.G1
	if eL == 0 {
		goto aJ
	}
	aA = bB
	aB = bC
aK:
	eO = m.G1
	bE = 0
	if base.B2i32(eO == bE)|base.B2i32(bD == bE) != 0 {
		goto aL
	}
	bG = z
aM:
	eR = m.G1
	if eR == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e1 = m.G1
	if e1 == 1 {
		i = ax
		j = y
		k = 4
		goto a
	}
	J = bH
	goto ad
aF:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(az)))
	eC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	z = eB
	bB = eD
	bC = eC
	goto aG
aO:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bF
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = z
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aA
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	bH = 0
	goto g
aH:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bD = eK
	goto aI
aJ:
	m.StepsLeft = b - 1
	eM = Fn9833(m, z)
	a = m.M
	b = m.StepsLeft
	eN = *(*int32)(unsafe.Add(a, _consts[44]))
	aA = eM
	aB = eN
	goto aK
aL:
	bF = 0
	m.StepsLeft = b - 1
	eP = Fn7931(m, z, aA, aB, bF)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto aO
	}
	bG = eP
	goto aM
aN:
	bH = bG
	goto g
ae:
	K = y
	goto af
ag:
	m.StepsLeft = b - 1
	e4 = Fn4141(m, 2221, J, K)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		i = J
		j = K
		k = 5
		goto a
	}
	goto ah
ai:
	aD = 0
	e7 = m.G1
	if e7 == 2 {
		goto aP
	}
	h = al
	bI = aD
	bJ = aD
aQ:
	ff = m.G1
	if ff == 2 {
		goto aR
	}
	aF = aD
aS:
	fm = m.G1
	if fm == 0 {
		goto aT
	}
	aG = bI
	L = bJ
aU:
	fo = m.G1
	if fo == 0 {
		goto aV
	}
	N = aG
aW:
	fq = m.G1
	bL = 0
	if base.B2i32(fq == bL)|base.B2i32(aF == bL) != 0 {
		goto aX
	}
	aH = N
aY:
	ft = m.G1
	if ft == 0 {
		goto aZ
	}
	O = h
a0:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aF == 1) != 0 {
		goto a1
	}
a2:
	fx = m.G1
	if fx == 0 {
		goto a3
	}
	aI = O
h:
	fy = m.G1
	if fy == 0 {
		goto a4
	}
i:
	fI = m.G1
	if fI == 1 {
		i = J
		j = K
		k = 6
		goto a
	}
	goto aj
aP:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 12
	fb = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(aE)))
	fd = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	h = fc
	bI = fe
	bJ = fd
	goto aQ
j:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = bQ
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bO
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = L
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	goto i
aR:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aF = fl
	goto aS
aT:
	fn = m.G0
	bK = fn - 16
	m.G0 = bK
	aG = base.B2i32(h == 2)
	L = bK
	goto aU
aV:
	if aG != 0 {
		aI = h
		goto h
	}
	fp = *(*int32)(unsafe.Add(a, _consts[60]))
	N = fp
	goto aW
aX:
	m.StepsLeft = b - 1
	fr = Fn6068(m, h, N)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		bO = h
		bP = N
		bQ = 0
		goto j
	}
	aH = fr
	goto aY
aZ:
	if aH != 0 {
		aI = h
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, _consts[29]))
	O = fu
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn3986(m, O, 16985760, 0)
	a = m.M
	b = m.StepsLeft
	bM = 1
	fw = m.G1
	if fw == bM {
		bO = O
		bP = aH
		bQ = bM
		goto j
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN+76))) = aI
	m.G0 = L + 16
	goto i
ak:
	m.G0 = n + 16
	goto d
A:
	fV = *(*int32)(unsafe.Add(a, _consts[27]))
	Q = fV
	goto B
C:
	if Q != 0 {
		ca = Q
		goto G
	}
	R = u + 12
	goto D
E:
	A = 0
	fY = m.G1
	if fY == 2 {
		goto a5
	}
	T = R
	bR = A
	bS = A
	bT = A
a6:
	f7 = m.G1
	if f7 == 2 {
		goto a7
	}
	bU = A
a8:
	ge = m.G1
	if ge == 0 {
		goto a9
	}
	b0 = A
	V = bR
	b1 = bS
	W = bT
ba:
	gi = m.G1
	if gi == 0 {
		goto bb
	}
	aM = b1
bc:
	gl = m.G1
	b8 = 0
	if base.B2i32(gl == b8)|base.B2i32(bU == b8) != 0 {
		goto bd
	}
k:
	gn = m.G1
	if gn == 0 {
		goto be
	}
l:
	b9 = 1
	gy = m.G1
	if gy == b9 {
		a7 = R
		a8 = b9
		goto b
	}
	goto F
a5:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 16
	f2 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(S)))
	f4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = f3
	bR = f6
	bS = f4
	bT = f5
	goto a6
bf:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	goto l
a7:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bU = gd
	goto a8
a9:
	gf = m.G0
	aK = gf - 16
	m.G0 = aK
	bV = *(*int32)(unsafe.Add(a, _consts[28]))
	bW = *(*int32)(unsafe.Add(a, _consts[27]))
	if bW != 0 {
		U = bW
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bX
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	if bZ == bY {
		U = bY
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	U = gg
m:
	gh = *(*int32)(unsafe.Add(a, uint32(bV+44)))
	b0 = base.B2i32(U != gh)
	V = aK
	b1 = U
	W = bV
	goto ba
bb:
	if b0 == 0 {
		goto bg
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if b4 != 0 {
		aL = b4
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = b5
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	if b7 == b6 {
		aL = b6
		goto n
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	aL = gk
n:
	aM = aL
	goto bc
bg:
	b2 = W + 48
	gj = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = gj + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	goto k
bd:
	m.StepsLeft = b - 1
	Fn9079(m, aM, W, T)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bf
	}
	goto k
be:
	m.G0 = V + 16
	goto l
H:
	o = 0
	gA = m.G1
	if gA == 2 {
		goto bh
	}
	cb = o
	cc = o
	cd = o
	ce = o
	cf = o
	af = float64(0)
bi:
	gK = m.G1
	if gK == 2 {
		goto bj
	}
	Y = o
bk:
	gR = m.G1
	if gR == 0 {
		goto bl
	}
	C = cb
	ab = cc
	c = cd
	d = ce
	aP = cf
bm:
	g4 = m.G1
	cn = 0
	if base.B2i32(g4 == cn)|base.B2i32(Y == cn) != 0 {
		goto bn
	}
bo:
	g6 = m.G1
	if g6 == 0 {
		goto bp
	}
	ac = C
	ad = ab
bq:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(Y == 1) != 0 {
		goto br
	}
bs:
	hI = m.G1
	if hI == 0 {
		goto bt
	}
	a9 = af
bu:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(Y == 2) != 0 {
		goto bv
	}
bw:
	hM = m.G1
	if hM == 0 {
		goto bx
	}
o:
	h3 = m.G1
	if h3 == 1 {
		a7 = ca
		a8 = 2
		goto b
	}
	goto I
bh:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 28
	gE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(p)))
	gG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	il = *(*float64)(unsafe.Add(a, uint32(p)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(p)+24))
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cb = gF
	cc = gJ
	cd = gG
	ce = gH
	cf = gI
	af = il
	goto bi
c:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = a5
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aP
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 28
	goto o
bj:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	Y = gQ
	goto bk
bl:
	gS = m.G0
	f = gS + -64
	m.G0 = f
	aN = 0
	cg = *(*int32)(unsafe.Add(a, _consts[27]))
	if cg == aN {
		goto by
	}
	Z = cg
bz:
	if Z != 0 {
		goto bA
	}
bB:
	aa = Z
p:
	gV = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if gV == 1 {
		goto bC
	}
bD:
	if aa == 0 {
		goto bE
	}
	cj = aa + 328
bF:
	g1 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = g1
bG:
	B = ck
bH:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2539
	cm = B + 16
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	C = cm
	ab = g3
	c = f
	d = B
	aP = cl
	goto bm
bI:
	g2 = *(*int32)(unsafe.Add(a, uint32(Z+328)))
	B = g2
	goto bH
by:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	if aO == 0 {
		aa = aN
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	if ch == 0 {
		aa = aN
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	Z = gT
	goto bz
bA:
	gU = *(*int32)(unsafe.Add(a, _consts[34]))
	if gU == 0 {
		goto bI
	}
	goto bB
bC:
	gW = *(*int32)(unsafe.Add(a, _consts[28]))
	ci = gW + 616
	gX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if gX != 0 {
		cj = ci
		goto bF
	}
	goto bD
bE:
	gY = *(*int32)(unsafe.Add(a, _consts[28]))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+32)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+328)))
	ck = g0
	goto bG
bn:
	m.StepsLeft = b - 1
	Fn4490(m, d)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		a3 = C
		a4 = ab
		bc = af
		a5 = 0
		goto c
	}
	goto bo
bp:
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	co = 32
	g8 = g7 | co
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(g8)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(ab&co == 0))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = E
	cp = c + 4
	ac = cp
	ad = cp
	goto bq
br:
	aQ = 0
	ha = m.G1
	if ha == 2 {
		goto bJ
	}
	aR = 2523
	aS = ac
	aT = 2524
	aU = ad
	cq = aQ
	cr = aQ
bK:
	hl = m.G1
	if hl == 2 {
		goto bL
	}
	cs = aQ
bM:
	hs = m.G1
	if hs == 0 {
		goto bN
	}
	aW = cq
	aX = cr
bO:
	hu = m.G1
	cu = 0
	if base.B2i32(hu == cu)|base.B2i32(cs == cu) != 0 {
		goto bP
	}
bQ:
	hx = m.G1
	if hx == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cv = 1
	hH = m.G1
	if hH == cv {
		a3 = ac
		a4 = ad
		bc = af
		a5 = cv
		goto c
	}
	goto bs
bJ:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 24
	he = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(q)))
	hg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hk = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aR = hf
	aS = hg
	aT = hh
	aU = hi
	cq = hk
	cr = hj
	goto bK
bS:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = 0
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aW
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 24
	goto q
bL:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cs = hr
	goto bM
bN:
	ht = m.G0
	aV = ht - 16
	m.G0 = aV
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = ct
	aW = ct
	aX = aV
	goto bO
bP:
	m.StepsLeft = b - 1
	hv = Fn4142(m, aW, aR, aS, aT, aU)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto bS
	}
	goto bQ
bR:
	m.G0 = aX + 16
	goto q
bt:
	hJ = 18689928
	im = *(*float64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	a9 = im
	goto bu
bv:
	s = 1
	m.StepsLeft = b - 1
	Fn4570(m, d, s, s, s, s, s)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == s {
		a3 = ac
		a4 = ad
		bc = a9
		a5 = 2
		goto c
	}
	goto bw
bx:
	aY = d + 548
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	*(*float64)(unsafe.Add(a, _consts[61])) = a9
	hN = *(*int32)(unsafe.Add(a, uint32(d+464)))
	*(*int32)(unsafe.Add(a, uint32(d+544))) = hN
	m.StepsLeft = b - 1
	Fn4552(m, d)
	a = m.M
	b = m.StepsLeft
	cE = *(*float64)(unsafe.Add(a, _consts[49]))
	ba = *(*float64)(unsafe.Add(a, _consts[50]))
	cw = *(*int32)(unsafe.Add(a, _consts[51]))
	hO = *(*int32)(unsafe.Add(a, _consts[48]))
	if d == hO {
		goto bT
	}
	cx = 18689884
bU:
	aZ = aP
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = d + aZ
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(a0+24))))
	l = *(*int32)(unsafe.Add(a, uint32(a0+108)))
	if base.F64_eq(cE, float64(0)) != 0 {
		D = base.I32_trunc_sat_f64_u(base.F64_mul(ba, base.F64_convert_i32_u(l)))
		goto r
	}
	if l == 0 {
		goto bW
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a0+56)))
	cF = base.F64_convert_i32_u(l)
	cG = base.F64_div(base.F64_convert_i32_u(l-hR), base.F64_mul(base.F64_sub(float64(1), cE), cF))
	if base.F64_lt(ba, cG) != 0 {
		goto bX
	}
	bb = cG
bY:
	if base.F64_lt(bb, float64(1)) != 0 {
		goto bZ
	}
	cH = bb
b0:
	D = base.I32_trunc_sat_f64_u(base.F64_mul(cH, cF))
r:
	if cw != 0 {
		goto b1
	}
	a2 = D
b2:
	hT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if l == a2 {
		goto b3
	}
	cA = a2 - l
b4:
	*(*int32)(unsafe.Add(a, uint32(aY))) = hT + a1*cA
	cB = aZ + 88
	if cB != 440 {
		aZ = cB
		goto bV
	}
	m.G0 = c - -64
	goto o
bT:
	cx = 18689880
	goto bU
bW:
	hP = *(*int32)(unsafe.Add(a, uint32(cx)))
	hQ = base.I32_div_u_s(hP, a1)
	D = hQ
	goto r
bX:
	bb = ba
	goto bY
bZ:
	cH = float64(1.1)
	goto b0
b1:
	hS = base.I32_div_u_s(cw, a1)
	cy = hS + l
	if uint32(D) < uint32(cy) {
		goto b5
	}
	cz = cy
b6:
	a2 = cz
	goto b2
b5:
	cz = D
	goto b6
b3:
	cA = 1
	goto b4
J:
	h5 = 1
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(h5)
	h6 = *(*int32)(unsafe.Add(a, _consts[27]))
	if h6 == 0 {
		goto b7
	}
b8:
	m.G0 = u + 16
	m.StepsLeft = b
	return 6
b7:
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	h7 = *(*int32)(unsafe.Add(a, uint32(ae+184)))
	h8 = *(*int32)(unsafe.Add(a, uint32(ae+44)))
	if h7 == h8 {
	}
	a6 = ae + 48
	h9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	cC = h9 - 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cC
	*(*int32)(unsafe.Add(a, uint32(u+12))) = cC
	ia = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ia == 0 {
		goto b9
	}
ca:
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(ae+44))) = 0
	goto ca
}
func Fn6677(m *base.Module, l0 int32, l1 int32) {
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
	dO = Fn6653(m, c, 3709, bq, bq)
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
	dU = Fn7457(m, V, c, 0)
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
	dY = Fn7460(m, V, c, 0)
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
	Fn6677(m, aA, o)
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
	Fn6677(m, ac, o)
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
	eh = *(*int32)(unsafe.Add(a, _consts[63]))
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
		ad = 18723716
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
	ch = 18725212
bD:
	ad = ch
	goto d
bB:
	ad = 18723712
	goto d
bA:
	ad = 18723708
	goto d
bC:
	ch = 18723644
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
	er = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	es = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	bw = eq
	cl = et
	cm = er
	cn = es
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
	eD = Fn6049(m, bw)
	a = m.M
	b = m.StepsLeft
	aQ = eD
	aR = 2
	bz = by
	aS = by + 15
	goto bK
bL:
	m.StepsLeft = b - 1
	eF = Fn8423(m, aQ, aS, 4637)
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
	eK = Fn7553(m, aT)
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
	Fn3986(m, ae, 16798417, ab)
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
	Fn6677(m, aX, q)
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
	Fn6677(m, aY, q)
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
	Fn6677(m, aZ, q)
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
	Fn6677(m, af, q)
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
	fm = *(*int32)(unsafe.Add(a, _consts[63]))
	a0 = fm
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3986(m, a0, 16922538, 0)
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
	fr = *(*int32)(unsafe.Add(a, _consts[63]))
	a1 = fr
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3986(m, a1, 16922499, 0)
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
	fw = *(*int32)(unsafe.Add(a, _consts[63]))
	a2 = fw
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3986(m, a2, 16898563, 0)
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
	fT = Fn3262(m, a5)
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
	ga = Fn5894(m, Y)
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
	gw = *(*int32)(unsafe.Add(a, _consts[26]))
	a9 = gw
	ba = cX ^ ah - cX
	goto cg
ch:
	bJ = 1
	m.StepsLeft = b - 1
	gy = Fn3245(m, a9, bJ, bJ)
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
	g5 = Fn7885(m, S, bd, c7)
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
	Fn7886(m, S, bP)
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
	Fn6677(m, ai, F)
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
	ht = Fn4726(m, aj, 3721, bg)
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
	Fn6677(m, bm, ak)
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
	as = 3722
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
	hX = Fn3393(m, dm)
	a = m.M
	b = m.StepsLeft
	if hX == 0 {
		goto p
	}
b:
	goto cL
cS:
	hV = *(*int32)(unsafe.Add(a, _consts[27]))
	if hV != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	hW = Fn6631(m)
	a = m.M
	b = m.StepsLeft
	if hW != 0 {
		goto b
	}
	goto p
cM:
	dj = 1
	m.StepsLeft = b - 1
	Fn8486(m, G, as, bo, dj)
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
	Fn8486(m, G, 4665, b0, b1)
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
func Fn7556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, db, dc, dd, de, df, d, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, b, Q, w, a0, V, R, r, al, am int32
	var W, X, Y, i, s, n, j, dw, dx, dy, dz, dA, dB, dC, t, dD int32
	var dE, Z, bM, dF, bN, aa, dG, dH, dI, dJ, dK, ab, dL, dM, dN, dO int32
	var dP, h, bO, bP, a1, a2, dQ, dR, dS, dT, dU, dV, dW, an, dX, bQ int32
	var ao, ap, dY, bR, dZ, bS, d0, d1, u, d2, aq, a3, ar, as, d3, bT int32
	var bU, at, au, d4, bV, d5, d6, bW, d7, bX, a4, d8, d9, bY, ea, bZ int32
	var b0, a5, a6, eb, ec, ed, ee, b1, x, ef, b2, a7, a8, a9, ba, bb int32
	var eg, eh, ei, ej, ek, el, ac, em, en, eo, ep, eq, er, b3, es, et int32
	var b4, av, aw, ax, eu, b5, b6, ay, az, ev, b7, ew, ex, ey, b8, aA int32
	var ez, b9, ca, eA, eB, bc, eC, eD, cb, cc, y, f, cd, eE, bd, be int32
	var eF, ce, bf, cf, eG, bg, cg, eH, eI, ch, eJ, bh, aB, S, o, v int32
	var p, bi, eK, ci, bj, aC, k, eL, cj, bk, ck, cl, l, T, aD, eM int32
	var aE, cm, bl, bm, cn, eN, bn, co, eO, eP, bo, cp, bp, bq, aF, ad int32
	var eQ, aG, eR, eS, eT, eU, eV, aH, eW, eX, eY, eZ, z, cq, cr, cs int32
	var e0, e1, e2, e3, e4, e5, e6, aI, e7, e8, ct, e9, br, q, fa, cu int32
	var aJ, fb, cv, bs, fc, cw, fd, fe, aK, ff, fg, cx, fh, bt, fi, cy int32
	var cz, fj, fk, fl, bu, bv, bw, fm, fn, fo, fp, fq, fr, aL, fs, ft int32
	var fu, cA, fv, ae, fw, aM, fx, bx, cB, cC, fy, by, cD, cE, fz, fA int32
	var cF, aN, fB, af, cG, cH, cI, cJ, fC, cK, fD, cL, fE, ag, bz, ah int32
	var ai, aj, ak, fF, cM, cN, aO, aP, fG, cO, fH, fI, fJ, cP, aQ, fK int32
	var cQ, cR, fL, fM, bA, cS, fN, cT, cU, cV, bB, fO, aR, aS, fP, fQ int32
	var fR, bC, fS, aT, aU, aV, aW, aX, aY, aZ, fT, fU, fV, cW, U, bD int32
	var bE, bF, bG, bH, bI, bJ, fW, cX, cY, bK, cZ, c0, fX, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, fY, fZ, bL, f0, f1, f2, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, f3, f4, f5, f6, f7 int32
	var f8, e, f9, ga, gb int32
	var da int64
	g = 0
	db = m.G1
	if db == 2 {
		goto s
	}
	b = l0
	Q = l1
	w = l2
	a0 = l3
	V = g
	R = g
	r = g
	al = g
	am = g
	W = g
	X = g
	Y = g
	i = g
	s = g
	n = g
	j = g
t:
	dw = m.G1
	if dw == 2 {
		goto u
	}
	t = g
v:
	dD = m.G1
	dE = m.G1
	if dE != 0 {
		goto w
	}
	Z = base.B2i32(a0 == 0)
x:
	if Z != 0 {
		goto y
	}
	bM = 1
z:
	if bM != 0 {
		goto A
	}
B:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(t == 1) != 0 {
		goto C
	}
h:
	et = m.G1
	if et == 0 {
		goto D
	}
	av = Z
	aw = al
	ax = am
E:
	eu = m.G1
	if eu == 0 {
		goto F
	}
	ay = av
	az = ax
G:
	ev = m.G1
	if az != 0 {
		goto H
	}
	b7 = 1
I:
	if b7 != 0 {
		goto J
	}
	aA = ay
K:
	ez = m.G1
	if ez == 0 {
		goto L
	}
	cb = aA
	cc = aw
M:
	y = cb
	f = cc
	cd = az
N:
	eE = m.G1
	if eE == 0 {
		goto O
	}
	aB = y
	S = V
	o = cd
	v = W
	p = X
	bi = Y
P:
	eK = m.G1
	if eK == 0 {
		goto Q
	}
	bj = aB
	aC = R
	k = bi
R:
	eL = m.G1
	if eL == 0 {
		goto S
	}
	l = bj
	T = S
	aD = aC
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	bp = T
	bq = aD
	aF = r
	ad = s
V:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(t == 3) != 0 {
		goto W
	}
	ae = i
X:
	fw = m.G1
	if fw == 0 {
		goto Y
	}
	af = bp
	cG = bq
	cH = aF
	cI = ae
	cJ = ad
Z:
	fC = m.G1
	if fC == 0 {
		goto aa
	}
	ag = cG
	bz = cH
	ah = cI
	ai = cJ
	aj = n
	ak = j
ab:
	fF = m.G1
	if fF == 0 {
		goto ac
	}
	aO = af
	aP = bz
ad:
	fG = m.G1
	if aP != 0 {
		goto ae
	}
	cO = 1
af:
	if cO != 0 {
		goto ag
	}
	aQ = aO
ah:
	fK = m.G1
	if fK == 0 {
		goto ai
	}
	cT = aQ
	cU = aP
aj:
	cV = cT
	bB = cU
ak:
	fO = m.G1
	if fO == 0 {
		goto al
	}
	aR = cV
	aS = bB
am:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(t == 5) != 0 {
		goto an
	}
	bC = aR
ao:
	fS = m.G1
	if fS == 0 {
		goto ap
	}
aq:
	aT = bC
	aU = ag
	aV = aS
	aW = ah
	aX = ai
	aY = aj
	aZ = ak
i:
	fT = m.G1
	if fT == 0 {
		goto ar
	}
	cW = l
as:
	U = cW
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
j:
	fW = m.G1
	if fW == 0 {
		goto at
	}
	c1 = U
	c2 = bD
	c3 = bE
	c4 = bF
	c5 = k
	c6 = bG
	c7 = bH
	c8 = bI
	c9 = bJ
au:
	fY = m.G1
	if fY == 0 {
		goto av
	}
	bL = b
aw:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(t == 6) != 0 {
		goto ax
	}
ay:
	f2 = m.G1
	if f2 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + -64
	df = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	do = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+56))
	du = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = dg
	Q = dv
	w = dh
	a0 = di
	V = dj
	R = dk
	r = dl
	al = dm
	am = dn
	W = do
	X = dp
	Y = dq
	i = dr
	s = ds
	n = dt
	j = du
	goto t
a:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = P
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = O
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - -64
	m.StepsLeft = c
	return 0
u:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	t = dC
	goto v
w:
	Z = a0
	goto x
y:
	bM = dD
	goto z
A:
	dF = m.G1
	bN = 0
	if base.B2i32(dF == bN)|base.B2i32(t == bN) != 0 {
		goto aA
	}
aB:
	eq = m.G1
	if eq == 0 {
		goto h
	}
	goto B
aA:
	aa = 0
	dG = m.G1
	if dG == 2 {
		goto aC
	}
	h = b
	bO = aa
	bP = aa
	a1 = aa
	a2 = aa
aD:
	dQ = m.G1
	if dQ == 2 {
		goto aE
	}
	an = aa
aF:
	dX = m.G1
	if dX == 0 {
		goto aG
	}
	ao = bO
	ap = bP
aH:
	dY = m.G1
	if ap != 0 {
		goto aI
	}
	bR = 1
aJ:
	if bR == 0 {
		x = ao
		goto b
	}
	dZ = m.G1
	bS = 0
	if base.B2i32(dZ == bS)|base.B2i32(an == bS) != 0 {
		goto aK
	}
aL:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	aq = ao
	a3 = ap
	ar = a1
	as = a2
aN:
	d3 = m.G1
	if d3 == 0 {
		goto aO
	}
	at = aq
	au = a3
aP:
	d4 = m.G1
	if au != 0 {
		goto aQ
	}
	bV = 1
aR:
	if bV != 0 {
		goto aS
	}
	a4 = at
aT:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
	bZ = a4
	b0 = au
aV:
	a5 = bZ
	a6 = b0
aW:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(an == 2) != 0 {
		goto aX
	}
aY:
	ed = m.G1
	if ed == 0 {
		goto aZ
	}
	b1 = a5
a0:
	x = b1
b:
	ef = m.G1
	b2 = 3145728
	if base.B2i32(ef == 0)&base.B2i32(x&b2 == b2) != 0 {
		goto a1
	}
k:
	ep = m.G1
	if ep == 1 {
		A = b
		B = Z
		C = V
		D = R
		E = r
		F = al
		G = am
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
	goto aB
aC:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(ab)))
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h = dL
	bO = dP
	bP = dM
	a1 = dO
	a2 = dN
	goto aD
d:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bb
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = a9
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	goto k
aE:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	an = dW
	goto aF
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = bQ
	ap = base.B2i32(bQ&1074288640 == 0)
	goto aH
aI:
	bR = dY
	goto aJ
aK:
	m.StepsLeft = c - 1
	Fn7524(m, h)
	a = m.M
	c = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a7 = ao
		a8 = ap
		a9 = a1
		ba = a2
		bb = 0
		goto d
	}
	goto aL
aM:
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
	d2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aq = u
	a3 = 1
	ar = base.B2i32(uint32(u&532676608) < 12582912)
	as = d2
	goto aN
aO:
	if ar != 0 {
		a5 = aq
		a6 = a3
		goto aW
	}
	bT = 127
	bU = int32(uint32(aq)>>22) & bT
	at = bU
	au = base.B2i32(bU != bT)
	goto aP
aQ:
	bV = d4
	goto aR
aS:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(an == 1) != 0 {
		goto a2
	}
	bX = at
a3:
	a4 = bX
	goto aT
a2:
	m.StepsLeft = c - 1
	d6 = Fn3561(m, h)
	a = m.M
	c = m.StepsLeft
	bW = 1
	d7 = m.G1
	if d7 == bW {
		a7 = at
		a8 = au
		a9 = ar
		ba = as
		bb = bW
		goto d
	}
	bX = d6
	goto a3
aU:
	m.StepsLeft = c - 1
	d9 = Fn3568(m, a4)
	a = m.M
	c = m.StepsLeft
	bY = d9 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = bY
	b0 = ea
	goto aV
aX:
	m.StepsLeft = c - 1
	Fn7514(m, h, as, 0, a6)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		a7 = a5
		a8 = a6
		a9 = ar
		ba = as
		bb = 2
		goto d
	}
	goto aY
aZ:
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	b1 = ee
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(h))) = x & -3145729
	goto k
C:
	m.StepsLeft = c - 1
	Fn7557(m, b)
	a = m.M
	c = m.StepsLeft
	b3 = 1
	es = m.G1
	if es == b3 {
		A = b
		B = Z
		C = V
		D = R
		E = r
		F = al
		G = am
		H = W
		I = X
		J = Y
		K = i
		L = s
		N = n
		O = j
		P = b3
		goto a
	}
	goto h
D:
	if w != 0 {
		b4 = *(*int32)(unsafe.Add(a, uint32(b)))
		av = b4
		aw = 1
		ax = base.B2i32(uint32(b4&532676608) < 12582912)
		goto E
	}
	m.StepsLeft = c
	return 0
F:
	if ax != 0 {
		y = av
		f = aw
		cd = ax
		goto N
	}
	b5 = 127
	b6 = int32(uint32(av)>>22) & b5
	ay = b6
	az = base.B2i32(b6 != b5)
	goto G
H:
	b7 = ev
	goto I
J:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(t == 2) != 0 {
		goto a4
	}
	b8 = ay
a5:
	aA = b8
	goto K
a4:
	m.StepsLeft = c - 1
	ex = Fn3561(m, b)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		A = b
		B = ay
		C = V
		D = R
		E = r
		F = aw
		G = az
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
	b8 = ex
	goto a5
L:
	b9 = 0
	if aA < b9 {
		bc = b9
		goto l
	}
	ca = aA & 16777215
	eA = *(*int32)(unsafe.Add(a, _consts[64]))
	if eA <= ca {
		bc = 0
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ca<<4)+uint32(_consts[65])))
	bc = eB
l:
	eC = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	eD = *(*int32)(unsafe.Add(a, uint32(b)))
	cb = eD
	cc = eC
	goto M
O:
	bd = b + 16
	be = y & 8192
	if be != 0 {
		goto a6
	}
	ce = bd
a7:
	bf = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if be == 0 {
		goto a8
	}
	if y&1073745920 != 0 {
		bh = bf
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bh = eJ
m:
	aB = base.B2i32(w^2147483647 < bf)
	S = bh
	o = bd
	v = bf
	p = ce
	bi = be
	goto P
a6:
	eF = *(*int32)(unsafe.Add(a, uint32(bd)))
	ce = eF
	goto a7
a8:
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
		goto a9
	}
	cf = 1610612736
ba:
	bg = cf
bb:
	cg = 66584576
	if bg&cg != cg {
		goto bc
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eH+16))))
	ch = eI
bd:
	bh = ch - f - 16
	goto m
c:
	eG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bg = eG
	goto bb
a9:
	cf = 1879048193
	goto ba
bc:
	ch = int32(uint32(bg)>>17)&508 + 12
	goto bd
Q:
	if aB != 0 {
		c1 = aB
		c2 = S
		c3 = R
		c4 = r
		c5 = bi
		c6 = i
		c7 = s
		c8 = n
		c9 = j
		goto au
	}
	ci = w + v
	bj = p
	aC = base.B2i32(ci <= S)
	k = ci
	goto R
S:
	if aC != 0 {
		U = bj
		bD = S
		bE = aC
		bF = r
		bG = i
		bH = s
		bI = n
		bJ = j
		goto j
	}
	if k < 1073741823-f {
		goto be
	}
	ck = k
bf:
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	l = ck
	T = cl
	aD = cl & 8192
	goto T
be:
	cj = S
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bk = f + cj<<1
	if bk < k {
		cj = bk
		goto bg
	}
	ck = bk
	goto bf
U:
	if aD != 0 {
		af = T
		cG = aD
		cH = r
		cI = i
		cJ = s
		goto Z
	}
	aE = l + f
	cm = 0
	bl = b & 3
	bm = base.B2i32(b == cm) | base.B2i32(bl != cm)
	if bm != 0 {
		goto e
	}
	if T&31 != 26 {
		goto e
	}
	if T&118810 == 53274 {
		goto e
	}
	if T&131072 != 0 {
		goto bh
	}
	cn = 1610612736
bi:
	bn = cn
bj:
	co = 66584576
	if bn&co != co {
		goto bk
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(eO+16))))
	bo = eP
bl:
	cp = base.B2i32(aE <= bo-16)
	if aE <= bo-16 {
		aT = cp
		aU = aE
		aV = bm
		aW = i
		aX = bl
		aY = n
		aZ = j
		goto i
	}
	bp = cp
	bq = aE
	aF = bm
	ad = bl
	goto V
e:
	eN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bn = eN
	goto bj
bh:
	cn = 1879048193
	goto bi
bk:
	bo = int32(uint32(bn)>>17)&508 + 12
	goto bl
W:
	aG = 0
	eR = m.G1
	if eR == 2 {
		goto bm
	}
	z = l
	cq = aG
	cr = aG
	cs = aG
bn:
	e0 = m.G1
	if e0 == 2 {
		goto bo
	}
	aI = aG
bp:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	br = cq
	q = cr
	da = 0
br:
	fa = m.G1
	if fa == 0 {
		goto bs
	}
	bs = cs
bt:
	fc = m.G1
	cw = 0
	if base.B2i32(fc == cw)|base.B2i32(aI == cw) != 0 {
		goto bu
	}
bv:
	fe = m.G1
	if fe == 0 {
		goto bw
	}
	aK = bs
bx:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(aI == 1) != 0 {
		goto by
	}
	bt = z
bz:
	fi = m.G1
	if fi == 0 {
		goto bA
	}
	cy = bt
	cz = aK
bB:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aI == 2) != 0 {
		goto bC
	}
bD:
	fl = m.G1
	if fl == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fv = m.G1
	if fv == 1 {
		A = b
		B = l
		C = bp
		D = bq
		E = aF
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
	ae = cA
	goto X
bm:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 16
	eV = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(aH)))
	eX = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	z = eW
	cq = eZ
	cr = eX
	cs = eY
	goto bn
f:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bw
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bu
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = br
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 16
	cA = 0
	goto n
bo:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aI = e6
	goto bp
bq:
	e8 = m.G0
	ct = e8 - 32
	m.G0 = ct
	e9 = *(*int32)(unsafe.Add(a, _consts[43]))
	br = e9
	q = ct
	da = base.I64_extend_i32_u(z)
	goto br
bs:
	cu = base.I32_wrap_i64(da)
	aJ = f + cu
	if uint32(cu) <= uint32(aJ) {
		aK = aJ
		goto bx
	}
	m.StepsLeft = c - 1
	fb = Fn4443(m)
	a = m.M
	c = m.StepsLeft
	if fb != 0 {
		cy = z
		cz = aJ
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(q+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	bs = aJ
	goto bt
bu:
	m.StepsLeft = c - 1
	Fn4444(m, br, 16890827, q)
	a = m.M
	c = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bu = z
		bv = bs
		bw = 0
		goto f
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.StepsLeft = c - 1
	fg = Fn4585(m, aK)
	a = m.M
	c = m.StepsLeft
	cx = 1
	fh = m.G1
	if fh == cx {
		bu = z
		bv = aK
		bw = cx
		goto f
	}
	bt = fg
	goto bz
bA:
	m.G0 = q + 32
	cA = bt
	goto n
bC:
	m.StepsLeft = c - 1
	Fn4445(m)
	a = m.M
	c = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		bu = cy
		bv = cz
		bw = 2
		goto f
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if aM&8192 != 0 {
		goto bF
	}
	bx = o
bG:
	cB = b + 12
	if aF != 0 {
		goto g
	}
	if aM&31 != 26 {
		goto g
	}
	if aM&127002 == 53274 {
		goto g
	}
	if aM&131072 != 0 {
		goto bH
	}
	cC = 1610612736
bI:
	by = cC
bJ:
	cD = *(*int32)(unsafe.Add(a, uint32(cB)))
	cE = 66584576
	if by&cE != cE {
		goto bK
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(fz+16))))
	cF = fA
bL:
	aN = cF - 16
	if aN == 0 {
		goto o
	}
	if aN == 0 {
		goto o
	}
	base.MemoryCopy(m, ae, bx, aN)
o:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = cD
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ae
	if b == 0 {
		goto p
	}
	if ad != 0 {
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fB&-405505 | 8192
p:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	aT = aN
	aU = bx
	aV = cD
	aW = ae
	aX = ad
	aY = cB
	aZ = j
	goto i
bF:
	fx = *(*int32)(unsafe.Add(a, uint32(o)))
	bx = fx
	goto bG
g:
	fy = *(*int32)(unsafe.Add(a, uint32(b+8)))
	by = fy
	goto bJ
bH:
	cC = 1879048193
	goto bI
bK:
	cF = int32(uint32(by)>>17)&508 + 12
	goto bL
aa:
	cK = b + 20
	fD = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = b + 16
	fE = *(*int32)(unsafe.Add(a, uint32(cL)))
	ag = fE
	bz = 1
	ah = fD
	ai = cK
	aj = cL
	ak = base.B2i32(uint32(af&532676608) < 12582912)
	goto ab
ac:
	if ak != 0 {
		cV = af
		bB = bz
		goto ak
	}
	cM = 127
	cN = int32(uint32(af)>>22) & cM
	aO = cN
	aP = base.B2i32(cN != cM)
	goto ad
ae:
	cO = fG
	goto af
ag:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(t == 4) != 0 {
		goto bM
	}
	cP = aO
bN:
	aQ = cP
	goto ah
bM:
	m.StepsLeft = c - 1
	fI = Fn3561(m, b)
	a = m.M
	c = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		A = b
		B = l
		C = aO
		D = ag
		E = aP
		F = f
		G = o
		H = v
		I = p
		J = k
		K = ah
		L = ai
		N = aj
		O = ak
		P = 4
		goto a
	}
	cP = fI
	goto bN
ai:
	cQ = 0
	if aQ < cQ {
		bA = cQ
		goto q
	}
	cR = aQ & 16777215
	fL = *(*int32)(unsafe.Add(a, _consts[64]))
	if fL <= cR {
		bA = 0
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cR<<4)+uint32(_consts[65])))
	bA = fM
q:
	cS = bA + 12
	fN = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = cS
	cU = fN
	goto aj
al:
	aR = l + f
	aS = bB + ah
	goto am
an:
	m.StepsLeft = c - 1
	fQ = Fn4603(m, ag, aR, aS)
	a = m.M
	c = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		A = b
		B = l
		C = aR
		D = ag
		E = aS
		F = f
		G = o
		H = v
		I = p
		J = k
		K = ah
		L = ai
		N = aj
		O = ak
		P = 5
		goto a
	}
	bC = fQ
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(ai))) = l
	*(*int32)(unsafe.Add(a, uint32(aj))) = bC
	goto aq
ar:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if fU&32 != 0 {
		fV = *(*int32)(unsafe.Add(a, uint32(o)))
		cW = fV
		goto as
	}
	U = o
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	goto j
at:
	if w != 0 {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	c0 = U + k
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(fX)
	if f < 2 {
		goto r
	}
	if f == 0 {
		goto r
	}
	base.MemoryFill(m, c0, int32(0), f)
r:
	m.StepsLeft = c
	return b
bO:
	cX = -1
	if uint32(v+p) < uint32(Q) {
		goto bQ
	}
	cY = Q - p
bR:
	if uint32(Q) < uint32(p) {
		goto bS
	}
	bK = cY
bT:
	if bK == -1 {
		goto bU
	}
	cZ = bK + U
bV:
	base.MemoryCopy(m, U+v, cZ, w)
	goto bP
bQ:
	cY = cX
	goto bR
bS:
	bK = cX
	goto bT
bU:
	cZ = Q
	goto bV
av:
	fZ = *(*int32)(unsafe.Add(a, _consts[43]))
	bL = fZ
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn3986(m, bL, 16862285, 0)
	a = m.M
	c = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		A = bL
		B = c1
		C = c2
		D = c3
		E = c4
		F = f
		G = o
		H = v
		I = p
		J = c5
		K = c6
		L = c7
		N = c8
		O = c9
		P = 6
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cs, ct, cu, cv, cw, h, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var d, c, g, n, aY, aZ, a0, C, D, cG, cH, cI, cJ, cK, cL, cM int32
	var R, cN, a1, S, a2, a3, ag, E, w, cO, cP, T, a4, a5, x, a6 int32
	var a7, y, a8, a9, cQ, U, cR, cS, cT, ah, ba, bb, bc, bd, be, ai int32
	var bf, bg, cU, bh, bi, bj, V, aj, bk, bl, bm, bn, bo, bp, ak, o int32
	var F, bq, al, br, bs, bt, bu, cV, bv, bw, bx, am, z, by, cW, W int32
	var cX, cY, cZ, bz, bA, c0, bB, G, c1, c2, bC, an, ao, c3, c4, c5 int32
	var bD, bE, p, H, I, e, bF, bG, X, c6, c7, bH, bI, ap, q, bJ int32
	var c8, bK, c9, bL, da, Y, J, db, bM, aq, ar, bN, dc, bO, dd, bP int32
	var de, r, j, bQ, as, bR, at, au, A, K, df, bS, dg, dh, di, dj int32
	var dk, av, dl, dm, dn, Z, aw, ax, do, dp, dq, dr, ds, dt, du, dv int32
	var bT, dw, dx, bU, dy, dz, dA, dB, dC, dD, dE, ay, dF, dG, dH, bV int32
	var dI, az, dJ, aa, bW, bX, bY, dK, bZ, b0, b1, b2, b3, b4, b5, dL int32
	var b6, s, L, N, f, b7, b8, ab, dM, dN, b9, ca, aA, t, cb, dO int32
	var cc, dP, cd, dQ, ac, O, dR, ce, aB, aC, cf, dS, cg, dT, ch, dU int32
	var u, k, ci, aD, cj, aE, aF, B, P, dV, dW, ck, dX, aG, dY, ad int32
	var cl, cm, cn, dZ, Q, aH, aI, aJ, aK, aL, aM, d0, co, d1, cp, cq int32
	var ae, aN, aO, d2, af, d3, d4, d5, cr, d6, aP, d7, l, d8, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, d9, ea, eb, ec, ed, ee, i, ef, eg, eh int32
	v = 0
	cs = m.G1
	if cs == 2 {
		goto s
	}
	d = l0
	c = l1
	g = l2
	n = l3
	aY = v
	aZ = v
	a0 = v
	C = v
	D = v
t:
	cG = m.G1
	if cG == 2 {
		goto u
	}
	R = v
v:
	cN = m.G1
	if cN == 0 {
		goto w
	}
	ag = aY
	E = aZ
	w = a0
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	G = ag
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	an = n
	ao = G
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	bD = an
	bE = E
	p = w
	H = C
	I = D
D:
	e = d
	bF = bD
	bG = ao
	X = bE
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	at = e
	au = bF
	A = bG
	K = X
G:
	df = m.G1
	bS = 0
	if base.B2i32(df == bS)|base.B2i32(R == bS) != 0 {
		goto H
	}
	az = at
I:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	bX = az
	bY = au
K:
	dK = m.G1
	if dK == 0 {
		l = K
		goto a
	}
	bZ = bX
	b0 = bY
	b1 = A
	b2 = K
	b3 = p
	b4 = H
	b5 = I
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	b6 = b2
	s = b3
	L = b4
	N = b5
N:
	f = bZ
	b7 = b0
	b8 = b1
	ab = b6
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = m.G1
	if dM == 0 {
		goto P
	}
	aE = f
	aF = b7
	B = b8
	P = ab
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(R == 1) != 0 {
		goto R
	}
	aG = aE
S:
	dY = m.G1
	if dY == 0 {
		goto T
	}
	cm = aG
	cn = aF
U:
	dZ = m.G1
	if dZ == 0 {
		l = P
		goto a
	}
	Q = cm
	aH = cn
	aI = B
	aJ = P
	aK = s
	aL = L
	aM = N
e:
	d0 = m.G1
	if d0 == 0 {
		goto V
	}
	cp = aH
	cq = aJ
W:
	ae = Q
	aN = cp
	aO = cq
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 != 0 {
		goto Y
	}
	af = aO + 1
Z:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(R == 2) != 0 {
		goto aa
	}
	cr = aN
ab:
	d6 = m.G1
	if d6 == 0 {
		goto ac
	}
ad:
	l = af
a:
	d8 = m.G1
	if d8 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 36
	cw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = cx
	c = cF
	g = cy
	n = cz
	aY = cA
	aZ = cB
	a0 = cC
	C = cD
	D = cE
	goto t
d:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = aX
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aW
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 36
	m.StepsLeft = b
	return 0
u:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	R = cM
	goto v
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	S = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a1 != S {
		ag = a1
		E = S
		w = base.B2i32(n != 2097152)
		goto x
	}
	a2 = c - d
	a3 = base.I32_div_s(a2, S)
	m.StepsLeft = b
	return a3 + base.B2i32(a2 != S*a3)
y:
	if w != 0 {
		goto af
	}
	cP = *(*int32)(unsafe.Add(a, _consts[66]))
	if g == cP {
		goto ag
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bB = c0
ah:
	G = base.B2i32(bB != 1)
	goto z
af:
	bB = ag
	goto ah
ag:
	T = 0
	if c-d < 9 {
		goto ai
	}
	a4 = -4
	a5 = c & a4
	x = (d + 3) & a4
	if uint32(x) <= uint32(d) {
		V = T
		goto f
	}
	a6 = x - d
	a7 = a6 & 3
	if uint32(d-x) <= 4294967292 {
		goto aj
	}
	bd = d
	be = T
ak:
	ai = bd
	bf = a7
	bg = be
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	bh = base.B2i32(-65 < cU) + bg
	bi = 1
	bj = bf - bi
	if bj != 0 {
		ai = ai + bi
		bf = bj
		bg = bh
		goto al
	}
	V = bh
f:
	if uint32(a5) <= uint32(x) {
		o = x
		F = V
		goto g
	}
	aj = x
	bk = V
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	bm = 7
	bn = (int32(uint32(bl)>>6) | int32(uint32(bl^-1)>>(uint(bm)%32))) & 16843009
	bo = bn + int32(uint32(bn)>>8)
	bp = bk + (bo+int32(uint32(bo)>>16))&bm
	ak = aj + 4
	if uint32(ak) < uint32(a5) {
		aj = ak
		bk = bp
		goto am
	}
	o = ak
	F = bp
g:
	if uint32(c) <= uint32(o) {
		l = F
		goto a
	}
	bq = (c - o) & 3
	if bq == 0 {
		goto an
	}
	al = o
	br = bq
	bs = F
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	bu = al + bt
	cV = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	bv = bs + base.B2i32(-65 < cV)
	bw = br - bt
	if bw != 0 {
		al = bu
		br = bw
		bs = bv
		goto ao
	}
	bx = bu
	am = bv
ap:
	if 4294967292 < uint32(o-c) {
		l = am
		goto a
	}
	z = bx
	by = am
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	W = -65
	cX = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	cY = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(z+3))))
	bz = by + base.B2i32(W < cW) + base.B2i32(W < cX) + base.B2i32(W < cY) + base.B2i32(W < cZ)
	bA = z + 4
	if c != bA {
		z = bA
		by = bz
		goto aq
	}
	l = bz
	goto a
ai:
	o = d
	F = T
	goto g
aj:
	y = d
	a8 = T
	a9 = a6 & -4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	U = -65
	cR = int32(*(*int8)(unsafe.Add(a, uint32(y+1))))
	cS = int32(*(*int8)(unsafe.Add(a, uint32(y+2))))
	cT = int32(*(*int8)(unsafe.Add(a, uint32(y+3))))
	ah = base.B2i32(U < cQ) + a8 + base.B2i32(U < cR) + base.B2i32(U < cS) + base.B2i32(U < cT)
	ba = 4
	bb = y + ba
	bc = a9 - ba
	if bc != 0 {
		y = bb
		a8 = ah
		a9 = bc
		goto ar
	}
	if a7 == 0 {
		V = ah
		goto f
	}
	bd = bb
	be = ah
	goto ak
an:
	bx = o
	am = F
	goto ap
A:
	if G != 0 {
		Q = d
		aH = n
		aI = G
		aJ = E
		aK = w
		aL = C
		aM = D
		goto e
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if c2&1 != 0 {
		Q = d
		aH = n
		aI = G
		aJ = E
		aK = w
		aL = C
		aM = D
		goto e
	}
	bC = int32(uint32(n) >> 1)
	an = base.B2i32((bC^n)&1048576 == 0)
	ao = bC
	goto B
C:
	if an == 0 {
		goto as
	}
	c5 = base.B2i32(uint32(d) < uint32(c))
	if uint32(d) < uint32(c) {
		bZ = d
		b0 = c5
		b1 = ao
		b2 = E
		b3 = w
		b4 = C
		b5 = D
		goto L
	}
	m.StepsLeft = b
	return 0
at:
	bD = c4
	bE = 0
	p = c - 3
	H = c - 1
	I = c - 2
	goto D
as:
	c4 = base.B2i32(uint32(d) < uint32(c))
	if uint32(d) < uint32(c) {
		goto at
	}
	m.StepsLeft = b
	return 0
F:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bH = 0
	bI = base.B2i32(bH <= c7)
	if bI == bH {
		goto au
	}
	if c-e < 4 {
		ar = e
		goto h
	}
	ap = e & 3
	if ap != 0 {
		goto av
	}
	Y = e
aw:
	if uint32(p) <= uint32(Y) {
		ar = Y
		goto h
	}
	J = Y
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	bM = db & -2139062144
	if bM != 0 {
		goto ay
	}
	aq = J + 4
	if uint32(aq) < uint32(p) {
		J = aq
		goto ax
	}
	ar = aq
h:
	switch c - ar - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto az
	default:
	}
k:
	m.StepsLeft = b
	return c + X - e
l:
	bR = as + (X - e)
	at = bR
	au = bQ
	A = as
	K = bR + 1
	goto G
au:
	bQ = bI
	as = e
	goto l
b:
	if j != 0 {
		bQ = r
		as = j
		goto l
	}
	goto k
av:
	q = e - ap + 4
	switch ap - 2 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	bJ = q - 3
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	if c8 < 0 {
		r = q
		j = bJ
		goto b
	}
aA:
	bK = q - 2
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if c9 < 0 {
		r = q
		j = bK
		goto b
	}
aB:
	bL = q - 1
	da = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	if da < 0 {
		r = q
		j = bL
		goto b
	}
	Y = q
	goto aw
ay:
	r = J
	j = int32(uint32(base.I32_ctz(bM))>>3) + J
	goto b
i:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	de = base.B2i32(0 <= bP)
	if 0 <= bP {
		goto k
	}
	r = de
	j = H
	goto b
j:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	dd = base.B2i32(bO < 0)
	if bO < 0 {
		r = dd
		j = I
		goto b
	}
	goto i
az:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	dc = base.B2i32(bN < 0)
	if bN < 0 {
		r = dc
		j = p
		goto b
	}
	goto j
H:
	dg = m.G1
	if dg == 2 {
		goto aC
	}
	Z = A
	aw = c
	ax = g
aD:
	do = m.G1
	dp = m.G1
	if dp == 2 {
		goto aE
	}
	bT = 0
aF:
	if base.B2i32(do == 0)|base.B2i32(bT == 0) != 0 {
		goto aG
	}
	bU = Z
aH:
	dy = m.G1
	if dy == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dI = m.G1
	if dI == 1 {
		aQ = at
		aR = au
		aS = A
		aT = K
		aU = p
		aV = H
		aW = I
		aX = 0
		goto d
	}
	az = bV
	goto I
aC:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	dm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+8))
	Z = dl
	aw = dm
	ax = dn
	goto aD
aJ:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = Z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	bV = 0
	goto m
aE:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bT = dv
	goto aF
aG:
	m.StepsLeft = b - 1
	dw = Fn7095(m, Z, aw, ax)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aJ
	}
	bU = dw
	goto aH
aI:
	bV = bU
	goto m
J:
	aa = az + A
	bW = base.B2i32(uint32(aa) < uint32(c))
	if uint32(aa) < uint32(c) {
		e = aa
		bF = bW
		bG = A
		X = K
		goto E
	}
	bX = aa
	bY = bW
	goto K
M:
	b6 = 0
	s = c - 3
	L = c - 1
	N = c - 2
	goto N
P:
	dN = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	b9 = 0
	ca = base.B2i32(b9 <= dN)
	if ca == b9 {
		goto aK
	}
	if c-f < 4 {
		aC = f
		goto n
	}
	aA = f & 3
	if aA != 0 {
		goto aL
	}
	ac = f
aM:
	if uint32(s) <= uint32(ac) {
		aC = ac
		goto n
	}
	O = ac
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	ce = dR & -2139062144
	if ce != 0 {
		goto aO
	}
	aB = O + 4
	if uint32(aB) < uint32(s) {
		O = aB
		goto aN
	}
	aC = aB
n:
	switch c - aC - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto aP
	default:
	}
q:
	l = c + ab - f
	goto a
r:
	cj = aD + (ab - f)
	aE = cj
	aF = ci
	B = aD
	P = cj + 1
	goto Q
aK:
	ci = ca
	aD = f
	goto r
c:
	if k != 0 {
		ci = u
		aD = k
		goto r
	}
	goto q
aL:
	t = f - aA + 4
	switch aA - 2 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
	cb = t - 3
	dO = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	if dO < 0 {
		u = t
		k = cb
		goto c
	}
aQ:
	cc = t - 2
	dP = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	if dP < 0 {
		u = t
		k = cc
		goto c
	}
aR:
	cd = t - 1
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	if dQ < 0 {
		u = t
		k = cd
		goto c
	}
	ac = t
	goto aM
aO:
	u = O
	k = int32(uint32(base.I32_ctz(ce))>>3) + O
	goto c
o:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	dU = base.B2i32(0 <= ch)
	if 0 <= ch {
		goto q
	}
	u = dU
	k = L
	goto c
p:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	dT = base.B2i32(cg < 0)
	if cg < 0 {
		u = dT
		k = N
		goto c
	}
	goto o
aP:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	dS = base.B2i32(cf < 0)
	if cf < 0 {
		u = dS
		k = s
		goto c
	}
	goto p
R:
	m.StepsLeft = b - 1
	dW = Fn3601(m, B, c, g)
	a = m.M
	b = m.StepsLeft
	ck = 1
	dX = m.G1
	if dX == ck {
		aQ = aE
		aR = aF
		aS = B
		aT = P
		aU = s
		aV = L
		aW = N
		aX = ck
		goto d
	}
	aG = dW
	goto S
T:
	ad = aG + B
	cl = base.B2i32(uint32(ad) < uint32(c))
	if uint32(ad) < uint32(c) {
		f = ad
		b7 = cl
		b8 = B
		ab = P
		goto O
	}
	cm = ad
	cn = cl
	goto U
V:
	co = 0
	d1 = base.B2i32(uint32(c) <= uint32(Q))
	if uint32(c) <= uint32(Q) {
		l = co
		goto a
	}
	cp = d1
	cq = co
	goto W
Y:
	af = aO
	goto Z
aa:
	m.StepsLeft = b - 1
	d4 = Fn3601(m, ae, c, g)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aQ = ae
		aR = aN
		aS = aI
		aT = af
		aU = aK
		aV = aL
		aW = aM
		aX = 2
		goto d
	}
	cr = d4
	goto ab
ac:
	aP = ae + cr
	d7 = base.B2i32(uint32(aP) < uint32(c))
	if uint32(aP) < uint32(c) {
		ae = aP
		aN = d7
		aO = af
		goto X
	}
	goto ad
ae:
	m.StepsLeft = b
	return l
}
func Fn7594(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c3, c4, c5, c6, c7, t, c8, c9, da, db, dc, dd, de, c, C int32
	var bn, ag, ah, bo, h, df, dg, dh, di, dj, dk, dl, g, dm, bp, bq int32
	var aK, e, dn, br, do, dp, aL, dq, ai, dr, ds, dt, du, bs, bt, aj int32
	var ak, dv, bu, dw, dx, bv, dy, bw, al, dz, bx, by, dA, dB, aM, bz int32
	var i, bA, dC, bB, bC, dD, aN, bD, dE, am, j, k, dF, n, dG, dH int32
	var dI, dJ, dK, dL, o, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var bE, bF, u, d, D, bG, p, E, r, F, G, dX, dY, dZ, d0, d1 int32
	var d2, d3, aO, d4, aP, an, bH, bI, ao, H, I, d5, d6, bJ, ap, d7 int32
	var bK, bL, J, bM, v, K, bN, bO, l, bP, L, aq, d8, d9, aQ, bQ int32
	var bR, ar, bS, bT, ea, bU, bV, eb, bW, bX, bY, as, bZ, at, ec, b0 int32
	var b1, aR, aS, aT, N, ed, ee, ef, s, w, b2, b3, A, au, aU, eg int32
	var b4, eh, ei, O, ej, ek, av, b5, b6, aw, b7, b8, b9, ca, aV, el int32
	var cb, cc, cd, ce, aW, cf, cg, ch, em, aX, aY, ax, aZ, ay, a0, a1 int32
	var a2, en, a3, eo, a4, ci, a5, P, az, ep, eq, cj, er, a6, es, ck int32
	var et, eu, cl, cm, aA, ev, a7, ew, cn, ex, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, ey, cx, a8, a9, ba, bb, bc, bd, be, bf, bg, ez, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var eA, eB, eC, eD, eE, eF, q, eG, eH, eI, Q, R, S, aB, T, U int32
	var aC, V, aD, eJ, x, aE, cP, B, cQ, y, bh, aF, eK, eL, cR, eM int32
	var cS, cT, aG, aH, cU, cV, eN, eO, eP, cW, aI, eQ, cX, cY, eR, eS int32
	var bi, eT, cZ, bj, bk, aJ, bl, bm, c0, c1, eU, eV, eW, c2, W, X int32
	var eX, Y, Z, aa, ab, ac, ad, ae, af, eY, eZ, e0, e1, e2, e3, z int32
	var e4, e5, e6 int32
	f = 0
	c3 = m.G1
	if c3 == 2 {
		goto o
	}
	c = l0
	C = l1
	bn = f
	ag = f
	ah = f
	bo = f
	h = f
p:
	df = m.G1
	if df == 2 {
		goto q
	}
	g = f
r:
	dm = m.G1
	if dm == 0 {
		goto s
	}
	aK = bn
	e = bo
t:
	dn = m.G1
	br = 0
	if base.B2i32(dn == br)|base.B2i32(g == br) != 0 {
		goto u
	}
	aL = aK
v:
	dq = m.G1
	if dq != 0 {
		goto w
	}
	ai = base.B2i32(aL == 0)
x:
	dr = m.G1
	if ai|dr == 0 {
		goto y
	}
	dt = m.G1
	if dt == 0 {
		goto z
	}
	aj = C
	ak = ai
A:
	dv = m.G1
	if ak != 0 {
		goto B
	}
	bu = 1
C:
	if bu != 0 {
		goto D
	}
	al = aj
E:
	dz = m.G1
	if dz == 0 {
		goto F
	}
	bz = al
G:
	i = bz
	bA = ak
H:
	dC = m.G1
	if dC == 0 {
		goto I
	}
	am = bA
	j = ag
	k = ah
J:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	n = am
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	x = c
	aE = i
	cP = n
	B = j
	cQ = k
	y = e
	bh = g
	aF = h
N:
	eK = m.G1
	eL = m.G1
	if eL != 0 {
		goto O
	}
	cR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cR == 0 {
		W = B
		X = y
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(x)))
	cS = 127
	cT = int32(uint32(eM)>>22) & cS
	aG = cT
	aH = cR
	cU = base.B2i32(cT != cS)
P:
	if cU != 0 {
		goto Q
	}
	cV = 1
R:
	if cV != 0 {
		goto S
	}
	aI = aG
T:
	eQ = m.G1
	if eQ == 0 {
		goto U
	}
	cZ = x
	bj = aE
	bk = aI
	aJ = B
	bl = aH
	bm = y
	c0 = bh
	c1 = aF
V:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(c0 == 4) != 0 {
		goto W
	}
	c2 = aJ
X:
	W = c2
	X = bm
c:
	eX = m.G1
	if eX == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 28
	c7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	da = *(*int32)(unsafe.Add(a, uint32(t)+12))
	db = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(t)+24))
	de = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = c8
	C = de
	bn = c9
	ag = da
	ah = db
	bo = dc
	h = dd
	goto p
b:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = af
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ae
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 28
	m.StepsLeft = b
	return 0
q:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	g = dl
	goto r
s:
	bp = m.G0
	bq = bp - 16
	m.G0 = bq
	aK = bp
	e = bq
	goto t
u:
	m.StepsLeft = b - 1
	do = Fn7595(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		Y = c
		Z = C
		aa = aK
		ab = ag
		ac = ah
		ad = e
		ae = h
		af = 0
		goto b
	}
	aL = do
	goto v
w:
	ai = aL
	goto x
y:
	ds = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = ds
	X = e
	goto c
z:
	if C != 0 {
		i = C
		bA = ai
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = 127
	bt = int32(uint32(du)>>22) & bs
	aj = bt
	ak = base.B2i32(bt != bs)
	goto A
B:
	bu = dv
	goto C
D:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 1) != 0 {
		goto Z
	}
	bw = aj
aa:
	al = bw
	goto E
Z:
	m.StepsLeft = b - 1
	dx = Fn3561(m, c)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dy = m.G1
	if dy == bv {
		Y = c
		Z = aj
		aa = ak
		ab = ag
		ac = ah
		ad = e
		ae = h
		af = bv
		goto b
	}
	bw = dx
	goto aa
F:
	bx = 0
	if al < bx {
		aM = bx
		goto e
	}
	by = al & 16777215
	dA = *(*int32)(unsafe.Add(a, _consts[64]))
	if dA <= by {
		aM = 0
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(by<<4)+uint32(_consts[65])))
	aM = dB
e:
	bz = aM
	goto G
I:
	bB = c + 16
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC&8192 != 0 {
		goto ab
	}
	aN = bB
ac:
	bD = bC & 3145728
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bD
	dE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	am = bD
	j = aN
	k = aN + dE
	goto J
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(bB)))
	aN = dD
	goto ac
K:
	if am != 0 {
		cZ = c
		bj = i
		bk = am
		aJ = j
		bl = k
		bm = e
		c0 = g
		c1 = h
		goto V
	}
	n = e + 12
	goto L
M:
	dH = m.G1
	if dH == 2 {
		goto ad
	}
	bE = 0
	bF = f
	u = j
	d = k
	D = f
	bG = f
	p = n
	E = f
	r = i
	F = f
	G = f
ae:
	dX = m.G1
	if dX == 2 {
		goto af
	}
	aO = f
ag:
	d4 = m.G1
	if d4 == 0 {
		goto ah
	}
	ao = bE
	H = bF
	I = bG
ai:
	d5 = m.G1
	if d5 == 0 {
		goto aj
	}
	ap = ao
ak:
	d7 = m.G1
	if d7 == 0 {
		goto al
	}
	bL = f
	J = D
	bM = I
	v = F
	K = G
am:
	bN = ap
	bO = H
	l = u
	bP = bL
	L = bM
	aq = E
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = m.G1
	if d8 == 0 {
		goto ao
	}
	A = bN
	au = bO
	aU = aq
ap:
	eg = m.G1
	b4 = 0
	if base.B2i32(eg == b4)|base.B2i32(aO == b4) != 0 {
		goto aq
	}
	O = aU
ar:
	ej = m.G1
	if ej == 0 {
		goto as
	}
	b8 = A
	b9 = au
	ca = l
	aV = L
at:
	el = m.G1
	if el == 0 {
		a8 = c
		a9 = i
		ba = n
		bb = aV
		bc = j
		bd = k
		be = e
		bf = g
		bg = h
		goto f
	}
	cb = b8
	cc = b9
	cd = ca
	ce = J
	aW = aV
	cf = O
	cg = v
	ch = K
au:
	em = m.G1
	if em == 0 {
		goto av
	}
	aX = cb
	aY = cc
	ax = cd
	aZ = ce
	ay = aW
	a0 = cf
	a1 = cg
	a2 = ch
g:
	en = m.G1
	if en != 0 {
		goto aw
	}
	a3 = base.B2i32(uint32(d) <= uint32(ax))
ax:
	eo = m.G1
	if eo == 0 {
		goto ay
	}
	a4 = a3
	ci = ay
az:
	a5 = aY
	P = ax
	az = ci
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aO == 1) != 0 {
		goto aB
	}
	a6 = a5
aC:
	es = m.G1
	if es == 0 {
		goto aD
	}
	a7 = az
aE:
	ew = m.G1
	if ew == 0 {
		a8 = c
		a9 = i
		ba = n
		bb = a7
		bc = j
		bd = k
		be = e
		bf = g
		bg = h
		goto f
	}
	cn = a7
aF:
	ex = m.G1
	if ex == 0 {
		goto aG
	}
aH:
	co = c
	cp = i
	cq = n
	cr = cn
	cs = j
	ct = k
	cu = e
	cv = g
	cw = h
aI:
	ey = m.G1
	if ey != 0 {
		goto aJ
	}
	cx = 0
aK:
	a8 = co
	a9 = cp
	ba = cq
	bb = cx
	bc = cs
	bd = ct
	be = cu
	bf = cv
	bg = cw
f:
	ez = m.G1
	if ez == 0 {
		Q = a8
		R = a9
		S = ba
		aB = bc
		T = bd
		U = be
		aC = bf
		V = bg
		aD = bb
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eJ = m.G1
	if eJ == 1 {
		Y = Q
		Z = R
		aa = S
		ab = aB
		ac = T
		ad = U
		ae = V
		af = 2
		goto b
	}
	x = Q
	aE = R
	cP = S
	B = aD
	cQ = T
	y = U
	bh = aC
	aF = V
	goto N
ad:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 44
	dL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(o)))
	dN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(o)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(o)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(o)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(o)+40))
	bE = dQ
	bF = dR
	u = dM
	d = dN
	D = dW
	bG = dS
	p = dP
	E = dT
	r = dO
	F = dU
	G = dV
	goto ae
h:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = cO
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = cF
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = cH
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = cL
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = cM
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = cE
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 44
	Q = cy
	R = cz
	S = cD
	aB = cG
	T = cI
	U = cJ
	aC = cK
	V = cN
	aD = 0
	goto d
af:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aO = d3
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(r+12)))
	an = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aP != an {
		ao = base.B2i32(aP != 1)
		H = aP
		I = an
		goto ai
	}
	bH = d - u
	bI = base.I32_div_s(bH, an)
	Q = c
	R = i
	S = n
	aB = j
	T = k
	U = e
	aC = g
	V = h
	aD = bI + base.B2i32(bH != an*bI)
	goto d
aj:
	if ao != 0 {
		aX = ao
		aY = H
		ax = u
		aZ = D
		ay = I
		a0 = E
		a1 = F
		a2 = G
		goto g
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+71))))
	bJ = d6 & 1
	if bJ != 0 {
		aX = bJ
		aY = H
		ax = u
		aZ = D
		ay = I
		a0 = E
		a1 = F
		a2 = G
		goto g
	}
	ap = base.B2i32(uint32(d) <= uint32(u))
	goto ak
al:
	if ap != 0 {
		cb = ap
		cc = H
		cd = u
		ce = D
		aW = I
		cf = E
		cg = F
		ch = G
		goto au
	}
	bK = 1
	bL = bK
	J = d - 2
	bM = 0
	v = d - 3
	K = d - bK
	goto am
ao:
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if d9 < 0 {
		goto aL
	}
	if d-l < 4 {
		aT = l
		N = aq
		goto i
	}
	aQ = l & 3
	bQ = 0
	bR = base.B2i32(aQ == bQ)
	if bR == bQ {
		goto aM
	}
	as = l
	bZ = bR
aN:
	if uint32(v) <= uint32(as) {
		aT = as
		N = bZ
		goto i
	}
	at = as
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(at)))
	b0 = ec & -2139062144
	b1 = 0
	aR = base.B2i32(b0 == b1)
	if aR == b1 {
		goto aP
	}
	aS = at + 4
	if uint32(aS) < uint32(v) {
		at = aS
		goto aO
	}
	aT = aS
	N = aR
i:
	switch d - aT - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto aQ
	default:
	}
l:
	if bP != 0 {
		goto aR
	}
aS:
	Q = c
	R = i
	S = n
	aB = j
	T = k
	U = e
	aC = g
	V = h
	aD = d + L - l
	goto d
m:
	A = b2
	au = 1
	aU = b3
	goto ap
aL:
	b2 = l
	b3 = aq
	goto m
a:
	if s != 0 {
		b2 = s
		b3 = w
		goto m
	}
	goto l
aM:
	ar = l - aQ + 4
	switch aQ - 2 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
	bS = ar - 3
	bT = int32(*(*int8)(unsafe.Add(a, uint32(bS))))
	ea = base.B2i32(bT < 0)
	if bT < 0 {
		s = bS
		w = ea
		goto a
	}
aT:
	bU = ar - 2
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	eb = base.B2i32(bV < 0)
	if bV < 0 {
		s = bU
		w = eb
		goto a
	}
aU:
	bW = ar - 1
	bX = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	bY = base.B2i32(bX < 0)
	if bX < 0 {
		s = bW
		w = bY
		goto a
	}
	as = ar
	bZ = bY
	goto aN
aP:
	s = at + int32(uint32(base.I32_ctz(b0))>>3)
	w = aR
	goto a
j:
	ef = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if 0 <= ef {
		goto l
	}
	s = K
	w = N
	goto a
k:
	ee = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if ee < 0 {
		s = J
		w = N
		goto a
	}
	goto j
aQ:
	ed = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if ed < 0 {
		s = v
		w = N
		goto a
	}
	goto k
aR:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1048576
	goto aS
aq:
	m.StepsLeft = b - 1
	eh = Fn3602(m, A, d, r)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		cy = c
		cz = i
		cA = A
		cB = au
		cC = l
		cD = n
		cE = J
		cF = L
		cG = j
		cH = aU
		cI = k
		cJ = e
		cK = g
		cL = v
		cM = K
		cN = h
		cO = 0
		goto h
	}
	O = eh
	goto ar
as:
	if O <= 0 {
		goto aV
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p)))
	av = O
	b5 = ek | 2097152
aW:
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	b6 = A + (L - l) + 1
	aw = A + av
	b7 = base.B2i32(uint32(aw) < uint32(d))
	if uint32(aw) < uint32(d) {
		bN = b7
		bO = av
		l = aw
		bP = 0
		L = b6
		aq = O
		goto an
	}
	b8 = b7
	b9 = av
	ca = aw
	aV = b6
	goto at
aV:
	av = au
	b5 = 3145728
	goto aW
av:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1048576
	co = c
	cp = i
	cq = n
	cr = aW
	cs = j
	ct = k
	cu = e
	cv = g
	cw = h
	goto aI
aw:
	a3 = aX
	goto ax
ay:
	if a3 != 0 {
		cn = ay
		goto aF
	}
	a4 = r + 12
	ci = 0
	goto az
aB:
	m.StepsLeft = b - 1
	eq = Fn3602(m, P, d, r)
	a = m.M
	b = m.StepsLeft
	cj = 1
	er = m.G1
	if er == cj {
		cy = c
		cz = i
		cA = a4
		cB = a5
		cC = P
		cD = n
		cE = aZ
		cF = az
		cG = j
		cH = a0
		cI = k
		cJ = e
		cK = g
		cL = a1
		cM = a2
		cN = h
		cO = cj
		goto h
	}
	a6 = eq
	goto aC
aD:
	ck = az + 1
	if 0 < a6 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 3145728
	eu = *(*int32)(unsafe.Add(a, uint32(a4)))
	cl = eu + P
	if uint32(d) < uint32(cl) {
		goto aY
	}
	cm = cl
aZ:
	aA = cm
a0:
	ev = base.B2i32(uint32(aA) < uint32(d))
	if uint32(aA) < uint32(d) {
		a5 = ev
		P = aA
		az = ck
		goto aA
	}
	a7 = ck
	goto aE
aX:
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = et | 2097152
	aA = a6 + P
	goto a0
aY:
	cm = d
	goto aZ
aG:
	*(*int32)(unsafe.Add(a, uint32(p))) = 2097152
	goto aH
aJ:
	cx = cr
	goto aK
O:
	aG = cP
	aH = cQ
	cU = aF
	goto P
Q:
	cV = eK
	goto R
S:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(bh == 3) != 0 {
		goto a1
	}
	cW = aG
a2:
	aI = cW
	goto T
a1:
	m.StepsLeft = b - 1
	eO = Fn3561(m, x)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		Y = x
		Z = aE
		aa = aG
		ab = B
		ac = aH
		ad = y
		ae = aF
		af = 3
		goto b
	}
	cW = eO
	goto a2
U:
	cX = 0
	if aI < cX {
		bi = cX
		goto n
	}
	cY = aI & 16777215
	eR = *(*int32)(unsafe.Add(a, _consts[64]))
	if eR <= cY {
		bi = 0
		goto n
	}
	eS = *(*int32)(unsafe.Add(a, uint32(cY<<4)+uint32(_consts[65])))
	bi = eS
n:
	if bi != aE {
		W = B
		X = y
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aH | eT&-3145729
	W = B
	X = y
	goto c
W:
	m.StepsLeft = b - 1
	eV = Fn7593(m, aJ, bl, bj, bk)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		Y = cZ
		Z = bj
		aa = bk
		ab = aJ
		ac = bl
		ad = bm
		ae = c1
		af = 4
		goto b
	}
	c2 = eV
	goto X
Y:
	m.G0 = X + 16
	m.StepsLeft = b
	return W
}
func Fn7652(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, eq, er, es, et, eu, G, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, Q, cp, cq, bt, al, aE, cr, bu, bv, bw, aF, am int32
	var an, eI, eJ, eK, eL, eM, eN, eO, k, eP, eQ, cs, eR, ct, cu, aG int32
	var bx, e, eS, cv, by, eT, cw, eU, eV, X, eW, cx, cy, cz, eX, eY int32
	var bz, eZ, cA, cB, e0, bA, cC, bB, Y, aH, d, f, aI, e1, Z, e2 int32
	var e3, e4, e5, e6, ao, e7, e8, e9, fa, fb, aJ, cD, cE, cF, cG, fc int32
	var fd, fe, ff, fg, fh, fi, aK, fj, fk, cH, cI, cJ, bC, fl, fm, ap int32
	var aq, ar, aL, fn, cK, aM, fo, cL, fp, fq, as, fr, cM, aa, cN, fs int32
	var cO, aN, ft, fu, cP, fv, ab, fw, bD, fx, cQ, fy, fz, bE, fA, fB int32
	var cR, fC, bF, bG, bH, bI, fD, fE, fF, fG, fH, fI, at, fJ, fK, fL int32
	var cS, cT, fM, c, fN, fO, fP, fQ, cU, aO, p, q, fR, cV, l, n int32
	var P, aP, bJ, cW, au, fS, r, fT, fU, fV, av, fW, aQ, fX, aR, fY int32
	var aS, fZ, f0, f1, cX, cY, f2, cZ, aT, bK, bL, c0, c1, c2, c3, aw int32
	var ac, c4, ax, c5, f3, f4, aU, aV, f5, bM, f6, f7, f8, f9, ga, ad int32
	var gb, gc, gd, ge, gf, gg, S, aW, bN, aX, c6, c7, gh, gi, gj, gk int32
	var gl, gm, gn, c8, gp, gq, c9, aY, H, gr, da, db, gs, dc, bO, bP int32
	var bQ, gt, dd, gu, gv, bR, gw, gx, gy, bS, gz, gA, gB, gC, gD, gE int32
	var gF, ae, gG, gH, gI, de, gJ, df, gK, aZ, gL, a0, gM, a1, gN, a2 int32
	var gO, bT, af, dg, dh, di, dj, bU, dk, dl, dm, bV, dn, do, gP, ay int32
	var dp, a3, ag, gQ, gR, gS, dq, gT, dr, a4, bW, bX, bY, bZ, gU, h int32
	var ds, b0, i, dt, gV, gW, L, a5, a6, gX, gY, gZ, j, g0, g1, du int32
	var T, g2, a7, g3, g4, g5, dv, dw, dx, g6, dy, a8, a9, ba, g7, b1 int32
	var g8, g9, ha, hb, hc, ah, hd, he, hf, hg, hh, hi, U, bb, b2, bc int32
	var dz, dA, hj, hk, hl, hm, hn, ho, hp, dB, hq, hr, dC, bd, I, hs int32
	var dD, dE, ht, dF, b3, b4, b5, hu, dG, hv, hw, b6, hx, hy, hz, b7 int32
	var hA, hB, hC, hD, hE, hF, hG, ai, hH, hI, hJ, dH, hK, dI, hL, be int32
	var hM, bf, hN, bg, hO, bh, hP, b8, aj, dJ, dK, dL, dM, b9, dN, dO int32
	var dP, ca, dQ, dR, hQ, az, dS, bi, aA, hR, hS, hT, cb, hU, dT, dU int32
	var dV, hV, dW, o, g, J, hW, aB, hX, bj, hY, hZ, h0, dX, dY, cc int32
	var h1, h2, bk, h3, bl, h4, dZ, bm, h5, cd, ak, d0, d1, d2, d3, ce int32
	var d4, d5, d6, cf, d7, d8, h6, aC, d9, bn, h7, h8, h9, ea, eb, ec int32
	var ed, ee, ia, ef, N, O, V, bo, W, ib, eg, bp, ic, bq, id, ie int32
	var ig, cg, ch, ci, cj, ck, cl, cm, ih, eh, ei, ii, ij, ik, il, im int32
	var ej, in, io, R, br, ip, iq, ir, is, it, iu, iv, aD, iw, cn, ix int32
	var iy, ek, el, em, co, iz, en, iA, iB, iC, eo, iD, iE, iF, iG, iH int32
	var iI, iJ, bs, iK, iL, iM, iN, iO, iP, ep, iQ, iR, iS, iT, iU, iV int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, iW, iX, iY int32
	var iZ, i0, i1, K, i2, i3, i4 int32
	_, _ = ie, iC
	F = 0
	eq = m.G1
	if eq == 2 {
		goto v
	}
	Q = l0
	cp = F
	cq = F
	bt = F
	al = F
	aE = F
	cr = F
	bu = F
	bv = F
	bw = F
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
	aG = cp
	bx = cq
	e = cr
A:
	eS = m.G1
	if aG != 0 {
		goto B
	}
	cv = 1
C:
	by = 0
	eT = m.G1
	if base.B2i32(eT == by)|base.B2i32(k == by) != 0 {
		goto D
	}
	cw = by
E:
	if cw != 0 {
		goto F
	}
	X = bx
G:
	eW = m.G1
	if eW == 0 {
		goto H
	}
	bB = Q
	Y = aG
	aH = bt
	d = bu
	f = bv
	aI = bw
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
	aO = bB
	p = aI
	q = aF
M:
	fR = m.G1
	if fR == 0 {
		goto N
	}
	cV = aO
	l = am
	n = an
O:
	P = cV
	aP = Y
	bJ = X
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
	r = aP
R:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(k == 2) != 0 {
		goto S
	}
	av = bJ
T:
	fW = m.G1
	if fW != 0 {
		goto U
	}
	aQ = base.B2i32(0 < av)
V:
	fX = m.G1
	if fX == 0 {
		goto W
	}
	aR = aQ
X:
	fY = m.G1
	if fY == 0 {
		goto Y
	}
	aS = aR
Z:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(k == 3) != 0 {
		goto aa
	}
	cX = aS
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
	aU = c4
	aV = c5
ah:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(k == 4) != 0 {
		goto ai
	}
	df = aU
aj:
	gK = m.G1
	if gK == 0 {
		goto ak
	}
	a3 = df
	ag = aV
al:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(k == 5) != 0 {
		goto am
	}
	dq = a3
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	bX = ac
	bY = dq
	bZ = ax
ap:
	gU = m.G1
	if gU == 0 {
		N = bX
		O = bY
		V = bZ
		bo = ag
		W = aw
		goto j
	}
	h = bX
	ds = bY
	b0 = bZ
	i = ag
	dt = aw
aq:
	gV = m.G1
	if gV == 0 {
		goto ar
	}
	L = ds
	a5 = b0
	a6 = dt
as:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(k == 6) != 0 {
		goto at
	}
	j = a6
au:
	g0 = m.G1
	if g0 == 0 {
		goto av
	}
	T = a5
aw:
	g2 = m.G1
	if g2 == 0 {
		goto ax
	}
	a7 = i
ay:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(k == 7) != 0 {
		goto az
	}
	dv = h
aA:
	dw = dv
	dx = a7
aB:
	g6 = m.G1
	if g6 == 0 {
		goto aC
	}
	a9 = dw
	ba = dx
aD:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(k == 8) != 0 {
		goto aE
	}
	dI = a9
aF:
	hL = m.G1
	if hL == 0 {
		goto aG
	}
	bi = dI
	aA = ba
aH:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(k == 9) != 0 {
		goto aI
	}
	cb = bi
aJ:
	hU = m.G1
	if hU == 0 {
		eb = cb
		ec = T
		ed = aA
		ee = j
		goto aK
	}
	dT = cb
	dU = T
	dV = aA
aL:
	hV = m.G1
	if hV != 0 {
		goto aM
	}
	dW = 16939318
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
	bj = J
aR:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(k == 10) != 0 {
		goto aS
	}
	dX = o
aT:
	dY = dX
	cc = bj
aU:
	h1 = m.G1
	if h1 == 0 {
		goto aV
	}
	bn = dY
aW:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(k == 11) != 0 {
		goto aX
	}
	ea = bn
aY:
	eb = ea
	ec = g
	ed = cc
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
	bo = ed
	W = ee
j:
	ib = m.G1
	if ib == 0 {
		goto a1
	}
	bp = bo
a2:
	ic = m.G1
	if ic == 0 {
		goto a3
	}
	bq = O
a4:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(k == 12) != 0 {
		goto a5
	}
a6:
	cg = N
	ch = bq
	ci = V
	cj = bp
	ck = W
	cl = l
	cm = n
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
	cp = eH
	cq = ew
	bt = ex
	al = ey
	aE = eA
	cr = ez
	bu = eB
	bv = eC
	bw = eD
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
	cs = eQ - 48
	m.G0 = cs
	eR = *(*int32)(unsafe.Add(a, uint32(Q)))
	ct = 127
	cu = int32(uint32(eR)>>22) & ct
	aG = base.B2i32(cu != ct)
	bx = cu
	e = cs
	goto A
B:
	cv = eS
	goto C
D:
	cw = cv
	goto E
F:
	m.StepsLeft = b - 1
	eU = Fn3561(m, Q)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		s = Q
		t = aG
		u = bx
		v = bt
		w = al
		x = aE
		y = bu
		z = bv
		A = bw
		B = aF
		C = am
		D = an
		E = 0
		goto a
	}
	X = eU
	goto G
H:
	cx = Q + 16
	cy = 0
	if X < cy {
		bz = cy
		goto o
	}
	cz = X & 16777215
	eX = *(*int32)(unsafe.Add(a, _consts[64]))
	if eX <= cz {
		bz = 0
		goto o
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cz<<4)+uint32(_consts[65])))
	bz = eY
o:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	cA = 0
	cB = base.B2i32(eZ&32 == cA)
	if cB == cA {
		goto ba
	}
	bA = cx
bb:
	cC = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bB = cC
	Y = bA
	aH = cB
	d = bA + cC
	f = bz
	aI = 0
	goto I
ba:
	e0 = *(*int32)(unsafe.Add(a, uint32(cx)))
	bA = e0
	goto bb
J:
	Z = 0
	e2 = m.G1
	if e2 == 2 {
		goto bc
	}
	aJ = Z
	cD = Z
	cE = Z
	cF = Z
	cG = Z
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
	ap = cD
	aq = cE
	ar = cF
	aL = cG
bh:
	fn = m.G1
	if fn == 0 {
		goto bi
	}
	aM = aJ
bj:
	fo = m.G1
	cL = 0
	if base.B2i32(fo == cL)|base.B2i32(aK == cL) != 0 {
		goto bk
	}
	as = ap
bl:
	fr = m.G1
	if fr == 0 {
		goto bm
	}
	aa = aM
	cN = as
bn:
	fs = m.G1
	if fs == 0 {
		goto bo
	}
	aN = cN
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
	bD = aq
bt:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(aK == 2) != 0 {
		goto bu
	}
	bE = aa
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
		s = bB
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
	cD = fb
	cE = e8
	cF = e9
	cG = fa
	goto bd
k:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bI
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bF
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bH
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
	cH = fk - 16
	m.G0 = cH
	cI = aJ + 17
	cJ = 24
	if uint32(cJ) < uint32(cI) {
		goto bA
	}
	bC = cJ
bB:
	m.StepsLeft = b - 1
	fl = Fn4572(m, bC)
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = base.B2i32(fl == 0)
	aq = bC
	ar = cH
	aL = fm
	goto bh
bA:
	bC = cI
	goto bB
bi:
	if ap != 0 {
		aa = aJ
		cN = ap
		goto bn
	}
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cK
	aM = cK
	goto bj
bk:
	m.StepsLeft = b - 1
	fp = Fn4455(m, aM, aL, 5, aq)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		bF = aM
		bG = ap
		bH = aq
		bI = 0
		goto k
	}
	as = fp
	goto bl
bm:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(as+16))) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(as+12))) = cM
	cR = as
	goto by
bo:
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cO
	aN = cO
	goto bp
bq:
	m.StepsLeft = b - 1
	fu = Fn4455(m, aN, aL, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fv = m.G1
	if fv == cP {
		bF = aa
		bG = aN
		bH = aq
		bI = cP
		goto k
	}
	ab = fu
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = aa
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = 0
	bD = ab + 16
	goto bt
bu:
	cQ = 1
	m.StepsLeft = b - 1
	fy = Fn4610(m, aa, cQ)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == cQ {
		bF = aa
		bG = ab
		bH = bD
		bI = 2
		goto k
	}
	bE = fy
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(fB)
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
	aO = base.B2i32(uint32(d) <= uint32(Y))
	p = cU
	q = fO & 1
	goto M
bC:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	cU = base.B2i32(fQ&1 == 0)
	goto bD
N:
	if aO != 0 {
		cg = aO
		ch = Y
		ci = X
		cj = aH
		ck = al
		cl = am
		cm = an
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
	fU = Fn3602(m, r, d, f)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		s = P
		t = aP
		u = bJ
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
	aQ = aP
	goto V
W:
	if aQ != 0 {
		h = P
		ds = aQ
		b0 = av
		i = r
		dt = au
		goto aq
	}
	aR = base.B2i32(uint32(r) <= uint32(P))
	goto X
Y:
	if aR != 0 {
		cY = aR
		goto ac
	}
	aS = r - P
	goto Z
aa:
	m.StepsLeft = b - 1
	f0 = Fn7556(m, c, P, aS, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		s = P
		t = aS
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
	aT = r + cZ
	bK = d - r
	if uint32(d) < uint32(aT) {
		goto bE
	}
	bL = cZ
bF:
	if bL == 0 {
		goto bG
	}
	if uint32(aT) < uint32(d) {
		goto bH
	}
	c0 = d
bI:
	c1 = r
	c2 = bL
	c3 = r - c0
	aw = bK
	goto ae
bE:
	bL = bK
	goto bF
bG:
	N = P
	O = r
	V = aT
	bo = r
	W = bK
	goto j
bH:
	c0 = aT
	goto bI
ag:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f4
	aU = e + 20
	aV = e + 16
	goto ah
ai:
	bM = 0
	f6 = m.G1
	if f6 == 2 {
		goto bJ
	}
	S = aU
	aW = 13
	bN = 16914966
	aX = aV
	c6 = bM
	c7 = bM
bK:
	gh = m.G1
	if gh == 2 {
		goto bL
	}
	c8 = bM
bM:
	gp = m.G1
	if gp == 0 {
		goto bN
	}
	aY = c6
	H = c7
bO:
	gr = m.G1
	if gr == 0 {
		goto bP
	}
	bP = aW
	bQ = aY
bQ:
	gt = m.G1
	dd = 0
	if base.B2i32(gt == dd)|base.B2i32(c8 == dd) != 0 {
		goto bR
	}
	bR = bQ
bS:
	gw = m.G1
	if gw == 0 {
		goto bT
	}
bU:
	bS = bR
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
		t = aU
		u = ax
		v = aV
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
	aW = gc
	bN = gd
	aX = ge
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
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = bQ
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
	aY = base.B2i32(S == 0)
	H = c9
	goto bO
bP:
	if aY == 0 {
		goto bX
	}
	db = aY
bY:
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = S
	gs = 520
	*(*uint16)(unsafe.Add(a, uint32(H)+12)) = uint16(gs)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 4148
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = dc
	if S != 0 {
		goto bZ
	}
	bO = dc
b0:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bO
	bP = H + 4
	bQ = db
	goto bQ
bX:
	da = -1
	if aW <= 0 {
		bS = da
		goto q
	}
	db = da
	goto bY
bZ:
	bO = aW - 1
	goto b0
bR:
	m.StepsLeft = b - 1
	gu = Fn7436(m, bP, bN, aX)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto bW
	}
	bR = gu
	goto bS
bT:
	if S == 0 {
		bS = bR
		goto q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(gx))) = uint8(gy)
	goto bU
bV:
	m.G0 = H + 32
	de = bS
	goto r
ak:
	aZ = e + 20
	if aZ&3 == 0 {
		af = aZ
		goto c
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if gL == 0 {
		goto b1
	}
	a0 = e + 21
	if a0&3 == 0 {
		af = a0
		goto c
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if gM == 0 {
		ay = a0
		goto d
	}
	a1 = e + 22
	if a1&3 == 0 {
		af = a1
		goto c
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gN == 0 {
		ay = a1
		goto d
	}
	a2 = e + 23
	if a2&3 == 0 {
		af = a2
		goto c
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if gO == 0 {
		ay = a2
		goto d
	}
	bT = e + 24
	if bT&3 != 0 {
		ay = bT
		goto d
	}
	af = bT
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
	bU = dh + di
	dk = *(*int32)(unsafe.Add(a, uint32(bU)))
	dl = -2139062144
	if (16843008-dk|dk)&dl == dl {
		dg = dj
		dh = bU
		goto b2
	}
	dm = dj
	bV = bU
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 1
	do = dm + dn
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if gP != 0 {
		dm = do
		bV = bV + dn
		goto b3
	}
	ay = do
d:
	dp = ay - aZ
b4:
	a3 = e + 20
	ag = dp
	goto al
b1:
	dp = 0
	goto b4
am:
	m.StepsLeft = b - 1
	gR = Fn7556(m, c, a3, ag, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		s = ac
		t = a3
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
	a4 = ac + dr
	bW = ax + dr
	if bW != 0 {
		ac = a4
		c4 = a4
		ax = bW
		c5 = ag
		goto af
	}
	bX = a4
	bY = a4
	bZ = bW
	goto ap
ar:
	gW = *(*int32)(unsafe.Add(a, uint32(l)))
	L = b0 + i
	a5 = 16949216
	a6 = gW
	goto as
at:
	m.StepsLeft = b - 1
	gY = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, i, d, f)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		s = h
		t = L
		u = a5
		v = i
		w = a6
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
		g = a5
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
		bo = i
		W = j
		goto j
	}
	T = base.B2i32(uint32(i) <= uint32(h))
	goto aw
cd:
	o = h
	g = 16890723
	J = i
	goto b
b6:
	o = h
	g = 16910478
	J = i
	goto b
b7:
	o = h
	g = 16909498
	J = i
	goto b
ca:
	o = h
	g = 16783970
	J = i
	goto b
cb:
	o = h
	g = 16863611
	J = i
	goto b
b8:
	o = h
	g = 16799549
	J = i
	goto b
cc:
	o = h
	g = 16831908
	J = i
	goto b
b9:
	o = h
	g = 16846866
	J = i
	goto b
ax:
	if T != 0 {
		dw = h
		dx = i
		goto aB
	}
	a7 = i - h
	goto ay
az:
	m.StepsLeft = b - 1
	g4 = Fn7556(m, c, h, a7, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		s = h
		t = L
		u = T
		v = a7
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
	a8 = dy
l:
	a9 = a8
	ba = e + 34
	goto aD
ce:
	if uint32(j) <= 126 {
		goto ch
	}
	if !(uint32(j) <= 65535) {
		a8 = 16777323
		goto l
	}
ci:
	a8 = 16914952
	goto l
ch:
	if uint32(j) < 32 {
		goto ci
	}
	a8 = 16909064
	goto l
cf:
	dy = 16914966
	goto cg
aE:
	b1 = 0
	g8 = m.G1
	if g8 == 2 {
		goto cj
	}
	U = ba
	bb = 13
	b2 = a9
	bc = e
	dz = b1
	dA = b1
ck:
	hj = m.G1
	if hj == 2 {
		goto cl
	}
	dB = b1
cm:
	hq = m.G1
	if hq == 0 {
		goto cn
	}
	bd = dz
	I = dA
co:
	hs = m.G1
	if hs == 0 {
		goto cp
	}
	b4 = bb
	b5 = bd
cq:
	hu = m.G1
	dG = 0
	if base.B2i32(hu == dG)|base.B2i32(dB == dG) != 0 {
		goto cr
	}
	b6 = b5
cs:
	hx = m.G1
	if hx == 0 {
		goto ct
	}
cu:
	b7 = b6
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
		s = a9
		t = L
		u = T
		v = ba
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
	bb = he
	b2 = hf
	bc = hg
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
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = b5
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
	bd = base.B2i32(U == 0)
	I = dC
	goto co
cp:
	if bd == 0 {
		goto cx
	}
	dE = bd
cy:
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = U
	ht = 520
	*(*uint16)(unsafe.Add(a, uint32(I)+12)) = uint16(ht)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 4148
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = dF
	if U != 0 {
		goto cz
	}
	b3 = dF
cA:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b3
	b4 = I + 4
	b5 = dE
	goto cq
cx:
	dD = -1
	if bb <= 0 {
		b7 = dD
		goto s
	}
	dE = dD
	goto cy
cz:
	b3 = bb - 1
	goto cA
cr:
	m.StepsLeft = b - 1
	hv = Fn7436(m, b4, b2, bc)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto cw
	}
	b6 = hv
	goto cs
ct:
	if U == 0 {
		b7 = b6
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(hz)
	goto cu
cv:
	m.G0 = I + 32
	dH = b7
	goto t
aG:
	be = e + 34
	if be&3 == 0 {
		aj = be
		goto e
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if hM == 0 {
		goto cB
	}
	bf = e + 35
	if bf&3 == 0 {
		aj = bf
		goto e
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if hN == 0 {
		az = bf
		goto f
	}
	bg = e + 36
	if bg&3 == 0 {
		aj = bg
		goto e
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if hO == 0 {
		az = bg
		goto f
	}
	bh = e + 37
	if bh&3 == 0 {
		aj = bh
		goto e
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if hP == 0 {
		az = bh
		goto f
	}
	b8 = e + 38
	if b8&3 != 0 {
		az = b8
		goto f
	}
	aj = b8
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
	b9 = dK + dL
	dN = *(*int32)(unsafe.Add(a, uint32(b9)))
	dO = -2139062144
	if (16843008-dN|dN)&dO == dO {
		dJ = dM
		dK = b9
		goto cC
	}
	dP = dM
	ca = b9
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = 1
	dR = dP + dQ
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if hQ != 0 {
		dP = dR
		ca = ca + dQ
		goto cD
	}
	az = dR
f:
	dS = az - be
cE:
	bi = e + 34
	aA = dS
	goto aH
cB:
	dS = 0
	goto cE
aI:
	m.StepsLeft = b - 1
	hS = Fn7558(m, c, bi, aA)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		s = bi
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
	cb = hS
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
		cc = J
		goto aU
	}
	bj = J - o
	goto aR
aS:
	m.StepsLeft = b - 1
	hZ = Fn7556(m, c, o, bj, 0)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		s = o
		t = L
		u = g
		v = bj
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
	bk = g + 1
	if bk&3 == 0 {
		ak = bk
		goto g
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if h3 == 0 {
		aC = bk
		goto h
	}
	bl = g + 2
	if bl&3 == 0 {
		ak = bl
		goto g
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if h4 == 0 {
		aC = bl
		goto h
	}
	dZ = 3
	bm = g + dZ
	if bm&dZ == 0 {
		ak = bm
		goto g
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if h5 == 0 {
		aC = bm
		goto h
	}
	cd = g + 4
	if cd&3 != 0 {
		aC = cd
		goto h
	}
	ak = cd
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
	ce = d1 + d2
	d4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	d5 = -2139062144
	if (16843008-d4|d4)&d5 == d5 {
		d0 = d3
		d1 = ce
		goto cG
	}
	d6 = d3
	cf = ce
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = 1
	d8 = d6 + d7
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if h6 != 0 {
		d6 = d8
		cf = cf + d7
		goto cH
	}
	aC = d8
h:
	d9 = aC - g
cI:
	bn = d9
	goto aW
cF:
	d9 = 0
	goto cI
aX:
	m.StepsLeft = b - 1
	h8 = Fn7556(m, c, g, bn, 0)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		s = bn
		t = L
		u = g
		v = cc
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
		aP = O
		bJ = V
		cW = eg
		au = W
		goto P
	}
	bp = eg
	goto a2
a3:
	if uint32(O) <= uint32(N) {
		cg = N
		ch = O
		ci = V
		cj = bp
		ck = W
		cl = l
		cm = n
		goto n
	}
	bq = O - N
	goto a4
a5:
	m.StepsLeft = b - 1
	ie = Fn7556(m, c, N, bq, 0)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		s = N
		t = bq
		u = V
		v = bp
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
	br = eh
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
	cn = base.B2i32(R == 0)
cO:
	ix = m.G1
	iy = m.G1
	if iy != 0 {
		goto cP
	}
	if cn != 0 {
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
	co = 0
	iz = m.G1
	if base.B2i32(iz == co)|base.B2i32(aD == co) != 0 {
		goto cT
	}
	en = co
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
		s = cg
		t = ch
		u = ci
		v = cj
		w = ck
		x = c
		y = d
		z = f
		A = p
		B = q
		C = cl
		D = cm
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
	br = io
	goto cK
i:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = bs
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = R
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = br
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
	cn = ei
	goto cO
cP:
	el = cn
	goto cQ
cR:
	em = ix
	goto cS
cT:
	en = em
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn7557(m, R)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		bs = 0
		goto i
	}
	goto cW
cX:
	m.StepsLeft = b - 1
	iC = Fn3583(m, br)
	a = m.M
	b = m.StepsLeft
	eo = 1
	iD = m.G1
	if iD == eo {
		bs = eo
		goto i
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn3589(m, R, br)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		bs = 2
		goto i
	}
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn4096(m, R)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		bs = 3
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
func Fn7996(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, fo, fp, fq, fr, fs, E, ft, fu, fv, fw, fx, fy, bd, s, be int32
	var cs, ct, cu, fz, fA, fB, fC, fD, fE, fF, c, fG, fH, cv, cw, cx int32
	var cy, F, N, l, n, fI, cz, cA, fJ, fK, fL, fM, fN, cB, fO, fP int32
	var ae, cC, fQ, bf, fR, fS, fT, fU, fV, fW, fX, fY, cD, fZ, f0, bg int32
	var f1, cE, f2, f3, bh, f4, f5, f6, f7, f8, f9, cF, ga, gb, gc, cG int32
	var gd, O, ge, gf, gg, cH, gh, af, ag, gi, cI, gj, gk, gl, gm, gn int32
	var ah, gp, gq, gr, gs, ai, bi, bj, cJ, gt, gu, gv, gw, gx, gy, gz int32
	var cK, gA, gB, bk, gC, cL, gD, gE, cM, gF, gG, gH, gI, gJ, gK, gL int32
	var aj, gM, gN, gO, cN, cO, gP, o, gQ, cP, P, x, gR, cQ, gS, gT int32
	var gU, ak, gV, cR, bl, gW, gX, gY, gZ, g0, g1, cS, g2, g3, Q, R int32
	var g4, g5, g6, g7, g8, g9, ha, bm, hb, cT, hc, cU, cV, hd, he, bn int32
	var hf, al, hg, hh, bo, hi, hj, cW, hk, cX, hl, cY, cZ, c0, hm, hn int32
	var ho, hp, hq, hr, c1, hs, ht, hu, bp, hv, c2, p, bq, hw, am, hx int32
	var c3, hy, br, bs, hz, hA, S, hB, hC, hD, k, hE, an, hF, c4, hG int32
	var ao, T, hH, bt, hI, hJ, hK, hL, hM, G, hN, hO, hP, hQ, hR, hS int32
	var bu, ap, aq, ar, c5, c6, hT, hU, hV, hW, hX, hY, hZ, bv, h0, h1 int32
	var bw, c7, h2, h3, h4, as, at, bx, h5, c8, c9, h6, h7, v, h8, h9 int32
	var da, au, av, by, ia, db, dc, dd, ib, de, df, dg, dh, ic, di, id int32
	var ie, dj, dk, dl, dm, ig, ih, ii, ij, ik, il, H, im, in, io, dn int32
	var ip, j, iq, do, ir, is, it, iu, iv, dp, iw, ix, aw, dq, iy, bz int32
	var iz, iA, iB, iC, iD, iE, iF, iG, dr, iH, iI, bA, iJ, ds, iK, iL int32
	var bB, iM, iN, iO, iP, iQ, iR, dt, iS, iT, iU, du, iV, ax, iW, iX int32
	var dv, ay, iY, dw, iZ, i0, i1, i2, i3, dx, i4, i5, w, az, i6, i7 int32
	var i8, i9, ja, jb, jc, U, jd, bC, je, jf, dy, dz, dA, bD, jg, dB int32
	var jh, ji, jj, dC, jk, jl, jm, jn, jo, jp, jq, aA, jr, js, jt, ju int32
	var jv, jw, dD, jx, jy, jz, jA, jB, aB, jC, bE, bF, jD, jE, bG, jF int32
	var aC, jG, dE, jH, bH, bI, jI, jJ, V, jK, jL, jM, jN, jO, jP, jQ int32
	var jR, aD, jS, jT, jU, jV, jW, jX, jY, jZ, dF, j0, j1, j2, j3, j4 int32
	var j5, j6, dG, j7, j8, j9, ka, kb, dH, kc, dI, kd, aE, ke, bJ, kf int32
	var kg, kh, ki, kj, bK, kk, kl, km, aF, dJ, dK, kn, ko, kp, kq, kr int32
	var ks, kt, dL, ku, dM, aG, y, kv, dN, bL, bM, bN, kw, dO, kx, ky int32
	var aH, kz, kA, dP, dQ, dR, kB, dS, kC, dT, kD, kE, kF, kG, kH, kI int32
	var bO, kJ, kK, kL, dU, kM, W, kN, dV, kO, aI, X, kP, dW, kQ, kR int32
	var kS, kT, kU, dX, kV, kW, aJ, dY, kX, bP, kY, kZ, k0, k1, k2, k3 int32
	var k4, k5, dZ, k6, k7, bQ, k8, d0, k9, la, bR, lb, lc, ld, le, lf int32
	var lg, d1, lh, li, lj, d2, lk, aK, ll, lm, ln, Y, lo, lp, bS, Z int32
	var aL, aM, lq, I, lr, ls, lt, lu, lv, aa, lw, lx, ly, lz, lA, t int32
	var bT, d3, d4, bU, lB, lC, lD, lE, lF, lG, lH, bV, lI, d5, aN, z int32
	var lJ, d6, lK, d7, lL, d8, aO, aP, bW, lM, d9, ea, bX, aQ, lN, eb int32
	var bY, lO, ec, lP, lQ, bZ, lR, lS, ed, lT, ee, ef, eg, eh, b0, lU int32
	var lV, aR, ei, ej, ek, el, lW, lX, em, lY, en, lZ, eo, ep, eq, er int32
	var es, et, l2, l3, l4, l5, l6, l7, ab, l8, l9, ma, b1, mb, aS, mc int32
	var eu, aT, aU, q, r, md, me, aV, mf, aW, mg, b2, mh, mi, mj, mk int32
	var ml, b3, mm, mn, mo, aX, ev, ew, mp, mq, mr, ms, mt, mu, mv, ex int32
	var mw, ey, aY, A, mx, ez, b4, b5, b6, my, eA, mz, mA, aZ, mB, mC int32
	var eB, eC, eD, mD, eE, mE, eF, mF, mG, mH, mI, mJ, mK, b7, mL, mM int32
	var mN, eG, mO, B, mP, eH, mQ, a0, ac, mR, eI, mS, mT, mU, mV, mW int32
	var eJ, mX, mY, a1, eK, mZ, b8, m0, m1, m2, m3, m4, m5, m6, m7, eL int32
	var m8, m9, b9, na, eM, nb, nc, ca, nd, ne, nf, ng, nh, ni, eN, nj int32
	var nk, nl, eO, nm, a2, nn, no, np, C, nq, nr, J, ns, cb, eP, eQ int32
	var eR, u, cc, cd, nt, nu, nv, D, nw, nx, a3, ny, a4, nz, ad, nA int32
	var nB, nC, nD, nE, a5, nF, nG, nH, nI, a6, eS, eT, eU, nJ, nK, nL int32
	var nM, nN, nO, nP, eV, nQ, nR, ce, eW, eX, eY, eZ, e0, nS, a7, nT int32
	var e1, a8, e2, a9, nU, e3, nV, e4, e5, e6, e7, e8, nW, cf, cg, nX int32
	var e9, nY, nZ, n0, n1, n2, n3, n4, n5, ba, n6, n7, n8, n9, fa, oa int32
	var fb, bb, ob, oc, od, oe, bc, of, og, ch, oh, fc, oi, fd, ci, fe int32
	var ff, fg, fh, oj, cj, ck, cl, cm, cn, ok, co, ol, om, on, oo, op int32
	var fi, oq, or, fj, fk, os, ot, ou, ov, ow, ox, oy, fl, oz, oA, cp int32
	var oB, cq, cr, oC, fm, oD, oE, oF, oG, oH, oI, oJ, oK, fn, oL, oM int32
	var oN, oO, oP, d, e, f, g, h, i, oQ, oR, oS, oT, oU, oV, K int32
	var oW, oX, oY int32
	_, _ = jj, nr
	L = 0
	fo = m.G1
	if fo == 2 {
		goto I
	}
	bd = l0
	s = l1
	be = L
	cs = L
	ct = L
	cu = L
J:
	fz = m.G1
	if fz == 2 {
		goto K
	}
	c = L
L:
	fG = m.G1
	if fG == 0 {
		goto M
	}
	F = bd
	N = cs
	l = ct
	n = cu
N:
	fI = m.G1
	cz = 0
	if base.B2i32(fI == cz)|base.B2i32(c == cz) != 0 {
		goto O
	}
	O = be
P:
	ge = m.G1
	if ge == 0 {
		goto Q
	}
	af = F
	ag = N
R:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(c == 1) != 0 {
		goto S
	}
	o = af
T:
	gQ = m.G1
	if gQ == 0 {
		goto U
	}
	P = O
	x = ag
V:
	gR = m.G1
	if P != 0 {
		goto W
	}
	cQ = 1
X:
	if cQ == 0 {
		p = P
		bq = x
		goto i
	}
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(c == 2) != 0 {
		goto Y
	}
	ak = P
Z:
	gV = m.G1
	if gV == 0 {
		goto aa
	}
	bl = ak
ab:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(c == 3) != 0 {
		goto ac
	}
	c2 = x
ad:
	p = bl
	bq = c2
i:
	hw = m.G1
	if hw != 0 {
		goto ae
	}
	am = base.B2i32(o == 0)
af:
	hx = m.G1
	if hx == 0 {
		goto ag
	}
	bs = am
ah:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(c == 4) != 0 {
		goto ai
	}
aj:
	S = bs
c:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(c == 5) != 0 {
		goto ak
	}
	k = S
al:
	hE = m.G1
	if hE != 0 {
		goto am
	}
	an = base.B2i32(s == 0)
an:
	hF = m.G1
	if hF == 0 {
		goto ao
	}
	ao = an
	T = s
ap:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(c == 6) != 0 {
		goto aq
	}
	j = ao
ar:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(c == 7) != 0 {
		goto as
	}
	ax = T
at:
	iW = m.G1
	if iW == 0 {
		goto au
	}
	ay = ax
av:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(c == 8) != 0 {
		goto aw
	}
ax:
	jB = m.G1
	if jB == 0 {
		goto ay
	}
	aB = ay
az:
	jC = m.G1
	if jC == 0 {
		goto aA
	}
	bF = aB
aB:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 9) != 0 {
		goto aC
	}
aD:
	bG = bF
j:
	jF = m.G1
	if jF != 0 {
		goto aE
	}
	aC = base.B2i32(j == 0)
aF:
	jG = m.G1
	if jG == 0 {
		goto aG
	}
	bI = aC
aH:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(c == 10) != 0 {
		goto aI
	}
aJ:
	V = bI
d:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(c == 11) != 0 {
		goto aK
	}
	dI = V
aL:
	kd = m.G1
	if kd == 0 {
		goto aM
	}
	aE = dI
aN:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(c == 12) != 0 {
		goto aO
	}
	W = aE
aP:
	kN = m.G1
	if kN == 0 {
		goto aQ
	}
	aI = p
	X = n
aR:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(c == 13) != 0 {
		goto aS
	}
	aK = aI
aT:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(c == 14) != 0 {
		goto aU
	}
	Y = aK
aV:
	lo = m.G1
	if lo == 0 {
		goto aW
	}
	Z = W
	aL = Y
	aM = X
aX:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(c == 15) != 0 {
		goto aY
	}
	aS = k
aZ:
	mc = m.G1
	if mc == 0 {
		goto a0
	}
	eu = j
	aT = Z
	aU = aL
	q = aS
	r = aM
a1:
	md = m.G1
	if md == 0 {
		goto a2
	}
	aV = eu
a3:
	mf = m.G1
	if mf == 0 {
		goto a4
	}
	aW = aV
a5:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(c == 16) != 0 {
		goto a6
	}
	B = aT
a7:
	mP = m.G1
	if mP == 0 {
		goto a8
	}
	a0 = aW
	ac = aU
a9:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(c == 17) != 0 {
		goto ba
	}
	a2 = a0
bb:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(c == 18) != 0 {
		goto bc
	}
	C = ac
bd:
	nq = m.G1
	if nq == 0 {
		goto be
	}
	eP = a2
	eQ = B
	eR = C
bf:
	u = eP
	cc = eQ
	cd = eR
bg:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(c == 19) != 0 {
		goto bh
	}
	D = cd
bi:
	nw = m.G1
	if nw == 0 {
		goto bj
	}
	a3 = cc
bk:
	ny = m.G1
	if ny == 0 {
		goto bl
	}
	a4 = a3
bm:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(c == 20) != 0 {
		goto bn
	}
bo:
	fa = a4
bp:
	oa = m.G1
	if oa == 0 {
		goto bq
	}
	bb = fa
br:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(c == 21) != 0 {
		goto bs
	}
bt:
	od = m.G1
	if od == 0 {
		goto bu
	}
	fd = u
bv:
	ci = fd
	fe = bb
	ff = D
	fg = q
	fh = r
bw:
	oj = m.G1
	if oj == 0 {
		goto bx
	}
	cj = ci
	ck = fe
	cl = ff
	cm = fg
	cn = fh
k:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(c == 22) != 0 {
		goto by
	}
bz:
	oP = m.G1
	if oP == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 24
	fs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(E)))
	fu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bd = ft
	s = fy
	be = fu
	cs = fv
	ct = fw
	cu = fx
	goto J
a:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = i
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 4
	oV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = h
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 24
	m.StepsLeft = b
	return 0
K:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	c = fF
	goto L
M:
	fH = m.G0
	cv = 16
	cw = fH - cv
	m.G0 = cw
	cx = bd & -2
	cy = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	F = cy
	N = cy + cv
	l = cw
	n = cx
	goto N
O:
	cA = 0
	fJ = m.G1
	if fJ == 2 {
		goto bB
	}
	ae = F
	cC = cA
bC:
	fQ = m.G1
	if fQ != 0 {
		goto bD
	}
	bf = 0
bE:
	fR = m.G1
	fS = m.G1
	if fS == 2 {
		goto bF
	}
	cD = cA
bG:
	if base.B2i32(fR == 0)|base.B2i32(cD == 0) != 0 {
		goto bH
	}
	bg = ae
bI:
	f1 = m.G1
	if f1 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gd = m.G1
	if gd == 1 {
		d = F
		e = s
		f = be
		g = N
		h = n
		i = 0
		goto a
	}
	O = cG
	goto P
bK:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ae
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bf
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 8
	cG = 0
	goto l
bB:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 8
	fN = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(cB)))
	fP = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ae = fO
	cC = fP
	goto bC
bD:
	bf = cC
	goto bE
bF:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cD = fY
	goto bG
bH:
	m.StepsLeft = b - 1
	fZ = Fn3561(m, ae)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bK
	}
	bg = fZ
	goto bI
bJ:
	if bg < 0 {
		bh = bf
		goto m
	}
	cE = bg & 16777215
	f2 = *(*int32)(unsafe.Add(a, _consts[64]))
	if f2 <= cE {
		bh = 0
		goto m
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cE<<4)+uint32(_consts[65])))
	bh = f3
m:
	cG = bh
	goto l
Q:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if gf&32 != 0 {
		goto bL
	}
	cH = N
bM:
	gh = *(*int32)(unsafe.Add(a, uint32(F+12)))
	af = gh
	ag = cH
	goto R
bL:
	gg = *(*int32)(unsafe.Add(a, uint32(N)))
	cH = gg
	goto bM
S:
	cI = 0
	gj = m.G1
	if gj == 2 {
		goto bN
	}
	ai = ag
	bi = af
	bj = O
	cJ = cI
bO:
	gt = m.G1
	if gt == 2 {
		goto bP
	}
	cK = cI
bQ:
	gA = m.G1
	if gA == 0 {
		goto bR
	}
	bk = cJ
bS:
	gC = m.G1
	cL = 0
	if base.B2i32(gC == cL)|base.B2i32(cK == cL) != 0 {
		goto bT
	}
	cM = ai
bU:
	gF = m.G1
	if gF == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cO = 1
	gP = m.G1
	if gP == cO {
		d = af
		e = s
		f = O
		g = ag
		h = n
		i = cO
		goto a
	}
	o = cN
	goto T
bN:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(ah)))
	gq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = gp
	bi = gq
	bj = gr
	cJ = gs
	goto bO
bW:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bk
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	cN = 0
	goto n
bP:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cK = gz
	goto bQ
bR:
	gB = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = gB
	goto bS
bT:
	m.StepsLeft = b - 1
	gD = Fn7520(m, bk, ai, bi, bj)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bW
	}
	cM = gD
	goto bU
bV:
	cN = cM
	goto n
U:
	cP = *(*int32)(unsafe.Add(a, _consts[44]))
	P = base.B2i32(cP == O)
	x = cP
	goto V
W:
	cQ = gR
	goto X
Y:
	m.StepsLeft = b - 1
	gT = Fn7924(m, o, 0)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		d = o
		e = s
		f = P
		g = x
		h = n
		i = 2
		goto a
	}
	ak = gT
	goto Z
aa:
	cR = base.B2i32(ak == 0)
	if ak == 0 {
		p = cR
		bq = x
		goto i
	}
	bl = cR
	goto ab
ac:
	gX = m.G1
	if gX == 2 {
		goto bX
	}
	Q = o
	R = x
bY:
	g4 = m.G1
	if g4 == 2 {
		goto bZ
	}
	bm = 0
b0:
	hb = m.G1
	if R != 0 {
		goto b1
	}
	cT = 1
b2:
	if cT != 0 {
		goto b3
	}
	al = Q
b4:
	hg = m.G1
	if hg == 0 {
		goto b5
	}
	bo = R
b6:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(bm == 1) != 0 {
		goto b7
	}
	cX = al
b8:
	hl = m.G1
	if hl == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hv = m.G1
	if hv == 1 {
		d = o
		e = s
		f = bl
		g = x
		h = n
		i = 3
		goto a
	}
	c2 = bp
	goto ad
bX:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 8
	g1 = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(cS)))
	g3 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	Q = g2
	R = g3
	goto bY
o:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = c0
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = cY
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = cZ
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 8
	bp = 0
	goto e
bZ:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	bm = ha
	goto b0
b1:
	cT = hb
	goto b2
b3:
	hc = m.G1
	cU = 0
	if base.B2i32(hc == cU)|base.B2i32(bm == cU) != 0 {
		goto ca
	}
	bn = Q
cb:
	hf = m.G1
	if hf == 0 {
		goto cc
	}
	al = bn
	goto b4
ca:
	cV = 0
	m.StepsLeft = b - 1
	hd = Fn3590(m, Q, cV)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		cY = Q
		cZ = R
		c0 = cV
		goto o
	}
	bn = hd
	goto cb
cc:
	bp = bn
	goto e
b5:
	hh = *(*int32)(unsafe.Add(a, uint32(R+68)))
	bo = hh & 16777215
	goto b6
b7:
	m.StepsLeft = b - 1
	hj = Fn3590(m, al, bo)
	a = m.M
	b = m.StepsLeft
	cW = 1
	hk = m.G1
	if hk == cW {
		cY = al
		cZ = bo
		c0 = cW
		goto o
	}
	cX = hj
	goto b8
b9:
	bp = cX
	goto e
ae:
	am = bq
	goto af
ag:
	if am != 0 {
		S = am
		goto c
	}
	c3 = o & 3
	if c3 != 0 {
		S = c3
		goto c
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	br = hy & 8
	if br != 0 {
		S = br
		goto c
	}
	bs = br
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8424(m, o)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		d = o
		e = s
		f = p
		g = bs
		h = n
		i = 4
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	hC = Fn7519(m, o)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		d = o
		e = s
		f = p
		g = S
		h = n
		i = 5
		goto a
	}
	k = hC
	goto al
am:
	an = o
	goto an
ao:
	if an != 0 {
		eu = an
		aT = s
		aU = p
		q = k
		r = n
		goto a1
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c4
	hG = *(*int32)(unsafe.Add(a, _consts[32]))
	ao = c4
	T = hG
	goto ap
aq:
	bt = 0
	hI = m.G1
	if hI == 2 {
		goto cd
	}
	bu = ao
	ap = T
	aq = 20
	ar = 24
	c5 = bt
	c6 = bt
ce:
	hT = m.G1
	if hT == 2 {
		goto cf
	}
	bv = bt
cg:
	h0 = m.G1
	if h0 == 0 {
		goto ch
	}
	as = bu
	at = c5
	bx = c6
ci:
	h5 = m.G1
	c8 = 0
	if base.B2i32(h5 == c8)|base.B2i32(bv == c8) != 0 {
		goto cj
	}
	v = as
ck:
	h8 = m.G1
	h9 = m.G1
	if h9 != 0 {
		goto cl
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if v&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au&31 != 26 {
		goto f
	}
	if au&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au & -131078
	dc = au
	dd = da
cm:
	ib = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	de = dc
	df = dd
	dg = base.B2i32(ib&64 == 0)
cn:
	if dg != 0 {
		goto co
	}
	dh = 1
cp:
	if dh != 0 {
		goto cq
	}
cr:
	ie = m.G1
	if ie == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ip = m.G1
	if ip == 1 {
		d = ao
		e = T
		f = p
		g = k
		h = n
		i = 6
		goto a
	}
	j = dn
	goto ar
cd:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 24
	hM = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(G)))
	hO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bu = hN
	ap = hS
	aq = hO
	ar = hP
	c5 = hQ
	c6 = hR
	goto ce
q:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = dm
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(H))) = dj
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bx
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 24
	dn = 0
	goto p
cf:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	bv = hZ
	goto cg
ch:
	h1 = m.G0
	bw = h1 - 16
	m.G0 = bw
	c7 = 12
	h2 = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2+c7)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3+328)))
	as = h4
	at = bw
	bx = bw + c7
	goto ci
cj:
	c9 = 1
	m.StepsLeft = b - 1
	h6 = Fn4453(m, as, ap, aq, c9, ar, bx)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == c9 {
		dj = as
		dk = aq
		dl = ar
		dm = 0
		goto q
	}
	v = h6
	goto ck
cl:
	de = aq
	df = ar
	dg = ap
	goto cn
f:
	av = int32(uint32(da-12) >> 2)
	by = 127
	ia = base.B2i32(uint32(av) < uint32(by))
	if uint32(av) < uint32(by) {
		goto ct
	}
	db = by
cu:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = db<<19 | 1610612736
	dc = ia
	dd = av
	goto cm
ct:
	db = av
	goto cu
co:
	dh = h8
	goto cp
cq:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(bv == 1) != 0 {
		goto cv
	}
cw:
	goto cr
cv:
	m.StepsLeft = b - 1
	Fn4454(m, v)
	a = m.M
	b = m.StepsLeft
	di = 1
	id = m.G1
	if id == di {
		dj = v
		dk = de
		dl = df
		dm = di
		goto q
	}
	goto cw
cs:
	m.G0 = at + 16
	dn = v
	goto p
as:
	do = 0
	ir = m.G1
	if ir == 2 {
		goto cx
	}
	aw = k
	dq = do
cy:
	iy = m.G1
	if iy != 0 {
		goto cz
	}
	bz = 0
cA:
	iz = m.G1
	iA = m.G1
	if iA == 2 {
		goto cB
	}
	dr = do
cC:
	if base.B2i32(iz == 0)|base.B2i32(dr == 0) != 0 {
		goto cD
	}
	bA = aw
cE:
	iJ = m.G1
	if iJ == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iV = m.G1
	if iV == 1 {
		d = j
		e = T
		f = p
		g = k
		h = n
		i = 7
		goto a
	}
	ax = du
	goto at
cG:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = 0
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aw
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = bz
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 8
	du = 0
	goto r
cx:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 8
	iv = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(dp)))
	ix = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	aw = iw
	dq = ix
	goto cy
cz:
	bz = dq
	goto cA
cB:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	dr = iG
	goto cC
cD:
	m.StepsLeft = b - 1
	iH = Fn3561(m, aw)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		goto cG
	}
	bA = iH
	goto cE
cF:
	if bA < 0 {
		bB = bz
		goto s
	}
	ds = bA & 16777215
	iK = *(*int32)(unsafe.Add(a, _consts[64]))
	if iK <= ds {
		bB = 0
		goto s
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ds<<4)+uint32(_consts[65])))
	bB = iL
s:
	du = bB
	goto r
au:
	if ax == 0 {
		goto cH
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ax+68)))
	dv = iX & 16777215
cI:
	ay = dv
	goto av
cH:
	dv = 0
	goto cI
aw:
	dw = 0
	iZ = m.G1
	if iZ == 2 {
		goto cJ
	}
	w = j
	az = ay
cK:
	i6 = m.G1
	if i6 == 2 {
		goto cL
	}
	U = dw
cM:
	jd = m.G1
	if jd != 0 {
		goto cN
	}
	bC = base.B2i32(w == 0)
cO:
	je = m.G1
	jf = m.G1
	if jf != 0 {
		goto cP
	}
	if bC != 0 {
		goto g
	}
	if w&3 != 0 {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(w)))
	if dy&2048 != 0 {
		goto g
	}
	dz = base.B2i32(dy&16415 != 16389)
cQ:
	if dz != 0 {
		goto cR
	}
	dA = 1
cS:
	bD = 0
	jg = m.G1
	if base.B2i32(jg == bD)|base.B2i32(U == bD) != 0 {
		goto cT
	}
	dB = bD
cU:
	if dB != 0 {
		goto cV
	}
cW:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(U == 1) != 0 {
		goto cX
	}
cY:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(U == 2) != 0 {
		goto cZ
	}
c0:
	jn = m.G1
	if jn == 0 {
		goto t
	}
g:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(U == 3) != 0 {
		goto c1
	}
c2:
	jq = m.G1
	if jq == 0 {
		goto c3
	}
t:
	jA = m.G1
	if jA == 1 {
		d = j
		e = ay
		f = p
		g = k
		h = n
		i = 8
		goto a
	}
	goto ax
cJ:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 8
	i3 = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	i5 = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	w = i4
	az = i5
	goto cK
b:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = aA
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = w
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = az
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 8
	goto t
cL:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	U = jc
	goto cM
cN:
	bC = dw
	goto cO
cP:
	dz = bC
	goto cQ
cR:
	dA = je
	goto cS
cT:
	dB = dA
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn7557(m, w)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		aA = 0
		goto b
	}
	goto cW
cX:
	m.StepsLeft = b - 1
	jj = Fn3583(m, az)
	a = m.M
	b = m.StepsLeft
	dC = 1
	jk = m.G1
	if jk == dC {
		aA = dC
		goto b
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn3589(m, w, az)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		aA = 2
		goto b
	}
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn4096(m, w)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		aA = 3
		goto b
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(j+16))) = k
	aB = base.B2i32(k == 0)
	goto az
aA:
	if aB != 0 {
		bG = aB
		goto j
	}
	bE = k & 3
	if bE != 0 {
		bG = bE
		goto j
	}
	bF = bE
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4460(m, j, k)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		d = j
		e = bF
		f = p
		g = k
		h = n
		i = 9
		goto a
	}
	goto aD
aE:
	aC = bG
	goto aF
aG:
	if aC != 0 {
		V = aC
		goto d
	}
	dE = j & 3
	if dE != 0 {
		V = dE
		goto d
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bH = jH & 8
	if bH != 0 {
		V = bH
		goto d
	}
	bI = bH
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn8424(m, j)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		d = j
		e = bI
		f = p
		g = k
		h = n
		i = 10
		goto a
	}
	goto aJ
aK:
	jL = m.G1
	if jL == 2 {
		goto c4
	}
	aD = j
c5:
	jS = m.G1
	jT = m.G1
	if jT == 2 {
		goto c6
	}
	dF = 0
c7:
	if base.B2i32(jS == 0)|base.B2i32(dF == 0) != 0 {
		goto c8
	}
c9:
	j1 = m.G1
	if j1 == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kc = m.G1
	if kc == 1 {
		d = j
		e = V
		f = p
		g = k
		h = n
		i = 11
		goto a
	}
	dI = dH
	goto aL
c4:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	aD = jR
	goto c5
db:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	dG = 4
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + dG
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = aD
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + dG
	dH = 0
	goto u
c6:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	dF = jZ
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn6623(m, aD)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		goto db
	}
	goto c9
da:
	dH = aD
	goto u
aM:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	aE = l + 12
	goto aN
aO:
	bJ = 0
	kf = m.G1
	if kf == 2 {
		goto dc
	}
	aF = aE
	dJ = bJ
	dK = bJ
dd:
	kn = m.G1
	if kn == 2 {
		goto de
	}
	dL = bJ
df:
	ku = m.G1
	if ku == 0 {
		goto dg
	}
	aG = dJ
	y = dK
dh:
	kv = m.G1
	if kv == 0 {
		goto di
	}
	bN = aG
dj:
	kw = m.G1
	dO = 0
	if base.B2i32(kw == dO)|base.B2i32(dL == dO) != 0 {
		goto dk
	}
	aH = y
dl:
	kz = m.G1
	if kz == 0 {
		goto dm
	}
	dP = bN
dn:
	dQ = dP
	dR = aH
do:
	kB = m.G1
	if kB == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kM = m.G1
	if kM == 1 {
		d = j
		e = aE
		f = p
		g = k
		h = n
		i = 12
		goto a
	}
	W = dU
	goto aP
dc:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 12
	kj = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(bK)))
	kl = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	km = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	aF = kk
	dJ = km
	dK = kl
	goto dd
dq:
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = 0
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 4
	kI = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aF
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bN
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 12
	dU = 0
	goto v
de:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	dL = kt
	goto df
dg:
	dM = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = base.B2i32(dM == 0)
	y = dM
	goto dh
di:
	if aG != 0 {
		bM = aG
		goto w
	}
	dN = y & 3
	if dN != 0 {
		bM = dN
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if bL&31 == 5 {
		dQ = bL
		dR = y
		goto do
	}
	bM = bL
w:
	bN = bM
	goto dj
dk:
	m.StepsLeft = b - 1
	kx = Fn6087(m, y, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		goto dq
	}
	aH = kx
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	kA = *(*int32)(unsafe.Add(a, uint32(aH)))
	dP = kA
	goto dn
dp:
	dS = dR + 16
	if dQ&8192 != 0 {
		goto dr
	}
	dT = dS
ds:
	dU = dT
	goto v
dr:
	kC = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = kC
	goto ds
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(dV+12)))
	aI = dV
	X = kO
	goto aR
aS:
	dW = 0
	kQ = m.G1
	if kQ == 2 {
		goto dt
	}
	aJ = aI
	dY = dW
du:
	kX = m.G1
	if kX != 0 {
		goto dv
	}
	bP = 0
dw:
	kY = m.G1
	kZ = m.G1
	if kZ == 2 {
		goto dx
	}
	dZ = dW
dy:
	if base.B2i32(kY == 0)|base.B2i32(dZ == 0) != 0 {
		goto dz
	}
	bQ = aJ
dA:
	k8 = m.G1
	if k8 == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lk = m.G1
	if lk == 1 {
		d = j
		e = W
		f = aI
		g = k
		h = X
		i = 13
		goto a
	}
	aK = d2
	goto aT
dC:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = 0
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = aJ
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = bP
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 8
	d2 = 0
	goto x
dt:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 8
	kU = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(dX)))
	kW = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	aJ = kV
	dY = kW
	goto du
dv:
	bP = dY
	goto dw
dx:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	dZ = k5
	goto dy
dz:
	m.StepsLeft = b - 1
	k6 = Fn3561(m, aJ)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		goto dC
	}
	bQ = k6
	goto dA
dB:
	if bQ < 0 {
		bR = bP
		goto y
	}
	d0 = bQ & 16777215
	k9 = *(*int32)(unsafe.Add(a, _consts[64]))
	if k9 <= d0 {
		bR = 0
		goto y
	}
	la = *(*int32)(unsafe.Add(a, uint32(d0<<4)+uint32(_consts[65])))
	bR = la
y:
	d2 = bR
	goto x
aU:
	m.StepsLeft = b - 1
	lm = Fn7928(m, W, X, aK, 65279)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		d = j
		e = W
		f = aK
		g = k
		h = X
		i = 14
		goto a
	}
	Y = lm
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	lp = base.B2i32(Y < 0)
	if Y < 0 {
		goto dD
	}
	bS = Y
dE:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = bS
	Z = j + 12
	aL = bS
	aM = lp
	goto aX
dD:
	bS = 14
	goto dE
aY:
	I = 0
	lr = m.G1
	if lr == 2 {
		goto dF
	}
	t = k
	bT = I
	d3 = I
	d4 = I
	bU = I
dG:
	lB = m.G1
	if lB == 2 {
		goto dH
	}
	bV = I
dI:
	lI = m.G1
	if lI == 0 {
		goto dJ
	}
	aN = d3
	z = d4
dK:
	lJ = m.G1
	if lJ == 0 {
		goto dL
	}
	d8 = I
	aO = bT
	aP = aN
	bW = bU
dM:
	lM = m.G1
	if lM == 0 {
		goto dN
	}
	bX = z
	aQ = bW
dO:
	lN = m.G1
	if aQ != 0 {
		goto dP
	}
	eb = 1
dQ:
	bY = 0
	lO = m.G1
	if base.B2i32(lO == bY)|base.B2i32(bV == bY) != 0 {
		goto dR
	}
	ec = bY
dS:
	if ec != 0 {
		goto dT
	}
	bZ = bX
dU:
	lR = m.G1
	if lR == 0 {
		goto dV
	}
	ee = t
	ef = aQ
dW:
	eg = ee
	eh = bZ
	b0 = ef
dX:
	lU = m.G1
	if lU == 0 {
		goto dY
	}
	aR = eg
	ei = aO
	ej = aP
	ek = eh
	el = b0
dZ:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(bV == 1) != 0 {
		goto d0
	}
	en = aR
d1:
	lZ = m.G1
	if lZ == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	mb = m.G1
	if mb == 1 {
		d = j
		e = Z
		f = aL
		g = k
		h = aM
		i = 15
		goto a
	}
	aS = b1
	goto aZ
dF:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 20
	lv = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(aa)))
	lx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	t = lw
	bT = lA
	d3 = lx
	d4 = ly
	bU = lz
	goto dG
z:
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = et
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 4
	l7 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = ep
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 20
	b1 = 0
	goto h
dH:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 4
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	bV = lH
	goto dI
dJ:
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	aN = base.B2i32(d5&65536 == 0)
	z = d5
	goto dK
dL:
	if aN != 0 {
		aR = t
		ei = bT
		ej = aN
		ek = z
		el = bU
		goto dZ
	}
	d6 = t + 16
	if z&8192 != 0 {
		goto d3
	}
	d7 = d6
d4:
	lL = *(*int32)(unsafe.Add(a, uint32(t+12)))
	d8 = base.B2i32(uint32(z&532676608) < 12582912)
	aO = lL
	aP = d7
	bW = 1
	goto dM
d3:
	lK = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = lK
	goto d4
dN:
	if d8 != 0 {
		eg = t
		eh = z
		b0 = bW
		goto dX
	}
	d9 = 127
	ea = int32(uint32(z)>>22) & d9
	bX = ea
	aQ = base.B2i32(ea != d9)
	goto dO
dP:
	eb = lN
	goto dQ
dR:
	ec = eb
	goto dS
dT:
	m.StepsLeft = b - 1
	lP = Fn3561(m, t)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		eo = t
		ep = aO
		eq = aP
		er = bX
		es = aQ
		et = 0
		goto z
	}
	bZ = lP
	goto dU
dV:
	m.StepsLeft = b - 1
	lS = Fn3568(m, bZ)
	a = m.M
	b = m.StepsLeft
	ed = lS + 12
	lT = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = ed
	ef = lT
	goto dW
dY:
	lV = *(*int32)(unsafe.Add(a, uint32(b0+(aO+aP))))
	b1 = lV
	goto h
d0:
	m.StepsLeft = b - 1
	lX = Fn7522(m, aR)
	a = m.M
	b = m.StepsLeft
	em = 1
	lY = m.G1
	if lY == em {
		eo = aR
		ep = ei
		eq = ej
		er = ek
		es = el
		et = em
		goto z
	}
	en = lX
	goto d1
d2:
	b1 = en
	goto h
a0:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS
	ci = j
	fe = Z
	ff = aL
	fg = aS
	fh = aM
	goto bw
a2:
	me = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = me
	goto a3
a4:
	if aV != 0 {
		u = aV
		cc = aT
		cd = aU
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	aW = l + 12
	goto a5
a6:
	b2 = 0
	mh = m.G1
	if mh == 2 {
		goto d5
	}
	aX = aW
	ev = b2
	ew = b2
d6:
	mp = m.G1
	if mp == 2 {
		goto d7
	}
	ex = b2
d8:
	mw = m.G1
	if mw == 0 {
		goto d9
	}
	aY = ev
	A = ew
ea:
	mx = m.G1
	if mx == 0 {
		goto eb
	}
	b6 = aY
ec:
	my = m.G1
	eA = 0
	if base.B2i32(my == eA)|base.B2i32(ex == eA) != 0 {
		goto ed
	}
	aZ = A
ee:
	mB = m.G1
	if mB == 0 {
		goto ef
	}
	eB = b6
eg:
	eC = eB
	eD = aZ
eh:
	mD = m.G1
	if mD == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mO = m.G1
	if mO == 1 {
		d = aW
		e = aT
		f = aU
		g = q
		h = r
		i = 16
		goto a
	}
	B = eG
	goto a7
d5:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 12
	ml = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(ml)))
	mm = *(*int32)(unsafe.Add(a, uint32(b3)))
	mn = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	aX = mm
	ev = mo
	ew = mn
	goto d6
ej:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = 0
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aX
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = b6
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 12
	eG = 0
	goto A
d7:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 4
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	ex = mv
	goto d8
d9:
	ey = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = base.B2i32(ey == 0)
	A = ey
	goto ea
eb:
	if aY != 0 {
		b5 = aY
		goto B
	}
	ez = A & 3
	if ez != 0 {
		b5 = ez
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b4&31 == 5 {
		eC = b4
		eD = A
		goto eh
	}
	b5 = b4
B:
	b6 = b5
	goto ec
ed:
	m.StepsLeft = b - 1
	mz = Fn6087(m, A, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		goto ej
	}
	aZ = mz
	goto ee
ef:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ
	mC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eB = mC
	goto eg
ei:
	eE = eD + 16
	if eC&8192 != 0 {
		goto ek
	}
	eF = eE
el:
	eG = eF
	goto A
ek:
	mE = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = mE
	goto el
a8:
	eH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	mQ = *(*int32)(unsafe.Add(a, uint32(eH+12)))
	a0 = eH
	ac = mQ
	goto a9
ba:
	eI = 0
	mS = m.G1
	if mS == 2 {
		goto em
	}
	a1 = a0
	eK = eI
en:
	mZ = m.G1
	if mZ != 0 {
		goto eo
	}
	b8 = 0
ep:
	m0 = m.G1
	m1 = m.G1
	if m1 == 2 {
		goto eq
	}
	eL = eI
er:
	if base.B2i32(m0 == 0)|base.B2i32(eL == 0) != 0 {
		goto es
	}
	b9 = a1
et:
	na = m.G1
	if na == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	nm = m.G1
	if nm == 1 {
		d = a0
		e = B
		f = ac
		g = q
		h = r
		i = 17
		goto a
	}
	a2 = eO
	goto bb
ev:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = 0
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = a1
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = b8
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 8
	eO = 0
	goto C
em:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 8
	mW = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(eJ)))
	mY = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	a1 = mX
	eK = mY
	goto en
eo:
	b8 = eK
	goto ep
eq:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	eL = m7
	goto er
es:
	m.StepsLeft = b - 1
	m8 = Fn3561(m, a1)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		goto ev
	}
	b9 = m8
	goto et
eu:
	if b9 < 0 {
		ca = b8
		goto D
	}
	eM = b9 & 16777215
	nb = *(*int32)(unsafe.Add(a, _consts[64]))
	if nb <= eM {
		ca = 0
		goto D
	}
	nc = *(*int32)(unsafe.Add(a, uint32(eM<<4)+uint32(_consts[65])))
	ca = nc
D:
	eO = ca
	goto C
bc:
	m.StepsLeft = b - 1
	no = Fn7928(m, B, ac, a2, 65279)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		d = a2
		e = B
		f = ac
		g = q
		h = r
		i = 18
		goto a
	}
	C = no
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	nr = 18690388
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = J + 1
	if 268435456 <= uint32(J) {
		goto ew
	}
	if J == 0 {
		cj = J
		ck = B
		cl = C
		cm = q
		cn = r
		goto k
	}
	ns = base.B2i32(C == -1)
	if C == -1 {
		goto ex
	}
	cb = C<<8 | 270
ey:
	eP = cb | J<<12
	eQ = cb
	eR = ns
	goto bf
ew:
	*(*int32)(unsafe.Add(a, _consts[68])) = 268435456
	cj = J
	ck = B
	cl = C
	cm = q
	cn = r
	goto k
ex:
	cb = 3854
	goto ey
bh:
	m.StepsLeft = b - 1
	nu = Fn4585(m, 8)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		d = u
		e = cc
		f = cd
		g = q
		h = r
		i = 19
		goto a
	}
	D = nu
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(D))) = u
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	nx = *(*int32)(unsafe.Add(a, _consts[27]))
	a3 = nx
	goto bk
bl:
	if a3 != 0 {
		fa = a3
		goto bp
	}
	a4 = l + 12
	goto bm
bn:
	ad = 0
	nA = m.G1
	if nA == 2 {
		goto ez
	}
	a6 = a4
	eS = ad
	eT = ad
	eU = ad
eA:
	nJ = m.G1
	if nJ == 2 {
		goto eB
	}
	eV = ad
eC:
	nQ = m.G1
	if nQ == 0 {
		goto eD
	}
	e1 = ad
	a8 = eS
	e2 = eT
	a9 = eU
eE:
	nU = m.G1
	if nU == 0 {
		goto eF
	}
	cg = e2
eG:
	nX = m.G1
	e9 = 0
	if base.B2i32(nX == e9)|base.B2i32(eV == e9) != 0 {
		goto eH
	}
E:
	nZ = m.G1
	if nZ == 0 {
		goto eI
	}
F:
	n9 = m.G1
	if n9 == 1 {
		d = u
		e = a4
		f = D
		g = q
		h = r
		i = 20
		goto a
	}
	goto bo
ez:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 16
	nE = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(a5)))
	nG = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	nI = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = nF
	eS = nI
	eT = nG
	eU = nH
	goto eA
eJ:
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = 0
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 4
	n5 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a6
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = a8
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 16
	goto F
eB:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	eV = nP
	goto eC
eD:
	nR = m.G0
	ce = nR - 16
	m.G0 = ce
	eW = *(*int32)(unsafe.Add(a, _consts[28]))
	eX = *(*int32)(unsafe.Add(a, _consts[27]))
	if eX != 0 {
		a7 = eX
		goto G
	}
	eY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = eY
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(eY+28)))
	if e0 == eZ {
		a7 = eZ
		goto G
	}
	nS = *(*int32)(unsafe.Add(a, uint32(e0+12)))
	a7 = nS
G:
	nT = *(*int32)(unsafe.Add(a, uint32(eW+44)))
	e1 = base.B2i32(a7 != nT)
	a8 = ce
	e2 = a7
	a9 = eW
	goto eE
eF:
	if e1 == 0 {
		goto eK
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[27]))
	if e5 != 0 {
		cf = e5
		goto H
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = e6
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(e6+28)))
	if e8 == e7 {
		cf = e7
		goto H
	}
	nW = *(*int32)(unsafe.Add(a, uint32(e8+12)))
	cf = nW
H:
	cg = cf
	goto eG
eK:
	e3 = a9 + 48
	nV = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = nV + 1
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	*(*int32)(unsafe.Add(a, uint32(a6))) = e4
	goto E
eH:
	m.StepsLeft = b - 1
	Fn9079(m, cg, a9, a6)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		goto eJ
	}
	goto E
eI:
	m.G0 = a8 + 16
	goto F
bq:
	if 44799 < uint32(u) {
		goto eL
	}
	fb = 8
eM:
	bb = int32(uint32(u) >> (uint(fb) % 32))
	goto br
eL:
	fb = 12
	goto eM
bs:
	m.StepsLeft = b - 1
	Fn7926(m, bb, q, u)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		d = u
		e = bb
		f = D
		g = q
		h = r
		i = 21
		goto a
	}
	goto bt
bu:
	oe = *(*int32)(unsafe.Add(a, _consts[27]))
	if oe == 0 {
		goto eN
	}
eO:
	fd = D | 1
	goto bv
eN:
	bc = *(*int32)(unsafe.Add(a, _consts[28]))
	of = *(*int32)(unsafe.Add(a, uint32(bc+184)))
	og = *(*int32)(unsafe.Add(a, uint32(bc+44)))
	if of == og {
	}
	ch = bc + 48
	oh = *(*int32)(unsafe.Add(a, uint32(ch)))
	fc = oh - 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fc
	*(*int32)(unsafe.Add(a, uint32(l+12))) = fc
	oi = *(*int32)(unsafe.Add(a, uint32(ch)))
	if oi == 0 {
		goto eP
	}
eQ:
	goto eO
eP:
	*(*int32)(unsafe.Add(a, uint32(bc+44))) = 0
	goto eQ
bx:
	m.G0 = l + 16
	m.StepsLeft = b
	return ci
by:
	co = 0
	ol = m.G1
	if ol == 2 {
		goto eR
	}
	fj = co
	fk = co
eS:
	os = m.G1
	if os == 2 {
		goto eT
	}
	fl = co
eU:
	oz = m.G1
	if oz == 0 {
		goto eV
	}
	cq = fj
	cr = fk
eW:
	oC = m.G1
	fm = 0
	if base.B2i32(oC == fm)|base.B2i32(fl == fm) != 0 {
		goto eX
	}
eY:
	oE = m.G1
	if oE == 0 {
		goto eZ
	}
e0:
	oO = m.G1
	if oO == 1 {
		d = cj
		e = ck
		f = cl
		g = cm
		h = cn
		i = 22
		goto a
	}
	goto bz
eR:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 8
	op = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(op)))
	oq = *(*int32)(unsafe.Add(a, uint32(fi)))
	or = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	fj = or
	fk = oq
	goto eS
e1:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = cr
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = cq
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 8
	goto e0
eT:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	fl = oy
	goto eU
eV:
	oA = m.G0
	cp = oA - 16
	m.G0 = cp
	*(*int32)(unsafe.Add(a, uint32(cp))) = 268435455
	oB = *(*int32)(unsafe.Add(a, _consts[69]))
	cq = oB
	cr = cp
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn3986(m, cq, 16958840, cr)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		goto e1
	}
	goto eY
eZ:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, du, dv, dw, dx, dy, h, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, d, c, o, g, bZ, S, b0, ao, b1, b2, dJ, dK, dL, dM, dN int32
	var dO, dP, i, dQ, dR, T, b3, b4, ap, e, j, p, dS, dT, U, dU int32
	var b5, dV, dW, y, dX, b6, V, aq, b7, a3, ar, dY, dZ, b8, d0, I int32
	var d1, J, d2, d3, b9, as, ca, a4, z, at, d4, d5, d6, d7, a5, d8 int32
	var cb, cc, cd, d9, au, k, a6, ea, a7, eb, ec, ed, ee, ef, a8, eg int32
	var eh, ei, a9, ce, ba, ej, ek, el, em, en, eo, ep, av, eq, er, W int32
	var aw, bb, es, cf, cg, et, eu, X, ev, ax, ew, bc, bd, ex, ch, ey int32
	var ez, A, eA, eB, eC, eD, eE, be, eF, bf, bg, bh, eG, eH, eI, eJ int32
	var eK, eL, bi, eM, eN, eO, ci, eP, l, eQ, bj, eR, bk, ay, eS, eT int32
	var eU, eV, eW, eX, cj, eY, eZ, az, K, e0, e1, e2, e3, e4, e5, e6 int32
	var bl, e7, e8, ck, cl, e9, cm, cn, fa, fb, fc, fd, fe, co, ff, fg int32
	var bm, cp, fh, fi, fj, fk, fl, fm, fn, cq, fo, fp, aA, fq, bn, bo int32
	var fr, cr, fs, ft, fu, fv, fw, fx, fy, fz, cs, fA, fB, fC, fD, fE int32
	var fF, bp, fG, Y, fH, fI, fJ, fK, fL, B, fM, fN, fO, fP, fQ, fR int32
	var fS, bq, Z, br, ct, cu, aB, aC, fT, fU, fV, fW, fX, fY, fZ, aD int32
	var f0, f1, cv, aE, aF, f2, f3, aG, f4, cw, cx, f5, f6, aa, f7, cy int32
	var aH, f8, cz, f9, cA, ga, L, gb, cB, gc, cC, bs, bt, gd, ge, gf int32
	var bu, gg, bv, bw, bx, by, bz, gh, gi, gj, gk, gl, gm, C, gn, gp int32
	var gq, cD, cE, gr, cF, gs, cG, cH, gt, gu, gv, gw, gx, gy, cI, gz int32
	var gA, gB, cJ, gC, aI, gD, gE, cK, cL, aJ, bA, gF, aK, cM, cN, cO int32
	var cP, N, D, E, F, O, gG, cQ, gH, bB, cR, cS, cT, cU, gI, cV int32
	var cW, aL, cX, aM, cY, cZ, aN, gJ, gK, P, c0, ab, c1, gL, bC, c2 int32
	var c3, ac, c4, gM, ad, ae, gN, c5, bD, bE, bF, gO, gP, gQ, bG, gR int32
	var bH, gS, c6, c7, c8, gT, c9, bI, bJ, bK, bL, bM, gU, gV, aO, gW int32
	var gX, gY, af, Q, bN, ag, ah, ai, gZ, g0, aj, ak, g1, bO, g2, g3 int32
	var g4, g5, g6, G, g7, g8, g9, ha, hb, hc, hd, aP, aQ, al, aR, bP int32
	var aS, da, he, hf, hg, hh, hi, hj, hk, am, hl, hm, aT, hn, db, bQ int32
	var ho, dc, hp, hq, R, hr, hs, aU, ht, aV, an, hu, hv, dd, hw, aW int32
	var hx, hy, hz, bR, hA, bS, de, hB, hC, hD, df, hE, aX, aY, aZ, a0 int32
	var hF, hG, hH, hI, hJ, hK, H, hL, hM, hN, bT, hO, a1, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, bU, hX, hY, hZ, h0, h1, h2, h3, h4, dg, h5 int32
	var h6, h7, h8, h9, ia, ib, dh, ic, id, ie, ig, ih, ii, ij, di, dj int32
	var dk, dl, dm, bV, dn, ik, do, il, im, in, io, ip, dp, iq, ir, bW int32
	var dq, is, it, iu, iv, iw, ix, iy, dr, iz, iA, a2, iB, bX, bY, iC int32
	var ds, iD, iE, iF, iG, iH, iI, iJ, iK, dt, iL, iM, iN, iO, iP, q int32
	var r, s, t, u, v, w, x, iQ, iR, iS, iT, iU, iV, n, iW, iX int32
	var iY int32
	f = 0
	du = m.G1
	if du == 2 {
		goto t
	}
	d = l0
	c = l1
	o = l2
	g = l3
	bZ = f
	S = f
	b0 = f
	ao = f
	b1 = f
	b2 = f
u:
	dJ = m.G1
	if dJ == 2 {
		goto v
	}
	i = f
w:
	dQ = m.G1
	if dQ == 0 {
		goto x
	}
	ap = bZ
	e = b0
	j = b1
	p = b2
y:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	U = ap
A:
	dU = m.G1
	b5 = 0
	if base.B2i32(dU == b5)|base.B2i32(i == b5) != 0 {
		goto B
	}
	y = ao
C:
	dX = m.G1
	if dX == 0 {
		goto D
	}
	a3 = U
	ar = S
E:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	I = ar
G:
	d1 = m.G1
	if d1 == 0 {
		goto H
	}
	a4 = a3
	z = I
	at = y
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	au = a4
	k = z
	a6 = at
K:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
	l = a6
M:
	eQ = m.G1
	if eQ == 0 {
		goto N
	}
	bj = au
O:
	eR = m.G1
	if eR == 0 {
		goto P
	}
	ay = bj
Q:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	aI = ay
S:
	gD = m.G1
	if gD == 0 {
		goto T
	}
	cL = e
U:
	aJ = aI
	bA = cL
V:
	gF = m.G1
	if gF == 0 {
		goto W
	}
	cO = c
	cP = bA
X:
	N = cO
	D = aJ
	E = k
	F = cP
	O = l
b:
	gG = m.G1
	if gG == 0 {
		goto Y
	}
	bB = N
	cR = D
	cS = E
	cT = F
	cU = O
Z:
	gI = m.G1
	if gI == 0 {
		goto aa
	}
	cV = d
	cW = cR
ab:
	aL = cV
	cX = bB
	aM = cW
	cY = cS
	cZ = cT
	aN = cU
ac:
	gJ = m.G1
	if gJ == 0 {
		goto ad
	}
	bD = cX
	bE = cY
	bF = cZ
ae:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(i == 4) != 0 {
		goto af
	}
	bG = bD
ag:
	gR = m.G1
	if gR == 0 {
		goto ah
	}
	c9 = aL
	bI = bG
	bJ = aM
	bK = bE
	bL = bF
	bM = aN
ai:
	gU = m.G1
	if gU == 0 {
		goto aj
	}
	aO = c9
ak:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(i == 5) != 0 {
		goto al
	}
am:
	gY = m.G1
	if gY == 0 {
		goto an
	}
	af = aO
	Q = bI
	bN = bJ
	ag = bK
	ah = bL
	ai = bM
k:
	gZ = m.G1
	if gZ == 0 {
		goto ao
	}
	aj = g
	ak = bN
ap:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 6) != 0 {
		goto aq
	}
	a1 = af
ar:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
at:
	ij = m.G1
	if ij == 0 {
		goto au
	}
	di = a1
	dj = Q
	dk = aj
	dl = ak
	dm = ag
	bV = ah
	dn = ai
av:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
ax:
	iP = m.G1
	if iP == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 40
	dy = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = dz
	c = dI
	o = dA
	g = dB
	bZ = dC
	S = dD
	b0 = dE
	ao = dF
	b1 = dG
	b2 = dH
	goto u
a:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = x
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = p
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 40
	m.StepsLeft = b
	return 0
v:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	i = dP
	goto w
x:
	dR = m.G0
	T = dR - 16
	m.G0 = T
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = b4
	ap = base.B2i32(d == b3)
	e = T
	j = T
	p = b4
	goto y
z:
	if ap != 0 {
		c9 = d
		bI = c
		bJ = ap
		bK = S
		bL = e
		bM = ao
		goto ai
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dT
	U = e + 8
	goto A
B:
	m.StepsLeft = b - 1
	dV = Fn7950(m, U)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		q = d
		r = c
		s = g
		t = U
		u = S
		v = e
		w = ao
		x = 0
		goto a
	}
	y = dV
	goto C
D:
	if y != 0 {
		bB = c
		cR = U
		cS = S
		cT = e
		cU = y
		goto Z
	}
	if o == 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	V = o + 4
c:
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	b7 = base.B2i32(aq == 0)
	if aq == 0 {
		af = d
		Q = c
		bN = b7
		ag = aq
		ah = e
		ai = y
		goto k
	}
	a3 = b7
	ar = aq
	goto E
l:
	switch o {
	case 0:
		V = 18723716
		goto c
	default:
	case 2:
		goto az
	case 6:
		goto aA
	}
	if o&1 != 0 {
		goto aB
	}
	b6 = 18725212
aC:
	V = b6
	goto c
aA:
	V = 18723712
	goto c
az:
	V = 18723708
	goto c
aB:
	b6 = 18723644
	goto aC
F:
	m.StepsLeft = b - 1
	dZ = Fn8611(m, ar, 2961, 0)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	d0 = m.G1
	if d0 == b8 {
		q = d
		r = c
		s = g
		t = a3
		u = ar
		v = e
		w = y
		x = b8
		goto a
	}
	I = dZ
	goto G
H:
	if I == 0 {
		as = y
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if J == 0 {
		as = J
		goto f
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if d2&15 == 7 {
		as = J
		goto f
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	b9 = d3 & 16
	if b9 != 0 {
		af = d
		Q = c
		bN = b9
		ag = I
		ah = e
		ai = J
		goto k
	}
	as = J
f:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = base.B2i32(ca&255 != 14)
	z = ca
	at = as
	goto I
J:
	if a4 == 0 {
		goto aD
	}
	if z == 0 {
		goto g
	}
	if z&3 != 0 {
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d5&31 != 20 {
		goto g
	}
	N = c
	D = c
	E = z
	F = e
	O = at
	goto b
aD:
	N = c
	D = c
	E = z
	F = e
	O = at
	goto b
g:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)))
	d7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if uint32(a5+28) < uint32(d6+d7<<2) {
		goto aE
	}
	cd = 0
aF:
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = d9
	k = cd
	a6 = a5
	goto K
aE:
	d8 = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	cb = d8 + 4
	if cb == c {
		goto aG
	}
	cc = 0
aH:
	cd = cc
	goto aF
aG:
	cc = cb
	goto aH
L:
	a7 = 0
	eb = m.G1
	if eb == 2 {
		goto aI
	}
	a9 = au
	ce = a7
	ba = a7
aJ:
	ej = m.G1
	if ej == 2 {
		goto aK
	}
	av = a7
aL:
	eq = m.G1
	if eq == 0 {
		goto aM
	}
	aw = a9
	bb = ce
aN:
	es = m.G1
	cf = 0
	if base.B2i32(es == cf)|base.B2i32(av == cf) != 0 {
		goto aO
	}
	X = aw
aP:
	ev = m.G1
	if ev != 0 {
		goto aQ
	}
	ax = base.B2i32(X&1 == 0)
aR:
	ew = m.G1
	if ew == 0 {
		goto aS
	}
	bd = X
aT:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(av == 1) != 0 {
		goto aU
	}
aV:
	ez = m.G1
	if ez == 0 {
		goto aW
	}
	A = bd
aX:
	eA = m.G1
	if eA == 0 {
		goto aY
	}
aZ:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(av == 2) != 0 {
		goto a0
	}
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	be = A
m:
	eF = m.G1
	if eF == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eP = m.G1
	if eP == 1 {
		q = d
		r = c
		s = g
		t = au
		u = k
		v = e
		w = a6
		x = 2
		goto a
	}
	l = ci
	goto M
aI:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(a8)))
	eh = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = eg
	ce = ei
	ba = eh
	goto aJ
h:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bh
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bg
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	ci = 0
	goto n
aK:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	av = ep
	goto aL
aM:
	er = m.G0
	W = er - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	aw = W + 8 | 1
	bb = W
	goto aN
aO:
	cg = 1
	m.StepsLeft = b - 1
	et = Fn7506(m, 18690392, aw, cg)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == cg {
		bf = aw
		bg = ba
		bh = 0
		goto h
	}
	X = et
	goto aP
aQ:
	ax = ba
	goto aR
aS:
	if ax != 0 {
		A = X
		goto aX
	}
	bc = *(*int32)(unsafe.Add(a, uint32(X&-2)))
	if bc&255 == 14 {
		be = bc
		goto m
	}
	bd = bc
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	ch = 1
	ey = m.G1
	if ey == ch {
		bf = bd
		bg = ax
		bh = ch
		goto h
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if A == 0 {
		goto o
	}
	if A&2 != 0 {
		goto o
	}
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	if eB&31 == 20 {
		be = A
		goto m
	}
o:
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bf = A
		bg = ax
		bh = 2
		goto h
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.G0 = bb + 16
	ci = be
	goto n
N:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	if k != 0 {
		goto a4
	}
	if d < 2 {
		N = c
		D = j + 8
		E = k
		F = e
		O = l
		goto b
	}
	bj = base.B2i32(255 < uint32(d))
	goto O
a4:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	N = c
	D = c
	E = k
	F = e
	O = l
	goto b
P:
	if bj != 0 {
		ay = j + 4
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	bk = e - (d<<2+15)&-16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk))) = l
	aJ = bk
	bA = d - 1
	goto V
R:
	eT = m.G1
	if eT == 2 {
		goto a5
	}
	az = ay
	K = d
a6:
	e0 = m.G1
	if e0 == 2 {
		goto a7
	}
	bl = f
a8:
	e7 = m.G1
	e8 = m.G1
	if e8 != 0 {
		goto a9
	}
	ck = base.B2i32(uint32(K) < 1073741824)
ba:
	if ck != 0 {
		goto bb
	}
	cl = 1
bc:
	if cl != 0 {
		goto bd
	}
be:
	fF = m.G1
	if fF != 0 {
		goto bf
	}
	bp = K << 2
bg:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(bl == 1) != 0 {
		goto bh
	}
	cF = az
bi:
	gs = m.G1
	if gs == 0 {
		cJ = cF
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gC = m.G1
	if gC == 1 {
		q = d
		r = c
		s = g
		t = ay
		u = k
		v = e
		w = l
		x = 3
		goto a
	}
	aI = cJ
	goto S
a5:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 8
	eX = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(cj)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	az = eY
	K = eZ
	goto a6
q:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = cH
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = az
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cG
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 8
	cJ = 0
	goto p
a7:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bl = e6
	goto a8
a9:
	ck = 0
	goto ba
bb:
	cl = e7
	goto bc
bd:
	e9 = m.G1
	cm = 0
	if base.B2i32(e9 == cm)|base.B2i32(bl == cm) != 0 {
		goto bj
	}
bk:
	fE = m.G1
	if fE == 0 {
		goto bl
	}
	goto be
bj:
	cn = 0
	fa = m.G1
	if fa == 2 {
		goto bm
	}
	bm = K
	cp = cn
bn:
	fh = m.G1
	if fh == 2 {
		goto bo
	}
	cq = cn
bp:
	fo = m.G1
	if fo == 0 {
		goto bq
	}
	bn = bm
	bo = cp
br:
	fr = m.G1
	cr = 0
	if base.B2i32(fr == cr)|base.B2i32(cq == cr) != 0 {
		goto bs
	}
bt:
	ft = m.G1
	if ft == 0 {
		goto bu
	}
bv:
	fD = m.G1
	if fD == 1 {
		cG = K
		cH = 0
		goto q
	}
	goto bk
bm:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 8
	fe = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(co)))
	fg = *(*int32)(unsafe.Add(a, uint32(co)+4))
	bm = ff
	cp = fg
	goto bn
bw:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = bn
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = bo
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	goto bv
bo:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cq = fn
	goto bp
bq:
	fp = m.G0
	aA = fp - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = bm
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 4
	fq = *(*int32)(unsafe.Add(a, _consts[43]))
	bn = fq
	bo = aA
	goto br
bs:
	m.StepsLeft = b - 1
	Fn3986(m, bn, 16958485, bo)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bw
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bp = K
	goto bg
bh:
	Y = 0
	fH = m.G1
	if fH == 2 {
		goto bx
	}
	bq = az
	Z = bp
	br = 1
	ct = Y
	cu = Y
	aB = Y
	aC = Y
by:
	fT = m.G1
	if fT == 2 {
		goto bz
	}
	aD = Y
bA:
	f0 = m.G1
	if f0 == 0 {
		goto bB
	}
	aE = ct
	aF = cu
bC:
	f2 = m.G1
	if f2 == 0 {
		goto bD
	}
	aG = bq
bE:
	f4 = m.G1
	cw = 0
	if base.B2i32(f4 == cw)|base.B2i32(aD == cw) != 0 {
		goto bF
	}
bG:
	f6 = m.G1
	if f6 == 0 {
		goto bH
	}
	aa = aG
bI:
	f7 = m.G1
	if f7 == 0 {
		goto bJ
	}
	aH = aE
bK:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(aD == 1) != 0 {
		goto bL
	}
	L = aH
bM:
	gb = m.G1
	if gb == 0 {
		goto bN
	}
	bs = aB
	bt = aC
bO:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(aD == 2) != 0 {
		goto bP
	}
	bu = aa
bQ:
	gg = m.G1
	if gg == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cE = 1
	gr = m.G1
	if gr == cE {
		cG = bp
		cH = cE
		goto q
	}
	cF = cD
	goto bi
bx:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 28
	fL = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(B)))
	fN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bq = fM
	Z = fS
	br = fN
	ct = fO
	cu = fP
	aB = fQ
	aC = fR
	goto by
i:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bz
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = by
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 28
	cD = 0
	goto r
bz:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	aD = fZ
	goto bA
bB:
	f1 = m.G0
	cv = f1 - 16
	m.G0 = cv
	aE = base.B2i32(0 <= Z)
	aF = cv
	goto bC
bD:
	if aE != 0 {
		aa = bq
		goto bI
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[43]))
	aG = f3
	goto bE
bF:
	cx = 0
	m.StepsLeft = b - 1
	Fn3986(m, aG, 16965297, cx)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		bv = aG
		bw = aE
		bx = aB
		by = aC
		bz = cx
		goto i
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cy
	aH = cy
	goto bK
bL:
	cz = 0
	m.StepsLeft = b - 1
	f9 = Fn4452(m, aH, cz, 32794, 1610612736, cz, 16)
	a = m.M
	b = m.StepsLeft
	cA = 1
	ga = m.G1
	if ga == cA {
		bv = aa
		bw = aH
		bx = aB
		by = aC
		bz = cA
		goto i
	}
	L = f9
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	cB = L + 12
	gc = 0
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(gc)
	cC = L + 4
	*(*int64)(unsafe.Add(a, uint32(cC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = L
	bs = cB
	bt = cC
	goto bO
bP:
	m.StepsLeft = b - 1
	ge = Fn4585(m, Z)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		bv = aa
		bw = L
		bx = bs
		by = bt
		bz = 2
		goto i
	}
	bu = ge
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(L+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(br)
	m.G0 = aF + 16
	cD = bu
	goto r
T:
	gE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(aI))) = gE
	cK = d - 1
	if 1073741825 <= d {
		di = d
		dj = c
		dk = g
		dl = aI
		dm = k
		bV = cK
		dn = l
		goto av
	}
	cL = cK
	goto U
W:
	aK = bA << 2
	if aK == 0 {
		N = c
		D = aJ
		E = k
		F = aK
		O = l
		goto b
	}
	cM = 4
	cN = c + cM
	base.MemoryCopy(m, aJ+cM, cN, aK)
	cO = cN
	cP = aK
	goto X
Y:
	cQ = p + 85
	gH = 0
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(gH)
	aL = d
	cX = cQ
	aM = D
	cY = E
	cZ = F
	aN = 2961
	goto ac
aa:
	cV = d - 1
	cW = bB + 4
	goto ab
ad:
	gK = *(*int32)(unsafe.Add(a, uint32(p+8)))
	P = *(*int32)(unsafe.Add(a, uint32(gK+16)))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	ab = c0 & 2147418113
	if ab == 858980353 {
		ad = ab
		ae = f
		goto d
	}
	if ab == 1145307137 {
		ad = ab
		ae = f
		goto d
	}
	if c0&2 == 0 {
		goto bS
	}
	c3 = P
	ac = ab
bT:
	if ac == 858980353 {
		ad = ac
		ae = f
		goto d
	}
	c4 = base.B2i32(ac == 1145307137)
	if ac == 1145307137 {
		ad = c4
		ae = f
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c3-4)))
	ad = c4
	ae = gM
d:
	*(*int32)(unsafe.Add(a, uint32(p+80))) = ae
	gN = *(*int32)(unsafe.Add(a, uint32(P)))
	c5 = gN | 2048
	*(*int32)(unsafe.Add(a, uint32(P))) = c5
	bD = c5
	bE = P
	bF = ad
	goto ae
bS:
	c1 = P
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c1-4)))
	bC = gL & -4
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if c2&2 == 0 {
		c1 = bC
		goto bU
	}
	c3 = bC
	ac = c2 & 2147418113
	goto bT
af:
	m.StepsLeft = b - 1
	gP = Fn8761(m, p, o, aN, aL, aM, g, 10)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		q = aL
		r = bD
		s = g
		t = aM
		u = bE
		v = bF
		w = aN
		x = 4
		goto a
	}
	bG = gP
	goto ag
ah:
	bH = j + 4
	gS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if gS == 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = c7
	if c6 == c7 {
		goto s
	}
	c8 = c6 + 4
	gT = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(c8))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, gT)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = j + 16
	m.StepsLeft = b
	return bG
aj:
	gV = *(*int32)(unsafe.Add(a, _consts[43]))
	aO = gV
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3986(m, aO, 16845451, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		q = aO
		r = bI
		s = g
		t = bJ
		u = bK
		v = bL
		w = bM
		x = 5
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	g0 = *(*int32)(unsafe.Add(a, _consts[70]))
	aj = base.B2i32(g != 3) & base.B2i32(g != 0)
	ak = g0
	goto ap
aq:
	bO = 0
	g2 = m.G1
	if g2 == 2 {
		goto bV
	}
	aP = ak
	aQ = o
	al = af
	aR = Q
	bP = aj
	aS = bO
	da = bO
bW:
	he = m.G1
	if he == 2 {
		goto bX
	}
	am = bO
bY:
	hl = m.G1
	if hl == 0 {
		goto bZ
	}
	aT = da
b0:
	hn = m.G1
	if aS != 0 {
		goto b1
	}
	db = 1
b2:
	bQ = 0
	ho = m.G1
	if base.B2i32(ho == bQ)|base.B2i32(am == bQ) != 0 {
		goto b3
	}
	dc = bQ
b4:
	if dc != 0 {
		goto b5
	}
	R = aS
b6:
	hr = m.G1
	if hr == 0 {
		goto b7
	}
	aU = aP
b8:
	ht = m.G1
	if ht == 0 {
		goto b9
	}
	aV = aU
	an = al
ca:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(am == 1) != 0 {
		goto cb
	}
	aW = aV
cc:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(am == 2) != 0 {
		goto cd
	}
	bR = aW
ce:
	hA = m.G1
	if hA == 0 {
		goto cf
	}
	bS = bR
	de = an
cg:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(am == 3) != 0 {
		goto ch
	}
	df = bS
ci:
	hE = m.G1
	if hE == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hO = m.G1
	if hO == 1 {
		q = af
		r = Q
		s = aj
		t = ak
		u = ag
		v = ah
		w = ai
		x = 6
		goto a
	}
	a1 = bT
	goto ar
bV:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 28
	g6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(G)))
	g8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hb = *(*int32)(unsafe.Add(a, uint32(G)+24))
	hc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aP = g7
	aQ = hd
	al = g8
	aR = g9
	bP = ha
	aS = hc
	da = hb
	goto bW
e:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = a0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = aT
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 28
	bT = 0
	goto j
bX:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	am = hk
	goto bY
bZ:
	hm = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = hm
	goto b0
b1:
	db = hn
	goto b2
b3:
	dc = db
	goto b4
b5:
	m.StepsLeft = b - 1
	hp = Fn7529(m, 16819722, 36)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		aX = aP
		aY = al
		aZ = aS
		a0 = 0
		goto e
	}
	R = hp
	goto b6
b7:
	hs = *(*int32)(unsafe.Add(a, _consts[70]))
	aU = base.B2i32(hs != aP)
	goto b8
b9:
	if aU != 0 {
		bS = aU
		de = al
		goto cg
	}
	aV = al - 1
	an = aR + 4
	goto ca
cb:
	m.StepsLeft = b - 1
	hv = Fn3061(m, aV, an)
	a = m.M
	b = m.StepsLeft
	dd = 1
	hw = m.G1
	if hw == dd {
		aX = aV
		aY = an
		aZ = R
		a0 = dd
		goto e
	}
	aW = hv
	goto cc
cd:
	m.StepsLeft = b - 1
	hy = Fn4028(m, R, aQ, aT, aW, bP)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		aX = aW
		aY = an
		aZ = R
		a0 = 2
		goto e
	}
	bR = hy
	goto ce
cf:
	bT = bR
	goto j
ch:
	m.StepsLeft = b - 1
	hC = Fn4025(m, R, aQ, aT)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		aX = bS
		aY = de
		aZ = R
		a0 = 3
		goto e
	}
	df = hC
	goto ci
cj:
	bT = df
	goto j
as:
	hQ = m.G1
	if hQ == 2 {
		goto ck
	}
	bU = a1
cl:
	hX = m.G1
	hY = m.G1
	if hY == 2 {
		goto cm
	}
	dg = 0
cn:
	if base.B2i32(hX == 0)|base.B2i32(dg == 0) != 0 {
		goto co
	}
cp:
	h6 = m.G1
	if h6 == 0 {
		goto cq
	}
cr:
	ii = m.G1
	if ii == 1 {
		q = a1
		r = Q
		s = aj
		t = ak
		u = ag
		v = ah
		w = ai
		x = 7
		goto a
	}
	goto at
ck:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bU = hW
	goto cl
cs:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	dh = 4
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + dh
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bU
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + dh
	goto cr
cm:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	dg = h4
	goto cn
co:
	m.StepsLeft = b - 1
	Fn4127(m, bU, 6, 10)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto cs
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	do = 0
	il = m.G1
	if il == 2 {
		goto ct
	}
	bW = 4
	dq = do
cu:
	is = m.G1
	if is == 2 {
		goto cv
	}
	dr = do
cw:
	iz = m.G1
	if iz == 0 {
		goto cx
	}
	bX = bW
	bY = dq
cy:
	iC = m.G1
	ds = 0
	if base.B2i32(iC == ds)|base.B2i32(dr == ds) != 0 {
		goto cz
	}
cA:
	iE = m.G1
	if iE == 0 {
		goto cB
	}
cC:
	iO = m.G1
	if iO == 1 {
		q = di
		r = dj
		s = dk
		t = dl
		u = dm
		v = bV
		w = dn
		x = 8
		goto a
	}
	goto ax
ct:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 8
	ip = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ir = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	bW = iq
	dq = ir
	goto cu
cD:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = 0
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bX
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = bY
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 8
	goto cC
cv:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	dr = iy
	goto cw
cx:
	iA = m.G0
	a2 = iA - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2))) = bW
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bV
	iB = *(*int32)(unsafe.Add(a, _consts[43]))
	bX = iB
	bY = a2
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn3986(m, bX, 16958485, bY)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto cD
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8928(m, w, z, k, G, g, H, Z)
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
	bU = k
	a7 = B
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
	bQ = k
	O = B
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
	bU = bQ
	a7 = O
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
	bQ = bI
	O = eu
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
	dA = *(*int32)(unsafe.Add(a, _consts[43]))
	aC = dA
	aD = L
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3986(m, aC, 16958485, aD)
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
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = cn
	aR = cn
	goto ak
al:
	cp = 1
	m.StepsLeft = b - 1
	Fn8590(m, aR, cp)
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
