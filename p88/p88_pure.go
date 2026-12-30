package p88

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p78"
	"math"
	"unsafe"
)

func Fn507(m *base.Module, l0 int32, l1 int32) int32 {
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
	bz = base.B2i32(Y == 25600836)
	if Y == 25600836 {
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
	Fn5090(m, ax, 25600836)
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
		Z = 28506500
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
	bD = 28507996
aW:
	Z = bD
	goto b
aU:
	Z = 28506496
	goto b
aT:
	Z = 28506492
	goto b
aV:
	bD = 28506428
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
	aB = 25600836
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
	bK = Fn11107(m)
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
	c6 = Fn5627(m, a6, a3, a4, aB)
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
	if aE == 25600836 {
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
	Fn5090(m, aD, 25600836)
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
	Fn5620(m, c, ac)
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
	if aH == 25600836 {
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
	Fn5090(m, B, 25600836)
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
	Fn5620(m, c, D)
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
	Fn5620(m, c, aK)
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
	if aN == 25600836 {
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
	Fn5090(m, ae, 25600836)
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
	Fn498(m, u)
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
	Fn5091(m, R, 25261317)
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
	Fn5091(m, S, 25261317)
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
	Fn5091(m, T, 25261317)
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
	Fn5091(m, aw, 25261317)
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
func Fn693(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, hz, hA, hB, hC, hD, Z, hE, hF, hG, hH, hI, hJ, aS, eF, eG int32
	var aa, q, r, hK, hL, hM, hN, hO, hP, hQ, f, hR, hS, cB, aT, c int32
	var hT, eH, eI, eJ, hU, hV, cC, hW, hX, G, p, hY, ao, cD, cE, aU int32
	var hZ, aV, h0, h1, h2, h3, h4, aW, h5, h6, h7, eK, eL, eM, h8, h9 int32
	var ia, ib, ic, id, ie, cF, ig, ih, cG, eN, ii, aX, aY, cH, ij, eO int32
	var ik, il, H, im, cI, in, io, ip, eP, iq, ir, eQ, eR, eS, is, it int32
	var iu, iv, iw, ix, aZ, iy, iz, iA, eT, eU, iB, cJ, iC, cK, a0, iD int32
	var a1, iE, iF, iG, iH, iI, a2, iJ, iK, iL, eV, eW, eX, iM, iN, iO int32
	var iP, iQ, iR, iS, cL, iT, iU, cM, eY, iV, a3, a4, cN, iW, eZ, iX int32
	var iY, I, iZ, cO, i0, i1, i2, e0, i3, i4, e1, e2, e3, i5, i6, i7 int32
	var i8, i9, ja, a5, jb, jc, jd, e4, je, cP, jf, cQ, a6, jg, a7, jh int32
	var ji, jj, jk, jl, a8, jm, jn, jo, e5, e6, e7, jp, jq, jr, js, jt int32
	var ju, jv, cR, jw, jx, cS, e8, jy, a9, ba, cT, jz, e9, jA, jB, J int32
	var jC, cU, jD, jE, jF, fa, jG, jH, fb, fc, fd, jI, jJ, jK, jL, jM int32
	var jN, bb, jO, jP, jQ, fe, jR, cV, jS, ff, fg, jT, bc, ap, jU, bd int32
	var jV, jW, jX, jY, jZ, be, j0, j1, j2, fh, fi, fj, j3, j4, j5, j6 int32
	var j7, j8, j9, cW, ka, kb, cX, fk, kc, bf, bg, cY, kd, fl, ke, kf int32
	var K, kg, cZ, kh, ki, kj, fm, kk, kl, fn, fo, fp, km, kn, ko, kp int32
	var kq, kr, bh, ks, kt, ku, fq, kv, c0, kw, u, c1, kx, fr, aq, d int32
	var e, ky, kz, kA, fs, c2, c3, c4, bi, kB, bj, kC, kD, kE, kF, kG int32
	var bk, kH, kI, kJ, kK, bl, c5, ft, fu, kL, kM, kN, kO, kP, kQ, kR int32
	var fv, kS, kT, kU, c6, c7, kV, fw, kW, kX, fx, kY, kZ, k0, k1, k2 int32
	var k3, k4, bm, k5, k6, k7, fy, k8, ar, k9, fz, la, lb, fA, lc, ld int32
	var A, L, le, fB, lf, lg, fC, lh, fD, fE, c8, fF, c9, li, bn, lj int32
	var lk, ll, lm, ln, bo, lo, lp, lq, fG, fH, fI, lr, ls, lt, lu, lv int32
	var lw, lx, da, ly, lz, db, fJ, lA, bp, bq, dc, lB, fK, lC, lD, N int32
	var lE, dd, lF, lG, lH, fL, lI, lJ, fM, fN, fO, lK, lL, lM, lN, lO int32
	var lP, br, lQ, lR, lS, fP, lT, de, lU, df, dg, s, lV, lW, fQ, dh int32
	var fR, lX, lY, lZ, bs, bt, l1, fS, l2, l3, l4, l5, l6, di, l7, l8 int32
	var l9, bu, bv, fT, ma, mb, mc, md, me, mf, mg, fU, mh, mi, fV, as int32
	var mj, fW, mk, ml, dj, mm, mn, mo, mp, fX, mq, mr, fY, dk, ms, mt int32
	var mu, mv, mw, mx, dl, my, mz, mA, fZ, mB, bw, mC, bx, mD, mE, f0 int32
	var dm, f1, mF, mG, mH, by, at, mI, dn, mJ, mK, mL, mM, mN, au, mO int32
	var mP, mQ, mR, mS, v, av, O, f2, ae, mT, mU, mV, mW, mX, mY, mZ int32
	var aw, m0, ax, m1, m2, do, dp, m3, f3, m4, m5, af, m6, f4, m7, P int32
	var ay, m8, m9, na, f5, nb, nc, f6, nd, dq, ne, nf, bz, ng, nh, ni int32
	var f7, f8, nj, az, bA, bB, nk, nl, nm, bC, bD, bE, bF, nn, no, np int32
	var nq, nr, ns, aA, nt, nu, nv, bG, nw, dr, nx, bH, bI, ny, ds, nz int32
	var nA, nB, nC, nD, dt, nE, nF, nG, bJ, f9, ga, nH, nI, nJ, nK, nL int32
	var nM, nN, bK, nO, nP, du, Q, bL, nQ, gb, nR, nS, ag, nT, nU, bM int32
	var nV, nW, bN, bO, nX, gc, nY, nZ, aB, ah, n0, n1, bP, n2, n3, n4 int32
	var dv, dw, n5, dx, dy, dz, dA, n6, n7, n8, n9, oa, ob, dB, oc, od int32
	var oe, gd, of, dC, og, dD, ge, gf, ai, oh, oi, aC, gg, oj, bQ, ok int32
	var ol, om, on, oo, bR, op, oq, or, gh, gi, gj, os, ot, ou, ov, ow int32
	var ox, oy, dE, oz, oA, dF, gk, oB, bS, bT, dG, oC, gl, oD, oE, R int32
	var oF, dH, oG, oH, oI, gm, oJ, oK, gn, gp, gq, oL, oM, oN, oO, oP int32
	var oQ, bU, oR, oS, oT, gr, oU, dI, oV, dJ, oW, bV, oX, oY, oZ, o0 int32
	var o1, bW, o2, o3, o4, gs, gt, gu, o5, o6, o7, o8, o9, pa, pb, dK int32
	var pc, pd, dL, gv, pe, bX, bY, dM, pf, gw, pg, ph, S, pi, dN, pj int32
	var pk, pl, gx, pm, pn, gy, gz, gA, po, pp, pq, pr, ps, pt, bZ, pu int32
	var pv, pw, gB, px, dO, py, dP, dQ, w, pz, pA, gC, dR, gD, pB, pC int32
	var pD, b0, b1, pE, gE, pF, pG, pH, pI, pJ, dS, pK, pL, pM, b2, b3 int32
	var gF, pN, pO, pP, pQ, pR, pS, pT, gG, pU, pV, gH, aD, pW, gI, pX int32
	var pY, dT, pZ, p0, p1, p2, gJ, p3, p4, gK, dU, p5, p6, p7, p8, p9 int32
	var qa, dV, qb, qc, qd, gL, qe, b4, qf, b5, qg, qh, gM, dW, gN, qi int32
	var qj, qk, b6, aE, ql, dX, qm, qn, qo, qp, qq, aF, qr, qs, qt, qu int32
	var qv, x, aG, T, gO, aj, qw, qx, qy, qz, qA, qB, qC, aH, qD, aI int32
	var qE, qF, dY, dZ, qG, gP, qH, qI, ak, qJ, gQ, qK, U, aJ, qL, qM int32
	var qN, gR, qO, qP, gS, qQ, d0, qR, qS, b7, qT, qU, qV, gT, gU, qW int32
	var aK, b8, b9, qX, qY, qZ, ca, cb, cc, cd, q0, q1, q2, q3, q4, q5 int32
	var aL, q6, q7, q8, ce, q9, d1, ra, cf, cg, rb, d2, rc, rd, re, rf int32
	var rg, d3, rh, ri, rj, ch, gV, gW, rk, rl, rm, rn, ro, rp, rq, ci int32
	var rr, rs, d4, V, cj, rt, gX, ru, rv, al, rw, rx, ck, ry, rz, cl int32
	var cm, rA, gY, rB, rC, aM, am, rD, rE, cn, rF, rG, rH, d5, d6, rI int32
	var d7, d8, d9, ea, rJ, rK, rL, rM, rN, rO, eb, rP, rQ, rR, gZ, rS int32
	var ec, rT, ed, g0, g1, aN, rU, rV, aO, g2, rW, co, rX, rY, rZ, r0 int32
	var r1, cp, r2, r3, r4, g3, g4, g5, r5, r6, r7, r8, r9, sa, sb, ee int32
	var sc, sd, ef, g6, se, cq, cr, eg, sf, g7, sg, sh, W, si, eh, sj int32
	var sk, sl, g8, sm, sn, g9, ha, hb, so, sp, sq, sr, ss, st, cs, su int32
	var sv, sw, hc, sx, ei, sy, ej, sz, ct, sA, sB, sC, sD, sE, cu, sF int32
	var sG, sH, hd, he, hf, sI, sJ, sK, sL, sM, sN, sO, ek, sP, sQ, el int32
	var hg, sR, cv, cw, em, sS, hh, sT, sU, X, sV, en, sW, sX, sY, hi int32
	var sZ, s0, hj, hk, hl, s1, s2, s3, s4, s5, s6, cx, s7, s8, s9, hm int32
	var ta, hn, y, B, C, D, E, tb, ho, eo, ep, eq, er, tc, td, cy int32
	var te, tf, tg, hp, hq, hr, hs, ht, th, ti, es, et, tj, tk, tl, g int32
	var h, i, j, k, l, n, tm, tn, to, tp, tq, tr, ab, ts, tt, tu int32
	var tv, eu, Y, hu, tw, hv, aP, tx, ev, cz, ty, ew, cA, tz, ex, hw float64
	var hx, an, tA, ey, ac, aQ, aR, tB, ez, t, tC, eA, tD, eB, z, tE float64
	var eC, tF, eD, F, eE, hy, o float64
	_, _ = m9, qM
	ad = 0
	hz = m.G1
	if hz == 2 {
		goto Z
	}
	aS = l0
	eF = ad
	eG = ad
	eu = float64(0)
	aa = ad
	q = ad
	r = ad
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
	aT = eF
	c = eG
ae:
	hT = m.G1
	eH = 0
	if base.B2i32(hT == eH)|base.B2i32(f == eH) != 0 {
		goto af
	}
ag:
	hV = m.G1
	if hV == 0 {
		goto ah
	}
	G = aS
	p = aT
	Y = eu
ai:
	hY = m.G1
	if hY == 0 {
		goto aj
	}
	cE = G
	aP = Y
	aU = aa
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
		F = aP
		C = aU
		D = q
		E = r
		goto b
	}
	cK = cJ
	cz = aP
	a0 = aU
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
		F = cz
		C = a0
		D = q
		E = r
		goto b
	}
	cQ = cP
	cA = cz
	a6 = a0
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
		F = cA
		C = a6
		D = q
		E = r
		goto b
	}
	ff = cV
	hw = cA
	fg = a6
at:
	jT = m.G1
	if jT != 0 {
		goto au
	}
	hx = float64(0)
av:
	bc = ff
	an = hx
	ap = fg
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
		F = an
		C = ap
		D = q
		E = r
		goto b
	}
	u = c0
	ac = an
	c1 = ap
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
	c9 = u
	aR = ac
aJ:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(f == 7) != 0 {
		goto aK
	}
	de = c9
aL:
	lU = m.G1
	if lU == 0 {
		y = de
		B = A
		F = aR
		C = L
		D = d
		E = e
		goto b
	}
	df = de
	dg = A
	t = aR
	s = L
v:
	lV = m.G1
	if lV == 0 {
		goto aM
	}
	bs = df
	bt = dg
aN:
	l1 = m.G1
	if base.B2i32(l1 == 0)|base.B2i32(f == 8) != 0 {
		goto aO
	}
	bw = bs
aP:
	mC = m.G1
	if mC != 0 {
		goto aQ
	}
	bx = base.B2i32(bw != 2)
aR:
	mD = m.G1
	if mD == 0 {
		goto aS
	}
	by = bw
	at = bx
aT:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(f == 9) != 0 {
		goto aU
	}
	dr = by
aV:
	nx = m.G1
	if nx == 0 {
		gf = dr
		ai = at
		goto aW
	}
	bH = dr
	bI = at
aX:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(f == 10) != 0 {
		goto aY
	}
	dC = bH
aZ:
	og = m.G1
	if og == 0 {
		goto a0
	}
	ge = dC
a1:
	gf = ge
	ai = bI
aW:
	oh = m.G1
	oi = m.G1
	if oi != 0 {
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
	dJ = aC
a7:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(f == 12) != 0 {
		goto a8
	}
	dO = dJ
a9:
	py = m.G1
	if py == 0 {
		y = dO
		B = ai
		F = t
		C = s
		D = d
		E = e
		goto b
	}
	dP = dO
	dQ = ai
	z = t
	w = s
w:
	pz = m.G1
	if pz == 0 {
		goto ba
	}
	b0 = dP
	b1 = dQ
bb:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(f == 13) != 0 {
		goto bc
	}
	b4 = b0
bd:
	qf = m.G1
	if qf != 0 {
		goto be
	}
	b5 = base.B2i32(b4 != 2)
bf:
	qg = m.G1
	if qg == 0 {
		goto bg
	}
	b6 = b4
	aE = b5
bh:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(f == 14) != 0 {
		goto bi
	}
	d1 = b6
bj:
	ra = m.G1
	if ra == 0 {
		g1 = d1
		aN = aE
		goto bk
	}
	cf = d1
	cg = aE
bl:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(f == 15) != 0 {
		goto bm
	}
	ec = cf
bn:
	rT = m.G1
	if rT == 0 {
		goto bo
	}
	g0 = ec
bp:
	g1 = g0
	aN = cg
bk:
	rU = m.G1
	rV = m.G1
	if rV != 0 {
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
	ej = aO
bv:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(f == 17) != 0 {
		goto bw
	}
	hn = ej
bx:
	y = hn
	B = aN
	F = z
	C = w
	D = d
	E = e
b:
	tb = m.G1
	if tb == 0 {
		goto by
	}
	ho = y
	eo = B
	eE = F
	ep = C
	eq = D
	er = E
bz:
	tc = m.G1
	if tc == 0 {
		goto bA
	}
	cy = ho
bB:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(f == 18) != 0 {
		goto bC
	}
bD:
	tg = m.G1
	if tg == 0 {
		goto bE
	}
	hp = cy
	hq = eo
	hy = eE
	hr = ep
	hs = eq
	ht = er
bF:
	th = m.G1
	if th == 0 {
		goto bG
	}
	es = hp
	et = c
bH:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(f == 19) != 0 {
		goto bI
	}
bJ:
	tl = m.G1
	if tl == 0 {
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
	tv = *(*float64)(unsafe.Add(a, uint32(Z)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	hI = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	hJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aS = hE
	eF = hJ
	eG = hF
	eu = tv
	aa = hG
	q = hH
	r = hI
	goto aa
a:
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = n
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq + 4
	tr = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(ab)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = l
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu + 32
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
	eI = 0
	eJ = 1
	m.StepsLeft = b - 1
	Fn635(m, aT, aS, eI, eJ)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == eJ {
		g = aS
		h = aT
		i = c
		o = eu
		j = aa
		k = q
		l = r
		n = eI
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
		an = Y
		ap = aa
		goto t
	case 1:
		ff = G
		hw = Y
		fg = aa
		goto at
	case 2:
		u = G
		ac = Y
		c1 = aa
		goto u
	case 3:
		cK = G
		cz = Y
		a0 = aa
		goto an
	default:
	}
	ao = p - 65533
	switch ao {
	case 0:
		cQ = G
		cA = Y
		a6 = ao
		goto aq
	default:
		u = G
		ac = Y
		c1 = ao
		goto u
	case 2:
	}
	hu = *(*float64)(unsafe.Add(a, _consts[1]))
	cD = base.F64_eq(hu, float64(0))
	if cD != 0 {
		bc = cD
		an = hu
		ap = ao
		goto t
	}
	tw = *(*float64)(unsafe.Add(a, _consts[2]))
	hv = base.F64_mul(tw, math.Float64frombits(uint64(0x8000000000000000)))
	*(*float64)(unsafe.Add(a, _consts[1])) = hv
	cE = cD
	aP = hv
	aU = ao
	goto ak
al:
	aV = 0
	h0 = m.G1
	if h0 == 2 {
		goto bL
	}
	ev = aP
	eK = aV
	eL = aV
	eM = aV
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
	aX = eK
	aY = eL
	cH = eM
bQ:
	ij = m.G1
	eO = 0
	if base.B2i32(ij == eO)|base.B2i32(cF == eO) != 0 {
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
	eU = 1
	iB = m.G1
	if iB == eU {
		g = cE
		h = p
		i = c
		o = aP
		j = aU
		k = q
		l = r
		n = eU
		goto a
	}
	cJ = eT
	goto am
bL:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 20
	h4 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(h4)))
	tx = *(*float64)(unsafe.Add(a, uint32(aW)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ev = tx
	eK = h7
	eL = h5
	eM = h6
	goto bM
y:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = eS
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*float64)(unsafe.Add(a, uint32(aZ))) = ev
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = cH
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	eT = 0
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
	m.StepsLeft = b - 1
	eN = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = eN
	ii = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = eN
	aY = ii
	cH = cG
	goto bQ
bR:
	m.StepsLeft = b - 1
	ik = Fn5615(m, aX, aY, 4, 20)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		eQ = aX
		eR = aY
		eS = 0
		goto y
	}
	H = ik
	goto bS
bT:
	*(*float64)(unsafe.Add(a, uint32(H+12))) = ev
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
	Fn10574(m, H)
	a = m.M
	b = m.StepsLeft
	eP = 1
	iq = m.G1
	if iq == eP {
		eQ = H
		eR = cI
		eS = eP
		goto y
	}
	goto c
bY:
	m.G0 = cH + 16
	eT = H
	goto x
ao:
	a1 = 0
	iE = m.G1
	if iE == 2 {
		goto bZ
	}
	ew = math.Float64frombits(uint64(0x7ff0000000000000))
	eV = a1
	eW = a1
	eX = a1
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
	a3 = eV
	a4 = eW
	cN = eX
b4:
	iW = m.G1
	eZ = 0
	if base.B2i32(iW == eZ)|base.B2i32(cL == eZ) != 0 {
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
		o = cz
		j = a0
		k = q
		l = r
		n = 2
		goto a
	}
	cP = e4
	goto ap
bZ:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 20
	iI = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(iI)))
	ty = *(*float64)(unsafe.Add(a, uint32(a2)))
	iJ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	ew = ty
	eV = iL
	eW = iJ
	eX = iK
	goto b0
A:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = e3
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*float64)(unsafe.Add(a, uint32(a5))) = ew
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = cN
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 20
	e4 = 0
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
	m.StepsLeft = b - 1
	eY = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = eY
	iV = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = eY
	a4 = iV
	cN = cM
	goto b4
b5:
	m.StepsLeft = b - 1
	iX = Fn5615(m, a3, a4, 4, 20)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		e1 = a3
		e2 = a4
		e3 = 0
		goto A
	}
	I = iX
	goto b6
b7:
	*(*float64)(unsafe.Add(a, uint32(I+12))) = ew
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
	Fn10574(m, I)
	a = m.M
	b = m.StepsLeft
	e0 = 1
	i3 = m.G1
	if i3 == e0 {
		e1 = I
		e2 = cO
		e3 = e0
		goto A
	}
	goto d
cc:
	m.G0 = cN + 16
	e4 = I
	goto z
ar:
	a7 = 0
	jh = m.G1
	if jh == 2 {
		goto cd
	}
	ex = math.Float64frombits(uint64(0xfff0000000000000))
	e5 = a7
	e6 = a7
	e7 = a7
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
	a9 = e5
	ba = e6
	cT = e7
ci:
	jz = m.G1
	e9 = 0
	if base.B2i32(jz == e9)|base.B2i32(cR == e9) != 0 {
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
		o = cA
		j = a6
		k = q
		l = r
		n = 3
		goto a
	}
	cV = fe
	goto as
cd:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 20
	jl = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(jl)))
	tz = *(*float64)(unsafe.Add(a, uint32(a8)))
	jm = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	jo = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ex = tz
	e5 = jo
	e6 = jm
	e7 = jn
	goto ce
C:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = fd
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*float64)(unsafe.Add(a, uint32(bb))) = ex
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = fb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = fc
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = cT
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 20
	fe = 0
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
	m.StepsLeft = b - 1
	e8 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = e8
	jy = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = e8
	ba = jy
	cT = cS
	goto ci
cj:
	m.StepsLeft = b - 1
	jA = Fn5615(m, a9, ba, 4, 20)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		fb = a9
		fc = ba
		fd = 0
		goto C
	}
	J = jA
	goto ck
cl:
	*(*float64)(unsafe.Add(a, uint32(J+12))) = ex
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
	Fn10574(m, J)
	a = m.M
	b = m.StepsLeft
	fa = 1
	jG = m.G1
	if jG == fa {
		fb = J
		fc = cU
		fd = fa
		goto C
	}
	goto e
cq:
	m.G0 = cT + 16
	fe = J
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
	ey = an
	fh = bd
	fi = bd
	fj = bd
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
	bf = fh
	bg = fi
	cY = fj
cw:
	kd = m.G1
	fl = 0
	if base.B2i32(kd == fl)|base.B2i32(cW == fl) != 0 {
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
		o = an
		j = ap
		k = q
		l = r
		n = 4
		goto a
	}
	c0 = fq
	goto ax
cr:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 20
	jZ = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(jZ)))
	tA = *(*float64)(unsafe.Add(a, uint32(be)))
	j0 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(be)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ey = tA
	fh = j2
	fi = j0
	fj = j1
	goto cs
E:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = fp
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*float64)(unsafe.Add(a, uint32(bh))) = ey
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = fn
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = fo
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = cY
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 20
	fq = 0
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
	m.StepsLeft = b - 1
	fk = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = fk
	kc = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = fk
	bg = kc
	cY = cX
	goto cw
cx:
	m.StepsLeft = b - 1
	ke = Fn5615(m, bf, bg, 4, 20)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		fn = bf
		fo = bg
		fp = 0
		goto E
	}
	K = ke
	goto cy
cz:
	*(*float64)(unsafe.Add(a, uint32(K+12))) = ey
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
	Fn10574(m, K)
	a = m.M
	b = m.StepsLeft
	fm = 1
	kk = m.G1
	if kk == fm {
		fn = K
		fo = cZ
		fp = fm
		goto E
	}
	goto f
cE:
	m.G0 = cY + 16
	fq = K
	goto D
ay:
	fr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aq = fr
	d = base.I32_extend16_s(p)
	e = base.B2i32(35 < fr)
	goto az
aA:
	if e != 0 {
		df = u
		dg = p
		t = ac
		s = aq
		goto v
	}
	if aq < -35 {
		dP = u
		dQ = p
		z = ac
		w = aq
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
	fs = kA * 9
	c2 = fs
	c3 = fs + 25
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
	ft = bj
	fu = bj
cG:
	kL = m.G1
	if kL == 2 {
		goto cH
	}
	fv = bj
cI:
	kS = m.G1
	if kS == 0 {
		goto cJ
	}
	c6 = ft
	c7 = fu
cK:
	kV = m.G1
	fw = 0
	if base.B2i32(kV == fw)|base.B2i32(fv == fw) != 0 {
		goto cL
	}
	fx = bl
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
		o = ac
		j = bi
		k = d
		l = e
		n = 5
		goto a
	}
	ar = fy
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
	ft = kK
	fu = kJ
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
	fy = 0
	goto G
cH:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	fv = kR
	goto cI
cJ:
	kT = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	kU = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	c6 = kT
	c7 = kU
	goto cK
cL:
	m.StepsLeft = b - 1
	kW = Fn9487(m, c6, bl, c5, c7)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		goto cO
	}
	fx = kW
	goto cM
cN:
	fy = fx
	goto G
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ar
	fz = ar + 16
	la = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if la&32 != 0 {
		goto cP
	}
	fA = fz
cQ:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+12))
	A = fA
	L = ld
	goto aF
cP:
	lb = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = lb
	goto cQ
aG:
	fB = 0
	m.StepsLeft = b - 1
	Fn732(m, u, A, L, fB, fB)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		g = u
		h = A
		i = c
		o = ac
		j = L
		k = d
		l = e
		n = 6
		goto a
	}
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 32
	fC = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = fC
	m.StepsLeft = b - 1
	aQ = Fn10551(m, A, fC)
	a = m.M
	b = m.StepsLeft
	lh = *(*int32)(unsafe.Add(a, _consts[4]))
	fD = base.B2i32(lh != 68)
	if fD == 0 {
		goto cR
	}
	fF = fD
cS:
	c9 = fF
	aR = aQ
	goto aJ
cR:
	fE = base.F64_eq(aQ, float64(0))
	if fE != 0 {
		dP = fE
		dQ = A
		z = aQ
		w = L
		goto w
	}
	c8 = base.F64_eq(base.F64_abs(aQ), math.Float64frombits(uint64(0x7ff0000000000000)))
	if c8 != 0 {
		df = c8
		dg = A
		t = aQ
		s = L
		goto v
	}
	fF = c8
	goto cS
aK:
	bn = 0
	lj = m.G1
	if lj == 2 {
		goto cT
	}
	ez = aR
	fG = bn
	fH = bn
	fI = bn
cU:
	lr = m.G1
	if lr == 2 {
		goto cV
	}
	da = bn
cW:
	ly = m.G1
	if ly == 0 {
		goto cX
	}
	bp = fG
	bq = fH
	dc = fI
cY:
	lB = m.G1
	fK = 0
	if base.B2i32(lB == fK)|base.B2i32(da == fK) != 0 {
		goto cZ
	}
	N = bp
c0:
	lE = m.G1
	if lE == 0 {
		goto c1
	}
	dd = bq
c2:
	lF = m.G1
	if lF == 0 {
		goto c3
	}
c4:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(da == 1) != 0 {
		goto c5
	}
g:
	lJ = m.G1
	if lJ == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	lT = m.G1
	if lT == 1 {
		g = c9
		h = A
		i = c
		o = aR
		j = L
		k = d
		l = e
		n = 7
		goto a
	}
	de = fP
	goto aL
cT:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 20
	ln = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ln)))
	tB = *(*float64)(unsafe.Add(a, uint32(bo)))
	lo = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	lq = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	ez = tB
	fG = lq
	fH = lo
	fI = lp
	goto cU
I:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = fO
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*float64)(unsafe.Add(a, uint32(br))) = ez
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fN
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = dc
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 20
	fP = 0
	goto H
cV:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	da = lx
	goto cW
cX:
	lz = m.G0
	db = lz - 16
	m.G0 = db
	m.StepsLeft = b - 1
	fJ = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = fJ
	lA = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = fJ
	bq = lA
	dc = db
	goto cY
cZ:
	m.StepsLeft = b - 1
	lC = Fn5615(m, bp, bq, 4, 20)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		fM = bp
		fN = bq
		fO = 0
		goto I
	}
	N = lC
	goto c0
c1:
	*(*float64)(unsafe.Add(a, uint32(N+12))) = ez
	dd = base.B2i32(N == 0)
	goto c2
c3:
	if dd != 0 {
		goto g
	}
	if N&3 != 0 {
		goto g
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if lG&8 != 0 {
		goto g
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn10574(m, N)
	a = m.M
	b = m.StepsLeft
	fL = 1
	lI = m.G1
	if lI == fL {
		fM = N
		fN = dd
		fO = fL
		goto I
	}
	goto g
c6:
	m.G0 = dc + 16
	fP = N
	goto H
aM:
	lW = m.G0
	fQ = 16
	dh = lW - fQ
	m.G0 = dh
	m.StepsLeft = b - 1
	fR = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = fR
	lX = *(*int32)(unsafe.Add(a, uint32(fR+28)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX+8)))
	m.G0 = dh + fQ
	lZ = *(*int32)(unsafe.Add(a, _consts[5]))
	bs = lY
	bt = lZ
	goto aN
aO:
	fS = 0
	l2 = m.G1
	if l2 == 2 {
		goto c7
	}
	bu = bs
	bv = bt
	fT = fS
c8:
	ma = m.G1
	if ma == 2 {
		goto c9
	}
	fU = fS
da:
	mh = m.G1
	if mh == 0 {
		goto db
	}
	as = fT
dc:
	mj = m.G1
	fW = 0
	if base.B2i32(mj == fW)|base.B2i32(fU == fW) != 0 {
		goto dd
	}
	dj = bu
de:
	mm = m.G1
	if mm == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	mB = m.G1
	if mB == 1 {
		g = bs
		h = bt
		i = c
		o = t
		j = s
		k = d
		l = e
		n = 8
		goto a
	}
	bw = fZ
	goto aP
c7:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 12
	l6 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(di)))
	l8 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(di)+8))
	bu = l7
	bv = l8
	fT = l9
	goto c8
dg:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = 0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bu
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = as
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 12
	fZ = 0
	goto J
c9:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	fU = mg
	goto da
db:
	mi = m.G0
	fV = mi - 16
	m.G0 = fV
	as = fV
	goto dc
dd:
	m.StepsLeft = b - 1
	mk = Fn5095(m, bu, 27870608)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		goto dg
	}
	dj = mk
	goto de
df:
	if bv == 3249 {
		goto dh
	}
	mp = *(*int32)(unsafe.Add(a, uint32(dj+24)))
	fX = *(*int32)(unsafe.Add(a, uint32(mp+48)))
	if fX == 0 {
		dk = 2
		goto K
	}
	m.StepsLeft = b - 1
	mq = Fn10002(m, fX, bv, as+12)
	a = m.M
	b = m.StepsLeft
	mr = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if mq != 0 {
		goto di
	}
	fY = 2
dj:
	dk = fY
K:
	m.G0 = as + 16
	fZ = dk
	goto J
dh:
	mn = *(*int32)(unsafe.Add(a, uint32(dj+24)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn+52)))
	dk = mo
	goto K
di:
	fY = mr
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
	mE = m.G0
	f0 = 16
	dm = mE - f0
	m.G0 = dm
	m.StepsLeft = b - 1
	f1 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = f1
	mF = *(*int32)(unsafe.Add(a, uint32(f1+28)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF+8)))
	m.G0 = dm + f0
	mH = *(*int32)(unsafe.Add(a, _consts[5]))
	by = mG
	at = mH
	goto aT
aU:
	dn = 0
	mJ = m.G1
	if mJ == 2 {
		goto dk
	}
	v = by
	av = at
	O = 1
	f2 = dn
	ae = dn
dl:
	mT = m.G1
	if mT == 2 {
		goto dm
	}
	aw = dn
dn:
	m0 = m.G1
	if m0 != 0 {
		goto do
	}
	ax = base.B2i32(v == 0)
dp:
	m1 = m.G1
	if m1 == 0 {
		goto dq
	}
	dp = ax
dr:
	m3 = m.G1
	f3 = 0
	if base.B2i32(m3 == f3)|base.B2i32(aw == f3) != 0 {
		goto ds
	}
	af = dp
dt:
	m6 = m.G1
	if m6 == 0 {
		goto du
	}
	P = v
	ay = ae
dv:
	m8 = m.G1
	if m8|ay == 0 {
		goto dw
	}
	na = m.G1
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
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(aw == 2) != 0 {
		goto dB
	}
	f7 = bz
dC:
	f8 = f7
dD:
	nj = m.G1
	if nj == 0 {
		goto dE
	}
	az = f8
	bA = af
	bB = ay
p:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(aw == 3) != 0 {
		goto dF
	}
dG:
	nm = m.G1
	if nm == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	nw = m.G1
	if nw == 1 {
		g = by
		h = at
		i = c
		o = t
		j = s
		k = d
		l = e
		n = 9
		goto a
	}
	dr = bG
	goto aV
dk:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 20
	mN = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(mN)))
	mO = *(*int32)(unsafe.Add(a, uint32(au)))
	mP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	mR = *(*int32)(unsafe.Add(a, uint32(au)+16))
	mS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	v = mO
	av = mS
	O = mP
	f2 = mQ
	ae = mR
	goto dl
i:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = bF
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bC
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bE
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 20
	bG = 0
	goto h
dm:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	aw = mZ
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
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	do = m2 & 8
	if do != 0 {
		az = v
		bA = do
		bB = ae
		goto p
	}
	dp = do
	goto dr
ds:
	m.StepsLeft = b - 1
	m4 = Fn5095(m, v, 27870608)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		bC = v
		bD = dp
		bE = ae
		bF = 0
		goto i
	}
	af = m4
	goto dt
du:
	f4 = *(*int32)(unsafe.Add(a, uint32(af+24)))
	if av != 3249 {
		m7 = *(*int32)(unsafe.Add(a, uint32(f4+48)))
		P = m7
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
	m9 = Fn10005(m, P, av)
	a = m.M
	b = m.StepsLeft
	bG = O
	goto h
dx:
	f5 = na
	goto dy
dz:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(aw == 1) != 0 {
		goto dI
	}
	dq = P
dJ:
	ne = m.G1
	if ne == 0 {
		goto dK
	}
dL:
	bz = dq
	goto dA
dI:
	m.StepsLeft = b - 1
	nc = Fn9997(m, 0)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	nd = m.G1
	if nd == f6 {
		bC = P
		bD = af
		bE = ay
		bF = f6
		goto i
	}
	dq = nc
	goto dJ
dK:
	nf = *(*int32)(unsafe.Add(a, uint32(af+24)))
	*(*int32)(unsafe.Add(a, uint32(nf+48))) = dq
	goto dL
dB:
	m.StepsLeft = b - 1
	nh = Fn10003(m, bz, av, O)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		bC = bz
		bD = af
		bE = ay
		bF = 2
		goto i
	}
	f7 = nh
	goto dC
dE:
	bG = O
	goto h
dF:
	m.StepsLeft = b - 1
	Fn5193(m, az, 25196362, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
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
	ds = 0
	nz = m.G1
	if nz == 2 {
		goto dM
	}
	bJ = bH
	f9 = ds
	ga = ds
dN:
	nH = m.G1
	if nH == 2 {
		goto dO
	}
	bK = ds
dP:
	nO = m.G1
	if nO == 0 {
		goto dQ
	}
	Q = f9
	bL = ga
dR:
	nQ = m.G1
	gb = 0
	if base.B2i32(nQ == gb)|base.B2i32(bK == gb) != 0 {
		goto dS
	}
	ag = bJ
dT:
	nT = m.G1
	if nT == 0 {
		goto dU
	}
	bM = bL
dV:
	nV = m.G1
	if nV == 0 {
		goto dW
	}
	bN = ag
	bO = Q
dX:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(bK == 1) != 0 {
		goto dY
	}
dZ:
	nZ = m.G1
	if nZ == 0 {
		goto d0
	}
	aB = bN
	ah = bO
d1:
	n0 = m.G1
	if n0 == 0 {
		goto d2
	}
	bP = aB
d3:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(bK == 2) != 0 {
		goto d4
	}
d5:
	n4 = m.G1
	if n4 == 0 {
		goto d6
	}
	dv = bP
	dw = ah
L:
	n5 = m.G1
	if n5 == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	of = m.G1
	if of == 1 {
		g = bH
		h = bI
		i = c
		o = t
		j = s
		k = d
		l = e
		n = 10
		goto a
	}
	dC = gd
	goto aZ
dM:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 12
	nD = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = *(*int32)(unsafe.Add(a, uint32(dt)))
	nF = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	bJ = nE
	f9 = nG
	ga = nF
	goto dN
q:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = dA
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dx
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = dz
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 12
	gd = 0
	goto M
dO:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 4
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	bK = nN
	goto dP
dQ:
	nP = m.G0
	du = nP - 32
	m.G0 = du
	Q = du
	bL = du + 28
	goto dR
dS:
	m.StepsLeft = b - 1
	nR = Fn7447(m, bJ, bL)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		dx = bJ
		dy = Q
		dz = bL
		dA = 0
		goto q
	}
	ag = nR
	goto dT
dU:
	nU = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	bM = base.B2i32(nU == 0)
	goto dV
dW:
	if bM != 0 {
		aB = ag
		ah = Q
		goto d1
	}
	if 4294934527 < uint32(ag) {
		dv = ag
		dw = Q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ag
	nW = *(*int32)(unsafe.Add(a, _consts[6]))
	bN = nW
	bO = Q + 16
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn5050(m, bN, 25367583, bO)
	a = m.M
	b = m.StepsLeft
	gc = 1
	nY = m.G1
	if nY == gc {
		dx = bN
		dy = bO
		dz = bM
		dA = gc
		goto q
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	if uint32(aB) < 65536 {
		dv = aB
		dw = ah
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB
	n1 = *(*int32)(unsafe.Add(a, _consts[6]))
	bP = n1
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn5050(m, bP, 25367636, ah)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		dx = bP
		dy = ah
		dz = bM
		dA = 2
		goto q
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.G0 = dw + 32
	gd = dv & 65535
	goto M
a0:
	dD = dC & 1
	if dD != 0 {
		ho = dD
		eo = bI
		eE = t
		ep = s
		eq = d
		er = e
		goto bz
	}
	ge = dD
	goto a1
a2:
	aC = gf
	goto a3
a4:
	gg = oh
	goto a5
a6:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(f == 11) != 0 {
		goto d8
	}
	dI = aC
d9:
	oV = m.G1
	if oV == 0 {
		y = dI
		B = ai
		F = t
		C = s
		D = d
		E = e
		goto b
	}
	dJ = dI
	goto a7
d8:
	bQ = 0
	ok = m.G1
	if ok == 2 {
		goto ea
	}
	eA = math.Float64frombits(uint64(0xfff0000000000000))
	gh = bQ
	gi = bQ
	gj = bQ
eb:
	os = m.G1
	if os == 2 {
		goto ec
	}
	dE = bQ
ed:
	oz = m.G1
	if oz == 0 {
		goto ee
	}
	bS = gh
	bT = gi
	dG = gj
ef:
	oC = m.G1
	gl = 0
	if base.B2i32(oC == gl)|base.B2i32(dE == gl) != 0 {
		goto eg
	}
	R = bS
eh:
	oF = m.G1
	if oF == 0 {
		goto ei
	}
	dH = bT
ej:
	oG = m.G1
	if oG == 0 {
		goto ek
	}
el:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(dE == 1) != 0 {
		goto em
	}
j:
	oK = m.G1
	if oK == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	oU = m.G1
	if oU == 1 {
		g = aC
		h = ai
		i = c
		o = t
		j = s
		k = d
		l = e
		n = 11
		goto a
	}
	dI = gr
	goto d9
ea:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 20
	oo = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(oo)))
	tC = *(*float64)(unsafe.Add(a, uint32(bR)))
	op = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	oq = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	or = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	eA = tC
	gh = or
	gi = op
	gj = oq
	goto eb
O:
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = gq
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 4
	oQ = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*float64)(unsafe.Add(a, uint32(bU))) = eA
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = gp
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = dG
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT + 20
	gr = 0
	goto N
ec:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	dE = oy
	goto ed
ee:
	oA = m.G0
	dF = oA - 16
	m.G0 = dF
	m.StepsLeft = b - 1
	gk = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = gk
	oB = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = gk
	bT = oB
	dG = dF
	goto ef
eg:
	m.StepsLeft = b - 1
	oD = Fn5615(m, bS, bT, 4, 20)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		gn = bS
		gp = bT
		gq = 0
		goto O
	}
	R = oD
	goto eh
ei:
	*(*float64)(unsafe.Add(a, uint32(R+12))) = eA
	dH = base.B2i32(R == 0)
	goto ej
ek:
	if dH != 0 {
		goto j
	}
	if R&3 != 0 {
		goto j
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if oH&8 != 0 {
		goto j
	}
	goto el
em:
	m.StepsLeft = b - 1
	Fn10574(m, R)
	a = m.M
	b = m.StepsLeft
	gm = 1
	oJ = m.G1
	if oJ == gm {
		gn = R
		gp = dH
		gq = gm
		goto O
	}
	goto j
en:
	m.G0 = dG + 16
	gr = R
	goto N
a8:
	bV = 0
	oX = m.G1
	if oX == 2 {
		goto eo
	}
	eB = math.Float64frombits(uint64(0x7ff0000000000000))
	gs = bV
	gt = bV
	gu = bV
ep:
	o5 = m.G1
	if o5 == 2 {
		goto eq
	}
	dK = bV
er:
	pc = m.G1
	if pc == 0 {
		goto es
	}
	bX = gs
	bY = gt
	dM = gu
et:
	pf = m.G1
	gw = 0
	if base.B2i32(pf == gw)|base.B2i32(dK == gw) != 0 {
		goto eu
	}
	S = bX
ev:
	pi = m.G1
	if pi == 0 {
		goto ew
	}
	dN = bY
ex:
	pj = m.G1
	if pj == 0 {
		goto ey
	}
ez:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(dK == 1) != 0 {
		goto eA
	}
k:
	pn = m.G1
	if pn == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	px = m.G1
	if px == 1 {
		g = dJ
		h = ai
		i = c
		o = t
		j = s
		k = d
		l = e
		n = 12
		goto a
	}
	dO = gB
	goto a9
eo:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 20
	o1 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(o1)))
	tD = *(*float64)(unsafe.Add(a, uint32(bW)))
	o2 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	o3 = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	o4 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	eB = tD
	gs = o4
	gt = o2
	gu = o3
	goto ep
Q:
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = gA
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 4
	pt = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*float64)(unsafe.Add(a, uint32(bZ))) = eB
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = dM
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + 20
	gB = 0
	goto P
eq:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 4
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	dK = pb
	goto er
es:
	pd = m.G0
	dL = pd - 16
	m.G0 = dL
	m.StepsLeft = b - 1
	gv = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = gv
	pe = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = gv
	bY = pe
	dM = dL
	goto et
eu:
	m.StepsLeft = b - 1
	pg = Fn5615(m, bX, bY, 4, 20)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		gy = bX
		gz = bY
		gA = 0
		goto Q
	}
	S = pg
	goto ev
ew:
	*(*float64)(unsafe.Add(a, uint32(S+12))) = eB
	dN = base.B2i32(S == 0)
	goto ex
ey:
	if dN != 0 {
		goto k
	}
	if S&3 != 0 {
		goto k
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if pk&8 != 0 {
		goto k
	}
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn10574(m, S)
	a = m.M
	b = m.StepsLeft
	gx = 1
	pm = m.G1
	if pm == gx {
		gy = S
		gz = dN
		gA = gx
		goto Q
	}
	goto k
eB:
	m.G0 = dM + 16
	gB = S
	goto P
ba:
	pA = m.G0
	gC = 16
	dR = pA - gC
	m.G0 = dR
	m.StepsLeft = b - 1
	gD = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = gD
	pB = *(*int32)(unsafe.Add(a, uint32(gD+28)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB+8)))
	m.G0 = dR + gC
	pD = *(*int32)(unsafe.Add(a, _consts[5]))
	b0 = pC
	b1 = pD
	goto bb
bc:
	gE = 0
	pF = m.G1
	if pF == 2 {
		goto eC
	}
	b2 = b0
	b3 = b1
	gF = gE
eD:
	pN = m.G1
	if pN == 2 {
		goto eE
	}
	gG = gE
eF:
	pU = m.G1
	if pU == 0 {
		goto eG
	}
	aD = gF
eH:
	pW = m.G1
	gI = 0
	if base.B2i32(pW == gI)|base.B2i32(gG == gI) != 0 {
		goto eI
	}
	dT = b2
eJ:
	pZ = m.G1
	if pZ == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	qe = m.G1
	if qe == 1 {
		g = b0
		h = b1
		i = c
		o = z
		j = w
		k = d
		l = e
		n = 13
		goto a
	}
	b4 = gL
	goto bd
eC:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 12
	pJ = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pK = *(*int32)(unsafe.Add(a, uint32(dS)))
	pL = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	b2 = pK
	b3 = pL
	gF = pM
	goto eD
eL:
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = 0
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 4
	qa = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = b2
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(dV)+8)) = aD
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + 12
	gL = 0
	goto R
eE:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 4
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	gG = pT
	goto eF
eG:
	pV = m.G0
	gH = pV - 16
	m.G0 = gH
	aD = gH
	goto eH
eI:
	m.StepsLeft = b - 1
	pX = Fn5095(m, b2, 27870608)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == 1 {
		goto eL
	}
	dT = pX
	goto eJ
eK:
	if b3 == 3249 {
		goto eM
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(dT+24)))
	gJ = *(*int32)(unsafe.Add(a, uint32(p2+48)))
	if gJ == 0 {
		dU = 2
		goto S
	}
	m.StepsLeft = b - 1
	p3 = Fn10002(m, gJ, b3, aD+12)
	a = m.M
	b = m.StepsLeft
	p4 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if p3 != 0 {
		goto eN
	}
	gK = 2
eO:
	dU = gK
S:
	m.G0 = aD + 16
	gL = dU
	goto R
eM:
	p0 = *(*int32)(unsafe.Add(a, uint32(dT+24)))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0+52)))
	dU = p1
	goto S
eN:
	gK = p4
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
	qh = m.G0
	gM = 16
	dW = qh - gM
	m.G0 = dW
	m.StepsLeft = b - 1
	gN = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = gN
	qi = *(*int32)(unsafe.Add(a, uint32(gN+28)))
	qj = *(*int32)(unsafe.Add(a, uint32(qi+8)))
	m.G0 = dW + gM
	qk = *(*int32)(unsafe.Add(a, _consts[5]))
	b6 = qj
	aE = qk
	goto bh
bi:
	dX = 0
	qm = m.G1
	if qm == 2 {
		goto eP
	}
	x = b6
	aG = aE
	T = 1
	gO = dX
	aj = dX
eQ:
	qw = m.G1
	if qw == 2 {
		goto eR
	}
	aH = dX
eS:
	qD = m.G1
	if qD != 0 {
		goto eT
	}
	aI = base.B2i32(x == 0)
eU:
	qE = m.G1
	if qE == 0 {
		goto eV
	}
	dZ = aI
eW:
	qG = m.G1
	gP = 0
	if base.B2i32(qG == gP)|base.B2i32(aH == gP) != 0 {
		goto eX
	}
	ak = dZ
eY:
	qJ = m.G1
	if qJ == 0 {
		goto eZ
	}
	U = x
	aJ = aj
e0:
	qL = m.G1
	if qL|aJ == 0 {
		goto e1
	}
	qN = m.G1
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
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(aH == 2) != 0 {
		goto e6
	}
	gT = b7
e7:
	gU = gT
e8:
	qW = m.G1
	if qW == 0 {
		goto e9
	}
	aK = gU
	b8 = ak
	b9 = aJ
r:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(aH == 3) != 0 {
		goto fa
	}
fb:
	qZ = m.G1
	if qZ == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q9 = m.G1
	if q9 == 1 {
		g = b6
		h = aE
		i = c
		o = z
		j = w
		k = d
		l = e
		n = 14
		goto a
	}
	d1 = ce
	goto bj
eP:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 20
	qq = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = *(*int32)(unsafe.Add(a, uint32(aF)))
	qs = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	qt = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	qu = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	qv = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	x = qr
	aG = qv
	T = qs
	gO = qt
	aj = qu
	goto eQ
m:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = cd
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = cc
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 20
	ce = 0
	goto l
eR:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	aH = qC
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
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	dY = qF & 8
	if dY != 0 {
		aK = x
		b8 = dY
		b9 = aj
		goto r
	}
	dZ = dY
	goto eW
eX:
	m.StepsLeft = b - 1
	qH = Fn5095(m, x, 27870608)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		ca = x
		cb = dZ
		cc = aj
		cd = 0
		goto m
	}
	ak = qH
	goto eY
eZ:
	gQ = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	if aG != 3249 {
		qK = *(*int32)(unsafe.Add(a, uint32(gQ+48)))
		U = qK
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
	qM = Fn10005(m, U, aG)
	a = m.M
	b = m.StepsLeft
	ce = T
	goto l
e2:
	gR = qN
	goto e3
e4:
	qO = m.G1
	if base.B2i32(qO == 0)|base.B2i32(aH == 1) != 0 {
		goto fd
	}
	d0 = U
fe:
	qR = m.G1
	if qR == 0 {
		goto ff
	}
fg:
	b7 = d0
	goto e5
fd:
	m.StepsLeft = b - 1
	qP = Fn9997(m, 0)
	a = m.M
	b = m.StepsLeft
	gS = 1
	qQ = m.G1
	if qQ == gS {
		ca = U
		cb = ak
		cc = aJ
		cd = gS
		goto m
	}
	d0 = qP
	goto fe
ff:
	qS = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	*(*int32)(unsafe.Add(a, uint32(qS+48))) = d0
	goto fg
e6:
	m.StepsLeft = b - 1
	qU = Fn10003(m, b7, aG, T)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		ca = b7
		cb = ak
		cc = aJ
		cd = 2
		goto m
	}
	gT = qU
	goto e7
e9:
	ce = T
	goto l
fa:
	m.StepsLeft = b - 1
	Fn5193(m, aK, 25196362, 0)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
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
	d2 = 0
	rc = m.G1
	if rc == 2 {
		goto fh
	}
	ch = cf
	gV = d2
	gW = d2
fi:
	rk = m.G1
	if rk == 2 {
		goto fj
	}
	ci = d2
fk:
	rr = m.G1
	if rr == 0 {
		goto fl
	}
	V = gV
	cj = gW
fm:
	rt = m.G1
	gX = 0
	if base.B2i32(rt == gX)|base.B2i32(ci == gX) != 0 {
		goto fn
	}
	al = ch
fo:
	rw = m.G1
	if rw == 0 {
		goto fp
	}
	ck = cj
fq:
	ry = m.G1
	if ry == 0 {
		goto fr
	}
	cl = al
	cm = V
fs:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(ci == 1) != 0 {
		goto ft
	}
fu:
	rC = m.G1
	if rC == 0 {
		goto fv
	}
	aM = cl
	am = cm
fw:
	rD = m.G1
	if rD == 0 {
		goto fx
	}
	cn = aM
fy:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(ci == 2) != 0 {
		goto fz
	}
fA:
	rH = m.G1
	if rH == 0 {
		goto fB
	}
	d5 = cn
	d6 = am
T:
	rI = m.G1
	if rI == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	rS = m.G1
	if rS == 1 {
		g = cf
		h = cg
		i = c
		o = z
		j = w
		k = d
		l = e
		n = 15
		goto a
	}
	ec = gZ
	goto bn
fh:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 12
	rg = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(rg)))
	rh = *(*int32)(unsafe.Add(a, uint32(d3)))
	ri = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	rj = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	ch = rh
	gV = rj
	gW = ri
	goto fi
s:
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = ea
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN + 4
	rO = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = d7
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = d9
	rP = m.G2
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rR + 12
	gZ = 0
	goto U
fj:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 4
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	ci = rq
	goto fk
fl:
	rs = m.G0
	d4 = rs - 32
	m.G0 = d4
	V = d4
	cj = d4 + 28
	goto fm
fn:
	m.StepsLeft = b - 1
	ru = Fn7447(m, ch, cj)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == 1 {
		d7 = ch
		d8 = V
		d9 = cj
		ea = 0
		goto s
	}
	al = ru
	goto fo
fp:
	rx = *(*int32)(unsafe.Add(a, uint32(V)+28))
	ck = base.B2i32(rx == 0)
	goto fq
fr:
	if ck != 0 {
		aM = al
		am = V
		goto fw
	}
	if 4294934527 < uint32(al) {
		d5 = al
		d6 = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = al
	rz = *(*int32)(unsafe.Add(a, _consts[6]))
	cl = rz
	cm = V + 16
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn5050(m, cl, 25367583, cm)
	a = m.M
	b = m.StepsLeft
	gY = 1
	rB = m.G1
	if rB == gY {
		d7 = cl
		d8 = cm
		d9 = ck
		ea = gY
		goto s
	}
	goto fu
fv:
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	if uint32(aM) < 65536 {
		d5 = aM
		d6 = am
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM
	rE = *(*int32)(unsafe.Add(a, _consts[6]))
	cn = rE
	goto fy
fz:
	m.StepsLeft = b - 1
	Fn5050(m, cn, 25367636, am)
	a = m.M
	b = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		d7 = cn
		d8 = am
		d9 = ck
		ea = 2
		goto s
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	m.G0 = d6 + 32
	gZ = d5 & 65535
	goto U
bo:
	ed = ec & 4
	if ed != 0 {
		hp = ed
		hq = cg
		hy = z
		hr = w
		hs = d
		ht = e
		goto bF
	}
	g0 = ed
	goto bp
bq:
	aO = g1
	goto br
bs:
	g2 = rU
	goto bt
bu:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(f == 16) != 0 {
		goto fD
	}
	ei = aO
fE:
	sy = m.G1
	if sy == 0 {
		y = ei
		B = aN
		F = z
		C = w
		D = d
		E = e
		goto b
	}
	ej = ei
	goto bv
fD:
	co = 0
	rX = m.G1
	if rX == 2 {
		goto fF
	}
	eC = math.Float64frombits(uint64(0x8000000000000000))
	g3 = co
	g4 = co
	g5 = co
fG:
	r5 = m.G1
	if r5 == 2 {
		goto fH
	}
	ee = co
fI:
	sc = m.G1
	if sc == 0 {
		goto fJ
	}
	cq = g3
	cr = g4
	eg = g5
fK:
	sf = m.G1
	g7 = 0
	if base.B2i32(sf == g7)|base.B2i32(ee == g7) != 0 {
		goto fL
	}
	W = cq
fM:
	si = m.G1
	if si == 0 {
		goto fN
	}
	eh = cr
fO:
	sj = m.G1
	if sj == 0 {
		goto fP
	}
fQ:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(ee == 1) != 0 {
		goto fR
	}
n:
	sn = m.G1
	if sn == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	sx = m.G1
	if sx == 1 {
		g = aO
		h = aN
		i = c
		o = z
		j = w
		k = d
		l = e
		n = 16
		goto a
	}
	ei = hc
	goto fE
fF:
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 - 20
	r1 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(r1)))
	tE = *(*float64)(unsafe.Add(a, uint32(cp)))
	r2 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	r3 = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	eC = tE
	g3 = r4
	g4 = r2
	g5 = r3
	goto fG
W:
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = hb
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss + 4
	st = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*float64)(unsafe.Add(a, uint32(cs))) = eC
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = g9
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = ha
	*(*int32)(unsafe.Add(a, uint32(cs)+16)) = eg
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 20
	hc = 0
	goto V
fH:
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 - 4
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	ee = sb
	goto fI
fJ:
	sd = m.G0
	ef = sd - 16
	m.G0 = ef
	m.StepsLeft = b - 1
	g6 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = g6
	se = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = g6
	cr = se
	eg = ef
	goto fK
fL:
	m.StepsLeft = b - 1
	sg = Fn5615(m, cq, cr, 4, 20)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		g9 = cq
		ha = cr
		hb = 0
		goto W
	}
	W = sg
	goto fM
fN:
	*(*float64)(unsafe.Add(a, uint32(W+12))) = eC
	eh = base.B2i32(W == 0)
	goto fO
fP:
	if eh != 0 {
		goto n
	}
	if W&3 != 0 {
		goto n
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if sk&8 != 0 {
		goto n
	}
	goto fQ
fR:
	m.StepsLeft = b - 1
	Fn10574(m, W)
	a = m.M
	b = m.StepsLeft
	g8 = 1
	sm = m.G1
	if sm == g8 {
		g9 = W
		ha = eh
		hb = g8
		goto W
	}
	goto n
fS:
	m.G0 = eg + 16
	hc = W
	goto V
bw:
	ct = 0
	sA = m.G1
	if sA == 2 {
		goto fT
	}
	eD = float64(0)
	hd = ct
	he = ct
	hf = ct
fU:
	sI = m.G1
	if sI == 2 {
		goto fV
	}
	ek = ct
fW:
	sP = m.G1
	if sP == 0 {
		goto fX
	}
	cv = hd
	cw = he
	em = hf
fY:
	sS = m.G1
	hh = 0
	if base.B2i32(sS == hh)|base.B2i32(ek == hh) != 0 {
		goto fZ
	}
	X = cv
f0:
	sV = m.G1
	if sV == 0 {
		goto f1
	}
	en = cw
f2:
	sW = m.G1
	if sW == 0 {
		goto f3
	}
f4:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(ek == 1) != 0 {
		goto f5
	}
o:
	s0 = m.G1
	if s0 == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ta = m.G1
	if ta == 1 {
		g = ej
		h = aN
		i = c
		o = z
		j = w
		k = d
		l = e
		n = 17
		goto a
	}
	hn = hm
	goto bx
fT:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 20
	sE = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(sE)))
	tF = *(*float64)(unsafe.Add(a, uint32(cu)))
	sF = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	sG = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	sH = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	eD = tF
	hd = sH
	he = sF
	hf = sG
	goto fU
Y:
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = hl
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 4
	s6 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*float64)(unsafe.Add(a, uint32(cx))) = eD
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = hj
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = hk
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = em
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 20
	hm = 0
	goto X
fV:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 4
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	ek = sO
	goto fW
fX:
	sQ = m.G0
	el = sQ - 16
	m.G0 = el
	m.StepsLeft = b - 1
	hg = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = hg
	sR = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = hg
	cw = sR
	em = el
	goto fY
fZ:
	m.StepsLeft = b - 1
	sT = Fn5615(m, cv, cw, 4, 20)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == 1 {
		hj = cv
		hk = cw
		hl = 0
		goto Y
	}
	X = sT
	goto f0
f1:
	*(*float64)(unsafe.Add(a, uint32(X+12))) = eD
	en = base.B2i32(X == 0)
	goto f2
f3:
	if en != 0 {
		goto o
	}
	if X&3 != 0 {
		goto o
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if sX&8 != 0 {
		goto o
	}
	goto f4
f5:
	m.StepsLeft = b - 1
	Fn10574(m, X)
	a = m.M
	b = m.StepsLeft
	hi = 1
	sZ = m.G1
	if sZ == hi {
		hj = X
		hk = en
		hl = hi
		goto Y
	}
	goto o
f6:
	m.G0 = em + 16
	hm = X
	goto X
by:
	m.G0 = c + 48
	m.StepsLeft = b
	return y
bA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25233319
	td = *(*int32)(unsafe.Add(a, _consts[7]))
	cy = td
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5050(m, cy, 25208608, c)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		g = cy
		h = eo
		i = c
		o = eE
		j = ep
		k = eq
		l = er
		n = 18
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25233319
	ti = *(*int32)(unsafe.Add(a, _consts[7]))
	es = ti
	et = c + 16
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5050(m, es, 25208608, et)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		g = es
		h = hq
		i = et
		o = hy
		j = hr
		k = hs
		l = ht
		n = 19
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, de, df, dg, dh, di, C, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var q, D, r, ca, U, cb, cc, V, af, ds, dt, du, dv, dw, dx, dy int32
	var e, dz, dA, cd, dB, ce, bi, cf, dC, dD, dE, av, aw, p, dF, cg int32
	var ch, dG, dH, dI, dJ, dK, bj, dL, dM, dN, ax, ay, ci, dO, dP, dQ int32
	var dR, dS, dT, dU, cj, dV, dW, ck, ag, dX, cl, dY, dZ, bk, d0, d1 int32
	var d2, d3, cm, d4, d5, cn, bl, d6, d7, d8, d9, ea, eb, bm, ec, ed int32
	var ee, co, ef, az, eg, aA, eh, ei, cp, bn, cq, ej, ek, el, ah, aB int32
	var em, bo, en, eo, ep, eq, er, ai, es, et, eu, ev, ew, y, aj, K int32
	var cr, W, ex, ey, ez, eA, eB, eC, eD, ak, eE, al, eF, eG, bp, bq int32
	var eH, cs, eI, eJ, X, eK, ct, eL, L, am, eM, eN, eO, cu, eP, eQ int32
	var cv, eR, br, eS, eT, aC, eU, eV, eW, cw, cx, eX, an, aD, aE, eY int32
	var eZ, e0, aF, aG, aH, aI, e1, e2, e3, e4, e5, e6, ao, e7, e8, e9 int32
	var aJ, cy, fa, bs, fb, aK, bt, fc, bu, fd, fe, ff, fg, fh, bv, fi int32
	var fj, fk, aL, cz, cA, fl, fm, fn, fo, fp, fq, fr, aM, fs, ft, bw int32
	var N, aN, fu, cB, fv, fw, Y, fx, fy, aO, fz, fA, aP, aQ, fB, cC int32
	var fC, fD, ap, Z, fE, fF, aR, fG, fH, fI, bx, by, fJ, bz, bA, bB int32
	var bC, fK, fL, fM, fN, fO, fP, bD, fQ, fR, fS, cD, fT, cE, cF, cG int32
	var z, fU, cH, aS, aT, fV, cI, fW, aa, bE, cJ, fX, bF, aU, bG, P int32
	var x, c, Q, v, fY, aV, fZ, cK, cL, f0, aW, aX, f1, f2, f3, bH int32
	var f4, aY, aq, ab, f5, aZ, f6, f7, f8, f9, cM, a0, ga, cN, bI, R int32
	var gb, a1, gc, gd, ge, gf, cO, ar, gg, a2, gh, cP, cQ, gi, a3, gj int32
	var gk, gl, bJ, gm, a4, as, gn, bK, gp, gq, gr, cR, s, t, u, gs int32
	var S, gt, cS, gu, gv, bL, gw, gx, cT, gy, ac, w, gz, gA, gB, A int32
	var gC, gD, cU, cV, a5, bM, E, gE, a6, bN, bO, gF, gG, gH, cW, gI int32
	var cX, gJ, ad, gK, cY, B, d, F, gL, gM, cZ, bP, gN, gO, c0, bQ int32
	var gP, gQ, gR, c1, bR, bS, c2, ae, a7, c3, bT, bU, bV, gS, gT, gU int32
	var c4, T, G, H, I, gV, c5, gW, a8, gX, gY, gZ, at, g0, c6, g1 int32
	var g2, g3, c7, bW, g4, au, a9, ba, bb, bc, bd, be, bf, g5, c8, c9 int32
	var g6, g7, g8, g9, ha, bX, hb, hc, hd, bg, bY, bZ, he, hf, hg, hh int32
	var hi, hj, hk, b0, hl, da, hm, hn, b1, ho, db, hp, hq, dc, dd, hr int32
	var hs, ht, hu, hv, hw, b2, hx, hy, hz, hA, hB, b3, b4, b5, b6, bh int32
	var b7, b8, b9, hC, hD, hE, f, g, h, i, j, k, l, n, o, hF int32
	var hG, hH, hI, hJ, hK, J, hL, hM, hN int32
	var hO int64
	_ = eN
	O = 0
	de = m.G1
	if de == 2 {
		goto s
	}
	q = l0
	D = l1
	r = l2
	ca = O
	U = O
	cb = O
	cc = O
	V = O
	af = O
t:
	ds = m.G1
	if ds == 2 {
		goto u
	}
	e = O
v:
	dz = m.G1
	if dz == 0 {
		goto w
	}
	av = ca
	aw = cb
	p = cc
x:
	dF = m.G1
	cg = 0
	if base.B2i32(dF == cg)|base.B2i32(e == cg) != 0 {
		goto y
	}
	az = av
z:
	eg = m.G1
	if eg != 0 {
		goto A
	}
	aA = base.B2i32(az != 2)
B:
	eh = m.G1
	if eh == 0 {
		goto C
	}
	ah = az
	aB = aA
D:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	bs = aB
F:
	fb = m.G1
	if fb == 0 {
		cF = ah
		cG = bs
		z = 3
		goto G
	}
	aK = ah
	bt = bs
H:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	cE = af
J:
	cF = aK
	cG = bt
	z = cE
G:
	fU = m.G1
	if fU == 0 {
		goto K
	}
	aS = cF
	aT = cG
L:
	fV = m.G1
	if fV == 0 {
		goto M
	}
	P = D
	x = aS
	c = U
	Q = aT
	v = V
N:
	fY = m.G1
	if fY == 0 {
		goto O
	}
	aV = q
P:
	fZ = m.G1
	if fZ == 0 {
		goto Q
	}
	aW = aV
	aX = P
R:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bH = z
T:
	f4 = m.G1
	if f4 == 0 {
		s = aW
		t = aX
		u = bH
		goto c
	}
	aY = aW
	aq = aX
	ab = bH
f:
	f5 = m.G1
	if f5 != 0 {
		goto U
	}
	aZ = base.B2i32(c&1 == 0)
V:
	f6 = m.G1
	if aZ|f6 != 0 {
		goto W
	}
	a0 = c >> 1
X:
	ga = m.G1
	if ga == 0 {
		goto Y
	}
	cN = a0
	bI = aq
	R = ab
Z:
	gb = m.G1
	if gb != 0 {
		goto aa
	}
	a1 = base.B2i32(c&1 == 0)
ab:
	gc = m.G1
	if a1|gc != 0 {
		goto ac
	}
	ar = c >> 1
ad:
	gg = m.G1
	if gg != 0 {
		goto ae
	}
	a2 = base.B2i32(v == 0)
af:
	gh = m.G1
	if gh == 0 {
		goto ag
	}
	a3 = a2
ah:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	bJ = R
aj:
	gm = m.G1
	if gm == 0 {
		s = ar
		t = a3
		u = bJ
		goto c
	}
	a4 = a3
	as = bJ
g:
	gn = m.G1
	if gn != 0 {
		goto ak
	}
	bK = 1
al:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	cR = as
an:
	s = ar
	t = bK
	u = cR
c:
	gs = m.G1
	if gs != 0 {
		goto ao
	}
	S = p + 24
ap:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
ar:
	gv = m.G1
	if gv == 0 {
		goto as
	}
	ac = r
	w = v
at:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 9) != 0 {
		goto au
	}
	A = c
av:
	gC = m.G1
	if gC == 0 {
		goto aw
	}
	a5 = ac
	bM = x
	E = S
ax:
	gE = m.G1
	if gE == 0 {
		goto ay
	}
	bO = bM
az:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 10) != 0 {
		goto aA
	}
aB:
	gH = m.G1
	if gH == 0 {
		goto aC
	}
	cW = bO
aD:
	gI = m.G1
	if gI == 0 {
		goto aE
	}
	B = a5
	d = cW
	F = A
aF:
	gL = m.G1
	if gL == 0 {
		goto aG
	}
	bT = B
	bU = F
	bV = E
aH:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 11) != 0 {
		goto aI
	}
	c4 = s
aJ:
	T = c4
	G = bT
	H = bU
	I = bV
b:
	gV = m.G1
	if gV == 0 {
		goto aK
	}
	a8 = T
aL:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 12) != 0 {
		goto aM
	}
	at = d
aN:
	g0 = m.G1
	if t != 0 {
		goto aO
	}
	c6 = 1
aP:
	if c6 != 0 {
		goto aQ
	}
	bW = at
aR:
	g4 = m.G1
	if g4 == 0 {
		goto aS
	}
	au = a8
	a9 = t
	ba = G
	bb = bW
	bc = H
	bd = I
	be = w
	bf = u
j:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
aU:
	hB = m.G1
	if hB == 0 {
		goto aV
	}
	b3 = au
	b4 = a9
	b5 = ba
	b6 = bb
	bh = bc
	b7 = bd
	b8 = be
	b9 = bf
k:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(e == 15) != 0 {
		goto aW
	}
aX:
	hE = m.G1
	if hE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 36
	di = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(C)+20))
	do = *(*int32)(unsafe.Add(a, uint32(C)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(C)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(C)+32))
	dr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	q = dj
	D = dr
	r = dk
	ca = dl
	U = dm
	cb = dn
	cc = do
	V = dp
	af = dq
	goto t
a:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = o
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = n
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 36
	m.StepsLeft = b
	return 0
u:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	e = dy
	goto v
w:
	dA = m.G0
	cd = dA - 32
	m.G0 = cd
	dB = m.G0
	ce = 16
	bi = dB - ce
	m.G0 = bi
	m.StepsLeft = b - 1
	cf = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cf
	dC = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+8)))
	m.G0 = bi + ce
	dE = *(*int32)(unsafe.Add(a, _consts[8]))
	av = dD
	aw = dE
	p = cd
	goto x
y:
	ch = 0
	dG = m.G1
	if dG == 2 {
		goto aZ
	}
	ax = av
	ay = aw
	ci = ch
a0:
	dO = m.G1
	if dO == 2 {
		goto a1
	}
	cj = ch
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
	ag = ci
a4:
	dX = m.G1
	cl = 0
	if base.B2i32(dX == cl)|base.B2i32(cj == cl) != 0 {
		goto a5
	}
	bk = ax
a6:
	d0 = m.G1
	if d0 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ef = m.G1
	if ef == 1 {
		f = q
		g = D
		h = r
		i = av
		j = U
		k = aw
		l = V
		n = af
		o = 0
		goto a
	}
	az = co
	goto z
aZ:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 12
	dK = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bj)))
	dM = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	ax = dL
	ay = dM
	ci = dN
	goto a0
a8:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ax
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = ag
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	co = 0
	goto l
a1:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	cj = dU
	goto a2
a3:
	dW = m.G0
	ck = dW - 16
	m.G0 = ck
	ag = ck
	goto a4
a5:
	m.StepsLeft = b - 1
	dY = Fn5095(m, ax, 27870608)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto a8
	}
	bk = dY
	goto a6
a7:
	if ay == 3249 {
		goto a9
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bk+24)))
	cm = *(*int32)(unsafe.Add(a, uint32(d3+48)))
	if cm == 0 {
		bl = 2
		goto m
	}
	m.StepsLeft = b - 1
	d4 = Fn10002(m, cm, ay, ag+12)
	a = m.M
	b = m.StepsLeft
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if d4 != 0 {
		goto ba
	}
	cn = 2
bb:
	bl = cn
m:
	m.G0 = ag + 16
	co = bl
	goto l
a9:
	d1 = *(*int32)(unsafe.Add(a, uint32(bk+24)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+52)))
	bl = d2
	goto m
ba:
	cn = d5
	goto bb
A:
	aA = aw
	goto B
C:
	if aA != 0 {
		aK = az
		bt = aA
		goto H
	}
	ei = m.G0
	cp = 16
	bn = ei - cp
	m.G0 = bn
	m.StepsLeft = b - 1
	cq = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cq
	ej = *(*int32)(unsafe.Add(a, uint32(cq+28)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+8)))
	m.G0 = bn + cp
	el = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = ek
	aB = el
	goto D
E:
	bo = 0
	en = m.G1
	if en == 2 {
		goto bc
	}
	y = ah
	aj = aB
	K = 7
	cr = bo
	W = bo
bd:
	ex = m.G1
	if ex == 2 {
		goto be
	}
	ak = bo
bf:
	eE = m.G1
	if eE != 0 {
		goto bg
	}
	al = base.B2i32(y == 0)
bh:
	eF = m.G1
	if eF == 0 {
		goto bi
	}
	bq = al
bj:
	eH = m.G1
	cs = 0
	if base.B2i32(eH == cs)|base.B2i32(ak == cs) != 0 {
		goto bk
	}
	X = bq
bl:
	eK = m.G1
	if eK == 0 {
		goto bm
	}
	L = y
	am = W
bn:
	eM = m.G1
	if eM|am == 0 {
		goto bo
	}
	eO = m.G1
	if L != 0 {
		goto bp
	}
	cu = 1
bq:
	if cu != 0 {
		goto br
	}
	aC = L
bs:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(ak == 2) != 0 {
		goto bt
	}
	cw = aC
bu:
	cx = cw
bv:
	eX = m.G1
	if eX == 0 {
		goto bw
	}
	an = cx
	aD = X
	aE = am
h:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(ak == 3) != 0 {
		goto bx
	}
by:
	e0 = m.G1
	if e0 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cy = 1
	fa = m.G1
	if fa == cy {
		f = q
		g = D
		h = r
		i = ah
		j = U
		k = aB
		l = V
		n = af
		o = cy
		goto a
	}
	bs = aJ
	goto F
bc:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 20
	er = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(ai)))
	et = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = es
	aj = ew
	K = et
	cr = eu
	W = ev
	goto bd
e:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aI
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aF
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = aH
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	aJ = 0
	goto d
be:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ak = eD
	goto bf
bg:
	al = cr
	goto bh
bi:
	if al != 0 {
		an = y
		aD = al
		aE = W
		goto h
	}
	if y&3 != 0 {
		an = y
		aD = al
		aE = W
		goto h
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bp = eG & 8
	if bp != 0 {
		an = y
		aD = bp
		aE = W
		goto h
	}
	bq = bp
	goto bj
bk:
	m.StepsLeft = b - 1
	eI = Fn5095(m, y, 27870608)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		aF = y
		aG = bq
		aH = W
		aI = 0
		goto e
	}
	X = eI
	goto bl
bm:
	ct = *(*int32)(unsafe.Add(a, uint32(X+24)))
	if aj != 3249 {
		eL = *(*int32)(unsafe.Add(a, uint32(ct+48)))
		L = eL
		am = base.B2i32(K != 2)
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ct+52))) = K
	aJ = K
	goto d
bo:
	if L == 0 {
		cx = L
		goto bv
	}
	m.StepsLeft = b - 1
	eN = Fn10005(m, L, aj)
	a = m.M
	b = m.StepsLeft
	aJ = K
	goto d
bp:
	cu = eO
	goto bq
br:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ak == 1) != 0 {
		goto bA
	}
	br = L
bB:
	eS = m.G1
	if eS == 0 {
		goto bC
	}
bD:
	aC = br
	goto bs
bA:
	m.StepsLeft = b - 1
	eQ = Fn9997(m, 0)
	a = m.M
	b = m.StepsLeft
	cv = 1
	eR = m.G1
	if eR == cv {
		aF = L
		aG = X
		aH = am
		aI = cv
		goto e
	}
	br = eQ
	goto bB
bC:
	eT = *(*int32)(unsafe.Add(a, uint32(X+24)))
	*(*int32)(unsafe.Add(a, uint32(eT+48))) = br
	goto bD
bt:
	m.StepsLeft = b - 1
	eV = Fn10003(m, aC, aj, K)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		aF = aC
		aG = X
		aH = am
		aI = 2
		goto e
	}
	cw = eV
	goto bu
bw:
	aJ = K
	goto d
bx:
	m.StepsLeft = b - 1
	Fn5193(m, an, 25196362, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		aF = an
		aG = aD
		aH = aE
		aI = 3
		goto e
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bu = 0
	fd = m.G1
	if fd == 2 {
		goto bE
	}
	aL = aK
	cz = bu
	cA = bu
bF:
	fl = m.G1
	if fl == 2 {
		goto bG
	}
	aM = bu
bH:
	fs = m.G1
	if fs == 0 {
		goto bI
	}
	N = cz
	aN = cA
bJ:
	fu = m.G1
	cB = 0
	if base.B2i32(fu == cB)|base.B2i32(aM == cB) != 0 {
		goto bK
	}
	Y = aL
bL:
	fx = m.G1
	if fx == 0 {
		goto bM
	}
	aO = aN
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	aP = Y
	aQ = N
bP:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(aM == 1) != 0 {
		goto bQ
	}
bR:
	fD = m.G1
	if fD == 0 {
		goto bS
	}
	ap = aP
	Z = aQ
bT:
	fE = m.G1
	if fE == 0 {
		goto bU
	}
	aR = ap
bV:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(aM == 2) != 0 {
		goto bW
	}
bX:
	fI = m.G1
	if fI == 0 {
		goto bY
	}
	bx = aR
	by = Z
n:
	fJ = m.G1
	if fJ == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fT = m.G1
	if fT == 1 {
		f = q
		g = D
		h = r
		i = aK
		j = U
		k = bt
		l = V
		n = af
		o = 2
		goto a
	}
	cE = cD
	goto J
bE:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(bv)))
	fj = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aL = fi
	cz = fk
	cA = fj
	goto bF
i:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bC
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bz
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bB
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	cD = 0
	goto o
bG:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	aM = fr
	goto bH
bI:
	ft = m.G0
	bw = ft - 32
	m.G0 = bw
	N = bw
	aN = bw + 28
	goto bJ
bK:
	m.StepsLeft = b - 1
	fv = Fn7447(m, aL, aN)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		bz = aL
		bA = N
		bB = aN
		bC = 0
		goto i
	}
	Y = fv
	goto bL
bM:
	fy = *(*int32)(unsafe.Add(a, uint32(N)+28))
	aO = base.B2i32(fy == 0)
	goto bN
bO:
	if aO != 0 {
		ap = Y
		Z = N
		goto bT
	}
	if 4294934527 < uint32(Y) {
		bx = Y
		by = N
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = Y
	fA = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = fA
	aQ = N + 16
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5050(m, aP, 25367583, aQ)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fC = m.G1
	if fC == cC {
		bz = aP
		bA = aQ
		bB = aO
		bC = cC
		goto i
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	if uint32(ap) < 65536 {
		bx = ap
		by = Z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap
	fF = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = fF
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn5050(m, aR, 25367636, Z)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		bz = aR
		bA = Z
		bB = aO
		bC = 2
		goto i
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	m.G0 = by + 32
	cD = bx & 65535
	goto o
K:
	cH = 0
	aS = cH
	aT = base.B2i32(q < cH)
	goto L
M:
	if aT != 0 {
		au = q
		a9 = D
		ba = r
		bb = aS
		bc = U
		bd = aT
		be = V
		bf = z
		goto j
	}
	cI = 2
	if q != 0 {
		goto b0
	}
	aa = aS
	bE = cI
b1:
	if uint32(q) <= uint32(aa) {
		goto b2
	}
	cJ = aa << 2
	fX = *(*int32)(unsafe.Add(a, uint32(cJ+D)))
	bF = cJ
	aU = aa + 1
	bG = fX
b3:
	if q != aU {
		au = q
		a9 = D
		ba = r
		bb = bF
		bc = bE
		bd = aU
		be = bG
		bf = z
		goto j
	}
	P = 0
	x = bF
	c = bE
	Q = aU
	v = bG
	goto N
b0:
	fW = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = 1
	bE = fW
	goto b1
b2:
	bF = aa
	aU = aa
	bG = cI
	goto b3
O:
	switch q - 1 {
	case 0:
	case 1:
		cN = q
		bI = P
		R = z
		goto Z
	default:
		s = q
		t = P
		u = z
		goto c
	}
	aV = base.B2i32(c == 0)
	goto P
Q:
	if aV != 0 {
		aY = aV
		aq = P
		ab = z
		goto f
	}
	cK = c & 3
	if cK != 0 {
		aY = cK
		aq = P
		ab = z
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	f0 = base.B2i32(cL&31 != 8)
	if cL&31 != 8 {
		aY = f0
		aq = P
		ab = z
		goto f
	}
	aW = 0
	aX = 1
	goto R
S:
	m.StepsLeft = b - 1
	f2 = Fn736(m, c)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		f = aW
		g = aX
		h = r
		i = x
		j = c
		k = Q
		l = v
		n = z
		o = 3
		goto a
	}
	bH = f2
	goto T
U:
	aZ = aY
	goto V
W:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 4) != 0 {
		goto b4
	}
	cM = aZ
b5:
	a0 = cM
	goto X
b4:
	m.StepsLeft = b - 1
	f8 = Fn7421(m, c)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		f = aZ
		g = aq
		h = r
		i = x
		j = c
		k = Q
		l = v
		n = ab
		o = 4
		goto a
	}
	cM = f8
	goto b5
Y:
	s = a0
	t = base.B2i32(0 < a0)
	u = ab
	goto c
aa:
	a1 = cN
	goto ab
ac:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(e == 5) != 0 {
		goto b6
	}
	cO = a1
b7:
	ar = cO
	goto ad
b6:
	m.StepsLeft = b - 1
	ge = Fn7421(m, c)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		f = a1
		g = bI
		h = r
		i = x
		j = c
		k = Q
		l = v
		n = R
		o = 5
		goto a
	}
	cO = ge
	goto b7
ae:
	a2 = bI
	goto af
ag:
	if a2 != 0 {
		a4 = a2
		as = R
		goto g
	}
	cP = v & 3
	if cP != 0 {
		a4 = cP
		as = R
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	gi = base.B2i32(cQ&31 != 8)
	if cQ&31 != 8 {
		a4 = gi
		as = R
		goto g
	}
	a3 = 1
	goto ah
ai:
	m.StepsLeft = b - 1
	gk = Fn736(m, v)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = ar
		g = a3
		h = r
		i = x
		j = c
		k = Q
		l = v
		n = R
		o = 6
		goto a
	}
	bJ = gk
	goto aj
ak:
	bK = a4
	goto al
am:
	m.StepsLeft = b - 1
	gq = Fn727(m, v)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		f = ar
		g = bK
		h = r
		i = x
		j = c
		k = Q
		l = v
		n = as
		o = 7
		goto a
	}
	cR = gq
	goto an
ao:
	S = Q
	goto ap
aq:
	cS = 1
	m.StepsLeft = b - 1
	Fn635(m, S, r, 0, cS)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cS {
		f = s
		g = t
		h = r
		i = x
		j = c
		k = S
		l = v
		n = u
		o = 8
		goto a
	}
	goto ar
as:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bL
	gw = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	cT = 9
	gy = base.I32_div_u_s(gx*cT+17, cT)
	ac = gy
	w = bL
	goto at
au:
	m.StepsLeft = b - 1
	gA = Fn636(m, ac)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		f = s
		g = t
		h = ac
		i = x
		j = c
		k = S
		l = w
		n = u
		o = 9
		goto a
	}
	A = gA
	goto av
aw:
	if A&3 != 0 {
		b3 = s
		b4 = t
		b5 = ac
		b6 = x
		bh = A
		b7 = S
		b8 = w
		b9 = u
		goto k
	}
	gD = *(*int32)(unsafe.Add(a, uint32(A)))
	if gD&31 != 12 {
		b3 = s
		b4 = t
		b5 = ac
		b6 = x
		bh = A
		b7 = S
		b8 = w
		b9 = u
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cV = cU & -2
	a5 = cU
	bM = cV
	E = cV
	goto ax
ay:
	a6 = bM
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 25612608 {
		cW = a6
		goto aD
	}
	bN = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	if bN != 0 {
		a6 = bN
		goto b8
	}
	bO = bN
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5090(m, E, 25612608)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		f = s
		g = t
		h = a5
		i = bO
		j = A
		k = E
		l = w
		n = u
		o = 10
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	cX = A + 20
	if a5&1 == 0 {
		goto b9
	}
	ad = cX
ca:
	gK = 1
	*(*uint16)(unsafe.Add(a, uint32(ad)+12)) = uint16(gK)
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = A
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	B = base.I32_extend16_s(cY)
	d = ad
	F = cY
	goto aF
b9:
	gJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	ad = gJ
	goto ca
aG:
	switch F {
	case 0:
		goto cb
	case 1:
		goto p
	case 2:
		goto cc
	case 3:
		goto q
	default:
	}
	switch F - 65533 {
	case 0:
		goto q
	default:
	case 2:
		goto p
	}
cc:
	gR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gR
	if 0 < B {
		goto cd
	}
	c1 = -2
ce:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(c1)
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c2 = base.B2i32(uint32(bS) < uint32(bR))
	if uint32(bS) < uint32(bR) {
		goto cf
	}
	ae = bR
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	a7 = ae << 2
	if a7 != 0 {
		goto ch
	}
ci:
	if uint32(ae*9) < 2 {
		T = s
		G = a7
		H = ae
		I = c2
		goto b
	}
	bT = a7
	bU = ae
	bV = c2
	goto aH
p:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	c0 = 0
	bQ = base.B2i32(B <= c0)
	if bQ == c0 {
		goto cj
	}
	gQ = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(gQ)
	T = bQ
	G = B
	H = F
	I = E
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	cZ = 0
	bP = base.B2i32(B <= cZ)
	if bP == cZ {
		goto ck
	}
	gO = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(gO)
	T = bP
	G = B
	H = F
	I = E
	goto b
cb:
	gM = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(gM)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	T = s
	G = B
	H = F
	I = E
	goto b
ck:
	gN = 3
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(gN)
	T = bP
	G = B
	H = F
	I = E
	goto b
cj:
	gP = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(gP)
	T = bQ
	G = B
	H = F
	I = E
	goto b
cd:
	c1 = 2
	goto ce
cf:
	ae = bS
	goto cg
ch:
	c3 = 16
	base.MemoryCopy(m, d+c3, w+c3, a7)
	goto ci
aI:
	m.StepsLeft = b - 1
	gT = Fn734(m, d, u, s)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		f = s
		g = t
		h = bT
		i = d
		j = bU
		k = bV
		l = w
		n = u
		o = 11
		goto a
	}
	c4 = gT
	goto aJ
aK:
	c5 = p + 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c5
	gW = *(*int32)(unsafe.Add(a, uint32(c5)))
	hO = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p))) = hO
	a8 = gW
	goto aL
aM:
	m.StepsLeft = b - 1
	gY = Fn726(m, p)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		f = a8
		g = t
		h = G
		i = d
		j = H
		k = I
		l = w
		n = u
		o = 12
		goto a
	}
	at = gY
	goto aN
aO:
	c6 = g0
	goto aP
aQ:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 13) != 0 {
		goto cl
	}
	c7 = at
cm:
	bW = c7
	goto aR
cl:
	m.StepsLeft = b - 1
	g2 = Fn680(m, at)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		f = a8
		g = t
		h = G
		i = at
		j = H
		k = I
		l = w
		n = u
		o = 13
		goto a
	}
	c7 = g2
	goto cm
aS:
	m.G0 = p + 32
	m.StepsLeft = b
	return bW
aT:
	c8 = 0
	c9 = 2
	g6 = m.G1
	if g6 == c9 {
		goto cn
	}
	bg = au
	bY = c8
	bZ = c9
co:
	he = m.G1
	if he == 2 {
		goto cp
	}
	b0 = c8
cq:
	hl = m.G1
	da = 0
	if base.B2i32(hl == da)|base.B2i32(b0 == da) != 0 {
		goto cr
	}
	b1 = bg
cs:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(b0 == 1) != 0 {
		goto ct
	}
cu:
	hq = m.G1
	if hq == 0 {
		goto cv
	}
cw:
	hA = m.G1
	if hA == 1 {
		f = au
		g = a9
		h = ba
		i = bb
		j = bc
		k = bd
		l = be
		n = bf
		o = 14
		goto a
	}
	goto aU
cn:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 12
	ha = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(bX)))
	hc = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	bg = hb
	bY = hc
	bZ = hd
	goto co
r:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = dd
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = dc
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = bZ
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 12
	goto cw
cp:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	b0 = hk
	goto cq
cr:
	m.StepsLeft = b - 1
	hm = Fn10814(m, bg, bY, bZ)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		dc = bg
		dd = 0
		goto r
	}
	b1 = hm
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5224(m, b1)
	a = m.M
	b = m.StepsLeft
	db = 1
	hp = m.G1
	if hp == db {
		dc = b1
		dd = db
		goto r
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = b - 1
	Fn5091(m, bh, 25241863)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		f = b3
		g = b4
		h = b5
		i = b6
		j = bh
		k = b7
		l = b8
		n = b9
		o = 15
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn697(m *base.Module, l0 int32) int32 {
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
	Fn635(m, D, ag, a0, a1)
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
	cb = Fn636(m, ai)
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
	a6 = base.B2i32(Y == 25612608)
	if Y == 25612608 {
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
	Fn5090(m, K, 25612608)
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
	cN = Fn641(m, b, G)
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
	cV = Fn726(m, n)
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
	Fn5091(m, as, 25241863)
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
func Fn1078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cn = Fn1439(m, b)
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
	cw = Fn12704(m, ag)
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
	cv = Fn12710(m, ae, ag)
	a = m.M
	c = m.StepsLeft
	B = cv
	goto aE
s:
	be = cE
	goto t
v:
	m.StepsLeft = c - 1
	cG = Fn1439(m, b)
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
	cO = Fn1439(m, b)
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
	cX = Fn1439(m, b)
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
	c5 = Fn12704(m, aC)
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
	c4 = Fn12710(m, aA, aC)
	a = m.M
	c = m.StepsLeft
	E = c4
	goto aM
V:
	bx = 0
	m.StepsLeft = c - 1
	dd = Fn1074(m, b, d, bx, bx)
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
	aI = Fn12704(m, 1)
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
	do = Fn12704(m, aO)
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
	dn = Fn12710(m, aM, aO)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto aS
ag:
	bM = 0
	m.StepsLeft = c - 1
	dv = Fn1074(m, b, d, bM, bM)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25250595
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25367263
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
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aL, aM, aN, aO, aP, D, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var h, I, d, e, j, o, k, P, Z, aZ, a0, a1, a2, a3, a4, a5 int32
	var p, a6, a7, G, a8, ak, al, a9, ba, B, bb, Q, bc, bd, K, be int32
	var aa, bf, bg, bh, bi, R, bj, bk, bl, f, bm, am, bn, bo, g, an int32
	var E, bp, bq, L, br, bs, N, bt, bu, bv, bw, S, bx, by, bz, c int32
	var bA, ao, ap, aq, bB, ar, as, at, bC, bD, bE, q, T, bF, bG, J int32
	var bH, au, bI, bJ, C, bK, ab, bL, bM, O, bN, ac, bO, U, bP, bQ int32
	var bR, i, bS, ad, av, bT, aw, bU, bV, V, ae, af, bW, bX, bY, l int32
	var bZ, ag, ax, b0, b1, ay, az, aA, H, n, aB, ah, ai, aC, b2, b3 int32
	var aD, b4, b5, W, aj, b6, aE, b7, b8, b9, ca, X, cb, cc, cd, r int32
	var ce, aF, cf, cg, s, t, u, v, w, x, y, z, A, ch, ci, cj int32
	var ck, cl, cm, F, cn, co, cp int32
	var aG, cq, cr, cs, ct, cu, cv, cw, cx, aH, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, aI, cI, cJ, aJ, cK, cL, cM, cN, aK, cO, cP int64
	Y = 0
	aL = m.G1
	if aL == 2 {
		goto b
	}
	h = l0
	I = l1
	d = l2
	e = l3
	j = l4
	o = l5
	k = l6
	P = Y
	Z = Y
c:
	aZ = m.G1
	if aZ == 2 {
		goto d
	}
	p = Y
e:
	a6 = m.G1
	if a6 == 0 {
		goto f
	}
	G = Z
g:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(p == ak) != 0 {
		goto h
	}
	B = P
i:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(p == 1) != 0 {
		goto j
	}
	K = I
k:
	be = m.G1
	if be == 0 {
		goto l
	}
m:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 2) != 0 {
		goto n
	}
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	R = K
q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(p == 3) != 0 {
		goto r
	}
	f = R
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	g = f
	an = B
	E = G
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	L = an
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	N = L
y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(p == 4) != 0 {
		goto z
	}
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	S = h
C:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 5) != 0 {
		goto D
	}
	c = S
E:
	bA = m.G1
	if bA == 0 {
		goto F
	}
	q = c
	T = N
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
	J = o
I:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(p == 6) != 0 {
		goto J
	}
	C = k
K:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 7) != 0 {
		goto L
	}
	O = T
M:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	U = j
O:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(p == 8) != 0 {
		goto P
	}
	i = O
Q:
	bS = m.G1
	if bS == 0 {
		goto R
	}
	V = g
	ae = U
	af = J
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(p == 9) != 0 {
		goto T
	}
	l = V
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	az = ae
	aA = af
W:
	H = q
	n = l
	aB = az
	ah = aA
	ai = C
	aC = i
X:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
	W = aB
	aj = aC
Z:
	b6 = m.G1
	if W != 0 {
		goto aa
	}
	aE = 1
ab:
	if aE != 0 {
		goto ac
	}
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	X = d
af:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(p == 11) != 0 {
		goto ag
	}
	r = X
ah:
	ce = m.G1
	if ce == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 36
	aP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	aR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = aQ
	I = aY
	d = aR
	e = aS
	j = aT
	o = aU
	k = aV
	P = aW
	Z = aX
	goto c
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = A
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = z
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 36
	m.StepsLeft = b
	return 0
d:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	p = a5
	goto e
f:
	if I != 0 {
		g = I
		an = P
		E = Z
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+156))
	G = a7
	goto g
h:
	al = 1
	m.StepsLeft = b - 1
	a9 = Fn5628(m, al, 16)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == al {
		s = h
		t = I
		u = d
		v = j
		w = o
		x = k
		y = P
		z = G
		A = 0
		goto a
	}
	B = a9
	goto i
j:
	Q = 1
	m.StepsLeft = b - 1
	bc = Fn5628(m, Q, Q)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == Q {
		s = h
		t = I
		u = d
		v = j
		w = o
		x = k
		y = B
		z = G
		A = Q
		goto a
	}
	K = bc
	goto k
l:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = K
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	goto m
n:
	m.StepsLeft = b - 1
	Fn1325(m, h, B, d)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		s = h
		t = K
		u = d
		v = j
		w = o
		x = k
		y = B
		z = G
		A = 2
		goto a
	}
	goto o
p:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+204))
	R = bi
	goto q
r:
	m.StepsLeft = b - 1
	bk = Fn7380(m, R, 68, 80, 4)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		s = h
		t = R
		u = d
		v = j
		w = o
		x = k
		y = B
		z = G
		A = 3
		goto a
	}
	f = bk
	goto s
t:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = aG
	*(*int64)(unsafe.Add(a, uint32(f+12))) = aG
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 17408
	cq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d & 255
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	am = *(*int32)(unsafe.Add(a, uint32(h)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = am + 1
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bn&32767 | bo<<15
	cs = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = cx
	m.StepsLeft = b
	return f
v:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	L = int32(uint32(bq)>>8)&127 - 63
	goto w
x:
	switch L {
	case 0:
	case 1:
		H = h
		n = g
		aB = j
		ah = o
		ai = k
		aC = L
		goto X
	default:
		q = h
		T = L
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+24))
	N = bs
	goto y
z:
	m.StepsLeft = b - 1
	Fn1325(m, h, N, d)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		s = h
		t = g
		u = d
		v = j
		w = o
		x = k
		y = N
		z = E
		A = 4
		goto a
	}
	goto A
B:
	bw = *(*int32)(unsafe.Add(a, uint32(h)+204))
	S = bw
	goto C
D:
	m.StepsLeft = b - 1
	by = Fn7380(m, S, 68, 80, 4)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		s = S
		t = g
		u = d
		v = j
		w = o
		x = k
		y = N
		z = E
		A = 5
		goto a
	}
	c = by
	goto E
F:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aH
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aH
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 17408
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap&128 != 0 {
		goto aj
	}
	ar = ao
	as = ap
ak:
	at = ar & 32767
	*(*int32)(unsafe.Add(a, uint32(c))) = at | as&-32768
	cy = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bD
	cA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cB
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at | bE<<15
	cC = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cH
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	m.StepsLeft = b
	return c
aj:
	aq = ao | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = aq
	as = bB
	goto ak
H:
	bG = *(*int32)(unsafe.Add(a, uint32(q)+156))
	J = bG
	goto I
J:
	au = 1
	m.StepsLeft = b - 1
	bI = Fn5628(m, au, 16)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == au {
		s = q
		t = g
		u = d
		v = j
		w = J
		x = k
		y = T
		z = E
		A = 6
		goto a
	}
	C = bI
	goto K
L:
	ab = 1
	m.StepsLeft = b - 1
	bL = Fn5628(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ab {
		s = q
		t = g
		u = d
		v = j
		w = J
		x = C
		y = T
		z = E
		A = 7
		goto a
	}
	O = bL
	goto M
N:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = O
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	bO = *(*int32)(unsafe.Add(a, uint32(q)+204))
	U = bO
	goto O
P:
	m.StepsLeft = b - 1
	bQ = Fn7380(m, U, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		s = q
		t = g
		u = d
		v = U
		w = J
		x = C
		y = O
		z = E
		A = 8
		goto a
	}
	i = bQ
	goto Q
R:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = aI
	*(*int64)(unsafe.Add(a, uint32(i+12))) = aI
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 11008
	cI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = cJ
	ad = *(*int32)(unsafe.Add(a, uint32(q)+208))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = ad + av
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ad
	aw = bT << 15
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aw | bU&32767
	bV = *(*int32)(unsafe.Add(a, uint32(q)+204))
	V = bV
	ae = aw
	af = ad
	goto S
T:
	m.StepsLeft = b - 1
	bX = Fn7380(m, V, 64, 36, 4)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		s = q
		t = V
		u = d
		v = ae
		w = af
		x = C
		y = i
		z = E
		A = 9
		goto a
	}
	l = bX
	goto U
V:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(l+4))) = aJ
	*(*int64)(unsafe.Add(a, uint32(l+12))) = aJ
	*(*int32)(unsafe.Add(a, uint32(l+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = 16384
	cK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = cL
	ag = *(*int32)(unsafe.Add(a, uint32(q)+208))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = ag + ax
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ag
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = b0&32767 | b1<<15
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ax
	az = ay
	aA = ag
	goto W
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b3&-32513 | 17664
	cM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = cN
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = d & 255
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b4&32767 | aD<<15
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	W = base.B2i32(b5 == 0)
	aj = aD
	goto Z
aa:
	aE = b6
	goto ab
ac:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(p == 10) != 0 {
		goto al
	}
am:
	goto ad
al:
	m.StepsLeft = b - 1
	Fn1326(m, H, n, d)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		s = H
		t = n
		u = d
		v = W
		w = ah
		x = ai
		y = aj
		z = E
		A = 10
		goto a
	}
	goto am
ae:
	if d&65536 != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(H)+204))
		X = ca
		goto af
	}
	m.StepsLeft = b
	return n
ag:
	m.StepsLeft = b - 1
	cc = Fn7380(m, X, 70, 28, 4)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		s = H
		t = n
		u = X
		v = W
		w = ah
		x = ai
		y = aj
		z = E
		A = 11
		goto a
	}
	r = cc
	goto ah
ai:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(r+4))) = aK
	*(*int64)(unsafe.Add(a, uint32(r+12))) = aK
	*(*int32)(unsafe.Add(a, uint32(r+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(r))) = 17920
	cO = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n
	aF = *(*int32)(unsafe.Add(a, uint32(H)+208))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(H)+208)) = aF + 1
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cf&32767 | cg<<15
	m.StepsLeft = b
	return r
}
func Fn1356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, dJ, dK, dL, dM, dN, q, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, n, j, s, c, h, T, w, ck, P, cl, x, cm int32
	var cn, d1, d2, d3, d4, d5, d6, d7, v, d8, d9, co, cp, ea, eb, cq int32
	var ae, e, k, U, ec, ed, ee, cr, ef, aB, bi, eg, cs, ct, bj, cu int32
	var eh, cv, cw, cx, o, cy, L, aC, ei, ej, aD, ek, af, el, cz, em int32
	var en, ag, eo, cA, bk, ep, aE, cB, bl, bm, bn, bo, eq, aF, cC, cD int32
	var bp, bq, er, br, cE, aG, cF, es, aH, et, V, bs, eu, ev, cG, ew int32
	var ah, ex, aI, bt, ai, Q, ey, ez, bu, eA, eB, aJ, bv, cH, eC, bw int32
	var cI, bx, cJ, eD, cK, cL, cM, l, cN, N, aK, eE, eF, aL, eG, aj int32
	var eH, eI, eJ, ak, eK, cO, by, eL, aM, cP, bz, bA, bB, bC, eM, W int32
	var cQ, cR, bD, bE, eN, aN, eO, aO, cS, eP, aP, eQ, X, bF, eR, eS int32
	var eT, al, eU, aQ, aR, aS, aT, eV, cT, t, y, z, u, eW, bG, cU int32
	var cV, cW, bH, bI, eX, eY, eZ, cX, d, p, f, g, i, e0, cY, cZ int32
	var Y, R, e1, c0, c1, c2, c3, c4, aU, aV, aW, Z, aa, e2, c5, e3 int32
	var aX, e4, e5, e6, e7, e8, am, e9, fa, fb, fc, fd, aY, aZ, an, c6 int32
	var bJ, fe, ff, fg, fh, fi, fj, fk, a0, fl, fm, bK, ao, fn, c7, fo int32
	var fp, a1, fq, fr, fs, ap, a2, ft, c8, fu, fv, c9, fw, bL, fx, bM int32
	var fy, fz, da, fA, fB, fC, bN, bO, bP, bQ, fD, fE, fF, fG, fH, fI int32
	var aq, fJ, fK, fL, fM, fN, fO, db, a3, fP, dc, ab, A, fQ, dd, fR int32
	var a4, fS, fT, fU, fV, fW, ar, fX, fY, fZ, f0, f1, a5, a6, as, de int32
	var bR, f2, f3, f4, f5, f6, f7, f8, a7, f9, ga, bS, at, gb, df, gc int32
	var gd, a8, ge, gf, gg, au, a9, gh, dg, gi, gj, dh, gk, bT, gl, bU int32
	var gm, gn, di, gp, gq, gr, bV, bW, bX, bY, gs, gt, gu, gv, gw, gx int32
	var av, gy, gz, gA, gB, gC, gD, gE, dj, ba, ac, S, gF, gG, gH, gI int32
	var gJ, gK, bZ, gL, gM, gN, bb, b0, b1, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, dk, dl, gW, gX, dm, gY, gZ, g0, g1, g2, g3, g4, b2, g5, g6 int32
	var g7, dn, g8, ad, g9, do, dp, bc, dq, dr, ds, dt, ha, du, hb, dv int32
	var dw, dx, b3, b4, b5, b6, b7, hc, b8, b9, dy, dz, dA, dB, ca, hd int32
	var dC, he, dD, hf, cb, hg, hh, hi, hj, hk, aw, hl, hm, hn, ho, hp int32
	var bd, be, ax, dE, cc, hq, hr, hs, ht, hu, hv, hw, bf, hx, hy, cd int32
	var ay, hz, dF, hA, hB, bg, hC, hD, hE, az, bh, hF, dG, hG, hH, dH int32
	var hI, ce, hJ, cf, hK, hL, dI, hM, hN, hO, cg, ch, ci, cj, hP, hQ int32
	var hR, hS, hT, hU, aA, hV, hW, hX, hY, hZ, B, C, D, E, F, G int32
	var H, I, J, K, h0, h1, h2, h3, h4, h5, r, h6, h7, h8 int32
	_, _, _ = fA, gp, hM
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
	aC = cx
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = m.G1
	if ei == 0 {
		goto z
	}
	aD = cy
A:
	ek = m.G1
	if ek == 0 {
		goto B
	}
	af = aD
C:
	el = m.G1
	cz = 0
	if base.B2i32(el == cz)|base.B2i32(v == cz) != 0 {
		goto D
	}
	ag = aC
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
	aF = bm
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
	aI = aF
	bt = V
	ai = ah
	Q = o
Q:
	ey = m.G1
	if ey == 0 {
		goto R
	}
	bu = aI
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
	aK = cM
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	if eE == 0 {
		goto W
	}
	aL = cN
X:
	eG = m.G1
	if eG == 0 {
		goto Y
	}
	aj = aL
Z:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(v == 2) != 0 {
		goto aa
	}
	ak = aK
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
	aQ = W
	aR = X
	aS = al
	aT = l
d:
	eV = m.G1
	if eV != 0 {
		goto an
	}
	cT = 2
ao:
	t = cT
	y = aR
	z = aS
	u = aT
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
	aW = h
	Z = g
	aa = k
aw:
	e2 = m.G1
	if aW != 0 {
		goto ax
	}
	c5 = 1
ay:
	if c5 != 0 {
		goto az
	}
aA:
	fO = m.G1
	if fO == 0 {
		goto aB
	}
	a3 = aW
aC:
	fP = m.G1
	if fP == 0 {
		goto aD
	}
	ab = a3
	A = d
aE:
	fQ = m.G1
	if ab != 0 {
		goto aF
	}
	dd = 1
aG:
	if dd != 0 {
		goto aH
	}
aI:
	gD = m.G1
	if gD == 0 {
		goto aJ
	}
	ba = n
	ac = R
	S = f
aK:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(v == 7) != 0 {
		goto aL
	}
	ad = ab
aM:
	g9 = m.G1
	if g9 == 0 {
		goto aN
	}
	dv = ba
	dw = ad
	dx = A
aO:
	b3 = dv
	b4 = dw
	b5 = dx
	b6 = ac
	b7 = S
j:
	hc = m.G1
	if hc == 0 {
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
	hd = m.G1
	if hd == 0 {
		goto aR
	}
	dD = dy
aS:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(v == 8) != 0 {
		goto aT
	}
e:
	hZ = m.G1
	if hZ == 0 {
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
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = K
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(h5)))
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
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 52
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
		aI = T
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
	ee = *(*int32)(unsafe.Add(a, _consts[9]))
	if ee == h {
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
	aB = s
	bi = c
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	if eg < 0 {
		goto a0
	}
	cs = 1
	ct = aB + cs
	bj = bi - cs
	if bj != 0 {
		aB = ct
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
	p = aB
	f = bi
	g = e
	i = x
	goto a
z:
	ej = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aD = base.B2i32(0 <= ej)
	goto A
B:
	if aD != 0 {
		cA = aD
		bk = aC
		goto G
	}
	af = 3
	goto C
D:
	m.StepsLeft = b - 1
	em = Fn4619(m, L, o, h)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		B = n
		C = h
		D = af
		E = w
		F = L
		G = aC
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
	aF = af
	cC = L
	cD = ag
	goto J
H:
	aE = 1
	cB = L + aE
	bl = bk - aE
	if bl != 0 {
		cy = aE
		L = cB
		aC = bl
		goto y
	}
	bm = aE
	bn = cB
	bo = bl
	goto I
L:
	br = bp + bq
	cE = base.B2i32(uint32(br) < uint32(o))
	if cE == 0 {
		goto a1
	}
	aG = br
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	es = base.B2i32(cF < 0)
	if cF < 0 {
		goto a3
	}
	aH = aG + 1
	et = base.B2i32(o != aH)
	if o != aH {
		aG = aH
		goto a2
	}
	d = 2
	p = aH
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
	V = aG
	bs = es
	goto M
N:
	m.StepsLeft = b - 1
	ev = Fn4619(m, V, o, h)
	a = m.M
	b = m.StepsLeft
	cG = 1
	ew = m.G1
	if ew == cG {
		B = n
		C = h
		D = aF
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
		d = aF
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
	if aI != 0 {
		t = aI
		y = bt
		z = ai
		u = Q
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, _consts[9]))
	bu = base.B2i32(ez != h)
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
	aJ = s
	bv = c
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	eC = base.B2i32(cH < 0)
	if cH < 0 {
		aQ = eC
		aR = aJ
		aS = bv
		aT = Q
		goto d
	}
	bw = 1
	cI = aJ + bw
	bx = bv - bw
	if bx != 0 {
		aJ = cI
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
	aL = base.B2i32(0 <= eF)
	goto X
Y:
	if aL != 0 {
		cO = aL
		by = aK
		goto ad
	}
	aj = 3
	goto Z
aa:
	m.StepsLeft = b - 1
	eI = Fn4619(m, N, l, h)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		B = n
		C = h
		D = aj
		E = w
		F = N
		G = aK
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
	aM = 1
	cP = N + aM
	bz = by - aM
	if bz != 0 {
		cN = aM
		N = cP
		aK = bz
		goto V
	}
	bA = aM
	bB = cP
	bC = bz
	goto af
ai:
	aN = bD + bE
	eO = base.B2i32(uint32(l) <= uint32(aN))
	if uint32(l) <= uint32(aN) {
		aQ = W
		aR = aN
		aS = eO
		aT = l
		goto d
	}
	aO = aN
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	eP = base.B2i32(cS < 0)
	if cS < 0 {
		goto a7
	}
	aP = aO + 1
	eQ = base.B2i32(l != aP)
	if l != aP {
		aO = aP
		goto a6
	}
	aQ = W
	aR = aP
	aS = eQ
	aT = l
	goto d
a7:
	X = aO
	bF = eP
	goto aj
ak:
	m.StepsLeft = b - 1
	eS = Fn4619(m, X, l, h)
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
	cT = aQ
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
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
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
	eY = Fn1355(m, j)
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
		aU = g
		aV = k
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
	aU = c4
	aV = k
f:
	aW = base.B2i32(0 <= c)
	Z = aU
	aa = aV
	goto aw
bb:
	c1 = 2
	if uint32(d-1) < uint32(c1) {
		goto be
	}
	c2 = d
bf:
	aU = c2
	aV = k
	goto f
ba:
	if d == 1 {
		goto bg
	}
	c0 = h
bh:
	aU = d
	aV = c0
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
	fN = m.G1
	if fN == 0 {
		goto e
	}
	goto aA
bi:
	aX = 0
	e4 = m.G1
	if e4 == 2 {
		goto bk
	}
	aY = n
	aZ = 25356898
	an = aX
	c6 = aX
	bJ = aX
bl:
	fe = m.G1
	if fe == 2 {
		goto bm
	}
	a0 = aX
bn:
	fl = m.G1
	if fl == 0 {
		goto bo
	}
	ao = c6
bp:
	fn = m.G1
	c7 = 0
	if base.B2i32(fn == c7)|base.B2i32(a0 == c7) != 0 {
		goto bq
	}
	a1 = aZ
br:
	fq = m.G1
	if fq == 0 {
		goto bs
	}
	ap = an
	a2 = bJ
bt:
	ft = m.G1
	if ap != 0 {
		goto bu
	}
	c8 = 1
bv:
	if c8 != 0 {
		goto bw
	}
	bM = ap
bx:
	fy = m.G1
	if fy == 0 {
		goto by
	}
bz:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(a0 == 2) != 0 {
		goto bA
	}
bB:
	fC = m.G1
	if fC == 0 {
		goto bC
	}
m:
	fM = m.G1
	if fM == 1 {
		B = n
		C = aW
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
	aY = e9
	aZ = fd
	an = fa
	c6 = fb
	bJ = fc
	goto bl
g:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bQ
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bP
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 20
	goto m
bm:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	a0 = fk
	goto bn
bo:
	fm = m.G0
	bK = fm - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = an
	ao = bK
	goto bp
bq:
	m.StepsLeft = b - 1
	fo = Fn9379(m, aZ, an)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		bN = aZ
		bO = an
		bP = bJ
		bQ = 0
		goto g
	}
	a1 = fo
	goto br
bs:
	m.StepsLeft = b - 1
	fr = Fn1353(m, aY)
	a = m.M
	b = m.StepsLeft
	fs = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = fs
	a2 = fr
	goto bt
bu:
	c8 = ft
	goto bv
bw:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(a0 == 1) != 0 {
		goto bD
	}
	bL = ap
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
	fv = Fn9960(m, 25213041, 13)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fw = m.G1
	if fw == c9 {
		bN = a1
		bO = ap
		bP = a2
		bQ = c9
		goto g
	}
	bL = fv
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[10])) = bL
	goto bG
by:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a1
	goto bz
bA:
	da = 1
	m.StepsLeft = b - 1
	fA = Fn10848(m, a2, bM, da, ao)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == da {
		bN = a1
		bO = bM
		bP = a2
		bQ = 2
		goto g
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn1304(m, aY)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + 16
	goto m
aB:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	a3 = base.B2i32(c == db)
	goto aC
aD:
	if a3 != 0 {
		b3 = n
		b4 = a3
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
	dd = fQ
	goto aG
aH:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(v == 6) != 0 {
		goto bH
	}
bI:
	gC = m.G1
	if gC == 0 {
		b3 = n
		b4 = ab
		b5 = A
		b6 = R
		b7 = f
		goto j
	}
	goto aI
bH:
	a4 = 0
	fS = m.G1
	if fS == 2 {
		goto bJ
	}
	a5 = n
	a6 = 25252323
	as = a4
	de = a4
	bR = a4
bK:
	f2 = m.G1
	if f2 == 2 {
		goto bL
	}
	a7 = a4
bM:
	f9 = m.G1
	if f9 == 0 {
		goto bN
	}
	at = de
bO:
	gb = m.G1
	df = 0
	if base.B2i32(gb == df)|base.B2i32(a7 == df) != 0 {
		goto bP
	}
	a8 = a6
bQ:
	ge = m.G1
	if ge == 0 {
		goto bR
	}
	au = as
	a9 = bR
bS:
	gh = m.G1
	if au != 0 {
		goto bT
	}
	dg = 1
bU:
	if dg != 0 {
		goto bV
	}
	bU = au
bW:
	gm = m.G1
	if gm == 0 {
		goto bX
	}
bY:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(a7 == 2) != 0 {
		goto bZ
	}
b0:
	gr = m.G1
	if gr == 0 {
		goto b1
	}
n:
	gB = m.G1
	if gB == 1 {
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
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 20
	fW = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(ar)))
	fY = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	a5 = fX
	a6 = f1
	as = fY
	de = fZ
	bR = f0
	goto bK
h:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = bY
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a5
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bX
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 20
	goto n
bL:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	a7 = f8
	goto bM
bN:
	ga = m.G0
	bS = ga - 16
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = as
	at = bS
	goto bO
bP:
	m.StepsLeft = b - 1
	gc = Fn9379(m, a6, as)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		bV = a6
		bW = as
		bX = bR
		bY = 0
		goto h
	}
	a8 = gc
	goto bQ
bR:
	m.StepsLeft = b - 1
	gf = Fn1353(m, a5)
	a = m.M
	b = m.StepsLeft
	gg = *(*int32)(unsafe.Add(a, _consts[10]))
	au = gg
	a9 = gf
	goto bS
bT:
	dg = gh
	goto bU
bV:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(a7 == 1) != 0 {
		goto b2
	}
	bT = au
b3:
	gl = m.G1
	if gl == 0 {
		goto b4
	}
b5:
	bU = bT
	goto bW
b2:
	m.StepsLeft = b - 1
	gj = Fn9960(m, 25213041, 13)
	a = m.M
	b = m.StepsLeft
	dh = 1
	gk = m.G1
	if gk == dh {
		bV = a8
		bW = au
		bX = a9
		bY = dh
		goto h
	}
	bT = gj
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[10])) = bT
	goto b5
bX:
	*(*int32)(unsafe.Add(a, uint32(at))) = a8
	goto bY
bZ:
	di = 1
	m.StepsLeft = b - 1
	gp = Fn10848(m, a9, bU, di, at)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == di {
		bV = a8
		bW = bU
		bX = a9
		bY = 2
		goto h
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn1304(m, a5)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + 16
	goto n
aJ:
	gE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dj = c + A
	ba = dj + 1
	ac = dj
	S = gE
	goto aK
aL:
	gG = m.G1
	if gG == 2 {
		goto b6
	}
	bb = S
	b0 = ba
	b1 = 1
b7:
	gO = m.G1
	gP = m.G1
	if gP == 2 {
		goto b8
	}
	dk = 0
b9:
	if base.B2i32(gO == 0)|base.B2i32(dk == 0) != 0 {
		goto ca
	}
	dm = bb
cb:
	gY = m.G1
	if gY == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g8 = m.G1
	if g8 == 1 {
		B = ba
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
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	gM = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	bb = gL
	b0 = gM
	b1 = gN
	goto b7
cd:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = dl
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bb
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b1
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 12
	dn = 0
	goto o
b8:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	dk = gV
	goto b9
ca:
	dl = 0
	m.StepsLeft = b - 1
	gW = Fn5812(m, bb, b0, b1, dl)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto cd
	}
	dm = gW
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
	ha = *(*int32)(unsafe.Add(a, uint32(j)+12))
	du = ac + ha
	hb = 0
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(hb)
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
	bc = dp
cj:
	dq = bc + ad
	if bc == -1 {
		goto ck
	}
	dr = dq
cl:
	base.MemoryCopy(m, ad+A, dr, c)
	ds = dq
	dt = bc
	goto cf
cg:
	dp = do
	goto ch
ci:
	bc = do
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
	he = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = he
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	dD = dC
	goto aS
aT:
	cb = 0
	hg = m.G1
	if hg == 2 {
		goto cm
	}
	bd = b8
	be = 25203626
	ax = U
	dE = cb
	cc = cb
cn:
	hq = m.G1
	if hq == 2 {
		goto co
	}
	bf = cb
cp:
	hx = m.G1
	if hx == 0 {
		goto cq
	}
	ay = dE
cr:
	hz = m.G1
	dF = 0
	if base.B2i32(hz == dF)|base.B2i32(bf == dF) != 0 {
		goto cs
	}
	bg = be
ct:
	hC = m.G1
	if hC == 0 {
		goto cu
	}
	az = ax
	bh = cc
cv:
	hF = m.G1
	if az != 0 {
		goto cw
	}
	dG = 1
cx:
	if dG != 0 {
		goto cy
	}
	cf = az
cz:
	hK = m.G1
	if hK == 0 {
		goto cA
	}
cB:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bf == 2) != 0 {
		goto cC
	}
cD:
	hO = m.G1
	if hO == 0 {
		goto cE
	}
p:
	hY = m.G1
	if hY == 1 {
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
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 20
	hk = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(aw)))
	hm = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bd = hl
	be = hp
	ax = hm
	dE = hn
	cc = ho
	goto cn
i:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = cj
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bd
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = ci
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 20
	goto p
co:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	bf = hw
	goto cp
cq:
	hy = m.G0
	cd = hy - 16
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = ax
	ay = cd
	goto cr
cs:
	m.StepsLeft = b - 1
	hA = Fn9379(m, be, ax)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		cg = be
		ch = ax
		ci = cc
		cj = 0
		goto i
	}
	bg = hA
	goto ct
cu:
	m.StepsLeft = b - 1
	hD = Fn1353(m, bd)
	a = m.M
	b = m.StepsLeft
	hE = *(*int32)(unsafe.Add(a, _consts[10]))
	az = hE
	bh = hD
	goto cv
cw:
	dG = hF
	goto cx
cy:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(bf == 1) != 0 {
		goto cF
	}
	ce = az
cG:
	hJ = m.G1
	if hJ == 0 {
		goto cH
	}
cI:
	cf = ce
	goto cz
cF:
	m.StepsLeft = b - 1
	hH = Fn9960(m, 25213041, 13)
	a = m.M
	b = m.StepsLeft
	dH = 1
	hI = m.G1
	if hI == dH {
		cg = bg
		ch = az
		ci = bh
		cj = dH
		goto i
	}
	ce = hH
	goto cG
cH:
	*(*int32)(unsafe.Add(a, _consts[10])) = ce
	goto cI
cA:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg
	goto cB
cC:
	dI = 1
	m.StepsLeft = b - 1
	hM = Fn10848(m, bh, cf, dI, ay)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == dI {
		cg = bg
		ch = cf
		ci = bh
		cj = 2
		goto i
	}
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn1304(m, bd)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + 16
	goto p
aU:
	m.G0 = U + 16
	goto aV
}
func Fn2362(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, dg, dh, di, dj, dk, h, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, o, a2, bP, bQ, av, bR, aw, S, bS, T, U, V int32
	var a3, dy, dz, dA, dB, dC, dD, dE, p, dF, dG, bT, dH, a4, a5, n int32
	var dI, a6, bU, dJ, ax, W, c, dK, bV, bW, ay, dL, dM, bX, bY, X int32
	var dN, bZ, b0, dO, dP, b1, dQ, dR, dS, b2, b3, a7, b4, b5, b6, az int32
	var a8, d, a9, k, dT, ba, bb, b7, b8, b9, ca, cb, bc, aA, bd, be int32
	var dU, cc, dV, dW, bf, s, cd, Y, dX, dY, dZ, ce, cf, cg, ch, aB int32
	var bg, f, L, d0, bh, bi, bj, bk, d1, ci, aC, d2, d3, aD, aE, aF int32
	var bl, d4, d5, cj, d6, Z, d7, aa, ck, d8, cl, cm, cn, co, aG, cp int32
	var l, d9, ea, aH, eb, ec, cq, cr, cs, ct, ed, cu, cv, ee, cw, cx int32
	var bm, bn, cy, cz, ef, cA, aI, q, cB, cC, eg, cD, cE, cF, bo, aJ int32
	var g, bp, bq, t, u, eh, aK, aL, ei, ej, ek, cG, cH, el, br, bs int32
	var N, em, cI, aM, ab, en, aN, eo, aO, ep, eq, er, es, et, aP, eu int32
	var ev, ew, ex, cJ, ac, bt, cK, ey, ez, eA, eB, eC, eD, eE, aQ, e int32
	var cL, eF, aR, eG, cM, eH, eI, ad, eJ, eK, cN, eL, bu, eM, cO, eN int32
	var eO, ae, eP, cP, eQ, cQ, eR, eS, eT, eU, cR, eV, eW, eX, bv, eY int32
	var eZ, aS, e0, cS, e1, bw, bx, e2, e3, e4, e5, e6, e7, aT, e8, e9 int32
	var fa, aU, fb, aV, fc, cT, cU, cV, fd, af, by, bz, ag, fe, ff, fg int32
	var O, fh, bA, aW, cW, cX, ah, v, I, J, fi, ai, fj, fk, fl, aX int32
	var fm, bB, fn, fo, fp, fq, fr, bC, fs, ft, fu, r, cY, cZ, fv, fw int32
	var fx, fy, fz, fA, fB, aY, fC, fD, fE, aZ, P, fF, c0, c1, c2, c3 int32
	var bD, bE, fG, c4, fH, fI, bF, fJ, Q, bG, w, fK, fL, a0, fM, fN int32
	var c5, fO, a1, c6, c7, fP, fQ, c8, fR, bH, fS, bI, fT, fU, fV, c9 int32
	var da, fW, bJ, bK, bL, bM, fX, fY, fZ, f0, f1, f2, bN, f3, f4, f5 int32
	var aj, f6, db, f7, f8, f9, dc, ga, gb, gc, gd, dd, ge, ak, K, gf int32
	var gg, gh, gi, gj, al, am, R, an, ao, ap, aq, ar, as, at, gk, de int32
	var gl, gm, bO, gn, gp, gq, df, au, gr, x, y, z, A, B, C, D int32
	var E, F, G, H, gs, gt, gu, gv, gw, gx, i, gy, gz, gA int32
	_ = gh
	j = 0
	dg = m.G1
	if dg == 2 {
		goto n
	}
	o = l0
	a2 = l1
	bP = j
	bQ = j
	av = j
	bR = j
	aw = j
	S = j
	bS = j
	T = j
	U = j
	V = j
	a3 = j
o:
	dy = m.G1
	if dy == 2 {
		goto p
	}
	p = j
q:
	dF = m.G1
	if dF == 0 {
		goto r
	}
	a4 = bP
	a5 = bQ
	n = bS
s:
	dI = m.G1
	if dI == 0 {
		goto t
	}
	ax = a4
	W = a5
	c = bR
u:
	dK = m.G1
	if dK == 0 {
		goto v
	}
	az = ax
	a8 = av
	d = aw
	a9 = S
	k = a3
w:
	dT = m.G1
	if dT == 0 {
		goto x
	}
	bc = az
	aA = W
	bd = a8
	be = U
y:
	dU = m.G1
	cc = 0
	if base.B2i32(dU == cc)|base.B2i32(p == cc) != 0 {
		goto z
	}
A:
	dW = m.G1
	if dW == 0 {
		au = aA
		goto c
	}
	bf = bc
	s = aA
	cd = bd
	Y = be
B:
	dX = m.G1
	if dX == 0 {
		goto C
	}
	aB = cd
	bg = a9
	f = T
	L = V
D:
	d0 = m.G1
	if d0 == 0 {
		goto E
	}
	aD = o
	aE = bf
	aF = aB
	bl = bg
F:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
	Z = aE
H:
	d7 = m.G1
	if d7 == 0 {
		goto I
	}
	cl = aD
	cm = Z
	cn = bl
J:
	co = cl
	aG = cm
	cp = aF
	l = cn
K:
	d9 = m.G1
	if d9 == 0 {
		goto L
	}
	aJ = co
	g = aG
	bp = s
	bq = cp
	t = Y
	u = L
M:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	aK = aJ
	aL = bp
O:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
Q:
	ek = m.G1
	if ek == 0 {
		au = aL
		goto c
	}
	cG = aK
	cH = aL
R:
	el = m.G1
	if el == 0 {
		goto S
	}
	br = cG
	bs = cH
	N = bq
T:
	em = m.G1
	if em == 0 {
		goto U
	}
	aM = br
	ab = bs
V:
	en = m.G1
	if en == 0 {
		goto W
	}
	aN = aM
X:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(p == 3) != 0 {
		goto Y
	}
	aV = ab
Z:
	fc = m.G1
	if aV != 0 {
		goto aa
	}
	cT = 1
ab:
	if cT == 0 {
		ah = aN
		v = aV
		I = N
		J = d
		goto f
	}
	cU = aN
	cV = aV
ac:
	fd = m.G1
	if fd != 0 {
		goto ad
	}
	af = base.B2i32(l == f)
ae:
	by = cU
	bz = cV
	ag = d
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(p == 4) != 0 {
		goto ag
	}
	O = bz
ah:
	fh = m.G1
	if fh == 0 {
		goto ai
	}
	cW = by
	cX = ag
aj:
	ah = cW
	v = O
	I = af
	J = cX
f:
	fi = m.G1
	if fi == 0 {
		goto ak
	}
	ai = ah
al:
	fj = m.G1
	if fj == 0 {
		goto am
	}
	aX = ai
an:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(p == 5) != 0 {
		goto ao
	}
	db = v
ap:
	f7 = m.G1
	if f7 == 0 {
		goto aq
	}
ar:
	ak = aX
	K = db
j:
	gf = m.G1
	if gf|K == 0 {
		al = ak
		am = g
		R = K
		an = I
		ao = J
		ap = l
		aq = f
		ar = t
		as = u
		at = k
		goto d
	}
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(p == 6) != 0 {
		goto as
	}
at:
	gj = m.G1
	if gj == 0 {
		au = K
		goto c
	}
	al = ak
	am = g
	R = K
	an = I
	ao = J
	ap = l
	aq = f
	ar = t
	as = u
	at = k
d:
	gk = m.G1
	if gk == 0 {
		goto au
	}
	bO = am
av:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(p == 7) != 0 {
		goto aw
	}
	df = R
ax:
	au = df
c:
	gr = m.G1
	if gr == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 52
	dk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	do = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+36))
	du = *(*int32)(unsafe.Add(a, uint32(h)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(h)+44))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = dl
	a2 = dx
	bP = dm
	bQ = dn
	av = do
	bR = dp
	aw = dq
	S = dr
	bS = ds
	T = dt
	U = du
	V = dv
	a3 = dw
	goto o
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = H
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = G
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 52
	m.StepsLeft = b
	return 0
p:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	p = dE
	goto q
r:
	dG = m.G0
	bT = dG - 32
	m.G0 = bT
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	a4 = base.B2i32(dH != 2)
	a5 = 0
	n = bT
	goto s
t:
	if a4 != 0 {
		au = a5
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bU
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+17)))
	ax = base.B2i32(dJ == 0)
	W = bU
	c = a6
	goto u
v:
	if ax != 0 {
		al = o
		am = ax
		R = W
		an = av
		ao = aw
		ap = S
		aq = T
		ar = U
		as = V
		at = a3
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW != 0 {
		goto az
	}
aA:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bY != 0 {
		al = o
		am = bY
		R = W
		an = av
		ao = aw
		ap = S
		aq = T
		ar = U
		as = V
		at = bV
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dN = base.B2i32(uint32(X) < 2)
	if uint32(X) < 2 {
		goto aB
	}
	bZ = 2
	b0 = X - bZ
	dO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dP = base.I32_div_u_s(dO, int32(5))
	b1 = 1
	dQ = base.I32_rem_u_s(b0, dP+b1)
	dR = *(*int32)(unsafe.Add(a, _consts[11]))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b2 = base.I32_div_u_s(dR, dS)
	b3 = b0 - dQ
	if b2 == b3+b1 {
		goto aC
	}
	a7 = bZ
aD:
	b4 = a7
	b5 = b2
	b6 = b3 + a7
aE:
	az = base.B2i32(b6 == X)
	a8 = b4
	d = X
	a9 = b5
	k = bV
	goto w
az:
	ay = bW
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	dM = dL & 251
	*(*uint8)(unsafe.Add(a, uint32(ay)+1)) = uint8(dM)
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if bX != 0 {
		ay = bX
		goto aF
	}
	goto aA
aB:
	b4 = dN
	b5 = S
	b6 = 0
	goto aE
aC:
	a7 = 3
	goto aD
x:
	if az == 0 {
		goto aG
	}
	b9 = az
	ca = a8
	cb = U
aH:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25337541
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 78393
	*(*int32)(unsafe.Add(a, uint32(n))) = 25227875
	bc = b9
	aA = 11
	bd = ca
	be = cb
	goto y
aG:
	ba = *(*int32)(unsafe.Add(a, _consts[11]))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b7 = base.I32_div_u_s(ba, bb)
	b8 = base.B2i32(d != b7+1)
	if d != b7+1 {
		bf = ba
		s = W
		cd = b8
		Y = bb
		goto B
	}
	b9 = ba
	ca = b8
	cb = bb
	goto aH
z:
	m.StepsLeft = b - 1
	Fn2250(m, 11, 25303120, n)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		x = o
		y = bc
		z = aA
		A = bd
		B = d
		C = a9
		D = T
		E = be
		F = V
		G = k
		H = 0
		goto a
	}
	goto A
C:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	ce = *(*int32)(unsafe.Add(a, uint32(dZ)+36))
	cf = 16711935
	cg = base.I32_rotr(ce&cf, int32(8)) | base.I32_rotr(ce, int32(24))&cf
	ch = *(*int32)(unsafe.Add(a, uint32(s)+284))
	aB = base.B2i32(ch == 0)
	bg = cg
	f = cg
	L = ch
	goto D
E:
	if aB != 0 {
		co = o
		aG = bf
		cp = aB
		l = bg
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bi <= 0 {
		goto aI
	}
	bj = bh + 4
	bk = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if d1 == o {
		aC = bk
		goto k
	}
	ci = bk + 1
	if bi != ci {
		bj = bj + 16
		bk = ci
		goto aJ
	}
	aC = bi
k:
	d2 = *(*int32)(unsafe.Add(a, uint32(bh+aC<<4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(s)+276))
	aD = d3
	aE = d2
	aF = aC
	bl = bh
	goto F
aI:
	aC = 0
	goto k
G:
	m.StepsLeft = b - 1
	d5 = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aD, aE, d, f, Y)
	a = m.M
	b = m.StepsLeft
	cj = 1
	d6 = m.G1
	if d6 == cj {
		x = aD
		y = aE
		z = s
		A = aF
		B = d
		C = bl
		D = f
		E = Y
		F = L
		G = k
		H = cj
		goto a
	}
	Z = d5
	goto H
I:
	if uint32(Z) < uint32(f) {
		goto aK
	}
	aa = f
aL:
	ck = base.B2i32(aa == 0)
	if aa == 0 {
		al = ck
		am = Z
		R = s
		an = aF
		ao = d
		ap = aa
		aq = f
		ar = Y
		as = L
		at = k
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[11]))
	cl = ck
	cm = d8
	cn = aa
	goto J
aK:
	aa = Z
	goto aL
L:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aH = base.I32_div_u_s(ea, int32(5))
	if uint32(d) <= 1 {
		goto aM
	}
	cq = 2
	cr = d - cq
	cs = 1
	ct = aH + cs
	ed = base.I32_rem_u_s(cr, ct)
	cu = cr - ed
	cv = cu + cs
	ee = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cw = base.I32_div_u_s(aG, ee)
	if cv == cw {
		goto aN
	}
	cx = cq
aO:
	bm = cw
	bn = ct
	cy = cv
	cz = cu + cx
aP:
	ef = base.I32_div_u_s(cz+(aH+(l-d)), aH)
	cA = d - (l + ef)
	aI = bm + 1
	q = cA - base.B2i32(uint32(aI) < uint32(d))&base.B2i32(uint32(cA) < uint32(aI))
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(q) {
		goto aQ
	}
	cF = 0
aR:
	bo = q - 1
	if cF == q {
		q = bo
		goto l
	}
	if q == aI {
		q = bo
		goto l
	}
	aJ = base.B2i32(uint32(q) <= uint32(d))
	g = q
	bp = bo
	bq = aI
	t = bn
	u = cy
	goto M
aM:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ec = base.I32_div_u_s(aG, eb)
	bm = ec
	bn = aH + 1
	cy = L
	cz = 0
	goto aP
aN:
	cx = 3
	goto aO
aQ:
	cB = 2
	cC = q - cB
	eg = base.I32_rem_u_s(cC, bn)
	cD = cC - eg
	if bm == cD+1 {
		goto aS
	}
	cE = cB
aT:
	cF = cD + cE
	goto aR
aS:
	cE = 3
	goto aT
N:
	if aJ != 0 {
		cG = aJ
		cH = bp
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 25337541
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 78420
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 25227875
	aK = n + 16
	aL = 11
	goto O
P:
	m.StepsLeft = b - 1
	Fn2250(m, 11, 25303120, aK)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		x = aK
		y = g
		z = aL
		A = bq
		B = d
		C = l
		D = f
		E = t
		F = u
		G = k
		H = 2
		goto a
	}
	goto Q
S:
	br = 1
	bs = 0
	N = base.B2i32(uint32(d) <= uint32(g))
	goto T
U:
	if N != 0 {
		ah = br
		v = bs
		I = N
		J = d
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = base.B2i32(cI == 0)
	ab = cI
	goto V
W:
	if aM != 0 {
		cU = aM
		cV = ab
		goto ac
	}
	aN = 0
	goto X
Y:
	aO = 0
	ep = m.G1
	if ep == 2 {
		goto aU
	}
	cJ = ab
	ac = aO
	bt = aO
	cK = aO
aV:
	ey = m.G1
	if ey == 2 {
		goto aW
	}
	aQ = aO
aX:
	e = cJ
	cL = cK
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = m.G1
	if eF != 0 {
		goto aZ
	}
	aR = base.B2i32(e == bt)
a0:
	eG = m.G1
	if eG == 0 {
		goto a1
	}
	ad = aR
a2:
	eJ = m.G1
	if eJ == 0 {
		goto a3
	}
	bu = ad
a4:
	eM = m.G1
	cO = 0
	if base.B2i32(eM == cO)|base.B2i32(aQ == cO) != 0 {
		goto a5
	}
	ae = bu
a6:
	eP = m.G1
	if ae != 0 {
		goto a7
	}
	cP = 1
a8:
	if cP != 0 {
		goto a9
	}
ba:
	eV = m.G1
	if eV == 0 {
		goto bb
	}
	bv = ae
bc:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aQ == 2) != 0 {
		goto bd
	}
be:
	aS = bv
g:
	e0 = m.G1
	if e0 == 0 {
		goto bf
	}
bg:
	e1 = m.G1
	if e1 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fb = m.G1
	if fb == 1 {
		x = aN
		y = g
		z = ab
		A = N
		B = d
		C = l
		D = f
		E = t
		F = u
		G = k
		H = 3
		goto a
	}
	aV = aU
	goto Z
aU:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 16
	et = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(aP)))
	ev = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cJ = eu
	ac = ex
	bt = ev
	cK = ew
	goto aV
h:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bx
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = e
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bw
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 16
	aU = 0
	goto e
aW:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	aQ = eE
	goto aX
aZ:
	aR = cL
	goto a0
a1:
	if aR != 0 {
		aS = aR
		goto g
	}
	if ac != 0 {
		goto bi
	}
bj:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ad = eI
	goto a2
bi:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+64))
	eH = base.B2i32(cM != ac)
	if cM != ac {
		aS = eH
		goto g
	}
	goto bj
a3:
	switch ad {
	case 0, 2:
	default:
		bv = ad
		goto bc
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eK&64 != 0 {
		goto bk
	}
	cN = base.B2i32(ad != 2)
	if cN == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
bm:
	bu = cN
	goto a4
bk:
	aU = 2835
	goto e
bl:
	eL = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eL)
	goto bm
a5:
	m.StepsLeft = b - 1
	eN = Fn2702(m, e)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bw = bu
		bx = 0
		goto h
	}
	ae = eN
	goto a6
a7:
	cP = eP
	goto a8
a9:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aQ == 1) != 0 {
		goto bn
	}
bo:
	eS = m.G1
	if eS == 0 {
		goto bp
	}
	goto ba
bn:
	m.StepsLeft = b - 1
	Fn2703(m, e)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	eR = m.G1
	if eR == cQ {
		bw = ae
		bx = cQ
		goto h
	}
	goto bo
bp:
	eT = 3
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eT)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cR = eU & 241
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cR)
	aS = cR
	goto g
bb:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	eX = eW & 241
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(eX)
	aU = ae
	goto e
bd:
	m.StepsLeft = b - 1
	Fn2703(m, e)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		bw = bv
		bx = 2
		goto h
	}
	goto be
bf:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cS != 0 {
		e = cS
		cL = aS
		goto aY
	}
	goto bg
bh:
	aU = 0
	goto e
aa:
	cT = fc
	goto ab
ad:
	af = N
	goto ae
ag:
	m.StepsLeft = b - 1
	ff = Fn2382(m, c, g, ag, af)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		x = by
		y = g
		z = bz
		A = af
		B = ag
		C = l
		D = f
		E = t
		F = u
		G = k
		H = 4
		goto a
	}
	O = ff
	goto ah
ai:
	bA = base.B2i32(O == 0)
	aW = ag - 1
	if uint32(aW) <= uint32(g) {
		ah = bA
		v = O
		I = af
		J = aW
		goto f
	}
	if O == 0 {
		by = bA
		bz = O
		ag = aW
		goto af
	}
	cW = bA
	cX = aW
	goto aj
ak:
	ai = (ah ^ 1) & base.B2i32(v != 101)
	goto al
am:
	if ai != 0 {
		ak = ai
		K = v
		goto j
	}
	if f == 0 {
		ak = ai
		K = v
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	aX = fl
	goto an
ao:
	bB = 0
	fn = m.G1
	if fn == 2 {
		goto bq
	}
	r = aX
	cY = bB
	cZ = bB
br:
	fv = m.G1
	if fv == 2 {
		goto bs
	}
	aY = bB
bt:
	fC = m.G1
	if fC == 0 {
		goto bu
	}
	aZ = cY
	P = cZ
bv:
	fF = m.G1
	if fF == 0 {
		goto bw
	}
	bD = aZ
	bE = P
bx:
	fG = m.G1
	c4 = 0
	if base.B2i32(fG == c4)|base.B2i32(aY == c4) != 0 {
		goto by
	}
	bF = r
bz:
	fJ = m.G1
	if fJ == 0 {
		goto bA
	}
	Q = bF
	bG = bD
	w = bE
m:
	fK = m.G1
	if fK == 0 {
		goto bB
	}
	a0 = bG
bC:
	fM = m.G1
	fN = m.G1
	if fN != 0 {
		goto bD
	}
	if a0 != 0 {
		da = a0
		goto bE
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+156))
	fO = *(*int32)(unsafe.Add(a, uint32(w)+168))
	a1 = c5
	c6 = base.B2i32(uint32(c5) <= uint32(fO))
bF:
	if c6 != 0 {
		goto bG
	}
	c7 = 1
bH:
	if c7 != 0 {
		goto bI
	}
	bI = Q
bJ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(aY == 2) != 0 {
		goto bK
	}
	c9 = a1
bL:
	da = c9
bE:
	fW = m.G1
	if fW == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f6 = m.G1
	if f6 == 1 {
		x = aX
		y = g
		z = v
		A = I
		B = J
		C = l
		D = f
		E = t
		F = u
		G = k
		H = 5
		goto a
	}
	db = aj
	goto ap
bq:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 12
	fr = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(bC)))
	ft = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	r = fs
	cY = ft
	cZ = fu
	goto br
i:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = bM
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bL
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 12
	aj = 0
	goto b
bs:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	aY = fB
	goto bt
bu:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	fE = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aZ = base.B2i32(fD&4 == 0)
	P = fE
	goto bv
bw:
	if aZ != 0 {
		Q = r
		bG = aZ
		w = P
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	c2 = base.B2i32(uint32(c0) < uint32(c1))
	if uint32(c0) < uint32(c1) {
		Q = r
		bG = c2
		w = P
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if c3 != 0 {
		bD = c2
		bE = c3
		goto bx
	}
	aj = 0
	goto b
by:
	m.StepsLeft = b - 1
	fH = Fn2356(m, r)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		bJ = r
		bK = bD
		bL = bE
		bM = 0
		goto i
	}
	bF = fH
	goto bz
bA:
	aj = bF
	goto b
bB:
	fL = *(*int32)(unsafe.Add(a, uint32(w)+44))
	a0 = fL
	goto bC
bD:
	a1 = a0
	c6 = w
	goto bF
bG:
	c7 = fM
	goto bH
bI:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(aY == 1) != 0 {
		goto bN
	}
	bH = Q
bO:
	fS = m.G1
	if fS == 0 {
		goto bP
	}
	bI = bH
	goto bJ
bN:
	m.StepsLeft = b - 1
	fQ = Fn2357(m, Q)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	fR = m.G1
	if fR == c8 {
		bJ = Q
		bK = a1
		bL = w
		bM = c8
		goto i
	}
	bH = fQ
	goto bO
bP:
	aj = bH
	goto b
bK:
	m.StepsLeft = b - 1
	fU = Fn2358(m, bI)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		bJ = bI
		bK = a1
		bL = w
		bM = 2
		goto i
	}
	c9 = fU
	goto bL
bM:
	aj = da
	goto b
aq:
	if l == f {
		goto bQ
	}
bR:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+56))
	dd = 16711935
	*(*int32)(unsafe.Add(a, uint32(gd)+28)) = base.I32_rotr(g, int32(24))&dd | base.I32_rotr(g&dd, int32(8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ge)
	goto ar
bQ:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+56))
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(f9)+32)) = dc
	ga = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+56))
	*(*int32)(unsafe.Add(a, uint32(gb)+36)) = dc
	goto bR
as:
	m.StepsLeft = b - 1
	gh = Fn2383(m, k)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		x = ak
		y = g
		z = K
		A = I
		B = J
		C = l
		D = f
		E = t
		F = u
		G = k
		H = 6
		goto a
	}
	goto at
au:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if gl != 0 {
		goto bS
	}
bT:
	bO = de
	goto av
bS:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(de)+28)) = gm
	goto bT
aw:
	m.StepsLeft = b - 1
	gp = Fn2359(m, bO, a2, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		x = al
		y = bO
		z = R
		A = an
		B = ao
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = 7
		goto a
	}
	df = gp
	goto ax
ay:
	m.G0 = n + 32
	m.StepsLeft = b
	return au
}
func Fn2731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cU = Fn2562(m, c, t, S, S, S, u, A, v, S, S)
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
	Fn2697(m, c, 0)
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
	dd = *(*int32)(unsafe.Add(a, _consts[12]))
	ap = base.B2i32(dd == 0)
	goto O
P:
	if ap != 0 {
		bI = ap
		aX = ad
		goto V
	}
	df = *(*int32)(unsafe.Add(a, _consts[13]))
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
	dk = 28480744
	bE = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bE - aW
	dl = 28480780
	dm = *(*int32)(unsafe.Add(a, _consts[15]))
	bF = dm - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bF
	bG = bF
	bH = bE
	goto U
W:
	do = *(*int32)(unsafe.Add(a, _consts[16]))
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
	b5 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[18]))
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
	d1 = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = base.B2i32(d1 == 0)
	goto aV
aW:
	if aH != 0 {
		cf = aH
		ba = P
		goto a2
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	d8 = 28480744
	d9 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = d9 - a9
	ea = 28480780
	eb = *(*int32)(unsafe.Add(a, _consts[15]))
	cd = eb - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = cd
	ce = cd
	goto a1
a3:
	ed = *(*int32)(unsafe.Add(a, _consts[16]))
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
	eh = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = base.B2i32(eh == 0)
	goto a9
ba:
	if aK != 0 {
		cj = aK
		ck = C
		goto bg
	}
	ej = *(*int32)(unsafe.Add(a, _consts[13]))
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
	eo = 28480744
	ep = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ep - bc
	eq = 28480780
	er = *(*int32)(unsafe.Add(a, _consts[15]))
	ch = er - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ch
	ci = ch
	goto bf
bh:
	et = *(*int32)(unsafe.Add(a, _consts[16]))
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
func Fn3036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, dx, dy, dz, dA, dB, f, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, d, e, k, av, cp, aw, ax, cq, r, w, n, o int32
	var cr, dP, dQ, dR, dS, dT, dU, dV, j, dW, dX, cs, ct, dY, ay, c int32
	var g, dZ, d0, az, d1, d2, bF, d3, d4, d5, aA, X, l, p, d6, cu int32
	var d7, cv, bG, d8, d9, aB, ea, cw, bH, eb, cx, Y, aC, ec, cy, cz int32
	var cA, cB, cC, x, y, cD, aD, ed, ee, ef, eg, aE, eh, Z, ei, ej int32
	var cE, ek, aF, el, cF, cG, bI, em, cH, aG, cI, cJ, cK, cL, bJ, bK int32
	var bL, bM, en, eo, ep, eq, aH, aa, aI, aJ, bN, ab, er, ac, cM, bO int32
	var cN, cO, cP, z, bP, aK, es, aL, ad, aM, A, et, eu, cQ, ae, af int32
	var bQ, cR, ev, bR, aN, B, cS, cT, bS, cU, cV, cW, cX, bT, ag, cY int32
	var ew, ex, cZ, c0, bU, c1, c2, c3, c4, c5, c6, c7, C, ey, ez, bV int32
	var ah, ai, bW, c8, eA, c9, bX, bY, bZ, da, aO, aP, aQ, aR, b0, b1 int32
	var b2, aS, b3, b4, aT, b5, b6, db, dc, dd, de, df, dg, dh, aj, ak int32
	var al, am, s, an, aU, aV, eB, di, aW, eC, eD, eE, dj, eF, b7, aX int32
	var dk, dl, dm, ao, dn, do, dp, b8, b9, t, aY, u, eG, eH, dq, eI int32
	var aZ, a0, eJ, eK, a1, a2, a3, a4, eL, eM, dr, a5, ds, D, ap, aq int32
	var a6, ca, cb, cc, eN, eO, eP, eQ, eR, dt, E, F, G, H, q, eS int32
	var a7, du, dv, dw, a8, a9, ba, bb, bc, bd, be, bf, eT, eU, eV, v int32
	var bg, bh, bi, bj, bk, bl, bm, bn, ar, bo, bp, bq, br, eW, eX, bs int32
	var cd, ce, bt, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, eY, eZ, bu int32
	var as, bv, bw, bx, by, bz, at, bA, bB, bC, bD, bE, au, e0, e1, e2 int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, e3, e4 int32
	var e5, e6, e7, e8, h, e9, fa, fb int32
	_ = eO
	i = 0
	dx = m.G1
	if dx == 2 {
		goto l
	}
	d = l0
	e = l1
	k = l2
	av = i
	cp = i
	aw = i
	ax = i
	cq = i
	r = i
	w = i
	n = i
	o = i
	cr = i
m:
	dP = m.G1
	if dP == 2 {
		goto n
	}
	j = i
o:
	dW = m.G1
	if dW == 0 {
		goto p
	}
	ay = cp
	c = cq
	g = cr
q:
	dZ = m.G1
	if dZ == 0 {
		goto r
	}
	az = ay
s:
	d1 = m.G1
	if d1 == 0 {
		goto t
	}
	aA = av
	X = az
	l = aw
	p = ax
u:
	d6 = m.G1
	if X != 0 {
		goto v
	}
	cu = 1
w:
	if cu != 0 {
		goto x
	}
	bH = w
y:
	eb = m.G1
	if eb == 0 {
		goto z
	}
	Y = aA
	aC = X
A:
	ec = m.G1
	if ec == 0 {
		goto B
	}
	cA = Y
	cB = aC
	cC = r
C:
	x = cA
	y = cB
	cD = cC
	aD = bH
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = m.G1
	if ed == 0 {
		goto E
	}
	aE = cD
F:
	eh = m.G1
	if eh == 0 {
		goto G
	}
	Z = aE
H:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(j == 1) != 0 {
		goto I
	}
	aF = aD
J:
	el = m.G1
	if aF != 0 {
		goto K
	}
	cF = 1
L:
	if cF == 0 {
		v = d
		bg = e
		bh = k
		bi = x
		bj = y
		bk = l
		bl = p
		bm = c
		bn = Z
		ar = aF
		bo = n
		bp = o
		bq = j
		br = g
		goto g
	}
	cG = Z
	bI = aF
M:
	em = m.G1
	if em == 0 {
		goto N
	}
	cJ = x
	cK = y
	cL = cG
O:
	bJ = cJ
	bK = cK
	bL = cL
	bM = bI
P:
	en = m.G1
	if en == 0 {
		goto Q
	}
R:
	aH = bJ
	aa = bK
	aI = l
	aJ = p
	bN = bL
	ab = bM
h:
	er = m.G1
	if er == 0 {
		goto S
	}
	aj = aH
	ak = aa
	al = aI
	am = aJ
	s = bN
	an = ab
	aU = n
	aV = o
T:
	eB = m.G1
	if eB == 0 {
		goto U
	}
	aW = k
V:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(j == 2) != 0 {
		goto W
	}
X:
	eE = m.G1
	if eE == 0 {
		a8 = aW
		a9 = aj
		ba = ak
		bb = al
		bc = am
		bd = an
		be = aU
		bf = aV
		goto i
	}
	dj = aW
Y:
	eF = m.G1
	if eF == 0 {
		goto Z
	}
	dl = dj
	dm = am
	ao = aU
	dn = aV
aa:
	do = dl
	dp = aj
	b8 = ak
	b9 = al
	t = dm
	aY = an
	u = dn
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto ac
	}
	aZ = do
	a0 = dp
ad:
	eJ = m.G1
	if eJ == 0 {
		goto ae
	}
	a6 = a0
	ca = b8
	cb = b9
	cc = aY
af:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(j == 3) != 0 {
		goto ag
	}
ah:
	eQ = m.G1
	if eQ == 0 {
		goto ai
	}
	dt = u
aj:
	E = a6
	F = ca
	G = cb
	H = cc
	q = dt
b:
	eS = m.G1
	if eS == 0 {
		goto ak
	}
	dv = aZ
	dw = t
al:
	a8 = dv
	a9 = E
	ba = F
	bb = G
	bc = dw
	bd = H
	be = ao
	bf = q
i:
	eT = m.G1
	if eT == 0 {
		goto am
	}
	v = d
	bg = e
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = c
	bn = s
	ar = bd
	bo = be
	bp = bf
	bq = j
	br = g
g:
	eW = m.G1
	if eW == 0 {
		goto an
	}
	bs = v
	cd = bg
	ce = bh
	bt = bi
	cf = bj
	cg = bk
	ch = bl
	ci = bm
	cj = bn
	ck = ar
	cl = bo
	cm = bp
	cn = bq
	co = br
ao:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(cn == 4) != 0 {
		goto ap
	}
aq:
	bu = bs
	as = cd
	bv = ce
	bw = bt
	bx = cf
	by = cg
	bz = ch
	at = ci
	bA = cj
	bB = ck
	bC = cl
	bD = cm
	bE = cn
	au = co
c:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(bE == 5) != 0 {
		goto ar
	}
as:
	e2 = m.G1
	if e2 == 0 {
		goto at
	}
au:
	m.StepsLeft = b
	return
l:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 52
	dB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dL = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dN = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = dC
	e = dO
	k = dD
	av = dE
	cp = dF
	aw = dG
	ax = dH
	cq = dI
	r = dJ
	w = dK
	n = dL
	o = dM
	cr = dN
	goto m
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = W
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = V
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 52
	m.StepsLeft = b
	return
n:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	j = dV
	goto o
p:
	dX = m.G0
	cs = dX - 16
	m.G0 = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+83)))
	ay = dY
	c = ct
	g = cs
	goto q
r:
	if ay != 0 {
		bu = d
		as = e
		bv = k
		bw = av
		bx = ay
		by = aw
		bz = ax
		at = c
		bA = r
		bB = w
		bC = n
		bD = o
		bE = j
		au = g
		goto c
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	az = d0
	goto s
t:
	if az != 0 {
		aH = av
		aa = az
		aI = aw
		aJ = ax
		bN = r
		ab = w
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+77)))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+78)))
	aA = bF
	X = d5 & 1
	l = d + 4
	p = d4
	goto u
v:
	cu = d6
	goto w
x:
	d7 = m.G1
	cv = 0
	if base.B2i32(d7 == cv)|base.B2i32(j == cv) != 0 {
		goto av
	}
	aB = w
aw:
	ea = m.G1
	if aB != 0 {
		goto ax
	}
	cw = 1
ay:
	if cw == 0 {
		v = d
		bg = e
		bh = k
		bi = aA
		bj = X
		bk = l
		bl = p
		bm = c
		bn = r
		ar = aB
		bo = n
		bp = o
		bq = j
		br = g
		goto g
	}
	bH = aB
	goto y
av:
	bG = 0
	m.StepsLeft = b - 1
	d8 = Fn2487(m, c, bG, l, bG)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		I = d
		J = e
		K = k
		L = aA
		N = X
		O = l
		P = p
		Q = c
		R = r
		S = w
		T = n
		U = o
		V = g
		W = bG
		goto a
	}
	aB = d8
	goto aw
ax:
	cw = ea
	goto ay
z:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = cx
	aC = base.B2i32(cx < 2)
	goto A
B:
	if aC != 0 {
		bJ = Y
		bK = aC
		bL = r
		bM = bH
		goto P
	}
	cy = 4
	cz = Y << (uint(cy) % 32)
	cA = cz - cy
	cB = Y + 1
	cC = cz
	goto C
E:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+x)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+78)))
	aE = eg & 1
	goto F
G:
	if aE != 0 {
		cG = aE
		bI = aD
		goto M
	}
	Z = y - 2
	goto H
I:
	m.StepsLeft = b - 1
	ej = Fn2487(m, c, Z, l, 0)
	a = m.M
	b = m.StepsLeft
	cE = 1
	ek = m.G1
	if ek == cE {
		I = d
		J = e
		K = k
		L = x
		N = y
		O = l
		P = p
		Q = c
		R = Z
		S = aD
		T = n
		U = o
		V = g
		W = cE
		goto a
	}
	aF = ej
	goto J
K:
	cF = el
	goto L
N:
	cH = x - 16
	aG = y - 1
	cI = base.B2i32(2 < uint32(aG))
	if 2 < uint32(aG) {
		x = cH
		y = aG
		cD = cI
		aD = bI
		goto D
	}
	cJ = cH
	cK = aG
	cL = cI
	goto O
Q:
	if p&1 == 0 {
		goto az
	}
aA:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if ep == 0 {
		aH = bJ
		aa = bK
		aI = l
		aJ = p
		bN = bL
		ab = bM
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eq | 16
	goto R
az:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eo & -2
	goto aA
S:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < cM {
		goto aB
	}
	db = aH
	dc = aa
	dd = aI
	de = aJ
	df = ab
	dg = n
	dh = o
aC:
	aj = db
	ak = dc
	al = dd
	am = de
	s = ac
	an = df
	aU = dg
	aV = dh
	goto T
aB:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cO = aa
	cP = ab
	z = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = base.B2i32(uint32(z) < 2)
	aK = z ^ bP
	if ac == 0 {
		bR = cO
		aN = cP
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(cN+aK<<4)))
	aL = es
	ad = ac
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aM == A {
		goto aF
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[19]))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[19]))))
	if et != eu {
		goto aG
	}
aH:
	cQ = 1
	aL = aL + cQ
	ad = ad + cQ
	goto aE
aI:
	db = b2
	dc = aS
	dd = b3
	de = b4
	df = aT
	dg = b5
	dh = b6
	goto aC
e:
	b6 = z + 1
	if cM != b6 {
		cO = aS
		cP = aT
		z = b6
		goto aD
	}
	goto aI
d:
	B = *(*int32)(unsafe.Add(a, uint32(cN+aK<<4)+12))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if cS == 0 {
		goto aJ
	}
	cT = cS
	bS = bO + 1
	cU = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = (cU + cT&223) * -1640531535
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	cX = bS + 1
	if cW != 0 {
		cT = cW
		bS = cX
		cU = cV
		goto aK
	}
	bT = cX
	ag = cV
aL:
	cY = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if cY != 0 {
		goto aM
	}
	c0 = B + 44
	bU = B + 48
aN:
	c1 = 28481140
	c2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c2 == 0 {
		aO = bT
		aP = B
		aQ = aN
		aR = bU
		b0 = c1
		goto f
	}
	c3 = bT
	c4 = B
	c5 = aN
	c6 = bU
	c7 = c2
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(c6)))
	ey = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if ag != ey {
		bX = c3
		bY = c4
		bZ = c5
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bV = ez
	ah = bO
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ai == bW {
		goto aQ
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[19]))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[19]))))
	if c8 != eA {
		bX = ah
		bY = ai
		bZ = c8
		goto j
	}
aR:
	c9 = 1
	bV = bV + c9
	ah = ah + c9
	goto aP
aG:
	if bP != z {
		b2 = aL
		aS = ad
		b3 = aM
		b4 = aK
		aT = A
		b5 = bP
		goto e
	}
	ae = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[20]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+ac))))
	if af == bQ {
		goto aT
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[19]))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[19]))))
	if cR != ev {
		b2 = ae
		aS = af
		b3 = bQ
		b4 = aK
		aT = A
		b5 = cR
		goto e
	}
aU:
	ae = ae + 1
	goto aS
aF:
	if aM != 0 {
		goto aH
	}
	bR = ad
	aN = A
	goto d
aT:
	if af != 0 {
		goto aU
	}
	bR = af
	aN = A
	goto d
aJ:
	bT = bR
	ag = 0
	goto aL
aM:
	ew = *(*int32)(unsafe.Add(a, uint32(B)+40))
	ex = base.I32_rem_u_s(ag, ew)
	cZ = cY + ex<<3
	c0 = cZ
	bU = cZ + 4
	goto aN
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if b1 != 0 {
		bs = d
		cd = e
		ce = k
		bt = b1
		cf = aO
		cg = aP
		ch = ag
		ci = c
		cj = ac
		ck = aQ
		cl = aR
		cm = z
		cn = j
		co = g
		goto ao
	}
	b2 = b1
	aS = aO
	b3 = aP
	b4 = ag
	aT = aQ
	b5 = aR
	goto e
aV:
	aO = bX
	aP = bY
	aQ = bZ
	aR = C
	b0 = c1
	goto f
j:
	da = c7 - 1
	if da != 0 {
		c3 = bX
		c4 = bY
		c5 = bZ
		c6 = C
		c7 = da
		goto aO
	}
	goto aV
aQ:
	if ai != 0 {
		goto aR
	}
	aO = ah
	aP = ai
	aQ = bW
	aR = C
	b0 = C
	goto f
U:
	if k != 0 {
		dj = k
		goto Y
	}
	di = e + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = di
	aW = di
	goto V
W:
	m.StepsLeft = b - 1
	Fn2325(m, d, 25310449, g)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		I = d
		J = e
		K = aW
		L = aj
		N = ak
		O = al
		P = am
		Q = c
		R = s
		S = an
		T = aU
		U = aV
		V = g
		W = 2
		goto a
	}
	goto X
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	dk = base.B2i32(aX <= 0)
	if aX <= 0 {
		a8 = dk
		a9 = aj
		ba = ak
		bb = al
		bc = am
		bd = an
		be = b7
		bf = aX
		goto i
	}
	dl = dk
	dm = 0
	ao = b7
	dn = aX
	goto aa
ac:
	eH = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	dq = eH + t<<4
	eI = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	aZ = base.B2i32(eI == 0)
	a0 = dq
	goto ad
ae:
	if aZ != 0 {
		E = a0
		F = b8
		G = b9
		H = aY
		q = u
		goto b
	}
	if s == 0 {
		a5 = aY
		goto k
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = eK
	a2 = s
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if a3 == a4 {
		goto aX
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[19]))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[19]))))
	if eL != eM {
		E = a1
		F = a2
		G = a3
		H = a4
		q = u
		goto b
	}
aY:
	dr = 1
	a1 = a1 + dr
	a2 = a2 + dr
	goto aW
k:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ds != 0 {
		goto aZ
	}
	D = d
a0:
	ap = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aq = int32(1) << (uint(t) % 32)
	if ap&aq != 0 {
		E = D
		F = ap
		G = aq
		H = a5
		q = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D)+92)) = int32(int64(ap) | int64(aq))
	if t != 1 {
		E = D
		F = ap
		G = aq
		H = a5
		q = u
		goto b
	}
	a6 = D
	ca = ap
	cb = aq
	cc = a5
	goto af
aX:
	if a3 != 0 {
		goto aY
	}
	a5 = a4
	goto k
aZ:
	D = ds
	goto a0
ag:
	m.StepsLeft = b - 1
	eO = Fn2345(m, a6)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		I = d
		J = e
		K = aZ
		L = a6
		N = ca
		O = cb
		P = t
		Q = c
		R = s
		S = cc
		T = ao
		U = u
		V = g
		W = 3
		goto a
	}
	goto ah
ai:
	eR = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	dt = eR
	goto aj
ak:
	a7 = t + 1
	du = base.B2i32(a7 < q)
	if a7 < q {
		do = du
		dp = E
		b8 = F
		b9 = G
		t = a7
		aY = H
		u = q
		goto ab
	}
	dv = du
	dw = a7
	goto al
am:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	eV = eU | 256
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(eV)
	bu = d
	as = e
	bv = a8
	bw = a9
	bx = ba
	by = bb
	bz = bc
	at = c
	bA = s
	bB = bd
	bC = be
	bD = bf
	bE = j
	au = g
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ar
	eX = *(*int32)(unsafe.Add(a, uint32(v)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = eX + 1
	bu = v
	as = bg
	bv = bh
	bw = bi
	bx = bj
	by = bk
	bz = bl
	at = bm
	bA = bn
	bB = ar
	bC = bo
	bD = bp
	bE = bq
	au = br
	goto c
ap:
	m.StepsLeft = b - 1
	Fn3107(m, bs, bt)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		I = bs
		J = cd
		K = ce
		L = bt
		N = cf
		O = cg
		P = ch
		Q = ci
		R = cj
		S = ck
		T = cl
		U = cm
		V = co
		W = 4
		goto a
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2845(m, at, as)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		I = bu
		J = as
		K = bv
		L = bw
		N = bx
		O = by
		P = bz
		Q = at
		R = bA
		S = bB
		T = bC
		U = bD
		V = au
		W = 5
		goto a
	}
	goto as
at:
	m.G0 = au + 16
	goto au
}
func Fn3367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dj, dk, dl, dm, dn, e, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, bv, P, bw, Q, bx, by, bz, aX, bA, bB int32
	var bC, al, aY, bD, bE, dD, dE, dF, dG, dH, dI, dJ, bF, dK, dL, bG int32
	var dM, am, R, an, dN, dO, aZ, a0, bH, a1, bI, a2, dP, q, a3, bJ int32
	var bK, bL, dQ, ao, bM, bN, bO, bP, bQ, dR, bR, ap, bS, bT, bU, dS int32
	var S, G, a4, bV, bW, bX, bY, a5, dT, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, a6, b8, a7, a8, T, d, c, U, aq, a9, V, W, X, ar int32
	var as, Y, dU, dV, at, dW, b9, dX, au, dY, ca, cb, cc, cd, g, ce int32
	var cf, r, cg, dZ, d0, d1, ch, ci, cj, d2, ck, cl, i, ba, x, y int32
	var o, j, d3, d4, d5, cm, d6, d7, d8, d9, ea, eb, cn, ec, co, bb int32
	var av, ed, cp, ee, ef, eg, eh, ei, ej, ek, H, el, em, en, eo, ep int32
	var eq, er, cq, es, et, eu, ev, cr, ew, ex, cs, ey, ez, eA, eB, eC int32
	var eD, ct, eE, eF, eG, eH, eI, cu, eJ, bc, eK, Z, I, aa, eL, eM int32
	var eN, cv, eO, cw, aw, cx, bd, eP, ax, eQ, cy, z, J, cz, eR, cA int32
	var eS, be, cB, cC, cD, K, ab, eT, eU, eV, ac, eW, cE, eX, cF, cG int32
	var bf, bg, eY, ay, eZ, cH, e0, cI, e1, cJ, cK, cL, s, cM, cN, bh int32
	var cO, t, u, e2, cP, az, k, e3, l, cQ, cR, cS, e4, bi, cT, cU int32
	var bj, e5, cV, cW, cX, e6, cY, bk, cZ, c0, bl, bm, e7, e8, e9, aA int32
	var fa, fb, fc, c1, fd, aB, aC, L, ad, fe, aD, ff, fg, bn, fh, bo int32
	var c2, c3, fi, c4, fj, c5, c6, c7, c8, N, v, w, n, fk, aE, c9 int32
	var bp, bq, fl, aF, br, bs, bt, bu, fm, da, db, aG, ae, af, ag, ah int32
	var ai, fn, aH, dc, dd, de, df, O, A, B, p, C, D, E, F, fo int32
	var dg, fp, aI, aJ, aK, aL, aM, aN, aO, aP, fq, dh, fr, di, aj, ak int32
	var fs, aQ, aR, aS, aT, aU, aV, aW, ft, fu, fv, fw, fx, fy, f, fz int32
	var fA, fB int32
	var fC int64
	h = 0
	dj = m.G1
	if dj == 2 {
		goto l
	}
	bv = l0
	P = l1
	bw = l2
	Q = l3
	bx = h
	by = h
	bz = h
	aX = h
	bA = h
	bB = h
	bC = h
	al = h
	aY = h
	bD = h
	bE = h
m:
	dD = m.G1
	if dD == 2 {
		goto n
	}
	bF = h
o:
	dK = m.G1
	if dK == 0 {
		goto p
	}
	am = bx
	R = bz
	an = bB
q:
	dN = m.G1
	if dN == 0 {
		goto r
	}
	bZ = P
	b0 = am
	b1 = by
	b2 = aX
	b3 = an
	b4 = bC
	b5 = al
	b6 = aY
	b7 = bD
s:
	a6 = bv
	b8 = bZ
	a7 = bw
	a8 = Q
	T = b0
	d = b1
	c = R
	U = b2
	aq = bA
	a9 = b3
	V = b4
	W = b5
	X = b6
	ar = b7
	as = bF
	Y = bE
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = m.G1
	if dU == 0 {
		goto u
	}
	at = b8
v:
	dW = m.G1
	if dW == 0 {
		goto w
	}
	au = at
x:
	dY = m.G1
	if dY == 0 {
		goto y
	}
	ca = aq
z:
	cb = au
	cc = T
	cd = U
	g = ca
	ce = V
	cf = W
	r = X
	cg = Y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = m.G1
	if dZ == 0 {
		goto B
	}
	i = cb
	ba = cc
	x = cd
	y = ce
	o = cf
	j = cg
C:
	d3 = m.G1
	if d3 == 0 {
		goto D
	}
	bb = i
	av = ba
E:
	ed = m.G1
	cp = 0
	if base.B2i32(ed == cp)|base.B2i32(as == cp) != 0 {
		goto F
	}
	bc = bb
G:
	eK = m.G1
	if eK == 0 {
		aw = bc
		cx = av
		bd = x
		goto H
	}
	Z = bc
	I = av
	aa = x
f:
	eL = m.G1
	if eL == 0 {
		goto I
	}
J:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(as == 1) != 0 {
		goto K
	}
	cw = Z
L:
	aw = cw
	cx = I
	bd = aa
H:
	eP = m.G1
	if eP != 0 {
		goto M
	}
	ax = base.B2i32(aw == 0)
N:
	eQ = m.G1
	if eQ == 0 {
		goto O
	}
	cy = ax
P:
	z = aw
	J = cy
	cz = bd
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = m.G1
	if eR == 0 {
		goto R
	}
	K = J
	ab = cz
S:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(as == 2) != 0 {
		goto T
	}
	ac = z
U:
	eW = m.G1
	if ac != 0 {
		goto V
	}
	cE = 1
W:
	if cE == 0 {
		z = ac
		J = K
		cz = ab
		goto Q
	}
	eX = m.G1
	if K != 0 {
		goto X
	}
	cF = 1
Y:
	if cF == 0 {
		aG = ac
		ae = K
		af = ab
		ag = y
		ah = o
		ai = r
		goto g
	}
	cG = ac
	bf = K
	bg = ab
Z:
	eY = m.G1
	if eY == 0 {
		goto aa
	}
	cJ = cG
	cK = bf
	cL = y
	s = o
	cM = r
ab:
	cN = cJ
	bh = cK
	cO = bg
	t = cL
	u = cM
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = m.G1
	if e2 == 0 {
		goto ad
	}
	az = cN
	k = cO
ae:
	e3 = m.G1
	if e3 == 0 {
		goto af
	}
	bl = az
	bm = bh
ag:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(as == 3) != 0 {
		goto ah
	}
	aA = bl
ai:
	fa = m.G1
	if fa == 0 {
		goto aj
	}
	c5 = aA
	c6 = bm
	c7 = k
	c8 = t
ak:
	N = c5
	v = c6
	w = c7
	n = c8
a:
	fk = m.G1
	if fk == 0 {
		goto al
	}
	bp = N
	bq = u
am:
	fl = m.G1
	if fl == 0 {
		O = bp
		A = v
		B = w
		p = g
		C = n
		D = s
		E = bq
		F = j
		goto b
	}
	aF = bp
	br = v
	bs = w
	bt = n
	bu = bq
an:
	fm = m.G1
	if fm == 0 {
		goto ao
	}
	db = aF
ap:
	aG = db
	ae = br
	af = bs
	ag = bt
	ah = s
	ai = bu
g:
	fn = m.G1
	if fn == 0 {
		goto aq
	}
	de = aG
	df = g
ar:
	O = de
	A = ae
	B = af
	p = df
	C = ag
	D = ah
	E = ai
	F = j
b:
	fo = m.G1
	if fo == 0 {
		goto as
	}
	aI = O
	aJ = A
	aK = B
	aL = p
	aM = C
	aN = D
	aO = E
	aP = F
h:
	fq = m.G1
	if fq == 0 {
		goto at
	}
au:
	fr = m.G1
	if fr != 0 {
		goto av
	}
	di = 0
aw:
	aj = c
	ak = di
c:
	fs = m.G1
	if fs == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 60
	dn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	du = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = do
	P = dC
	bw = dp
	Q = dq
	bx = dr
	by = ds
	bz = dt
	aX = du
	bA = dv
	bB = dw
	bC = dx
	al = dy
	aY = dz
	bD = dA
	bE = dB
	goto m
d:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = aW
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aU
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = j
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 60
	m.StepsLeft = b
	return 0
n:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bF = dJ
	goto o
p:
	dL = m.G0
	bG = dL - 96
	m.G0 = bG
	dM = *(*int32)(unsafe.Add(a, uint32(P)))
	am = base.B2i32(dM != 1)
	R = bG
	an = 0
	goto q
r:
	if am != 0 {
		aj = R
		ak = an
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 0 < a0 {
		goto ay
	}
	bV = am
	bW = aX
	bX = al
	bY = aY
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	dT = base.B2i32(a5 == 0)
	if a5 == 0 {
		aj = R
		ak = an
		goto c
	}
	bZ = dT
	b0 = bV
	b1 = a5
	b2 = bW
	b3 = Q + 8
	b4 = a0
	b5 = bX
	b6 = bY
	b7 = aZ
	goto s
ay:
	bH = Q + 8
	a1 = 0
	bI = al
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(bH+a1<<4)))
	dP = base.B2i32(a2 == 0)
	if a2 == 0 {
		S = dP
		G = bI
		goto e
	}
	q = a2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bJ = base.B2i32(a3&532480 == 0)
	if a3&532480 == 0 {
		goto aC
	}
	bK = 0
	bL = base.B2i32(a3&524288 == bK)
	if bL == bK {
		goto aD
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bM = base.B2i32(ao != 114)
	if ao != 114 {
		bR = ao
		ap = bM
		goto i
	}
	bN = ao
	bO = bM
	bP = q + 12
aE:
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ != 0 {
		q = bQ
		goto aB
	}
	S = bN
	G = bO
e:
	a4 = a1 + 1
	if a0 != a4 {
		a1 = a4
		bI = G
		goto aA
	}
	bV = S
	bW = a4
	bX = G
	bY = bH
	goto az
i:
	bS = bR&255 - 168
	switch bS {
	case 0, 2:
		goto aF
	default:
		S = bS
		G = ap
		goto e
	}
aC:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bR = dR
	ap = bJ
	goto i
aD:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bN = bL
	bO = bJ
	bP = dQ + 8
	goto aE
aF:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bU = base.B2i32(aZ != bT)
	if aZ != bT {
		S = bU
		G = ap
		goto e
	}
	dS = int32(*(*int16)(unsafe.Add(a, uint32(q)+32)))
	if 0 <= dS {
		S = bU
		G = ap
		goto e
	}
	aj = R
	ak = 1
	goto c
u:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	at = base.B2i32(dV == 0)
	goto v
w:
	if at != 0 {
		aI = at
		aJ = T
		aK = U
		aL = aq
		aM = V
		aN = W
		aO = X
		aP = Y
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if b9 != 0 {
		aI = b9
		aJ = T
		aK = U
		aL = aq
		aM = V
		aN = W
		aO = X
		aP = Y
		goto h
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	au = dX
	goto x
y:
	if au != 0 {
		ca = 0
		goto z
	}
	O = au
	A = T
	B = U
	p = 0
	C = V
	D = W
	E = X
	F = Y
	goto b
B:
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 8589934592
	d1 = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+25)) = uint16(d1)
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ch)+32)))
	cj = g << 1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(cj+d2))))
	cl = 65535
	i = ck
	ba = cl
	x = ch
	y = ci
	o = base.B2i32(ci == ck&cl)
	j = cj
	goto C
D:
	if o != 0 {
		Z = i
		I = ba
		aa = x
		goto f
	}
	if 0 <= i {
		goto aG
	}
	d8 = base.B2i32(i != -2)
	if i != -2 {
		Z = d8
		I = i
		aa = x
		goto f
	}
	d9 = 65534
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(d)+40))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+g<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eb
	cn = g << 2
	ec = *(*int32)(unsafe.Add(a, uint32(d)+32))
	co = *(*int32)(unsafe.Add(a, uint32(cn+ec)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = co
	bb = co
	av = cn
	goto E
aG:
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+i*12)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(d5)
	cm = g << 2
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d7 = *(*int32)(unsafe.Add(a, uint32(cm+d6)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d7
	Z = i
	I = i
	aa = cm
	goto f
F:
	ee = m.G1
	if ee == 2 {
		goto aH
	}
	H = c
aI:
	el = m.G1
	if el == 2 {
		goto aJ
	}
	cq = 0
aK:
	es = m.G1
	if es == 0 {
		goto aL
	}
aM:
	ev = m.G1
	cr = 0
	if base.B2i32(ev == cr)|base.B2i32(cq == cr) != 0 {
		goto aN
	}
	cs = H
aO:
	ey = m.G1
	if ey == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eJ = m.G1
	if eJ == 1 {
		aQ = bb
		aR = av
		aS = x
		aT = y
		aU = o
		aV = r
		aW = 0
		goto d
	}
	bc = cu
	goto G
aH:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	H = ek
	goto aI
aQ:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ct = 4
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + ct
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = H
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + ct
	cu = 0
	goto j
aJ:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	cq = er
	goto aK
aL:
	et = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.StepsLeft = b - 1
	eu = Fn3193(m, et)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(H)+24)) = uint8(eu)
	goto aM
aN:
	m.StepsLeft = b - 1
	ew = Fn3368(m, H)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto aQ
	}
	cs = ew
	goto aO
aP:
	cu = cs
	goto j
I:
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(I)
	goto J
K:
	m.StepsLeft = b - 1
	eN = Fn3368(m, c)
	a = m.M
	b = m.StepsLeft
	cv = 1
	eO = m.G1
	if eO == cv {
		aQ = Z
		aR = I
		aS = aa
		aT = y
		aU = o
		aV = r
		aW = cv
		goto d
	}
	cw = eN
	goto L
M:
	ax = cx
	goto N
O:
	if ax != 0 {
		cG = aw
		bf = ax
		bg = bd
		goto Z
	}
	cy = 0
	goto P
R:
	fC = *(*int64)(unsafe.Add(a, uint32(z)+32))
	cA = base.B2i32(fC != 0)
	if cA == 0 {
		goto aR
	}
	cC = J
	cD = cA
aS:
	K = cC
	ab = cD
	goto S
aR:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	be = eS & 2
	if be != 0 {
		aG = z
		ae = J
		af = be
		ag = y
		ah = o
		ai = r
		goto g
	}
	if J != 0 {
		goto aT
	}
	cB = z
aU:
	cC = cB
	cD = be
	goto aS
aT:
	cB = J
	goto aU
T:
	m.StepsLeft = b - 1
	eU = Fn3368(m, c)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		aQ = z
		aR = K
		aS = ab
		aT = y
		aU = o
		aV = r
		aW = 2
		goto d
	}
	ac = eU
	goto U
V:
	cE = eW
	goto W
X:
	cF = eX
	goto Y
aa:
	ay = *(*int32)(unsafe.Add(a, uint32(a8)))
	eZ = base.B2i32(ay <= 0)
	if ay <= 0 {
		O = eZ
		A = bf
		B = bg
		p = g
		C = ay
		D = o
		E = r
		F = j
		goto b
	}
	cH = g << 2
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cI = cH + e0
	e1 = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = cI
	cK = cH
	cL = ay
	s = e1
	cM = 0
	goto ab
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(a9+u<<4)))
	az = base.B2i32(cP == 0)
	k = cP
	goto ae
af:
	if az != 0 {
		N = az
		v = bh
		w = k
		n = t
		goto a
	}
	l = k
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cQ&532480 == 0 {
		goto aW
	}
	cR = 0
	cS = base.B2i32(cQ&524288 == cR)
	if cS == cR {
		goto aX
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bi != 114 {
		cV = bi
		goto k
	}
	cT = bi
	cU = l + 12
aY:
	bj = *(*int32)(unsafe.Add(a, uint32(cU)))
	if bj != 0 {
		l = bj
		goto aV
	}
	N = bj
	v = cT
	w = k
	n = t
	goto a
k:
	cW = cV&255 - 168
	switch cW {
	case 0, 2:
		goto aZ
	default:
		N = l
		v = cW
		w = k
		n = t
		goto a
	}
aW:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cV = e5
	goto k
aX:
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cT = cS
	cU = e4 + 8
	goto aY
aZ:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(l)+32)))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(j+e6))))
	bk = base.B2i32(cX != cY)
	if cX != cY {
		N = l
		v = bk
		w = k
		n = t
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	c0 = base.B2i32(ar != cZ)
	if ar != cZ {
		N = c0
		v = bk
		w = k
		n = t
		goto a
	}
	bl = c0
	bm = bk
	goto ag
ah:
	m.StepsLeft = b - 1
	e8 = Fn2528(m, a6, k)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		aQ = bl
		aR = bm
		aS = k
		aT = t
		aU = s
		aV = u
		aW = 3
		goto d
	}
	aA = e8
	goto ai
aj:
	if aA != 0 {
		goto a0
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a6)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	c1 = fc
a1:
	fd = *(*int32)(unsafe.Add(a, uint32(c1)))
	aB = fd
	aC = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if L == ad {
		goto a3
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[19]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[19]))))
	fi = base.B2i32(c2 != c3)
	if c2 != c3 {
		goto a4
	}
a5:
	c4 = 1
	aB = aB + c4
	aC = aC + c4
	goto a2
a0:
	c1 = aA
	goto a1
a4:
	fj = *(*int32)(unsafe.Add(a, uint32(a8)))
	c5 = aB
	c6 = aC
	c7 = fi
	c8 = fj
	goto ak
a3:
	if L != 0 {
		goto a5
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(j+fe))))
	ff = base.B2i32(aD < 0)
	if aD < 0 {
		aF = aD
		br = ff
		bs = L
		bt = ad
		bu = u
		goto an
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bn+aD*12)+4)))
	bo = fh & 15
	if bo != 0 {
		aG = bo
		ae = bn
		af = L
		ag = ad
		ah = s
		ai = u
		goto g
	}
	O = bo
	A = bn
	B = L
	p = g
	C = ad
	D = s
	E = u
	F = j
	goto b
al:
	aE = u + 1
	c9 = base.B2i32(aE < n)
	if aE < n {
		cN = c9
		bh = v
		cO = w
		t = n
		u = aE
		goto ac
	}
	bp = c9
	bq = aE
	goto am
ao:
	da = base.B2i32(aF != -1)
	if aF != -1 {
		O = da
		A = br
		B = bs
		p = g
		C = bt
		D = s
		E = bu
		F = j
		goto b
	}
	db = da
	goto ap
aq:
	aH = g + 1
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	dd = base.B2i32(uint32(aH) < uint32(dc))
	if uint32(aH) < uint32(dc) {
		cb = dd
		cc = ae
		cd = af
		g = aH
		ce = ag
		cf = ah
		r = ai
		cg = j
		goto A
	}
	de = dd
	df = aH
	goto ar
as:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	fp = base.B2i32(p != dg)
	if p != dg {
		aI = fp
		aJ = A
		aK = B
		aL = p
		aM = C
		aN = D
		aO = E
		aP = F
		goto h
	}
	aj = c
	ak = 1
	goto c
at:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dh != 0 {
		b8 = aI
		T = aJ
		d = dh
		U = aK
		aq = aL
		V = aM
		W = aN
		X = aO
		Y = aP
		goto t
	}
	goto au
av:
	di = a9
	goto aw
ax:
	m.G0 = aj + 96
	m.StepsLeft = b
	return ak
}
func Fn3693(m *base.Module, l0 int32) int32 {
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
	cE = Fn3696(m, t, d)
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
	dj = Fn3697(m, c)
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
	dr = Fn2313(m, an)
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
	Fn2322(m, v, e)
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
	dE = Fn2323(m, e)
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
	Fn2333(m, f, 7)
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
	en = Fn2336(m, au)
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
	er = Fn2286(m, 25208608, N)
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
func Fn3719(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cm, cn, co, cp, cq, v, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, w, r, aS, bq, I, P, E, br, Z, F, cB, cC, cD, cE, cF int32
	var cG, cH, d, cI, cJ, bs, cK, cL, aT, Q, cM, ak, cN, bt, cO, cP int32
	var aa, cQ, cR, c, cS, aU, cT, cU, bu, cV, cW, cX, R, cY, cZ, x int32
	var c0, c1, c2, q, c3, aV, aW, aX, c4, bv, al, aY, aZ, c5, bw, bx int32
	var S, ab, a0, by, bz, c6, bA, T, U, c7, c8, am, c9, da, an, db int32
	var dc, dd, a1, de, df, bB, dg, dh, bC, bD, bE, bF, a2, di, dj, ao int32
	var dk, dl, dm, dn, bG, ac, a3, do, bH, ap, bI, bJ, bK, bL, bM, aq int32
	var ar, as, at, dp, dq, au, dr, ds, av, dt, du, dv, a4, dw, dx, bN int32
	var dy, dz, bO, bP, bQ, bR, a5, dA, dB, aw, dC, dD, ax, a6, ay, az int32
	var aA, dE, dF, ad, dG, dH, dI, bS, dJ, bT, bU, a7, y, z, aB, A int32
	var B, dK, dL, K, dM, bV, dN, dO, V, dP, aC, dQ, bW, aD, J, dR int32
	var bX, dS, dT, G, dU, bY, dV, ae, L, dW, dX, dY, dZ, d0, aE, d1 int32
	var a8, d2, d3, d4, d5, d6, bZ, d7, d8, s, aF, d9, ea, eb, ec, ed int32
	var ee, ef, b0, eg, eh, aG, b1, ei, ej, b2, aH, ek, b3, el, a9, ba int32
	var bb, em, b4, en, eo, b5, ep, eq, er, es, et, eu, ev, ew, b6, ex int32
	var ey, ez, bc, eA, aI, eB, b7, aJ, aK, eC, eD, eE, bd, eF, be, af int32
	var aL, ag, eG, eH, eI, aM, eJ, bf, bg, aN, ah, eK, eL, H, N, eM int32
	var b8, eN, eO, eP, ai, eQ, eR, eS, W, eT, bh, eU, eV, eW, eX, bi int32
	var eY, eZ, e0, e1, e2, b9, e3, e4, t, aO, e5, e6, e7, e8, e9, fa int32
	var fb, ca, fc, fd, aP, cb, fe, ff, cc, aQ, fg, cd, fh, bj, bk, bl int32
	var fi, ce, fj, fk, cf, fl, fm, fn, fo, fp, fq, fr, fs, cg, ft, fu int32
	var fv, bm, fw, ch, bn, bo, aR, bp, fx, ci, fy, fz, X, fA, e, f int32
	var g, h, i, j, k, l, n, o, fB, fC, fD, fE, fF, fG, C, fH int32
	var fI, fJ int32
	var fK, O, cj, Y, aj, ck, fL, u, fM, cl, p int64
	_, _, _, _, _ = df, dg, dx, dy, fy
	D = 0
	cm = m.G1
	if cm == 2 {
		goto j
	}
	w = l0
	O = l1
	r = l2
	aS = D
	bq = D
	I = D
	P = D
	E = D
	br = D
	Z = D
	F = D
k:
	cB = m.G1
	if cB == 2 {
		goto l
	}
	d = D
m:
	cI = m.G1
	if cI == 0 {
		goto n
	}
	aT = bq
	Q = br
o:
	cM = m.G1
	if cM == 0 {
		goto p
	}
	ak = aT
q:
	cN = m.G1
	bt = 0
	if base.B2i32(cN == bt)|base.B2i32(d == bt) != 0 {
		goto r
	}
	aa = aS
s:
	cQ = m.G1
	if cQ == 0 {
		goto t
	}
	c = ak
u:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	bu = aa
w:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	R = bu
y:
	cY = m.G1
	if cY == 0 {
		goto z
	}
	x = Z
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	q = P
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
	al = w
	Y = O
	aY = R
	aZ = I
E:
	c5 = m.G1
	if c5 == 0 {
		goto F
	}
	bw = al
	bx = aY
G:
	S = bw
	ab = bx
	a0 = aZ
	by = E
	bz = F
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	T = by
	U = bz
J:
	c7 = m.G1
	if c7 == 0 {
		goto K
	}
	am = a0
L:
	c9 = m.G1
	if c9 == 0 {
		goto M
	}
	an = am
N:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	a1 = an
P:
	de = m.G1
	if de == 0 {
		goto Q
	}
	bD = a1
	bE = U
R:
	bF = bD
	a2 = bE
S:
	di = m.G1
	if di == 0 {
		goto T
	}
	ao = bF
U:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	dm = m.G1
	if dm == 0 {
		goto X
	}
	bG = ao
Y:
	ac = bG
	a3 = a2
Z:
	do = m.G1
	if do == 0 {
		goto aa
	}
	bJ = S
	bK = ab
	bL = T
ab:
	bM = bJ
	aq = bK
	ar = ac
	as = bL
	at = a3
ac:
	dp = m.G1
	if dp == 0 {
		goto ad
	}
	au = bM
ae:
	dr = m.G1
	if dr == 0 {
		goto af
	}
	av = au
ag:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 5) != 0 {
		goto ah
	}
	a4 = av
ai:
	dw = m.G1
	if dw == 0 {
		goto aj
	}
	bP = a4
	bQ = aq
ak:
	bR = bP
	a5 = bQ
al:
	dA = m.G1
	if dA == 0 {
		goto am
	}
	aw = bR
an:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 6) != 0 {
		goto ao
	}
ap:
	ax = aw
	aj = Y
	a6 = a5
	ay = ar
	az = as
	aA = at
e:
	dE = m.G1
	if dE == 0 {
		goto aq
	}
	ad = a6
ar:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
	bS = ax
at:
	dJ = m.G1
	if ad != 0 {
		goto au
	}
	bT = 1
av:
	if bT == 0 {
		X = ad
		goto b
	}
	bU = bS
	ck = aj
	a7 = ad
	y = ay
	z = q
	aB = az
	A = x
	B = aA
aw:
	dK = m.G1
	if dK == 0 {
		goto ax
	}
	K = bU
	u = ck
ay:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 8) != 0 {
		goto az
	}
	V = a7
aA:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	aC = r
aC:
	dQ = m.G1
	if dQ == 0 {
		goto aD
	}
	aD = aC
	J = aB
aE:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 9) != 0 {
		goto aF
	}
	G = K
aG:
	dU = m.G1
	if dU == 0 {
		goto aH
	}
	ae = aD
	L = V
aI:
	dW = m.G1
	if dW == 0 {
		goto aJ
	}
aK:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(d == 10) != 0 {
		goto aL
	}
aM:
	dZ = m.G1
	if dZ == 0 {
		goto aN
	}
	aE = ae
aO:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 11) != 0 {
		goto aP
	}
	aI = L
aQ:
	eB = m.G1
	if aI != 0 {
		goto aR
	}
	b7 = 1
aS:
	if b7 == 0 {
		X = aI
		goto b
	}
	aJ = aE
	aK = aI
aT:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 12) != 0 {
		goto aU
	}
	bd = G
aV:
	eF = m.G1
	if eF == 0 {
		bf = bd
		bg = aJ
		aN = aK
		ah = J
		goto f
	}
	be = bd
	af = aJ
	aL = aK
	ag = J
aW:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 13) != 0 {
		goto aX
	}
	aM = be
aY:
	eJ = m.G1
	if eJ == 0 {
		goto aZ
	}
	bf = aM
	bg = af
	aN = aL
	ah = ag
f:
	eK = m.G1
	if eK == 0 {
		goto a0
	}
	H = bf
	N = bg
a1:
	eM = m.G1
	if N != 0 {
		goto a2
	}
	b8 = 1
a3:
	if b8 != 0 {
		goto a4
	}
a5:
	eP = m.G1
	if eP != 0 {
		goto a6
	}
	ai = 0
a7:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(d == 15) != 0 {
		goto a8
	}
	W = ah
a9:
	eT = m.G1
	if eT == 0 {
		goto ba
	}
bb:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 16) != 0 {
		goto bc
	}
	ch = ai
bd:
	bn = H
	bo = N
	aR = ch
	bp = W
g:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 17) != 0 {
		goto be
	}
bf:
	X = aR
b:
	fA = m.G1
	if fA == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 48
	cq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(v)+40))
	cA = *(*int32)(unsafe.Add(a, uint32(v)+44))
	fK = *(*int64)(unsafe.Add(a, uint32(v)+4))
	w = cr
	O = fK
	r = cs
	aS = cu
	bq = ct
	I = cv
	P = cw
	E = cx
	br = cy
	Z = cz
	F = cA
	goto k
a:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = o
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = n
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 48
	m.StepsLeft = b
	return 0
l:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	d = cH
	goto m
n:
	cJ = m.G0
	bs = cJ - 16
	m.G0 = bs
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+56))
	aT = cL
	Q = bs
	goto o
p:
	if aT != 0 {
		*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 0
		ak = Q + 12
		goto q
	}
	X = 0
	goto b
r:
	m.StepsLeft = b - 1
	cO = Fn3692(m, w, 7, ak)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		e = w
		p = O
		f = r
		g = aS
		h = ak
		i = I
		j = P
		k = E
		l = Z
		n = F
		o = 0
		goto a
	}
	aa = cO
	goto s
t:
	if aa != 0 {
		X = aa
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c = cR
	goto u
v:
	aU = 1
	m.StepsLeft = b - 1
	cT = Fn2455(m, c, aU, O)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == aU {
		e = w
		p = O
		f = r
		g = aa
		h = c
		i = I
		j = P
		k = E
		l = Z
		n = F
		o = aU
		goto a
	}
	bu = cT
	goto w
x:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+40))
	R = base.B2i32(cX == 0)
	goto y
z:
	if R != 0 {
		bU = w
		ck = O
		a7 = R
		y = I
		z = P
		aB = E
		A = Z
		B = F
		goto aw
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = cZ
	goto A
B:
	m.StepsLeft = b - 1
	c1 = Fn3711(m, x)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		e = w
		p = O
		f = r
		g = R
		h = c
		i = I
		j = P
		k = E
		l = x
		n = F
		o = 2
		goto a
	}
	q = c1
	goto C
D:
	if q == 0 {
		goto bh
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = 1
	aX = aV - aW
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	cj = *(*int64)(unsafe.Add(a, uint32(q)+16))
	c4 = base.B2i32(aW < aV)
	if aW < aV {
		ax = c4
		aj = cj
		a6 = aX
		ay = I
		az = E
		aA = F
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)+28))
	al = base.B2i32(bv <= 0)
	Y = cj
	aY = aX
	aZ = bv
	goto E
bh:
	ax = w
	aj = 0
	a6 = R
	ay = I
	az = E
	aA = F
	goto e
F:
	if al != 0 {
		bM = al
		aq = aY
		ar = aZ
		as = E
		at = F
		goto ac
	}
	bw = q + 40
	bx = 0
	goto G
I:
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	T = bA
	U = base.B2i32(bA == 0)
	goto J
K:
	if U != 0 {
		ac = a0
		a3 = U
		goto Z
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[12]))
	am = base.B2i32(c8 == 0)
	goto L
M:
	if am != 0 {
		bF = am
		a2 = U
		goto S
	}
	da = *(*int32)(unsafe.Add(a, _consts[13]))
	an = da
	goto N
O:
	m.StepsLeft = b - 1
	dc = m.T0[an].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		e = S
		p = Y
		f = r
		g = ab
		h = c
		i = an
		j = q
		k = T
		l = x
		n = U
		o = 3
		goto a
	}
	a1 = dc
	goto P
Q:
	df = 28480744
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bB - a1
	dg = 28480780
	dh = *(*int32)(unsafe.Add(a, _consts[15]))
	bC = dh - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bC
	bD = bC
	bE = bB
	goto R
T:
	dj = *(*int32)(unsafe.Add(a, _consts[16]))
	ao = dj
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		e = S
		p = Y
		f = r
		g = ab
		h = c
		i = ao
		j = q
		k = T
		l = x
		n = a2
		o = 4
		goto a
	}
	goto W
X:
	dn = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bG = dn
	goto Y
aa:
	bH = S + 12
	ap = ab + 1
	bI = base.B2i32(ap < ac)
	if ap < ac {
		S = bH
		ab = ap
		a0 = ac
		by = bI
		bz = a3
		goto H
	}
	bJ = bH
	bK = ap
	bL = bI
	goto ab
ad:
	dq = *(*int32)(unsafe.Add(a, _consts[12]))
	au = base.B2i32(dq == 0)
	goto ae
af:
	if au != 0 {
		bR = au
		a5 = aq
		goto al
	}
	ds = *(*int32)(unsafe.Add(a, _consts[13]))
	av = ds
	goto ag
ah:
	m.StepsLeft = b - 1
	du = m.T0[av].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		e = av
		p = Y
		f = r
		g = aq
		h = c
		i = ar
		j = q
		k = as
		l = x
		n = at
		o = 5
		goto a
	}
	a4 = du
	goto ai
aj:
	dx = 28480744
	bN = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bN - a4
	dy = 28480780
	dz = *(*int32)(unsafe.Add(a, _consts[15]))
	bO = dz - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bO
	bP = bO
	bQ = bN
	goto ak
am:
	dB = *(*int32)(unsafe.Add(a, _consts[16]))
	aw = dB
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		e = aw
		p = Y
		f = r
		g = a5
		h = c
		i = ar
		j = q
		k = as
		l = x
		n = at
		o = 6
		goto a
	}
	goto ap
aq:
	dF = *(*int32)(unsafe.Add(a, uint32(x)+44))
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = 0
	ad = dF
	goto ar
as:
	m.StepsLeft = b - 1
	dH = Fn2455(m, c, 3, aj)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		e = ax
		p = aj
		f = r
		g = ad
		h = c
		i = ay
		j = q
		k = az
		l = x
		n = aA
		o = 7
		goto a
	}
	bS = dH
	goto at
au:
	bT = dJ
	goto av
ax:
	fL = int64(*(*int32)(unsafe.Add(a, uint32(r)+4)))
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	K = dL
	u = fL
	goto ay
az:
	bV = 1
	m.StepsLeft = b - 1
	dN = Fn2452(m, c, bV)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bV {
		e = K
		p = u
		f = r
		g = a7
		h = c
		i = y
		j = z
		k = aB
		l = A
		n = B
		o = 8
		goto a
	}
	V = dN
	goto aA
aB:
	if V != 0 {
		X = V
		goto b
	}
	aC = base.B2i32(K == 0)
	goto aC
aD:
	if aC != 0 {
		be = K
		af = aC
		aL = V
		ag = aB
		goto aW
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aD = bW + 40
	J = bW
	goto aE
aF:
	bX = 0
	m.StepsLeft = b - 1
	dS = Fn2329(m, aD, K, u, bX, bX)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		e = K
		p = u
		f = aD
		g = V
		h = c
		i = y
		j = z
		k = J
		l = A
		n = B
		o = 9
		goto a
	}
	G = dS
	goto aG
aH:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+80)))
	*(*uint8)(unsafe.Add(a, uint32(J)+58)) = uint8(dV)
	ae = base.B2i32(G == 0)
	L = bY
	goto aI
aJ:
	if ae != 0 {
		aJ = ae
		aK = L
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = G
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2333(m, L, G)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		e = G
		p = u
		f = ae
		g = L
		h = c
		i = y
		j = z
		k = J
		l = A
		n = B
		o = 10
		goto a
	}
	goto aM
aN:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = d0
	goto aO
aP:
	a8 = 0
	d2 = m.G1
	if d2 == 2 {
		goto bi
	}
	s = aE
	aF = G
bj:
	d9 = m.G1
	if d9 == 2 {
		goto bk
	}
	b0 = a8
bl:
	eg = m.G1
	if eg == 0 {
		goto bm
	}
	aG = a8
	b1 = a8
bn:
	ei = m.G1
	if ei == 0 {
		goto bo
	}
	bb = aF
bp:
	em = m.G1
	b4 = 0
	if base.B2i32(em == b4)|base.B2i32(b0 == b4) != 0 {
		goto bq
	}
br:
	eo = m.G1
	if eo == 0 {
		goto bs
	}
	b5 = bb
bt:
	ep = m.G1
	if ep == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eA = m.G1
	if eA == 1 {
		e = G
		p = u
		f = aE
		g = L
		h = c
		i = y
		j = z
		k = J
		l = A
		n = B
		o = 11
		goto a
	}
	aI = bc
	goto aQ
bi:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 8
	d6 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	s = d7
	aF = d8
	goto bj
bv:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = s
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = bb
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	bc = 0
	goto c
bk:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	b0 = ef
	goto bl
bm:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+83)))
	aG = eh
	b1 = base.B2i32(aF == 3082)
	goto bn
bo:
	if b1|aG&255 == 0 {
		b5 = aF
		goto bt
	}
	ej = base.B2i32(aG&255 == 0)
	if aG&255 == 0 {
		ba = ej
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+220))
	if b2 != 0 {
		ba = b2
		goto h
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(s)+320)) = aH
	*(*uint8)(unsafe.Add(a, uint32(s)+83)) = uint8(aH)
	ek = *(*int32)(unsafe.Add(a, uint32(s)+328))
	b3 = ek - 1
	*(*int32)(unsafe.Add(a, uint32(s)+328)) = b3
	if b3 == aH {
		goto bw
	}
	a9 = aH
bx:
	*(*uint16)(unsafe.Add(a, uint32(s)+332)) = uint16(a9)
	ba = a9
h:
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = 7
	bb = ba
	goto bp
bw:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(s)+334)))
	a9 = el
	goto bx
bq:
	m.StepsLeft = b - 1
	Fn2333(m, s, 7)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bv
	}
	goto br
bs:
	bc = 7
	goto c
bu:
	eq = *(*int32)(unsafe.Add(a, uint32(s)+72))
	bc = b5 & eq
	goto c
aR:
	b7 = eB
	goto aS
aU:
	m.StepsLeft = b - 1
	eD = Fn2313(m, c)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		e = G
		p = u
		f = aJ
		g = aK
		h = c
		i = y
		j = z
		k = J
		l = A
		n = B
		o = 12
		goto a
	}
	bd = eD
	goto aV
aX:
	m.StepsLeft = b - 1
	eH = Fn2313(m, c)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		e = be
		p = u
		f = af
		g = aL
		h = c
		i = y
		j = z
		k = ag
		l = A
		n = B
		o = 13
		goto a
	}
	aM = eH
	goto aY
aZ:
	if c != 0 {
		bf = aM
		bg = af
		aN = aL
		ah = ag
		goto f
	}
	bn = aM
	bo = af
	aR = 0
	bp = ag
	goto g
a0:
	fM = *(*int64)(unsafe.Add(a, uint32(c)+136))
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	H = eL
	N = base.B2i32(fM <= 0)
	goto a1
a2:
	b8 = eM
	goto a3
a4:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 14) != 0 {
		goto by
	}
bz:
	goto a5
by:
	m.StepsLeft = b - 1
	Fn2322(m, H, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		e = H
		p = u
		f = N
		g = aN
		h = c
		i = y
		j = z
		k = ah
		l = A
		n = B
		o = 14
		goto a
	}
	goto bz
a6:
	ai = aN
	goto a7
a8:
	m.StepsLeft = b - 1
	eR = Fn2323(m, c)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		e = H
		p = u
		f = N
		g = ai
		h = c
		i = y
		j = z
		k = ah
		l = A
		n = B
		o = 15
		goto a
	}
	W = eR
	goto a9
ba:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(eU)
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cl
	eV = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(eV)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bh
	if W == bh {
		goto bA
	}
bB:
	goto bb
bA:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(H)+83)))
	if eW == 0 {
		bn = H
		bo = N
		aR = ai
		bp = W
		goto g
	}
	goto bB
bc:
	bi = 0
	eY = m.G1
	if eY == 2 {
		goto bC
	}
	t = H
	aO = W
bD:
	e5 = m.G1
	if e5 == 2 {
		goto bE
	}
	ca = bi
bF:
	fc = m.G1
	if fc == 0 {
		goto bG
	}
	aP = bi
	cb = bi
bH:
	fe = m.G1
	if fe == 0 {
		goto bI
	}
	bl = aO
bJ:
	fi = m.G1
	ce = 0
	if base.B2i32(fi == ce)|base.B2i32(ca == ce) != 0 {
		goto bK
	}
bL:
	fk = m.G1
	if fk == 0 {
		goto bM
	}
	cf = bl
bN:
	fl = m.G1
	if fl == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fw = m.G1
	if fw == 1 {
		e = H
		p = u
		f = N
		g = ai
		h = c
		i = y
		j = z
		k = W
		l = A
		n = B
		o = 16
		goto a
	}
	ch = bm
	goto bd
bC:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	e4 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	t = e3
	aO = e4
	goto bD
bP:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = t
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = bl
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	bm = 0
	goto d
bE:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	ca = fb
	goto bF
bG:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(t)+83)))
	aP = fd
	cb = base.B2i32(aO == 3082)
	goto bH
bI:
	if cb|aP&255 == 0 {
		cf = aO
		goto bN
	}
	ff = base.B2i32(aP&255 == 0)
	if aP&255 == 0 {
		bk = ff
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)+220))
	if cc != 0 {
		bk = cc
		goto i
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(t)+320)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(t)+83)) = uint8(aQ)
	fg = *(*int32)(unsafe.Add(a, uint32(t)+328))
	cd = fg - 1
	*(*int32)(unsafe.Add(a, uint32(t)+328)) = cd
	if cd == aQ {
		goto bQ
	}
	bj = aQ
bR:
	*(*uint16)(unsafe.Add(a, uint32(t)+332)) = uint16(bj)
	bk = bj
i:
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = 7
	bl = bk
	goto bJ
bQ:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(t)+334)))
	bj = fh
	goto bR
bK:
	m.StepsLeft = b - 1
	Fn2333(m, t, 7)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bP
	}
	goto bL
bM:
	bm = 7
	goto d
bO:
	fm = *(*int32)(unsafe.Add(a, uint32(t)+72))
	bm = cf & fm
	goto d
be:
	ci = 1
	m.StepsLeft = b - 1
	fy = Fn2452(m, c, ci)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == ci {
		e = bn
		p = u
		f = bo
		g = aR
		h = c
		i = y
		j = z
		k = bp
		l = A
		n = B
		o = 17
		goto a
	}
	goto bf
bg:
	m.G0 = Q + 16
	m.StepsLeft = b
	return X
}
func Fn3762(m *base.Module, l0 int32) {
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
	cg = *(*int32)(unsafe.Add(a, _consts[12]))
	T = base.B2i32(cg == 0)
	goto o
p:
	if T != 0 {
		a4 = T
		az = E
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, _consts[13]))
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
	cn = 28480744
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = a0 - ay
	co = 28480780
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	a1 = cp - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = a1
	a2 = a1
	a3 = a0
	goto u
w:
	cr = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn3763(m, F)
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
	Fn3764(m, v)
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
	cF = Fn2503(m, G)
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
	Fn3763(m, H)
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
	Fn3764(m, x)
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
	cW = Fn2503(m, I)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = base.B2i32(c1 == 0)
	goto a5
a6:
	if ac != 0 {
		bs = ac
		aG = J
		goto bc
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	c8 = 28480744
	bo = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bo - aF
	c9 = 28480780
	da = *(*int32)(unsafe.Add(a, _consts[15]))
	bp = da - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bp
	bq = bp
	br = bo
	goto bb
bd:
	dc = *(*int32)(unsafe.Add(a, _consts[16]))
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
	dg = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = base.B2i32(dg == bu)
	goto bj
bk:
	if ag != 0 {
		bz = ag
		ai = af
		goto bq
	}
	di = *(*int32)(unsafe.Add(a, _consts[13]))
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
	dn = 28480744
	bv = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bv - aH
	do = 28480780
	dp = *(*int32)(unsafe.Add(a, _consts[15]))
	bw = dp - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bw
	bx = bw
	by = bv
	goto bp
br:
	dr = *(*int32)(unsafe.Add(a, _consts[16]))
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
	dA = *(*int32)(unsafe.Add(a, _consts[12]))
	am = base.B2i32(dA == 0)
	goto ah
ai:
	if am != 0 {
		bK = am
		goto ao
	}
	dC = *(*int32)(unsafe.Add(a, _consts[13]))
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
	dH = 28480744
	dI = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = dI - aO
	dJ = 28480780
	dK = *(*int32)(unsafe.Add(a, _consts[15]))
	bI = dK - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bI
	bJ = bI
	goto an
ap:
	dM = *(*int32)(unsafe.Add(a, _consts[16]))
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
	dR = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = base.B2i32(dR == 0)
	goto ay
az:
	if aq != 0 {
		bP = aq
		bQ = ap
		goto aF
	}
	dT = *(*int32)(unsafe.Add(a, _consts[13]))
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
	dY = 28480744
	dZ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = dZ - aQ
	d0 = 28480780
	d1 = *(*int32)(unsafe.Add(a, _consts[15]))
	bN = d1 - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bN
	bO = bN
	goto aE
aG:
	d3 = *(*int32)(unsafe.Add(a, _consts[16]))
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
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dC = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn5050(m, an, 25227590, b3)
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
	b4 = 28506492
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
	a6 = 28506496
	goto m
bl:
	a6 = 28506500
	goto m
G:
	m.StepsLeft = b - 1
	Fn4413(m, V, x, 0)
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
	ca = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bc = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn5196(m, S)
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
	ch = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bk = 25224137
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
	Fn5078(m, bk, aG)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bz
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5081(m)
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
	eu = *(*int32)(unsafe.Add(a, _consts[23]))
	aH = eu
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5050(m, aH, 25227590, 0)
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
	eQ = Fn8375(m, aI, 3999, bt, bt)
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
	bv = *(*int32)(unsafe.Add(a, _consts[21]))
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
	cC = *(*int32)(unsafe.Add(a, _consts[22]))
	cD = *(*int32)(unsafe.Add(a, _consts[21]))
	if cD != 0 {
		aR = cD
		goto q
	}
	m.StepsLeft = b - 1
	cE = Fn11107(m)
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
	cL = *(*int32)(unsafe.Add(a, _consts[21]))
	if cL != 0 {
		bC = cL
		goto r
	}
	m.StepsLeft = b - 1
	cM = Fn11107(m)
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
	Fn11451(m, bD, aT, bE, bE, aQ)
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
	fQ = Fn4402(m, d)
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
	fX = Fn4400(m, d)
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
	f2 = Fn4402(m, d)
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
	Fn5620(m, d, z)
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
	Fn10574(m, c)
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
	gi = Fn4400(m, c)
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
	gl = *(*int32)(unsafe.Add(a, _consts[21]))
	if base.B2i32(gl == 0)&p != 0 {
		goto bX
	}
bY:
	al = base.B2i32(w == 0)
	goto bb
bX:
	F = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn10066(m, F, c7)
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
	Fn10048(m, F+40)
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
	Fn4413(m, c, x, da)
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
	Fn5620(m, d, c)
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
	Fn4413(m, c, x, 0)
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
func Fn4558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, hm, hn, ho, hp, hq, q, hr, hs, ht, hu, hv, hw, hx, hy, hz int32
	var hA, o, l, D, d9, ea, eb, F, cr, cs, n, hB, hC, hD, hE, hF int32
	var hG, hH, p, hI, hJ, ec, hK, aZ, hL, a0, hM, ed, a1, hN, ct, R int32
	var ee, ef, eg, eh, cu, ei, ej, ek, cv, el, em, hO, ai, en, eo, cw int32
	var c, aj, hP, ep, eq, a2, hQ, er, S, hR, hS, hT, hU, hV, G, hW int32
	var hX, hY, hZ, h0, h1, h2, cx, ak, cy, es, et, a3, a4, h3, h4, h5 int32
	var h6, h7, h8, h9, a5, ia, ib, eu, a6, a7, ic, id, a8, ie, ev, ew int32
	var ig, ih, al, ii, ex, a9, ij, ey, ik, ez, il, H, im, eA, in, eB int32
	var cz, cA, io, ip, iq, cB, ir, cC, cD, cE, cF, cG, is, it, iu, iv int32
	var iw, ix, I, iy, iz, iA, eC, iB, eD, eE, A, iC, T, U, eF, eG int32
	var cH, eH, eI, iD, eJ, eK, eL, eM, ba, bb, am, bc, iE, eN, iF, bd int32
	var be, iG, cI, iH, iI, bf, iJ, eO, eP, iK, e, f, cJ, eQ, cK, an int32
	var cL, cM, iL, iM, iN, eR, eS, cN, iO, bg, eT, cO, iP, iQ, iR, eU int32
	var iS, eV, eW, eX, ao, cP, cQ, iT, iU, iV, eY, eZ, cR, iW, bh, e0 int32
	var ap, iX, iY, e1, iZ, cS, e2, cT, i0, e3, i1, e4, e5, i2, cU, e6 int32
	var e7, aq, cV, cW, i3, i4, i5, e8, e9, cX, i6, bi, fa, cY, i7, i8 int32
	var i9, fb, ja, fc, fd, fe, cZ, bj, c0, jb, jc, jd, ff, fg, c1, je int32
	var bk, jf, fh, jg, bl, bm, c2, fi, fj, ar, J, d, bn, jh, fk, ji int32
	var jj, jk, jl, jm, c3, jn, jo, V, fl, jp, jq, jr, js, jt, ju, jv int32
	var as, jw, jx, bo, jy, fm, jz, fn, fo, jA, jB, c4, jC, K, jD, jE int32
	var at, jF, fp, jG, fq, jH, jI, jJ, jK, c5, jL, bp, jM, jN, jO, fr int32
	var jP, bq, br, bs, jQ, jR, jS, jT, jU, jV, c6, jW, jX, jY, bt, jZ int32
	var k, j0, j1, fs, ft, W, L, B, j2, fu, j3, bu, bv, j4, fv, j5 int32
	var j6, bw, j7, bx, au, j8, fw, fx, g, h, c7, fy, c8, av, c9, da int32
	var j9, ka, kb, fz, fA, db, kc, by, fB, dc, kd, ke, kf, fC, kg, fD int32
	var fE, fF, aw, dd, de, kh, ki, kj, fG, fH, df, kk, bz, fI, ax, kl int32
	var km, fJ, kn, dg, fK, dh, ko, fL, kp, fM, fN, kq, di, fO, fP, ay int32
	var dj, dk, kr, ks, kt, fQ, fR, dl, ku, bA, fS, dm, kv, kw, kx, fT int32
	var ky, fU, fV, fW, dn, bB, do, kz, kA, kB, fX, fY, dp, kC, bC, kD int32
	var fZ, kE, bD, bE, az, kF, f0, kG, bF, kH, bG, kI, f1, bH, kJ, dq int32
	var X, f2, f3, f4, f5, dr, f6, f7, f8, ds, f9, ga, kK, aA, bI, gb int32
	var gc, dt, aB, kL, gd, du, ge, gf, dv, aC, E, aD, kM, i, j, dw int32
	var gg, dx, aE, dy, dz, kN, kO, kP, gh, gi, dA, kQ, bJ, gj, dB, kR int32
	var kS, kT, gk, kU, gl, gm, gn, aF, dC, dD, kV, kW, kX, gp, gq, dE int32
	var kY, bK, gr, aG, kZ, k0, gs, k1, dF, gt, dG, k2, gu, k3, gv, gw int32
	var k4, dH, gx, gy, aH, dI, dJ, k5, k6, k7, gz, gA, dK, k8, bL, gB int32
	var dL, k9, la, lb, gC, lc, gD, gE, gF, dM, bM, dN, ld, le, lf, gG int32
	var gH, dO, lg, bN, lh, gI, li, bO, bP, bQ, lj, gJ, lk, dP, ll, gK int32
	var lm, ln, lo, lp, lq, dQ, lr, ls, Y, gL, lt, lu, lv, lw, lx, ly int32
	var lz, aI, lA, lB, bR, lC, gM, lD, gN, gO, lE, lF, dR, lG, N, lH int32
	var lI, aJ, lJ, gP, lK, gQ, lL, lM, lN, lO, dS, lP, bS, lQ, lR, lS int32
	var gR, lT, bT, bU, bV, lU, lV, lW, lX, lY, lZ, dT, l3, l4, l5, bW int32
	var l6, gS, l7, gT, l8, gU, gV, bX, Z, aa, l9, gW, ma, bY, bZ, mb int32
	var mc, md, b0, me, b1, gX, b2, b3, b4, mf, mg, b5, mh, gY, mi, mj int32
	var b6, mk, dU, b7, aK, b8, b9, ml, gZ, mm, mn, mo, mp, mq, dV, mr int32
	var ms, ab, g0, mt, mu, mv, mw, mx, my, mz, aL, mA, mB, ca, mC, g1 int32
	var mD, g2, g3, mE, mF, dW, mG, O, mH, mI, aM, mJ, g4, mK, g5, mL int32
	var mM, mN, mO, dX, mP, cb, mQ, mR, mS, g6, mT, cc, cd, ce, mU, mV int32
	var mW, mX, mY, mZ, dY, m0, m1, m2, cf, m3, cg, m4, g7, m5, m6, m7 int32
	var m8, m9, dZ, na, nb, nc, ch, aN, g8, nd, ne, nf, ng, nh, ni, nj int32
	var ci, nk, nl, d0, nm, g9, nn, no, aO, np, nq, ha, nr, d1, ns, nt int32
	var nu, hb, nv, d2, d3, d4, nw, nx, ny, nz, nA, nB, d5, nC, nD, nE int32
	var hc, nF, d6, nG, nH, hd, ac, aP, aQ, aR, aS, aT, aU, nI, aV, he int32
	var nJ, ad, P, Q, ae, af, ag, ah, nK, nL, cj, nM, hf, nN, nO, hg int32
	var nP, ck, nQ, d7, nR, d8, hh, nS, hi, nT, r, s, t, u, v, w int32
	var x, y, nU, nV, nW, nX, nY, nZ, z, n0, n1, n2 int32
	var n3, aW, n4, cl, hj, cm, n5, aX, n6, cn, hk, co, n7, aY, n8, cp float64
	var hl, cq float64
	C = 0
	hm = m.G1
	if hm == 2 {
		goto aa
	}
	o = l0
	l = l1
	D = l2
	d9 = C
	ea = C
	eb = C
	F = C
	cr = C
	cs = C
	n = C
ab:
	hB = m.G1
	if hB == 2 {
		goto ac
	}
	p = C
ad:
	hI = m.G1
	if hI == 0 {
		goto ae
	}
	cw = d9
	c = ea
	aj = eb
af:
	hP = m.G1
	if hP == 0 {
		goto ag
	}
	a2 = cw
ah:
	hQ = m.G1
	er = 0
	if base.B2i32(hQ == er)|base.B2i32(p == er) != 0 {
		goto ai
	}
	eD = aj
aj:
	eE = a2
	A = eD
ak:
	iC = m.G1
	if iC == 0 {
		goto al
	}
	ba = o
	bb = eE
	am = cr
	bc = cs
am:
	iE = m.G1
	if iE == 0 {
		goto an
	}
	bd = ba
	be = bb
ao:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(p == 1) != 0 {
		goto ap
	}
	bf = be
aq:
	iJ = m.G1
	if iJ == 0 {
		goto ar
	}
	eO = bd
	eP = bf
as:
	iK = m.G1
	if iK == 0 {
		goto at
	}
	ar = eO
	J = eP
	d = am
	bn = bc
au:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(p == 2) != 0 {
		goto av
	}
	k = A
aw:
	j0 = m.G1
	if j0 == 0 {
		goto ax
	}
	W = ar
	L = F
	B = bn
ay:
	j2 = m.G1
	if j2 == 0 {
		goto az
	}
	bu = W
	bv = J
aA:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(p == 3) != 0 {
		goto aB
	}
	bw = bv
aC:
	j7 = m.G1
	if j7 == 0 {
		goto aD
	}
	bx = bu
	au = bw
aE:
	j8 = m.G1
	if j8 == 0 {
		goto aF
	}
	dt = bx
	aB = au
aG:
	kL = m.G1
	if kL == 0 {
		goto aH
	}
	dv = dt
	aC = L
	E = B
	aD = n
aI:
	kM = m.G1
	if kM == 0 {
		goto aJ
	}
	dP = dv
aK:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(p == 4) != 0 {
		goto aL
	}
	gS = aD
aM:
	l7 = m.G1
	if l7 == 0 {
		goto aN
	}
	gU = dP
	gV = aC
aO:
	bX = gU
	Z = gV
	aa = gS
aP:
	l9 = m.G1
	if l9 == 0 {
		goto aQ
	}
	bY = bX
	bZ = aB
aR:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(p == 5) != 0 {
		goto aS
	}
	b0 = bZ
aT:
	me = m.G1
	if me == 0 {
		goto aU
	}
	b1 = bY
	gX = b0
	b2 = Z
	b3 = E
	b4 = aa
aV:
	mf = m.G1
	if mf == 0 {
		goto aW
	}
	b5 = gX
aX:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(p == 6) != 0 {
		goto aY
	}
	b6 = b5
aZ:
	mk = m.G1
	if mk == 0 {
		goto a0
	}
	dU = b1
	b7 = b6
	aK = b2
	b8 = b3
	b9 = b4
a1:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(p == 7) != 0 {
		goto a2
	}
	cg = dU
a3:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(p == 8) != 0 {
		goto a4
	}
	d6 = cg
a5:
	nG = m.G1
	if nG == 0 {
		goto a6
	}
	hd = d6
a7:
	ac = hd
	aP = b7
	aQ = k
	aR = aK
	aS = d
	aT = b8
	aU = b9
c:
	nI = m.G1
	if nI == 0 {
		goto a8
	}
	ad = ac
	P = aP
	Q = aQ
	ae = aR
	af = aS
	ag = aT
	ah = aU
b:
	nK = m.G1
	if nK == 0 {
		goto a9
	}
	cj = ad
ba:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(p == 9) != 0 {
		goto bb
	}
	hg = cj
bc:
	nP = m.G1
	if nP == 0 {
		goto bd
	}
be:
	ck = P
t:
	nQ = m.G1
	if nQ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 40
	hq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(q)))
	hs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(q)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(q)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(q)+28))
	hy = *(*int32)(unsafe.Add(a, uint32(q)+32))
	hz = *(*int32)(unsafe.Add(a, uint32(q)+36))
	hA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	o = hr
	l = hA
	D = hs
	d9 = ht
	ea = hu
	eb = hv
	F = hw
	cr = hx
	cs = hy
	n = hz
	goto ab
a:
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = y
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY + 4
	nZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = x
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 40
	m.StepsLeft = b
	return 0
ac:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	p = hH
	goto ad
ae:
	hJ = m.G0
	ec = hJ - 16
	m.G0 = ec
	if o&3 == 0 {
		R = o
		goto d
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if hK == 0 {
		goto bg
	}
	aZ = o + 1
	if aZ&3 == 0 {
		R = aZ
		goto d
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if hL == 0 {
		ai = aZ
		goto e
	}
	a0 = o + 2
	if a0&3 == 0 {
		R = a0
		goto d
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if hM == 0 {
		ai = a0
		goto e
	}
	ed = 3
	a1 = o + ed
	if a1&ed == 0 {
		R = a1
		goto d
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if hN == 0 {
		ai = a1
		goto e
	}
	ct = o + 4
	if ct&3 != 0 {
		ai = ct
		goto e
	}
	R = ct
d:
	ee = R - 5
	ef = R - 4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = 4
	eh = ee + eg
	cu = ef + eg
	ei = *(*int32)(unsafe.Add(a, uint32(cu)))
	ej = -2139062144
	if (16843008-ei|ei)&ej == ej {
		ee = eh
		ef = cu
		goto bh
	}
	ek = eh
	cv = cu
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = 1
	em = ek + el
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if hO != 0 {
		ek = em
		cv = cv + el
		goto bi
	}
	ai = em
e:
	en = ai - o
bj:
	eo = en + 1
	cw = base.B2i32(1023 < uint32(eo))
	c = ec
	aj = eo
	goto af
bg:
	en = 0
	goto bj
ag:
	if cw != 0 {
		a2 = c + 4
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	ep = (aj + 15) & -16
	eq = c - ep
	m.G0 = eq
	eE = ep
	A = eq
	goto ak
ai:
	S = 0
	hR = m.G1
	if hR == 2 {
		goto bk
	}
	cx = a2
	ak = aj
	cy = S
	es = S
	et = S
	a3 = S
	a4 = S
bl:
	h3 = m.G1
	if h3 == 2 {
		goto bm
	}
	a5 = S
bn:
	ia = m.G1
	if ia == 0 {
		goto bo
	}
	a6 = es
	a7 = et
bp:
	ic = m.G1
	if ic == 0 {
		goto bq
	}
	a8 = cx
br:
	ie = m.G1
	ev = 0
	if base.B2i32(ie == ev)|base.B2i32(a5 == ev) != 0 {
		goto bs
	}
bt:
	ih = m.G1
	if ih == 0 {
		goto bu
	}
	al = a8
bv:
	ii = m.G1
	if ii == 0 {
		goto bw
	}
	a9 = a6
bx:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(a5 == 1) != 0 {
		goto by
	}
	H = a9
bz:
	im = m.G1
	if im == 0 {
		goto bA
	}
	cz = a3
	cA = a4
bB:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(a5 == 2) != 0 {
		goto bC
	}
	cB = al
bD:
	ir = m.G1
	if ir == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	iB = m.G1
	if iB == 1 {
		r = o
		s = a2
		t = aj
		u = F
		v = cr
		w = cs
		x = n
		y = 0
		goto a
	}
	eD = eC
	goto aj
bk:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 28
	hV = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(G)))
	hX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	h2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cx = hW
	ak = h2
	cy = hX
	es = hY
	et = hZ
	a3 = h0
	a4 = h1
	goto bl
u:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = cG
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cE
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = cF
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 28
	eC = 0
	goto I
bm:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	a5 = h9
	goto bn
bo:
	ib = m.G0
	eu = ib - 16
	m.G0 = eu
	a6 = base.B2i32(0 <= ak)
	a7 = eu
	goto bp
bq:
	if a6 != 0 {
		al = cx
		goto bv
	}
	id = *(*int32)(unsafe.Add(a, _consts[24]))
	a8 = id
	goto br
bs:
	ew = 0
	m.StepsLeft = b - 1
	Fn5050(m, a8, 25356822, ew)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		cC = a8
		cD = a6
		cE = a3
		cF = a4
		cG = ew
		goto u
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.StepsLeft = b - 1
	ex = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ex
	a9 = ex
	goto bx
by:
	ey = 0
	m.StepsLeft = b - 1
	ik = Fn5612(m, a9, ey, 32794, 1610612736, ey, 16)
	a = m.M
	b = m.StepsLeft
	ez = 1
	il = m.G1
	if il == ez {
		cC = al
		cD = a9
		cE = a3
		cF = a4
		cG = ez
		goto u
	}
	H = ik
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5622(m, H)
	a = m.M
	b = m.StepsLeft
	eA = H + 12
	in = 0
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(in)
	eB = H + 4
	*(*int64)(unsafe.Add(a, uint32(eB))) = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = H
	cz = eA
	cA = eB
	goto bB
bC:
	m.StepsLeft = b - 1
	ip = Fn5789(m, ak)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		cC = al
		cD = H
		cE = cz
		cF = cA
		cG = 2
		goto u
	}
	cB = ip
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(cy)
	m.G0 = a7 + 16
	eC = cB
	goto I
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	T = o
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(5 <= uint32(U-9))&base.B2i32(U != 32) == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	eF = U - 43
	switch eF {
	case 0, 2:
		goto bH
	default:
	}
	eJ = T
	eK = U
	eL = 3
	eM = eF
bI:
	ba = eJ
	bb = eK&255 - 73
	am = eL
	bc = eM
	goto am
bG:
	T = T + 1
	goto bF
bH:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(U)
	eG = 1
	cH = T + eG
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cH
	eH = A + eG
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eH
	if U == 45 {
		goto bJ
	}
	eI = 3
bK:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	eJ = cH
	eK = iD
	eL = eI
	eM = eH
	goto bI
bJ:
	eI = -1
	goto bK
an:
	switch bb {
	case 0, 1, 32, 33:
	default:
		eO = ba
		eP = bb
		goto as
	}
	eN = ba + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eN
	iF = *(*int32)(unsafe.Add(a, _consts[25]))
	bd = eN
	be = iF
	goto ao
ap:
	cI = 1
	m.StepsLeft = b - 1
	iH = Fn4483(m, be, cI, am)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == cI {
		r = bd
		s = be
		t = A
		u = F
		v = am
		w = bc
		x = n
		y = cI
		goto a
	}
	bf = iH
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	ac = bd
	aP = bf
	aQ = A
	aR = F
	aS = am
	aT = bc
	aU = n
	goto c
at:
	e = c + 12
	f = c + 8
	cJ = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if cK != 46 {
		goto bL
	}
bM:
	iP = *(*int32)(unsafe.Add(a, uint32(f)))
	iQ = 46
	*(*uint8)(unsafe.Add(a, uint32(iP))) = uint8(iQ)
	iR = *(*int32)(unsafe.Add(a, uint32(e)))
	eU = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = iR + eU
	iS = *(*int32)(unsafe.Add(a, uint32(f)))
	eV = iS + eU
	*(*int32)(unsafe.Add(a, uint32(f))) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if uint32((eX-58)&255) < 246 {
		bl = eV
		goto f
	}
	ao = eX
	cP = eW
	cQ = 1
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ao-58)&255) <= 245 {
		goto bO
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(ao)
	iU = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = iU + 1
	iV = *(*int32)(unsafe.Add(a, uint32(e)))
	eY = iV
	eZ = 0
bP:
	cR = eY + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	ao = iW
	cP = cR
	cQ = eZ
	goto bN
v:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(fj)
	ar = c2
	J = fj
	d = fi
	bn = e
	goto au
g:
	c2 = bm
	goto v
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = bl - 1
	bm = cJ
	goto g
w:
	jg = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = jg
	goto f
x:
	if ap&223 != 69 {
		cY = ap
		goto y
	}
	iX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(ap)
	iY = *(*int32)(unsafe.Add(a, uint32(e)))
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = iY + e1
	iZ = *(*int32)(unsafe.Add(a, uint32(f)))
	cS = iZ + e1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	switch cT - 43 {
	case 0, 2:
		goto bQ
	default:
		cU = cT
		e6 = e2
		e7 = cS
	}
bR:
	if uint32((cU-58)&255) < 246 {
		bl = e7
		goto f
	}
	aq = cU
	cV = e6
	cW = 1
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aq-58)&255) <= 245 {
		goto bT
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(i3))) = uint8(aq)
	i4 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i4 + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(e)))
	e8 = i5
	e9 = 0
bU:
	cX = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	aq = i6
	cV = cX
	cW = e9
	goto bS
bL:
	if uint32((cK-58)&255) < 246 {
		bm = cJ
		goto g
	}
	an = cK
	cL = eQ
	cM = 1
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((an-58)&255) <= 245 {
		goto bW
	}
	iL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(an)
	iM = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = iM + 1
	iN = *(*int32)(unsafe.Add(a, uint32(e)))
	eR = iN
	eS = 0
bX:
	cN = eR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	an = iO
	cL = cN
	cM = eS
	goto bV
J:
	if cO&255 != 46 {
		ap = cO
		goto x
	}
	goto bM
K:
	bg = cL - 1
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if eT == 95 {
		bg = bg - 1
		goto bY
	}
	cO = eT
	goto J
bZ:
	if cM == 0 {
		cO = an
		goto J
	}
	goto K
bW:
	if an&255 != 95 {
		goto bZ
	}
	if cM == 0 {
		eR = cL
		eS = 1
		goto bX
	}
	if l == 0 {
		goto K
	}
	bm = cJ
	goto g
L:
	bh = cP - 1
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if e0 == 95 {
		bh = bh - 1
		goto b0
	}
	ap = e0
	goto x
b1:
	if l != 0 {
		goto w
	}
	goto L
b2:
	if cQ == 0 {
		ap = ao
		goto x
	}
	goto L
bO:
	if ao&255 != 95 {
		goto b2
	}
	if cQ != 0 {
		goto b1
	}
	eY = cP
	eZ = 1
	goto bP
y:
	if cY&255 != 47 {
		goto b3
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(f)))
	i8 = 47
	*(*uint8)(unsafe.Add(a, uint32(i7))) = uint8(i8)
	i9 = *(*int32)(unsafe.Add(a, uint32(e)))
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i9 + fb
	ja = *(*int32)(unsafe.Add(a, uint32(f)))
	fc = ja + fb
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if uint32((fe-58)&255) < 246 {
		bl = fc
		goto f
	}
	cZ = fd
	bj = fe
	c0 = 1
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bj-58)&255) <= 245 {
		goto b5
	}
	jb = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(jb))) = uint8(bj)
	jc = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = jc + 1
	jd = *(*int32)(unsafe.Add(a, uint32(e)))
	ff = jd
	fg = 0
b6:
	c1 = ff + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	cZ = c1
	bj = je
	c0 = fg
	goto b4
bQ:
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cT)
	i0 = *(*int32)(unsafe.Add(a, uint32(e)))
	e3 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i0 + e3
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	e4 = i1 + e3
	*(*int32)(unsafe.Add(a, uint32(f))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	cU = i2
	e6 = e5
	e7 = e4
	goto bR
M:
	bi = cV - 1
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if fa == 95 {
		bi = bi - 1
		goto b7
	}
	cY = fa
	goto y
b8:
	if cW == 0 {
		cY = aq
		goto y
	}
	goto M
bT:
	if aq&255 != 95 {
		goto b8
	}
	if cW == 0 {
		e8 = cV
		e9 = 1
		goto bU
	}
	if l == 0 {
		goto M
	}
	goto w
b3:
	c2 = 1
	goto v
N:
	bk = cZ - 1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	fh = 1
	if jf == 95 {
		bk = bk - fh
		goto b9
	}
	bm = fh
	goto g
ca:
	if l != 0 {
		goto w
	}
	goto N
cb:
	if c0 != 0 {
		goto N
	}
	c2 = 1
	goto v
b5:
	if bj&255 != 95 {
		goto cb
	}
	if c0 != 0 {
		goto ca
	}
	ff = cZ
	fg = 1
	goto b6
av:
	fk = 0
	ji = m.G1
	if ji == 2 {
		goto cc
	}
	V = A
	fl = fk
	aW = float64(0)
cd:
	jp = m.G1
	if jp == 2 {
		goto ce
	}
	as = fk
cf:
	jw = m.G1
	if jw == 0 {
		goto cg
	}
	bo = fl
ch:
	jy = m.G1
	fm = 0
	if bo&base.B2i32(jy == fm) == fm {
		goto ci
	}
	K = V
cj:
	jD = m.G1
	if jD == 0 {
		goto ck
	}
	at = bo
cl:
	jF = m.G1
	fp = 0
	if at&base.B2i32(jF == fp) == fp {
		goto cm
	}
	bp = K
	hj = aW
cn:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(as == 3) != 0 {
		goto co
	}
	fr = bp
cp:
	jP = m.G1
	if jP == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jZ = m.G1
	if jZ == 1 {
		r = ar
		s = J
		t = A
		u = F
		v = d
		w = bn
		x = n
		y = 2
		goto a
	}
	k = bt
	goto aw
cc:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 16
	jm = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(c3)))
	n3 = *(*float64)(unsafe.Add(a, uint32(c3)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	V = jn
	fl = jo
	aW = n3
	goto cd
i:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = bs
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bq
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = br
	*(*float64)(unsafe.Add(a, uint32(c6)+8)) = cm
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 16
	bt = 0
	goto h
ce:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	as = jv
	goto cf
cg:
	m.StepsLeft = b - 1
	jx = Fn12682(m, V, 47)
	a = m.M
	b = m.StepsLeft
	bo = base.B2i32(jx == 0)
	goto ch
ci:
	jz = m.G1
	fn = 0
	if base.B2i32(jz == fn)|base.B2i32(as == fn) != 0 {
		goto cr
	}
	c4 = V
cs:
	jC = m.G1
	if jC == 0 {
		goto ct
	}
	K = c4
	goto cj
cr:
	fo = 0
	m.StepsLeft = b - 1
	jA = Fn8688(m, V, fo)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		bq = V
		br = bo
		cm = aW
		bs = fo
		goto i
	}
	c4 = jA
	goto cs
ct:
	bt = c4
	goto h
ck:
	m.StepsLeft = b - 1
	jE = Fn12697(m, K, 25319034)
	a = m.M
	b = m.StepsLeft
	at = base.B2i32(jE == 0)
	goto cl
cm:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(as == 1) != 0 {
		goto cu
	}
	cl = aW
cv:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(as == 2) != 0 {
		goto cw
	}
	c5 = K
cx:
	jL = m.G1
	if jL == 0 {
		goto cy
	}
	bp = c5
	hj = cl
	goto cn
cu:
	m.StepsLeft = b - 1
	n4 = Fn7650(m, K, 0)
	a = m.M
	b = m.StepsLeft
	fq = 1
	jH = m.G1
	if jH == fq {
		bq = K
		br = at
		cm = aW
		bs = fq
		goto i
	}
	cl = n4
	goto cv
cw:
	m.StepsLeft = b - 1
	jJ = Fn7405(m, cl)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		bq = K
		br = at
		cm = cl
		bs = 2
		goto i
	}
	c5 = jJ
	goto cx
cy:
	bt = c5
	goto h
co:
	m.StepsLeft = b - 1
	jN = Fn4221(m, bp, 10, 0)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		bq = bp
		br = at
		cm = hj
		bs = 3
		goto i
	}
	fr = jN
	goto cp
cq:
	bt = fr
	goto h
ax:
	j1 = base.B2i32(ar == 0)
	if ar == 0 {
		ad = j1
		P = J
		Q = k
		ae = F
		af = d
		ag = bn
		ah = n
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	W = fs
	L = ft
	B = ft - 43
	goto ay
az:
	switch B {
	case 0, 2:
		dt = W
		aB = J
		goto aG
	default:
		b1 = W
		gX = J
		b2 = L
		b3 = B
		b4 = n
		goto aV
	case 21:
		bx = W
		au = J
		goto aE
	case 30, 31, 62, 63:
	}
	fu = W + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fu
	j3 = *(*int32)(unsafe.Add(a, _consts[25]))
	bu = fu
	bv = j3
	goto aA
aB:
	fv = 1
	m.StepsLeft = b - 1
	j5 = Fn4483(m, bv, fv, k)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == fv {
		r = bu
		s = bv
		t = k
		u = L
		v = d
		w = B
		x = n
		y = 3
		goto a
	}
	bw = j5
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	ac = bu
	aP = bw
	aQ = k
	aR = L
	aS = d
	aT = B
	aU = n
	goto c
aF:
	fw = bx + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fw
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	switch fx - 43 {
	case 0, 2:
		goto cz
	default:
	}
cA:
	g = c + 12
	h = c + 8
	c7 = 0
	fy = *(*int32)(unsafe.Add(a, uint32(g)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if c8 != 46 {
		goto cB
	}
cC:
	kd = *(*int32)(unsafe.Add(a, uint32(h)))
	ke = 46
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(ke)
	kf = *(*int32)(unsafe.Add(a, uint32(g)))
	fC = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = kf + fC
	kg = *(*int32)(unsafe.Add(a, uint32(h)))
	fD = kg + fC
	*(*int32)(unsafe.Add(a, uint32(h))) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if uint32((fF-58)&255) < 246 {
		bD = fD
		goto j
	}
	aw = fF
	dd = fE
	de = 1
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aw-58)&255) <= 245 {
		goto cE
	}
	kh = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(kh))) = uint8(aw)
	ki = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ki + 1
	kj = *(*int32)(unsafe.Add(a, uint32(g)))
	fG = kj
	fH = 0
cF:
	df = fG + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = df
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	aw = kk
	dd = df
	de = fH
	goto cD
cz:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 1
	goto cA
z:
	kF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(f0)
	if d&3 == f0 {
		X = d
		goto k
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if kG == 0 {
		goto cG
	}
	bF = d + 1
	if bF&3 == 0 {
		X = bF
		goto k
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if kH == 0 {
		aA = bF
		goto l
	}
	bG = d + 2
	if bG&3 == 0 {
		X = bG
		goto k
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if kI == 0 {
		aA = bG
		goto l
	}
	f1 = 3
	bH = d + f1
	if bH&f1 == 0 {
		X = bH
		goto k
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if kJ == 0 {
		aA = bH
		goto l
	}
	dq = d + 4
	if dq&3 != 0 {
		aA = dq
		goto l
	}
	X = dq
k:
	f2 = X - 5
	f3 = X - 4
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = 4
	f5 = f2 + f4
	dr = f3 + f4
	f6 = *(*int32)(unsafe.Add(a, uint32(dr)))
	f7 = -2139062144
	if (16843008-f6|f6)&f7 == f7 {
		f2 = f5
		f3 = dr
		goto cH
	}
	f8 = f5
	ds = dr
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = 1
	ga = f8 + f9
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if kK != 0 {
		f8 = ga
		ds = ds + f9
		goto cI
	}
	aA = ga
l:
	bI = aA - d
cJ:
	if bI == 0 {
		ad = bI
		P = au
		Q = k
		ae = az
		af = d
		ag = B
		ah = n
		goto b
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bI+d-1))))
	gc = base.B2i32(246 <= uint32((gb-58)&255))
	if 246 <= uint32((gb-58)&255) {
		dU = gc
		b7 = au
		aK = az
		b8 = B
		b9 = n
		goto a1
	}
	ad = gc
	P = au
	Q = k
	ae = az
	af = d
	ag = B
	ah = n
	goto b
m:
	az = bE
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = bD - 1
	bE = c7
	goto m
A:
	kE = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = kE
	goto j
B:
	if ax&223 != 69 {
		dm = ax
		goto C
	}
	kl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(kl))) = uint8(ax)
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	fJ = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = km + fJ
	kn = *(*int32)(unsafe.Add(a, uint32(h)))
	dg = kn + fJ
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	fK = *(*int32)(unsafe.Add(a, uint32(g)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	switch dh - 43 {
	case 0, 2:
		goto cK
	default:
		di = dh
		fO = fK
		fP = dg
	}
cL:
	if uint32((di-58)&255) < 246 {
		bD = fP
		goto j
	}
	ay = di
	dj = fO
	dk = 1
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ay-58)&255) <= 245 {
		goto cN
	}
	kr = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(kr))) = uint8(ay)
	ks = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ks + 1
	kt = *(*int32)(unsafe.Add(a, uint32(g)))
	fQ = kt
	fR = 0
cO:
	dl = fQ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	ay = ku
	dj = dl
	dk = fR
	goto cM
cB:
	if uint32((c8-58)&255) < 246 {
		bE = c7
		goto m
	}
	av = c8
	c9 = fy
	da = 1
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((av-58)&255) <= 245 {
		goto cQ
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(j9))) = uint8(av)
	ka = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ka + 1
	kb = *(*int32)(unsafe.Add(a, uint32(g)))
	fz = kb
	fA = 0
cR:
	db = fz + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = db
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	av = kc
	c9 = db
	da = fA
	goto cP
O:
	if dc&255 != 46 {
		ax = dc
		goto B
	}
	goto cC
P:
	by = c9 - 1
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if fB == 95 {
		by = by - 1
		goto cS
	}
	dc = fB
	goto O
cT:
	if da == 0 {
		dc = av
		goto O
	}
	goto P
cQ:
	if av&255 != 95 {
		goto cT
	}
	if da == 0 {
		fz = c9
		fA = 1
		goto cR
	}
	if l == 0 {
		goto P
	}
	bE = c7
	goto m
Q:
	bz = dd - 1
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if fI == 95 {
		bz = bz - 1
		goto cU
	}
	ax = fI
	goto B
cV:
	if l != 0 {
		goto A
	}
	goto Q
cW:
	if de == 0 {
		ax = aw
		goto B
	}
	goto Q
cE:
	if aw&255 != 95 {
		goto cW
	}
	if de != 0 {
		goto cV
	}
	fG = dd
	fH = 1
	goto cF
C:
	if dm&255 != 47 {
		goto cX
	}
	kv = *(*int32)(unsafe.Add(a, uint32(h)))
	kw = 47
	*(*uint8)(unsafe.Add(a, uint32(kv))) = uint8(kw)
	kx = *(*int32)(unsafe.Add(a, uint32(g)))
	fT = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = kx + fT
	ky = *(*int32)(unsafe.Add(a, uint32(h)))
	fU = ky + fT
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	if uint32((fW-58)&255) < 246 {
		bD = fU
		goto j
	}
	dn = fV
	bB = fW
	do = 1
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bB-58)&255) <= 245 {
		goto cZ
	}
	kz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(kz))) = uint8(bB)
	kA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = kA + 1
	kB = *(*int32)(unsafe.Add(a, uint32(g)))
	fX = kB
	fY = 0
c0:
	dp = fX + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	dn = dp
	bB = kC
	do = fY
	goto cY
cK:
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(dh)
	ko = *(*int32)(unsafe.Add(a, uint32(g)))
	fL = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ko + fL
	kp = *(*int32)(unsafe.Add(a, uint32(h)))
	fM = kp + fL
	*(*int32)(unsafe.Add(a, uint32(h))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(g)))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	di = kq
	fO = fN
	fP = fM
	goto cL
R:
	bA = dj - 1
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if fS == 95 {
		bA = bA - 1
		goto c1
	}
	dm = fS
	goto C
c2:
	if dk == 0 {
		dm = ay
		goto C
	}
	goto R
cN:
	if ay&255 != 95 {
		goto c2
	}
	if dk == 0 {
		fQ = dj
		fR = 1
		goto cO
	}
	if l == 0 {
		goto R
	}
	goto A
cX:
	az = 1
	goto z
S:
	bC = dn - 1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	fZ = 1
	if kD == 95 {
		bC = bC - fZ
		goto c3
	}
	bE = fZ
	goto m
c4:
	if l != 0 {
		goto A
	}
	goto S
c5:
	if do != 0 {
		goto S
	}
	az = 1
	goto z
cZ:
	if bB&255 != 95 {
		goto c5
	}
	if do != 0 {
		goto c4
	}
	fX = dn
	fY = 1
	goto c0
cG:
	bI = 0
	goto cJ
aH:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
	gd = 1
	du = dt + gd
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + gd
	if L == 45 {
		goto c6
	}
	ge = 3
c7:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	dv = du
	aC = gf
	E = gf - 73
	aD = ge
	goto aI
c6:
	ge = -1
	goto c7
aJ:
	switch E {
	case 0, 1, 32, 33:
		bX = dv
		Z = aC
		aa = aD
		goto aP
	default:
	}
	i = c + 12
	j = c + 8
	dw = 0
	gg = *(*int32)(unsafe.Add(a, uint32(i)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	if dx != 46 {
		goto c8
	}
c9:
	kR = *(*int32)(unsafe.Add(a, uint32(j)))
	kS = 46
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(kS)
	kT = *(*int32)(unsafe.Add(a, uint32(i)))
	gk = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = kT + gk
	kU = *(*int32)(unsafe.Add(a, uint32(j)))
	gl = kU + gk
	*(*int32)(unsafe.Add(a, uint32(j))) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(i)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	if uint32((gn-58)&255) < 246 {
		bO = gl
		goto n
	}
	aF = gn
	dC = gm
	dD = 1
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aF-58)&255) <= 245 {
		goto db
	}
	kV = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(kV))) = uint8(aF)
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = kW + 1
	kX = *(*int32)(unsafe.Add(a, uint32(i)))
	gp = kX
	gq = 0
dc:
	dE = gp + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dE
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	aF = kY
	dC = dE
	dD = gq
	goto da
D:
	lj = base.B2i32(bQ == 0)
	if bQ == 0 {
		ad = lj
		P = aB
		Q = k
		ae = aC
		af = d
		ag = E
		ah = aD
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lk = 0
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(lk)
	dP = gJ
	goto aK
o:
	bQ = bP
	goto D
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = bO - 1
	bP = dw
	goto o
E:
	li = *(*int32)(unsafe.Add(a, uint32(j)))
	bO = li
	goto n
F:
	if aG&223 != 69 {
		dL = aG
		goto G
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(kZ))) = uint8(aG)
	k0 = *(*int32)(unsafe.Add(a, uint32(i)))
	gs = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = k0 + gs
	k1 = *(*int32)(unsafe.Add(a, uint32(j)))
	dF = k1 + gs
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	gt = *(*int32)(unsafe.Add(a, uint32(i)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	switch dG - 43 {
	case 0, 2:
		goto dd
	default:
		dH = dG
		gx = gt
		gy = dF
	}
de:
	if uint32((dH-58)&255) < 246 {
		bO = gy
		goto n
	}
	aH = dH
	dI = gx
	dJ = 1
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aH-58)&255) <= 245 {
		goto dg
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(k5))) = uint8(aH)
	k6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k6 + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(i)))
	gz = k7
	gA = 0
dh:
	dK = gz + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	aH = k8
	dI = dK
	dJ = gA
	goto df
c8:
	if uint32((dx-58)&255) < 246 {
		bP = dw
		goto o
	}
	aE = dx
	dy = gg
	dz = 1
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aE-58)&255) <= 245 {
		goto dj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(kN))) = uint8(aE)
	kO = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = kO + 1
	kP = *(*int32)(unsafe.Add(a, uint32(i)))
	gh = kP
	gi = 0
dk:
	dA = gh + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	aE = kQ
	dy = dA
	dz = gi
	goto di
T:
	if dB&255 != 46 {
		aG = dB
		goto F
	}
	goto c9
U:
	bJ = dy - 1
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if gj == 95 {
		bJ = bJ - 1
		goto dl
	}
	dB = gj
	goto T
dm:
	if dz == 0 {
		dB = aE
		goto T
	}
	goto U
dj:
	if aE&255 != 95 {
		goto dm
	}
	if dz == 0 {
		gh = dy
		gi = 1
		goto dk
	}
	if l == 0 {
		goto U
	}
	bP = dw
	goto o
V:
	bK = dC - 1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if gr == 95 {
		bK = bK - 1
		goto dn
	}
	aG = gr
	goto F
do:
	if l != 0 {
		goto E
	}
	goto V
dp:
	if dD == 0 {
		aG = aF
		goto F
	}
	goto V
db:
	if aF&255 != 95 {
		goto dp
	}
	if dD != 0 {
		goto do
	}
	gp = dC
	gq = 1
	goto dc
G:
	if dL&255 != 47 {
		goto dq
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(j)))
	la = 47
	*(*uint8)(unsafe.Add(a, uint32(k9))) = uint8(la)
	lb = *(*int32)(unsafe.Add(a, uint32(i)))
	gC = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = lb + gC
	lc = *(*int32)(unsafe.Add(a, uint32(j)))
	gD = lc + gC
	*(*int32)(unsafe.Add(a, uint32(j))) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(i)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	if uint32((gF-58)&255) < 246 {
		bO = gD
		goto n
	}
	dM = gE
	bM = gF
	dN = 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bM-58)&255) <= 245 {
		goto ds
	}
	ld = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(ld))) = uint8(bM)
	le = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = le + 1
	lf = *(*int32)(unsafe.Add(a, uint32(i)))
	gG = lf
	gH = 0
dt:
	dO = gG + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	dM = dO
	bM = lg
	dN = gH
	goto dr
dd:
	*(*uint8)(unsafe.Add(a, uint32(dF))) = uint8(dG)
	k2 = *(*int32)(unsafe.Add(a, uint32(i)))
	gu = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = k2 + gu
	k3 = *(*int32)(unsafe.Add(a, uint32(j)))
	gv = k3 + gu
	*(*int32)(unsafe.Add(a, uint32(j))) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(i)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	dH = k4
	gx = gw
	gy = gv
	goto de
W:
	bL = dI - 1
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if gB == 95 {
		bL = bL - 1
		goto du
	}
	dL = gB
	goto G
dv:
	if dJ == 0 {
		dL = aH
		goto G
	}
	goto W
dg:
	if aH&255 != 95 {
		goto dv
	}
	if dJ == 0 {
		gz = dI
		gA = 1
		goto dh
	}
	if l == 0 {
		goto W
	}
	goto E
dq:
	bQ = 1
	goto D
X:
	bN = dM - 1
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	gI = 1
	if lh == 95 {
		bN = bN - gI
		goto dw
	}
	bP = gI
	goto o
dx:
	if l != 0 {
		goto E
	}
	goto X
dy:
	if dN != 0 {
		goto X
	}
	bQ = 1
	goto D
ds:
	if bM&255 != 95 {
		goto dy
	}
	if dN != 0 {
		goto dx
	}
	gG = dM
	gH = 1
	goto dt
aL:
	gK = 0
	lm = m.G1
	if lm == 2 {
		goto dz
	}
	Y = d
	gL = gK
	aX = float64(0)
dA:
	lt = m.G1
	if lt == 2 {
		goto dB
	}
	aI = gK
dC:
	lA = m.G1
	if lA == 0 {
		goto dD
	}
	bR = gL
dE:
	lC = m.G1
	gM = 0
	if bR&base.B2i32(lC == gM) == gM {
		goto dF
	}
	N = Y
dG:
	lH = m.G1
	if lH == 0 {
		goto dH
	}
	aJ = bR
dI:
	lJ = m.G1
	gP = 0
	if aJ&base.B2i32(lJ == gP) == gP {
		goto dJ
	}
	bS = N
	hk = aX
dK:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(aI == 3) != 0 {
		goto dL
	}
	gR = bS
dM:
	lT = m.G1
	if lT == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	l6 = m.G1
	if l6 == 1 {
		r = dP
		s = aB
		t = k
		u = aC
		v = d
		w = E
		x = aD
		y = 4
		goto a
	}
	gS = bW
	goto aM
dz:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 16
	lq = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(dQ)))
	n5 = *(*float64)(unsafe.Add(a, uint32(dQ)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	Y = lr
	gL = ls
	aX = n5
	goto dA
q:
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = bV
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 4
	lZ = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bT
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = bU
	*(*float64)(unsafe.Add(a, uint32(dT)+8)) = co
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 16
	bW = 0
	goto p
dB:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	aI = lz
	goto dC
dD:
	m.StepsLeft = b - 1
	lB = Fn12682(m, Y, 47)
	a = m.M
	b = m.StepsLeft
	bR = base.B2i32(lB == 0)
	goto dE
dF:
	lD = m.G1
	gN = 0
	if base.B2i32(lD == gN)|base.B2i32(aI == gN) != 0 {
		goto dO
	}
	dR = Y
dP:
	lG = m.G1
	if lG == 0 {
		goto dQ
	}
	N = dR
	goto dG
dO:
	gO = 0
	m.StepsLeft = b - 1
	lE = Fn8688(m, Y, gO)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		bT = Y
		bU = bR
		co = aX
		bV = gO
		goto q
	}
	dR = lE
	goto dP
dQ:
	bW = dR
	goto p
dH:
	m.StepsLeft = b - 1
	lI = Fn12697(m, N, 25319034)
	a = m.M
	b = m.StepsLeft
	aJ = base.B2i32(lI == 0)
	goto dI
dJ:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(aI == 1) != 0 {
		goto dR
	}
	cn = aX
dS:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(aI == 2) != 0 {
		goto dT
	}
	dS = N
dU:
	lP = m.G1
	if lP == 0 {
		goto dV
	}
	bS = dS
	hk = cn
	goto dK
dR:
	m.StepsLeft = b - 1
	n6 = Fn7650(m, N, 0)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	lL = m.G1
	if lL == gQ {
		bT = N
		bU = aJ
		co = aX
		bV = gQ
		goto q
	}
	cn = n6
	goto dS
dT:
	m.StepsLeft = b - 1
	lN = Fn7405(m, cn)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		bT = N
		bU = aJ
		co = cn
		bV = 2
		goto q
	}
	dS = lN
	goto dU
dV:
	bW = dS
	goto p
dL:
	m.StepsLeft = b - 1
	lR = Fn4221(m, bS, 10, 0)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		bT = bS
		bU = aJ
		co = hk
		bV = 3
		goto q
	}
	gR = lR
	goto dM
dN:
	bW = gR
	goto p
aN:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	gU = gT
	gV = l8
	goto aO
aQ:
	switch Z&255 - 73 {
	case 0, 1, 32, 33:
	default:
		ad = bX
		P = aB
		Q = k
		ae = Z
		af = d
		ag = E
		ah = aa
		goto b
	}
	gW = bX + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gW
	ma = *(*int32)(unsafe.Add(a, _consts[25]))
	bY = gW
	bZ = ma
	goto aR
aS:
	m.StepsLeft = b - 1
	mc = Fn4483(m, bZ, k, aa)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		r = bY
		s = bZ
		t = k
		u = Z
		v = d
		w = E
		x = aa
		y = 5
		goto a
	}
	b0 = mc
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(D))) = b0
	ac = bY
	aP = b0
	aQ = k
	aR = Z
	aS = d
	aT = E
	aU = aa
	goto c
aW:
	mg = *(*int32)(unsafe.Add(a, _consts[25]))
	b5 = mg
	goto aX
aY:
	gY = 1
	m.StepsLeft = b - 1
	mi = Fn4483(m, b5, k, gY)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == gY {
		r = b1
		s = b5
		t = k
		u = b2
		v = d
		w = b3
		x = b4
		y = 6
		goto a
	}
	b6 = mi
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	ac = b1
	aP = b6
	aQ = k
	aR = b2
	aS = d
	aT = b3
	aU = b4
	goto c
a2:
	gZ = 0
	mm = m.G1
	if mm == 2 {
		goto dW
	}
	ab = d
	g0 = gZ
	aY = float64(0)
dX:
	mt = m.G1
	if mt == 2 {
		goto dY
	}
	aL = gZ
dZ:
	mA = m.G1
	if mA == 0 {
		goto d0
	}
	ca = g0
d1:
	mC = m.G1
	g1 = 0
	if ca&base.B2i32(mC == g1) == g1 {
		goto d2
	}
	O = ab
d3:
	mH = m.G1
	if mH == 0 {
		goto d4
	}
	aM = ca
d5:
	mJ = m.G1
	g4 = 0
	if aM&base.B2i32(mJ == g4) == g4 {
		goto d6
	}
	cb = O
	hl = aY
d7:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(aL == 3) != 0 {
		goto d8
	}
	g6 = cb
d9:
	mT = m.G1
	if mT == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m3 = m.G1
	if m3 == 1 {
		r = dU
		s = b7
		t = k
		u = aK
		v = d
		w = b8
		x = b9
		y = 7
		goto a
	}
	cg = cf
	goto a3
dW:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 16
	mq = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(mq)))
	mr = *(*int32)(unsafe.Add(a, uint32(dV)))
	n7 = *(*float64)(unsafe.Add(a, uint32(dV)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	ab = mr
	g0 = ms
	aY = n7
	goto dX
s:
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = ce
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 4
	mZ = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = cc
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = cd
	*(*float64)(unsafe.Add(a, uint32(dY)+8)) = cq
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 16
	cf = 0
	goto r
dY:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 4
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	aL = mz
	goto dZ
d0:
	m.StepsLeft = b - 1
	mB = Fn12682(m, ab, 47)
	a = m.M
	b = m.StepsLeft
	ca = base.B2i32(mB == 0)
	goto d1
d2:
	mD = m.G1
	g2 = 0
	if base.B2i32(mD == g2)|base.B2i32(aL == g2) != 0 {
		goto eb
	}
	dW = ab
ec:
	mG = m.G1
	if mG == 0 {
		goto ed
	}
	O = dW
	goto d3
eb:
	g3 = 0
	m.StepsLeft = b - 1
	mE = Fn8688(m, ab, g3)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		cc = ab
		cd = ca
		cq = aY
		ce = g3
		goto s
	}
	dW = mE
	goto ec
ed:
	cf = dW
	goto r
d4:
	m.StepsLeft = b - 1
	mI = Fn12697(m, O, 25319034)
	a = m.M
	b = m.StepsLeft
	aM = base.B2i32(mI == 0)
	goto d5
d6:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(aL == 1) != 0 {
		goto ee
	}
	cp = aY
ef:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(aL == 2) != 0 {
		goto eg
	}
	dX = O
eh:
	mP = m.G1
	if mP == 0 {
		goto ei
	}
	cb = dX
	hl = cp
	goto d7
ee:
	m.StepsLeft = b - 1
	n8 = Fn7650(m, O, 0)
	a = m.M
	b = m.StepsLeft
	g5 = 1
	mL = m.G1
	if mL == g5 {
		cc = O
		cd = aM
		cq = aY
		ce = g5
		goto s
	}
	cp = n8
	goto ef
eg:
	m.StepsLeft = b - 1
	mN = Fn7405(m, cp)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		cc = O
		cd = aM
		cq = cp
		ce = 2
		goto s
	}
	dX = mN
	goto eh
ei:
	cf = dX
	goto r
d8:
	m.StepsLeft = b - 1
	mR = Fn4221(m, cb, 10, 0)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		cc = cb
		cd = aM
		cq = hl
		ce = 3
		goto s
	}
	g6 = mR
	goto d9
ea:
	cf = g6
	goto r
a4:
	g7 = 0
	m5 = m.G1
	if m5 == 2 {
		goto ej
	}
	ch = k
	aN = cg
	g8 = g7
ek:
	nd = m.G1
	if nd == 2 {
		goto el
	}
	ci = g7
em:
	nk = m.G1
	if nk == 0 {
		goto en
	}
	d0 = g8
eo:
	nm = m.G1
	g9 = 0
	if base.B2i32(nm == g9)|base.B2i32(ci == g9) != 0 {
		goto ep
	}
	aO = ch
eq:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(ci == 1) != 0 {
		goto er
	}
	d1 = aN
es:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(ci == 2) != 0 {
		goto et
	}
	hb = aO
eu:
	nv = m.G1
	if nv == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	nF = m.G1
	if nF == 1 {
		r = cg
		s = b7
		t = k
		u = aK
		v = d
		w = b8
		x = b9
		y = 8
		goto a
	}
	d6 = hc
	goto a5
ej:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 12
	m9 = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(m9)))
	na = *(*int32)(unsafe.Add(a, uint32(dZ)))
	nb = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	ch = na
	aN = nc
	g8 = nb
	goto ek
H:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = d4
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d2
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(d5)+8)) = d0
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 12
	hc = 0
	goto Y
el:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	ci = nj
	goto em
en:
	nl = *(*int32)(unsafe.Add(a, _consts[25]))
	d0 = nl
	goto eo
ep:
	m.StepsLeft = b - 1
	nn = Fn4505(m, ch)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		d2 = ch
		d3 = aN
		d4 = 0
		goto H
	}
	aO = nn
	goto eq
er:
	m.StepsLeft = b - 1
	nq = Fn4505(m, aN)
	a = m.M
	b = m.StepsLeft
	ha = 1
	nr = m.G1
	if nr == ha {
		d2 = aO
		d3 = aN
		d4 = ha
		goto H
	}
	d1 = nq
	goto es
et:
	m.StepsLeft = b - 1
	nt = Fn4506(m, d0, aO, d1)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		d2 = aO
		d3 = d1
		d4 = 2
		goto H
	}
	hb = nt
	goto eu
ev:
	hc = hb
	goto Y
a6:
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if aK != 0 {
		nH = *(*int32)(unsafe.Add(a, uint32(c)+12))
		hd = nH
		goto a7
	}
	ck = 0
	goto t
a8:
	aV = ac
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if base.B2i32(5 <= uint32(he-9))&base.B2i32(he != 32) == 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	if l == 0 {
		goto ey
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	ck = base.B2i32(nJ == 0)
	goto t
ex:
	aV = aV + 1
	goto ew
ey:
	ck = 1
	goto t
a9:
	nL = *(*int32)(unsafe.Add(a, _consts[25]))
	cj = nL
	goto ba
bb:
	hf = 1
	m.StepsLeft = b - 1
	nN = Fn4483(m, cj, Q, hf)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == hf {
		r = cj
		s = P
		t = Q
		u = ae
		v = af
		w = ag
		x = ah
		y = 9
		goto a
	}
	hg = nN
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(D))) = hg
	goto be
bf:
	d7 = c + 4
	nR = *(*int32)(unsafe.Add(a, uint32(d7)))
	if nR == 0 {
		goto Z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(d7))) = hh
	if d8 == hh {
		goto Z
	}
	nS = *(*int32)(unsafe.Add(a, uint32(d8+8)))
	hi = d8 + 4
	nT = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int64)(unsafe.Add(a, uint32(hi))) = 0
	m.StepsLeft = b - 1
	Fn5814(m, nT, nS)
	a = m.M
	b = m.StepsLeft
Z:
	m.G0 = c + 16
	m.StepsLeft = b
	return ck
}
func Fn5239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, df, dg, dh, di, dj, E, dk, dl, dm, dn, do, dp, dq, d, e int32
	var bN, al, bO, am, bP, dr, ds, dt, du, dv, dw, dx, f, dy, dz, t int32
	var aU, bQ, bR, c, R, o, dA, bS, dB, dC, bT, dD, dE, aV, bU, dF int32
	var bV, aW, dG, dH, bW, dI, aX, aY, S, p, dJ, dK, dL, O, dM, dN int32
	var bX, dO, dP, dQ, dR, dS, bY, dT, dU, an, bZ, dV, dW, aZ, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, b0, d5, d6, b1, d7, d8, d9, ea, eb, ec int32
	var ed, b2, ee, ef, eg, b3, eh, ao, ei, b4, ap, b5, ej, ek, aq, ar int32
	var el, em, en, a0, eo, b6, u, ep, eq, as, er, T, es, et, eu, ev int32
	var ew, at, ex, ey, ez, eA, U, b7, b8, b9, eB, eC, eD, eE, eF, eG int32
	var eH, ca, eI, eJ, cb, cc, cd, ce, eK, cf, cg, ch, eL, eM, eN, a1 int32
	var ci, a2, a3, a4, cj, ck, a5, eO, cl, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, au, eX, eY, eZ, cm, e0, cn, e1, V, P, av, aw, W, e2, e3 int32
	var F, e4, ax, co, e5, cp, ay, az, a6, a7, e6, e7, cq, cr, r, e8 int32
	var e9, cs, ct, fa, v, X, Y, fb, fc, aA, aB, fd, fe, ff, a8, fg int32
	var a9, ba, Z, fh, w, bb, fi, cu, fj, fk, cv, x, aC, G, fl, fm int32
	var fn, aa, fo, cw, bc, fp, aD, fq, fr, fs, ft, fu, bd, fv, fw, fx int32
	var aE, be, cx, fy, fz, fA, fB, fC, fD, fE, cy, fF, fG, bf, fH, cz int32
	var cA, fI, fJ, cB, fK, fL, fM, fN, fO, fP, fQ, bg, fR, fS, fT, cC int32
	var fU, ab, fV, fW, fX, ac, ad, Q, H, fY, fZ, bh, f0, cD, bi, bj int32
	var f1, f2, cE, y, I, J, f3, f4, f5, cF, ae, cG, cH, f6, af, f7 int32
	var f8, f9, ga, gb, ag, gc, gd, ge, gf, gg, z, bk, cI, bl, bm, gh int32
	var gi, gj, gk, gl, gm, gn, aF, gp, gq, bn, K, gr, cJ, gs, gt, aG int32
	var gu, cK, bo, aH, gv, gw, cL, gx, cM, gy, gz, gA, cN, gB, aI, aJ int32
	var ah, gC, bp, gD, gE, bq, gF, br, bs, cO, gG, gH, bt, bu, gI, cP int32
	var gJ, gK, gL, bv, bw, bx, by, bz, gM, gN, gO, gP, gQ, gR, ai, gS int32
	var gT, gU, gV, gW, gX, aK, gY, gZ, aL, g0, g1, g2, bA, g3, A, B int32
	var C, D, q, g4, g5, g6, cQ, aM, g7, g8, g9, aN, ha, hb, hc, hd int32
	var he, bB, hf, hg, hh, cR, cS, cT, hi, hj, hk, hl, hm, hn, ho, bC int32
	var hp, hq, hr, cU, cV, cW, bD, aj, aO, cX, cY, s, hs, bE, aP, cZ int32
	var ht, hu, c0, hv, hw, bF, c1, c2, hx, c3, hy, hz, c4, hA, hB, c5 int32
	var c6, hC, hD, hE, hF, hG, hH, bG, hI, hJ, hK, hL, hM, hN, hO, aQ int32
	var hP, bH, hQ, c7, bI, bJ, c8, hR, ak, hS, hT, aR, hU, hV, hW, aS int32
	var hX, hY, hZ, c9, h0, da, bK, db, h1, bL, h2, h3, bM, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, aT, ic, id, ie, ig, ih, ii, ij, dc, ik, il int32
	var im, dd, in, io, ip, iq, ir, is, it, de, iu, iv, iw, ix, iy, iz int32
	var iA, iB, g, h, i, j, k, l, n, iC, iD, iE, iF, iG, iH, L int32
	var iI, iJ, iK int32
	var iL int64
	_, _, _, _ = gJ, g6, il, in
	N = 0
	df = m.G1
	if df == 2 {
		goto t
	}
	d = l0
	e = l1
	bN = N
	al = N
	bO = N
	am = N
	bP = N
u:
	dr = m.G1
	if dr == 2 {
		goto v
	}
	f = N
w:
	dy = m.G1
	if dy == 0 {
		goto x
	}
	c = bN
	R = bO
	o = bP
y:
	dA = m.G1
	bS = 0
	if base.B2i32(dA == bS)|base.B2i32(f == bS) != 0 {
		goto z
	}
A:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
C:
	dE = m.G1
	if dE == 0 {
		goto D
	}
	aY = al
	S = R
	p = am
E:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	O = aY
G:
	dM = m.G1
	if dM == 0 {
		goto H
	}
I:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	ao = O
K:
	ei = m.G1
	if ei == 0 {
		goto L
	}
	aq = ao
	ar = S
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	a0 = aq
O:
	eo = m.G1
	if eo == 0 {
		av = a0
		aw = ar
		W = o
		goto e
	}
	b6 = a0
	u = ar
P:
	ep = m.G1
	if ep == 0 {
		goto Q
	}
	as = b6
R:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	cn = as
T:
	e1 = m.G1
	if e1 == 0 {
		goto U
	}
	av = cn
	aw = u
	W = o
e:
	e2 = m.G1
	if e2 == 0 {
		goto V
	}
	a6 = av
	a7 = aw
W:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	cq = a6
	cr = a7
	r = W
Z:
	e8 = m.G1
	if e8 == 0 {
		goto aa
	}
	v = cq
	X = cr
	Y = p
ab:
	fb = m.G1
	if fb == 0 {
		goto ac
	}
	aA = X
	aB = Y
ad:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 7) != 0 {
		goto ae
	}
	a8 = v
af:
	fg = m.G1
	if fg == 0 {
		goto ag
	}
ah:
	a9 = a8
	ba = aA
	Z = aB
j:
	fh = m.G1
	if fh == 0 {
		goto ai
	}
	x = a9
	aC = ba
	G = Z
aj:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	aa = aC
al:
	fo = m.G1
	if fo == 0 {
		goto am
	}
	bc = aa
an:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 9) != 0 {
		goto ao
	}
	ab = bc
ap:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(f == 10) != 0 {
		goto aq
	}
ar:
	fX = m.G1
	if fX == 0 {
		goto as
	}
at:
	ac = x
	ad = ab
	Q = G
	H = r
b:
	fY = m.G1
	if fY == 0 {
		goto au
	}
	bi = ac
	bj = ad
av:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 11) != 0 {
		goto aw
	}
ax:
	cE = bi
	y = bj
	I = Q
	J = H
ay:
	f3 = m.G1
	f4 = m.G1
	if f4 != 0 {
		goto az
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f5 + 1
	cF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ae = cF
	cG = base.B2i32(cF == 2)
aA:
	if cG != 0 {
		goto aB
	}
	cH = 1
aC:
	if cH != 0 {
		goto aD
	}
aE:
	gX = m.G1
	if gX == 0 {
		goto aF
	}
	aL = ae
aG:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(f == 13) != 0 {
		goto aH
	}
	bA = e
aI:
	g3 = m.G1
	if g3 == 0 {
		goto aJ
	}
aK:
	A = bA
	B = aL
	C = y
	D = I
	q = J
c:
	g4 = m.G1
	if g4 == 0 {
		goto aL
	}
	aM = d
aM:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 14) != 0 {
		goto aN
	}
aO:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(f == 15) != 0 {
		goto aP
	}
aQ:
	hM = m.G1
	if hM == 0 {
		goto aR
	}
	aS = aM
aS:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(f == 16) != 0 {
		goto aT
	}
	c9 = aS
aU:
	h0 = m.G1
	if h0 == 0 {
		goto aV
	}
	bL = c9
aW:
	h2 = m.G1
	if h2 == 0 {
		goto aX
	}
	bM = bL
aY:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(f == 17) != 0 {
		goto aZ
	}
k:
	iA = m.G1
	if iA == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 28
	dj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(E)))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+16))
	do = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = dk
	e = dq
	bN = dl
	al = dm
	bO = dn
	am = do
	bP = dp
	goto u
a:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = n
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = l
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 28
	m.StepsLeft = b
	return 0
v:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	f = dx
	goto w
x:
	dz = m.G0
	t = dz + -64
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = 10
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = aU
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = aU
	bQ = d + 28
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = bR
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = aU
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 2
	c = t
	R = bQ
	o = bR
	goto y
z:
	m.StepsLeft = b - 1
	Fn10143(m, o)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = d
		h = e
		i = al
		j = R
		k = am
		l = o
		n = 0
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn10207(m, o)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dD = m.G1
	if dD == bT {
		g = d
		h = e
		i = al
		j = R
		k = am
		l = o
		n = bT
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	bU = 12
	dF = *(*int32)(unsafe.Add(a, uint32(d+bU)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dF
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	aW = *(*int32)(unsafe.Add(a, uint32(bV+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(aW+44)))
	dH = *(*int32)(unsafe.Add(a, uint32(bV+bU)))
	bW = base.B2i32(dG != dH)
	if bW == aV {
		goto a1
	}
	aX = aV
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aX
	aY = aX
	S = bW
	p = aW
	goto E
a1:
	dI = *(*int32)(unsafe.Add(a, uint32(aW+48)))
	aX = dI
	goto a2
F:
	m.StepsLeft = b - 1
	dK = Fn5789(m, 98328)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		g = d
		h = e
		i = aY
		j = S
		k = p
		l = o
		n = 2
		goto a
	}
	O = dK
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	goto I
J:
	bX = 0
	dO = m.G1
	if dO == 2 {
		goto a3
	}
	an = O
	bZ = bX
a4:
	dV = m.G0
	dW = m.G1
	if dW != 0 {
		goto a5
	}
	aZ = dV
a6:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto a7
	}
	b0 = bX
a8:
	if base.B2i32(dX == 0)|base.B2i32(b0 == 0) != 0 {
		goto a9
	}
	b1 = an
ba:
	d7 = m.G1
	if d7 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eh = m.G1
	if eh == 1 {
		g = d
		h = e
		i = O
		j = S
		k = p
		l = o
		n = 3
		goto a
	}
	ao = b3
	goto K
bc:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = an
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = aZ
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	b3 = 0
	goto l
a3:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bY)))
	dU = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	an = dT
	bZ = dU
	goto a4
a5:
	aZ = bZ
	goto a6
a7:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	b0 = d4
	goto a8
a9:
	m.StepsLeft = b - 1
	d5 = Fn12372(m, an)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bc
	}
	b1 = d5
	goto ba
bb:
	m.G0 = aZ
	b3 = b1
	goto l
L:
	if ao != 0 {
		b6 = ao
		u = S
		goto P
	}
	b4 = 12
	*(*int32)(unsafe.Add(a, uint32(d+b4))) = c + b4
	ap = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ej = base.B2i32(ap&(b5^-1) == 0)
	if ap&(b5^-1) == 0 {
		av = ej
		aw = ap
		W = o
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aq = ek
	ar = ap
	goto M
N:
	m.StepsLeft = b - 1
	em = Fn10044(m, aq, 0)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		g = d
		h = e
		i = aq
		j = ar
		k = p
		l = o
		n = 4
		goto a
	}
	a0 = em
	goto O
Q:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	as = eq
	goto R
S:
	T = 0
	es = m.G1
	if es == 2 {
		goto bd
	}
	U = as
	b7 = T
	b8 = T
	b9 = T
be:
	eB = m.G1
	if eB == 2 {
		goto bf
	}
	ca = T
bg:
	eI = m.G1
	eJ = m.G1
	if eJ != 0 {
		goto bh
	}
	cb = 12
	cc = *(*int32)(unsafe.Add(a, uint32(U+cb)))
	cd = 16
	ce = cc + cd
	eK = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(U+28)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+cd)))
	eL = *(*int32)(unsafe.Add(a, uint32(ch+44)))
	eM = *(*int32)(unsafe.Add(a, uint32(cg+cb)))
	if eL == eM {
		goto bi
	}
	a1 = cf
bj:
	ci = *(*int32)(unsafe.Add(a, uint32(cc+20)))
	a2 = eK
	a3 = ci
	a4 = a1
	cj = base.B2i32(a1 == ci)
bk:
	if cj != 0 {
		goto bl
	}
	ck = 1
bm:
	a5 = 0
	eO = m.G1
	if base.B2i32(eO == a5)|base.B2i32(ca == a5) != 0 {
		goto bn
	}
	cl = a5
bo:
	if cl != 0 {
		goto bp
	}
bq:
	eQ = m.G1
	if eQ == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e0 = m.G1
	if e0 == 1 {
		g = d
		h = e
		i = as
		j = u
		k = p
		l = o
		n = 5
		goto a
	}
	cn = cm
	goto T
bd:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 16
	ew = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(at)))
	ey = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(at)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(at)+12))
	U = ex
	b7 = eA
	b8 = ey
	b9 = ez
	goto be
bs:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(au))) = U
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a2
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	cm = 0
	goto m
bf:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	ca = eH
	goto bg
bh:
	a2 = b7
	a3 = b8
	a4 = b9
	cj = T
	goto bk
bi:
	eN = *(*int32)(unsafe.Add(a, uint32(ch+48)))
	a1 = eN
	goto bj
bl:
	ck = eI
	goto bm
bn:
	cl = ck
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn11458(m, U, a3, a4)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto bs
	}
	goto bq
br:
	cm = a2
	goto m
U:
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch P {
	case 0:
		av = P
		aw = u
		W = V
		goto e
	case 1:
		cq = P
		cr = u
		r = V
		goto Z
	case 2:
		ac = P
		ad = u
		Q = p
		H = V
		goto b
	case 3:
		cE = P
		y = u
		I = p
		J = V
		goto ay
	default:
		A = e
		B = P
		C = u
		D = p
		q = V
		goto c
	}
V:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e3 + 1
	F = *(*int32)(unsafe.Add(a, uint32(d+76)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	e4 = base.B2i32(F == 0)
	if F == 0 {
		ay = F
		az = e4
		goto f
	}
	ax = F & 3
	if ax != 0 {
		ay = F
		az = ax
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	e5 = base.B2i32(co&31 != 26)
	if co&31 != 26 {
		ay = e5
		az = ax
		goto f
	}
	cp = d + 76
	*(*int32)(unsafe.Add(a, uint32(cp))) = 2
	ay = cp
	az = ax
f:
	a6 = ay
	a7 = az
	goto W
X:
	m.StepsLeft = b - 1
	Fn5237(m, d)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		g = d
		h = e
		i = a6
		j = a7
		k = p
		l = W
		n = 6
		goto a
	}
	goto Y
aa:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e9 + 1
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d+76)))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = ct
	X = fa
	Y = base.B2i32(ct == 2)
	goto ab
ac:
	if Y != 0 {
		a9 = v
		ba = X
		Z = Y
		goto j
	}
	fc = base.B2i32(v == X)
	if v == X {
		a9 = v
		ba = fc
		Z = Y
		goto j
	}
	aA = c + 56
	aB = c + 52
	goto ad
ae:
	m.StepsLeft = b - 1
	fe = Fn5240(m, v, aA, aB)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		g = d
		h = e
		i = v
		j = aA
		k = aB
		l = r
		n = 7
		goto a
	}
	a8 = fe
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8
	goto ah
ai:
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bb = 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bb
	fi = base.B2i32(w == bb)
	if w == bb {
		ac = w
		ad = fi
		Q = Z
		H = r
		goto b
	}
	if w == 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	fj = base.B2i32(cu&31 == 26)
	if cu&31 == 26 {
		ac = w
		ad = fj
		Q = Z
		H = r
		goto b
	}
n:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fk&2 != 0 {
		goto bt
	}
	cv = c + 56
bu:
	x = w
	aC = cv
	G = c + 52
	goto aj
bt:
	cv = 0
	goto bu
ak:
	m.StepsLeft = b - 1
	fm = Fn5240(m, x, aC, G)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = d
		h = e
		i = x
		j = aC
		k = G
		l = r
		n = 8
		goto a
	}
	aa = fm
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	cw = base.B2i32(aa&1 == 0)
	if aa&1 == 0 {
		ac = x
		ad = cw
		Q = G
		H = r
		goto b
	}
	bc = cw
	goto an
ao:
	aD = 0
	fq = m.G1
	if fq == 2 {
		goto bv
	}
	aE = aD
	be = aD
	cx = aD
bw:
	fy = m.G1
	if fy == 2 {
		goto bx
	}
	cy = aD
by:
	fF = m.G1
	if fF == 0 {
		goto bz
	}
	bf = cx
bA:
	fH = m.G1
	cz = 0
	if base.B2i32(fH == cz)|base.B2i32(cy == cz) != 0 {
		goto bB
	}
	cB = aE
bC:
	fK = m.G1
	if fK == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fU = m.G1
	if fU == 1 {
		g = d
		h = e
		i = x
		j = bc
		k = G
		l = r
		n = 9
		goto a
	}
	ab = cC
	goto ap
bv:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 12
	fu = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(bd)))
	fw = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	aE = fv
	be = fw
	cx = fx
	goto bw
bE:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = cA
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aE
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 12
	cC = 0
	goto o
bx:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	cy = fE
	goto by
bz:
	fG = *(*int32)(unsafe.Add(a, _consts[3]))
	bf = fG
	goto bA
bB:
	cA = 0
	m.StepsLeft = b - 1
	fI = Fn9518(m, bf, aE, be, cA)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bE
	}
	cB = fI
	goto bC
bD:
	cC = cB
	goto o
aq:
	m.StepsLeft = b - 1
	Fn5220(m, d, x, ab, 0)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		g = d
		h = e
		i = x
		j = ab
		k = G
		l = r
		n = 10
		goto a
	}
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	goto at
au:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fZ + 1
	bh = H + 160
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cD = f0 | 3
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(cD)
	bi = bh
	bj = cD
	goto av
aw:
	m.StepsLeft = b - 1
	Fn8350(m)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		g = d
		h = e
		i = bi
		j = bj
		k = Q
		l = H
		n = 11
		goto a
	}
	goto ax
az:
	ae = cE
	cG = y
	goto aA
aB:
	cH = f3
	goto aC
aD:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 12) != 0 {
		goto bF
	}
bG:
	gW = m.G1
	if gW == 0 {
		A = e
		B = ae
		C = y
		D = I
		q = J
		goto c
	}
	goto aE
bF:
	af = 0
	f7 = m.G1
	if f7 == 2 {
		goto bH
	}
	z = ae
	bk = af
	cI = af
	bl = af
	bm = af
bI:
	gh = m.G1
	if gh == 2 {
		goto bJ
	}
	aF = af
bK:
	gp = m.G1
	if gp == 0 {
		goto bL
	}
	K = cI
bM:
	gr = m.G1
	cJ = 0
	if base.B2i32(gr == cJ)|base.B2i32(aF == cJ) != 0 {
		goto bN
	}
	aG = bk
bO:
	gu = m.G1
	if gu == 0 {
		goto bP
	}
	bo = bl
	aH = bm
bQ:
	gv = m.G1
	if gv == 0 {
		goto bR
	}
	aI = z
	aJ = aG
	ah = bo
bS:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(aF == 1) != 0 {
		goto bT
	}
	bq = aI
bU:
	gF = m.G1
	if gF == 0 {
		goto bV
	}
	br = bq
	bs = aJ
	cO = ah
bW:
	gG = m.G1
	if gG == 0 {
		goto bX
	}
	bt = br
	bu = cO
bY:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aF == 2) != 0 {
		goto bZ
	}
g:
	gL = m.G1
	if gL == 0 {
		goto b0
	}
p:
	gV = m.G1
	if gV == 1 {
		g = d
		h = e
		i = ae
		j = y
		k = I
		l = J
		n = 12
		goto a
	}
	goto bG
bH:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 20
	gb = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(ag)))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	z = gc
	bk = gf
	cI = gg
	bl = gd
	bm = ge
	goto bI
h:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = bz
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = by
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 20
	goto p
bJ:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	aF = gn
	goto bK
bL:
	gq = m.G0
	bn = gq - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = z
	K = bn
	goto bM
bN:
	m.StepsLeft = b - 1
	gs = Fn8360(m)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		bv = z
		bw = bk
		bx = bl
		by = bm
		bz = 0
		goto h
	}
	aG = gs
	goto bO
bP:
	cK = *(*int32)(unsafe.Add(a, _consts[27]))
	bo = cK
	aH = base.B2i32(aG == cK)
	goto bQ
bR:
	if aH == 0 {
		goto b1
	}
b2:
	cM = z + 16
	gy = *(*int32)(unsafe.Add(a, uint32(z+12)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if gz&32 != 0 {
		goto b3
	}
	cN = cM
b4:
	gB = *(*int32)(unsafe.Add(a, _consts[28]))
	aI = gB
	aJ = cN
	ah = gy
	goto bS
b1:
	gw = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	cL = *(*int32)(unsafe.Add(a, uint32(gw+8)))
	gx = base.B2i32(0 <= cL)
	if 0 <= cL {
		br = z
		bs = aG
		cO = gx
		goto bW
	}
	goto b2
b3:
	gA = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = gA
	goto b4
bT:
	bp = 1
	m.StepsLeft = b - 1
	gD = Fn12649(m, aJ, bp, ah, aI)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == bp {
		bv = aI
		bw = aJ
		bx = ah
		by = aH
		bz = bp
		goto h
	}
	bq = gD
	goto bU
bV:
	if uint32(ah) <= uint32(bq) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = K + 8
	goto g
bX:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = br
	gH = *(*int32)(unsafe.Add(a, _consts[29]))
	bt = gH
	bu = K + 12
	goto bY
bZ:
	cP = 1
	m.StepsLeft = b - 1
	gJ = Fn10967(m, bs, bt, cP, bu)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == cP {
		bv = bt
		bw = bs
		bx = bu
		by = aH
		bz = 2
		goto h
	}
	goto g
b0:
	m.G0 = K + 16
	goto p
aF:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aK&-9 == 2 {
		goto b5
	}
b6:
	aL = aK
	goto aG
b5:
	if e == 0 {
		A = e
		B = aK
		C = y
		D = I
		q = J
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if (gY|gZ)&2 != 0 {
		A = e
		B = aK
		C = y
		D = I
		q = J
		goto c
	}
	goto b6
aH:
	m.StepsLeft = b - 1
	g1 = Fn5236(m, d, aL, e, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		g = d
		h = e
		i = aL
		j = y
		k = I
		l = J
		n = 13
		goto a
	}
	bA = g1
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bA
	goto aK
aL:
	m.StepsLeft = b - 1
	g5 = Fn12398(m, 2, 4425)
	a = m.M
	b = m.StepsLeft
	if g5 == 4424 {
		goto b7
	}
b8:
	cQ = d + 76
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 2
	aM = cQ
	goto aM
b7:
	m.StepsLeft = b - 1
	g6 = Fn12398(m, 2, 0)
	a = m.M
	b = m.StepsLeft
	goto b8
aN:
	m.StepsLeft = b - 1
	Fn5643(m)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		g = aM
		h = A
		i = B
		j = C
		k = D
		l = q
		n = 14
		goto a
	}
	goto aO
aP:
	aN = 0
	ha = m.G1
	if ha == 2 {
		goto b9
	}
	cR = aN
	cS = aN
	cT = aN
ca:
	hi = m.G1
	if hi == 2 {
		goto cb
	}
	bC = aN
cc:
	hp = m.G1
	hq = m.G1
	if hq != 0 {
		goto cd
	}
	hr = m.G0
	cU = hr - 16
	m.G0 = cU
	cV = q + 208
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bD = cW
	aj = cU
	aO = cV
	cX = base.B2i32(cW == 0)
ce:
	if cX != 0 {
		goto cf
	}
	cY = 1
cg:
	if cY != 0 {
		goto ch
	}
	c2 = bD
ci:
	hx = m.G1
	if hx == 0 {
		goto cj
	}
	c3 = c2
ck:
	hy = m.G1
	if hy == 0 {
		goto cl
	}
cm:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(bC == 1) != 0 {
		goto cn
	}
co:
	hB = m.G1
	if hB == 0 {
		goto cp
	}
q:
	hL = m.G1
	if hL == 1 {
		g = aM
		h = A
		i = B
		j = C
		k = D
		l = q
		n = 15
		goto a
	}
	goto aQ
b9:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 12
	he = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(bB)))
	hg = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	cR = hf
	cS = hh
	cT = hg
	goto ca
r:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = c6
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = c5
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aO
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 12
	goto q
cb:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	bC = ho
	goto cc
cd:
	bD = cR
	aj = cS
	aO = cT
	cX = q
	goto ce
cf:
	cY = hp
	goto cg
ch:
	s = bD
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = m.G1
	if hs == 0 {
		goto cr
	}
cs:
	hu = m.G1
	c0 = 0
	if base.B2i32(hu == c0)|base.B2i32(bC == c0) != 0 {
		goto ct
	}
cu:
	hw = m.G1
	if hw == 0 {
		goto cv
	}
	c1 = s
cw:
	c2 = c1
	goto ci
cr:
	iL = *(*int64)(unsafe.Add(a, uint32(s)))
	if iL == 0 {
		c3 = s
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	bE = aO
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bE)))
	if aP == 0 {
		goto cy
	}
	if aP != s {
		bE = aP + 12
		goto cx
	}
cy:
	if aP != 0 {
		goto cz
	}
cA:
	goto cs
cz:
	cZ = s + 12
	ht = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ht
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	goto cA
ct:
	m.StepsLeft = b - 1
	Fn10088(m, s)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		c5 = s
		c6 = 0
		goto r
	}
	goto cu
cv:
	bF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bF != 0 {
		s = bF
		goto cq
	}
	c1 = bF
	goto cw
cj:
	m.G0 = aj + 16
	goto q
cl:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 25291478
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn5080(m, 25204600, aj)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	hA = m.G1
	if hA == c4 {
		c5 = c3
		c6 = c4
		goto r
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(hN+12))) = hO
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hP = m.G0
	bH = hP - 16
	m.G0 = bH
	if aQ == 0 {
		goto i
	}
	hQ = *(*int32)(unsafe.Add(a, _consts[22]))
	if hQ != 0 {
		goto cB
	}
	m.StepsLeft = b - 1
	Fn12707(m, aQ)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = bH + 16
	hV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hW = *(*int32)(unsafe.Add(a, uint32(hV+16)))
	aS = hW
	goto aS
cB:
	c7 = *(*int32)(unsafe.Add(a, _consts[21]))
	if c7 == 0 {
		goto cC
	}
	ak = c7
cD:
	if ak == 0 {
		aR = ak
		goto d
	}
	hS = *(*int32)(unsafe.Add(a, _consts[30]))
	if hS != 0 {
		aR = ak
		goto d
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ak+328)))
	m.StepsLeft = b - 1
	Fn5714(m, hT, aQ)
	a = m.M
	b = m.StepsLeft
	goto i
d:
	m.StepsLeft = b - 1
	hU = Fn5596(m, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5714(m, hU, aQ)
	a = m.M
	b = m.StepsLeft
	goto i
cC:
	m.StepsLeft = b - 1
	bI = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bI
	bJ = 0
	if bI == bJ {
		aR = bJ
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	if c8 == 0 {
		aR = bJ
		goto d
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	ak = hR
	goto cD
aT:
	m.StepsLeft = b - 1
	hY = Fn11168(m, aS)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		g = aS
		h = A
		i = B
		j = C
		k = D
		l = q
		n = 16
		goto a
	}
	c9 = hY
	goto aU
aV:
	da = *(*int32)(unsafe.Add(a, _consts[31]))
	if da != 0 {
		goto cE
	}
cF:
	m.StepsLeft = b - 1
	Fn10050(m, 28499192)
	a = m.M
	b = m.StepsLeft
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bL = base.B2i32(h1 == 0)
	goto aW
cE:
	bK = da
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	Fn5815(m, bK)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		bK = db
		goto cG
	}
	goto cF
aX:
	if bL != 0 {
		goto k
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bM = h3
	goto aY
aZ:
	h5 = m.G1
	if h5 == 2 {
		goto cH
	}
	aT = bM
cI:
	ic = m.G1
	if ic == 2 {
		goto cJ
	}
	dc = 0
cK:
	ik = m.G1
	if ik == 0 {
		goto cL
	}
cM:
	im = m.G1
	dd = 0
	if base.B2i32(im == dd)|base.B2i32(dc == dd) != 0 {
		goto cN
	}
s:
	iz = m.G1
	if iz == 1 {
		g = bM
		h = A
		i = B
		j = C
		k = D
		l = q
		n = 17
		goto a
	}
	goto k
cH:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	aT = ib
	goto cI
cO:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = 0
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	de = 4
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + de
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = aT
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + de
	goto s
cJ:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	dc = ij
	goto cK
cL:
	m.StepsLeft = b - 1
	il = Fn12398(m, aT, 0)
	a = m.M
	b = m.StepsLeft
	goto cM
cN:
	m.StepsLeft = b - 1
	in = Fn12397(m, aT)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto cO
	}
	goto s
a0:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.G0 = c - -64
	m.StepsLeft = b
	return iB
}
func Fn5456(m *base.Module, l0 int32) int32 {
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
	fW = Fn7636(m, J, 5, 25250488, 3377)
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
	f1 = Fn9592(m, aY, ah)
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
	dh = *(*int32)(unsafe.Add(a, _consts[24]))
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if f4 != 0 {
		b6 = dh
		goto bY
	}
	a0 = dh
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5050(m, a0, 25257855, 0)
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
	Fn5050(m, b6, 25220891, 0)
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
	gJ = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	gK = Fn4627(m)
	a = m.M
	b = m.StepsLeft
	b9 = gJ
	ca = gK
	goto b7
b8:
	m.StepsLeft = b - 1
	gM = Fn9487(m, b9, a7, b8, ca)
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
	g0 = Fn5432(m, aj, ds, dt, dt, a9)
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
	hl = Fn4575(m, K)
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
	ho = Fn4631(m)
	a = m.M
	b = m.StepsLeft
	bb = ho
	goto cj
ck:
	m.StepsLeft = b - 1
	hq = Fn4607(m, t, bb)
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
	hv = Fn9490(m, t, bc)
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
	ce = Fn7593(m, K)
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
	Fn5620(m, t, al)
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
	Fn10574(m, t)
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
	hV = Fn5450(m, be)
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
	h2 = Fn5450(m, bf)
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
	iq = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	ir = Fn4627(m)
	a = m.M
	b = m.StepsLeft
	cm = iq
	cn = ir
	goto cM
cN:
	m.StepsLeft = b - 1
	it = Fn9487(m, cm, bk, cl, cn)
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
	iH = Fn5432(m, ar, 2, dR, dR, bm)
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
	i2 = Fn4575(m, L)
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
	i5 = Fn4631(m)
	a = m.M
	b = m.StepsLeft
	bp = i5
	goto cY
cZ:
	m.StepsLeft = b - 1
	i7 = Fn4607(m, u, bp)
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
	jc = Fn9490(m, u, bq)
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
	cr = Fn7593(m, L)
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
	Fn5620(m, u, as)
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
	Fn10574(m, u)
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
	jR = Fn4316(m)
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
	jU = Fn7206(m, bv)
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
	kc = Fn5453(m, bw)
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
	kx = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	cD = kx
	goto dw
dx:
	cE = 0
	m.StepsLeft = b - 1
	kz = Fn9487(m, cE, cE, by, cD)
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
	kN = Fn4607(m, n, 2)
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
	kV = *(*int32)(unsafe.Add(a, _consts[32]))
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
	kY = Fn9960(m, 25246354, 7)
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
	*(*int32)(unsafe.Add(a, _consts[32])) = cG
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
	lk = Fn10863(m, bA, cI, cJ, cK, cL, en)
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
	lR = Fn7636(m, N, 5, 25250488, 3377)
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
	mt = Fn4575(m, s)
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
	bI = Fn4631(m)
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
	eH = Fn4637(m)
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
	my = Fn9508(m, s)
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
	mB = Fn4582(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mC = Fn4582(m, aD)
	a = m.M
	b = m.StepsLeft
	bJ = mC
	bK = mB
	goto en
eo:
	m.StepsLeft = b - 1
	mE = Fn9533(m, s, bK, bJ)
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
	mH = Fn5412(m, O)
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
	mK = Fn9541(m, bL)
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
	no = Fn5432(m, aL, C, cV, cV, P)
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
	Fn9528(m, P, 0)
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
	nw = Fn9623(m, P, C)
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
	nC = Fn9532(m, P, 25343283, eZ)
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
	nF = Fn9623(m, P, ab)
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
	nV = Fn5450(m, bR)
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
	oj = Fn4575(m, Q)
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
	om = Fn4631(m)
	a = m.M
	b = m.StepsLeft
	bV = om
	goto e6
e7:
	m.StepsLeft = b - 1
	oo = Fn4607(m, x, bV)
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
	ot = Fn9490(m, x, bW)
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
	c1 = Fn7593(m, Q)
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
	Fn5620(m, x, aR)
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
	Fn10574(m, x)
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
	oR = Fn9490(m, n, 0)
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
func Fn5643(m *base.Module) {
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
	cL = *(*int32)(unsafe.Add(a, _consts[21]))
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
	gF = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	gE = *(*int32)(unsafe.Add(a, _consts[30]))
	if gE == 0 {
		goto a2
	}
	goto aV
aW:
	gG = *(*int32)(unsafe.Add(a, _consts[22]))
	cN = gG + 616
	gH = *(*int32)(unsafe.Add(a, uint32(cN)))
	if gH != 0 {
		cO = cN
		goto aZ
	}
	goto aX
aY:
	gI = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bh = 2806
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
	hc = Fn9417(m, bg, 4441, bk, bi, bk)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn5645(m, c, J)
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
	dd = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn5646(m, aE, de)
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
	ia = *(*int32)(unsafe.Add(a, _consts[21]))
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
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	d1 = *(*int32)(unsafe.Add(a, _consts[21]))
	if d1 != 0 {
		bI = d1
		goto m
	}
	m.StepsLeft = b - 1
	d2 = Fn11107(m)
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
	d5 = *(*int32)(unsafe.Add(a, _consts[21]))
	if d5 != 0 {
		bJ = d5
		goto n
	}
	m.StepsLeft = b - 1
	d6 = Fn11107(m)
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
	Fn10047(m, aH+40)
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
	iB = Fn12443(m, 28446080, aL)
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
	Fn10330(m, bQ)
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
	Fn12729(m, A, lB, f5, 1000000000, f5)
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
	iX = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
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
	ji = *(*int32)(unsafe.Add(a, _consts[21]))
	if ji == bR {
		goto cu
	}
	ew = bR
cv:
	jk = *(*int32)(unsafe.Add(a, _consts[36]))
	e = ac
	bS = ew
	bT = base.B2i32(jk&ab == 0)
	goto co
cu:
	m.StepsLeft = b - 1
	Fn11452(m, ac+4)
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
	aQ = Fn11107(m)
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
	Fn11472(m, bV, bW, ez)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto ct
	}
	goto c
cs:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bS
	js = *(*int32)(unsafe.Add(a, _consts[21]))
	if js == 0 {
		goto cw
	}
cx:
	m.G0 = e + 48
	goto r
cw:
	m.StepsLeft = b - 1
	Fn11453(m, e+4)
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
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	jL = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	if b4 == 27870608 {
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
	if b6 == 27865792 {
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
	if b8 == 27747220 {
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
	eO = base.B2i32(aV == 27856504)
	if aV == 27856504 {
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
	eQ = *(*int32)(unsafe.Add(a, _consts[38]))
	jW = base.B2i32(d == eQ)
	if d == eQ {
		g = jW
		f = n
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, _consts[39]))
	jX = base.B2i32(d == eR)
	if d == eR {
		g = jX
		f = n
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn5649(m, d)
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
	j1 = Fn5650(m, c, d)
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
	ck = 25342875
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
	Fn5078(m, ck, a1)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		goto c5
	}
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn5081(m)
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
	Fn5651(m, c, 3, a5)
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
	Fn5645(m, c, a7)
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
	Fn5814(m, ln, int32(int64(f3)+int64(int32(12)<<(uint(cE)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5814(m, cD, 24)
	a = m.M
	b = m.StepsLeft
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(c+476))) = f4
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4
	goto i
dH:
	lo = *(*int32)(unsafe.Add(a, uint32(cE<<3)+uint32(_consts[41])))
	f3 = lo << 2
	goto dI
aQ:
	m.G0 = i + 16
	goto aR
}
func Fn5662(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cl, cm, cn, co, cp, v, cq, cr, cs, ct, c, aU, aV, aW, cu int32
	var cv, cw, cx, cy, cz, cA, d, cB, cC, aX, aY, cD, B, ap, i, cE int32
	var cF, C, cG, aZ, cH, cI, s, cJ, cK, D, cL, cM, E, cN, a0, cO int32
	var F, cP, aq, cQ, cR, cS, cT, cU, a1, cV, cW, a2, a3, cX, cY, cZ int32
	var c0, c1, c2, c3, ar, c4, c5, as, G, n, c6, a4, c7, c8, at, c9 int32
	var au, da, av, db, a5, dc, dd, a6, a7, de, df, dg, dh, di, dj, a8 int32
	var dk, dl, dm, a9, dn, do, aw, dp, dq, H, dr, I, ds, dt, du, dv int32
	var dw, dx, ba, dy, k, dz, dA, dB, dC, dD, dE, dF, bb, dG, bc, dH int32
	var dI, bd, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, be, dU, dV int32
	var dW, J, dX, K, dY, dZ, bf, ax, bg, bh, bi, bj, d0, bk, w, bl int32
	var d1, L, p, d2, bm, ay, d3, bn, d4, d5, N, d6, bo, az, d7, aA int32
	var d8, d9, x, ea, eb, ec, ed, ee, ef, bp, t, eg, eh, O, ei, ej int32
	var P, ek, bq, br, aB, el, aC, em, en, eo, ep, eq, bs, er, es, bt int32
	var bu, et, eu, ev, ew, ex, ey, ez, aD, eA, eB, aE, Q, o, eC, bv int32
	var eD, eE, aF, eF, aG, eG, aH, eH, bw, eI, eJ, bx, by, eK, eL, eM int32
	var eN, eO, eP, bz, eQ, eR, eS, eT, eU, bA, bB, aI, eV, eW, R, eX int32
	var S, eY, eZ, e0, e1, e2, e3, bC, e4, l, e5, e6, e7, e8, e9, fa int32
	var fb, bD, fc, bE, fd, fe, bF, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, bG, fq, fr, fs, T, ft, U, fu, fv, bH, aJ, bI, bJ, bK int32
	var bL, fw, bM, bN, fx, V, W, fy, X, fz, fA, fB, fC, fD, bO, fE int32
	var bP, fF, Y, Z, fG, aa, fH, fI, fJ, fK, fL, bQ, fM, bR, fN, ab int32
	var ac, fO, ad, fP, fQ, fR, fS, fT, bS, fU, bT, fV, ae, af, fW, ag int32
	var fX, fY, fZ, f0, f1, bU, f2, bV, f3, ah, ai, f4, aj, f5, f6, f7 int32
	var f8, f9, ak, ga, gb, al, gc, aK, aL, gd, ge, am, gf, gg, bW, bX int32
	var gh, aM, gi, gj, gk, e, f, g, gl, gm, gn, gp, gq, gr, y, gs int32
	var gt, gu int32
	var gv, q, gw, bY, gx, bZ, gy, b0, b1, b2, b3, b4, aN, z, gz, aO int64
	var gA, aP, b5, b6, b7, an, gB, aQ, b8, r, u, gC, b9, gD, ca, gE int64
	var cb, cc, cd, ce, cf, aR, j, gF, aS, gG, aT, cg, ch, ci, ao, gH int64
	var cj, ck, h int64
	_, _, _, _, _ = fA, fI, fQ, fY, f6
	A = 0
	cl = m.G1
	if cl == 2 {
		goto s
	}
	c = l0
	aU = A
	aV = A
	aW = A
	q = 0
t:
	cu = m.G1
	if cu == 2 {
		goto u
	}
	d = A
v:
	cB = m.G1
	if cB == 0 {
		goto w
	}
	B = aU
	ap = aV
	i = aW
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	C = ap
z:
	cG = m.G1
	aZ = 0
	if base.B2i32(cG == aZ)|base.B2i32(d == aZ) != 0 {
		goto A
	}
	s = C
B:
	cJ = m.G1
	if cJ == 0 {
		goto C
	}
	D = B
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	E = D
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	F = E
H:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 1) != 0 {
		goto I
	}
	aN = q
J:
	do = m.G1
	if do == 0 {
		goto K
	}
L:
	aw = F
	z = aN
d:
	dp = m.G1
	if dp == 0 {
		goto M
	}
	H = aw
N:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	I = H
P:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 2) != 0 {
		goto Q
	}
	K = I
R:
	dY = m.G1
	if dY == 0 {
		goto S
	}
	bg = K
	bh = s
	b8 = z
T:
	bi = bg
	bj = bh
	r = b8
U:
	d0 = m.G1
	if d0 == 0 {
		goto V
	}
	L = bi
	p = bj
W:
	d2 = m.G1
	if L != 0 {
		goto X
	}
	bm = 1
Y:
	if bm != 0 {
		goto Z
	}
	aA = L
aa:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
ac:
	x = aA
ad:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 5) != 0 {
		goto ae
	}
af:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
ah:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	bp = x
	t = p
	u = r
ak:
	eg = m.G1
	if eg == 0 {
		goto al
	}
	O = bp
am:
	ei = m.G1
	if ei == 0 {
		goto an
	}
	P = O
ao:
	ek = m.G1
	if ek == 0 {
		goto ap
	}
	aB = P
aq:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 8) != 0 {
		goto ar
	}
	aR = u
as:
	eU = m.G1
	if eU == 0 {
		goto at
	}
	bB = aB
au:
	aI = bB
	j = aR
e:
	eV = m.G1
	if eV == 0 {
		goto av
	}
	R = aI
aw:
	eX = m.G1
	if eX == 0 {
		goto ax
	}
	S = R
ay:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 9) != 0 {
		goto az
	}
	U = S
aA:
	fu = m.G1
	if fu == 0 {
		goto aB
	}
	bI = U
	bJ = t
aC:
	bK = bI
	bL = bJ
aD:
	fw = m.G1
	if fw == 0 {
		goto aE
	}
	V = bK
	W = bL
aF:
	fy = m.G1
	if fy == 0 {
		goto aG
	}
	X = W
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
aI:
	fC = m.G1
	if fC == 0 {
		goto aJ
	}
aK:
	bO = X
aL:
	fE = m.G1
	if fE == 0 {
		goto aM
	}
	Y = V
	Z = bO
aN:
	fG = m.G1
	if fG == 0 {
		goto aO
	}
	aa = Z
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(d == 11) != 0 {
		goto aP
	}
aQ:
	fK = m.G1
	if fK == 0 {
		goto aR
	}
aS:
	bQ = aa
aT:
	fM = m.G1
	if fM == 0 {
		goto aU
	}
	ab = Y
	ac = bQ
aV:
	fO = m.G1
	if fO == 0 {
		goto aW
	}
	ad = ac
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 12) != 0 {
		goto aX
	}
aY:
	fS = m.G1
	if fS == 0 {
		goto aZ
	}
a0:
	bS = ad
a1:
	fU = m.G1
	if fU == 0 {
		goto a2
	}
	ae = ab
	af = bS
a3:
	fW = m.G1
	if fW == 0 {
		goto a4
	}
	ag = af
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 13) != 0 {
		goto a5
	}
a6:
	f0 = m.G1
	if f0 == 0 {
		goto a7
	}
a8:
	bU = ag
a9:
	f2 = m.G1
	if f2 == 0 {
		goto ba
	}
	ah = ae
	ai = bU
bb:
	f4 = m.G1
	if f4 == 0 {
		goto bc
	}
	aj = ai
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 14) != 0 {
		goto bd
	}
be:
	f8 = m.G1
	if f8 == 0 {
		goto bf
	}
bg:
	ak = aj
bh:
	ga = m.G1
	if ga == 0 {
		goto bi
	}
	al = ah
bj:
	gc = m.G1
	if gc == 0 {
		goto bk
	}
	aL = al
bl:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 15) != 0 {
		goto bm
	}
bn:
	am = aL
k:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 16) != 0 {
		goto bo
	}
bp:
	bW = am
	bX = ak
	ck = j
bq:
	gh = m.G1
	if gh != 0 {
		goto br
	}
	aM = i + 12
bs:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 17) != 0 {
		goto bt
	}
l:
	gk = m.G1
	if gk == 0 {
		goto bu
	}
bv:
	m.StepsLeft = b
	return
s:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 24
	cp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gv = *(*int64)(unsafe.Add(a, uint32(v)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = cq
	aU = ct
	aV = cr
	aW = cs
	q = gv
	goto t
a:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = g
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = h
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 24
	m.StepsLeft = b
	return
u:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	d = cA
	goto v
w:
	cC = m.G0
	aX = cC - 48
	m.G0 = aX
	aY = c + 1400
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	B = aY
	ap = cD
	i = aX
	goto x
y:
	if ap == 0 {
		goto bw
	}
bx:
	C = i + 12
	goto z
bw:
	cF = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if cF == 0 {
		goto l
	}
	goto bx
A:
	m.StepsLeft = b - 1
	cH = Fn5877(m, c, 2, C)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		e = B
		f = C
		h = q
		g = 0
		goto a
	}
	s = cH
	goto B
C:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = base.B2i32(cK != 1)
	goto D
E:
	if D != 0 {
		bp = D
		t = s
		u = q
		goto ak
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+560)))
	E = base.B2i32(cM == 0)
	goto F
G:
	if E != 0 {
		aw = E
		z = q
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+572)))
	cO = base.B2i32(a0 == 0)
	if a0 == 0 {
		aw = cO
		z = q
		goto d
	}
	F = c + 696
	goto H
I:
	aq = 0
	cQ = m.G1
	if cQ == 2 {
		goto by
	}
	a2 = aq
	a3 = aq
bz:
	cX = m.G1
	if cX == 2 {
		goto bA
	}
	ar = aq
bB:
	c4 = m.G1
	if c4 == 0 {
		goto bC
	}
	G = a2
	n = a3
bD:
	c6 = m.G1
	a4 = 0
	if base.B2i32(c6 == a4)|base.B2i32(ar == a4) != 0 {
		goto bE
	}
	at = G
bF:
	c9 = m.G1
	if c9 != 0 {
		goto bG
	}
	au = base.B2i32(at == 0)
bH:
	da = m.G1
	if da == 0 {
		goto bI
	}
	av = au
bJ:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(ar == 1) != 0 {
		goto bK
	}
m:
	dd = m.G1
	if dd == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a9 = 1
	dn = m.G1
	if dn == a9 {
		e = F
		f = s
		h = q
		g = a9
		goto a
	}
	aN = b4
	goto J
by:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a1)))
	cW = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = cW
	a3 = cV
	goto bz
o:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = a7
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = n
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	b4 = 0
	goto n
bA:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	ar = c3
	goto bB
bC:
	c5 = m.G0
	as = c5 - 32
	m.G0 = as
	G = as + 16
	n = as
	goto bD
bE:
	m.StepsLeft = b - 1
	c7 = Fn12443(m, 28446080, G)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		a6 = G
		a7 = 0
		goto o
	}
	at = c7
	goto bF
bG:
	au = at
	goto bH
bI:
	if au != 0 {
		goto m
	}
	av = n + 16
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn10330(m, av)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dc = m.G1
	if dc == a5 {
		a6 = av
		a7 = a5
		goto o
	}
	goto m
bL:
	gw = *(*int64)(unsafe.Add(a, uint32(n)+16))
	bY = 0
	m.StepsLeft = b - 1
	Fn12729(m, n, gw, bY, 1000000000, bY)
	a = m.M
	b = m.StepsLeft
	gx = int64(*(*int32)(unsafe.Add(a, uint32(n)+24)))
	bZ = *(*int64)(unsafe.Add(a, uint32(n)))
	gy = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + 32
	b0 = gx + bZ
	b1 = -1
	if uint64(b0) < uint64(bZ) {
		goto bM
	}
	b2 = b0
bN:
	if gy != 0 {
		goto bO
	}
	b3 = b2
bP:
	b4 = b3
	goto n
bM:
	b2 = b1
	goto bN
bO:
	b3 = b1
	goto bP
K:
	*(*int64)(unsafe.Add(a, uint32(F))) = aN
	goto L
M:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	H = base.B2i32(dq&64 == 0)
	goto N
O:
	if H != 0 {
		bi = H
		bj = s
		r = z
		goto U
	}
	I = i + 16
	goto P
Q:
	dt = m.G1
	if dt == 2 {
		goto bQ
	}
	k = I
	aO = 0
bR:
	dz = m.G1
	if dz == 2 {
		goto bS
	}
	bb = 0
bT:
	dG = m.G1
	if dG != 0 {
		goto bU
	}
	bc = 0
bV:
	dH = m.G1
	if dH == 0 {
		goto bW
	}
bX:
	dI = m.G1
	bd = 0
	if base.B2i32(dI == bd)|base.B2i32(bb == bd) != 0 {
		goto bY
	}
	aP = aO
bZ:
	dK = m.G1
	if dK == 0 {
		goto b0
	}
b1:
	dM = m.G1
	if dM == 0 {
		goto b2
	}
b3:
	dN = m.G1
	if dN == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dX = m.G1
	if dX == 1 {
		e = I
		f = s
		h = z
		g = 2
		goto a
	}
	K = J
	goto R
bQ:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 12
	dx = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(ba)))
	gz = *(*int64)(unsafe.Add(a, uint32(ba)+4))
	k = dy
	aO = gz
	goto bR
b5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(be))) = k
	*(*int64)(unsafe.Add(a, uint32(be)+4)) = aO
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	J = 0
	goto b
bS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bb = dF
	goto bT
bU:
	bc = 1
	goto bV
bW:
	switch bc {
	case 0:
	case 1:
		goto b1
	default:
		goto b3
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	gA = Fn12406(m)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto b5
	}
	aP = gA
	goto bZ
b0:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = b5
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = b5
	b6 = 1000000000
	b7 = base.I64_div_u_s(aP, b6)
	*(*int64)(unsafe.Add(a, uint32(k))) = b7
	dL = base.I32_div_u_s(base.I32_wrap_i64(aP-b7*b6), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(dL)
	J = 0
	goto b
b2:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(k))) = an
	J = 0
	goto b
b4:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	J = -1
	goto b
S:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gB = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if K != 0 {
		goto b6
	}
	aQ = gB
b7:
	*(*int64)(unsafe.Add(a, uint32(c+728))) = aQ
	bf = dZ * 1000
	if K != 0 {
		goto b8
	}
	ax = bf
b9:
	*(*int32)(unsafe.Add(a, uint32(c+736))) = ax
	bg = ax
	bh = bf
	b8 = aQ
	goto T
b6:
	aQ = 0
	goto b7
b8:
	ax = 0
	goto b9
V:
	bk = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bk
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c+452))) = w
	*(*int32)(unsafe.Add(a, uint32(c+364))) = w
	*(*int32)(unsafe.Add(a, uint32(c+276))) = w
	*(*int32)(unsafe.Add(a, uint32(c+188))) = w
	*(*int32)(unsafe.Add(a, uint32(c+100))) = w
	bl = c + 1348
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	L = base.B2i32(d1 != 1)
	p = bl
	goto W
X:
	bm = d2
	goto Y
Z:
	ay = L
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 3) != 0 {
		goto cb
	}
	N = ay
cc:
	d6 = m.G1
	if d6 == 0 {
		goto cd
	}
	az = N
ce:
	d7 = m.G1
	if d7 == 0 {
		x = az
		goto ad
	}
	aA = az
	goto aa
cb:
	bn = 1
	m.StepsLeft = b - 1
	d4 = Fn5878(m, c, bn, 2147483647)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == bn {
		e = ay
		f = p
		h = r
		g = 3
		goto a
	}
	N = d4
	goto cc
cd:
	bo = base.B2i32(N == 0)
	if N == 0 {
		ay = bo
		goto ca
	}
	az = bo
	goto ce
ab:
	m.StepsLeft = b - 1
	Fn5880(m, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		e = aA
		f = p
		h = r
		g = 4
		goto a
	}
	goto ac
ae:
	m.StepsLeft = b - 1
	Fn5881(m, c)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		e = x
		f = p
		h = r
		g = 5
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5879(m, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		e = x
		f = p
		h = r
		g = 6
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5882(m, c)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		e = x
		f = p
		h = r
		g = 7
		goto a
	}
	goto aj
al:
	eh = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	O = base.B2i32(eh == 0)
	goto am
an:
	if O != 0 {
		bW = O
		bX = t
		ck = u
		goto bq
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c+560)))
	P = base.B2i32(ej == 0)
	goto ao
ap:
	if P != 0 {
		aI = P
		j = u
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+572)))
	br = base.B2i32(bq == 0)
	if bq == 0 {
		aI = br
		j = u
		goto e
	}
	aB = br
	goto aq
ar:
	aC = 0
	em = m.G1
	if em == 2 {
		goto cf
	}
	bt = aC
	bu = aC
cg:
	et = m.G1
	if et == 2 {
		goto ch
	}
	aD = aC
ci:
	eA = m.G1
	if eA == 0 {
		goto cj
	}
	Q = bt
	o = bu
ck:
	eC = m.G1
	bv = 0
	if base.B2i32(eC == bv)|base.B2i32(aD == bv) != 0 {
		goto cl
	}
	aF = Q
cm:
	eF = m.G1
	if eF != 0 {
		goto cn
	}
	aG = base.B2i32(aF == 0)
co:
	eG = m.G1
	if eG == 0 {
		goto cp
	}
	aH = aG
cq:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(aD == 1) != 0 {
		goto cr
	}
p:
	eJ = m.G1
	if eJ == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eT = m.G1
	if eT == 1 {
		e = aB
		f = t
		h = u
		g = 8
		goto a
	}
	aR = cf
	goto as
cf:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bs)))
	es = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = es
	bu = er
	goto cg
r:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = by
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = o
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bx
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 8
	cf = 0
	goto q
ch:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	aD = ez
	goto ci
cj:
	eB = m.G0
	aE = eB - 32
	m.G0 = aE
	Q = aE + 16
	o = aE
	goto ck
cl:
	m.StepsLeft = b - 1
	eD = Fn12443(m, 28446080, Q)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		bx = Q
		by = 0
		goto r
	}
	aF = eD
	goto cm
cn:
	aG = aF
	goto co
cp:
	if aG != 0 {
		goto p
	}
	aH = o + 16
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn10330(m, aH)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eI = m.G1
	if eI == bw {
		bx = aH
		by = bw
		goto r
	}
	goto p
cs:
	gC = *(*int64)(unsafe.Add(a, uint32(o)+16))
	b9 = 0
	m.StepsLeft = b - 1
	Fn12729(m, o, gC, b9, 1000000000, b9)
	a = m.M
	b = m.StepsLeft
	gD = int64(*(*int32)(unsafe.Add(a, uint32(o)+24)))
	ca = *(*int64)(unsafe.Add(a, uint32(o)))
	gE = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + 32
	cb = gD + ca
	cc = -1
	if uint64(cb) < uint64(ca) {
		goto ct
	}
	cd = cb
cu:
	if gE != 0 {
		goto cv
	}
	ce = cd
cw:
	cf = ce
	goto q
ct:
	cd = cc
	goto cu
cv:
	ce = cc
	goto cw
at:
	*(*int64)(unsafe.Add(a, uint32(c+664))) = 0
	bA = c + 704
	*(*int64)(unsafe.Add(a, uint32(bA))) = aR
	bB = bA
	goto au
av:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	R = base.B2i32(eW&64 == 0)
	goto aw
ax:
	if R != 0 {
		bK = R
		bL = t
		goto aD
	}
	S = i + 16
	goto ay
az:
	eZ = m.G1
	if eZ == 2 {
		goto cx
	}
	l = S
	aS = 0
cy:
	e5 = m.G1
	if e5 == 2 {
		goto cz
	}
	bD = 0
cA:
	fc = m.G1
	if fc != 0 {
		goto cB
	}
	bE = 0
cC:
	fd = m.G1
	if fd == 0 {
		goto cD
	}
cE:
	fe = m.G1
	bF = 0
	if base.B2i32(fe == bF)|base.B2i32(bD == bF) != 0 {
		goto cF
	}
	aT = aS
cG:
	fg = m.G1
	if fg == 0 {
		goto cH
	}
cI:
	fi = m.G1
	if fi == 0 {
		goto cJ
	}
cK:
	fj = m.G1
	if fj == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ft = m.G1
	if ft == 1 {
		e = S
		f = t
		h = j
		g = 9
		goto a
	}
	U = T
	goto aA
cx:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 12
	e3 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	gF = *(*int64)(unsafe.Add(a, uint32(bC)+4))
	l = e4
	aS = gF
	goto cy
cM:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = l
	*(*int64)(unsafe.Add(a, uint32(bG)+4)) = aS
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 12
	T = 0
	goto c
cz:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bD = fb
	goto cA
cB:
	bE = 1
	goto cC
cD:
	switch bE {
	case 0:
	case 1:
		goto cI
	default:
		goto cK
	}
	goto cE
cF:
	m.StepsLeft = b - 1
	gG = Fn12406(m)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		goto cM
	}
	aT = gG
	goto cG
cH:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cg
	ch = 1000000000
	ci = base.I64_div_u_s(aT, ch)
	*(*int64)(unsafe.Add(a, uint32(l))) = ci
	fh = base.I32_div_u_s(base.I32_wrap_i64(aT-ci*ch), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(fh)
	T = 0
	goto c
cJ:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l))) = ao
	T = 0
	goto c
cL:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	T = -1
	goto c
aB:
	fv = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if U != 0 {
		goto cN
	}
	cj = gH
cO:
	*(*int64)(unsafe.Add(a, uint32(c+752))) = cj
	bH = fv * 1000
	if U != 0 {
		goto cP
	}
	aJ = bH
cQ:
	*(*int32)(unsafe.Add(a, uint32(c+760))) = aJ
	bI = aJ
	bJ = bH
	goto aC
cN:
	cj = 0
	goto cO
cP:
	aJ = 0
	goto cQ
aE:
	bM = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = bM
	bN = c + 88
	fx = *(*int32)(unsafe.Add(a, uint32(bN)))
	V = bN
	W = base.B2i32(fx == 0)
	goto aF
aG:
	if W != 0 {
		bO = W
		goto aL
	}
	X = c + 24
	goto f
aH:
	m.StepsLeft = b - 1
	fA = Fn5883(m, c, X)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = V
		f = X
		h = j
		g = 10
		goto a
	}
	goto aI
aJ:
	fD = *(*int32)(unsafe.Add(a, uint32(V)))
	if fD != 0 {
		goto f
	}
	goto aK
aM:
	bP = c + 176
	fF = *(*int32)(unsafe.Add(a, uint32(bP)))
	Y = bP
	Z = base.B2i32(fF == 0)
	goto aN
aO:
	if Z != 0 {
		bQ = Z
		goto aT
	}
	aa = c + 112
	goto g
aP:
	m.StepsLeft = b - 1
	fI = Fn5883(m, c, aa)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		e = Y
		f = aa
		h = j
		g = 11
		goto a
	}
	goto aQ
aR:
	fL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fL != 0 {
		goto g
	}
	goto aS
aU:
	bR = c + 264
	fN = *(*int32)(unsafe.Add(a, uint32(bR)))
	ab = bR
	ac = base.B2i32(fN == 0)
	goto aV
aW:
	if ac != 0 {
		bS = ac
		goto a1
	}
	ad = c + 200
	goto h
aX:
	m.StepsLeft = b - 1
	fQ = Fn5883(m, c, ad)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		e = ab
		f = ad
		h = j
		g = 12
		goto a
	}
	goto aY
aZ:
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fT != 0 {
		goto h
	}
	goto a0
a2:
	bT = c + 352
	fV = *(*int32)(unsafe.Add(a, uint32(bT)))
	ae = bT
	af = base.B2i32(fV == 0)
	goto a3
a4:
	if af != 0 {
		bU = af
		goto a9
	}
	ag = c + 288
	goto i
a5:
	m.StepsLeft = b - 1
	fY = Fn5883(m, c, ag)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		e = ae
		f = ag
		h = j
		g = 13
		goto a
	}
	goto a6
a7:
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if f1 != 0 {
		goto i
	}
	goto a8
ba:
	bV = c + 440
	f3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	ah = bV
	ai = base.B2i32(f3 == 0)
	goto bb
bc:
	if ai != 0 {
		ak = ai
		goto bh
	}
	aj = c + 376
	goto j
bd:
	m.StepsLeft = b - 1
	f6 = Fn5883(m, c, aj)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		e = ah
		f = aj
		h = j
		g = 14
		goto a
	}
	goto be
bf:
	f9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if f9 != 0 {
		goto j
	}
	goto bg
bi:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	al = base.B2i32(gb&3 == 0)
	goto bj
bk:
	if al != 0 {
		am = al
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if aK != 0 {
		am = aK
		goto k
	}
	aL = aK
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5884(m, c)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		e = aL
		f = ak
		h = j
		g = 15
		goto a
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5885(m, c)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		e = am
		f = ak
		h = j
		g = 16
		goto a
	}
	goto bp
br:
	aM = bW
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5651(m, c, 2, aM)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		e = aM
		f = bX
		h = ck
		g = 17
		goto a
	}
	goto l
bu:
	m.G0 = i + 48
	goto bv
}
func Fn5871(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, bs, bt, bu, bv, bw, w, bx, by, bz, bA, bB, bC, b, e, aI int32
	var aJ, ai, aj, bD, bE, bF, bG, bH, bI, bJ, g, bK, bL, J, d, bM int32
	var aK, aL, K, L, N, bN, aM, bO, aN, bP, bQ, aO, aP, O, bR, ak int32
	var q, aQ, al, B, P, bS, am, aR, bT, an, aS, bU, C, x, D, bV int32
	var aT, bW, Q, f, bX, bY, bZ, aU, b0, aV, b1, R, S, b2, aW, ao int32
	var b3, E, F, b4, b5, aX, b6, b7, T, p, b8, b9, ca, ap, cb, U int32
	var cc, cd, ce, cf, aq, ar, cg, ch, ci, aY, aZ, u, as, cj, a0, ck int32
	var cl, cm, cn, G, a1, co, a2, a3, V, a4, a5, at, au, av, o, cp int32
	var cq, cr, aw, ax, cs, ct, cu, W, cv, a6, a7, X, cw, cx, cy, cz int32
	var cA, ay, az, cB, cC, cD, Y, cE, r, s, cF, Z, H, t, a8, cG int32
	var y, v, a9, cH, aa, cI, cJ, I, aA, cK, ba, aB, aC, cL, bb, cM int32
	var cN, cO, cP, cQ, bc, cR, cS, aD, ab, cT, cU, cV, cW, cX, cY, cZ int32
	var bd, c0, c1, be, c2, bf, c3, c4, c5, c6, c7, c8, c9, da, bg, db int32
	var dc, dd, de, df, aE, aF, dg, bh, dh, di, dj, dk, dl, bi, dm, dn int32
	var aG, ac, do, dp, dq, dr, ds, dt, du, bj, dv, dw, bk, dx, bl, dy int32
	var dz, dA, dB, dC, dD, dE, dF, bm, dG, dH, dI, dJ, dK, ad, ae, af int32
	var ag, ah, dL, dM, dN, h, i, j, k, l, n, dO, dP, dQ, dR, dS int32
	var dT, z, dU, dV, dW int32
	var dX, dY int64
	var bn, dZ, bo, bp, bq, aH, br float64
	_, _ = b5, cd
	A = 0
	bs = m.G1
	if bs == 2 {
		goto h
	}
	b = l0
	e = l1
	aI = A
	aJ = A
	ai = A
	aj = A
i:
	bD = m.G1
	if bD == 2 {
		goto j
	}
	g = A
k:
	bK = m.G1
	if bK == 0 {
		goto l
	}
	J = aI
	d = aJ
m:
	bM = m.G1
	if bM == 0 {
		goto n
	}
	K = J
	L = ai
	N = aj
o:
	bN = m.G1
	if N != 0 {
		goto p
	}
	aM = 1
q:
	if aM != 0 {
		goto r
	}
	O = L
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	C = K
	x = O
	D = N
c:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	Q = C
	f = D
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	R = Q
	S = x
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	E = R
	F = S
z:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	T = E
	p = F
e:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	ca = m.G1
	if ca == 0 {
		goto F
	}
	U = T
G:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	cf = m.G1
	if cf == 0 {
		goto J
	}
	ar = U
K:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	ci = m.G1
	if ci == 0 {
		goto N
	}
	av = ar
	o = p
O:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	cr = m.G1
	if cr == 0 {
		goto R
	}
	ax = av
S:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
	W = ax
U:
	cv = m.G1
	if cv == 0 {
		goto V
	}
	X = W
W:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 7) != 0 {
		goto X
	}
Y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 8) != 0 {
		goto Z
	}
aa:
	cA = m.G1
	if cA == 0 {
		goto ab
	}
	az = X
ac:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 9) != 0 {
		goto ad
	}
	Y = az
ae:
	cE = m.G1
	if cE|Y == 0 {
		aE = Y
		aF = o
		goto af
	}
	r = Y
	s = o
b:
	cF = m.G1
	if cF == 0 {
		goto ag
	}
	aB = r
	aC = s
ah:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 10) != 0 {
		goto ai
	}
aj:
	df = m.G1
	if df == 0 {
		goto ak
	}
	aE = aB
	aF = aC
af:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 11) != 0 {
		goto al
	}
am:
	dK = m.G1
	if dK == 0 {
		goto an
	}
	ad = b
	ae = e
	af = aE
	ag = aF
	ah = f
d:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 12) != 0 {
		goto ao
	}
ap:
	dN = m.G1
	if dN == 0 {
		goto aq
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
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = bx
	e = bC
	aI = by
	aJ = bz
	ai = bA
	aj = bB
	goto i
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = n
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 24
	m.StepsLeft = c
	return 0
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g = bJ
	goto k
l:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b+1400))))
	J = base.B2i32(bL != 1)
	d = e*88 + b + 24
	goto m
n:
	if J != 0 {
		C = J
		x = ai
		D = aj
		goto c
	}
	aK = b + 508
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	K = aK
	L = aL
	N = base.B2i32(uint32(aL) < 500)
	goto o
p:
	aM = bN
	goto q
r:
	bO = m.G1
	aN = 0
	if base.B2i32(bO == aN)|base.B2i32(g == aN) != 0 {
		goto ar
	}
as:
	bQ = m.G1
	if bQ != 0 {
		goto at
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aO
	aP = aO
au:
	O = aP
	goto s
ar:
	m.StepsLeft = c - 1
	Fn5875(m, b, d)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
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
	aP = L
	goto au
t:
	ak = d + 44
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	if q == 0 {
		C = q
		x = O
		D = ak
		goto c
	}
	aQ = d + 36
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	al = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(d+40))) = al
	B = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = B
	P = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[42])))
	bS = base.I32_div_u_s(al-q, P)
	*(*int32)(unsafe.Add(a, uint32(b+508))) = bS + O
	am = base.B2i32(uint32(q) < uint32(al))
	if am == 0 {
		goto av
	}
	an = q
aw:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = an + P
	aS = d + 16
	bU = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bU + 1
	m.StepsLeft = c
	return an
av:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b+1400))))
	if aR != 0 {
		C = aR
		x = am
		D = P
		goto c
	}
	bT = base.B2i32(B == 0)
	if B == 0 {
		C = bT
		x = am
		D = P
		goto c
	}
	dX = *(*int64)(unsafe.Add(a, uint32(B+4)))
	*(*int64)(unsafe.Add(a, uint32(d+40))) = dX
	an = B
	goto aw
u:
	aT = d + 52
	bW = *(*int32)(unsafe.Add(a, uint32(aT)))
	Q = bW
	f = aT
	goto v
w:
	if Q != 0 {
		r = Q
		s = x
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d+84)))
	bZ = *(*int32)(unsafe.Add(a, _consts[43]))
	if bZ == b {
		goto ax
	}
	aU = 28472476
ay:
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	b1 = base.I32_div_u_s(b0, aV)
	R = base.B2i32(uint32(b1) <= uint32(bY))
	S = aV
	goto x
ax:
	aU = 28472472
	goto ay
y:
	if R != 0 {
		T = R
		p = S
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if aW != 0 {
		T = aW
		p = S
		goto e
	}
	ao = b + 548
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 65536
	E = ao
	F = b3
	goto z
A:
	m.StepsLeft = c - 1
	b5 = Fn5876(m, b, d)
	a = m.M
	c = m.StepsLeft
	aX = 1
	b6 = m.G1
	if b6 == aX {
		h = b
		i = e
		j = E
		k = F
		l = f
		n = aX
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
	Fn5875(m, b, d)
	a = m.M
	c = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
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
	ap = d + 52
	cb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cb != 0 {
		r = ap
		s = p
		goto b
	}
	U = ap
	goto G
H:
	m.StepsLeft = c - 1
	cd = Fn5876(m, b, d)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if aq != 0 {
		r = aq
		s = p
		goto b
	}
	ar = aq
	goto K
L:
	m.StepsLeft = c - 1
	Fn5741(m, b, 256)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		h = b
		i = e
		j = ar
		k = p
		l = f
		n = 4
		goto a
	}
	goto M
N:
	aY = *(*int32)(unsafe.Add(a, uint32(b+548)))
	if aY != 0 {
		at = aY
		au = p
		goto f
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if aZ != 0 {
		at = aZ
		au = p
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+84)))
	as = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	bn = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_eq(bn, float64(0)) != 0 {
		goto az
	}
	if u == 0 {
		goto aA
	}
	bo = *(*float64)(unsafe.Add(a, _consts[45]))
	cm = *(*int32)(unsafe.Add(a, uint32(d+32)))
	cn = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bp = base.F64_convert_i32_u(u)
	bq = base.F64_div(base.F64_convert_i32_u(u-(cm+cn)), base.F64_mul(base.F64_sub(float64(1), bn), bp))
	if base.F64_lt(bo, bq) != 0 {
		goto aB
	}
	aH = bq
aC:
	if base.F64_lt(aH, float64(1)) != 0 {
		goto aD
	}
	br = aH
aE:
	G = base.I32_trunc_sat_f64_u(base.F64_mul(br, bp))
g:
	a1 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a1 != 0 {
		goto aF
	}
	V = G
aG:
	if u == V {
		goto aH
	}
	a4 = V - u
aI:
	a5 = as * a4
	*(*int32)(unsafe.Add(a, uint32(b+548))) = a5
	at = a5
	au = V
f:
	av = at
	o = au
	goto O
az:
	dZ = *(*float64)(unsafe.Add(a, _consts[45]))
	G = base.I32_trunc_sat_f64_u(base.F64_mul(dZ, base.F64_convert_i32_u(u)))
	goto g
aA:
	cj = *(*int32)(unsafe.Add(a, _consts[43]))
	if cj == b {
		goto aJ
	}
	a0 = 28472476
aK:
	ck = *(*int32)(unsafe.Add(a, uint32(a0)))
	cl = base.I32_div_u_s(ck, as)
	G = cl
	goto g
aJ:
	a0 = 28472472
	goto aK
aB:
	aH = bo
	goto aC
aD:
	br = float64(1.1)
	goto aE
aF:
	co = base.I32_div_u_s(a1, as)
	a2 = co + u
	if uint32(G) < uint32(a2) {
		goto aL
	}
	a3 = a2
aM:
	V = a3
	goto aG
aL:
	a3 = G
	goto aM
aH:
	a4 = 1
	goto aI
P:
	m.StepsLeft = c - 1
	Fn5875(m, b, d)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		h = b
		i = e
		j = av
		k = o
		l = f
		n = 5
		goto a
	}
	goto Q
R:
	aw = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if aw != 0 {
		r = aw
		s = o
		goto b
	}
	ax = aw
	goto S
T:
	m.StepsLeft = c - 1
	ct = Fn5876(m, b, d)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = b
		i = e
		j = ax
		k = o
		l = f
		n = 6
		goto a
	}
	W = ct
	goto U
V:
	if W != 0 {
		r = W
		s = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+784)))
	a7 = base.B2i32(a6 == 0)
	if a6 == 0 {
		aB = a7
		aC = o
		goto ah
	}
	X = a7
	goto W
X:
	m.StepsLeft = c - 1
	Fn5741(m, b, 256)
	a = m.M
	c = m.StepsLeft
	cx = m.G1
	if cx == 1 {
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
	Fn5875(m, b, d)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if ay != 0 {
		r = ay
		s = o
		goto b
	}
	az = ay
	goto ac
ad:
	m.StepsLeft = c - 1
	cC = Fn5876(m, b, d)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = b
		i = e
		j = az
		k = o
		l = f
		n = 9
		goto a
	}
	Y = cC
	goto ae
ag:
	Z = e*88 + b
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(Z+72))) = H
	t = *(*int32)(unsafe.Add(a, uint32(H)))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	*(*int32)(unsafe.Add(a, uint32(Z+60))) = t
	*(*uint16)(unsafe.Add(a, uint32(H+20))) = uint16(a8)
	cG = *(*int32)(unsafe.Add(a, uint32(H+40)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	y = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(Z - -64))) = y
	v = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*int32)(unsafe.Add(a, uint32(Z+68))) = v
	a9 = b + 508
	cH = *(*int32)(unsafe.Add(a, uint32(a9)))
	aa = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[42])))
	cI = base.I32_div_u_s(y-t, aa)
	*(*int32)(unsafe.Add(a, uint32(a9))) = cH + cI
	if uint32(y) <= uint32(t) {
		goto aN
	}
	I = t
aO:
	*(*int32)(unsafe.Add(a, uint32(d+36))) = aa + I
	aA = d + 16
	cK = *(*int32)(unsafe.Add(a, uint32(aA)))
	ba = cK + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba
	if I == 0 {
		ad = aA
		ae = ba
		af = I
		ag = y
		ah = v
		goto d
	}
	m.StepsLeft = c
	return I
aN:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+1400))))
	if cJ != 0 {
		ad = b
		ae = aa
		af = t
		ag = y
		ah = v
		goto d
	}
	if v == 0 {
		ad = b
		ae = aa
		af = t
		ag = y
		ah = v
		goto d
	}
	dY = *(*int64)(unsafe.Add(a, uint32(v+4)))
	*(*int64)(unsafe.Add(a, uint32(d+40))) = dY
	I = v
	goto aO
ai:
	bb = 0
	cM = m.G1
	if cM == 2 {
		goto aP
	}
	aD = 25327638
	ab = bb
aQ:
	cT = m.G1
	if cT == 2 {
		goto aR
	}
	bd = bb
aS:
	c0 = m.G1
	if c0 == 0 {
		goto aT
	}
aU:
	c2 = m.G1
	bf = 0
	if base.B2i32(c2 == bf)|base.B2i32(bd == bf) != 0 {
		goto aV
	}
aW:
	c4 = m.G1
	if c4 == 0 {
		goto aX
	}
aY:
	de = m.G1
	if de == 1 {
		h = b
		i = e
		j = aB
		k = aC
		l = f
		n = 10
		goto a
	}
	goto aj
aP:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bc)))
	cS = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aD = cR
	ab = cS
	goto aQ
aZ:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aD
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ab
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	goto aY
aR:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bd = cZ
	goto aS
aT:
	c1 = m.G0
	be = c1 - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ab
	goto aU
aV:
	m.StepsLeft = c - 1
	Fn5078(m, aD, ab)
	a = m.M
	c = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aZ
	}
	goto aW
aX:
	m.StepsLeft = c - 1
	Fn5081(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bh = 0
	dh = m.G1
	if dh == 2 {
		goto a0
	}
	aG = 25327555
	ac = bh
a1:
	do = m.G1
	if do == 2 {
		goto a2
	}
	bj = bh
a3:
	dv = m.G1
	if dv == 0 {
		goto a4
	}
a5:
	dx = m.G1
	bl = 0
	if base.B2i32(dx == bl)|base.B2i32(bj == bl) != 0 {
		goto a6
	}
a7:
	dz = m.G1
	if dz == 0 {
		goto a8
	}
a9:
	dJ = m.G1
	if dJ == 1 {
		h = b
		i = e
		j = aE
		k = aF
		l = f
		n = 11
		goto a
	}
	goto am
a0:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 8
	dl = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(bi)))
	dn = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aG = dm
	ac = dn
	goto a1
ba:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aG
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ac
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	goto a9
a2:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bj = du
	goto a3
a4:
	dw = m.G0
	bk = dw - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ac
	goto a5
a6:
	m.StepsLeft = c - 1
	Fn5078(m, aG, ac)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto ba
	}
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn5081(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = c - 1
	Fn5601(m)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		h = ad
		i = ae
		j = af
		k = ag
		l = ah
		n = 12
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eQ = Fn7636(m, al, 11, 25313587, 3441)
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
	fm = *(*int32)(unsafe.Add(a, _consts[47]))
	ap = fm
	goto bn
bo:
	cU = 0
	m.StepsLeft = b - 1
	Fn5050(m, ap, 25238196, cU)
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
	c3 = base.B2i32(Z == 27750832)
	if Z == 27750832 {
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
	Fn5090(m, aq, 27750832)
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
	fL = Fn6611(m, B, ar, c)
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
	c9 = Fn11107(m)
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
	fU = Fn9178(m, L, g, f, d, e)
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
	if at == 27750832 {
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
	Fn5090(m, N, 27750832)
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
	f5 = Fn6611(m, O, au, c)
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
	gb = Fn6611(m, y, aw, z)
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
	gh = Fn6298(m, g)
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
	Fn9531(m, G)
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
	Fn5194(m, G)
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
		he = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn5050(m, aB, 25238196, dy)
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
	Fn10160(m)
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
	hl = *(*int32)(unsafe.Add(a, _consts[47]))
	bm = hl
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5050(m, bm, 27750608, 0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3322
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
	if aJ == 27750832 {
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
	Fn5090(m, aI, 27750832)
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
	h6 = *(*int32)(unsafe.Add(a, _consts[48]))
	aL = h6
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn5050(m, aL, 25376732, 0)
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
	Fn5091(m, ad, 25218823)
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
	bK = 3319
	bL = aQ
	bM = 3320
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
	dT = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dT
	bO = dT
	bP = bN
	goto c9
da:
	m.StepsLeft = b - 1
	iL = Fn5267(m, bO, bK, bL, bM, aS)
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
	Fn5091(m, Y, 25218823)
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
	i3 = *(*int32)(unsafe.Add(a, _consts[48]))
	aU = i3
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5050(m, aU, 25376921, 0)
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
	i8 = *(*int32)(unsafe.Add(a, _consts[24]))
	a0 = i8
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5050(m, a0, 25376004, 0)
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
	Fn5091(m, a1, 25218823)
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
	jg = *(*int32)(unsafe.Add(a, _consts[48]))
	a2 = jg
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5050(m, a2, 25376921, 0)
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
	jl = *(*int32)(unsafe.Add(a, _consts[24]))
	a3 = jl
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5050(m, a3, 25376004, 0)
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
	jq = *(*int32)(unsafe.Add(a, _consts[48]))
	a4 = jq
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5050(m, a4, 25376921, 0)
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
	jv = *(*int32)(unsafe.Add(a, _consts[49]))
	cF = jv
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5050(m, cF, 25375640, 0)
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
func Fn6953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ch, ci, cj, ck, cl, c, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, f, g, J, z, K int32
	var h, i, aS, aT, bo, bp, aU, bq, br, bs, aV, S, bt, bu, T, cG int32
	var cH, cI, cJ, cK, cL, cM, k, cN, cO, bv, bw, aW, bx, cP, by, ak int32
	var al, aX, l, n, am, an, cQ, bz, bA, bB, bC, bD, bE, bF, ao, aY int32
	var U, V, bG, bH, cR, cS, cT, ap, W, cU, bI, cV, cW, aq, cX, bJ int32
	var aZ, bK, bL, ar, a0, bM, as, j, X, cY, at, cZ, bN, au, av, c0 int32
	var c1, bO, bP, bQ, a1, c2, bR, bS, Y, aw, ax, ay, A, az, B, c3 int32
	var c4, bT, c5, L, c6, a2, a3, bU, a4, a5, Z, c7, c8, aA, c9, da int32
	var db, aB, dc, a6, dd, aa, ab, ac, bV, bW, de, df, dg, aC, N, dh int32
	var di, dj, ad, dk, bX, a7, a8, a9, dl, aD, aE, bY, aF, ae, aG, aH int32
	var aI, dm, dn, af, do, dp, dq, aJ, dr, aK, O, C, D, E, F, G int32
	var H, I, ds, dt, ag, du, bZ, dv, dw, b0, b1, dx, b2, dy, b3, b4 int32
	var ba, aL, dz, b5, dA, dB, P, dC, bb, bc, b6, bd, be, dD, dE, dF int32
	var b7, aM, aN, Q, ah, dG, dH, b8, dI, ai, aO, dJ, b9, dK, dL, R int32
	var dM, bf, bg, aP, aQ, dN, bh, bi, bj, bk, dO, dP, ca, cb, cc, cd int32
	var bl, dQ, dR, ce, bm, bn, dS, dT, dU, aR, dV, cf, cg, aj, dW, o int32
	var p, q, r, s, t, u, v, w, x, y, dX, dY, dZ, d0, d1, d2 int32
	var d, d3, d4, d5 int32
	e = 0
	ch = m.G1
	if ch == 2 {
		goto g
	}
	f = l0
	g = l1
	J = l2
	z = l3
	K = l4
	h = l5
	i = l6
	aS = l7
	aT = e
	bo = e
	bp = e
	aU = e
	bq = e
	br = e
	bs = e
	aV = e
	S = e
	bt = e
	bu = e
	T = e
h:
	cG = m.G1
	if cG == 2 {
		goto i
	}
	k = e
j:
	cN = m.G1
	if cN == 0 {
		goto k
	}
	ak = bo
	al = bp
	aX = bq
	l = br
	n = bs
	am = bt
	an = bu
l:
	cQ = m.G1
	if cQ == 0 {
		goto m
	}
	bF = aT
	ao = al
	aY = aX
n:
	U = bF
	V = ak
	bG = aU
	bH = aV
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = m.G1
	if cR == 0 {
		goto p
	}
	ap = bG
	W = bH
q:
	cU = m.G1
	bI = 0
	if base.B2i32(cU == bI)|base.B2i32(k == bI) != 0 {
		goto r
	}
	aq = ap
s:
	cX = m.G1
	if cX == 0 {
		goto t
	}
	bK = U
	bL = V
u:
	ar = bK
	a0 = bL
	bM = ao
	as = aq
	j = aY
	X = W
v:
	cY = m.G1
	if cY != 0 {
		goto w
	}
	at = base.B2i32(4294967293 < uint32(l-1))
x:
	cZ = m.G1
	if cZ == 0 {
		goto y
	}
	au = a0
	av = at
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	Y = ar
	aw = au
	ax = av
	ay = as
	A = l
	az = S
	B = T
B:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	L = aw
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	a4 = ay
	a5 = X
	Z = az
F:
	c7 = m.G1
	if c7 == 0 {
		goto G
	}
	aA = L
H:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
	aB = aA
J:
	dc = m.G1
	if dc == 0 {
		goto K
	}
	a6 = aB
d:
	dd = m.G1
	if dd != 0 {
		goto L
	}
	aa = i + 8
M:
	ab = Y
	ac = ax
	bV = a4
	bW = a5
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto O
	}
	aC = bV
	N = bW
P:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 3) != 0 {
		goto Q
	}
	ad = aC
R:
	dk = m.G1
	if dk == 0 {
		goto S
	}
	a8 = ab
	a9 = ac
T:
	dl = m.G1
	if dl == 0 {
		aK = g
		O = a8
		C = aa
		D = a9
		E = ad
		F = A
		G = N
		H = Z
		I = B
		goto c
	}
	aD = a8
	aE = aa
	bY = a9
	aF = ad
	ae = A
	aG = N
	aH = Z
	aI = B
U:
	dm = m.G1
	if dm == 0 {
		goto V
	}
	af = bY
W:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(k == 4) != 0 {
		goto X
	}
	aJ = g
Y:
	dr = m.G1
	if dr == 0 {
		goto Z
	}
	aK = aJ
	O = aD
	C = aE
	D = af
	E = aF
	F = ae
	G = aG
	H = aH
	I = aI
c:
	ds = m.G1
	if ds == 0 {
		goto aa
	}
	ag = aK
ab:
	du = m.G1
	if ag != 0 {
		goto ac
	}
	bZ = 1
ad:
	if bZ == 0 {
		aM = ag
		aN = O
		Q = C
		ah = D
		goto e
	}
	dv = m.G1
	if dv == 0 {
		goto ae
	}
	ba = ag
	aL = O
af:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(k == 5) != 0 {
		goto ag
	}
	P = aL
ah:
	dC = m.G1
	if dC == 0 {
		goto ai
	}
	bd = ba
	be = P
aj:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(k == 6) != 0 {
		goto ak
	}
	b7 = bd
al:
	aM = b7
	aN = be
	Q = C
	ah = D
e:
	dG = m.G1
	if dG == 0 {
		goto am
	}
	ai = aM
	aO = aN
an:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 7) != 0 {
		goto ao
	}
	R = aO
ap:
	dM = m.G1
	if dM == 0 {
		goto aq
	}
	aP = ai
	aQ = R
ar:
	dN = m.G1
	if dN == 0 {
		goto as
	}
	bh = aP
	bi = aQ
	bj = Q
	bk = ah
f:
	dO = m.G1
	if dO != 0 {
		goto at
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	ca = dP >> 15
au:
	cb = bh
	cc = bi
	cd = bj
	bl = ca
av:
	dQ = m.G1
	if dQ == 0 {
		goto aw
	}
	bm = cc
	bn = cd
ax:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(k == 8) != 0 {
		goto ay
	}
	aR = j
az:
	dV = m.G1
	if dV == 0 {
		goto aA
	}
aB:
	aj = bm
b:
	dW = m.G1
	if dW == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 80
	cl = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = cm
	g = cF
	J = cn
	z = co
	K = cp
	h = cq
	i = cr
	aS = cs
	aT = ct
	bo = cv
	bp = cu
	aU = cw
	bq = cx
	br = cy
	bs = cz
	aV = cA
	S = cB
	bt = cC
	bu = cD
	T = cE
	goto h
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = y
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = x
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 80
	m.StepsLeft = b
	return 0
i:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	k = cM
	goto j
k:
	cO = m.G0
	bv = 32
	bw = cO - bv
	m.G0 = bw
	aW = 1
	bx = *(*int32)(unsafe.Add(a, uint32(h+bv)))
	cP = *(*int32)(unsafe.Add(a, uint32(h+28)))
	by = *(*int32)(unsafe.Add(a, uint32(h+24)))
	ak = by
	al = base.B2i32(by == 0)
	aX = aW
	l = bx
	n = bw
	am = base.B2i32(uint32(aW) < uint32(bx+aW))
	an = cP
	goto l
m:
	if al != 0 {
		ar = aT
		a0 = ak
		bM = al
		as = aU
		j = aX
		X = aV
		goto v
	}
	bz = am
	bA = ak
	bB = 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = bB + 2
	bD = bz + 1
	bE = *(*int32)(unsafe.Add(a, uint32(bA+32)))
	if bE != 0 {
		bz = bD
		bA = bE
		bB = bC
		goto aD
	}
	bF = bD
	ao = i + 8
	aY = bC
	goto n
p:
	cS = *(*int32)(unsafe.Add(a, uint32(V+24)))
	cT = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = cT + U
	W = cS
	goto q
r:
	m.StepsLeft = b - 1
	cV = Fn6981(m, f, g, z, K, W, i, ap)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		o = g
		p = U
		q = V
		r = ao
		s = ap
		t = aY
		u = l
		v = W
		w = S
		x = T
		y = 0
		goto a
	}
	aq = cV
	goto s
t:
	if aq == 0 {
		goto aE
	}
	bJ = U - 1
	aZ = *(*int32)(unsafe.Add(a, uint32(V+32)))
	if aZ != 0 {
		U = bJ
		V = aZ
		bG = aq
		bH = W
		goto o
	}
	bK = bJ
	bL = aZ
	goto u
aE:
	aj = 0
	goto b
w:
	at = bM
	goto x
y:
	if at != 0 {
		aK = g
		O = ar
		C = a0
		D = at
		E = as
		F = l
		G = X
		H = S
		I = T
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	au = bN
	av = base.B2i32(bN&32512 != 19200)
	goto z
A:
	if av != 0 {
		aD = ar
		aE = au
		bY = av
		aF = as
		ae = l
		aG = X
		aH = S
		aI = T
		goto U
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bO = 28
	bP = *(*int32)(unsafe.Add(a, uint32(l+bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+bO)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	c2 = base.B2i32(a1 == -1)
	if a1 == -1 {
		goto aF
	}
	bR = 7
aG:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bR
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bQ<<(uint(bS)%32) | bS
	Y = bQ
	aw = n + 16
	ax = bP
	ay = au >> 15
	A = c2
	az = c1
	B = a1
	goto B
aF:
	bR = 5
	goto aG
C:
	m.StepsLeft = b - 1
	c4 = Fn6750(m, f, ay, az, 49, 2, aw)
	a = m.M
	b = m.StepsLeft
	bT = 1
	c5 = m.G1
	if c5 == bT {
		o = g
		p = Y
		q = aw
		r = ax
		s = ay
		t = j
		u = A
		v = X
		w = az
		x = B
		y = bT
		goto a
	}
	L = c4
	goto D
E:
	a2 = z + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = a3
	*(*int32)(unsafe.Add(a, uint32(a2))) = L
	bU = a3 + 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = L
	a4 = bU
	a5 = a3
	Z = a2
	goto F
G:
	if A != 0 {
		a6 = L
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aA = Y + c8 + 1
	goto H
I:
	m.StepsLeft = b - 1
	da = Fn6981(m, f, g, z, K, B, i, aA)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		o = g
		p = Y
		q = aA
		r = ax
		s = a4
		t = j
		u = A
		v = a5
		w = Z
		x = B
		y = 2
		goto a
	}
	aB = da
	goto J
K:
	if aB != 0 {
		a6 = aB
		goto d
	}
	aj = 0
	goto b
L:
	aa = a6
	goto M
O:
	df = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)))
	aC = dg + ab
	N = df
	goto P
Q:
	m.StepsLeft = b - 1
	di = Fn6981(m, f, g, z, K, N, i, aC)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		o = g
		p = ab
		q = aa
		r = ac
		s = aC
		t = j
		u = A
		v = N
		w = Z
		x = B
		y = 3
		goto a
	}
	ad = di
	goto R
S:
	if ad == 0 {
		goto aH
	}
	bX = ab - 1
	a7 = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	if a7 != 0 {
		ab = bX
		ac = a7
		bV = ad
		bW = N
		goto N
	}
	a8 = bX
	a9 = a7
	goto T
aH:
	aj = 0
	goto b
V:
	dn = *(*int32)(unsafe.Add(a, uint32(i+8)))
	af = dn + 1
	goto W
X:
	m.StepsLeft = b - 1
	dp = Fn6981(m, f, g, z, K, ae, i, af)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		o = g
		p = aD
		q = aE
		r = af
		s = aF
		t = j
		u = ae
		v = aG
		w = aH
		x = aI
		y = 4
		goto a
	}
	aJ = dp
	goto Y
Z:
	if aJ != 0 {
		aK = aJ
		O = aD
		C = aE
		D = af
		E = aF
		F = ae
		G = aG
		H = aH
		I = aI
		goto c
	}
	aj = 0
	goto b
aa:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	ag = dt
	goto ab
ac:
	bZ = du
	goto ad
ae:
	if an != 0 {
		bd = ag
		be = O
		goto aj
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	b0 = dw - -64
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b1 != 0 {
		goto aI
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f+4)))
	b2 = dx + 36
	dy = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = b2
	b4 = dy
aJ:
	ba = b3
	aL = b4
	goto af
aI:
	b3 = b0
	b4 = b1
	goto aJ
ag:
	b5 = 0
	m.StepsLeft = b - 1
	dA = Fn6747(m, f, aL, -1, 14, b5, b5)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		o = ba
		p = aL
		q = C
		r = D
		s = E
		t = j
		u = F
		v = G
		w = H
		x = I
		y = 5
		goto a
	}
	P = dA
	goto ah
ai:
	bb = J + 12
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(bb))) = P
	b6 = bc + 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = P
	aM = b6
	aN = P
	Q = bc
	ah = bb
	goto e
ak:
	m.StepsLeft = b - 1
	dE = Fn6757(m, f, J, an, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		o = bd
		p = be
		q = C
		r = D
		s = E
		t = j
		u = F
		v = G
		w = H
		x = I
		y = 6
		goto a
	}
	b7 = dE
	goto al
am:
	if aS != 0 {
		aP = aM
		aQ = aN
		goto ar
	}
	if h != 0 {
		goto aK
	}
	b8 = -1
aL:
	dI = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ai = dI
	aO = b8
	goto an
aK:
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	b8 = dH >> 15
	goto aL
ao:
	b9 = 0
	m.StepsLeft = b - 1
	dK = Fn6747(m, f, aO, ai, 18, b9, b9)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		o = ai
		p = aO
		q = Q
		r = ah
		s = E
		t = j
		u = F
		v = G
		w = H
		x = I
		y = 7
		goto a
	}
	R = dK
	goto ap
aq:
	bf = J + 12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = bg
	*(*int32)(unsafe.Add(a, uint32(bf))) = R
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = R
	bh = ai
	bi = R
	bj = bg
	bk = bf
	goto f
as:
	if h != 0 {
		bh = aP
		bi = aQ
		bj = Q
		bk = ah
		goto f
	}
	cb = aP
	cc = aQ
	cd = Q
	bl = -1
	goto av
at:
	ca = bk
	goto au
aw:
	dR = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if am != 0 {
		goto aM
	}
	ce = 1
aN:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	bm = 1
	bn = dR
	goto ax
aM:
	ce = 3
	goto aN
ay:
	m.StepsLeft = b - 1
	dT = Fn6750(m, f, bl, bn, 49, 2, n)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = cb
		p = bm
		q = bn
		r = bl
		s = E
		t = j
		u = F
		v = G
		w = H
		x = I
		y = 8
		goto a
	}
	aR = dT
	goto az
aA:
	cf = J + 12
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = cg
	*(*int32)(unsafe.Add(a, uint32(cf))) = aR
	*(*int32)(unsafe.Add(a, uint32(cg+4))) = aR
	goto aB
aC:
	m.G0 = n + 32
	m.StepsLeft = b
	return aj
}
func Fn7057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cW = Fn6750(m, h, N, O, 49, 2, an)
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
	Fn7063(m, h, C, i, d)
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
	Fn7057(m, h, C, i, d)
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
	Fn7063(m, h, ar, i, d)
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
	dm = Fn6750(m, h, N, O, 49, 2, o)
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
	Fn7063(m, h, X, i, d)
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
	dx = Fn6750(m, h, N, O, 49, 2, aw)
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
	Fn7063(m, h, E, i, d)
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
	Fn7057(m, h, E, i, d)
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
func Fn7651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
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
	l = an
	au = n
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
	ap = ca
	aT = t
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
	bd = ap
	aW = aT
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
	dS = Fn10551(m, u, c+108)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, _consts[4]))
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
	l = dS
	au = c + 101
	goto B
U:
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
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
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	cP = base.B2i32(bS != 68)
	if bS != 68 {
		aP = d
		aQ = cP
		aR = o
		aS = j
		af = c
		ap = bb
		aT = t
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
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
	bV = 25404223
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bV
	cR = *(*int32)(unsafe.Add(a, _consts[24]))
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
		ap = l
		aT = t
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
	cD = int32(*(*int8)(unsafe.Add(a, uint32(aH&255)+uint32(_consts[50]))))
	if uint32(y) <= uint32(cD) {
		goto m
	}
	bF = z + 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	cE = int32(*(*int8)(unsafe.Add(a, uint32(bG)+uint32(_consts[50]))))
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
	ao = Fn10551(m, c+32, c+108)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))))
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
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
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
	bV = 25348025
	goto ac
E:
	m.StepsLeft = b - 1
	Fn5050(m, ae, 25274010, ad)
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
		bd = i
		aW = t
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
	di = *(*int32)(unsafe.Add(a, _consts[24]))
	al = di
	goto aH
aI:
	b1 = 0
	m.StepsLeft = b - 1
	Fn5050(m, al, 25235307, b1)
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
	dn = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	do = Fn12691(m, D)
	a = m.M
	b = m.StepsLeft
	a1 = do
	a2 = dn
	goto aN
aO:
	m.StepsLeft = b - 1
	dq = Fn9487(m, a2, D, a1, aj)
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
	dE = *(*int32)(unsafe.Add(a, _consts[24]))
	a4 = dE
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5050(m, a4, 25385007, C)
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
func Fn7956(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, eX, eY, eZ, e0, e1, u, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var o, ab, T, cj, ck, U, V, W, X, fb, fc, fd, fe, ff, fg, fh int32
	var d, fi, cl, cm, ba, c, fj, cn, co, fk, fl, fm, fn, fo, bb, fp int32
	var fq, fr, ao, bc, cp, fs, ft, fu, fv, fw, fx, fy, cq, fz, fA, bd int32
	var fB, cr, cs, fC, fD, ct, fE, fF, fG, fH, fI, fJ, fK, be, fL, fM int32
	var fN, cu, fO, L, fP, fQ, fR, cv, fS, cw, fT, cx, fU, fV, cy, cz int32
	var fW, bf, cA, fX, ap, aq, ar, fY, fZ, f0, cB, f1, bg, bh, f2, as int32
	var f3, f4, f5, f6, f7, bi, f8, f9, ga, at, bj, cC, gb, gc, gd, ge int32
	var gf, gg, gh, cD, gi, gj, bk, gk, cE, cF, gl, gm, cG, gn, gp, gq int32
	var gr, gs, gt, gu, bl, gv, gw, gx, cH, gy, e, gz, cI, gA, cJ, cK int32
	var cL, cM, D, cN, au, cO, cP, cQ, gB, cR, cS, Y, v, N, av, cT int32
	var gC, O, gD, ac, gE, cU, gF, cV, gG, gH, cW, bm, gI, cX, gJ, gK int32
	var gL, gM, gN, bn, gO, gP, gQ, bo, ad, bp, gR, gS, gT, gU, gV, gW int32
	var gX, bq, gY, gZ, aw, g0, cY, cZ, g1, g2, ax, g3, g4, br, g5, g6 int32
	var c0, g7, c1, g8, c2, c3, c4, g9, ha, hb, hc, hd, he, bs, hf, hg int32
	var hh, c5, hi, c6, hj, c7, c8, c9, bt, P, hk, da, db, dc, ay, dd int32
	var de, az, aA, aB, hl, df, bu, hm, hn, ho, dg, bv, ae, Z, p, q int32
	var hp, hq, aC, hr, Q, hs, ht, hu, hv, hw, w, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, r, af, bw, aD, bx, dh, di, dj, by, hG, hH, hI int32
	var hJ, hK, hL, hM, bz, hN, hO, dk, hP, hQ, hR, dl, dm, hS, hT, aE int32
	var aF, bA, bB, hU, dn, hV, hW, do, hX, dp, hY, hZ, dq, h0, h1, h2 int32
	var aG, bC, bD, bE, h3, h4, dr, h5, ds, h6, dt, du, dv, dw, dx, h7 int32
	var h8, h9, ia, ib, ic, x, id, ie, ig, ih, ii, ij, aH, ik, il, im int32
	var dy, in, io, dz, E, aI, F, ip, G, dA, dB, dC, dD, ag, dE, iq int32
	var aJ, ir, dF, is, it, aK, iu, bF, bG, iv, bH, bI, iw, dG, ix, iy int32
	var dH, bJ, ah, aa, iz, iA, aL, iB, R, iC, iD, iE, iF, iG, y, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, s, ai, bK, aM, bL, dI, dJ, dK int32
	var bM, iQ, iR, iS, iT, iU, iV, iW, bN, iX, iY, dL, iZ, i0, i1, dM int32
	var dN, i2, i3, aN, aO, bO, bP, i4, dO, i5, i6, dP, i7, dQ, i8, i9 int32
	var dR, ja, jb, jc, aP, bQ, bR, bS, jd, je, dS, jf, dT, jg, dU, dV int32
	var dW, dX, dY, jh, ji, jj, jk, jl, jm, z, jn, jo, jp, jq, jr, js int32
	var aQ, jt, ju, jv, dZ, jw, jx, d0, H, aR, I, jy, J, d1, d2, d3 int32
	var d4, aj, d5, jz, aS, jA, d6, jB, jC, aT, jD, bT, bU, jE, bV, bW int32
	var jF, d7, jG, jH, d8, bX, ak, aU, jI, d9, bY, jJ, S, jK, jL, jM int32
	var jN, jO, A, jP, jQ, jR, jS, jT, jU, jV, jW, jX, t, al, bZ, aV int32
	var b0, ea, eb, ec, b1, jY, jZ, j0, j1, j2, j3, j4, b2, j5, j6, ed int32
	var j7, j8, j9, ee, ef, ka, kb, aW, aX, b3, b4, kc, eg, kd, ke, eh int32
	var kf, ei, kg, kh, ej, ki, kj, kk, aY, b5, b6, b7, kl, km, ek, kn int32
	var el, ko, em, en, eo, ep, eq, kp, kq, kr, ks, kt, ku, B, kv, kw int32
	var kx, ky, kz, er, kA, aZ, a0, kB, a1, kC, kD, kE, kF, kG, b8, kH int32
	var kI, kJ, es, et, eu, kK, kL, kM, kN, kO, kP, kQ, ev, kR, kS, ew int32
	var kT, a2, b9, am, kU, ex, ey, kV, kW, kX, ez, eA, kY, kZ, eB, ca int32
	var eC, a3, cb, k0, eD, k1, k2, eE, k3, a4, k4, k5, k6, k7, k8, k9 int32
	var la, lb, cc, lc, ld, le, eF, lf, cd, lg, lh, a5, eG, li, a6, lj int32
	var lk, ll, lm, ln, ce, lo, lp, lq, eH, eI, eJ, lr, ls, lt, lu, lv int32
	var lw, lx, eK, ly, lz, eL, lA, a7, cf, an, lB, eM, eN, lC, lD, lE int32
	var eO, eP, lF, lG, eQ, cg, eR, a8, ch, lH, eS, lI, lJ, eT, lK, a9 int32
	var lL, lM, lN, lO, lP, lQ, lR, lS, ci, lT, lU, lV, eU, lW, eV, lX int32
	var lY, eW, lZ, l3, f, g, h, i, j, k, l, n, l4, l5, l6, l7 int32
	var l8, l9, C, ma, mb, mc int32
	K = 0
	eX = m.G1
	if eX == 2 {
		goto s
	}
	o = l0
	ab = l1
	T = l2
	cj = K
	ck = K
	U = K
	V = K
	W = K
	X = K
t:
	fb = m.G1
	if fb == 2 {
		goto u
	}
	d = K
v:
	fi = m.G1
	if fi == 0 {
		goto w
	}
	ba = cj
	c = ck
x:
	fj = m.G1
	cn = 0
	if base.B2i32(fj == cn)|base.B2i32(d == cn) != 0 {
		goto y
	}
	L = ba
z:
	fP = m.G1
	if fP == 0 {
		goto A
	}
B:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	cw = ab
D:
	fT = m.G1
	if fT == 0 {
		goto E
	}
	ap = cw
	aq = T
	ar = L
F:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
H:
	f0 = m.G1
	if f0 == 0 {
		goto I
	}
	bg = ap
	bh = aq
J:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	e = W
L:
	gz = m.G1
	if gz == 0 {
		goto M
	}
	cK = bg
	cL = ar
	cM = U
	D = V
N:
	cN = cK
	au = bh
	cO = cL
	cP = cM
	cQ = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = m.G1
	if gB == 0 {
		goto P
	}
	cR = cN
	cS = au
Q:
	Y = cR
	v = cS
	N = cO
	av = cP
	cT = cQ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = m.G1
	if gC != 0 {
		goto S
	}
	O = base.B2i32(N&D == 0)
T:
	gD = m.G1
	if gD == 0 {
		goto U
	}
	ac = av
V:
	gE = m.G1
	if ac != 0 {
		goto W
	}
	cU = 1
X:
	if cU != 0 {
		goto Y
	}
	bm = ac
Z:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	c6 = Y
ab:
	hj = m.G1
	if hj == 0 {
		goto ac
	}
	bt = c6
	P = bm
ad:
	hk = m.G1
	if hk == 0 {
		goto ae
	}
	de = bt
	az = v
	aA = N
	aB = O
af:
	hl = m.G1
	if hl == 0 {
		goto ag
	}
	bu = de
ah:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(d == 6) != 0 {
		goto ai
	}
	dg = bu
aj:
	bv = dg
	ae = az
	Z = aA
	p = P
	q = aB
d:
	hp = m.G1
	if hp == 0 {
		goto ak
	}
	aC = bv
al:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(d == 7) != 0 {
		goto am
	}
an:
	ii = m.G1
	if ii == 0 {
		goto ao
	}
	aH = aC
ap:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 8) != 0 {
		goto aq
	}
	dy = aH
ar:
	in = m.G1
	if in == 0 {
		goto as
	}
	E = dy
	aI = ae
	F = D
at:
	ip = m.G1
	if ip == 0 {
		goto au
	}
	dB = aI
	dC = Z
av:
	dD = dB
	ag = dC
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E&ag != 0 {
		goto ax
	}
	dE = 25342963
ay:
	iq = m.G1
	if iq != 0 {
		goto az
	}
	aJ = dE
aA:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(d == 9) != 0 {
		goto aB
	}
	aK = aJ
aC:
	iu = m.G1
	if iu == 0 {
		goto aD
	}
	bG = ag
aE:
	iv = m.G1
	if iv == 0 {
		bJ = E
		ah = aK
		aa = bG
		goto e
	}
	bH = aK
	bI = bG
aF:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	dH = E
aH:
	bJ = dH
	ah = bH
	aa = bI
e:
	iz = m.G1
	if iz == 0 {
		goto aI
	}
	aL = bJ
aJ:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(d == 11) != 0 {
		goto aK
	}
aL:
	jr = m.G1
	if jr == 0 {
		goto aM
	}
	aQ = aL
aN:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(d == 12) != 0 {
		goto aO
	}
	dZ = aQ
aP:
	jw = m.G1
	if jw == 0 {
		goto aQ
	}
	H = dZ
	aR = ah
	I = F
aR:
	jy = m.G1
	if jy == 0 {
		goto aS
	}
	d2 = aR
	d3 = aa
aT:
	d4 = d2
	aj = d3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H&aj != 0 {
		goto aV
	}
	d5 = 25342963
aW:
	jz = m.G1
	if jz != 0 {
		goto aX
	}
	aS = d5
aY:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(d == 13) != 0 {
		goto aZ
	}
	aT = aS
a0:
	jD = m.G1
	if jD == 0 {
		goto a1
	}
	bU = aj
a2:
	jE = m.G1
	if jE == 0 {
		bX = H
		ak = aT
		aU = bU
		goto f
	}
	bV = aT
	bW = bU
a3:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(d == 14) != 0 {
		goto a4
	}
	d8 = H
a5:
	bX = d8
	ak = bV
	aU = bW
f:
	jI = m.G1
	if jI == 0 {
		goto a6
	}
	bY = bX
a7:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(d == 15) != 0 {
		goto a8
	}
a9:
	kz = m.G1
	if kz == 0 {
		goto ba
	}
	aZ = bY
	a0 = aU
bb:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(d == 16) != 0 {
		goto bc
	}
	cd = ak
bd:
	lg = m.G1
	lh = m.G1
	if lh != 0 {
		goto be
	}
	a5 = base.B2i32(aZ != cd)
bf:
	if a5 != 0 {
		goto bg
	}
	eG = 1
bh:
	if eG != 0 {
		goto bi
	}
bj:
	lY = m.G1
	if lY == 0 {
		goto bk
	}
bl:
	m.StepsLeft = b
	return
s:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 36
	e1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	e9 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	fa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = e2
	ab = fa
	T = e3
	cj = e4
	ck = e5
	U = e7
	V = e6
	W = e8
	X = e9
	goto t
a:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = l
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 36
	m.StepsLeft = b
	return
u:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	d = fh
	goto v
w:
	cl = m.G0
	cm = cl + -64
	m.G0 = cm
	ba = cl
	c = cm
	goto x
y:
	co = 0
	fk = m.G1
	if fk == 2 {
		goto bm
	}
	ao = 25379150
	bc = 23
	cp = co
bn:
	fs = m.G1
	if fs == 2 {
		goto bo
	}
	cq = co
bp:
	fz = m.G1
	if fz == 0 {
		goto bq
	}
	bd = cp
br:
	fB = m.G1
	cr = 0
	if base.B2i32(fB == cr)|base.B2i32(cq == cr) != 0 {
		goto bs
	}
	ct = ao
bt:
	fE = m.G1
	if fE == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fO = m.G1
	if fO == 1 {
		f = ab
		g = T
		h = ba
		i = U
		j = V
		k = W
		l = X
		n = 0
		goto a
	}
	L = cu
	goto z
bm:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 12
	fo = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bb)))
	fq = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ao = fp
	bc = fq
	cp = fr
	goto bn
bv:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = cs
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ao
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bd
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 12
	cu = 0
	goto g
bo:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	cq = fy
	goto bp
bq:
	fA = *(*int32)(unsafe.Add(a, _consts[3]))
	bd = fA
	goto br
bs:
	cs = 0
	m.StepsLeft = b - 1
	fC = Fn9518(m, bd, ao, bc, cs)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bv
	}
	ct = fC
	goto bt
bu:
	cu = ct
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	goto B
C:
	m.StepsLeft = b - 1
	fR = Fn9371(m, L, ab, T)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fS = m.G1
	if fS == cv {
		f = ab
		g = T
		h = L
		i = U
		j = V
		k = W
		l = X
		n = cv
		goto a
	}
	cw = fR
	goto D
E:
	cx = L + 16
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if fU&32 != 0 {
		goto bw
	}
	cy = cx
bx:
	cz = *(*int32)(unsafe.Add(a, uint32(o+144)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cz
	fW = *(*int32)(unsafe.Add(a, uint32(o+40)))
	bf = *(*int32)(unsafe.Add(a, uint32(o+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fW - bf
	cA = 48
	fX = *(*int32)(unsafe.Add(a, uint32(o+cA)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fX - bf
	ap = c + cA
	aq = cy
	ar = bf
	goto F
bw:
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = fV
	goto bx
G:
	m.StepsLeft = b - 1
	Fn7788(m, o, ap, aq)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		f = ap
		g = aq
		h = ar
		i = U
		j = V
		k = W
		l = X
		n = 2
		goto a
	}
	goto H
I:
	cB = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cB
	f1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	bg = f1
	bh = 0
	goto J
K:
	as = 0
	f3 = m.G1
	if f3 == 2 {
		goto by
	}
	at = as
	bj = as
	cC = as
bz:
	gb = m.G1
	if gb == 2 {
		goto bA
	}
	cD = as
bB:
	gi = m.G1
	if gi == 0 {
		goto bC
	}
	bk = cC
bD:
	gk = m.G1
	cE = 0
	if base.B2i32(gk == cE)|base.B2i32(cD == cE) != 0 {
		goto bE
	}
	cG = at
bF:
	gn = m.G1
	if gn == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gy = m.G1
	if gy == 1 {
		f = bg
		g = bh
		h = ar
		i = U
		j = V
		k = W
		l = X
		n = 3
		goto a
	}
	e = cH
	goto L
by:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 12
	f7 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	at = f8
	bj = f9
	cC = ga
	goto bz
bH:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cF
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = at
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 12
	cH = 0
	goto h
bA:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	cD = gh
	goto bB
bC:
	gj = *(*int32)(unsafe.Add(a, _consts[3]))
	bk = gj
	goto bD
bE:
	cF = 0
	m.StepsLeft = b - 1
	gl = Fn9518(m, bk, at, bj, cF)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bH
	}
	cG = gl
	goto bF
bG:
	cH = cG
	goto h
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	cI = o - -64
	gA = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = 1
	cK = cI
	cL = cJ
	cM = cJ
	D = gA
	goto N
P:
	cR = au<<3 + 27854656
	cS = au + 1
	goto Q
S:
	O = cT
	goto T
U:
	if O != 0 {
		bt = Y
		P = av
		goto ad
	}
	ac = av & 1
	goto V
W:
	cU = gE
	goto X
Y:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 4) != 0 {
		goto bI
	}
	cW = ac
bJ:
	bm = cW
	goto Z
bI:
	cV = 1
	m.StepsLeft = b - 1
	gG = Fn9532(m, e, 25165944, cV)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == cV {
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
	cW = gG
	goto bJ
aa:
	cX = 0
	gJ = m.G1
	if gJ == 2 {
		goto bK
	}
	bo = e
	ad = Y
	bp = cX
bL:
	gR = m.G1
	if gR == 2 {
		goto bM
	}
	bq = cX
bN:
	gY = m.G1
	if gY == 0 {
		goto bO
	}
	aw = bo
bP:
	g0 = m.G1
	cY = 0
	if base.B2i32(g0 == cY)|base.B2i32(bq == cY) != 0 {
		goto bQ
	}
bR:
	g2 = m.G1
	if g2 == 0 {
		goto bS
	}
	ax = aw
bT:
	g3 = m.G1
	if g3 == 0 {
		goto bU
	}
	br = bp
bV:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bq == 1) != 0 {
		goto bW
	}
	c1 = ax
bX:
	g8 = m.G1
	if g8 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hi = m.G1
	if hi == 1 {
		f = Y
		g = v
		h = N
		i = bm
		j = D
		k = e
		l = O
		n = 5
		goto a
	}
	c6 = c5
	goto ab
bK:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bn)))
	gP = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = gO
	ad = gP
	bp = gQ
	goto bL
j:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = c4
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = c2
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = c3
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	c5 = 0
	goto i
bM:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bq = gX
	goto bN
bO:
	if ad != 0 {
		ax = bo
		goto bT
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[24]))
	aw = gZ
	goto bP
bQ:
	cZ = 0
	m.StepsLeft = b - 1
	Fn5050(m, aw, 25235114, cZ)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		c2 = aw
		c3 = bp
		c4 = cZ
		goto j
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.StepsLeft = b - 1
	g4 = Fn12691(m, ad)
	a = m.M
	b = m.StepsLeft
	br = g4
	goto bV
bW:
	m.StepsLeft = b - 1
	g6 = Fn9532(m, ax, ad, br)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	g7 = m.G1
	if g7 == c0 {
		c2 = ax
		c3 = br
		c4 = c0
		goto j
	}
	c1 = g6
	goto bX
bY:
	c5 = c1
	goto i
ac:
	c7 = N << 1
	c8 = 0
	c9 = base.B2i32(v != 13)
	if v != 13 {
		cN = c9
		au = v
		cO = c7
		cP = c8
		cQ = O
		goto O
	}
	bv = c9
	ae = v
	Z = c7
	p = c8
	q = O
	goto d
ae:
	da = bt + 8
	db = 1
	dc = N << (uint(db) % 32)
	ay = v + db
	dd = base.B2i32(ay != 14)
	if ay != 14 {
		Y = da
		v = ay
		N = dc
		av = P
		cT = dd
		goto R
	}
	de = da
	az = ay
	aA = dc
	aB = dd
	goto af
ag:
	df = base.B2i32(P&1 == 0)
	if P&1 == 0 {
		bv = df
		ae = az
		Z = aA
		p = P
		q = aB
		goto d
	}
	bu = df
	goto ah
ai:
	m.StepsLeft = b - 1
	hn = Fn9532(m, e, 27854644, 4)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		f = bu
		g = az
		h = aA
		i = P
		j = D
		k = e
		l = aB
		n = 6
		goto a
	}
	dg = hn
	goto aj
ak:
	hq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hq
	aC = c + 32
	goto al
am:
	Q = 0
	hs = m.G1
	if hs == 2 {
		goto bZ
	}
	r = o
	af = Q
	bw = 25387475
	aD = aC
	bx = Q
	dh = Q
	di = Q
	dj = Q
	by = Q
b0:
	hG = m.G1
	if hG == 2 {
		goto b1
	}
	bz = Q
b2:
	hN = m.G1
	if hN == 0 {
		goto b3
	}
	aE = af
	aF = dh
	bA = di
	bB = dj
b4:
	hU = m.G1
	dn = 0
	if base.B2i32(hU == dn)|base.B2i32(bz == dn) != 0 {
		goto b5
	}
	do = aE
b6:
	hX = m.G1
	if hX == 0 {
		goto b7
	}
	aG = r
	bC = do
	bD = bx
	bE = by
b8:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(bz == 1) != 0 {
		goto b9
	}
	ds = aG
ca:
	h6 = m.G1
	if h6 == 0 {
		goto cb
	}
k:
	ih = m.G1
	if ih == 1 {
		f = aC
		g = ae
		h = Z
		i = p
		j = D
		k = e
		l = q
		n = 7
		goto a
	}
	goto an
bZ:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 36
	hw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(w)))
	hy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	hC = *(*int32)(unsafe.Add(a, uint32(w)+24))
	hD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	hE = *(*int32)(unsafe.Add(a, uint32(w)+32))
	hF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	r = hx
	af = hF
	bw = hy
	aD = hz
	bx = hA
	dh = hB
	di = hC
	dj = hD
	by = hE
	goto b0
l:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = dx
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = bB
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = dw
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 36
	goto k
b1:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	bz = hM
	goto b2
b3:
	hO = m.G0
	dk = hO - 16
	m.G0 = dk
	if af != 0 {
		goto cc
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(r+40)))
	hR = *(*int32)(unsafe.Add(a, uint32(r+36)))
	dl = hQ - hR
	dm = r + 144
cd:
	hS = *(*int32)(unsafe.Add(a, uint32(dm)))
	hT = *(*int32)(unsafe.Add(a, uint32(r+180)))
	aE = hT
	aF = dk
	bA = dl
	bB = hS
	goto b4
cc:
	hP = *(*int32)(unsafe.Add(a, uint32(af+12)))
	dl = hP
	dm = af + 8
	goto cd
b5:
	m.StepsLeft = b - 1
	hV = Fn6292(m, aE)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		dt = r
		du = aE
		dv = bx
		dw = by
		dx = 0
		goto l
	}
	do = hV
	goto b6
b7:
	dp = r + 240
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(dp))))
	hZ = hY | 4096
	*(*uint16)(unsafe.Add(a, uint32(dp))) = uint16(hZ)
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aD
	dq = r + 260
	h0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	h1 = *(*int32)(unsafe.Add(a, uint32(r+152)))
	h2 = *(*int32)(unsafe.Add(a, uint32(r+156)))
	aG = h2
	bC = dq
	bD = h0
	bE = h1
	goto b8
b9:
	m.StepsLeft = b - 1
	h4 = Fn5049(m, bD, bE, bB, bA, aG, bw, aD)
	a = m.M
	b = m.StepsLeft
	dr = 1
	h5 = m.G1
	if h5 == dr {
		dt = aG
		du = bC
		dv = bD
		dw = bE
		dx = dr
		goto l
	}
	ds = h4
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(bC))) = ds
	m.G0 = aF + 16
	goto k
ao:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aH = ij
	goto ap
aq:
	m.StepsLeft = b - 1
	il = Fn9490(m, aH, 0)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		f = aH
		g = ae
		h = Z
		i = p
		j = D
		k = e
		l = q
		n = 8
		goto a
	}
	dy = il
	goto ar
as:
	io = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(o+88)))
	E = dz
	aI = base.B2i32(dz == 0)
	F = io
	goto at
au:
	if aI != 0 {
		bH = aI
		bI = Z
		goto aF
	}
	G = -2147483648
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto cf
	}
cg:
	dA = base.B2i32(G == 0)
	if G == 0 {
		bJ = E
		ah = dA
		aa = G
		goto e
	}
	dB = dA
	dC = G
	goto av
cf:
	if E&G == 0 {
		G = int32(uint32(G) >> 1)
		goto ce
	}
	goto cg
ax:
	dE = 25340599
	goto ay
az:
	aJ = dD
	goto aA
aB:
	dF = 1
	m.StepsLeft = b - 1
	is = Fn9532(m, F, aJ, dF)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == dF {
		f = E
		g = aJ
		h = ag
		i = p
		j = F
		k = e
		l = q
		n = 9
		goto a
	}
	aK = is
	goto aC
aD:
	bF = int32(uint32(ag) >> 1)
	if bF != 0 {
		dD = aK
		ag = bF
		goto aw
	}
	bG = bF
	goto aE
aG:
	dG = 1
	m.StepsLeft = b - 1
	ix = Fn9532(m, F, 25342963, dG)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == dG {
		f = E
		g = bH
		h = bI
		i = p
		j = F
		k = e
		l = q
		n = 10
		goto a
	}
	dH = ix
	goto aH
aI:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iA
	aL = c + 16
	goto aJ
aK:
	R = 0
	iC = m.G1
	if iC == 2 {
		goto ch
	}
	s = o
	ai = R
	bK = 25387281
	aM = aL
	bL = R
	dI = R
	dJ = R
	dK = R
	bM = R
ci:
	iQ = m.G1
	if iQ == 2 {
		goto cj
	}
	bN = R
ck:
	iX = m.G1
	if iX == 0 {
		goto cl
	}
	aN = ai
	aO = dI
	bO = dJ
	bP = dK
cm:
	i4 = m.G1
	dO = 0
	if base.B2i32(i4 == dO)|base.B2i32(bN == dO) != 0 {
		goto cn
	}
	dP = aN
co:
	i7 = m.G1
	if i7 == 0 {
		goto cp
	}
	aP = s
	bQ = dP
	bR = bL
	bS = bM
cq:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(bN == 1) != 0 {
		goto cr
	}
	dT = aP
cs:
	jg = m.G1
	if jg == 0 {
		goto ct
	}
m:
	jq = m.G1
	if jq == 1 {
		f = aL
		g = ah
		h = aa
		i = p
		j = F
		k = e
		l = q
		n = 11
		goto a
	}
	goto aL
ch:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 36
	iG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(y)))
	iI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(y)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(y)+24))
	iN = *(*int32)(unsafe.Add(a, uint32(y)+28))
	iO = *(*int32)(unsafe.Add(a, uint32(y)+32))
	iP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = iH
	ai = iP
	bK = iI
	aM = iJ
	bL = iK
	dI = iL
	dJ = iM
	dK = iN
	bM = iO
	goto ci
n:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = dY
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(z))) = dU
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dW
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = bO
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = bP
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = dX
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 36
	goto m
cj:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	bN = iW
	goto ck
cl:
	iY = m.G0
	dL = iY - 16
	m.G0 = dL
	if ai != 0 {
		goto cu
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(s+40)))
	i1 = *(*int32)(unsafe.Add(a, uint32(s+36)))
	dM = i0 - i1
	dN = s + 144
cv:
	i2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	i3 = *(*int32)(unsafe.Add(a, uint32(s+180)))
	aN = i3
	aO = dL
	bO = dM
	bP = i2
	goto cm
cu:
	iZ = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	dM = iZ
	dN = ai + 8
	goto cv
cn:
	m.StepsLeft = b - 1
	i5 = Fn6292(m, aN)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		dU = s
		dV = aN
		dW = bL
		dX = bM
		dY = 0
		goto n
	}
	dP = i5
	goto co
cp:
	dQ = s + 240
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	i9 = i8 | 4096
	*(*uint16)(unsafe.Add(a, uint32(dQ))) = uint16(i9)
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aM
	dR = s + 260
	ja = *(*int32)(unsafe.Add(a, uint32(dR)))
	jb = *(*int32)(unsafe.Add(a, uint32(s+152)))
	jc = *(*int32)(unsafe.Add(a, uint32(s+156)))
	aP = jc
	bQ = dR
	bR = ja
	bS = jb
	goto cq
cr:
	m.StepsLeft = b - 1
	je = Fn5049(m, bR, bS, bP, bO, aP, bK, aM)
	a = m.M
	b = m.StepsLeft
	dS = 1
	jf = m.G1
	if jf == dS {
		dU = aP
		dV = bQ
		dW = bR
		dX = bS
		dY = dS
		goto n
	}
	dT = je
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dT
	m.G0 = aO + 16
	goto m
aM:
	js = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = js
	goto aN
aO:
	m.StepsLeft = b - 1
	ju = Fn9490(m, aQ, 0)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		f = aQ
		g = ah
		h = aa
		i = p
		j = F
		k = e
		l = q
		n = 12
		goto a
	}
	dZ = ju
	goto aP
aQ:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d0 = *(*int32)(unsafe.Add(a, uint32(o+92)))
	H = d0
	aR = base.B2i32(d0 == 0)
	I = jx
	goto aR
aS:
	if aR != 0 {
		bV = aR
		bW = aa
		goto a3
	}
	J = -2147483648
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto cx
	}
cy:
	d1 = base.B2i32(J == 0)
	if J == 0 {
		bX = H
		ak = d1
		aU = J
		goto f
	}
	d2 = d1
	d3 = J
	goto aT
cx:
	if H&J == 0 {
		J = int32(uint32(J) >> 1)
		goto cw
	}
	goto cy
aV:
	d5 = 25340599
	goto aW
aX:
	aS = d4
	goto aY
aZ:
	d6 = 1
	m.StepsLeft = b - 1
	jB = Fn9532(m, I, aS, d6)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == d6 {
		f = H
		g = aS
		h = aj
		i = p
		j = I
		k = e
		l = q
		n = 13
		goto a
	}
	aT = jB
	goto a0
a1:
	bT = int32(uint32(aj) >> 1)
	if bT != 0 {
		d4 = aT
		aj = bT
		goto aU
	}
	bU = bT
	goto a2
a4:
	d7 = 1
	m.StepsLeft = b - 1
	jG = Fn9532(m, I, 25342963, d7)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == d7 {
		f = H
		g = bV
		h = bW
		i = p
		j = I
		k = e
		l = q
		n = 14
		goto a
	}
	d8 = jG
	goto a5
a6:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	bY = d9
	goto a7
a8:
	S = 0
	jK = m.G1
	if jK == 2 {
		goto cz
	}
	t = o
	al = S
	bZ = 25387262
	aV = c
	b0 = S
	ea = S
	eb = S
	ec = S
	b1 = S
cA:
	jY = m.G1
	if jY == 2 {
		goto cB
	}
	b2 = S
cC:
	j5 = m.G1
	if j5 == 0 {
		goto cD
	}
	aW = al
	aX = ea
	b3 = eb
	b4 = ec
cE:
	kc = m.G1
	eg = 0
	if base.B2i32(kc == eg)|base.B2i32(b2 == eg) != 0 {
		goto cF
	}
	eh = aW
cG:
	kf = m.G1
	if kf == 0 {
		goto cH
	}
	aY = t
	b5 = eh
	b6 = b0
	b7 = b1
cI:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(b2 == 1) != 0 {
		goto cJ
	}
	el = aY
cK:
	ko = m.G1
	if ko == 0 {
		goto cL
	}
o:
	ky = m.G1
	if ky == 1 {
		f = bY
		g = ak
		h = aU
		i = p
		j = I
		k = e
		l = q
		n = 15
		goto a
	}
	goto a9
cz:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 36
	jO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(A)))
	jQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	jT = *(*int32)(unsafe.Add(a, uint32(A)+20))
	jU = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jV = *(*int32)(unsafe.Add(a, uint32(A)+28))
	jW = *(*int32)(unsafe.Add(a, uint32(A)+32))
	jX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	t = jP
	al = jX
	bZ = jQ
	aV = jR
	b0 = jS
	ea = jT
	eb = jU
	ec = jV
	b1 = jW
	goto cA
p:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = eq
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(B))) = em
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = eo
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = b3
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = b4
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = ep
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 36
	goto o
cB:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	b2 = j4
	goto cC
cD:
	j6 = m.G0
	ed = j6 - 16
	m.G0 = ed
	if al != 0 {
		goto cM
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(t+40)))
	j9 = *(*int32)(unsafe.Add(a, uint32(t+36)))
	ee = j8 - j9
	ef = t + 144
cN:
	ka = *(*int32)(unsafe.Add(a, uint32(ef)))
	kb = *(*int32)(unsafe.Add(a, uint32(t+180)))
	aW = kb
	aX = ed
	b3 = ee
	b4 = ka
	goto cE
cM:
	j7 = *(*int32)(unsafe.Add(a, uint32(al+12)))
	ee = j7
	ef = al + 8
	goto cN
cF:
	m.StepsLeft = b - 1
	kd = Fn6292(m, aW)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		em = t
		en = aW
		eo = b0
		ep = b1
		eq = 0
		goto p
	}
	eh = kd
	goto cG
cH:
	ei = t + 240
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	kh = kg | 4096
	*(*uint16)(unsafe.Add(a, uint32(ei))) = uint16(kh)
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aV
	ej = t + 260
	ki = *(*int32)(unsafe.Add(a, uint32(ej)))
	kj = *(*int32)(unsafe.Add(a, uint32(t+152)))
	kk = *(*int32)(unsafe.Add(a, uint32(t+156)))
	aY = kk
	b5 = ej
	b6 = ki
	b7 = kj
	goto cI
cJ:
	m.StepsLeft = b - 1
	km = Fn5049(m, b6, b7, b4, b3, aY, bZ, aV)
	a = m.M
	b = m.StepsLeft
	ek = 1
	kn = m.G1
	if kn == ek {
		em = aY
		en = b5
		eo = b6
		ep = b7
		eq = ek
		goto p
	}
	el = km
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(b5))) = el
	m.G0 = aX + 16
	goto o
ba:
	er = o + 180
	kA = *(*int32)(unsafe.Add(a, uint32(er)))
	aZ = kA
	a0 = er
	goto bb
bc:
	a1 = 0
	kC = m.G1
	if kC == 2 {
		goto cO
	}
	es = a1
	et = a1
	eu = a1
cP:
	kK = m.G1
	if kK == 2 {
		goto cQ
	}
	ev = a1
cR:
	kR = m.G1
	if kR == 0 {
		goto cS
	}
	a2 = es
	b9 = et
	am = eu
cT:
	kU = m.G1
	if kU == 0 {
		goto cU
	}
	a3 = a2
	cb = b9
cV:
	k0 = m.G1
	eD = 0
	if base.B2i32(k0 == eD)|base.B2i32(ev == eD) != 0 {
		goto cW
	}
	eE = cb
cX:
	k3 = m.G1
	if k3 == 0 {
		goto cY
	}
cZ:
	a4 = a3
b:
	k4 = m.G1
	if k4 == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lf = m.G1
	if lf == 1 {
		f = aZ
		g = ak
		h = a0
		i = p
		j = I
		k = e
		l = q
		n = 16
		goto a
	}
	cd = eF
	goto bd
cO:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 12
	kG = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(b8)))
	kI = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	es = kH
	et = kJ
	eu = kI
	goto cP
c1:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = a3
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = am
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	eF = 0
	goto q
cQ:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	ev = kQ
	goto cR
cS:
	kS = m.G0
	ew = kS - 16
	m.G0 = ew
	kT = *(*int32)(unsafe.Add(a, _consts[21]))
	a2 = 28503040
	b9 = kT
	am = ew
	goto cT
cU:
	if b9 != 0 {
		a4 = a2
		goto b
	}
	m.StepsLeft = b - 1
	ex = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ex+28)))
	kV = *(*int32)(unsafe.Add(a, uint32(ey+12)))
	kW = *(*int32)(unsafe.Add(a, uint32(ey+16)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW+32)))
	if kV == kX {
		a4 = a2
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, _consts[21]))
	if ez != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	eA = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = eA
	kY = *(*int32)(unsafe.Add(a, uint32(eA+28)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+12)))
	eB = kZ
c3:
	ca = eB + 304
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if eC != 0 {
		a4 = ca
		goto b
	}
	a3 = ca
	cb = eC
	goto cV
c2:
	eB = ez
	goto c3
cW:
	m.StepsLeft = b - 1
	k1 = Fn6364(m)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		goto c1
	}
	eE = k1
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(a3))) = eE
	goto cZ
c0:
	k5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.G0 = am + 16
	eF = k5
	goto q
be:
	a5 = aZ
	goto bf
bg:
	eG = lg
	goto bh
bi:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(d == 17) != 0 {
		goto c4
	}
	eV = a5
c5:
	lX = m.G1
	if lX == 0 {
		goto c6
	}
c7:
	goto bj
c4:
	a6 = 0
	lj = m.G1
	if lj == 2 {
		goto c8
	}
	eH = a6
	eI = a6
	eJ = a6
c9:
	lr = m.G1
	if lr == 2 {
		goto da
	}
	eK = a6
db:
	ly = m.G1
	if ly == 0 {
		goto dc
	}
	a7 = eH
	cf = eI
	an = eJ
dd:
	lB = m.G1
	if lB == 0 {
		goto de
	}
	a8 = a7
	ch = cf
df:
	lH = m.G1
	eS = 0
	if base.B2i32(lH == eS)|base.B2i32(eK == eS) != 0 {
		goto dg
	}
	eT = ch
dh:
	lK = m.G1
	if lK == 0 {
		goto di
	}
dj:
	a9 = a8
c:
	lL = m.G1
	if lL == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lW = m.G1
	if lW == 1 {
		f = a5
		g = cd
		h = a0
		i = p
		j = I
		k = e
		l = q
		n = 17
		goto a
	}
	eV = eU
	goto c5
c8:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 12
	ln = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(ce)))
	lp = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	eH = lo
	eI = lq
	eJ = lp
	goto c9
dl:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = 0
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = a8
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = an
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 12
	eU = 0
	goto r
da:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	eK = lx
	goto db
dc:
	lz = m.G0
	eL = lz - 16
	m.G0 = eL
	lA = *(*int32)(unsafe.Add(a, _consts[21]))
	a7 = 28503044
	cf = lA
	an = eL
	goto dd
de:
	if cf != 0 {
		a9 = a7
		goto c
	}
	m.StepsLeft = b - 1
	eM = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(eM+28)))
	lC = *(*int32)(unsafe.Add(a, uint32(eN+12)))
	lD = *(*int32)(unsafe.Add(a, uint32(eN+16)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD+32)))
	if lC == lE {
		a9 = a7
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, _consts[21]))
	if eO != 0 {
		goto dm
	}
	m.StepsLeft = b - 1
	eP = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = eP
	lF = *(*int32)(unsafe.Add(a, uint32(eP+28)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF+12)))
	eQ = lG
dn:
	cg = eQ + 308
	eR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eR != 0 {
		a9 = cg
		goto c
	}
	a8 = cg
	ch = eR
	goto df
dm:
	eQ = eO
	goto dn
dg:
	m.StepsLeft = b - 1
	lI = Fn6365(m)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		goto dl
	}
	eT = lI
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(a8))) = eT
	goto dj
dk:
	lM = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.G0 = an + 16
	eU = lM
	goto r
c6:
	*(*int32)(unsafe.Add(a, uint32(a0))) = eV
	goto c7
bk:
	eW = o + 240
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(eW))))
	l3 = lZ | 256
	*(*uint16)(unsafe.Add(a, uint32(eW))) = uint16(l3)
	m.G0 = c - -64
	goto bl
}
func Fn8160(m *base.Module, l0 int32) int32 {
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
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	l = b6
	a3 = cb
	T = ca
	U = b7
	a4 = b8
	V = b9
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
	a8 = base.B2i32(W == 27855904)
	if W == 27855904 {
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
	Fn5090(m, al, 27855904)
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
	cD = Fn8081(m, an, 0)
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
	cL = Fn7152(m, Y, 0)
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
	cT = Fn8081(m, ao, 0)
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
	c3 = Fn7152(m, v, 0)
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
	if da != 3828 {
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
	if ar == 27855904 {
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
	Fn5090(m, K, 27855904)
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
	do = *(*int32)(unsafe.Add(a, _consts[51]))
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
	dr = Fn9960(m, 25221143, 3)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = a0
	goto bl
aG:
	if aa&1 != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	dv = Fn9968(m, aa)
	a = m.M
	b = m.StepsLeft
	bU = dv
bn:
	dw = *(*int32)(unsafe.Add(a, _consts[52]))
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
	dz = Fn9960(m, 25303070, bW)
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
	*(*int32)(unsafe.Add(a, _consts[52])) = a1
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
	dE = Fn9968(m, O)
	a = m.M
	b = m.StepsLeft
	bX = dE
	goto bt
aO:
	m.StepsLeft = b - 1
	dG = Fn3980(m, 2, au)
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
	dK = Fn3980(m, bY, o)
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
	Fn5091(m, P, 25282144)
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
	Fn5091(m, Q, 25282144)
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
	dV = Fn8077(m, r, ax)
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
	d0 = Fn8087(m, az)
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
func Fn8587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, gj, gk, gl, gm, gn, Y, gp, gq, gr, gs, gt, gu, gv, d, o int32
	var c, dL, dM, cx, x, gw, gx, gy, gz, gA, gB, gC, e, gD, gE, dN int32
	var gF, dO, gG, R, a9, gH, gI, dP, gJ, gK, dQ, dR, S, ba, gL, dS int32
	var gM, bb, dT, gN, ak, gO, dU, Z, gP, cy, dV, gQ, cz, dW, dX, aw int32
	var gR, bc, ax, bd, gS, dY, dZ, gT, gU, gV, gW, gX, cA, gY, gZ, g0 int32
	var ay, cB, d0, g1, g2, g3, g4, g5, g6, g7, d1, g8, az, g9, d2, d3 int32
	var ha, hb, be, hc, d4, hd, he, bf, hf, hg, hh, hi, hj, hk, cC, hl int32
	var hm, hn, cD, ho, bg, hp, hq, d5, hr, cE, d6, hs, d7, T, bh, U int32
	var u, t, ht, d8, hu, cF, hv, hw, hx, hy, hz, bi, hA, hB, hC, hD int32
	var al, aa, d9, ea, hE, hF, hG, hH, hI, hJ, hK, aA, hL, hM, eb, y int32
	var bj, hN, ec, hO, ed, hP, hQ, cG, hR, H, hS, aB, hT, hU, hV, hW int32
	var ee, hX, cH, hY, aC, hZ, bk, bl, h0, ef, h1, h2, h3, h4, bm, h5 int32
	var eg, h6, h7, eh, cI, h8, bn, bo, bp, bq, h9, ia, ib, ic, id, ie int32
	var br, ig, ih, ii, ei, ej, ij, aD, ik, ek, il, cJ, im, in, io, ip int32
	var iq, bs, ir, is, it, iu, am, ab, el, em, iv, iw, ix, iy, iz, iA int32
	var iB, aE, iC, iD, en, z, bt, iE, eo, iF, ep, iG, iH, cK, iI, I int32
	var iJ, aF, iK, iL, iM, iN, eq, iO, cL, iP, aG, iQ, bu, bv, iR, er int32
	var iS, iT, iU, iV, bw, iW, es, iX, iY, et, cM, iZ, bx, by, bz, bA int32
	var i0, i1, i2, i3, i4, i5, bB, i6, i7, i8, eu, i9, cN, ja, aH, aI int32
	var jb, ev, jc, cO, jd, je, jf, jg, jh, bC, ji, jj, jk, jl, an, ac int32
	var ew, ex, jm, jn, jo, jp, jq, jr, js, aJ, jt, ju, ey, A, bD, jv int32
	var ez, jw, eA, jx, jy, cP, jz, J, jA, aK, jB, jC, jD, jE, eB, jF int32
	var cQ, jG, aL, jH, bE, bF, jI, eC, jJ, jK, jL, jM, bG, jN, eD, jO int32
	var jP, eE, cR, jQ, bH, bI, bJ, bK, jR, jS, jT, jU, jV, jW, bL, jX int32
	var jY, jZ, eF, j0, cS, j1, bM, cT, j2, cU, j3, j4, j5, j6, j7, bN int32
	var j8, j9, ka, kb, ao, ad, eG, eH, kc, kd, ke, kf, kg, kh, ki, aM int32
	var kj, kk, eI, B, bO, kl, eJ, km, eK, kn, ko, cV, kp, K, kq, aN int32
	var kr, ks, kt, ku, eL, kv, cW, kw, aO, kx, bP, bQ, ky, eM, kz, kA int32
	var kB, kC, bR, kD, eN, kE, kF, eO, cX, kG, bS, bT, bU, bV, kH, kI int32
	var kJ, kK, kL, kM, bW, kN, kO, kP, eP, kQ, eQ, V, ap, kR, aq, kS int32
	var kT, kU, kV, bX, kW, eR, eS, cY, kX, cZ, kY, kZ, k0, k1, k2, eT int32
	var k3, k4, bY, eU, k5, k6, k7, k8, k9, la, lb, eV, lc, ld, c0, le int32
	var eW, lf, lg, eX, lh, li, lj, lk, ll, lm, ln, eY, lo, lp, lq, eZ int32
	var lr, c1, ls, w, L, N, C, D, E, lt, bZ, lu, lv, lw, lx, ly int32
	var b0, lz, lA, lB, lC, aP, e0, e1, c2, lD, lE, lF, lG, lH, lI, lJ int32
	var b1, lK, e2, e3, c3, aQ, lL, e4, lM, lN, aR, lO, lP, e5, e6, lQ int32
	var lR, e7, lS, aS, lT, lU, e8, lV, lW, e9, c4, lX, c5, c6, lY, lZ int32
	var l3, l4, l5, l6, b2, l7, l8, l9, fa, ma, aT, mb, mc, md, me, mf int32
	var mg, c7, mh, mi, mj, aU, c8, ae, mk, ml, mm, mn, mo, mp, mq, fb int32
	var mr, fc, fd, fe, ms, ff, fg, mt, mu, fh, fi, mv, mw, fj, mx, my int32
	var mz, mA, mB, mC, mD, c9, mE, mF, mG, aV, mH, da, mI, fk, db, dc int32
	var dd, de, df, mJ, mK, b3, mL, mM, mN, O, aW, p, q, r, s, mO int32
	var dg, mP, fl, dh, mQ, fm, mR, mS, mT, mU, mV, di, mW, mX, mY, b4 int32
	var dj, dk, mZ, m0, m1, m2, m3, m4, m5, dl, m6, fn, m7, m8, dm, m9 int32
	var fo, na, nb, fp, fq, nc, nd, ne, nf, ng, nh, dn, ni, nj, nk, nl int32
	var nm, fr, nn, fs, b5, aX, no, np, nq, nr, ft, v, ns, nt, b6, nu int32
	var nv, do, nw, nx, ny, nz, nA, dp, nB, nC, nD, aY, fu, fv, nE, nF int32
	var nG, nH, nI, nJ, nK, fw, nL, fx, nM, b7, b8, nN, fy, dq, nO, nP int32
	var af, nQ, dr, fz, nR, fA, fB, nS, nT, nU, nV, nW, nX, ds, nY, nZ int32
	var n0, fC, n1, fD, fE, ar, n2, n3, aZ, fF, n4, n5, n6, a0, n7, b9 int32
	var n8, n9, oa, ob, fG, fH, oc, fI, as, W, X, od, fJ, oe, of, og int32
	var oh, oi, fK, oj, ok, ca, fL, ol, om, on, oo, op, oq, or, fM, os int32
	var ot, dt, ou, fN, ov, ow, fO, ox, oy, oz, oA, oB, oC, oD, fP, oE int32
	var oF, oG, fQ, oH, ag, oI, du, oJ, oK, oL, oM, oN, cb, oO, oP, oQ int32
	var oR, at, ah, fR, fS, oS, oT, oU, oV, oW, oX, oY, a1, oZ, o0, fT int32
	var F, cc, o1, fU, o2, fV, o3, o4, dv, o5, P, o6, a2, o7, o8, o9 int32
	var pa, fW, pb, dw, pc, a3, pd, cd, ce, pe, fX, pf, pg, ph, pi, cf int32
	var pj, fY, pk, pl, fZ, dx, pm, cg, ch, ci, cj, pn, po, pp, pq, pr int32
	var ps, ck, pt, pu, pv, f0, pw, dy, px, cl, a4, py, dz, pz, pA, pB int32
	var pC, pD, cm, pE, pF, pG, pH, au, ai, f1, f2, pI, pJ, pK, pL, pM int32
	var pN, pO, a5, pP, pQ, f3, G, cn, pR, f4, pS, f5, pT, pU, dA, pV int32
	var Q, pW, a6, pX, pY, pZ, p0, f6, p1, dB, p2, a7, p3, co, cp, p4 int32
	var f7, p5, p6, p7, p8, cq, p9, f8, qa, qb, f9, dC, qc, cr, cs, ct int32
	var cu, qd, qe, qf, qg, qh, qi, cv, qj, qk, ql, ga, qm, a8, qn, qo int32
	var qp, qq, dD, gb, dE, dF, dG, cw, dH, dI, dJ, qr, gc, gd, ge, gf int32
	var gg, gh, gi, qs, qt, dK, qu, qv, qw, f, g, h, i, j, k, l int32
	var n, qx, qy, qz, qA, qB, qC, aj, qD, qE, qF int32
	_ = qo
	av = 0
	gj = m.G1
	if gj == 2 {
		goto P
	}
	d = l0
	o = l1
	c = l2
	dL = av
	dM = av
	cx = av
	x = av
Q:
	gw = m.G1
	if gw == 2 {
		goto R
	}
	e = av
S:
	gD = m.G1
	if gD == 0 {
		goto T
	}
	R = dL
	a9 = dM
U:
	gH = m.G1
	if gH == 0 {
		goto V
	}
	S = a9
	ba = cx
W:
	gL = m.G1
	if gL == 0 {
		goto X
	}
	bc = R
	ax = S
	bd = ba
Y:
	gS = m.G1
	dY = 0
	if base.B2i32(gS == dY)|base.B2i32(e == dY) != 0 {
		goto Z
	}
	bg = bc
aa:
	hp = m.G1
	if hp == 0 {
		goto ab
	}
	T = c
	bh = bg
	U = ax
	u = bd
	t = x
ac:
	ht = m.G1
	if T != 0 {
		goto ad
	}
	d8 = 1
ae:
	if d8 != 0 {
		goto af
	}
	aH = bh
	aI = U
ag:
	jb = m.G1
	if t != 0 {
		goto ah
	}
	ev = 1
ai:
	if ev == 0 {
		O = d
		aW = T
		p = aH
		q = aI
		r = u
		s = t
		goto d
	}
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(e == 3) != 0 {
		goto aj
	}
	cS = aI
ak:
	j1 = m.G1
	if j1 == 0 {
		O = d
		aW = T
		p = aH
		q = cS
		r = u
		s = t
		goto d
	}
	bM = aH
	cT = cS
al:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(e == 4) != 0 {
		goto am
	}
	eQ = bM
an:
	V = eQ
	ap = cT
ao:
	kR = m.G1
	if kR != 0 {
		goto ap
	}
	aq = V - 1
aq:
	kS = m.G1
	if kS == 0 {
		goto ar
	}
as:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(e == 5) != 0 {
		goto at
	}
	bX = aq
au:
	kW = m.G1
	if kW == 0 {
		goto av
	}
	eS = bX
aw:
	cY = eS
ax:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(e == 6) != 0 {
		goto ay
	}
	c1 = d
az:
	ls = m.G1
	if ls == 0 {
		goto aA
	}
	w = c1
	L = cY
	N = V
	C = ap
	D = u
	E = t
b:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(e == 7) != 0 {
		goto aB
	}
	aT = L
aC:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(e == 8) != 0 {
		goto aD
	}
	da = N
aE:
	mI = m.G1
	if mI == 0 {
		dE = w
		dF = o
		dG = aT
		cw = da
		dH = C
		dI = D
		dJ = E
		goto u
	}
	fk = w
	db = aT
	dc = da
	dd = C
	de = D
	df = E
aF:
	mJ = m.G1
	if mJ == 0 {
		goto aG
	}
	b3 = fk
aH:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(e == 9) != 0 {
		goto aI
	}
aJ:
	mN = m.G1
	if mN == 0 {
		goto aK
	}
	O = b3
	aW = db
	p = dc
	q = dd
	r = de
	s = df
d:
	mO = m.G1
	if mO != 0 {
		goto aL
	}
	dg = base.B2i32(O <= 0)
aM:
	mP = m.G1
	if dg|mP == 0 {
		goto aN
	}
	dh = dg
aO:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(e == 10) != 0 {
		goto aP
	}
aQ:
	nm = m.G1
	if nm == 0 {
		goto aR
	}
	fr = dh
aS:
	nn = m.G1
	if nn == 0 {
		goto aT
	}
	b5 = O
	aX = fr
aU:
	no = m.G1
	if no|b5 == 0 {
		v = aX >> 1
		goto aV
	}
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(e == 11) != 0 {
		goto aW
	}
	ft = aX
aX:
	v = ft
aV:
	ns = m.G1
	if ns == 0 {
		goto aY
	}
	b6 = b5
aZ:
	nu = m.G1
	if nu|b6 != 0 {
		goto a0
	}
	fE = 1
	ar = v<<(uint(fE)%32) | fE
a1:
	n2 = m.G1
	n3 = m.G1
	if n3 != 0 {
		goto a2
	}
	aZ = base.B2i32(r == 2)
a3:
	if aZ != 0 {
		goto a4
	}
	fF = 1
a5:
	if fF == 0 {
		as = ar
		W = aZ
		X = v
		goto v
	}
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(e == 13) != 0 {
		goto a6
	}
	a0 = aZ
a7:
	n7 = m.G1
	if n7 == 0 {
		goto a8
	}
	b9 = ar
a9:
	n8 = m.G1
	if n8|b9 != 0 {
		goto ba
	}
	fH = p >> 1
bb:
	oc = m.G1
	if oc != 0 {
		goto bc
	}
	fI = p
bd:
	as = fI
	W = a0
	X = fH
v:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(e == 15) != 0 {
		goto be
	}
	ag = p
bf:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(e == 16) != 0 {
		goto bg
	}
	dy = as
bh:
	px = m.G1
	if px|X == 0 {
		dE = dy
		dF = W
		dG = X
		cw = ag
		dH = q
		dI = r
		dJ = s
		goto u
	}
	cl = dy
	a4 = X
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(e == 17) != 0 {
		goto bj
	}
	a8 = cl
bk:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(e == 18) != 0 {
		goto bl
	}
bm:
	qq = m.G1
	if qq == 0 {
		goto bn
	}
	gb = a4
bo:
	dE = a8
	dF = W
	dG = gb
	cw = ag
	dH = q
	dI = r
	dJ = s
u:
	qr = m.G1
	if qr == 0 {
		goto bp
	}
	gc = dE
	gd = dF
	ge = dG
	gf = cw
	gg = dH
	gh = dI
	gi = dJ
bq:
	qs = m.G1
	if qs == 0 {
		goto br
	}
	dK = gc
bs:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(e == 19) != 0 {
		goto bt
	}
bu:
	qw = m.G1
	if qw == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 28
	gn = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(Y)))
	gq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	gu = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	gv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d = gp
	o = gv
	c = gq
	dL = gr
	dM = gs
	cx = gt
	x = gu
	goto Q
a:
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = n
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB + 4
	qC = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = f
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = l
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 28
	m.StepsLeft = b
	return 0
R:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	e = gC
	goto S
T:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	dN = gE & 1040384
	if dN != 0 {
		goto bw
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dO = gF
bx:
	gG = *(*int32)(unsafe.Add(a, uint32(dO+4)))
	R = dN
	a9 = base.B2i32(gG == 2)
	goto U
bw:
	dO = c + 16
	goto bx
V:
	if a9 != 0 {
		fk = d
		db = c
		dc = R
		dd = a9
		de = cx
		df = x
		goto aF
	}
	if d == 0 {
		goto by
	}
	if R != 0 {
		goto bz
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dQ = gK
bA:
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	S = dR
	ba = base.B2i32(dR == 2)
	goto W
by:
	if R != 0 {
		goto bB
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dP = gI
bC:
	gJ = *(*int32)(unsafe.Add(a, uint32(dP+4)))
	m.StepsLeft = b
	return gJ
bB:
	dP = c + 16
	goto bC
bz:
	dQ = c + 16
	goto bA
X:
	if ba != 0 {
		ak = ba
		goto w
	}
	dS = S & 1
	if dS != 0 {
		ak = dS
		goto w
	}
	gM = base.B2i32(S == 0)
	if S == 0 {
		w = d
		L = c
		N = R
		C = S
		D = gM
		E = x
		goto b
	}
	bb = S & 2
	if bb != 0 {
		w = d
		L = c
		N = R
		C = S
		D = bb
		E = x
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	gN = base.B2i32(dT&31 != 10)
	if dT&31 != 10 {
		w = d
		L = c
		N = R
		C = gN
		D = bb
		E = x
		goto b
	}
	ak = bb
w:
	if R != 0 {
		goto bD
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dU = gO
bE:
	Z = *(*int32)(unsafe.Add(a, uint32(dU+4)))
	if Z&1 == 0 {
		goto bF
	}
bG:
	cz = 0
	dW = base.B2i32(c == cz) | base.B2i32(c&3 != cz)
	if dW == cz {
		goto bH
	}
	switch c {
	case 0:
		aw = 28506500
		goto e
	default:
	case 2:
		goto bI
	case 6:
		goto bJ
	}
	if c&1 != 0 {
		goto bK
	}
	dX = 28507996
bL:
	aw = dX
e:
	gR = *(*int32)(unsafe.Add(a, uint32(aw)))
	bc = gR
	ax = dW
	bd = ak
	goto Y
bD:
	dU = c + 16
	goto bE
bF:
	gP = base.B2i32(Z == 0)
	if Z == 0 {
		w = d
		L = c
		N = Z
		C = gP
		D = ak
		E = x
		goto b
	}
	cy = Z & 2
	if cy != 0 {
		w = d
		L = c
		N = Z
		C = cy
		D = ak
		E = x
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Z)))
	gQ = base.B2i32(dV&31 != 10)
	if dV&31 != 10 {
		w = d
		L = c
		N = gQ
		C = cy
		D = ak
		E = x
		goto b
	}
	goto bG
bH:
	aw = c + 4
	goto e
bJ:
	aw = 28506496
	goto e
bI:
	aw = 28506492
	goto e
bK:
	dX = 28506428
	goto bL
Z:
	dZ = 0
	gT = m.G1
	if gT == 2 {
		goto bM
	}
	ay = bc
	cB = 3169
	d0 = dZ
bN:
	g1 = m.G1
	if g1 == 2 {
		goto bO
	}
	d1 = dZ
bP:
	g8 = m.G1
	if g8 == 0 {
		goto bQ
	}
	az = d0
bR:
	g9 = m.G1
	d2 = 0
	if base.B2i32(g9 == d2)|base.B2i32(d1 == d2) != 0 {
		goto bS
	}
	be = ay
bT:
	hc = m.G1
	if hc == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ho = m.G1
	if ho == 1 {
		f = d
		g = o
		h = c
		i = bc
		j = ax
		k = bd
		l = x
		n = 0
		goto a
	}
	bg = cD
	goto aa
bM:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 12
	gX = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(cA)))
	gZ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	ay = gY
	cB = gZ
	d0 = g0
	goto bN
bV:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = d3
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ay
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = az
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 12
	cD = 0
	goto l
bO:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	d1 = g7
	goto bP
bQ:
	if ay != 0 {
		az = 0
		goto bR
	}
	cD = 1
	goto l
bS:
	d3 = 0
	m.StepsLeft = b - 1
	ha = Fn10839(m, ay, cB, d3)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto bV
	}
	be = ha
	goto bT
bU:
	if be == 0 {
		bf = az
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if d4 == 0 {
		bf = az
		goto m
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if hd&15 == 7 {
		bf = az
		goto m
	}
	he = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = int32(uint32(he)>>20) & 1
m:
	cD = bf
	goto l
ab:
	hq = base.B2i32(bg == 0)
	if bg == 0 {
		w = d
		L = c
		N = hq
		C = ax
		D = bd
		E = x
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d5&1040384 != 0 {
		goto bW
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cE = hr
bX:
	d6 = 2
	hs = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	T = base.B2i32(d7 == d6)
	bh = d6
	U = hs
	u = d7
	t = ax | base.B2i32(0 <= d5)
	goto ac
bW:
	cE = c + 16
	goto bX
ad:
	d8 = ht
	goto ae
af:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 1) != 0 {
		goto bY
	}
	aD = bh
bZ:
	ik = m.G1
	if t != 0 {
		goto b0
	}
	ek = 1
b1:
	if ek == 0 {
		bM = aD
		cT = U
		goto al
	}
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(e == 2) != 0 {
		goto b2
	}
	cN = U
b3:
	ja = m.G1
	if ja == 0 {
		V = aD
		ap = cN
		goto ao
	}
	aH = aD
	aI = cN
	goto ag
bY:
	cF = 0
	hv = m.G1
	if hv == 2 {
		goto b4
	}
	al = U
	aa = u
	d9 = cF
	ea = cF
b5:
	hE = m.G1
	if hE == 2 {
		goto b6
	}
	aA = cF
b7:
	hL = m.G1
	if hL == 0 {
		goto b8
	}
	y = d9
	bj = ea
b9:
	hN = m.G1
	if bj != 0 {
		goto ca
	}
	ec = 1
cb:
	if ec != 0 {
		goto cc
	}
	H = al
cd:
	hS = m.G1
	if hS != 0 {
		goto ce
	}
	aB = base.B2i32(H == 0)
cf:
	hT = m.G1
	if hT == 0 {
		goto cg
	}
ch:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(aA == 1) != 0 {
		goto ci
	}
	cH = H
cj:
	hY = m.G1
	if hY == 0 {
		cI = cH
		goto x
	}
	aC = cH
n:
	hZ = m.G1
	if hZ == 0 {
		goto ck
	}
	bk = aC
	bl = aa
cl:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(aA == 2) != 0 {
		goto cm
	}
cn:
	h2 = m.G1
	if h2 == 0 {
		goto co
	}
	bm = bk
cp:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(aA == 3) != 0 {
		goto cq
	}
	eh = bm
cr:
	cI = eh
x:
	h8 = m.G1
	if h8 == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ej = 1
	ij = m.G1
	if ij == ej {
		f = d
		g = o
		h = T
		i = bh
		j = U
		k = u
		l = t
		n = ej
		goto a
	}
	aD = ei
	goto bZ
b4:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 16
	hz = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(bi)))
	hB = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	al = hA
	aa = hD
	d9 = hB
	ea = hC
	goto b5
f:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = bq
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bn
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = bp
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 16
	ei = 0
	goto y
b6:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	aA = hK
	goto b7
b8:
	hM = m.G0
	eb = hM - 16
	m.G0 = eb
	y = eb
	bj = base.B2i32(al&1 == 0)
	goto b9
ca:
	ec = hN
	goto cb
cc:
	hO = m.G1
	ed = 0
	if base.B2i32(hO == ed)|base.B2i32(aA == ed) != 0 {
		goto ct
	}
	cG = al
cu:
	hR = m.G1
	if hR == 0 {
		cI = cG
		goto x
	}
	H = cG
	goto cd
ct:
	m.StepsLeft = b - 1
	hP = Fn7440(m, al, aa)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		bn = al
		bo = aa
		bp = bj
		bq = 0
		goto f
	}
	cG = hP
	goto cu
ce:
	aB = bj
	goto cf
cg:
	if aB != 0 {
		aC = H
		goto n
	}
	if H&2 != 0 {
		aC = H
		goto n
	}
	hU = *(*int32)(unsafe.Add(a, uint32(H)))
	if hU&31 != 10 {
		aC = H
		goto n
	}
	goto ch
ci:
	m.StepsLeft = b - 1
	hW = Fn4267(m, H, aa)
	a = m.M
	b = m.StepsLeft
	ee = 1
	hX = m.G1
	if hX == ee {
		bn = H
		bo = aa
		bp = aB
		bq = ee
		goto f
	}
	cH = hW
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	bk = y + 12
	bl = y + 8
	goto cl
cm:
	ef = 1
	m.StepsLeft = b - 1
	Fn7400(m, bk, bl, ef)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == ef {
		bn = bk
		bo = bl
		bp = aB
		bq = 2
		goto f
	}
	goto cn
co:
	h3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bm = h4
	goto cp
cq:
	eg = 1
	m.StepsLeft = b - 1
	h6 = Fn10848(m, bm, 45, eg, y)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == eg {
		bn = bm
		bo = bl
		bp = aB
		bq = 3
		goto f
	}
	eh = h6
	goto cr
cs:
	m.G0 = y + 16
	ei = cI
	goto y
b0:
	ek = ik
	goto b1
b2:
	cJ = 0
	im = m.G1
	if im == 2 {
		goto cv
	}
	am = U
	ab = 3
	el = cJ
	em = cJ
cw:
	iv = m.G1
	if iv == 2 {
		goto cx
	}
	aE = cJ
cy:
	iC = m.G1
	if iC == 0 {
		goto cz
	}
	z = el
	bt = em
cA:
	iE = m.G1
	if bt != 0 {
		goto cB
	}
	eo = 1
cC:
	if eo != 0 {
		goto cD
	}
	I = am
cE:
	iJ = m.G1
	if iJ != 0 {
		goto cF
	}
	aF = base.B2i32(I == 0)
cG:
	iK = m.G1
	if iK == 0 {
		goto cH
	}
cI:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(aE == 1) != 0 {
		goto cJ
	}
	cL = I
cK:
	iP = m.G1
	if iP == 0 {
		cM = cL
		goto z
	}
	aG = cL
o:
	iQ = m.G1
	if iQ == 0 {
		goto cL
	}
	bu = aG
	bv = ab
cM:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(aE == 2) != 0 {
		goto cN
	}
cO:
	iT = m.G1
	if iT == 0 {
		goto cP
	}
	bw = bu
cQ:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(aE == 3) != 0 {
		goto cR
	}
	et = bw
cS:
	cM = et
z:
	iZ = m.G1
	if iZ == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i9 = m.G1
	if i9 == 1 {
		f = d
		g = o
		h = T
		i = aD
		j = U
		k = u
		l = t
		n = 2
		goto a
	}
	cN = eu
	goto b3
cv:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 16
	iq = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(bs)))
	is = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	it = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	am = ir
	ab = iu
	el = is
	em = it
	goto cw
g:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = bA
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = bz
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 16
	eu = 0
	goto A
cx:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	aE = iB
	goto cy
cz:
	iD = m.G0
	en = iD - 16
	m.G0 = en
	z = en
	bt = base.B2i32(am&1 == 0)
	goto cA
cB:
	eo = iE
	goto cC
cD:
	iF = m.G1
	ep = 0
	if base.B2i32(iF == ep)|base.B2i32(aE == ep) != 0 {
		goto cU
	}
	cK = am
cV:
	iI = m.G1
	if iI == 0 {
		cM = cK
		goto z
	}
	I = cK
	goto cE
cU:
	m.StepsLeft = b - 1
	iG = Fn7440(m, am, ab)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		bx = am
		by = ab
		bz = bt
		bA = 0
		goto g
	}
	cK = iG
	goto cV
cF:
	aF = bt
	goto cG
cH:
	if aF != 0 {
		aG = I
		goto o
	}
	if I&2 != 0 {
		aG = I
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(I)))
	if iL&31 != 10 {
		aG = I
		goto o
	}
	goto cI
cJ:
	m.StepsLeft = b - 1
	iN = Fn4267(m, I, ab)
	a = m.M
	b = m.StepsLeft
	eq = 1
	iO = m.G1
	if iO == eq {
		bx = I
		by = ab
		bz = aF
		bA = eq
		goto g
	}
	cL = iN
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ab
	bu = z + 12
	bv = z + 8
	goto cM
cN:
	er = 1
	m.StepsLeft = b - 1
	Fn7400(m, bu, bv, er)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == er {
		bx = bu
		by = bv
		bz = aF
		bA = 2
		goto g
	}
	goto cO
cP:
	iU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bw = iV
	goto cQ
cR:
	es = 1
	m.StepsLeft = b - 1
	iX = Fn10848(m, bw, 45, es, z)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == es {
		bx = bw
		by = bv
		bz = aF
		bA = 3
		goto g
	}
	et = iX
	goto cS
cT:
	m.G0 = z + 16
	eu = cM
	goto A
ah:
	ev = jb
	goto ai
aj:
	cO = 0
	jd = m.G1
	if jd == 2 {
		goto cW
	}
	an = aI
	ac = 3
	ew = cO
	ex = cO
cX:
	jm = m.G1
	if jm == 2 {
		goto cY
	}
	aJ = cO
cZ:
	jt = m.G1
	if jt == 0 {
		goto c0
	}
	A = ew
	bD = ex
c1:
	jv = m.G1
	if bD != 0 {
		goto c2
	}
	ez = 1
c3:
	if ez != 0 {
		goto c4
	}
	J = an
c5:
	jA = m.G1
	if jA != 0 {
		goto c6
	}
	aK = base.B2i32(J == 0)
c7:
	jB = m.G1
	if jB == 0 {
		goto c8
	}
c9:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(aJ == 1) != 0 {
		goto da
	}
	cQ = J
db:
	jG = m.G1
	if jG == 0 {
		cR = cQ
		goto B
	}
	aL = cQ
p:
	jH = m.G1
	if jH == 0 {
		goto dc
	}
	bE = aL
	bF = ac
dd:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(aJ == 2) != 0 {
		goto de
	}
df:
	jK = m.G1
	if jK == 0 {
		goto dg
	}
	bG = bE
dh:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(aJ == 3) != 0 {
		goto di
	}
	eE = bG
dj:
	cR = eE
B:
	jQ = m.G1
	if jQ == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	j0 = m.G1
	if j0 == 1 {
		f = d
		g = o
		h = T
		i = aH
		j = aI
		k = u
		l = t
		n = 3
		goto a
	}
	cS = eF
	goto ak
cW:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 16
	jh = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(bC)))
	jj = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	an = ji
	ac = jl
	ew = jj
	ex = jk
	goto cX
h:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = bK
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bJ
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 16
	eF = 0
	goto C
cY:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	aJ = js
	goto cZ
c0:
	ju = m.G0
	ey = ju - 16
	m.G0 = ey
	A = ey
	bD = base.B2i32(an&1 == 0)
	goto c1
c2:
	ez = jv
	goto c3
c4:
	jw = m.G1
	eA = 0
	if base.B2i32(jw == eA)|base.B2i32(aJ == eA) != 0 {
		goto dl
	}
	cP = an
dm:
	jz = m.G1
	if jz == 0 {
		cR = cP
		goto B
	}
	J = cP
	goto c5
dl:
	m.StepsLeft = b - 1
	jx = Fn7440(m, an, ac)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		bH = an
		bI = ac
		bJ = bD
		bK = 0
		goto h
	}
	cP = jx
	goto dm
c6:
	aK = bD
	goto c7
c8:
	if aK != 0 {
		aL = J
		goto p
	}
	if J&2 != 0 {
		aL = J
		goto p
	}
	jC = *(*int32)(unsafe.Add(a, uint32(J)))
	if jC&31 != 10 {
		aL = J
		goto p
	}
	goto c9
da:
	m.StepsLeft = b - 1
	jE = Fn4267(m, J, ac)
	a = m.M
	b = m.StepsLeft
	eB = 1
	jF = m.G1
	if jF == eB {
		bH = J
		bI = ac
		bJ = aK
		bK = eB
		goto h
	}
	cQ = jE
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ac
	bE = A + 12
	bF = A + 8
	goto dd
de:
	eC = 1
	m.StepsLeft = b - 1
	Fn7400(m, bE, bF, eC)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == eC {
		bH = bE
		bI = bF
		bJ = aK
		bK = 2
		goto h
	}
	goto df
dg:
	jL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bG = jM
	goto dh
di:
	eD = 1
	m.StepsLeft = b - 1
	jO = Fn10848(m, bG, 45, eD, A)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == eD {
		bH = bG
		bI = bF
		bJ = aK
		bK = 3
		goto h
	}
	eE = jO
	goto dj
dk:
	m.G0 = A + 16
	eF = cR
	goto C
am:
	cU = 0
	j3 = m.G1
	if j3 == 2 {
		goto dn
	}
	ao = bM
	ad = 3
	eG = cU
	eH = cU
do:
	kc = m.G1
	if kc == 2 {
		goto dp
	}
	aM = cU
dq:
	kj = m.G1
	if kj == 0 {
		goto dr
	}
	B = eG
	bO = eH
ds:
	kl = m.G1
	if bO != 0 {
		goto dt
	}
	eJ = 1
du:
	if eJ != 0 {
		goto dv
	}
	K = ao
dw:
	kq = m.G1
	if kq != 0 {
		goto dx
	}
	aN = base.B2i32(K == 0)
dy:
	kr = m.G1
	if kr == 0 {
		goto dz
	}
dA:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(aM == 1) != 0 {
		goto dB
	}
	cW = K
dC:
	kw = m.G1
	if kw == 0 {
		cX = cW
		goto D
	}
	aO = cW
q:
	kx = m.G1
	if kx == 0 {
		goto dD
	}
	bP = aO
	bQ = ad
dE:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(aM == 2) != 0 {
		goto dF
	}
dG:
	kA = m.G1
	if kA == 0 {
		goto dH
	}
	bR = bP
dI:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(aM == 3) != 0 {
		goto dJ
	}
	eO = bR
dK:
	cX = eO
D:
	kG = m.G1
	if kG == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kQ = m.G1
	if kQ == 1 {
		f = d
		g = o
		h = T
		i = bM
		j = cT
		k = u
		l = t
		n = 4
		goto a
	}
	eQ = eP
	goto an
dn:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 16
	j7 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	j9 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	ao = j8
	ad = kb
	eG = j9
	eH = ka
	goto do
i:
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = bV
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 4
	kM = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bS
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = bU
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 16
	eP = 0
	goto E
dp:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	aM = ki
	goto dq
dr:
	kk = m.G0
	eI = kk - 16
	m.G0 = eI
	B = eI
	bO = base.B2i32(ao&1 == 0)
	goto ds
dt:
	eJ = kl
	goto du
dv:
	km = m.G1
	eK = 0
	if base.B2i32(km == eK)|base.B2i32(aM == eK) != 0 {
		goto dM
	}
	cV = ao
dN:
	kp = m.G1
	if kp == 0 {
		cX = cV
		goto D
	}
	K = cV
	goto dw
dM:
	m.StepsLeft = b - 1
	kn = Fn7439(m, ao, ad)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		bS = ao
		bT = ad
		bU = bO
		bV = 0
		goto i
	}
	cV = kn
	goto dN
dx:
	aN = bO
	goto dy
dz:
	if aN != 0 {
		aO = K
		goto q
	}
	if K&2 != 0 {
		aO = K
		goto q
	}
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	if ks&31 != 10 {
		aO = K
		goto q
	}
	goto dA
dB:
	m.StepsLeft = b - 1
	ku = Fn4262(m, K, ad)
	a = m.M
	b = m.StepsLeft
	eL = 1
	kv = m.G1
	if kv == eL {
		bS = K
		bT = ad
		bU = aN
		bV = eL
		goto i
	}
	cW = ku
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ad
	bP = B + 12
	bQ = B + 8
	goto dE
dF:
	eM = 1
	m.StepsLeft = b - 1
	Fn7400(m, bP, bQ, eM)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == eM {
		bS = bP
		bT = bQ
		bU = aN
		bV = 2
		goto i
	}
	goto dG
dH:
	kB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bR = kC
	goto dI
dJ:
	eN = 1
	m.StepsLeft = b - 1
	kE = Fn10848(m, bR, 43, eN, B)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == eN {
		bS = bR
		bT = bQ
		bU = aN
		bV = 3
		goto i
	}
	eO = kE
	goto dK
dL:
	m.G0 = B + 16
	eP = cX
	goto E
ap:
	aq = T
	goto aq
ar:
	switch aq {
	case 0:
		cY = aq
		goto ax
	case 1:
		O = d
		aW = aq
		p = V
		q = ap
		r = u
		s = t
		goto d
	default:
	}
	goto as
at:
	m.StepsLeft = b - 1
	kU = Fn7398(m, V)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		f = d
		g = o
		h = aq
		i = V
		j = ap
		k = u
		l = t
		n = 5
		goto a
	}
	bX = kU
	goto au
av:
	eR = base.B2i32(bX == 0)
	if bX == 0 {
		O = d
		aW = eR
		p = V
		q = ap
		r = u
		s = t
		goto d
	}
	eS = eR
	goto aw
ay:
	cZ = 0
	kY = m.G1
	if kY == 2 {
		goto dO
	}
	bY = cZ
	eU = cZ
dP:
	k5 = m.G1
	if k5 == 2 {
		goto dQ
	}
	eV = cZ
dR:
	lc = m.G1
	if lc == 0 {
		goto dS
	}
	c0 = eU
dT:
	le = m.G1
	eW = 0
	if base.B2i32(le == eW)|base.B2i32(eV == eW) != 0 {
		goto dU
	}
	eX = bY
dV:
	lh = m.G1
	if lh == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	lr = m.G1
	if lr == 1 {
		f = d
		g = o
		h = cY
		i = V
		j = ap
		k = u
		l = t
		n = 6
		goto a
	}
	c1 = eZ
	goto az
dO:
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 - 8
	k2 = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(k2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(eT)))
	k4 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	bY = k3
	eU = k4
	goto dP
dX:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = 0
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bY
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = c0
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 8
	eZ = 0
	goto F
dQ:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	eV = lb
	goto dR
dS:
	ld = *(*int32)(unsafe.Add(a, _consts[53]))
	c0 = ld
	goto dT
dU:
	m.StepsLeft = b - 1
	lf = Fn3978(m, c0, bY)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		goto dX
	}
	eX = lf
	goto dV
dW:
	eZ = eX
	goto F
aA:
	m.StepsLeft = b
	return c1
aB:
	bZ = 0
	lu = m.G1
	if lu == 2 {
		goto dY
	}
	aP = L
	e0 = bZ
	e1 = bZ
	c2 = bZ
dZ:
	lD = m.G1
	if lD == 2 {
		goto d0
	}
	b1 = bZ
d1:
	lK = m.G1
	if lK == 0 {
		goto d2
	}
	c3 = e0
	aQ = e1
d3:
	lL = m.G1
	e4 = 0
	if base.B2i32(lL == e4)|base.B2i32(b1 == e4) != 0 {
		goto d4
	}
	aR = c3
d5:
	lO = m.G1
	lP = m.G1
	if lP != 0 {
		goto d6
	}
	e5 = base.B2i32(aR != 2)
d7:
	if e5 != 0 {
		goto d8
	}
	e6 = 1
d9:
	if e6 == 0 {
		c4 = aR
		goto G
	}
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(b1 == 1) != 0 {
		goto ea
	}
	aS = aR
eb:
	lT = m.G1
	if lT == 0 {
		goto ec
	}
ed:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(b1 == 2) != 0 {
		goto ee
	}
	e9 = aS
ef:
	c4 = e9
G:
	lX = m.G1
	if lX == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ma = m.G1
	if ma == 1 {
		f = w
		g = o
		h = L
		i = N
		j = C
		k = D
		l = E
		n = 7
		goto a
	}
	aT = fa
	goto aC
dY:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 16
	ly = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(b0)))
	lA = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	aP = lz
	e0 = lC
	e1 = lA
	c2 = lB
	goto dZ
r:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = c6
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aP
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = c2
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 16
	fa = 0
	goto H
d0:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	b1 = lJ
	goto d1
d2:
	e2 = m.G0
	e3 = e2 - 16
	m.G0 = e3
	c3 = e2
	aQ = e3
	goto d3
d4:
	m.StepsLeft = b - 1
	lM = Fn3992(m, aP)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		c5 = c3
		c6 = 0
		goto r
	}
	aR = lM
	goto d5
d6:
	e5 = c2
	goto d7
d8:
	e6 = lO
	goto d9
ea:
	m.StepsLeft = b - 1
	lR = Fn3993(m, aP)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	lS = m.G1
	if lS == e7 {
		c5 = aR
		c6 = e7
		goto r
	}
	aS = lR
	goto eb
ec:
	if aS != 2 {
		c4 = aS
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	goto ed
ee:
	e8 = 1
	m.StepsLeft = b - 1
	lV = Fn3980(m, e8, aQ)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == e8 {
		c5 = aS
		c6 = 2
		goto r
	}
	e9 = lV
	goto ef
eg:
	m.G0 = aQ + 16
	fa = c4
	goto H
aD:
	mc = m.G1
	if mc == 2 {
		goto eh
	}
	aU = w
	c8 = o
	ae = aT
ei:
	mk = m.G1
	if mk == 2 {
		goto ej
	}
	fb = 0
ek:
	mr = m.G1
	if mr|aU == 0 {
		goto el
	}
	mu = m.G1
	fh = 0
	if base.B2i32(mu == fh)|base.B2i32(fb == fh) != 0 {
		goto em
	}
	fj = aU
en:
	mx = m.G1
	if mx == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	mH = m.G1
	if mH == 1 {
		f = w
		g = o
		h = aT
		i = N
		j = C
		k = D
		l = E
		n = 8
		goto a
	}
	da = aV
	goto aE
eh:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 12
	mg = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(c7)))
	mi = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	aU = mh
	c8 = mi
	ae = mj
	goto ei
ep:
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = 0
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 4
	mD = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aU
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = ae
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 12
	aV = 0
	goto c
ej:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	fb = mq
	goto ek
el:
	fc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if fc&8192 == 0 {
		goto eq
	}
	fe = int32(uint32(fc)>>15) & 127
	if fe == 0 {
		goto er
	}
	ff = fe
	fg = ae + 12
es:
	mt = *(*int32)(unsafe.Add(a, uint32(fg+ff<<2-4)))
	aV = mt
	goto c
et:
	ms = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	ff = fd
	fg = ms
	goto es
eq:
	fd = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if fd != 0 {
		goto et
	}
	aV = 2
	goto c
er:
	aV = 2
	goto c
em:
	fi = 1
	m.StepsLeft = b - 1
	mv = Fn4015(m, aU, c8, ae, fi)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == fi {
		goto ep
	}
	fj = mv
	goto en
eo:
	aV = fj
	goto c
aG:
	mK = *(*int32)(unsafe.Add(a, _consts[6]))
	b3 = mK
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5050(m, b3, 25273645, 0)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		f = b3
		g = o
		h = db
		i = dc
		j = dd
		k = de
		l = df
		n = 9
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	dg = aW
	goto aM
aN:
	fl = base.B2i32(O == 1)
	if O == 1 {
		fr = fl
		goto aS
	}
	dh = fl
	goto aO
aP:
	fm = 1
	mR = m.G1
	if mR == 2 {
		goto eu
	}
	b4 = O
	dj = fm
	dk = fm
ev:
	mZ = m.G1
	if mZ == 2 {
		goto ew
	}
	dl = 0
ex:
	m6 = m.G1
	fn = 0
	if base.B2i32(m6 == fn)|base.B2i32(dl == fn) != 0 {
		goto ey
	}
	dm = b4
ez:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(dl == 1) != 0 {
		goto eA
	}
eB:
	nb = m.G1
	if nb == 0 {
		goto eC
	}
eD:
	nl = m.G1
	if nl == 1 {
		f = O
		g = o
		h = dh
		i = p
		j = q
		k = r
		l = s
		n = 10
		goto a
	}
	goto aQ
eu:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 12
	mV = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(di)))
	mX = *(*int32)(unsafe.Add(a, uint32(di)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(di)+8))
	b4 = mW
	dj = mX
	dk = mY
	goto ev
I:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = fq
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = fp
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = dk
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 12
	goto eD
ew:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 4
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	dl = m5
	goto ex
ey:
	m.StepsLeft = b - 1
	m7 = Fn10814(m, b4, dj, dk)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		fp = b4
		fq = 0
		goto I
	}
	dm = m7
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn5224(m, dm)
	a = m.M
	b = m.StepsLeft
	fo = 1
	na = m.G1
	if na == fo {
		fp = dm
		fq = fo
		goto I
	}
	goto eB
eC:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	fs = *(*int32)(unsafe.Add(a, uint32(o)))
	b5 = base.B2i32(fs&1 == 0)
	aX = fs
	goto aU
aW:
	m.StepsLeft = b - 1
	nq = Fn7421(m, aX)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		f = b5
		g = o
		h = aX
		i = p
		j = q
		k = r
		l = s
		n = 11
		goto a
	}
	ft = nq
	goto aX
aY:
	nt = base.B2i32(v < 0)
	if v < 0 {
		gc = nt
		gd = o
		ge = v
		gf = p
		gg = q
		gh = r
		gi = s
		goto bq
	}
	b6 = base.B2i32(1073741823 < uint32(v))
	goto aZ
a0:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(e == 12) != 0 {
		goto eE
	}
	fD = b6
eF:
	ar = fD
	goto a1
eE:
	do = 0
	nw = m.G1
	if nw == 2 {
		goto eG
	}
	aY = v
	fu = do
	fv = do
eH:
	nE = m.G1
	if nE == 2 {
		goto eI
	}
	fw = do
eJ:
	nL = m.G1
	if nL == 0 {
		goto eK
	}
	b7 = fu
	b8 = fv
eL:
	nN = m.G1
	fy = 0
	if base.B2i32(nN == fy)|base.B2i32(fw == fy) != 0 {
		goto eM
	}
	af = b7
eN:
	nQ = m.G1
	if nQ == 0 {
		goto eO
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	n1 = m.G1
	if n1 == 1 {
		f = b6
		g = o
		h = v
		i = p
		j = q
		k = r
		l = s
		n = 12
		goto a
	}
	fD = fC
	goto eF
eG:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 12
	nA = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(nA)))
	nB = *(*int32)(unsafe.Add(a, uint32(dp)))
	nC = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	aY = nB
	fu = nC
	fv = nD
	goto eH
eP:
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = 0
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 4
	nX = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aY
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = b8
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 12
	fC = 0
	goto J
eI:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 4
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	fw = nK
	goto eJ
eK:
	fx = aY >> 31
	nM = *(*int32)(unsafe.Add(a, _consts[54]))
	b7 = nM
	b8 = fx ^ aY - fx
	goto eL
eM:
	dq = 1
	m.StepsLeft = b - 1
	nO = Fn4188(m, b7, dq, dq)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == dq {
		goto eP
	}
	af = nO
	goto eN
eO:
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if dr&16384 != 0 {
		goto eQ
	}
	nR = *(*int32)(unsafe.Add(a, uint32(af+16)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = b8
	fA = dr
	fB = 1
eR:
	*(*int32)(unsafe.Add(a, uint32(af+12))) = fB
	if aY < 0 {
		goto eS
	}
eT:
	fC = af
	goto J
eQ:
	fz = dr&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(af))) = fz
	fA = fz
	fB = b8
	goto eR
eS:
	*(*int32)(unsafe.Add(a, uint32(af))) = fA & -8193
	goto eT
a2:
	aZ = o
	goto a3
a4:
	fF = n2
	goto a5
a6:
	m.StepsLeft = b - 1
	n5 = Fn7477(m, ar, p)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		f = ar
		g = aZ
		h = v
		i = p
		j = q
		k = r
		l = s
		n = 13
		goto a
	}
	a0 = n5
	goto a7
a8:
	if a0&-3 == 0 {
		as = ar
		W = a0
		X = v
		goto v
	}
	b9 = base.B2i32(p&1 == 0)
	goto a9
ba:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(e == 14) != 0 {
		goto eU
	}
	fG = v
eV:
	fH = fG
	goto bb
eU:
	m.StepsLeft = b - 1
	oa = Fn7421(m, p)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		f = b9
		g = a0
		h = v
		i = p
		j = q
		k = r
		l = s
		n = 14
		goto a
	}
	fG = oa
	goto eV
bc:
	fI = b9
	goto bd
be:
	fJ = 0
	oe = m.G1
	if oe == 2 {
		goto eW
	}
	ca = X
	fL = fJ
eX:
	ol = m.G1
	if ol == 2 {
		goto eY
	}
	fM = fJ
eZ:
	os = m.G1
	if os == 0 {
		goto e0
	}
	dt = fL
e1:
	ou = m.G1
	fN = 0
	if base.B2i32(ou == fN)|base.B2i32(fM == fN) != 0 {
		goto e2
	}
	fO = ca
e3:
	ox = m.G1
	if ox == 0 {
		goto e4
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	oH = m.G1
	if oH == 1 {
		f = as
		g = W
		h = X
		i = p
		j = q
		k = r
		l = s
		n = 15
		goto a
	}
	ag = fQ
	goto bf
eW:
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh - 8
	oi = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(oi)))
	oj = *(*int32)(unsafe.Add(a, uint32(fK)))
	ok = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	ca = oj
	fL = ok
	goto eX
e5:
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = 0
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 4
	oD = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = ca
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = dt
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 8
	fQ = 0
	goto K
eY:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	fM = or
	goto eZ
e0:
	ot = *(*int32)(unsafe.Add(a, _consts[53]))
	dt = ot
	goto e1
e2:
	m.StepsLeft = b - 1
	ov = Fn3978(m, dt, ca)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		goto e5
	}
	fO = ov
	goto e3
e4:
	fQ = fO
	goto K
bg:
	du = 0
	oJ = m.G1
	if oJ == 2 {
		goto e6
	}
	at = q
	ah = as
	fR = du
	fS = du
e7:
	oS = m.G1
	if oS == 2 {
		goto e8
	}
	a1 = du
e9:
	oZ = m.G1
	if oZ == 0 {
		goto fa
	}
	F = fR
	cc = fS
fb:
	o1 = m.G1
	if cc != 0 {
		goto fc
	}
	fU = 1
fd:
	if fU != 0 {
		goto fe
	}
	P = at
ff:
	o6 = m.G1
	if o6 != 0 {
		goto fg
	}
	a2 = base.B2i32(P == 0)
fh:
	o7 = m.G1
	if o7 == 0 {
		goto fi
	}
fj:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(a1 == 1) != 0 {
		goto fk
	}
	dw = P
fl:
	pc = m.G1
	if pc == 0 {
		dx = dw
		goto L
	}
	a3 = dw
s:
	pd = m.G1
	if pd == 0 {
		goto fm
	}
	cd = a3
	ce = ah
fn:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(a1 == 2) != 0 {
		goto fo
	}
fp:
	pg = m.G1
	if pg == 0 {
		goto fq
	}
	cf = cd
fr:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(a1 == 3) != 0 {
		goto fs
	}
	fZ = cf
ft:
	dx = fZ
L:
	pm = m.G1
	if pm == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	pw = m.G1
	if pw == 1 {
		f = as
		g = W
		h = X
		i = ag
		j = q
		k = r
		l = s
		n = 16
		goto a
	}
	dy = f0
	goto bh
e6:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 16
	oN = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(oN)))
	oO = *(*int32)(unsafe.Add(a, uint32(cb)))
	oP = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	at = oO
	ah = oR
	fR = oP
	fS = oQ
	goto e7
j:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = cj
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cg
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = ci
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 16
	f0 = 0
	goto M
e8:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 4
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	a1 = oY
	goto e9
fa:
	o0 = m.G0
	fT = o0 - 16
	m.G0 = fT
	F = fT
	cc = base.B2i32(at&1 == 0)
	goto fb
fc:
	fU = o1
	goto fd
fe:
	o2 = m.G1
	fV = 0
	if base.B2i32(o2 == fV)|base.B2i32(a1 == fV) != 0 {
		goto fv
	}
	dv = at
fw:
	o5 = m.G1
	if o5 == 0 {
		dx = dv
		goto L
	}
	P = dv
	goto ff
fv:
	m.StepsLeft = b - 1
	o3 = Fn7440(m, at, ah)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		cg = at
		ch = ah
		ci = cc
		cj = 0
		goto j
	}
	dv = o3
	goto fw
fg:
	a2 = cc
	goto fh
fi:
	if a2 != 0 {
		a3 = P
		goto s
	}
	if P&2 != 0 {
		a3 = P
		goto s
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if o8&31 != 10 {
		a3 = P
		goto s
	}
	goto fj
fk:
	m.StepsLeft = b - 1
	pa = Fn4267(m, P, ah)
	a = m.M
	b = m.StepsLeft
	fW = 1
	pb = m.G1
	if pb == fW {
		cg = P
		ch = ah
		ci = a2
		cj = fW
		goto j
	}
	dw = pa
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ah
	cd = F + 12
	ce = F + 8
	goto fn
fo:
	fX = 1
	m.StepsLeft = b - 1
	Fn7400(m, cd, ce, fX)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == fX {
		cg = cd
		ch = ce
		ci = a2
		cj = 2
		goto j
	}
	goto fp
fq:
	ph = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cf = pi
	goto fr
fs:
	fY = 1
	m.StepsLeft = b - 1
	pk = Fn10848(m, cf, 45, fY, F)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == fY {
		cg = cf
		ch = ce
		ci = a2
		cj = 3
		goto j
	}
	fZ = pk
	goto ft
fu:
	m.G0 = F + 16
	f0 = dx
	goto M
bj:
	dz = 0
	pz = m.G1
	if pz == 2 {
		goto fx
	}
	au = cl
	ai = 3
	f1 = dz
	f2 = dz
fy:
	pI = m.G1
	if pI == 2 {
		goto fz
	}
	a5 = dz
fA:
	pP = m.G1
	if pP == 0 {
		goto fB
	}
	G = f1
	cn = f2
fC:
	pR = m.G1
	if cn != 0 {
		goto fD
	}
	f4 = 1
fE:
	if f4 != 0 {
		goto fF
	}
	Q = au
fG:
	pW = m.G1
	if pW != 0 {
		goto fH
	}
	a6 = base.B2i32(Q == 0)
fI:
	pX = m.G1
	if pX == 0 {
		goto fJ
	}
fK:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(a5 == 1) != 0 {
		goto fL
	}
	dB = Q
fM:
	p2 = m.G1
	if p2 == 0 {
		dC = dB
		goto N
	}
	a7 = dB
t:
	p3 = m.G1
	if p3 == 0 {
		goto fN
	}
	co = a7
	cp = ai
fO:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(a5 == 2) != 0 {
		goto fP
	}
fQ:
	p6 = m.G1
	if p6 == 0 {
		goto fR
	}
	cq = co
fS:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(a5 == 3) != 0 {
		goto fT
	}
	f9 = cq
fU:
	dC = f9
N:
	qc = m.G1
	if qc == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	qm = m.G1
	if qm == 1 {
		f = cl
		g = W
		h = a4
		i = ag
		j = q
		k = r
		l = s
		n = 17
		goto a
	}
	a8 = ga
	goto bk
fx:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 16
	pD = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(cm)))
	pF = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	pH = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	au = pE
	ai = pH
	f1 = pF
	f2 = pG
	goto fy
k:
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = cu
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 4
	qi = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cr
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = ct
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 16
	ga = 0
	goto O
fz:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 4
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	a5 = pO
	goto fA
fB:
	pQ = m.G0
	f3 = pQ - 16
	m.G0 = f3
	G = f3
	cn = base.B2i32(au&1 == 0)
	goto fC
fD:
	f4 = pR
	goto fE
fF:
	pS = m.G1
	f5 = 0
	if base.B2i32(pS == f5)|base.B2i32(a5 == f5) != 0 {
		goto fW
	}
	dA = au
fX:
	pV = m.G1
	if pV == 0 {
		dC = dA
		goto N
	}
	Q = dA
	goto fG
fW:
	m.StepsLeft = b - 1
	pT = Fn7439(m, au, ai)
	a = m.M
	b = m.StepsLeft
	pU = m.G1
	if pU == 1 {
		cr = au
		cs = ai
		ct = cn
		cu = 0
		goto k
	}
	dA = pT
	goto fX
fH:
	a6 = cn
	goto fI
fJ:
	if a6 != 0 {
		a7 = Q
		goto t
	}
	if Q&2 != 0 {
		a7 = Q
		goto t
	}
	pY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if pY&31 != 10 {
		a7 = Q
		goto t
	}
	goto fK
fL:
	m.StepsLeft = b - 1
	p0 = Fn4262(m, Q, ai)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	p1 = m.G1
	if p1 == f6 {
		cr = Q
		cs = ai
		ct = a6
		cu = f6
		goto k
	}
	dB = p0
	goto fM
fN:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ai
	co = G + 12
	cp = G + 8
	goto fO
fP:
	f7 = 1
	m.StepsLeft = b - 1
	Fn7400(m, co, cp, f7)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == f7 {
		cr = co
		cs = cp
		ct = a6
		cu = 2
		goto k
	}
	goto fQ
fR:
	p7 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cq = p8
	goto fS
fT:
	f8 = 1
	m.StepsLeft = b - 1
	qa = Fn10848(m, cq, 43, f8, G)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == f8 {
		cr = cq
		cs = cp
		ct = a6
		cu = 3
		goto k
	}
	f9 = qa
	goto fU
fV:
	m.G0 = G + 16
	ga = dC
	goto O
bl:
	m.StepsLeft = b - 1
	qo = Fn3998(m, ag, a8)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		f = a8
		g = W
		h = a4
		i = ag
		j = q
		k = r
		l = s
		n = 18
		goto a
	}
	goto bm
bn:
	dD = a4 - 1
	if dD != 0 {
		cl = a8
		a4 = dD
		goto bi
	}
	gb = dD
	goto bo
bp:
	m.StepsLeft = b
	return cw
br:
	qt = *(*int32)(unsafe.Add(a, _consts[24]))
	dK = qt
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5050(m, dK, 25254250, 0)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		f = dK
		g = gd
		h = ge
		i = gf
		j = gg
		k = gh
		l = gi
		n = 19
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, fj, fk, fl, fm, fn, l, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, av, aw, ab, c0, c1, bs, ax, ay, az int32
	var aA, bt, aB, aC, aD, aE, aF, fE, fF, fG, fH, fI, fJ, fK, i, fL int32
	var c2, c3, c, aG, fM, c4, bu, fN, fO, fP, fQ, fR, aH, fS, fT, fU int32
	var fV, aI, X, aJ, bv, fW, fX, fY, fZ, f0, f1, f2, bw, f3, c5, f4 int32
	var f5, I, f6, bx, f7, f8, c6, f9, ga, c7, gb, c8, c9, da, gc, gd int32
	var ge, gf, gg, gh, aK, gi, gj, gk, by, gl, d, gm, db, gn, bz, gp int32
	var dc, aL, bA, f, gq, aM, dd, de, df, dg, g, j, k, dh, Y, D int32
	var F, P, e, h, Q, R, gr, di, gs, gt, gu, dj, dk, dl, bB, aN int32
	var gv, dm, gw, gx, gy, gz, gA, dn, gB, gC, aO, do, gD, bC, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, dp, gM, gN, bD, gO, dq, gP, gQ, bE, gR int32
	var gS, gT, gU, gV, gW, dr, gX, gY, gZ, ds, dt, g0, ac, g1, aP, g2 int32
	var g3, du, g4, aQ, ak, g5, dv, g6, aR, g7, g8, g9, ha, hb, aS, hc int32
	var hd, he, hf, J, dw, dx, bF, hg, hh, hi, hj, hk, hl, hm, bG, hn int32
	var ho, dy, dz, aT, bH, hp, dA, bI, hq, dB, hr, hs, bJ, ht, dC, hu int32
	var hv, hw, hx, dD, aU, bK, bL, hy, hz, dE, hA, bM, hB, hC, dF, dG int32
	var dH, dI, hD, hE, hF, hG, hH, hI, aV, hJ, hK, hL, dJ, hM, dK, aW int32
	var hN, dL, dM, dN, ad, bN, hO, aX, hP, bO, hQ, hR, hS, hT, hU, dO int32
	var hV, hW, aY, dP, hX, hY, hZ, h0, h1, h2, h3, dQ, h4, dR, Z, dS int32
	var h5, h6, h7, dT, h8, h9, bP, ia, dU, ib, ic, id, ie, ig, ih, ii int32
	var dV, ij, ik, il, dW, im, dX, in, bQ, dY, dZ, io, ip, bR, iq, al int32
	var K, L, N, ir, is, it, aZ, iu, iv, am, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, iw, an, ae, ao, ix, d8, iy, af, iz, iA, iB, iC, iD, ag int32
	var iE, iF, iG, iH, iI, iJ, aa, d9, ea, eb, a0, bS, iK, iL, iM, iN int32
	var iO, iP, iQ, ap, iR, iS, bT, iT, ec, a1, a2, bU, iU, ed, iV, iW int32
	var O, iX, ee, bV, iY, iZ, ef, i0, aq, i1, i2, i3, eg, eh, a3, ei int32
	var ej, i4, i5, i6, ek, bW, i7, i8, i9, ja, jb, a4, a5, a6, a7, jc int32
	var jd, je, jf, jg, jh, ah, ji, jj, jk, el, jl, bX, jm, a8, jn, jo int32
	var jp, em, bY, bZ, jq, jr, b0, a9, G, H, S, T, U, js, jt, ar int32
	var en, ju, jv, jw, jx, jy, jz, eo, jA, jB, as, at, jC, jD, jE, jF int32
	var jG, jH, jI, b1, jJ, ep, jK, eq, er, jL, jM, b2, jN, ba, jO, jP int32
	var b3, jQ, jR, es, jS, et, jT, eu, ev, ew, jU, jV, jW, jX, jY, jZ int32
	var ex, j0, j1, j2, b4, j3, ey, ez, j4, j5, eA, bb, bc, j6, b5, j7 int32
	var j8, j9, ka, kb, ai, kc, kd, ke, kf, kg, kh, b6, bd, be, bf, eB int32
	var eC, ki, kj, kk, kl, km, kn, ko, b7, kp, kq, b8, eD, kr, ks, kt int32
	var bg, bh, b9, ku, eE, eF, kv, kw, V, kx, ky, eG, bi, bj, ca, kz int32
	var eH, eI, eJ, kA, eK, eL, eM, eN, kB, eO, kC, kD, eP, eQ, eR, eS int32
	var kE, kF, kG, kH, kI, kJ, aj, kK, kL, kM, eT, kN, W, kO, eU, eV int32
	var bk, kP, eW, kQ, kR, au, kS, eX, kT, kU, kV, eY, kW, eZ, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, kX, kY, bl, kZ, k0, k1, e0 int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, k2, k3, bm, k4, k5 int32
	var k6, e1, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, k7, k8, bn int32
	var k9, la, lb, e2, cI, bo, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, lc int32
	var e3, ld, le, lf, bp, bq, lg, lh, li, e4, e5, e6, cS, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, lj, cT, lk, ll, lm, ln, lo, lp, cU, lq, lr int32
	var ls, br, cV, cW, lt, lu, lv, lw, lx, ly, lz, cX, lA, ff, lB, lC int32
	var cY, lD, fg, lE, lF, fh, fi, lG, lH, lI, lJ, lK, lL, cZ, lM, lN int32
	var lO, lP, lQ, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, lR, lS, lT, lU, lV, lW, C, lX, lY, lZ int32
	E = 0
	fj = m.G1
	if fj == 2 {
		goto u
	}
	av = l0
	aw = l1
	ab = l2
	c0 = E
	c1 = E
	bs = E
	ax = E
	ay = E
	az = E
	aA = E
	bt = E
	aB = E
	aC = E
	aD = E
	aE = E
	aF = E
v:
	fE = m.G1
	if fE == 2 {
		goto w
	}
	i = E
x:
	fL = m.G1
	if fL == 0 {
		goto y
	}
	c = c0
	aG = c1
z:
	fM = m.G1
	c4 = 0
	if base.B2i32(fM == c4)|base.B2i32(i == c4) != 0 {
		goto A
	}
	d = bs
B:
	gm = m.G1
	if gm == 0 {
		goto C
	}
	aL = av
	bA = aw
	f = bt
D:
	gq = m.G1
	if gq == 0 {
		goto E
	}
	dd = aG
	de = ax
	df = az
	dg = aA
	g = aB
	j = aC
	k = aD
F:
	dh = aL
	Y = bA
	D = dd
	F = de
	P = ay
	e = df
	h = dg
	Q = aE
	R = aF
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = m.G1
	if gr == 0 {
		goto H
	}
	bB = dh
	aN = Y
I:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	ac = bB
K:
	g1 = m.G1
	if g1 != 0 {
		goto L
	}
	aP = base.B2i32(j == 0)
M:
	g2 = m.G1
	if g2 == 0 {
		goto N
	}
	aQ = ac
	ak = aP
O:
	g5 = m.G1
	if ak != 0 {
		goto P
	}
	dv = 1
Q:
	if dv != 0 {
		goto R
	}
	aW = ak
S:
	hN = m.G1
	if hN == 0 {
		goto T
	}
	dM = aQ
	dN = aW
U:
	ad = dM
	bN = dN
g:
	hO = m.G1
	if hO != 0 {
		goto V
	}
	aX = c + 24
W:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(i == 3) != 0 {
		goto X
	}
	dX = aX
Y:
	in = m.G1
	if in == 0 {
		goto Z
	}
	al = dX
	K = P
	L = Q
	N = R
aa:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(i == 4) != 0 {
		goto ab
	}
	aZ = ad
ac:
	iu = m.G1
	if iu == 0 {
		goto ad
	}
	an = aZ
	ae = al
	ao = D
ae:
	ix = m.G1
	if F != 0 {
		goto af
	}
	d8 = 1
ag:
	if d8 != 0 {
		goto ah
	}
	a8 = F
ai:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(i == 6) != 0 {
		goto aj
	}
	em = an
ak:
	bY = em
	bZ = a8
al:
	jq = m.G1
	if jq == 0 {
		goto am
	}
	b0 = bY
	a9 = ae
	G = ao
	H = bZ
	S = K
	T = L
	U = N
h:
	js = m.G1
	jt = m.G1
	if jt != 0 {
		goto an
	}
	ar = base.B2i32(G == 0)
ao:
	if ar != 0 {
		goto ap
	}
	en = 1
aq:
	if en != 0 {
		goto ar
	}
	ez = ar
as:
	j4 = m.G1
	if j4 == 0 {
		goto at
	}
	bb = ez
	bc = a9
au:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(i == 8) != 0 {
		goto av
	}
	W = bc
aw:
	kO = m.G1
	if kO == 0 {
		goto ax
	}
	bk = bb
ay:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(i == 9) != 0 {
		goto az
	}
	au = bk
aA:
	kS = m.G1
	if au != 0 {
		goto aB
	}
	eX = 1
aC:
	if eX == 0 {
		e4 = au
		e5 = W
		e6 = G
		cS = H
		e7 = S
		e8 = e
		e9 = h
		fa = g
		fb = j
		fc = k
		fd = T
		fe = U
		goto aD
	}
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(i == 10) != 0 {
		goto aE
	}
	eY = au
aF:
	kW = m.G1
	if kW == 0 {
		goto aG
	}
	eZ = eY
	cb = W
	cc = G
	cd = H
	ce = S
	cf = e
	cg = h
	ch = g
	ci = j
	cj = k
	ck = T
	cl = U
aH:
	kX = m.G1
	if kX == 0 {
		goto aI
	}
	bl = eZ
aJ:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(i == 11) != 0 {
		goto aK
	}
aL:
	k1 = m.G1
	if k1 == 0 {
		goto aM
	}
	e0 = bl
	cm = cb
	cn = cc
	co = cd
	cp = ce
	cq = cf
	cr = cg
	cs = ch
	ct = ci
	cu = cj
	cv = ck
	cw = cl
aN:
	k2 = m.G1
	if k2 == 0 {
		goto aO
	}
	bm = e0
aP:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(i == 12) != 0 {
		goto aQ
	}
aR:
	k6 = m.G1
	if k6 == 0 {
		goto aS
	}
	e1 = bm
	cx = cm
	cy = cn
	cz = co
	cA = cp
	cB = cq
	cC = cr
	cD = cs
	cE = ct
	cF = cu
	cG = cv
	cH = cw
aT:
	k7 = m.G1
	if k7 == 0 {
		goto aU
	}
	bn = e1
aV:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(i == 13) != 0 {
		goto aW
	}
aX:
	lb = m.G1
	if lb == 0 {
		goto aY
	}
	e2 = bn
	cI = cx
	bo = cy
	cJ = cz
	cK = cA
	cL = cB
	cM = cC
	cN = cD
	cO = cE
	cP = cF
	cQ = cG
	cR = cH
aZ:
	lc = m.G1
	if lc == 0 {
		goto a0
	}
	bp = e2
	bq = cI
a1:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(i == 14) != 0 {
		goto a2
	}
a3:
	li = m.G1
	if li == 0 {
		goto a4
	}
	e4 = bp
	e5 = bq
	e6 = bo
	cS = cJ
	e7 = cK
	e8 = cL
	e9 = cM
	fa = cN
	fb = cO
	fc = cP
	fd = cQ
	fe = cR
aD:
	lj = m.G1
	if lj != 0 {
		goto a5
	}
	cT = c + 32
a6:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(i == 15) != 0 {
		goto a7
	}
a8:
	lQ = m.G1
	if lQ == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + -64
	fn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	fp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(l)+32))
	fw = *(*int32)(unsafe.Add(a, uint32(l)+36))
	fx = *(*int32)(unsafe.Add(a, uint32(l)+40))
	fy = *(*int32)(unsafe.Add(a, uint32(l)+44))
	fz = *(*int32)(unsafe.Add(a, uint32(l)+48))
	fA = *(*int32)(unsafe.Add(a, uint32(l)+52))
	fB = *(*int32)(unsafe.Add(a, uint32(l)+56))
	fC = *(*int32)(unsafe.Add(a, uint32(l)+60))
	fD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = fo
	aw = fD
	ab = fp
	c0 = fq
	c1 = fr
	bs = fs
	ax = ft
	ay = fu
	az = fv
	aA = fw
	bt = fx
	aB = fy
	aC = fz
	aD = fA
	aE = fB
	aF = fC
	goto v
a:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = B
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = A
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - -64
	m.StepsLeft = b
	return 0
w:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	i = fK
	goto x
y:
	c2 = m.G0
	c3 = c2 - 128
	m.G0 = c3
	c = c3
	aG = c2
	goto z
A:
	bu = 0
	fN = m.G1
	if fN == 2 {
		goto ba
	}
	aI = bu
	X = av
	aJ = aw
	bv = bu
bb:
	fW = m.G1
	if fW == 2 {
		goto bc
	}
	bw = bu
bd:
	f3 = m.G1
	c5 = 0
	if base.B2i32(f3 == c5)|base.B2i32(bw == c5) != 0 {
		goto be
	}
	I = aI
bf:
	f6 = m.G1
	if f6 != 0 {
		goto bg
	}
	bx = base.B2i32(X <= 0)
bh:
	f7 = m.G1
	if f7 == 0 {
		goto bi
	}
bj:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(bw == 1) != 0 {
		goto bk
	}
bl:
	ga = m.G1
	if ga == 0 {
		goto bm
	}
c:
	gb = m.G1
	if gb == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gl = m.G1
	if gl == 1 {
		n = av
		o = aw
		p = aG
		q = bs
		r = ax
		s = ay
		t = az
		u = aA
		v = bt
		w = aB
		x = aC
		y = aD
		z = aE
		A = aF
		B = 0
		goto a
	}
	d = by
	goto B
ba:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 16
	fR = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(aH)))
	fT = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = fS
	X = fV
	aJ = fT
	bv = fU
	goto bb
i:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = da
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = c8
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = c9
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 16
	by = 0
	goto d
bc:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	bw = f2
	goto bd
be:
	m.StepsLeft = b - 1
	f4 = Fn3978(m, aI, X)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		c8 = aI
		c9 = bv
		da = 0
		goto i
	}
	I = f4
	goto bf
bg:
	bx = bv
	goto bh
bi:
	if bx != 0 {
		goto c
	}
	if aJ == 0 {
		goto c
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn3982(m, I, 0, X, aJ, I)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	f9 = m.G1
	if f9 == c6 {
		c8 = I
		c9 = bx
		da = c6
		goto i
	}
	goto bl
bm:
	c7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if c7&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(I+12))) = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c7&-4161537 | X<<15
	by = I
	goto d
bn:
	by = I
	goto d
C:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = db
	base.MemoryFill(m, c+32, db, int32(90))
	gn = *(*int32)(unsafe.Add(a, _consts[9]))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if bz&8192 != 0 {
		goto bo
	}
	gp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dc = gp
bp:
	aL = base.B2i32(dc == 0)
	bA = bz
	f = gn
	goto D
bo:
	dc = int32(uint32(bz)>>15) & 127
	goto bp
E:
	if aL != 0 {
		eZ = aL
		cb = bA
		cc = aG
		cd = ax
		ce = ay
		cf = az
		cg = aA
		ch = aB
		ci = aC
		cj = aD
		ck = aE
		cl = aF
		goto aH
	}
	aM = 0
	dd = aM
	de = aM
	df = aM
	dg = aM
	g = d + 12
	j = ab & 32
	k = d + 20
	goto F
H:
	if Y&8192 == 0 {
		goto bq
	}
	gu = base.B2i32(uint32(int32(uint32(Y)>>15)&127) <= uint32(e))
	if uint32(int32(uint32(Y)>>15)&127) <= uint32(e) {
		b0 = gu
		a9 = Y
		G = D
		H = F
		S = P
		T = Q
		U = R
		goto h
	}
	dj = g
br:
	dk = dj + h
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dl
	bB = dk
	aN = dl
	goto I
bq:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	gs = base.B2i32(di <= e)
	if di <= e {
		b0 = gs
		a9 = Y
		G = D
		H = F
		S = P
		T = Q
		U = R
		goto h
	}
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	dj = gt
	goto br
J:
	dm = 0
	gw = m.G1
	if gw == 2 {
		goto bs
	}
	aO = aN
	do = dm
bt:
	gD = m.G1
	if gD != 0 {
		goto bu
	}
	bC = 0
bv:
	gE = m.G1
	gF = m.G1
	if gF == 2 {
		goto bw
	}
	dp = dm
bx:
	if base.B2i32(gE == 0)|base.B2i32(dp == 0) != 0 {
		goto by
	}
	bD = aO
bz:
	gO = m.G1
	if gO == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dt = 1
	g0 = m.G1
	if g0 == dt {
		n = bB
		o = aN
		p = D
		q = d
		r = F
		s = P
		t = e
		u = h
		v = f
		w = g
		x = j
		y = k
		z = Q
		A = R
		B = dt
		goto a
	}
	ac = ds
	goto K
bB:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aO
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = bC
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 8
	ds = 0
	goto j
bs:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 8
	gA = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(dn)))
	gC = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	aO = gB
	do = gC
	goto bt
bu:
	bC = do
	goto bv
bw:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	dp = gL
	goto bx
by:
	m.StepsLeft = b - 1
	gM = Fn4575(m, aO)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		goto bB
	}
	bD = gM
	goto bz
bA:
	if bD < 0 {
		bE = bC
		goto k
	}
	dq = bD & 16777215
	gP = *(*int32)(unsafe.Add(a, _consts[55]))
	if gP <= dq {
		bE = 0
		goto k
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(dq<<4)+uint32(_consts[56])))
	bE = gQ
k:
	ds = bE
	goto j
L:
	aP = aN
	goto M
N:
	if aP != 0 {
		ad = ac
		bN = aP
		goto g
	}
	g3 = base.B2i32(ac == f)
	if ac == f {
		ad = ac
		bN = g3
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g4 = *(*int32)(unsafe.Add(a, uint32(du)))
	aQ = du
	ak = g4 & 3145728
	goto O
P:
	dv = g5
	goto Q
R:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(i == 2) != 0 {
		goto bC
	}
	dK = ak
bD:
	aW = dK
	goto S
bC:
	aR = 0
	g7 = m.G1
	if g7 == 2 {
		goto bE
	}
	J = aQ
	dw = aR
	dx = aR
	bF = aR
bF:
	hg = m.G1
	if hg == 2 {
		goto bG
	}
	bG = aR
bH:
	hn = m.G1
	if hn == 0 {
		goto bI
	}
	aT = dw
	bH = dx
bJ:
	hp = m.G1
	if aT != 0 {
		goto bK
	}
	dA = 1
bL:
	bI = 0
	hq = m.G1
	if base.B2i32(hq == bI)|base.B2i32(bG == bI) != 0 {
		goto bM
	}
	dB = bI
bN:
	if dB != 0 {
		goto bO
	}
	bJ = bH
bP:
	ht = m.G1
	if ht == 0 {
		goto bQ
	}
	aU = aT
	bK = bJ
	bL = bF
bR:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(bG == 1) != 0 {
		goto bS
	}
	bM = aU
bT:
	hB = m.G1
	if hB == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hM = m.G1
	if hM == 1 {
		n = aQ
		o = ak
		p = D
		q = d
		r = F
		s = P
		t = e
		u = h
		v = f
		w = g
		x = j
		y = k
		z = Q
		A = R
		B = 2
		goto a
	}
	dK = dJ
	goto bD
bE:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 16
	hb = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(aS)))
	hd = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	he = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	J = hc
	dw = hf
	dx = hd
	bF = he
	goto bF
m:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = dI
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = J
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = dH
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 16
	dJ = 0
	goto l
bG:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	bG = hm
	goto bH
bI:
	ho = *(*int32)(unsafe.Add(a, uint32(J)))
	dy = 127
	dz = int32(uint32(ho)>>22) & dy
	aT = base.B2i32(dz != dy)
	bH = dz
	goto bJ
bK:
	dA = hp
	goto bL
bM:
	dB = dA
	goto bN
bO:
	m.StepsLeft = b - 1
	hr = Fn4575(m, J)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		dF = aT
		dG = bH
		dH = bF
		dI = 0
		goto m
	}
	bJ = hr
	goto bP
bQ:
	dC = J + 16
	m.StepsLeft = b - 1
	hu = Fn4582(m, bJ)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(J+12)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if hw&32 != 0 {
		goto bV
	}
	dD = dC
bW:
	aU = dD
	bK = hu
	bL = hv
	goto bR
bV:
	hx = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = hx
	goto bW
bS:
	m.StepsLeft = b - 1
	hz = Fn9506(m, aU, bL, bK)
	a = m.M
	b = m.StepsLeft
	dE = 1
	hA = m.G1
	if hA == dE {
		dF = aU
		dG = bK
		dH = bL
		dI = dE
		goto m
	}
	bM = hz
	goto bT
bU:
	hC = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = hC&-3145729 | bM
	dJ = bM
	goto l
T:
	dL = base.B2i32(aW != 1048576)
	if aW != 1048576 {
		e0 = f
		cm = dL
		cn = D
		co = F
		cp = P
		cq = e
		cr = h
		cs = g
		ct = j
		cu = k
		cv = Q
		cw = R
		goto aN
	}
	dM = f
	dN = dL
	goto U
V:
	aX = bN
	goto W
X:
	bO = 0
	hQ = m.G1
	if hQ == 2 {
		goto bX
	}
	aY = aX
	dP = bO
bY:
	hX = m.G1
	if hX == 2 {
		goto bZ
	}
	dQ = bO
b0:
	h4 = m.G1
	if h4 == 0 {
		goto b1
	}
	Z = dP
	dS = bO
b2:
	h5 = m.G1
	if h5 == 0 {
		goto b3
	}
b4:
	h7 = m.G1
	dT = 0
	if base.B2i32(h7 == dT)|base.B2i32(dQ == dT) != 0 {
		goto b5
	}
	bP = Z
b6:
	ia = m.G1
	if ia == 0 {
		goto b7
	}
b8:
	dU = bP
b9:
	ib = m.G1
	if ib == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	im = m.G1
	if im == 1 {
		n = ad
		o = aX
		p = D
		q = d
		r = F
		s = P
		t = e
		u = h
		v = f
		w = g
		x = j
		y = k
		z = Q
		A = R
		B = 3
		goto a
	}
	dX = dW
	goto Y
bX:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 8
	hU = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(dO)))
	hW = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	aY = hV
	dP = hW
	goto bY
cb:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = aY
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = Z
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 8
	dW = 0
	goto n
bZ:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	dQ = h3
	goto b0
b1:
	dR = *(*int32)(unsafe.Add(a, uint32(aY)))
	Z = dR
	dS = base.B2i32(dR == 0)
	goto b2
b3:
	if dS != 0 {
		goto o
	}
	if Z&3 != 0 {
		goto o
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if h6&31 == 5 {
		dU = Z
		goto b9
	}
o:
	goto b4
b5:
	m.StepsLeft = b - 1
	h8 = Fn7636(m, Z, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		goto cb
	}
	bP = h8
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bP
	goto b8
ca:
	dW = dU
	goto n
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dY = bQ + 16
	dZ = 32
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if io&dZ != 0 {
		goto cc
	}
	bR = dY
cd:
	iq = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	al = bR
	K = iq + bR
	L = c + 28
	N = c + dZ
	goto aa
cc:
	ip = *(*int32)(unsafe.Add(a, uint32(dY)))
	bR = ip
	goto cd
ab:
	m.StepsLeft = b - 1
	is = Fn8745(m, al, K, ad, L, N, ab)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		n = ad
		o = al
		p = D
		q = d
		r = F
		s = K
		t = e
		u = h
		v = f
		w = g
		x = j
		y = k
		z = L
		A = N
		B = 4
		goto a
	}
	aZ = is
	goto ac
ad:
	iv = base.B2i32(aZ == 2)
	if aZ == 2 {
		e1 = iv
		cx = al
		cy = D
		cz = F
		cA = K
		cB = e
		cC = h
		cD = g
		cE = j
		cF = k
		cG = L
		cH = N
		goto aT
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d0 = 0
	d1 = base.B2i32(am == d0)
	if d1 == d0 {
		goto ce
	}
	d6 = d1
	d7 = D
cf:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = d6
	ae = iw
	ao = d7
	goto ae
ce:
	d2 = 0
	d3 = base.B2i32(D == d2)
	if d3 == d2 {
		goto cg
	}
	d5 = d3
ch:
	d6 = d5
	d7 = am
	goto cf
cg:
	d4 = base.B2i32(am != D)
	if am != D {
		e2 = d4
		cI = am
		bo = D
		cJ = F
		cK = K
		cL = e
		cM = h
		cN = g
		cO = j
		cP = k
		cQ = L
		cR = N
		goto aZ
	}
	d5 = d4
	goto ch
af:
	d8 = ix
	goto ag
ah:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(i == 5) != 0 {
		goto ci
	}
	bX = F
cj:
	jm = m.G1
	if jm == 0 {
		bY = an
		bZ = bX
		goto al
	}
	a8 = bX
	goto ai
ci:
	af = 0
	iz = m.G1
	if iz == 2 {
		goto ck
	}
	aa = ae
	d9 = af
	ea = af
	eb = af
	a0 = af
	bS = af
cl:
	iK = m.G1
	if iK == 2 {
		goto cm
	}
	ap = af
cn:
	iR = m.G1
	if iR == 0 {
		goto co
	}
	a1 = d9
	a2 = ea
	bU = eb
cp:
	iU = m.G1
	ed = 0
	if base.B2i32(iU == ed)|base.B2i32(ap == ed) != 0 {
		goto cq
	}
	O = a1
cr:
	iX = m.G1
	if iX == 0 {
		goto cs
	}
	bV = a2
ct:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(ap == 1) != 0 {
		goto cu
	}
	aq = a0
cv:
	i1 = m.G1
	i2 = m.G1
	if i2 != 0 {
		goto cw
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	eg = 127
	eh = int32(uint32(i3)>>22) & eg
	a3 = eh
	ei = base.B2i32(eh != eg)
cx:
	if ei != 0 {
		goto cy
	}
	ej = 1
cz:
	if ej != 0 {
		goto cA
	}
	bW = a3
cB:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(ap == 3) != 0 {
		goto cC
	}
cD:
	i9 = m.G1
	if i9 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jl = m.G1
	if jl == 1 {
		n = an
		o = ae
		p = ao
		q = d
		r = F
		s = K
		t = e
		u = h
		v = f
		w = g
		x = j
		y = k
		z = L
		A = N
		B = 5
		goto a
	}
	bX = el
	goto cj
ck:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 24
	iD = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(ag)))
	iF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aa = iE
	d9 = iJ
	ea = iF
	eb = iG
	a0 = iH
	bS = iI
	goto cl
b:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = a7
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aa
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = bS
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 24
	el = 0
	goto p
cm:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	ap = iQ
	goto cn
co:
	iS = m.G0
	bT = iS - 16
	m.G0 = bT
	m.StepsLeft = b - 1
	iT = Fn7593(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ec = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = ec
	a1 = iT
	a2 = ec
	bU = bT
	goto cp
cq:
	m.StepsLeft = b - 1
	iV = Fn5615(m, a2, a1, 8197, 24)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		a4 = a1
		a5 = a2
		a6 = a0
		a7 = 0
		goto b
	}
	O = iV
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(O+20))) = 0
	ee = O + 12
	*(*int64)(unsafe.Add(a, uint32(ee))) = 0
	bV = ee
	goto ct
cu:
	m.StepsLeft = b - 1
	iZ = Fn9492(m, O, aa)
	a = m.M
	b = m.StepsLeft
	ef = 1
	i0 = m.G1
	if i0 == ef {
		a4 = O
		a5 = bV
		a6 = a0
		a7 = ef
		goto b
	}
	aq = iZ
	goto cv
cw:
	a3 = bV
	ei = bS
	goto cx
cy:
	ej = i1
	goto cz
cA:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(ap == 2) != 0 {
		goto cF
	}
	ek = a3
cG:
	bW = ek
	goto cB
cF:
	m.StepsLeft = b - 1
	i5 = Fn4575(m, aa)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		a4 = O
		a5 = a3
		a6 = aq
		a7 = 2
		goto b
	}
	ek = i5
	goto cG
cC:
	m.StepsLeft = b - 1
	Fn4605(m, aq, bW)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		a4 = O
		a5 = bW
		a6 = aq
		a7 = 3
		goto b
	}
	goto cD
cE:
	ja = *(*int32)(unsafe.Add(a, uint32(aa)))
	jb = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ja&3145728 | jb&-3145729
	m.G0 = bU + 16
	el = aq
	goto p
aj:
	m.StepsLeft = b - 1
	jo = Fn9621(m, a8, ae)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		n = an
		o = ae
		p = ao
		q = d
		r = a8
		s = K
		t = e
		u = h
		v = f
		w = g
		x = j
		y = k
		z = L
		A = N
		B = 6
		goto a
	}
	em = jo
	goto ak
am:
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	dh = bY
	Y = jr
	D = ao
	F = bZ
	P = K
	e = e + 1
	h = h + 4
	Q = L
	R = N
	goto G
an:
	ar = b0
	goto ao
ap:
	en = js
	goto aq
ar:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(i == 7) != 0 {
		goto cH
	}
	ey = ar
cI:
	ez = ey
	goto as
cH:
	jv = m.G1
	if jv == 2 {
		goto cJ
	}
	as = H
	at = G
cK:
	jC = m.G1
	if jC == 2 {
		goto cL
	}
	b1 = 0
cM:
	jJ = m.G1
	if at != 0 {
		goto cN
	}
	ep = 1
cO:
	if ep != 0 {
		goto cP
	}
	ba = as
cQ:
	jO = m.G1
	if jO == 0 {
		goto cR
	}
	b3 = at
cS:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(b1 == 1) != 0 {
		goto cT
	}
	et = ba
cU:
	jT = m.G1
	if jT == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j3 = m.G1
	if j3 == 1 {
		n = ar
		o = a9
		p = G
		q = d
		r = H
		s = S
		t = e
		u = h
		v = f
		w = g
		x = j
		y = k
		z = T
		A = U
		B = 7
		goto a
	}
	ey = b4
	goto cI
cJ:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 8
	jz = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(eo)))
	jB = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	as = jA
	at = jB
	goto cK
q:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = ew
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = eu
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = ev
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 8
	b4 = 0
	goto e
cL:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	b1 = jI
	goto cM
cN:
	ep = jJ
	goto cO
cP:
	jK = m.G1
	eq = 0
	if base.B2i32(jK == eq)|base.B2i32(b1 == eq) != 0 {
		goto cW
	}
	b2 = as
cX:
	jN = m.G1
	if jN == 0 {
		goto cY
	}
	ba = b2
	goto cQ
cW:
	er = 0
	m.StepsLeft = b - 1
	jL = Fn4607(m, as, er)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		eu = as
		ev = at
		ew = er
		goto q
	}
	b2 = jL
	goto cX
cY:
	b4 = b2
	goto e
cR:
	jP = *(*int32)(unsafe.Add(a, uint32(at+68)))
	b3 = jP & 16777215
	goto cS
cT:
	m.StepsLeft = b - 1
	jR = Fn4607(m, ba, b3)
	a = m.M
	b = m.StepsLeft
	es = 1
	jS = m.G1
	if jS == es {
		eu = ba
		ev = b3
		ew = es
		goto q
	}
	et = jR
	goto cU
cV:
	b4 = et
	goto e
at:
	j5 = *(*int32)(unsafe.Add(a, _consts[57]))
	eA = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eA
	bb = eA
	bc = j5
	goto au
av:
	b5 = 0
	j7 = m.G1
	if j7 == 2 {
		goto cZ
	}
	b6 = bb
	bd = bc
	be = 6
	bf = 424
	eB = b5
	eC = b5
c0:
	ki = m.G1
	if ki == 2 {
		goto c1
	}
	b7 = b5
c2:
	kp = m.G1
	if kp == 0 {
		goto c3
	}
	bg = b6
	bh = eB
	b9 = eC
c4:
	ku = m.G1
	eE = 0
	if base.B2i32(ku == eE)|base.B2i32(b7 == eE) != 0 {
		goto c5
	}
	V = bg
c6:
	kx = m.G1
	ky = m.G1
	if ky != 0 {
		goto c7
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if V&3 != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(V)))
	if bi&31 != 26 {
		goto f
	}
	if bi&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bi & -131078
	eI = bi
	eJ = eG
c8:
	kA = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	eK = eI
	eL = eJ
	eM = base.B2i32(kA&64 == 0)
c9:
	if eM != 0 {
		goto da
	}
	eN = 1
db:
	if eN != 0 {
		goto dc
	}
dd:
	kD = m.G1
	if kD == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kN = m.G1
	if kN == 1 {
		n = bb
		o = bc
		p = G
		q = d
		r = H
		s = S
		t = e
		u = h
		v = f
		w = g
		x = j
		y = k
		z = T
		A = U
		B = 8
		goto a
	}
	W = eT
	goto aw
cZ:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 24
	kb = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(ai)))
	kd = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	kg = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	b6 = kc
	bd = kh
	be = kd
	bf = ke
	eB = kf
	eC = kg
	goto c0
s:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = eS
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = eP
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = b9
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 24
	eT = 0
	goto r
c1:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	b7 = ko
	goto c2
c3:
	kq = m.G0
	b8 = kq - 16
	m.G0 = b8
	eD = 12
	kr = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr+eD)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks+328)))
	bg = kt
	bh = b8
	b9 = b8 + eD
	goto c4
c5:
	eF = 1
	m.StepsLeft = b - 1
	kv = Fn5613(m, bg, bd, be, eF, bf, b9)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == eF {
		eP = bg
		eQ = be
		eR = bf
		eS = 0
		goto s
	}
	V = kv
	goto c6
c7:
	eK = be
	eL = bf
	eM = bd
	goto c9
f:
	bj = int32(uint32(eG-12) >> 2)
	ca = 127
	kz = base.B2i32(uint32(bj) < uint32(ca))
	if uint32(bj) < uint32(ca) {
		goto df
	}
	eH = ca
dg:
	*(*int32)(unsafe.Add(a, uint32(V+8))) = eH<<19 | 1610612736
	eI = kz
	eJ = bj
	goto c8
df:
	eH = bj
	goto dg
da:
	eN = kx
	goto db
dc:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(b7 == 1) != 0 {
		goto dh
	}
di:
	goto dd
dh:
	m.StepsLeft = b - 1
	Fn5614(m, V)
	a = m.M
	b = m.StepsLeft
	eO = 1
	kC = m.G1
	if kC == eO {
		eP = V
		eQ = eK
		eR = eL
		eS = eO
		goto s
	}
	goto di
de:
	m.G0 = bh + 16
	eT = V
	goto r
ax:
	eU = 0
	base.MemoryFill(m, W+12, eU, int32(408))
	eV = c + 32
	base.MemoryFill(m, eV, eU, int32(90))
	bk = eV
	goto ay
az:
	eW = 0
	m.StepsLeft = b - 1
	kQ = Fn8772(m, W, H, ab, bk, eW, eW)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		n = bk
		o = W
		p = G
		q = d
		r = H
		s = S
		t = e
		u = h
		v = f
		w = g
		x = j
		y = k
		z = T
		A = U
		B = 9
		goto a
	}
	au = kQ
	goto aA
aB:
	eX = kS
	goto aC
aE:
	m.StepsLeft = b - 1
	kU = Fn4048(m, d)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		n = au
		o = W
		p = G
		q = d
		r = H
		s = S
		t = e
		u = h
		v = f
		w = g
		x = j
		y = k
		z = T
		A = U
		B = 10
		goto a
	}
	eY = kU
	goto aF
aG:
	m.G0 = c + 128
	m.StepsLeft = b
	return W
aI:
	kY = *(*int32)(unsafe.Add(a, _consts[24]))
	bl = kY
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5050(m, bl, 25235007, 0)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		n = bl
		o = cb
		p = cc
		q = d
		r = cd
		s = ce
		t = cf
		u = cg
		v = f
		w = ch
		x = ci
		y = cj
		z = ck
		A = cl
		B = 11
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	k3 = *(*int32)(unsafe.Add(a, _consts[59]))
	bm = k3
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5050(m, bm, 25177048, 0)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		n = bm
		o = cm
		p = cn
		q = d
		r = co
		s = cp
		t = cq
		u = cr
		v = f
		w = cs
		x = ct
		y = cu
		z = cv
		A = cw
		B = 12
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 32
	k8 = *(*int32)(unsafe.Add(a, _consts[24]))
	bn = k8
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5050(m, bn, 25208608, c)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		n = bn
		o = cx
		p = cy
		q = d
		r = cz
		s = cA
		t = cB
		u = cC
		v = f
		w = cD
		x = cE
		y = cF
		z = cG
		A = cH
		B = 13
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	e3 = 4
	ld = *(*int32)(unsafe.Add(a, uint32(cI+e3)))
	le = *(*int32)(unsafe.Add(a, uint32(bo+e3)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = le
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ld
	lf = *(*int32)(unsafe.Add(a, _consts[59]))
	bp = lf
	bq = c + 16
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5050(m, bp, 25203704, bq)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		n = bp
		o = bq
		p = bo
		q = d
		r = cJ
		s = cK
		t = cL
		u = cM
		v = f
		w = cN
		x = cO
		y = cP
		z = cQ
		A = cR
		B = 14
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	cT = e4
	goto a6
a7:
	ll = m.G1
	if ll == 2 {
		goto dj
	}
	br = cS
	cV = ab
	cW = cT
dk:
	lt = m.G1
	if lt == 2 {
		goto dl
	}
	cX = 0
dm:
	lA = m.G1
	ff = 0
	if base.B2i32(lA == ff)|base.B2i32(cX == ff) != 0 {
		goto dn
	}
	cY = br
do:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(cX == 1) != 0 {
		goto dp
	}
dq:
	lF = m.G1
	if lF == 0 {
		goto dr
	}
ds:
	lP = m.G1
	if lP == 1 {
		n = cT
		o = e5
		p = e6
		q = d
		r = cS
		s = e7
		t = e8
		u = e9
		v = f
		w = fa
		x = fb
		y = fc
		z = fd
		A = fe
		B = 15
		goto a
	}
	goto a8
dj:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 12
	lp = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(cU)))
	lr = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	br = lq
	cV = lr
	cW = ls
	goto dk
t:
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = fi
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 4
	lL = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fh
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = cW
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 12
	goto ds
dl:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	cX = lz
	goto dm
dn:
	m.StepsLeft = b - 1
	lB = Fn8770(m, br, cV, cW)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		fh = br
		fi = 0
		goto t
	}
	cY = lB
	goto do
dp:
	m.StepsLeft = b - 1
	Fn5224(m, cY)
	a = m.M
	b = m.StepsLeft
	fg = 1
	lE = m.G1
	if lE == fg {
		fh = cY
		fi = fg
		goto t
	}
	goto dq
dr:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9493(m, h)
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
	ea = Fn4575(m, h)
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
	ed = Fn4582(m, a6)
	a = m.M
	c = m.StepsLeft
	b1 = ed + 12
	ee = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = b1
	b3 = ee
	goto aW
aY:
	m.StepsLeft = c - 1
	Fn9477(m, h, as, 0, a8)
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
	Fn9531(m, b)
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
	eB = Fn4575(m, b)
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
	eE = *(*int32)(unsafe.Add(a, _consts[55]))
	if eE <= cd {
		be = 0
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[56])))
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
	fd = *(*int32)(unsafe.Add(a, _consts[24]))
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
	ff = Fn5599(m)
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
	Fn5600(m, bt, 25281029, q)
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
	fk = Fn5789(m, aM)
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
	Fn5601(m)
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
	fM = Fn4575(m, b)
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
	fP = *(*int32)(unsafe.Add(a, _consts[55]))
	if fP <= cT {
		bD = 0
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cT<<4)+uint32(_consts[56])))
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
	fU = Fn5809(m, ah, aT, aU)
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
	f3 = *(*int32)(unsafe.Add(a, _consts[24]))
	bO = f3
	goto ax
ay:
	m.StepsLeft = c - 1
	Fn5050(m, bO, 25252323, 0)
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
func Fn9575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cP = *(*int32)(unsafe.Add(a, _consts[60]))
	if cP == g {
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
	dw = Fn8921(m, Z, aw, ax)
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
	dW = Fn4618(m, B, c, g)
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
	d4 = Fn4618(m, ae, c, g)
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
func Fn9654(m *base.Module, l0 int32) int32 {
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
	dW = 25330757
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
	eU = Fn4575(m, Q)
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
	eX = *(*int32)(unsafe.Add(a, _consts[55]))
	if eX <= cA {
		bA = 0
		goto o
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cA<<4)+uint32(_consts[56])))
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
	fl = Fn5769(m, bD)
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, _consts[3]))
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
	cL = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cL
	aM = cL
	goto bj
bk:
	m.StepsLeft = b - 1
	fp = Fn5615(m, aM, aL, 5, aq)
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
	cP = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cP
	aN = cP
	goto bp
bq:
	m.StepsLeft = b - 1
	fu = Fn5615(m, aN, aL, 8197, 24)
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
	fy = Fn5817(m, aO, aa, aO, aO)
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
	fU = Fn4619(m, r, d, f)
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
	f0 = Fn9530(m, c, P, aT, 0)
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
	bO = 25305749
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
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 4438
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
	gu = Fn9374(m, bQ, bO, aY)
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
	gR = Fn9530(m, c, a4, ag, 0)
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
	a6 = 25340674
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
	g = 25280925
	J = i
	goto b
b6:
	o = h
	g = 25300896
	J = i
	goto b
b7:
	o = h
	g = 25299916
	J = i
	goto b
ca:
	o = h
	g = 25172668
	J = i
	goto b
cb:
	o = h
	g = 25253660
	J = i
	goto b
b8:
	o = h
	g = 25188522
	J = i
	goto b
cc:
	o = h
	g = 25221019
	J = i
	goto b
b9:
	o = h
	g = 25236776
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
	g4 = Fn9530(m, c, h, a8, 0)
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
	dy = 25165924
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
		a9 = 25165931
		goto l
	}
ci:
	a9 = 25305735
	goto l
ch:
	if uint32(j) < 32 {
		goto ci
	}
	a9 = 25299482
	goto l
cf:
	dy = 25305749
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
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 4438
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
	hv = Fn9374(m, b5, b3, bd)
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
	hS = Fn9532(m, c, bj, aA)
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
	hZ = Fn9530(m, c, o, bk, 0)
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
	h8 = Fn9530(m, c, g, bo, 0)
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
	ie = Fn9530(m, c, N, br, 0)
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
	Fn9531(m, R)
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
	iC = Fn4599(m, bs)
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
	Fn4606(m, R, bs)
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
	Fn5194(m, R)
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
func Fn9934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, hc, hd, he, hf, hg, C, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var hq, hr, hs, c, H, R, ci, cj, d2, Z, aa, I, d3, t, u, ht int32
	var hu, hv, hw, hx, hy, hz, f, hA, hB, d4, d5, aB, a2, hC, d6, ck int32
	var hD, d7, d8, a3, aw, hE, d9, a4, hF, hG, hH, hI, hJ, a5, hK, hL int32
	var hM, hN, a6, ea, eb, ec, hO, hP, hQ, hR, hS, hT, hU, cl, hV, hW int32
	var cm, a7, a8, cn, hX, ed, hY, hZ, a9, h0, h1, ee, ef, h2, h3, eg int32
	var h4, eh, ei, h5, ej, ek, h6, h7, h8, h9, ia, ib, ba, ic, id, ie int32
	var el, ig, N, ih, em, en, ii, ij, eo, ab, ep, ik, eq, er, co, il int32
	var cp, im, in, cq, io, cr, ip, iq, ir, is, it, cs, iu, iv, iw, ct int32
	var S, es, ix, iy, iz, iA, iB, iC, iD, cu, iE, iF, cv, et, bb, iG int32
	var iH, iI, eu, iJ, iK, cw, iL, bc, iM, iN, ev, iO, ew, iP, ex, ey int32
	var iQ, iR, iS, iT, iU, iV, cx, iW, iX, iY, ez, iZ, aC, i0, eA, bd int32
	var i1, i2, i3, cy, i4, d, cz, be, i5, eB, aD, bf, i6, eC, cA, i7 int32
	var eD, eE, bg, i8, eF, i9, ja, jb, jc, jd, je, jf, O, jg, jh, ji int32
	var jj, jk, jl, jm, cB, jn, eG, jo, eH, jp, bh, jq, bi, jr, js, eI int32
	var eJ, eK, bj, jt, eL, ju, jv, bk, cC, jw, eM, jx, jy, aE, jz, jA int32
	var cD, jB, eN, jC, jD, eO, eP, jE, jF, jG, jH, jI, eQ, jJ, jK, jL int32
	var jM, jN, eR, jO, e, jP, bl, bm, jQ, aF, eS, jR, bn, eT, jS, cE int32
	var aG, w, aH, bo, J, jT, eU, jU, eV, jV, jW, eW, jX, eX, jY, eY int32
	var jZ, eZ, j0, D, v, cF, j1, j2, j3, K, j4, bp, j5, e0, e1, aI int32
	var j6, cG, j7, j8, e2, bq, j9, cH, e3, ka, kb, cI, e4, kc, kd, cJ int32
	var e5, ke, kf, e6, br, kg, cK, cL, cM, kh, cN, ki, kj, kk, kl, km int32
	var cO, kn, ko, kp, bs, bt, aJ, kq, kr, ks, kt, ku, kv, kw, ac, kx int32
	var e7, cP, ky, kz, bu, kA, kB, e8, kC, x, kD, kE, aK, kF, e9, kG int32
	var kH, kI, fa, ax, kJ, kK, cQ, kL, fb, fc, bv, kM, kN, kO, bw, kP int32
	var aL, cR, kQ, kR, kS, aM, kT, kU, cS, kV, kW, kX, cT, kY, fd, fe int32
	var ff, kZ, k0, k1, fg, bx, k2, ag, ah, ai, aj, k3, k4, k5, k6, k7 int32
	var k8, cU, k9, la, lb, fh, lc, fi, by, bz, ld, cV, le, lf, lg, lh int32
	var li, cW, lj, lk, ll, cX, T, fj, lm, ln, lo, lp, lq, lr, ls, cY int32
	var lt, lu, cZ, fk, bA, lv, lw, lx, fl, ly, lz, c0, lA, bB, lB, lC int32
	var fm, lD, fn, lE, fo, fp, lF, lG, lH, lI, lJ, lK, c1, lL, lM, lN int32
	var fq, lO, c2, lP, fr, lQ, lR, fs, lS, ft, lT, fu, lU, fv, lV, bC int32
	var aN, B, lW, c3, lX, lY, lZ, l3, l4, c4, l5, l6, l7, bD, bE, aO int32
	var l8, l9, ma, mb, mc, md, me, ad, mf, fw, c5, mg, mh, bF, mi, mj int32
	var fx, mk, y, ml, mm, aP, mn, fy, mo, mp, mq, fz, ay, mr, ms, c6 int32
	var mt, fA, fB, bG, mu, mv, mw, bH, mx, aQ, c7, my, mz, mA, aR, mB int32
	var mC, c8, mD, mE, mF, c9, mG, fC, fD, fE, mH, mI, mJ, fF, bI, mK int32
	var ak, al, am, an, mL, mM, mN, mO, mP, mQ, da, mR, mS, mT, fG, mU int32
	var bJ, mV, db, mW, mX, mY, mZ, m0, dc, m1, m2, m3, dd, U, fH, m4 int32
	var m5, m6, m7, m8, m9, na, de, nb, nc, df, fI, bK, nd, ne, nf, fJ int32
	var ng, nh, dg, ni, bL, nj, nk, fK, nl, fL, nm, fM, fN, nn, no, np int32
	var nq, nr, ns, dh, nt, nu, nv, fO, nw, fP, nx, fQ, fR, fS, fT, P int32
	var di, E, Q, dj, bM, ny, nz, nA, fU, nB, nC, fV, nD, fW, nE, F int32
	var dk, nF, nG, nH, V, nI, W, nJ, fX, fY, aS, nK, dl, nL, nM, fZ int32
	var bN, nN, dm, f0, nO, nP, dn, f1, nQ, nR, do, f2, nS, nT, f3, bO int32
	var nU, dp, dq, dr, nV, ds, nW, nX, nY, nZ, n0, dt, n1, n2, n3, bP int32
	var bQ, aT, n4, n5, n6, n7, n8, n9, oa, ae, ob, f4, du, oc, od, bR int32
	var oe, of, f5, og, z, oh, oi, aU, oj, f6, ok, ol, om, f7, az, on int32
	var oo, dv, op, f8, f9, bS, oq, or, os, bT, ot, aV, dw, ou, ov, ow int32
	var aW, ox, oy, dx, oz, oA, oB, dy, oC, ga, gb, gc, oD, oE, oF, gd int32
	var bU, oG, ao, ap, aq, ar, oH, oI, oJ, oK, oL, oM, dz, oN, oO, oP int32
	var ge, oQ, gf, bV, bW, oR, dA, oS, oT, oU, oV, oW, dB, oX, oY, oZ int32
	var dC, X, gg, o0, o1, o2, o3, o4, o5, o6, dD, o7, o8, dE, gh, bX int32
	var o9, pa, pb, gi, pc, pd, dF, pe, bY, pf, pg, gj, ph, gk, pi, gl int32
	var gm, pj, pk, pl, pm, pn, po, dG, pp, pq, pr, gn, ps, dH, pt, gp int32
	var pu, pv, gq, pw, px, gr, py, gs, pz, bZ, aX, pA, dI, pB, pC, pD int32
	var pE, pF, dJ, pG, pH, pI, b0, b1, aY, pJ, pK, pL, pM, pN, pO, pP int32
	var af, pQ, gt, dK, pR, pS, b2, pT, pU, gu, pV, A, pW, pX, aZ, pY int32
	var gv, pZ, p0, p1, gw, aA, p2, p3, dL, p4, gx, gy, b3, p5, p6, p7 int32
	var b4, p8, a0, dM, p9, qa, qb, a1, qc, qd, dN, qe, qf, qg, dO, qh int32
	var gz, gA, gB, qi, qj, qk, gC, b5, ql, as, at, au, av, qm, qn, qo int32
	var qp, qq, qr, dP, qs, qt, qu, gD, qv, b6, qw, dQ, qx, qy, qz, qA int32
	var qB, dR, qC, qD, qE, dS, Y, gE, qF, qG, qH, qI, qJ, qK, qL, dT int32
	var qM, qN, dU, gF, b7, qO, qP, qQ, gG, qR, qS, dV, qT, b8, qU, qV int32
	var gH, qW, gI, qX, gJ, gK, qY, qZ, q0, q1, q2, q3, dW, q4, q5, q6 int32
	var gL, q7, dX, q8, gM, dY, gN, gO, b9, ca, cb, cc, cd, ce, cf, cg int32
	var q9, gP, ra, rb, gQ, gR, dZ, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var rc, ch, g1, d0, g2, g3, g4, g5, g6, g7, g8, g9, rd, re, ha, rf int32
	var hb, d1, rg, rh, ri, g, h, i, j, k, l, n, o, p, q, r int32
	var s, rj, rk, rl, rm, rn, ro, G, rp, rq, rr int32
	L = 0
	hc = m.G1
	if hc == 2 {
		goto W
	}
	c = l0
	H = l1
	R = l2
	ci = L
	cj = L
	d2 = L
	Z = L
	aa = L
	I = L
	d3 = L
	t = L
	u = L
X:
	ht = m.G1
	if ht == 2 {
		goto Y
	}
	f = L
Z:
	hA = m.G1
	if hA == 0 {
		goto aa
	}
	a3 = d2
	aw = d3
ab:
	hE = m.G1
	d9 = 0
	if base.B2i32(hE == d9)|base.B2i32(f == d9) != 0 {
		goto ac
	}
	N = cj
ad:
	ih = m.G1
	if ih == 0 {
		goto ae
	}
	ab = ci
	ep = a3
af:
	ik = m.G1
	if ik|R == 0 {
		goto ag
	}
	co = ep
ah:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(f == 1) != 0 {
		goto ai
	}
	cq = co
aj:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(f == 2) != 0 {
		goto ak
	}
	aC = cq
al:
	i0 = m.G1
	if i0 == 0 {
		goto am
	}
	bd = R
an:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(f == 3) != 0 {
		goto ao
	}
	cy = H
ap:
	i4 = m.G1
	if i4 == 0 {
		gR = c
		dZ = cy
		gS = bd
		gT = ab
		gU = N
		gV = aC
		gW = Z
		gX = aa
		gY = I
		gZ = t
		g0 = u
		goto aq
	}
	d = cy
	cz = bd
	be = aC
p:
	i5 = m.G1
	if i5 == 0 {
		goto ar
	}
	bg = cz
as:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(f == 4) != 0 {
		goto at
	}
	e = Z
au:
	jP = m.G1
	if jP == 0 {
		goto av
	}
	aG = bg
	w = ab
	aH = N
	bo = be
	J = aa
aw:
	jT = m.G1
	if aG != 0 {
		goto ax
	}
	eU = 1
ay:
	if eU == 0 {
		b9 = aG
		ca = w
		cb = aH
		cc = bo
		cd = J
		ce = I
		cf = t
		cg = u
		goto q
	}
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
	eW = aG
aA:
	jX = m.G1
	if jX == 0 {
		goto aB
	}
	D = eW
	v = bo
	cF = I
aC:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(f == 6) != 0 {
		goto aD
	}
	K = aH
aE:
	j4 = m.G1
	if j4 == 0 {
		goto aF
	}
	bp = cF
aG:
	j5 = m.G1
	if j5 == 0 {
		goto aH
	}
	cM = bp
aI:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(f == 7) != 0 {
		goto aJ
	}
	fi = D
aK:
	by = cM
	bz = fi
aL:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(f == 8) != 0 {
		goto aM
	}
	c2 = bz
aN:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(f == 9) != 0 {
		goto aO
	}
	fs = c2
aP:
	lS = m.G1
	if lS == 0 {
		goto aQ
	}
	bC = fs
	aN = K
	B = by
aR:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(f == 10) != 0 {
		goto aS
	}
	bJ = bC
aT:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(f == 11) != 0 {
		goto aU
	}
	fP = bJ
aV:
	nx = m.G1
	if nx == 0 {
		goto aW
	}
	fR = fP
	fS = w
	fT = aN
	P = u
aX:
	di = fR
	E = fS
	Q = fT
	dj = J
	bM = t
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(f == 12) != 0 {
		goto aZ
	}
	fU = di
a0:
	nB = m.G1
	if nB == 0 {
		goto a1
	}
	F = fU
	dk = dj
a2:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(f == 13) != 0 {
		goto a3
	}
	V = dk
a4:
	nI = m.G1
	if nI == 0 {
		goto a5
	}
	W = bM
a6:
	nJ = m.G1
	if nJ == 0 {
		goto a7
	}
	dr = V
a8:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(f == 14) != 0 {
		goto a9
	}
	gf = F
ba:
	bV = dr
	bW = gf
bb:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(f == 15) != 0 {
		goto bc
	}
	dH = bW
bd:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(f == 16) != 0 {
		goto be
	}
	gq = dH
bf:
	pw = m.G1
	if pw == 0 {
		goto bg
	}
	bZ = gq
	aX = bV
bh:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(f == 17) != 0 {
		goto bi
	}
	b6 = bZ
bj:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(f == 18) != 0 {
		goto bk
	}
	dX = b6
bl:
	q8 = m.G1
	if q8 == 0 {
		goto bm
	}
	gN = E
	gO = Q
bn:
	b9 = dX
	ca = gN
	cb = gO
	cc = v
	cd = aX
	ce = B
	cf = W
	cg = P
q:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(f == 19) != 0 {
		goto bo
	}
	gQ = c
bp:
	gR = gQ
	dZ = d
	gS = b9
	gT = ca
	gU = cb
	gV = cc
	gW = e
	gX = cd
	gY = ce
	gZ = cf
	g0 = cg
aq:
	rc = m.G1
	if rc == 0 {
		goto bq
	}
	ch = gR
	g1 = dZ
	d0 = gS
	g2 = gT
	g3 = gU
	g4 = gV
	g5 = gW
	g6 = gX
	g7 = gY
	g8 = gZ
	g9 = g0
br:
	rd = m.G1
	if rd == 0 {
		goto bs
	}
	d1 = g1
bt:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(f == 20) != 0 {
		goto bu
	}
bv:
	ri = m.G1
	if ri == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 48
	hg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(C)))
	hi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(C)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(C)+20))
	hm = *(*int32)(unsafe.Add(a, uint32(C)+24))
	hn = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ho = *(*int32)(unsafe.Add(a, uint32(C)+32))
	hp = *(*int32)(unsafe.Add(a, uint32(C)+36))
	hq = *(*int32)(unsafe.Add(a, uint32(C)+40))
	hr = *(*int32)(unsafe.Add(a, uint32(C)+44))
	hs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = hh
	H = hs
	R = hi
	ci = hj
	cj = hk
	d2 = hl
	Z = hm
	aa = hn
	I = ho
	d3 = hp
	t = hq
	u = hr
	goto X
a:
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = s
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn + 4
	ro = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = r
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 48
	m.StepsLeft = b
	return 0
Y:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	f = hz
	goto Z
aa:
	hB = m.G0
	d4 = hB - 16
	m.G0 = d4
	if c == 0 {
		goto r
	}
	if c&3 != 0 {
		goto r
	}
	aB = c + 4
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if a2 == 0 {
		goto bx
	}
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if hC&8220 != 0 {
		goto by
	}
	d7 = a2
bz:
	d8 = d7
bA:
	a3 = d8
	aw = d4
	goto ab
r:
	switch c {
	case 0:
		aB = 28506500
		goto f
	default:
	case 2:
		goto bB
	case 6:
		goto bC
	}
	if c&1 != 0 {
		goto bD
	}
	d5 = 28507996
bE:
	aB = d5
	goto f
bC:
	aB = 28506496
	goto f
bB:
	aB = 28506492
	goto f
bD:
	d5 = 28506428
	goto bE
bx:
	d8 = 0
	goto bA
by:
	d6 = a2
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d6+20)))
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if hD&8220 != 0 {
		d6 = ck
		goto bF
	}
	d7 = ck
	goto bz
ac:
	a4 = 0
	hF = m.G1
	if hF == 2 {
		goto bG
	}
	a6 = a3
	ea = a4
	eb = a4
	ec = a4
bH:
	hO = m.G1
	if hO == 2 {
		goto bI
	}
	cl = a4
bJ:
	hV = m.G1
	if hV == 0 {
		goto bK
	}
	a7 = ea
	a8 = eb
	cn = ec
bL:
	hX = m.G1
	ed = 0
	if base.B2i32(hX == ed)|base.B2i32(cl == ed) != 0 {
		goto bM
	}
	a9 = a6
bN:
	h0 = m.G1
	h1 = m.G1
	if h1 != 0 {
		goto bO
	}
	ee = base.B2i32(a9 == 2)
bP:
	if ee != 0 {
		goto bQ
	}
	ef = 1
bR:
	if ef != 0 {
		goto bS
	}
	ei = a7
bT:
	h5 = m.G1
	if h5 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ig = m.G1
	if ig == 1 {
		g = c
		h = H
		i = R
		j = ci
		k = cj
		l = a3
		n = Z
		o = aa
		p = I
		q = t
		r = u
		s = 0
		goto a
	}
	N = el
	goto ad
bG:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 16
	hJ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(a5)))
	hL = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = hK
	ea = hM
	eb = hN
	ec = hL
	goto bH
t:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = ek
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ej
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = a7
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 16
	el = 0
	goto s
bI:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	cl = hU
	goto bJ
bK:
	hW = m.G0
	cm = hW - 16
	m.G0 = cm
	a7 = 2
	a8 = cm + 15
	cn = cm
	goto bL
bM:
	m.StepsLeft = b - 1
	hY = Fn10573(m, a6, a8, 4931)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		ej = a6
		ek = 0
		goto t
	}
	a9 = hY
	goto bN
bO:
	ee = a8
	goto bP
bQ:
	ef = h0
	goto bR
bS:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(cl == 1) != 0 {
		goto bV
	}
	eh = a7
bW:
	ei = eh
	goto bT
bV:
	m.StepsLeft = b - 1
	h3 = Fn9527(m, a9)
	a = m.M
	b = m.StepsLeft
	eg = 1
	h4 = m.G1
	if h4 == eg {
		ej = a9
		ek = eg
		goto t
	}
	eh = h3
	goto bW
bU:
	m.G0 = cn + 16
	el = ei
	goto s
ae:
	em = N + 16
	en = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	ii = base.B2i32(en&32 == 0)
	if en&32 == 0 {
		goto bX
	}
	ij = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = ij
bY:
	ab = eo
	ep = ii
	goto af
bX:
	eo = em
	goto bY
ag:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	er = base.B2i32(eq == 35)
	if eq == 35 {
		d = H
		cz = R
		be = er
		goto p
	}
	co = er
	goto ah
ai:
	cp = 1
	m.StepsLeft = b - 1
	im = Fn9532(m, H, 25384532, cp)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == cp {
		g = c
		h = H
		i = R
		j = ab
		k = N
		l = co
		n = Z
		o = aa
		p = I
		q = t
		r = u
		s = cp
		goto a
	}
	cq = im
	goto aj
ak:
	cr = 0
	ip = m.G1
	if ip == 2 {
		goto bZ
	}
	ct = H
	S = N
	es = cr
b0:
	ix = m.G1
	if ix == 2 {
		goto b1
	}
	cu = cr
b2:
	iE = m.G1
	if iE == 0 {
		goto b3
	}
	et = cr
	bb = es
b4:
	iG = m.G1
	if iG == 0 {
		goto b5
	}
b6:
	iI = m.G1
	eu = 0
	if base.B2i32(iI == eu)|base.B2i32(cu == eu) != 0 {
		goto b7
	}
	cw = S
b8:
	iL = m.G1
	if iL == 0 {
		goto b9
	}
ca:
	bc = cw
cb:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(cu == 1) != 0 {
		goto cc
	}
	ew = bc
cd:
	iP = m.G1
	if iP == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iZ = m.G1
	if iZ == 1 {
		g = c
		h = H
		i = R
		j = ab
		k = N
		l = cq
		n = Z
		o = aa
		p = I
		q = t
		r = u
		s = 2
		goto a
	}
	aC = ez
	goto al
bZ:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 12
	it = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(cs)))
	iv = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ct = iu
	S = iv
	es = iw
	goto b0
v:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = ey
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ct
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = bb
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 12
	ez = 0
	goto u
b1:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	cu = iD
	goto b2
b3:
	iF = m.G0
	cv = iF - 16
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = S
	et = base.B2i32(S == 0)
	bb = cv
	goto b4
b5:
	if et != 0 {
		goto w
	}
	if S&3 != 0 {
		goto w
	}
	iH = *(*int32)(unsafe.Add(a, uint32(S)))
	if iH&31 == 5 {
		bc = S
		goto cb
	}
w:
	goto b6
b7:
	m.StepsLeft = b - 1
	iJ = Fn7636(m, S, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		ex = S
		ey = 0
		goto v
	}
	cw = iJ
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cw
	goto ca
cc:
	m.StepsLeft = b - 1
	iN = Fn9621(m, ct, bc)
	a = m.M
	b = m.StepsLeft
	ev = 1
	iO = m.G1
	if iO == ev {
		ex = bc
		ey = ev
		goto v
	}
	ew = iN
	goto cd
ce:
	m.G0 = bb + 16
	ez = ew
	goto u
am:
	eA = base.B2i32(R == 0)
	if R == 0 {
		d = H
		cz = eA
		be = aC
		goto p
	}
	bd = eA
	goto an
ao:
	m.StepsLeft = b - 1
	i2 = Fn9532(m, H, 25331827, 5)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		g = c
		h = H
		i = bd
		j = ab
		k = N
		l = aC
		n = Z
		o = aa
		p = I
		q = t
		r = u
		s = 3
		goto a
	}
	cy = i2
	goto ap
ar:
	if c == 0 {
		goto x
	}
	if c&3 != 0 {
		goto x
	}
	aD = c + 4
g:
	bf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bf == 0 {
		goto cf
	}
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if i6&8220 != 0 {
		goto cg
	}
	eD = bf
ch:
	eE = eD
ci:
	bg = eE
	goto as
x:
	switch c {
	case 0:
		aD = 28506500
		goto g
	default:
	case 2:
		goto cj
	case 6:
		goto ck
	}
	if c&1 != 0 {
		goto cl
	}
	eB = 28507996
cm:
	aD = eB
	goto g
ck:
	aD = 28506496
	goto g
cj:
	aD = 28506492
	goto g
cl:
	eB = 28506428
	goto cm
cf:
	eE = 0
	goto ci
cg:
	eC = bf
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(eC+20)))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(cA))))
	if i7&8220 != 0 {
		eC = cA
		goto cn
	}
	eD = cA
	goto ch
at:
	eF = 0
	i9 = m.G1
	if i9 == 2 {
		goto co
	}
	O = bg
cp:
	jg = m.G1
	if jg == 2 {
		goto cq
	}
	cB = eF
cr:
	jn = m.G1
	if jn != 0 {
		goto cs
	}
	eG = base.B2i32(O == 0)
ct:
	jo = m.G1
	if jo == 0 {
		goto cu
	}
cv:
	jw = m.G1
	eM = 0
	if base.B2i32(jw == eM)|base.B2i32(cB == eM) != 0 {
		goto cw
	}
cx:
	jy = m.G1
	if jy == 0 {
		goto cy
	}
	aE = O
h:
	jz = m.G1
	if jz == 0 {
		goto cz
	}
	cD = aE
cA:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(cB == 1) != 0 {
		goto cB
	}
cC:
	jD = m.G1
	if jD == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jO = m.G1
	if jO == 1 {
		g = c
		h = d
		i = bg
		j = ab
		k = N
		l = be
		n = Z
		o = aa
		p = I
		q = t
		r = u
		s = 4
		goto a
	}
	e = eR
	goto au
co:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	O = jf
	goto cp
z:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = eP
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	eQ = 4
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + eQ
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = eO
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + eQ
	eR = 0
	goto y
cq:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	cB = jm
	goto cr
cs:
	eG = eF
	goto ct
cu:
	if eG != 0 {
		goto i
	}
	if O&3 != 0 {
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(O)))
	if eH&31 != 2 {
		goto i
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(O+94))))
	if jp&32 == 0 {
		goto cE
	}
	eI = O
	eJ = eH
cF:
	if eJ&65536 != 0 {
		goto cG
	}
	eK = 96
cH:
	bj = *(*int32)(unsafe.Add(a, uint32(eK+eI)))
	jt = base.B2i32(bj == 2)
	if bj == 2 {
		aE = jt
		goto h
	}
	eL = bj + 20
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(bj+16))))
	if ju&1 == 0 {
		goto cI
	}
	bk = eL
cJ:
	if bk == 0 {
		aE = bk
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cC == 2 {
		aE = cC
		goto h
	}
	eR = cC
	goto y
i:
	goto cv
cE:
	bh = O
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if jq&8223 != 8194 {
		aE = bh
		goto h
	}
	m.StepsLeft = b - 1
	bi = Fn7592(m, bh)
	a = m.M
	b = m.StepsLeft
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(bi+94))))
	if jr&32 == 0 {
		bh = bi
		goto cK
	}
	js = *(*int32)(unsafe.Add(a, uint32(bi)))
	eI = bi
	eJ = js
	goto cF
cG:
	eK = 104
	goto cH
cI:
	jv = *(*int32)(unsafe.Add(a, uint32(eL)))
	bk = jv
	goto cJ
cw:
	m.StepsLeft = b - 1
	Fn5053(m, O, 2)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		eO = O
		eP = 0
		goto z
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	jA = *(*int32)(unsafe.Add(a, _consts[23]))
	cD = jA
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn5050(m, cD, 25185891, 0)
	a = m.M
	b = m.StepsLeft
	eN = 1
	jC = m.G1
	if jC == eN {
		eO = cD
		eP = eN
		goto z
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = bl & 1040384
	if bm != 0 {
		goto cL
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aF = jQ
cM:
	eS = *(*int32)(unsafe.Add(a, uint32(e)))
	if eS&8192 != 0 {
		goto cN
	}
	jR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bn = jR
cO:
	eT = base.B2i32(aF != bn)
	if aF != bn {
		ch = c
		g1 = d
		d0 = bn
		g2 = bl
		g3 = aF
		g4 = eT
		g5 = e
		g6 = bm
		g7 = I
		g8 = t
		g9 = u
		goto br
	}
	if bm != 0 {
		goto cP
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cE = jS
cQ:
	aG = base.B2i32(cE <= 0)
	w = cE
	aH = aF
	bo = eT
	J = bm
	goto aw
cL:
	aF = int32(uint32(bl)>>13) & 127
	goto cM
cN:
	bn = int32(uint32(eS)>>15) & 127
	goto cO
cP:
	cE = int32(uint32(bl)>>13) & 127
	goto cQ
ax:
	eU = jT
	goto ay
az:
	eV = 1
	m.StepsLeft = b - 1
	jV = Fn9532(m, d, 25384532, eV)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == eV {
		g = c
		h = d
		i = aG
		j = w
		k = aH
		l = bo
		n = e
		o = J
		p = I
		q = t
		r = u
		s = 5
		goto a
	}
	eW = jV
	goto aA
aB:
	eX = e + 12
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	eY = jY & 32
	if eY != 0 {
		goto cR
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	eZ = jZ
cS:
	j0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	D = j0
	v = eX
	cF = eY
	goto aC
cR:
	eZ = eX
	goto cS
aD:
	m.StepsLeft = b - 1
	j2 = Fn9950(m, D)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		g = c
		h = d
		i = D
		j = w
		k = aH
		l = v
		n = e
		o = J
		p = cF
		q = t
		r = u
		s = 6
		goto a
	}
	K = j2
	goto aE
aF:
	bp = base.B2i32(K&14 == 0) & base.B2i32(174 < uint32(K))
	goto aG
aH:
	if bp == 0 {
		goto cT
	}
	e1 = bp
cU:
	aI = 0
	j6 = m.G0
	cG = j6 - 16
	if D == aI {
		goto j
	}
	if D&3 != 0 {
		goto j
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if j7&31 != 20 {
		goto j
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(D+16)))
	cL = j8
A:
	by = e1
	bz = cL
	goto aL
cV:
	cM = e0
	goto aI
cT:
	e0 = base.B2i32(base.B2i32(K&14 == 10)&base.B2i32(174 < uint32(K)) == 0)
	if base.B2i32(K&14 == 10)&base.B2i32(174 < uint32(K)) == 0 {
		goto cV
	}
	e1 = e0
	goto cU
j:
	if 44799 < uint32(D) {
		goto cW
	}
	e2 = 8
cX:
	bq = int32(uint32(D) >> (uint(e2) % 32))
	if bq == 0 {
		cK = aI
		goto B
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(j9) <= uint32(bq) {
		cK = aI
		goto B
	}
	cH = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = cH
	e3 = cH + 20
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(cH+16))))
	if ka&1 == 0 {
		goto cY
	}
	cI = e3
cZ:
	e4 = int32(uint32(bq) >> 9)
	kc = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(kc) <= uint32(e4) {
		br = aI
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cI+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(kd+e4<<2)))
	if cJ == 0 {
		br = aI
		goto C
	}
	e5 = cJ + 20
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+16))))
	if ke&1 == 0 {
		goto c0
	}
	e6 = e5
c1:
	br = e6 + bq&511<<3 + 8
C:
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = cG + 12
	if br == 0 {
		goto c2
	}
	kg = *(*int32)(unsafe.Add(a, uint32(br+4)))
	cK = kg
B:
	cL = cK
	goto A
cW:
	e2 = 12
	goto cX
cY:
	kb = *(*int32)(unsafe.Add(a, uint32(e3)))
	cI = kb
	goto cZ
c0:
	kf = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = kf
	goto c1
c2:
	cL = 0
	goto A
aJ:
	cN = 0
	ki = m.G1
	if ki == 2 {
		goto c3
	}
	bs = D
	bt = cN
	aJ = cN
c4:
	kq = m.G1
	if kq == 2 {
		goto c5
	}
	ac = cN
c6:
	kx = m.G1
	e7 = 0
	if base.B2i32(kx == e7)|base.B2i32(ac == e7) != 0 {
		goto c7
	}
	bu = bs
c8:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(ac == 1) != 0 {
		goto c9
	}
	x = bu
da:
	kD = m.G1
	if kD == 0 {
		goto db
	}
	aK = bt
dc:
	kF = m.G1
	if aK != 0 {
		goto dd
	}
	e9 = 1
de:
	if e9 != 0 {
		goto df
	}
	ax = aK
dg:
	kJ = m.G1
	if kJ == 0 {
		goto dh
	}
	cQ = aJ
di:
	kL = m.G1
	if kL|cQ == 0 {
		goto dj
	}
	bv = cQ
dk:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(ac == 3) != 0 {
		goto dl
	}
	bw = ax
dm:
	kP = m.G1
	if kP == 0 {
		goto dn
	}
	aL = bw
	cR = bv
do:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(ac == 4) != 0 {
		goto dp
	}
	aM = cR
dq:
	kT = m.G1
	if kT == 0 {
		goto dr
	}
	cS = aL
ds:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(ac == 5) != 0 {
		goto dt
	}
	cT = cS
du:
	kY = m.G1
	if cT != 0 {
		goto dv
	}
	fd = 1
dw:
	if fd == 0 {
		bx = x
		goto k
	}
	fe = cT
	ff = aM
dx:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(ac == 6) != 0 {
		goto dy
	}
	fg = x
dz:
	bx = fg
k:
	k2 = m.G1
	if k2 == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	lc = m.G1
	if lc == 1 {
		g = c
		h = d
		i = D
		j = w
		k = K
		l = v
		n = e
		o = J
		p = cM
		q = t
		r = u
		s = 7
		goto a
	}
	fi = fh
	goto aK
c3:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 12
	km = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(cO)))
	ko = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	bs = kn
	bt = kp
	aJ = ko
	goto c4
b:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = aj
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ag
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = ai
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 12
	fh = 0
	goto D
c5:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	ac = kw
	goto c6
c7:
	cP = 0
	m.StepsLeft = b - 1
	ky = Fn10967(m, bs, 2865, cP, cP)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		ag = bs
		ah = bt
		ai = aJ
		aj = cP
		goto b
	}
	bu = ky
	goto c8
c9:
	m.StepsLeft = b - 1
	kB = Fn9560(m, bu)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	kC = m.G1
	if kC == e8 {
		ag = bu
		ah = bt
		ai = aJ
		aj = e8
		goto b
	}
	x = kB
	goto da
db:
	m.StepsLeft = b - 1
	kE = Fn4637(m)
	a = m.M
	b = m.StepsLeft
	aK = kE
	goto dc
dd:
	e9 = kF
	goto de
df:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(ac == 2) != 0 {
		goto dB
	}
	fa = aK
dC:
	ax = fa
	goto dg
dB:
	m.StepsLeft = b - 1
	kH = Fn4633(m)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		ag = x
		ah = aK
		ai = aJ
		aj = 2
		goto b
	}
	fa = kH
	goto dC
dh:
	kK = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	cQ = base.B2i32(kK != 1)
	goto di
dj:
	m.StepsLeft = b - 1
	fb = Fn4572(m, ax)
	a = m.M
	b = m.StepsLeft
	fc = base.B2i32(fb == 0)
	if fb == 0 {
		aL = ax
		cR = fc
		goto do
	}
	bv = fc
	goto dk
dl:
	m.StepsLeft = b - 1
	kN = Fn9508(m, x)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		ag = x
		ah = ax
		ai = bv
		aj = 3
		goto b
	}
	bw = kN
	goto dm
dn:
	if bw == 0 {
		fe = bw
		ff = bv
		goto dx
	}
	bx = x
	goto k
dp:
	m.StepsLeft = b - 1
	kR = Fn4577(m, x)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		ag = x
		ah = aL
		ai = cR
		aj = 4
		goto b
	}
	aM = kR
	goto dq
dr:
	kU = base.B2i32(aL == aM)
	if aL == aM {
		bx = x
		goto k
	}
	cS = kU
	goto ds
dt:
	m.StepsLeft = b - 1
	kW = Fn9508(m, x)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		ag = x
		ah = cS
		ai = aM
		aj = 5
		goto b
	}
	cT = kW
	goto du
dv:
	fd = kY
	goto dw
dy:
	m.StepsLeft = b - 1
	k0 = Fn9654(m, x)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		ag = x
		ah = fe
		ai = ff
		aj = 6
		goto b
	}
	fg = k0
	goto dz
dA:
	fh = bx
	goto D
aM:
	cV = 0
	le = m.G1
	if le == 2 {
		goto dD
	}
	cX = d
	T = bz
	fj = cV
dE:
	lm = m.G1
	if lm == 2 {
		goto dF
	}
	cY = cV
dG:
	lt = m.G1
	if lt == 0 {
		goto dH
	}
	fk = cV
	bA = fj
dI:
	lv = m.G1
	if lv == 0 {
		goto dJ
	}
dK:
	lx = m.G1
	fl = 0
	if base.B2i32(lx == fl)|base.B2i32(cY == fl) != 0 {
		goto dL
	}
	c0 = T
dM:
	lA = m.G1
	if lA == 0 {
		goto dN
	}
dO:
	bB = c0
dP:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(cY == 1) != 0 {
		goto dQ
	}
	fn = bB
dR:
	lE = m.G1
	if lE == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lO = m.G1
	if lO == 1 {
		g = c
		h = d
		i = bz
		j = w
		k = K
		l = v
		n = e
		o = J
		p = by
		q = t
		r = u
		s = 8
		goto a
	}
	c2 = fq
	goto aN
dD:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 12
	li = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = *(*int32)(unsafe.Add(a, uint32(cW)))
	lk = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	cX = lj
	T = lk
	fj = ll
	goto dE
F:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = fp
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = cX
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = bA
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 12
	fq = 0
	goto E
dF:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	cY = ls
	goto dG
dH:
	lu = m.G0
	cZ = lu - 16
	m.G0 = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = T
	fk = base.B2i32(T == 0)
	bA = cZ
	goto dI
dJ:
	if fk != 0 {
		goto G
	}
	if T&3 != 0 {
		goto G
	}
	lw = *(*int32)(unsafe.Add(a, uint32(T)))
	if lw&31 == 5 {
		bB = T
		goto dP
	}
G:
	goto dK
dL:
	m.StepsLeft = b - 1
	ly = Fn7636(m, T, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		fo = T
		fp = 0
		goto F
	}
	c0 = ly
	goto dM
dN:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = c0
	goto dO
dQ:
	m.StepsLeft = b - 1
	lC = Fn9621(m, cX, bB)
	a = m.M
	b = m.StepsLeft
	fm = 1
	lD = m.G1
	if lD == fm {
		fo = bB
		fp = fm
		goto F
	}
	fn = lC
	goto dR
dS:
	m.G0 = bA + 16
	fq = fn
	goto E
aO:
	fr = 1
	m.StepsLeft = b - 1
	lQ = Fn9532(m, d, 25333099, fr)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == fr {
		g = c
		h = d
		i = c2
		j = w
		k = K
		l = v
		n = e
		o = J
		p = by
		q = t
		r = u
		s = 9
		goto a
	}
	fs = lQ
	goto aP
aQ:
	ft = c + 16
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	fu = lT & 4064
	if fu != 0 {
		goto dT
	}
	lU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	fv = lU
dU:
	lV = *(*int32)(unsafe.Add(a, uint32(fv)))
	bC = lV
	aN = fu
	B = ft
	goto aR
dT:
	fv = ft
	goto dU
aS:
	c3 = 0
	lX = m.G1
	if lX == 2 {
		goto dV
	}
	bD = bC
	bE = c3
	aO = c3
dW:
	l8 = m.G1
	if l8 == 2 {
		goto dX
	}
	ad = c3
dY:
	mf = m.G1
	fw = 0
	if base.B2i32(mf == fw)|base.B2i32(ad == fw) != 0 {
		goto dZ
	}
	bF = bD
d0:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(ad == 1) != 0 {
		goto d1
	}
	y = bF
d2:
	ml = m.G1
	if ml == 0 {
		goto d3
	}
	aP = bE
d4:
	mn = m.G1
	if aP != 0 {
		goto d5
	}
	fy = 1
d6:
	if fy != 0 {
		goto d7
	}
	ay = aP
d8:
	mr = m.G1
	if mr == 0 {
		goto d9
	}
	c6 = aO
ea:
	mt = m.G1
	if mt|c6 == 0 {
		goto eb
	}
	bG = c6
ec:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(ad == 3) != 0 {
		goto ed
	}
	bH = ay
ee:
	mx = m.G1
	if mx == 0 {
		goto ef
	}
	aQ = bH
	c7 = bG
eg:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(ad == 4) != 0 {
		goto eh
	}
	aR = c7
ei:
	mB = m.G1
	if mB == 0 {
		goto ej
	}
	c8 = aQ
ek:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(ad == 5) != 0 {
		goto el
	}
	c9 = c8
em:
	mG = m.G1
	if c9 != 0 {
		goto en
	}
	fC = 1
eo:
	if fC == 0 {
		bI = y
		goto l
	}
	fD = c9
	fE = aR
ep:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(ad == 6) != 0 {
		goto eq
	}
	fF = y
er:
	bI = fF
l:
	mK = m.G1
	if mK == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mU = m.G1
	if mU == 1 {
		g = c
		h = d
		i = bC
		j = w
		k = aN
		l = v
		n = e
		o = J
		p = B
		q = t
		r = u
		s = 10
		goto a
	}
	bJ = fG
	goto aT
dV:
	lY = m.G2
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l3 - 12
	l4 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	bD = l5
	bE = l7
	aO = l6
	goto dW
c:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = an
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 4
	mQ = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(da))) = ak
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = am
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 12
	fG = 0
	goto H
dX:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 4
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	ad = me
	goto dY
dZ:
	c5 = 0
	m.StepsLeft = b - 1
	mg = Fn10967(m, bD, 2865, c5, c5)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		ak = bD
		al = bE
		am = aO
		an = c5
		goto c
	}
	bF = mg
	goto d0
d1:
	m.StepsLeft = b - 1
	mj = Fn9560(m, bF)
	a = m.M
	b = m.StepsLeft
	fx = 1
	mk = m.G1
	if mk == fx {
		ak = bF
		al = bE
		am = aO
		an = fx
		goto c
	}
	y = mj
	goto d2
d3:
	m.StepsLeft = b - 1
	mm = Fn4637(m)
	a = m.M
	b = m.StepsLeft
	aP = mm
	goto d4
d5:
	fy = mn
	goto d6
d7:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(ad == 2) != 0 {
		goto et
	}
	fz = aP
eu:
	ay = fz
	goto d8
et:
	m.StepsLeft = b - 1
	mp = Fn4633(m)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		ak = y
		al = aP
		am = aO
		an = 2
		goto c
	}
	fz = mp
	goto eu
d9:
	ms = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	c6 = base.B2i32(ms != 1)
	goto ea
eb:
	m.StepsLeft = b - 1
	fA = Fn4572(m, ay)
	a = m.M
	b = m.StepsLeft
	fB = base.B2i32(fA == 0)
	if fA == 0 {
		aQ = ay
		c7 = fB
		goto eg
	}
	bG = fB
	goto ec
ed:
	m.StepsLeft = b - 1
	mv = Fn9508(m, y)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		ak = y
		al = ay
		am = bG
		an = 3
		goto c
	}
	bH = mv
	goto ee
ef:
	if bH == 0 {
		fD = bH
		fE = bG
		goto ep
	}
	bI = y
	goto l
eh:
	m.StepsLeft = b - 1
	mz = Fn4577(m, y)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		ak = y
		al = aQ
		am = c7
		an = 4
		goto c
	}
	aR = mz
	goto ei
ej:
	mC = base.B2i32(aQ == aR)
	if aQ == aR {
		bI = y
		goto l
	}
	c8 = mC
	goto ek
el:
	m.StepsLeft = b - 1
	mE = Fn9508(m, y)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		ak = y
		al = c8
		am = aR
		an = 5
		goto c
	}
	c9 = mE
	goto em
en:
	fC = mG
	goto eo
eq:
	m.StepsLeft = b - 1
	mI = Fn9654(m, y)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		ak = y
		al = fD
		am = fE
		an = 6
		goto c
	}
	fF = mI
	goto er
es:
	fG = bI
	goto H
aU:
	db = 0
	mW = m.G1
	if mW == 2 {
		goto ev
	}
	dd = d
	U = bJ
	fH = db
ew:
	m4 = m.G1
	if m4 == 2 {
		goto ex
	}
	de = db
ey:
	nb = m.G1
	if nb == 0 {
		goto ez
	}
	fI = db
	bK = fH
eA:
	nd = m.G1
	if nd == 0 {
		goto eB
	}
eC:
	nf = m.G1
	fJ = 0
	if base.B2i32(nf == fJ)|base.B2i32(de == fJ) != 0 {
		goto eD
	}
	dg = U
eE:
	ni = m.G1
	if ni == 0 {
		goto eF
	}
eG:
	bL = dg
eH:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(de == 1) != 0 {
		goto eI
	}
	fL = bL
eJ:
	nm = m.G1
	if nm == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	nw = m.G1
	if nw == 1 {
		g = c
		h = d
		i = bJ
		j = w
		k = aN
		l = v
		n = e
		o = J
		p = B
		q = t
		r = u
		s = 11
		goto a
	}
	fP = fO
	goto aV
ev:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 12
	m0 = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	m2 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	dd = m1
	U = m2
	fH = m3
	goto ew
J:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = fN
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dd
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = bK
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 12
	fO = 0
	goto I
ex:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	de = na
	goto ey
ez:
	nc = m.G0
	df = nc - 16
	m.G0 = df
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = U
	fI = base.B2i32(U == 0)
	bK = df
	goto eA
eB:
	if fI != 0 {
		goto K
	}
	if U&3 != 0 {
		goto K
	}
	ne = *(*int32)(unsafe.Add(a, uint32(U)))
	if ne&31 == 5 {
		bL = U
		goto eH
	}
K:
	goto eC
eD:
	m.StepsLeft = b - 1
	ng = Fn7636(m, U, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		fM = U
		fN = 0
		goto J
	}
	dg = ng
	goto eE
eF:
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = dg
	goto eG
eI:
	m.StepsLeft = b - 1
	nk = Fn9621(m, dd, bL)
	a = m.M
	b = m.StepsLeft
	fK = 1
	nl = m.G1
	if nl == fK {
		fM = bL
		fN = fK
		goto J
	}
	fL = nk
	goto eJ
eK:
	m.G0 = bK + 16
	fO = fL
	goto I
aW:
	fQ = base.B2i32(w == 1)
	if w == 1 {
		b9 = fQ
		ca = w
		cb = aN
		cc = v
		cd = J
		ce = B
		cf = t
		cg = u
		goto q
	}
	fR = fQ
	fS = 4
	fT = w - 1
	P = e + 20
	goto aX
aZ:
	m.StepsLeft = b - 1
	nz = Fn9532(m, d, 25384489, 2)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		g = c
		h = d
		i = di
		j = E
		k = Q
		l = v
		n = e
		o = dj
		p = B
		q = bM
		r = P
		s = 12
		goto a
	}
	fU = nz
	goto a0
a1:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	fV = nC & 32
	if fV != 0 {
		goto eL
	}
	nD = *(*int32)(unsafe.Add(a, uint32(P)))
	fW = nD
eM:
	nE = *(*int32)(unsafe.Add(a, uint32(fW+E)))
	F = nE
	dk = fV
	goto a2
eL:
	fW = v
	goto eM
a3:
	m.StepsLeft = b - 1
	nG = Fn9950(m, F)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		g = c
		h = d
		i = F
		j = E
		k = Q
		l = v
		n = e
		o = dk
		p = B
		q = bM
		r = P
		s = 13
		goto a
	}
	V = nG
	goto a4
a5:
	W = base.B2i32(V&14 == 0) & base.B2i32(174 < uint32(V))
	goto a6
a7:
	if W == 0 {
		goto eN
	}
	fY = V
eO:
	aS = 0
	nK = m.G0
	dl = nK - 16
	if F == aS {
		goto m
	}
	if F&3 != 0 {
		goto m
	}
	nL = *(*int32)(unsafe.Add(a, uint32(F)))
	if nL&31 != 20 {
		goto m
	}
	nM = *(*int32)(unsafe.Add(a, uint32(F+16)))
	dq = nM
L:
	bV = fY
	bW = dq
	goto bb
eP:
	dr = fX
	goto a8
eN:
	fX = base.B2i32(base.B2i32(V&14 == 10)&base.B2i32(174 < uint32(V)) == 0)
	if base.B2i32(V&14 == 10)&base.B2i32(174 < uint32(V)) == 0 {
		goto eP
	}
	fY = fX
	goto eO
m:
	if 44799 < uint32(F) {
		goto eQ
	}
	fZ = 8
eR:
	bN = int32(uint32(F) >> (uint(fZ) % 32))
	if bN == 0 {
		dp = aS
		goto M
	}
	nN = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(nN) <= uint32(bN) {
		dp = aS
		goto M
	}
	dm = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = dm
	f0 = dm + 20
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(dm+16))))
	if nO&1 == 0 {
		goto eS
	}
	dn = f0
eT:
	f1 = int32(uint32(bN) >> 9)
	nQ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uint32(nQ) <= uint32(f1) {
		bO = aS
		goto N
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	do = *(*int32)(unsafe.Add(a, uint32(nR+f1<<2)))
	if do == 0 {
		bO = aS
		goto N
	}
	f2 = do + 20
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(do+16))))
	if nS&1 == 0 {
		goto eU
	}
	f3 = f2
eV:
	bO = f3 + bN&511<<3 + 8
N:
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = dl + 12
	if bO == 0 {
		goto eW
	}
	nU = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	dp = nU
M:
	dq = dp
	goto L
eQ:
	fZ = 12
	goto eR
eS:
	nP = *(*int32)(unsafe.Add(a, uint32(f0)))
	dn = nP
	goto eT
eU:
	nT = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = nT
	goto eV
eW:
	dq = 0
	goto L
a9:
	ds = 0
	nW = m.G1
	if nW == 2 {
		goto eX
	}
	bP = F
	bQ = ds
	aT = ds
eY:
	n4 = m.G1
	if n4 == 2 {
		goto eZ
	}
	ae = ds
e0:
	ob = m.G1
	f4 = 0
	if base.B2i32(ob == f4)|base.B2i32(ae == f4) != 0 {
		goto e1
	}
	bR = bP
e2:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(ae == 1) != 0 {
		goto e3
	}
	z = bR
e4:
	oh = m.G1
	if oh == 0 {
		goto e5
	}
	aU = bQ
e6:
	oj = m.G1
	if aU != 0 {
		goto e7
	}
	f6 = 1
e8:
	if f6 != 0 {
		goto e9
	}
	az = aU
fa:
	on = m.G1
	if on == 0 {
		goto fb
	}
	dv = aT
fc:
	op = m.G1
	if op|dv == 0 {
		goto fd
	}
	bS = dv
fe:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(ae == 3) != 0 {
		goto ff
	}
	bT = az
fg:
	ot = m.G1
	if ot == 0 {
		goto fh
	}
	aV = bT
	dw = bS
fi:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(ae == 4) != 0 {
		goto fj
	}
	aW = dw
fk:
	ox = m.G1
	if ox == 0 {
		goto fl
	}
	dx = aV
fm:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(ae == 5) != 0 {
		goto fn
	}
	dy = dx
fo:
	oC = m.G1
	if dy != 0 {
		goto fp
	}
	ga = 1
fq:
	if ga == 0 {
		bU = z
		goto n
	}
	gb = dy
	gc = aW
fr:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(ae == 6) != 0 {
		goto fs
	}
	gd = z
ft:
	bU = gd
n:
	oG = m.G1
	if oG == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	oQ = m.G1
	if oQ == 1 {
		g = c
		h = d
		i = F
		j = E
		k = Q
		l = v
		n = e
		o = dr
		p = B
		q = W
		r = P
		s = 14
		goto a
	}
	gf = ge
	goto ba
eX:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 12
	n0 = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(n0)))
	n1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	n2 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	n3 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	bP = n1
	bQ = n3
	aT = n2
	goto eY
d:
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = ar
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 4
	oM = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = ao
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = aq
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 12
	ge = 0
	goto O
eZ:
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 - 4
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ae = oa
	goto e0
e1:
	du = 0
	m.StepsLeft = b - 1
	oc = Fn10967(m, bP, 2865, du, du)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		ao = bP
		ap = bQ
		aq = aT
		ar = du
		goto d
	}
	bR = oc
	goto e2
e3:
	m.StepsLeft = b - 1
	of = Fn9560(m, bR)
	a = m.M
	b = m.StepsLeft
	f5 = 1
	og = m.G1
	if og == f5 {
		ao = bR
		ap = bQ
		aq = aT
		ar = f5
		goto d
	}
	z = of
	goto e4
e5:
	m.StepsLeft = b - 1
	oi = Fn4637(m)
	a = m.M
	b = m.StepsLeft
	aU = oi
	goto e6
e7:
	f6 = oj
	goto e8
e9:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(ae == 2) != 0 {
		goto fv
	}
	f7 = aU
fw:
	az = f7
	goto fa
fv:
	m.StepsLeft = b - 1
	ol = Fn4633(m)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		ao = z
		ap = aU
		aq = aT
		ar = 2
		goto d
	}
	f7 = ol
	goto fw
fb:
	oo = *(*int32)(unsafe.Add(a, uint32(az+12)))
	dv = base.B2i32(oo != 1)
	goto fc
fd:
	m.StepsLeft = b - 1
	f8 = Fn4572(m, az)
	a = m.M
	b = m.StepsLeft
	f9 = base.B2i32(f8 == 0)
	if f8 == 0 {
		aV = az
		dw = f9
		goto fi
	}
	bS = f9
	goto fe
ff:
	m.StepsLeft = b - 1
	or = Fn9508(m, z)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		ao = z
		ap = az
		aq = bS
		ar = 3
		goto d
	}
	bT = or
	goto fg
fh:
	if bT == 0 {
		gb = bT
		gc = bS
		goto fr
	}
	bU = z
	goto n
fj:
	m.StepsLeft = b - 1
	ov = Fn4577(m, z)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		ao = z
		ap = aV
		aq = dw
		ar = 4
		goto d
	}
	aW = ov
	goto fk
fl:
	oy = base.B2i32(aV == aW)
	if aV == aW {
		bU = z
		goto n
	}
	dx = oy
	goto fm
fn:
	m.StepsLeft = b - 1
	oA = Fn9508(m, z)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		ao = z
		ap = dx
		aq = aW
		ar = 5
		goto d
	}
	dy = oA
	goto fo
fp:
	ga = oC
	goto fq
fs:
	m.StepsLeft = b - 1
	oE = Fn9654(m, z)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		ao = z
		ap = gb
		aq = gc
		ar = 6
		goto d
	}
	gd = oE
	goto ft
fu:
	ge = bU
	goto O
bc:
	dA = 0
	oS = m.G1
	if oS == 2 {
		goto fx
	}
	dC = d
	X = bW
	gg = dA
fy:
	o0 = m.G1
	if o0 == 2 {
		goto fz
	}
	dD = dA
fA:
	o7 = m.G1
	if o7 == 0 {
		goto fB
	}
	gh = dA
	bX = gg
fC:
	o9 = m.G1
	if o9 == 0 {
		goto fD
	}
fE:
	pb = m.G1
	gi = 0
	if base.B2i32(pb == gi)|base.B2i32(dD == gi) != 0 {
		goto fF
	}
	dF = X
fG:
	pe = m.G1
	if pe == 0 {
		goto fH
	}
fI:
	bY = dF
fJ:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(dD == 1) != 0 {
		goto fK
	}
	gk = bY
fL:
	pi = m.G1
	if pi == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ps = m.G1
	if ps == 1 {
		g = c
		h = d
		i = bW
		j = E
		k = Q
		l = v
		n = e
		o = bV
		p = B
		q = W
		r = P
		s = 15
		goto a
	}
	dH = gn
	goto bd
fx:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 12
	oW = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(dB)))
	oY = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	dC = oX
	X = oY
	gg = oZ
	goto fy
Q:
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = gm
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 4
	po = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dC
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = gl
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = bX
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 12
	gn = 0
	goto P
fz:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	dD = o6
	goto fA
fB:
	o8 = m.G0
	dE = o8 - 16
	m.G0 = dE
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = X
	gh = base.B2i32(X == 0)
	bX = dE
	goto fC
fD:
	if gh != 0 {
		goto R
	}
	if X&3 != 0 {
		goto R
	}
	pa = *(*int32)(unsafe.Add(a, uint32(X)))
	if pa&31 == 5 {
		bY = X
		goto fJ
	}
R:
	goto fE
fF:
	m.StepsLeft = b - 1
	pc = Fn7636(m, X, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		gl = X
		gm = 0
		goto Q
	}
	dF = pc
	goto fG
fH:
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dF
	goto fI
fK:
	m.StepsLeft = b - 1
	pg = Fn9621(m, dC, bY)
	a = m.M
	b = m.StepsLeft
	gj = 1
	ph = m.G1
	if ph == gj {
		gl = bY
		gm = gj
		goto Q
	}
	gk = pg
	goto fL
fM:
	m.G0 = bX + 16
	gn = gk
	goto P
be:
	gp = 1
	m.StepsLeft = b - 1
	pu = Fn9532(m, d, 25333099, gp)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == gp {
		g = c
		h = d
		i = dH
		j = E
		k = Q
		l = v
		n = e
		o = bV
		p = B
		q = W
		r = P
		s = 16
		goto a
	}
	gq = pu
	goto bf
bg:
	px = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	gr = px & 4064
	if gr != 0 {
		goto fN
	}
	py = *(*int32)(unsafe.Add(a, uint32(c+20)))
	gs = py
fO:
	pz = *(*int32)(unsafe.Add(a, uint32(gs+E)))
	bZ = pz
	aX = gr
	goto bh
fN:
	gs = B
	goto fO
bi:
	dI = 0
	pB = m.G1
	if pB == 2 {
		goto fP
	}
	b0 = bZ
	b1 = dI
	aY = dI
fQ:
	pJ = m.G1
	if pJ == 2 {
		goto fR
	}
	af = dI
fS:
	pQ = m.G1
	gt = 0
	if base.B2i32(pQ == gt)|base.B2i32(af == gt) != 0 {
		goto fT
	}
	b2 = b0
fU:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(af == 1) != 0 {
		goto fV
	}
	A = b2
fW:
	pW = m.G1
	if pW == 0 {
		goto fX
	}
	aZ = b1
fY:
	pY = m.G1
	if aZ != 0 {
		goto fZ
	}
	gv = 1
f0:
	if gv != 0 {
		goto f1
	}
	aA = aZ
f2:
	p2 = m.G1
	if p2 == 0 {
		goto f3
	}
	dL = aY
f4:
	p4 = m.G1
	if p4|dL == 0 {
		goto f5
	}
	b3 = dL
f6:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(af == 3) != 0 {
		goto f7
	}
	b4 = aA
f8:
	p8 = m.G1
	if p8 == 0 {
		goto f9
	}
	a0 = b4
	dM = b3
ga:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(af == 4) != 0 {
		goto gb
	}
	a1 = dM
gc:
	qc = m.G1
	if qc == 0 {
		goto gd
	}
	dN = a0
ge:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(af == 5) != 0 {
		goto gf
	}
	dO = dN
gg:
	qh = m.G1
	if dO != 0 {
		goto gh
	}
	gz = 1
gi:
	if gz == 0 {
		b5 = A
		goto o
	}
	gA = dO
	gB = a1
gj:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(af == 6) != 0 {
		goto gk
	}
	gC = A
gl:
	b5 = gC
o:
	ql = m.G1
	if ql == 0 {
		goto gm
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	qv = m.G1
	if qv == 1 {
		g = c
		h = d
		i = bZ
		j = E
		k = Q
		l = v
		n = e
		o = aX
		p = B
		q = W
		r = P
		s = 17
		goto a
	}
	b6 = gD
	goto bj
fP:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 12
	pF = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(pF)))
	pG = *(*int32)(unsafe.Add(a, uint32(dJ)))
	pH = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	pI = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	b0 = pG
	b1 = pI
	aY = pH
	goto fQ
e:
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = av
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq + 4
	qr = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = as
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = au
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu + 12
	gD = 0
	goto S
fR:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 4
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	af = pP
	goto fS
fT:
	dK = 0
	m.StepsLeft = b - 1
	pR = Fn10967(m, b0, 2865, dK, dK)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		as = b0
		at = b1
		au = aY
		av = dK
		goto e
	}
	b2 = pR
	goto fU
fV:
	m.StepsLeft = b - 1
	pU = Fn9560(m, b2)
	a = m.M
	b = m.StepsLeft
	gu = 1
	pV = m.G1
	if pV == gu {
		as = b2
		at = b1
		au = aY
		av = gu
		goto e
	}
	A = pU
	goto fW
fX:
	m.StepsLeft = b - 1
	pX = Fn4637(m)
	a = m.M
	b = m.StepsLeft
	aZ = pX
	goto fY
fZ:
	gv = pY
	goto f0
f1:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(af == 2) != 0 {
		goto gn
	}
	gw = aZ
gp:
	aA = gw
	goto f2
gn:
	m.StepsLeft = b - 1
	p0 = Fn4633(m)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		as = A
		at = aZ
		au = aY
		av = 2
		goto e
	}
	gw = p0
	goto gp
f3:
	p3 = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	dL = base.B2i32(p3 != 1)
	goto f4
f5:
	m.StepsLeft = b - 1
	gx = Fn4572(m, aA)
	a = m.M
	b = m.StepsLeft
	gy = base.B2i32(gx == 0)
	if gx == 0 {
		a0 = aA
		dM = gy
		goto ga
	}
	b3 = gy
	goto f6
f7:
	m.StepsLeft = b - 1
	p6 = Fn9508(m, A)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		as = A
		at = aA
		au = b3
		av = 3
		goto e
	}
	b4 = p6
	goto f8
f9:
	if b4 == 0 {
		gA = b4
		gB = b3
		goto gj
	}
	b5 = A
	goto o
gb:
	m.StepsLeft = b - 1
	qa = Fn4577(m, A)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		as = A
		at = a0
		au = dM
		av = 4
		goto e
	}
	a1 = qa
	goto gc
gd:
	qd = base.B2i32(a0 == a1)
	if a0 == a1 {
		b5 = A
		goto o
	}
	dN = qd
	goto ge
gf:
	m.StepsLeft = b - 1
	qf = Fn9508(m, A)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		as = A
		at = dN
		au = a1
		av = 5
		goto e
	}
	dO = qf
	goto gg
gh:
	gz = qh
	goto gi
gk:
	m.StepsLeft = b - 1
	qj = Fn9654(m, A)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		as = A
		at = gA
		au = gB
		av = 6
		goto e
	}
	gC = qj
	goto gl
gm:
	gD = b5
	goto S
bk:
	dQ = 0
	qx = m.G1
	if qx == 2 {
		goto gq
	}
	dS = d
	Y = b6
	gE = dQ
gr:
	qF = m.G1
	if qF == 2 {
		goto gs
	}
	dT = dQ
gt:
	qM = m.G1
	if qM == 0 {
		goto gu
	}
	gF = dQ
	b7 = gE
gv:
	qO = m.G1
	if qO == 0 {
		goto gw
	}
gx:
	qQ = m.G1
	gG = 0
	if base.B2i32(qQ == gG)|base.B2i32(dT == gG) != 0 {
		goto gy
	}
	dV = Y
gz:
	qT = m.G1
	if qT == 0 {
		goto gA
	}
gB:
	b8 = dV
gC:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(dT == 1) != 0 {
		goto gD
	}
	gI = b8
gE:
	qX = m.G1
	if qX == 0 {
		goto gF
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	q7 = m.G1
	if q7 == 1 {
		g = c
		h = d
		i = b6
		j = E
		k = Q
		l = v
		n = e
		o = aX
		p = B
		q = W
		r = P
		s = 18
		goto a
	}
	dX = gL
	goto bl
gq:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 12
	qB = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(qB)))
	qC = *(*int32)(unsafe.Add(a, uint32(dR)))
	qD = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	dS = qC
	Y = qD
	gE = qE
	goto gr
U:
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = gK
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 4
	q3 = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dS
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = b7
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 + 12
	gL = 0
	goto T
gs:
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI - 4
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	dT = qL
	goto gt
gu:
	qN = m.G0
	dU = qN - 16
	m.G0 = dU
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = Y
	gF = base.B2i32(Y == 0)
	b7 = dU
	goto gv
gw:
	if gF != 0 {
		goto V
	}
	if Y&3 != 0 {
		goto V
	}
	qP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if qP&31 == 5 {
		b8 = Y
		goto gC
	}
V:
	goto gx
gy:
	m.StepsLeft = b - 1
	qR = Fn7636(m, Y, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		gJ = Y
		gK = 0
		goto U
	}
	dV = qR
	goto gz
gA:
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = dV
	goto gB
gD:
	m.StepsLeft = b - 1
	qV = Fn9621(m, dS, b8)
	a = m.M
	b = m.StepsLeft
	gH = 1
	qW = m.G1
	if qW == gH {
		gJ = b8
		gK = gH
		goto U
	}
	gI = qV
	goto gE
gF:
	m.G0 = b7 + 16
	gL = gI
	goto T
bm:
	gM = E + 4
	dY = Q - 1
	if dY != 0 {
		di = dX
		E = gM
		Q = dY
		dj = aX
		bM = W
		goto aY
	}
	gN = gM
	gO = dY
	goto bn
bo:
	gP = 1
	m.StepsLeft = b - 1
	ra = Fn9532(m, d, 25332240, gP)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == gP {
		g = c
		h = d
		i = b9
		j = ca
		k = cb
		l = cc
		n = e
		o = cd
		p = ce
		q = cf
		r = cg
		s = 19
		goto a
	}
	gQ = ra
	goto bp
bq:
	m.G0 = aw + 16
	m.StepsLeft = b
	return dZ
bs:
	re = *(*int32)(unsafe.Add(a, _consts[23]))
	ha = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ha&1040384 != 0 {
		goto gG
	}
	rf = *(*int32)(unsafe.Add(a, uint32(ch+16)))
	hb = rf
gH:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(aw))) = d0
	d1 = re
	goto bt
gG:
	hb = int32(uint32(ha)>>13) & 127
	goto gH
bu:
	m.StepsLeft = b - 1
	Fn5050(m, d1, 25355350, aw)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		g = ch
		h = d1
		i = d0
		j = g2
		k = g3
		l = g4
		n = g5
		o = g6
		p = g7
		q = g8
		r = g9
		s = 20
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, eV, eW, eX, eY, eZ, c, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, i, l, bn, J, j, ao, cR, ap, cS, aq int32
	var s, t, n, o, p, ff, fg, fh, fi, fj, fk, fl, q, fm, fn, cT int32
	var Z, e, fo, fp, cU, cV, bo, ar, aQ, fq, as, cW, bp, bq, br, fr int32
	var cX, fs, ft, cY, bs, fu, cZ, fv, g, bt, fw, aR, c0, bu, fx, c1 int32
	var fy, f, P, aS, Q, fz, aT, fA, c2, fB, bv, c3, bw, aU, fC, aV int32
	var fD, fE, fF, fG, fH, at, fI, fJ, fK, fL, fM, aa, aW, c4, c5, c6 int32
	var fN, fO, fP, fQ, fR, fS, fT, bx, fU, fV, R, c7, au, aX, aY, fW int32
	var c8, fX, fY, av, fZ, by, f0, bz, aZ, f1, f2, c9, a0, da, f3, bA int32
	var f4, f5, bB, f6, db, dc, dd, f7, de, df, dg, f8, f9, ga, gb, gc int32
	var gd, aw, ge, gf, gg, dh, di, gh, bC, gi, dj, dk, a1, ab, gj, a2 int32
	var gk, a3, gl, a4, dl, bD, gm, dm, gn, gp, gq, gr, gs, bE, gt, gu int32
	var h, dn, gv, gw, gx, gy, gz, gA, gB, ac, gC, bF, gD, gE, do, dp int32
	var bG, gF, dq, gG, gH, dr, gI, gJ, ad, gK, gL, ds, gM, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, dt, gV, gW, du, gX, ax, ay, gY, gZ, g0, g1 int32
	var g2, g3, bH, g4, g5, g6, g7, g8, dv, dw, a5, a6, g9, bI, ha, hb int32
	var hc, hd, he, dx, hf, hg, dy, dz, hh, hi, hj, hk, hl, hm, hn, bJ int32
	var ho, hp, bK, a7, K, hq, dA, hr, hs, bL, ht, bM, hu, bN, hv, dB int32
	var hw, hx, dC, dD, hy, hz, hA, hB, hC, hD, dE, hE, hF, hG, hH, hI int32
	var hJ, dF, dG, bO, hK, dH, dI, dJ, hL, a8, bP, S, T, hM, dK, U int32
	var V, N, ae, af, ag, bQ, bR, hN, hO, hP, dL, hQ, dM, dN, hR, dO int32
	var dP, a9, az, hS, bS, hT, hU, hV, hW, hX, ah, hY, hZ, h0, h1, h2 int32
	var h3, bT, bU, bV, ba, dQ, dR, h4, h5, h6, h7, h8, h9, ia, dS, ib int32
	var ic, bW, dT, bX, bY, id, dU, ie, ig, dV, ih, ii, ij, ik, il, im int32
	var in, ai, io, ip, iq, dW, ir, bb, is, it, dX, dY, iu, bZ, iv, iw int32
	var ix, iy, iz, dZ, iA, iB, d0, d1, iC, iD, iE, iF, iG, iH, iI, b0 int32
	var iJ, iK, b1, bc, L, iL, d2, iM, iN, b2, iO, b3, iP, b4, iQ, d3 int32
	var iR, iS, d4, d5, iT, iU, iV, iW, iX, iY, d6, iZ, i0, i1, i2, i3 int32
	var i4, bd, d7, d8, d9, ea, b5, b6, b7, b8, b9, ca, cb, cc, i5, i6 int32
	var i7, cd, i8, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, i9, ja int32
	var jb, eb, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, jc, jd, be, je int32
	var jf, jg, ec, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, jh, ji, bf int32
	var jj, jk, jl, ed, ee, ef, eg, cy, eh, ei, ej, ek, el, em, jm, en int32
	var jn, jo, jp, jq, jr, js, jt, eo, ju, jv, jw, jx, jy, jz, jA, ep int32
	var jB, jC, cz, jD, eq, er, jE, jF, jG, jH, jI, jJ, jK, es, jL, jM int32
	var jN, jO, jP, jQ, jR, et, jS, eu, bg, jT, u, v, w, x, y, z int32
	var A, B, C, D, E, F, jU, jV, jW, jX, jY, jZ, d, j0, j1, j2 int32
	var ev, j3, j4, aj, ak, cA, bh, bi, W, bj, ew, cB, ex, ey, ez, bk int64
	var X, j5, eA, j6, eB, j7, eC, eD, eE, eF, eG, cC, bl, eH, eI, eJ int64
	var O, cD, al, j8, eK, j9, eL, ka, eM, eN, eO, eP, eQ, cE, cF, cG int64
	var aL, aM, cH, cI, cJ, cK, eR, eS, G, H int64
	var kb, k, kc, Y, kd, ke, cL, cM, kf, cN, cO, eT, kg, aN, am, aO float64
	var bm, an, aP, cP, cQ, eU, I float64
	r = 0
	ev = 0
	eV = m.G1
	if eV == 2 {
		goto r
	}
	i = l0
	l = l1
	bn = l2
	J = l3
	j = l4
	ao = r
	cR = r
	ap = r
	cS = r
	aj = ev
	ak = ev
	aq = r
	k = float64(0)
	s = r
	t = r
	n = r
	o = r
	p = r
s:
	ff = m.G1
	if ff == 2 {
		goto t
	}
	q = r
u:
	fm = m.G1
	if fm == 0 {
		goto v
	}
	Z = cR
	e = cS
w:
	fo = m.G1
	if fo == 0 {
		goto x
	}
	bo = ao
	ar = Z
	aQ = ap
y:
	fq = m.G1
	if fq == 0 {
		goto z
	}
	bq = bo
	br = aq
A:
	fr = m.G1
	cX = 0
	if base.B2i32(fr == cX)|base.B2i32(q == cX) != 0 {
		goto B
	}
C:
	ft = m.G1
	if ft == 0 {
		goto D
	}
	cY = bq
	bs = br
E:
	fu = m.G1
	if fu == 0 {
		goto F
	}
	f = cY
	P = ar
	aS = aQ
	bi = aj
	W = ak
	Q = bs
G:
	fz = m.G1
	if fz == 0 {
		goto H
	}
	bw = J
	aU = aS
I:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(q == 1) != 0 {
		goto J
	}
	bC = bw
K:
	gi = m.G1
	if gi == 0 {
		goto L
	}
	dk = bC
M:
	a1 = dk
	ab = aU
e:
	gj = m.G1
	if gj == 0 {
		goto N
	}
	a2 = a1
	bj = bi
O:
	gk = m.G1
	if gk == 0 {
		goto P
	}
	a3 = a2
Q:
	gl = m.G1
	if gl|a3 == 0 {
		goto R
	}
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(q == 2) != 0 {
		goto S
	}
	aO = k
T:
	g8 = m.G1
	if g8 != 0 {
		goto U
	}
	if base.F64_le(aO, float64(0)) != 0 {
		goto V
	}
	cB = base.I64_trunc_sat_f64_u(base.F64_mul(aO, float64(1e+09)))
W:
	dv = base.F64_ge(aO, float64(9.223372036854776e+18))
	if dv != 0 {
		goto X
	}
	ex = cB
Y:
	dw = dv
	ey = cB
	ez = ex
Z:
	a5 = dw
	a6 = ab
	bk = ey
	bm = aO
	X = ez
h:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(q == 3) != 0 {
		goto aa
	}
	cC = bk
ab:
	hI = m.G1
	if hI == 0 {
		goto ac
	}
	dF = a5
	eI = X
	eJ = cC
ad:
	dG = dF
	bO = a6
	O = eI
	cD = eJ
	an = bm
ae:
	hK = m.G1
	if hK == 0 {
		goto af
	}
	a8 = dG
	bP = P
	S = s
	T = t
ag:
	hM = m.G1
	if hM == 0 {
		goto ah
	}
	U = i
	V = a8
	N = bO
	ae = n
	af = o
	ag = p
ai:
	bQ = bP
	al = cD
	bR = Q
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = m.G1
	if hN == 0 {
		goto ak
	}
	a9 = bQ
	az = bR
al:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(q == 4) != 0 {
		goto am
	}
	bb = a9
an:
	is = m.G1
	it = m.G1
	if it != 0 {
		goto ao
	}
	dX = base.B2i32(j == 2)
ap:
	if dX != 0 {
		goto aq
	}
	dY = 1
ar:
	if dY != 0 {
		goto as
	}
	cF = al
at:
	i4 = m.G1
	if i4 == 0 {
		goto au
	}
	d9 = bb
	ea = az
av:
	b5 = U
	b6 = V
	b7 = d9
	b8 = N
	cG = cF
	b9 = ea
	ca = ae
	cb = af
	cc = ag
aw:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(q == 6) != 0 {
		goto ax
	}
	cd = b8
ay:
	i8 = m.G1
	if i8 == 0 {
		bg = cd
		goto f
	}
	aA = b5
	aB = b6
	aC = f
	aD = b7
	aE = cd
	aL = O
	aM = cG
	aF = b9
	aP = an
	aG = S
	aH = T
	aI = ca
	aJ = cb
	aK = cc
g:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(q == 7) != 0 {
		goto az
	}
aA:
	jb = m.G1
	if jb == 0 {
		goto aB
	}
	eb = aA
	ce = aB
	cf = aC
	cg = aD
	ch = aE
	cH = aL
	cI = aM
	ci = aF
	cP = aP
	cj = aG
	ck = aH
	cl = aI
	cm = aJ
	cn = aK
aC:
	jc = m.G1
	if jc == 0 {
		goto aD
	}
	be = eb
aE:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(q == 8) != 0 {
		goto aF
	}
aG:
	jg = m.G1
	if jg == 0 {
		goto aH
	}
	ec = be
	co = ce
	cp = cf
	cq = cg
	cr = ch
	cJ = cH
	cK = cI
	cs = ci
	cQ = cP
	ct = cj
	cu = ck
	cv = cl
	cw = cm
	cx = cn
aI:
	jh = m.G1
	if jh == 0 {
		goto aJ
	}
	bf = ec
aK:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(q == 9) != 0 {
		goto aL
	}
aM:
	jl = m.G1
	if jl == 0 {
		goto aN
	}
	ed = bf
	ee = co
	ef = cp
	eg = cq
	cy = cr
	eR = cJ
	eS = cK
	eh = cs
	eU = cQ
	ei = ct
	ej = cu
	ek = cv
	el = cw
	em = cx
aO:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(q == 10) != 0 {
		goto aP
	}
aQ:
	jR = m.G1
	if jR == 0 {
		goto aR
	}
	et = cy
aS:
	jS = m.G1
	if jS != 0 {
		goto aT
	}
	eu = 2
aU:
	bg = eu
f:
	jT = m.G1
	if jT == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 84
	eZ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j3 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	j4 = *(*int64)(unsafe.Add(a, uint32(c)+44))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kb = *(*float64)(unsafe.Add(a, uint32(c)+56))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = e0
	l = fe
	bn = e1
	J = e2
	j = e3
	ao = e4
	cR = e6
	ap = e7
	cS = e5
	aj = j3
	ak = j4
	aq = e8
	k = kb
	s = e9
	t = fa
	n = fb
	o = fc
	p = fd
	goto s
a:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = F
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = z
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = E
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 84
	m.StepsLeft = b
	return 0
t:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	q = fl
	goto u
v:
	fn = m.G0
	cT = fn + -64
	m.G0 = cT
	Z = base.B2i32(l == 0)
	e = cT
	goto w
x:
	if Z != 0 {
		aA = i
		aB = J
		aC = ao
		aD = Z
		aE = ap
		aL = aj
		aM = ak
		aF = aq
		aP = k
		aG = s
		aH = t
		aI = n
		aJ = o
		aK = p
		goto g
	}
	if l&3 != 0 {
		aA = i
		aB = J
		aC = ao
		aD = Z
		aE = ap
		aL = aj
		aM = ak
		aF = aq
		aP = k
		aG = s
		aH = t
		aI = n
		aJ = o
		aK = p
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l)))
	if fp&31 != 12 {
		aA = i
		aB = J
		aC = ao
		aD = Z
		aE = ap
		aL = aj
		aM = ak
		aF = aq
		aP = k
		aG = s
		aH = t
		aI = n
		aJ = o
		aK = p
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l+16)))
	cV = cU & -2
	bo = cV
	ar = cV
	aQ = cU
	goto y
z:
	as = bo
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = base.B2i32(as == 27866560)
	if as == 27866560 {
		cY = as
		bs = cW
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if bp != 0 {
		as = bp
		goto aW
	}
	bq = bp
	br = cW
	goto A
B:
	m.StepsLeft = b - 1
	Fn5090(m, ar, 27866560)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		u = i
		v = J
		w = bq
		x = ar
		y = aQ
		G = aj
		H = ak
		z = br
		I = k
		A = s
		B = t
		C = n
		D = o
		E = p
		F = 0
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cZ = l + 20
	if aQ&1 == 0 {
		goto aX
	}
	g = cZ
aY:
	bt = g + 8
	cA = *(*int64)(unsafe.Add(a, uint32(bt)))
	fw = *(*int32)(unsafe.Add(a, _consts[22]))
	bh = *(*int64)(unsafe.Add(a, uint32(fw+192)))
	if cA != bh {
		goto aZ
	}
	bu = bt
a0:
	fx = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if fx == 0 {
		eb = i
		ce = J
		cf = g
		cg = ar
		ch = bu
		cH = bh
		cI = cA
		ci = bs
		cP = k
		cj = s
		ck = t
		cl = n
		cm = o
		cn = p
		goto aC
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	fy = *(*int32)(unsafe.Add(a, uint32(g+52)))
	f = g
	P = base.B2i32(c1 < fy)
	aS = bu
	bi = bh
	W = cA
	Q = c1
	goto G
aX:
	fv = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g = fv
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g
	*(*int64)(unsafe.Add(a, uint32(bt))) = bh
	aR = g + 44
	*(*int32)(unsafe.Add(a, uint32(g+48))) = aR
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(g+32))) = c0
	*(*int32)(unsafe.Add(a, uint32(g+40))) = c0
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	*(*int32)(unsafe.Add(a, uint32(aR))) = aR
	bu = aR
	goto a0
H:
	if P != 0 {
		a1 = J
		ab = aS
		goto e
	}
	if J&-3 != 0 {
		ec = i
		co = J
		cp = f
		cq = P
		cr = aS
		cJ = bi
		cK = W
		cs = Q
		cQ = k
		ct = s
		cu = t
		cv = n
		cw = o
		cx = p
		goto aI
	}
	aT = 2
	if j == 1 {
		bg = aT
		goto f
	}
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	c2 = fA & 32
	if c2 == 0 {
		goto a1
	}
	c3 = c2
a2:
	bw = c3
	aU = aT
	goto I
a1:
	fB = base.B2i32(j == 0)
	if j == 0 {
		a1 = fB
		ab = aT
		goto e
	}
	bv = j & 3
	if bv != 0 {
		a1 = bv
		ab = aT
		goto e
	}
	c3 = bv
	goto a2
J:
	aV = 0
	fD = m.G1
	if fD == 2 {
		goto a3
	}
	aa = 1
	aW = j
	c4 = aV
	c5 = aV
	c6 = aV
a4:
	fN = m.G1
	if fN == 2 {
		goto a5
	}
	bx = aV
a6:
	fU = m.G1
	if fU == 0 {
		goto a7
	}
	au = c4
	aX = c5
	aY = c6
a8:
	fW = m.G1
	c8 = 0
	if base.B2i32(fW == c8)|base.B2i32(bx == c8) != 0 {
		goto a9
	}
	av = aX
ba:
	fZ = m.G1
	if fZ != 0 {
		goto bb
	}
	by = base.B2i32(av == 0)
bc:
	f0 = m.G1
	if f0 == 0 {
		goto bd
	}
	da = av
be:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(bx == 1) != 0 {
		goto bf
	}
	bB = aa
bg:
	f6 = m.G1
	if f6 != 0 {
		goto bh
	}
	if bB&-3 != 0 {
		goto bi
	}
	db = 0
bj:
	dc = db
bk:
	dd = dc
bl:
	f7 = m.G1
	if f7 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	di = 1
	gh = m.G1
	if gh == di {
		u = i
		v = bw
		w = f
		x = P
		y = aU
		G = bi
		H = W
		z = Q
		I = k
		A = s
		B = t
		C = n
		D = o
		E = p
		F = di
		goto a
	}
	bC = dh
	goto K
a3:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 20
	fH = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(at)))
	fJ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(at)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(at)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aa = fI
	aW = fM
	c4 = fJ
	c5 = fK
	c6 = fL
	goto a4
j:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = dg
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = aa
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = df
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 20
	dh = 0
	goto i
a5:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	bx = fT
	goto a6
a7:
	fV = m.G0
	R = fV - 32
	m.G0 = R
	c7 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = c7
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 303130
	au = R
	aX = c7
	aY = R + 8
	goto a8
a9:
	m.StepsLeft = b - 1
	fX = Fn10847(m, aX, aa, 140, aY)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		de = aX
		df = aY
		dg = 0
		goto j
	}
	av = fX
	goto ba
bb:
	by = aY
	goto bc
bd:
	if by != 0 {
		a0 = av
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if bz == 0 {
		a0 = bz
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if f1&15 != 1 {
		a0 = aZ
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	if f2 != 3689 {
		a0 = aZ
		goto d
	}
	if aa == aW {
		goto bn
	}
	c9 = 0
bo:
	dd = c9
	goto bl
d:
	*(*int32)(unsafe.Add(a, uint32(au))) = aW
	da = a0
	goto be
bn:
	c9 = 6
	goto bo
bf:
	bA = 1
	m.StepsLeft = b - 1
	f4 = Fn10848(m, aa, 140, bA, au)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == bA {
		de = da
		df = by
		dg = bA
		goto j
	}
	bB = f4
	goto bg
bh:
	dc = bB
	goto bk
bi:
	db = 6
	goto bj
bm:
	m.G0 = au + 32
	dh = dd
	goto i
L:
	dj = bC & -3
	if dj != 0 {
		bg = aU
		goto f
	}
	dk = dj
	goto M
N:
	a2 = base.B2i32(j == 2)
	bj = 0
	goto O
P:
	if a2 != 0 {
		dG = a2
		bO = ab
		O = bj
		cD = W
		an = k
		goto ae
	}
	a3 = base.B2i32(j&1 == 0)
	goto Q
R:
	a4 = j >> 1
	dl = 0
	bD = base.B2i32(dl < a4)
	if bD == dl {
		a5 = bD
		a6 = a4
		bk = W
		bm = k
		X = 0
		goto h
	}
	ew = base.I64_extend_i32_u(a4)
	a5 = bD
	a6 = a4
	bk = ew
	bm = k
	X = ew * 1000000000
	goto h
S:
	dm = 0
	gn = m.G1
	if gn == 2 {
		goto bp
	}
	h = j
	dn = dm
	Y = float64(0)
bq:
	gv = m.G1
	if gv == 2 {
		goto br
	}
	ac = dm
bs:
	gC = m.G1
	if gC != 0 {
		goto bt
	}
	bF = base.B2i32(h == 0)
bu:
	gD = m.G1
	if gD == 0 {
		goto bv
	}
	bG = bF
bw:
	gF = m.G1
	dq = 0
	if base.B2i32(gF == dq)|base.B2i32(ac == dq) != 0 {
		goto bx
	}
by:
	gH = m.G1
	if gH == 0 {
		goto bz
	}
	dr = bG
bA:
	gI = m.G1
	if gI == 0 {
		goto bB
	}
	ad = dr
bC:
	gK = m.G1
	if gK == 0 {
		goto bD
	}
bE:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(ac == 1) != 0 {
		goto bF
	}
	cL = Y
bG:
	gN = m.G1
	if gN == 0 {
		goto bH
	}
	cM = cL
bI:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(ac == 2) != 0 {
		goto bJ
	}
	cN = cM
bK:
	gQ = m.G1
	if gQ == 0 {
		goto bL
	}
	cO = cN
bM:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(ac == 3) != 0 {
		goto bN
	}
bO:
	gT = m.G1
	if gT == 0 {
		goto bP
	}
	eT = cO
bQ:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(ac == 4) != 0 {
		goto bR
	}
	du = h
bS:
	gX = m.G1
	if gX == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g7 = m.G1
	if g7 == 1 {
		u = i
		v = a3
		w = f
		x = P
		y = ab
		G = bj
		H = W
		z = Q
		I = k
		A = s
		B = t
		C = n
		D = o
		E = p
		F = 2
		goto a
	}
	aO = am
	goto T
bp:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 16
	gs = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(bE)))
	kc = *(*float64)(unsafe.Add(a, uint32(bE)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	h = gt
	dn = gu
	Y = kc
	goto bq
c:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = ay
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = h
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = ax
	*(*float64)(unsafe.Add(a, uint32(bH)+8)) = aN
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 16
	am = float64(0)
	goto b
br:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	ac = gB
	goto bs
bt:
	bF = dn
	goto bu
bv:
	if bF == 0 {
		goto bU
	}
bV:
	do = 0
	dp = base.B2i32(h&1 == do)
	if dp == do {
		goto bW
	}
	bG = dp
	goto bw
bU:
	gE = base.B2i32(h&3 == 0)
	if h&3 == 0 {
		dr = gE
		goto bA
	}
	goto bV
bW:
	am = base.F64_convert_i32_s(h >> 1)
	goto b
bx:
	m.StepsLeft = b - 1
	Fn5112(m, h, 25187715)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		ax = bG
		aN = Y
		ay = 0
		goto c
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	gJ = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = gJ&31 - 4
	goto bC
bD:
	switch ad {
	case 0:
		goto bX
	case 1:
		cO = Y
		goto bM
	default:
		eT = Y
		goto bQ
	case 6:
	case 11:
		cM = Y
		goto bI
	}
	goto bE
bX:
	kd = *(*float64)(unsafe.Add(a, uint32(h+12)))
	am = kd
	goto b
bF:
	m.StepsLeft = b - 1
	ke = Fn4247(m, h)
	a = m.M
	b = m.StepsLeft
	ds = 1
	gM = m.G1
	if gM == ds {
		ax = ad
		aN = Y
		ay = ds
		goto c
	}
	cL = ke
	goto bG
bH:
	am = cL
	goto b
bJ:
	m.StepsLeft = b - 1
	kf = Fn7659(m, h)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		ax = ad
		aN = cM
		ay = 2
		goto c
	}
	cN = kf
	goto bK
bL:
	am = cN
	goto b
bN:
	m.StepsLeft = b - 1
	Fn5112(m, h, 25187715)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		ax = ad
		aN = cO
		ay = 3
		goto c
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	dt = 4
	m.StepsLeft = b - 1
	gV = Fn7636(m, h, dt, 25187715, 3505)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		ax = ad
		aN = eT
		ay = dt
		goto c
	}
	du = gV
	goto bS
bT:
	kg = *(*float64)(unsafe.Add(a, uint32(du+12)))
	am = kg
	goto b
U:
	dw = a3
	ey = W
	ez = bj
	goto Z
V:
	cB = 0
	goto W
X:
	ex = -1
	goto Y
aa:
	bI = 0
	ha = m.G1
	if ha == 2 {
		goto bY
	}
	dy = bI
	dz = bI
bZ:
	hh = m.G1
	if hh == 2 {
		goto b0
	}
	bJ = bI
b1:
	ho = m.G1
	if ho == 0 {
		goto b2
	}
	a7 = dy
	K = dz
b3:
	hq = m.G1
	dA = 0
	if base.B2i32(hq == dA)|base.B2i32(bJ == dA) != 0 {
		goto b4
	}
	bL = a7
b5:
	ht = m.G1
	if ht != 0 {
		goto b6
	}
	bM = base.B2i32(bL == 0)
b7:
	hu = m.G1
	if hu == 0 {
		goto b8
	}
	bN = bM
b9:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(bJ == 1) != 0 {
		goto ca
	}
k:
	hx = m.G1
	if hx == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hH = m.G1
	if hH == 1 {
		u = i
		v = a5
		w = f
		x = P
		y = a6
		G = X
		H = bk
		z = Q
		I = bm
		A = s
		B = t
		C = n
		D = o
		E = p
		F = 3
		goto a
	}
	cC = eG
	goto ab
bY:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 8
	he = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(dx)))
	hg = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dy = hg
	dz = hf
	goto bZ
m:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = dD
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = K
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dC
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 8
	eG = 0
	goto l
b0:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	bJ = hn
	goto b1
b2:
	hp = m.G0
	bK = hp - 32
	m.G0 = bK
	a7 = bK + 16
	K = bK
	goto b3
b4:
	m.StepsLeft = b - 1
	hr = Fn12443(m, 28446080, a7)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		dC = a7
		dD = 0
		goto m
	}
	bL = hr
	goto b5
b6:
	bM = bL
	goto b7
b8:
	if bM != 0 {
		goto k
	}
	bN = K + 16
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn10330(m, bN)
	a = m.M
	b = m.StepsLeft
	dB = 1
	hw = m.G1
	if hw == dB {
		dC = bN
		dD = dB
		goto m
	}
	goto k
cb:
	j5 = *(*int64)(unsafe.Add(a, uint32(K)+16))
	eA = 0
	m.StepsLeft = b - 1
	Fn12729(m, K, j5, eA, 1000000000, eA)
	a = m.M
	b = m.StepsLeft
	j6 = int64(*(*int32)(unsafe.Add(a, uint32(K)+24)))
	eB = *(*int64)(unsafe.Add(a, uint32(K)))
	j7 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	m.G0 = K + 32
	eC = j6 + eB
	eD = -1
	if uint64(eC) < uint64(eB) {
		goto cc
	}
	eE = eC
cd:
	if j7 != 0 {
		goto ce
	}
	eF = eE
cf:
	eG = eF
	goto l
cc:
	eE = eD
	goto cd
ce:
	eF = eD
	goto cf
ac:
	bl = X + cC
	hJ = base.B2i32(uint64(bl) < uint64(X))
	if uint64(bl) < uint64(X) {
		goto cg
	}
	eH = bl
ch:
	dF = hJ
	eI = eH
	eJ = bl
	goto ad
cg:
	eH = -1
	goto ch
af:
	dH = f + 20
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = f + 52
	hL = *(*int32)(unsafe.Add(a, uint32(dJ)))
	a8 = base.B2i32(dI < hL)
	bP = dI
	S = dJ
	T = dH
	goto ag
ah:
	if a8 != 0 {
		b5 = i
		b6 = a8
		b7 = bP
		b8 = bO
		cG = cD
		b9 = Q
		ca = n
		cb = o
		cc = p
		goto aw
	}
	dK = 28
	U = f + 48
	V = f + 40
	N = e + dK
	ae = f + 44
	af = i + dK
	ag = i + 24
	goto ai
ak:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if hO&2 != 0 {
		ed = U
		ee = V
		ef = f
		eg = bQ
		cy = N
		eR = O
		eS = al
		eh = bR
		eU = an
		ei = S
		ej = T
		ek = ae
		el = af
		em = ag
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	hP = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hP
	dL = *(*int32)(unsafe.Add(a, uint32(ag)))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = f
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = N
	hR = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = hR + 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dN
	*(*int32)(unsafe.Add(a, uint32(U))) = N
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = O
	if int32(uint32(hQ)>>3)&1 != 0 {
		goto ci
	}
	dO = dL
cj:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dO
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j
	dP = e + 16
	a9 = dP
	az = dP
	goto al
ci:
	dO = dM
	goto cj
am:
	bS = 0
	hT = m.G1
	if hT == 2 {
		goto ck
	}
	bT = 4692
	bU = az
	bV = 4694
	ba = a9
	dQ = bS
	dR = bS
cl:
	h4 = m.G1
	if h4 == 2 {
		goto cm
	}
	dS = bS
cn:
	ib = m.G1
	if ib == 0 {
		goto co
	}
	bX = dQ
	bY = dR
cp:
	id = m.G1
	dU = 0
	if base.B2i32(id == dU)|base.B2i32(dS == dU) != 0 {
		goto cq
	}
	dV = ba
cr:
	ih = m.G1
	if ih == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ir = m.G1
	if ir == 1 {
		u = U
		v = V
		w = f
		x = a9
		y = N
		G = O
		H = al
		z = az
		I = an
		A = S
		B = T
		C = ae
		D = af
		E = ag
		F = 4
		goto a
	}
	bb = dW
	goto an
ck:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 24
	hX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(ah)))
	hZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	bT = hY
	bU = hZ
	bV = h0
	ba = h1
	dQ = h3
	dR = h2
	goto cl
ct:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = 0
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bT
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = bX
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 24
	dW = 0
	goto n
cm:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	dS = ia
	goto cn
co:
	ic = m.G0
	bW = ic - 16
	m.G0 = bW
	m.StepsLeft = b - 1
	dT = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dT
	bX = dT
	bY = bW
	goto cp
cq:
	m.StepsLeft = b - 1
	ie = Fn5267(m, bX, bT, bU, bV, ba)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto ct
	}
	dV = ie
	goto cr
cs:
	m.G0 = bY + 16
	dW = dV
	goto n
ao:
	dX = bb
	goto ap
aq:
	dY = is
	goto ar
as:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(q == 5) != 0 {
		goto cu
	}
	cE = al
cv:
	i3 = m.G1
	if base.B2i32(i3 == 0)&base.B2i32(uint64(O) <= uint64(cE)) != 0 {
		et = N
		goto aS
	}
	cF = cE
	goto at
cu:
	bZ = 0
	iv = m.G1
	if iv == 2 {
		goto cw
	}
	d0 = bZ
	d1 = bZ
cx:
	iC = m.G1
	if iC == 2 {
		goto cy
	}
	b0 = bZ
cz:
	iJ = m.G1
	if iJ == 0 {
		goto cA
	}
	bc = d0
	L = d1
cB:
	iL = m.G1
	d2 = 0
	if base.B2i32(iL == d2)|base.B2i32(b0 == d2) != 0 {
		goto cC
	}
	b2 = bc
cD:
	iO = m.G1
	if iO != 0 {
		goto cE
	}
	b3 = base.B2i32(b2 == 0)
cF:
	iP = m.G1
	if iP == 0 {
		goto cG
	}
	b4 = b3
cH:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(b0 == 1) != 0 {
		goto cI
	}
o:
	iS = m.G1
	if iS == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i2 = m.G1
	if i2 == 1 {
		u = U
		v = V
		w = f
		x = bb
		y = N
		G = O
		H = al
		z = az
		I = an
		A = S
		B = T
		C = ae
		D = af
		E = ag
		F = 5
		goto a
	}
	cE = eQ
	goto cv
cw:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 8
	iz = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(dZ)))
	iB = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	d0 = iB
	d1 = iA
	goto cx
q:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = d5
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = L
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = d4
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 8
	eQ = 0
	goto p
cy:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	b0 = iI
	goto cz
cA:
	iK = m.G0
	b1 = iK - 32
	m.G0 = b1
	bc = b1 + 16
	L = b1
	goto cB
cC:
	m.StepsLeft = b - 1
	iM = Fn12443(m, 28446080, bc)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		d4 = bc
		d5 = 0
		goto q
	}
	b2 = iM
	goto cD
cE:
	b3 = b2
	goto cF
cG:
	if b3 != 0 {
		goto o
	}
	b4 = L + 16
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn10330(m, b4)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	iR = m.G1
	if iR == d3 {
		d4 = b4
		d5 = d3
		goto q
	}
	goto o
cJ:
	j8 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	eK = 0
	m.StepsLeft = b - 1
	Fn12729(m, L, j8, eK, 1000000000, eK)
	a = m.M
	b = m.StepsLeft
	j9 = int64(*(*int32)(unsafe.Add(a, uint32(L)+24)))
	eL = *(*int64)(unsafe.Add(a, uint32(L)))
	ka = *(*int64)(unsafe.Add(a, uint32(L)+8))
	m.G0 = L + 32
	eM = j9 + eL
	eN = -1
	if uint64(eM) < uint64(eL) {
		goto cK
	}
	eO = eM
cL:
	if ka != 0 {
		goto cM
	}
	eP = eO
cN:
	eQ = eP
	goto p
cK:
	eO = eN
	goto cL
cM:
	eP = eN
	goto cN
au:
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	d8 = base.B2i32(d7 <= bd)
	if d7 <= bd {
		bQ = d8
		al = cF
		bR = bd
		goto aj
	}
	d9 = d8
	ea = bd
	goto av
ax:
	m.StepsLeft = b - 1
	i6 = Fn10103(m, l, f, bn)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		u = b5
		v = b6
		w = f
		x = b7
		y = b8
		G = O
		H = cG
		z = b9
		I = an
		A = S
		B = T
		C = ca
		D = cb
		E = cc
		F = 6
		goto a
	}
	cd = i6
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5091(m, l, 25257572)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		u = aA
		v = aB
		w = aC
		x = aD
		y = aE
		G = aL
		H = aM
		z = aF
		I = aP
		A = aG
		B = aH
		C = aI
		D = aJ
		E = aK
		F = 7
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	jd = *(*int32)(unsafe.Add(a, _consts[23]))
	be = jd
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5050(m, be, 25285955, e)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		u = be
		v = ce
		w = cf
		x = cg
		y = ch
		G = cH
		H = cI
		z = ci
		I = cP
		A = cj
		B = ck
		C = cl
		D = cm
		E = cn
		F = 8
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	ji = *(*int32)(unsafe.Add(a, _consts[65]))
	bf = ji
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5050(m, bf, 25239074, 0)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		u = bf
		v = co
		w = cp
		x = cq
		y = cr
		G = cJ
		H = cK
		z = cs
		I = cQ
		A = ct
		B = cu
		C = cv
		D = cw
		E = cx
		F = 9
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	en = 0
	jn = m.G1
	if jn == 2 {
		goto cO
	}
	eo = en
cP:
	ju = m.G1
	if ju == 2 {
		goto cQ
	}
	ep = en
cR:
	jB = m.G1
	if jB == 0 {
		goto cS
	}
	cz = eo
cT:
	jD = m.G1
	eq = 0
	if base.B2i32(jD == eq)|base.B2i32(ep == eq) != 0 {
		goto cU
	}
cV:
	jF = m.G1
	if jF == 0 {
		goto cW
	}
cX:
	jQ = m.G1
	if jQ == 1 {
		u = ed
		v = ee
		w = ef
		x = eg
		y = cy
		G = eR
		H = eS
		z = eh
		I = eU
		A = ei
		B = ej
		C = ek
		D = el
		E = em
		F = 10
		goto a
	}
	goto aQ
cO:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	eo = jt
	goto cP
cY:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = er
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	es = 4
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + es
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = cz
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + es
	goto cX
cQ:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	ep = jA
	goto cR
cS:
	jC = *(*int32)(unsafe.Add(a, _consts[66]))
	cz = jC
	goto cT
cU:
	er = 0
	m.StepsLeft = b - 1
	Fn5050(m, cz, 25288910, er)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		goto cY
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	eu = et
	goto aU
aV:
	m.G0 = e - -64
	m.StepsLeft = b
	return bg
}
func Fn11185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aV, aW, aX, aY, aZ, j, a0, a1, a2, a3, a4, a5, c, h, n int32
	var F, o, G, a6, a7, a8, a9, ba, bb, bc, p, bd, W, H, be, bf int32
	var bg, bh, bi, X, bj, bk, Y, Z, bl, bm, bn, bo, bp, bq, br, aa int32
	var bs, bt, ab, bu, t, u, bv, bw, ac, v, bx, ad, by, bz, ae, I int32
	var bA, bB, bC, bD, bE, bF, bG, af, bH, bI, bJ, ag, bK, q, bL, J int32
	var K, bM, ah, bN, bO, bP, bQ, bR, ai, bS, bT, i, L, bU, bV, bW int32
	var bX, bY, bZ, b0, N, b1, aj, ak, b2, b3, d, b4, al, b5, am, O int32
	var b6, b7, P, an, g, Q, ao, b8, ap, b9, ca, aq, ar, as, cb, cc int32
	var cd, ce, cf, cg, at, ch, ci, cj, au, ck, cl, av, R, cm, aw, S int32
	var w, k, cn, co, cp, e, cq, x, f, ax, T, U, ay, az, aA, aB int32
	var aC, aD, aE, cr, y, cs, aF, ct, z, aG, r, aH, cu, cv, cw, cx int32
	var cy, cz, aI, aJ, aK, cA, aL, cB, cC, cD, cE, cF, cG, cH, aM, cI int32
	var cJ, cK, cL, cM, cN, cO, aN, cP, cQ, aO, aP, V, cR, aQ, aR, cS int32
	var cT, cU, cV, cW, cX, cY, aS, cZ, c0, c1, c2, c3, c4, c5, A, B int32
	var C, D, E, c6, c7, c8, c9, da, db, l, dc, dd, de int32
	var aT, aU, df int64
	s = 0
	aV = m.G1
	if aV == 2 {
		goto f
	}
	c = l0
	h = l1
	n = l2
	F = s
	o = s
	G = s
g:
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	p = s
i:
	bd = m.G1
	W = 0
	if base.B2i32(bd == W)|base.B2i32(p == W) != 0 {
		goto j
	}
	q = G
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	K = F
m:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
o:
	cl = m.G1
	if cl == 0 {
		goto p
	}
	R = K
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	S = h
	w = R
	k = o
s:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 2) != 0 {
		goto t
	}
	e = S
u:
	cq = m.G1
	if cq == 0 {
		goto v
	}
	aB = w
w:
	aC = e
	aD = aB
	aE = k
x:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	aI = aC
	aJ = aD
	aK = aE
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(p == 3) != 0 {
		goto A
	}
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
	m.StepsLeft = b
	return
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = a0
	h = a5
	n = a1
	F = a2
	o = a3
	G = a4
	goto g
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = E
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = D
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	m.StepsLeft = b
	return
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	p = bc
	goto i
j:
	H = 0
	be = m.G1
	if be == 2 {
		goto D
	}
	Y = H
	Z = H
E:
	bl = m.G1
	if bl == 2 {
		goto F
	}
	aa = H
G:
	bs = m.G1
	if bs == 0 {
		goto H
	}
	t = Y
	u = Z
I:
	bv = m.G1
	if bv == 0 {
		goto J
	}
	v = t
K:
	bx = m.G1
	ad = 0
	if base.B2i32(bx == ad)|base.B2i32(aa == ad) != 0 {
		goto L
	}
	ae = v
M:
	I = ae
b:
	bA = m.G1
	if bA == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		A = h
		B = F
		C = o
		D = G
		E = 0
		goto a
	}
	q = ag
	goto k
D:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(X)))
	bk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bj
	Z = bk
	goto E
O:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(af))) = v
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = u
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	ag = 0
	goto c
F:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aa = br
	goto G
H:
	bt = m.G0
	ab = bt - 16
	m.G0 = ab
	bu = *(*int32)(unsafe.Add(a, _consts[67]))
	t = bu
	u = ab
	goto I
J:
	if t == 0 {
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, _consts[68]))
	if bw == 0 {
		I = t
		goto b
	}
	m.StepsLeft = b - 1
	ac = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ac
	v = ac
	goto K
P:
	I = 28490624
	goto b
L:
	m.StepsLeft = b - 1
	by = Fn11161(m, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto O
	}
	ae = by
	goto M
N:
	m.G0 = u + 16
	ag = I
	goto c
l:
	J = c + 212
	*(*int32)(unsafe.Add(a, uint32(c+216))) = J
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	*(*int32)(unsafe.Add(a, uint32(J))) = J
	K = c + 188
	goto m
n:
	ah = 0
	bN = m.G1
	if bN == 2 {
		goto Q
	}
	i = c
	L = ah
R:
	bU = m.G1
	if bU == 2 {
		goto S
	}
	N = ah
T:
	b1 = m.G1
	aj = 0
	if base.B2i32(b1 == aj)|base.B2i32(N == aj) != 0 {
		goto U
	}
	d = L
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	ao = i
X:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(N == 1) != 0 {
		goto Y
	}
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
d:
	au = 1
	ck = m.G1
	if ck == au {
		A = h
		B = K
		C = o
		D = q
		E = au
		goto a
	}
	goto o
Q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ai)))
	bT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i = bS
	L = bT
	goto R
e:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = as
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	goto d
S:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	N = b0
	goto T
U:
	ak = 1
	m.StepsLeft = b - 1
	b2 = Fn5628(m, ak, 262448)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == ak {
		aq = i
		ar = L
		as = 0
		goto e
	}
	d = b2
	goto V
W:
	al = 12
	b5 = *(*int32)(unsafe.Add(a, uint32(i+al)))
	am = b5 + 280
	aT = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(am))) = aT + 1
	O = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = aT
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))))
	b7 = b6&228 | 9
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = d
	P = 0
	m.StepsLeft = b - 1
	Fn12365(m, d+196840, P, P, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i+240))) = d
	an = d + 48
	*(*int32)(unsafe.Add(a, uint32(i+24))) = an
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = uint8(O)
	m.StepsLeft = b - 1
	g = Fn5820(m, O, al)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		ao = g
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	m.StepsLeft = b - 1
	Fn10047(m, 28499192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[31]))
	if Q != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[31])) = g
	*(*int32)(unsafe.Add(a, uint32(g+8))) = Q
	m.StepsLeft = b - 1
	Fn10048(m, 28499192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = g
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = g
	goto ac
Y:
	m.StepsLeft = b - 1
	Fn5601(m)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b9 = m.G1
	if b9 == ap {
		aq = ao
		ar = d
		as = ap
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	av = c + 244
	*(*int64)(unsafe.Add(a, uint32(av))) = 4294967298
	R = av
	goto q
r:
	if h != 0 {
		aC = h
		aD = R
		aE = o
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	S = n + 4840
	w = aw
	k = int32(uint32(aw) >> 2)
	goto s
t:
	m.StepsLeft = b - 1
	co = Fn5713(m, k, 4)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		A = S
		B = w
		C = k
		D = q
		E = 2
		goto a
	}
	e = co
	goto u
v:
	x = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	f = w&-4 + e
	*(*int32)(unsafe.Add(a, uint32(x+8))) = f
	*(*int32)(unsafe.Add(a, uint32(x+4))) = k
	ax = 28
	T = f - ax
	if uint32(T) <= uint32(e+ax) {
		aI = e
		aJ = f
		aK = k
		goto z
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = aU
	U = 8
	ay = e + U
	*(*int32)(unsafe.Add(a, uint32(ay))) = 2040070307
	*(*int64)(unsafe.Add(a, uint32(f-U))) = aU
	az = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	aA = 12
	*(*int32)(unsafe.Add(a, uint32(f-aA))) = ay
	*(*int32)(unsafe.Add(a, uint32(f-20))) = az
	*(*int32)(unsafe.Add(a, uint32(f-24))) = e + aA
	*(*int32)(unsafe.Add(a, uint32(f-16))) = 2
	*(*int32)(unsafe.Add(a, uint32(x+U))) = T
	aB = f
	goto w
y:
	y = c + 160
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aF = 252
	ct = cs & aF
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ct)
	z = 2
	*(*int32)(unsafe.Add(a, uint32(c+aF))) = z
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c+156))) = aG
	*(*int32)(unsafe.Add(a, uint32(c+144))) = z
	*(*int32)(unsafe.Add(a, uint32(c+176))) = 10
	r = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(r+76))) = z
	*(*int32)(unsafe.Add(a, uint32(r+68))) = aG
	*(*int32)(unsafe.Add(a, uint32(r+60))) = z
	*(*int64)(unsafe.Add(a, uint32(r+52))) = 8589934594
	aH = 8
	cu = *(*int32)(unsafe.Add(a, uint32(q+aH)))
	*(*int32)(unsafe.Add(a, uint32(c+152))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	df = *(*int64)(unsafe.Add(a, uint32(cv+aH)))
	*(*int64)(unsafe.Add(a, uint32(r+40))) = df
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(n+200))))
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(c+260))) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cz = cy&191 | cw<<4&64
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cz)
	m.StepsLeft = b
	return
A:
	aL = 0
	cB = m.G1
	if cB == 2 {
		goto ad
	}
	aM = aL
ae:
	cI = m.G1
	if cI == 2 {
		goto af
	}
	aN = aL
ag:
	cP = m.G1
	if cP == 0 {
		goto ah
	}
	V = aM
ai:
	cR = m.G1
	aQ = 0
	if base.B2i32(cR == aQ)|base.B2i32(aN == aQ) != 0 {
		goto aj
	}
ak:
	cT = m.G1
	if cT == 0 {
		goto al
	}
am:
	c4 = m.G1
	if c4 == 1 {
		A = aI
		B = aJ
		C = aK
		D = q
		E = 3
		goto a
	}
	goto B
ad:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aM = cH
	goto ae
an:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + aS
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = V
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + aS
	goto am
af:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aN = cO
	goto ag
ah:
	cQ = m.G0
	aO = cQ - 16
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	V = aP
	goto ai
aj:
	aR = 1
	m.StepsLeft = b - 1
	Fn10806(m, V, aR)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == aR {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12039(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, c3, c4, c5, c6, c7, e, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, b, P, bF, bG, aL, aM, ae, aN, bH, bI, Q, bJ int32
	var R, dl, dm, dn, do, dp, dq, dr, k, ds, dt, af, du, bK, aO, dv int32
	var bL, dw, bM, X, bN, dx, dy, ag, aP, ah, ai, dz, aj, aQ, bO, bP int32
	var bQ, bR, aR, d, C, I, o, aS, dA, bS, dB, dC, bT, dD, bU, aT int32
	var Y, i, dE, dF, bV, bW, bX, bY, ak, J, K, S, dG, bZ, al, dH int32
	var b0, dI, dJ, b1, dK, b2, b3, aU, am, dL, b4, b5, b6, an, aV, Z int32
	var dM, b7, dN, dO, aa, dP, aW, dQ, ab, ac, dR, b8, b9, ca, ao, ap int32
	var aq, dS, ar, as, at, au, dT, dU, dV, dW, aX, aY, cb, cc, cd, ce int32
	var aZ, a0, cf, a1, cg, a2, a3, a4, dX, ch, ci, cj, av, ck, cl, cm int32
	var cn, co, dY, cp, cq, dZ, cr, cs, ct, cu, ad, cv, T, cw, a5, D int32
	var E, a6, d0, cx, d1, cy, cz, d2, aw, ax, U, F, G, H, d3, L int32
	var d4, d5, d6, d7, d8, l, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ay, a7, a8, a9, ba, bb, bc, bd, be, bf, cA, ek, el, em, en int32
	var eo, ep, eq, cB, er, cC, N, cD, es, et, bg, cE, cF, az, eu, cG int32
	var ev, ew, cH, j, ex, ey, ez, eA, eB, eC, eD, eE, n, eF, eG, eH int32
	var cI, eI, f, eJ, aA, eK, cJ, eL, eM, eN, aB, eO, cK, eP, aC, aD int32
	var aE, aF, eQ, eR, eS, cL, bh, cM, eT, cN, bi, bj, bk, bl, eU, eV int32
	var eW, bm, bn, eX, bo, bp, bq, br, bs, bt, bu, bv, eY, cO, eZ, e0 int32
	var e1, e2, e3, e4, e5, cP, e6, e7, e8, e9, fa, fb, fc, cQ, fd, fe int32
	var V, bw, ff, cR, fg, fh, fi, fj, fk, fl, fm, fn, cS, fo, fp, fq int32
	var fr, fs, ft, fu, bx, aG, by, aH, aI, fv, bz, cT, fw, bA, bB, bC int32
	var cU, fx, cV, fy, fz, fA, fB, fC, aJ, fD, fE, fF, fG, bD, O, W int32
	var cW, fH, fI, fJ, fK, fL, fM, fN, cX, fO, cY, bE, fP, cZ, fQ, fR int32
	var fS, c0, c1, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, aK, f4 int32
	var f5, f6, f7, f8, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, f9, ga, gb, gc, gd, ge, g, gf, gg, gh int32
	var gi, gj, gk, gl, c2, gm, gn, gp, gq, gr int64
	_, _ = dz, fg
	h = 0
	c3 = m.G1
	if c3 == 2 {
		goto i
	}
	b = l0
	P = l1
	bF = h
	bG = h
	aL = h
	aM = h
	ae = h
	aN = h
	bH = h
	bI = h
	Q = h
	bJ = h
	R = h
j:
	dl = m.G1
	if dl == 2 {
		goto k
	}
	k = h
l:
	ds = m.G1
	if ds == 0 {
		goto m
	}
	aR = bF
	d = bG
	C = aM
	I = bH
	o = bI
	aS = bJ
n:
	dA = m.G1
	bS = 0
	if base.B2i32(dA == bS)|base.B2i32(k == bS) != 0 {
		goto o
	}
p:
	dC = m.G1
	if dC == 0 {
		goto q
	}
	aT = aR
	Y = aL
	i = aS
r:
	dE = m.G1
	if dE == 0 {
		goto s
	}
	ak = aT
	J = Y
	K = ae
	S = aN
t:
	dG = m.G1
	if dG == 0 {
		goto u
	}
	al = ak
v:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
x:
	dJ = m.G1
	if dJ == 0 {
		goto y
	}
	b2 = al
	b3 = S
z:
	aU = b2
	am = b3
d:
	dL = m.G1
	if dL == 0 {
		goto A
	}
	an = P
	aV = aU
	Z = am
B:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	aa = J
D:
	dP = m.G1
	if dP == 0 {
		goto E
	}
	ar = an
	as = aV
	at = C
	au = K
F:
	dT = m.G1
	if dT == 0 {
		goto G
	}
H:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
e:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	cc = ar
	cd = I
	ce = Q
K:
	aZ = cc
	a0 = as
	cf = aa
	a1 = at
	cg = au
	a2 = Z
	a3 = cd
	a4 = ce
L:
	dX = m.G1
	if dX == 0 {
		goto M
	}
	ci = aZ
	cj = a0
	av = cf
	ck = a1
	cl = cg
	cm = a2
	cn = a3
	co = a4
N:
	dY = m.G1
	if dY == 0 {
		goto O
	}
	cr = cj
	cs = ck
	ct = cl
	cu = co
P:
	ad = ci
	cv = cr
	T = av
	cw = cs
	a5 = ct
	D = cm
	E = cn
	a6 = cu
Q:
	d0 = m.G1
	if d0 == 0 {
		goto R
	}
	aw = ad
	ax = cv
	U = cw
	F = a5
	G = a6
	H = R
S:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(k == 4) != 0 {
		goto T
	}
	f = aw
U:
	eJ = m.G1
	if eJ != 0 {
		goto V
	}
	aA = D & 65535
W:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
Y:
	eM = m.G1
	if eM == 0 {
		goto Z
	}
	aB = aA
aa:
	eO = m.G1
	if eO == 0 {
		goto ab
	}
	aC = aB
	aD = T
	aE = U
	aF = o
ac:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(k == 6) != 0 {
		goto ad
	}
ae:
	eS = m.G1
	if eS == 0 {
		goto af
	}
	bi = aC
	bj = aD
	bk = aE
	bl = aF
ag:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(k == 7) != 0 {
		goto ah
	}
ai:
	eW = m.G1
	if eW == 0 {
		goto aj
	}
	br = bi
	bs = bj
	bt = bk
	bu = E
	bv = bl
ak:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(k == 8) != 0 {
		goto al
	}
am:
	fu = m.G1
	if fu == 0 {
		goto an
	}
	bx = br
	aG = bs
	by = bt
	aH = bu
	aI = bv
f:
	fv = m.G1
	if fv == 0 {
		goto ao
	}
	bA = b
	bB = bx
	bC = by
	cU = D
ap:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(k == 9) != 0 {
		goto aq
	}
ar:
	f8 = m.G1
	if f8 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 52
	c7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = *(*int32)(unsafe.Add(a, uint32(e)+12))
	db = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	de = *(*int32)(unsafe.Add(a, uint32(e)+28))
	df = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+40))
	di = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = c8
	P = dk
	bF = c9
	bG = da
	aL = db
	aM = dc
	ae = dd
	aN = de
	bH = df
	bI = dg
	Q = dh
	bJ = di
	R = dj
	goto j
a:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = B
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = A
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 52
	m.StepsLeft = c
	return 0
k:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	k = dr
	goto l
m:
	dt = m.G0
	af = dt - 80
	m.G0 = af
	du = *(*int32)(unsafe.Add(a, uint32(b+204)))
	*(*int32)(unsafe.Add(a, uint32(af)+48)) = du
	bK = b + 196
	gi = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(af)+40)) = gi
	aO = b + 380
	dv = *(*int32)(unsafe.Add(a, uint32(b+212)))
	if dv == 0 {
		goto at
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b+200)))
	bM = *(*int32)(unsafe.Add(a, uint32(b+172)))
	X = dw - bM
	bN = 0
	dx = *(*int32)(unsafe.Add(a, uint32(aO)))
	dy = *(*int32)(unsafe.Add(a, uint32(b+388)))
	ag = bN
	aP = dx - 1
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ah = int32(uint32(aP-ag)>>1) + ag
	ai = *(*int32)(unsafe.Add(a, uint32(dy+ah<<2)))
	if ai == X {
		bO = ah
		goto av
	}
	dz = base.B2i32(uint32(ai) < uint32(X))
	if uint32(ai) < uint32(X) {
		goto aw
	}
	aj = ag
ax:
	if uint32(ai) < uint32(X) {
		goto ay
	}
	aQ = ah - 1
az:
	if uint32(aj) <= uint32(aQ) {
		ag = aj
		aP = aQ
		goto au
	}
	bO = aj - 1
av:
	bP = X
	bQ = bM
	bR = bN + bO
aA:
	aR = bP
	d = af
	C = bQ
	I = bK
	o = bR
	aS = aO
	goto n
at:
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	bP = bL
	bQ = aM
	bR = bL - 1
	goto aA
aw:
	aj = ah + 1
	goto ax
ay:
	aQ = aP
	goto az
o:
	m.StepsLeft = c - 1
	Fn11950(m, b)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		p = b
		q = P
		r = aR
		s = aL
		t = C
		u = ae
		v = aN
		w = I
		x = o
		y = Q
		z = aS
		A = R
		B = 0
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	bT = b + 460
	dD = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = d + 24
	bU = *(*int32)(unsafe.Add(a, uint32(b+196)))
	aT = base.B2i32(12 < uint32(bU))
	Y = bU
	i = dD
	goto r
s:
	if aT != 0 {
		goto aB
	}
	dF = base.B2i32(int32(1)<<(uint(Y)%32)&5760 == 0)
	if int32(1)<<(uint(Y)%32)&5760 != 0 {
		bV = *(*int32)(unsafe.Add(a, uint32(d)+44))
		bW = *(*int32)(unsafe.Add(a, uint32(b+172)))
		aZ = bV - bW
		a0 = dF
		cf = Y
		a1 = C
		cg = ae
		a2 = P + 1
		a3 = bV
		a4 = bW
		goto L
	}
aB:
	bX = b + 96
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ak = base.B2i32(bY == 0)
	J = b + 88
	K = bX
	S = bY
	goto t
u:
	if ak != 0 {
		aU = ak
		am = S
		goto d
	}
	bZ = S & 63
	if bZ != 0 {
		aU = bZ
		am = S
		goto d
	}
	al = b + 16
	goto v
w:
	m.StepsLeft = c - 1
	Fn11943(m, al, J)
	a = m.M
	c = m.StepsLeft
	b0 = 1
	dI = m.G1
	if dI == b0 {
		p = b
		q = P
		r = al
		s = J
		t = C
		u = K
		v = S
		w = I
		x = o
		y = Q
		z = i
		A = R
		B = b0
		goto a
	}
	goto x
y:
	b1 = b + 96
	dK = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = b1
	b3 = dK
	goto z
A:
	b4 = 1
	b5 = am + b4
	*(*int32)(unsafe.Add(a, uint32(K))) = b5
	gj = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = gj << 1
	b6 = P + b4
	an = b6 & 65535
	aV = b5
	Z = b6
	goto B
C:
	b7 = 1
	m.StepsLeft = c - 1
	dN = Fn11951(m, b, b7, an)
	a = m.M
	c = m.StepsLeft
	dO = m.G1
	if dO == b7 {
		p = b
		q = an
		r = aV
		s = J
		t = C
		u = K
		v = Z
		w = I
		x = o
		y = Q
		z = i
		A = R
		B = 2
		goto a
	}
	aa = dN
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	dQ = base.B2i32(aW == 0)
	if aW == 0 {
		ao = dQ
		ap = C
		aq = K
		goto b
	}
	ab = aW - 1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ab
	ac = b + 88
	gk = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = int64(uint64(gk) >> 1)
	dR = base.B2i32(ab == 0)
	if ab == 0 {
		ao = dR
		ap = C
		aq = ac
		goto b
	}
	b8 = ab & 63
	if b8 != 0 {
		ao = b8
		ap = C
		aq = ac
		goto b
	}
	b9 = b + 88
	ca = *(*int32)(unsafe.Add(a, uint32(b+104)))
	gl = *(*int64)(unsafe.Add(a, uint32(ca+int32(uint32(ab)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(b9))) = gl
	ao = b9
	ap = ca
	aq = ac
b:
	dS = *(*int32)(unsafe.Add(a, uint32(I)))
	ar = dS - 15
	as = ao
	at = ap
	au = aq
	goto F
G:
	switch ar {
	case 0, 4:
	default:
		goto e
	}
	goto H
I:
	m.StepsLeft = c - 1
	Fn11950(m, b)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		p = b
		q = ar
		r = as
		s = aa
		t = at
		u = au
		v = Z
		w = I
		x = o
		y = Q
		z = i
		A = R
		B = 3
		goto a
	}
	goto e
J:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(b+172)))
	cb = aX - aY
	if aa != 0 {
		ci = cb
		cj = as
		av = aa
		ck = at
		cl = au
		cm = Z
		cn = aX
		co = aY
		goto N
	}
	cc = cb
	cd = aX
	ce = aY
	goto K
M:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ad = aZ
	cv = a0
	T = 0
	cw = a1
	a5 = ch
	D = a2
	E = a3
	a6 = ch - a4
	goto Q
O:
	cp = *(*int32)(unsafe.Add(a, uint32(av+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(av+8)))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cr = cp
	cs = cq
	ct = dZ
	cu = cp + cq
	goto P
R:
	cx = b + 28
	d1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = a6 - ad
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ad
	cz = a5 - E
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cz
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = c2
	d2 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = c2
	gm = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gn
	aw = d2
	ax = cy
	U = d + 40
	F = cz
	G = d + 16
	H = d + 8
	goto S
T:
	L = 0
	d4 = m.G1
	if d4 == 2 {
		goto aC
	}
	ay = aw
	a7 = ax
	a8 = L
	a9 = G
	ba = H
	bb = T
	bc = L
	bd = L
	be = L
	bf = d
	cA = L
aD:
	ek = m.G1
	if ek == 2 {
		goto aE
	}
	cB = L
aF:
	er = m.G1
	if er == 0 {
		goto aG
	}
	N = cA
	cD = L
aH:
	es = m.G1
	if es == 0 {
		goto aI
	}
aJ:
	eu = m.G1
	cG = 0
	if base.B2i32(eu == cG)|base.B2i32(cB == cG) != 0 {
		goto aK
	}
	cH = N
aL:
	j = cH
aM:
	ex = m.G1
	if ex == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eI = m.G1
	if eI == 1 {
		p = b
		q = aw
		r = ax
		s = T
		t = U
		u = F
		v = D
		w = E
		x = o
		y = G
		z = i
		A = H
		B = 4
		goto a
	}
	f = cI
	goto U
aC:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 44
	d8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ea = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(l)+28))
	eg = *(*int32)(unsafe.Add(a, uint32(l)+32))
	eh = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+40))
	ej = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = d9
	a7 = ej
	a8 = ea
	a9 = eb
	ba = ec
	bb = ed
	bc = ee
	bd = ef
	be = eg
	bf = eh
	cA = ei
	goto aD
aO:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = N
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 44
	cI = 0
	goto g
aE:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	cB = eq
	goto aF
aG:
	cC = *(*int32)(unsafe.Add(a, uint32(ay)))
	N = cC
	cD = base.B2i32(cC == 0)
	goto aH
aI:
	if cD != 0 {
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cE = et - bg
	cF = N + bg
	az = (-12 - cF) & 3
	if uint32(cE) < uint32(az) {
		goto h
	}
	if !(uint32(cE-az) < 48) {
		*(*int32)(unsafe.Add(a, uint32(N+8))) = az + bg + 48
		j = az + (cF + 12)
		goto aM
	}
h:
	goto aJ
aK:
	m.StepsLeft = c - 1
	ev = Fn11579(m, ay, 48, 4)
	a = m.M
	c = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto aO
	}
	cH = ev
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = be
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = bd
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bc
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a7
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(a8)
	ey = 11
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ey)
	gp = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = gr
	cI = j
	goto g
V:
	aA = ax
	goto W
X:
	cJ = 1
	m.StepsLeft = c - 1
	Fn12130(m, b, o, U, f, cJ, aA)
	a = m.M
	c = m.StepsLeft
	eL = m.G1
	if eL == cJ {
		p = b
		q = f
		r = aA
		s = T
		t = U
		u = F
		v = D
		w = E
		x = o
		y = G
		z = i
		A = H
		B = 5
		goto a
	}
	goto Y
Z:
	eN = *(*int32)(unsafe.Add(a, uint32(b+196)))
	aB = base.B2i32(eN == 9)
	goto aa
ab:
	if aB != 0 {
		bi = aB
		bj = T
		bk = U
		bl = o
		goto ag
	}
	cK = b + 172
	eP = *(*int32)(unsafe.Add(a, uint32(cK)))
	aC = b + 4
	aD = E - eP
	aE = b + 276
	aF = cK
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn11645(m, aC, aE, aD, F, 31)
	a = m.M
	c = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		p = b
		q = f
		r = aC
		s = aD
		t = aE
		u = F
		v = D
		w = E
		x = aF
		y = G
		z = i
		A = H
		B = 6
		goto a
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	cL = b + 192
	bh = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = bh
	cM = *(*int32)(unsafe.Add(a, uint32(aF)))
	eT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cN = cM + eT
	bx = cN
	aG = bh
	by = cL
	aH = cM
	aI = bh - cN
	goto f
ah:
	m.StepsLeft = c - 1
	Fn11950(m, b)
	a = m.M
	c = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		p = b
		q = f
		r = bi
		s = bj
		t = bk
		u = F
		v = D
		w = E
		x = bl
		y = G
		z = i
		A = H
		B = 7
		goto a
	}
	goto ai
aj:
	bm = *(*int32)(unsafe.Add(a, uint32(b+192)))
	bn = *(*int32)(unsafe.Add(a, uint32(b+172)))
	eX = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bo = bn + eX
	bp = bm - bo
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(b+184)))
	switch bq {
	case 0, 9:
		bx = bq
		aG = bm
		by = bo
		aH = bn
		aI = bp
		goto f
	default:
	}
	br = bq
	bs = bm
	bt = bo
	bu = bn
	bv = bp
	goto ak
al:
	cO = 0
	eZ = m.G1
	if eZ == 2 {
		goto aP
	}
	cP = cO
aQ:
	e6 = m.G1
	if e6 == 2 {
		goto aR
	}
	cQ = cO
aS:
	fd = m.G1
	if fd == 0 {
		goto aT
	}
	bw = cP
aU:
	ff = m.G1
	cR = 0
	if base.B2i32(ff == cR)|base.B2i32(cQ == cR) != 0 {
		goto aV
	}
aW:
	fi = m.G1
	if fi == 0 {
		goto aX
	}
aY:
	ft = m.G1
	if ft == 1 {
		p = b
		q = f
		r = br
		s = bs
		t = bt
		u = F
		v = D
		w = bu
		x = bv
		y = G
		z = i
		A = H
		B = 8
		goto a
	}
	goto am
aP:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	cP = e5
	goto aQ
aZ:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cS = 4
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + cS
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = bw
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + cS
	goto aY
aR:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cQ = fc
	goto aS
aT:
	fe = m.G0
	V = fe - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 2843
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 25184699
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 25298897
	*(*int32)(unsafe.Add(a, uint32(V))) = 25342700
	bw = V
	goto aU
aV:
	m.StepsLeft = c - 1
	fg = Fn12643(m, 28475344, 25402246, bw)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto aZ
	}
	goto aW
aX:
	m.StepsLeft = c - 1
	Fn12496(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = base.I64_extend_i32_u(aG-bz)<<32 | base.I64_extend_i32_u(bz-aH)
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aI
	cT = b + 460
	fw = *(*int32)(unsafe.Add(a, uint32(cT)))
	bA = cT
	bB = b + 16
	bC = fw
	cU = bz
	goto ap
aq:
	cV = 0
	fy = m.G1
	if fy == 2 {
		goto a0
	}
	bD = bB
	O = i
	W = bC
	cW = cV
a1:
	fH = m.G1
	if fH == 2 {
		goto a2
	}
	cX = cV
a3:
	fO = m.G1
	if fO == 0 {
		goto a4
	}
	bE = cW
a5:
	fP = m.G1
	cZ = 0
	if base.B2i32(fP == cZ)|base.B2i32(cX == cZ) != 0 {
		goto a6
	}
a7:
	fR = m.G1
	if fR == 0 {
		goto a8
	}
c:
	f7 = m.G1
	if f7 == 1 {
		p = bA
		q = f
		r = bB
		s = aG
		t = bC
		u = F
		v = cU
		w = aH
		x = aI
		y = G
		z = i
		A = H
		B = 9
		goto a
	}
	goto ar
a0:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 16
	fC = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	bD = fD
	O = fE
	W = fF
	cW = fG
	goto a1
a9:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bD
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bE
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 16
	goto c
a2:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cX = fN
	goto a3
a4:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if cY == 0 {
		goto c
	}
	bE = cY
	goto a5
a6:
	m.StepsLeft = c - 1
	Fn11682(m, bD, O, bE)
	a = m.M
	c = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto a9
	}
	goto a7
a8:
	fS = *(*int32)(unsafe.Add(a, uint32(W)))
	c0 = fS << 2
	if c0 != 0 {
		goto ba
	}
bb:
	fW = *(*int32)(unsafe.Add(a, uint32(O)))
	fX = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(O))) = fW + fX
	goto c
ba:
	c1 = 8
	fT = *(*int32)(unsafe.Add(a, uint32(O+c1)))
	fU = *(*int32)(unsafe.Add(a, uint32(O)))
	fV = *(*int32)(unsafe.Add(a, uint32(W+c1)))
	base.MemoryCopy(m, fT+fU<<2, fV, c0)
	goto bb
as:
	*(*int32)(unsafe.Add(a, uint32(bA))) = i
	m.G0 = d + 80
	m.StepsLeft = c
	return f
}
func Fn12127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cE, cF, cG, cH, cI, f, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, e, h, k, d, v, bm, bn, ah, bo, ai int32
	var aF, aj, ak, al, am, cY, cZ, c0, c1, c2, c3, c4, D, c5, c6, bp int32
	var c7, I, b, an, c8, bq, c9, da, db, J, dc, br, bs, dd, bt, bu int32
	var bv, bw, bx, w, K, by, ao, bz, n, L, l, bA, de, bB, bC, j int32
	var ap, aq, df, q, dg, bD, dh, di, bE, dj, x, dk, N, O, dl, aG int32
	var dm, bF, dn, aH, y, z, A, bG, bH, do, ar, bI, bJ, bK, bL, dp int32
	var dq, bM, aI, dr, bN, ds, dt, du, dv, dw, dx, dy, bO, dz, dA, dB int32
	var dC, dD, dE, dF, bP, dG, dH, E, aJ, dI, bQ, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, bR, dR, dS, dT, dU, dV, bS, dW, dX, as, at, P, au int32
	var dY, bT, bU, F, G, r, B, o, s, dZ, bV, aK, aL, aM, d0, aN int32
	var bW, bX, Q, bY, av, bZ, b0, d1, d2, b1, d3, d4, aw, ax, H, d5 int32
	var d6, d7, b2, ay, az, b3, b4, aO, b5, aP, d8, aQ, d9, b6, ea, eb int32
	var ec, b7, b8, b9, aA, aR, aB, ed, ca, ee, ef, cb, eg, aS, eh, ei int32
	var cc, aT, aU, aV, aW, aX, R, aY, aZ, a0, a1, ej, cd, ek, ce, el int32
	var cf, cg, em, en, ch, eo, a2, ep, a3, eq, er, es, S, aC, ci, cj int32
	var et, ck, eu, ev, cl, cm, cn, co, ew, cp, ex, a4, a5, ey, cq, ez int32
	var cr, eA, a6, a7, a8, a9, ba, bb, cs, bc, ct, bd, eB, be, eC, eD int32
	var eE, eF, eG, t, eH, eI, eJ, eK, eL, eM, eN, eO, aD, bf, bg, bh int32
	var bi, bj, bk, cu, eP, eQ, eR, eS, eT, eU, eV, cv, eW, cw, C, cx int32
	var eX, eY, bl, cy, cz, aE, eZ, cA, e0, e1, cB, p, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, u, fa, fb, fc, cC, fd, cD, fe, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ff, fg, fh, fi, fj, fk int32
	var g, fl, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv int64
	_ = dJ
	i = 0
	cE = m.G1
	if cE == 2 {
		goto k
	}
	e = l0
	h = l1
	k = l2
	d = l3
	v = l4
	bm = i
	bn = i
	ah = i
	bo = i
	ai = i
	aF = i
	aj = i
	ak = i
	al = i
	am = i
l:
	cY = m.G1
	if cY == 2 {
		goto m
	}
	D = i
n:
	c5 = m.G1
	if c5 == 0 {
		goto o
	}
	I = bm
	b = bn
	an = bo
p:
	c8 = m.G1
	bq = 0
	if base.B2i32(c8 == bq)|base.B2i32(D == bq) != 0 {
		goto q
	}
r:
	da = m.G1
	if da == 0 {
		goto s
	}
	J = an
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	bt = I
	bu = ah
	bv = aF
	bw = aj
	bx = ak
	w = am
v:
	K = bt
	by = bu
	ao = J
	bz = ai
	n = bv
	L = bw
	l = bx
	bA = al
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	de = m.G1
	if de == 0 {
		goto x
	}
	j = by
	ap = bz
	aq = bA
y:
	df = m.G1
	if df == 0 {
		goto z
	}
	aI = ap
A:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(D == 1) != 0 {
		goto B
	}
C:
	dX = m.G1
	if dX == 0 {
		goto D
	}
	as = j
	at = aI
	P = n
	au = l
c:
	dY = m.G1
	if dY == 0 {
		goto E
	}
	bT = P
	bU = au
F:
	F = as
	G = at
	r = bT
	B = L
	o = bU
	s = aq
d:
	dZ = m.G1
	if dZ == 0 {
		goto G
	}
	aL = K
	aM = ao
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	bW = aL
	bX = aM
J:
	Q = bW
	bY = F
	av = bX
	bZ = G
	b0 = B
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d1 = m.G1
	if d1 == 0 {
		goto L
	}
	aw = bY
	ax = bZ
	H = b0
M:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(D == 2) != 0 {
		goto N
	}
O:
	d7 = m.G1
	if d7 == 0 {
		goto P
	}
	b4 = Q
	aO = aw
	b5 = av
	aP = ax
Q:
	d8 = m.G1
	if d8 == 0 {
		goto R
	}
	aA = b4
	aR = aO
	aB = b5
S:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(D == 3) != 0 {
		goto T
	}
	cb = k
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	cc = cb
W:
	aT = cc
	aU = aA
	aV = aR
	aW = aB
	aX = aP
	R = r
	aY = H
	aZ = o
	a0 = s
	a1 = w
e:
	ej = m.G1
	if ej == 0 {
		goto X
	}
	a8 = e
	a9 = h
	ba = aT
	bb = d
	cs = aU
	bc = aV
	ct = aW
	bd = aX
Y:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(D == 4) != 0 {
		goto Z
	}
	cD = R
aa:
	fe = m.G1
	if fe == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 60
	cI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = cJ
	h = cX
	k = cK
	d = cL
	v = cM
	bm = cN
	bn = cO
	ah = cP
	bo = cQ
	ai = cR
	aF = cS
	aj = cT
	ak = cU
	al = cV
	am = cW
	goto l
b:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = ag
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = af
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 60
	m.StepsLeft = c
	return 0
m:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	D = c4
	goto n
o:
	c6 = m.G0
	bp = c6 - 80
	m.G0 = bp
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	I = e + 156
	b = bp
	an = c7
	goto p
q:
	m.StepsLeft = c - 1
	Fn11688(m, I, an, d)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		T = e
		U = h
		V = k
		W = d
		X = I
		Y = ah
		Z = an
		aa = ai
		ab = aF
		ac = aj
		ad = ak
		ae = al
		af = am
		ag = 0
		goto b
	}
	goto r
s:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	J = db
	goto t
u:
	if J != 0 {
		br = 0
		bs = base.B2i32(J != 1)
		dd = *(*int32)(unsafe.Add(a, uint32(d+4)))
		bt = dd
		bu = bs
		bv = 2
		bw = br
		bx = bs & base.B2i32(k != br)
		w = e + 172
		goto v
	}
	aT = k
	aU = I
	aV = ah
	aW = J
	aX = ai
	R = 2
	aY = aj
	aZ = ak
	a0 = al
	a1 = am
	goto e
x:
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	j = bB
	ap = bC
	aq = bC - 48
	goto y
z:
	switch aq {
	case 0:
		goto ac
	case 1:
		y = j
		z = ap
		A = l
		goto a
	default:
	}
	bG = base.B2i32(ap != 142)
	if bG == 0 {
		goto ad
	}
	aI = bG
	goto A
a:
	as = y
	at = z
	P = n & 65533
	au = A
	goto c
ac:
	q = *(*int32)(unsafe.Add(a, uint32(j+24)))
	dg = base.B2i32(q == 0)
	if q == 0 {
		y = q
		z = dg
		A = l
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q+16)))
	dh = base.B2i32(bD != 1)
	if bD != 1 {
		y = q
		z = dh
		A = l
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	bE = di & 8
	if bE != 0 {
		y = q
		z = bE
		A = l
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(q+20)))
	x = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = base.B2i32(x == 0)
	if x == 0 {
		y = x
		z = dk
		A = l
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	O = base.B2i32(N == 86)
	if O == 0 {
		goto ae
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	aH = dn & 32
	if aH != 0 {
		as = aH
		at = N
		P = n
		au = O
		goto c
	}
	y = aH
	z = N
	A = O
	goto a
ae:
	dl = base.B2i32(N != 142)
	if N != 142 {
		y = x
		z = dl
		A = O
		goto a
	}
	aG = x + 2
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	bF = dm | 18
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(bF)
	as = aG
	at = bF
	P = n
	au = O
	goto c
ad:
	bH = j + 2
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	ar = do | 18
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(ar)
	bI = (L | (l ^ -1)) & 1
	if bI != 0 {
		F = j
		G = bI
		r = n
		B = L
		o = l
		s = ar
		goto d
	}
	bJ = 1
	bK = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if bK != 0 {
		bL = *(*int32)(unsafe.Add(a, uint32(j+40)))
		dp = *(*int32)(unsafe.Add(a, uint32(j+24)))
		dq = *(*int32)(unsafe.Add(a, uint32(w)))
		bM = dp + dq
		F = bM
		G = bL
		r = n
		B = base.B2i32(bL != bM)
		o = bJ
		s = ar
		goto d
	}
	F = j
	G = bK
	r = n
	B = 0
	o = bJ
	s = ar
	goto d
B:
	bN = 0
	ds = m.G1
	if ds == 2 {
		goto af
	}
	bO = bN
ag:
	dz = m.G1
	if dz == 2 {
		goto ah
	}
	bP = bN
ai:
	dG = m.G1
	if dG == 0 {
		goto aj
	}
	aJ = bO
ak:
	dI = m.G1
	bQ = 0
	if base.B2i32(dI == bQ)|base.B2i32(bP == bQ) != 0 {
		goto al
	}
am:
	dL = m.G1
	if dL == 0 {
		goto an
	}
ao:
	bS = 1
	dW = m.G1
	if dW == bS {
		T = e
		U = h
		V = k
		W = d
		X = K
		Y = j
		Z = ao
		aa = aI
		ab = n
		ac = L
		ad = l
		ae = aq
		af = w
		ag = bS
		goto b
	}
	goto C
af:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bO = dy
	goto ag
ap:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bR = 4
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + bR
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aJ
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + bR
	goto ao
ah:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bP = dF
	goto ai
aj:
	dH = m.G0
	E = dH - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 5033
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 25197005
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 25298897
	*(*int32)(unsafe.Add(a, uint32(E))) = 25373266
	aJ = E
	goto ak
al:
	m.StepsLeft = c - 1
	dJ = Fn12643(m, 28475344, 25402246, aJ)
	a = m.M
	c = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto ap
	}
	goto am
an:
	m.StepsLeft = c - 1
	Fn12496(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bT = P | 4
	bU = 0
	goto F
G:
	bV = K + 4
	aK = ao - 1
	if aK != 0 {
		K = bV
		by = F
		ao = aK
		bz = G
		n = r
		L = B
		l = o
		bA = s
		goto w
	}
	aL = bV
	aM = aK
	goto H
I:
	if B&o == 0 {
		aT = k
		aU = aL
		aV = F
		aW = aM
		aX = G
		R = r
		aY = B
		aZ = o
		a0 = s
		a1 = w
		goto e
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bW = aN
	bX = aN
	goto J
L:
	d2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d2+Q)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b1+40)))
	d4 = *(*int32)(unsafe.Add(a, uint32(b1+44)))
	aw = d4
	ax = b - -64
	H = d3
	goto M
N:
	m.StepsLeft = c - 1
	Fn11591(m, ax, H, aw)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		T = e
		U = h
		V = k
		W = d
		X = Q
		Y = aw
		Z = av
		aa = ax
		ab = r
		ac = H
		ad = o
		ae = s
		af = w
		ag = 2
		goto b
	}
	goto O
P:
	b2 = Q + 4
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = av + 1
	b3 = base.B2i32(uint32(az) < uint32(ay))
	if uint32(az) < uint32(ay) {
		Q = b2
		bY = ay
		av = az
		bZ = b3
		b0 = H
		goto K
	}
	b4 = b2
	aO = ay
	b5 = az
	aP = b3
	goto Q
R:
	aQ = 4
	d9 = *(*int32)(unsafe.Add(a, uint32(d+aQ)))
	b6 = 2
	ea = *(*int32)(unsafe.Add(a, uint32(d9+aO<<(uint(b6)%32)-aQ)))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eb
	b7 = 27879848
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(ea+b6))))
	if b8&aQ != 0 {
		goto aq
	}
	b9 = b7 & (b8 << 28 >> 31)
ar:
	aA = b9
	aR = b7
	aB = b + 56
	goto S
aq:
	b9 = 27879824
	goto ar
T:
	ca = 1
	m.StepsLeft = c - 1
	ee = Fn12126(m, e, aA, k, aB, ca)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == ca {
		T = e
		U = h
		V = k
		W = d
		X = aA
		Y = aR
		Z = aB
		aa = aP
		ab = r
		ac = H
		ad = o
		ae = s
		af = w
		ag = 3
		goto b
	}
	cb = ee
	goto U
V:
	aS = b - -64
	eh = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	ei = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	m.StepsLeft = c - 1
	Fn5814(m, eh, ei)
	a = m.M
	c = m.StepsLeft
	cc = aS
	goto W
X:
	cd = e + 28
	ek = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = ek + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if v == 0 {
		goto as
	}
	el = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(e+172)))
	cg = el - cf
	if h == 0 {
		a2 = cg
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(h+4)))
	S = cg
	aC = em - cf
g:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if ci != 0 {
		goto at
	}
	cn = S
au:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn - aC
	if h == 0 {
		goto av
	}
	ew = *(*int32)(unsafe.Add(a, uint32(h+8)))
	cp = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(e+172)))
	a4 = ew - cp
	a5 = cp - ex
h:
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	if v == 0 {
		goto aw
	}
	ez = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cr = *(*int32)(unsafe.Add(a, uint32(v+4)))
	eA = *(*int32)(unsafe.Add(a, uint32(e+172)))
	a6 = ez - cr
	a7 = cr - eA
ax:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	fp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(d)))
	fr = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	a8 = R & 65535
	a9 = b + 24
	ba = b + 16
	bb = b + 8
	cs = a7
	bc = ce
	ct = a6
	bd = ey
	goto Y
f:
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	if ep == 0 {
		goto ay
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er+8)))
	S = a2
	aC = es
	goto g
az:
	en = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(e+172)))
	eo = *(*int32)(unsafe.Add(a, uint32(h+4)))
	S = en - ch
	aC = eo - ch
	goto g
as:
	if h != 0 {
		goto az
	}
	a2 = 0
	goto f
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = a3
	a5 = a3
	goto h
at:
	cj = 4
	et = *(*int32)(unsafe.Add(a, uint32(d+cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(et+ci<<2-cj)))
	eu = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	ev = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	cl = eu + ev
	if uint32(S) < uint32(cl) {
		goto aA
	}
	cm = S
aB:
	cn = cm
	goto au
aA:
	cm = cl
	goto aB
av:
	co = 0
	a4 = co
	a5 = co
	goto h
aw:
	cq = 0
	a6 = cq
	a7 = cq
	goto ax
Z:
	be = 0
	eC = m.G1
	if eC == 2 {
		goto aC
	}
	aD = bd
	bf = bc
	bg = a8
	bh = a9
	bi = ba
	bj = bb
	bk = b
	cu = be
aD:
	eP = m.G1
	if eP == 2 {
		goto aE
	}
	cv = be
aF:
	eW = m.G1
	if eW == 0 {
		goto aG
	}
	C = cu
	cx = be
aH:
	eX = m.G1
	if eX == 0 {
		goto aI
	}
aJ:
	eZ = m.G1
	cA = 0
	if base.B2i32(eZ == cA)|base.B2i32(cv == cA) != 0 {
		goto aK
	}
	cB = C
aL:
	p = cB
aM:
	e2 = m.G1
	if e2 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fd = m.G1
	if fd == 1 {
		T = a8
		U = a9
		V = ba
		W = bb
		X = cs
		Y = bc
		Z = ct
		aa = bd
		ab = R
		ac = aY
		ad = aZ
		ae = a0
		af = a1
		ag = 4
		goto b
	}
	cD = cC
	goto aa
aC:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 32
	eG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eM = *(*int32)(unsafe.Add(a, uint32(t)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+28))
	eO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aD = eH
	bf = eO
	bg = eI
	bh = eJ
	bi = eK
	bj = eL
	bk = eM
	cu = eN
	goto aD
aO:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = C
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 32
	cC = 0
	goto i
aE:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	cv = eV
	goto aF
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(aD)))
	C = cw
	cx = base.B2i32(cw == 0)
	goto aH
aI:
	if cx != 0 {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cy = eY - bl
	cz = C + bl
	aE = (-12 - cz) & 3
	if uint32(cy) < uint32(aE) {
		goto j
	}
	if !(uint32(cy-aE) < 40) {
		*(*int32)(unsafe.Add(a, uint32(C+8))) = aE + bl + 40
		p = aE + (cz + 12)
		goto aM
	}
j:
	goto aJ
aK:
	m.StepsLeft = c - 1
	e0 = Fn11579(m, aD, 40, 4)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto aO
	}
	cB = e0
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bf
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bg)
	e3 = 87
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(e3)
	fs = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fv
	cC = p
	goto i
ab:
	m.G0 = b + 80
	m.StepsLeft = c
	return cD
}
func Fn12436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, br, bs, bt, bu, bv, k, bw, bx, by, bz, bA, bB, bC, bD, e int32
	var d, G, aA, aB, aC, aD, aE, bE, bF, bG, bH, bI, bJ, bK, aF, bL int32
	var bM, W, aG, aH, aI, X, Y, o, f, bN, s, t, H, I, aJ, bO int32
	var aK, aL, aM, w, x, bP, aN, aO, aP, y, z, Z, J, K, aQ, aR int32
	var bQ, aS, aT, aU, A, B, bR, L, C, aV, aa, ab, aW, h, ac, aX int32
	var u, i, ad, bS, D, aY, N, aZ, a0, p, a1, ae, a2, af, ag, v int32
	var O, bT, a3, bU, bV, P, bW, ah, a4, g, a5, l, ai, a6, aj, a7 int32
	var bX, ak, Q, al, a8, a9, q, ba, bb, c, bc, bY, bZ, b0, b1, R int32
	var bd, b2, b3, b4, b5, b6, b7, b8, b9, j, am, be, an, ca, ao, ap int32
	var cb, S, E, bf, bg, bh, aq, cc, bi, ar, cd, bj, as, at, bk, bl int32
	var bm, au, ce, bn, bo, av, cf, bp, aw, ax, cg, bq, T, U, ch, ci int32
	var cj, ck, cl, cm, cn, n, co, cp, cq int32
	var V, ay, az, F int64
	r = 0
	br = m.G1
	if br == 2 {
		goto j
	}
	e = l0
	d = l1
	G = l2
	aA = r
	aB = r
	aC = r
	aD = r
	aE = r
k:
	bE = m.G1
	if bE == 2 {
		goto l
	}
	aF = r
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	X = aA
	Y = aB
	o = aD
	f = aE
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	af = G
	ag = X
	v = Y
	O = aC
q:
	bT = m.G1
	a3 = 0
	if base.B2i32(bT == a3)|base.B2i32(aF == a3) != 0 {
		goto r
	}
	P = ag
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	be = P
	an = v
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	ao = be
	ap = an
e:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	bo = ao
	av = ap
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
z:
	aw = av
	ax = f
f:
	cg = m.G1
	if cg != 0 {
		goto A
	}
	bq = -1
B:
	T = bq
	U = ax
c:
	ch = m.G1
	if ch == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = bw
	d = bD
	G = bx
	aA = by
	aB = bz
	aC = bA
	aD = bB
	aE = bC
	goto k
D:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = f
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	m.StepsLeft = b
	return 0
l:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aF = bK
	goto m
n:
	bM = m.G0
	W = bM - 16
	m.G0 = W
	aG = 1
	aH = W - (d<<(uint(aG)%32)|aG)*48
	m.G0 = aH
	aI = 0
	X = base.B2i32(d == aI)
	Y = aI
	o = aH
	f = W
	goto o
p:
	if X == 0 {
		goto E
	}
	N = Y
F:
	aZ = 0
	a0 = base.B2i32(G < aZ)
	if a0 == aZ {
		goto G
	}
	a1 = a0
	ae = N
H:
	a2 = o - ae<<5
	m.G0 = a2
	af = f + 12
	ag = a1
	v = ae
	O = a2
	goto q
E:
	s = 0
	if d != 1 {
		goto I
	}
	J = s
	K = s
	aQ = s
J:
	aR = aQ<<3 + e
	bQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bQ < 0 {
		A = J
		B = K
		goto d
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+4)))
	if aS == 0 {
		A = J
		B = K
		goto d
	}
	aT = aS & 65023
	aU = 0
	A = J | base.B2i32(aT == aU)
	B = K | base.B2i32(aT != aU)
d:
	if A&1 != 0 {
		goto K
	}
L:
	L = e
	C = 0
	aV = d
	V = base.I64_extend_i32_u(e)
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if aa < 0 {
		D = C
		goto b
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(L+4))))
	aW = ab & 1
	if aW != 0 {
		goto N
	}
	u = C
O:
	if ab&2 != 0 {
		goto P
	}
	if ab&65023 == 0 {
		D = u
		goto b
	}
	if aW != 0 {
		D = u
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 52
	aw = u
	ax = f
	goto f
I:
	t = e
	H = s
	I = s
	aJ = s
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if bO < 0 {
		w = H
		x = I
		goto g
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(t+4))))
	if aK == 0 {
		w = H
		x = I
		goto g
	}
	aL = aK & 65023
	aM = 0
	w = base.B2i32(aL == aM) | H
	x = I | base.B2i32(aL != aM)
g:
	bP = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bP < 0 {
		y = w
		z = x
		goto h
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(t+12))))
	if aN == 0 {
		y = w
		z = x
		goto h
	}
	aO = aN & 65023
	aP = 0
	y = base.B2i32(aO == aP) | w
	z = x | base.B2i32(aO != aP)
h:
	Z = aJ + 2
	if d&-2 != Z {
		t = t + 16
		H = y
		I = z
		aJ = Z
		goto Q
	}
	if d&1 == 0 {
		A = y
		B = z
		goto d
	}
	J = y
	K = z
	aQ = Z
	goto J
K:
	bR = base.B2i32(B&1 == 0)
	if B&1 == 0 {
		be = bR
		an = A
		goto u
	}
	goto L
R:
	N = D
	goto F
b:
	aY = aV - 1
	if aY != 0 {
		L = L + 8
		C = D
		aV = aY
		V = V + 8
		goto M
	}
	goto R
N:
	h = o + C*48
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(h)+9)) = ac
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = ay
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ac
	u = C + aX
	goto O
P:
	i = o + u*48
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(i)+9)) = ad
	bS = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	az = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = az
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = ad
	D = u + 1
	goto b
G:
	p = o + N*48
	F = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(p))) = F
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(G) * 1000000
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = F
	a1 = p
	ae = N + 1
	goto H
r:
	m.StepsLeft = b - 1
	bU = Fn12492(m, o, O, v, af)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto D
	}
	P = bU
	goto s
t:
	if P != 0 {
		bo = P
		av = v
		goto x
	}
	if d == 0 {
		Q = v
		goto i
	}
	ah = d & 7
	a4 = 0
	if 8 <= uint32(d) {
		goto S
	}
	a6 = a4
T:
	aj = a6<<3 + e + 6
	a7 = ah
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 0
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bX)
	ak = a7 - 1
	if ak != 0 {
		aj = aj + 8
		a7 = ak
		goto U
	}
	Q = ak
i:
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if al == 0 {
		ao = al
		ap = Q
		goto e
	}
	a8 = al
	a9 = Q
	q = O
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q+10))))
	bb = 1
	if uint32(bb) < uint32((ba-bb)&255) {
		j = a9
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(q+8))))
	switch bc {
	case 0:
		goto W
	case 1, 2, 3, 4, 5, 6, 7:
		goto X
	case 8:
		goto Y
	default:
	}
	if bc == 64 {
		goto Z
	}
X:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	b1 = b0 | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b1)
	j = c
a:
	am = a8 - 1
	if am != 0 {
		a8 = am
		a9 = j
		q = q + 32
		goto V
	}
	ao = am
	ap = j
	goto e
S:
	g = e
	a5 = a4
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(g+62))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(g+54))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(g+46))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(g+38))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(g+30))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(g+22))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(g+6))) = uint16(l)
	ai = a5 + 8
	if d&-8 != ai {
		g = g - -64
		a5 = ai
		goto aa
	}
	if ah == 0 {
		Q = ah
		goto i
	}
	a6 = ai
	goto T
Z:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	b9 = b8 | 8192
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b9)
	j = c
	goto a
W:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if ba&255 == 1 {
		goto ab
	}
	b5 = R | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b5)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(q+24))))
	if b6&1 == 0 {
		j = c
		goto a
	}
	b7 = R | 8194
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b7)
	j = c
	goto a
Y:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	bZ = bY | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bZ)
	j = c
	goto a
ab:
	bd = 1
	b2 = R | bd
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+24))))
	if b3&bd == 0 {
		j = c
		goto a
	}
	b4 = R | 8193
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b4)
	j = c
	goto a
v:
	*(*int32)(unsafe.Add(a, _consts[4])) = 52
	aw = an
	ax = f
	goto f
w:
	if d == 0 {
		goto ac
	}
	S = 0
	if d != 1 {
		goto ad
	}
	bk = S
	bl = S
ae:
	bm = bl<<3 + e
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+6)))
	if au&8192 != 0 {
		goto af
	}
	bn = au
ag:
	T = bk + base.B2i32(bn != 0)
	U = f
	goto c
ac:
	T = 0
	U = f
	goto c
ad:
	E = e + 14
	bf = S
	bg = S
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = E - 8
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if aq&8192 != 0 {
		goto ai
	}
	bi = aq
aj:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if ar&8192 != 0 {
		goto ak
	}
	bj = ar
al:
	as = bf + base.B2i32(bi != 0) + base.B2i32(bj != 0)
	at = bg + 2
	if at != d&-2 {
		E = E + 16
		bf = as
		bg = at
		goto ah
	}
	if d&1 == 0 {
		T = as
		U = f
		goto c
	}
	bk = as
	bl = at
	goto ae
ai:
	cc = aq & 65533
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(cc)
	bi = 1
	goto aj
ak:
	cd = ar & 65533
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(cd)
	bj = 1
	goto al
af:
	ce = au & 65533
	*(*uint16)(unsafe.Add(a, uint32(bm)+6)) = uint16(ce)
	bn = 1
	goto ag
y:
	if av != 0 {
		goto am
	}
	bp = 58
an:
	*(*int32)(unsafe.Add(a, _consts[4])) = bp
	goto z
am:
	bp = bo
	goto an
A:
	bq = aw
	goto B
C:
	m.G0 = U + 16
	m.StepsLeft = b
	return T
}
func Fn12605(m *base.Module, l0 float64, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o := m.M
	var q int64
	var f, y, z, A int32
	var B, ad, C, D, E, g, l, F, i, G, H, I, u, n, J, j float64
	var K, L, N, p, O, P, ae, c, Q, af, w, R, S, v, h, T float64
	var r, U, d, e, V, s, a, W, X, Y, Z, aa, ag, ab, x, t float64
	var k, ac float64
	*(*int32)(unsafe.Add(o, uint32(l1))) = 1
	q = base.I64_reinterpret_f64(l0)
	f = base.I32_wrap_i64(int64(uint64(q)>>32)) & 2147483647
	if 2146435072 <= uint32(f) {
		goto h
	}
	if uint32(f) <= 999292927 {
		goto i
	}
	if q < 0 {
		goto j
	}
	c = l0
	Q = float64(0)
k:
	if base.I32_wrap_i64(q) == 0 {
		goto l
	}
m:
	if uint32(f) <= 1073741823 {
		goto n
	}
	if uint32(f) <= 1075838975 {
		goto o
	}
	m.StepsLeft = b - 1
	ab = Fn12608(m, c)
	o = m.M
	b = m.StepsLeft
	if uint32(f) <= 1133510655 {
		goto p
	}
	k = base.F64_mul(c, base.F64_add(ab, float64(-1)))
a:
	if 0 <= q {
		goto q
	}
	ac = base.F64_sub(Q, k)
r:
	m.StepsLeft = b
	return ac
h:
	m.StepsLeft = b
	return base.F64_mul(l0, l0)
i:
	if q < 0 {
		goto s
	}
	B = l0
t:
	m.StepsLeft = b - 1
	ad = Fn12608(m, B)
	o = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return base.F64_neg(ad)
s:
	*(*int32)(unsafe.Add(o, uint32(l1))) = -1
	B = base.F64_neg(l0)
	goto t
j:
	C = base.F64_mul(l0, float64(-0.5))
	D = base.F64_sub(C, base.F64_floor(C))
	E = base.F64_add(D, D)
	y = 1
	z = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_mul(E, float64(4)))+y, int32(2))
	g = base.F64_mul(base.F64_add(E, base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(z), float32(-0.5)))), float64(3.141592653589793))
	switch z - y {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	l = base.F64_mul(g, g)
	p = base.F64_add(base.F64_mul(base.F64_mul(g, l), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(base.F64_mul(l, base.F64_mul(l, l)), base.F64_add(base.F64_mul(l, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), g)
b:
	if base.F64_eq(p, float64(0)) != 0 {
		goto x
	}
	O = base.F64_neg(l0)
	if base.F64_gt(p, float64(0)) != 0 {
		goto y
	}
	P = base.F64_neg(p)
z:
	m.StepsLeft = b - 1
	ae = Fn12608(m, base.F64_div(float64(3.141592653589793), base.F64_mul(P, O)))
	o = m.M
	b = m.StepsLeft
	c = O
	Q = ae
	goto k
w:
	J = float64(1)
	j = base.F64_mul(g, g)
	K = base.F64_mul(j, float64(0.5))
	L = base.F64_sub(J, K)
	N = base.F64_mul(j, j)
	p = base.F64_neg(base.F64_add(L, base.F64_add(base.F64_sub(base.F64_sub(J, L), K), base.F64_sub(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(N, N), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(g, float64(0))))))
	goto b
v:
	u = base.F64_neg(g)
	n = base.F64_mul(u, u)
	p = base.F64_add(base.F64_mul(base.F64_mul(u, n), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(base.F64_mul(n, base.F64_mul(n, n)), base.F64_add(base.F64_mul(n, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), u)
	goto b
u:
	F = float64(1)
	i = base.F64_mul(g, g)
	G = base.F64_mul(i, float64(0.5))
	H = base.F64_sub(F, G)
	I = base.F64_mul(i, i)
	p = base.F64_add(H, base.F64_add(base.F64_sub(base.F64_sub(F, H), G), base.F64_sub(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(I, I), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(g, float64(0)))))
	goto b
x:
	m.StepsLeft = b
	return base.F64_div(float64(1), base.F64_sub(l0, l0))
y:
	*(*int32)(unsafe.Add(o, uint32(l1))) = -1
	P = p
	goto z
l:
	if base.B2i32(f == 1072693248)|base.B2i32(f == 1073741824) != 0 {
		k = float64(0)
		goto a
	}
	goto m
n:
	if uint32(f) <= 1072483532 {
		goto A
	}
	if uint32(f) <= 1073460418 {
		goto B
	}
	R = float64(0)
	S = float64(2)
C:
	v = base.F64_sub(S, c)
	h = base.F64_mul(v, v)
	k = base.F64_add(R, base.F64_add(base.F64_mul(v, float64(-0.5)), base.F64_add(base.F64_mul(v, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(2.5214456545125733e-05)), float64(0.00022086279071390839))), float64(0.0011927076318336207))), float64(0.007385550860814029))), float64(0.06735230105312927))), float64(0.07721566490153287))), base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(4.4864094961891516e-05)), float64(0.00010801156724758394))), float64(0.0005100697921535113))), float64(0.0028905138367341563))), float64(0.020580808432516733))), float64(0.3224670334241136))))))
	goto a
c:
	k = base.F64_add(V, base.F64_add(base.F64_mul(e, float64(-0.5)), base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.013381091853678766)), float64(0.22896372806469245))), float64(0.9777175279633727))), float64(1.4549225013723477))), float64(0.6328270640250934))), float64(-0.07721566490153287))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.003217092422824239)), float64(0.10422264559336913))), float64(0.7692851504566728))), float64(2.128489763798934))), float64(2.4559779371304113))), float64(1)))))
	goto a
D:
	e = base.F64_add(c, float64(-1))
	V = float64(0)
	goto c
d:
	U = base.F64_mul(r, r)
	d = base.F64_mul(r, U)
	k = base.F64_add(T, base.F64_add(base.F64_sub(base.F64_mul(U, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.00031563207090362595)), float64(-0.0014034646998923284))), float64(0.006100538702462913))), float64(-0.032788541075985965))), float64(0.48383612272381005))), base.F64_sub(float64(-3.638676997039505e-18), base.F64_mul(d, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.0003355291926355191)), float64(-0.0005385953053567405))), float64(0.0022596478090061247))), float64(-0.010314224129834144))), float64(0.06462494023913339))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.00031275416837512086)), float64(0.000881081882437654))), float64(-0.0036845201678113826))), float64(0.01797067508118204))), float64(-0.1475877229945939)))))), float64(-0.12148629053584961)))
	goto a
B:
	if uint32(f) < 1072936132 {
		goto D
	}
	T = float64(0)
	r = base.F64_add(c, float64(-1.4616321449683622))
	goto d
A:
	m.StepsLeft = b - 1
	af = Fn12608(m, c)
	o = m.M
	b = m.StepsLeft
	w = base.F64_neg(af)
	if 1072130371 < uint32(f) {
		R = w
		S = float64(1)
		goto C
	}
	if uint32(f) <= 1070442080 {
		e = c
		V = w
		goto c
	}
	T = w
	r = base.F64_add(c, float64(-0.46163214496836225))
	goto d
o:
	s = float64(1)
	A = base.I32_trunc_sat_f64_s(c)
	a = base.F64_sub(c, base.F64_convert_i32_s(A))
	W = base.F64_add(base.F64_mul(a, float64(0.5)), base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.194753265841009e-05)), float64(0.0018402845140733772))), float64(0.02664227030336386))), float64(0.14635047265246445))), float64(0.325778796408931))), float64(0.21498241596060885))), float64(-0.07721566490153287))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(7.326684307446256e-06)), float64(0.0007779424963818936))), float64(0.01864591917156529))), float64(0.17193386563280308))), float64(0.7219355475671381))), float64(1.3920053346762105))), s)))
	switch A - 3 {
	case 0:
		aa = s
	case 1:
		Z = s
		goto e
	case 2:
		Y = s
		goto f
	case 3:
		X = s
		goto g
	case 4:
		goto E
	default:
		k = W
		goto a
	}
F:
	m.StepsLeft = b - 1
	ag = Fn12608(m, base.F64_mul(base.F64_add(a, float64(2)), aa))
	o = m.M
	b = m.StepsLeft
	k = base.F64_add(W, ag)
	goto a
e:
	aa = base.F64_mul(base.F64_add(a, float64(3)), Z)
	goto F
f:
	Z = base.F64_mul(base.F64_add(a, float64(4)), Y)
	goto e
g:
	Y = base.F64_mul(base.F64_add(a, float64(5)), X)
	goto f
E:
	X = base.F64_add(a, float64(6))
	goto g
p:
	x = base.F64_div(float64(1), c)
	t = base.F64_mul(x, x)
	k = base.F64_add(base.F64_mul(base.F64_add(c, float64(-0.5)), base.F64_add(ab, float64(-1))), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, float64(-0.0016309293409657527)), float64(0.0008363399189962821))), float64(-0.00059518755745034))), float64(0.0007936505586430196))), float64(-0.0027777777772877554))), float64(0.08333333333333297))), float64(0.4189385332046727)))
	goto a
q:
	ac = k
	goto r
}
