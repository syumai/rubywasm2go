package p84

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p74"
	"math"
	"unsafe"
)

func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, d int32
	var r, Y, aT, G, Z, H, aU, ca, cb, cc, cd, ce, cf, cg, f, ch int32
	var ci, aV, aa, v, cj, ab, ck, cl, aW, ac, aX, cm, cn, ad, aY, I int32
	var ae, co, aZ, af, cp, cq, cr, cs, ct, a0, cu, cv, w, a1, cw, cx int32
	var cy, cz, cA, cB, cC, ag, cD, a2, J, a3, cE, K, cF, a4, cG, cH int32
	var ah, cI, B, a5, cJ, cK, ai, cL, cM, a6, cN, a7, cO, a8, a9, ba int32
	var cP, cQ, cR, cS, cT, cU, bb, cV, cW, cX, aj, cY, ak, cZ, bc, bd int32
	var be, al, am, an, c0, ao, ap, aq, c1, c2, bf, bg, ar, s, t, as int32
	var c3, bh, c4, at, au, av, bi, bj, bk, bl, bm, L, aw, ax, ay, az int32
	var aA, c5, bn, c6, c7, C, aB, N, D, c, O, c8, P, c9, bo, da int32
	var db, dc, dd, de, aC, df, dg, dh, Q, aD, bp, di, dj, dk, dl, dm int32
	var dn, do, bq, dp, dq, aE, dr, br, bs, ds, dt, bt, du, dv, dw, dx int32
	var dy, dz, dA, aF, dB, dC, dD, bu, dE, aG, dF, bv, bw, dG, bx, e int32
	var h, dH, by, dI, dJ, bz, aH, bA, dK, dL, R, x, dM, bB, dN, aI int32
	var dO, dP, dQ, dR, dS, bC, dT, dU, y, bD, dV, dW, dX, dY, dZ, d0 int32
	var d1, aJ, d2, bE, S, bF, d3, T, d4, bG, d5, d6, aK, d7, E, bH int32
	var d8, d9, aL, ea, eb, bI, ec, bJ, ed, bK, bL, bM, ee, ef, eg, eh int32
	var ei, ej, bN, ek, el, em, aM, en, aN, eo, bO, bP, ep, U, bQ, bR int32
	var bS, z, A, eq, er, bT, V, bU, bV, es, et, eu, bW, F, ev, ew int32
	var ex, W, ey, ez, eA, aO, eB, aP, aQ, aR, X, eC, aS, eD, eE, i int32
	var j, k, l, n, o, p, eF, eG, eH, eI, eJ, eK, q, eL, eM, eN int32
	u = 0
	bX = m.G1
	if bX == 2 {
		goto j
	}
	d = l0
	r = l1
	Y = l2
	aT = u
	G = u
	Z = u
	H = u
	aU = u
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	f = u
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	aa = aT
	v = aU
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	I = aa
	ae = Z
q:
	co = m.G1
	aZ = 0
	if base.B2i32(co == aZ)|base.B2i32(f == aZ) != 0 {
		goto r
	}
	ak = ae
s:
	cZ = m.G1
	if cZ != 0 {
		goto t
	}
	bc = d - 1
	if bc != 0 {
		ao = d
		ap = bc
		aq = ak
		goto d
	}
	bd = 0
	be = 2
u:
	al = bd
	am = ak
	an = be
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	ao = an
	ap = al
	aq = am
d:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	bf = ao
	bg = G
y:
	ar = bf
	s = ap
	t = bg
	as = aq
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	bj = ar
	bk = r
	bl = t
	bm = H
B:
	L = bj
	aw = bk
	ax = s
	ay = bl
	az = as
	aA = bm
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	C = L
	aB = aw
	N = ax
	D = ay
	c = az
	O = aA
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	P = O
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	aG = C
K:
	dF = m.G1
	if dF == 0 {
		e = aG
		h = P
		goto e
	}
	bv = aG
	bw = P
L:
	dG = m.G1
	if dG != 0 {
		goto M
	}
	bx = 4598323
N:
	e = bv
	h = bx
e:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	R = aB
	x = N
P:
	dM = m.G1
	if R != 0 {
		goto Q
	}
	bB = 1
R:
	if bB != 0 {
		goto S
	}
	bP = D
T:
	ep = m.G1
	if ep == 0 {
		goto U
	}
	bR = R
	bS = bP
V:
	z = bR
	A = bS
W:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto X
	}
	bT = 2
	V = bT
	bU = base.B2i32(e == bT)
Y:
	if bU != 0 {
		goto Z
	}
	bV = 1
aa:
	if bV != 0 {
		goto ab
	}
	F = V
ac:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	W = e
ae:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	aO = F
ag:
	eB = m.G1
	if eB == 0 {
		goto ah
	}
	aP = W
	aQ = z
	aR = aO
	X = A
f:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 32
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b2
	r = b9
	Y = b3
	aT = b4
	G = b5
	Z = b6
	H = b7
	aU = b8
	goto k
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
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 32
	m.StepsLeft = b
	return 0
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	f = cg
	goto m
n:
	ci = m.G0
	aV = ci - 16
	m.G0 = aV
	aa = base.B2i32(d <= 0)
	v = aV
	goto o
p:
	if aa == 0 {
		goto al
	}
	ad = 0
	if d < ad {
		L = d
		aw = r
		ax = ad
		ay = G
		az = Z
		aA = H
		goto C
	}
	aY = 2
	al = ad
	am = aY
	an = aY
	goto v
am:
	I = ck
	ae = ab
	goto q
al:
	ab = 2
	ck = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ab)%32)+r-4)))
	cl = m.G0
	aW = 16
	ac = cl - aW
	m.G0 = ac
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aX
	cm = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	cn = Fn6940(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aW
	if cn != 0 {
		goto am
	}
	ao = d
	ap = d
	aq = ab
	goto d
r:
	af = 0
	cp = m.G1
	if cp == 2 {
		goto an
	}
	w = I
	a1 = af
ao:
	cw = m.G1
	if cw == 2 {
		goto ap
	}
	ag = af
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	J = a1
	a3 = af
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	K = J
au:
	cF = m.G1
	a4 = 0
	if base.B2i32(cF == a4)|base.B2i32(ag == a4) != 0 {
		goto av
	}
	ah = w
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	B = ah
	a5 = K
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	ai = a5
aA:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ag == 1) != 0 {
		goto aB
	}
	a7 = B
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cY = m.G1
	if cY == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ae
		o = H
		p = 0
		goto a
	}
	ak = aj
	goto s
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	w = cu
	a1 = cv
	goto ao
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ba
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aj = 0
	goto b
ap:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ag = cC
	goto aq
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	J = a2
	a3 = a2 & 32768
	goto as
at:
	if a3 != 0 {
		B = w
		a5 = J
		goto ay
	}
	K = int32(uint32(J)>>16) & 15
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn3097(m, w, K)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		a8 = w
		a9 = K
		ba = 0
		goto g
	}
	ah = cG
	goto aw
ax:
	aj = ah
	goto b
az:
	cK = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ai = cK
	goto aA
aB:
	m.StepsLeft = b - 1
	cM = Fn3097(m, B, ai)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cN = m.G1
	if cN == a6 {
		a8 = B
		a9 = ai
		ba = a6
		goto g
	}
	a7 = cM
	goto aC
aD:
	aj = a7
	goto b
t:
	bd = I
	be = d
	goto u
w:
	ar = an
	s = al
	t = 0
	as = am
	goto z
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = c2
	bg = 1
	goto y
A:
	if uint32(s) <= uint32(t) {
		goto aE
	}
	bh = t << 2
	c4 = *(*int32)(unsafe.Add(a, uint32(bh+r)))
	at = t + 1
	au = bh
	av = c4
aF:
	bi = base.B2i32(at == s)
	if at == s {
		C = ar
		aB = bi
		N = s
		D = au
		c = as
		O = av
		goto G
	}
	bj = s
	bk = bi
	bl = au
	bm = av
	goto B
aE:
	at = t
	au = t
	av = 2
	goto aF
D:
	m.StepsLeft = b - 1
	Fn6954(m, L, 0, 2)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c6 = m.G1
	if c6 == bn {
		i = L
		j = aw
		k = ax
		l = ay
		n = az
		o = aA
		p = bn
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	switch N {
	case 0:
	case 1:
		bv = C
		bw = O
		goto L
	default:
		e = C
		h = O
		goto e
	}
	P = 4598323
	goto I
J:
	bo = 0
	da = m.G1
	if da == 2 {
		goto aG
	}
	Q = 16921315
	aD = 11
	bp = bo
aH:
	di = m.G1
	if di == 2 {
		goto aI
	}
	bq = bo
aJ:
	dp = m.G1
	if dp == 0 {
		goto aK
	}
	aE = bp
aL:
	dr = m.G1
	br = 0
	if base.B2i32(dr == br)|base.B2i32(bq == br) != 0 {
		goto aM
	}
	bt = Q
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dE = m.G1
	if dE == 1 {
		i = C
		j = aB
		k = N
		l = D
		n = c
		o = P
		p = 2
		goto a
	}
	aG = bu
	goto K
aG:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aC)))
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Q = df
	aD = dg
	bp = dh
	goto aH
aP:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bs
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Q
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bu = 0
	goto h
aI:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bq = do
	goto aJ
aK:
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = dq
	goto aL
aM:
	bs = 0
	m.StepsLeft = b - 1
	ds = Fn5906(m, aE, Q, aD, bs)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aP
	}
	bt = ds
	goto aN
aO:
	bu = bt
	goto h
M:
	bx = bw
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto aQ
	}
	by = 4
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(by+v+4)))
	dJ = m.G0
	bz = 16
	aH = dJ - bz
	m.G0 = aH
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bA
	dK = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	dL = Fn6940(m, dK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bz
	R = base.B2i32(dL == 0)
	x = dI
	goto P
aQ:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	by = 8
	goto aR
Q:
	bB = dM
	goto R
S:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 3) != 0 {
		goto aS
	}
	aN = D
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
	bP = aN
	goto T
aS:
	aI = 0
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	y = x
	bD = aI
aW:
	dV = m.G1
	if dV == 2 {
		goto aX
	}
	aJ = aI
aY:
	d2 = m.G1
	if d2 == 0 {
		goto aZ
	}
	S = bD
	bF = aI
a0:
	d3 = m.G1
	if d3 == 0 {
		goto a1
	}
	T = S
a2:
	d4 = m.G1
	bG = 0
	if base.B2i32(d4 == bG)|base.B2i32(aJ == bG) != 0 {
		goto a3
	}
	aK = y
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	E = aK
	bH = T
a6:
	d8 = m.G1
	if d8 == 0 {
		goto a7
	}
	aL = bH
a8:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aJ == 1) != 0 {
		goto a9
	}
	bJ = E
ba:
	ed = m.G1
	if ed == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	en = m.G1
	if en == 1 {
		i = e
		j = R
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aN = aM
	goto aT
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bC)))
	dU = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	y = dT
	bD = dU
	goto aW
i:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bM
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	aM = 0
	goto c
aX:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aJ = d1
	goto aY
aZ:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	S = bE
	bF = bE & 32768
	goto a0
a1:
	if bF != 0 {
		E = y
		bH = S
		goto a6
	}
	T = int32(uint32(S)>>16) & 15
	goto a2
a3:
	m.StepsLeft = b - 1
	d5 = Fn3097(m, y, T)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bK = y
		bL = T
		bM = 0
		goto i
	}
	aK = d5
	goto a4
a5:
	aM = aK
	goto c
a7:
	d9 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aL = d9
	goto a8
a9:
	m.StepsLeft = b - 1
	eb = Fn3097(m, E, aL)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ec = m.G1
	if ec == bI {
		bK = E
		bL = aL
		bM = bI
		goto i
	}
	bJ = eb
	goto ba
bb:
	aM = bJ
	goto c
aU:
	bO = base.B2i32(c != 2)
	if c != 2 {
		z = bO
		A = aN
		goto W
	}
	aP = e
	aQ = bO
	aR = x
	X = 0
	goto f
U:
	U = 2
	bQ = base.B2i32(c != U)
	if c != U {
		aP = e
		aQ = bQ
		aR = x
		X = U
		goto f
	}
	bR = bQ
	bS = U
	goto V
X:
	V = x
	bU = z
	goto Y
Z:
	bV = eq
	goto aa
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 4) != 0 {
		goto bc
	}
	bW = V
bd:
	F = bW
	goto ac
bc:
	m.StepsLeft = b - 1
	et = Fn352(m, e, A)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = e
		j = z
		k = V
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	bW = et
	goto bd
ad:
	m.StepsLeft = b - 1
	ew = Fn430(m, F)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	W = ew
	goto ae
af:
	m.StepsLeft = b - 1
	ez = Fn351(m, Y, W, h)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = W
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aO = ez
	goto ag
ah:
	m.G0 = v + 16
	m.StepsLeft = b
	return aO
ai:
	aS = 1
	m.StepsLeft = b - 1
	Fn6954(m, X, aS, aS)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == aS {
		i = aP
		j = aQ
		k = aR
		l = X
		n = c
		o = h
		p = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, d int32
	var r, Y, aT, G, Z, H, aU, ca, cb, cc, cd, ce, cf, cg, f, ch int32
	var ci, aV, aa, v, cj, ab, ck, cl, aW, ac, aX, cm, cn, ad, aY, I int32
	var ae, co, aZ, af, cp, cq, cr, cs, ct, a0, cu, cv, w, a1, cw, cx int32
	var cy, cz, cA, cB, cC, ag, cD, a2, J, a3, cE, K, cF, a4, cG, cH int32
	var ah, cI, B, a5, cJ, cK, ai, cL, cM, a6, cN, a7, cO, a8, a9, ba int32
	var cP, cQ, cR, cS, cT, cU, bb, cV, cW, cX, aj, cY, ak, cZ, bc, bd int32
	var be, al, am, an, c0, ao, ap, aq, c1, c2, bf, bg, ar, s, t, as int32
	var c3, bh, c4, at, au, av, bi, bj, bk, bl, bm, L, aw, ax, ay, az int32
	var aA, c5, bn, c6, c7, C, aB, N, D, c, O, c8, P, c9, bo, da int32
	var db, dc, dd, de, aC, df, dg, dh, Q, aD, bp, di, dj, dk, dl, dm int32
	var dn, do, bq, dp, dq, aE, dr, br, bs, ds, dt, bt, du, dv, dw, dx int32
	var dy, dz, dA, aF, dB, dC, dD, bu, dE, aG, dF, bv, bw, dG, bx, e int32
	var h, dH, by, dI, dJ, bz, aH, bA, dK, dL, R, x, dM, bB, dN, aI int32
	var dO, dP, dQ, dR, dS, bC, dT, dU, y, bD, dV, dW, dX, dY, dZ, d0 int32
	var d1, aJ, d2, bE, S, bF, d3, T, d4, bG, d5, d6, aK, d7, E, bH int32
	var d8, d9, aL, ea, eb, bI, ec, bJ, ed, bK, bL, bM, ee, ef, eg, eh int32
	var ei, ej, bN, ek, el, em, aM, en, aN, eo, bO, bP, ep, U, bQ, bR int32
	var bS, z, A, eq, er, bT, V, bU, bV, es, et, eu, bW, F, ev, ew int32
	var ex, W, ey, ez, eA, aO, eB, aP, aQ, aR, X, eC, aS, eD, eE, i int32
	var j, k, l, n, o, p, eF, eG, eH, eI, eJ, eK, q, eL, eM, eN int32
	u = 0
	bX = m.G1
	if bX == 2 {
		goto j
	}
	d = l0
	r = l1
	Y = l2
	aT = u
	G = u
	Z = u
	H = u
	aU = u
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	f = u
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	aa = aT
	v = aU
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	I = aa
	ae = Z
q:
	co = m.G1
	aZ = 0
	if base.B2i32(co == aZ)|base.B2i32(f == aZ) != 0 {
		goto r
	}
	ak = ae
s:
	cZ = m.G1
	if cZ != 0 {
		goto t
	}
	bc = d - 1
	if bc != 0 {
		ao = d
		ap = bc
		aq = ak
		goto d
	}
	bd = 0
	be = 2
u:
	al = bd
	am = ak
	an = be
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	ao = an
	ap = al
	aq = am
d:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	bf = ao
	bg = G
y:
	ar = bf
	s = ap
	t = bg
	as = aq
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	bj = ar
	bk = r
	bl = t
	bm = H
B:
	L = bj
	aw = bk
	ax = s
	ay = bl
	az = as
	aA = bm
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	C = L
	aB = aw
	N = ax
	D = ay
	c = az
	O = aA
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	P = O
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	aG = C
K:
	dF = m.G1
	if dF == 0 {
		e = aG
		h = P
		goto e
	}
	bv = aG
	bw = P
L:
	dG = m.G1
	if dG != 0 {
		goto M
	}
	bx = 4598323
N:
	e = bv
	h = bx
e:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	R = aB
	x = N
P:
	dM = m.G1
	if R != 0 {
		goto Q
	}
	bB = 1
R:
	if bB != 0 {
		goto S
	}
	bP = D
T:
	ep = m.G1
	if ep == 0 {
		goto U
	}
	bR = R
	bS = bP
V:
	z = bR
	A = bS
W:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto X
	}
	bT = 2
	V = bT
	bU = base.B2i32(e == bT)
Y:
	if bU != 0 {
		goto Z
	}
	bV = 1
aa:
	if bV != 0 {
		goto ab
	}
	F = V
ac:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	W = e
ae:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	aO = F
ag:
	eB = m.G1
	if eB == 0 {
		goto ah
	}
	aP = W
	aQ = z
	aR = aO
	X = A
f:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 32
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b2
	r = b9
	Y = b3
	aT = b4
	G = b5
	Z = b6
	H = b7
	aU = b8
	goto k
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
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 32
	m.StepsLeft = b
	return 0
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	f = cg
	goto m
n:
	ci = m.G0
	aV = ci - 16
	m.G0 = aV
	aa = base.B2i32(d <= 0)
	v = aV
	goto o
p:
	if aa == 0 {
		goto al
	}
	ad = 0
	if d < ad {
		L = d
		aw = r
		ax = ad
		ay = G
		az = Z
		aA = H
		goto C
	}
	aY = 2
	al = ad
	am = aY
	an = aY
	goto v
am:
	I = ck
	ae = ab
	goto q
al:
	ab = 2
	ck = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ab)%32)+r-4)))
	cl = m.G0
	aW = 16
	ac = cl - aW
	m.G0 = ac
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aX
	cm = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	cn = Fn6940(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aW
	if cn != 0 {
		goto am
	}
	ao = d
	ap = d
	aq = ab
	goto d
r:
	af = 0
	cp = m.G1
	if cp == 2 {
		goto an
	}
	w = I
	a1 = af
ao:
	cw = m.G1
	if cw == 2 {
		goto ap
	}
	ag = af
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	J = a1
	a3 = af
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	K = J
au:
	cF = m.G1
	a4 = 0
	if base.B2i32(cF == a4)|base.B2i32(ag == a4) != 0 {
		goto av
	}
	ah = w
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	B = ah
	a5 = K
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	ai = a5
aA:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ag == 1) != 0 {
		goto aB
	}
	a7 = B
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cY = m.G1
	if cY == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ae
		o = H
		p = 0
		goto a
	}
	ak = aj
	goto s
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	w = cu
	a1 = cv
	goto ao
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ba
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aj = 0
	goto b
ap:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ag = cC
	goto aq
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	J = a2
	a3 = a2 & 32768
	goto as
at:
	if a3 != 0 {
		B = w
		a5 = J
		goto ay
	}
	K = int32(uint32(J)>>16) & 15
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn3097(m, w, K)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		a8 = w
		a9 = K
		ba = 0
		goto g
	}
	ah = cG
	goto aw
ax:
	aj = ah
	goto b
az:
	cK = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ai = cK
	goto aA
aB:
	m.StepsLeft = b - 1
	cM = Fn3097(m, B, ai)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cN = m.G1
	if cN == a6 {
		a8 = B
		a9 = ai
		ba = a6
		goto g
	}
	a7 = cM
	goto aC
aD:
	aj = a7
	goto b
t:
	bd = I
	be = d
	goto u
w:
	ar = an
	s = al
	t = 0
	as = am
	goto z
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = c2
	bg = 1
	goto y
A:
	if uint32(s) <= uint32(t) {
		goto aE
	}
	bh = t << 2
	c4 = *(*int32)(unsafe.Add(a, uint32(bh+r)))
	at = t + 1
	au = bh
	av = c4
aF:
	bi = base.B2i32(at == s)
	if at == s {
		C = ar
		aB = bi
		N = s
		D = au
		c = as
		O = av
		goto G
	}
	bj = s
	bk = bi
	bl = au
	bm = av
	goto B
aE:
	at = t
	au = t
	av = 2
	goto aF
D:
	m.StepsLeft = b - 1
	Fn6954(m, L, 0, 2)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c6 = m.G1
	if c6 == bn {
		i = L
		j = aw
		k = ax
		l = ay
		n = az
		o = aA
		p = bn
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	switch N {
	case 0:
	case 1:
		bv = C
		bw = O
		goto L
	default:
		e = C
		h = O
		goto e
	}
	P = 4598323
	goto I
J:
	bo = 0
	da = m.G1
	if da == 2 {
		goto aG
	}
	Q = 16921844
	aD = 26
	bp = bo
aH:
	di = m.G1
	if di == 2 {
		goto aI
	}
	bq = bo
aJ:
	dp = m.G1
	if dp == 0 {
		goto aK
	}
	aE = bp
aL:
	dr = m.G1
	br = 0
	if base.B2i32(dr == br)|base.B2i32(bq == br) != 0 {
		goto aM
	}
	bt = Q
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dE = m.G1
	if dE == 1 {
		i = C
		j = aB
		k = N
		l = D
		n = c
		o = P
		p = 2
		goto a
	}
	aG = bu
	goto K
aG:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aC)))
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Q = df
	aD = dg
	bp = dh
	goto aH
aP:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bs
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Q
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bu = 0
	goto h
aI:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bq = do
	goto aJ
aK:
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = dq
	goto aL
aM:
	bs = 0
	m.StepsLeft = b - 1
	ds = Fn5906(m, aE, Q, aD, bs)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aP
	}
	bt = ds
	goto aN
aO:
	bu = bt
	goto h
M:
	bx = bw
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto aQ
	}
	by = 4
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(by+v+4)))
	dJ = m.G0
	bz = 16
	aH = dJ - bz
	m.G0 = aH
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bA
	dK = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	dL = Fn6940(m, dK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bz
	R = base.B2i32(dL == 0)
	x = dI
	goto P
aQ:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	by = 8
	goto aR
Q:
	bB = dM
	goto R
S:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 3) != 0 {
		goto aS
	}
	aN = D
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
	bP = aN
	goto T
aS:
	aI = 0
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	y = x
	bD = aI
aW:
	dV = m.G1
	if dV == 2 {
		goto aX
	}
	aJ = aI
aY:
	d2 = m.G1
	if d2 == 0 {
		goto aZ
	}
	S = bD
	bF = aI
a0:
	d3 = m.G1
	if d3 == 0 {
		goto a1
	}
	T = S
a2:
	d4 = m.G1
	bG = 0
	if base.B2i32(d4 == bG)|base.B2i32(aJ == bG) != 0 {
		goto a3
	}
	aK = y
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	E = aK
	bH = T
a6:
	d8 = m.G1
	if d8 == 0 {
		goto a7
	}
	aL = bH
a8:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aJ == 1) != 0 {
		goto a9
	}
	bJ = E
ba:
	ed = m.G1
	if ed == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	en = m.G1
	if en == 1 {
		i = e
		j = R
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aN = aM
	goto aT
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bC)))
	dU = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	y = dT
	bD = dU
	goto aW
i:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bM
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	aM = 0
	goto c
aX:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aJ = d1
	goto aY
aZ:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	S = bE
	bF = bE & 32768
	goto a0
a1:
	if bF != 0 {
		E = y
		bH = S
		goto a6
	}
	T = int32(uint32(S)>>16) & 15
	goto a2
a3:
	m.StepsLeft = b - 1
	d5 = Fn3097(m, y, T)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bK = y
		bL = T
		bM = 0
		goto i
	}
	aK = d5
	goto a4
a5:
	aM = aK
	goto c
a7:
	d9 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aL = d9
	goto a8
a9:
	m.StepsLeft = b - 1
	eb = Fn3097(m, E, aL)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ec = m.G1
	if ec == bI {
		bK = E
		bL = aL
		bM = bI
		goto i
	}
	bJ = eb
	goto ba
bb:
	aM = bJ
	goto c
aU:
	bO = base.B2i32(c != 2)
	if c != 2 {
		z = bO
		A = aN
		goto W
	}
	aP = e
	aQ = bO
	aR = x
	X = 0
	goto f
U:
	U = 2
	bQ = base.B2i32(c != U)
	if c != U {
		aP = e
		aQ = bQ
		aR = x
		X = U
		goto f
	}
	bR = bQ
	bS = U
	goto V
X:
	V = x
	bU = z
	goto Y
Z:
	bV = eq
	goto aa
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 4) != 0 {
		goto bc
	}
	bW = V
bd:
	F = bW
	goto ac
bc:
	m.StepsLeft = b - 1
	et = Fn352(m, e, A)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = e
		j = z
		k = V
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	bW = et
	goto bd
ad:
	m.StepsLeft = b - 1
	ew = Fn433(m, F)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	W = ew
	goto ae
af:
	m.StepsLeft = b - 1
	ez = Fn351(m, Y, W, h)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = W
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aO = ez
	goto ag
ah:
	m.G0 = v + 16
	m.StepsLeft = b
	return aO
ai:
	aS = 1
	m.StepsLeft = b - 1
	Fn6954(m, X, aS, aS)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == aS {
		i = aP
		j = aQ
		k = aR
		l = X
		n = c
		o = h
		p = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, d int32
	var r, Y, aT, G, Z, H, aU, ca, cb, cc, cd, ce, cf, cg, f, ch int32
	var ci, aV, aa, v, cj, ab, ck, cl, aW, ac, aX, cm, cn, ad, aY, I int32
	var ae, co, aZ, af, cp, cq, cr, cs, ct, a0, cu, cv, w, a1, cw, cx int32
	var cy, cz, cA, cB, cC, ag, cD, a2, J, a3, cE, K, cF, a4, cG, cH int32
	var ah, cI, B, a5, cJ, cK, ai, cL, cM, a6, cN, a7, cO, a8, a9, ba int32
	var cP, cQ, cR, cS, cT, cU, bb, cV, cW, cX, aj, cY, ak, cZ, bc, bd int32
	var be, al, am, an, c0, ao, ap, aq, c1, c2, bf, bg, ar, s, t, as int32
	var c3, bh, c4, at, au, av, bi, bj, bk, bl, bm, L, aw, ax, ay, az int32
	var aA, c5, bn, c6, c7, C, aB, N, D, c, O, c8, P, c9, bo, da int32
	var db, dc, dd, de, aC, df, dg, dh, Q, aD, bp, di, dj, dk, dl, dm int32
	var dn, do, bq, dp, dq, aE, dr, br, bs, ds, dt, bt, du, dv, dw, dx int32
	var dy, dz, dA, aF, dB, dC, dD, bu, dE, aG, dF, bv, bw, dG, bx, e int32
	var h, dH, by, dI, dJ, bz, aH, bA, dK, dL, R, x, dM, bB, dN, aI int32
	var dO, dP, dQ, dR, dS, bC, dT, dU, y, bD, dV, dW, dX, dY, dZ, d0 int32
	var d1, aJ, d2, bE, S, bF, d3, T, d4, bG, d5, d6, aK, d7, E, bH int32
	var d8, d9, aL, ea, eb, bI, ec, bJ, ed, bK, bL, bM, ee, ef, eg, eh int32
	var ei, ej, bN, ek, el, em, aM, en, aN, eo, bO, bP, ep, U, bQ, bR int32
	var bS, z, A, eq, er, bT, V, bU, bV, es, et, eu, bW, F, ev, ew int32
	var ex, W, ey, ez, eA, aO, eB, aP, aQ, aR, X, eC, aS, eD, eE, i int32
	var j, k, l, n, o, p, eF, eG, eH, eI, eJ, eK, q, eL, eM, eN int32
	u = 0
	bX = m.G1
	if bX == 2 {
		goto j
	}
	d = l0
	r = l1
	Y = l2
	aT = u
	G = u
	Z = u
	H = u
	aU = u
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	f = u
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	aa = aT
	v = aU
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	I = aa
	ae = Z
q:
	co = m.G1
	aZ = 0
	if base.B2i32(co == aZ)|base.B2i32(f == aZ) != 0 {
		goto r
	}
	ak = ae
s:
	cZ = m.G1
	if cZ != 0 {
		goto t
	}
	bc = d - 1
	if bc != 0 {
		ao = d
		ap = bc
		aq = ak
		goto d
	}
	bd = 0
	be = 2
u:
	al = bd
	am = ak
	an = be
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	ao = an
	ap = al
	aq = am
d:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	bf = ao
	bg = G
y:
	ar = bf
	s = ap
	t = bg
	as = aq
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	bj = ar
	bk = r
	bl = t
	bm = H
B:
	L = bj
	aw = bk
	ax = s
	ay = bl
	az = as
	aA = bm
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	C = L
	aB = aw
	N = ax
	D = ay
	c = az
	O = aA
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	P = O
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	aG = C
K:
	dF = m.G1
	if dF == 0 {
		e = aG
		h = P
		goto e
	}
	bv = aG
	bw = P
L:
	dG = m.G1
	if dG != 0 {
		goto M
	}
	bx = 4598323
N:
	e = bv
	h = bx
e:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	R = aB
	x = N
P:
	dM = m.G1
	if R != 0 {
		goto Q
	}
	bB = 1
R:
	if bB != 0 {
		goto S
	}
	bP = D
T:
	ep = m.G1
	if ep == 0 {
		goto U
	}
	bR = R
	bS = bP
V:
	z = bR
	A = bS
W:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto X
	}
	bT = 2
	V = bT
	bU = base.B2i32(e == bT)
Y:
	if bU != 0 {
		goto Z
	}
	bV = 1
aa:
	if bV != 0 {
		goto ab
	}
	F = V
ac:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	W = e
ae:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	aO = F
ag:
	eB = m.G1
	if eB == 0 {
		goto ah
	}
	aP = W
	aQ = z
	aR = aO
	X = A
f:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 32
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b2
	r = b9
	Y = b3
	aT = b4
	G = b5
	Z = b6
	H = b7
	aU = b8
	goto k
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
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 32
	m.StepsLeft = b
	return 0
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	f = cg
	goto m
n:
	ci = m.G0
	aV = ci - 16
	m.G0 = aV
	aa = base.B2i32(d <= 0)
	v = aV
	goto o
p:
	if aa == 0 {
		goto al
	}
	ad = 0
	if d < ad {
		L = d
		aw = r
		ax = ad
		ay = G
		az = Z
		aA = H
		goto C
	}
	aY = 2
	al = ad
	am = aY
	an = aY
	goto v
am:
	I = ck
	ae = ab
	goto q
al:
	ab = 2
	ck = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ab)%32)+r-4)))
	cl = m.G0
	aW = 16
	ac = cl - aW
	m.G0 = ac
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aX
	cm = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	cn = Fn6940(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aW
	if cn != 0 {
		goto am
	}
	ao = d
	ap = d
	aq = ab
	goto d
r:
	af = 0
	cp = m.G1
	if cp == 2 {
		goto an
	}
	w = I
	a1 = af
ao:
	cw = m.G1
	if cw == 2 {
		goto ap
	}
	ag = af
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	J = a1
	a3 = af
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	K = J
au:
	cF = m.G1
	a4 = 0
	if base.B2i32(cF == a4)|base.B2i32(ag == a4) != 0 {
		goto av
	}
	ah = w
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	B = ah
	a5 = K
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	ai = a5
aA:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ag == 1) != 0 {
		goto aB
	}
	a7 = B
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cY = m.G1
	if cY == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ae
		o = H
		p = 0
		goto a
	}
	ak = aj
	goto s
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	w = cu
	a1 = cv
	goto ao
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ba
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aj = 0
	goto b
ap:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ag = cC
	goto aq
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	J = a2
	a3 = a2 & 32768
	goto as
at:
	if a3 != 0 {
		B = w
		a5 = J
		goto ay
	}
	K = int32(uint32(J)>>16) & 15
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn3097(m, w, K)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		a8 = w
		a9 = K
		ba = 0
		goto g
	}
	ah = cG
	goto aw
ax:
	aj = ah
	goto b
az:
	cK = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ai = cK
	goto aA
aB:
	m.StepsLeft = b - 1
	cM = Fn3097(m, B, ai)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cN = m.G1
	if cN == a6 {
		a8 = B
		a9 = ai
		ba = a6
		goto g
	}
	a7 = cM
	goto aC
aD:
	aj = a7
	goto b
t:
	bd = I
	be = d
	goto u
w:
	ar = an
	s = al
	t = 0
	as = am
	goto z
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = c2
	bg = 1
	goto y
A:
	if uint32(s) <= uint32(t) {
		goto aE
	}
	bh = t << 2
	c4 = *(*int32)(unsafe.Add(a, uint32(bh+r)))
	at = t + 1
	au = bh
	av = c4
aF:
	bi = base.B2i32(at == s)
	if at == s {
		C = ar
		aB = bi
		N = s
		D = au
		c = as
		O = av
		goto G
	}
	bj = s
	bk = bi
	bl = au
	bm = av
	goto B
aE:
	at = t
	au = t
	av = 2
	goto aF
D:
	m.StepsLeft = b - 1
	Fn6954(m, L, 0, 2)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c6 = m.G1
	if c6 == bn {
		i = L
		j = aw
		k = ax
		l = ay
		n = az
		o = aA
		p = bn
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	switch N {
	case 0:
	case 1:
		bv = C
		bw = O
		goto L
	default:
		e = C
		h = O
		goto e
	}
	P = 4598323
	goto I
J:
	bo = 0
	da = m.G1
	if da == 2 {
		goto aG
	}
	Q = 16921315
	aD = 11
	bp = bo
aH:
	di = m.G1
	if di == 2 {
		goto aI
	}
	bq = bo
aJ:
	dp = m.G1
	if dp == 0 {
		goto aK
	}
	aE = bp
aL:
	dr = m.G1
	br = 0
	if base.B2i32(dr == br)|base.B2i32(bq == br) != 0 {
		goto aM
	}
	bt = Q
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dE = m.G1
	if dE == 1 {
		i = C
		j = aB
		k = N
		l = D
		n = c
		o = P
		p = 2
		goto a
	}
	aG = bu
	goto K
aG:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aC)))
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Q = df
	aD = dg
	bp = dh
	goto aH
aP:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bs
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Q
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bu = 0
	goto h
aI:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bq = do
	goto aJ
aK:
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = dq
	goto aL
aM:
	bs = 0
	m.StepsLeft = b - 1
	ds = Fn5906(m, aE, Q, aD, bs)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aP
	}
	bt = ds
	goto aN
aO:
	bu = bt
	goto h
M:
	bx = bw
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto aQ
	}
	by = 4
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(by+v+4)))
	dJ = m.G0
	bz = 16
	aH = dJ - bz
	m.G0 = aH
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bA
	dK = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	dL = Fn6940(m, dK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bz
	R = base.B2i32(dL == 0)
	x = dI
	goto P
aQ:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	by = 8
	goto aR
Q:
	bB = dM
	goto R
S:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 3) != 0 {
		goto aS
	}
	aN = D
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
	bP = aN
	goto T
aS:
	aI = 0
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	y = x
	bD = aI
aW:
	dV = m.G1
	if dV == 2 {
		goto aX
	}
	aJ = aI
aY:
	d2 = m.G1
	if d2 == 0 {
		goto aZ
	}
	S = bD
	bF = aI
a0:
	d3 = m.G1
	if d3 == 0 {
		goto a1
	}
	T = S
a2:
	d4 = m.G1
	bG = 0
	if base.B2i32(d4 == bG)|base.B2i32(aJ == bG) != 0 {
		goto a3
	}
	aK = y
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	E = aK
	bH = T
a6:
	d8 = m.G1
	if d8 == 0 {
		goto a7
	}
	aL = bH
a8:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aJ == 1) != 0 {
		goto a9
	}
	bJ = E
ba:
	ed = m.G1
	if ed == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	en = m.G1
	if en == 1 {
		i = e
		j = R
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aN = aM
	goto aT
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bC)))
	dU = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	y = dT
	bD = dU
	goto aW
i:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bM
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	aM = 0
	goto c
aX:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aJ = d1
	goto aY
aZ:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	S = bE
	bF = bE & 32768
	goto a0
a1:
	if bF != 0 {
		E = y
		bH = S
		goto a6
	}
	T = int32(uint32(S)>>16) & 15
	goto a2
a3:
	m.StepsLeft = b - 1
	d5 = Fn3097(m, y, T)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bK = y
		bL = T
		bM = 0
		goto i
	}
	aK = d5
	goto a4
a5:
	aM = aK
	goto c
a7:
	d9 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aL = d9
	goto a8
a9:
	m.StepsLeft = b - 1
	eb = Fn3097(m, E, aL)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ec = m.G1
	if ec == bI {
		bK = E
		bL = aL
		bM = bI
		goto i
	}
	bJ = eb
	goto ba
bb:
	aM = bJ
	goto c
aU:
	bO = base.B2i32(c != 2)
	if c != 2 {
		z = bO
		A = aN
		goto W
	}
	aP = e
	aQ = bO
	aR = x
	X = 0
	goto f
U:
	U = 2
	bQ = base.B2i32(c != U)
	if c != U {
		aP = e
		aQ = bQ
		aR = x
		X = U
		goto f
	}
	bR = bQ
	bS = U
	goto V
X:
	V = x
	bU = z
	goto Y
Z:
	bV = eq
	goto aa
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 4) != 0 {
		goto bc
	}
	bW = V
bd:
	F = bW
	goto ac
bc:
	m.StepsLeft = b - 1
	et = Fn352(m, e, A)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = e
		j = z
		k = V
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	bW = et
	goto bd
ad:
	m.StepsLeft = b - 1
	ew = Fn434(m, F)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	W = ew
	goto ae
af:
	m.StepsLeft = b - 1
	ez = Fn351(m, Y, W, h)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = W
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aO = ez
	goto ag
ah:
	m.G0 = v + 16
	m.StepsLeft = b
	return aO
ai:
	aS = 1
	m.StepsLeft = b - 1
	Fn6954(m, X, aS, aS)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == aS {
		i = aP
		j = aQ
		k = aR
		l = X
		n = c
		o = h
		p = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, d int32
	var r, Y, aT, G, Z, H, aU, ca, cb, cc, cd, ce, cf, cg, f, ch int32
	var ci, aV, aa, v, cj, ab, ck, cl, aW, ac, aX, cm, cn, ad, aY, I int32
	var ae, co, aZ, af, cp, cq, cr, cs, ct, a0, cu, cv, w, a1, cw, cx int32
	var cy, cz, cA, cB, cC, ag, cD, a2, J, a3, cE, K, cF, a4, cG, cH int32
	var ah, cI, B, a5, cJ, cK, ai, cL, cM, a6, cN, a7, cO, a8, a9, ba int32
	var cP, cQ, cR, cS, cT, cU, bb, cV, cW, cX, aj, cY, ak, cZ, bc, bd int32
	var be, al, am, an, c0, ao, ap, aq, c1, c2, bf, bg, ar, s, t, as int32
	var c3, bh, c4, at, au, av, bi, bj, bk, bl, bm, L, aw, ax, ay, az int32
	var aA, c5, bn, c6, c7, C, aB, N, D, c, O, c8, P, c9, bo, da int32
	var db, dc, dd, de, aC, df, dg, dh, Q, aD, bp, di, dj, dk, dl, dm int32
	var dn, do, bq, dp, dq, aE, dr, br, bs, ds, dt, bt, du, dv, dw, dx int32
	var dy, dz, dA, aF, dB, dC, dD, bu, dE, aG, dF, bv, bw, dG, bx, e int32
	var h, dH, by, dI, dJ, bz, aH, bA, dK, dL, R, x, dM, bB, dN, aI int32
	var dO, dP, dQ, dR, dS, bC, dT, dU, y, bD, dV, dW, dX, dY, dZ, d0 int32
	var d1, aJ, d2, bE, S, bF, d3, T, d4, bG, d5, d6, aK, d7, E, bH int32
	var d8, d9, aL, ea, eb, bI, ec, bJ, ed, bK, bL, bM, ee, ef, eg, eh int32
	var ei, ej, bN, ek, el, em, aM, en, aN, eo, bO, bP, ep, U, bQ, bR int32
	var bS, z, A, eq, er, bT, V, bU, bV, es, et, eu, bW, F, ev, ew int32
	var ex, W, ey, ez, eA, aO, eB, aP, aQ, aR, X, eC, aS, eD, eE, i int32
	var j, k, l, n, o, p, eF, eG, eH, eI, eJ, eK, q, eL, eM, eN int32
	u = 0
	bX = m.G1
	if bX == 2 {
		goto j
	}
	d = l0
	r = l1
	Y = l2
	aT = u
	G = u
	Z = u
	H = u
	aU = u
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	f = u
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	aa = aT
	v = aU
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	I = aa
	ae = Z
q:
	co = m.G1
	aZ = 0
	if base.B2i32(co == aZ)|base.B2i32(f == aZ) != 0 {
		goto r
	}
	ak = ae
s:
	cZ = m.G1
	if cZ != 0 {
		goto t
	}
	bc = d - 1
	if bc != 0 {
		ao = d
		ap = bc
		aq = ak
		goto d
	}
	bd = 0
	be = 2
u:
	al = bd
	am = ak
	an = be
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	ao = an
	ap = al
	aq = am
d:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	bf = ao
	bg = G
y:
	ar = bf
	s = ap
	t = bg
	as = aq
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	bj = ar
	bk = r
	bl = t
	bm = H
B:
	L = bj
	aw = bk
	ax = s
	ay = bl
	az = as
	aA = bm
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	C = L
	aB = aw
	N = ax
	D = ay
	c = az
	O = aA
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	P = O
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	aG = C
K:
	dF = m.G1
	if dF == 0 {
		e = aG
		h = P
		goto e
	}
	bv = aG
	bw = P
L:
	dG = m.G1
	if dG != 0 {
		goto M
	}
	bx = 4598323
N:
	e = bv
	h = bx
e:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	R = aB
	x = N
P:
	dM = m.G1
	if R != 0 {
		goto Q
	}
	bB = 1
R:
	if bB != 0 {
		goto S
	}
	bP = D
T:
	ep = m.G1
	if ep == 0 {
		goto U
	}
	bR = R
	bS = bP
V:
	z = bR
	A = bS
W:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto X
	}
	bT = 2
	V = bT
	bU = base.B2i32(e == bT)
Y:
	if bU != 0 {
		goto Z
	}
	bV = 1
aa:
	if bV != 0 {
		goto ab
	}
	F = V
ac:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	W = e
ae:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	aO = F
ag:
	eB = m.G1
	if eB == 0 {
		goto ah
	}
	aP = W
	aQ = z
	aR = aO
	X = A
f:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 32
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b2
	r = b9
	Y = b3
	aT = b4
	G = b5
	Z = b6
	H = b7
	aU = b8
	goto k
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
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 32
	m.StepsLeft = b
	return 0
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	f = cg
	goto m
n:
	ci = m.G0
	aV = ci - 16
	m.G0 = aV
	aa = base.B2i32(d <= 0)
	v = aV
	goto o
p:
	if aa == 0 {
		goto al
	}
	ad = 0
	if d < ad {
		L = d
		aw = r
		ax = ad
		ay = G
		az = Z
		aA = H
		goto C
	}
	aY = 2
	al = ad
	am = aY
	an = aY
	goto v
am:
	I = ck
	ae = ab
	goto q
al:
	ab = 2
	ck = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ab)%32)+r-4)))
	cl = m.G0
	aW = 16
	ac = cl - aW
	m.G0 = ac
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aX
	cm = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	cn = Fn6940(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aW
	if cn != 0 {
		goto am
	}
	ao = d
	ap = d
	aq = ab
	goto d
r:
	af = 0
	cp = m.G1
	if cp == 2 {
		goto an
	}
	w = I
	a1 = af
ao:
	cw = m.G1
	if cw == 2 {
		goto ap
	}
	ag = af
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	J = a1
	a3 = af
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	K = J
au:
	cF = m.G1
	a4 = 0
	if base.B2i32(cF == a4)|base.B2i32(ag == a4) != 0 {
		goto av
	}
	ah = w
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	B = ah
	a5 = K
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	ai = a5
aA:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ag == 1) != 0 {
		goto aB
	}
	a7 = B
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cY = m.G1
	if cY == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ae
		o = H
		p = 0
		goto a
	}
	ak = aj
	goto s
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	w = cu
	a1 = cv
	goto ao
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ba
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aj = 0
	goto b
ap:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ag = cC
	goto aq
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	J = a2
	a3 = a2 & 32768
	goto as
at:
	if a3 != 0 {
		B = w
		a5 = J
		goto ay
	}
	K = int32(uint32(J)>>16) & 15
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn3097(m, w, K)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		a8 = w
		a9 = K
		ba = 0
		goto g
	}
	ah = cG
	goto aw
ax:
	aj = ah
	goto b
az:
	cK = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ai = cK
	goto aA
aB:
	m.StepsLeft = b - 1
	cM = Fn3097(m, B, ai)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cN = m.G1
	if cN == a6 {
		a8 = B
		a9 = ai
		ba = a6
		goto g
	}
	a7 = cM
	goto aC
aD:
	aj = a7
	goto b
t:
	bd = I
	be = d
	goto u
w:
	ar = an
	s = al
	t = 0
	as = am
	goto z
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = c2
	bg = 1
	goto y
A:
	if uint32(s) <= uint32(t) {
		goto aE
	}
	bh = t << 2
	c4 = *(*int32)(unsafe.Add(a, uint32(bh+r)))
	at = t + 1
	au = bh
	av = c4
aF:
	bi = base.B2i32(at == s)
	if at == s {
		C = ar
		aB = bi
		N = s
		D = au
		c = as
		O = av
		goto G
	}
	bj = s
	bk = bi
	bl = au
	bm = av
	goto B
aE:
	at = t
	au = t
	av = 2
	goto aF
D:
	m.StepsLeft = b - 1
	Fn6954(m, L, 0, 2)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c6 = m.G1
	if c6 == bn {
		i = L
		j = aw
		k = ax
		l = ay
		n = az
		o = aA
		p = bn
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	switch N {
	case 0:
	case 1:
		bv = C
		bw = O
		goto L
	default:
		e = C
		h = O
		goto e
	}
	P = 4598323
	goto I
J:
	bo = 0
	da = m.G1
	if da == 2 {
		goto aG
	}
	Q = 16921912
	aD = 31
	bp = bo
aH:
	di = m.G1
	if di == 2 {
		goto aI
	}
	bq = bo
aJ:
	dp = m.G1
	if dp == 0 {
		goto aK
	}
	aE = bp
aL:
	dr = m.G1
	br = 0
	if base.B2i32(dr == br)|base.B2i32(bq == br) != 0 {
		goto aM
	}
	bt = Q
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dE = m.G1
	if dE == 1 {
		i = C
		j = aB
		k = N
		l = D
		n = c
		o = P
		p = 2
		goto a
	}
	aG = bu
	goto K
aG:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aC)))
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Q = df
	aD = dg
	bp = dh
	goto aH
aP:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bs
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Q
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bu = 0
	goto h
aI:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bq = do
	goto aJ
aK:
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = dq
	goto aL
aM:
	bs = 0
	m.StepsLeft = b - 1
	ds = Fn5906(m, aE, Q, aD, bs)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aP
	}
	bt = ds
	goto aN
aO:
	bu = bt
	goto h
M:
	bx = bw
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto aQ
	}
	by = 4
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(by+v+4)))
	dJ = m.G0
	bz = 16
	aH = dJ - bz
	m.G0 = aH
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bA
	dK = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	dL = Fn6940(m, dK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bz
	R = base.B2i32(dL == 0)
	x = dI
	goto P
aQ:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	by = 8
	goto aR
Q:
	bB = dM
	goto R
S:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 3) != 0 {
		goto aS
	}
	aN = D
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
	bP = aN
	goto T
aS:
	aI = 0
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	y = x
	bD = aI
aW:
	dV = m.G1
	if dV == 2 {
		goto aX
	}
	aJ = aI
aY:
	d2 = m.G1
	if d2 == 0 {
		goto aZ
	}
	S = bD
	bF = aI
a0:
	d3 = m.G1
	if d3 == 0 {
		goto a1
	}
	T = S
a2:
	d4 = m.G1
	bG = 0
	if base.B2i32(d4 == bG)|base.B2i32(aJ == bG) != 0 {
		goto a3
	}
	aK = y
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	E = aK
	bH = T
a6:
	d8 = m.G1
	if d8 == 0 {
		goto a7
	}
	aL = bH
a8:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aJ == 1) != 0 {
		goto a9
	}
	bJ = E
ba:
	ed = m.G1
	if ed == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	en = m.G1
	if en == 1 {
		i = e
		j = R
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aN = aM
	goto aT
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bC)))
	dU = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	y = dT
	bD = dU
	goto aW
i:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bM
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	aM = 0
	goto c
aX:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aJ = d1
	goto aY
aZ:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	S = bE
	bF = bE & 32768
	goto a0
a1:
	if bF != 0 {
		E = y
		bH = S
		goto a6
	}
	T = int32(uint32(S)>>16) & 15
	goto a2
a3:
	m.StepsLeft = b - 1
	d5 = Fn3097(m, y, T)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bK = y
		bL = T
		bM = 0
		goto i
	}
	aK = d5
	goto a4
a5:
	aM = aK
	goto c
a7:
	d9 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aL = d9
	goto a8
a9:
	m.StepsLeft = b - 1
	eb = Fn3097(m, E, aL)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ec = m.G1
	if ec == bI {
		bK = E
		bL = aL
		bM = bI
		goto i
	}
	bJ = eb
	goto ba
bb:
	aM = bJ
	goto c
aU:
	bO = base.B2i32(c != 2)
	if c != 2 {
		z = bO
		A = aN
		goto W
	}
	aP = e
	aQ = bO
	aR = x
	X = 0
	goto f
U:
	U = 2
	bQ = base.B2i32(c != U)
	if c != U {
		aP = e
		aQ = bQ
		aR = x
		X = U
		goto f
	}
	bR = bQ
	bS = U
	goto V
X:
	V = x
	bU = z
	goto Y
Z:
	bV = eq
	goto aa
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 4) != 0 {
		goto bc
	}
	bW = V
bd:
	F = bW
	goto ac
bc:
	m.StepsLeft = b - 1
	et = Fn352(m, e, A)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = e
		j = z
		k = V
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	bW = et
	goto bd
ad:
	m.StepsLeft = b - 1
	ew = Fn435(m, F)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	W = ew
	goto ae
af:
	m.StepsLeft = b - 1
	ez = Fn351(m, Y, W, h)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = W
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aO = ez
	goto ag
ah:
	m.G0 = v + 16
	m.StepsLeft = b
	return aO
ai:
	aS = 1
	m.StepsLeft = b - 1
	Fn6954(m, X, aS, aS)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == aS {
		i = aP
		j = aQ
		k = aR
		l = X
		n = c
		o = h
		p = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, d int32
	var r, Y, aT, G, Z, H, aU, ca, cb, cc, cd, ce, cf, cg, f, ch int32
	var ci, aV, aa, v, cj, ab, ck, cl, aW, ac, aX, cm, cn, ad, aY, I int32
	var ae, co, aZ, af, cp, cq, cr, cs, ct, a0, cu, cv, w, a1, cw, cx int32
	var cy, cz, cA, cB, cC, ag, cD, a2, J, a3, cE, K, cF, a4, cG, cH int32
	var ah, cI, B, a5, cJ, cK, ai, cL, cM, a6, cN, a7, cO, a8, a9, ba int32
	var cP, cQ, cR, cS, cT, cU, bb, cV, cW, cX, aj, cY, ak, cZ, bc, bd int32
	var be, al, am, an, c0, ao, ap, aq, c1, c2, bf, bg, ar, s, t, as int32
	var c3, bh, c4, at, au, av, bi, bj, bk, bl, bm, L, aw, ax, ay, az int32
	var aA, c5, bn, c6, c7, C, aB, N, D, c, O, c8, P, c9, bo, da int32
	var db, dc, dd, de, aC, df, dg, dh, Q, aD, bp, di, dj, dk, dl, dm int32
	var dn, do, bq, dp, dq, aE, dr, br, bs, ds, dt, bt, du, dv, dw, dx int32
	var dy, dz, dA, aF, dB, dC, dD, bu, dE, aG, dF, bv, bw, dG, bx, e int32
	var h, dH, by, dI, dJ, bz, aH, bA, dK, dL, R, x, dM, bB, dN, aI int32
	var dO, dP, dQ, dR, dS, bC, dT, dU, y, bD, dV, dW, dX, dY, dZ, d0 int32
	var d1, aJ, d2, bE, S, bF, d3, T, d4, bG, d5, d6, aK, d7, E, bH int32
	var d8, d9, aL, ea, eb, bI, ec, bJ, ed, bK, bL, bM, ee, ef, eg, eh int32
	var ei, ej, bN, ek, el, em, aM, en, aN, eo, bO, bP, ep, U, bQ, bR int32
	var bS, z, A, eq, er, bT, V, bU, bV, es, et, eu, bW, F, ev, ew int32
	var ex, W, ey, ez, eA, aO, eB, aP, aQ, aR, X, eC, aS, eD, eE, i int32
	var j, k, l, n, o, p, eF, eG, eH, eI, eJ, eK, q, eL, eM, eN int32
	u = 0
	bX = m.G1
	if bX == 2 {
		goto j
	}
	d = l0
	r = l1
	Y = l2
	aT = u
	G = u
	Z = u
	H = u
	aU = u
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	f = u
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	aa = aT
	v = aU
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	I = aa
	ae = Z
q:
	co = m.G1
	aZ = 0
	if base.B2i32(co == aZ)|base.B2i32(f == aZ) != 0 {
		goto r
	}
	ak = ae
s:
	cZ = m.G1
	if cZ != 0 {
		goto t
	}
	bc = d - 1
	if bc != 0 {
		ao = d
		ap = bc
		aq = ak
		goto d
	}
	bd = 0
	be = 2
u:
	al = bd
	am = ak
	an = be
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	ao = an
	ap = al
	aq = am
d:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	bf = ao
	bg = G
y:
	ar = bf
	s = ap
	t = bg
	as = aq
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	bj = ar
	bk = r
	bl = t
	bm = H
B:
	L = bj
	aw = bk
	ax = s
	ay = bl
	az = as
	aA = bm
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	C = L
	aB = aw
	N = ax
	D = ay
	c = az
	O = aA
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	P = O
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	aG = C
K:
	dF = m.G1
	if dF == 0 {
		e = aG
		h = P
		goto e
	}
	bv = aG
	bw = P
L:
	dG = m.G1
	if dG != 0 {
		goto M
	}
	bx = 4598323
N:
	e = bv
	h = bx
e:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	R = aB
	x = N
P:
	dM = m.G1
	if R != 0 {
		goto Q
	}
	bB = 1
R:
	if bB != 0 {
		goto S
	}
	bP = D
T:
	ep = m.G1
	if ep == 0 {
		goto U
	}
	bR = R
	bS = bP
V:
	z = bR
	A = bS
W:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto X
	}
	bT = 2
	V = bT
	bU = base.B2i32(e == bT)
Y:
	if bU != 0 {
		goto Z
	}
	bV = 1
aa:
	if bV != 0 {
		goto ab
	}
	F = V
ac:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	W = e
ae:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	aO = F
ag:
	eB = m.G1
	if eB == 0 {
		goto ah
	}
	aP = W
	aQ = z
	aR = aO
	X = A
f:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 32
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b2
	r = b9
	Y = b3
	aT = b4
	G = b5
	Z = b6
	H = b7
	aU = b8
	goto k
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
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 32
	m.StepsLeft = b
	return 0
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	f = cg
	goto m
n:
	ci = m.G0
	aV = ci - 16
	m.G0 = aV
	aa = base.B2i32(d <= 0)
	v = aV
	goto o
p:
	if aa == 0 {
		goto al
	}
	ad = 0
	if d < ad {
		L = d
		aw = r
		ax = ad
		ay = G
		az = Z
		aA = H
		goto C
	}
	aY = 2
	al = ad
	am = aY
	an = aY
	goto v
am:
	I = ck
	ae = ab
	goto q
al:
	ab = 2
	ck = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ab)%32)+r-4)))
	cl = m.G0
	aW = 16
	ac = cl - aW
	m.G0 = ac
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aX
	cm = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	cn = Fn6940(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aW
	if cn != 0 {
		goto am
	}
	ao = d
	ap = d
	aq = ab
	goto d
r:
	af = 0
	cp = m.G1
	if cp == 2 {
		goto an
	}
	w = I
	a1 = af
ao:
	cw = m.G1
	if cw == 2 {
		goto ap
	}
	ag = af
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	J = a1
	a3 = af
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	K = J
au:
	cF = m.G1
	a4 = 0
	if base.B2i32(cF == a4)|base.B2i32(ag == a4) != 0 {
		goto av
	}
	ah = w
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	B = ah
	a5 = K
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	ai = a5
aA:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ag == 1) != 0 {
		goto aB
	}
	a7 = B
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cY = m.G1
	if cY == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ae
		o = H
		p = 0
		goto a
	}
	ak = aj
	goto s
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	w = cu
	a1 = cv
	goto ao
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ba
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aj = 0
	goto b
ap:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ag = cC
	goto aq
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	J = a2
	a3 = a2 & 32768
	goto as
at:
	if a3 != 0 {
		B = w
		a5 = J
		goto ay
	}
	K = int32(uint32(J)>>16) & 15
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn3097(m, w, K)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		a8 = w
		a9 = K
		ba = 0
		goto g
	}
	ah = cG
	goto aw
ax:
	aj = ah
	goto b
az:
	cK = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ai = cK
	goto aA
aB:
	m.StepsLeft = b - 1
	cM = Fn3097(m, B, ai)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cN = m.G1
	if cN == a6 {
		a8 = B
		a9 = ai
		ba = a6
		goto g
	}
	a7 = cM
	goto aC
aD:
	aj = a7
	goto b
t:
	bd = I
	be = d
	goto u
w:
	ar = an
	s = al
	t = 0
	as = am
	goto z
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = c2
	bg = 1
	goto y
A:
	if uint32(s) <= uint32(t) {
		goto aE
	}
	bh = t << 2
	c4 = *(*int32)(unsafe.Add(a, uint32(bh+r)))
	at = t + 1
	au = bh
	av = c4
aF:
	bi = base.B2i32(at == s)
	if at == s {
		C = ar
		aB = bi
		N = s
		D = au
		c = as
		O = av
		goto G
	}
	bj = s
	bk = bi
	bl = au
	bm = av
	goto B
aE:
	at = t
	au = t
	av = 2
	goto aF
D:
	m.StepsLeft = b - 1
	Fn6954(m, L, 0, 2)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c6 = m.G1
	if c6 == bn {
		i = L
		j = aw
		k = ax
		l = ay
		n = az
		o = aA
		p = bn
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	switch N {
	case 0:
	case 1:
		bv = C
		bw = O
		goto L
	default:
		e = C
		h = O
		goto e
	}
	P = 4598323
	goto I
J:
	bo = 0
	da = m.G1
	if da == 2 {
		goto aG
	}
	Q = 16893317
	aD = 30
	bp = bo
aH:
	di = m.G1
	if di == 2 {
		goto aI
	}
	bq = bo
aJ:
	dp = m.G1
	if dp == 0 {
		goto aK
	}
	aE = bp
aL:
	dr = m.G1
	br = 0
	if base.B2i32(dr == br)|base.B2i32(bq == br) != 0 {
		goto aM
	}
	bt = Q
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dE = m.G1
	if dE == 1 {
		i = C
		j = aB
		k = N
		l = D
		n = c
		o = P
		p = 2
		goto a
	}
	aG = bu
	goto K
aG:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aC)))
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Q = df
	aD = dg
	bp = dh
	goto aH
aP:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bs
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Q
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bu = 0
	goto h
aI:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bq = do
	goto aJ
aK:
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = dq
	goto aL
aM:
	bs = 0
	m.StepsLeft = b - 1
	ds = Fn5906(m, aE, Q, aD, bs)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aP
	}
	bt = ds
	goto aN
aO:
	bu = bt
	goto h
M:
	bx = bw
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto aQ
	}
	by = 4
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(by+v+4)))
	dJ = m.G0
	bz = 16
	aH = dJ - bz
	m.G0 = aH
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bA
	dK = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	dL = Fn6940(m, dK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bz
	R = base.B2i32(dL == 0)
	x = dI
	goto P
aQ:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	by = 8
	goto aR
Q:
	bB = dM
	goto R
S:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 3) != 0 {
		goto aS
	}
	aN = D
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
	bP = aN
	goto T
aS:
	aI = 0
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	y = x
	bD = aI
aW:
	dV = m.G1
	if dV == 2 {
		goto aX
	}
	aJ = aI
aY:
	d2 = m.G1
	if d2 == 0 {
		goto aZ
	}
	S = bD
	bF = aI
a0:
	d3 = m.G1
	if d3 == 0 {
		goto a1
	}
	T = S
a2:
	d4 = m.G1
	bG = 0
	if base.B2i32(d4 == bG)|base.B2i32(aJ == bG) != 0 {
		goto a3
	}
	aK = y
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	E = aK
	bH = T
a6:
	d8 = m.G1
	if d8 == 0 {
		goto a7
	}
	aL = bH
a8:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aJ == 1) != 0 {
		goto a9
	}
	bJ = E
ba:
	ed = m.G1
	if ed == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	en = m.G1
	if en == 1 {
		i = e
		j = R
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aN = aM
	goto aT
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bC)))
	dU = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	y = dT
	bD = dU
	goto aW
i:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bM
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	aM = 0
	goto c
aX:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aJ = d1
	goto aY
aZ:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	S = bE
	bF = bE & 32768
	goto a0
a1:
	if bF != 0 {
		E = y
		bH = S
		goto a6
	}
	T = int32(uint32(S)>>16) & 15
	goto a2
a3:
	m.StepsLeft = b - 1
	d5 = Fn3097(m, y, T)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bK = y
		bL = T
		bM = 0
		goto i
	}
	aK = d5
	goto a4
a5:
	aM = aK
	goto c
a7:
	d9 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aL = d9
	goto a8
a9:
	m.StepsLeft = b - 1
	eb = Fn3097(m, E, aL)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ec = m.G1
	if ec == bI {
		bK = E
		bL = aL
		bM = bI
		goto i
	}
	bJ = eb
	goto ba
bb:
	aM = bJ
	goto c
aU:
	bO = base.B2i32(c != 2)
	if c != 2 {
		z = bO
		A = aN
		goto W
	}
	aP = e
	aQ = bO
	aR = x
	X = 0
	goto f
U:
	U = 2
	bQ = base.B2i32(c != U)
	if c != U {
		aP = e
		aQ = bQ
		aR = x
		X = U
		goto f
	}
	bR = bQ
	bS = U
	goto V
X:
	V = x
	bU = z
	goto Y
Z:
	bV = eq
	goto aa
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 4) != 0 {
		goto bc
	}
	bW = V
bd:
	F = bW
	goto ac
bc:
	m.StepsLeft = b - 1
	et = Fn352(m, e, A)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = e
		j = z
		k = V
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	bW = et
	goto bd
ad:
	m.StepsLeft = b - 1
	ew = Fn438(m, F)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	W = ew
	goto ae
af:
	m.StepsLeft = b - 1
	ez = Fn351(m, Y, W, h)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = W
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aO = ez
	goto ag
ah:
	m.G0 = v + 16
	m.StepsLeft = b
	return aO
ai:
	aS = 1
	m.StepsLeft = b - 1
	Fn6954(m, X, aS, aS)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == aS {
		i = aP
		j = aQ
		k = aR
		l = X
		n = c
		o = h
		p = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, d int32
	var r, Y, aT, G, Z, H, aU, ca, cb, cc, cd, ce, cf, cg, f, ch int32
	var ci, aV, aa, v, cj, ab, ck, cl, aW, ac, aX, cm, cn, ad, aY, I int32
	var ae, co, aZ, af, cp, cq, cr, cs, ct, a0, cu, cv, w, a1, cw, cx int32
	var cy, cz, cA, cB, cC, ag, cD, a2, J, a3, cE, K, cF, a4, cG, cH int32
	var ah, cI, B, a5, cJ, cK, ai, cL, cM, a6, cN, a7, cO, a8, a9, ba int32
	var cP, cQ, cR, cS, cT, cU, bb, cV, cW, cX, aj, cY, ak, cZ, bc, bd int32
	var be, al, am, an, c0, ao, ap, aq, c1, c2, bf, bg, ar, s, t, as int32
	var c3, bh, c4, at, au, av, bi, bj, bk, bl, bm, L, aw, ax, ay, az int32
	var aA, c5, bn, c6, c7, C, aB, N, D, c, O, c8, P, c9, bo, da int32
	var db, dc, dd, de, aC, df, dg, dh, Q, aD, bp, di, dj, dk, dl, dm int32
	var dn, do, bq, dp, dq, aE, dr, br, bs, ds, dt, bt, du, dv, dw, dx int32
	var dy, dz, dA, aF, dB, dC, dD, bu, dE, aG, dF, bv, bw, dG, bx, e int32
	var h, dH, by, dI, dJ, bz, aH, bA, dK, dL, R, x, dM, bB, dN, aI int32
	var dO, dP, dQ, dR, dS, bC, dT, dU, y, bD, dV, dW, dX, dY, dZ, d0 int32
	var d1, aJ, d2, bE, S, bF, d3, T, d4, bG, d5, d6, aK, d7, E, bH int32
	var d8, d9, aL, ea, eb, bI, ec, bJ, ed, bK, bL, bM, ee, ef, eg, eh int32
	var ei, ej, bN, ek, el, em, aM, en, aN, eo, bO, bP, ep, U, bQ, bR int32
	var bS, z, A, eq, er, bT, V, bU, bV, es, et, eu, bW, F, ev, ew int32
	var ex, W, ey, ez, eA, aO, eB, aP, aQ, aR, X, eC, aS, eD, eE, i int32
	var j, k, l, n, o, p, eF, eG, eH, eI, eJ, eK, q, eL, eM, eN int32
	u = 0
	bX = m.G1
	if bX == 2 {
		goto j
	}
	d = l0
	r = l1
	Y = l2
	aT = u
	G = u
	Z = u
	H = u
	aU = u
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	f = u
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	aa = aT
	v = aU
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	I = aa
	ae = Z
q:
	co = m.G1
	aZ = 0
	if base.B2i32(co == aZ)|base.B2i32(f == aZ) != 0 {
		goto r
	}
	ak = ae
s:
	cZ = m.G1
	if cZ != 0 {
		goto t
	}
	bc = d - 1
	if bc != 0 {
		ao = d
		ap = bc
		aq = ak
		goto d
	}
	bd = 0
	be = 2
u:
	al = bd
	am = ak
	an = be
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	ao = an
	ap = al
	aq = am
d:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	bf = ao
	bg = G
y:
	ar = bf
	s = ap
	t = bg
	as = aq
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	bj = ar
	bk = r
	bl = t
	bm = H
B:
	L = bj
	aw = bk
	ax = s
	ay = bl
	az = as
	aA = bm
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	C = L
	aB = aw
	N = ax
	D = ay
	c = az
	O = aA
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	P = O
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	aG = C
K:
	dF = m.G1
	if dF == 0 {
		e = aG
		h = P
		goto e
	}
	bv = aG
	bw = P
L:
	dG = m.G1
	if dG != 0 {
		goto M
	}
	bx = 4598323
N:
	e = bv
	h = bx
e:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	R = aB
	x = N
P:
	dM = m.G1
	if R != 0 {
		goto Q
	}
	bB = 1
R:
	if bB != 0 {
		goto S
	}
	bP = D
T:
	ep = m.G1
	if ep == 0 {
		goto U
	}
	bR = R
	bS = bP
V:
	z = bR
	A = bS
W:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto X
	}
	bT = 2
	V = bT
	bU = base.B2i32(e == bT)
Y:
	if bU != 0 {
		goto Z
	}
	bV = 1
aa:
	if bV != 0 {
		goto ab
	}
	F = V
ac:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	W = e
ae:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	aO = F
ag:
	eB = m.G1
	if eB == 0 {
		goto ah
	}
	aP = W
	aQ = z
	aR = aO
	X = A
f:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 32
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b2
	r = b9
	Y = b3
	aT = b4
	G = b5
	Z = b6
	H = b7
	aU = b8
	goto k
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
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 32
	m.StepsLeft = b
	return 0
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	f = cg
	goto m
n:
	ci = m.G0
	aV = ci - 16
	m.G0 = aV
	aa = base.B2i32(d <= 0)
	v = aV
	goto o
p:
	if aa == 0 {
		goto al
	}
	ad = 0
	if d < ad {
		L = d
		aw = r
		ax = ad
		ay = G
		az = Z
		aA = H
		goto C
	}
	aY = 2
	al = ad
	am = aY
	an = aY
	goto v
am:
	I = ck
	ae = ab
	goto q
al:
	ab = 2
	ck = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ab)%32)+r-4)))
	cl = m.G0
	aW = 16
	ac = cl - aW
	m.G0 = ac
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aX
	cm = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	cn = Fn6940(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aW
	if cn != 0 {
		goto am
	}
	ao = d
	ap = d
	aq = ab
	goto d
r:
	af = 0
	cp = m.G1
	if cp == 2 {
		goto an
	}
	w = I
	a1 = af
ao:
	cw = m.G1
	if cw == 2 {
		goto ap
	}
	ag = af
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	J = a1
	a3 = af
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	K = J
au:
	cF = m.G1
	a4 = 0
	if base.B2i32(cF == a4)|base.B2i32(ag == a4) != 0 {
		goto av
	}
	ah = w
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	B = ah
	a5 = K
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	ai = a5
aA:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ag == 1) != 0 {
		goto aB
	}
	a7 = B
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cY = m.G1
	if cY == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ae
		o = H
		p = 0
		goto a
	}
	ak = aj
	goto s
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	w = cu
	a1 = cv
	goto ao
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ba
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aj = 0
	goto b
ap:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ag = cC
	goto aq
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	J = a2
	a3 = a2 & 32768
	goto as
at:
	if a3 != 0 {
		B = w
		a5 = J
		goto ay
	}
	K = int32(uint32(J)>>16) & 15
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn3097(m, w, K)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		a8 = w
		a9 = K
		ba = 0
		goto g
	}
	ah = cG
	goto aw
ax:
	aj = ah
	goto b
az:
	cK = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ai = cK
	goto aA
aB:
	m.StepsLeft = b - 1
	cM = Fn3097(m, B, ai)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cN = m.G1
	if cN == a6 {
		a8 = B
		a9 = ai
		ba = a6
		goto g
	}
	a7 = cM
	goto aC
aD:
	aj = a7
	goto b
t:
	bd = I
	be = d
	goto u
w:
	ar = an
	s = al
	t = 0
	as = am
	goto z
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = c2
	bg = 1
	goto y
A:
	if uint32(s) <= uint32(t) {
		goto aE
	}
	bh = t << 2
	c4 = *(*int32)(unsafe.Add(a, uint32(bh+r)))
	at = t + 1
	au = bh
	av = c4
aF:
	bi = base.B2i32(at == s)
	if at == s {
		C = ar
		aB = bi
		N = s
		D = au
		c = as
		O = av
		goto G
	}
	bj = s
	bk = bi
	bl = au
	bm = av
	goto B
aE:
	at = t
	au = t
	av = 2
	goto aF
D:
	m.StepsLeft = b - 1
	Fn6954(m, L, 0, 2)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c6 = m.G1
	if c6 == bn {
		i = L
		j = aw
		k = ax
		l = ay
		n = az
		o = aA
		p = bn
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	switch N {
	case 0:
	case 1:
		bv = C
		bw = O
		goto L
	default:
		e = C
		h = O
		goto e
	}
	P = 4598323
	goto I
J:
	bo = 0
	da = m.G1
	if da == 2 {
		goto aG
	}
	Q = 16921315
	aD = 11
	bp = bo
aH:
	di = m.G1
	if di == 2 {
		goto aI
	}
	bq = bo
aJ:
	dp = m.G1
	if dp == 0 {
		goto aK
	}
	aE = bp
aL:
	dr = m.G1
	br = 0
	if base.B2i32(dr == br)|base.B2i32(bq == br) != 0 {
		goto aM
	}
	bt = Q
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dE = m.G1
	if dE == 1 {
		i = C
		j = aB
		k = N
		l = D
		n = c
		o = P
		p = 2
		goto a
	}
	aG = bu
	goto K
aG:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aC)))
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Q = df
	aD = dg
	bp = dh
	goto aH
aP:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bs
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Q
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bu = 0
	goto h
aI:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bq = do
	goto aJ
aK:
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = dq
	goto aL
aM:
	bs = 0
	m.StepsLeft = b - 1
	ds = Fn5906(m, aE, Q, aD, bs)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aP
	}
	bt = ds
	goto aN
aO:
	bu = bt
	goto h
M:
	bx = bw
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto aQ
	}
	by = 4
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(by+v+4)))
	dJ = m.G0
	bz = 16
	aH = dJ - bz
	m.G0 = aH
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bA
	dK = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	dL = Fn6940(m, dK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bz
	R = base.B2i32(dL == 0)
	x = dI
	goto P
aQ:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	by = 8
	goto aR
Q:
	bB = dM
	goto R
S:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 3) != 0 {
		goto aS
	}
	aN = D
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
	bP = aN
	goto T
aS:
	aI = 0
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	y = x
	bD = aI
aW:
	dV = m.G1
	if dV == 2 {
		goto aX
	}
	aJ = aI
aY:
	d2 = m.G1
	if d2 == 0 {
		goto aZ
	}
	S = bD
	bF = aI
a0:
	d3 = m.G1
	if d3 == 0 {
		goto a1
	}
	T = S
a2:
	d4 = m.G1
	bG = 0
	if base.B2i32(d4 == bG)|base.B2i32(aJ == bG) != 0 {
		goto a3
	}
	aK = y
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	E = aK
	bH = T
a6:
	d8 = m.G1
	if d8 == 0 {
		goto a7
	}
	aL = bH
a8:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aJ == 1) != 0 {
		goto a9
	}
	bJ = E
ba:
	ed = m.G1
	if ed == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	en = m.G1
	if en == 1 {
		i = e
		j = R
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aN = aM
	goto aT
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bC)))
	dU = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	y = dT
	bD = dU
	goto aW
i:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bM
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	aM = 0
	goto c
aX:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aJ = d1
	goto aY
aZ:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	S = bE
	bF = bE & 32768
	goto a0
a1:
	if bF != 0 {
		E = y
		bH = S
		goto a6
	}
	T = int32(uint32(S)>>16) & 15
	goto a2
a3:
	m.StepsLeft = b - 1
	d5 = Fn3097(m, y, T)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bK = y
		bL = T
		bM = 0
		goto i
	}
	aK = d5
	goto a4
a5:
	aM = aK
	goto c
a7:
	d9 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aL = d9
	goto a8
a9:
	m.StepsLeft = b - 1
	eb = Fn3097(m, E, aL)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ec = m.G1
	if ec == bI {
		bK = E
		bL = aL
		bM = bI
		goto i
	}
	bJ = eb
	goto ba
bb:
	aM = bJ
	goto c
aU:
	bO = base.B2i32(c != 2)
	if c != 2 {
		z = bO
		A = aN
		goto W
	}
	aP = e
	aQ = bO
	aR = x
	X = 0
	goto f
U:
	U = 2
	bQ = base.B2i32(c != U)
	if c != U {
		aP = e
		aQ = bQ
		aR = x
		X = U
		goto f
	}
	bR = bQ
	bS = U
	goto V
X:
	V = x
	bU = z
	goto Y
Z:
	bV = eq
	goto aa
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 4) != 0 {
		goto bc
	}
	bW = V
bd:
	F = bW
	goto ac
bc:
	m.StepsLeft = b - 1
	et = Fn352(m, e, A)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = e
		j = z
		k = V
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	bW = et
	goto bd
ad:
	m.StepsLeft = b - 1
	ew = Fn439(m, F)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	W = ew
	goto ae
af:
	m.StepsLeft = b - 1
	ez = Fn351(m, Y, W, h)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = W
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aO = ez
	goto ag
ah:
	m.G0 = v + 16
	m.StepsLeft = b
	return aO
ai:
	aS = 1
	m.StepsLeft = b - 1
	Fn6954(m, X, aS, aS)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == aS {
		i = aP
		j = aQ
		k = aR
		l = X
		n = c
		o = h
		p = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn344(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aE, aF, aG, aH, aI, i, aJ, aK, aL, aM, aN, aO, aP, l, g int32
	var L, V, W, X, N, aQ, aR, aS, aT, aU, aV, aW, n, aX, aY, Y int32
	var Z, O, d, f, aZ, h, a0, a1, P, aa, ab, ac, C, D, a2, ad int32
	var ae, a3, a4, e, a5, a6, r, a7, af, a8, a9, ag, ba, Q, bb, E int32
	var bc, ah, ai, o, j, bd, aj, be, bf, c, bg, R, bh, bi, ak, al int32
	var am, p, an, ao, ap, bj, s, F, bk, aq, bl, bm, G, bn, ar, t int32
	var u, H, bo, bp, as, bq, br, at, I, J, v, bs, au, av, S, K int32
	var bt, aw, T, ax, ay, az, aA, aB, aC, bu, aD, U, bv, w, x, y int32
	var z, A, B, bw, bx, by, bz, bA, bB, k, bC, bD, bE int32
	q = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	l = l0
	g = l2
	L = l3
	V = q
	W = q
	X = q
	N = q
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	n = q
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	O = V
	d = W
	f = X
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	C = O
	D = N
n:
	a2 = m.G1
	ad = 0
	if base.B2i32(a2 == ad)|base.B2i32(n == ad) != 0 {
		goto o
	}
	e = C
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	r = l
r:
	a7 = m.G1
	if r != 0 {
		goto s
	}
	af = 1
t:
	if af != 0 {
		goto u
	}
	E = r
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	o = f
	j = D
x:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	c = E
z:
	bg = m.G1
	if bg == 0 {
		goto A
	}
	R = g
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	s = R
	F = j
D:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 3) != 0 {
		goto E
	}
	G = c
F:
	bn = m.G1
	if G != 0 {
		goto G
	}
	ar = 1
H:
	if ar == 0 {
		I = G
		J = s
		v = e
		goto b
	}
	t = G
	u = s
	H = F
c:
	bo = m.G1
	if bo == 0 {
		goto I
	}
J:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
	at = e
L:
	I = t
	J = u
	v = at
b:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	au = I
	av = J
	S = v
	K = o
N:
	bt = m.G1
	if bt != 0 {
		goto O
	}
	aw = -4713 - S
	T = base.I32_div_u_s(aw, K)
	ax = -1
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = (T^ax)<<(uint(ay)%32) | ay
	az = T
	aA = K + (aw - T*K ^ ax)
P:
	aB = az
	aC = aA
Q:
	bu = m.G1
	if bu != 0 {
		goto R
	}
	aD = aC - 4712
S:
	U = aD
d:
	bv = m.G1
	if bv == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l = aJ
	g = aP
	L = aK
	V = aL
	W = aM
	X = aN
	N = aO
	goto h
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = B
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = A
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 28
	m.StepsLeft = b
	return
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW
	goto j
k:
	aY = m.G0
	Y = aY + -64
	m.G0 = Y
	if base.F64_lt(l1, float64(0)) != 0 {
		goto V
	}
	Z = 584388
W:
	O = base.B2i32(l&1 == 0)
	d = Y
	f = Z
	goto l
V:
	Z = 584400
	goto W
m:
	if O != 0 {
		ac = N
		goto e
	}
	h = l >> 1
	a0 = base.B2i32(1073737110 < h)
	if 1073737110 < h {
		ac = a0
		goto e
	}
	a1 = base.B2i32(h < -4712)
	if h < -4712 {
		au = a1
		av = g
		S = h
		K = f
		goto N
	}
	P = h + 4712
	aa = base.I32_div_u_s(P, f)
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa<<(uint(ab)%32) | ab
	if uint32(P) < uint32(f) {
		U = h
		goto d
	}
	aB = h
	aC = P - f*aa
	goto Q
e:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 9425
	C = d + 48
	D = ac
	goto n
o:
	ae = 1
	m.StepsLeft = b - 1
	a3 = Fn6978(m, l, 43, ae, C)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == ae {
		w = l
		x = g
		y = C
		z = f
		A = D
		B = 0
		goto a
	}
	e = a3
	goto p
q:
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	r = a6
	goto r
s:
	af = a7
	goto t
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(n == 1) != 0 {
		goto X
	}
	Q = r
Y:
	bb = m.G1
	if bb == 0 {
		goto Z
	}
aa:
	E = Q
	goto v
X:
	m.StepsLeft = b - 1
	a9 = Fn6292(m, 16783044, 3)
	a = m.M
	b = m.StepsLeft
	ag = 1
	ba = m.G1
	if ba == ag {
		w = r
		x = g
		y = e
		z = f
		A = D
		B = ag
		goto a
	}
	Q = a9
	goto Y
Z:
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	goto aa
w:
	ah = 1
	ai = f<<(uint(ah)%32) | ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	o = ai
	j = d + 32
	goto x
y:
	aj = 1
	m.StepsLeft = b - 1
	be = Fn6978(m, e, E, aj, j)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == aj {
		w = E
		x = g
		y = e
		z = o
		A = j
		B = 2
		goto a
	}
	c = be
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	R = base.B2i32(c == 0)
	goto B
C:
	if R != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	am = bi & 31
ab:
	p = am - 10
	switch p {
	case 0:
		t = c
		u = p
		H = j
		goto c
	default:
	case 5:
		goto ac
	case 11:
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	bj = *(*int32)(unsafe.Add(a, _consts[3]))
	s = bj
	F = d + 16
	goto D
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ap = base.B2i32(ao != 1)
	if ao != 1 {
		t = ap
		u = p
		H = j
		goto c
	}
	I = ap
	J = p
	v = e
	goto b
ad:
	an = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		t = an
		u = p
		H = j
		goto c
	}
	I = an
	J = p
	v = e
	goto b
f:
	ak = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(ak)%32)&43 != 0 {
		goto af
	}
	al = 0
ag:
	if al != 0 {
		goto ae
	}
	am = c&1 | 20
	goto ab
af:
	al = base.B2i32(uint32(ak) <= 5)
	goto ag
E:
	aq = 1
	m.StepsLeft = b - 1
	bl = Fn6978(m, c, s, aq, F)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == aq {
		w = c
		x = s
		y = e
		z = o
		A = F
		B = 3
		goto a
	}
	G = bl
	goto F
G:
	ar = bn
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	goto J
K:
	as = 1
	m.StepsLeft = b - 1
	bq = Fn6978(m, e, 37, as, d)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == as {
		w = t
		x = u
		y = e
		z = o
		A = H
		B = 4
		goto a
	}
	at = bq
	goto L
M:
	U = v>>1 - 4712
	goto d
O:
	az = S
	aA = au
	goto P
R:
	aD = aB
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(L))) = U
	m.G0 = d - -64
	goto U
}
func Fn482(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a6, a7, a8, a9, ba, t, bb, bc, bd, be, bf, bg, P, Q, aC int32
	var u, aD, ag, bh, bi, bj, bk, bl, bm, bn, o, bo, bp, ah, d, p int32
	var bq, aE, aF, aG, br, bs, ai, bt, bu, aH, bv, R, f, bw, H, bx int32
	var by, bz, bA, bB, I, bC, bD, bE, bF, bG, v, aI, aj, aJ, w, bH int32
	var bI, bJ, bK, bL, bM, bN, J, bO, bP, aK, aL, S, q, bQ, aM, bR int32
	var bS, e, bT, x, bU, bV, aN, aO, ak, K, L, bW, T, al, am, bX int32
	var aP, bY, bZ, aQ, b0, b1, an, b2, aR, b3, ao, aS, aT, b4, b5, b6 int32
	var U, V, W, b7, b8, b9, X, Y, Z, aa, ab, ca, cb, cc, cd, ce int32
	var cf, N, cg, ch, ci, aU, aV, cj, g, ck, O, cl, cm, aW, aX, ap int32
	var ac, i, cn, ad, aq, ar, co, cp, cq, aY, cr, aZ, cs, y, ct, a0 int32
	var c, j, h, cu, cv, cw, cx, cy, cz, cA, a1, as, at, a2, z, ae int32
	var a3, au, av, aw, cB, cC, cD, a4, r, k, l, n, cE, a5, cF, ax int32
	var cG, cH, cI, ay, cJ, az, af, aA, aB, cK, cL, cM, A, B, C, D int32
	var E, F, cN, cO, cP, cQ, cR, cS, G, cT, cU, cV int32
	var cW int64
	s = 0
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	P = l0
	Q = s
	aC = s
	u = s
	aD = s
	ag = s
j:
	bh = m.G1
	if bh == 2 {
		goto k
	}
	o = s
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	d = aC
	p = aD
n:
	bq = m.G1
	aE = 0
	if base.B2i32(bq == aE)|base.B2i32(o == aE) != 0 {
		goto o
	}
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	R = P
	f = ag
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	g = Q
t:
	ck = m.G1
	if ck != 0 {
		goto u
	}
	O = g & 3
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	ap = O
	ac = u
	i = p
x:
	cn = m.G1
	if cn == 0 {
		goto y
	}
	ar = ap
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	cq = m.G1
	if cq == 0 {
		goto C
	}
	aY = ar
D:
	cr = m.G1
	if cr == 0 {
		goto E
	}
	c = aY
	j = g
	h = ac
F:
	cu = m.G1
	if cu == 0 {
		goto G
	}
	au = j
	av = h
	aw = i
H:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	a4 = c
J:
	r = a4
	k = au
	l = av
	n = aw
a:
	cE = m.G1
	if cE == 0 {
		goto K
	}
	ax = r
L:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
	ay = ax
N:
	cJ = m.G1
	if cJ == 0 {
		goto O
	}
	az = ay
	af = k
	aA = l
	aB = n
e:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(o == 5) != 0 {
		goto P
	}
Q:
	cM = m.G1
	if cM == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 24
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	be = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	P = bb
	Q = bg
	aC = bc
	u = bd
	aD = be
	ag = bf
	goto j
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = F
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(G))) = A
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = E
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	m.StepsLeft = b
	return 0
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	o = bn
	goto l
m:
	bp = m.G0
	ah = bp - 32
	m.G0 = ah
	d = ah
	p = ah + 24
	goto n
o:
	aF = 0
	aG = 1
	m.StepsLeft = b - 1
	Fn514(m, p, P, aF, aG)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == aG {
		A = P
		B = Q
		C = u
		D = p
		E = ag
		F = aF
		goto b
	}
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ai
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aH = 9
	bv = base.I32_div_u_s(bu*aH+17, aH)
	R = bv
	f = ai
	goto r
s:
	H = 0
	bx = m.G1
	if bx == 2 {
		goto S
	}
	v = R
	aI = H
	aj = H
	aJ = H
	w = H
T:
	bH = m.G1
	if bH == 2 {
		goto U
	}
	J = H
V:
	bO = m.G1
	if bO == 0 {
		goto W
	}
	S = aI
	q = aJ
X:
	bQ = m.G1
	aM = 0
	if base.B2i32(bQ == aM)|base.B2i32(J == aM) != 0 {
		goto Y
	}
	e = aj
Z:
	bT = m.G1
	if bT != 0 {
		goto aa
	}
	x = base.B2i32(e == 0)
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	ak = x
	K = q
	L = w
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	am = ak
af:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(J == 1) != 0 {
		goto ag
	}
ah:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
	aQ = am
aj:
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto ak
	}
	an = e + 20
	if L&1 != 0 {
		goto al
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(an)))
	aR = b2
am:
	*(*int32)(unsafe.Add(a, uint32(aR))) = v
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ao = an
	aS = b3 & 8
an:
	if aS != 0 {
		goto ao
	}
	aT = 1
ap:
	if aT != 0 {
		goto aq
	}
ar:
	b6 = m.G1
	if b6 == 0 {
		goto as
	}
	U = ao
	V = K
	W = L
d:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(J == 3) != 0 {
		goto at
	}
au:
	b9 = m.G1
	if b9 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = 1
	cj = m.G1
	if cj == aV {
		A = R
		B = Q
		C = u
		D = p
		E = f
		F = aV
		goto b
	}
	g = aU
	goto t
S:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	bD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	v = bC
	aI = bD
	aj = bG
	aJ = bE
	w = bF
	goto T
c:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ab
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aa
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 20
	aU = 0
	goto f
U:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	J = bN
	goto V
W:
	bP = *(*int32)(unsafe.Add(a, _consts[4]))
	aK = 1
	if uint32(v) <= uint32(aK) {
		goto aw
	}
	aL = v
ax:
	S = bP
	q = aL<<2 + 16
	goto X
aw:
	aL = aK
	goto ax
Y:
	m.StepsLeft = b - 1
	bR = Fn2825(m, S, q, 17175504)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		X = S
		Y = aj
		Z = q
		aa = w
		ab = 0
		goto c
	}
	e = bR
	goto Z
aa:
	x = S
	goto ab
ac:
	if x != 0 {
		U = x
		V = q
		W = w
		goto d
	}
	if e&3 != 0 {
		U = x
		V = q
		W = w
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if bV&31 != 12 {
		U = x
		V = q
		W = w
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = aN & -2
	ak = aO
	K = aO
	L = aN
	goto ad
ae:
	T = ak
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 17175504 {
		aQ = T
		goto aj
	}
	al = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if al != 0 {
		T = al
		goto ay
	}
	am = al
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2371(m, K, 17175504)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bY = m.G1
	if bY == aP {
		X = am
		Y = e
		Z = K
		aa = L
		ab = aP
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ao = aQ
	aS = v
	goto an
al:
	aR = an
	goto am
ao:
	aT = b0
	goto ap
aq:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(J == 2) != 0 {
		goto az
	}
aA:
	goto ar
az:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		X = ao
		Y = e
		Z = K
		aa = L
		ab = 2
		goto c
	}
	goto aA
as:
	aU = e
	goto f
at:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16837940)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		X = U
		Y = e
		Z = V
		aa = W
		ab = 3
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = R
	goto v
w:
	if O != 0 {
		az = O
		af = g
		aA = u
		aB = p
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm&31 != 12 {
		az = O
		af = g
		aA = u
		aB = p
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = aW & -2
	ap = aX
	ac = aW
	i = aX
	goto x
y:
	ad = ap
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17175504 {
		aY = ad
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aq != 0 {
		ad = aq
		goto aB
	}
	ar = aq
	goto z
A:
	m.StepsLeft = b - 1
	Fn2371(m, i, 17175504)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		A = ar
		B = g
		C = ac
		D = i
		E = f
		F = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aZ = g + 20
	if ac&1 == 0 {
		goto aC
	}
	y = aZ
aD:
	ct = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+12)) = uint16(ct)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	c = y
	j = a0
	h = base.I32_extend16_s(a0)
	goto F
aC:
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = cs
	goto aD
G:
	switch j {
	case 0:
		goto aE
	case 1:
		goto g
	case 2:
		goto aF
	case 3:
		goto h
	default:
	}
	switch j - 65533 {
	case 0:
		goto h
	default:
	case 2:
		goto g
	}
aF:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cA
	if 0 < h {
		goto aG
	}
	a1 = -2
aH:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(a1)
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto aI
	}
	z = at
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	ae = z << 2
	if ae != 0 {
		goto aK
	}
aL:
	if uint32(z*9) < 2 {
		r = c
		k = z
		l = ae
		n = a2
		goto a
	}
	au = z
	av = ae
	aw = a2
	goto H
g:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	if 0 < h {
		goto aM
	}
	cz = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cz)
	r = c
	k = j
	l = h
	n = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	if 0 < h {
		goto aN
	}
	cx = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cx)
	r = c
	k = j
	l = h
	n = i
	goto a
aE:
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cv)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	r = c
	k = j
	l = h
	n = i
	goto a
aN:
	cw = 3
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cw)
	r = c
	k = j
	l = h
	n = i
	goto a
aM:
	cy = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cy)
	r = c
	k = j
	l = h
	n = i
	goto a
aG:
	a1 = 2
	goto aH
aI:
	z = as
	goto aJ
aK:
	a3 = 16
	base.MemoryCopy(m, c+a3, f+a3, ae)
	goto aL
I:
	m.StepsLeft = b - 1
	cC = Fn522(m, c, 2, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		A = c
		B = au
		C = av
		D = aw
		E = f
		F = 3
		goto b
	}
	a4 = cC
	goto J
K:
	a5 = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5
	cF = *(*int32)(unsafe.Add(a, uint32(a5)))
	cW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = cW
	ax = cF
	goto L
M:
	m.StepsLeft = b - 1
	cH = Fn511(m, d)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		A = ax
		B = k
		C = l
		D = n
		E = f
		F = 4
		goto b
	}
	ay = cH
	goto N
O:
	m.G0 = d + 32
	m.StepsLeft = b
	return ay
P:
	m.StepsLeft = b - 1
	Fn2372(m, af, 16837940)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		A = az
		B = af
		C = aA
		D = aB
		E = f
		F = 5
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bB, bC, bD, bE, bF, j, bG, bH, bI, bJ, bK, bL, bM, c, f int32
	var as, d, aW, aX, o, bN, bO, bP, bQ, bR, bS, bT, k, bU, bV, aY int32
	var at, aZ, bW, bX, bY, N, O, bZ, a0, a1, b0, b1, b2, b3, b4, au int32
	var b5, b6, b7, P, Q, a2, b8, b9, ca, cb, cc, cd, ce, a3, cf, cg int32
	var a4, A, ch, a5, ci, cj, av, ck, cl, cm, cn, a6, co, cp, a7, aw int32
	var cq, cr, cs, ct, cu, cv, ax, cw, cx, cy, a8, cz, R, cA, S, cB int32
	var cC, a9, ay, ba, cD, cE, cF, T, U, cG, az, cH, cI, cJ, cK, cL int32
	var B, cM, cN, cO, cP, cQ, e, C, g, bb, p, cR, cS, cT, cU, cV int32
	var cW, cX, D, cY, E, cZ, c0, aA, aB, c1, bc, c2, c3, q, c4, bd int32
	var c5, h, F, c6, c7, c8, be, c9, da, bf, db, aC, dc, dd, V, de int32
	var df, dg, bg, bh, dh, G, W, X, di, dj, dk, Y, Z, aa, ab, dl int32
	var dm, dn, do, dp, dq, H, dr, ds, dt, ac, bi, du, aD, dv, ad, aE int32
	var dw, aF, dx, dy, dz, dA, dB, aG, dC, dD, dE, ae, bj, bk, dF, dG int32
	var dH, dI, dJ, dK, dL, af, dM, dN, aH, i, ag, dO, bl, dP, dQ, r int32
	var dR, dS, ah, dT, dU, ai, aj, dV, bm, dW, dX, I, s, dY, dZ, ak int32
	var d0, d1, d2, aI, aJ, d3, aK, aL, aM, aN, d4, d5, d6, d7, d8, d9 int32
	var aO, ea, eb, ec, bn, ed, bo, aP, J, ee, ef, eg, aQ, eh, al, ei int32
	var t, ej, bp, ek, l, aR, el, em, en, bq, aS, K, eo, br, ep, bs int32
	var aT, aU, am, eq, an, ao, er, bt, bu, ap, aV, es, aq, bv, ar, et int32
	var eu, ev, bw, ew, ex, bx, by, ey, bz, bA, ez, u, v, w, x, y int32
	var z, eA, eB, eC, eD, eE, eF, n, eG, eH, eI int32
	_ = c7
	L = 0
	bB = m.G1
	if bB == 2 {
		goto m
	}
	c = l0
	f = l1
	as = l2
	d = l3
	aW = L
	aX = L
	o = L
n:
	bN = m.G1
	if bN == 2 {
		goto o
	}
	k = L
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	N = aW
	O = aX
r:
	bZ = m.G1
	a0 = 0
	if base.B2i32(bZ == a0)|base.B2i32(k == a0) != 0 {
		goto s
	}
	R = N
t:
	cA = m.G1
	if cA != 0 {
		goto u
	}
	S = base.B2i32(R != 2)
v:
	cB = m.G1
	if cB == 0 {
		goto w
	}
	T = R
	U = S
x:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	aD = T
z:
	dv = m.G1
	if dv == 0 {
		aP = aD
		J = 3
		goto A
	}
	ad = aD
	aE = U
B:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	bo = aE
D:
	aP = ad
	J = bo
A:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	aQ = aP
F:
	eh = m.G1
	if eh != 0 {
		goto G
	}
	al = base.B2i32(d == 0)
H:
	ei = m.G1
	if ei == 0 {
		goto I
	}
	aR = aQ
J:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	en = m.G1
	if en == 0 {
		goto M
	}
	aS = f
	K = d
N:
	eo = m.G1
	if eo == 0 {
		goto O
	}
	bs = aS
	aT = K
	aU = aR
	am = J
P:
	eq = m.G1
	if eq == 0 {
		goto Q
	}
	aq = bs
	bv = aT
	ar = aU
R:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(k == 5) != 0 {
		goto S
	}
	bw = aq
T:
	ew = m.G1
	if ew == 0 {
		goto U
	}
	by = ar
V:
	ey = m.G1
	if ey == 0 {
		goto W
	}
h:
	ez = m.G1
	if ez == 0 {
		goto X
	}
a:
	m.StepsLeft = b
	return
m:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 28
	bF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = bG
	f = bM
	as = bH
	d = bI
	aW = bJ
	aX = bK
	o = bL
	goto n
c:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = z
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 28
	m.StepsLeft = b
	return
o:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	k = bT
	goto p
q:
	bV = m.G0
	aY = 16
	at = bV - aY
	m.G0 = at
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aZ
	bW = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	m.G0 = at + aY
	bY = *(*int32)(unsafe.Add(a, _consts[5]))
	N = bX
	O = bY
	goto r
s:
	a1 = 0
	b0 = m.G1
	if b0 == 2 {
		goto Y
	}
	P = N
	Q = O
	a2 = a1
Z:
	b8 = m.G1
	if b8 == 2 {
		goto aa
	}
	a3 = a1
ab:
	cf = m.G1
	if cf == 0 {
		goto ac
	}
	A = a2
ad:
	ch = m.G1
	a5 = 0
	if base.B2i32(ch == a5)|base.B2i32(a3 == a5) != 0 {
		goto ae
	}
	av = P
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cz = m.G1
	if cz == 1 {
		u = f
		v = d
		w = N
		x = O
		y = o
		z = 0
		goto c
	}
	R = a8
	goto t
Y:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	b6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	P = b5
	Q = b6
	a2 = b7
	goto Z
ah:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = P
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = A
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	a8 = 0
	goto i
aa:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	a3 = ce
	goto ab
ac:
	cg = m.G0
	a4 = cg - 16
	m.G0 = a4
	A = a4
	goto ad
ae:
	m.StepsLeft = b - 1
	ci = Fn2373(m, P, 18012304)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto ah
	}
	av = ci
	goto af
ag:
	if Q == 3249 {
		goto ai
	}
	cn = *(*int32)(unsafe.Add(a, uint32(av+24)))
	a6 = *(*int32)(unsafe.Add(a, uint32(cn+48)))
	if a6 == 0 {
		aw = 2
		goto j
	}
	m.StepsLeft = b - 1
	co = Fn6327(m, a6, Q, A+12)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if co != 0 {
		goto aj
	}
	a7 = 2
ak:
	aw = a7
j:
	m.G0 = A + 16
	a8 = aw
	goto i
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(av+24)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+52)))
	aw = cm
	goto j
aj:
	a7 = cp
	goto ak
u:
	S = O
	goto v
w:
	if S != 0 {
		ad = R
		aE = S
		goto B
	}
	cC = m.G0
	a9 = 16
	ay = cC - a9
	m.G0 = ay
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ba
	cD = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	m.G0 = ay + a9
	cF = *(*int32)(unsafe.Add(a, _consts[5]))
	T = cE
	U = cF
	goto x
y:
	az = 0
	cH = m.G1
	if cH == 2 {
		goto al
	}
	e = T
	C = U
	g = 7
	bb = az
	p = az
am:
	cR = m.G1
	if cR == 2 {
		goto an
	}
	D = az
ao:
	cY = m.G1
	if cY != 0 {
		goto ap
	}
	E = base.B2i32(e == 0)
aq:
	cZ = m.G1
	if cZ == 0 {
		goto ar
	}
	aB = E
as:
	c1 = m.G1
	bc = 0
	if base.B2i32(c1 == bc)|base.B2i32(D == bc) != 0 {
		goto at
	}
	q = aB
au:
	c4 = m.G1
	if c4 == 0 {
		goto av
	}
	h = e
	F = p
aw:
	c6 = m.G1
	if c6|F == 0 {
		goto ax
	}
	c8 = m.G1
	if h != 0 {
		goto ay
	}
	be = 1
az:
	if be != 0 {
		goto aA
	}
	V = h
aB:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(D == 2) != 0 {
		goto aC
	}
	bg = V
aD:
	bh = bg
aE:
	dh = m.G1
	if dh == 0 {
		goto aF
	}
	G = bh
	W = q
	X = F
f:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(D == 3) != 0 {
		goto aG
	}
aH:
	dk = m.G1
	if dk == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = 1
	du = m.G1
	if du == bi {
		u = f
		v = d
		w = T
		x = U
		y = o
		z = bi
		goto c
	}
	aD = ac
	goto z
al:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 20
	cL = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	cN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = cM
	C = cQ
	g = cN
	bb = cO
	p = cP
	goto am
e:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = ab
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aa
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	ac = 0
	goto d
an:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	D = cX
	goto ao
ap:
	E = bb
	goto aq
ar:
	if E != 0 {
		G = e
		W = E
		X = p
		goto f
	}
	if e&3 != 0 {
		G = e
		W = E
		X = p
		goto f
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aA = c0 & 8
	if aA != 0 {
		G = e
		W = aA
		X = p
		goto f
	}
	aB = aA
	goto as
at:
	m.StepsLeft = b - 1
	c2 = Fn2373(m, e, 18012304)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		Y = e
		Z = aB
		aa = p
		ab = 0
		goto e
	}
	q = c2
	goto au
av:
	bd = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if C != 3249 {
		c5 = *(*int32)(unsafe.Add(a, uint32(bd+48)))
		h = c5
		F = base.B2i32(g != 2)
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bd+52))) = g
	ac = g
	goto d
ax:
	if h == 0 {
		bh = h
		goto aE
	}
	m.StepsLeft = b - 1
	c7 = Fn6330(m, h, C)
	a = m.M
	b = m.StepsLeft
	ac = g
	goto d
ay:
	be = c8
	goto az
aA:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(D == 1) != 0 {
		goto aJ
	}
	aC = h
aK:
	dc = m.G1
	if dc == 0 {
		goto aL
	}
aM:
	V = aC
	goto aB
aJ:
	m.StepsLeft = b - 1
	da = Fn6322(m, 0)
	a = m.M
	b = m.StepsLeft
	bf = 1
	db = m.G1
	if db == bf {
		Y = h
		Z = q
		aa = F
		ab = bf
		goto e
	}
	aC = da
	goto aK
aL:
	dd = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*int32)(unsafe.Add(a, uint32(dd+48))) = aC
	goto aM
aC:
	m.StepsLeft = b - 1
	df = Fn6328(m, V, C, g)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		Y = V
		Z = q
		aa = F
		ab = 2
		goto e
	}
	bg = df
	goto aD
aF:
	ac = g
	goto d
aG:
	m.StepsLeft = b - 1
	Fn2454(m, G)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		Y = G
		Z = W
		aa = X
		ab = 3
		goto e
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aF = 0
	dx = m.G1
	if dx == 2 {
		goto aN
	}
	ae = ad
	bj = aF
	bk = aF
aO:
	dF = m.G1
	if dF == 2 {
		goto aP
	}
	af = aF
aQ:
	dM = m.G1
	if dM == 0 {
		goto aR
	}
	i = bj
	ag = bk
aS:
	dO = m.G1
	bl = 0
	if base.B2i32(dO == bl)|base.B2i32(af == bl) != 0 {
		goto aT
	}
	r = ae
aU:
	dR = m.G1
	if dR == 0 {
		goto aV
	}
	ah = ag
aW:
	dT = m.G1
	if dT == 0 {
		goto aX
	}
	ai = r
	aj = i
aY:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(af == 1) != 0 {
		goto aZ
	}
a0:
	dX = m.G1
	if dX == 0 {
		goto a1
	}
	I = ai
	s = aj
a2:
	dY = m.G1
	if dY == 0 {
		goto a3
	}
	ak = I
a4:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(af == 2) != 0 {
		goto a5
	}
a6:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
	aI = ak
	aJ = s
k:
	d3 = m.G1
	if d3 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ed = m.G1
	if ed == 1 {
		u = f
		v = d
		w = ad
		x = aE
		y = o
		z = 2
		goto c
	}
	bo = bn
	goto D
aN:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ae = dC
	bj = dE
	bk = dD
	goto aO
g:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aN
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aK
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aM
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	bn = 0
	goto l
aP:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	af = dL
	goto aQ
aR:
	dN = m.G0
	aH = dN - 32
	m.G0 = aH
	i = aH
	ag = aH + 28
	goto aS
aT:
	m.StepsLeft = b - 1
	dP = Fn4279(m, ae, ag)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		aK = ae
		aL = i
		aM = ag
		aN = 0
		goto g
	}
	r = dP
	goto aU
aV:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ah = base.B2i32(dS == 0)
	goto aW
aX:
	if ah != 0 {
		I = r
		s = i
		goto a2
	}
	if 4294934527 < uint32(r) {
		aI = r
		aJ = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	dU = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = dU
	aj = i + 16
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16943302, aj)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dW = m.G1
	if dW == bm {
		aK = ai
		aL = aj
		aM = ah
		aN = bm
		goto g
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if uint32(I) < 65536 {
		aI = I
		aJ = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	dZ = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = dZ
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16943355, s)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		aK = ak
		aL = s
		aM = ah
		aN = 2
		goto g
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.G0 = aJ + 32
	bn = aI & 65535
	goto l
E:
	m.StepsLeft = b - 1
	ef = Fn540(m, c, f)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		u = f
		v = d
		w = aP
		x = J
		y = o
		z = 3
		goto c
	}
	aQ = ef
	goto F
G:
	al = o
	goto H
I:
	if al != 0 {
		goto a
	}
	if aQ != 0 {
		goto a
	}
	t = J - 1
	switch t {
	case 0:
		goto a9
	default:
		goto a
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	case 6:
		goto be
	}
b:
	aR = l
	goto J
bc:
	if uint32(d) < 100000000 {
		goto a
	}
	ek = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ek <= 0 {
		goto a
	}
	l = t
	goto b
be:
	bp = base.B2i32(599999999 < uint32(d))
	if 599999999 < uint32(d) {
		l = bp
		goto b
	}
	if as&1 == 0 {
		goto a
	}
	if 500000000 <= uint32(d) {
		l = bp
		goto b
	}
	goto a
bd:
	if uint32(d) < 100000000 {
		goto a
	}
	ej = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ej < 0 {
		l = t
		goto b
	}
	goto a
bb:
	if 600000000 <= uint32(d) {
		l = t
		goto b
	}
	goto a
ba:
	if 500000000 <= uint32(d) {
		l = t
		goto b
	}
	goto a
a9:
	if 100000000 <= uint32(d) {
		l = t
		goto b
	}
	goto a
K:
	m.StepsLeft = b - 1
	Fn536(m, c, f)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		u = f
		v = d
		w = aR
		x = J
		y = al
		z = 4
		goto c
	}
	goto L
M:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	aS = base.B2i32(3 < uint32(bq))
	K = bq
	goto N
O:
	if base.B2i32(aS == 0)&base.B2i32(K != 2) != 0 {
		goto h
	}
	br = K - 65533
	switch br {
	case 0, 2:
		goto h
	default:
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = br
	aT = ep
	aU = base.I32_extend16_s(K)
	am = c + 16
	goto P
Q:
	an = aT
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		by = aU
		goto V
	}
	ao = an - 1
	er = *(*int32)(unsafe.Add(a, uint32(am+ao<<2)))
	if er == 0 {
		an = ao
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	bt = 1
	bu = c + 12
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = bt - 1
	aV = bu + 4
	es = *(*int32)(unsafe.Add(a, uint32(aV)))
	if es == 0 {
		bt = ap
		bu = aV
		goto bg
	}
	if ap == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap + ao + 1
	aq = ap
	bv = ao
	ar = aV
	goto R
S:
	m.StepsLeft = b - 1
	eu = Fn525(m, c, aq)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		u = aq
		v = bv
		w = ar
		x = am
		y = al
		z = 5
		goto c
	}
	bw = eu
	goto T
U:
	if bw == 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = ex << 2
	if bx == 0 {
		goto a
	}
	base.MemoryCopy(m, am, ar, bx)
	m.StepsLeft = b
	return
W:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz
	if by <= bz {
		goto bh
	}
	bA = 1
bi:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bA)
	m.StepsLeft = b
	return
bh:
	bA = -1
	goto bi
X:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto a
}
func Fn688(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bs, bt, bu, bv, bw, y, bx, by, bz, bA, bB, H, av, aw, ax int32
	var I, bC, bD, bE, bF, bG, bH, bI, d, bJ, bK, o, ay, ad, J, bL int32
	var bM, ae, e, p, K, c, bN, az, aA, aB, aC, af, ag, z, l, bO int32
	var aD, bP, bQ, bR, bS, bT, bU, bV, L, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, aE, b4, b5, aF, b6, b7, b8, b9, ca, cb, aG, cc, cd, ce, cf int32
	var cg, aH, ch, N, ci, aI, cj, ck, cl, cm, cn, aJ, co, cp, O, aK int32
	var cq, cr, cs, ct, cu, cv, cw, aL, cx, cy, P, cz, cA, Q, cB, aM int32
	var aN, cC, cD, aO, cE, aP, aQ, cF, cG, cH, cI, cJ, cK, aR, cL, cM int32
	var cN, aS, aT, cO, q, cP, cQ, cR, cS, cT, cU, cV, cW, cX, A, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, aU, c6, c7, aV, c8, c9, da, db, dc int32
	var dd, aW, de, df, dg, dh, di, aX, dj, ah, dk, aY, dl, dm, dn, do int32
	var dp, dq, dr, n, ds, dt, du, dv, dw, dx, dy, ai, dz, aj, dA, dB int32
	var aZ, a0, a1, ak, dC, a2, dD, dE, dF, a3, dG, dH, a4, dI, dJ, dK int32
	var dL, dM, a5, dN, dO, dP, dQ, dR, a6, dS, R, dT, dU, s, dV, a7 int32
	var dW, dX, dY, dZ, d0, d1, d2, S, d3, d4, d5, d6, d7, d8, d9, T int32
	var ea, a8, eb, a9, ec, ed, U, ee, ba, bb, ef, eg, al, eh, bc, ei int32
	var ej, ek, am, el, em, en, an, ao, eo, ep, eq, er, es, bd, et, eu int32
	var ev, ew, ex, ey, ez, ap, eA, eB, eC, be, aq, t, V, eD, bf, W int32
	var eE, eF, eG, bg, eH, u, v, X, eI, Y, eJ, k, eK, bh, eL, eM int32
	var r, eN, B, Z, bi, C, bj, eO, ar, as, at, aa, ab, eP, eQ, eR int32
	var bk, D, w, E, F, eS, eT, bl, au, ac, bm, bn, eU, eV, bo, bp int32
	var eW, eX, eY, eZ, e0, bq, br, f, g, h, i, j, e1, e2, e3, e4 int32
	var e5, e6, G, e7, e8, e9 int32
	_ = eX
	x = 0
	bs = m.G1
	if bs == 2 {
		goto m
	}
	H = l0
	av = x
	aw = x
	ax = x
	I = x
n:
	bC = m.G1
	if bC == 2 {
		goto o
	}
	d = x
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	e = H
	p = av
	K = aw
	c = ax
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	z = K
	l = I
t:
	bO = m.G1
	aD = 0
	if base.B2i32(bO == aD)|base.B2i32(d == aD) != 0 {
		goto u
	}
	N = p
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	q = N
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
z:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	ah = z
B:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	R = q
D:
	dT = m.G1
	if dT == 0 {
		goto E
	}
	s = ah
F:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	ez = m.G1
	if ez != 0 {
		goto I
	}
	ap = 0
J:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	be = s
L:
	aq = ap
	t = l
	V = be
M:
	eD = m.G1
	if eD == 0 {
		goto N
	}
	W = aq
O:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
Q:
	eG = m.G1
	if eG == 0 {
		goto R
	}
	u = e
	v = W
	X = V
S:
	eI = m.G1
	if eI == 0 {
		goto T
	}
	Y = X
U:
	eJ = m.G1
	if eJ == 0 {
		goto V
	}
	k = Y
W:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
	r = u
Y:
	eN = m.G1
	if eN == 0 {
		goto Z
	}
	C = r
	bj = k
aa:
	eO = m.G1
	if eO == 0 {
		goto ab
	}
	at = v
	aa = bj
	ab = t
ac:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
	bk = C
ae:
	D = bk
	w = at
	E = aa
	F = ab
b:
	eS = m.G1
	if eS == 0 {
		goto af
	}
	bl = w
ag:
	au = D
	ac = bl
	bm = E
	bn = F
ah:
	eU = m.G1
	eV = m.G1
	if eV != 0 {
		goto ai
	}
	bo = base.B2i32(ac == 0)
aj:
	if bo != 0 {
		goto ak
	}
	bp = 1
al:
	if bp != 0 {
		goto am
	}
an:
	eZ = m.G1
	if eZ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	by = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	H = bx
	av = bB
	aw = by
	ax = bz
	I = bA
	goto n
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = j
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = i
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	m.StepsLeft = b
	return 0
o:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	d = bI
	goto p
q:
	bK = m.G0
	o = bK - 4160
	m.G0 = o
	ay = 0
	base.MemoryFill(m, o+12, ay, int32(4148))
	ad = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	if J == ay {
		goto e
	}
	if J&3 != 0 {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J&-65536)))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bL+16))))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = bM
e:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = ae
	*(*uint8)(unsafe.Add(a, uint32(o)+44)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	e = J
	p = ad
	K = base.B2i32(ad == ae)
	c = o
	goto r
s:
	if K != 0 {
		af = K
		ag = I
		goto f
	}
	az = p & 3
	if az != 0 {
		af = az
		ag = I
		goto f
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = base.B2i32(aB&31 == 5)
	if aB&31 == 5 {
		aq = p
		t = aC
		V = aA
		goto M
	}
	af = aA
	ag = aC
f:
	z = af
	l = ag
	goto t
u:
	bP = m.G1
	if bP == 2 {
		goto ap
	}
	L = p
aq:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto ar
	}
	aE = 0
as:
	if base.B2i32(bW == 0)|base.B2i32(aE == 0) != 0 {
		goto at
	}
	aF = L
au:
	b6 = m.G1
	if b6 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		f = e
		g = p
		h = z
		i = l
		j = 0
		goto a
	}
	N = aH
	goto v
ap:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	L = bV
	goto aq
aw:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aG
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = L
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aG
	aH = 0
	goto g
ar:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aE = b3
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn4447(m, L, 11, 16898453, 3441)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto aw
	}
	aF = b4
	goto au
av:
	aH = aF
	goto g
w:
	aI = 0
	cj = m.G1
	if cj == 2 {
		goto ax
	}
	O = N
	aK = aI
ay:
	cq = m.G1
	if cq == 2 {
		goto az
	}
	aL = aI
aA:
	cx = m.G1
	if cx == 0 {
		goto aB
	}
	P = aK
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	Q = O
aE:
	cB = m.G1
	aM = 0
	if base.B2i32(cB == aM)|base.B2i32(aL == aM) != 0 {
		goto aF
	}
aG:
	cD = m.G1
	if cD == 0 {
		goto aH
	}
	aO = Q
aI:
	cE = m.G1
	if cE == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aT = 1
	cO = m.G1
	if cO == aT {
		f = e
		g = N
		h = z
		i = l
		j = aT
		goto a
	}
	q = aS
	goto x
ax:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cp = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	O = co
	aK = cp
	goto ay
aK:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aN
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = P
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aS = 0
	goto h
az:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aL = cw
	goto aA
aB:
	cy = *(*int32)(unsafe.Add(a, uint32(O+12)))
	P = cy
	goto aC
aD:
	if P != 0 {
		aO = O
		goto aI
	}
	cA = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = cA
	goto aE
aF:
	aN = 0
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16834645, aN)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aK
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(P - -64)))
	if aP != 0 {
		goto aL
	}
	aQ = aO
aM:
	aS = aQ
	goto h
aL:
	aQ = aP
	goto aM
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	goto z
A:
	cR = m.G1
	if cR == 2 {
		goto aN
	}
	A = q
aO:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto aP
	}
	aU = 0
aQ:
	if base.B2i32(cY == 0)|base.B2i32(aU == 0) != 0 {
		goto aR
	}
	aV = A
aS:
	c8 = m.G1
	if c8 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dj = m.G1
	if dj == 1 {
		f = e
		g = q
		h = z
		i = l
		j = 2
		goto a
	}
	ah = aX
	goto B
aN:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	A = cX
	goto aO
aU:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + aW
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = A
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + aW
	aX = 0
	goto i
aP:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aU = c5
	goto aQ
aR:
	m.StepsLeft = b - 1
	c6 = Fn3383(m, A, A)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aU
	}
	aV = c6
	goto aS
aT:
	aX = aV
	goto i
C:
	aY = 0
	dl = m.G1
	if dl == 2 {
		goto aV
	}
	n = q
aW:
	ds = m.G1
	if ds == 2 {
		goto aX
	}
	ai = aY
aY:
	dz = m.G1
	if dz != 0 {
		goto aZ
	}
	aj = base.B2i32(n == 0)
a0:
	dA = m.G1
	dB = m.G1
	if dB != 0 {
		goto a1
	}
	if aj != 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aZ&2048 != 0 {
		goto c
	}
	a0 = base.B2i32(aZ&16415 != 16389)
a2:
	if a0 != 0 {
		goto a3
	}
	a1 = 1
a4:
	ak = 0
	dC = m.G1
	if base.B2i32(dC == ak)|base.B2i32(ai == ak) != 0 {
		goto a5
	}
	a2 = ak
a6:
	if a2 != 0 {
		goto a7
	}
a8:
	dE = m.G1
	if dE == 0 {
		goto a9
	}
c:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(ai == 1) != 0 {
		goto ba
	}
bb:
	dH = m.G1
	if dH == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dS = m.G1
	if dS == 1 {
		f = e
		g = q
		h = ah
		i = l
		j = 3
		goto a
	}
	R = a6
	goto D
aV:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	n = dr
	goto aW
k:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a4
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + a5
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = n
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + a5
	a6 = 0
	goto j
aX:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	ai = dy
	goto aY
aZ:
	aj = aY
	goto a0
a1:
	a0 = aj
	goto a2
a3:
	a1 = dA
	goto a4
a5:
	a2 = a1
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5918(m, n)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		a4 = 0
		goto k
	}
	goto a8
a9:
	a6 = n
	goto j
ba:
	m.StepsLeft = b - 1
	Fn2455(m, n)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dG = m.G1
	if dG == a3 {
		a4 = a3
		goto k
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	s = dU
	goto F
G:
	a7 = 0
	dW = m.G1
	if dW == 2 {
		goto bd
	}
	S = s
be:
	d3 = m.G1
	if d3 == 2 {
		goto bf
	}
	T = a7
bg:
	ea = m.G1
	if ea != 0 {
		goto bh
	}
	a8 = base.B2i32(S == 0)
bi:
	eb = m.G1
	if eb == 0 {
		goto bj
	}
	U = S
bk:
	ee = m.G1
	ba = 0
	if base.B2i32(ee == ba)|base.B2i32(T == ba) != 0 {
		goto bl
	}
bm:
	eg = m.G1
	if eg == 0 {
		goto bn
	}
	al = U
bo:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(T == 1) != 0 {
		goto bp
	}
bq:
	ej = m.G1
	if ej == 0 {
		goto br
	}
	am = al
bs:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(T == 2) != 0 {
		goto bt
	}
bu:
	en = m.G1
	if en == 0 {
		goto bv
	}
l:
	ey = m.G1
	if ey == 1 {
		f = e
		g = R
		h = s
		i = l
		j = 4
		goto a
	}
	goto H
bd:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	S = d2
	goto be
d:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = ao
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + bd
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = an
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + bd
	goto l
bf:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	T = d9
	goto bg
bh:
	a8 = a7
	goto bi
bj:
	if a8 != 0 {
		ed = *(*int32)(unsafe.Add(a, _consts[7]))
		U = ed
		goto bk
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	ec = base.B2i32(a9 < 0)
	if a9 < 0 {
		al = ec
		goto bo
	}
	goto l
bl:
	bb = 0
	m.StepsLeft = b - 1
	Fn2345(m, U, 16834645, bb)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		an = U
		ao = bb
		goto d
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	bc = 1
	ei = m.G1
	if ei == bc {
		an = al
		ao = bc
		goto d
	}
	goto bq
br:
	ek = *(*int32)(unsafe.Add(a, _consts[7]))
	am = ek
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2345(m, am, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		an = am
		ao = 2
		goto d
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ap = R
	goto J
K:
	m.StepsLeft = b - 1
	eB = Fn3444(m, s)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		f = e
		g = ap
		h = s
		i = l
		j = 5
		goto a
	}
	be = eB
	goto L
N:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	W = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	Fn691(m, e, W)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		f = e
		g = W
		h = V
		i = t
		j = 6
		goto a
	}
	goto Q
R:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = bg
	v = eH
	X = base.B2i32(bg == 0)
	goto S
T:
	if X != 0 {
		au = u
		ac = v
		bm = X
		bn = t
		goto ah
	}
	Y = base.B2i32(v == 0)
	goto U
V:
	if Y != 0 {
		C = u
		bj = Y
		goto aa
	}
	k = c - -64
	goto W
X:
	bh = 1
	m.StepsLeft = b - 1
	eL = Fn8174(m, k, bh, u, v)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == bh {
		f = u
		g = v
		h = k
		i = t
		j = 7
		goto a
	}
	r = eL
	goto Y
Z:
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(B) <= uint32(r) {
		D = r
		w = 0
		E = k
		F = B
		goto b
	}
	Z = B - r
	if Z == 0 {
		D = r
		w = Z
		E = k
		F = B
		goto b
	}
	bi = r + k
	base.MemoryCopy(m, k, bi, Z)
	D = bi
	w = Z
	E = k
	F = B
	goto b
ab:
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if as == ar {
		D = C
		w = ar
		E = as
		F = t
		goto b
	}
	at = ar
	aa = as
	ab = c - -64
	goto ac
ad:
	m.StepsLeft = b - 1
	eQ = Fn5919(m, aa, ab, C)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = C
		g = at
		h = aa
		i = ab
		j = 8
		goto a
	}
	bk = eQ
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	eT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = eT
	goto ag
ai:
	bo = au
	goto aj
ak:
	bp = eU
	goto al
am:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(d == 9) != 0 {
		goto bw
	}
bx:
	goto an
bw:
	m.StepsLeft = b - 1
	eX = Fn8165(m, ac)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		f = au
		g = ac
		h = bm
		i = bn
		j = 9
		goto a
	}
	goto bx
ao:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 4160
	if bq != 0 {
		goto by
	}
	br = e0
bz:
	m.StepsLeft = b
	return br
by:
	br = bq
	goto bz
}
func Fn721(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, av, aw, ax, ay, az, l, aA, aB, aC, aD, aE, aF, c, f, x int32
	var W, X, y, aG, aH, aI, aJ, aK, aL, aM, g, aN, aO, Y, n, h int32
	var aP, aQ, Z, aa, K, D, e, aR, E, L, N, aS, ab, aT, aU, ac int32
	var aV, ad, aW, ae, F, i, j, aX, aY, aZ, a0, a1, a2, af, a3, a4 int32
	var d, O, a5, a6, a7, a8, a9, ba, bb, ag, bc, ah, bd, ai, aj, be int32
	var bf, bg, bh, bi, bj, bk, ak, bl, bm, bn, bo, bp, bq, br, al, bs int32
	var bt, o, P, bu, am, bv, bw, bx, by, bz, bA, bB, bC, an, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, ao, bR, bS, bT int32
	var ap, aq, bU, G, bV, H, bW, bX, bY, I, bZ, z, A, B, C, b0 int32
	var b1, b2, Q, R, S, T, b3, b4, J, b5, b6, b7, ar, as, U, at int32
	var au, b8, b9, ca, V, cb, cc, cd, p, q, r, s, t, u, ce, cf int32
	var cg, ch, ci, cj, v, ck, cl, cm int32
	var w int64
	_ = bv
	k = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	c = l0
	f = l1
	x = k
	W = k
	X = k
	y = k
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	g = k
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	n = W
	h = X
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	K = x
	D = n
	e = y
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	N = K
m:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(g == ab) != 0 {
		goto n
	}
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ac = N
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	F = f
	i = ac
	j = D
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	G = F
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	H = G
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	I = H
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	z = I
	A = i
	B = j
	C = e
b:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	Q = z
	R = A
	S = B
	T = C
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	J = c
F:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	b7 = m.G1
	if b7 == 0 {
		goto I
	}
	ar = J
	as = Q
	U = R
	at = S
	au = T
J:
	b8 = m.G1
	if b8 == 0 {
		goto K
	}
	V = ar
L:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	cd = m.G1
	if cd == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 24
	az = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aA
	f = aF
	x = aB
	W = aC
	X = aD
	y = aE
	goto e
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = u
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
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
	g = aM
	goto g
h:
	aO = m.G0
	Y = aO + -64
	m.G0 = Y
	n = base.B2i32(c == 0)
	h = Y
	goto i
j:
	if n != 0 {
		z = f
		A = x
		B = n
		C = y
		goto b
	}
	if c&3 != 0 {
		z = f
		A = x
		B = n
		C = y
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		z = f
		A = x
		B = n
		C = y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = Z & -2
	K = aa
	D = aa
	e = Z
	goto k
l:
	E = K
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17181016 {
		ac = E
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if L != 0 {
		E = L
		goto P
	}
	N = L
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, D, 17181016)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		p = c
		q = f
		r = N
		s = D
		t = e
		u = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ad = c + 20
	if e&1 == 0 {
		goto Q
	}
	ae = ad
R:
	F = base.B2i32(f != 0)
	i = ae
	j = h + 8
	goto s
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aW
	goto R
t:
	aY = m.G1
	if aY == 2 {
		goto S
	}
	d = j
	O = F
T:
	a5 = m.G1
	if a5 == 2 {
		goto U
	}
	ag = k
V:
	bc = m.G1
	if d != 0 {
		goto W
	}
	ah = 1
X:
	if ah != 0 {
		goto Y
	}
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 1
	bU = m.G1
	if bU == aq {
		p = c
		q = F
		r = i
		s = j
		t = e
		u = aq
		goto a
	}
	G = ap
	goto u
S:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	d = a3
	O = a4
	goto T
ab:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = d
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	ap = 0
	goto c
U:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ag = bb
	goto V
W:
	ah = bc
	goto X
Y:
	bd = m.G1
	ai = 0
	if base.B2i32(bd == ai)|base.B2i32(ag == ai) != 0 {
		goto ac
	}
ad:
	bJ = m.G1
	if bJ == 0 {
		goto ae
	}
	goto Z
ac:
	aj = 0
	be = m.G1
	if be == 2 {
		goto af
	}
	ak = aj
ag:
	bl = m.G1
	if bl == 2 {
		goto ah
	}
	al = aj
ai:
	bs = m.G1
	if bs == 0 {
		goto aj
	}
	P = ak
ak:
	bu = m.G1
	am = 0
	if base.B2i32(bu == am)|base.B2i32(al == am) != 0 {
		goto al
	}
am:
	bx = m.G1
	if bx == 0 {
		goto an
	}
ao:
	bI = m.G1
	if bI == 1 {
		goto ab
	}
	goto ad
af:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ak = bk
	goto ag
ap:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + an
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = P
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + an
	goto ao
ah:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	al = br
	goto ai
aj:
	bt = m.G0
	o = bt - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 785
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16849552
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16886452
	*(*int32)(unsafe.Add(a, uint32(o))) = 16787752
	P = o
	goto ak
al:
	m.StepsLeft = b - 1
	bv = Fn8169(m, 18622928, 16974679, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	ap = 1
	goto c
v:
	if G == 0 {
		Q = G
		R = i
		S = j
		T = e
		goto D
	}
	H = h + 8
	goto w
x:
	m.StepsLeft = b - 1
	bX = Fn581(m, i, H)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		p = c
		q = H
		r = i
		s = j
		t = e
		u = 2
		goto a
	}
	I = bX
	goto y
z:
	if I == 0 {
		ar = c
		as = I
		U = i
		at = j
		au = e
		goto J
	}
	m.G0 = h - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16816245)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		p = c
		q = z
		r = A
		s = B
		t = C
		u = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	J = b4
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16787601, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		p = J
		q = Q
		r = R
		s = S
		t = T
		u = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	ca = *(*int32)(unsafe.Add(a, _consts[8]))
	V = ca
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16810140, h)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = V
		q = as
		r = U
		s = at
		t = au
		u = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, aV, aW, aX, aY, aZ, p, a0, a1, a2, a3, a4, O, P, q, au int32
	var av, a5, a6, a7, a8, a9, ba, bb, f, bc, bd, Q, be, aw, bf, bg int32
	var d, b, x, r, bh, R, bi, ax, bj, bk, ay, y, bl, az, bm, s int32
	var bn, g, bo, bp, aA, bq, br, S, T, bs, aB, bt, bu, U, bv, aC int32
	var bw, bx, aD, aE, by, bz, V, W, bA, X, bB, bC, bD, bE, bF, z int32
	var bG, bH, bI, bJ, t, A, Y, Z, bK, bL, bM, bN, bO, bP, bQ, B int32
	var bR, aF, bS, bT, h, bU, C, bV, aG, aH, aa, bW, bX, aI, bY, ab int32
	var bZ, ac, b0, b1, b2, ad, ae, af, ag, b3, b4, b5, b6, b7, b8, D int32
	var b9, ca, cb, ah, aJ, cc, ai, cd, e, ce, E, cf, cg, ch, ci, cj int32
	var ck, F, cl, cm, cn, co, G, aj, ak, al, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aK, aL, cx, cy, aM, cz, cA, cB, cC, cD, cE, cF, H, cG int32
	var cH, cI, aN, cJ, n, cK, cL, I, cM, cN, cO, J, cP, am, aO, cQ int32
	var an, cR, ao, aP, u, v, o, cS, aQ, ap, aq, cT, cU, K, cV, cW int32
	var cX, aR, ar, as, cY, cZ, L, c0, c1, c2, aS, aT, aU, c3, c4, at int32
	var c5, c6, c7, i, j, k, l, c8, c9, da, db, dc, dd, w, de, df int32
	var dg int32
	N = 0
	aV = m.G1
	if aV == 2 {
		goto i
	}
	O = l0
	P = l1
	q = l2
	au = N
	av = N
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	f = N
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	d = O
	b = P
	x = au
	r = av
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	R = x
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	y = R
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	s = y
t:
	bn = m.G1
	if bn == 0 {
		goto u
	}
	T = s
v:
	bs = m.G1
	aB = 0
	if base.B2i32(bs == aB)|base.B2i32(f == aB) != 0 {
		goto w
	}
	U = T
x:
	bv = m.G1
	if bv == 0 {
		u = d
		v = b
		o = U
		goto c
	}
	aC = U
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	W = aC
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	ai = W
C:
	cd = m.G1
	if cd == 0 {
		u = d
		v = b
		o = ai
		goto c
	}
	e = ai
a:
	ce = m.G1
	if ce != 0 {
		goto D
	}
	E = r + 12
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	n = E
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	I = e
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	J = I
K:
	cP = m.G1
	if cP == 0 {
		goto L
	}
	aP = d
M:
	u = aP
	v = n
	o = J
c:
	cS = m.G1
	if cS == 0 {
		goto N
	}
	aQ = u
	ap = v
	aq = o
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	K = aQ
Q:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
S:
	cX = m.G1
	if cX == 0 {
		goto T
	}
	aR = K
	ar = ap
	as = aq
U:
	cY = m.G1
	if cY == 0 {
		goto V
	}
	L = aR
W:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	c2 = m.G1
	if c2 == 0 {
		goto Z
	}
	aS = L
	aT = ar
	aU = as
aa:
	c3 = m.G1
	if c3 == 0 {
		goto ab
	}
	at = aS
ac:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
ae:
	c7 = m.G1
	if c7 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = a0
	P = a4
	q = a1
	au = a2
	av = a3
	goto j
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = l
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = c
	return 0
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto l
m:
	bd = m.G0
	Q = bd - 16
	m.G0 = Q
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aw
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	d = be
	b = aw
	x = bg
	r = Q
	goto n
o:
	if x != 0 {
		aQ = d
		ap = b
		aq = x
		goto O
	}
	R = base.B2i32(d&1 == 0)
	goto p
q:
	if R != 0 {
		goto d
	}
	if b&1 == 0 {
		goto d
	}
	ax = 1
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bj&ax != 0 {
		goto d
	}
	if b < d {
		u = d
		v = b
		o = ax
		goto c
	}
	bk = base.B2i32(d < b)
	if d < b {
		goto ag
	}
	ay = 0
ah:
	u = bk
	v = b
	o = ay
	goto c
d:
	y = base.B2i32(d == 0)
	goto r
ag:
	ay = -1
	goto ah
s:
	if y != 0 {
		e = y
		goto a
	}
	az = d & 3
	if az != 0 {
		e = az
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	s = bm&31 - 4
	goto t
u:
	switch s {
	case 0:
		aC = s
		goto y
	case 1:
	default:
		e = s
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != bo {
		e = g
		goto a
	}
	if b == 0 {
		e = g
		goto a
	}
	if b&3 != 0 {
		e = g
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if bp&31 != 5 {
		e = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bq = base.B2i32(aA != g)
	if aA != g {
		e = bq
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	S = br & 4
	if S != 0 {
		e = S
		goto a
	}
	T = S
	goto v
w:
	m.StepsLeft = c - 1
	bt = Fn5994(m, d, b)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		i = d
		j = b
		k = T
		l = 0
		goto b
	}
	U = bt
	goto x
z:
	bx = base.B2i32(b == 0)
	if b == 0 {
		e = bx
		goto a
	}
	aD = b & 3
	if aD != 0 {
		e = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	by = base.B2i32(aE&31 != 4)
	if aE&31 != 4 {
		e = by
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	V = bz & 2
	if V != 0 {
		e = V
		goto a
	}
	W = V
	goto A
B:
	X = 0
	bB = m.G1
	if bB == 2 {
		goto ai
	}
	t = d
	A = b
	Y = X
	Z = X
aj:
	bK = m.G1
	if bK == 2 {
		goto ak
	}
	B = X
al:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(B == aF) != 0 {
		goto am
	}
	h = Y
an:
	bU = m.G1
	if bU != 0 {
		goto ao
	}
	C = base.B2i32(h == 2)
ap:
	bV = m.G1
	if bV == 0 {
		goto aq
	}
	aa = t
ar:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(B == 1) != 0 {
		goto as
	}
	ab = aa
at:
	bZ = m.G1
	if bZ == 0 {
		goto au
	}
	ac = ab
av:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(B == 2) != 0 {
		goto aw
	}
ax:
	b2 = m.G1
	if b2 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = 1
	cc = m.G1
	if cc == aJ {
		i = d
		j = b
		k = W
		l = aJ
		goto b
	}
	ai = ah
	goto C
ai:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	t = bG
	A = bJ
	Y = bH
	Z = bI
	goto aj
f:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ag
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = af
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	ah = 0
	goto e
ak:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	B = bQ
	goto al
am:
	m.StepsLeft = c - 1
	bS = Fn4253(m, t, A)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ad = t
		ae = Y
		af = Z
		ag = 0
		goto f
	}
	h = bS
	goto an
ao:
	C = Z
	goto ap
aq:
	if C != 0 {
		ac = t
		goto av
	}
	aG = 0
	aH = base.B2i32(h&1 == aG)
	if aH != aG {
		aa = aH
		goto ar
	}
	ah = h >> 1
	goto e
as:
	m.StepsLeft = c - 1
	bX = Fn4254(m, h)
	a = m.M
	c = m.StepsLeft
	aI = 1
	bY = m.G1
	if bY == aI {
		ad = aa
		ae = h
		af = C
		ag = aI
		goto f
	}
	ab = bX
	goto at
au:
	ah = ab
	goto e
aw:
	m.StepsLeft = c - 1
	Fn1830(m, ac, A, 16836136)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ad = ac
		ae = h
		af = C
		ag = 2
		goto f
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	E = b
	goto E
F:
	cg = m.G1
	if cg == 2 {
		goto az
	}
	G = d
	aj = 135
	ak = 1
	al = E
aA:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto aB
	}
	aK = 0
aC:
	if base.B2i32(cp == 0)|base.B2i32(aK == 0) != 0 {
		goto aD
	}
	aM = G
aE:
	cz = m.G1
	if cz == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = m.G1
	if cJ == 1 {
		i = d
		j = E
		k = e
		l = 2
		goto b
	}
	n = aN
	goto G
az:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	co = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cl
	aj = cm
	ak = cn
	al = co
	goto aA
aG:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = al
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	aN = 0
	goto g
aB:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aK = cw
	goto aC
aD:
	aL = 1
	m.StepsLeft = c - 1
	cx = Fn7002(m, G, aj, ak, al, aL)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == aL {
		goto aG
	}
	aM = cx
	goto aE
aF:
	aN = aM
	goto g
H:
	cL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	I = cL
	goto I
J:
	m.StepsLeft = c - 1
	cN = Fn1615(m, n, d, I)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = d
		j = n
		k = I
		l = 3
		goto b
	}
	J = cN
	goto K
L:
	am = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if am == 0 {
		goto h
	}
	if am&3 != 0 {
		goto h
	}
	aO = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cQ&2048 == aO {
		an = aO
		goto aH
	}
h:
	an = 6
aH:
	if an != 0 {
		aR = an
		ar = n
		as = J
		goto U
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	if ao != 0 {
		aS = ao
		aT = n
		aU = J
		goto aa
	}
	aP = ao
	goto M
N:
	m.G0 = r + 16
	m.StepsLeft = c
	return o
P:
	cU = *(*int32)(unsafe.Add(a, _consts[8]))
	K = cU
	goto Q
R:
	m.StepsLeft = c - 1
	Fn2345(m, K, 16879535, 0)
	a = m.M
	c = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		i = K
		j = ap
		k = aq
		l = 4
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	L = cZ
	goto W
X:
	m.StepsLeft = c - 1
	Fn2345(m, L, 16785932, 0)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = L
		j = ar
		k = as
		l = 5
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	c4 = *(*int32)(unsafe.Add(a, _consts[8]))
	at = c4
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn2345(m, at, 16879535, 0)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = at
		j = aT
		k = aU
		l = 6
		goto b
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, aN, aO, n, e, c int32
	var am, an, N, aP, aQ, aR, aS, aT, aU, aV, d, aW, aX, ao, w, q int32
	var aY, W, X, x, O, aZ, ap, Y, a0, aq, a1, a2, ar, P, s, f int32
	var a3, Q, a4, a5, a6, as, a7, at, y, a8, au, R, o, a9, z, ba int32
	var bb, bc, Z, bd, A, S, be, bf, bg, B, bh, bi, bj, aa, bk, ab int32
	var ac, g, bl, av, bm, aw, T, t, p, bn, bo, bp, C, bq, br, bs int32
	var U, D, bt, bu, bv, ad, bw, ax, ae, af, bx, ag, ah, ai, by, bz int32
	var bA, ay, aj, ak, V, bB, bC, bD, az, u, E, F, G, bE, H, I int32
	var J, K, bF, bG, bH, al, aA, aB, aC, bI, aD, bJ, bK, h, i, j int32
	var k, l, bL, bM, bN, bO, bP, bQ, v, bR, bS, bT int32
	L = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	n = l0
	e = l1
	c = l2
	am = L
	an = L
	N = L
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	d = L
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	w = am
	q = an
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	x = w
	O = N
k:
	aZ = m.G1
	if x != 0 {
		goto l
	}
	ap = 1
m:
	Y = 0
	a0 = m.G1
	if base.B2i32(a0 == Y)|base.B2i32(d == Y) != 0 {
		goto n
	}
	aq = Y
o:
	if aq != 0 {
		goto p
	}
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	P = n
	s = x
	f = O
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	Q = P
u:
	a4 = m.G1
	if a4|Q != 0 {
		goto v
	}
	y = s >> 1
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	R = e
	o = s
y:
	a9 = m.G1
	if a9 == 0 {
		goto z
	}
	z = R
A:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	Z = y
C:
	bd = m.G1
	if bd == 0 {
		u = Z
		E = z
		F = o
		G = f
		goto b
	}
	A = Z
	S = z
D:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	B = S
F:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
	aa = A
H:
	bk = m.G1
	if bk == 0 {
		u = aa
		E = B
		F = o
		G = f
		goto b
	}
	ab = aa
	ac = B
	g = o
I:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	T = ab
	t = ac
	p = f
K:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	C = T
M:
	bq = m.G1
	if bq == 0 {
		goto N
	}
	U = C
	D = t
O:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
	ad = U
Q:
	bw = m.G1
	if bw == 0 {
		u = ad
		E = D
		F = g
		G = p
		goto b
	}
	ax = ad
	ae = D
	af = p
R:
	bx = m.G1
	if bx == 0 {
		aj = ae
		ak = af
		V = g >> 1
		goto S
	}
	ag = ax
	ah = ae
	ai = af
T:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 7) != 0 {
		goto U
	}
	ay = ag
V:
	aj = ah
	ak = ai
	V = ay
S:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 8) != 0 {
		goto W
	}
	az = V
X:
	u = az
	E = aj
	F = g
	G = ak
b:
	bE = m.G1
	if bE == 0 {
		goto Y
	}
	H = u
	I = E
	J = F
	K = G
c:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 9) != 0 {
		goto Z
	}
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
	al = H
	aA = I
	aB = J
	aC = K
ac:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 10) != 0 {
		goto ad
	}
ae:
	bK = m.G1
	if bK == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = aJ
	e = aO
	c = aK
	am = aL
	an = aM
	N = aN
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = l
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = k
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return 0
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	d = aV
	goto g
h:
	aX = m.G0
	ao = aX - 16
	m.G0 = ao
	w = base.B2i32(c == 0)
	q = ao
	goto i
j:
	if w != 0 {
		H = n
		I = e
		J = w
		K = N
		goto c
	}
	if c&3 != 0 {
		H = n
		I = e
		J = w
		K = N
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = W & 2048
	if X != 0 {
		H = n
		I = e
		J = W
		K = X
		goto c
	}
	x = base.B2i32(W&16415 != 16389)
	O = X
	goto k
l:
	ap = aZ
	goto m
n:
	aq = ap
	goto o
p:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = n
		i = e
		j = x
		k = O
		l = 0
		goto a
	}
	goto q
r:
	if uint32(n-3) <= 4294967293 {
		al = n
		aA = e
		aB = x
		aC = O
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	P = base.B2i32(n != 2)
	s = ar
	f = ar & 1
	goto s
t:
	if P != 0 {
		ab = P
		ac = e
		g = s
		goto I
	}
	Q = base.B2i32(f == 0)
	goto u
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto ag
	}
	at = Q
ah:
	y = at
	goto w
ag:
	m.StepsLeft = b - 1
	a6 = Fn4254(m, s)
	a = m.M
	b = m.StepsLeft
	as = 1
	a7 = m.G1
	if a7 == as {
		h = Q
		i = e
		j = s
		k = f
		l = as
		goto a
	}
	at = a6
	goto ah
x:
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	R = au
	o = base.B2i32(au&1 == 0)
	goto y
z:
	if o != 0 {
		A = y
		S = R
		goto D
	}
	z = R >> 1
	goto A
B:
	m.StepsLeft = b - 1
	bb = Fn1578(m, c, y, z)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		h = y
		i = z
		j = o
		k = f
		l = 2
		goto a
	}
	Z = bb
	goto C
E:
	m.StepsLeft = b - 1
	bf = Fn4254(m, S)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		h = A
		i = S
		j = o
		k = f
		l = 3
		goto a
	}
	B = bf
	goto F
G:
	m.StepsLeft = b - 1
	bi = Fn1578(m, c, A, B)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		h = A
		i = B
		j = o
		k = f
		l = 4
		goto a
	}
	aa = bi
	goto H
J:
	if f != 0 {
		ax = ab
		ae = ac
		af = f
		goto R
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&8192 != 0 {
		goto ai
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aw = bm
aj:
	T = aw
	t = q + 12
	p = q + 8
	goto K
ai:
	aw = int32(uint32(av)>>15) & 127
	goto aj
L:
	m.StepsLeft = b - 1
	bo = Fn5173(m, g, t, p, T, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = T
		i = t
		j = g
		k = p
		l = 5
		goto a
	}
	C = bo
	goto M
N:
	switch C - 2 {
	case 0:
		u = C
		E = t
		F = g
		G = p
		goto b
	default:
		ag = C
		ah = t
		ai = p
		goto T
	case 4:
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	U = bs
	D = br
	goto O
P:
	m.StepsLeft = b - 1
	bu = Fn1578(m, c, U, D)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		h = U
		i = D
		j = g
		k = p
		l = 6
		goto a
	}
	ad = bu
	goto Q
U:
	m.StepsLeft = b - 1
	bz = Fn4254(m, g)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		h = ag
		i = ah
		j = g
		k = ai
		l = 7
		goto a
	}
	ay = bz
	goto V
W:
	m.StepsLeft = b - 1
	bC = Fn1475(m, c, V)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = V
		i = aj
		j = g
		k = ak
		l = 8
		goto a
	}
	az = bC
	goto X
Y:
	m.G0 = q + 16
	m.StepsLeft = b
	return u
Z:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = H
		i = I
		j = J
		k = K
		l = 9
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aD = 1
	m.StepsLeft = b - 1
	Fn6954(m, al, aD, 2)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aD {
		h = al
		i = aA
		j = aB
		k = aC
		l = 10
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bt, bu, bv, bw, bx, e, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, n, j, c, aJ, aK, o, p, aL, ag, q, bI, bJ, bK, bL, bM int32
	var bN, bO, r, bP, bQ, aM, aN, bR, aO, E, k, s, bS, aP, bT, aQ int32
	var ah, aR, bU, bV, F, t, d, bW, G, bX, aS, ai, bY, aT, u, bZ int32
	var b0, b1, b2, b3, v, b4, b5, b6, b7, b8, w, l, aU, aV, aj, b9 int32
	var ca, cb, cc, cd, ce, cf, H, cg, ch, aW, ci, cj, ak, h, ck, I int32
	var cl, aX, cm, cn, J, co, cp, K, cq, cr, aY, cs, al, ct, cu, cv int32
	var am, an, ao, cw, aZ, cx, cy, cz, ap, aq, ar, as, at, cA, cB, cC int32
	var cD, cE, cF, x, cG, cH, cI, cJ, cK, a0, a1, a2, y, L, N, a3 int32
	var z, a4, cL, a5, cM, cN, a6, cO, a7, O, au, P, A, cP, av, cQ int32
	var cR, aw, cS, ax, a8, cT, a9, ay, az, ba, bb, aA, cU, bc, bd, B int32
	var be, Q, R, bf, C, bg, cV, aB, cW, cX, bh, cY, S, T, U, V int32
	var cZ, c0, c1, aC, c2, aD, bi, c3, aE, bj, bk, aF, bl, bm, aG, bn int32
	var c4, bo, c5, c6, aH, D, c7, c8, aI, bp, c9, bq, da, br, W, db int32
	var bs, i, dc, X, Y, Z, aa, ab, ac, ad, ae, af, dd, de, df, dg int32
	var dh, di, f, dj, dk, dl int32
	_ = cx
	g = 0
	bt = m.G1
	if bt == 2 {
		goto g
	}
	n = l0
	j = l1
	c = l2
	aJ = g
	aK = g
	o = g
	p = g
	aL = g
	ag = g
	q = g
h:
	bI = m.G1
	if bI == 2 {
		goto i
	}
	r = g
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	E = aJ
	k = aK
	s = aL
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	F = n
	t = E
	d = ag
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	G = F
p:
	bX = m.G1
	if G != 0 {
		goto q
	}
	aS = 1
r:
	ai = 0
	bY = m.G1
	if base.B2i32(bY == ai)|base.B2i32(r == ai) != 0 {
		goto s
	}
	aT = ai
t:
	if aT != 0 {
		goto u
	}
v:
	cK = m.G1
	if cK == 0 {
		goto w
	}
	a1 = G
	a2 = k
	y = p
	L = q
x:
	N = a1
	a3 = t
	z = a2
	a4 = o
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto z
	}
	O = N
	au = a3
	P = z
	A = a4
A:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(r == 1) != 0 {
		goto B
	}
	aw = au
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	a8 = aw
E:
	cT = m.G1
	if cT == 0 {
		W = d
		goto c
	}
	a9 = O
	ay = a8
	az = P
	ba = A
	bb = y
	aA = L
F:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	bd = a9
	B = j
	be = az
	Q = bb
H:
	R = bd
	bf = ay
	C = be
	bg = ba
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto J
	}
	S = R
	T = bf
	U = C
	V = bg
K:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(r == 2) != 0 {
		goto L
	}
	aC = T
M:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	bi = aC
O:
	c3 = m.G1
	if c3 == 0 {
		W = d
		goto c
	}
	aE = S
	bj = B
	bk = bi
	aF = U
	bl = V
	bm = Q
	aG = d
	bn = aA
P:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(r == 3) != 0 {
		goto Q
	}
R:
	c6 = m.G1
	if c6 == 0 {
		goto S
	}
	aH = aF
	D = aG
T:
	c7 = m.G1
	if c7 == 0 {
		goto U
	}
	W = D
c:
	db = m.G1
	if db != 0 {
		goto V
	}
	bs = 0
W:
	i = bs
a:
	dc = m.G1
	if dc == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 40
	bx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = by
	j = bH
	c = bz
	aJ = bA
	aK = bB
	o = bC
	p = bD
	aL = bE
	ag = bF
	q = bG
	goto h
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = af
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ae
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 40
	m.StepsLeft = b
	return 0
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	r = bO
	goto j
k:
	bQ = m.G0
	aM = bQ - 16
	m.G0 = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&8192 != 0 {
		goto Y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aO = bR
Z:
	E = base.B2i32(2 <= uint32(n))
	k = aO
	s = aM
	goto l
Y:
	aO = int32(uint32(aN)>>15) & 127
	goto Z
m:
	if E != 0 {
		aE = n
		bj = j
		bk = E
		aF = k
		bl = o
		bm = p
		aG = ag
		bn = q
		goto P
	}
	aP = 6
	if k == 0 {
		i = aP
		goto a
	}
	bT = m.G0
	aQ = 16
	ah = bT - aQ
	m.G0 = ah
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aR
	bU = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	bV = Fn6941(m, bU)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + aQ
	F = base.B2i32(n == 0)
	t = base.B2i32(bV != 0)
	d = aP
	goto n
o:
	if F != 0 {
		a9 = F
		ay = t
		az = k
		ba = o
		bb = p
		aA = q
		goto F
	}
	G = base.B2i32(t == 0)
	goto p
q:
	aS = bX
	goto r
s:
	aT = aS
	goto t
u:
	u = 0
	bZ = m.G1
	if bZ == 2 {
		goto aa
	}
	w = 16878565
	l = u
	aU = u
	aV = u
	aj = u
ab:
	b9 = m.G1
	if b9 == 2 {
		goto ac
	}
	H = u
ad:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
	ak = aU
	h = aV
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	I = ak
ah:
	cl = m.G1
	aX = 0
	if base.B2i32(cl == aX)|base.B2i32(H == aX) != 0 {
		goto ai
	}
	J = I
aj:
	co = m.G1
	if co == 0 {
		goto ak
	}
	K = aj
al:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(H == 1) != 0 {
		goto am
	}
	al = l
an:
	ct = m.G1
	if ct == 0 {
		goto ao
	}
	am = w
	an = al
	ao = J
ap:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(H == 2) != 0 {
		goto aq
	}
e:
	cz = m.G1
	if cz == 0 {
		goto ar
	}
f:
	cJ = m.G1
	if cJ == 1 {
		X = G
		Y = j
		Z = t
		aa = k
		ab = o
		ac = p
		ad = d
		ae = q
		af = 0
		goto b
	}
	goto v
aa:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = b4
	l = b8
	aU = b5
	aV = b6
	aj = b7
	goto ab
d:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = at
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = as
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 20
	goto f
ac:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	H = cf
	goto ad
ae:
	ch = m.G0
	aW = ch - 16
	m.G0 = aW
	m.StepsLeft = b - 1
	ci = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ak = base.B2i32(cj == 2)
	h = aW
	goto af
ag:
	if ak != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	I = h + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	cm = Fn7181(m, I)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ap = w
		aq = l
		ar = I
		as = aj
		at = 0
		goto d
	}
	J = cm
	goto aj
ak:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = cp
	goto al
am:
	m.StepsLeft = b - 1
	cr = Fn2352(m, 0, J, K, w, l)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cs = m.G1
	if cs == aY {
		ap = w
		aq = l
		ar = J
		as = K
		at = aY
		goto d
	}
	al = cr
	goto an
ao:
	cu = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = al
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	am = cu
	an = cv
	ao = h + 12
	goto ap
aq:
	aZ = 1
	m.StepsLeft = b - 1
	cx = Fn7065(m, am, an, aZ, ao)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == aZ {
		ap = am
		aq = an
		ar = ao
		as = K
		at = 2
		goto d
	}
	goto e
ar:
	m.G0 = h + 16
	goto f
w:
	a0 = 0
	a1 = a0
	a2 = a0
	y = c + 12
	L = c + 20
	goto x
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5&8192 == 0 {
		goto as
	}
	if uint32(int32(uint32(a5)>>15)&127) <= uint32(z) {
		i = d
		goto a
	}
	a6 = y
at:
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = *(*int32)(unsafe.Add(a, uint32(N+a6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	O = N + 4
	au = a7
	P = z + 1
	A = cO
	goto A
as:
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if cM <= z {
		i = d
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	a6 = cN
	goto at
B:
	av = 1
	m.StepsLeft = b - 1
	cQ = Fn6978(m, A, 141, av, s)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == av {
		X = O
		Y = j
		Z = au
		aa = P
		ab = A
		ac = y
		ad = d
		ae = L
		af = av
		goto b
	}
	aw = cQ
	goto C
D:
	ax = aw & -3
	if ax != 0 {
		N = O
		a3 = ax
		z = P
		a4 = A
		goto y
	}
	a8 = ax
	goto E
G:
	if ay == 0 {
		aH = az
		D = d
		goto T
	}
	bc = 0
	bd = bc
	B = c + 12
	be = bc
	Q = c + 20
	goto H
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&8192 == 0 {
		goto au
	}
	if uint32(int32(uint32(aB)>>15)&127) <= uint32(C) {
		i = d
		goto a
	}
	bh = B
av:
	cY = *(*int32)(unsafe.Add(a, uint32(R+bh)))
	S = R + 4
	T = cY
	U = C + 1
	V = aB
	goto K
au:
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if cW <= C {
		i = d
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	bh = cX
	goto av
L:
	m.StepsLeft = b - 1
	c0 = Fn7129(m, T)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		X = S
		Y = B
		Z = T
		aa = U
		ab = V
		ac = Q
		ad = d
		ae = aA
		af = 2
		goto b
	}
	aC = c0
	goto M
N:
	aD = aC & -3
	if aD != 0 {
		R = S
		bf = aD
		C = U
		bg = V
		goto I
	}
	bi = aD
	goto O
Q:
	bo = 1
	m.StepsLeft = b - 1
	Fn6954(m, aE, 0, bo)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == bo {
		X = aE
		Y = bj
		Z = bk
		aa = aF
		ab = bl
		ac = bm
		ad = aG
		ae = bn
		af = 3
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if aH <= 0 {
		i = D
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = 0
	bp = aH
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c8&8192 != 0 {
		goto ax
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = c9
ay:
	da = *(*int32)(unsafe.Add(a, uint32(bq+aI)))
	if da&-3 == 0 {
		W = D
		goto c
	}
	br = bp - 1
	if br != 0 {
		aI = aI + 4
		bp = br
		goto aw
	}
	i = D
	goto a
ax:
	bq = c + 12
	goto ay
V:
	bs = W
	goto W
X:
	m.G0 = s + 16
	m.StepsLeft = b
	return i
}
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bt, bu, bv, bw, bx, e, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, n, j, c, aH, aI, o, p, aJ, ai, q, bI, bJ, bK, bL, bM int32
	var bN, bO, r, bP, bQ, aK, aL, bR, aM, E, k, s, bS, aN, bT, aO int32
	var aj, aP, bU, bV, F, t, d, bW, G, bX, aQ, ak, bY, aR, u, bZ int32
	var b0, b1, b2, b3, v, b4, b5, b6, b7, b8, w, l, aS, aT, al, b9 int32
	var ca, cb, cc, cd, ce, cf, H, cg, ch, aU, ci, cj, am, h, ck, I int32
	var cl, aV, cm, cn, J, co, cp, K, cq, cr, aW, cs, an, ct, cu, cv int32
	var ao, ap, aq, cw, aX, cx, cy, cz, ar, as, at, au, av, cA, cB, cC int32
	var cD, cE, cF, x, cG, cH, cI, cJ, cK, aY, aZ, a0, y, L, N, a1 int32
	var z, a2, cL, a3, cM, cN, a4, cO, a5, O, aw, P, A, cP, ax, cQ int32
	var cR, Q, cS, a6, a7, cT, a8, ay, az, a9, ba, aA, cU, bb, bc, B int32
	var bd, R, S, be, C, bf, cV, aB, cW, cX, bg, cY, T, U, V, W int32
	var cZ, c0, c1, X, c2, bh, bi, c3, aC, bj, bk, aD, bl, bm, aE, bn int32
	var c4, bo, c5, c6, aF, D, c7, c8, aG, bp, c9, bq, da, br, Y, db int32
	var bs, i, dc, Z, aa, ab, ac, ad, ae, af, ag, ah, dd, de, df, dg int32
	var dh, di, f, dj, dk, dl int32
	_ = cx
	g = 0
	bt = m.G1
	if bt == 2 {
		goto g
	}
	n = l0
	j = l1
	c = l2
	aH = g
	aI = g
	o = g
	p = g
	aJ = g
	ai = g
	q = g
h:
	bI = m.G1
	if bI == 2 {
		goto i
	}
	r = g
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	E = aH
	k = aI
	s = aJ
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	F = n
	t = E
	d = ai
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	G = F
p:
	bX = m.G1
	if G != 0 {
		goto q
	}
	aQ = 1
r:
	ak = 0
	bY = m.G1
	if base.B2i32(bY == ak)|base.B2i32(r == ak) != 0 {
		goto s
	}
	aR = ak
t:
	if aR != 0 {
		goto u
	}
v:
	cK = m.G1
	if cK == 0 {
		goto w
	}
	aZ = G
	a0 = k
	y = p
	L = q
x:
	N = aZ
	a1 = t
	z = a0
	a2 = o
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto z
	}
	O = N
	aw = a1
	P = z
	A = a2
A:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(r == 1) != 0 {
		goto B
	}
	Q = aw
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	a7 = Q
E:
	cT = m.G1
	if cT == 0 {
		Y = d
		goto c
	}
	a8 = O
	ay = a7
	az = P
	a9 = A
	ba = y
	aA = L
F:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	bc = a8
	B = j
	bd = az
	R = ba
H:
	S = bc
	be = ay
	C = bd
	bf = a9
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto J
	}
	T = S
	U = be
	V = C
	W = bf
K:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(r == 2) != 0 {
		goto L
	}
	X = U
M:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	bi = X
O:
	c3 = m.G1
	if c3 == 0 {
		Y = d
		goto c
	}
	aC = T
	bj = B
	bk = bi
	aD = V
	bl = W
	bm = R
	aE = d
	bn = aA
P:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(r == 3) != 0 {
		goto Q
	}
R:
	c6 = m.G1
	if c6 == 0 {
		goto S
	}
	aF = aD
	D = aE
T:
	c7 = m.G1
	if c7 == 0 {
		goto U
	}
	Y = D
c:
	db = m.G1
	if db != 0 {
		goto V
	}
	bs = 0
W:
	i = bs
a:
	dc = m.G1
	if dc == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 40
	bx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = by
	j = bH
	c = bz
	aH = bA
	aI = bB
	o = bC
	p = bD
	aJ = bE
	ai = bF
	q = bG
	goto h
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ah
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ag
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 40
	m.StepsLeft = b
	return 0
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	r = bO
	goto j
k:
	bQ = m.G0
	aK = bQ - 16
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&8192 != 0 {
		goto Y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aM = bR
Z:
	E = base.B2i32(2 <= uint32(n))
	k = aM
	s = aK
	goto l
Y:
	aM = int32(uint32(aL)>>15) & 127
	goto Z
m:
	if E != 0 {
		aC = n
		bj = j
		bk = E
		aD = k
		bl = o
		bm = p
		aE = ai
		bn = q
		goto P
	}
	aN = 6
	if k == 0 {
		i = aN
		goto a
	}
	bT = m.G0
	aO = 16
	aj = bT - aO
	m.G0 = aj
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aP
	bU = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	bV = Fn6941(m, bU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + aO
	F = base.B2i32(n == 0)
	t = base.B2i32(bV != 0)
	d = aN
	goto n
o:
	if F != 0 {
		a8 = F
		ay = t
		az = k
		a9 = o
		ba = p
		aA = q
		goto F
	}
	G = base.B2i32(t == 0)
	goto p
q:
	aQ = bX
	goto r
s:
	aR = aQ
	goto t
u:
	u = 0
	bZ = m.G1
	if bZ == 2 {
		goto aa
	}
	w = 16878565
	l = u
	aS = u
	aT = u
	al = u
ab:
	b9 = m.G1
	if b9 == 2 {
		goto ac
	}
	H = u
ad:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
	am = aS
	h = aT
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	I = am
ah:
	cl = m.G1
	aV = 0
	if base.B2i32(cl == aV)|base.B2i32(H == aV) != 0 {
		goto ai
	}
	J = I
aj:
	co = m.G1
	if co == 0 {
		goto ak
	}
	K = al
al:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(H == 1) != 0 {
		goto am
	}
	an = l
an:
	ct = m.G1
	if ct == 0 {
		goto ao
	}
	ao = w
	ap = an
	aq = J
ap:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(H == 2) != 0 {
		goto aq
	}
e:
	cz = m.G1
	if cz == 0 {
		goto ar
	}
f:
	cJ = m.G1
	if cJ == 1 {
		Z = G
		aa = j
		ab = t
		ac = k
		ad = o
		ae = p
		af = d
		ag = q
		ah = 0
		goto b
	}
	goto v
aa:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = b4
	l = b8
	aS = b5
	aT = b6
	al = b7
	goto ab
d:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = av
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = au
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 20
	goto f
ac:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	H = cf
	goto ad
ae:
	ch = m.G0
	aU = ch - 16
	m.G0 = aU
	m.StepsLeft = b - 1
	ci = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	am = base.B2i32(cj == 2)
	h = aU
	goto af
ag:
	if am != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	I = h + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	cm = Fn7181(m, I)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ar = w
		as = l
		at = I
		au = al
		av = 0
		goto d
	}
	J = cm
	goto aj
ak:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = cp
	goto al
am:
	m.StepsLeft = b - 1
	cr = Fn2352(m, 0, J, K, w, l)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cs = m.G1
	if cs == aW {
		ar = w
		as = l
		at = J
		au = K
		av = aW
		goto d
	}
	an = cr
	goto an
ao:
	cu = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = cu
	ap = cv
	aq = h + 12
	goto ap
aq:
	aX = 1
	m.StepsLeft = b - 1
	cx = Fn7065(m, ao, ap, aX, aq)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == aX {
		ar = ao
		as = ap
		at = aq
		au = K
		av = 2
		goto d
	}
	goto e
ar:
	m.G0 = h + 16
	goto f
w:
	aY = 0
	aZ = aY
	a0 = aY
	y = c + 12
	L = c + 20
	goto x
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&8192 == 0 {
		goto as
	}
	if uint32(int32(uint32(a3)>>15)&127) <= uint32(z) {
		i = d
		goto a
	}
	a4 = y
at:
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(N+a4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a5
	O = N + 4
	aw = a5
	P = z + 1
	A = cO
	goto A
as:
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if cM <= z {
		i = d
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	a4 = cN
	goto at
B:
	ax = 1
	m.StepsLeft = b - 1
	cQ = Fn6978(m, A, 141, ax, s)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == ax {
		Z = O
		aa = j
		ab = aw
		ac = P
		ad = A
		ae = y
		af = d
		ag = L
		ah = ax
		goto b
	}
	Q = cQ
	goto C
D:
	a6 = base.B2i32(Q&-3 == 0)
	if Q&-3 == 0 {
		N = O
		a1 = a6
		z = P
		a2 = A
		goto y
	}
	a7 = a6
	goto E
G:
	if ay == 0 {
		aF = az
		D = d
		goto T
	}
	bb = 0
	bc = bb
	B = c + 12
	bd = bb
	R = c + 20
	goto H
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&8192 == 0 {
		goto au
	}
	if uint32(int32(uint32(aB)>>15)&127) <= uint32(C) {
		i = d
		goto a
	}
	bg = B
av:
	cY = *(*int32)(unsafe.Add(a, uint32(S+bg)))
	T = S + 4
	U = cY
	V = C + 1
	W = aB
	goto K
au:
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if cW <= C {
		i = d
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(R)))
	bg = cX
	goto av
L:
	m.StepsLeft = b - 1
	c0 = Fn7129(m, U)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		Z = T
		aa = B
		ab = U
		ac = V
		ad = W
		ae = R
		af = d
		ag = aA
		ah = 2
		goto b
	}
	X = c0
	goto M
N:
	bh = base.B2i32(X&-3 == 0)
	if X&-3 == 0 {
		S = T
		be = bh
		C = V
		bf = W
		goto I
	}
	bi = bh
	goto O
Q:
	bo = 1
	m.StepsLeft = b - 1
	Fn6954(m, aC, 0, bo)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == bo {
		Z = aC
		aa = bj
		ab = bk
		ac = aD
		ad = bl
		ae = bm
		af = aE
		ag = bn
		ah = 3
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if aF <= 0 {
		i = D
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = 0
	bp = aF
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c8&8192 != 0 {
		goto ax
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = c9
ay:
	da = *(*int32)(unsafe.Add(a, uint32(bq+aG)))
	if da&-3 != 0 {
		Y = D
		goto c
	}
	br = bp - 1
	if br != 0 {
		aG = aG + 4
		bp = br
		goto aw
	}
	i = D
	goto a
ax:
	bq = c + 12
	goto ay
V:
	bs = Y
	goto W
X:
	m.G0 = s + 16
	m.StepsLeft = b
	return i
}
func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, k, G, p, h, ai, H, aj, I, J, K, L, bc, bd, be int32
	var bf, bg, bh, bi, q, bj, ak, al, N, r, bk, am, O, bl, bm, bn int32
	var bo, bp, an, bq, br, ao, ap, bs, bt, bu, bv, bw, bx, by, aq, bz int32
	var bA, ar, bB, s, t, bC, bD, as, u, bE, at, bF, bG, au, P, bH int32
	var bI, bJ, bK, bL, bM, bN, av, bO, bP, bQ, aw, bR, l, bS, bT, ax int32
	var ay, az, v, aA, aB, Q, aC, w, x, o, y, z, A, bU, R, bV int32
	var bW, b, bX, bY, bZ, S, T, aD, aE, b0, b1, b2, b3, U, aF, aG int32
	var aH, aI, b4, V, B, b5, aJ, b6, b7, aK, aL, b8, aM, aN, n, aO int32
	var C, i, b9, aP, aQ, j, aR, W, g, aS, ca, D, E, F, X, aT int32
	var aU, aV, cb, cc, cd, ce, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var cf, cg, ch, ci, cj, ck, e, cl, cm, cn int32
	var co int64
	f = 0
	aW = m.G1
	if aW == 2 {
		goto i
	}
	k = l0
	G = l1
	p = l2
	h = l3
	ai = f
	H = f
	aj = f
	I = f
	J = f
	K = f
	L = f
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	q = f
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	N = ai
	r = aj
n:
	bk = m.G1
	am = 0
	if base.B2i32(bk == am)|base.B2i32(q == am) != 0 {
		goto o
	}
	l = H
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	w = p
	x = N
	o = I
	y = J
	z = K
	A = L
r:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	b = w
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	X = k
	aT = h
	aU = x
	aV = l
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
a:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 44
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = a1
	G = bb
	p = a2
	h = a3
	ai = a4
	H = a5
	aj = a6
	I = a7
	J = a8
	K = a9
	L = ba
	goto j
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ah
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ag
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 44
	m.StepsLeft = c
	return 0
k:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	q = bi
	goto l
m:
	ak = m.G0
	al = ak - 16
	m.G0 = al
	N = ak
	r = al
	goto n
o:
	O = 0
	bl = m.G1
	if bl == 2 {
		goto A
	}
	ao = O
	ap = O
B:
	bs = m.G1
	if bs == 2 {
		goto C
	}
	aq = O
D:
	bz = m.G1
	if bz == 0 {
		goto E
	}
	s = ao
	t = ap
F:
	bC = m.G1
	if bC == 0 {
		goto G
	}
	u = s
H:
	bE = m.G1
	at = 0
	if base.B2i32(bE == at)|base.B2i32(aq == at) != 0 {
		goto I
	}
	au = u
J:
	P = au
e:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bR = m.G1
	if bR == 1 {
		Y = k
		Z = p
		aa = h
		ab = N
		ac = H
		ad = I
		ae = J
		af = K
		ag = L
		ah = 0
		goto b
	}
	l = aw
	goto p
A:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	br = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = bq
	ap = br
	goto B
L:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(av))) = u
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = t
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 8
	aw = 0
	goto f
C:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aq = by
	goto D
E:
	bA = m.G0
	ar = bA - 16
	m.G0 = ar
	bB = *(*int32)(unsafe.Add(a, _consts[13]))
	s = bB
	t = ar
	goto F
G:
	if s == 0 {
		goto M
	}
	bD = *(*int32)(unsafe.Add(a, _consts[14]))
	if bD == 0 {
		P = s
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = as
	u = as
	goto H
M:
	P = 18637072
	goto e
I:
	m.StepsLeft = c - 1
	bF = Fn7216(m, u)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto L
	}
	au = bF
	goto J
K:
	m.G0 = t + 16
	aw = P
	goto f
q:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ax
	ay = 1
	az = bT ^ ay | p
	v = az & ay
	if v != 0 {
		goto N
	}
	aA = 256
O:
	if v != 0 {
		goto P
	}
	aB = 536870912
Q:
	if v != 0 {
		goto R
	}
	Q = 96
S:
	if h != 0 {
		goto T
	}
	aC = Q
U:
	w = aC
	x = v
	o = az
	y = ax
	z = aA | k
	A = aB
	goto r
N:
	aA = 65792
	goto O
P:
	aB = 1610612736
	goto Q
R:
	Q = 104
	goto S
T:
	aC = Q | 4
	goto U
s:
	R = 1
	m.StepsLeft = c - 1
	bV = Fn2811(m, y, G, z, A, R, w)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == R {
		Y = k
		Z = w
		aa = h
		ab = x
		ac = l
		ad = o
		ae = y
		af = z
		ag = A
		ah = R
		goto b
	}
	b = bV
	goto t
u:
	base.MemoryFill(m, b+12, int32(0), int32(84))
	if k == 28 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, _consts[16]))
	if bY != 0 {
		goto c
	}
	bZ = m.G0
	S = 16
	T = bZ - S
	m.G0 = T
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aE+S)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+32)))
	m.G0 = T + S
	if b2 == b0 {
		goto c
	}
	b3 = m.G0
	U = b3 - 16
	m.G0 = U
	aF = *(*int32)(unsafe.Add(a, _consts[16]))
	if aF != 0 {
		V = aF
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if aI == aH {
		V = aH
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	V = b4
g:
	m.G0 = U + 16
	co = *(*int64)(unsafe.Add(a, uint32(V+8)))
	*(*int64)(unsafe.Add(a, uint32(b+80))) = co
c:
	if x != 0 {
		goto V
	}
W:
	B = b + 94
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if h != 0 {
		goto X
	}
	aJ = 0
Y:
	b6 = b5&223 | aJ
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(b6)
	if h != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	if base.B2i32(l != 0)&o != 0 {
		goto ab
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&1 != 0 {
		aQ = aM
		goto h
	}
	aN = aM
ac:
	n = aN
	aO = B
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = n | 16384
	if C == n {
		D = n
		E = aO
		F = C
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	b9 = base.B2i32(i == n)
	if i == n {
		goto ae
	}
	aP = i
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if b9 == 0 {
		n = i
		aO = i
		goto ad
	}
	D = i
	E = i
	F = C
d:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b
	X = base.B2i32(b == 0)
	aT = D
	aU = E
	aV = F
	goto v
V:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	goto W
X:
	aJ = 32
	goto Y
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b7&65536 != 0 {
		goto ag
	}
	aK = 96
ah:
	*(*int32)(unsafe.Add(a, uint32(b+aK))) = 2
	goto aa
ag:
	aK = 104
	goto ah
h:
	j = aQ
	aR = B
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = j & -16385
	if W == j {
		D = j
		E = aR
		F = W
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == j {
		goto aj
	}
	aS = g
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	ca = base.B2i32(j != g)
	if j != g {
		j = g
		aR = g
		goto ai
	}
	D = g
	E = g
	F = ca
	goto d
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if b8 != 0 {
		aN = aL
		goto ac
	}
	aQ = aL
	goto h
ae:
	aP = C
	goto af
aj:
	aS = W
	goto ak
w:
	if X != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = c - 1
	Fn2819(m, b, b)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		Y = X
		Z = b
		aa = aT
		ab = aU
		ac = aV
		ad = o
		ae = y
		af = z
		ag = A
		ah = 2
		goto b
	}
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = 2
	m.G0 = r + 16
	m.StepsLeft = c
	return b
}
func Fn1905(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b6, ew, ex, ey, ez, eA, b7, eB, eC, h, b8, eD, eE, eF, eG, eH int32
	var eI, eJ, c, eK, aM, eL, eM, b9, ca, cb, aN, eN, cc, aO, eO, eP int32
	var eQ, eR, eS, aP, eT, eU, eV, x, cd, aQ, eW, eX, eY, eZ, e0, e1 int32
	var e2, aR, e3, X, e4, ce, aS, cf, cg, aT, aU, e5, ch, e6, e7, aV int32
	var e8, y, ci, e9, z, aW, fa, fb, fc, fd, cj, fe, ck, Y, ff, cl int32
	var cm, cn, co, fg, fh, fi, fj, fk, fl, aX, fm, fn, fo, Z, fp, P int32
	var fq, cp, fr, fs, ft, fu, fv, fw, fx, l, fy, fz, fA, fB, fC, fD int32
	var fE, aY, fF, cq, fG, cr, aZ, a0, fH, a1, fI, cs, fJ, fK, aa, fL int32
	var a2, fM, ct, A, fN, fO, cu, fP, cv, fQ, cw, cx, fR, fS, fT, fU int32
	var fV, cy, fW, fX, fY, fZ, f0, B, cz, f1, ab, f2, cA, f3, f4, f5 int32
	var f6, f7, cB, f8, f9, ac, cC, ga, gb, gc, gd, ge, gf, gg, cD, gh int32
	var gi, ad, ae, gj, cE, gk, gl, cF, gm, gn, gp, gq, gr, gs, gt, cG int32
	var gu, gv, gw, cH, gx, a3, gy, o, cI, gz, gA, C, gB, gC, a4, gD int32
	var gE, gF, gG, gH, af, gI, gJ, gK, a5, cJ, cK, gL, gM, gN, gO, gP int32
	var gQ, gR, a6, gS, gT, a7, cL, gU, ag, ah, a8, gV, cM, gW, gX, p int32
	var gY, a9, gZ, g0, g1, cN, g2, g3, cO, cP, cQ, g4, g5, g6, g7, g8 int32
	var g9, ai, ha, hb, hc, cR, hd, Q, he, hf, hg, aj, hh, cS, hi, hj int32
	var hk, hl, hm, cT, hn, ho, ak, cU, hp, hq, hr, hs, ht, hu, hv, cV int32
	var hw, hx, al, am, hy, cW, hz, hA, cX, hB, hC, hD, hE, hF, hG, hH int32
	var cY, hI, hJ, hK, cZ, hL, ba, hM, D, bb, hN, bc, hO, hP, hQ, hR int32
	var hS, bd, hT, hU, hV, i, c0, c1, hW, hX, hY, hZ, h0, h1, h2, be int32
	var h3, c2, t, bf, h4, h5, h6, c3, c4, bg, h7, c5, h8, h9, bh, ia int32
	var c6, R, ib, ic, an, bi, id, ie, c7, ig, c8, bj, ih, c9, da, db int32
	var dc, ii, ij, ik, il, im, in, bk, io, ip, iq, dd, ir, S, is, de int32
	var it, iu, iv, iw, ix, iy, iz, n, iA, iB, iC, iD, iE, iF, iG, bl int32
	var iH, df, iI, dg, bm, bn, iJ, bo, iK, dh, iL, iM, ao, iN, bp, iO int32
	var di, E, iP, iQ, dj, iR, dk, iS, dl, dm, iT, iU, iV, iW, iX, dn int32
	var iY, iZ, i0, i1, i2, F, i3, ap, i4, do, i5, i6, i7, i8, i9, dp int32
	var ja, jb, aq, dq, jc, jd, je, jf, jg, jh, ji, dr, jj, jk, ar, as int32
	var jl, ds, jm, jn, dt, jo, jp, jq, jr, js, jt, ju, du, jv, jw, jx int32
	var dv, jy, bq, jz, d, dw, jA, jB, q, jC, jD, br, jE, jF, jG, jH int32
	var jI, bs, jJ, jK, jL, G, dx, bt, jM, jN, jO, jP, jQ, jR, jS, bu int32
	var jT, at, jU, dy, bv, dz, dA, bw, bx, jV, dB, jW, jX, by, jY, H int32
	var dC, jZ, I, bz, j0, j1, j2, j3, dD, j4, dE, au, j5, dF, dG, dH int32
	var dI, j6, j7, j8, j9, ka, kb, bA, kc, kd, ke, av, kf, bB, kg, bC int32
	var kh, bD, ki, kj, kk, kl, km, aw, kn, ko, kp, bE, dJ, dK, kq, kr int32
	var ks, kt, ku, kv, kw, bF, kx, ky, bG, dL, kz, ax, ay, bH, kA, dM int32
	var kB, kC, r, kD, bI, kE, kF, kG, dN, kH, kI, dO, dP, dQ, kJ, kK int32
	var kL, kM, kN, kO, az, kP, kQ, kR, dR, kS, bJ, kT, bK, kU, bL, kV int32
	var kW, kX, kY, kZ, bM, k0, k1, k2, j, dS, dT, k3, k4, k5, k6, k7 int32
	var k8, k9, bN, la, dU, u, bO, lb, lc, ld, dV, dW, bP, le, dX, lf int32
	var lg, bQ, lh, dY, T, li, lj, aA, bR, lk, ll, dZ, lm, d0, bS, ln int32
	var d1, d2, d3, d4, lo, lp, lq, lr, ls, lt, bT, lu, lv, lw, d5, lx int32
	var bU, ly, bV, lz, lA, lB, bW, lC, J, aB, lD, lE, aC, lF, d6, lG int32
	var lH, d7, v, w, lI, d8, lJ, lK, lL, lM, lN, d9, lO, lP, k, ea int32
	var lQ, lR, lS, lT, lU, lV, lW, K, lX, bX, lY, lZ, eb, ec, ed, bY int32
	var l1, ee, l2, l3, bZ, l4, s, ef, l5, l6, L, l7, l8, l9, eg, ma int32
	var b0, mb, aD, mc, md, me, b1, mf, aE, mg, mh, mi, aF, aG, mj, mk int32
	var ml, b2, mm, N, aH, mn, mo, b3, mp, eh, mq, mr, ei, ms, U, V int32
	var W, mt, mu, mv, mw, mx, my, ej, mz, mA, mB, O, mC, aI, mD, ek int32
	var mE, mF, mG, mH, mI, el, mJ, mK, aJ, em, mL, mM, mN, mO, mP, mQ int32
	var mR, en, mS, mT, aK, aL, mU, eo, mV, mW, ep, mX, mY, mZ, m0, m1 int32
	var m2, m3, eq, m4, m5, m6, er, m7, es, m8, e, f, g, m9, na, nb int32
	var nc, nd, ne, et, nf, ng, nh int32
	var ni, nj, eu, nk, b4, nl, nm, ev, nn, b5 float64
	b6 = 0
	ew = m.G1
	if ew == 2 {
		goto O
	}
	h = l0
	b8 = b6
P:
	eD = m.G1
	if eD == 2 {
		goto Q
	}
	c = b6
R:
	eK = m.G1
	if eK != 0 {
		goto S
	}
	aM = h & 1
T:
	eL = m.G1
	if aM|eL == 0 {
		goto U
	}
	aN = aM
V:
	eN = m.G1
	cc = 0
	if base.B2i32(eN == cc)|base.B2i32(c == cc) != 0 {
		goto W
	}
	P = aN
X:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(c == 1) != 0 {
		goto Y
	}
	ab = h
Z:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(c == 2) != 0 {
		goto aa
	}
	a3 = ab
ab:
	gy = m.G1
	if gy == 0 {
		goto ac
	}
	o = a3
	cI = P
ad:
	gz = m.G1
	if gz == 0 {
		goto ae
	}
	C = cI
af:
	gB = m.G1
	if gB == 0 {
		goto ag
	}
ah:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(c == 3) != 0 {
		goto ai
	}
	Q = C
aj:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(c == 4) != 0 {
		goto ak
	}
	aj = o
al:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(c == 5) != 0 {
		goto am
	}
	ba = aj
an:
	hM = m.G1
	if hM == 0 {
		goto ao
	}
	D = ba
	bb = Q
ap:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 6) != 0 {
		goto aq
	}
	S = bb
ar:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(c == 7) != 0 {
		goto as
	}
	ap = D
at:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
	bq = ap
av:
	jz = m.G1
	if jz == 0 {
		goto aw
	}
	d = bq
	dw = S
ax:
	jA = m.G1
	if jA == 0 {
		goto ay
	}
	q = dw
az:
	jC = m.G1
	if jC == 0 {
		goto aA
	}
aB:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 9) != 0 {
		goto aC
	}
	bB = q
aD:
	kg = m.G1
	if kg == 0 {
		v = d
		w = bB
		goto f
	}
	bC = bB
aE:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 10) != 0 {
		goto aF
	}
	bJ = bC
aG:
	kT = m.G1
	if kT == 0 {
		v = d
		w = bJ
		goto f
	}
	bK = bJ
aH:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(c == 11) != 0 {
		goto aI
	}
	bU = bK
aJ:
	ly = m.G1
	if ly == 0 {
		v = d
		w = bU
		goto f
	}
	bV = bU
aK:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(c == 12) != 0 {
		goto aL
	}
	bW = bV
aM:
	lC = m.G1
	if lC == 0 {
		v = d
		w = bW
		goto f
	}
	J = d
	aB = bW
o:
	lD = m.G1
	if lD == 0 {
		goto aN
	}
	aC = aB
aO:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(c == 13) != 0 {
		goto aP
	}
	d7 = aC
aQ:
	v = J
	w = d7
f:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(c == 14) != 0 {
		goto aR
	}
	aI = v
aS:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(c == 15) != 0 {
		goto aT
	}
	es = aI
aU:
	m8 = m.G1
	if m8 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(b7)))
	eC = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	h = eB
	b8 = eC
	goto P
a:
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(na))) = g
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd + 4
	ne = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(et))) = e
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = f
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 8
	m.StepsLeft = b
	return 0
Q:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	c = eJ
	goto R
S:
	aM = b8
	goto T
U:
	eM = base.B2i32(h == 0)
	if h == 0 {
		J = h
		aB = eM
		goto o
	}
	b9 = h & 2
	if b9 != 0 {
		J = h
		aB = b9
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	cb = base.B2i32(ca&31 != 10)
	if ca&31 != 10 {
		o = h
		cI = cb
		goto ad
	}
	aN = cb
	goto V
W:
	aO = 0
	eO = m.G1
	if eO == 2 {
		goto aW
	}
	x = h
	cd = aO
	aQ = aO
aX:
	eW = m.G1
	if eW == 2 {
		goto aY
	}
	aR = aO
aZ:
	e3 = m.G1
	if e3 != 0 {
		goto a0
	}
	X = base.B2i32(x&1 == 0)
a1:
	e4 = m.G1
	if e4 == 0 {
		goto a2
	}
	aT = x
	aU = X
a3:
	e5 = m.G1
	ch = 0
	if base.B2i32(e5 == ch)|base.B2i32(aR == ch) != 0 {
		goto a4
	}
	aV = aT
a5:
	e8 = m.G1
	if e8 == 0 {
		goto a6
	}
	y = aV
	ci = aU
a7:
	e9 = m.G1
	if e9 == 0 {
		goto a8
	}
	z = ci
	aW = aQ
a9:
	fa = m.G1
	if fa == 0 {
		goto ba
	}
bb:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aR == 1) != 0 {
		goto bc
	}
	ck = z
bd:
	Y = ck
p:
	ff = m.G1
	if ff == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fp = m.G1
	if fp == 1 {
		e = h
		f = aN
		g = 0
		goto a
	}
	P = Z
	goto X
aW:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	eU = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	x = eT
	cd = eV
	aQ = eU
	goto aX
u:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = co
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cl
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = cn
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 12
	Z = 0
	goto g
aY:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aR = e2
	goto aZ
a0:
	X = cd
	goto a1
a2:
	if X != 0 {
		y = x
		ci = X
		goto a7
	}
	ce = x >> 31
	aS = x>>1 ^ ce - ce
	cf = base.B2i32(1073741823 < uint32(aS))
	if cf != 0 {
		aT = aS
		aU = cf
		goto a3
	}
	cg = 1
	Z = aS<<(uint(cg)%32) | cg
	goto g
a4:
	m.StepsLeft = b - 1
	e6 = Fn1621(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		cl = aT
		cm = aU
		cn = aQ
		co = 0
		goto u
	}
	aV = e6
	goto a5
a6:
	Z = aV
	goto g
a8:
	z = 2
	aW = base.B2i32(y == 0)
	goto a9
ba:
	if aW != 0 {
		Y = z
		goto p
	}
	if y&2 != 0 {
		Y = z
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(y)))
	if fb&31 != 10 {
		Y = z
		goto p
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	fd = Fn1689(m, y)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fe = m.G1
	if fe == cj {
		cl = y
		cm = z
		cn = aW
		co = cj
		goto u
	}
	ck = fd
	goto bd
be:
	Z = Y
	goto g
Y:
	cp = 0
	fr = m.G1
	if fr == 2 {
		goto bf
	}
	l = h
bg:
	fy = m.G1
	if fy == 2 {
		goto bh
	}
	aY = cp
bi:
	fF = m.G1
	if fF != 0 {
		goto bj
	}
	cq = l & 1
bk:
	fG = m.G1
	if fG == 0 {
		goto bl
	}
bm:
	fI = m.G1
	cs = 0
	if base.B2i32(fI == cs)|base.B2i32(aY == cs) != 0 {
		goto bn
	}
	aa = l
bo:
	fL = m.G1
	if fL == 0 {
		goto bp
	}
	a2 = aa
bq:
	fM = m.G1
	if fM == 0 {
		goto br
	}
	A = a2
h:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aY == 1) != 0 {
		goto bs
	}
	cv = A
bt:
	fQ = m.G1
	if fQ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cz = 1
	f1 = m.G1
	if f1 == cz {
		e = h
		f = P
		g = cz
		goto a
	}
	ab = B
	goto Z
bf:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	l = fx
	goto bg
v:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = cx
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + cy
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cw
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + cy
	B = 0
	goto b
bh:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aY = fE
	goto bi
bj:
	cq = cp
	goto bk
bl:
	if cq == 0 {
		goto bv
	}
	aZ = int32(uint32(l) >> 31)
bw:
	if aZ != 0 {
		A = aZ
		goto h
	}
	B = 1
	goto b
q:
	goto bm
bx:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a0&1 != 0 {
		goto by
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	a1 = base.B2i32(fH&32 == 0)
bz:
	if a1 != 0 {
		A = a1
		goto h
	}
	B = 1
	goto b
bA:
	aZ = base.B2i32(cr&8192 == 0)
	goto bw
bv:
	if l == 0 {
		goto q
	}
	if l&2 != 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	switch cr&31 - 4 {
	case 0:
		a2 = l
		goto bq
	default:
		goto q
	case 6:
		goto bA
	case 11:
		goto bx
	}
by:
	a1 = int32(uint32(a0) >> 31)
	goto bz
bn:
	m.StepsLeft = b - 1
	fJ = Fn4234(m, l)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		cw = l
		cx = 0
		goto v
	}
	aa = fJ
	goto bo
bp:
	if aa != 0 {
		A = aa
		goto h
	}
	B = 1
	goto b
br:
	ni = *(*float64)(unsafe.Add(a, uint32(a2+12)))
	ct = base.F64_lt(ni, float64(0))
	if ct != 0 {
		A = ct
		goto h
	}
	B = 1
	goto b
bs:
	m.StepsLeft = b - 1
	fO = Fn4241(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	cu = 1
	fP = m.G1
	if fP == cu {
		cw = A
		cx = cu
		goto v
	}
	cv = fO
	goto bt
bu:
	B = cv
	goto b
aa:
	cA = 0
	f3 = m.G1
	if f3 == 2 {
		goto bB
	}
	ac = ab
	cC = cA
bC:
	ga = m.G1
	if ga == 2 {
		goto bD
	}
	cD = cA
bE:
	gh = m.G1
	if gh == 0 {
		goto bF
	}
	ae = cC
bG:
	gj = m.G1
	cE = 0
	if base.B2i32(gj == cE)|base.B2i32(cD == cE) != 0 {
		goto bH
	}
	cF = ac
bI:
	gm = m.G1
	if gm == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gx = m.G1
	if gx == 1 {
		e = ab
		f = P
		g = 2
		goto a
	}
	a3 = cH
	goto ab
bB:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 8
	f7 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ac = f8
	cC = f9
	goto bC
bK:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ac
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = ae
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 8
	cH = 0
	goto w
bD:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cD = gg
	goto bE
bF:
	gi = m.G0
	ad = gi - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = P
	ae = ad
	goto bG
bH:
	m.StepsLeft = b - 1
	gk = Fn1416(m, 2, ae)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bK
	}
	cF = gk
	goto bI
bJ:
	m.G0 = ae + 16
	cH = cF
	goto w
ac:
	m.StepsLeft = b
	return a3
ae:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	C = gA&31 - 4
	goto af
ag:
	switch C {
	case 0:
	default:
		d = o
		dw = C
		goto ax
	case 11:
		D = o
		bb = C
		goto ap
	}
	goto ah
ai:
	a4 = 0
	gD = m.G1
	if gD == 2 {
		goto bL
	}
	a5 = o
	cJ = a4
	cK = a4
	eu = float64(0)
bM:
	gL = m.G1
	if gL == 2 {
		goto bN
	}
	a6 = a4
bO:
	gS = m.G1
	if gS == 0 {
		goto bP
	}
	ag = a5
	ah = cJ
	a8 = cK
	b4 = eu
bQ:
	gV = m.G1
	cM = 0
	if base.B2i32(gV == cM)|base.B2i32(a6 == cM) != 0 {
		goto bR
	}
	p = ag
bS:
	gY = m.G1
	if gY == 0 {
		goto bT
	}
	a9 = ah
bU:
	gZ = m.G1
	if gZ == 0 {
		goto bV
	}
bW:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(a6 == 1) != 0 {
		goto bX
	}
i:
	g3 = m.G1
	if g3 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hd = m.G1
	if hd == 1 {
		e = o
		f = C
		g = 3
		goto a
	}
	Q = cR
	goto aj
bL:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 20
	gH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(af)))
	nj = *(*float64)(unsafe.Add(a, uint32(af)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a5 = gI
	cJ = gK
	cK = gJ
	eu = nj
	goto bM
y:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = cQ
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = a8
	*(*float64)(unsafe.Add(a, uint32(ai)+12)) = b4
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 20
	cR = 0
	goto x
bN:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	a6 = gR
	goto bO
bP:
	gT = m.G0
	a7 = gT - 16
	m.G0 = a7
	nk = *(*float64)(unsafe.Add(a, uint32(a5+12)))
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cL
	gU = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = cL
	ah = gU
	a8 = a7
	b4 = nk
	goto bQ
bR:
	m.StepsLeft = b - 1
	gW = Fn2814(m, ag, ah, 4, 20)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		cO = ag
		cP = ah
		cQ = 0
		goto y
	}
	p = gW
	goto bS
bT:
	*(*float64)(unsafe.Add(a, uint32(p+12))) = base.F64_abs(b4)
	a9 = base.B2i32(p == 0)
	goto bU
bV:
	if a9 != 0 {
		goto i
	}
	if p&3 != 0 {
		goto i
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if g0&8 != 0 {
		goto i
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn6784(m, p)
	a = m.M
	b = m.StepsLeft
	cN = 1
	g2 = m.G1
	if g2 == cN {
		cO = p
		cP = a9
		cQ = cN
		goto y
	}
	goto i
bY:
	m.G0 = a8 + 16
	cR = p
	goto x
ak:
	m.StepsLeft = b - 1
	hf = Fn1868(m, o)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		e = o
		f = Q
		g = 4
		goto a
	}
	aj = hf
	goto al
am:
	cS = 0
	hi = m.G1
	if hi == 2 {
		goto bZ
	}
	ak = aj
	cU = cS
b0:
	hp = m.G1
	if hp == 2 {
		goto b1
	}
	cV = cS
b2:
	hw = m.G1
	if hw == 0 {
		goto b3
	}
	am = cU
b4:
	hy = m.G1
	cW = 0
	if base.B2i32(hy == cW)|base.B2i32(cV == cW) != 0 {
		goto b5
	}
	cX = ak
b6:
	hB = m.G1
	if hB == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	hL = m.G1
	if hL == 1 {
		e = aj
		f = Q
		g = 5
		goto a
	}
	ba = cZ
	goto an
bZ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 8
	hm = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(cT)))
	ho = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	ak = hn
	cU = ho
	goto b0
b8:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = 0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ak
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = am
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 8
	cZ = 0
	goto z
b1:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	cV = hv
	goto b2
b3:
	hx = m.G0
	al = hx - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = Q
	am = al
	goto b4
b5:
	m.StepsLeft = b - 1
	hz = Fn1416(m, 2, am)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto b8
	}
	cX = hz
	goto b6
b7:
	m.G0 = am + 16
	cZ = cX
	goto z
ao:
	m.StepsLeft = b
	return ba
aq:
	bc = 0
	hO = m.G1
	if hO == 2 {
		goto b9
	}
	i = D
	c0 = bc
	c1 = bc
ca:
	hW = m.G1
	if hW == 2 {
		goto cb
	}
	be = bc
cc:
	h3 = m.G1
	if h3 == 0 {
		goto cd
	}
	t = c0
	bf = c1
ce:
	h4 = m.G1
	if h4 == 0 {
		goto cf
	}
	bg = bf
cg:
	h7 = m.G1
	c5 = 0
	if base.B2i32(h7 == c5)|base.B2i32(be == c5) != 0 {
		goto ch
	}
	bh = bg
ci:
	ia = m.G1
	if ia == 0 {
		goto cj
	}
	an = i
	bi = t
ck:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(be == 1) != 0 {
		goto cl
	}
	c8 = an
cm:
	bj = c8
A:
	ih = m.G1
	if ih == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ir = m.G1
	if ir == 1 {
		e = D
		f = bb
		g = 6
		goto a
	}
	S = dd
	goto ar
b9:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 12
	hS = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(bd)))
	hU = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	i = hT
	c0 = hU
	c1 = hV
	goto ca
C:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = dc
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = c9
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = db
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 12
	dd = 0
	goto B
cb:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	be = h2
	goto cc
cd:
	c2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	t = c2
	bf = base.B2i32(c2&1 == 0)
	goto ce
cf:
	if bf == 0 {
		goto co
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	c3 = h6 & 32
	if c3 != 0 {
		bj = i
		goto A
	}
	c4 = c3
cp:
	bg = c4
	goto cg
co:
	h5 = base.B2i32(t < 0)
	if t < 0 {
		c4 = h5
		goto cp
	}
	bj = i
	goto A
ch:
	m.StepsLeft = b - 1
	h8 = Fn4317(m, t)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		c9 = i
		da = t
		db = bg
		dc = 0
		goto C
	}
	bh = h8
	goto ci
cj:
	if i == 0 {
		goto D
	}
	if i&3 != 0 {
		goto D
	}
	R = i + 4
j:
	ib = *(*int32)(unsafe.Add(a, uint32(R)))
	ic = *(*int32)(unsafe.Add(a, uint32(i+16)))
	an = ic
	bi = ib
	goto ck
D:
	switch i {
	case 0:
		R = 18652948
		goto j
	default:
	case 2:
		goto cq
	case 6:
		goto cr
	}
	if i&1 != 0 {
		goto cs
	}
	c6 = 18654428
ct:
	R = c6
	goto j
cr:
	R = 18652944
	goto j
cq:
	R = 18652940
	goto j
cs:
	c6 = 18652876
	goto ct
cl:
	m.StepsLeft = b - 1
	ie = Fn5226(m, bi, bh, an)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	ig = m.G1
	if ig == c7 {
		c9 = an
		da = bi
		db = bh
		dc = c7
		goto C
	}
	c8 = ie
	goto cm
cn:
	dd = bj
	goto B
as:
	de = 0
	it = m.G1
	if it == 2 {
		goto cu
	}
	n = D
cv:
	iA = m.G1
	if iA == 2 {
		goto cw
	}
	bl = de
cx:
	iH = m.G1
	if iH != 0 {
		goto cy
	}
	df = n & 1
cz:
	iI = m.G1
	if iI == 0 {
		goto cA
	}
cB:
	iK = m.G1
	dh = 0
	if base.B2i32(iK == dh)|base.B2i32(bl == dh) != 0 {
		goto cC
	}
	ao = n
cD:
	iN = m.G1
	if iN == 0 {
		goto cE
	}
	bp = ao
cF:
	iO = m.G1
	if iO == 0 {
		goto cG
	}
	E = bp
k:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(bl == 1) != 0 {
		goto cH
	}
	dk = E
cI:
	iS = m.G1
	if iS == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i3 = m.G1
	if i3 == 1 {
		e = D
		f = S
		g = 7
		goto a
	}
	ap = F
	goto at
cu:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	n = iz
	goto cv
E:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = dm
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dn = 4
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + dn
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dl
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + dn
	F = 0
	goto c
cw:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bl = iG
	goto cx
cy:
	df = de
	goto cz
cA:
	if df == 0 {
		goto cK
	}
	bm = int32(uint32(n) >> 31)
cL:
	if bm != 0 {
		E = bm
		goto k
	}
	F = 1
	goto c
r:
	goto cB
cM:
	bn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bn&1 != 0 {
		goto cN
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	bo = base.B2i32(iJ&32 == 0)
cO:
	if bo != 0 {
		E = bo
		goto k
	}
	F = 1
	goto c
cP:
	bm = base.B2i32(dg&8192 == 0)
	goto cL
cK:
	if n == 0 {
		goto r
	}
	if n&2 != 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	switch dg&31 - 4 {
	case 0:
		bp = n
		goto cF
	default:
		goto r
	case 6:
		goto cP
	case 11:
		goto cM
	}
cN:
	bo = int32(uint32(bn) >> 31)
	goto cO
cC:
	m.StepsLeft = b - 1
	iL = Fn4234(m, n)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		dl = n
		dm = 0
		goto E
	}
	ao = iL
	goto cD
cE:
	if ao != 0 {
		E = ao
		goto k
	}
	F = 1
	goto c
cG:
	nl = *(*float64)(unsafe.Add(a, uint32(bp+12)))
	di = base.F64_lt(nl, float64(0))
	if di != 0 {
		E = di
		goto k
	}
	F = 1
	goto c
cH:
	m.StepsLeft = b - 1
	iQ = Fn4241(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	dj = 1
	iR = m.G1
	if iR == dj {
		dl = E
		dm = dj
		goto E
	}
	dk = iQ
	goto cI
cJ:
	F = dk
	goto c
au:
	do = 0
	i5 = m.G1
	if i5 == 2 {
		goto cQ
	}
	aq = ap
	dq = do
cR:
	jc = m.G1
	if jc == 2 {
		goto cS
	}
	dr = do
cT:
	jj = m.G1
	if jj == 0 {
		goto cU
	}
	as = dq
cV:
	jl = m.G1
	ds = 0
	if base.B2i32(jl == ds)|base.B2i32(dr == ds) != 0 {
		goto cW
	}
	dt = aq
cX:
	jo = m.G1
	if jo == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jy = m.G1
	if jy == 1 {
		e = ap
		f = S
		g = 8
		goto a
	}
	bq = dv
	goto av
cQ:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 8
	i9 = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(dp)))
	jb = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	aq = ja
	dq = jb
	goto cR
cZ:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aq
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = as
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 8
	dv = 0
	goto F
cS:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	dr = ji
	goto cT
cU:
	jk = m.G0
	ar = jk - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = S
	as = ar
	goto cV
cW:
	m.StepsLeft = b - 1
	jm = Fn1416(m, 2, as)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto cZ
	}
	dt = jm
	goto cX
cY:
	m.G0 = as + 16
	dv = dt
	goto F
aw:
	m.StepsLeft = b
	return bq
ay:
	jB = *(*int32)(unsafe.Add(a, uint32(d)))
	q = jB&31 - 4
	goto az
aA:
	switch q {
	case 0:
		bC = q
		goto aE
	default:
		J = d
		aB = q
		goto o
	case 6:
	case 10:
		bV = q
		goto aK
	case 11:
		bK = q
		goto aH
	}
	goto aB
aC:
	br = 0
	jE = m.G1
	if jE == 2 {
		goto c0
	}
	G = d
	dx = br
	bt = br
c1:
	jM = m.G1
	if jM == 2 {
		goto c2
	}
	bu = br
c3:
	jT = m.G1
	if jT != 0 {
		goto c4
	}
	at = base.B2i32(G&1 == 0)
c5:
	jU = m.G1
	if jU == 0 {
		goto c6
	}
	bw = G
	bx = at
c7:
	jV = m.G1
	dB = 0
	if base.B2i32(jV == dB)|base.B2i32(bu == dB) != 0 {
		goto c8
	}
	by = bw
c9:
	jY = m.G1
	if jY == 0 {
		goto da
	}
	H = by
	dC = bx
db:
	jZ = m.G1
	if jZ == 0 {
		goto dc
	}
	I = dC
	bz = bt
dd:
	j0 = m.G1
	if j0 == 0 {
		goto de
	}
df:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(bu == 1) != 0 {
		goto dg
	}
	dE = I
dh:
	au = dE
s:
	j5 = m.G1
	if j5 == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kf = m.G1
	if kf == 1 {
		e = d
		f = q
		g = 9
		goto a
	}
	bB = av
	goto aD
c0:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 12
	jI = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	jK = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	G = jJ
	dx = jL
	bt = jK
	goto c1
G:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = dI
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dF
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = dH
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 12
	av = 0
	goto l
c2:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	bu = jS
	goto c3
c4:
	at = dx
	goto c5
c6:
	if at != 0 {
		H = G
		dC = at
		goto db
	}
	dy = G >> 31
	bv = G>>1 ^ dy - dy
	dz = base.B2i32(1073741823 < uint32(bv))
	if dz != 0 {
		bw = bv
		bx = dz
		goto c7
	}
	dA = 1
	av = bv<<(uint(dA)%32) | dA
	goto l
c8:
	m.StepsLeft = b - 1
	jW = Fn1621(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		dF = bw
		dG = bx
		dH = bt
		dI = 0
		goto G
	}
	by = jW
	goto c9
da:
	av = by
	goto l
dc:
	I = 2
	bz = base.B2i32(H == 0)
	goto dd
de:
	if bz != 0 {
		au = I
		goto s
	}
	if H&2 != 0 {
		au = I
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if j1&31 != 10 {
		au = I
		goto s
	}
	goto df
dg:
	m.StepsLeft = b - 1
	j3 = Fn1689(m, H)
	a = m.M
	b = m.StepsLeft
	dD = 1
	j4 = m.G1
	if j4 == dD {
		dF = H
		dG = I
		dH = bz
		dI = dD
		goto G
	}
	dE = j3
	goto dh
di:
	av = au
	goto l
aF:
	bD = 0
	ki = m.G1
	if ki == 2 {
		goto dj
	}
	bE = d
	dJ = bD
	dK = bD
	ev = float64(0)
dk:
	kq = m.G1
	if kq == 2 {
		goto dl
	}
	bF = bD
dm:
	kx = m.G1
	if kx == 0 {
		goto dn
	}
	ax = bE
	ay = dJ
	bH = dK
	b5 = ev
do:
	kA = m.G1
	dM = 0
	if base.B2i32(kA == dM)|base.B2i32(bF == dM) != 0 {
		goto dp
	}
	r = ax
dq:
	kD = m.G1
	if kD == 0 {
		goto dr
	}
	bI = ay
ds:
	kE = m.G1
	if kE == 0 {
		goto dt
	}
du:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(bF == 1) != 0 {
		goto dv
	}
m:
	kI = m.G1
	if kI == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	kS = m.G1
	if kS == 1 {
		e = d
		f = bC
		g = 10
		goto a
	}
	bJ = dR
	goto aG
dj:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 20
	km = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(aw)))
	nm = *(*float64)(unsafe.Add(a, uint32(aw)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bE = kn
	dJ = kp
	dK = ko
	ev = nm
	goto dk
I:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = dQ
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bH
	*(*float64)(unsafe.Add(a, uint32(az)+12)) = b5
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 20
	dR = 0
	goto H
dl:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	bF = kw
	goto dm
dn:
	ky = m.G0
	bG = ky - 16
	m.G0 = bG
	nn = *(*float64)(unsafe.Add(a, uint32(bE+12)))
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dL
	kz = *(*int32)(unsafe.Add(a, _consts[19]))
	ax = dL
	ay = kz
	bH = bG
	b5 = nn
	goto do
dp:
	m.StepsLeft = b - 1
	kB = Fn2814(m, ax, ay, 4, 20)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		dO = ax
		dP = ay
		dQ = 0
		goto I
	}
	r = kB
	goto dq
dr:
	*(*float64)(unsafe.Add(a, uint32(r+12))) = base.F64_abs(b5)
	bI = base.B2i32(r == 0)
	goto ds
dt:
	if bI != 0 {
		goto m
	}
	if r&3 != 0 {
		goto m
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if kF&8 != 0 {
		goto m
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn6784(m, r)
	a = m.M
	b = m.StepsLeft
	dN = 1
	kH = m.G1
	if kH == dN {
		dO = r
		dP = bI
		dQ = dN
		goto I
	}
	goto m
dw:
	m.G0 = bH + 16
	dR = r
	goto H
aI:
	bL = 0
	kV = m.G1
	if kV == 2 {
		goto dx
	}
	j = d
	dS = bL
	dT = bL
dy:
	k3 = m.G1
	if k3 == 2 {
		goto dz
	}
	bN = bL
dA:
	la = m.G1
	if la == 0 {
		goto dB
	}
	u = dS
	bO = dT
dC:
	lb = m.G1
	if lb == 0 {
		goto dD
	}
	bP = bO
dE:
	le = m.G1
	dX = 0
	if base.B2i32(le == dX)|base.B2i32(bN == dX) != 0 {
		goto dF
	}
	bQ = bP
dG:
	lh = m.G1
	if lh == 0 {
		goto dH
	}
	aA = j
	bR = u
dI:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(bN == 1) != 0 {
		goto dJ
	}
	d0 = aA
dK:
	bS = d0
J:
	ln = m.G1
	if ln == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lx = m.G1
	if lx == 1 {
		e = d
		f = bK
		g = 11
		goto a
	}
	bU = d5
	goto aJ
dx:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 12
	kZ = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	k1 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	j = k0
	dS = k1
	dT = k2
	goto dy
L:
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = d4
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 4
	lt = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = d1
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = d3
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 12
	d5 = 0
	goto K
dz:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	bN = k9
	goto dA
dB:
	dU = *(*int32)(unsafe.Add(a, uint32(j+12)))
	u = dU
	bO = base.B2i32(dU&1 == 0)
	goto dC
dD:
	if bO == 0 {
		goto dM
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	dV = ld & 32
	if dV != 0 {
		bS = j
		goto J
	}
	dW = dV
dN:
	bP = dW
	goto dE
dM:
	lc = base.B2i32(u < 0)
	if u < 0 {
		dW = lc
		goto dN
	}
	bS = j
	goto J
dF:
	m.StepsLeft = b - 1
	lf = Fn4317(m, u)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		d1 = j
		d2 = u
		d3 = bP
		d4 = 0
		goto L
	}
	bQ = lf
	goto dG
dH:
	if j == 0 {
		goto M
	}
	if j&3 != 0 {
		goto M
	}
	T = j + 4
n:
	li = *(*int32)(unsafe.Add(a, uint32(T)))
	lj = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aA = lj
	bR = li
	goto dI
M:
	switch j {
	case 0:
		T = 18652948
		goto n
	default:
	case 2:
		goto dO
	case 6:
		goto dP
	}
	if j&1 != 0 {
		goto dQ
	}
	dY = 18654428
dR:
	T = dY
	goto n
dP:
	T = 18652944
	goto n
dO:
	T = 18652940
	goto n
dQ:
	dY = 18652876
	goto dR
dJ:
	m.StepsLeft = b - 1
	ll = Fn5226(m, bR, bQ, aA)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	lm = m.G1
	if lm == dZ {
		d1 = aA
		d2 = bR
		d3 = bQ
		d4 = dZ
		goto L
	}
	d0 = ll
	goto dK
dL:
	d5 = bS
	goto K
aL:
	m.StepsLeft = b - 1
	lA = Fn1859(m, d)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		e = d
		f = bV
		g = 12
		goto a
	}
	bW = lA
	goto aM
aN:
	lE = *(*int32)(unsafe.Add(a, _consts[17]))
	aC = lE
	goto aO
aP:
	d6 = 0
	m.StepsLeft = b - 1
	lG = Fn6978(m, J, aC, d6, d6)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		e = J
		f = aC
		g = 13
		goto a
	}
	d7 = lG
	goto aQ
aR:
	d8 = 0
	lJ = m.G1
	if lJ == 2 {
		goto dS
	}
	k = v
	ea = d8
dT:
	lQ = m.G1
	if lQ == 2 {
		goto dU
	}
	K = d8
dV:
	lX = m.G1
	if lX != 0 {
		goto dW
	}
	bX = k & 1
dX:
	lY = m.G1
	if bX|lY == 0 {
		goto dY
	}
	bY = bX
dZ:
	l1 = m.G1
	ee = 0
	if base.B2i32(l1 == ee)|base.B2i32(K == ee) != 0 {
		goto d0
	}
	bZ = k
d1:
	l4 = m.G1
	if l4 == 0 {
		goto d2
	}
	s = bZ
	ef = bY
d3:
	l5 = m.G1
	if l5 == 0 {
		goto d4
	}
	L = ef
d5:
	l7 = m.G1
	if l7 == 0 {
		goto d6
	}
d7:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(K == 1) != 0 {
		goto d8
	}
	b0 = s
d9:
	mb = m.G1
	if mb == 0 {
		goto ea
	}
	aD = b0
eb:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(K == 2) != 0 {
		goto ec
	}
	b1 = aD
ed:
	mf = m.G1
	if mf == 0 {
		goto ee
	}
	aE = b1
ef:
	mg = m.G1
	if mg == 0 {
		goto eg
	}
	aF = aE
	aG = L
eh:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(K == 3) != 0 {
		goto ei
	}
	b2 = aF
ej:
	mm = m.G1
	if mm == 0 {
		goto ek
	}
	N = b2
	aH = aG
t:
	mn = m.G1
	if mn == 0 {
		goto el
	}
	b3 = aH
em:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(K == 4) != 0 {
		goto en
	}
	ei = N
eo:
	ms = m.G1
	if ms == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	mC = m.G1
	if mC == 1 {
		e = v
		f = w
		g = 14
		goto a
	}
	aI = O
	goto aS
dS:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 8
	lN = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(d9)))
	lP = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	k = lO
	ea = lP
	goto dT
e:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = W
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 4
	my = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = U
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = V
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 8
	O = 0
	goto d
dU:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	K = lW
	goto dV
dW:
	bX = ea
	goto dX
dY:
	lZ = base.B2i32(k == 0)
	if k == 0 {
		N = k
		aH = lZ
		goto t
	}
	eb = k & 2
	if eb != 0 {
		N = k
		aH = eb
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	ed = base.B2i32(ec&31 != 10)
	if ec&31 != 10 {
		s = k
		ef = ed
		goto d3
	}
	bY = ed
	goto dZ
d0:
	m.StepsLeft = b - 1
	l2 = Fn1867(m, k)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		U = k
		V = bY
		W = 0
		goto e
	}
	bZ = l2
	goto d1
d2:
	O = bZ
	goto d
d4:
	l6 = *(*int32)(unsafe.Add(a, uint32(s)))
	L = l6&31 - 4
	goto d5
d6:
	switch L {
	case 0:
	default:
		N = s
		aH = L
		goto t
	case 10:
		aE = s
		goto ef
	case 11:
		aD = s
		goto eb
	}
	goto d7
d8:
	m.StepsLeft = b - 1
	l9 = Fn1868(m, s)
	a = m.M
	b = m.StepsLeft
	eg = 1
	ma = m.G1
	if ma == eg {
		U = s
		V = L
		W = eg
		goto e
	}
	b0 = l9
	goto d9
ea:
	O = b0
	goto d
ec:
	m.StepsLeft = b - 1
	md = Fn1867(m, aD)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		U = aD
		V = L
		W = 2
		goto e
	}
	b1 = md
	goto ed
ee:
	O = b1
	goto d
eg:
	mh = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	mi = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aF = mi
	aG = mh
	goto eh
ei:
	m.StepsLeft = b - 1
	mk = Fn4183(m, aG, aF)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		U = aF
		V = aG
		W = 3
		goto e
	}
	b2 = mk
	goto ej
ek:
	O = b2
	goto d
el:
	mo = *(*int32)(unsafe.Add(a, _consts[18]))
	b3 = mo
	goto em
en:
	eh = 0
	m.StepsLeft = b - 1
	mq = Fn6978(m, N, b3, eh, eh)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		U = N
		V = b3
		W = 4
		goto e
	}
	ei = mq
	goto eo
ep:
	O = ei
	goto d
aT:
	ek = 0
	mE = m.G1
	if mE == 2 {
		goto eq
	}
	aJ = aI
	em = ek
er:
	mL = m.G1
	if mL == 2 {
		goto es
	}
	en = ek
et:
	mS = m.G1
	if mS == 0 {
		goto eu
	}
	aL = em
ev:
	mU = m.G1
	eo = 0
	if base.B2i32(mU == eo)|base.B2i32(en == eo) != 0 {
		goto ew
	}
	ep = aJ
ex:
	mX = m.G1
	if mX == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m7 = m.G1
	if m7 == 1 {
		e = aI
		f = w
		g = 15
		goto a
	}
	es = er
	goto aU
eq:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 8
	mI = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(el)))
	mK = *(*int32)(unsafe.Add(a, uint32(el)+4))
	aJ = mJ
	em = mK
	goto er
ez:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = 0
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = aJ
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = aL
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 8
	er = 0
	goto N
es:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	en = mR
	goto et
eu:
	mT = m.G0
	aK = mT - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = w
	aL = aK
	goto ev
ew:
	m.StepsLeft = b - 1
	mV = Fn1416(m, 2, aL)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		goto ez
	}
	ep = mV
	goto ex
ey:
	m.G0 = aL + 16
	er = ep
	goto N
aV:
	m.StepsLeft = b
	return es
}
func Fn2142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bL, bM, bN, bO, bP, g, bQ, bR, bS, bT, bU, bV, bW, aS, c int32
	var v, w, aT, aU, ab, bX, bY, bZ, b0, b1, b2, b3, h, b4, b5, aV int32
	var aW, ac, b6, ad, aX, ae, aY, b7, y, b8, af, b9, ca, aZ, cb, a0 int32
	var cc, a1, z, d, f, cd, ce, cf, a2, ag, cg, ch, ci, cj, ck, A int32
	var cl, cm, cn, co, i, B, a3, ah, cp, cq, cr, cs, ct, cu, cv, ai int32
	var cw, cx, C, cy, a4, cz, cA, e, cB, aj, cC, cD, a5, cE, cF, a6 int32
	var cG, a7, a8, a9, cH, cI, cJ, cK, cL, cM, D, cN, cO, cP, ak, cQ int32
	var ba, j, cR, bb, bc, x, k, l, cS, cT, al, cU, cV, E, cW, F int32
	var cX, cY, cZ, bd, be, c0, bf, am, G, c1, c2, H, I, c3, c4, c5 int32
	var c6, c7, c8, J, c9, da, db, dc, K, an, ao, ap, dd, de, df, dg int32
	var dh, di, dj, dk, bg, bh, dl, dm, bi, dn, do, dp, dq, dr, ds, dt int32
	var L, du, dv, dw, bj, dx, aq, dy, ar, bk, as, at, dz, au, bl, av int32
	var bm, dA, N, dB, aw, dC, dD, bn, dE, bo, bp, dF, O, bq, ax, dG int32
	var P, dH, dI, dJ, dK, dL, dM, Q, dN, dO, dP, dQ, R, ay, az, aA int32
	var dR, dS, dT, dU, dV, dW, dX, dY, br, bs, dZ, d0, bt, d1, d2, d3 int32
	var d4, d5, d6, d7, S, d8, d9, ea, bu, eb, aB, ec, T, bv, aC, aD int32
	var ed, aE, bw, aF, bx, ee, U, ef, aG, eg, eh, by, ei, bz, ej, bA int32
	var bB, aH, ek, bC, V, W, o, el, em, aI, aJ, en, eo, ep, eq, er int32
	var es, X, et, eu, ev, ew, aK, aL, aM, aN, ex, ey, ez, eA, eB, eC int32
	var eD, eE, bD, bE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, Y, eO, eP int32
	var eQ, eR, eS, bF, aO, eT, aP, bG, aQ, bH, eU, Z, eV, aR, eW, eX int32
	var bI, eY, bJ, eZ, bK, e0, p, q, r, s, t, u, e1, e2, e3, e4 int32
	var e5, e6, n, e7, e8, e9 int32
	_ = eF
	aa = 0
	bL = m.G1
	if bL == 2 {
		goto o
	}
	aS = l0
	c = l1
	v = l2
	w = l3
	aT = l4
	aU = aa
	ab = aa
p:
	bX = m.G1
	if bX == 2 {
		goto q
	}
	h = aa
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	z = aS
	d = aT
	f = aU
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
v:
	cf = m.G1
	a2 = 0
	if base.B2i32(cf == a2)|base.B2i32(h == a2) != 0 {
		goto w
	}
	ba = z
x:
	j = ba
f:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	x = v
	k = w
	l = ab
z:
	cS = m.G1
	if cS == 0 {
		goto A
	}
B:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	E = j
D:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	F = E
F:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	bd = F
H:
	be = bd
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
	am = be
	G = x
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
	H = am
	I = G
M:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
	aq = d
O:
	dy = m.G1
	if dy == 0 {
		goto P
	}
	O = H
	bq = I
	ax = aq
Q:
	dG = m.G1
	if dG != 0 {
		goto R
	}
	P = f + 12
S:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
	aB = ax
U:
	ec = m.G1
	if ec == 0 {
		goto V
	}
	bA = O
	bB = P
	aH = aB
W:
	ek = m.G1
	if ek != 0 {
		goto X
	}
	if aH == 0 {
		goto b
	}
	bC = c + 12
Y:
	V = bB
	W = aH
	o = bC
c:
	el = m.G1
	if el == 0 {
		goto Z
	}
	aI = o
	aJ = V
aa:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
ac:
	eS = m.G1
	if eS == 0 {
		goto ad
	}
b:
	e0 = m.G1
	if e0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 28
	bP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = bQ
	c = bW
	v = bR
	w = bS
	aT = bT
	aU = bU
	ab = bV
	goto p
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = u
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = t
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 28
	m.StepsLeft = b
	return 0
q:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	h = b3
	goto r
s:
	b5 = m.G0
	aV = b5 - 16
	m.G0 = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&2048 != 0 {
		goto af
	}
	ac = 0
	b6 = m.G0
	ad = b6 - 16
	m.G0 = ad
	aX = *(*int32)(unsafe.Add(a, _consts[16]))
	if aX == ac {
		goto ag
	}
	y = aX
ah:
	if y != 0 {
		goto ai
	}
aj:
	af = y
g:
	m.StepsLeft = b - 1
	b9 = Fn2800(m, af)
	a = m.M
	b = m.StepsLeft
	aZ = b9
ak:
	m.StepsLeft = b - 1
	Fn2895(m, aZ, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + 16
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = cb
al:
	if a0&8192 != 0 {
		goto am
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a1 = cc
an:
	z = 2
	d = a1
	f = aV
	goto t
af:
	a0 = aW
	goto al
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(y+328)))
	aZ = ca
	goto ak
ag:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	if ae == 0 {
		af = ac
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if aY == 0 {
		af = ac
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	y = b7
	goto ah
ai:
	b8 = *(*int32)(unsafe.Add(a, _consts[20]))
	if b8 == 0 {
		goto ao
	}
	goto aj
am:
	a1 = c + 12
	goto an
u:
	switch v {
	case 0:
		j = z
		goto f
	case 1:
		goto ap
	default:
	}
	goto v
ap:
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	j = ce
	goto f
w:
	ag = 0
	cg = m.G1
	if cg == 2 {
		goto aq
	}
	i = v
	B = w
	a3 = ag
	ah = ag
ar:
	cp = m.G1
	if cp == 2 {
		goto as
	}
	ai = ag
at:
	cw = m.G1
	if cw == 0 {
		goto au
	}
	C = a3
av:
	cy = m.G1
	a4 = 0
	if base.B2i32(cy == a4)|base.B2i32(ai == a4) != 0 {
		goto aw
	}
	e = C
ax:
	cB = m.G1
	if cB != 0 {
		goto ay
	}
	aj = base.B2i32(i <= 0)
az:
	cC = m.G1
	if cC == 0 {
		goto aA
	}
aB:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(ai == 1) != 0 {
		goto aC
	}
aD:
	cF = m.G1
	if cF == 0 {
		goto aE
	}
d:
	cG = m.G1
	if cG == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cQ = m.G1
	if cQ == 1 {
		p = z
		q = v
		r = w
		s = d
		t = ab
		u = 0
		goto a
	}
	ba = ak
	goto x
aq:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	cm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	co = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = cl
	B = co
	a3 = cm
	ah = cn
	goto ar
h:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = a9
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a8
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	ak = 0
	goto e
as:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ai = cv
	goto at
au:
	cx = *(*int32)(unsafe.Add(a, _consts[21]))
	C = cx
	goto av
aw:
	m.StepsLeft = b - 1
	cz = Fn1414(m, C, i)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		a7 = C
		a8 = ah
		a9 = 0
		goto h
	}
	e = cz
	goto ax
ay:
	aj = ah
	goto az
aA:
	if aj != 0 {
		goto d
	}
	if B == 0 {
		goto d
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1418(m, e, 0, i, B, e)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cE = m.G1
	if cE == a5 {
		a7 = e
		a8 = aj
		a9 = a5
		goto h
	}
	goto aD
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a6&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a6&-4161537 | i<<15
	ak = e
	goto e
aF:
	ak = e
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	bb = d + 8
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	x = bb
	k = bc
	l = base.B2i32(bc != 2)
	goto z
A:
	if l != 0 {
		F = j
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	goto B
C:
	al = 1
	m.StepsLeft = b - 1
	cU = Fn1416(m, al, f)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == al {
		p = j
		q = x
		r = k
		s = d
		t = l
		u = al
		goto a
	}
	E = cU
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	be = E
	goto I
G:
	m.StepsLeft = b - 1
	cY = Fn1428(m, k, F)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		p = F
		q = x
		r = k
		s = d
		t = l
		u = 2
		goto a
	}
	bd = cY
	goto H
J:
	bf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	am = bf
	G = base.B2i32(bf != 2)
	goto K
L:
	if G != 0 {
		O = am
		bq = G
		ax = d
		goto Q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	H = c2
	I = f + 12
	goto M
N:
	c4 = m.G1
	if c4 == 2 {
		goto aG
	}
	K = H
	an = 141
	ao = 1
	ap = I
aH:
	dd = m.G1
	de = m.G1
	if de == 2 {
		goto aI
	}
	bg = 0
aJ:
	if base.B2i32(dd == 0)|base.B2i32(bg == 0) != 0 {
		goto aK
	}
	bi = K
aL:
	dn = m.G1
	if dn == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dx = m.G1
	if dx == 1 {
		p = H
		q = I
		r = k
		s = d
		t = l
		u = 3
		goto a
	}
	aq = bj
	goto O
aG:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	da = *(*int32)(unsafe.Add(a, uint32(J)+4))
	db = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = c9
	an = da
	ao = db
	ap = dc
	goto aH
aN:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ap
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	bj = 0
	goto i
aI:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bg = dk
	goto aJ
aK:
	bh = 1
	m.StepsLeft = b - 1
	dl = Fn7002(m, K, an, ao, ap, bh)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bh {
		goto aN
	}
	bi = dl
	goto aL
aM:
	bj = bi
	goto i
P:
	ar = aq & -3
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bk & 2048
	if as != 0 {
		goto aO
	}
	at = 0
	dz = m.G0
	au = dz - 16
	m.G0 = au
	bl = *(*int32)(unsafe.Add(a, _consts[16]))
	if bl == at {
		goto aP
	}
	N = bl
aQ:
	if N != 0 {
		goto aR
	}
aS:
	aw = N
j:
	m.StepsLeft = b - 1
	dC = Fn2800(m, aw)
	a = m.M
	b = m.StepsLeft
	bn = dC
aT:
	m.StepsLeft = b - 1
	Fn2895(m, bn, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = au + 16
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = dE
aU:
	bp = bo & 8192
	if bp != 0 {
		bA = bp
		bB = as
		aH = ar
		goto W
	}
	if ar == 0 {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+20)))
	V = as
	W = ar
	o = dF
	goto c
aO:
	bo = bk
	goto aU
aV:
	dD = *(*int32)(unsafe.Add(a, uint32(N+328)))
	bn = dD
	goto aT
aP:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	if av == 0 {
		aw = at
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if bm == 0 {
		aw = at
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	N = dA
	goto aQ
aR:
	dB = *(*int32)(unsafe.Add(a, _consts[20]))
	if dB == 0 {
		goto aV
	}
	goto aS
R:
	P = bq
	goto S
T:
	dI = m.G1
	if dI == 2 {
		goto aW
	}
	R = O
	ay = 3569
	az = 1
	aA = P
aX:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto aY
	}
	br = 0
aZ:
	if base.B2i32(dR == 0)|base.B2i32(br == 0) != 0 {
		goto a0
	}
	bt = R
a1:
	d1 = m.G1
	if d1 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eb = m.G1
	if eb == 1 {
		p = O
		q = P
		r = k
		s = ax
		t = l
		u = 4
		goto a
	}
	aB = bu
	goto U
aW:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	dO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = dN
	ay = dO
	az = dP
	aA = dQ
	goto aX
a3:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	bu = 0
	goto k
aY:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	br = dY
	goto aZ
a0:
	bs = 1
	m.StepsLeft = b - 1
	dZ = Fn7002(m, R, ay, az, aA, bs)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == bs {
		goto a3
	}
	bt = dZ
	goto a1
a2:
	bu = bt
	goto k
V:
	T = aB & -3
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = bv & 2048
	if aC != 0 {
		goto a4
	}
	aD = 0
	ed = m.G0
	aE = ed - 16
	m.G0 = aE
	bw = *(*int32)(unsafe.Add(a, _consts[16]))
	if bw == aD {
		goto a5
	}
	U = bw
a6:
	if U != 0 {
		goto a7
	}
a8:
	aG = U
l:
	m.StepsLeft = b - 1
	eg = Fn2800(m, aG)
	a = m.M
	b = m.StepsLeft
	by = eg
a9:
	m.StepsLeft = b - 1
	Fn2895(m, by, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aE + 16
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = ei
ba:
	if bz&8192 != 0 {
		goto bb
	}
	if T == 0 {
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c+20)))
	V = aC
	W = T
	o = ej
	goto c
a4:
	bz = bv
	goto ba
bc:
	eh = *(*int32)(unsafe.Add(a, uint32(U+328)))
	by = eh
	goto a9
a5:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aF
	if aF == 0 {
		aG = aD
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	if bx == 0 {
		aG = aD
		goto l
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	U = ee
	goto a6
a7:
	ef = *(*int32)(unsafe.Add(a, _consts[20]))
	if ef == 0 {
		goto bc
	}
	goto a8
bb:
	if T == 0 {
		goto b
	}
	V = aC
	W = T
	o = c + 12
	goto c
X:
	bC = bA
	goto Y
Z:
	em = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aI = o + 8
	aJ = em
	goto aa
ab:
	eo = m.G1
	if eo == 2 {
		goto bd
	}
	aK = aJ
	aL = 136
	aM = 1
	aN = aI
be:
	ex = m.G1
	ey = m.G1
	if ey == 2 {
		goto bf
	}
	bD = 0
bg:
	if base.B2i32(ex == 0)|base.B2i32(bD == 0) != 0 {
		goto bh
	}
bi:
	eH = m.G1
	if eH == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eR = m.G1
	if eR == 1 {
		p = aI
		q = aJ
		r = k
		s = W
		t = l
		u = 5
		goto a
	}
	goto ac
bd:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 16
	es = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(X)))
	eu = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aK = et
	aL = eu
	aM = ev
	aN = ew
	goto be
bj:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aN
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	goto m
bf:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bD = eE
	goto bg
bh:
	bE = 1
	m.StepsLeft = b - 1
	eF = Fn7002(m, aK, aL, aM, aN, bE)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bE {
		goto bj
	}
	goto bi
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if bF&2048 != 0 {
		goto bk
	}
	aO = 0
	eT = m.G0
	aP = eT - 16
	m.G0 = aP
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
	if bG == aO {
		goto bl
	}
	Z = bG
bm:
	if Z != 0 {
		goto bn
	}
bo:
	aR = Z
n:
	m.StepsLeft = b - 1
	eW = Fn2800(m, aR)
	a = m.M
	b = m.StepsLeft
	bI = eW
bp:
	m.StepsLeft = b - 1
	Fn2895(m, bI, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + 16
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = eY
bq:
	if bJ&8192 != 0 {
		goto br
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bK = eZ
bs:
	*(*int32)(unsafe.Add(a, uint32(bK+8))) = 2
	goto b
bk:
	bJ = bF
	goto bq
bt:
	eX = *(*int32)(unsafe.Add(a, uint32(Z+328)))
	bI = eX
	goto bp
bl:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	if aQ == 0 {
		aR = aO
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if bH == 0 {
		aR = aO
		goto n
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	Z = eU
	goto bm
bn:
	eV = *(*int32)(unsafe.Add(a, _consts[20]))
	if eV == 0 {
		goto bt
	}
	goto bo
br:
	bK = c + 12
	goto bs
ae:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bu, bv, bw, bx, by, u, bz, bA, bB, bC, bD, bE, bF, bG, H int32
	var B, am, an, aT, S, T, U, bH, bI, bJ, bK, bL, bM, bN, f, bO int32
	var V, bP, bQ, bR, ao, W, bS, aU, ap, bT, bU, bV, bW, bX, aq, bY int32
	var bZ, b0, c, aV, aW, b1, b2, b3, b4, b5, b6, b7, X, b8, b9, aX int32
	var Y, I, ca, Z, cb, ar, cc, aY, cd, as, at, ce, aZ, cf, cg, aa int32
	var ch, ab, ci, cj, a0, ck, a1, ac, au, cl, av, a2, cm, cn, aw, co int32
	var cp, cq, ax, ay, az, cr, cs, ct, cu, cv, cw, aA, cx, cy, cz, a3 int32
	var cA, a4, cB, a5, C, D, E, a6, cC, cD, ad, cE, cF, a7, cG, J int32
	var cH, a8, cI, a9, aB, ba, cJ, cK, cL, ae, i, j, cM, aC, cN, cO int32
	var cP, cQ, cR, K, cS, cT, cU, cV, cW, aD, aE, af, bb, bc, cX, cY int32
	var cZ, c0, c1, c2, c3, bd, c4, c5, aF, be, c6, c7, c8, aG, aH, c9 int32
	var bf, da, db, bg, dc, dd, de, df, dg, dh, di, L, dj, dk, dl, bh int32
	var dm, d, dn, aI, do, dp, aJ, w, g, dq, dr, ds, e, dt, du, bi int32
	var aK, bj, dv, dw, x, dx, dy, bk, bl, F, aL, h, dz, ag, aM, aN int32
	var dA, dB, dC, N, dD, dE, y, dF, z, G, dG, bm, dH, dI, dJ, dK int32
	var dL, dM, dN, bn, dO, dP, dQ, dR, dS, dT, dU, bo, dV, dW, ah, dX int32
	var bp, bq, dY, dZ, br, d0, d1, d2, d3, d4, d5, bs, d6, d7, d8, d9 int32
	var ea, bt, eb, k, ec, ed, ee, ai, aj, ak, al, ef, O, P, Q, R int32
	var eg, eh, ei, aO, aP, aQ, aR, ej, ek, aS, el, em, en, l, n, o int32
	var p, q, r, s, t, eo, ep, eq, er, es, et, v, eu, ev, ew int32
	A = 0
	bu = m.G1
	if bu == 2 {
		goto k
	}
	H = l0
	B = l1
	am = l2
	an = A
	aT = A
	S = A
	T = A
	U = A
l:
	bH = m.G1
	if bH == 2 {
		goto m
	}
	f = A
n:
	bO = m.G1
	if bO != 0 {
		goto o
	}
	V = base.B2i32(0 < H)
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	ao = H
	W = V
r:
	bS = m.G1
	aU = 0
	if base.B2i32(bS == aU)|base.B2i32(f == aU) != 0 {
		goto s
	}
	a4 = an
t:
	cB = m.G1
	if cB != 0 {
		goto u
	}
	a5 = B + 4
v:
	C = ao
	D = a5
	E = a4
	a6 = W
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	ad = a6
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	J = S
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
	ae = ad
	i = T
	j = U
C:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	d = E
E:
	dn = m.G1
	if dn == 0 {
		goto F
	}
	w = ae
	g = J
G:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	e = C
I:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	x = D
K:
	dx = m.G1
	if dx == 0 {
		goto L
	}
	F = x
	aL = d
	h = w
M:
	dz = m.G1
	if dz == 0 {
		goto N
	}
	aN = aL
O:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	dC = m.G1
	if dC == 0 {
		goto R
	}
	N = aN
S:
	dD = m.G1
	if dD == 0 {
		goto T
	}
	z = F
	G = g
U:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	k = N
W:
	ec = m.G1
	if ec == 0 {
		goto X
	}
Y:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	ai = z
	aj = k
	ak = h
	al = G
b:
	ef = m.G1
	if ef == 0 {
		goto ab
	}
	O = ai
	P = aj
	Q = ak
	R = al
c:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
ad:
	ei = m.G1
	if ei == 0 {
		goto ae
	}
	aO = O
	aP = P
	aQ = Q
	aR = R
f:
	ej = m.G1
	if ej == 0 {
		goto af
	}
	aS = e
ag:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	en = m.G1
	if en == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 32
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = bz
	B = bG
	am = bA
	an = bB
	aT = bC
	S = bD
	T = bE
	U = bF
	goto l
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = t
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 32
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
	f = bN
	goto n
o:
	V = aT
	goto p
q:
	if V != 0 {
		bR = *(*int32)(unsafe.Add(a, uint32(B)))
		ao = H - 1
		W = bR
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[22]))
	C = H
	D = B
	E = bQ
	a6 = V
	goto w
s:
	ap = 0
	bT = m.G1
	if bT == 2 {
		goto ak
	}
	c = W
	aV = ap
	aW = ap
al:
	b1 = m.G1
	if b1 == 2 {
		goto am
	}
	X = ap
an:
	b8 = m.G1
	if b8 == 0 {
		goto ao
	}
	Y = aV
	I = aW
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	Z = Y
ar:
	cb = m.G1
	if cb == 0 {
		goto as
	}
	at = Z
at:
	ce = m.G1
	aZ = 0
	if base.B2i32(ce == aZ)|base.B2i32(X == aZ) != 0 {
		goto au
	}
	aa = at
av:
	ch = m.G1
	if base.B2i32(ch == 0)&base.B2i32(aa == 2) != 0 {
		av = c
		a2 = aa
		goto aw
	}
	ab = aa
ax:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(X == 1) != 0 {
		goto ay
	}
	a1 = c
az:
	ac = a1
	au = ab
g:
	cl = m.G1
	if cl == 0 {
		goto aA
	}
	av = ac
	a2 = au
aw:
	cm = m.G1
	if cm == 0 {
		goto aB
	}
	aw = av
aC:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(X == 2) != 0 {
		goto aD
	}
aE:
	cq = m.G1
	if cq == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cA = m.G1
	if cA == 1 {
		l = ao
		n = B
		o = an
		p = W
		q = S
		r = T
		s = U
		t = 0
		goto a
	}
	a4 = a3
	goto t
ak:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	c = bY
	aV = b0
	aW = bZ
	goto al
d:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = az
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = I
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	a3 = 0
	goto h
am:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	X = b7
	goto an
ao:
	b9 = m.G0
	aX = b9 - 16
	m.G0 = aX
	Y = base.B2i32(c&255 == 14)
	I = aX
	goto ap
aq:
	if Y != 0 {
		ac = c
		au = Y
		goto g
	}
	Z = base.B2i32(c == 0)
	goto ar
as:
	if Z != 0 {
		as = Z
		goto e
	}
	ar = c & 3
	if ar != 0 {
		as = ar
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if cc&31 == 20 {
		ac = c
		au = ar
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = base.B2i32(aY&31 != 5)
	if aY&31 != 5 {
		as = cd
		goto e
	}
	ab = c
	goto ax
e:
	at = as
	goto at
au:
	m.StepsLeft = b - 1
	cf = Fn4449(m, c, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		ax = c
		ay = at
		az = 0
		goto d
	}
	aa = cf
	goto av
ay:
	m.StepsLeft = b - 1
	cj = Fn6297(m, ab)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ck = m.G1
	if ck == a0 {
		ax = c
		ay = ab
		az = a0
		goto d
	}
	a1 = cj
	goto az
aA:
	m.G0 = I + 16
	a3 = ac
	goto h
aB:
	*(*int32)(unsafe.Add(a, uint32(I))) = av
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	aw = cn
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16845794, I)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ax = aw
		ay = a2
		az = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a5 = B
	goto v
x:
	cD = *(*int32)(unsafe.Add(a, _consts[24]))
	ad = cD
	goto y
z:
	m.StepsLeft = b - 1
	cF = Fn3112(m, ad, E)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cG = m.G1
	if cG == a7 {
		l = C
		n = D
		o = E
		p = ad
		q = S
		r = T
		s = U
		t = a7
		goto a
	}
	J = cF
	goto A
B:
	if J&-3 != 0 {
		goto aG
	}
	a8 = E
aH:
	cI = m.G0
	a9 = 16
	aB = cI - a9
	m.G0 = aB
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ba
	cJ = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cK = Fn6940(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + a9
	cL = *(*int32)(unsafe.Add(a, _consts[25]))
	ae = cL
	i = a8
	j = cK
	goto C
aG:
	a8 = J
	goto aH
D:
	aC = 0
	cN = m.G1
	if cN == 2 {
		goto aI
	}
	aD = ae
	aE = 48
	af = 17889008
	bb = aC
	bc = aC
aJ:
	cX = m.G1
	if cX == 2 {
		goto aK
	}
	bd = aC
aL:
	c4 = m.G1
	if c4 == 0 {
		goto aM
	}
	aG = bb
	aH = bc
aN:
	c9 = m.G1
	bf = 0
	if base.B2i32(c9 == bf)|base.B2i32(bd == bf) != 0 {
		goto aO
	}
	bg = af
aP:
	dc = m.G1
	if dc == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dm = m.G1
	if dm == 1 {
		l = C
		n = D
		o = E
		p = ae
		q = J
		r = i
		s = j
		t = 2
		goto a
	}
	d = bh
	goto E
aI:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aD = cS
	aE = cT
	af = cU
	bb = cW
	bc = cV
	goto aJ
aR:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aD
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	bh = 0
	goto i
aK:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bd = c3
	goto aL
aM:
	c5 = m.G0
	aF = c5 - 16
	m.G0 = aF
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = be
	c6 = *(*int32)(unsafe.Add(a, uint32(be+28)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+12)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+328)))
	aG = c8
	aH = aF
	goto aN
aO:
	m.StepsLeft = b - 1
	da = Fn2826(m, aG, aD, aE, af)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aR
	}
	bg = da
	goto aP
aQ:
	m.G0 = aH + 16
	bh = bg
	goto i
F:
	aI = d + 20
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if do&1 == 0 {
		goto aS
	}
	aJ = aI
aT:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 10
	w = aJ
	g = aI
	goto G
aS:
	dp = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = dp
	goto aT
H:
	m.StepsLeft = b - 1
	dr = Fn2196(m, d, am, i, C, D, 0, 2, j)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		l = C
		n = D
		o = d
		p = w
		q = g
		r = i
		s = j
		t = 3
		goto a
	}
	e = dr
	goto I
J:
	du = m.G0
	bi = 16
	aK = du - bi
	m.G0 = aK
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bj
	dv = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	dw = Fn6941(m, dv)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + bi
	x = base.B2i32(base.B2i32(dw != 0) == 0)
	goto K
L:
	if x != 0 {
		ai = x
		aj = d
		ak = w
		al = g
		goto b
	}
	if e == 0 {
		O = x
		P = d
		Q = w
		R = g
		goto c
	}
	if e&3 != 0 {
		O = x
		P = d
		Q = w
		R = g
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if dy&31 != 12 {
		O = x
		P = d
		Q = w
		R = g
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bl = bk & -2
	F = bk
	aL = bl
	h = bl
	goto M
N:
	ag = aL
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 17889008 {
		N = ag
		goto S
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if aM != 0 {
		ag = aM
		goto aU
	}
	aN = aM
	goto O
P:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17889008)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		l = e
		n = F
		o = aN
		p = h
		q = g
		r = i
		s = j
		t = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if F&1 == 0 {
		goto aV
	}
	y = g
aW:
	if y == 0 {
		aO = F
		aP = N
		aQ = h
		aR = y
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if dF == 10 {
		aO = F
		aP = N
		aQ = h
		aR = y
		goto f
	}
	z = y + 32
	G = y
	goto U
aV:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	y = dE
	goto aW
V:
	bm = 0
	dH = m.G1
	if dH == 2 {
		goto aX
	}
	bn = bm
aY:
	dO = m.G1
	if dO == 2 {
		goto aZ
	}
	bo = bm
a0:
	dV = m.G1
	if dV == 0 {
		goto a1
	}
	ah = bn
a2:
	dX = m.G1
	bp = 0
	if base.B2i32(dX == bp)|base.B2i32(bo == bp) != 0 {
		goto a3
	}
	br = ah
a4:
	d0 = m.G1
	if d0 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eb = m.G1
	if eb == 1 {
		l = e
		n = z
		o = N
		p = h
		q = G
		r = i
		s = j
		t = 5
		goto a
	}
	k = bt
	goto W
aX:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bn = dN
	goto aY
a6:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bq
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + bs
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = ah
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bs
	bt = 0
	goto j
aZ:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bo = dU
	goto a0
a1:
	dW = *(*int32)(unsafe.Add(a, _consts[26]))
	ah = dW
	goto a2
a3:
	bq = 0
	m.StepsLeft = b - 1
	dY = Fn4769(m, ah, bq)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto a6
	}
	br = dY
	goto a4
a5:
	bt = br
	goto j
X:
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	if k == 0 {
		ai = z
		aj = k
		ak = h
		al = G
		goto b
	}
	if k&3 != 0 {
		ai = z
		aj = k
		ak = h
		al = G
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2819(m, e, k)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		l = e
		n = z
		o = k
		p = h
		q = G
		r = i
		s = j
		t = 6
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return e
ac:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16813977)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		l = e
		n = O
		o = P
		p = Q
		q = R
		r = i
		s = j
		t = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ek = *(*int32)(unsafe.Add(a, _consts[27]))
	aS = ek
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, aS, 16813940, 0)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		l = aS
		n = aO
		o = aP
		p = aQ
		q = aR
		r = i
		s = j
		t = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bo, bp, bq, br, bs, h, bt, bu, bv, bw, bx, by, bz, bA, c int32
	var p, q, r, A, aE, aF, B, bB, bC, bD, bE, bF, bG, bH, d, bI int32
	var bJ, aG, w, s, bK, bL, aH, aI, ae, G, H, bM, I, af, ag, bN int32
	var aJ, bO, bP, aK, bQ, aL, bR, ah, aM, bS, bT, aN, J, ai, aO, aP int32
	var bU, C, bV, aj, aQ, bW, aR, e, D, K, f, bX, L, bY, ak, bZ int32
	var b0, b1, b2, b3, N, b4, b5, b6, b7, O, al, am, an, b8, b9, ca int32
	var cb, cc, cd, ce, cf, aS, aT, cg, ch, aU, ci, cj, ck, cl, cm, cn int32
	var co, P, cp, cq, cr, aV, aW, cs, aX, ct, ao, cu, aY, aZ, cv, Q int32
	var cw, a0, ap, cx, cy, cz, cA, cB, R, cC, cD, cE, cF, t, S, a1 int32
	var aq, cG, cH, cI, cJ, cK, cL, cM, ar, cN, cO, T, cP, a2, cQ, cR int32
	var g, cS, as, cT, cU, a3, cV, cW, a4, cX, a5, a6, a7, cY, cZ, c0 int32
	var c1, c2, c3, U, c4, c5, c6, at, c7, u, c8, V, c9, au, av, da int32
	var db, aw, dc, ax, dd, a8, a9, ba, ay, x, de, df, bb, dg, dh, di int32
	var bc, W, dj, X, y, bd, dk, dl, az, dm, dn, do, dp, dq, aA, dr int32
	var ds, dt, E, be, bf, du, dv, dw, dx, dy, dz, dA, bg, dB, bh, dC int32
	var Y, Z, dD, bi, aB, dE, dF, v, dG, aC, bj, dH, bk, bl, dI, dJ int32
	var dK, dL, dM, dN, aD, dO, dP, dQ, bm, dR, bn, aa, dS, dT, dU, F int32
	var ab, ac, ad, dV, dW, dX, i, j, k, l, n, dY, dZ, d0, d1, d2 int32
	var d3, o, d4, d5, d6 int32
	z = 0
	bo = m.G1
	if bo == 2 {
		goto j
	}
	c = l0
	p = l1
	q = l2
	r = l3
	A = z
	aE = z
	aF = z
	B = z
k:
	bB = m.G1
	if bB == 2 {
		goto l
	}
	d = z
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	w = aE
	s = aF
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	ae = A
	G = w
	H = B
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	ag = ae
s:
	bN = m.G1
	aJ = 0
	if base.B2i32(bN == aJ)|base.B2i32(d == aJ) != 0 {
		goto t
	}
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	aK = ag
w:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	e = c
	D = aK
	K = G
	f = H
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	L = K
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	aX = L
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	aZ = aX
E:
	cv = m.G1
	if cv != 0 {
		goto F
	}
	Q = s + 8
G:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	u = D
I:
	c8 = m.G1
	if c8 == 0 {
		goto J
	}
	V = Q
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	av = V
M:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
O:
	aw = av
f:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	a9 = u
	ba = aw
Q:
	ay = a9
	x = ba
R:
	de = m.G1
	df = m.G1
	if df != 0 {
		goto S
	}
	bb = base.B2i32(e&1 == 0)
T:
	if de|bb != 0 {
		goto U
	}
	W = e >> 1
V:
	dj = m.G1
	if dj == 0 {
		goto W
	}
	X = W
	y = ay
X:
	bd = 1
	dk = m.G1
	if dk|X == 0 {
		aa = y<<(uint(bd)%32) | bd
		goto Y
	}
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 5) != 0 {
		goto Z
	}
	bn = X
aa:
	aa = bn
Y:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 6) != 0 {
		goto ab
	}
ac:
	dU = m.G1
	if dU == 0 {
		goto ad
	}
	F = aa
	ab = y
	ac = x
	ad = f
b:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
af:
	dX = m.G1
	if dX == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 32
	bs = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	by = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bt
	p = bA
	q = bu
	r = bv
	A = bw
	aE = bx
	aF = by
	B = bz
	goto k
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = n
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = l
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 32
	m.StepsLeft = b
	return 0
l:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	d = bH
	goto m
n:
	bJ = m.G0
	aG = bJ - 16
	m.G0 = aG
	w = base.B2i32(c == 0)
	s = aG
	goto o
p:
	if w != 0 {
		F = c
		ab = A
		ac = w
		ad = B
		goto b
	}
	if c&3 != 0 {
		F = c
		ab = A
		ac = w
		ad = B
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL&31 != 12 {
		F = c
		ab = A
		ac = w
		ad = B
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aI = aH & -2
	ae = aI
	G = aI
	H = aH
	goto q
r:
	I = ae
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 17889304 {
		aK = I
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if af != 0 {
		I = af
		goto ah
	}
	ag = af
	goto s
t:
	m.StepsLeft = b - 1
	Fn2371(m, G, 17889304)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = c
		j = ag
		k = G
		l = H
		n = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aL = c + 20
	if H&1 == 0 {
		goto ai
	}
	ah = aL
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM&8192 != 0 {
		goto ak
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q+20)))
	bT = *(*int32)(unsafe.Add(a, uint32(q+12)))
	aN = bS
	J = bT
al:
	ai = 2
	if J == 0 {
		C = ai
		goto c
	}
	if r < 0 {
		goto am
	}
	if J <= r {
		C = ai
		goto c
	}
	aP = r
an:
	bU = *(*int32)(unsafe.Add(a, uint32(aN+aP<<2)))
	C = bU
c:
	if C == 2 {
		goto ao
	}
	aj = C
ap:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aj
	aQ = p + 8
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bW
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = aj
	D = aR
	K = base.B2i32(aR == 0)
	f = aQ
	goto y
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(aL)))
	ah = bR
	goto aj
ak:
	aN = q + 12
	J = int32(uint32(aM)>>15) & 127
	goto al
am:
	aO = J + r
	if 0 <= aO {
		aP = aO
		goto an
	}
	C = ai
	goto c
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	aj = bV
	goto ap
z:
	if K != 0 {
		aZ = K
		goto E
	}
	L = s + 8
	goto A
B:
	ak = 2
	bZ = m.G1
	if bZ == ak {
		goto aq
	}
	O = D
	al = ak
	am = L
	an = ak
ar:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto as
	}
	aS = 0
at:
	if base.B2i32(b8 == 0)|base.B2i32(aS == 0) != 0 {
		goto au
	}
	aU = O
av:
	ci = m.G1
	if ci == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = 1
	cs = m.G1
	if cs == aW {
		i = e
		j = D
		k = L
		l = f
		n = aW
		goto a
	}
	aX = aV
	goto C
aq:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = b4
	al = b5
	am = b6
	an = b7
	goto ar
ax:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aT
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = an
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aV = 0
	goto g
as:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aS = cf
	goto at
au:
	aT = 0
	m.StepsLeft = b - 1
	cg = Fn4774(m, O, al, am, an, aT)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ax
	}
	aU = cg
	goto av
aw:
	aV = aU
	goto g
D:
	ao = p + 12
	cu = *(*int32)(unsafe.Add(a, uint32(ao)))
	aY = cu & -3
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY
	ay = ao
	x = aY
	goto R
F:
	Q = aZ
	goto G
H:
	a0 = 2
	ap = 0
	cx = m.G1
	if cx == a0 {
		goto ay
	}
	t = a0
	S = Q
	a1 = ap
	aq = ap
az:
	cG = m.G1
	if cG == 2 {
		goto aA
	}
	ar = ap
aB:
	cN = m.G1
	if cN == 0 {
		goto aC
	}
	T = a1
aD:
	cP = m.G1
	a2 = 0
	if base.B2i32(cP == a2)|base.B2i32(ar == a2) != 0 {
		goto aE
	}
	g = T
aF:
	cS = m.G1
	if cS != 0 {
		goto aG
	}
	as = base.B2i32(t <= 0)
aH:
	cT = m.G1
	if cT == 0 {
		goto aI
	}
aJ:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ar == 1) != 0 {
		goto aK
	}
aL:
	cW = m.G1
	if cW == 0 {
		goto aM
	}
d:
	cX = m.G1
	if cX == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
		i = e
		j = D
		k = Q
		l = f
		n = 2
		goto a
	}
	u = at
	goto I
ay:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 16
	cB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	cD = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	t = cC
	S = cF
	a1 = cD
	aq = cE
	goto az
h:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a7
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(U))) = t
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a6
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	at = 0
	goto e
aA:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ar = cM
	goto aB
aC:
	cO = *(*int32)(unsafe.Add(a, _consts[21]))
	T = cO
	goto aD
aE:
	m.StepsLeft = b - 1
	cQ = Fn1414(m, T, t)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a5 = T
		a6 = aq
		a7 = 0
		goto h
	}
	g = cQ
	goto aF
aG:
	as = aq
	goto aH
aI:
	if as != 0 {
		goto d
	}
	if S == 0 {
		goto d
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1418(m, g, 0, t, S, g)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cV = m.G1
	if cV == a3 {
		a5 = g
		a6 = as
		a7 = a3
		goto h
	}
	goto aL
aM:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a4&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4&-4161537 | t<<15
	at = g
	goto e
aN:
	at = g
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	V = base.B2i32(u == 0)
	goto K
L:
	if V != 0 {
		aw = V
		goto f
	}
	au = u & 3
	if au != 0 {
		aw = au
		goto f
	}
	av = au
	goto M
N:
	m.StepsLeft = b - 1
	Fn2819(m, p, u)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = e
		j = u
		k = av
		l = f
		n = 3
		goto a
	}
	goto O
P:
	ax = p + 12
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	a8 = dd | 2
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8
	a9 = ax
	ba = a8
	goto Q
S:
	bb = x
	goto T
U:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 4) != 0 {
		goto aO
	}
	bc = e
aP:
	W = bc
	goto V
aO:
	m.StepsLeft = b - 1
	dh = Fn4254(m, e)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = e
		j = ay
		k = x
		l = f
		n = 4
		goto a
	}
	bc = dh
	goto aP
W:
	X = base.B2i32(W+1073741825 < 0)
	y = W + 1
	goto X
Z:
	az = 0
	dm = m.G1
	if dm == 2 {
		goto aQ
	}
	E = y
	be = az
	bf = az
aR:
	du = m.G1
	if du == 2 {
		goto aS
	}
	bg = az
aT:
	dB = m.G1
	if dB == 0 {
		goto aU
	}
	Y = be
	Z = bf
aV:
	dD = m.G1
	bi = 0
	if base.B2i32(dD == bi)|base.B2i32(bg == bi) != 0 {
		goto aW
	}
	v = Y
aX:
	dG = m.G1
	if dG == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dR = m.G1
	if dR == 1 {
		i = X
		j = y
		k = x
		l = f
		n = 5
		goto a
	}
	bn = bm
	goto aa
aQ:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(aA)))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	E = dr
	be = ds
	bf = dt
	goto aR
aZ:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = E
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = Z
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	bm = 0
	goto i
aS:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bg = dA
	goto aT
aU:
	bh = E >> 31
	dC = *(*int32)(unsafe.Add(a, _consts[28]))
	Y = dC
	Z = bh ^ E - bh
	goto aV
aW:
	aB = 1
	m.StepsLeft = b - 1
	dE = Fn1604(m, Y, aB, aB)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == aB {
		goto aZ
	}
	v = dE
	goto aX
aY:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if aC&16384 != 0 {
		goto a0
	}
	dH = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = Z
	bk = aC
	bl = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = bl
	if E < 0 {
		goto a2
	}
a3:
	bm = v
	goto i
a0:
	bj = aC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	bk = bj
	bl = Z
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(v))) = bk & -8193
	goto a3
ab:
	m.StepsLeft = b - 1
	Fn1426(m, q, r, aa)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		i = aa
		j = y
		k = x
		l = f
		n = 6
		goto a
	}
	goto ac
ad:
	m.G0 = s + 16
	m.StepsLeft = b
	return p
ae:
	m.StepsLeft = b - 1
	Fn2372(m, F, 16778228)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = F
		j = ab
		k = ac
		l = ad
		n = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2518(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b4, b5, b6, b7, b8, b9, ca, aj, cb, cc, cd, ce, cf, cg, ch int32
	var ci, a2, cj, ck, cl, cm, cn, u, co, cp, cq, cr, cs, ct, r, ak int32
	var a3, al, am, v, cu, cv, cw, cx, cy, cz, cA, g, cB, cC, a4, d int32
	var cD, a5, w, cE, cF, cG, cH, cI, C, cJ, cK, cL, cM, cN, a6, a7 int32
	var a8, an, O, cO, cP, cQ, cR, cS, cT, cU, P, cV, cW, a9, cX, cY int32
	var D, Q, R, cZ, ba, c0, bb, c1, c2, ao, c3, S, c4, bc, T, c5 int32
	var c6, bd, c7, E, c8, be, bf, ap, aq, c9, da, db, bg, dc, bh, dd int32
	var ar, as, at, au, de, df, dg, dh, di, dj, F, dk, dl, dm, bi, dn int32
	var f, do, dp, x, dq, s, dr, ds, dt, du, bj, dv, dw, av, dx, bk int32
	var dy, aw, dz, dA, bl, y, dB, dC, bm, dD, dE, bn, bo, ax, dF, dG int32
	var ay, dH, U, c, dI, dJ, az, aA, bp, bq, dK, dL, dM, dN, V, dO int32
	var br, dP, dQ, G, dR, dS, W, dT, bs, h, aB, e, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, z, d2, d3, d4, d5, d6, d7, d8, bt, d9, X, ea int32
	var bu, bv, bw, eb, ec, bx, ed, by, Y, ee, aC, ef, bz, bA, eg, eh int32
	var ei, ej, ek, el, em, bB, en, eo, ep, eq, er, bC, es, aD, et, Z int32
	var eu, aa, ev, ew, ab, ex, ey, ez, H, eA, eB, aE, eC, eD, ac, eE int32
	var eF, eG, eH, eI, I, eJ, eK, eL, eM, eN, aF, ad, bD, aG, bE, eO int32
	var eP, eQ, eR, eS, eT, eU, aH, eV, bF, aI, aJ, aK, eW, bG, eX, eY int32
	var A, eZ, bH, e0, e1, bI, aL, e2, bJ, e3, e4, bK, bL, bM, e5, e6 int32
	var e7, e8, e9, fa, J, fb, fc, fd, bN, fe, ae, ff, aM, fg, fh, fi int32
	var fj, fk, aN, fl, fm, fn, aO, bO, aP, fo, fp, fq, fr, fs, ft, fu int32
	var af, fv, fw, K, ag, aQ, fx, bP, bQ, fy, fz, L, fA, ah, fB, aR int32
	var aS, fC, bR, fD, fE, t, fF, fG, fH, fI, fJ, aT, fK, aU, aV, aW int32
	var fL, fM, fN, fO, fP, fQ, aX, fR, fS, fT, bS, fU, bT, N, fV, fW int32
	var fX, bU, fY, ai, bV, bW, bX, aY, aZ, a0, fZ, bY, bZ, b0, f0, f1 int32
	var a1, f2, f3, f4, i, j, k, l, n, o, p, f5, f6, f7, f8, f9 int32
	var ga, B, gb, gc, gd, b1, ge, b2, gf, gg, gh, gi, gj, gk, b3, gl int32
	var gm, gn, gp, gq int32
	_ = fW
	q = 0
	b4 = m.G1
	if b4 == 2 {
		goto s
	}
	aj = l0
t:
	cb = m.G1
	cc = m.G1
	if cc == 2 {
		goto u
	}
	a2 = 0
v:
	if base.B2i32(cb == 0)|base.B2i32(a2 == 0) != 0 {
		goto w
	}
	b2 = aj
x:
	gf = m.G1
	if gf == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aj = ca
	goto t
z:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + b3
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = aj
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + b3
	m.StepsLeft = b
	return 0
u:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	a2 = ci
	goto v
w:
	cj = m.G1
	if cj == 2 {
		goto A
	}
	r = q
	ak = q
	a3 = q
	al = q
	am = q
	v = q
B:
	cu = m.G1
	if cu == 2 {
		goto C
	}
	g = q
D:
	cB = m.G1
	if cB == 0 {
		goto E
	}
	d = a3
F:
	cD = m.G1
	a5 = 0
	if base.B2i32(cD == a5)|base.B2i32(g == a5) != 0 {
		goto G
	}
	f = al
H:
	do = m.G1
	if do == 0 {
		goto I
	}
	U = ak
	c = am
J:
	dI = m.G1
	if dI == 0 {
		goto K
	}
	V = U
L:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
N:
	dQ = m.G1
	if dQ != 0 {
		goto O
	}
	G = base.B2i32(c == 2)
P:
	dR = m.G1
	if dR == 0 {
		goto Q
	}
	bs = G
	h = v
R:
	aB = r
	e = bs
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 2) != 0 {
		goto T
	}
	aD = aB
U:
	et = m.G1
	if et != 0 {
		goto V
	}
	Z = base.B2i32(aD&-3 == 0)
W:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	aa = Z
Y:
	ev = m.G1
	if ev == 0 {
		goto Z
	}
	ab = aa
aa:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 3) != 0 {
		goto ab
	}
	H = ab
ac:
	eA = m.G1
	if eA == 0 {
		goto ad
	}
	aE = H
ae:
	eC = m.G1
	if eC == 0 {
		goto af
	}
ag:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto ah
	}
	ae = aE
ai:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 5) != 0 {
		goto aj
	}
	bT = ae
ak:
	N = bT
g:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 6) != 0 {
		goto al
	}
am:
	bU = N
an:
	fY = m.G1
	if fY == 0 {
		goto ao
	}
	bW = bU
	bX = e
ap:
	aY = bW
	aZ = bX
	a0 = h
h:
	fZ = m.G1
	if fZ == 0 {
		goto aq
	}
	bY = aY
	bZ = aZ
	b0 = a0
ar:
	f0 = m.G1
	if f0 == 0 {
		goto as
	}
	a1 = d
at:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
av:
	f4 = m.G1
	if f4 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ge = m.G1
	if ge == 1 {
		goto z
	}
	b2 = b1
	goto x
A:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 24
	cn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+12))
	r = co
	ak = cp
	a3 = cq
	al = ct
	am = cr
	v = cs
	goto B
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = p
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 24
	b1 = 0
	goto i
C:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	g = cA
	goto D
E:
	cC = m.G0
	a4 = cC - 16
	m.G0 = a4
	d = a4
	goto F
G:
	w = 0
	cE = m.G1
	if cE == 2 {
		goto ax
	}
	a6 = w
	a7 = w
	a8 = w
	an = w
	O = w
ay:
	cO = m.G1
	if cO == 2 {
		goto az
	}
	P = w
aA:
	cV = m.G1
	if cV == 0 {
		goto aB
	}
	D = a6
	Q = a7
	R = a8
aC:
	cZ = m.G1
	if Q != 0 {
		goto aD
	}
	ba = 1
aE:
	if ba != 0 {
		goto aF
	}
	S = D
aG:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	T = Q
aI:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(P == 1) != 0 {
		goto aJ
	}
	E = S
aK:
	c8 = m.G1
	if c8 == 0 {
		goto aL
	}
	ap = T
	aq = O
aM:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(P == 2) != 0 {
		goto aN
	}
	bg = an
aO:
	dc = m.G1
	if dc == 0 {
		goto aP
	}
aQ:
	bh = E
aR:
	dd = m.G1
	if dd == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dn = m.G1
	if dn == 1 {
		i = r
		j = ak
		k = d
		l = al
		n = am
		o = v
		p = 0
		goto a
	}
	f = bi
	goto H
ax:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(C)))
	cK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	a6 = cJ
	a7 = cK
	a8 = cL
	an = cN
	O = cM
	goto ay
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = an
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	bi = 0
	goto j
az:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	P = cU
	goto aA
aB:
	cW = m.G0
	a9 = cW - 16
	m.G0 = a9
	cX = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	cY = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	D = cX
	Q = base.B2i32(cY == 0)
	R = a9
	goto aC
aD:
	ba = cZ
	goto aE
aF:
	c0 = m.G1
	bb = 0
	if base.B2i32(c0 == bb)|base.B2i32(P == bb) != 0 {
		goto aT
	}
	ao = D
aU:
	c3 = m.G1
	if c3 == 0 {
		bh = ao
		goto aR
	}
	S = ao
	goto aG
aT:
	m.StepsLeft = b - 1
	c1 = Fn2815(m, D, 8199, 24)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ar = D
		as = Q
		at = O
		au = 0
		goto b
	}
	ao = c1
	goto aU
aH:
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bc
	T = bc
	goto aI
aJ:
	m.StepsLeft = b - 1
	c6 = Fn2814(m, T, S, 7, 24)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c7 = m.G1
	if c7 == bd {
		ar = S
		as = T
		at = O
		au = bd
		goto b
	}
	E = c6
	goto aK
aL:
	be = E + 20
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = E + 12
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	ap = be
	aq = bf
	goto aM
aN:
	m.StepsLeft = b - 1
	da = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		ar = E
		as = ap
		at = aq
		au = 2
		goto b
	}
	bg = da
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg
	goto aQ
aS:
	m.G0 = R + 16
	bi = bh
	goto j
I:
	dp = m.G0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dp-16)+12)) = x
	dq = *(*int32)(unsafe.Add(a, uint32(x+8)))
	s = dq
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if dr != 0 {
		goto aW
	}
aX:
	dt = *(*int32)(unsafe.Add(a, uint32(s+16)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du&2147418113 == 1717960705 {
		goto aY
	}
	bj = s + 28
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	dw = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if uint32(bj) < uint32(dv+dw<<2) {
		s = bj
		goto aV
	}
c:
	bn = x + 68
aZ:
	bo = 2
	ax = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ax == 0 {
		ay = bo
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dF&126976 != 8192 {
		ay = bo
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	ay = dG
k:
	dH = *(*int32)(unsafe.Add(a, _consts[16]))
	U = dH
	c = ay
	goto J
l:
	bn = y - 8
	goto aZ
d:
	dB = *(*int32)(unsafe.Add(a, uint32(x - -64)))
	if dB == y {
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = 5
	if dC&bm != bm {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(y+4)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+1)))
	if dE&1 == 0 {
		goto l
	}
	goto c
aY:
	dA = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(dA+4)))
	if bl == 0 {
		goto c
	}
	y = bl
	goto d
a0:
	av = *(*int32)(unsafe.Add(a, uint32(s+16)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dx&2 != 0 {
		y = av
		goto d
	}
	bk = av
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bk-4)))
	aw = dy & -4
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dz&2 == 0 {
		bk = aw
		goto a1
	}
	y = aw
	goto d
aW:
	ds = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ds != 0 {
		goto a0
	}
	goto aX
K:
	if U == 0 {
		goto a2
	}
a3:
	dN = *(*int32)(unsafe.Add(a, _consts[29]))
	V = dN
	goto L
a2:
	dJ = m.G0
	az = 16
	aA = dJ - az
	m.G0 = aA
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	dK = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	dL = *(*int32)(unsafe.Add(a, uint32(bq+az)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+32)))
	m.G0 = aA + az
	if base.B2i32(dM == dK) == 0 {
		bY = r
		bZ = U
		b0 = v
		goto ar
	}
	goto a3
M:
	m.StepsLeft = b - 1
	Fn6331(m, V, 3975, f)
	a = m.M
	b = m.StepsLeft
	br = 1
	dP = m.G1
	if dP == br {
		i = r
		j = V
		k = d
		l = f
		n = c
		o = v
		p = br
		goto a
	}
	goto N
O:
	G = V
	goto P
Q:
	if G != 0 {
		aY = r
		aZ = G
		a0 = v
		goto h
	}
	if c != 2 {
		goto a4
	}
	W = -1
a5:
	dT = 36
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(dT)
	if W <= 0 {
		aY = r
		aZ = G
		a0 = W
		goto h
	}
	bs = 1
	h = W
	goto R
a4:
	dS = *(*int32)(unsafe.Add(a, uint32(c+28)))
	W = dS
	goto a5
T:
	dV = m.G1
	if dV == 2 {
		goto a6
	}
	z = e
a7:
	d2 = m.G1
	if d2 == 2 {
		goto a8
	}
	bt = 0
a9:
	d9 = m.G1
	if d9 == 0 {
		goto ba
	}
	aC = z
bb:
	ef = m.G1
	bz = 0
	if base.B2i32(ef == bz)|base.B2i32(bt == bz) != 0 {
		goto bc
	}
bd:
	eh = m.G1
	if eh == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	es = m.G1
	if es == 1 {
		i = aB
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 2
		goto a
	}
	aD = bC
	goto U
a6:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	z = d1
	goto a7
bf:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bA
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + bB
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aC
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bB
	bC = 0
	goto m
a8:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bt = d8
	goto a9
ba:
	X = 2
	if c == X {
		Y = X
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ea == 0 {
		goto bg
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bu <= z {
		Y = X
		goto e
	}
	if z < 0 {
		goto bh
	}
	bw = z
bi:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eb&32 != 0 {
		goto bj
	}
	bx = c + 36
bk:
	ed = *(*int32)(unsafe.Add(a, uint32(bx+bw<<2)))
	if ed != -1 {
		goto bl
	}
	by = 0
bm:
	Y = by
e:
	bC = Y
	goto m
bg:
	ee = *(*int32)(unsafe.Add(a, _consts[23]))
	aC = ee
	goto bb
bh:
	bv = z + bu
	if bv <= 0 {
		Y = X
		goto e
	}
	bw = bv
	goto bi
bj:
	ec = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bx = ec
	goto bk
bl:
	by = 6
	goto bm
bc:
	bA = 0
	m.StepsLeft = b - 1
	Fn2345(m, aC, 16887532, bA)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bf
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Z = aD
	goto W
X:
	if Z != 0 {
		bU = Z
		goto an
	}
	aa = base.B2i32(9 < e)
	goto Y
Z:
	if aa != 0 {
		aE = aa
		goto ae
	}
	ew = e + 48
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ew)
	ab = d + 14
	goto aa
ab:
	m.StepsLeft = b - 1
	ey = Fn6292(m, ab, 2)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = ab
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 3
		goto a
	}
	H = ey
	goto ac
ad:
	if H&1 != 0 {
		N = H<<8 | 14
		goto g
	}
	m.StepsLeft = b - 1
	eB = Fn6298(m, H)
	a = m.M
	b = m.StepsLeft
	N = eB
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto ag
ah:
	ac = 0
	eE = m.G1
	if eE == 2 {
		goto bn
	}
	aF = 16883356
	ad = d
	bD = ac
	aG = ac
	bE = ac
bo:
	eO = m.G1
	if eO == 2 {
		goto bp
	}
	aH = ac
bq:
	eV = m.G1
	if eV == 0 {
		goto br
	}
	aJ = bD
	aK = bE
bs:
	eW = m.G1
	bG = 0
	if base.B2i32(eW == bG)|base.B2i32(aH == bG) != 0 {
		goto bt
	}
	A = aJ
bu:
	eZ = m.G1
	if eZ == 0 {
		goto bv
	}
	aL = aG
bw:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aH == 1) != 0 {
		goto bx
	}
by:
	e4 = m.G1
	if e4 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fe = m.G1
	if fe == 1 {
		i = aE
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 4
		goto a
	}
	ae = bN
	goto ai
bn:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 20
	eI = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aF = eJ
	ad = eN
	bD = eK
	aG = eL
	bE = eM
	goto bo
o:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bM
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aF
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aK
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 20
	bN = 0
	goto n
bp:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aH = eU
	goto bq
br:
	bF = m.G0
	aI = bF - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ad
	aJ = bF
	aK = aI
	goto bs
bt:
	m.StepsLeft = b - 1
	eX = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		bK = aJ
		bL = aG
		bM = 0
		goto o
	}
	A = eX
	goto bu
bv:
	bH = A + 16
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if e0&32 != 0 {
		goto bA
	}
	bI = bH
bB:
	aL = bI
	goto bw
bA:
	e1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = e1
	goto bB
bx:
	m.StepsLeft = b - 1
	Fn5799(m, A, aL, aF, ad)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	e3 = m.G1
	if e3 == bJ {
		bK = A
		bL = aL
		bM = bJ
		goto o
	}
	goto by
bz:
	m.G0 = aK + 16
	bN = A
	goto n
aj:
	aM = 0
	fg = m.G1
	if fg == 2 {
		goto bC
	}
	aO = ae
	bO = aM
	aP = aM
bD:
	fo = m.G1
	if fo == 2 {
		goto bE
	}
	af = aM
bF:
	fv = m.G1
	if fv == 0 {
		goto bG
	}
	ag = aO
	aQ = bO
bH:
	fx = m.G1
	bP = 0
	if base.B2i32(fx == bP)|base.B2i32(af == bP) != 0 {
		goto bI
	}
	L = ag
bJ:
	fA = m.G1
	if fA != 0 {
		goto bK
	}
	ah = base.B2i32(L&1 == 0)
bL:
	fB = m.G1
	if fB == 0 {
		goto bM
	}
	aS = L
bN:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(af == 1) != 0 {
		goto bO
	}
bP:
	fE = m.G1
	if fE == 0 {
		goto bQ
	}
	t = aS
bR:
	fF = m.G1
	if fF == 0 {
		goto bS
	}
bT:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(af == 2) != 0 {
		goto bU
	}
bV:
	fJ = m.G1
	if fJ == 0 {
		goto bW
	}
	aT = t
p:
	fK = m.G1
	if fK == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fU = m.G1
	if fU == 1 {
		i = ae
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 5
		goto a
	}
	bT = bS
	goto ak
bC:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 12
	fk = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(aN)))
	fm = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = fl
	bO = fn
	aP = fm
	goto bD
f:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = aW
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aV
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 12
	bS = 0
	goto q
bE:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	af = fu
	goto bF
bG:
	fw = m.G0
	K = fw - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	ag = K + 8 | 1
	aQ = K
	goto bH
bI:
	bQ = 1
	m.StepsLeft = b - 1
	fy = Fn5867(m, 18620560, ag, bQ)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == bQ {
		aU = ag
		aV = aP
		aW = 0
		goto f
	}
	L = fy
	goto bJ
bK:
	ah = aP
	goto bL
bM:
	if ah != 0 {
		t = L
		goto bR
	}
	aR = *(*int32)(unsafe.Add(a, uint32(L&-2)))
	if aR&255 == 14 {
		aT = aR
		goto p
	}
	aS = aR
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fD = m.G1
	if fD == bR {
		aU = aS
		aV = ah
		aW = bR
		goto f
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	if t == 0 {
		goto r
	}
	if t&2 != 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	if fG&31 == 20 {
		aT = t
		goto p
	}
r:
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		aU = t
		aV = ah
		aW = 2
		goto f
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.G0 = aQ + 16
	bS = aT
	goto q
al:
	m.StepsLeft = b - 1
	fW = Fn1428(m, f, N)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		i = N
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 6
		goto a
	}
	goto am
ao:
	ai = e + 1
	bV = base.B2i32(ai <= h)
	if ai <= h {
		aB = bV
		e = ai
		goto S
	}
	bW = bV
	bX = ai
	goto ap
aq:
	m.G0 = d + 16
	b1 = f
	goto i
as:
	f1 = *(*int32)(unsafe.Add(a, _consts[30]))
	a1 = f1
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, a1, 16799841, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = bY
		j = bZ
		k = a1
		l = f
		n = c
		o = b0
		p = 7
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b
	return b2
}
func Fn2528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bA, bB, bC, bD, bE, w, bF, bG, bH, bI, c, j, aM, aN, bJ int32
	var bK, bL, bM, bN, bO, bP, d, bQ, bR, x, bS, y, bT, aO, bU, bV int32
	var V, bW, aP, z, e, aQ, W, X, aR, aS, bX, bY, bZ, Y, b0, Z int32
	var aa, b1, b2, ab, b3, aT, A, B, b4, ac, b5, aU, p, C, b6, b7 int32
	var ad, b8, aV, b9, D, ae, aW, af, aX, ca, ag, aY, aZ, ah, cb, q int32
	var l, cc, a0, a1, ai, cd, a2, aj, ce, cf, cg, ch, ci, ak, cj, ck int32
	var cl, E, a3, a4, cm, cn, co, cp, cq, cr, cs, a5, ct, cu, al, am int32
	var an, cv, a6, cw, cx, a7, cy, cz, cA, cB, cC, cD, cE, ao, cF, cG int32
	var cH, a8, cI, ap, cJ, a9, F, cK, G, cL, cM, cN, cO, cP, r, cQ int32
	var cR, cS, cT, cU, s, n, ba, bb, aq, cV, cW, cX, cY, cZ, c0, c1 int32
	var H, c2, c3, bc, c4, c5, ar, k, c6, I, c7, bd, c8, c9, J, da int32
	var db, K, dc, dd, be, de, as, df, dg, dh, at, au, av, di, bf, dj int32
	var dk, dl, aw, ax, ay, az, aA, dm, dn, do, dp, dq, dr, t, ds, dt int32
	var du, bg, dv, aB, dw, o, dx, dy, dz, dA, dB, bh, dC, dD, bi, bj int32
	var dE, dF, dG, dH, dI, dJ, dK, bk, dL, dM, aC, L, dN, dO, bl, bm int32
	var bn, N, aD, bo, bp, dP, aE, bq, dQ, br, aF, aG, dR, bs, bt, dS int32
	var dT, O, dU, dV, dW, dX, dY, dZ, d0, bu, d1, d2, d3, bv, d4, P int32
	var d5, bw, Q, d6, aH, aI, d7, d8, d9, R, ea, eb, ec, aJ, ed, ee int32
	var S, ef, eg, eh, bx, aK, ei, ej, T, ek, el, em, u, v, en, eo int32
	var ep, by, bz, eq, er, aL, es, et, eu, f, g, h, ev, ew, ex, ey int32
	var ez, eA, U, eB, eC, eD int32
	_, _ = bS, dj
	i = 0
	bA = m.G1
	if bA == 2 {
		goto m
	}
	c = l0
	j = l1
	aM = i
	aN = i
n:
	bJ = m.G1
	if bJ == 2 {
		goto o
	}
	d = i
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	z = aM
	e = aN
	aQ = i
	W = i
	X = i
	aR = i
	aS = i
r:
	bX = m.G1
	if bX == 0 {
		goto s
	}
	l = z
t:
	cc = m.G1
	if cc == 0 {
		goto u
	}
	ai = l
v:
	cd = m.G1
	a2 = 0
	if base.B2i32(cd == a2)|base.B2i32(d == a2) != 0 {
		goto w
	}
	ap = ai
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	F = ap
z:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
B:
	aB = F
C:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
	P = aB
E:
	d5 = m.G1
	if P != 0 {
		goto F
	}
	bw = 1
G:
	if bw == 0 {
		goto H
	}
	aI = P
I:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	R = aI
K:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	aJ = R
O:
	ed = m.G1
	if ed == 0 {
		goto P
	}
	S = c
Q:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
S:
	eh = m.G1
	if eh == 0 {
		goto T
	}
	bx = S
	aK = aJ
U:
	ei = m.G1
	if ei == 0 {
		goto V
	}
	T = bx
W:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
Y:
	em = m.G1
	if em == 0 {
		goto Z
	}
	u = T
	v = aK
d:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 7) != 0 {
		goto aa
	}
ab:
	ep = m.G1
	if ep == 0 {
		goto ac
	}
	by = u
	bz = v
ad:
	eq = m.G1
	if eq == 0 {
		goto ae
	}
	aL = by
af:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 8) != 0 {
		goto ag
	}
ah:
	eu = m.G1
	if eu == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c = bF
	j = bG
	aM = bH
	aN = bI
	goto n
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = h
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = e
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	m.StepsLeft = b
	return 0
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
	x = bR - 32
	m.G0 = x
	bS = 18655984
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = y
	bT = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aO = 8
	bU = *(*int32)(unsafe.Add(a, uint32(y+aO)))
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = V
	bW = *(*int32)(unsafe.Add(a, uint32(V+aO)))
	aP = bW + 28
	z = V
	e = x
	aQ = base.B2i32(aP == 0)
	W = bU
	X = aP
	aR = bT
	aS = bV
	goto r
s:
	if aQ != 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	bZ = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if X == bY+bZ<<2 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X+16)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if b0&2 == 0 {
		goto aj
	}
	aT = Y
ak:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(aT-8)))
	if B == A {
		p = A
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	switch int32(uint32(b4)>>12)&31 - 2 {
	case 0:
		goto al
	default:
		p = A
	case 4:
		goto am
	}
b:
	C = p
an:
	if C == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+32)))
	if b7 != 0 {
		aJ = C
		goto O
	}
e:
	ad = W + 28
	if ad == 0 {
		goto h
	}
	if aS+aR<<2 == ad {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W+40)))
	if b8 != c {
		bx = c
		aK = ad
		goto U
	}
h:
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aV
	b9 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	D = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b9+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aW & 2147418113
	if af == 858980353 {
		q = D
		goto c
	}
	if af == 1145307137 {
		q = D
		goto c
	}
	if aW&2 == 0 {
		goto ao
	}
	aZ = ae
	ah = af
ap:
	if ah == 858980353 {
		q = D
		goto c
	}
	if ah == 1145307137 {
		q = D
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aZ-4)))
	q = cb
c:
	l = base.B2i32(q == 0)
	goto t
aj:
	Z = Y
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z-8)))
	if aa != 0 {
		goto ar
	}
as:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	ab = b2 & -4
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if b3&2 == 0 {
		Z = ab
		goto aq
	}
	aT = ab
	goto ak
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b1&126976 == 24576 {
		p = aa
		goto b
	}
	goto as
al:
	ac = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ac == 0 {
		p = A
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b5&126976 == 24576 {
		goto at
	}
	aU = 0
au:
	p = aU
	goto b
am:
	C = B
	goto an
at:
	aU = ac
	goto au
ao:
	aX = ae
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	ag = ca & -4
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aY&2 == 0 {
		aX = ag
		goto av
	}
	aZ = ag
	ah = aY & 2147418113
	goto ap
u:
	if l != 0 {
		aB = l
		goto C
	}
	if j == 0 {
		u = c
		v = l
		goto d
	}
	if j&3 != 0 {
		u = c
		v = l
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = base.B2i32(a0&31 != 3)
	if a0&31 != 3 {
		u = c
		v = a1
		goto d
	}
	ai = a1
	goto v
w:
	aj = 0
	ce = m.G1
	if ce == 2 {
		goto aw
	}
	E = j
	a3 = aj
	a4 = aj
ax:
	cm = m.G1
	if cm == 2 {
		goto ay
	}
	a5 = aj
az:
	ct = m.G1
	if ct == 0 {
		goto aA
	}
	am = a3
	an = a4
aB:
	cv = m.G1
	a6 = 0
	if base.B2i32(cv == a6)|base.B2i32(a5 == a6) != 0 {
		goto aC
	}
	a7 = E
aD:
	cy = m.G1
	if cy == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cI = m.G1
	if cI == 1 {
		f = c
		g = ai
		h = 0
		goto a
	}
	ap = a8
	goto x
aw:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ak)))
	ck = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	E = cj
	a3 = cl
	a4 = ck
	goto ax
aF:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = E
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = am
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	a8 = 0
	goto i
ay:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a5 = cs
	goto az
aA:
	cu = m.G0
	al = cu - 16
	m.G0 = al
	am = al + 15
	an = al
	goto aB
aC:
	m.StepsLeft = b - 1
	cw = Fn6783(m, E, am, 3957)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto aF
	}
	a7 = cw
	goto aD
aE:
	m.G0 = an + 16
	a8 = a7
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16945803
	if ap&-3 != 0 {
		goto aG
	}
	a9 = 16782991
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a9
	F = e + 16
	goto z
aG:
	a9 = 16976656
	goto aH
A:
	G = 0
	cL = m.G1
	if cL == 2 {
		goto aI
	}
	s = 16924669
	n = F
	ba = G
	bb = G
	aq = G
aJ:
	cV = m.G1
	if cV == 2 {
		goto aK
	}
	H = G
aL:
	c2 = m.G1
	if c2 == 0 {
		goto aM
	}
	ar = ba
	k = bb
aN:
	c6 = m.G1
	if c6 == 0 {
		goto aO
	}
	I = ar
aP:
	c7 = m.G1
	bd = 0
	if base.B2i32(c7 == bd)|base.B2i32(H == bd) != 0 {
		goto aQ
	}
	J = I
aR:
	da = m.G1
	if da == 0 {
		goto aS
	}
	K = aq
aT:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(H == 1) != 0 {
		goto aU
	}
	as = n
aV:
	df = m.G1
	if df == 0 {
		goto aW
	}
	at = s
	au = as
	av = J
aX:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(H == 2) != 0 {
		goto aY
	}
j:
	dl = m.G1
	if dl == 0 {
		goto aZ
	}
k:
	bg = 1
	dv = m.G1
	if dv == bg {
		f = c
		g = F
		h = bg
		goto a
	}
	goto B
aI:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = cQ
	n = cU
	ba = cR
	bb = cS
	aq = cT
	goto aJ
f:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aA
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = az
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 20
	goto k
aK:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	H = c1
	goto aL
aM:
	c3 = m.G0
	bc = c3 - 16
	m.G0 = bc
	m.StepsLeft = b - 1
	c4 = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ar = base.B2i32(c5 == 2)
	k = bc
	goto aN
aO:
	if ar != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	I = k + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	c8 = Fn7181(m, I)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aw = s
		ax = n
		ay = I
		az = aq
		aA = 0
		goto f
	}
	J = c8
	goto aR
aS:
	db = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K = db
	goto aT
aU:
	m.StepsLeft = b - 1
	dd = Fn2352(m, 0, J, K, s, n)
	a = m.M
	b = m.StepsLeft
	be = 1
	de = m.G1
	if de == be {
		aw = s
		ax = n
		ay = J
		az = K
		aA = be
		goto f
	}
	as = dd
	goto aV
aW:
	dg = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = as
	dh = *(*int32)(unsafe.Add(a, _consts[12]))
	at = dg
	au = dh
	av = k + 12
	goto aX
aY:
	bf = 1
	m.StepsLeft = b - 1
	dj = Fn7065(m, at, au, bf, av)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == bf {
		aw = at
		ax = au
		ay = av
		az = K
		aA = 2
		goto f
	}
	goto j
aZ:
	m.G0 = k + 16
	goto k
D:
	o = 0
	dx = m.G1
	if dx == 2 {
		goto a0
	}
	bi = o
	bj = o
a1:
	dE = m.G1
	if dE == 2 {
		goto a2
	}
	bk = o
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	bn = o
	N = bi
	aD = bj
	bo = o
	bp = o
a5:
	dP = m.G1
	if dP == 0 {
		goto a6
	}
	aG = N
a7:
	dR = m.G1
	bs = 0
	if base.B2i32(dR == bs)|base.B2i32(bk == bs) != 0 {
		goto a8
	}
a9:
	dT = m.G1
	if dT == 0 {
		goto ba
	}
	O = aG
g:
	dU = m.G1
	if dU == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d4 = m.G1
	if d4 == 1 {
		f = c
		g = aB
		h = 2
		goto a
	}
	P = bv
	goto E
a0:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bh)))
	dD = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = dD
	bj = dC
	goto a1
bc:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bt
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aD
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aG
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	bv = 0
	goto l
a2:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bk = dK
	goto a3
a4:
	dM = m.G0
	aC = dM - 16
	m.G0 = aC
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = L
	dN = *(*int32)(unsafe.Add(a, uint32(L)))
	dO = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bl = dN + dO<<2
	bm = *(*int32)(unsafe.Add(a, uint32(L+8)))
	bn = bm
	N = 0
	aD = aC
	bo = bl
	bp = base.B2i32(uint32(bl) <= uint32(bm))
	goto a5
a6:
	if bp != 0 {
		O = N
		goto g
	}
	aE = bn
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dQ&128 == 0 {
		goto be
	}
	br = aE + 28
	if uint32(br) < uint32(bo) {
		aE = br
		goto bd
	}
	O = N
	goto g
be:
	m.StepsLeft = b - 1
	aF = Fn6960(m, bq)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		O = aF
		goto g
	}
	aG = aF
	goto a7
a8:
	bt = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16864058, bt)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.G0 = aD + 16
	bv = O
	goto l
F:
	bw = d5
	goto G
H:
	Q = P
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if d6&128 != 0 {
		by = c
		bz = Q
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if aH != 0 {
		Q = aH
		goto bf
	}
	aI = aH
	goto I
J:
	m.StepsLeft = b - 1
	d8 = Fn7202(m)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = c
		g = aI
		h = 3
		goto a
	}
	R = d8
	goto K
L:
	m.StepsLeft = b - 1
	Fn2540(m, R, j)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		f = c
		g = R
		h = 4
		goto a
	}
	goto M
N:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
P:
	ee = *(*int32)(unsafe.Add(a, _consts[8]))
	S = ee
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16804738, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = S
		g = aJ
		h = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ej = *(*int32)(unsafe.Add(a, _consts[8]))
	T = ej
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16848132, 0)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		f = T
		g = aK
		h = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn2348(m, j, 3)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = u
		g = v
		h = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16844446
	er = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = er
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, aL, 16797274, e)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = aL
		g = bz
		h = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, b2, b3, b4, b5, b6, r, b7, b8, b9, ca, cb, cc, cd, ce, c int32
	var s, a3, a4, af, ag, ah, ai, cf, cg, ch, ci, cj, ck, cl, g, cm int32
	var a5, a6, aj, d, cn, a7, w, co, cp, cq, cr, cs, a8, ct, cu, a9 int32
	var ba, cv, cw, cx, cy, cz, cA, cB, bb, cC, cD, ak, H, cE, cF, bc int32
	var bd, be, I, al, bf, bg, cG, am, bh, cH, bi, an, ao, cI, bj, bk int32
	var cJ, cK, J, cL, cM, cN, cO, cP, cQ, cR, bl, cS, cT, cU, bm, cV int32
	var ap, cW, cX, cY, K, cZ, c0, c1, bn, c2, c3, A, e, h, f, i int32
	var c4, c5, aq, ar, c6, as, at, c7, c8, au, c9, bo, L, N, da, av int32
	var db, bp, B, bq, br, dc, O, aw, bs, ax, bt, dd, ay, bu, bv, az int32
	var de, C, x, df, bw, bx, aA, dg, aB, dh, di, dj, dk, dl, aC, dm int32
	var dn, do, P, by, bz, dp, dq, dr, ds, dt, du, dv, bA, dw, dx, aD int32
	var aE, aF, dy, bB, dz, dA, bC, dB, dC, dD, dE, dF, dG, dH, aG, dI int32
	var dJ, dK, bD, bE, dL, aH, dM, bF, Q, dN, R, dO, dP, dQ, dR, dS int32
	var D, dT, dU, dV, dW, dX, E, y, bG, bH, aI, dY, dZ, d0, d1, d2 int32
	var d3, d4, S, d5, d6, bI, d7, d8, aJ, t, d9, T, ea, bJ, eb, ec int32
	var U, ed, ee, V, ef, eg, bK, eh, aK, ei, ej, ek, aL, aM, aN, el int32
	var bL, em, en, eo, aO, aP, aQ, aR, aS, ep, eq, er, es, et, eu, F int32
	var ev, ew, ex, ey, aT, ez, z, eA, eB, eC, eD, eE, bM, eF, eG, bN int32
	var bO, eH, eI, eJ, eK, eL, eM, eN, bP, eO, eP, aU, W, eQ, eR, bQ int32
	var bR, bS, X, aV, bT, bU, eS, aW, bV, eT, bW, aX, aY, eU, bX, bY int32
	var eV, eW, Y, eX, eY, eZ, e0, e1, e2, e3, bZ, e4, e5, e6, b0, e7 int32
	var Z, e8, b1, aa, e9, aZ, a0, fa, fb, fc, ab, fd, fe, ff, G, fg int32
	var fh, fi, a1, fj, fk, ac, fl, fm, fn, ad, ae, fo, fp, a2, fq, fr int32
	var fs, j, k, l, n, o, p, q, ft, fu, fv, fw, fx, fy, u, fz int32
	var fA, fB int32
	_, _ = cY, em
	v = 0
	b2 = m.G1
	if b2 == 2 {
		goto o
	}
	c = l0
	s = l1
	a3 = v
	a4 = v
	af = v
	ag = v
	ah = v
	ai = v
p:
	cf = m.G1
	if cf == 2 {
		goto q
	}
	g = v
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	aj = a3
	d = a4
t:
	cn = m.G1
	a7 = 0
	if base.B2i32(cn == a7)|base.B2i32(g == a7) != 0 {
		goto u
	}
	ap = aj
v:
	cW = m.G1
	if cW == 0 {
		goto w
	}
	A = ap
	e = af
	h = ag
	f = ah
	i = ai
x:
	c4 = m.G1
	if c4 == 0 {
		goto y
	}
	x = A
z:
	df = m.G1
	if df == 0 {
		goto A
	}
	aA = x
B:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	aH = aA
D:
	dM = m.G1
	if dM == 0 {
		goto E
	}
	Q = aH
F:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	aT = Q
I:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	Z = aT
K:
	e8 = m.G1
	if Z != 0 {
		goto L
	}
	b1 = 1
M:
	if b1 == 0 {
		goto N
	}
	a0 = Z
O:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	ab = a0
Q:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	ff = m.G1
	if ff == 0 {
		goto T
	}
	G = ab
d:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
V:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	a1 = G
X:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	ac = c
Z:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
ab:
	fn = m.G1
	if fn == 0 {
		goto ac
	}
	ad = ac
	ae = a1
e:
	fo = m.G1
	if fo == 0 {
		goto ad
	}
	a2 = ad
ae:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(g == 8) != 0 {
		goto af
	}
ag:
	fs = m.G1
	if fs == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 32
	b6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = b7
	s = ce
	a3 = b8
	a4 = b9
	af = ca
	ag = cb
	ah = cc
	ai = cd
	goto p
a:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = q
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = p
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 32
	m.StepsLeft = b
	return 0
q:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	g = cl
	goto r
s:
	a5 = m.G0
	a6 = a5 - 32
	m.G0 = a6
	aj = a5
	d = a6
	goto t
u:
	w = 0
	co = m.G1
	if co == 2 {
		goto ai
	}
	a9 = w
	ba = w
aj:
	cv = m.G1
	if cv == 2 {
		goto ak
	}
	bb = w
al:
	cC = m.G1
	if cC == 0 {
		goto am
	}
	be = w
	I = a9
	al = ba
	bf = w
	bg = w
an:
	cG = m.G1
	if cG == 0 {
		goto ao
	}
	ao = I
ap:
	cI = m.G1
	bj = 0
	if base.B2i32(cI == bj)|base.B2i32(bb == bj) != 0 {
		goto aq
	}
ar:
	cK = m.G1
	if cK == 0 {
		goto as
	}
	J = ao
f:
	cL = m.G1
	if cL == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cV = m.G1
	if cV == 1 {
		j = c
		k = aj
		l = af
		n = ag
		o = ah
		p = ai
		q = 0
		goto a
	}
	ap = bm
	goto v
ai:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(a8)))
	cu = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = cu
	ba = ct
	goto aj
au:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bk
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = al
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ao
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	bm = 0
	goto i
ak:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	bb = cB
	goto al
am:
	cD = m.G0
	ak = cD - 16
	m.G0 = ak
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = H
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	cF = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bc = cE + cF<<2
	bd = *(*int32)(unsafe.Add(a, uint32(H+8)))
	be = bd
	I = 0
	al = ak
	bf = bc
	bg = base.B2i32(uint32(bc) <= uint32(bd))
	goto an
ao:
	if bg != 0 {
		J = I
		goto f
	}
	am = be
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am+16)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cH&128 == 0 {
		goto aw
	}
	bi = am + 28
	if uint32(bi) < uint32(bf) {
		am = bi
		goto av
	}
	J = I
	goto f
aw:
	m.StepsLeft = b - 1
	an = Fn6960(m, bh)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		J = an
		goto f
	}
	ao = an
	goto ap
aq:
	bk = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16864058, bk)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto au
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.G0 = al + 16
	bm = J
	goto i
w:
	cX = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	cY = 18655984
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	cZ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	c1 = *(*int32)(unsafe.Add(a, uint32(K)))
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bn
	c2 = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+156)))
	A = base.B2i32(c3 == 0)
	e = cX
	h = cZ
	f = c0
	i = c1
	goto x
y:
	if A == 0 {
		goto ax
	}
	if e != 0 {
		ad = c
		ae = A
		goto e
	}
ay:
	aq = f + 28
	if aq == 0 {
		goto j
	}
	if i+h<<2 == aq {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+44)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if c6&2 == 0 {
		goto az
	}
	bo = ar
aA:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(bo-8)))
	if N == L {
		B = L
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	switch int32(uint32(da)>>12)&31 - 2 {
	case 0:
		goto aB
	default:
		B = L
	case 4:
		goto aC
	}
b:
	bq = B
aD:
	if bq != 0 {
		ad = c
		ae = aq
		goto e
	}
j:
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = br
	dc = *(*int32)(unsafe.Add(a, uint32(br+8)))
	O = 0
	aw = *(*int32)(unsafe.Add(a, uint32(dc+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bs & 2147418113
	if ax == 858980353 {
		C = O
		goto c
	}
	if ax == 1145307137 {
		C = O
		goto c
	}
	if bs&2 == 0 {
		goto aE
	}
	bv = aw
	az = ax
aF:
	if az == 858980353 {
		C = O
		goto c
	}
	if az == 1145307137 {
		C = O
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(bv-4)))
	C = de
c:
	x = base.B2i32(C == 0)
	goto z
ax:
	c5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if c5 == 0 {
		goto ay
	}
	ad = c
	ae = A
	goto e
az:
	as = ar
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(as-8)))
	if at != 0 {
		goto aH
	}
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(as-4)))
	au = c8 & -4
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if c9&2 == 0 {
		as = au
		goto aG
	}
	bo = au
	goto aA
aH:
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c7&126976 == 24576 {
		B = at
		goto b
	}
	goto aI
aB:
	av = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if av == 0 {
		B = L
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(av)))
	if db&126976 == 24576 {
		goto aJ
	}
	bp = 0
aK:
	B = bp
	goto b
aC:
	bq = N
	goto aD
aJ:
	bp = av
	goto aK
aE:
	bt = aw
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bt-4)))
	ay = dd & -4
	bu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bu&2 == 0 {
		bt = ay
		goto aL
	}
	bv = ay
	az = bu & 2147418113
	goto aF
A:
	if x != 0 {
		aT = x
		goto I
	}
	if s == 0 {
		G = x
		goto d
	}
	if s&3 != 0 {
		G = x
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = base.B2i32(bw&31 != 3)
	if bw&31 != 3 {
		G = bx
		goto d
	}
	aA = bx
	goto B
C:
	aB = 0
	dh = m.G1
	if dh == 2 {
		goto aM
	}
	P = s
	by = aB
	bz = aB
aN:
	dp = m.G1
	if dp == 2 {
		goto aO
	}
	bA = aB
aP:
	dw = m.G1
	if dw == 0 {
		goto aQ
	}
	aE = by
	aF = bz
aR:
	dy = m.G1
	bB = 0
	if base.B2i32(dy == bB)|base.B2i32(bA == bB) != 0 {
		goto aS
	}
	bC = P
aT:
	dB = m.G1
	if dB == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bE = 1
	dL = m.G1
	if dL == bE {
		j = c
		k = aA
		l = e
		n = h
		o = f
		p = i
		q = bE
		goto a
	}
	aH = bD
	goto D
aM:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	dn = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	P = dm
	by = do
	bz = dn
	goto aN
aV:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = P
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aE
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	bD = 0
	goto k
aO:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bA = dv
	goto aP
aQ:
	dx = m.G0
	aD = dx - 16
	m.G0 = aD
	aE = aD + 15
	aF = aD
	goto aR
aS:
	m.StepsLeft = b - 1
	dz = Fn6783(m, P, aE, 3957)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto aV
	}
	bC = dz
	goto aT
aU:
	m.G0 = aF + 16
	bD = bC
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16925231
	if aH&-3 != 0 {
		goto aW
	}
	bF = 16782991
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bF
	Q = d + 16
	goto F
aW:
	bF = 16976656
	goto aX
G:
	R = 0
	dO = m.G1
	if dO == 2 {
		goto aY
	}
	E = 16924669
	y = Q
	bG = R
	bH = R
	aI = R
aZ:
	dY = m.G1
	if dY == 2 {
		goto a0
	}
	S = R
a1:
	d5 = m.G1
	if d5 == 0 {
		goto a2
	}
	aJ = bG
	t = bH
a3:
	d9 = m.G1
	if d9 == 0 {
		goto a4
	}
	T = aJ
a5:
	ea = m.G1
	bJ = 0
	if base.B2i32(ea == bJ)|base.B2i32(S == bJ) != 0 {
		goto a6
	}
	U = T
a7:
	ed = m.G1
	if ed == 0 {
		goto a8
	}
	V = aI
a9:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(S == 1) != 0 {
		goto ba
	}
	aK = y
bb:
	ei = m.G1
	if ei == 0 {
		goto bc
	}
	aL = E
	aM = aK
	aN = U
bd:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(S == 2) != 0 {
		goto be
	}
l:
	eo = m.G1
	if eo == 0 {
		goto bf
	}
m:
	ey = m.G1
	if ey == 1 {
		j = c
		k = Q
		l = e
		n = h
		o = f
		p = i
		q = 2
		goto a
	}
	goto H
aY:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 20
	dS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(D)))
	dU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = dT
	y = dX
	bG = dU
	bH = dV
	aI = dW
	goto aZ
g:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = aS
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aR
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	goto m
a0:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	S = d4
	goto a1
a2:
	d6 = m.G0
	bI = d6 - 16
	m.G0 = bI
	m.StepsLeft = b - 1
	d7 = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aJ = base.B2i32(d8 == 2)
	t = bI
	goto a3
a4:
	if aJ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y
	T = t + 8
	goto a5
a6:
	m.StepsLeft = b - 1
	eb = Fn7181(m, T)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		aO = E
		aP = y
		aQ = T
		aR = aI
		aS = 0
		goto g
	}
	U = eb
	goto a7
a8:
	ee = *(*int32)(unsafe.Add(a, uint32(t)+8))
	V = ee
	goto a9
ba:
	m.StepsLeft = b - 1
	eg = Fn2352(m, 0, U, V, E, y)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eh = m.G1
	if eh == bK {
		aO = E
		aP = y
		aQ = U
		aR = V
		aS = bK
		goto g
	}
	aK = eg
	goto bb
bc:
	ej = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aK
	ek = *(*int32)(unsafe.Add(a, _consts[12]))
	aL = ej
	aM = ek
	aN = t + 12
	goto bd
be:
	bL = 1
	m.StepsLeft = b - 1
	em = Fn7065(m, aL, aM, bL, aN)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bL {
		aO = aL
		aP = aM
		aQ = aN
		aR = V
		aS = 2
		goto g
	}
	goto l
bf:
	m.G0 = t + 16
	goto m
J:
	z = 0
	eA = m.G1
	if eA == 2 {
		goto bg
	}
	bN = z
	bO = z
bh:
	eH = m.G1
	if eH == 2 {
		goto bi
	}
	bP = z
bj:
	eO = m.G1
	if eO == 0 {
		goto bk
	}
	bS = z
	X = bN
	aV = bO
	bT = z
	bU = z
bl:
	eS = m.G1
	if eS == 0 {
		goto bm
	}
	aY = X
bn:
	eU = m.G1
	bX = 0
	if base.B2i32(eU == bX)|base.B2i32(bP == bX) != 0 {
		goto bo
	}
bp:
	eW = m.G1
	if eW == 0 {
		goto bq
	}
	Y = aY
h:
	eX = m.G1
	if eX == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e7 = m.G1
	if e7 == 1 {
		j = c
		k = aT
		l = e
		n = h
		o = f
		p = i
		q = 3
		goto a
	}
	Z = b0
	goto K
bg:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 8
	eE = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bM)))
	eG = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bN = eG
	bO = eF
	goto bh
bs:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bY
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aV
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aY
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	b0 = 0
	goto n
bi:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bP = eN
	goto bj
bk:
	eP = m.G0
	aU = eP - 16
	m.G0 = aU
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = W
	eQ = *(*int32)(unsafe.Add(a, uint32(W)))
	eR = *(*int32)(unsafe.Add(a, uint32(W+4)))
	bQ = eQ + eR<<2
	bR = *(*int32)(unsafe.Add(a, uint32(W+8)))
	bS = bR
	X = 0
	aV = aU
	bT = bQ
	bU = base.B2i32(uint32(bQ) <= uint32(bR))
	goto bl
bm:
	if bU != 0 {
		Y = X
		goto h
	}
	aW = bS
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if eT&128 == 0 {
		goto bu
	}
	bW = aW + 28
	if uint32(bW) < uint32(bT) {
		aW = bW
		goto bt
	}
	Y = X
	goto h
bu:
	m.StepsLeft = b - 1
	aX = Fn6960(m, bV)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		Y = aX
		goto h
	}
	aY = aX
	goto bn
bo:
	bY = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16864058, bY)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bs
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	m.G0 = aV + 16
	b0 = Y
	goto n
L:
	b1 = e8
	goto M
N:
	aa = Z
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if e9&128 != 0 {
		a1 = aa
		goto X
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if aZ != 0 {
		aa = aZ
		goto bv
	}
	a0 = aZ
	goto O
P:
	m.StepsLeft = b - 1
	fb = Fn7202(m)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		j = c
		k = a0
		l = e
		n = h
		o = f
		p = i
		q = 4
		goto a
	}
	ab = fb
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2540(m, ab, s)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		j = c
		k = ab
		l = e
		n = h
		o = f
		p = i
		q = 5
		goto a
	}
	goto S
T:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
U:
	m.StepsLeft = b - 1
	Fn2348(m, s, 3)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		j = c
		k = G
		l = e
		n = h
		o = f
		p = i
		q = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16844435
	fk = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = fk
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16797274, d)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		j = ac
		k = a1
		l = e
		n = h
		o = f
		p = i
		q = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	fp = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = fp
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, a2, 16836295, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		j = a2
		k = ae
		l = e
		n = h
		o = f
		p = i
		q = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bJ, bK, bL, bM, bN, s, bO, bP, bQ, bR, bS, bT, bU, bV, c int32
	var h, i, ah, x, aQ, aR, O, bW, bX, bY, bZ, b0, b1, b2, j, b3 int32
	var b4, aS, d, P, b5, aT, Q, aU, E, F, b6, aV, ai, b7, aW, b8 int32
	var b9, R, ca, cb, cc, cd, ce, S, cf, cg, ch, ci, t, z, G, aX int32
	var cj, ck, cl, cm, cn, co, cp, aj, cq, A, cr, cs, aY, aZ, a0, T int32
	var U, ct, ak, a1, cu, a2, cv, cw, cx, a3, cy, a4, V, W, cz, cA int32
	var al, cB, a5, cC, cD, a6, a7, a8, a9, cE, cF, cG, cH, cI, cJ, X int32
	var cK, cL, cM, ba, bb, cN, f, cO, bc, cP, cQ, bd, am, be, cR, bf int32
	var bg, an, bh, e, g, cS, cT, cU, cV, cW, bi, ao, bj, Y, ap, cX int32
	var cY, cZ, H, I, J, c0, c1, c2, aq, ar, as, c3, bk, c4, c5, c6 int32
	var c7, c8, c9, da, bl, db, dc, dd, de, df, dg, dh, bm, di, dj, at int32
	var dk, bn, bo, dl, dm, dn, do, dp, dq, dr, bp, ds, dt, du, dv, dw int32
	var dx, dy, Z, aa, K, dz, ab, dA, au, L, dB, av, bq, dC, dD, aw int32
	var br, dE, dF, ax, bs, dG, dH, bt, ac, dI, ay, az, ad, aA, dJ, dK int32
	var dL, u, v, y, N, dM, dN, aB, bu, dO, bv, dP, dQ, aC, bw, ae int32
	var af, aD, dR, aE, dS, dT, dU, dV, dW, B, dX, dY, dZ, d0, d1, d2 int32
	var aF, aG, aH, aI, bx, by, d3, d4, d5, d6, d7, d8, d9, bz, ea, eb int32
	var aJ, bA, aK, aL, ec, bB, ed, ee, ef, eg, eh, ei, ej, ek, el, C int32
	var em, en, eo, ep, eq, bC, aM, er, es, et, eu, ev, ew, bD, ex, ey int32
	var ag, aN, ez, eA, eB, eC, eD, eE, eF, aO, eG, bE, eH, eI, aP, eJ int32
	var bF, eK, eL, bG, bH, eM, eN, eO, eP, eQ, eR, bI, eS, eT, eU, eV int32
	var eW, k, l, n, o, p, q, r, eX, eY, eZ, e0, e1, e2, w, e3 int32
	var e4, e5 int32
	_ = ed
	D = 0
	bJ = m.G1
	if bJ == 2 {
		goto k
	}
	c = l0
	h = l1
	i = l2
	ah = l3
	x = D
	aQ = D
	aR = D
	O = D
l:
	bW = m.G1
	if bW == 2 {
		goto m
	}
	j = D
n:
	b3 = m.G1
	if b3 == 0 {
		goto o
	}
	d = aQ
	P = aR
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	E = P
	F = O
r:
	b6 = m.G1
	if E != 0 {
		goto s
	}
	aV = 1
t:
	ai = 0
	b7 = m.G1
	if base.B2i32(b7 == ai)|base.B2i32(j == ai) != 0 {
		goto u
	}
	aW = ai
v:
	if aW != 0 {
		goto w
	}
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	f = x
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	e = E
	g = F
B:
	cS = m.G1
	if cS == 0 {
		goto C
	}
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
F:
	cV = m.G1
	if cV == 0 {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	Y = f
	ap = g
I:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	H = Y
	I = e
	J = ap
c:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	aq = H
	ar = I
	as = J
P:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
R:
	dy = m.G1
	if dy == 0 {
		goto S
	}
	Z = aq
	aa = ar
	K = as
T:
	dz = m.G1
	if dz == 0 {
		goto U
	}
	ad = c
	aA = K
V:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	dL = m.G1
	if dL == 0 {
		goto Y
	}
	u = ad
	v = Z
	y = aa
	N = aA
b:
	dM = m.G1
	if dM == 0 {
		goto Z
	}
	ae = h
	af = i
	aD = N
aa:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(j == 7) != 0 {
		goto ab
	}
ac:
	eq = m.G1
	if eq == 0 {
		goto ad
	}
	aM = aD
ae:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(j == 8) != 0 {
		goto af
	}
ag:
	eW = m.G1
	if eW == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 32
	bN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+28))
	c = bO
	h = bP
	i = bQ
	ah = bR
	x = bV
	aQ = bS
	aR = bT
	O = bU
	goto l
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = r
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 32
	m.StepsLeft = b
	return 0
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	j = b2
	goto n
o:
	b4 = m.G0
	aS = b4 + -64
	m.G0 = aS
	d = aS
	P = base.B2i32(c == 0)
	goto p
q:
	if P != 0 {
		H = x
		I = P
		J = O
		goto c
	}
	aT = c & 3
	if aT != 0 {
		H = x
		I = aT
		J = O
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = Q & 2048
	if aU != 0 {
		H = x
		I = aU
		J = Q
		goto c
	}
	E = base.B2i32(Q&16415 != 16389)
	F = Q
	goto r
s:
	aV = b6
	goto t
u:
	aW = aV
	goto v
w:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = c
		l = h
		n = i
		o = x
		p = E
		q = F
		r = 0
		goto a
	}
	goto x
y:
	R = 0
	ca = m.G1
	if ca == 2 {
		goto ai
	}
	t = c
	z = 17890832
	G = R
	aX = R
aj:
	cj = m.G1
	if cj == 2 {
		goto ak
	}
	aj = R
al:
	cq = m.G1
	if cq != 0 {
		goto am
	}
	A = base.B2i32(t == 0)
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	a0 = R
	T = G
	U = A
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
ar:
	cu = m.G1
	a2 = 0
	if base.B2i32(cu == a2)|base.B2i32(aj == a2) != 0 {
		goto as
	}
at:
	cw = m.G1
	if cw == 0 {
		goto au
	}
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
	V = T
	W = U
d:
	cz = m.G1
	if cz == 0 {
		goto ax
	}
	al = z
ay:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(aj == 1) != 0 {
		goto az
	}
aA:
	cD = m.G1
	if cD == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = 1
	cN = m.G1
	if cN == bb {
		k = c
		l = h
		n = i
		o = x
		p = E
		q = F
		r = bb
		goto a
	}
	f = ba
	goto z
ai:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	cg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = cf
	z = cg
	G = ci
	aX = ch
	goto aj
f:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = a9
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a7
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	ba = 0
	goto e
ak:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aj = cp
	goto al
am:
	A = aX
	goto an
ao:
	if A != 0 {
		V = G
		W = A
		goto d
	}
	if t&3 != 0 {
		V = G
		W = A
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if cs&31 != 12 {
		V = G
		W = A
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t+16)))
	aZ = aY & -2
	a0 = aZ
	T = aY
	U = aZ
	goto ap
aq:
	ak = a0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == ak {
		goto av
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if a1 != 0 {
		ak = a1
		goto aC
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2371(m, U, z)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		a6 = z
		a7 = T
		a8 = U
		a9 = 0
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	a3 = t + 20
	if T&1 != 0 {
		goto aD
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cy
aE:
	ba = a4
	goto e
aD:
	a4 = a3
	goto aE
ax:
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	al = cA
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2372(m, t, al)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cC = m.G1
	if cC == a5 {
		a6 = al
		a7 = V
		a8 = W
		a9 = a5
		goto f
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = base.B2i32(bc == 0)
	if bc == 0 {
		aq = f
		ar = cP
		as = F
		goto P
	}
	cQ = m.G0
	bd = 16
	am = cQ - bd
	m.G0 = am
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = be
	cR = *(*int32)(unsafe.Add(a, uint32(be+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(cR+8)))
	m.G0 = am + bd
	bg = f + 8
	an = *(*int32)(unsafe.Add(a, uint32(bg)))
	if an != 0 {
		goto aF
	}
	bh = bf
aG:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	e = an
	g = bf
	goto B
aF:
	bh = an
	goto aG
C:
	if e != 0 {
		goto G
	}
	if g == 0 {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
	if g&3 != 0 {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn2819(m, c, g)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = c
		l = h
		n = i
		o = f
		p = e
		q = g
		r = 2
		goto a
	}
	goto F
H:
	if e == g {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
	bi = f + 16
	ao = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = *(*int32)(unsafe.Add(a, _consts[7]))
	if ao != 0 {
		Z = bj
		aa = e
		K = ao
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Y = bj
	ap = ao
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16957885, d)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = c
		l = h
		n = i
		o = Y
		p = e
		q = ap
		r = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = c
		l = h
		n = i
		o = H
		p = I
		q = J
		r = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bk = 0
	c4 = m.G1
	if c4 == 2 {
		goto aH
	}
	bl = bk
aI:
	db = m.G1
	if db == 2 {
		goto aJ
	}
	bm = bk
aK:
	di = m.G1
	if di == 0 {
		goto aL
	}
	at = bl
aM:
	dk = m.G1
	bn = 0
	if base.B2i32(dk == bn)|base.B2i32(bm == bn) != 0 {
		goto aN
	}
aO:
	dm = m.G1
	if dm == 0 {
		goto aP
	}
aQ:
	dx = m.G1
	if dx == 1 {
		k = c
		l = h
		n = i
		o = aq
		p = ar
		q = as
		r = 5
		goto a
	}
	goto R
aH:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bl = da
	goto aI
aR:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bo
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bp
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = at
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + bp
	goto aQ
aJ:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bm = dh
	goto aK
aL:
	dj = *(*int32)(unsafe.Add(a, _consts[7]))
	at = dj
	goto aM
aN:
	bo = 0
	m.StepsLeft = b - 1
	Fn2345(m, at, 16778464, bo)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aR
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ab = 0
	dA = m.G0
	au = dA - 16
	if 174 < uint32(K) {
		goto aS
	}
	L = K
aT:
	if L == 0 {
		ay = ab
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(dB) <= uint32(L) {
		ay = ab
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	bq = av + 20
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(av+16))))
	if dC&1 == 0 {
		goto aU
	}
	aw = bq
aV:
	br = int32(uint32(L) >> 9)
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(dE) <= uint32(br) {
		ac = ab
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(dF+br<<2)))
	if ax == 0 {
		ac = ab
		goto h
	}
	bs = ax + 20
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ax+16))))
	if dG&1 != 0 {
		goto aW
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dH
aX:
	ac = bt + L&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = au + 12
	if ac == 0 {
		goto aY
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ay = dI
g:
	az = ay
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	ad = d + 16
	aA = az
	goto V
aS:
	L = int32(uint32(K) >> 4)
	goto aT
aU:
	dD = *(*int32)(unsafe.Add(a, uint32(bq)))
	aw = dD
	goto aV
aW:
	bt = bs
	goto aX
aY:
	az = 0
	goto aZ
W:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16958033, ad)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		k = ad
		l = h
		n = i
		o = Z
		p = aa
		q = aA
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dN = m.G0
	aB = dN - 16
	m.G0 = aB
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bu
	dO = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	m.StepsLeft = b - 1
	bv = Fn6958(m, dO)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto a0
	}
	aC = 0
a1:
	m.G0 = aB + 16
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(v+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	bw = d + 36
	ae = bw
	af = bw
	aD = aC
	goto aa
a0:
	dP = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+32)))
	aC = dQ
	goto a1
ab:
	aE = 0
	dS = m.G1
	if dS == 2 {
		goto a2
	}
	aF = 1679
	aG = ae
	aH = 1680
	aI = af
	bx = aE
	by = aE
a3:
	d3 = m.G1
	if d3 == 2 {
		goto a4
	}
	bz = aE
a5:
	ea = m.G1
	if ea == 0 {
		goto a6
	}
	aK = bx
	aL = by
a7:
	ec = m.G1
	bB = 0
	if base.B2i32(ec == bB)|base.B2i32(bz == bB) != 0 {
		goto a8
	}
a9:
	ef = m.G1
	if ef == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ep = m.G1
	if ep == 1 {
		k = u
		l = ae
		n = af
		o = v
		p = y
		q = aD
		r = 7
		goto a
	}
	goto ac
a2:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 24
	dW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	dY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aF = dX
	aG = dY
	aH = dZ
	aI = d0
	bx = d2
	by = d1
	goto a3
bb:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aK
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	goto i
a4:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bz = d9
	goto a5
a6:
	eb = m.G0
	aJ = eb - 16
	m.G0 = aJ
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bA
	aK = bA
	aL = aJ
	goto a7
a8:
	m.StepsLeft = b - 1
	ed = Fn2501(m, aK, aF, aG, aH, aI)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bb
	}
	goto a9
ba:
	m.G0 = aL + 16
	goto i
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bC != 0 {
		aM = bC
		goto ae
	}
	m.G0 = d - -64
	m.StepsLeft = b
	return u
af:
	es = m.G1
	if es == 2 {
		goto bc
	}
	ag = aM
	aN = 16815926
bd:
	ez = m.G1
	if ez == 2 {
		goto be
	}
	aO = 0
bf:
	eG = m.G1
	bE = 0
	if base.B2i32(eG == bE)|base.B2i32(aO == bE) != 0 {
		goto bg
	}
	aP = ag
bh:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aO == 1) != 0 {
		goto bi
	}
bj:
	eL = m.G1
	if eL == 0 {
		goto bk
	}
bl:
	eV = m.G1
	if eV == 1 {
		k = u
		l = ae
		n = af
		o = v
		p = y
		q = aM
		r = 8
		goto a
	}
	goto ag
bc:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 8
	ew = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(bD)))
	ey = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ag = ex
	aN = ey
	goto bd
j:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bH
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aN
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	goto bl
be:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	aO = eF
	goto bf
bg:
	m.StepsLeft = b - 1
	eH = Fn2444(m, ag, aN)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		bG = ag
		bH = 0
		goto j
	}
	aP = eH
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2474(m, aP)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eK = m.G1
	if eK == bF {
		bG = aP
		bH = bF
		goto j
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c1, c2, c3, c4, c5, q, c6, c7, c8, c9, da, r, s, bE, bF int32
	var bG, db, dc, dd, de, df, dg, dh, f, di, dj, aK, aL, bH, aM, bI int32
	var dk, V, dl, W, dm, dn, bJ, do, dp, dq, dr, bK, ds, bL, dt, bM int32
	var X, aN, g, du, bN, aO, dv, aP, dw, bO, aQ, bP, dx, Y, dy, aR int32
	var dz, dA, bQ, dB, Z, aS, aa, dC, bR, bS, dD, dE, dF, dG, dH, ab int32
	var dI, dJ, dK, dL, aT, ac, ad, bT, dM, dN, dO, dP, dQ, dR, dS, ae int32
	var dT, dU, i, dV, C, af, dW, bU, dX, bV, dY, dZ, bW, d0, aU, d1 int32
	var d2, D, d3, aV, d4, d5, bX, d6, d7, aW, d8, d9, ea, eb, aX, aY int32
	var aZ, ec, ed, ee, ef, eg, eh, ag, ei, ej, ek, el, em, bY, c, en int32
	var bZ, a0, a1, b0, b1, b2, eo, ah, ep, E, e, ai, eq, b3, er, a2 int32
	var b4, es, aj, b5, a3, et, F, eu, ev, ew, ex, ey, G, ez, eA, eB int32
	var eC, eD, H, t, b6, b7, a4, eE, eF, eG, eH, eI, eJ, eK, ak, eL int32
	var eM, b8, eN, eO, a5, h, eP, al, eQ, b9, eR, eS, am, eT, eU, an int32
	var eV, eW, ca, eX, a6, eY, eZ, e0, a7, a8, a9, e1, cb, e2, e3, e4 int32
	var ba, bb, bc, bd, be, e5, e6, e7, e8, e9, fa, I, fb, fc, fd, cc int32
	var fe, ao, ff, cd, ce, J, d, fg, cf, fh, ap, fi, fj, fk, fl, fm int32
	var bf, fn, fo, fp, K, cg, ch, fq, fr, fs, ft, fu, fv, fw, aq, fx int32
	var fy, ci, fz, u, bg, fA, fB, fC, fD, fE, fF, fG, cj, ck, fH, ar int32
	var cl, fI, as, fJ, cm, fK, fL, cn, fM, L, fN, co, fO, fP, fQ, fR int32
	var bh, bi, fS, fT, fU, fV, fW, fX, bj, fY, fZ, f0, f1, f2, cp, cq int32
	var cr, at, v, f3, bk, f4, au, f5, f6, f7, f8, f9, av, ga, gb, gc int32
	var gd, N, cs, ct, aw, ge, gf, gg, gh, gi, gj, gk, ax, gl, gm, cu int32
	var gn, gp, bl, w, x, gq, gr, gs, gt, cv, gu, ay, gv, cw, gw, gx int32
	var bm, gy, O, gz, cx, gA, gB, gC, P, gD, bn, bo, gE, gF, gG, gH int32
	var gI, gJ, az, gK, gL, gM, cy, gN, aA, gO, cz, cA, gP, cB, cC, cD int32
	var aB, y, gQ, bp, bq, br, bs, gR, gS, gT, bt, aC, z, aD, gU, cE int32
	var cF, cG, aE, A, gV, cH, bu, bv, bw, bx, gW, cI, gX, gY, gZ, g0 int32
	var g1, g2, g3, cJ, g4, g5, g6, g7, g8, g9, ha, Q, hb, hc, aF, hd int32
	var he, R, hf, cK, hg, cL, cM, hh, hi, by, hj, cN, hk, hl, aG, hm int32
	var bz, hn, ho, bA, hp, cO, hq, hr, cP, hs, ht, hu, aH, aI, hv, hw int32
	var hx, hy, hz, cQ, hA, hB, hC, hD, hE, hF, hG, j, S, aJ, T, hH int32
	var cR, cS, cT, cU, cV, bB, bC, hI, hJ, hK, k, l, n, o, p, hL int32
	var hM, hN, hO, hP, hQ, B, hR, hS, hT int32
	var hU, cW, cX, bD, cY, cZ, c0 int64
	_, _, _ = d9, e2, hn
	U = 0
	c1 = m.G1
	if c1 == 2 {
		goto x
	}
	r = l0
	s = l1
	bE = U
	bF = U
	bG = U
	cW = 0
y:
	db = m.G1
	if db == 2 {
		goto z
	}
	f = U
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	X = bE
	aN = bF
	g = bG
	bD = cW
C:
	du = m.G1
	if du == 0 {
		goto D
	}
	aS = X
	aa = aN
E:
	dC = m.G1
	bR = 0
	if base.B2i32(dC == bR)|base.B2i32(f == bR) != 0 {
		goto F
	}
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	bY = aS
	c = aa
I:
	en = m.G1
	if en == 0 {
		goto J
	}
	E = r
	e = s
	ai = bY
K:
	eq = m.G1
	if eq == 0 {
		goto L
	}
	a3 = ai
M:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(f == 1) != 0 {
		goto N
	}
O:
	ao = a3
e:
	ff = m.G1
	if ff == 0 {
		goto P
	}
	J = E
	d = ao
Q:
	fg = m.G1
	if J != 0 {
		goto R
	}
	cf = 1
S:
	if cf != 0 {
		goto T
	}
	cA = J
U:
	gP = m.G1
	if gP == 0 {
		goto V
	}
	bp = cA
	bq = e
	br = d
	bs = c
W:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	gT = m.G1
	if gT == 0 {
		goto Z
	}
	bt = bp
	aC = bq
	z = br
	aD = bs
o:
	gU = m.G1
	if gU == 0 {
		goto aa
	}
	cH = bt
ab:
	bu = cH
	bv = aC
	bw = z
	bx = aD
ac:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
ae:
	hG = m.G1
	if hG == 0 {
		goto af
	}
	j = bu
	S = bv
	aJ = bw
	T = bx
f:
	hH = m.G1
	if hH == 0 {
		goto ag
	}
	bB = S
	bC = aJ
ah:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
aj:
	hK = m.G1
	if hK == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 28
	c5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hU = *(*int64)(unsafe.Add(a, uint32(q)+20))
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = c6
	s = da
	bE = c7
	bF = c8
	bG = c9
	cW = hU
	goto y
a:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = p
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = bD
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 28
	m.StepsLeft = b
	return 0
z:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	f = dh
	goto A
B:
	dj = m.G0
	aK = dj - 16
	m.G0 = aK
	aL = 0
	bH = *(*int32)(unsafe.Add(a, _consts[16]))
	if bH == aL {
		goto al
	}
	V = bH
am:
	if V != 0 {
		goto an
	}
ao:
	W = V
p:
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if dm == 1 {
		goto ap
	}
aq:
	if W == 0 {
		goto ar
	}
	bK = W + 328
as:
	ds = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = ds
at:
	bM = bL
au:
	cX = base.I64_extend_i32_u(r) * base.I64_extend_i32_u(s)
	X = base.B2i32(int64(uint64(cX)>>32) == 0)
	aN = bM
	g = aK
	bD = cX
	goto C
av:
	dt = *(*int32)(unsafe.Add(a, uint32(V+328)))
	bM = dt
	goto au
al:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = aM
	if aM == 0 {
		W = aL
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	if bI == 0 {
		W = aL
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	V = dk
	goto am
an:
	dl = *(*int32)(unsafe.Add(a, _consts[20]))
	if dl == 0 {
		goto av
	}
	goto ao
ap:
	dn = *(*int32)(unsafe.Add(a, _consts[34]))
	bJ = dn + 616
	do = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if do != 0 {
		bK = bJ
		goto as
	}
	goto aq
ar:
	dp = *(*int32)(unsafe.Add(a, _consts[34]))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+32)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+328)))
	bL = dr
	goto at
D:
	if X != 0 {
		bY = X
		c = aN
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, _consts[27]))
	aO = 0
	dv = m.G0
	aP = dv - 16
	m.G0 = aP
	dw = *(*int32)(unsafe.Add(a, _consts[34]))
	if dw != 0 {
		goto aw
	}
	Z = aO
ax:
	m.G0 = aP + 16
	if Z != 0 {
		bp = r
		bq = s
		br = Z
		bs = bN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	aS = Z
	aa = bN
	goto E
aw:
	bO = *(*int32)(unsafe.Add(a, _consts[16]))
	if bO == 0 {
		goto ay
	}
	Y = bO
az:
	if Y != 0 {
		goto aA
	}
aB:
	aR = Y
q:
	m.StepsLeft = b - 1
	dz = Fn2800(m, aR)
	a = m.M
	b = m.StepsLeft
	bQ = dz
aC:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+16))))
	Z = int32(uint32(dB)>>6) & 1
	goto ax
aD:
	dA = *(*int32)(unsafe.Add(a, uint32(Y+328)))
	bQ = dA
	goto aC
ay:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	if aQ == 0 {
		aR = aO
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if bP == 0 {
		aR = aO
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	Y = dx
	goto az
aA:
	dy = *(*int32)(unsafe.Add(a, _consts[20]))
	if dy == 0 {
		goto aD
	}
	goto aB
F:
	bS = 0
	dD = m.G1
	if dD == 2 {
		goto aE
	}
	aT = aa
	ac = 16783268
	ad = g
	bT = bS
aF:
	dM = m.G1
	if dM == 2 {
		goto aG
	}
	ae = bS
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
	C = aT
	af = bT
aJ:
	dW = m.G1
	if C != 0 {
		goto aK
	}
	bU = 1
aL:
	if bU != 0 {
		goto aM
	}
	aU = C
aN:
	d1 = m.G1
	if d1 == 0 {
		goto aO
	}
	D = ad
aP:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ae == 1) != 0 {
		goto aQ
	}
	bX = aU
aR:
	d6 = m.G1
	if d6 == 0 {
		goto aS
	}
	aW = bX
aT:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(ae == 2) != 0 {
		goto aU
	}
aV:
	eb = m.G1
	if eb == 0 {
		goto aW
	}
aX:
	el = m.G1
	if el == 1 {
		k = r
		l = s
		n = aS
		o = aa
		p = 0
		goto a
	}
	goto G
aE:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aT = dI
	ac = dL
	ad = dJ
	bT = dK
	goto aF
g:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = aZ
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aX
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = af
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	goto aX
aG:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ae = dS
	goto aH
aI:
	dU = m.G0
	i = dU - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	m.StepsLeft = b - 1
	dV = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(dV == 0)
	af = i
	goto aJ
aK:
	bU = dW
	goto aL
aM:
	dX = m.G1
	bV = 0
	if base.B2i32(dX == bV)|base.B2i32(ae == bV) != 0 {
		goto aY
	}
	bW = C
aZ:
	d0 = m.G1
	if d0 == 0 {
		goto a0
	}
	aU = bW
	goto aN
aY:
	m.StepsLeft = b - 1
	dY = Fn6458(m, 1833, af)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		aX = C
		aY = ad
		aZ = 0
		goto g
	}
	bW = dY
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	d2 = *(*int32)(unsafe.Add(a, _consts[35]))
	D = d2
	goto aP
aQ:
	aV = 1
	m.StepsLeft = b - 1
	d4 = Fn8174(m, 16951607, 8, aV, D)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == aV {
		aX = aU
		aY = D
		aZ = aV
		goto g
	}
	bX = d4
	goto aR
aS:
	d7 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aW = d7
	goto aT
aU:
	m.StepsLeft = b - 1
	d9 = Fn8028(m, D, ac, aW)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aX = aW
		aY = D
		aZ = 2
		goto g
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if bZ == 0 {
		goto a1
	}
	b2 = bZ
a2:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b2+320))))
	ah = eo ^ 1
h:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	E = base.I32_wrap_i64(bD)
	e = ah
	ai = base.B2i32(ep&72 != 64)
	goto K
a1:
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a0
	a1 = 1
	if a0 == 0 {
		ah = a1
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	if b0 == 0 {
		ah = a1
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	if b1 == 0 {
		ah = a1
		goto h
	}
	b2 = b1
	goto a2
L:
	if ai != 0 {
		ao = ai
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[16]))
	er = base.B2i32(b3 == 0)
	if b3 == 0 {
		ao = er
		goto e
	}
	a2 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[36]))
	if b4 == a2 {
		aj = a2
		goto r
	}
	es = *(*int32)(unsafe.Add(a, uint32(b4+168)))
	if es != 0 {
		aj = a2
		goto r
	}
	aj = 1
r:
	b5 = base.B2i32(aj == 0)
	if aj == 0 {
		ao = b5
		goto e
	}
	a3 = b5
	goto M
N:
	F = 0
	eu = m.G1
	if eu == 2 {
		goto a3
	}
	H = 16910826
	t = F
	b6 = F
	b7 = F
	a4 = F
a4:
	eE = m.G1
	if eE == 2 {
		goto a5
	}
	ak = F
a6:
	eL = m.G1
	if eL == 0 {
		goto a7
	}
	a5 = b6
	h = b7
a8:
	eP = m.G1
	if eP == 0 {
		goto a9
	}
	al = a5
ba:
	eQ = m.G1
	b9 = 0
	if base.B2i32(eQ == b9)|base.B2i32(ak == b9) != 0 {
		goto bb
	}
	am = al
bc:
	eT = m.G1
	if eT == 0 {
		goto bd
	}
	an = a4
be:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ak == 1) != 0 {
		goto bf
	}
	a6 = t
bg:
	eY = m.G1
	if eY == 0 {
		goto bh
	}
	a7 = H
	a8 = a6
	a9 = am
bi:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(ak == 2) != 0 {
		goto bj
	}
s:
	e4 = m.G1
	if e4 == 0 {
		goto bk
	}
t:
	cc = 1
	fe = m.G1
	if fe == cc {
		k = E
		l = e
		n = a3
		o = c
		p = cc
		goto a
	}
	goto O
a3:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 20
	ey = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(G)))
	eA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = ez
	t = eD
	b6 = eA
	b7 = eB
	a4 = eC
	goto a4
i:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = be
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bd
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 20
	goto t
a5:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ak = eK
	goto a6
a7:
	eM = m.G0
	b8 = eM - 16
	m.G0 = b8
	m.StepsLeft = b - 1
	eN = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	a5 = base.B2i32(eO == 2)
	h = b8
	goto a8
a9:
	if a5 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	al = h + 8
	goto ba
bb:
	m.StepsLeft = b - 1
	eR = Fn7181(m, al)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		ba = H
		bb = t
		bc = al
		bd = a4
		be = 0
		goto i
	}
	am = eR
	goto bc
bd:
	eU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = eU
	goto be
bf:
	m.StepsLeft = b - 1
	eW = Fn2352(m, 0, am, an, H, t)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eX = m.G1
	if eX == ca {
		ba = H
		bb = t
		bc = am
		bd = an
		be = ca
		goto i
	}
	a6 = eW
	goto bg
bh:
	eZ = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a6
	e0 = *(*int32)(unsafe.Add(a, _consts[12]))
	a7 = eZ
	a8 = e0
	a9 = h + 12
	goto bi
bj:
	cb = 1
	m.StepsLeft = b - 1
	e2 = Fn7065(m, a7, a8, cb, a9)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == cb {
		ba = a7
		bb = a8
		bc = a9
		bd = an
		be = 2
		goto i
	}
	goto s
bk:
	m.G0 = h + 16
	goto t
P:
	cd = 1
	if uint32(E) <= uint32(cd) {
		goto bl
	}
	ce = E
bm:
	J = base.B2i32(e&1 == 0)
	d = ce
	goto Q
bl:
	ce = cd
	goto bm
R:
	cf = fg
	goto S
T:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 2) != 0 {
		goto bn
	}
bo:
	f2 = m.G1
	if f2 == 0 {
		goto bp
	}
	bk = J
bq:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 3) != 0 {
		goto br
	}
	aA = bk
bs:
	gO = m.G1
	if gO == 0 {
		goto bt
	}
	cA = aA
	goto U
bn:
	ap = 0
	fi = m.G1
	if fi == 2 {
		goto bu
	}
	K = c
	cg = ap
	ch = ap
bv:
	fq = m.G1
	if fq == 2 {
		goto bw
	}
	aq = ap
bx:
	fx = m.G1
	if fx == 0 {
		goto by
	}
	u = cg
	bg = ch
bz:
	fA = m.G1
	if fA == 0 {
		goto bA
	}
	ar = bg
	cl = ap
bB:
	fI = m.G1
	if fI == 0 {
		goto bC
	}
	as = K
bD:
	fJ = m.G1
	cm = 0
	if base.B2i32(fJ == cm)|base.B2i32(aq == cm) != 0 {
		goto bE
	}
	cn = as
bF:
	fM = m.G1
	if fM == 0 {
		goto b
	}
	L = cn
bG:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aq == 1) != 0 {
		goto bH
	}
bI:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(aq == 2) != 0 {
		goto bJ
	}
b:
	fR = m.G1
	if fR == 0 {
		goto bK
	}
u:
	f1 = m.G1
	if f1 == 1 {
		k = J
		l = e
		n = d
		o = c
		p = 2
		goto a
	}
	goto bo
bu:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(bf)))
	fo = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	K = fn
	cg = fp
	ch = fo
	goto bv
j:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = bi
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = u
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	goto u
bw:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	aq = fw
	goto bx
by:
	fy = m.G0
	ci = fy - 16
	m.G0 = ci
	fz = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	u = ci
	bg = base.B2i32(fz != 1)
	goto bz
bA:
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fB = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	if fB == 0 {
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, _consts[38]))
	fD = *(*int32)(unsafe.Add(a, _consts[34]))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+608)))
	if fE != 0 {
		goto b
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if fF&8 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fG = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	if fG == 0 {
		goto b
	}
	cj = 9
	if fC&cj == cj {
		goto bL
	}
	ck = 45568
bM:
	m.StepsLeft = b - 1
	fH = Fn6459(m)
	a = m.M
	b = m.StepsLeft
	ar = ck
	cl = fH
	goto bB
bL:
	ck = 111104
	goto bM
bC:
	if cl != 0 {
		L = K
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	as = u + 8
	goto bD
bE:
	m.StepsLeft = b - 1
	fK = Fn6458(m, 1871, as)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		bh = as
		bi = 0
		goto j
	}
	cn = fK
	goto bF
bH:
	m.StepsLeft = b - 1
	Fn2849(m, L)
	a = m.M
	b = m.StepsLeft
	co = 1
	fO = m.G1
	if fO == co {
		bh = L
		bi = co
		goto j
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2910(m, L, ar)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bh = L
		bi = 2
		goto j
	}
	goto b
bK:
	m.G0 = u + 16
	goto u
bp:
	cp = 1
	cY = base.I64_extend_i32_u(cp) * base.I64_extend_i32_u(d)
	cq = base.I32_wrap_i64(cY)
	if uint32(cp|d) < 65536 {
		at = cq
		goto bN
	}
	if base.I32_wrap_i64(int64(uint64(cY)>>32)) != 0 {
		goto bO
	}
	cr = cq
bP:
	at = cr
bN:
	m.StepsLeft = b - 1
	v = Fn8209(m, at)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto k
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(v-4))))
	if f3&3 == 0 {
		goto k
	}
	if at == 0 {
		goto k
	}
	base.MemoryFill(m, v, int32(0), at)
k:
	if v != 0 {
		j = v
		S = e
		aJ = d
		T = c
		goto f
	}
	bk = v
	goto bq
bO:
	cr = -1
	goto bP
br:
	au = 0
	f5 = m.G1
	if f5 == 2 {
		goto bQ
	}
	N = c
	cs = au
	ct = au
	aw = 107008
bR:
	ge = m.G1
	if ge == 2 {
		goto bS
	}
	ax = au
bT:
	gl = m.G1
	if gl == 0 {
		goto bU
	}
	bl = au
	w = cs
	x = ct
bV:
	gq = m.G1
	if gq == 0 {
		goto bW
	}
	cv = bl
bX:
	gu = m.G1
	if gu == 0 {
		goto bY
	}
	ay = N
bZ:
	gv = m.G1
	cw = 0
	if base.B2i32(gv == cw)|base.B2i32(ax == cw) != 0 {
		goto b0
	}
	bm = ay
b1:
	gy = m.G1
	if gy == 0 {
		goto b2
	}
	O = bm
b3:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(ax == 1) != 0 {
		goto b4
	}
b5:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(ax == 2) != 0 {
		goto b6
	}
b7:
	P = w
c:
	gD = m.G1
	if gD == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gN = m.G1
	if gN == 1 {
		k = bk
		l = e
		n = d
		o = c
		p = 3
		goto a
	}
	aA = cy
	goto bs
bQ:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 16
	f9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(av)))
	gb = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = ga
	cs = gd
	ct = gc
	aw = gb
	goto bR
l:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = bo
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bn
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = w
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 16
	cy = 0
	goto v
bS:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ax = gk
	goto bT
bU:
	gm = m.G0
	cu = gm - 16
	m.G0 = cu
	gn = *(*int32)(unsafe.Add(a, _consts[34]))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+608)))
	bl = gp
	w = 1
	x = cu
	goto bV
bW:
	if bl != 0 {
		P = w
		goto c
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if gr&8 != 0 {
		P = w
		goto c
	}
	m.StepsLeft = b - 1
	gs = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		P = w
		goto c
	}
	m.StepsLeft = b - 1
	gt = Fn6459(m)
	a = m.M
	b = m.StepsLeft
	cv = gt
	goto bX
bY:
	if cv != 0 {
		O = N
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = N
	ay = x + 8
	goto bZ
b0:
	m.StepsLeft = b - 1
	gw = Fn6458(m, 1871, ay)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		bn = ay
		bo = 0
		goto l
	}
	bm = gw
	goto b1
b2:
	P = base.B2i32(bm != 0)
	goto c
b4:
	m.StepsLeft = b - 1
	Fn2849(m, O)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gA = m.G1
	if gA == cx {
		bn = O
		bo = cx
		goto l
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn2910(m, O, aw)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		bn = O
		bo = 2
		goto l
	}
	goto b7
b8:
	m.G0 = x + 16
	cy = P
	goto v
bt:
	cz = base.B2i32(aA == 0)
	if aA == 0 {
		bu = cz
		bv = e
		bw = d
		bx = c
		goto ac
	}
	bt = cz
	aC = e
	z = d
	aD = c
	goto o
V:
	cB = 1
	cZ = base.I64_extend_i32_u(cB) * base.I64_extend_i32_u(d)
	cC = base.I32_wrap_i64(cZ)
	if uint32(cB|d) < 65536 {
		aB = cC
		goto b9
	}
	if base.I32_wrap_i64(int64(uint64(cZ)>>32)) != 0 {
		goto ca
	}
	cD = cC
cb:
	aB = cD
b9:
	m.StepsLeft = b - 1
	y = Fn8209(m, aB)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto m
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(y-4))))
	if gQ&3 == 0 {
		goto m
	}
	if aB == 0 {
		goto m
	}
	base.MemoryFill(m, y, int32(0), aB)
m:
	if y == 0 {
		bt = y
		aC = e
		z = d
		aD = c
		goto o
	}
	j = y
	S = e
	aJ = d
	T = c
	goto f
ca:
	cD = -1
	goto cb
X:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		k = bp
		l = bq
		n = br
		o = bs
		p = 4
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cE = 1
	c0 = base.I64_extend_i32_u(cE) * base.I64_extend_i32_u(z)
	cF = base.I32_wrap_i64(c0)
	if uint32(cE|z) < 65536 {
		aE = cF
		goto cc
	}
	if base.I32_wrap_i64(int64(uint64(c0)>>32)) != 0 {
		goto cd
	}
	cG = cF
ce:
	aE = cG
cc:
	m.StepsLeft = b - 1
	A = Fn8209(m, aE)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto n
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(A-4))))
	if gV&3 == 0 {
		goto n
	}
	if aE == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), aE)
n:
	if A != 0 {
		j = A
		S = aC
		aJ = z
		T = aD
		goto f
	}
	cH = A
	goto ab
cd:
	cG = -1
	goto ce
ad:
	cI = 0
	gX = m.G1
	if gX == 2 {
		goto cf
	}
	cJ = cI
cg:
	g4 = m.G1
	if g4 == 2 {
		goto ch
	}
	Q = cI
ci:
	hb = m.G1
	if hb == 0 {
		goto cj
	}
	aF = cJ
ck:
	hd = m.G1
	if hd == 0 {
		goto cl
	}
	R = aF
cm:
	hf = m.G1
	if R != 0 {
		goto cn
	}
	cK = 1
co:
	if cK != 0 {
		goto cp
	}
	cN = R
cq:
	hk = m.G1
	if hk == 0 {
		goto cr
	}
	aG = cN
cs:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(Q == 1) != 0 {
		goto ct
	}
cu:
	bA = aG
cv:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(Q == 2) != 0 {
		goto cw
	}
cx:
	hr = m.G1
	if hr == 0 {
		goto cy
	}
	cP = bA
cz:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(Q == 3) != 0 {
		goto cA
	}
cB:
	hu = m.G1
	if hu == 0 {
		goto cC
	}
cD:
	hF = m.G1
	if hF == 1 {
		k = bu
		l = bv
		n = bw
		o = bx
		p = 5
		goto a
	}
	goto ae
cf:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cJ = g3
	goto cg
d:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = aI
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + cQ
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = aH
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + cQ
	goto cD
ch:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	Q = ha
	goto ci
cj:
	m.StepsLeft = b - 1
	hc = Fn6459(m)
	a = m.M
	b = m.StepsLeft
	aF = hc
	goto ck
cl:
	if aF != 0 {
		cP = aF
		goto cz
	}
	m.StepsLeft = b - 1
	he = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	R = base.B2i32(he == 0)
	goto cm
cn:
	cK = hf
	goto co
cp:
	hg = m.G1
	cL = 0
	if base.B2i32(hg == cL)|base.B2i32(Q == cL) != 0 {
		goto cE
	}
	by = R
cF:
	hj = m.G1
	if hj == 0 {
		bA = by
		goto cv
	}
	cN = by
	goto cq
cE:
	cM = 0
	m.StepsLeft = b - 1
	hh = Fn6458(m, 1851, cM)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		aH = R
		aI = cM
		goto d
	}
	by = hh
	goto cF
cr:
	hl = *(*int32)(unsafe.Add(a, _consts[35]))
	aG = hl
	goto cs
ct:
	bz = 1
	m.StepsLeft = b - 1
	hn = Fn8174(m, 16961225, 34, bz, aG)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == bz {
		aH = aG
		aI = bz
		goto d
	}
	goto cu
cw:
	cO = 1
	m.StepsLeft = b - 1
	Fn8101(m, cO)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == cO {
		aH = bA
		aI = 2
		goto d
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		aH = cP
		aI = 3
		goto d
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if j == 0 {
		goto w
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j-4)))
	cS = cR & 3
	if cS == 1 {
		goto w
	}
	cT = -8
	if cS != 0 {
		goto cG
	}
	cU = cT
cH:
	cV = cR&cT + cU
cI:
	bB = S & 1
	bC = cV
	goto ah
w:
	cV = 0
	goto cI
cG:
	cU = -4
	goto cH
ai:
	m.StepsLeft = b - 1
	Fn2961(m, T, bC, bB)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = j
		l = bB
		n = bC
		o = T
		p = 6
		goto a
	}
	goto aj
ak:
	m.G0 = g + 16
	m.StepsLeft = b
	return j
}
func Fn2836(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bE, bF, bG, bH, bI, c, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, K, n, aw, ax, L, ay, N, O, P, Q, R, bU, bV, bW int32
	var bX, bY, bZ, b0, S, b1, b2, T, az, aA, U, V, v, b3, aB, aC int32
	var f, W, aD, X, aE, Y, Z, aa, b4, aF, b5, b6, w, h, k, b7 int32
	var aG, aH, x, i, o, aI, aJ, aK, b8, b9, ca, cb, y, p, q, cc int32
	var aL, cd, ce, cf, aM, z, aN, aO, aP, aQ, aR, aS, ab, ac, ad, ae int32
	var af, cg, ch, aT, ci, aU, cj, ck, ag, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, cl, ah, cm, a6, a7, a8, a9, A, B, ai, C, D int32
	var E, cn, co, ba, bb, F, g, r, cp, bc, bd, cq, G, l, cr, be int32
	var bf, H, j, s, bg, bh, bi, cs, ct, cu, cv, I, t, u, cw, bj int32
	var cx, cy, cz, bk, J, bl, bm, bn, bo, bp, bq, aj, ak, al, am, an int32
	var cA, cB, br, cC, bs, cD, cE, bt, ao, ap, aq, ar, as, at, au, cF int32
	var av, cG, cH, cI, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, cJ, cK int32
	var cL, cM, cN, cO, d, cP, cQ, cR int32
	_, _, _, _ = ci, cj, cC, cD
	e = 0
	bE = m.G1
	if bE == 2 {
		goto d
	}
	K = l0
	n = l1
	aw = e
	ax = e
	L = e
	ay = e
	N = e
	O = e
	P = e
	Q = e
	R = e
e:
	bU = m.G1
	if bU == 2 {
		goto f
	}
	S = e
g:
	b1 = m.G1
	if b1 == 0 {
		goto h
	}
	U = aw
	V = ax
	v = ay
i:
	b3 = m.G1
	if v != 0 {
		goto j
	}
	aB = 1
k:
	if aB != 0 {
		goto l
	}
	aX = U
	aY = V
	aZ = L
	a0 = v
	a1 = N
	a2 = O
	a3 = P
	a4 = Q
	a5 = R
m:
	cl = m.G1
	if cl != 0 {
		goto n
	}
	ah = base.B2i32(n == 0)
o:
	cm = m.G1
	if cm == 0 {
		goto p
	}
	a6 = a0
q:
	a7 = aX
	a8 = ah
	a9 = aZ
	A = a6
	B = a1
	ai = a2
	C = a3
	D = a4
	E = a5
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = m.G1
	if cn == 0 {
		goto s
	}
	F = a7
	g = a8
	r = a9
t:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	G = F
	l = ai
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	be = G
	bf = r
	H = C
x:
	j = be
	s = bf
	bg = B
	bh = D
	bi = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = m.G1
	if cs == 0 {
		goto z
	}
	I = bg
	t = bh
	u = bi
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(S == 1) != 0 {
		goto B
	}
C:
	cy = m.G1
	if cy == 0 {
		goto D
	}
	bn = j
	bo = s
	bp = I
E:
	bq = bn
	aj = bo
	ak = bp
	al = H
	am = t
	an = u
F:
	cA = m.G1
	if cA == 0 {
		goto G
	}
	bt = bq
H:
	ao = bt
	ap = aj
	aq = ak
	ar = l
	as = al
	at = am
	au = an
a:
	cF = m.G1
	if cF == 0 {
		goto I
	}
b:
	cH = m.G1
	if cH == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
d:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 44
	bI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = bJ
	n = bT
	aw = bK
	ax = bL
	L = bM
	ay = bN
	N = bO
	O = bP
	P = bQ
	Q = bR
	R = bS
	goto e
c:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = bD
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bC
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 44
	m.StepsLeft = b
	return
f:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	S = b0
	goto g
h:
	b2 = *(*int32)(unsafe.Add(a, _consts[39]))
	T = b2 + 120
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = aA
	U = T
	V = az
	v = base.B2i32(az == aA)
	goto i
j:
	aB = b3
	goto k
l:
	aC = U
	f = V
	W = L
	aD = v
	X = N
	aE = O
	Y = P
	Z = Q
	aa = R
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if b4 == 0 {
		goto M
	}
	w = aC
	h = aD
	k = aE
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
	aG = w
	aH = W
	x = Y
P:
	i = aG
	o = aH
	aI = X
	aJ = Z
	aK = aa
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	y = aI
	p = aJ
	q = aK
S:
	cc = m.G1
	aL = 0
	if base.B2i32(cc == aL)|base.B2i32(S == aL) != 0 {
		goto T
	}
U:
	ce = m.G1
	if ce == 0 {
		goto V
	}
	aP = i
	aQ = o
	aR = y
W:
	aS = aP
	ab = aQ
	ac = aR
	ad = x
	ae = p
	af = q
X:
	cg = m.G1
	if cg == 0 {
		goto Y
	}
	aV = aS
	aW = f
Z:
	aX = aV
	aY = aW
	aZ = ab
	a0 = h
	a1 = ac
	a2 = k
	a3 = ad
	a4 = ae
	a5 = af
	goto m
M:
	aF = f + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	w = base.B2i32(b5 == 0)
	h = b6
	k = aF
	goto N
O:
	if w != 0 {
		aS = w
		ab = W
		ac = X
		ad = Y
		ae = Z
		af = aa
		goto X
	}
	aG = f + 16
	aH = 0
	x = f + 8
	goto P
R:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i-4)))
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	y = cb
	p = b9
	q = ca
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		bu = i
		bv = f
		bw = o
		bx = h
		by = y
		bz = k
		bA = x
		bB = p
		bC = q
		bD = 0
		goto c
	}
	goto U
V:
	if int32(uint32(y)>>(uint(o)%32))&1 != 0 {
		goto aa
	}
ab:
	aM = i + 8
	z = o + 1
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = base.B2i32(uint32(z) < uint32(aN))
	if uint32(z) < uint32(aN) {
		i = aM
		o = z
		aI = aO
		aJ = p
		aK = q
		goto Q
	}
	aP = aM
	aQ = z
	aR = aO
	goto W
aa:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn2967(m, cf)
	a = m.M
	b = m.StepsLeft
	goto ab
Y:
	ch = *(*int32)(unsafe.Add(a, _consts[40]))
	aT = base.B2i32(uint32(ch) < 64)
	if aT == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	ci = 18648492
	aU = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	*(*int32)(unsafe.Add(a, _consts[41])) = f
	cj = 18648496
	ck = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = ck + 1
	ag = aU
ad:
	if h != 0 {
		aC = ag
		f = h
		W = ab
		aD = h
		X = ac
		aE = k
		Y = ad
		Z = ae
		aa = af
		goto L
	}
	aV = ag
	aW = h
	goto Z
ac:
	m.StepsLeft = b - 1
	Fn8210(m, f)
	a = m.M
	b = m.StepsLeft
	ag = aT
	goto ad
n:
	ah = aY
	goto o
p:
	if ah != 0 {
		goto b
	}
	a6 = 0
	goto q
s:
	co = *(*int32)(unsafe.Add(a, uint32(A<<2+K)))
	ba = co + 1336
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	F = ba
	g = bb
	r = base.B2i32(bb == 0)
	goto t
u:
	if r != 0 {
		ao = F
		ap = r
		aq = B
		ar = ai
		as = C
		at = D
		au = E
		goto a
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	bd = g + 4
	cq = *(*int32)(unsafe.Add(a, uint32(bd)))
	G = base.B2i32(cq == bc)
	l = bd
	goto v
w:
	if G != 0 {
		bq = G
		aj = r
		ak = B
		al = C
		am = D
		an = E
		goto F
	}
	be = g + 16
	bf = 0
	H = g + 8
	goto x
z:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	cu = *(*int32)(unsafe.Add(a, uint32(j-4)))
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	I = cv
	t = ct
	u = cu
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cx = m.G1
	if cx == bj {
		bu = j
		bv = g
		bw = s
		bx = A
		by = I
		bz = l
		bA = H
		bB = t
		bC = u
		bD = bj
		goto c
	}
	goto C
D:
	if int32(uint32(I)>>(uint(s)%32))&1 != 0 {
		goto ae
	}
af:
	bk = j + 8
	J = s + 1
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = base.B2i32(uint32(J) < uint32(bl))
	if uint32(J) < uint32(bl) {
		j = bk
		s = J
		bg = bm
		bh = t
		bi = u
		goto y
	}
	bn = bk
	bo = J
	bp = bm
	goto E
ae:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn2967(m, cz)
	a = m.M
	b = m.StepsLeft
	goto af
G:
	cB = *(*int32)(unsafe.Add(a, _consts[40]))
	br = base.B2i32(uint32(cB) < 64)
	if br != 0 {
		*(*int64)(unsafe.Add(a, uint32(l))) = 0
		cC = 18648492
		bs = *(*int32)(unsafe.Add(a, _consts[41]))
		*(*int32)(unsafe.Add(a, uint32(g))) = bs
		*(*int32)(unsafe.Add(a, _consts[41])) = g
		cD = 18648496
		cE = *(*int32)(unsafe.Add(a, _consts[40]))
		*(*int32)(unsafe.Add(a, _consts[40])) = cE + 1
		bt = bs
		goto H
	}
	m.StepsLeft = b - 1
	Fn8210(m, g)
	a = m.M
	b = m.StepsLeft
	ao = br
	ap = aj
	aq = ak
	ar = l
	as = al
	at = am
	au = an
	goto a
I:
	av = A + 1
	cG = base.B2i32(av != n)
	if av != n {
		a7 = ao
		a8 = cG
		a9 = ap
		A = av
		B = aq
		ai = ar
		C = as
		D = at
		E = au
		goto r
	}
	goto b
J:
	cI = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(cI+116))) = 0
	goto K
}
func Fn2942(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bO, bP, bQ, bR, bS, g, bT, bU, bV, bW, bX, bY, k, L, q int32
	var aR, af, ag, bZ, b0, b1, b2, b3, b4, b5, l, b6, b7, aS, c, b8 int32
	var aT, r, b9, ca, cb, cc, cd, ce, cf, j, cg, ch, ci, cj, ck, cl int32
	var cm, cn, aU, co, cp, aV, ah, cq, ai, aW, aj, ak, cr, aX, cs, aY int32
	var s, ct, cu, cv, cw, cx, aZ, cy, cz, cA, cB, cC, al, cD, e, cE int32
	var am, cF, cG, cH, n, cI, cJ, cK, cL, a0, a1, a2, a3, cM, an, a4 int32
	var cN, cO, N, ao, cP, a5, cQ, cR, cS, cT, cU, O, cV, cW, cX, cY int32
	var ap, aq, t, a6, cZ, c0, c1, c2, c3, c4, c5, a7, c6, c7, ar, as int32
	var c8, a8, c9, da, a9, db, dc, dd, de, df, dg, dh, P, di, dj, dk int32
	var ba, bb, dl, bc, dm, u, v, dn, at, do, bd, Q, dp, dq, be, bf int32
	var bg, bh, dr, au, bi, ds, dt, R, S, av, du, bj, dv, dw, dx, dy int32
	var dz, T, dA, dB, dC, dD, aw, ax, w, bk, dE, dF, dG, dH, dI, dJ int32
	var dK, bl, dL, dM, ay, az, dN, bm, dO, dP, bn, dQ, dR, dS, dT, dU int32
	var dV, dW, U, dX, dY, dZ, bo, d0, bp, d1, x, y, bq, d2, br, d3 int32
	var d4, bs, bt, bu, bv, d5, aA, bw, d6, d7, V, W, aB, d8, bx, d9 int32
	var ea, eb, ec, ed, X, ee, ef, eg, eh, aC, aD, z, by, ei, ej, ek int32
	var el, em, en, eo, bz, ep, eq, aE, aF, er, bA, es, et, bB, eu, ev int32
	var ew, ex, ey, ez, eA, Y, eB, eC, eD, bC, eE, bD, eF, A, o, Z int32
	var eG, eH, bE, bF, bG, bH, eI, aG, eJ, aH, eK, eL, aI, aJ, eM, bI int32
	var eN, eO, eP, eQ, eR, aa, eS, eT, eU, eV, aK, aL, ab, bJ, eW, eX int32
	var eY, eZ, e0, e1, e2, bK, e3, e4, aM, aN, e5, bL, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ac, ff, fg, fh, fi, fj, fk, B, C, D, E int32
	var F, G, fl, fm, fn, fo, fp, fq, h, fr, fs, ft int32
	var fu, fv, fw, f, p, aO, fx, d, bM, aP, i, bN, aQ, ad, ae, fy float64
	var H, I, J float64
	_ = e6
	K = 0
	bO = m.G1
	if bO == 2 {
		goto o
	}
	k = l0
	L = l1
	f = l2
	p = l3
	q = l4
	aR = K
	af = K
	ag = K
	aO = float64(0)
p:
	bZ = m.G1
	if bZ == 2 {
		goto q
	}
	l = K
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	c = aR
t:
	b8 = m.G1
	aT = 0
	if base.B2i32(b8 == aT)|base.B2i32(l == aT) != 0 {
		goto u
	}
	e = af
v:
	cE = m.G1
	if cE != 0 {
		goto w
	}
	am = base.B2i32(e == 0)
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	n = am
	d = aO
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	N = k
	ao = L
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	bc = N
D:
	dm = m.G1
	if dm == 0 {
		goto a
	}
	u = bc
	v = ao
E:
	dn = m.G1
	if dn != 0 {
		goto F
	}
	at = base.B2i32(q == 0)
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	Q = at
I:
	dp = m.G1
	if dp == 0 {
		goto J
	}
	R = u
	S = v
	aP = p
	av = Q
K:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
	bp = R
M:
	d1 = m.G1
	if d1 == 0 {
		goto a
	}
	x = bp
	y = S
	i = aP
	bq = av
N:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	V = x
	W = y
	aQ = f
	aB = bq
P:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	bD = V
R:
	eF = m.G1
	if eF == 0 {
		goto a
	}
	A = bD
	o = W
	ad = aQ
	ae = i
	Z = aB
d:
	eG = m.G1
	if eG == 0 {
		goto S
	}
	aH = Z
T:
	eK = m.G1
	if eK == 0 {
		goto U
	}
	aI = A
	aJ = aH
V:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(l == 4) != 0 {
		goto W
	}
f:
	fj = m.G1
	if fj == 0 {
		goto X
	}
a:
	fk = m.G1
	if fk == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 48
	bS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	fu = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fv = *(*float64)(unsafe.Add(a, uint32(g)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fw = *(*float64)(unsafe.Add(a, uint32(g)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = bT
	L = bY
	f = fu
	p = fv
	q = bU
	aR = bV
	af = bW
	ag = bX
	aO = fw
	goto p
b:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = G
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = F
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 48
	m.StepsLeft = b
	return
q:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	l = b5
	goto r
s:
	b7 = m.G0
	aS = b7 - 128
	m.G0 = aS
	c = aS
	goto t
u:
	r = 0
	b9 = m.G1
	if b9 == 2 {
		goto aa
	}
	j = k
ab:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ac
	}
	aU = r
ad:
	if base.B2i32(cg == 0)|base.B2i32(aU == 0) != 0 {
		goto ae
	}
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cD = m.G1
	if cD == 1 {
		B = k
		C = L
		H = f
		I = p
		D = q
		E = af
		F = ag
		J = aO
		G = 0
		goto b
	}
	e = al
	goto v
aa:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	j = cf
	goto ab
ah:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aZ
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = j
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aZ
	al = 0
	goto e
ac:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aU = cn
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn8079(m)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ah
	}
	goto af
ag:
	m.StepsLeft = b - 1
	aV = Fn8196(m, j, 61)
	a = m.M
	b = m.StepsLeft
	if j == aV {
		goto ai
	}
	ah = aV - j
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ah+j))))
	if cq != 0 {
		s = r
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[42]))
	if ai == 0 {
		s = r
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aW == 0 {
		s = r
		goto c
	}
	aj = aW
	ak = ai + 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cr = Fn8204(m, j, aj, ah)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		goto ak
	}
al:
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aY != 0 {
		aj = aY
		ak = ak + 4
		goto aj
	}
	s = r
c:
	al = s
	goto e
ai:
	al = 0
	goto e
am:
	s = aX + 1
	goto c
ak:
	aX = aj + ah
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cs == 61 {
		goto am
	}
	goto al
w:
	am = ag
	goto x
y:
	if am != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cG == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fx = Fn6766(m, e, c+124)
	a = m.M
	b = m.StepsLeft
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = base.B2i32(cH == 0)
	d = fx
	goto z
A:
	if n == 0 {
		goto an
	}
ao:
	cL = m.G0
	a0 = *(*int32)(unsafe.Add(a, _consts[16]))
	if a0 != 0 {
		an = a0
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cL-16)+12)) = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if a3 == a2 {
		an = a2
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	an = cM
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(an+312)))
	cN = base.B2i32(a4&-3 == 0)
	if a4&-3 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	cO = *(*int32)(unsafe.Add(a, _consts[35]))
	N = cO
	ao = cN
	goto B
an:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if cK == 0 {
		u = k
		v = L
		goto E
	}
	goto ao
C:
	a5 = 0
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	ap = N
	aq = 16963434
	t = c
	a6 = a5
aq:
	cZ = m.G1
	if cZ == 2 {
		goto ar
	}
	a7 = a5
as:
	c6 = m.G1
	if c6 == 0 {
		goto at
	}
	as = a6
au:
	c8 = m.G1
	a8 = 0
	if base.B2i32(c8 == a8)|base.B2i32(a7 == a8) != 0 {
		goto av
	}
	a9 = t
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = 1
	dl = m.G1
	if dl == bb {
		B = N
		C = ao
		H = f
		I = p
		D = q
		E = e
		F = n
		J = d
		G = bb
		goto b
	}
	bc = ba
	goto D
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ap = cV
	aq = cW
	t = cX
	a6 = cY
	goto aq
ay:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = as
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	ba = 0
	goto h
ar:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a7 = c5
	goto as
at:
	c7 = m.G0
	ar = c7 - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = t
	as = ar
	goto au
av:
	m.StepsLeft = b - 1
	c9 = Fn8028(m, ap, aq, t)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto ay
	}
	a9 = c9
	goto aw
ax:
	m.G0 = as + 16
	ba = a9
	goto h
F:
	at = q
	goto G
H:
	if at == 0 {
		goto az
	}
aA:
	Q = base.B2i32(base.F64_ge(f, d) == 0)
	goto I
az:
	bd = base.F64_eq(d, float64(0))
	if bd != 0 {
		A = u
		o = v
		ad = f
		ae = p
		Z = bd
		goto d
	}
	goto aA
J:
	if Q != 0 {
		x = u
		y = v
		i = p
		bq = Q
		goto N
	}
	dq = m.G0
	be = *(*int32)(unsafe.Add(a, _consts[16]))
	if be != 0 {
		au = be
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dq-16)+12)) = bf
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	if bh == bg {
		au = bg
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	au = dr
i:
	bi = *(*int32)(unsafe.Add(a, uint32(au+312)))
	ds = base.B2i32(bi&-3 == 0)
	if bi&-3 == 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(c+104))) = f
	*(*float64)(unsafe.Add(a, uint32(c+96))) = bM
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = u
	dt = *(*int32)(unsafe.Add(a, _consts[35]))
	R = dt
	S = c + 80
	aP = bM
	av = ds
	goto K
L:
	bj = 0
	dv = m.G1
	if dv == 2 {
		goto aB
	}
	aw = R
	ax = 16972054
	w = S
	bk = bj
aC:
	dE = m.G1
	if dE == 2 {
		goto aD
	}
	bl = bj
aE:
	dL = m.G1
	if dL == 0 {
		goto aF
	}
	az = bk
aG:
	dN = m.G1
	bm = 0
	if base.B2i32(dN == bm)|base.B2i32(bl == bm) != 0 {
		goto aH
	}
	bn = w
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d0 = m.G1
	if d0 == 1 {
		B = R
		C = S
		H = f
		I = aP
		D = av
		E = e
		F = n
		J = d
		G = 2
		goto b
	}
	bp = bo
	goto M
aB:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(T)))
	dB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aw = dA
	ax = dB
	w = dC
	bk = dD
	goto aC
aK:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = az
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bo = 0
	goto j
aD:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bl = dK
	goto aE
aF:
	dM = m.G0
	ay = dM - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = w
	az = ay
	goto aG
aH:
	m.StepsLeft = b - 1
	dO = Fn8028(m, aw, ax, w)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aK
	}
	bn = dO
	goto aI
aJ:
	m.G0 = az + 16
	bo = bn
	goto j
O:
	br = base.F64_eq(i, float64(0))
	if br != 0 {
		A = x
		o = y
		ad = f
		ae = i
		Z = br
		goto d
	}
	d3 = base.B2i32(base.F64_lt(i, d) == 0)
	if base.F64_lt(i, d) == 0 {
		A = x
		o = y
		ad = f
		ae = i
		Z = d3
		goto d
	}
	d4 = m.G0
	bs = *(*int32)(unsafe.Add(a, _consts[16]))
	if bs != 0 {
		aA = bs
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d4-16)+12)) = bt
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	if bv == bu {
		aA = bu
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	aA = d5
k:
	bw = *(*int32)(unsafe.Add(a, uint32(aA+312)))
	d6 = base.B2i32(bw&-3 == 0)
	if bw&-3 == 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(c+72))) = i
	*(*float64)(unsafe.Add(a, uint32(c - -64))) = bN
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	d7 = *(*int32)(unsafe.Add(a, _consts[35]))
	V = d7
	W = c + 48
	aQ = bN
	aB = d6
	goto P
Q:
	bx = 0
	d9 = m.G1
	if d9 == 2 {
		goto aL
	}
	aC = V
	aD = 16971982
	z = W
	by = bx
aM:
	ei = m.G1
	if ei == 2 {
		goto aN
	}
	bz = bx
aO:
	ep = m.G1
	if ep == 0 {
		goto aP
	}
	aF = by
aQ:
	er = m.G1
	bA = 0
	if base.B2i32(er == bA)|base.B2i32(bz == bA) != 0 {
		goto aR
	}
	bB = z
aS:
	eu = m.G1
	if eu == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eE = m.G1
	if eE == 1 {
		B = V
		C = W
		H = aQ
		I = i
		D = aB
		E = e
		F = n
		J = d
		G = 3
		goto b
	}
	bD = bC
	goto R
aL:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	ef = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aC = ee
	aD = ef
	z = eg
	by = eh
	goto aM
aU:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aF
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	bC = 0
	goto l
aN:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bz = eo
	goto aO
aP:
	eq = m.G0
	aE = eq - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = z
	aF = aE
	goto aQ
aR:
	m.StepsLeft = b - 1
	es = Fn8028(m, aC, aD, z)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto aU
	}
	bB = es
	goto aS
aT:
	m.G0 = aF + 16
	bC = bB
	goto l
S:
	eH = m.G0
	bE = *(*int32)(unsafe.Add(a, _consts[16]))
	if bE != 0 {
		aG = bE
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eH-16)+12)) = bF
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	if bH == bG {
		aG = bG
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	aG = eI
m:
	eJ = *(*int32)(unsafe.Add(a, uint32(aG+312)))
	aH = base.B2i32(eJ&-3 == 0)
	goto T
U:
	if aH != 0 {
		goto f
	}
	fy = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(c+32))) = fy
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	eL = *(*int32)(unsafe.Add(a, _consts[35]))
	aI = eL
	aJ = c + 16
	goto V
W:
	bI = 0
	eN = m.G1
	if eN == 2 {
		goto aV
	}
	aK = aI
	aL = 16974366
	ab = aJ
	bJ = bI
aW:
	eW = m.G1
	if eW == 2 {
		goto aX
	}
	bK = bI
aY:
	e3 = m.G1
	if e3 == 0 {
		goto aZ
	}
	aN = bJ
a0:
	e5 = m.G1
	bL = 0
	if base.B2i32(e5 == bL)|base.B2i32(bK == bL) != 0 {
		goto a1
	}
a2:
	e8 = m.G1
	if e8 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fi = m.G1
	if fi == 1 {
		B = aI
		C = o
		H = ad
		I = ae
		D = aJ
		E = e
		F = n
		J = d
		G = 4
		goto b
	}
	goto f
aV:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 16
	eR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	eT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aK = eS
	aL = eT
	ab = eU
	bJ = eV
	goto aW
a4:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aN
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	goto n
aX:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bK = e2
	goto aY
aZ:
	e4 = m.G0
	aM = e4 - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = ab
	aN = aM
	goto a0
a1:
	m.StepsLeft = b - 1
	e6 = Fn8028(m, aK, aL, ab)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto a4
	}
	goto a2
a3:
	m.G0 = aN + 16
	goto n
X:
	*(*float64)(unsafe.Add(a, uint32(o))) = d
	goto a
Y:
	m.G0 = c + 128
	goto Z
}
func Fn3005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bc, bd, be, bf, bg, p, bh, bi, bj, bk, bl, bm, d, y, ak int32
	var S, al, T, bn, bo, bp, bq, br, bs, bt, l, bu, bv, am, bw, z int32
	var g, bx, an, by, ao, bz, bA, U, bB, V, bC, ap, W, X, aq, bD int32
	var A, bE, bF, B, bG, bH, ar, bI, bJ, bK, bL, as, bM, at, au, bN int32
	var av, Y, aw, bO, bP, c, h, n, bQ, e, ax, ay, bR, az, Z, aA int32
	var bS, aB, aC, aa, F, ab, bT, ac, bU, bV, bW, bX, bY, aD, bZ, b0 int32
	var q, aE, b1, b2, b3, b4, b5, b6, b7, ad, b8, aF, G, aG, b9, H int32
	var ca, aH, cb, cc, ae, cd, C, aI, ce, cf, af, cg, ch, aJ, ci, aK int32
	var cj, aL, aM, aN, ck, cl, cm, cn, co, cp, aO, cq, cr, cs, ag, aP int32
	var ct, I, cu, J, aQ, aR, aS, cv, aT, aU, aV, aW, aX, K, aY, cw int32
	var L, N, cx, aZ, cy, cz, a0, cA, a1, O, o, D, cB, P, cC, cD int32
	var cE, cF, a2, Q, cG, a3, ah, cH, ai, a4, a5, a6, a7, a8, cI, a9 int32
	var aj, cJ, cK, R, cL, cM, cN, f, i, j, k, cO, ba, cP, cQ, r int32
	var s, t, u, v, w, cR, cS, cT, cU, cV, cW, x, cX, cY, cZ int32
	var bb int64
	E = 0
	bc = m.G1
	if bc == 2 {
		goto g
	}
	d = l0
	y = l1
	ak = l2
	S = E
	al = E
	T = E
h:
	bn = m.G1
	if bn == 2 {
		goto i
	}
	l = E
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	z = ak
	g = al
l:
	bx = m.G1
	if z != 0 {
		goto m
	}
	an = 1
n:
	if an != 0 {
		goto o
	}
	V = z
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	c = V
	h = S
	n = T
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	F = y
	ab = h
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	I = F
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	aR = I
	aS = ab
x:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	aV = aR
	aW = aS
z:
	aX = d
	K = aV
	aY = aW
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	L = aX
	N = aY
C:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
	a0 = L
E:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	O = a0
	o = K
	D = N
G:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	P = O
I:
	cC = m.G1
	if cC|P != 0 {
		goto J
	}
	Q = o >> 1
K:
	cG = m.G1
	a3 = 0
	if base.B2i32(cG == a3)&base.B2i32(Q <= a3) != 0 {
		a9 = Q
		aj = c
		goto L
	}
	ah = Q
M:
	cH = m.G1
	if cH == 0 {
		goto N
	}
	a5 = ah
	a6 = c
O:
	a7 = a5
	a8 = a6
P:
	cI = m.G1
	if cI == 0 {
		goto Q
	}
	a9 = a7
	aj = a8
L:
	cJ = m.G1
	if cJ == 0 {
		goto R
	}
	R = a9
S:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(l == 4) != 0 {
		goto T
	}
U:
	cN = m.G1
	if cN == 0 {
		goto V
	}
	f = R
	i = o
	j = aj
	k = D
a:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(l == 5) != 0 {
		goto W
	}
X:
	cQ = m.G1
	if cQ == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = bh
	y = bm
	ak = bi
	S = bj
	al = bk
	T = bl
	goto h
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = w
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	m.StepsLeft = b
	return 0
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	l = bt
	goto j
k:
	bv = m.G0
	am = bv - 16
	m.G0 = am
	bw = *(*int32)(unsafe.Add(a, _consts[43]))
	z = bw
	g = am
	goto l
m:
	an = bx
	goto n
o:
	by = m.G1
	ao = 0
	if base.B2i32(by == ao)|base.B2i32(l == ao) != 0 {
		goto Z
	}
	U = z
aa:
	bB = m.G1
	if bB == 0 {
		goto ab
	}
ac:
	V = U
	goto p
Z:
	m.StepsLeft = b - 1
	bz = Fn6292(m, 16804462, 11)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		r = d
		s = y
		t = z
		u = S
		v = T
		w = 0
		goto b
	}
	U = bz
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[43])) = U
	goto ac
q:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	ap = *(*int32)(unsafe.Add(a, _consts[16]))
	if ap == 0 {
		goto ad
	}
	A = ap
ae:
	if A == 0 {
		B = A
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[20]))
	if bE != 0 {
		B = A
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A+328)))
	au = bF
af:
	bN = m.G0
	av = 16
	Y = bN - av
	m.G0 = Y
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aw
	bO = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	bP = Fn6940(m, bO)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + av
	c = au
	h = bP
	n = base.B2i32(d <= 0)
	goto r
c:
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if bG == 1 {
		goto ag
	}
ah:
	if B == 0 {
		goto ai
	}
	as = B + 328
aj:
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bM
ak:
	au = at
	goto af
ad:
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	X = 0
	if W == X {
		B = X
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if aq == 0 {
		B = X
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	A = bD
	goto ae
ag:
	bH = *(*int32)(unsafe.Add(a, _consts[34]))
	ar = bH + 616
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bI != 0 {
		as = ar
		goto aj
	}
	goto ah
ai:
	bJ = *(*int32)(unsafe.Add(a, _consts[34]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+32)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+328)))
	at = bL
	goto ak
s:
	if n != 0 {
		aR = y
		aS = h
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(d<<2+y-4)))
	switch h {
	case 0:
		goto al
	case 1:
		aa = h
	default:
		f = d
		i = e
		j = c
		k = h
		goto a
	case 3:
		goto am
	}
e:
	F = e
	ab = aa
	goto t
al:
	bR = m.G0
	az = 16
	Z = bR - az
	m.G0 = Z
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aA
	bS = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	aB = Fn6940(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + az
	aC = base.B2i32(aB == 0)
	if aB == 0 {
		f = d
		i = e
		j = c
		k = aC
		goto a
	}
	aa = aC
	goto e
am:
	if e == 0 {
		f = d
		i = e
		j = c
		k = h
		goto a
	}
	if e&3 != 0 {
		f = d
		i = e
		j = c
		k = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = base.B2i32(ax&31 == 8)
	if ax&31 == 8 {
		aa = ay
		goto e
	}
	f = d
	i = e
	j = c
	k = ay
	goto a
u:
	ac = 0
	bU = m.G1
	if bU == 2 {
		goto an
	}
	q = F
	aE = ac
ao:
	b1 = m.G1
	if b1 == 2 {
		goto ap
	}
	ad = ac
aq:
	b8 = m.G1
	if b8 == 0 {
		goto ar
	}
	G = aE
	aG = ac
as:
	b9 = m.G1
	if b9 == 0 {
		goto at
	}
	H = G
au:
	ca = m.G1
	aH = 0
	if base.B2i32(ca == aH)|base.B2i32(ad == aH) != 0 {
		goto av
	}
	ae = q
aw:
	cd = m.G1
	if cd == 0 {
		goto ax
	}
	C = ae
	aI = H
ay:
	ce = m.G1
	if ce == 0 {
		goto az
	}
	af = aI
aA:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(ad == 1) != 0 {
		goto aB
	}
	aK = C
aC:
	cj = m.G1
	if cj == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = 1
	ct = m.G1
	if ct == aP {
		r = d
		s = F
		t = c
		u = ab
		v = n
		w = aP
		goto b
	}
	I = ag
	goto v
an:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	q = bZ
	aE = b0
	goto ao
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aN
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	ag = 0
	goto d
ap:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ad = b7
	goto aq
ar:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	G = aF
	aG = aF & 32768
	goto as
at:
	if aG != 0 {
		C = q
		aI = G
		goto ay
	}
	H = int32(uint32(G)>>16) & 15
	goto au
av:
	m.StepsLeft = b - 1
	cb = Fn3097(m, q, H)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aL = q
		aM = H
		aN = 0
		goto f
	}
	ae = cb
	goto aw
ax:
	ag = ae
	goto d
az:
	cf = *(*int32)(unsafe.Add(a, uint32(C+28)))
	af = cf
	goto aA
aB:
	m.StepsLeft = b - 1
	ch = Fn3097(m, C, af)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ci = m.G1
	if ci == aJ {
		aL = C
		aM = af
		aN = aJ
		goto f
	}
	aK = ch
	goto aC
aD:
	ag = aK
	goto d
w:
	J = d - 1
	aQ = base.B2i32(J == 0)
	if J == 0 {
		aX = J
		K = I
		aY = aQ
		goto A
	}
	f = J
	i = I
	j = c
	k = aQ
	goto a
y:
	aT = 2
	aU = base.B2i32(d < 0)
	if d < 0 {
		f = d
		i = aT
		j = c
		k = aU
		goto a
	}
	aV = aT
	aW = aU
	goto z
B:
	L = g + 8
	N = g + 4
	goto C
D:
	aZ = 1
	m.StepsLeft = b - 1
	cy = Fn1828(m, K, L, aZ, N)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aZ {
		r = L
		s = K
		t = c
		u = N
		v = n
		w = 2
		goto b
	}
	a0 = cy
	goto E
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = 0
	o = a1
	D = a1 - 2
	goto G
H:
	switch D {
	case 0:
		ah = O
		goto M
	default:
	case 8:
		a7 = O
		a8 = c
		goto P
	}
	P = base.B2i32(o&1 == 0)
	goto I
J:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(l == 3) != 0 {
		goto aE
	}
	a2 = P
aF:
	Q = a2
	goto K
aE:
	m.StepsLeft = b - 1
	cE = Fn4254(m, o)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		r = P
		s = o
		t = c
		u = D
		v = n
		w = 3
		goto b
	}
	a2 = cE
	goto aF
N:
	*(*int32)(unsafe.Add(a, uint32(c+588))) = ah
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(c+576))) = bb
	*(*int32)(unsafe.Add(a, uint32(c+584))) = 0
	ai = c + 568
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bb
	m.StepsLeft = b - 1
	Fn8210(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = ai
	a6 = a4
	goto O
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
R:
	cK = *(*int32)(unsafe.Add(a, _consts[27]))
	R = cK
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16836048, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		r = R
		s = o
		t = aj
		u = D
		v = n
		w = 4
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ba = 0
	m.StepsLeft = b - 1
	Fn6954(m, f, ba, ba)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		r = f
		s = i
		t = j
		u = k
		v = n
		w = 5
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bC, bD, bE, bF, bG, h, bH, bI, bJ, bK, bL, bM, bN, bO, e int32
	var c, t, aT, aU, z, r, o, bP, bQ, bR, bS, bT, bU, bV, u, bW int32
	var bX, aV, al, f, bY, bZ, b0, am, A, an, ao, ap, B, aW, C, D int32
	var aq, E, ar, as, at, F, aX, G, H, au, I, av, aw, ax, J, aY int32
	var K, L, ay, N, az, aA, aB, O, aZ, P, Q, b1, R, b2, a0, b3 int32
	var b4, b5, S, s, b6, a1, b7, b8, v, b9, p, w, g, ca, x, aC int32
	var a2, a3, a4, a5, a6, i, j, k, l, cb, cc, T, cd, a7, ce, cf int32
	var cg, ch, ci, U, cj, ck, cl, cm, aD, aE, y, a8, cn, co, cp, cq int32
	var cr, cs, ct, a9, cu, cv, aF, aG, cw, ba, cx, cy, bb, cz, cA, cB int32
	var cC, cD, cE, cF, V, cG, cH, cI, bc, bd, cJ, be, cK, W, bf, bg int32
	var bh, bi, cL, X, bj, bk, cM, aH, bl, bm, cN, cO, bn, aI, aJ, Y int32
	var Z, cP, bo, cQ, cR, cS, cT, cU, cV, cW, aK, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, bp, c5, c6, bq, c7, c8, c9, da, db, dc, dd, br, de int32
	var df, dg, dh, di, bs, dj, aL, dk, dl, aM, bt, dm, bu, bv, dn, bw int32
	var d, do, aN, aO, dp, bx, dq, dr, ds, dt, du, aa, dv, dw, dx, dy int32
	var aP, aQ, ab, by, dz, dA, dB, dC, dD, dE, dF, bz, dG, dH, aR, aS int32
	var dI, bA, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, ac, dS, dT, dU, dV int32
	var dW, bB, dX, dY, ad, ae, af, ag, ah, ai, aj, dZ, d0, d1, d2, d3 int32
	var d4, n, d5, d6, d7 int32
	var ak, d8 int64
	_ = dJ
	q = 0
	bC = m.G1
	if bC == 2 {
		goto o
	}
	e = l0
	c = l1
	t = l2
	aT = q
	aU = q
	z = q
	r = q
	o = q
p:
	bP = m.G1
	if bP == 2 {
		goto q
	}
	u = q
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	al = aT
	f = aU
t:
	bY = m.G1
	if bY == 0 {
		goto u
	}
	R = al
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	S = R
	s = z
x:
	b6 = m.G1
	a1 = 0
	if base.B2i32(b6 == a1)|base.B2i32(u == a1) != 0 {
		goto y
	}
	v = S
z:
	b9 = m.G1
	if b9 == 0 {
		goto A
	}
	a3 = v
	a4 = s
	a5 = r
	a6 = o
B:
	i = a3
	j = a4
	k = a5
	l = a6
c:
	cb = m.G1
	if cb == 0 {
		goto C
	}
	T = e
D:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(u == 1) != 0 {
		goto E
	}
	be = T
F:
	cK = m.G1
	if cK == 0 {
		goto i
	}
	W = be
	bf = i
	bg = j
	bh = k
	bi = l
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	aI = bf
	aJ = bg
	Y = bh
	Z = bi
I:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(u == 2) != 0 {
		goto J
	}
	aL = aI
K:
	dk = m.G1
	if dk == 0 {
		goto L
	}
	aN = W
	aO = c
M:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(u == 3) != 0 {
		goto N
	}
i:
	dW = m.G1
	if dW == 0 {
		goto O
	}
b:
	dY = m.G1
	if dY == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
o:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 32
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bH
	c = bO
	t = bI
	aT = bJ
	aU = bK
	z = bL
	r = bM
	o = bN
	goto p
d:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aj
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ai
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 32
	m.StepsLeft = b
	return
q:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	u = bV
	goto r
s:
	bX = m.G0
	aV = bX - 32
	m.G0 = aV
	al = base.B2i32(c == 0)
	f = aV
	goto t
u:
	if al != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	if bZ != 1 {
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if b0&1 != 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A == 0 {
		C = am
		D = A
		goto e
	}
	if am != A {
		C = am
		D = A
		goto e
	}
	an = e + 1
	ao = 16783806
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if B == 0 {
		C = ap
		D = B
		goto e
	}
	aW = 1
	if ap == B {
		an = an + aW
		ao = ao + aW
		goto R
	}
	C = ap
	D = B
e:
	if D-C == 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E == 0 {
		G = aq
		H = E
		goto f
	}
	if aq != E {
		G = aq
		H = E
		goto f
	}
	ar = e + 1
	as = 16798194
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if F == 0 {
		G = at
		H = F
		goto f
	}
	aX = 1
	if at == F {
		ar = ar + aX
		as = as + aX
		goto S
	}
	G = at
	H = F
f:
	if H-G == 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if I == 0 {
		K = au
		L = I
		goto g
	}
	if au != I {
		K = au
		L = I
		goto g
	}
	av = e + 1
	aw = 16885018
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if J == 0 {
		K = ax
		L = J
		goto g
	}
	aY = 1
	if ax == J {
		av = av + aY
		aw = aw + aY
		goto T
	}
	K = ax
	L = J
g:
	if L-K == 0 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if N == 0 {
		P = ay
		Q = N
		goto h
	}
	if ay != N {
		P = ay
		Q = N
		goto h
	}
	az = e + 1
	aA = 16785060
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if O == 0 {
		P = aB
		Q = O
		goto h
	}
	aZ = 1
	if aB == O {
		az = az + aZ
		aA = aA + aZ
		goto U
	}
	P = aB
	Q = O
h:
	if Q-P == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[49]))
	R = base.B2i32(uint32(c) < uint32(b1))
	goto v
w:
	if R != 0 {
		i = R
		j = z
		k = r
		l = o
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[50]))
	b3 = base.B2i32(uint32(a0) < uint32(c))
	if uint32(a0) < uint32(c) {
		i = b3
		j = z
		k = r
		l = o
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[51]))
	b5 = *(*int32)(unsafe.Add(a, _consts[52]))
	S = b5
	s = b4
	goto x
y:
	m.StepsLeft = b - 1
	b7 = Fn8183(m, c, S, s, 4, 1840)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		ad = e
		ae = c
		af = S
		ag = s
		ah = r
		ai = o
		aj = 0
		goto d
	}
	v = b7
	goto z
A:
	if v == 0 {
		i = v
		j = s
		k = r
		l = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(p+18))))
	if w == 0 {
		i = p
		j = s
		k = w
		l = o
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ca = base.B2i32(uint32(c) < uint32(g))
	if uint32(c) < uint32(g) {
		i = p
		j = g
		k = w
		l = ca
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(p+16))))
	aC = base.B2i32(uint32(x*w+g) <= uint32(c))
	if uint32(x*w+g) <= uint32(c) {
		i = p
		j = g
		k = aC
		l = x
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(p+8)))
	a2 = base.B2i32(uint64(base.I64_extend_i32_u(c-g)*ak&281474976710655) < uint64(ak))
	if uint64(base.I64_extend_i32_u(c-g)*ak&281474976710655) < uint64(ak) {
		W = e
		bf = a2
		bg = g
		bh = aC
		bi = x
		goto G
	}
	a3 = a2
	a4 = g
	a5 = aC
	a6 = x
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	cc = *(*int32)(unsafe.Add(a, _consts[35]))
	T = cc
	goto D
E:
	a7 = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	aD = T
	aE = 16964379
	y = f
	a8 = a7
W:
	cn = m.G1
	if cn == 2 {
		goto X
	}
	a9 = a7
Y:
	cu = m.G1
	if cu == 0 {
		goto Z
	}
	aG = a8
aa:
	cw = m.G1
	ba = 0
	if base.B2i32(cw == ba)|base.B2i32(a9 == ba) != 0 {
		goto ab
	}
	bb = y
ac:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bd = 1
	cJ = m.G1
	if cJ == bd {
		ad = T
		ae = c
		af = i
		ag = j
		ah = k
		ai = l
		aj = bd
		goto d
	}
	be = bc
	goto F
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aD = cj
	aE = ck
	y = cl
	a8 = cm
	goto W
ae:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aG
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	bc = 0
	goto j
X:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a9 = ct
	goto Y
Z:
	cv = m.G0
	aF = cv - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = y
	aG = aF
	goto aa
ab:
	m.StepsLeft = b - 1
	cx = Fn8028(m, aD, aE, y)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto ae
	}
	bb = cx
	goto ac
ad:
	m.G0 = aG + 16
	bc = bb
	goto j
H:
	X = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bj = *(*int32)(unsafe.Add(a, uint32(X+36)))
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if bj == bk {
		goto b
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(X+8)))
	cM = *(*int32)(unsafe.Add(a, uint32(X+4)))
	aH = base.I32_wrap_i64(int64(uint64(d8*base.I64_extend_i32_u(c-cM)) >> 48))
	bl = int32(1) << (uint(aH) % 32)
	bm = int32(uint32(aH)>>5)<<2 + X
	cN = *(*int32)(unsafe.Add(a, uint32(bm+1340)))
	if bl&cN != 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bm+1596)))
	bn = bl & cO
	if bn != 0 {
		goto b
	}
	aI = bn
	aJ = aH
	Y = bj
	Z = bk
	goto I
J:
	bo = 0
	cQ = m.G1
	if cQ == 2 {
		goto af
	}
	aK = bo
ag:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto ah
	}
	bp = bo
ai:
	if base.B2i32(cX == 0)|base.B2i32(bp == 0) != 0 {
		goto aj
	}
	bq = aK
ak:
	c7 = m.G1
	if c7 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dj = m.G1
	if dj == 1 {
		ad = W
		ae = c
		af = aI
		ag = aJ
		ah = Y
		ai = Z
		aj = 2
		goto d
	}
	aL = bs
	goto K
af:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aK = cW
	goto ag
am:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + br
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aK
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + br
	bs = 0
	goto k
ah:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bp = c4
	goto ai
aj:
	m.StepsLeft = b - 1
	c5 = Fn1704(m)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto am
	}
	bq = c5
	goto ak
al:
	c8 = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	bs = c8
	goto k
L:
	if c == aL {
		goto b
	}
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = dl & 31
an:
	switch bt {
	case 0:
		bw = 16903930
		goto m
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	case 5:
		goto as
	case 6:
		goto at
	case 7:
		goto au
	case 8:
		goto av
	case 9:
		goto aw
	case 10:
		goto ax
	case 11:
		goto ay
	case 12:
		goto az
	case 13:
		goto aA
	case 14:
		goto aB
	case 15:
		goto aC
	default:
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
	case 26:
		goto aJ
	case 28:
		goto aK
	case 29:
		goto aL
	case 30:
		goto aM
	}
	d = 16825688
a:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	do = *(*int32)(unsafe.Add(a, _consts[35]))
	aN = do
	aO = f + 16
	goto M
m:
	d = bw
	goto a
aN:
	dn = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[53])))
	bw = dn
	goto m
l:
	aM = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(aM) <= 5)&(int32(base.Ui32(int32(43))>>(uint(aM)%32))&1) != 0 {
		goto aN
	}
	bt = c&1 | 20
	goto an
az:
	if c == 0 {
		goto aO
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bu = *(*int32)(unsafe.Add(a, uint32(dm&-2)))
	if bu != 0 {
		goto aP
	}
	bv = 16911187
aQ:
	d = bv
	goto a
aL:
	d = 16904763
	goto a
aM:
	d = 16910090
	goto a
aK:
	d = 16894462
	goto a
aJ:
	d = 16897944
	goto a
aI:
	d = 16902827
	goto a
aH:
	d = 16899945
	goto a
aG:
	d = 16900127
	goto a
aF:
	d = 16903633
	goto a
aE:
	d = 16903338
	goto a
aD:
	d = 16900328
	goto a
aC:
	d = 16900966
	goto a
aB:
	d = 16891335
	goto a
aA:
	d = 16901692
	goto a
ay:
	d = 16904471
	goto a
ax:
	d = 16899954
	goto a
aw:
	d = 16893795
	goto a
av:
	d = 16901660
	goto a
au:
	d = 16891077
	goto a
at:
	d = 16897654
	goto a
as:
	d = 16902059
	goto a
ar:
	d = 16893873
	goto a
aq:
	d = 16904394
	goto a
ap:
	d = 16894406
	goto a
ao:
	d = 16893857
	goto a
aO:
	d = 16911187
	goto a
aP:
	bv = bu
	goto aQ
N:
	bx = 0
	dq = m.G1
	if dq == 2 {
		goto aR
	}
	aP = aN
	aQ = 16973911
	ab = aO
	by = bx
aS:
	dz = m.G1
	if dz == 2 {
		goto aT
	}
	bz = bx
aU:
	dG = m.G1
	if dG == 0 {
		goto aV
	}
	aS = by
aW:
	dI = m.G1
	bA = 0
	if base.B2i32(dI == bA)|base.B2i32(bz == bA) != 0 {
		goto aX
	}
aY:
	dL = m.G1
	if dL == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dV = m.G1
	if dV == 1 {
		ad = aN
		ae = aO
		af = aL
		ag = aJ
		ah = Y
		ai = Z
		aj = 3
		goto d
	}
	goto i
aR:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	dw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aP = dv
	aQ = dw
	ab = dx
	by = dy
	goto aS
a0:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aS
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	goto n
aT:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bz = dF
	goto aU
aV:
	dH = m.G0
	aR = dH - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ab
	aS = aR
	goto aW
aX:
	m.StepsLeft = b - 1
	dJ = Fn8028(m, aP, aQ, ab)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto a0
	}
	goto aY
aZ:
	m.G0 = aS + 16
	goto n
O:
	bB = t + 8
	dX = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dX + 1
	goto b
P:
	m.G0 = f + 32
	goto Q
}
func Fn3108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ao, ap, aq, ar, as, e, at, au, av, aw, ax, ay, az, c, j int32
	var o, x, F, G, H, aA, aB, aC, aD, aE, aF, aG, I, aH, y, J int32
	var K, L, aI, z, N, O, P, g, p, A, d, q, aJ, aK, aL, Q int32
	var R, B, aM, S, aN, aO, r, aP, aQ, T, U, k, aR, V, aS, C int32
	var W, aT, aU, X, Y, Z, aa, ab, ac, l, n, ad, ae, h, s, t int32
	var u, af, aV, D, ag, v, w, E, aW, aX, aY, ah, ai, aj, aZ, ak int32
	var al, am, an, a0, a1, a2, a3, a4, a5, a6, f, a7, a8, a9 int32
	var ba int64
	i = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	c = l0
	j = l1
	o = l2
	x = l3
	F = i
	G = i
	H = i
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	I = i
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	g = x
	p = F
	A = i
	d = G
	q = H
j:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto k
	}
	if A != 0 {
		U = g
		k = p
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+g<<3+4)))
	Q = base.B2i32(aL == j)
m:
	if Q != 0 {
		goto n
	}
	R = 1
o:
	B = 0
	aM = m.G1
	if base.B2i32(aM == B)|base.B2i32(I == B) != 0 {
		goto p
	}
	S = B
q:
	if S != 0 {
		goto r
	}
	r = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	T = p
u:
	U = r
	k = T
l:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	an = U
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
a:
	m.StepsLeft = b
	return
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 28
	as = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+24))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = at
	j = az
	o = au
	x = av
	F = aw
	G = ax
	H = ay
	goto f
y:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 28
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
	I = aG
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&32768 != 0 {
		goto a
	}
	J = x & 255
	K = 1
	L = c + 16
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(K) < uint32(J) {
		goto z
	}
	z = K
A:
	N = aI ^ z*16843009
	O = 2139062143
	P = int32(uint32(base.I32_ctz((N|(N&O+O)^-1)&-2139062144)) >> 3)
	g = P
	p = y
	A = base.B2i32(uint32(int32(uint32(y)>>20)&15) <= uint32(P))
	d = L
	q = z
	goto j
z:
	z = J
	goto A
k:
	Q = A
	goto m
n:
	R = aJ
	goto o
p:
	S = R
	goto q
r:
	m.StepsLeft = b - 1
	aN = Fn3089(m, c, q, j, g)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto y
	}
	r = aN
	goto s
t:
	switch r - 4 {
	case 0:
	case 1:
		goto a
	default:
		an = r
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aQ
	goto u
v:
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if k&31 != 26 {
		goto b
	}
	if k&127002 == 53274 {
		goto b
	}
	if k&131072 != 0 {
		goto B
	}
	V = 1610612736
C:
	C = V
D:
	W = 66584576
	if C&W != W {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT+16))))
	X = aU
F:
	Y = X - 20
	Z = 39
	if uint32(Y) < uint32(Z) {
		goto G
	}
	aa = Z
H:
	if int32(uint32(aa)>>3) == int32(uint32(k)>>16)&15 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = 15
	l = int32(uint32(ab)>>16) & ac
	n = int32(uint32(ab)>>20) & ac
	if l == n {
		goto I
	}
	if n == 0 {
		goto c
	}
	ad = d + 4
	ae = 0
	h = ae
	s = ae
	t = 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = s + 1
	af = s + d
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aV != 0 {
		ai = h
		goto d
	}
	if uint32(u) < uint32(h) {
		goto K
	}
	D = u
L:
	if uint32(n) <= uint32(D) {
		goto c
	}
	if uint32(t) < uint32(h) {
		goto M
	}
	ag = t
N:
	v = ad + ag<<3
	w = D
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = w + d
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aW != 0 {
		goto P
	}
	ah = w + 1
	if uint32(ah) < uint32(n) {
		v = v + 8
		w = ah
		goto O
	}
c:
	aj = l << 20
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj | aZ&-15728641
	ak = aj
Q:
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(q)
	al = d + l<<3
	*(*int32)(unsafe.Add(a, uint32(al+8))) = o
	*(*int32)(unsafe.Add(a, uint32(al+4))) = j
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak - -1048576 | am&-16711681 | (am&983040 + 65536)
	m.StepsLeft = b
	return
b:
	aS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	C = aS
	goto D
B:
	V = 1879048193
	goto C
E:
	X = int32(uint32(C)>>17)&508 + 12
	goto F
G:
	aa = Y
	goto H
I:
	ak = l << 20
	goto Q
d:
	if n != u {
		h = ai
		s = u
		t = t + 1
		goto J
	}
	goto c
K:
	D = h
	goto L
M:
	ag = h
	goto N
P:
	ba = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(ad+s<<3))) = ba
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(v))) = 10
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aY)
	ai = w + 1
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(d+an<<3+8))) = o
	goto a
}
func Fn3119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aT, aU, aV, aW, aX, c, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, h, j, e, ag, ah, F, ai, s, t, R, a8, a9, ba, bb, bc int32
	var bd, be, o, bf, bg, aj, ak, G, H, k, bh, bi, I, u, bj, bk int32
	var bl, al, bm, bn, am, J, bo, an, K, L, bp, N, bq, br, ao, bs int32
	var S, bt, f, bu, ap, aq, ar, bv, T, as, at, au, av, l, O, i int32
	var v, U, bw, bx, aw, ax, by, p, n, ay, az, bz, bA, bB, aA, q int32
	var bC, bD, bE, bF, V, bG, W, X, Y, Z, bH, aa, P, w, ab, aB int32
	var bI, bJ, bK, ac, aC, aD, aE, ad, aF, aG, aH, aI, aJ, bL, Q, bM int32
	var bN, bO, aK, r, bP, x, y, z, A, B, C, D, bQ, bR, bS, bT int32
	var bU, bV, d, bW, bX, bY int32
	var ae, aL, E, aM, aN, af, aO, aP, aQ, aR, aS, bZ, b0 int64
	g = 0
	aT = m.G1
	if aT == 2 {
		goto d
	}
	h = l0
	j = l1
	e = l2
	ag = g
	ah = g
	F = g
	ai = g
	s = g
	t = g
	R = g
e:
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	o = g
g:
	bf = m.G1
	if bf == 0 {
		goto h
	}
	G = ag
	H = ah
	k = ai
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	I = G
	u = H
k:
	bj = m.G1
	if bj|I == 0 {
		goto l
	}
	bl = m.G1
	al = 0
	if base.B2i32(bl == al)|base.B2i32(o == al) != 0 {
		goto m
	}
	am = I
n:
	J = am
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	K = u
	L = F
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	N = h
s:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	S = N
u:
	bt = m.G1
	if bt == 0 {
		r = S
		goto a
	}
	f = S
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	l = J
	O = K
	i = L
	v = s
	U = t
x:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto y
	}
	if O != 0 {
		W = f
		X = l
		Y = O
		Z = U
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = i + 4
	by = *(*int32)(unsafe.Add(a, uint32(ax+l<<3)))
	p = ax
	n = aw
	ay = base.B2i32(aw == by)
z:
	if ay != 0 {
		goto A
	}
	az = 1
B:
	if az != 0 {
		goto C
	}
	q = l
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
F:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	V = f
H:
	bG = m.G1
	if bG == 0 {
		r = V
		goto a
	}
	W = V
	X = q
	Y = p
	Z = n
c:
	bH = m.G1
	if bH == 0 {
		goto I
	}
	P = W
	w = X
	ab = Y
	aB = Z
J:
	bI = m.G1
	if bI == 0 {
		goto K
	}
	ad = P
	aF = w
	aG = ab
	aH = i
	aI = v
	aJ = aB
L:
	bL = m.G1
	if bL != 0 {
		goto M
	}
	Q = ad + 16
N:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 4) != 0 {
		goto O
	}
	aK = Q
P:
	r = aK
a:
	bP = m.G1
	if bP == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 40
	aX = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aY
	j = a7
	e = aZ
	ag = a0
	ah = a1
	F = a2
	ai = a3
	s = a4
	t = a5
	R = a6
	goto e
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = D
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 40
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
	o = be
	goto g
h:
	bg = m.G0
	aj = bg - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	G = ak
	H = ak & 32768
	k = aj
	goto i
j:
	if H != 0 {
		ad = h
		aF = G
		aG = H
		aH = F
		aI = s
		aJ = t
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	I = base.B2i32(G&16777216 == 0)
	u = bi
	goto k
l:
	bk = *(*int32)(unsafe.Add(a, _consts[54]))
	ae = base.I64_extend_i32_u(bk+u) + 2198850233
	aL = 0
	E = 32
	aM = 772520036
	aN = int64(uint64(ae) >> (uint(E) % 64))
	af = 4294967295
	aO = 3924458997
	aP = ae & af
	aQ = aO * aP
	aR = int64(uint64(aQ)>>(uint(E)%64)) + aO*aN
	aS = aP*aM + aR&af
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ae*aL + aL + aM*aN + int64(uint64(aR)>>(uint(E)%64)) + int64(uint64(aS)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(k))) = aQ&af | aS<<(uint(E)%64)
	bZ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(k)))
	J = base.I32_wrap_i64(bZ ^ b0)
	goto o
m:
	m.StepsLeft = b - 1
	bm = Fn3077(m, u, 1924)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		x = h
		y = I
		z = u
		A = F
		B = s
		C = t
		D = 0
		goto b
	}
	am = bm
	goto n
p:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	K = an
	L = base.B2i32(an&32768 == 0)
	goto q
r:
	if L != 0 {
		f = h
		goto v
	}
	N = h + 16
	goto s
t:
	m.StepsLeft = b - 1
	br = Fn5829(m, N, j, e)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bs = m.G1
	if bs == ao {
		x = N
		y = J
		z = K
		A = L
		B = s
		C = t
		D = ao
		goto b
	}
	S = br
	goto u
w:
	ap = J & 255
	aq = 1
	ar = f + 16
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(aq) < uint32(ap) {
		goto R
	}
	T = aq
S:
	as = bv ^ T*16843009
	at = 2139062143
	au = as&at + at
	av = int32(uint32(base.I32_ctz((as|au^-1)&-2139062144)) >> 3)
	l = av
	O = base.B2i32(uint32(int32(uint32(K)>>20)&15) <= uint32(av))
	i = ar
	v = T
	U = au
	goto x
R:
	T = ap
	goto S
y:
	p = O
	n = U
	ay = R
	goto z
A:
	az = bw
	goto B
C:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 2) != 0 {
		goto T
	}
	aA = l
U:
	q = aA
	goto D
T:
	m.StepsLeft = b - 1
	bA = Fn3089(m, f, v, n, l)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		x = f
		y = l
		z = p
		A = i
		B = v
		C = n
		D = 2
		goto b
	}
	aA = bA
	goto U
E:
	switch q - 4 {
	case 0:
		W = f
		X = q
		Y = p
		Z = n
		goto c
	case 1:
	default:
		P = f
		w = q
		ab = p
		aB = n
		goto J
	}
	goto F
G:
	m.StepsLeft = b - 1
	bE = Fn5829(m, i, j, e)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		x = f
		y = q
		z = p
		A = i
		B = v
		C = n
		D = 3
		goto b
	}
	V = bE
	goto H
I:
	aa = 0
	if e == aa {
		r = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	r = aa
	goto a
K:
	if e != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(ab+w<<3))) = 10
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(w+i))) = uint8(bK)
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	aC = 16
	aD = int32(uint32(ac)>>(uint(aC)%32))&15 - 1
	if aD != 0 {
		goto X
	}
	aE = ac & -16711681
Y:
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	r = 1
	goto a
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(i+w<<3+8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	goto W
X:
	aE = aD<<(uint(aC)%32) | ac&-983041
	goto Y
M:
	Q = ad
	goto N
O:
	m.StepsLeft = b - 1
	bN = Fn5829(m, Q, j, e)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		x = Q
		y = aF
		z = aG
		A = aH
		B = aI
		C = aJ
		D = 4
		goto b
	}
	aK = bN
	goto P
Q:
	m.G0 = k + 16
	m.StepsLeft = b
	return r
}
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b7, b8, b9, ca, cb, q, cc, cd, ce, cf, cg, ch, ci, N, e int32
	var r, ao, aM, s, aN, cj, ck, cl, cm, cn, co, cp, f, cq, cr, aO int32
	var O, G, cs, aP, aQ, aR, ct, ap, P, aS, aT, cu, Q, u, aq, cv int32
	var aU, R, cw, cx, cy, cz, cA, v, cB, cC, cD, cE, cF, cG, w, S int32
	var T, aV, aW, aX, cH, cI, cJ, cK, cL, cM, cN, ar, cO, cP, U, aY int32
	var aZ, cQ, cR, cS, V, H, as, cT, a0, a1, cU, cV, g, cW, cX, a2 int32
	var x, at, W, au, cY, a3, a4, a5, a6, cZ, a7, a8, a9, ba, bb, c0 int32
	var bc, c1, c2, bd, be, bf, bg, bh, c3, c4, c5, c6, c7, c8, y, c9 int32
	var da, db, bi, dc, z, dd, bj, bk, X, de, df, bl, dg, av, dh, c int32
	var aw, ax, di, dj, dk, dl, bm, bn, bo, bp, Y, ay, I, dm, Z, dn int32
	var do, dp, dq, dr, A, ds, dt, du, dv, dw, dx, B, aa, ab, bq, br int32
	var bs, dy, dz, dA, dB, dC, dD, dE, az, dF, dG, ac, bt, bu, dH, dI int32
	var dJ, ad, J, aA, dK, bv, bw, dL, dM, h, dN, dO, bx, C, aB, ae int32
	var aC, dP, by, bz, bA, bB, dQ, bC, bD, bE, bF, bG, dR, bH, dS, dT int32
	var bI, bJ, bK, bL, bM, dU, dV, dW, dX, dY, dZ, D, d0, d1, d2, bN int32
	var d3, d, d4, af, d5, d6, bO, ag, ah, d7, d8, d9, bP, ea, eb, bQ int32
	var bR, bS, aD, ec, ed, K, ee, bT, ef, eg, eh, bU, bV, L, E, bW int32
	var bX, ei, ej, i, ai, ek, el, em, aE, en, aj, eo, aF, ak, ep, eq int32
	var er, bY, al, am, es, bZ, aG, b0, b1, aH, aI, aJ, an, aK, et, b2 int32
	var b3, b4, b5, b6, eu, ev, aL, ew, ex, ey, j, k, l, n, o, p int32
	var ez, eA, eB, eC, eD, eE, t, eF, eG, eH int32
	F = 0
	b7 = m.G1
	if b7 == 2 {
		goto k
	}
	N = l0
	e = l1
	r = l2
	ao = F
	aM = F
	s = F
	aN = F
l:
	cj = m.G1
	if cj == 2 {
		goto m
	}
	f = F
n:
	cq = m.G1
	if cq == 0 {
		goto o
	}
	O = aM
	G = aN
p:
	cs = m.G1
	if cs == 0 {
		goto q
	}
	Q = N
	u = ao
	aq = O
r:
	cv = m.G1
	aU = 0
	if base.B2i32(cv == aU)|base.B2i32(f == aU) != 0 {
		goto s
	}
	z = aq
t:
	dd = m.G1
	if dd == 0 {
		goto u
	}
	X = Q
v:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	av = z
x:
	dh = m.G1
	if dh == 0 {
		aH = X
		aI = e
		aJ = u
		an = av
		aK = s
		goto d
	}
	c = X
	aw = u
	ax = av
y:
	di = m.G1
	if di == 0 {
		goto z
	}
	Y = aw
	ay = ax
	I = s
A:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	d = ay
C:
	d4 = m.G1
	if d4 == 0 {
		goto D
	}
	af = Y
E:
	d5 = m.G1
	if d5 == 0 {
		goto F
	}
	ag = af
	ah = I
G:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	bP = ag
I:
	ea = m.G1
	if ea == 0 {
		goto J
	}
	bR = bP
K:
	bS = bR
	aD = ah
L:
	ec = m.G1
	if ec == 0 {
		goto M
	}
	K = bS
N:
	ee = m.G1
	if K != 0 {
		goto O
	}
	bT = 1
P:
	if bT != 0 {
		goto Q
	}
	bV = K
R:
	L = c
	E = e
	bW = bV
	bX = aD
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = m.G1
	if ei == 0 {
		goto T
	}
	i = bW
	ai = bX
U:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	aE = ai
W:
	en = m.G1
	if en != 0 {
		goto X
	}
	aj = base.B2i32(aE == 0)
Y:
	eo = m.G1
	if eo == 0 {
		goto Z
	}
	ak = aj
aa:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	bY = i
ac:
	al = bY
	am = ak
e:
	es = m.G1
	if es == 0 {
		goto ad
	}
	b0 = L
	b1 = E
ae:
	aH = b0
	aI = b1
	aJ = al
	an = d
	aK = am
d:
	et = m.G1
	if et == 0 {
		goto af
	}
	b2 = aH
	b3 = aI
	b4 = aJ
	b5 = an
	b6 = aK
ag:
	eu = m.G1
	if eu == 0 {
		goto ah
	}
	aL = b2
ai:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
ak:
	ey = m.G1
	if ey == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 28
	cb = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	N = cc
	e = ci
	r = cd
	ao = cf
	aM = ce
	s = cg
	aN = ch
	goto l
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = p
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = G
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 28
	m.StepsLeft = b
	return 0
m:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	f = cp
	goto n
o:
	cr = m.G0
	aO = cr - 16
	m.G0 = aO
	O = base.B2i32(N == 0)
	G = aO
	goto p
q:
	if O == 0 {
		goto am
	}
	aS = ao
	aT = O
an:
	cu = *(*int32)(unsafe.Add(a, _consts[55]))
	Q = cu
	u = aS
	aq = aT
	goto r
am:
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if aP&32768 == 0 {
		goto ao
	}
	aR = r + 28
	ct = *(*int32)(unsafe.Add(a, uint32(aR)))
	ap = aR
	P = ct
ap:
	if P != 0 {
		c = N
		aw = P
		ax = ap
		goto y
	}
	aS = P
	aT = ap
	goto an
ao:
	aQ = int32(uint32(aP) >> 16)
	ap = aQ
	P = aQ & 15
	goto ap
s:
	R = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	w = Q
	S = 8
	T = 40
	aV = R
	aW = R
	aX = R
ar:
	cH = m.G1
	if cH == 2 {
		goto as
	}
	ar = R
at:
	cO = m.G1
	if cO == 0 {
		goto au
	}
	V = aV
	H = aW
	as = aX
av:
	cT = m.G1
	a0 = 0
	if base.B2i32(cT == a0)|base.B2i32(ar == a0) != 0 {
		goto aw
	}
	g = T
ax:
	cW = m.G1
	cX = m.G1
	if cX != 0 {
		goto ay
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if g&3 != 0 {
		at = w
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x&31 != 26 {
		at = x
		goto b
	}
	if x&127002 == 53274 {
		at = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x & -131078
	a4 = x
	a5 = a2
	a6 = H
az:
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	a7 = a4
	a8 = a5
	a9 = a6
	ba = base.B2i32(cZ&64 == 0)
aA:
	if ba != 0 {
		goto aB
	}
	bb = 1
aC:
	if bb != 0 {
		goto aD
	}
aE:
	c2 = m.G1
	if c2 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dc = m.G1
	if dc == 1 {
		j = Q
		k = e
		l = u
		n = aq
		o = s
		p = 0
		goto a
	}
	z = bi
	goto t
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = cB
	S = cG
	T = cC
	aV = cD
	aW = cE
	aX = cF
	goto ar
g:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bh
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = as
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	bi = 0
	goto f
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ar = cN
	goto at
au:
	cP = m.G0
	U = cP - 16
	m.G0 = U
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aY
	aZ = 12
	cQ = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+aZ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+328)))
	V = U
	H = cS
	as = U + aZ
	goto av
aw:
	a1 = 1
	m.StepsLeft = b - 1
	cU = Fn2812(m, H, w, S, a1, T, as)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == a1 {
		bd = w
		be = S
		bf = T
		bg = H
		bh = 0
		goto g
	}
	g = cU
	goto ax
ay:
	a7 = w
	a8 = S
	a9 = H
	ba = w
	goto aA
b:
	W = int32(uint32(a2-12) >> 2)
	au = 127
	cY = base.B2i32(uint32(W) < uint32(au))
	if uint32(W) < uint32(au) {
		goto aG
	}
	a3 = au
aH:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = a3<<19 | 1610612736
	a4 = at
	a5 = W
	a6 = cY
	goto az
aG:
	a3 = W
	goto aH
aB:
	bb = cW
	goto aC
aD:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ar == 1) != 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	m.StepsLeft = b - 1
	Fn2813(m, g)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c1 = m.G1
	if c1 == bc {
		bd = a7
		be = a8
		bf = g
		bg = a9
		bh = bc
		goto g
	}
	goto aJ
aF:
	m.G0 = V + 16
	bi = g
	goto f
u:
	*(*int64)(unsafe.Add(a, uint32(z+12))) = 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	bk = base.B2i32(bj&1 == 0)
	if bj&1 == 0 {
		aH = bk
		aI = e
		aJ = u
		an = z
		aK = s
		goto d
	}
	X = bk
	goto v
w:
	m.StepsLeft = b - 1
	df = Fn3144(m, z)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dg = m.G1
	if dg == bl {
		j = X
		k = e
		l = u
		n = z
		o = s
		p = bl
		goto a
	}
	av = df
	goto x
z:
	if c < 0 {
		b2 = c
		b3 = e
		b4 = aw
		b5 = ax
		b6 = s
		goto ag
	}
	dj = *(*int32)(unsafe.Add(a, _consts[55]))
	dk = base.B2i32(4 < uint32(c))
	if 4 < uint32(c) {
		bn = dk
		goto h
	}
	dl = base.B2i32(uint32(c) <= 2)
	if uint32(c) <= 2 {
		bn = dl
		goto h
	}
	bm = c << 3
	bo = bm
	bp = bm + 20
aK:
	Y = dj
	ay = bo
	I = bp
	goto A
h:
	bo = bn
	bp = 40
	goto aK
B:
	Z = 0
	dn = m.G1
	if dn == 2 {
		goto aL
	}
	B = Y
	aa = 8
	ab = I
	bq = Z
	br = Z
	bs = Z
aM:
	dy = m.G1
	if dy == 2 {
		goto aN
	}
	az = Z
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
	ad = bq
	J = br
	aA = bs
aQ:
	dK = m.G1
	bv = 0
	if base.B2i32(dK == bv)|base.B2i32(az == bv) != 0 {
		goto aR
	}
	h = ab
aS:
	dN = m.G1
	dO = m.G1
	if dO != 0 {
		goto aT
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if h&3 != 0 {
		aB = B
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C&31 != 26 {
		aB = C
		goto c
	}
	if C&127002 == 53274 {
		aB = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C & -131078
	bz = C
	bA = bx
	bB = J
aU:
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	bC = bz
	bD = bA
	bE = bB
	bF = base.B2i32(dQ&64 == 0)
aV:
	if bF != 0 {
		goto aW
	}
	bG = 1
aX:
	if bG != 0 {
		goto aY
	}
aZ:
	dT = m.G1
	if dT == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d3 = m.G1
	if d3 == 1 {
		j = c
		k = e
		l = Y
		n = ay
		o = I
		p = 2
		goto a
	}
	d = bN
	goto C
aL:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 24
	dr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	dt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	du = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = ds
	aa = dx
	ab = dt
	bq = du
	br = dv
	bs = dw
	goto aM
j:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bM
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aA
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
	bN = 0
	goto i
aN:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	az = dE
	goto aO
aP:
	dG = m.G0
	ac = dG - 16
	m.G0 = ac
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bt
	bu = 12
	dH = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+bu)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+328)))
	ad = ac
	J = dJ
	aA = ac + bu
	goto aQ
aR:
	bw = 1
	m.StepsLeft = b - 1
	dL = Fn2812(m, J, B, aa, bw, ab, aA)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bw {
		bI = B
		bJ = aa
		bK = ab
		bL = J
		bM = 0
		goto j
	}
	h = dL
	goto aS
aT:
	bC = B
	bD = aa
	bE = J
	bF = B
	goto aV
c:
	ae = int32(uint32(bx-12) >> 2)
	aC = 127
	dP = base.B2i32(uint32(ae) < uint32(aC))
	if uint32(ae) < uint32(aC) {
		goto a1
	}
	by = aC
a2:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = by<<19 | 1610612736
	bz = aB
	bA = ae
	bB = dP
	goto aU
a1:
	by = ae
	goto a2
aW:
	bG = dN
	goto aX
aY:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(az == 1) != 0 {
		goto a3
	}
a4:
	goto aZ
a3:
	m.StepsLeft = b - 1
	Fn2813(m, h)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dS = m.G1
	if dS == bH {
		bI = bC
		bJ = bD
		bK = h
		bL = bE
		bM = bH
		goto j
	}
	goto a4
a0:
	m.G0 = ad + 16
	bN = h
	goto i
D:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	af = base.B2i32(uint32(c) < 5)
	goto E
F:
	if af != 0 {
		bS = af
		aD = I
		goto L
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6&16777216 != 0 {
		goto a5
	}
	bO = 17891680
a6:
	ag = d + 16
	ah = bO
	goto G
a5:
	bO = 17891568
	goto a6
H:
	m.StepsLeft = b - 1
	d8 = Fn5804(m, ag, ah, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		j = c
		k = e
		l = ag
		n = d
		o = ah
		p = 3
		goto a
	}
	bP = d8
	goto I
J:
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = eb | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	bR = bQ
	goto K
M:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	K = base.B2i32(ed&1 == 0)
	goto N
O:
	bT = ee
	goto P
Q:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(f == 4) != 0 {
		goto a7
	}
	bU = K
a8:
	bV = bU
	goto R
a7:
	m.StepsLeft = b - 1
	eg = Fn3144(m, d)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = c
		k = e
		l = K
		n = d
		o = aD
		p = 4
		goto a
	}
	bU = eg
	goto a8
T:
	ej = *(*int32)(unsafe.Add(a, uint32(E)))
	i = ej
	ai = G + 12
	goto U
V:
	m.StepsLeft = b - 1
	el = Fn3111(m, r, i, ai)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		j = L
		k = E
		l = i
		n = d
		o = ai
		p = 5
		goto a
	}
	aE = el
	goto W
X:
	aj = aE
	goto Y
Z:
	if aj != 0 {
		al = i
		am = aj
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aF == 10 {
		al = i
		am = aF
		goto e
	}
	ak = aF
	goto aa
ab:
	m.StepsLeft = b - 1
	eq = Fn3127(m, d, i, ak)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		j = L
		k = E
		l = i
		n = d
		o = ak
		p = 6
		goto a
	}
	bY = eq
	goto ac
ad:
	bZ = E + 4
	aG = L - 1
	if aG != 0 {
		L = aG
		E = bZ
		bW = al
		bX = am
		goto S
	}
	b0 = aG
	b1 = bZ
	goto ae
af:
	m.G0 = G + 16
	m.StepsLeft = b
	return an
ah:
	ev = *(*int32)(unsafe.Add(a, _consts[27]))
	aL = ev
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, aL, 16936201, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		j = aL
		k = b3
		l = b4
		n = b5
		o = b6
		p = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bt, bu, bv, bw, bx, h, by, bz, bA, bB, bC, bD, bE, bF, k int32
	var c, l, B, aF, aG, ac, aH, bG, bH, bI, bJ, bK, bL, bM, p, bN int32
	var bO, aI, aJ, bP, bQ, bR, ad, bS, bT, C, q, r, s, bU, aK, bV int32
	var bW, bX, bY, bZ, ae, b0, b1, b2, D, af, ag, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, aL, aM, cb, cc, aN, cd, ce, cf, cg, ch, ci, cj, ah int32
	var ck, cl, cm, aO, cn, e, co, cp, t, cq, aP, cr, E, cs, ct, cu int32
	var cv, cw, F, cx, cy, cz, cA, f, aQ, aR, ai, cB, cC, cD, cE, cF int32
	var cG, cH, aj, cI, cJ, aS, aT, G, ak, cK, aU, al, cL, aV, cM, cN int32
	var am, cO, aW, cP, cQ, cR, cS, aX, H, an, ao, cT, cU, aY, cV, ap int32
	var cW, cX, aZ, a0, a1, a2, cY, cZ, c0, c1, c2, c3, I, c4, c5, c6 int32
	var a3, a4, c7, a5, a6, c8, c9, da, db, aq, dc, dd, a7, a8, a9, ba int32
	var de, ar, df, i, bb, d, J, as, g, at, dg, u, K, dh, bc, L int32
	var v, w, x, bd, be, bf, bg, bh, N, au, bi, av, aw, bj, ax, ay int32
	var bk, O, di, bl, P, az, Q, R, dj, S, aA, bm, dk, bn, y, z int32
	var A, dl, n, bo, dm, bp, dn, bq, T, aB, U, aC, aD, do, dp, dq int32
	var aE, dr, ds, dt, br, bs, du, V, W, X, Y, Z, aa, ab, dv, dw int32
	var dx, dy, dz, dA, j, dB, dC, dD int32
	_ = dj
	o = 0
	bt = m.G1
	if bt == 2 {
		goto j
	}
	k = l0
	c = l1
	l = l2
	B = l3
	aF = o
	aG = o
	ac = o
	aH = o
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	p = o
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	C = B
	q = aF
	r = aG
	s = aH
o:
	bU = m.G1
	aK = 0
	if base.B2i32(bU == aK)|base.B2i32(p == aK) != 0 {
		goto p
	}
	e = ac
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	t = C
s:
	cq = m.G1
	if t != 0 {
		goto t
	}
	aP = 1
u:
	if aP != 0 {
		goto v
	}
	a6 = t
w:
	c8 = m.G1
	if c8 == 0 {
		goto x
	}
	aq = a6
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	T = k
	aB = l
	U = aq
	aC = q
	aD = r
A:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(p == 2) != 0 {
		goto B
	}
	aE = T
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
	br = e
E:
	bs = br
F:
	du = m.G1
	if du == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = by
	c = bF
	l = bz
	B = bA
	aF = bB
	aG = bC
	ac = bD
	aH = bE
	goto k
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ab
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 32
	m.StepsLeft = b
	return 0
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	p = bM
	goto m
n:
	bO = m.G0
	aI = bO - 16
	m.G0 = aI
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l+2))))
	if aJ&8 != 0 {
		goto H
	}
	if aJ&4 != 0 {
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+68)))
	ad = bR
d:
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	bT = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = bT
	q = ad
	r = bS
	s = aI
	goto o
H:
	bP = *(*int32)(unsafe.Add(a, _consts[57]))
	ad = bP
	goto d
I:
	bQ = *(*int32)(unsafe.Add(a, _consts[58]))
	ad = bQ
	goto d
p:
	bV = m.G1
	if bV == 2 {
		goto J
	}
	D = r
	af = C
	ag = q
K:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto L
	}
	aL = 0
M:
	if base.B2i32(b3 == 0)|base.B2i32(aL == 0) != 0 {
		goto N
	}
	aN = D
O:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		V = k
		W = l
		X = C
		Y = q
		Z = r
		aa = ac
		ab = 0
		goto a
	}
	e = aO
	goto q
J:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 12
	bZ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	D = b0
	af = b1
	ag = b2
	goto K
Q:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aM
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = D
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	aO = 0
	goto e
L:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aL = ca
	goto M
N:
	aM = 0
	m.StepsLeft = b - 1
	cb = Fn6037(m, D, af, ag, aM)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto Q
	}
	aN = cb
	goto O
P:
	aO = aN
	goto e
r:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	t = cp & 48
	goto s
t:
	aP = cq
	goto u
v:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(p == 1) != 0 {
		goto R
	}
	a5 = t
S:
	a6 = a5
	goto w
R:
	E = 0
	cs = m.G1
	if cs == 2 {
		goto T
	}
	f = e
	aQ = E
	aR = E
	ai = E
U:
	cB = m.G1
	if cB == 2 {
		goto V
	}
	aj = E
W:
	cI = m.G1
	if cI == 0 {
		goto X
	}
	G = aQ
	ak = aR
Y:
	cK = m.G1
	if G != 0 {
		goto Z
	}
	aU = 1
aa:
	al = 0
	cL = m.G1
	if base.B2i32(cL == al)|base.B2i32(aj == al) != 0 {
		goto ab
	}
	aV = al
ac:
	if aV != 0 {
		goto ad
	}
	am = ak
ae:
	cO = m.G1
	if cO == 0 {
		goto af
	}
	H = G
	an = am
	ao = ai
ag:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(aj == 1) != 0 {
		goto ah
	}
	ap = H
ai:
	cW = m.G1
	if cW == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = 1
	c7 = m.G1
	if c7 == a4 {
		V = k
		W = l
		X = t
		Y = q
		Z = r
		aa = e
		ab = a4
		goto a
	}
	a5 = a3
	goto S
T:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 16
	cw = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(F)))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f = cx
	aQ = cA
	aR = cy
	ai = cz
	goto U
g:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a2
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a1
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a3 = 0
	goto f
V:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aj = cH
	goto W
X:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = 127
	aT = int32(uint32(cJ)>>22) & aS
	G = base.B2i32(aT != aS)
	ak = aT
	goto Y
Z:
	aU = cK
	goto aa
ab:
	aV = aU
	goto ac
ad:
	m.StepsLeft = b - 1
	cM = Fn1919(m, f)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aZ = G
		a0 = ak
		a1 = ai
		a2 = 0
		goto g
	}
	am = cM
	goto ae
af:
	aW = f + 16
	m.StepsLeft = b - 1
	cP = Fn1926(m, am)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cR&32 != 0 {
		goto ak
	}
	aX = aW
al:
	H = aX
	an = cP
	ao = cQ
	goto ag
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cS
	goto al
ah:
	m.StepsLeft = b - 1
	cU = Fn5894(m, H, ao, an)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cV = m.G1
	if cV == aY {
		aZ = H
		a0 = an
		a1 = ao
		a2 = aY
		goto g
	}
	ap = cU
	goto ai
aj:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cX&-3145729 | ap
	a3 = ap
	goto f
x:
	c9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+100)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+1)))
	aq = db & 1
	goto y
z:
	if aq == 0 {
		goto am
	}
an:
	i = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	bb = 8
	d = *(*int32)(unsafe.Add(a, uint32(l+bb)))
	J = *(*int32)(unsafe.Add(a, uint32(c+60)))
	as = *(*int32)(unsafe.Add(a, uint32(J+bb)))
	g = *(*int32)(unsafe.Add(a, uint32(c+112)))
	at = as + g<<2
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(dg) <= uint32(d) {
		goto ao
	}
	bg = g - 8
	if uint32(g) < uint32(bg) {
		goto ap
	}
	bh = bg
aq:
	N = at - 4
	au = g
	bi = at
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au) <= uint32(bh) {
		ax = N
		ay = bi
		goto c
	}
	av = au - 1
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	bj = N - 4
	if uint32(d) < uint32(aw) {
		N = bj
		au = av
		bi = aw
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = av
	y = bj
	z = av + i
	A = aw
b:
	dl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	n = *(*int32)(unsafe.Add(a, uint32(dl+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if n == 0 {
		goto h
	}
	if n&3 != 0 {
		goto h
	}
	if bo&31 == 5 {
		bq = n
		goto as
	}
h:
	if bo&8192 != 0 {
		goto at
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n+20)))
	bp = dm
au:
	dn = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = dn
as:
	T = bq
	aB = y
	U = z
	aC = A
	aD = i
	goto A
am:
	dd = m.G0
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	if a7 != 0 {
		ar = a7
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dd-16)+12)) = a8
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	if ba == a9 {
		ar = a9
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	ar = de
i:
	df = *(*int32)(unsafe.Add(a, uint32(ar+316)))
	if df&-3 == 0 {
		bs = e
		goto F
	}
	goto an
c:
	bk = 8
	O = s + bk
	di = *(*int32)(unsafe.Add(a, uint32(J)))
	bl = *(*int32)(unsafe.Add(a, uint32(J+bk)))
	P = 0
	az = di - 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(uint32(az-P)>>1) + P
	R = *(*int32)(unsafe.Add(a, uint32(bl+Q<<2)))
	if d == R {
		goto aw
	}
	dj = base.B2i32(uint32(R) < uint32(d))
	if uint32(R) < uint32(d) {
		goto ax
	}
	S = P
ay:
	if uint32(R) < uint32(d) {
		goto az
	}
	aA = Q - 1
aA:
	if uint32(S) <= uint32(aA) {
		P = S
		az = aA
		goto av
	}
	bm = S - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bm + i
	dk = *(*int32)(unsafe.Add(a, uint32(bl+bm<<2)))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = d - dk
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = bn - i
	y = ax
	z = bn
	A = ay
	goto b
ao:
	u = g + 1
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(u) < uint32(K) {
		goto aC
	}
aD:
	y = u
	z = g + i
	A = K
	goto b
aE:
	bc = g + 9
	if uint32(bc) < uint32(K) {
		goto aF
	}
	L = K
aG:
	if uint32(L) <= uint32(u) {
		ax = u
		ay = L
		goto c
	}
	v = as + g<<2 + 4
	w = g
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(d) < uint32(x) {
		goto aI
	}
	if x == d {
		goto aJ
	}
	be = v + 4
	bf = w + 1
	if L-1 != bf {
		v = be
		w = bf
		goto aH
	}
	ax = be
	ay = x
	goto c
aC:
	dh = *(*int32)(unsafe.Add(a, uint32(as+u<<2)))
	if uint32(dh) <= uint32(d) {
		goto aE
	}
	goto aD
aF:
	L = bc
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = w
	y = v
	z = w + i
	A = x
	goto b
aJ:
	bd = w + 1
	*(*int32)(unsafe.Add(a, uint32(c+112))) = bd
	y = v
	z = bd + i
	A = x
	goto b
ap:
	bh = 0
	goto aq
aw:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = i + Q
	goto aB
ax:
	S = Q + 1
	goto ay
az:
	aA = az
	goto aA
at:
	bp = n + 12
	goto au
B:
	m.StepsLeft = b - 1
	dp = Fn5945(m, e, T, U)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		V = T
		W = aB
		X = U
		Y = aC
		Z = aD
		aa = e
		ab = 2
		goto a
	}
	aE = dp
	goto C
D:
	m.StepsLeft = b - 1
	ds = Fn5012(m, aE)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		V = aE
		W = aB
		X = U
		Y = aC
		Z = aD
		aa = e
		ab = 3
		goto a
	}
	br = ds
	goto E
G:
	m.G0 = s + 16
	m.StepsLeft = b
	return bs
}
func Fn3899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bR, bS, bT, bU, bV, r, bW, bX, bY, bZ, b0, b1, b2, b3, u int32
	var z, Z, A, aF, aG, aH, aI, b4, b5, b6, b7, b8, b9, ca, d, cb int32
	var cc, cd, ce, cf, e, n, p, D, cg, aJ, ch, ci, cj, ck, cl, cm int32
	var cn, K, co, cp, cq, cr, cs, ct, cu, cv, aK, aL, cw, cx, aM, cy int32
	var cz, cA, cB, cC, cD, aN, cE, cF, cG, cH, cI, aO, cJ, c, cK, cL int32
	var aP, cM, cN, aa, cO, cP, cQ, cR, cS, ab, cT, cU, cV, E, aQ, aR int32
	var cW, cX, cY, cZ, c0, c1, c2, aS, c3, c4, c5, ac, ad, c6, aT, aU int32
	var c7, c8, aV, c9, da, db, dc, dd, de, df, ae, dg, dh, di, aW, dj int32
	var F, dk, aX, aY, aZ, dl, a0, a1, af, o, dm, dn, do, a2, dp, L int32
	var dq, a3, a4, dr, ag, ds, dt, du, dv, dw, ah, dx, dy, dz, G, a5 int32
	var a6, dA, dB, dC, dD, dE, dF, dG, a7, dH, a8, dI, N, O, dJ, a9 int32
	var ai, dK, dL, v, dM, aj, ba, dN, bb, bc, dO, dP, dQ, dR, dS, dT int32
	var ak, dU, dV, dW, bd, dX, be, al, q, dY, dZ, d0, bf, d1, P, d2 int32
	var bg, bh, d3, am, d4, d5, d6, d7, d8, an, d9, ea, eb, H, bi, bj int32
	var ec, ed, ee, ef, eg, eh, ei, bk, ej, bl, ek, Q, R, el, bm, ao int32
	var em, en, w, eo, ap, bn, ep, bo, bp, eq, er, es, et, eu, ev, aq int32
	var ew, ex, ey, bq, ez, br, ar, s, eA, eB, eC, bs, eD, S, eE, bt int32
	var bu, eF, as, eG, eH, eI, eJ, eK, at, eL, eM, eN, I, bv, bw, eO int32
	var eP, eQ, eR, eS, eT, eU, bx, eV, by, eW, T, U, eX, bz, au, eY int32
	var eZ, x, e0, av, bA, e1, bB, bC, e2, e3, e4, e5, e6, e7, aw, e8 int32
	var e9, fa, bD, fb, bE, ax, B, fc, fd, fe, bF, ff, V, fg, bG, W int32
	var fh, fi, fj, bH, fk, ay, fl, az, fm, fn, fo, fp, fq, aA, fr, fs int32
	var ft, J, bI, bJ, fu, fv, fw, fx, fy, fz, fA, bK, fB, bL, fC, X int32
	var Y, fD, bM, aB, fE, fF, y, fG, aC, bN, fH, bO, bP, fI, fJ, fK int32
	var fL, fM, fN, aD, fO, fP, fQ, bQ, fR, aE, fS, fT, fU, fV, f, g int32
	var h, i, j, k, l, fW, fX, fY, fZ, f0, f1, t, f2, f3, f4 int32
	_, _ = cL, fT
	C = 0
	bR = m.G1
	if bR == 2 {
		goto h
	}
	u = l0
	z = l1
	Z = l2
	A = l3
	aF = C
	aG = C
	aH = C
	aI = C
i:
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	d = C
k:
	cb = m.G1
	if cb == 0 {
		goto l
	}
	e = aF
	n = aG
	p = aH
	D = aI
m:
	cg = m.G1
	aJ = 0
	if base.B2i32(cg == aJ)|base.B2i32(d == aJ) != 0 {
		goto n
	}
	c = u
o:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
	F = A
s:
	dk = m.G1
	if dk == 0 {
		goto t
	}
	af = z
	o = F
u:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 3) != 0 {
		goto v
	}
	a2 = af
w:
	dp = m.G1
	if dp != 0 {
		goto x
	}
	L = base.B2i32(p+1073741824 < 0)
y:
	dq = m.G1
	if L|dq == 0 {
		goto z
	}
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 4) != 0 {
		goto A
	}
	be = p
B:
	al = L
	q = be
C:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 5) != 0 {
		goto D
	}
	bf = al
E:
	d1 = m.G1
	if d1 != 0 {
		goto F
	}
	P = base.B2i32(n+1073741824 < 0)
G:
	d2 = m.G1
	if P|d2 == 0 {
		goto H
	}
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 6) != 0 {
		goto I
	}
	br = n
J:
	ar = P
	s = br
K:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 7) != 0 {
		goto L
	}
	bs = ar
M:
	eD = m.G1
	if eD != 0 {
		goto N
	}
	S = base.B2i32(e+1073741824 < 0)
O:
	eE = m.G1
	if S|eE == 0 {
		goto P
	}
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 8) != 0 {
		goto Q
	}
	bE = e
R:
	ax = S
	B = bE
S:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 9) != 0 {
		goto T
	}
	bF = ax
U:
	ff = m.G1
	if ff != 0 {
		goto V
	}
	V = base.B2i32(D+1073741824 < 0)
W:
	fg = m.G1
	if fg == 0 {
		goto X
	}
	W = V
Y:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 10) != 0 {
		goto Z
	}
	bH = W
aa:
	fk = m.G1
	if fk == 0 {
		goto ab
	}
	ay = bH
ac:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 11) != 0 {
		goto ad
	}
	aE = ay
ae:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 12) != 0 {
		goto af
	}
ag:
	fV = m.G1
	if fV == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 32
	bV = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	u = bW
	z = b3
	Z = bX
	A = bY
	aF = bZ
	aG = b0
	aH = b1
	aI = b2
	goto i
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = l
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = D
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 32
	m.StepsLeft = b
	return 0
j:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	d = ca
	goto k
l:
	cc = *(*int32)(unsafe.Add(a, uint32(u+12)))
	cd = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	cf = *(*int32)(unsafe.Add(a, uint32(u+8)))
	e = cf
	n = cd
	p = ce
	D = cc
	goto m
n:
	ch = m.G1
	if ch == 2 {
		goto ai
	}
	K = 6
aj:
	co = m.G1
	cp = m.G1
	if cp == 2 {
		goto ak
	}
	aK = 0
al:
	if base.B2i32(co == 0)|base.B2i32(aK == 0) != 0 {
		goto am
	}
	aM = K
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cJ = m.G1
	if cJ == 1 {
		f = u
		g = z
		h = A
		i = e
		j = n
		k = p
		l = 0
		goto a
	}
	c = aO
	goto o
ai:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	K = cn
	goto aj
ap:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aL
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aN
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = K
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + aN
	aO = 0
	goto b
ak:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aK = cv
	goto al
am:
	aL = 0
	m.StepsLeft = b - 1
	cw = Fn1414(m, aL, K)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ap
	}
	aM = cw
	goto an
ao:
	aO = aM
	goto b
p:
	m.StepsLeft = b - 1
	cL = Fn3127(m, Z, A, c)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cM = m.G1
	if cM == aP {
		f = c
		g = z
		h = A
		i = e
		j = n
		k = p
		l = aP
		goto a
	}
	goto q
r:
	aa = 0
	cO = m.G1
	if cO == 2 {
		goto aq
	}
	E = z
	aQ = aa
	aR = aa
ar:
	cW = m.G1
	if cW == 2 {
		goto as
	}
	aS = aa
at:
	c3 = m.G1
	if c3 == 0 {
		goto au
	}
	ac = aQ
	ad = aR
av:
	c6 = m.G1
	aT = 0
	if base.B2i32(c6 == aT)|base.B2i32(aS == aT) != 0 {
		goto aw
	}
	aV = E
ax:
	c9 = m.G1
	if c9 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dj = m.G1
	if dj == 1 {
		f = c
		g = z
		h = A
		i = e
		j = n
		k = p
		l = 2
		goto a
	}
	F = aW
	goto s
aq:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	E = cT
	aQ = cV
	aR = cU
	goto ar
az:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aU
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ac
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	aW = 0
	goto c
as:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aS = c2
	goto at
au:
	m.StepsLeft = b - 1
	c4 = Fn8202(m, E)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, _consts[59]))
	ac = c4
	ad = c5
	goto av
aw:
	aU = 0
	m.StepsLeft = b - 1
	c7 = Fn6291(m, E, ac, ad, aU)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto az
	}
	aV = c7
	goto ax
ay:
	aW = aV
	goto c
t:
	aX = 0
	aY = base.B2i32(F&1 == aX)
	if aY == aX {
		goto aA
	}
	m.StepsLeft = b - 1
	dl = Fn6298(m, F)
	a = m.M
	b = m.StepsLeft
	a0 = aY
	a1 = dl
aB:
	af = a0
	o = a1
	goto u
aA:
	aZ = F << 8
	a0 = aZ
	a1 = aZ | 14
	goto aB
v:
	m.StepsLeft = b - 1
	dn = Fn1428(m, c, o)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		f = c
		g = af
		h = o
		i = e
		j = n
		k = p
		l = 3
		goto a
	}
	a2 = dn
	goto w
x:
	L = a2
	goto y
z:
	a3 = 1
	a4 = p << (uint(a3) % 32)
	al = a4
	q = a4 | a3
	goto C
A:
	ag = 0
	ds = m.G1
	if ds == 2 {
		goto aC
	}
	G = p
	a5 = ag
	a6 = ag
aD:
	dA = m.G1
	if dA == 2 {
		goto aE
	}
	a7 = ag
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
	N = a5
	O = a6
aH:
	dJ = m.G1
	a9 = 0
	if base.B2i32(dJ == a9)|base.B2i32(a7 == a9) != 0 {
		goto aI
	}
	v = N
aJ:
	dM = m.G1
	if dM == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dX = m.G1
	if dX == 1 {
		f = c
		g = L
		h = o
		i = e
		j = n
		k = p
		l = 4
		goto a
	}
	be = bd
	goto B
aC:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ah)))
	dy = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	G = dx
	a5 = dy
	a6 = dz
	goto aD
aL:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = G
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = O
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	bd = 0
	goto d
aE:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	a7 = dG
	goto aF
aG:
	a8 = G >> 31
	dI = *(*int32)(unsafe.Add(a, _consts[28]))
	N = dI
	O = a8 ^ G - a8
	goto aH
aI:
	ai = 1
	m.StepsLeft = b - 1
	dK = Fn1604(m, N, ai, ai)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == ai {
		goto aL
	}
	v = dK
	goto aJ
aK:
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if aj&16384 != 0 {
		goto aM
	}
	dN = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = O
	bb = aj
	bc = 1
aN:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = bc
	if G < 0 {
		goto aO
	}
aP:
	bd = v
	goto d
aM:
	ba = aj&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	bb = ba
	bc = O
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(v))) = bb & -8193
	goto aP
D:
	m.StepsLeft = b - 1
	dZ = Fn1428(m, c, q)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		f = c
		g = al
		h = o
		i = e
		j = n
		k = q
		l = 5
		goto a
	}
	bf = dZ
	goto E
F:
	P = bf
	goto G
H:
	bg = 1
	bh = n << (uint(bg) % 32)
	ar = bh
	s = bh | bg
	goto K
I:
	am = 0
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	H = n
	bi = am
	bj = am
aR:
	ec = m.G1
	if ec == 2 {
		goto aS
	}
	bk = am
aT:
	ej = m.G1
	if ej == 0 {
		goto aU
	}
	Q = bi
	R = bj
aV:
	el = m.G1
	bm = 0
	if base.B2i32(el == bm)|base.B2i32(bk == bm) != 0 {
		goto aW
	}
	w = Q
aX:
	eo = m.G1
	if eo == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ez = m.G1
	if ez == 1 {
		f = c
		g = P
		h = o
		i = e
		j = n
		k = q
		l = 6
		goto a
	}
	br = bq
	goto J
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(an)))
	ea = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(an)+8))
	H = d9
	bi = ea
	bj = eb
	goto aR
aZ:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = H
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = R
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 12
	bq = 0
	goto e
aS:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bk = ei
	goto aT
aU:
	bl = H >> 31
	ek = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = ek
	R = bl ^ H - bl
	goto aV
aW:
	ao = 1
	m.StepsLeft = b - 1
	em = Fn1604(m, Q, ao, ao)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == ao {
		goto aZ
	}
	w = em
	goto aX
aY:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap&16384 != 0 {
		goto a0
	}
	ep = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = R
	bo = ap
	bp = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = bp
	if H < 0 {
		goto a2
	}
a3:
	bq = w
	goto e
a0:
	bn = ap&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	bo = bn
	bp = R
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(w))) = bo & -8193
	goto a3
L:
	m.StepsLeft = b - 1
	eB = Fn1428(m, c, s)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		f = c
		g = ar
		h = o
		i = e
		j = s
		k = q
		l = 7
		goto a
	}
	bs = eB
	goto M
N:
	S = bs
	goto O
P:
	bt = 1
	bu = e << (uint(bt) % 32)
	ax = bu
	B = bu | bt
	goto S
Q:
	as = 0
	eG = m.G1
	if eG == 2 {
		goto a4
	}
	I = e
	bv = as
	bw = as
a5:
	eO = m.G1
	if eO == 2 {
		goto a6
	}
	bx = as
a7:
	eV = m.G1
	if eV == 0 {
		goto a8
	}
	T = bv
	U = bw
a9:
	eX = m.G1
	bz = 0
	if base.B2i32(eX == bz)|base.B2i32(bx == bz) != 0 {
		goto ba
	}
	x = T
bb:
	e0 = m.G1
	if e0 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fb = m.G1
	if fb == 1 {
		f = c
		g = S
		h = o
		i = e
		j = s
		k = q
		l = 8
		goto a
	}
	bE = bD
	goto R
a4:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 12
	eK = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(at)))
	eM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(at)+8))
	I = eL
	bv = eM
	bw = eN
	goto a5
bd:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = U
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 12
	bD = 0
	goto f
a6:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bx = eU
	goto a7
a8:
	by = I >> 31
	eW = *(*int32)(unsafe.Add(a, _consts[28]))
	T = eW
	U = by ^ I - by
	goto a9
ba:
	au = 1
	m.StepsLeft = b - 1
	eY = Fn1604(m, T, au, au)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == au {
		goto bd
	}
	x = eY
	goto bb
bc:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av&16384 != 0 {
		goto be
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = U
	bB = av
	bC = 1
bf:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = bC
	if I < 0 {
		goto bg
	}
bh:
	bD = x
	goto f
be:
	bA = av&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	bB = bA
	bC = U
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(x))) = bB & -8193
	goto bh
T:
	m.StepsLeft = b - 1
	fd = Fn1428(m, c, B)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		f = c
		g = ax
		h = o
		i = B
		j = s
		k = q
		l = 9
		goto a
	}
	bF = fd
	goto U
V:
	V = bF
	goto W
X:
	if V != 0 {
		ay = V
		goto ac
	}
	bG = 1
	W = D<<(uint(bG)%32) | bG
	goto Y
Z:
	m.StepsLeft = b - 1
	fi = Fn1428(m, c, W)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		f = c
		g = W
		h = o
		i = B
		j = s
		k = q
		l = 10
		goto a
	}
	bH = fi
	goto aa
ab:
	m.StepsLeft = b
	return c
ad:
	az = 0
	fm = m.G1
	if fm == 2 {
		goto bi
	}
	J = D
	bI = az
	bJ = az
bj:
	fu = m.G1
	if fu == 2 {
		goto bk
	}
	bK = az
bl:
	fB = m.G1
	if fB == 0 {
		goto bm
	}
	X = bI
	Y = bJ
bn:
	fD = m.G1
	bM = 0
	if base.B2i32(fD == bM)|base.B2i32(bK == bM) != 0 {
		goto bo
	}
	y = X
bp:
	fG = m.G1
	if fG == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fR = m.G1
	if fR == 1 {
		f = c
		g = ay
		h = o
		i = B
		j = s
		k = q
		l = 11
		goto a
	}
	aE = bQ
	goto ae
bi:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(aA)))
	fs = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	J = fr
	bI = fs
	bJ = ft
	goto bj
br:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = J
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = Y
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 12
	bQ = 0
	goto g
bk:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bK = fA
	goto bl
bm:
	bL = J >> 31
	fC = *(*int32)(unsafe.Add(a, _consts[28]))
	X = fC
	Y = bL ^ J - bL
	goto bn
bo:
	aB = 1
	m.StepsLeft = b - 1
	fE = Fn1604(m, X, aB, aB)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == aB {
		goto br
	}
	y = fE
	goto bp
bq:
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if aC&16384 != 0 {
		goto bs
	}
	fH = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = Y
	bO = aC
	bP = 1
bt:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = bP
	if J < 0 {
		goto bu
	}
bv:
	bQ = y
	goto g
bs:
	bN = aC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	bO = bN
	bP = Y
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(y))) = bO & -8193
	goto bv
af:
	m.StepsLeft = b - 1
	fT = Fn1428(m, c, aE)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		f = c
		g = aE
		h = o
		i = B
		j = s
		k = q
		l = 12
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b
	return c
}
func Fn4226(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, b7, b8, f, b9, ca, aF, cb, cc, dl, i, N, dm, aG, dn, cd int32
	var aH, aI, ce, do, n, dp, dq, O, dr, ds, aJ, dt, cf, aK, aL, cg int32
	var du, o, dv, dw, P, dx, dy, aM, ch, Q, dz, aN, dA, ci, aO, aP int32
	var cj, dB, p, dC, dD, R, dE, dF, aQ, dG, ck, aR, aS, cl, dH, q int32
	var dI, dJ, S, dK, dL, e, cm, g, cn, co, cp, aT, cq, cr, dM, j int32
	var k, T, dN, aU, dO, cs, aV, aW, ct, dP, r, dQ, dR, U, dS, dT int32
	var aX, dU, cu, aY, aZ, cv, dV, s, dW, dX, V, dY, dZ, a0, d0, cw int32
	var a1, a2, cx, d1, t, d2, d3, W, d4, d5, a3, cy, X, d6, a4, d7 int32
	var cz, a5, a6, cA, d8, u, d9, ea, Y, eb, ec, a7, ed, cB, a8, a9 int32
	var cC, ee, v, ef, eg, Z, eh, cD, aa, cE, ba, cF, ei, d, ej, bb int32
	var ab, ek, bc, el, cG, bd, be, cH, em, w, en, eo, ac, ep, bf, ad int32
	var eq, bg, er, cI, bh, bi, cJ, es, x, et, eu, ae, ev, bj, af, ew int32
	var bk, ex, cK, bl, bm, cL, ey, y, ez, eA, ag, eB, bn, ah, eC, bo int32
	var eD, cM, bp, bq, cN, eE, z, eF, eG, ai, eH, br, aj, eI, bs, eJ int32
	var cO, bt, bu, cP, eK, A, eL, eM, ak, eN, bv, al, eO, bw, eP, cQ int32
	var bx, by, cR, eQ, B, eR, eS, am, eT, bz, an, eU, bA, eV, cS, bB int32
	var bC, cT, eW, C, eX, eY, ao, eZ, bD, ap, e0, bE, e1, cU, bF, bG int32
	var cV, e2, D, e3, e4, aq, e5, bH, ar, e6, bI, e7, cW, bJ, bK, cX int32
	var e8, E, e9, fa, as, fb, fc, fd, fe, ff, cY, at, fg, bL, fh, cZ int32
	var bM, bN, c0, fi, F, fj, fk, au, fl, c, fm, bO, fn, c1, bP, bQ int32
	var c2, fo, G, fp, fq, av, fr, c3, c4, fs, aw, c5, ft, h, c6, ax int32
	var fu, bR, fv, c7, bS, bT, c8, fw, H, fx, fy, ay, fz, bU, fA, bV int32
	var fB, c9, bW, bX, da, fC, I, fD, fE, az, fF, fG, db, dc, aA, fH int32
	var bY, fI, dd, bZ, b0, de, fJ, J, fK, fL, aB, fM, df, l, dg, fN int32
	var b1, fO, dh, b2, b3, di, fP, K, fQ, fR, aC, fS, fT, b4, fU, dj int32
	var b5, b6, dk, fV, L, fW, fX, aD, fY int32
	aE = 0
	if l0 == aE {
		goto aa
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b7 == 0 {
		goto aa
	}
	b8 = l0 + 12
	f = *(*int32)(unsafe.Add(a, uint32(b8)))
	if f != 0 {
		goto ab
	}
	e = b7
ac:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b8))) = cm
	g = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if g != 0 {
		goto ad
	}
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if cD != 0 {
		goto af
	}
	aw = cm
ag:
	c5 = e + 4
	ft = *(*int32)(unsafe.Add(a, uint32(c5)))
	if ft != aw {
		goto ah
	}
	db = aw
ai:
	dc = 16
	aA = *(*int32)(unsafe.Add(a, uint32(db+dc)))
	fH = m.G0
	bY = fH - dc
	m.G0 = bY
	if aA == 0 {
		goto B
	}
	fI = *(*int32)(unsafe.Add(a, _consts[34]))
	if fI != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn8210(m, aA)
	a = m.M
	b = m.StepsLeft
B:
	m.G0 = bY + 16
	df = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if df != 0 {
		goto ak
	}
al:
	fT = m.G0
	b4 = fT - 16
	m.G0 = b4
	if e == 0 {
		goto C
	}
	fU = *(*int32)(unsafe.Add(a, _consts[34]))
	if fU != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn8210(m, e)
	a = m.M
	b = m.StepsLeft
C:
	m.G0 = b4 + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
aa:
	m.StepsLeft = b
	return
ab:
	b9 = f + 8
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 0 < ca {
		goto an
	}
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dz = m.G0
	aN = dz - 16
	m.G0 = aN
	if Q == 0 {
		goto D
	}
	dA = *(*int32)(unsafe.Add(a, _consts[34]))
	if dA != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn8210(m, Q)
	a = m.M
	b = m.StepsLeft
D:
	m.G0 = aN + 16
	dF = m.G0
	aQ = dF - 16
	m.G0 = aQ
	if f == 0 {
		goto E
	}
	dG = *(*int32)(unsafe.Add(a, _consts[34]))
	if dG != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn8210(m, f)
	a = m.M
	b = m.StepsLeft
E:
	m.G0 = aQ + 16
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = dL
	goto ac
an:
	aF = aE
	cb = aE
	cc = ca
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	i = *(*int32)(unsafe.Add(a, uint32(dl+aF)))
	if i != 0 {
		goto as
	}
	aM = cc
at:
	ch = cb + 1
	if ch < aM {
		aF = aF + 4
		cb = ch
		cc = aM
		goto ar
	}
	goto ao
as:
	N = *(*int32)(unsafe.Add(a, uint32(i+12)))
	dm = m.G0
	aG = dm - 16
	m.G0 = aG
	if N == 0 {
		goto F
	}
	dn = *(*int32)(unsafe.Add(a, _consts[34]))
	if dn != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn8210(m, N)
	a = m.M
	b = m.StepsLeft
F:
	m.G0 = aG + 16
	ds = m.G0
	aJ = ds - 16
	m.G0 = aJ
	if i == 0 {
		goto G
	}
	dt = *(*int32)(unsafe.Add(a, _consts[34]))
	if dt != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn8210(m, i)
	a = m.M
	b = m.StepsLeft
G:
	m.G0 = aJ + 16
	dy = *(*int32)(unsafe.Add(a, uint32(b9)))
	aM = dy
	goto at
au:
	cd = *(*int32)(unsafe.Add(a, _consts[16]))
	if cd == 0 {
		goto aw
	}
	n = cd
ax:
	if n == 0 {
		O = n
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, _consts[20]))
	if dp != 0 {
		O = n
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dq, N)
	a = m.M
	b = m.StepsLeft
	goto F
c:
	m.StepsLeft = b - 1
	dr = Fn2800(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dr, N)
	a = m.M
	b = m.StepsLeft
	goto F
aw:
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	aI = 0
	if aH == aI {
		O = aI
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if ce == 0 {
		O = aI
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	n = do
	goto ax
av:
	cf = *(*int32)(unsafe.Add(a, _consts[16]))
	if cf == 0 {
		goto ay
	}
	o = cf
az:
	if o == 0 {
		P = o
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, _consts[20]))
	if dv != 0 {
		P = o
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dw, i)
	a = m.M
	b = m.StepsLeft
	goto G
d:
	m.StepsLeft = b - 1
	dx = Fn2800(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dx, i)
	a = m.M
	b = m.StepsLeft
	goto G
ay:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aK
	aL = 0
	if aK == aL {
		P = aL
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	if cg == 0 {
		P = aL
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	o = du
	goto az
ap:
	ci = *(*int32)(unsafe.Add(a, _consts[16]))
	if ci == 0 {
		goto aA
	}
	p = ci
aB:
	if p == 0 {
		R = p
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, _consts[20]))
	if dC != 0 {
		R = p
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dD, Q)
	a = m.M
	b = m.StepsLeft
	goto D
e:
	m.StepsLeft = b - 1
	dE = Fn2800(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dE, Q)
	a = m.M
	b = m.StepsLeft
	goto D
aA:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aO
	aP = 0
	if aO == aP {
		R = aP
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	if cj == 0 {
		R = aP
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	p = dB
	goto aB
aq:
	ck = *(*int32)(unsafe.Add(a, _consts[16]))
	if ck == 0 {
		goto aC
	}
	q = ck
aD:
	if q == 0 {
		S = q
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, _consts[20]))
	if dI != 0 {
		S = q
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dJ, f)
	a = m.M
	b = m.StepsLeft
	goto E
f:
	m.StepsLeft = b - 1
	dK = Fn2800(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dK, f)
	a = m.M
	b = m.StepsLeft
	goto E
aC:
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aR
	aS = 0
	if aR == aS {
		S = aS
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	if cl == 0 {
		S = aS
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	q = dH
	goto aD
ad:
	cn = g + 8
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 0 < co {
		goto aE
	}
aF:
	X = *(*int32)(unsafe.Add(a, uint32(g+4)))
	d6 = m.G0
	a4 = d6 - 16
	m.G0 = a4
	if X == 0 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[34]))
	if d7 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn8210(m, X)
	a = m.M
	b = m.StepsLeft
H:
	m.G0 = a4 + 16
	ec = m.G0
	a7 = ec - 16
	m.G0 = a7
	if g == 0 {
		goto I
	}
	ed = *(*int32)(unsafe.Add(a, _consts[34]))
	if ed != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn8210(m, g)
	a = m.M
	b = m.StepsLeft
I:
	m.G0 = a7 + 16
	goto ae
aE:
	cp = 0
	aT = cp
	cq = co
	cr = cp
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	j = *(*int32)(unsafe.Add(a, uint32(dM+aT)))
	if j != 0 {
		goto aJ
	}
	a3 = cq
aK:
	cy = cr + 1
	if cy < a3 {
		aT = aT + 4
		cq = a3
		cr = cy
		goto aI
	}
	goto aF
aJ:
	k = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if k != 0 {
		goto aL
	}
aM:
	dZ = m.G0
	a0 = dZ - 16
	m.G0 = a0
	if j == 0 {
		goto J
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[34]))
	if d0 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn8210(m, j)
	a = m.M
	b = m.StepsLeft
J:
	m.G0 = a0 + 16
	d5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	a3 = d5
	goto aK
aL:
	T = *(*int32)(unsafe.Add(a, uint32(k+12)))
	dN = m.G0
	aU = dN - 16
	m.G0 = aU
	if T == 0 {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, _consts[34]))
	if dO != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn8210(m, T)
	a = m.M
	b = m.StepsLeft
K:
	m.G0 = aU + 16
	dT = m.G0
	aX = dT - 16
	m.G0 = aX
	if k == 0 {
		goto L
	}
	dU = *(*int32)(unsafe.Add(a, _consts[34]))
	if dU != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn8210(m, k)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = aX + 16
	goto aM
aO:
	cs = *(*int32)(unsafe.Add(a, _consts[16]))
	if cs == 0 {
		goto aQ
	}
	r = cs
aR:
	if r == 0 {
		U = r
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[20]))
	if dQ != 0 {
		U = r
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dR, T)
	a = m.M
	b = m.StepsLeft
	goto K
g:
	m.StepsLeft = b - 1
	dS = Fn2800(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dS, T)
	a = m.M
	b = m.StepsLeft
	goto K
aQ:
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	aW = 0
	if aV == aW {
		U = aW
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	if ct == 0 {
		U = aW
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ct+12)))
	r = dP
	goto aR
aP:
	cu = *(*int32)(unsafe.Add(a, _consts[16]))
	if cu == 0 {
		goto aS
	}
	s = cu
aT:
	if s == 0 {
		V = s
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, _consts[20]))
	if dW != 0 {
		V = s
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dX, k)
	a = m.M
	b = m.StepsLeft
	goto L
h:
	m.StepsLeft = b - 1
	dY = Fn2800(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dY, k)
	a = m.M
	b = m.StepsLeft
	goto L
aS:
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aY
	aZ = 0
	if aY == aZ {
		V = aZ
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if cv == 0 {
		V = aZ
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	s = dV
	goto aT
aN:
	cw = *(*int32)(unsafe.Add(a, _consts[16]))
	if cw == 0 {
		goto aU
	}
	t = cw
aV:
	if t == 0 {
		W = t
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[20]))
	if d2 != 0 {
		W = t
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(t+328)))
	m.StepsLeft = b - 1
	Fn2890(m, d3, j)
	a = m.M
	b = m.StepsLeft
	goto J
i:
	m.StepsLeft = b - 1
	d4 = Fn2800(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, d4, j)
	a = m.M
	b = m.StepsLeft
	goto J
aU:
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	a2 = 0
	if a1 == a2 {
		W = a2
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if cx == 0 {
		W = a2
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(cx+12)))
	t = d1
	goto aV
aG:
	cz = *(*int32)(unsafe.Add(a, _consts[16]))
	if cz == 0 {
		goto aW
	}
	u = cz
aX:
	if u == 0 {
		Y = u
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[20]))
	if d9 != 0 {
		Y = u
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u+328)))
	m.StepsLeft = b - 1
	Fn2890(m, ea, X)
	a = m.M
	b = m.StepsLeft
	goto H
j:
	m.StepsLeft = b - 1
	eb = Fn2800(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, eb, X)
	a = m.M
	b = m.StepsLeft
	goto H
aW:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = a5
	a6 = 0
	if a5 == a6 {
		Y = a6
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	if cA == 0 {
		Y = a6
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cA+12)))
	u = d8
	goto aX
aH:
	cB = *(*int32)(unsafe.Add(a, _consts[16]))
	if cB == 0 {
		goto aY
	}
	v = cB
aZ:
	if v == 0 {
		Z = v
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, _consts[20]))
	if ef != 0 {
		Z = v
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eg, g)
	a = m.M
	b = m.StepsLeft
	goto I
k:
	m.StepsLeft = b - 1
	eh = Fn2800(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, eh, g)
	a = m.M
	b = m.StepsLeft
	goto I
aY:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a8
	a9 = 0
	if a8 == a9 {
		Z = a9
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	if cC == 0 {
		Z = a9
		goto k
	}
	ee = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	v = ee
	goto aZ
af:
	aa = cD
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if 0 < cE {
		goto a1
	}
a2:
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if c4 != 0 {
		aa = c4
		goto a0
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = fs
	goto ag
a1:
	ba = 0
	cF = cE
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	d = *(*int32)(unsafe.Add(a, uint32(ei+ba)))
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	switch int32(uint32(ej)>>8)&127 - 56 {
	case 0, 12:
		goto a4
	default:
	case 3:
		goto a5
	case 4:
		goto a6
	case 5:
		goto a7
	case 6:
		goto a8
	case 7:
		goto a9
	case 8:
		goto ba
	case 9:
		goto bb
	case 10:
		goto bc
	case 13:
		goto bd
	case 28:
		goto be
	case 45:
		goto bf
	case 46:
		goto bg
	case 54:
		goto bh
	}
b:
	c3 = cF - 1
	if c3 != 0 {
		ba = ba + 4
		cF = c3
		goto a3
	}
	goto a2
a:
	fm = m.G0
	bO = fm - 16
	m.G0 = bO
	if c == 0 {
		goto M
	}
	fn = *(*int32)(unsafe.Add(a, _consts[34]))
	if fn != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn8210(m, c)
	a = m.M
	b = m.StepsLeft
M:
	m.G0 = bO + 16
	goto b
be:
	cY = *(*int32)(unsafe.Add(a, uint32(d+24)))
	at = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	fg = m.G0
	bL = fg - 16
	m.G0 = bL
	if at == 0 {
		goto N
	}
	fh = *(*int32)(unsafe.Add(a, _consts[34]))
	if fh != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn8210(m, at)
	a = m.M
	b = m.StepsLeft
N:
	m.G0 = bL + 16
	c = cY
	goto a
a8:
	ff = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = ff
	goto a
a7:
	fe = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = fe
	goto a
a6:
	fd = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = fd
	goto a
a5:
	fc = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = fc
	goto a
bh:
	bH = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bH == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	e6 = m.G0
	bI = e6 - 16
	m.G0 = bI
	if ar == 0 {
		goto O
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[34]))
	if e7 != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn8210(m, ar)
	a = m.M
	b = m.StepsLeft
O:
	m.G0 = bI + 16
	c = bH
	goto a
bd:
	bD = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bD == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	e0 = m.G0
	bE = e0 - 16
	m.G0 = bE
	if ap == 0 {
		goto P
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[34]))
	if e1 != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn8210(m, ap)
	a = m.M
	b = m.StepsLeft
P:
	m.G0 = bE + 16
	c = bD
	goto a
bg:
	bz = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bz == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	eU = m.G0
	bA = eU - 16
	m.G0 = bA
	if an == 0 {
		goto Q
	}
	eV = *(*int32)(unsafe.Add(a, _consts[34]))
	if eV != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn8210(m, an)
	a = m.M
	b = m.StepsLeft
Q:
	m.G0 = bA + 16
	c = bz
	goto a
a4:
	bv = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bv == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	eO = m.G0
	bw = eO - 16
	m.G0 = bw
	if al == 0 {
		goto R
	}
	eP = *(*int32)(unsafe.Add(a, _consts[34]))
	if eP != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn8210(m, al)
	a = m.M
	b = m.StepsLeft
R:
	m.G0 = bw + 16
	c = bv
	goto a
bf:
	br = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if br == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(br+12)))
	eI = m.G0
	bs = eI - 16
	m.G0 = bs
	if aj == 0 {
		goto S
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[34]))
	if eJ != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn8210(m, aj)
	a = m.M
	b = m.StepsLeft
S:
	m.G0 = bs + 16
	c = br
	goto a
bc:
	bn = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bn == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	eC = m.G0
	bo = eC - 16
	m.G0 = bo
	if ah == 0 {
		goto T
	}
	eD = *(*int32)(unsafe.Add(a, _consts[34]))
	if eD != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn8210(m, ah)
	a = m.M
	b = m.StepsLeft
T:
	m.G0 = bo + 16
	c = bn
	goto a
bb:
	bj = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bj == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	ew = m.G0
	bk = ew - 16
	m.G0 = bk
	if af == 0 {
		goto U
	}
	ex = *(*int32)(unsafe.Add(a, _consts[34]))
	if ex != 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn8210(m, af)
	a = m.M
	b = m.StepsLeft
U:
	m.G0 = bk + 16
	c = bj
	goto a
ba:
	bf = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bf == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	eq = m.G0
	bg = eq - 16
	m.G0 = bg
	if ad == 0 {
		goto V
	}
	er = *(*int32)(unsafe.Add(a, _consts[34]))
	if er != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn8210(m, ad)
	a = m.M
	b = m.StepsLeft
V:
	m.G0 = bg + 16
	c = bf
	goto a
a9:
	bb = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bb == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ek = m.G0
	bc = ek - 16
	m.G0 = bc
	if ab == 0 {
		goto W
	}
	el = *(*int32)(unsafe.Add(a, _consts[34]))
	if el != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn8210(m, ab)
	a = m.M
	b = m.StepsLeft
W:
	m.G0 = bc + 16
	c = bb
	goto a
bs:
	cG = *(*int32)(unsafe.Add(a, _consts[16]))
	if cG == 0 {
		goto bt
	}
	w = cG
bu:
	if w == 0 {
		ac = w
		goto l
	}
	en = *(*int32)(unsafe.Add(a, _consts[20]))
	if en != 0 {
		ac = w
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eo, ab)
	a = m.M
	b = m.StepsLeft
	goto W
l:
	m.StepsLeft = b - 1
	ep = Fn2800(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, ep, ab)
	a = m.M
	b = m.StepsLeft
	goto W
bt:
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = bd
	be = 0
	if bd == be {
		ac = be
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	if cH == 0 {
		ac = be
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	w = em
	goto bu
br:
	cI = *(*int32)(unsafe.Add(a, _consts[16]))
	if cI == 0 {
		goto bv
	}
	x = cI
bw:
	if x == 0 {
		ae = x
		goto m
	}
	et = *(*int32)(unsafe.Add(a, _consts[20]))
	if et != 0 {
		ae = x
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eu, ad)
	a = m.M
	b = m.StepsLeft
	goto V
m:
	m.StepsLeft = b - 1
	ev = Fn2800(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, ev, ad)
	a = m.M
	b = m.StepsLeft
	goto V
bv:
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = bh
	bi = 0
	if bh == bi {
		ae = bi
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	if cJ == 0 {
		ae = bi
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(cJ+12)))
	x = es
	goto bw
bq:
	cK = *(*int32)(unsafe.Add(a, _consts[16]))
	if cK == 0 {
		goto bx
	}
	y = cK
by:
	if y == 0 {
		ag = y
		goto n
	}
	ez = *(*int32)(unsafe.Add(a, _consts[20]))
	if ez != 0 {
		ag = y
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(y+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eA, af)
	a = m.M
	b = m.StepsLeft
	goto U
n:
	m.StepsLeft = b - 1
	eB = Fn2800(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, eB, af)
	a = m.M
	b = m.StepsLeft
	goto U
bx:
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bl
	bm = 0
	if bl == bm {
		ag = bm
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bl+28)))
	if cL == 0 {
		ag = bm
		goto n
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	y = ey
	goto by
bp:
	cM = *(*int32)(unsafe.Add(a, _consts[16]))
	if cM == 0 {
		goto bz
	}
	z = cM
bA:
	if z == 0 {
		ai = z
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, _consts[20]))
	if eF != 0 {
		ai = z
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eG, ah)
	a = m.M
	b = m.StepsLeft
	goto T
o:
	m.StepsLeft = b - 1
	eH = Fn2800(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, eH, ah)
	a = m.M
	b = m.StepsLeft
	goto T
bz:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bp
	bq = 0
	if bp == bq {
		ai = bq
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	if cN == 0 {
		ai = bq
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	z = eE
	goto bA
bo:
	cO = *(*int32)(unsafe.Add(a, _consts[16]))
	if cO == 0 {
		goto bB
	}
	A = cO
bC:
	if A == 0 {
		ak = A
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, _consts[20]))
	if eL != 0 {
		ak = A
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eM, aj)
	a = m.M
	b = m.StepsLeft
	goto S
p:
	m.StepsLeft = b - 1
	eN = Fn2800(m, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, eN, aj)
	a = m.M
	b = m.StepsLeft
	goto S
bB:
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bt
	bu = 0
	if bt == bu {
		ak = bu
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	if cP == 0 {
		ak = bu
		goto p
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	A = eK
	goto bC
bn:
	cQ = *(*int32)(unsafe.Add(a, _consts[16]))
	if cQ == 0 {
		goto bD
	}
	B = cQ
bE:
	if B == 0 {
		am = B
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, _consts[20]))
	if eR != 0 {
		am = B
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eS, al)
	a = m.M
	b = m.StepsLeft
	goto R
q:
	m.StepsLeft = b - 1
	eT = Fn2800(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, eT, al)
	a = m.M
	b = m.StepsLeft
	goto R
bD:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bx
	by = 0
	if bx == by {
		am = by
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	if cR == 0 {
		am = by
		goto q
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cR+12)))
	B = eQ
	goto bE
bm:
	cS = *(*int32)(unsafe.Add(a, _consts[16]))
	if cS == 0 {
		goto bF
	}
	C = cS
bG:
	if C == 0 {
		ao = C
		goto r
	}
	eX = *(*int32)(unsafe.Add(a, _consts[20]))
	if eX != 0 {
		ao = C
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eY, an)
	a = m.M
	b = m.StepsLeft
	goto Q
r:
	m.StepsLeft = b - 1
	eZ = Fn2800(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, eZ, an)
	a = m.M
	b = m.StepsLeft
	goto Q
bF:
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = bB
	bC = 0
	if bB == bC {
		ao = bC
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if cT == 0 {
		ao = bC
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cT+12)))
	C = eW
	goto bG
bl:
	cU = *(*int32)(unsafe.Add(a, _consts[16]))
	if cU == 0 {
		goto bH
	}
	D = cU
bI:
	if D == 0 {
		aq = D
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e3 != 0 {
		aq = D
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn2890(m, e4, ap)
	a = m.M
	b = m.StepsLeft
	goto P
s:
	m.StepsLeft = b - 1
	e5 = Fn2800(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, e5, ap)
	a = m.M
	b = m.StepsLeft
	goto P
bH:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bF
	bG = 0
	if bF == bG {
		aq = bG
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	if cV == 0 {
		aq = bG
		goto s
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(cV+12)))
	D = e2
	goto bI
bk:
	cW = *(*int32)(unsafe.Add(a, _consts[16]))
	if cW == 0 {
		goto bJ
	}
	E = cW
bK:
	if E == 0 {
		as = E
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e9 != 0 {
		as = E
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(E+328)))
	m.StepsLeft = b - 1
	Fn2890(m, fa, ar)
	a = m.M
	b = m.StepsLeft
	goto O
t:
	m.StepsLeft = b - 1
	fb = Fn2800(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, fb, ar)
	a = m.M
	b = m.StepsLeft
	goto O
bJ:
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = bJ
	bK = 0
	if bJ == bK {
		as = bK
		goto t
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	if cX == 0 {
		as = bK
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cX+12)))
	E = e8
	goto bK
bj:
	cZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if cZ == 0 {
		goto bL
	}
	F = cZ
bM:
	if F == 0 {
		au = F
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, _consts[20]))
	if fj != 0 {
		au = F
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn2890(m, fk, at)
	a = m.M
	b = m.StepsLeft
	goto N
u:
	m.StepsLeft = b - 1
	fl = Fn2800(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, fl, at)
	a = m.M
	b = m.StepsLeft
	goto N
bL:
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bM
	bN = 0
	if bM == bN {
		au = bN
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	if c0 == 0 {
		au = bN
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c0+12)))
	F = fi
	goto bM
bi:
	c1 = *(*int32)(unsafe.Add(a, _consts[16]))
	if c1 == 0 {
		goto bN
	}
	G = c1
bO:
	if G == 0 {
		av = G
		goto v
	}
	fp = *(*int32)(unsafe.Add(a, _consts[20]))
	if fp != 0 {
		av = G
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn2890(m, fq, c)
	a = m.M
	b = m.StepsLeft
	goto M
v:
	m.StepsLeft = b - 1
	fr = Fn2800(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, fr, c)
	a = m.M
	b = m.StepsLeft
	goto M
bN:
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = bP
	bQ = 0
	if bP == bQ {
		av = bQ
		goto v
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	if c2 == 0 {
		av = bQ
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	G = fo
	goto bO
ah:
	h = aw
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = 16
	ax = *(*int32)(unsafe.Add(a, uint32(h+c6)))
	fu = m.G0
	bR = fu - c6
	m.G0 = bR
	if ax == 0 {
		goto X
	}
	fv = *(*int32)(unsafe.Add(a, _consts[34]))
	if fv != 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn8210(m, ax)
	a = m.M
	b = m.StepsLeft
X:
	m.G0 = bR + 16
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	fA = m.G0
	bV = fA - 16
	m.G0 = bV
	if h == 0 {
		goto Y
	}
	fB = *(*int32)(unsafe.Add(a, _consts[34]))
	if fB != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn8210(m, h)
	a = m.M
	b = m.StepsLeft
Y:
	m.G0 = bV + 16
	fG = *(*int32)(unsafe.Add(a, uint32(c5)))
	if bU != fG {
		h = bU
		goto bP
	}
	db = bU
	goto ai
bQ:
	c7 = *(*int32)(unsafe.Add(a, _consts[16]))
	if c7 == 0 {
		goto bS
	}
	H = c7
bT:
	if H == 0 {
		ay = H
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, _consts[20]))
	if fx != 0 {
		ay = H
		goto w
	}
	fy = *(*int32)(unsafe.Add(a, uint32(H+328)))
	m.StepsLeft = b - 1
	Fn2890(m, fy, ax)
	a = m.M
	b = m.StepsLeft
	goto X
w:
	m.StepsLeft = b - 1
	fz = Fn2800(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, fz, ax)
	a = m.M
	b = m.StepsLeft
	goto X
bS:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = bS
	bT = 0
	if bS == bT {
		ay = bT
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	if c8 == 0 {
		ay = bT
		goto w
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	H = fw
	goto bT
bR:
	c9 = *(*int32)(unsafe.Add(a, _consts[16]))
	if c9 == 0 {
		goto bU
	}
	I = c9
bV:
	if I == 0 {
		az = I
		goto x
	}
	fD = *(*int32)(unsafe.Add(a, _consts[20]))
	if fD != 0 {
		az = I
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn2890(m, fE, h)
	a = m.M
	b = m.StepsLeft
	goto Y
x:
	m.StepsLeft = b - 1
	fF = Fn2800(m, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, fF, h)
	a = m.M
	b = m.StepsLeft
	goto Y
bU:
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = bW
	bX = 0
	if bW == bX {
		az = bX
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	if da == 0 {
		az = bX
		goto x
	}
	fC = *(*int32)(unsafe.Add(a, uint32(da+12)))
	I = fC
	goto bV
aj:
	dd = *(*int32)(unsafe.Add(a, _consts[16]))
	if dd == 0 {
		goto bW
	}
	J = dd
bX:
	if J == 0 {
		aB = J
		goto y
	}
	fK = *(*int32)(unsafe.Add(a, _consts[20]))
	if fK != 0 {
		aB = J
		goto y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(J+328)))
	m.StepsLeft = b - 1
	Fn2890(m, fL, aA)
	a = m.M
	b = m.StepsLeft
	goto B
y:
	m.StepsLeft = b - 1
	fM = Fn2800(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, fM, aA)
	a = m.M
	b = m.StepsLeft
	goto B
bW:
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bZ
	b0 = 0
	if bZ == b0 {
		aB = b0
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if de == 0 {
		aB = b0
		goto y
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(de+12)))
	J = fJ
	goto bX
ak:
	l = df
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	fN = m.G0
	b1 = fN - 16
	m.G0 = b1
	if l == 0 {
		goto Z
	}
	fO = *(*int32)(unsafe.Add(a, _consts[34]))
	if fO != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn8210(m, l)
	a = m.M
	b = m.StepsLeft
Z:
	m.G0 = b1 + 16
	if dg != 0 {
		l = dg
		goto bY
	}
	goto al
bZ:
	dh = *(*int32)(unsafe.Add(a, _consts[16]))
	if dh == 0 {
		goto b0
	}
	K = dh
b1:
	if K == 0 {
		aC = K
		goto z
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[20]))
	if fQ != 0 {
		aC = K
		goto z
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K+328)))
	m.StepsLeft = b - 1
	Fn2890(m, fR, l)
	a = m.M
	b = m.StepsLeft
	goto Z
z:
	m.StepsLeft = b - 1
	fS = Fn2800(m, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, fS, l)
	a = m.M
	b = m.StepsLeft
	goto Z
b0:
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = b2
	b3 = 0
	if b2 == b3 {
		aC = b3
		goto z
	}
	di = *(*int32)(unsafe.Add(a, uint32(b2+28)))
	if di == 0 {
		aC = b3
		goto z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(di+12)))
	K = fP
	goto b1
am:
	dj = *(*int32)(unsafe.Add(a, _consts[16]))
	if dj == 0 {
		goto b2
	}
	L = dj
b3:
	if L == 0 {
		aD = L
		goto A
	}
	fW = *(*int32)(unsafe.Add(a, _consts[20]))
	if fW != 0 {
		aD = L
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(L+328)))
	m.StepsLeft = b - 1
	Fn2890(m, fX, e)
	a = m.M
	b = m.StepsLeft
	goto C
A:
	m.StepsLeft = b - 1
	fY = Fn2800(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, fY, e)
	a = m.M
	b = m.StepsLeft
	goto C
b2:
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = b5
	b6 = 0
	if b5 == b6 {
		aD = b6
		goto A
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	if dk == 0 {
		aD = b6
		goto A
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dk+12)))
	L = fV
	goto b3
}
func Fn4248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, b7, b8, b9, ca, cb, v, cc, cd, ce, cf, Q, R, aU, aV, cg int32
	var ch, ci, cj, ck, cl, cm, j, cn, co, aW, d, I, cp, aX, cq, J int32
	var S, cr, aY, ax, cs, ct, cu, cv, cw, w, cx, cy, cz, cA, cB, cC int32
	var ay, T, U, V, aZ, a0, cD, cE, cF, cG, cH, cI, cJ, az, cK, cL int32
	var aA, a1, cM, cN, cO, W, X, aB, cP, a2, a3, cQ, cR, k, cS, cT int32
	var a4, Y, Z, aC, cU, a5, a6, a7, cV, a8, a9, ba, bb, cW, bc, cX int32
	var cY, bd, be, bf, bg, cZ, c0, c1, c2, c3, c4, x, c5, c6, c7, bh int32
	var c8, e, c9, da, l, c, db, aa, dc, bi, bj, f, dd, de, bk, bl int32
	var df, aD, aE, dg, dh, bm, di, aF, dj, K, L, dk, ab, N, dl, dm int32
	var dn, do, dp, ac, dq, bn, dr, ds, aG, dt, aH, ad, du, bo, aI, dv int32
	var dw, dx, dy, dz, dA, bp, dB, ae, dC, dD, dE, dF, dG, dH, dI, aJ int32
	var dJ, bq, dK, dL, dM, br, bs, dN, bt, dO, dP, dQ, bu, dR, dS, dT int32
	var dU, dV, dW, bv, dX, dY, dZ, d0, af, ag, O, d1, bw, d2, ah, ai int32
	var d3, aK, d4, d5, d6, d7, d8, y, d9, ea, eb, ec, ed, ee, aL, aj int32
	var ak, al, bx, by, ef, eg, eh, ei, ej, ek, el, aM, em, en, aN, bz int32
	var eo, ep, eq, am, an, aO, er, bA, bB, es, et, n, eu, ev, bC, ao int32
	var ap, aP, ew, bD, bE, bF, ex, bG, bH, bI, bJ, ey, bK, ez, eA, bL int32
	var bM, bN, bO, eB, eC, eD, eE, eF, eG, z, eH, eI, eJ, bP, eK, g int32
	var eL, eM, bQ, aq, bR, eN, eO, h, eP, p, q, r, s, eQ, eR, eS int32
	var eT, eU, eV, A, eW, eX, eY int32
	var bS, eZ, e0, aQ, o, e1, B, C, e2, P, i, ar, as, bT, at, bU float64
	var bV, bW, e3, au, av, D, E, aR, bX, e4, aS, e5, aT, e6, F, bY float64
	var bZ, b0, b1, b2, b3, G, H, e7, b4, b5, t, u float64
	var b6 int64
	aw = 0
	bS = float64(0)
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	Q = l0
	R = l1
	aU = aw
	aV = aw
	aQ = bS
	o = bS
o:
	cg = m.G1
	if cg == 2 {
		goto p
	}
	j = aw
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	d = aU
	I = aV
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	J = Q
	S = R
	B = aQ
u:
	cr = m.G1
	aY = 0
	if base.B2i32(cr == aY)|base.B2i32(j == aY) != 0 {
		goto v
	}
	e = S
w:
	c9 = m.G1
	if c9 == 0 {
		goto x
	}
	l = J
	c = e
	C = B
y:
	db = m.G1
	if db != 0 {
		goto z
	}
	aa = base.B2i32(c&1 == 0)
A:
	dc = m.G1
	if dc == 0 {
		goto B
	}
	f = aa
C:
	dd = m.G1
	if dd == 0 {
		goto D
	}
	aE = l
	au = C
	av = o
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
	aF = c
G:
	dj = m.G1
	if dj == 0 {
		h = aF
		goto a
	}
	K = aE
	L = aF
	D = au
	E = av
c:
	dk = m.G1
	if dk == 0 {
		goto H
	}
	ab = K
	N = L
I:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
K:
	dn = m.G1
	if dn == 0 {
		goto L
	}
	ac = ab
M:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
	aG = N
O:
	dt = m.G1
	if dt == 0 {
		h = aG
		goto a
	}
	aH = ac
	ad = aG
	aR = D
	bX = E
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	aI = aH
	aS = bX
R:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
	b3 = aR
T:
	af = aI
	ag = ad
	O = f
	G = b3
	H = aS
d:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	ah = af
	ai = ag
V:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
	g = ai
X:
	eL = m.G1
	if eL == 0 {
		goto Y
	}
Z:
	bQ = ah
	aq = g
	bR = O
	b4 = G
	b5 = H
aa:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(j == 6) != 0 {
		goto ab
	}
ac:
	h = aq
a:
	eP = m.G1
	if eP == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 32
	cb = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eZ = *(*float64)(unsafe.Add(a, uint32(v)+12))
	e0 = *(*float64)(unsafe.Add(a, uint32(v)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Q = cc
	R = cf
	aU = cd
	aV = ce
	aQ = eZ
	o = e0
	goto o
b:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = s
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(A)+12)) = t
	*(*float64)(unsafe.Add(a, uint32(A)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = r
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 32
	m.StepsLeft = b
	return 0
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	j = cm
	goto q
r:
	co = m.G0
	aW = co - 16
	m.G0 = aW
	d = aW
	I = base.B2i32(R != 5)
	goto s
t:
	if I != 0 {
		l = Q
		c = R
		C = aQ
		goto y
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(Q+12)))
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	cq = *(*int32)(unsafe.Add(a, _consts[19]))
	J = aX
	S = cq
	B = e1
	goto u
v:
	ax = 0
	cs = m.G1
	if cs == 2 {
		goto ae
	}
	ay = J
	T = S
	U = 4
	V = 20
	aZ = ax
	a0 = ax
af:
	cD = m.G1
	if cD == 2 {
		goto ag
	}
	az = ax
ah:
	cK = m.G1
	if cK == 0 {
		goto ai
	}
	W = ay
	X = aZ
	aB = a0
aj:
	cP = m.G1
	a2 = 0
	if base.B2i32(cP == a2)|base.B2i32(az == a2) != 0 {
		goto ak
	}
	k = W
al:
	cS = m.G1
	cT = m.G1
	if cT != 0 {
		goto am
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if k&3 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y&31 != 26 {
		goto e
	}
	if Y&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y & -131078
	a6 = Y
	a7 = a4
an:
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	a8 = a6
	a9 = a7
	ba = base.B2i32(cV&64 == 0)
ao:
	if ba != 0 {
		goto ap
	}
	bb = 1
aq:
	if bb != 0 {
		goto ar
	}
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c8 = m.G1
	if c8 == 1 {
		p = J
		q = S
		r = I
		t = B
		u = o
		s = 0
		goto b
	}
	e = bh
	goto w
ae:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ay = cx
	T = cC
	U = cy
	V = cz
	aZ = cA
	a0 = cB
	goto af
h:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bg
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aB
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 24
	bh = 0
	goto g
ag:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	az = cJ
	goto ah
ai:
	cL = m.G0
	aA = cL - 16
	m.G0 = aA
	a1 = 12
	cM = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+a1)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+328)))
	W = cO
	X = aA
	aB = aA + a1
	goto aj
ak:
	a3 = 1
	m.StepsLeft = b - 1
	cQ = Fn2812(m, W, T, U, a3, V, aB)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == a3 {
		bd = W
		be = U
		bf = V
		bg = 0
		goto h
	}
	k = cQ
	goto al
am:
	a8 = U
	a9 = V
	ba = T
	goto ao
e:
	Z = int32(uint32(a4-12) >> 2)
	aC = 127
	cU = base.B2i32(uint32(Z) < uint32(aC))
	if uint32(Z) < uint32(aC) {
		goto au
	}
	a5 = aC
av:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = a5<<19 | 1610612736
	a6 = cU
	a7 = Z
	goto an
au:
	a5 = Z
	goto av
ap:
	bb = cS
	goto aq
ar:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(az == 1) != 0 {
		goto aw
	}
ax:
	goto as
aw:
	m.StepsLeft = b - 1
	Fn2813(m, k)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cX = m.G1
	if cX == bc {
		bd = k
		be = a8
		bf = a9
		bg = bc
		goto h
	}
	goto ax
at:
	m.G0 = X + 16
	bh = k
	goto g
x:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = base.F64_mul(B, B)
	if e == 0 {
		h = e
		goto a
	}
	if e&3 != 0 {
		h = e
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if da&8 == 0 {
		bQ = J
		aq = e
		bR = I
		b4 = B
		b5 = o
		goto aa
	}
	h = e
	goto a
z:
	aa = I
	goto A
B:
	if aa != 0 {
		f = base.B2i32(c == 0)
		goto C
	}
	bi = c >> 1
	bj = l + 12
	e2 = *(*float64)(unsafe.Add(a, uint32(bj)))
	af = bj
	ag = bi
	O = aa
	G = base.F64_convert_i32_s(bi)
	H = e2
	goto d
D:
	if f != 0 {
		K = l
		L = c
		D = C
		E = o
		goto c
	}
	if c&2 != 0 {
		K = l
		L = c
		D = C
		E = o
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	switch de&31 - 4 {
	case 0:
	default:
		K = l
		L = c
		D = C
		E = o
		goto c
	case 6:
		aH = l
		ad = c
		aR = C
		bX = o
		goto P
	}
	bk = 12
	P = *(*float64)(unsafe.Add(a, uint32(l+bk)))
	i = *(*float64)(unsafe.Add(a, uint32(c+bk)))
	b6 = base.I64_reinterpret_f64(i)
	bl = base.I32_wrap_i64(int64(uint64(b6)>>52)) & 2047
	if uint32(bl) <= 1074 {
		goto ay
	}
	bV = i
az:
	bW = bV
aA:
	df = base.B2i32(base.F64_lt(P, float64(0)) == 0)
	if base.F64_lt(P, float64(0)) == 0 {
		af = df
		ag = c
		O = f
		G = i
		H = P
		goto d
	}
	aD = base.F64_eq(i, bW)
	if aD != 0 {
		af = aD
		ag = c
		O = f
		G = i
		H = P
		goto d
	}
	m.StepsLeft = b - 1
	e3 = Fn8150(m, base.F64_neg(P), i)
	a = m.M
	b = m.StepsLeft
	aE = aD
	au = i
	av = e3
	goto E
ay:
	if uint32(bl) <= 1021 {
		goto aB
	}
	ar = base.F64_abs(i)
	as = base.F64_sub(base.F64_add(base.F64_add(ar, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), ar)
	if base.F64_gt(as, float64(0.5)) != 0 {
		goto aC
	}
	bT = base.F64_add(ar, as)
	if base.F64_le(as, float64(-0.5)) == 0 {
		at = bT
		goto i
	}
	at = base.F64_add(bT, float64(1))
i:
	if b6 < 0 {
		goto aD
	}
	bU = at
aE:
	bV = bU
	goto az
aB:
	bW = base.F64_mul(i, float64(0))
	goto aA
aC:
	at = base.F64_add(base.F64_add(ar, as), float64(-1))
	goto i
aD:
	bU = base.F64_neg(at)
	goto aE
F:
	m.StepsLeft = b - 1
	dh = Fn1841(m, av, au)
	a = m.M
	b = m.StepsLeft
	bm = 1
	di = m.G1
	if di == bm {
		p = aE
		q = c
		r = f
		t = au
		u = av
		s = bm
		goto b
	}
	aF = dh
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	ab = d + 12
	N = d + 8
	goto I
J:
	m.StepsLeft = b - 1
	Fn4236(m, ab, N)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		p = ab
		q = N
		r = f
		t = D
		u = E
		s = 2
		goto b
	}
	goto K
L:
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = dp
	goto M
N:
	bn = 1
	m.StepsLeft = b - 1
	dr = Fn6978(m, ac, 134, bn, d)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == bn {
		p = ac
		q = N
		r = f
		t = D
		u = E
		s = 3
		goto b
	}
	aG = dr
	goto O
Q:
	bo = aH + 12
	e4 = *(*float64)(unsafe.Add(a, uint32(bo)))
	aI = bo
	aS = e4
	goto R
S:
	dw = m.G1
	if dw == 2 {
		goto aF
	}
	ae = ad
	aT = float64(0)
aG:
	dC = m.G1
	if dC == 2 {
		goto aH
	}
	aJ = 0
aI:
	dJ = m.G1
	bq = 0
	if base.B2i32(dJ == bq)|base.B2i32(aJ == bq) != 0 {
		goto aJ
	}
	F = aT
aK:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto aL
	}
	br = base.F64_ne(base.F64_abs(F), math.Float64frombits(uint64(0x7ff0000000000000)))
aM:
	if br != 0 {
		goto aN
	}
	bs = 1
aO:
	if bs != 0 {
		goto aP
	}
	b0 = F
aQ:
	dQ = m.G1
	if dQ == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d0 = m.G1
	if d0 == 1 {
		p = aI
		q = ad
		r = f
		t = aR
		u = aS
		s = 4
		goto b
	}
	b3 = b2
	goto T
aF:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bp)))
	e5 = *(*float64)(unsafe.Add(a, uint32(bp)+4))
	ae = dB
	aT = e5
	goto aG
k:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bu
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	*(*float64)(unsafe.Add(a, uint32(bv)+4)) = b1
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	b2 = float64(0)
	goto j
aH:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aJ = dI
	goto aI
aJ:
	m.StepsLeft = b - 1
	e6 = Fn1651(m, ae)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		b1 = aT
		bu = 0
		goto k
	}
	F = e6
	goto aK
aL:
	br = ae
	goto aM
aN:
	bs = dL
	goto aO
aP:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(aJ == 1) != 0 {
		goto aS
	}
aT:
	dP = m.G1
	if dP != 0 {
		goto aU
	}
	if base.F64_lt(F, float64(0)) != 0 {
		goto aV
	}
	bY = math.Float64frombits(uint64(0x7ff0000000000000))
aW:
	bZ = bY
aX:
	b0 = bZ
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn2358(m, 16864882, 0)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dO = m.G1
	if dO == bt {
		b1 = F
		bu = bt
		goto k
	}
	goto aT
aU:
	bZ = F
	goto aX
aV:
	bY = math.Float64frombits(uint64(0xfff0000000000000))
	goto aW
aR:
	b2 = b0
	goto j
U:
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bw
	d2 = *(*int32)(unsafe.Add(a, _consts[19]))
	ah = bw
	ai = d2
	goto V
W:
	aK = 0
	d4 = m.G1
	if d4 == 2 {
		goto aY
	}
	aL = ah
	aj = ai
	ak = 4
	al = 20
	bx = aK
	by = aK
aZ:
	ef = m.G1
	if ef == 2 {
		goto a0
	}
	aM = aK
a1:
	em = m.G1
	if em == 0 {
		goto a2
	}
	am = aL
	an = bx
	aO = by
a3:
	er = m.G1
	bA = 0
	if base.B2i32(er == bA)|base.B2i32(aM == bA) != 0 {
		goto a4
	}
	n = am
a5:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto a6
	}
	bC = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if n&3 != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if ao&31 != 26 {
		goto f
	}
	if ao&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao & -131078
	bE = ao
	bF = bC
a7:
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	bG = bE
	bH = bF
	bI = base.B2i32(ex&64 == 0)
a8:
	if bI != 0 {
		goto a9
	}
	bJ = 1
ba:
	if bJ != 0 {
		goto bb
	}
bc:
	eA = m.G1
	if eA == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eK = m.G1
	if eK == 1 {
		p = ah
		q = ai
		r = O
		t = G
		u = H
		s = 5
		goto b
	}
	g = bP
	goto X
aY:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 24
	d8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aL = d9
	aj = ee
	ak = ea
	al = eb
	bx = ec
	by = ed
	goto aZ
m:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bO
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aO
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 24
	bP = 0
	goto l
a0:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aM = el
	goto a1
a2:
	en = m.G0
	aN = en - 16
	m.G0 = aN
	bz = 12
	eo = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+bz)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+328)))
	am = eq
	an = aN
	aO = aN + bz
	goto a3
a4:
	bB = 1
	m.StepsLeft = b - 1
	es = Fn2812(m, am, aj, ak, bB, al, aO)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bB {
		bL = am
		bM = ak
		bN = al
		bO = 0
		goto m
	}
	n = es
	goto a5
a6:
	bG = ak
	bH = al
	bI = aj
	goto a8
f:
	ap = int32(uint32(bC-12) >> 2)
	aP = 127
	ew = base.B2i32(uint32(ap) < uint32(aP))
	if uint32(ap) < uint32(aP) {
		goto be
	}
	bD = aP
bf:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = bD<<19 | 1610612736
	bE = ew
	bF = ap
	goto a7
be:
	bD = ap
	goto bf
a9:
	bJ = eu
	goto ba
bb:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aM == 1) != 0 {
		goto bg
	}
bh:
	goto bc
bg:
	m.StepsLeft = b - 1
	Fn2813(m, n)
	a = m.M
	b = m.StepsLeft
	bK = 1
	ez = m.G1
	if ez == bK {
		bL = n
		bM = bG
		bN = bH
		bO = bK
		goto m
	}
	goto bh
bd:
	m.G0 = an + 16
	bP = n
	goto l
Y:
	m.StepsLeft = b - 1
	e7 = Fn8150(m, H, G)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(g+12))) = e7
	if g == 0 {
		h = g
		goto a
	}
	if g&3 != 0 {
		h = g
		goto a
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eM&8 != 0 {
		h = g
		goto a
	}
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn6784(m, aq)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		p = bQ
		q = aq
		r = bR
		t = b4
		u = b5
		s = 6
		goto b
	}
	goto ac
ad:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn4534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ, aR, aS, aT, aU, i int32
	var z, l, q, A, ag, ah, ai, aV, aW, aX, aY, aZ, a0, a1, r, a2 int32
	var a3, B, aj, a4, ak, al, am, c, C, D, d, s, a5, an, E, F int32
	var n, ao, a6, a7, ap, j, G, H, I, t, a8, u, a9, aq, ba, J int32
	var ar, bb, bc, bd, as, be, at, bf, K, bg, bh, L, N, v, O, P int32
	var w, bi, au, bj, bk, bl, av, Q, o, R, bm, bn, f, x, h, bo int32
	var S, bp, aw, bq, ax, br, ay, az, bs, bt, bu, bv, T, bw, bx, by int32
	var bz, aA, U, V, aB, aC, aD, y, bA, aE, W, X, Y, p, bB, bC int32
	var aF, bD, Z, bE, bF, aG, aH, bG, bH, bI, bJ, aa, ab, ac, ad, ae int32
	var af, bK, bL, bM, bN, bO, bP, g, bQ, bR, bS int32
	_ = bj
	k = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	i = l0
	z = l1
	l = l2
	q = l3
	A = l4
	ag = k
	ah = k
	ai = k
d:
	aV = m.G1
	if aV == 2 {
		goto e
	}
	r = k
f:
	a2 = m.G1
	if a2 == 0 {
		goto g
	}
	c = q
	C = ag
	D = k
	d = ah
	s = ai
h:
	a5 = m.G1
	if D != 0 {
		goto i
	}
	an = 1
j:
	if an != 0 {
		goto k
	}
	f = z
	x = l
	h = C
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	W = f
	X = x
	Y = c
	p = h
n:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
	Z = i
p:
	bE = m.G1
	bF = m.G1
	if bF != 0 {
		goto q
	}
	aG = base.B2i32(uint32(p) < 4098)
r:
	if aG != 0 {
		goto s
	}
	aH = 1
t:
	if aH != 0 {
		goto u
	}
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 32
	aM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = aN
	z = aU
	l = aO
	q = aP
	A = aQ
	ag = aR
	ah = aS
	ai = aT
	goto d
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = af
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 32
	m.StepsLeft = b
	return
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	r = a1
	goto f
g:
	a3 = m.G0
	B = a3 - 4112
	m.G0 = B
	aj = 117
	if q != aj {
		goto y
	}
	a4 = l + 32
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(a4)
	ak = 1
	al = 96
z:
	if q == aj {
		goto A
	}
	am = 17901056
B:
	c = am
	C = ak
	D = base.B2i32(l < 3)
	d = B
	s = al
	goto h
y:
	ak = 0
	al = 61
	goto z
A:
	am = 17901232
	goto B
i:
	an = a5
	goto j
k:
	E = z
	F = l
	n = C
	ao = D
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	a7 = m.G1
	if a7 != 0 {
		goto D
	}
	ap = base.B2i32(-5 < n-4097)
E:
	if a6|ap == 0 {
		goto F
	}
	O = E
	P = F
	w = n
G:
	bi = m.G1
	au = 0
	if base.B2i32(bi == au)|base.B2i32(r == au) != 0 {
		goto H
	}
I:
	bl = m.G1
	if bl != 0 {
		goto J
	}
	av = 0
K:
	Q = O
	o = P
	R = av
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
N:
	f = Q
	x = o
	h = R
	goto l
D:
	ap = ao
	goto E
F:
	j = E
	G = n
	H = F
	I = 4092 - n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = G + d
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = 2
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(u)%32))+c))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a9)
	aq = 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = 4
	ar = j + aq
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ba<<(uint(J)%32)&48+c+int32(uint32(bb)>>(uint(J)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(t+aq))) = uint8(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	as = j + u
	be = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	at = 6
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(bd<<(uint(u)%32)&60+c+int32(uint32(be)>>(uint(at)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(bf)
	K = 3
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg&63+c))))
	*(*uint8)(unsafe.Add(a, uint32(t+K))) = uint8(bh)
	L = j + K
	N = H - K
	v = G + J
	if uint32(H) < uint32(at) {
		goto P
	}
	if 3 < I {
		j = L
		G = v
		H = N
		I = I - 4
		goto O
	}
P:
	if 3 < 4096-v {
		Q = L
		o = N
		R = v
		goto L
	}
	O = L
	P = N
	w = v
	goto G
H:
	m.StepsLeft = b - 1
	bj = Fn5919(m, i, d, w)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aa = i
		ab = O
		ac = P
		ad = c
		ae = w
		af = 0
		goto a
	}
	goto I
J:
	av = w
	goto K
M:
	bn = base.B2i32(2 < o)
	if 2 < o {
		E = Q
		F = o
		n = R
		ao = bn
		goto C
	}
	goto N
m:
	switch x - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		aB = f
		aC = x
		aD = c
		y = h
	}
S:
	if A != 0 {
		goto T
	}
	aE = y
U:
	W = aB
	X = aC
	Y = aD
	p = aE
	goto n
b:
	V = h + d
	*(*uint8)(unsafe.Add(a, uint32(V+3))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(V+2))) = uint8(U)
	aB = U
	aC = aA
	aD = V
	y = h + 4
	goto S
Q:
	T = h + d
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bw)>>2)+c))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+by<<4&48))))
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(bz)
	aA = T
	U = s
	goto b
R:
	S = h + d
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aw = 2
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(aw)%32))+c))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bq)
	ax = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ay = 4
	az = f + ax
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(br<<(uint(ay)%32)&48+c+int32(uint32(bs)>>(uint(ay)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(S+ax))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c+bu<<(uint(aw)%32)&60))))
	aA = S
	U = bv
	goto b
T:
	bA = 10
	*(*uint8)(unsafe.Add(a, uint32(y+d))) = uint8(bA)
	aE = y + 1
	goto U
o:
	m.StepsLeft = b - 1
	bC = Fn5919(m, i, d, p)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bD = m.G1
	if bD == aF {
		aa = i
		ab = W
		ac = X
		ad = Y
		ae = p
		af = aF
		goto a
	}
	Z = bC
	goto p
q:
	aG = Z
	goto r
s:
	aH = bE
	goto t
u:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(r == 2) != 0 {
		goto V
	}
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	goto v
V:
	m.StepsLeft = b - 1
	Fn2365(m, 16825756, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aa = Z
		ab = W
		ac = X
		ad = Y
		ae = p
		af = 2
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = d + 4112
	goto x
}
func Fn4657(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, af, ag, ah, ai, aj, q, ak, al, am, an, ao, ap, d, L, N int32
	var y, O, P, aq, ar, as, at, au, av, aw, e, ax, ay, Q, R, S int32
	var az, G, r, c, u, aA, T, aB, aC, f, aD, aE, aF, U, aG, H int32
	var aH, V, aI, z, o, aJ, A, aK, aL, B, aM, W, X, aN, I, v int32
	var aO, aP, aQ, g, aR, aS, Y, aT, aU, s, aV, aW, C, aX, D, aY int32
	var aZ, Z, a0, J, aa, E, w, x, a1, ab, a2, a3, a4, n, a5, a6 int32
	var a7, a8, K, a9, ba, F, bb, bc, bd, be, ac, ad, ae, bf, bg, h int32
	var i, j, k, l, bh, bi, bj, bk, bl, bm, t, bn, bo, bp int32
	p = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	d = l0
	L = p
	N = p
	y = p
	O = p
	P = p
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	e = p
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	G = L
	r = N
	c = O
	u = P
h:
	aA = m.G1
	T = 0
	if base.B2i32(aA == T)|base.B2i32(e == T) != 0 {
		goto i
	}
	f = G
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
l:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	H = y
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	z = H
	o = u
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	A = z
r:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
t:
	B = A
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
	I = f
	v = r
w:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	g = I
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
A:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 4) != 0 {
		goto B
	}
	s = B
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	C = v
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	D = C
G:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
I:
	Z = D
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	E = g
	w = Z
	x = o
L:
	a1 = m.G1
	if E != 0 {
		goto M
	}
	ab = 1
N:
	if ab != 0 {
		goto O
	}
	ae = w
P:
	bf = m.G1
	if bf == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d = ak
	L = ap
	N = al
	y = an
	O = am
	P = ao
	goto d
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = l
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 24
	m.StepsLeft = b
	return 0
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	e = aw
	goto f
g:
	ay = m.G0
	Q = ay - 48
	m.G0 = Q
	R = d + 128
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	G = S
	r = R
	c = Q
	u = az
	goto h
i:
	m.StepsLeft = b - 1
	aB = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		h = G
		i = r
		j = y
		k = u
		l = 0
		goto a
	}
	f = aB
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 34359738368
	goto l
m:
	m.StepsLeft = b - 1
	aF = Fn2889(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	U = 1
	aG = m.G1
	if aG == U {
		h = f
		i = r
		j = y
		k = u
		l = U
		goto a
	}
	H = aF
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	V = d + 241
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	z = base.B2i32(aI&1 == 0)
	o = V
	goto p
q:
	if z != 0 {
		B = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15681
	A = c + 32
	goto r
s:
	m.StepsLeft = b - 1
	Fn4557(m, d, 16964447, A)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		h = f
		i = r
		j = A
		k = o
		l = 2
		goto a
	}
	goto t
v:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(W))) = f
	X = W + 4
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	I = X
	v = aN
	goto w
x:
	m.StepsLeft = b - 1
	aP = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		h = I
		i = v
		j = B
		k = o
		l = 3
		goto a
	}
	g = aP
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 34359738368
	goto A
B:
	Y = 4
	m.StepsLeft = b - 1
	aT = Fn2889(m, 8, Y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		h = g
		i = v
		j = B
		k = o
		l = Y
		goto a
	}
	s = aT
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	C = base.B2i32(aW&1 == 0)
	goto E
F:
	if C != 0 {
		Z = C
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15682
	D = c + 16
	goto G
H:
	m.StepsLeft = b - 1
	Fn4557(m, d, 16964447, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = g
		i = D
		j = s
		k = o
		l = 5
		goto a
	}
	goto I
K:
	J = *(*int32)(unsafe.Add(a, uint32(d+128)))
	*(*int32)(unsafe.Add(a, uint32(J+4))) = g
	aa = *(*int32)(unsafe.Add(a, uint32(J+8)))
	E = base.B2i32(aa == 0)
	w = J
	x = aa
	goto L
M:
	ab = a1
	goto N
O:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	n = E
S:
	a5 = m.G1
	if a5 == 0 {
		goto T
	}
U:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
	K = w
W:
	a9 = m.G1
	if a9 == 0 {
		goto X
	}
	F = K
Y:
	bb = m.G1
	if bb == 0 {
		goto Z
	}
aa:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
b:
	be = m.G1
	if be == 0 {
		goto ac
	}
	ad = F
ad:
	ae = ad
	goto P
R:
	m.StepsLeft = b - 1
	a3 = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		h = E
		i = w
		j = s
		k = x
		l = 6
		goto a
	}
	n = a3
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 34359738368
	goto U
V:
	m.StepsLeft = b - 1
	a7 = Fn2889(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		h = n
		i = w
		j = s
		k = x
		l = 7
		goto a
	}
	K = a7
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	F = base.B2i32(ba&1 == 0)
	goto Y
Z:
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 15684
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4557(m, d, 16964447, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		h = n
		i = F
		j = s
		k = x
		l = 8
		goto a
	}
	goto b
ac:
	ac = *(*int32)(unsafe.Add(a, uint32(d+128)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = n
	ad = ac
	goto ad
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.G0 = c + 48
	m.StepsLeft = b
	return bg
}
func Fn4710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aB, aC, aD, aE, aF, r, aG, aH, aI, aJ, aK, aL, f, e, d int32
	var W, X, Y, aM, aN, aO, aP, aQ, aR, aS, j, aT, aU, Z, aa, k int32
	var ab, l, c, aV, aW, aX, ac, aY, aZ, n, a0, ad, ae, af, a1, a2 int32
	var H, I, a3, a4, ag, a5, o, a6, ah, ai, aj, a7, a8, J, ak, a9 int32
	var ba, A, bb, B, bc, al, am, bd, z, K, C, be, D, bf, bg, bh int32
	var E, bi, bj, an, ao, ap, bk, aq, ar, bl, bm, L, as, at, au, bn int32
	var N, bo, bp, av, bq, br, O, P, Q, R, bs, bt, bu, bv, aw, S int32
	var T, U, bw, F, bx, by, bz, p, q, g, h, bA, ax, bB, G, V int32
	var bC, ay, bD, bE, bF, az, bG, bH, aA, i, bI, s, t, u, v, w int32
	var bJ, bK, bL, bM, bN, bO, x, bP, bQ, bR int32
	y = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	f = l0
	e = l1
	d = l2
	W = y
	X = y
	Y = y
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	j = y
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	k = W
	ab = y
	l = X
	c = Y
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
m:
	aX = m.G1
	ac = 0
	if base.B2i32(aX == ac)|base.B2i32(j == ac) != 0 {
		goto n
	}
	n = k
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	I = n
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	o = I
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	ak = o
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
	A = ak
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	B = d
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	z = f
	K = B
	C = A
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	D = c
C:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	E = z
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	an = E
G:
	ao = an
	ap = D
H:
	bk = m.G1
	if bk == 0 {
		goto I
	}
	L = ao
	as = K
	at = C
	au = ap
J:
	bn = m.G1
	if bn == 0 {
		goto K
	}
	O = L
	P = as
	Q = at
	R = au
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
N:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(j == 3) != 0 {
		goto O
	}
P:
	bv = m.G1
	if bv == 0 {
		goto Q
	}
	aw = O
	S = P
	T = Q
	U = R
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	F = aw
T:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 4) != 0 {
		goto U
	}
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	p = F
	q = S
	g = T
	h = U
b:
	bA = m.G1
	if bA == 0 {
		goto X
	}
	G = p
	V = q
Y:
	bC = m.G1
	if G != 0 {
		goto Z
	}
	ay = 1
aa:
	if ay != 0 {
		goto ab
	}
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
	aA = h
ae:
	i = aA
a:
	bI = m.G1
	if bI == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	f = aG
	e = aH
	d = aI
	W = aJ
	X = aL
	Y = aK
	goto g
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = w
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = l
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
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
	j = aS
	goto i
j:
	aU = m.G0
	Z = aU - 32
	m.G0 = Z
	aa = int32(uint32(d)>>8) & 255
	k = 0
	ab = aa - 101
	l = Z
	c = aa
	goto k
l:
	switch ab {
	case 0:
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 15:
		p = f
		q = d
		g = k
		h = c
		goto b
	case 9:
		goto ag
	case 14:
		I = k
		goto q
	case 16:
		ak = k
		goto u
	default:
		A = k
		goto w
	}
	goto m
ag:
	aW = *(*int32)(unsafe.Add(a, _consts[57]))
	p = f
	q = d
	g = aW
	h = c
	goto b
n:
	m.StepsLeft = b - 1
	aY = Fn1920(m, 16897797)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		s = f
		t = d
		u = k
		v = c
		w = 0
		goto c
	}
	n = aY
	goto o
p:
	ad = base.B2i32(n < 0)
	if n < 0 {
		O = ad
		P = d
		Q = n
		R = c
		goto L
	}
	ae = 0
	if n < ae {
		H = ae
		goto d
	}
	af = n & 16777215
	a1 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a1 <= af {
		H = 0
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(af<<4)+uint32(_consts[61])))
	H = a2
d:
	p = ad
	q = d
	g = H
	h = c
	goto b
r:
	m.StepsLeft = b - 1
	a4 = Fn1920(m, 16901366)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a5 = m.G1
	if a5 == ag {
		s = f
		t = d
		u = I
		v = c
		w = ag
		goto c
	}
	o = a4
	goto s
t:
	ah = base.B2i32(o < 0)
	if o < 0 {
		aw = ah
		S = d
		T = o
		U = c
		goto R
	}
	ai = 0
	if o < ai {
		J = ai
		goto e
	}
	aj = o & 16777215
	a7 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a7 <= aj {
		J = 0
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aj<<4)+uint32(_consts[61])))
	J = a8
e:
	p = ah
	q = d
	g = J
	h = c
	goto b
v:
	ba = *(*int32)(unsafe.Add(a, _consts[58]))
	p = f
	q = d
	g = ba
	h = c
	goto b
x:
	if c != 0 {
		p = f
		q = d
		g = A
		h = c
		goto b
	}
	B = base.B2i32(d&32 == 0)
	goto y
z:
	if B != 0 {
		L = f
		as = B
		at = A
		au = c
		goto J
	}
	al = *(*int32)(unsafe.Add(a, _consts[57]))
	am = e + 4
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	z = base.B2i32(al == bd)
	K = al
	C = am
	goto A
B:
	if z != 0 {
		ao = z
		ap = c
		goto H
	}
	D = 110
	goto C
D:
	m.StepsLeft = b - 1
	bg = Fn4711(m, e)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		s = z
		t = K
		u = C
		v = D
		w = 2
		goto c
	}
	E = bg
	goto E
F:
	bj = base.B2i32(E != 1)
	if E != 1 {
		i = D
		goto a
	}
	an = bj
	goto G
I:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[57]))
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if ar == bl {
		i = aq
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm != 1 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ar
	i = aq
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto ai
K:
	N = 0
	bo = *(*int32)(unsafe.Add(a, _consts[59]))
	bp = *(*int32)(unsafe.Add(a, uint32(L+156)))
	if bo != bp {
		i = N
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[57]))
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if av == bq {
		i = N
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br != 1 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = av
	i = N
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto ak
M:
	*(*int32)(unsafe.Add(a, uint32(l))) = 16897797
	goto N
O:
	m.StepsLeft = b - 1
	Fn2365(m, 16808715, l)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		s = O
		t = P
		u = Q
		v = R
		w = 3
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 16901366
	F = l + 16
	goto T
U:
	m.StepsLeft = b - 1
	Fn2365(m, 16808715, F)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		s = F
		t = S
		u = T
		v = U
		w = 4
		goto c
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ax = e + 4
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	G = base.B2i32(g == bB)
	V = ax
	goto Y
Z:
	ay = bC
	goto aa
ab:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 5) != 0 {
		goto al
	}
	az = G
am:
	bG = m.G1
	if base.B2i32(bG == 0)&base.B2i32(az != 1) != 0 {
		i = h
		goto a
	}
	goto ac
al:
	m.StepsLeft = b - 1
	bE = Fn4711(m, e)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		s = G
		t = V
		u = g
		v = h
		w = 5
		goto c
	}
	az = bE
	goto am
ad:
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	aA = 0
	goto ae
af:
	m.G0 = l + 32
	m.StepsLeft = b
	return i
}
func Fn4779(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var D, aB, aC, aD, aE, aF, p, aG, aH, aI, aJ, j, c, S, T, aK int32
	var aL, aM, aN, aO, aP, aQ, E, aR, aS, U, F, b, aT, V, aU, e int32
	var aV, i, W, X, aW, G, Y, Z, aX, aa, aY, ab, q, H, aZ, ac int32
	var a0, a1, I, a2, J, ad, a3, a4, ae, af, k, ag, r, a5, a6, a7 int32
	var ah, ai, aj, h, ak, s, t, al, am, an, ao, a8, a9, u, v, w int32
	var K, L, N, ap, aq, ba, O, ar, bb, x, as, at, bc, y, z, bd int32
	var be, au, bf, bg, P, bh, l, n, o, bi, av, A, Q, R, bj, f int32
	var g, bk, aw, ax, ay, bl, bm, bn, bo, bp, bq, B, br, bs, bt int32
	var C, az, aA int64
	D = 0
	aB = m.G1
	if aB == 2 {
		goto i
	}
	j = l0
	c = l1
	S = D
	T = D
j:
	aK = m.G1
	if aK == 2 {
		goto k
	}
	E = D
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	F = S
	b = T
n:
	aT = m.G1
	if F != 0 {
		goto o
	}
	V = 1
p:
	if V == 0 {
		l = j
		n = c
		o = b
		goto b
	}
	aU = m.G1
	if aU == 0 {
		goto q
	}
	q = j
	H = F
r:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(E == ac) != 0 {
		goto s
	}
	I = q
t:
	a2 = m.G1
	if a2 == 0 {
		f = I
		g = b
		goto a
	}
	J = I
	ad = H
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	ap = J
	aq = ad
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	O = ap
	ar = aq
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	as = O
	at = ar
A:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	y = as
	z = at
d:
	bd = m.G1
	if bd == 0 {
		goto C
	}
D:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(E == 1) != 0 {
		goto E
	}
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	P = y
e:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	l = P
	n = c
	o = b
b:
	bi = m.G1
	if bi != 0 {
		goto I
	}
	av = 0
J:
	A = av
	Q = n
	R = o
f:
	bj = m.G1
	if bj == 0 {
		goto K
	}
L:
	f = A
	g = R
a:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = aG
	c = aJ
	S = aH
	T = aI
	goto j
g:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ay
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aw
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	m.StepsLeft = d
	return 0
k:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	E = aQ
	goto l
m:
	aS = m.G0
	U = aS - 16
	m.G0 = U
	F = base.B2i32(j == 0)
	b = U
	goto n
o:
	V = aT
	goto p
q:
	e = j
N:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = aV & 15
	if i != 6 {
		goto O
	}
	X = 8
	aW = *(*int32)(unsafe.Add(a, uint32(e+X)))
	G = *(*int32)(unsafe.Add(a, uint32(aW+X)))
	if G != 0 {
		e = G
		goto N
	}
	l = G
	n = c
	o = b
	goto b
P:
	Y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Z = Y + 20
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	aa = aX & 1
	if aa != 0 {
		goto Q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = aY
R:
	q = ab
	H = aa
	goto r
O:
	switch i {
	case 0:
		J = e
		ad = i
		goto u
	case 1:
		goto S
	case 2:
		P = e
		goto e
	case 3, 7, 8:
		l = e
		n = c
		o = b
		goto b
	case 4:
		goto P
	case 5:
	default:
		y = e
		z = i
		goto d
	case 9:
		O = e
		ar = i
		goto y
	case 10:
		ap = e
		aq = i
		goto w
	case 11:
		as = e
		at = i
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	f = 0
	g = b
	goto a
S:
	W = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if 0 <= W {
		A = W
		Q = c
		R = b
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	f = 0
	g = b
	goto a
Q:
	ab = Z
	goto R
s:
	m.StepsLeft = d - 1
	a0 = Fn4777(m, q, c)
	a = m.M
	d = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		aw = q
		ax = H
		ay = 0
		goto g
	}
	I = a0
	goto t
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	af = ae + 16
	C = *(*int64)(unsafe.Add(a, uint32(af)))
	k = base.I32_wrap_i64(C)
	az = C & 1
	if az == 0 {
		goto T
	}
	ag = ae + 17
U:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if r&4 != 0 {
		goto V
	}
	if az == 0 {
		goto W
	}
	ah = base.I32_wrap_i64(int64(uint64(C)>>56)) + int32(uint32(k)>>24)
	ai = base.I32_wrap_i64(int64(uint64(C)>>32)) & 255
X:
	aj = ai + (base.B2i32(r&8240 != 0) + ah)
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	aA = *(*int64)(unsafe.Add(a, uint32(af)))
	h = base.I32_wrap_i64(aA)
	if h&1 == 0 {
		goto Z
	}
	al = int32(uint32(h) >> 24)
	am = base.I32_wrap_i64(int64(uint64(aA)>>32)) & 255
	an = 0
	if r&16 == an {
		K = am
		L = al
		N = an
		goto h
	}
	u = am
	v = int32(uint32(h)>>1) & 127
	w = al
c:
	K = u
	L = w
	N = base.B2i32(0 < v)
h:
	f = N + (K + L)
	g = b
	goto a
T:
	ag = k
	goto U
V:
	aj = -1
	goto Y
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ah = a5 + a6
	ai = a7
	goto X
aa:
	ao = 0
	if h == -24 {
		u = s
		v = ao
		w = t
		goto c
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if a8&48 == 0 {
		u = s
		v = ao
		w = t
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	u = s
	v = a9
	w = t
	goto c
Z:
	ak = 16
	s = *(*int32)(unsafe.Add(a, uint32(h+ak)))
	t = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if r&ak != 0 {
		goto aa
	}
	K = s
	L = t
	N = 0
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	f = 0
	g = b
	goto a
z:
	x = *(*int32)(unsafe.Add(a, uint32(O+8)))
	switch x {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
	case 3:
		l = x
		n = c
		o = b
		goto b
	case 4:
		P = x
		goto e
	default:
		y = x
		z = 9
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	f = 0
	g = b
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	f = 0
	g = b
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	f = 0
	g = b
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	f = 0
	g = b
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	goto D
E:
	m.StepsLeft = d - 1
	Fn2365(m, 16938697, b)
	a = m.M
	d = m.StepsLeft
	au = 1
	bf = m.G1
	if bf == au {
		aw = y
		ax = z
		ay = au
		goto g
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	A = 1
	Q = c
	R = b
	goto f
I:
	av = l
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(Q))) = A
	goto L
M:
	m.G0 = g + 16
	m.StepsLeft = d
	return f
}
func Fn4827(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cy, cz, cA, cB, cC, k, cD, cE, cF, cG, cH, cI, cJ, cK, c int32
	var ae, bC, bD, bE, f, g, h, cL, cM, cN, cO, cP, cQ, cR, i, cS int32
	var cT, bF, bG, bH, cU, cV, bI, J, K, L, cW, aN, aO, aP, af, cX int32
	var bJ, aQ, cY, bK, cZ, c0, bL, N, l, c1, bM, c2, O, c3, c4, c5 int32
	var c6, c7, P, c8, c9, da, db, dc, Q, x, bN, bO, aR, dd, de, df int32
	var dg, dh, di, dj, ag, dk, dl, bP, dm, dn, aS, n, do, ah, dp, bQ int32
	var dq, dr, ai, ds, dt, aj, du, dv, bR, dw, aT, dx, dy, dz, aU, aV int32
	var aW, dA, bS, dB, dC, dD, aX, aY, aZ, a0, a1, dE, dF, dG, dH, dI int32
	var dJ, R, dK, dL, dM, bT, dN, dO, dP, ak, dQ, bU, bV, a2, bW, S int32
	var y, T, d, dR, U, dS, bX, dT, dU, dV, e, dW, bY, dX, a3, dY int32
	var bZ, dZ, al, z, A, d0, am, d1, V, d2, d3, d4, d5, d6, an, d7 int32
	var d8, d9, ea, ao, b0, b1, b2, eb, ec, ed, ee, ef, eg, eh, b3, ei int32
	var ej, a4, b4, b5, b6, b7, b8, ek, ap, el, b9, aq, ca, ar, em, cb int32
	var en, cc, cd, ce, cf, cg, eo, a5, a6, ep, ch, eq, er, es, et, eu int32
	var ev, ew, ex, as, ey, ez, eA, eB, ci, eC, B, eD, cj, eE, eF, eG int32
	var eH, at, eI, eJ, a7, eK, ck, eL, au, a8, a9, av, eM, eN, aw, ax int32
	var ay, az, eO, W, eP, eQ, eR, eS, eT, X, eU, eV, eW, eX, eY, Y int32
	var C, cl, cm, ba, eZ, e0, e1, e2, e3, e4, e5, aA, e6, e7, cn, e8 int32
	var e9, bb, o, fa, aB, fb, co, fc, fd, aC, fe, ff, aD, fg, fh, cp int32
	var fi, bc, fj, fk, fl, bd, be, bf, fm, cq, fn, fo, fp, bg, bh, bi int32
	var bj, bk, fq, fr, fs, ft, fu, fv, Z, fw, fx, fy, fz, fA, bl, bm int32
	var bn, bo, bp, fB, aa, fC, fD, fE, fF, fG, ab, fH, fI, fJ, fK, fL int32
	var ac, D, cr, cs, bq, fM, fN, fO, fP, fQ, fR, fS, aE, fT, fU, ct int32
	var fV, fW, br, p, fX, aF, fY, cu, fZ, f0, aG, f1, f2, aH, f3, f4 int32
	var cv, f5, bs, f6, f7, f8, bt, bu, bv, f9, cw, ga, gb, gc, bw, bx int32
	var by, bz, bA, gd, ge, gf, gg, gh, gi, ad, gj, gk, gl, gm, E, F int32
	var G, H, I, gn, aI, aJ, aK, aL, aM, gp, gq, gr, q, r, s, t int32
	var u, v, gs, gt, gu, gv, gw, gx, w, gy, gz, gA int32
	var cx, bB int64
	_, _, _ = dB, fn, ga
	j = 0
	cy = m.G1
	if cy == 2 {
		goto q
	}
	c = l0
	ae = j
	bC = j
	bD = j
	bE = j
	f = j
	g = j
	h = j
r:
	cL = m.G1
	if cL == 2 {
		goto s
	}
	i = j
t:
	cS = m.G1
	if cS == 0 {
		goto u
	}
	J = bC
	K = bD
	L = bE
v:
	cW = m.G1
	if cW == 0 {
		goto w
	}
	aP = ae
	af = J
x:
	cX = m.G1
	if af != 0 {
		goto y
	}
	bJ = 1
z:
	aQ = 0
	cY = m.G1
	if base.B2i32(cY == aQ)|base.B2i32(i == aQ) != 0 {
		goto A
	}
	bK = aQ
B:
	if bK != 0 {
		goto C
	}
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	N = aP
	l = af
F:
	c1 = m.G1
	if N != 0 {
		goto G
	}
	bM = 1
H:
	if bM != 0 {
		goto I
	}
J:
	dP = m.G1
	if dP != 0 {
		goto K
	}
	ak = l & 255
L:
	dQ = m.G1
	if dQ == 0 {
		goto M
	}
	S = ak
	y = f
	T = g
	d = h
N:
	dR = m.G1
	if dR == 0 {
		goto O
	}
	U = l
P:
	dS = m.G1
	if U != 0 {
		goto Q
	}
	bX = 1
R:
	if bX != 0 {
		goto S
	}
	au = S
	a8 = U
	a9 = y
	av = T
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	aw = au
	ax = a8
	ay = a9
	az = av
V:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	fA = m.G1
	if fA == 0 {
		E = aw
		F = ax
		G = ay
		H = az
		I = d
		goto b
	}
	bl = aw
	bm = ax
	bn = ay
	bo = az
	bp = d
Y:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
aa:
	E = bl
	F = bm
	G = bn
	H = bo
	I = bp
b:
	gn = m.G1
	if gn == 0 {
		goto ab
	}
	aI = E
	aJ = F
	aK = G
	aL = H
	aM = I
c:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
ad:
	gr = m.G1
	if gr == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 32
	cC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = cD
	ae = cE
	bC = cK
	bD = cF
	bE = cG
	f = cH
	g = cI
	h = cJ
	goto r
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = v
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 32
	m.StepsLeft = b
	return 0
s:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	i = cR
	goto t
u:
	cT = m.G0
	bF = 16
	bG = cT - bF
	m.G0 = bG
	bH = c + 20
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c+bF))))
	if cU&1 == 0 {
		goto af
	}
	bI = bH
ag:
	J = base.B2i32(c == 0)
	K = bI
	L = bG
	goto v
af:
	cV = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = cV
	goto ag
w:
	if J != 0 {
		aI = ae
		aJ = J
		aK = f
		aL = g
		aM = h
		goto c
	}
	if c&3 != 0 {
		aI = ae
		aJ = J
		aK = f
		aL = g
		aM = h
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = aN & 2048
	if aO != 0 {
		aI = aO
		aJ = aN
		aK = f
		aL = g
		aM = h
		goto c
	}
	aP = aO
	af = base.B2i32(aN&16415 != 16389)
	goto x
y:
	bJ = cX
	goto z
A:
	bK = bJ
	goto B
C:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = aP
		r = af
		s = f
		t = g
		u = h
		v = 0
		goto a
	}
	goto D
E:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	N = base.B2i32(bL&256 == 0)
	l = bL
	goto F
G:
	bM = c1
	goto H
I:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 1) != 0 {
		goto ah
	}
ai:
	dO = m.G1
	if dO == 0 {
		E = N
		F = l
		G = f
		H = g
		I = h
		goto b
	}
	goto J
ah:
	O = 0
	c3 = m.G1
	if c3 == 2 {
		goto aj
	}
	Q = 16937623
	x = O
	bN = O
	bO = O
	aR = O
ak:
	dd = m.G1
	if dd == 2 {
		goto al
	}
	ag = O
am:
	dk = m.G1
	if dk == 0 {
		goto an
	}
	aS = bN
	n = bO
ao:
	do = m.G1
	if do == 0 {
		goto ap
	}
	ah = aS
aq:
	dp = m.G1
	bQ = 0
	if base.B2i32(dp == bQ)|base.B2i32(ag == bQ) != 0 {
		goto ar
	}
	ai = ah
as:
	ds = m.G1
	if ds == 0 {
		goto at
	}
	aj = aR
au:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ag == 1) != 0 {
		goto av
	}
	aT = x
aw:
	dx = m.G1
	if dx == 0 {
		goto ax
	}
	aU = Q
	aV = aT
	aW = ai
ay:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ag == 2) != 0 {
		goto az
	}
g:
	dD = m.G1
	if dD == 0 {
		goto aA
	}
h:
	bT = 1
	dN = m.G1
	if dN == bT {
		q = N
		r = l
		s = f
		t = g
		u = h
		v = bT
		goto a
	}
	goto ai
aj:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 20
	c7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	da = *(*int32)(unsafe.Add(a, uint32(P)+12))
	db = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = c8
	x = dc
	bN = c9
	bO = da
	aR = db
	goto ak
d:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = a1
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = a0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	goto h
al:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	ag = dj
	goto am
an:
	dl = m.G0
	bP = dl - 16
	m.G0 = bP
	m.StepsLeft = b - 1
	dm = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aS = base.B2i32(dn == 2)
	n = bP
	goto ao
ap:
	if aS != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	ah = n + 8
	goto aq
ar:
	m.StepsLeft = b - 1
	dq = Fn7181(m, ah)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aX = Q
		aY = x
		aZ = ah
		a0 = aR
		a1 = 0
		goto d
	}
	ai = dq
	goto as
at:
	dt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aj = dt
	goto au
av:
	m.StepsLeft = b - 1
	dv = Fn2352(m, 0, ai, aj, Q, x)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dw = m.G1
	if dw == bR {
		aX = Q
		aY = x
		aZ = ai
		a0 = aj
		a1 = bR
		goto d
	}
	aT = dv
	goto aw
ax:
	dy = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aT
	dz = *(*int32)(unsafe.Add(a, _consts[12]))
	aU = dy
	aV = dz
	aW = n + 12
	goto ay
az:
	bS = 1
	m.StepsLeft = b - 1
	dB = Fn7065(m, aU, aV, bS, aW)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bS {
		aX = aU
		aY = aV
		aZ = aW
		a0 = aj
		a1 = 2
		goto d
	}
	goto g
aA:
	m.G0 = n + 16
	goto h
K:
	ak = N
	goto L
M:
	if ak != 0 {
		bl = ak
		bm = l
		bn = f
		bo = g
		bp = h
		goto Y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(K+12)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	cx = *(*int64)(unsafe.Add(a, uint32(bV+16)))
	if cx&1 == 0 {
		goto aB
	}
	a2 = bV + 17
aC:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	S = a2
	y = bU
	T = bW
	d = base.B2i32(bW&60 != 4)
	goto N
aB:
	a2 = base.I32_wrap_i64(cx)
	goto aC
O:
	if d != 0 {
		aw = S
		ax = l
		ay = y
		az = T
		goto V
	}
	U = base.B2i32(l&2048 == 0)
	goto P
Q:
	bX = dS
	goto R
S:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 2) != 0 {
		goto aD
	}
	e = U
aE:
	dW = m.G1
	if dW == 0 {
		goto aF
	}
	al = S
	z = y
	A = T
aG:
	d0 = m.G1
	if d0 == 0 {
		goto aH
	}
	am = al
aI:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(i == 3) != 0 {
		goto aJ
	}
aK:
	ci = am
aL:
	eC = m.G1
	if eC == 0 {
		goto aM
	}
	B = ci
aN:
	eD = m.G1
	if B != 0 {
		goto aO
	}
	cj = 1
aP:
	if cj != 0 {
		goto aQ
	}
aR:
	eG = m.G1
	if eG == 0 {
		goto aS
	}
	au = B
	a8 = e
	a9 = z
	av = A
	goto T
aD:
	m.StepsLeft = b - 1
	dU = Fn3792(m, y)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		q = S
		r = U
		s = y
		t = T
		u = d
		v = 2
		goto a
	}
	e = dU
	goto aE
aF:
	bY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bB = *(*int64)(unsafe.Add(a, uint32(bY+16)))
	dX = base.B2i32(bB&1 == 0)
	if bB&1 == 0 {
		goto aT
	}
	a3 = bY + 17
aU:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	bZ = dY | 512
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(bZ)
	dZ = *(*int32)(unsafe.Add(a, _consts[16]))
	al = dZ
	z = bZ
	A = dX
	goto aG
aT:
	a3 = base.I32_wrap_i64(bB)
	goto aU
aH:
	if al != 0 {
		ci = al
		goto aL
	}
	am = L + 12
	goto aI
aJ:
	V = 0
	d2 = m.G1
	if d2 == 2 {
		goto aV
	}
	ao = am
	b0 = V
	b1 = V
	b2 = V
aW:
	eb = m.G1
	if eb == 2 {
		goto aX
	}
	b3 = V
aY:
	ei = m.G1
	if ei == 0 {
		goto aZ
	}
	b9 = V
	aq = b0
	ca = b1
	ar = b2
a0:
	em = m.G1
	if em == 0 {
		goto a1
	}
	a6 = ca
a2:
	ep = m.G1
	ch = 0
	if base.B2i32(ep == ch)|base.B2i32(b3 == ch) != 0 {
		goto a3
	}
i:
	er = m.G1
	if er == 0 {
		goto a4
	}
j:
	eB = m.G1
	if eB == 1 {
		q = am
		r = e
		s = z
		t = A
		u = d
		v = 3
		goto a
	}
	goto aK
aV:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	d8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = d7
	b0 = ea
	b1 = d8
	b2 = d9
	goto aW
a5:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aq
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	goto j
aX:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	b3 = eh
	goto aY
aZ:
	ej = m.G0
	a4 = ej - 16
	m.G0 = a4
	b4 = *(*int32)(unsafe.Add(a, _consts[34]))
	b5 = *(*int32)(unsafe.Add(a, _consts[16]))
	if b5 != 0 {
		ap = b5
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b6
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	if b8 == b7 {
		ap = b7
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	ap = ek
k:
	el = *(*int32)(unsafe.Add(a, uint32(b4+44)))
	b9 = base.B2i32(ap != el)
	aq = a4
	ca = ap
	ar = b4
	goto a0
a1:
	if b9 == 0 {
		goto a6
	}
	cd = *(*int32)(unsafe.Add(a, _consts[16]))
	if cd != 0 {
		a5 = cd
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ce
	cf = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if cg == cf {
		a5 = cf
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	a5 = eo
l:
	a6 = a5
	goto a2
a6:
	cb = ar + 48
	en = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = en + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	*(*int32)(unsafe.Add(a, uint32(ao))) = cc
	goto i
a3:
	m.StepsLeft = b - 1
	Fn7437(m, a6, ar, ao)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto a5
	}
	goto i
a4:
	m.G0 = aq + 16
	goto j
aM:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = e
	B = e & 3
	goto aN
aO:
	cj = eD
	goto aP
aQ:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(i == 4) != 0 {
		goto a7
	}
a8:
	goto aR
a7:
	m.StepsLeft = b - 1
	Fn2819(m, c, e)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = B
		r = e
		s = z
		t = A
		u = d
		v = 4
		goto a
	}
	goto a8
aS:
	eH = *(*int32)(unsafe.Add(a, _consts[16]))
	if eH != 0 {
		E = B
		F = e
		G = z
		H = A
		I = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	eI = *(*int32)(unsafe.Add(a, uint32(at+184)))
	eJ = *(*int32)(unsafe.Add(a, uint32(at+44)))
	if eI == eJ {
	}
	a7 = at + 48
	eK = *(*int32)(unsafe.Add(a, uint32(a7)))
	ck = eK - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ck
	*(*int32)(unsafe.Add(a, uint32(L+12))) = ck
	eL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eL == 0 {
		goto a9
	}
ba:
	E = B
	F = e
	G = z
	H = A
	I = d
	goto b
a9:
	*(*int32)(unsafe.Add(a, uint32(at+44))) = 0
	goto ba
U:
	eN = av | 512
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(eN)
	E = au
	F = a8
	G = a9
	H = av
	I = d
	goto b
W:
	W = 0
	eP = m.G1
	if eP == 2 {
		goto bb
	}
	Y = 16931077
	C = W
	cl = W
	cm = W
	ba = W
bc:
	eZ = m.G1
	if eZ == 2 {
		goto bd
	}
	aA = W
be:
	e6 = m.G1
	if e6 == 0 {
		goto bf
	}
	bb = cl
	o = cm
bg:
	fa = m.G1
	if fa == 0 {
		goto bh
	}
	aB = bb
bi:
	fb = m.G1
	co = 0
	if base.B2i32(fb == co)|base.B2i32(aA == co) != 0 {
		goto bj
	}
	aC = aB
bk:
	fe = m.G1
	if fe == 0 {
		goto bl
	}
	aD = ba
bm:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aA == 1) != 0 {
		goto bn
	}
	bc = C
bo:
	fj = m.G1
	if fj == 0 {
		goto bp
	}
	bd = Y
	be = bc
	bf = aC
bq:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aA == 2) != 0 {
		goto br
	}
m:
	fp = m.G1
	if fp == 0 {
		goto bs
	}
n:
	fz = m.G1
	if fz == 1 {
		q = aw
		r = ax
		s = ay
		t = az
		u = d
		v = 5
		goto a
	}
	goto X
bb:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 20
	eT = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(X)))
	eV = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(X)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = eU
	C = eY
	cl = eV
	cm = eW
	ba = eX
	goto bc
e:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bk
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bg
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bj
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 20
	goto n
bd:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	aA = e5
	goto be
bf:
	e7 = m.G0
	cn = e7 - 16
	m.G0 = cn
	m.StepsLeft = b - 1
	e8 = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	bb = base.B2i32(e9 == 2)
	o = cn
	goto bg
bh:
	if bb != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	aB = o + 8
	goto bi
bj:
	m.StepsLeft = b - 1
	fc = Fn7181(m, aB)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bg = Y
		bh = C
		bi = aB
		bj = ba
		bk = 0
		goto e
	}
	aC = fc
	goto bk
bl:
	ff = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = ff
	goto bm
bn:
	m.StepsLeft = b - 1
	fh = Fn2352(m, 0, aC, aD, Y, C)
	a = m.M
	b = m.StepsLeft
	cp = 1
	fi = m.G1
	if fi == cp {
		bg = Y
		bh = C
		bi = aC
		bj = aD
		bk = cp
		goto e
	}
	bc = fh
	goto bo
bp:
	fk = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bc
	fl = *(*int32)(unsafe.Add(a, _consts[12]))
	bd = fk
	be = fl
	bf = o + 12
	goto bq
br:
	cq = 1
	m.StepsLeft = b - 1
	fn = Fn7065(m, bd, be, cq, bf)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cq {
		bg = bd
		bh = be
		bi = bf
		bj = aD
		bk = 2
		goto e
	}
	goto m
bs:
	m.G0 = o + 16
	goto n
Z:
	aa = 0
	fC = m.G1
	if fC == 2 {
		goto bt
	}
	ac = 16929213
	D = aa
	cr = aa
	cs = aa
	bq = aa
bu:
	fM = m.G1
	if fM == 2 {
		goto bv
	}
	aE = aa
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	br = cr
	p = cs
by:
	fX = m.G1
	if fX == 0 {
		goto bz
	}
	aF = br
bA:
	fY = m.G1
	cu = 0
	if base.B2i32(fY == cu)|base.B2i32(aE == cu) != 0 {
		goto bB
	}
	aG = aF
bC:
	f1 = m.G1
	if f1 == 0 {
		goto bD
	}
	aH = bq
bE:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aE == 1) != 0 {
		goto bF
	}
	bs = D
bG:
	f6 = m.G1
	if f6 == 0 {
		goto bH
	}
	bt = ac
	bu = bs
	bv = aG
bI:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(aE == 2) != 0 {
		goto bJ
	}
o:
	gc = m.G1
	if gc == 0 {
		goto bK
	}
p:
	gm = m.G1
	if gm == 1 {
		q = bl
		r = bm
		s = bn
		t = bo
		u = bp
		v = 6
		goto a
	}
	goto aa
bt:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 20
	fG = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(ab)))
	fI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = fH
	D = fL
	cr = fI
	cs = fJ
	bq = fK
	goto bu
f:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bA
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bw
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bz
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 20
	goto p
bv:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	aE = fS
	goto bw
bx:
	fU = m.G0
	ct = fU - 16
	m.G0 = ct
	m.StepsLeft = b - 1
	fV = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	br = base.B2i32(fW == 2)
	p = ct
	goto by
bz:
	if br != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	aF = p + 8
	goto bA
bB:
	m.StepsLeft = b - 1
	fZ = Fn7181(m, aF)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		bw = ac
		bx = D
		by = aF
		bz = bq
		bA = 0
		goto f
	}
	aG = fZ
	goto bC
bD:
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = f2
	goto bE
bF:
	m.StepsLeft = b - 1
	f4 = Fn2352(m, 0, aG, aH, ac, D)
	a = m.M
	b = m.StepsLeft
	cv = 1
	f5 = m.G1
	if f5 == cv {
		bw = ac
		bx = D
		by = aG
		bz = aH
		bA = cv
		goto f
	}
	bs = f4
	goto bG
bH:
	f7 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bs
	f8 = *(*int32)(unsafe.Add(a, _consts[12]))
	bt = f7
	bu = f8
	bv = p + 12
	goto bI
bJ:
	cw = 1
	m.StepsLeft = b - 1
	ga = Fn7065(m, bt, bu, cw, bv)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == cw {
		bw = bt
		bx = bu
		by = bv
		bz = aH
		bA = 2
		goto f
	}
	goto o
bK:
	m.G0 = p + 16
	goto p
ab:
	m.G0 = L + 16
	m.StepsLeft = b
	return c
ac:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		q = aI
		r = aJ
		s = aK
		t = aL
		u = aM
		v = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, bh, bi, bj, bk, bl, ap, bm, bn, R, S, bo, bp, bq, br, bs int32
	var bt, bu, bv, aq, bw, bx, by, bz, bA, T, bB, bC, bD, k, U, B int32
	var bE, bF, bG, bH, bI, bJ, bK, d, bL, bM, bN, ar, o, as, at, bO int32
	var l, bP, bQ, au, av, C, V, bR, bS, aw, bT, bU, W, D, bV, ax int32
	var p, ay, az, q, r, s, bW, aA, X, bX, aB, aC, bY, bZ, b0, b1 int32
	var b2, Y, b3, b4, b5, E, F, aD, b6, b7, b8, b9, ca, cb, cc, aE int32
	var cd, ce, G, Z, cf, aF, aG, cg, ch, ci, cj, ck, cl, cm, cn, aa int32
	var co, cp, cq, cr, cs, ab, ct, cu, cv, cw, cx, aH, cy, cz, t, aI int32
	var cA, cB, cC, cD, cE, cF, cG, n, cH, cI, ac, aJ, cJ, e, aK, cK int32
	var aL, cL, aM, cM, cN, H, cO, cP, cQ, aN, cR, ad, cS, cT, I, u int32
	var cU, aO, cV, cW, J, cX, cY, cZ, ae, aP, c0, c1, c2, v, w, x int32
	var c3, c4, c5, c6, c7, c8, aQ, c9, da, db, aR, dc, dd, aS, c, y int32
	var de, aT, K, df, af, dg, dh, di, dj, dk, aU, dl, dm, L, aV, dn int32
	var do, dp, dq, dr, ds, dt, aW, du, aX, j, aY, dv, dw, dx, aZ, dy int32
	var dz, ag, dA, a0, dB, dC, dD, dE, dF, dG, dH, a1, dI, dJ, dK, a2 int32
	var dL, a3, dM, z, dN, dO, dP, N, dQ, a4, dR, dS, a5, dT, dU, O int32
	var A, dV, a6, dW, dX, dY, dZ, d0, ah, d1, d2, d3, P, ai, aj, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, a7, a8, ec, ed, a9, ee, ef, eg, eh int32
	var ei, ej, ek, ak, el, em, en, ba, eo, Q, ep, eq, er, es, et, eu int32
	var ev, ew, al, ex, ey, ez, eA, eB, eC, eD, eE, bb, eF, eG, eH, eI int32
	var eJ, eK, eL, bc, eM, eN, eO, eP, eQ, eR, eS, am, bd, be, eT, bf int32
	var eU, eV, f, g, h, i, eW, eX, eY, eZ, e0, e1, an, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, bg, fd, fe, ff int32
	ao = 0
	bh = m.G1
	if bh == 2 {
		goto j
	}
	R = l0
	S = l1
k:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto l
	}
	aq = 0
m:
	if base.B2i32(bo == 0)|base.B2i32(aq == 0) != 0 {
		goto n
	}
o:
	e6 = m.G1
	if e6 == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	R = bm
	S = bn
	goto k
q:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = R
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = S
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 8
	m.StepsLeft = b
	return 0
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aq = bv
	goto m
n:
	bw = m.G1
	if bw == 2 {
		goto r
	}
	k = R
	U = ao
	B = S
s:
	bE = m.G1
	if bE == 2 {
		goto t
	}
	d = ao
u:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto v
	}
	bN = m.G0
	ar = bN - 16
	m.G0 = ar
	o = ar
	as = base.B2i32(2 <= uint32(k))
w:
	if as != 0 {
		goto x
	}
	at = 1
y:
	if at != 0 {
		goto z
	}
	am = k
	bd = o
	be = B
A:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 7) != 0 {
		goto B
	}
C:
	eV = m.G1
	if eV == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	bC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	k = bB
	U = bC
	B = bD
	goto s
a:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = i
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = g
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	e5 = m.G1
	if e5 == 1 {
		goto q
	}
	goto o
t:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d = bK
	goto u
v:
	o = U
	as = U
	goto w
x:
	at = bL
	goto y
z:
	bO = m.G1
	if bO == 0 {
		goto E
	}
	q = k
	r = o
	s = B
F:
	bW = m.G1
	if s != 0 {
		goto G
	}
	aA = 1
H:
	X = 0
	bX = m.G1
	if base.B2i32(bX == X)|base.B2i32(d == X) != 0 {
		goto I
	}
	aB = X
J:
	if aB != 0 {
		goto K
	}
L:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	aS = q
	c = r
	y = s
P:
	de = m.G1
	if de == 0 {
		goto Q
	}
	K = aS
R:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 2) != 0 {
		goto S
	}
	a3 = K
T:
	dM = m.G1
	if dM != 0 {
		goto U
	}
	z = c + 4
V:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 3) != 0 {
		goto W
	}
	N = y
X:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(d == 4) != 0 {
		goto Y
	}
	a5 = z
Z:
	dT = m.G1
	if dT == 0 {
		goto aa
	}
	O = a5
	A = N
ab:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
	Q = O
ad:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
af:
	eS = m.G1
	if eS == 0 {
		goto ag
	}
	am = Q
	bd = c
	be = A
	goto A
E:
	if k != 0 {
		aS = k
		c = o
		y = B
		goto P
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	au = bP + bQ<<2
	av = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if uint32(av) < uint32(au) {
		goto ah
	}
ai:
	p = 0
c:
	if p != 0 {
		goto aj
	}
	ay = l + 76
ak:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	q = l
	r = az
	s = base.B2i32(az == 2)
	goto F
ah:
	C = av
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(C+16)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bR&128 != 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aw = 4
	bT = *(*int32)(unsafe.Add(a, uint32(bS+aw)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+84))))
	switch bU&31 - aw {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
d:
	ax = C + 28
	if uint32(ax) < uint32(au) {
		C = ax
		goto al
	}
	goto ai
an:
	W = V - 12
	D = *(*int32)(unsafe.Add(a, uint32(W)))
	if D == 0 {
		goto e
	}
	if D&3 != 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if bV&31 == 26 {
		goto d
	}
	p = W
	goto c
am:
	p = V - 12
	goto c
e:
	if D&1 == 0 {
		p = W
		goto c
	}
	goto d
aj:
	ay = p
	goto ak
G:
	aA = bW
	goto H
I:
	aB = aA
	goto J
K:
	aC = 0
	bY = m.G1
	if bY == 2 {
		goto ao
	}
	E = q
	F = r
	aD = aC
ap:
	b6 = m.G1
	if b6 == 2 {
		goto aq
	}
	aE = aC
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
	Z = aD
at:
	cf = m.G1
	aF = 0
	if base.B2i32(cf == aF)|base.B2i32(aE == aF) != 0 {
		goto au
	}
av:
	ch = m.G1
	if ch == 0 {
		goto aw
	}
f:
	cr = m.G1
	if cr == 1 {
		f = q
		g = r
		h = s
		i = 0
		goto a
	}
	goto L
ao:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	E = b3
	F = b4
	aD = b5
	goto ap
ax:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aG
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 12
	goto f
aq:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aE = cc
	goto ar
as:
	ce = m.G0
	G = ce - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	Z = G
	goto at
au:
	aG = 0
	m.StepsLeft = b - 1
	Fn2471(m, E, F, 2, aG)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ax
	}
	goto av
aw:
	m.G0 = Z + 16
	goto f
M:
	ab = 0
	ct = m.G1
	if ct == 2 {
		goto ay
	}
	t = 1
	aI = ab
az:
	cA = m.G1
	if cA == 2 {
		goto aA
	}
	n = ab
aB:
	cH = m.G1
	if cH != 0 {
		goto aC
	}
	cI = m.G0
	ac = cI - 16
	m.G0 = ac
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aJ
	cJ = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	e = ac
	aK = base.B2i32(cJ == 0)
aD:
	cK = m.G1
	aL = 0
	if aK&base.B2i32(cK == aL) == aL {
		goto aE
	}
	ae = t
	aP = e
aF:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(n == 4) != 0 {
		goto aG
	}
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
aJ:
	aR = 1
	dc = m.G1
	if dc == aR {
		f = q
		g = r
		h = s
		i = aR
		goto a
	}
	goto N
ay:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aH)))
	cz = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	t = cy
	aI = cz
	goto az
b:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = x
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = v
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = w
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	goto aJ
aA:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	n = cG
	goto aB
aC:
	e = aI
	aK = ab
	goto aD
aE:
	cL = m.G1
	aM = 0
	if base.B2i32(cL == aM)|base.B2i32(n == aM) != 0 {
		goto aK
	}
	H = t
aL:
	cO = m.G1
	if cO == 0 {
		goto aM
	}
aN:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 1) != 0 {
		goto aO
	}
	ad = H
aP:
	cS = m.G1
	if cS == 0 {
		goto aQ
	}
	I = ad
	u = e
aR:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(n == 2) != 0 {
		goto aS
	}
	J = I
aT:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(n == 3) != 0 {
		goto aU
	}
aV:
	cZ = m.G1
	if cZ == 0 {
		goto aW
	}
	ae = J
	aP = u
	goto aF
aK:
	m.StepsLeft = b - 1
	cM = Fn4891(m, t)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		v = t
		w = e
		x = 0
		goto b
	}
	H = cM
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	goto aN
aO:
	m.StepsLeft = b - 1
	cQ = Fn4915(m, 16791677)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cR = m.G1
	if cR == aN {
		v = H
		w = e
		x = aN
		goto b
	}
	ad = cQ
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	cT = *(*int32)(unsafe.Add(a, _consts[62]))
	I = e + 4
	u = cT
	goto aR
aS:
	aO = 2
	m.StepsLeft = b - 1
	cV = Fn4440(m, aO, I, u)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		v = I
		w = u
		x = aO
		goto b
	}
	J = cV
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2474(m, J)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		v = J
		w = u
		x = 3
		goto b
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn2483(m, ae)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		v = ae
		w = aP
		x = 4
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	K = c + 4
	goto R
S:
	af = 0
	dg = m.G1
	if dg == 2 {
		goto aX
	}
	L = K
	aV = af
aY:
	dn = m.G1
	if dn == 2 {
		goto aZ
	}
	aW = af
a0:
	du = m.G1
	if du == 0 {
		goto a1
	}
	j = aV
	aY = af
a2:
	dv = m.G1
	if dv == 0 {
		goto a3
	}
a4:
	dx = m.G1
	aZ = 0
	if base.B2i32(dx == aZ)|base.B2i32(aW == aZ) != 0 {
		goto a5
	}
	ag = j
a6:
	dA = m.G1
	if dA == 0 {
		goto a7
	}
a8:
	a0 = ag
a9:
	dB = m.G1
	if dB == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dL = m.G1
	if dL == 1 {
		f = K
		g = c
		h = y
		i = 2
		goto a
	}
	a3 = a2
	goto T
aX:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aU)))
	dm = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	L = dl
	aV = dm
	goto aY
bb:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = L
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = j
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	a2 = 0
	goto g
aZ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aW = dt
	goto a0
a1:
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	j = aX
	aY = base.B2i32(aX == 0)
	goto a2
a3:
	if aY != 0 {
		goto h
	}
	if j&3 != 0 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if dw&31 == 5 {
		a0 = j
		goto a9
	}
h:
	goto a4
a5:
	m.StepsLeft = b - 1
	dy = Fn4447(m, j, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto bb
	}
	ag = dy
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	goto a8
ba:
	a2 = a0
	goto g
U:
	z = a3
	goto V
W:
	m.StepsLeft = b - 1
	dO = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = z
		g = c
		h = y
		i = 3
		goto a
	}
	N = dO
	goto X
Y:
	a4 = 1
	m.StepsLeft = b - 1
	dR = Fn3431(m, a4, z, N)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == a4 {
		f = z
		g = c
		h = N
		i = 4
		goto a
	}
	a5 = dR
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	dU = *(*int32)(unsafe.Add(a, _consts[62]))
	O = c + 4
	A = dU
	goto ab
ac:
	a6 = 2
	dW = m.G1
	if dW == a6 {
		goto bc
	}
	P = a6
	ai = O
	aj = A
bd:
	d4 = m.G1
	d5 = m.G1
	if d5 == 2 {
		goto be
	}
	a7 = 0
bf:
	if base.B2i32(d4 == 0)|base.B2i32(a7 == 0) != 0 {
		goto bg
	}
	a9 = P
bh:
	ee = m.G1
	if ee == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eo = m.G1
	if eo == 1 {
		f = O
		g = c
		h = A
		i = 5
		goto a
	}
	Q = ba
	goto ad
bc:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	P = d1
	ai = d2
	aj = d3
	goto bd
bj:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = a8
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = P
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	ba = 0
	goto i
be:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	a7 = eb
	goto bf
bg:
	a8 = 0
	m.StepsLeft = b - 1
	ec = Fn4439(m, P, ai, aj, a8)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto bj
	}
	a9 = ec
	goto bh
bi:
	ba = a9
	goto i
ae:
	eq = m.G1
	if eq == 2 {
		goto bk
	}
	al = Q
bl:
	ex = m.G1
	ey = m.G1
	if ey == 2 {
		goto bm
	}
	bb = 0
bn:
	if base.B2i32(ex == 0)|base.B2i32(bb == 0) != 0 {
		goto bo
	}
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
br:
	eR = m.G1
	if eR == 1 {
		f = Q
		g = c
		h = A
		i = 6
		goto a
	}
	goto af
bk:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	al = ew
	goto bl
bs:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + bc
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = al
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + bc
	goto br
bm:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bb = eE
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn2486(m, al, 6, 10)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bs
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bf = 1
	m.StepsLeft = b - 1
	Fn6954(m, am, 0, bf)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == bf {
		f = am
		g = bd
		h = be
		i = 7
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5055(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a3, a4, a5, a6, a7, V, a8, a9, ba, c, ap, o, bb, bc, bd int32
	var be, bf, bg, bh, C, bi, g, bj, bk, aq, ar, as, D, p, bl, W int32
	var at, bm, au, bn, bo, bp, av, bq, X, br, bs, E, F, bt, bu, bv int32
	var bw, bx, by, G, bz, bA, bB, bC, q, h, aw, Y, bD, bE, bF, bG int32
	var bH, bI, bJ, i, bK, bL, Z, e, bM, ax, aa, bN, bO, bP, bQ, bR int32
	var ab, bS, bT, bU, d, ay, az, bV, bW, bX, bY, bZ, b0, b1, r, b2 int32
	var b3, aA, H, j, b4, b5, b6, s, b7, aB, b8, aC, b9, ca, ac, cb int32
	var t, cc, aD, cd, aE, ce, ad, cf, I, cg, ch, ci, aF, cj, ck, aG int32
	var J, aH, cl, cm, cn, aI, co, K, L, N, cp, cq, cr, cs, ct, cu int32
	var ae, cv, cw, cx, aJ, cy, u, cz, aK, cA, O, cB, cC, af, ag, aL int32
	var aM, aN, cD, aO, aP, aQ, aR, P, v, Q, cE, cF, aS, cG, ah, cH int32
	var w, k, l, cI, cJ, cK, n, cL, aT, R, cM, cN, aU, aV, aW, cO int32
	var aX, aY, aZ, cP, cQ, ai, cR, cS, cT, cU, cV, cW, cX, cY, aj, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, a0, c7, c8, c9, da, db, dc, dd, a1 int32
	var de, df, dg, dh, di, dj, dk, x, y, z, A, dl, dm, dn, do, dp int32
	var dq, S, dr, ds, dt, a2, du, dv, B, T, U, dw, dx, dy, ak, al int32
	var am, an, dz, dA, dB, dC, dD, dE, ao, dF, dG, dH int32
	f = 0
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	c = l0
	ap = f
	o = f
j:
	bb = m.G1
	if bb == 2 {
		goto k
	}
	C = f
l:
	bi = m.G1
	if bi != 0 {
		goto m
	}
	g = base.B2i32(c == 0)
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	as = f
	D = g
	p = o
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
r:
	bm = m.G1
	au = 0
	if base.B2i32(bm == au)|base.B2i32(C == au) != 0 {
		goto s
	}
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	E = c
	F = D
x:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(C == 1) != 0 {
		goto y
	}
z:
	dv = m.G1
	if dv == 0 {
		goto A
	}
	B = E
	T = F
	U = p
c:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(C == 2) != 0 {
		goto B
	}
C:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c = a8
	ap = a9
	o = ba
	goto j
d:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = an
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = am
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	m.StepsLeft = b
	return 0
k:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	C = bh
	goto l
m:
	g = ap
	goto n
o:
	if g != 0 {
		B = c
		T = g
		U = o
		goto c
	}
	if c&3 != 0 {
		B = c
		T = g
		U = o
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&31 != 12 {
		B = c
		T = g
		U = o
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ar = aq & -2
	as = ar
	D = ar
	p = aq
	goto p
q:
	W = as
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17998272 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if at != 0 {
		W = at
		goto E
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn2371(m, D, 17998272)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ak = c
		al = D
		am = p
		an = 0
		goto d
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = c + 20
	if p&1 == 0 {
		goto F
	}
	X = av
G:
	br = *(*int32)(unsafe.Add(a, uint32(X+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(X+20)))
	E = base.B2i32(bs&-3 != 0)
	F = br
	goto x
F:
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	X = bq
	goto G
y:
	bu = m.G1
	if bu == 2 {
		goto H
	}
	q = F
	h = E
	aw = f
	Y = f
I:
	bD = m.G1
	if bD == 2 {
		goto J
	}
	i = f
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	e = aw
M:
	bM = m.G1
	ax = 0
	if base.B2i32(bM == ax)|base.B2i32(i == ax) != 0 {
		goto N
	}
	u = q
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	O = Y
Q:
	cB = m.G1
	if cB == 0 {
		goto R
	}
	P = u
	v = h
	Q = O
S:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 1) != 0 {
		goto T
	}
	ah = P
U:
	cH = m.G1
	if cH == 0 {
		aU = ah
		aV = v
		aW = Q
		goto V
	}
	w = ah
	k = v
	l = Q
e:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(i == 2) != 0 {
		goto W
	}
	n = w
X:
	cL = m.G1
	if cL == 0 {
		goto Y
	}
	R = k
Z:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(i == 3) != 0 {
		goto aa
	}
ab:
	aU = n
	aV = R
	aW = l
V:
	cO = m.G1
	if cO == 0 {
		goto ac
	}
	aX = aU
	aY = aV
	aZ = aW
ad:
	cP = m.G1
	if cP == 0 {
		goto ae
	}
	ai = aX
af:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
ah:
	dk = m.G1
	if dk == 0 {
		goto ai
	}
f:
	a2 = 1
	du = m.G1
	if du == a2 {
		ak = E
		al = F
		am = p
		an = a2
		goto d
	}
	goto z
H:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q = bz
	h = bC
	aw = bA
	Y = bB
	goto I
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = A
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(S))) = x
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = z
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	goto f
J:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	i = bJ
	goto K
L:
	bL = m.G0
	Z = bL - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = q
	e = Z
	goto M
N:
	aa = 0
	bN = m.G1
	if bN == 2 {
		goto aj
	}
	d = q
	ay = aa
	az = aa
ak:
	bV = m.G1
	if bV == 2 {
		goto al
	}
	r = aa
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	H = ay
	j = az
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	s = H
aq:
	b7 = m.G1
	if s != 0 {
		goto ar
	}
	aB = 1
as:
	if aB != 0 {
		goto at
	}
	t = s
au:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(r == 1) != 0 {
		goto av
	}
	ad = d
aw:
	cf = m.G1
	if cf == 0 {
		goto ax
	}
	I = ad
ay:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(r == 2) != 0 {
		goto az
	}
	aF = I
aA:
	cj = m.G1
	if cj == 0 {
		goto aB
	}
	aG = aF
aC:
	J = aG
	aH = t
aD:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(r == 3) != 0 {
		goto aE
	}
	aI = J
aF:
	co = m.G1
	if co == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		x = q
		y = h
		z = Y
		A = 0
		goto a
	}
	u = aJ
	goto O
aj:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d = bS
	ay = bU
	az = bT
	goto ak
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = N
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = K
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = j
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aJ = 0
	goto g
al:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	r = b1
	goto am
an:
	b3 = m.G0
	aA = b3 - 16
	m.G0 = aA
	H = base.B2i32(d == 0)
	j = aA
	goto ao
ap:
	if H != 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b5&31 == 5 {
		J = d
		aH = H
		goto aD
	}
h:
	b6 = *(*int32)(unsafe.Add(a, _consts[63]))
	s = b6
	goto aq
ar:
	aB = b7
	goto as
at:
	b8 = m.G1
	aC = 0
	if base.B2i32(b8 == aC)|base.B2i32(r == aC) != 0 {
		goto aH
	}
	ac = s
aI:
	cb = m.G1
	if cb == 0 {
		goto aJ
	}
aK:
	t = ac
	goto au
aH:
	m.StepsLeft = b - 1
	b9 = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		K = d
		L = s
		N = 0
		goto b
	}
	ac = b9
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[63])) = ac
	goto aK
av:
	aD = 0
	m.StepsLeft = b - 1
	cd = Fn7116(m, d, t, aD, aD, d)
	a = m.M
	b = m.StepsLeft
	aE = 1
	ce = m.G1
	if ce == aE {
		K = d
		L = t
		N = aE
		goto b
	}
	ad = cd
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	I = j + 12
	goto ay
az:
	m.StepsLeft = b - 1
	ch = Fn5960(m, I)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		K = I
		L = t
		N = 2
		goto b
	}
	aF = ch
	goto aA
aB:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = ck
	goto aC
aE:
	m.StepsLeft = b - 1
	cm = Fn2635(m, J)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		K = J
		L = aH
		N = 3
		goto b
	}
	aI = cm
	goto aF
aG:
	m.G0 = j + 16
	aJ = aI
	goto g
P:
	aK = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	cA = *(*int32)(unsafe.Add(a, _consts[16]))
	O = cA
	goto Q
R:
	if O != 0 {
		w = u
		k = h
		l = O
		goto e
	}
	cC = m.G0
	af = 16
	ag = cC - af
	m.G0 = ag
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	cD = *(*int32)(unsafe.Add(a, uint32(aM+af)))
	aO = *(*int32)(unsafe.Add(a, uint32(cD+32)))
	m.G0 = ag + af
	aP = base.B2i32(aO == aN)
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aO == aN {
		w = aQ
		k = h
		l = aP
		goto e
	}
	if h != 0 {
		goto aL
	}
	aR = 0
aM:
	P = aQ
	v = aR
	Q = aP
	goto S
aL:
	aR = 6
	goto aM
T:
	m.StepsLeft = b - 1
	cF = Fn5051(m, P, v, 0)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cG = m.G1
	if cG == aS {
		x = P
		y = v
		z = Q
		A = aS
		goto a
	}
	ah = cF
	goto U
W:
	m.StepsLeft = b - 1
	cJ = Fn2672(m, w)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		x = w
		y = k
		z = l
		A = 2
		goto a
	}
	n = cJ
	goto X
Y:
	if n == 0 {
		aX = n
		aY = k
		aZ = l
		goto ad
	}
	if k != 0 {
		goto aN
	}
	aT = 0
aO:
	R = aT
	goto Z
aN:
	aT = 6
	goto aO
aa:
	m.StepsLeft = b - 1
	Fn4087(m, n, R)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		x = n
		y = R
		z = l
		A = 3
		goto a
	}
	goto ab
ac:
	m.G0 = e + 16
	goto f
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = cQ
	goto af
ag:
	cS = m.G1
	if cS == 2 {
		goto aP
	}
	aj = ai
aQ:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto aR
	}
	a0 = 0
aS:
	if base.B2i32(cZ == 0)|base.B2i32(a0 == 0) != 0 {
		goto aT
	}
aU:
	c8 = m.G1
	if c8 == 0 {
		goto aV
	}
aW:
	dj = m.G1
	if dj == 1 {
		x = ai
		y = aY
		z = aZ
		A = 4
		goto a
	}
	goto ah
aP:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aj = cY
	goto aQ
aX:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + a1
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aj
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a1
	goto aW
aR:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a0 = c6
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2453(m, aj, 16861727)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aX
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return 2
B:
	m.StepsLeft = b - 1
	Fn2372(m, B, 16857033)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		ak = B
		al = T
		am = U
		an = 2
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, bb, bc, bd, be, bf, h, bg, bh, bi, bj, bk, bl, bm, f, d int32
	var b, ax, G, r, ay, bn, bo, bp, bq, br, bs, bt, g, bu, bv, az int32
	var aA, bw, x, s, bx, aB, H, t, by, bz, aC, bA, bB, y, bC, aD int32
	var aE, e, aF, bD, aG, I, u, J, bE, aH, z, A, bF, bG, bH, aI int32
	var bI, aJ, B, bJ, aK, aL, aM, aN, K, bK, aO, v, C, bL, W, aP int32
	var bM, bN, bO, aQ, aR, X, aS, Y, D, bP, Z, aT, bQ, bR, aU, L int32
	var N, O, aa, ab, bS, bT, bU, E, bV, bW, aV, aW, aX, P, Q, R int32
	var S, F, bX, aY, ac, ad, ae, af, ag, bY, bZ, T, b0, b1, b2, U int32
	var ah, ai, aj, ak, al, b3, aZ, b4, b5, am, an, ao, ap, V, aq, b6 int32
	var a0, b7, b8, b9, ca, cb, a1, cc, cd, ar, a2, ce, cf, cg, ch, ci int32
	var cj, ck, a3, cl, cm, as, cn, at, au, co, a4, cp, cq, cr, cs, ct int32
	var cu, cv, cw, a5, cx, cy, cz, cA, cB, a6, a7, a8, a9, ba, av, cC int32
	var cD, aw, cE, cF, cG, i, j, k, l, n, o, p, cH, cI, cJ, cK int32
	var cL, cM, q, cN, cO, cP int32
	w = 0
	bb = m.G1
	if bb == 2 {
		goto c
	}
	f = l0
	d = l1
	b = l2
	ax = w
	G = w
	r = w
	ay = w
d:
	bn = m.G1
	if bn == 2 {
		goto e
	}
	g = w
f:
	bu = m.G1
	if bu == 0 {
		goto g
	}
	x = ax
	s = ay
h:
	bx = m.G1
	if bx == 0 {
		goto i
	}
	H = x
	t = G
j:
	by = m.G1
	if by|H == 0 {
		goto k
	}
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(g == aC) != 0 {
		goto l
	}
	y = H
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	aE = r
o:
	e = y
	aF = aE
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	I = f
	u = t
	J = aF
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	z = I
	A = d
t:
	bF = m.G1
	if bF|A == 0 {
		B = z >> 1
		goto u
	}
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	aJ = J
w:
	B = aJ
u:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	aL = z
y:
	aM = aL
	aN = A
	K = B
z:
	bK = m.G1
	if bK == 0 {
		goto A
	}
	v = aM
	C = aN
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	L = v
	N = C
	O = b
	aa = e
	ab = u
D:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	E = O
F:
	bV = m.G1
	if bV == 0 {
		goto G
	}
	aW = L
	aX = ab
H:
	P = aW
	Q = N
	R = E
	S = aa
	F = aX
b:
	bX = m.G1
	if bX == 0 {
		goto I
	}
	aY = P
	ac = Q
	ad = R
	ae = S
	af = F
	ag = K
J:
	bY = m.G1
	if bY == 0 {
		goto K
	}
	T = aY
L:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	b2 = m.G1
	if b2 == 0 {
		goto O
	}
	U = T
	ah = ac
	ai = ad
	aj = ae
	ak = af
	al = ag
P:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	b5 = m.G1
	if b5 == 0 {
		goto S
	}
	am = U
	an = ah
	ao = ai
	ap = aj
	V = ak
	aq = al
T:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	cB = m.G1
	if cB == 0 {
		goto W
	}
	a6 = am
	a7 = an
	a8 = ao
	a9 = ap
	ba = V
	av = aq
X:
	cC = m.G1
	if cC == 0 {
		goto Y
	}
	aw = a6
Z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
ab:
	cG = m.G1
	if cG == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = bg
	d = bm
	b = bh
	ax = bi
	G = bj
	r = bk
	ay = bl
	goto d
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = p
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = s
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	m.StepsLeft = c
	return 0
e:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	g = bt
	goto f
g:
	bv = m.G0
	az = 16
	aA = bv - az
	m.G0 = aA
	bw = *(*int32)(unsafe.Add(a, uint32(b+az)))
	x = base.B2i32(bw == 0)
	s = aA
	goto h
i:
	if x != 0 {
		aY = f
		ac = d
		ad = b
		ae = x
		af = G
		ag = r
		goto J
	}
	if uint32(f-3) <= 4294967293 {
		U = f
		ah = d
		ai = b
		aj = x
		ak = G
		al = r
		goto P
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	H = base.B2i32(aB&1 == 0)
	t = aB
	goto j
k:
	e = t >> 1
	aF = r
	goto p
l:
	m.StepsLeft = c - 1
	bA = Fn5403(m, b, t)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		i = f
		j = d
		k = b
		l = H
		n = t
		o = r
		p = 0
		goto a
	}
	y = bA
	goto m
n:
	aD = base.B2i32(y < 0)
	if y < 0 {
		am = f
		an = d
		ao = b
		ap = y
		V = t
		aq = aD
		goto T
	}
	aE = aD
	goto o
q:
	aG = 2
	I = base.B2i32(uint32(f) < uint32(aG))
	u = aG
	J = 10
	goto r
s:
	if I != 0 {
		aM = I
		aN = d
		K = J
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = aH
	A = base.B2i32(aH&1 == 0)
	goto t
v:
	m.StepsLeft = c - 1
	bH = Fn4254(m, z)
	a = m.M
	c = m.StepsLeft
	aI = 1
	bI = m.G1
	if bI == aI {
		i = z
		j = A
		k = b
		l = e
		n = u
		o = J
		p = aI
		goto a
	}
	aJ = bH
	goto w
x:
	aK = base.B2i32(B < 0)
	if B < 0 {
		a6 = aK
		a7 = A
		a8 = b
		a9 = e
		ba = u
		av = B
		goto X
	}
	aL = aK
	goto y
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b+28)))
	v = aO
	C = base.B2i32(aO <= e)
	goto B
C:
	if C != 0 {
		P = v
		Q = C
		R = b
		S = e
		F = u
		goto b
	}
	if e < 0 {
		goto ad
	}
	aP = e
ae:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bM&32 != 0 {
		goto af
	}
	aQ = b + 36
	aR = aQ
	X = aQ + v<<2
ag:
	aS = 2
	Y = aP << (uint(aS) % 32)
	D = *(*int32)(unsafe.Add(a, uint32(aR+Y)))
	if D < 0 {
		P = X
		Q = Y
		R = b
		S = D
		F = aS
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aT = Z + 16
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if bQ&32 != 0 {
		goto ah
	}
	aU = aT
ai:
	L = bP - D
	N = aU + D
	O = s + 12
	aa = D
	ab = Z
	goto D
ad:
	W = v + e
	if W <= 0 {
		P = v
		Q = C
		R = b
		S = W
		F = u
		goto b
	}
	aP = W
	goto ae
af:
	bN = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bO = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aR = bN
	X = bO
	goto ag
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bR
	goto ai
E:
	m.StepsLeft = c - 1
	bT = Fn1633(m, N, L, O, 0, K, 7)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = L
		j = N
		k = O
		l = aa
		n = ab
		o = K
		p = 2
		goto a
	}
	E = bT
	goto F
G:
	bW = base.B2i32(E == 2)
	if E == 2 {
		goto aj
	}
	aV = E
ak:
	aW = bW
	aX = aV
	goto H
aj:
	aV = 1
	goto ak
I:
	m.G0 = s + 16
	m.StepsLeft = c
	return F
K:
	bZ = *(*int32)(unsafe.Add(a, _consts[23]))
	T = bZ
	goto L
M:
	m.StepsLeft = c - 1
	Fn2345(m, T, 16887532, 0)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = T
		j = ac
		k = ad
		l = ae
		n = af
		o = ag
		p = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aZ = 1
	m.StepsLeft = c - 1
	Fn6954(m, U, aZ, 2)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == aZ {
		i = U
		j = ah
		k = ai
		l = aj
		n = ak
		o = al
		p = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	a0 = 0
	b7 = m.G1
	if b7 == 2 {
		goto al
	}
	ar = V
	a2 = a0
am:
	ce = m.G1
	if ce == 2 {
		goto an
	}
	a3 = a0
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	at = ar
	au = a2
aq:
	co = m.G1
	a4 = 0
	if base.B2i32(co == a4)|base.B2i32(a3 == a4) != 0 {
		goto ar
	}
as:
	cq = m.G1
	if cq == 0 {
		goto at
	}
au:
	cA = m.G1
	if cA == 1 {
		i = am
		j = an
		k = ao
		l = ap
		n = V
		o = aq
		p = 5
		goto a
	}
	goto V
al:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(a1)))
	cd = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ar = cc
	a2 = cd
	goto am
av:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = at
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = au
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	goto au
an:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a3 = ck
	goto ao
ap:
	cm = m.G0
	as = cm - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	cn = *(*int32)(unsafe.Add(a, _consts[64]))
	at = cn
	au = as
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn2345(m, at, 16960823, au)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto av
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	cD = *(*int32)(unsafe.Add(a, _consts[27]))
	aw = cD
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn2345(m, aw, 16883360, s)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = aw
		j = a7
		k = a8
		l = a9
		n = ba
		o = av
		p = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a5, a6, a7, a8, a9, i, ba, bb, bc, bd, be, bf, bg, an, j int32
	var ao, ap, aq, ar, as, bh, bi, bj, bk, bl, bm, bn, o, bo, at, au int32
	var av, r, e, k, aw, ax, ay, bp, bq, f, l, g, br, az, p, s int32
	var aA, aB, t, bs, aC, bt, u, E, bu, aD, bv, bw, d, bx, by, aE int32
	var bz, F, G, bA, bB, aF, bC, H, bD, bE, aG, U, V, bF, aH, W int32
	var aI, X, bG, aJ, I, aK, aL, aM, bH, aN, v, J, aO, Y, bI, bJ int32
	var K, bK, bL, bM, h, bN, Z, aP, aa, aQ, ab, aR, bO, w, L, aS int32
	var ac, ad, bP, bQ, N, bR, bS, bT, O, bU, bV, ae, aT, P, aU, aV int32
	var bW, af, bX, aW, aX, ag, ah, ai, Q, aj, bY, bZ, x, R, ak, aY int32
	var aZ, b0, S, a0, a1, a2, b1, al, am, a3, T, b2, b3, b4, a4, b5 int32
	var b6, c, b7, y, z, A, B, C, D, b8, b9, ca, cb, cc, cd, n int32
	var ce, cf, cg int32
	q = 0
	a5 = m.G1
	if a5 == 2 {
		goto c
	}
	an = l0
	j = l1
	ao = l2
	ap = q
	aq = q
	ar = q
	as = q
d:
	bh = m.G1
	if bh == 2 {
		goto e
	}
	o = q
f:
	bo = m.G1
	if bo == 0 {
		goto g
	}
	av = ap
	r = as
h:
	e = an
	k = ao
	aw = av
	ax = aq
	ay = ar
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto j
	}
	f = aw
	l = ax
	g = ay
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	az = g
m:
	p = e
	s = k
	aA = f
	aB = l
	t = az
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto o
	}
	u = aA
	E = aB
p:
	bu = m.G1
	aD = 0
	if base.B2i32(bu == aD)|base.B2i32(o == aD) != 0 {
		goto q
	}
	d = E
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	F = s
	G = u
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	H = G
x:
	bD = m.G1
	if bD != 0 {
		goto y
	}
	if H != 0 {
		c = H
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = base.B2i32(bE == 0)
z:
	U = H
	V = aG
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
	aI = p
	X = t
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
	aJ = aI
	I = V
	aK = U
	aL = d
	aM = X
E:
	bH = m.G1
	if bH != 0 {
		goto F
	}
	aN = 1
G:
	v = aJ
	J = aN
	aO = aL
	Y = aM
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto I
	}
	K = aO
J:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	h = K
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	aQ = v
	ab = J
	aR = Y
N:
	bO = m.G1
	if bO == 0 {
		c = ab
		goto a
	}
	w = aQ
	L = I
	aS = ab
	ac = h
	ad = aR
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	N = aS
Q:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(o == 3) != 0 {
		goto R
	}
	O = N
S:
	bU = m.G1
	if bU == 0 {
		goto T
	}
	ae = w
	aT = L
	P = O
	aU = ac
	aV = ad
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	aW = aU
	aX = aV
W:
	ag = ae
	ah = aT
	ai = P
	Q = aW
	aj = aX
X:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	x = ag
	R = ah
	ak = ai
	aY = Q
	aZ = aj
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	al = x
	am = ak
	a3 = aY
	T = aZ
ab:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(o == 4) != 0 {
		goto ac
	}
	a4 = am
ad:
	b5 = m.G1
	if b5 == 0 {
		goto ae
	}
af:
	c = a4
a:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 28
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	be = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = ba
	j = bg
	ao = bb
	ap = bc
	aq = bd
	ar = be
	as = bf
	goto d
b:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = D
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = r
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 28
	m.StepsLeft = b
	return 0
e:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	o = bn
	goto f
g:
	at = m.G0
	au = at - 16
	m.G0 = au
	av = at
	r = au
	goto h
j:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 0
	l = 20
	g = bq - 5
	goto k
l:
	switch g {
	case 0:
		w = e
		L = k
		aS = f
		ac = l
		ad = g
		goto O
	case 1:
		x = e
		R = k
		ak = f
		aY = l
		aZ = g
		goto Z
	case 2:
		ae = e
		aT = k
		P = f
		aU = l
		aV = g
		goto U
	case 3:
	case 4:
		aJ = e
		I = k
		aK = f
		aL = l
		aM = g
		goto E
	case 5:
		ag = e
		ah = k
		ai = f
		Q = l
		aj = g
		goto X
	default:
		c = f
		goto a
	}
	az = 0
	goto m
o:
	aC = p + 4
	bt = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = aC
	E = bt
	goto p
q:
	m.StepsLeft = b - 1
	bv = Fn5432(m, E, j, s)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		y = p
		z = s
		A = u
		B = E
		C = t
		D = 0
		goto b
	}
	d = bv
	goto r
s:
	if d < 0 {
		goto ah
	}
	if d == 2 {
		goto ai
	}
	goto t
ah:
	c = d
	goto a
ai:
	c = d
	goto a
u:
	aE = 0
	if s == aE {
		U = u
		V = aE
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	F = bz
	G = r + 12
	goto v
w:
	m.StepsLeft = b - 1
	bB = Fn5438(m, F, G, j)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bC = m.G1
	if bC == aF {
		y = p
		z = F
		A = G
		B = d
		C = t
		D = aF
		goto b
	}
	H = bB
	goto x
y:
	aG = F
	goto z
B:
	aH = d | t
	W = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if W != 0 {
		p = W
		s = V
		aA = U
		aB = d
		t = aH
		goto n
	}
	aI = W
	X = aH
	goto C
D:
	c = X
	goto a
F:
	aN = aK
	goto G
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	K = bJ
	goto J
K:
	m.StepsLeft = b - 1
	bL = Fn5432(m, K, j, I)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		y = v
		z = I
		A = J
		B = K
		C = Y
		D = 2
		goto b
	}
	h = bL
	goto L
M:
	if h < 0 {
		goto aj
	}
	Z = base.B2i32(h != 2)
	if Z == 0 {
		goto ak
	}
	aP = J & h
	aa = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aa != 0 {
		v = aa
		J = aP
		aO = h
		Y = Z
		goto H
	}
	aQ = aa
	ab = aP
	aR = Z
	goto N
aj:
	c = h
	goto a
ak:
	c = h
	goto a
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(w+8)))
	N = bQ
	goto Q
R:
	m.StepsLeft = b - 1
	bS = Fn5432(m, N, j, L)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		y = w
		z = L
		A = N
		B = ac
		C = ad
		D = 3
		goto b
	}
	O = bS
	goto S
T:
	if O != 1 {
		c = O
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w+12)))
	c = base.B2i32(bV != 0)
	goto a
V:
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bX = base.B2i32(base.I32_popcnt(af) != 1)
	if base.I32_popcnt(af) != 1 {
		c = P
		goto a
	}
	if 3 < uint32(base.I32_ctz(af)-10) {
		c = P
		goto a
	}
	aW = 8
	aX = bX
	goto W
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+Q)))
	e = bZ
	k = ah
	aw = ai
	ax = Q
	ay = aj
	goto i
aa:
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if S&16 != 0 {
		c = ak
		goto a
	}
	if S&8 == 0 {
		a1 = x + 4
		a2 = S | 16
		*(*int32)(unsafe.Add(a, uint32(a1))) = a2
		b1 = *(*int32)(unsafe.Add(a, uint32(x+24)))
		al = b1
		am = a2
		a3 = S
		T = a1
		goto ab
	}
	if R != 0 {
		goto al
	}
	a0 = 1
am:
	c = a0
	goto a
al:
	a0 = 2
	goto am
ac:
	m.StepsLeft = b - 1
	b3 = Fn5432(m, al, j, R)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		y = al
		z = R
		A = am
		B = a3
		C = T
		D = 4
		goto b
	}
	a4 = b3
	goto ad
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = b6 & -17
	goto af
ag:
	m.G0 = r + 16
	m.StepsLeft = b
	return c
}
func Fn5630(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bR, bS, bT, bU, bV, n, bW, bX, bY, bZ, b0, c, aP, aQ, aR int32
	var d, b1, b2, b3, b4, b5, b6, b7, e, b8, b9, X, aS, ca, p, Y int32
	var q, cb, cc, r, cd, aT, Z, ce, cf, cg, ch, ci, s, cj, ck, cl int32
	var cm, aa, t, aU, aV, cn, co, cp, cq, cr, cs, ct, aW, cu, cv, ab int32
	var aX, ac, ad, cw, aY, aZ, cx, cy, a0, cz, cA, cB, cC, cD, cE, cF int32
	var u, cG, cH, cI, a1, cJ, v, cK, cL, w, cM, ae, cN, cO, cP, cQ int32
	var cR, x, cS, cT, cU, cV, af, y, a2, a3, cW, cX, cY, cZ, c0, c1 int32
	var c2, a4, c3, c4, ag, a5, ah, ai, c5, a6, a7, c6, c7, a8, c8, c9 int32
	var da, db, dc, dd, de, z, df, dg, dh, a9, ba, di, A, dj, dk, B int32
	var dl, aj, dm, dn, do, dp, dq, C, dr, ds, dt, du, ak, D, bb, bc int32
	var dv, dw, dx, dy, dz, dA, dB, bd, dC, dD, al, be, am, an, dE, bf int32
	var bg, dF, dG, bh, dH, dI, dJ, dK, dL, dM, dN, E, dO, dP, dQ, bi int32
	var dR, F, dS, dT, G, dU, ao, dV, dW, dX, dY, dZ, H, d0, d1, d2 int32
	var d3, ap, I, bj, bk, d4, d5, d6, d7, d8, d9, ea, bl, eb, ec, aq int32
	var bm, ar, as, ed, bn, bo, ee, ef, bp, eg, eh, ei, ej, ek, el, em int32
	var J, en, eo, ep, bq, eq, K, er, es, L, et, at, eu, ev, ew, ex int32
	var ey, N, ez, eA, eB, eC, au, O, br, bs, eD, eE, eF, eG, eH, eI int32
	var eJ, bt, eK, eL, av, bu, aw, ax, eM, bv, bw, eN, eO, bx, eP, eQ int32
	var eR, eS, eT, eU, eV, P, eW, eX, eY, by, eZ, Q, e0, bz, bA, bB int32
	var e1, e2, bC, bD, R, S, bE, bF, e3, ay, e4, e5, e6, e7, e8, j int32
	var e9, fa, fb, fc, fd, fe, az, aA, aB, aC, bG, bH, ff, fg, fh, fi int32
	var fj, fk, fl, bI, fm, fn, aD, bJ, aE, aF, fo, bK, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, k, fy, fz, fA, fB, fC, aG, aH, fD, fE, T int32
	var fF, fG, fH, bL, aI, aJ, fI, fJ, U, fK, fL, fM, bM, aK, aL, fN int32
	var fO, V, fP, fQ, fR, bN, aM, aN, fS, fT, W, fU, fV, fW, bO, bP int32
	var bQ, fX, fY, aO, fZ, f0, f1, f, g, h, i, f2, f3, f4, f5, f6 int32
	var f7, o, f8, f9, ga int32
	_ = fp
	l = 0
	bR = m.G1
	if bR == 2 {
		goto h
	}
	c = l0
	aP = l
	aQ = l
	aR = l
	d = l
i:
	b1 = m.G1
	if b1 == 2 {
		goto j
	}
	e = l
k:
	b8 = m.G1
	if b8 == 0 {
		goto l
	}
	p = aP
	Y = aQ
	q = aR
m:
	cb = m.G1
	if cb == 0 {
		goto n
	}
	r = p
o:
	cd = m.G1
	aT = 0
	if base.B2i32(cd == aT)|base.B2i32(e == aT) != 0 {
		goto p
	}
	v = r
q:
	cK = m.G1
	if cK == 0 {
		goto r
	}
	w = v
s:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	A = w
u:
	dj = m.G1
	if dj == 0 {
		goto v
	}
	B = A
w:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	F = B
y:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	G = F
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	K = G
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	L = K
E:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	Q = L
G:
	e0 = m.G1
	if e0 == 0 {
		goto H
	}
	bA = Q
I:
	bB = bA
J:
	e1 = m.G1
	e2 = m.G1
	if e2 != 0 {
		goto K
	}
	bC = q + 244
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	R = bC
	S = bD
	bE = base.B2i32(bD == 2)
L:
	if bE != 0 {
		goto M
	}
	bF = 1
N:
	if bF != 0 {
		goto O
	}
P:
	fC = m.G1
	if fC == 0 {
		goto Q
	}
	aG = R
	aH = S
R:
	fD = m.G1
	if fD == 0 {
		goto S
	}
	T = c
T:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	fH = m.G1
	if fH == 0 {
		goto W
	}
	bL = T
	aI = aG
	aJ = aH
X:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
	U = bL
Z:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	fM = m.G1
	if fM == 0 {
		goto ac
	}
	bM = U
	aK = aI
	aL = aJ
ad:
	fN = m.G1
	if fN == 0 {
		goto ae
	}
	V = bM
af:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	fR = m.G1
	if fR == 0 {
		goto ai
	}
	bN = V
	aM = aK
	aN = aL
aj:
	fS = m.G1
	if fS == 0 {
		goto ak
	}
	W = bN
al:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
an:
	fW = m.G1
	if fW == 0 {
		goto ao
	}
	bO = W
	bP = aM
	bQ = aN
ap:
	fX = m.G1
	if fX == 0 {
		goto aq
	}
	aO = bO
ar:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	f1 = m.G1
	if f1 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bW
	aP = b0
	aQ = bX
	aR = bY
	d = bZ
	goto i
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = i
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 20
	m.StepsLeft = b
	return 0
j:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e = b7
	goto k
l:
	b9 = m.G0
	X = b9 - 16
	m.G0 = X
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aS
	ca = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	p = base.B2i32(c == 2)
	Y = X
	q = ca
	goto m
n:
	if p != 0 {
		bB = p
		goto J
	}
	cc = *(*int32)(unsafe.Add(a, _consts[65]))
	r = cc
	goto o
p:
	Z = 0
	ce = m.G1
	if ce == 2 {
		goto av
	}
	aa = c
	t = r
	aU = Z
	aV = Z
aw:
	cn = m.G1
	if cn == 2 {
		goto ax
	}
	aW = Z
ay:
	cu = m.G1
	if cu == 0 {
		goto az
	}
	ac = aU
	ad = aV
aA:
	cw = m.G1
	aY = 0
	if base.B2i32(cw == aY)|base.B2i32(aW == aY) != 0 {
		goto aB
	}
	a0 = t
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cJ = m.G1
	if cJ == 1 {
		f = c
		g = r
		h = d
		i = 0
		goto a
	}
	v = a1
	goto q
av:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aa = cj
	t = ck
	aU = cm
	aV = cl
	goto aw
aE:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aZ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ac
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a1 = 0
	goto b
ax:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aW = ct
	goto ay
az:
	cv = m.G0
	ab = cv - 16
	m.G0 = ab
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aX
	ac = aX
	ad = ab
	goto aA
aB:
	aZ = 0
	m.StepsLeft = b - 1
	cx = Fn6988(m, ac, aa, t, aZ)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aE
	}
	a0 = cx
	goto aC
aD:
	m.G0 = ad + 16
	a1 = a0
	goto b
r:
	if v == 0 {
		aG = v
		aH = d
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, _consts[66]))
	w = cL
	goto s
t:
	ae = 0
	cN = m.G1
	if cN == 2 {
		goto aF
	}
	af = c
	y = w
	a2 = ae
	a3 = ae
aG:
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	a4 = ae
aI:
	c3 = m.G1
	if c3 == 0 {
		goto aJ
	}
	ah = a2
	ai = a3
aK:
	c5 = m.G1
	a6 = 0
	if base.B2i32(c5 == a6)|base.B2i32(a4 == a6) != 0 {
		goto aL
	}
	a8 = y
aM:
	c8 = m.G1
	if c8 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = 1
	di = m.G1
	if di == ba {
		f = c
		g = w
		h = d
		i = ba
		goto a
	}
	A = a9
	goto u
aF:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	af = cS
	y = cT
	a2 = cV
	a3 = cU
	goto aG
aO:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = a7
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ah
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	a9 = 0
	goto c
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a4 = c2
	goto aI
aJ:
	c4 = m.G0
	ag = c4 - 16
	m.G0 = ag
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a5
	ah = a5
	ai = ag
	goto aK
aL:
	a7 = 0
	m.StepsLeft = b - 1
	c6 = Fn6988(m, ah, af, y, a7)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aO
	}
	a8 = c6
	goto aM
aN:
	m.G0 = ai + 16
	a9 = a8
	goto c
v:
	if A == 0 {
		bL = c
		aI = A
		aJ = d
		goto X
	}
	dk = *(*int32)(unsafe.Add(a, _consts[67]))
	B = dk
	goto w
x:
	aj = 0
	dm = m.G1
	if dm == 2 {
		goto aP
	}
	ak = c
	D = B
	bb = aj
	bc = aj
aQ:
	dv = m.G1
	if dv == 2 {
		goto aR
	}
	bd = aj
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
	am = bb
	an = bc
aU:
	dE = m.G1
	bf = 0
	if base.B2i32(dE == bf)|base.B2i32(bd == bf) != 0 {
		goto aV
	}
	bh = D
aW:
	dH = m.G1
	if dH == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dR = m.G1
	if dR == 1 {
		f = c
		g = B
		h = d
		i = 2
		goto a
	}
	F = bi
	goto y
aP:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	ds = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	du = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ak = dr
	D = ds
	bb = du
	bc = dt
	goto aQ
aY:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bg
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = am
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bi = 0
	goto d
aR:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bd = dB
	goto aS
aT:
	dD = m.G0
	al = dD - 16
	m.G0 = al
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = be
	am = be
	an = al
	goto aU
aV:
	bg = 0
	m.StepsLeft = b - 1
	dF = Fn6988(m, am, ak, D, bg)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aY
	}
	bh = dF
	goto aW
aX:
	m.G0 = an + 16
	bi = bh
	goto d
z:
	if F == 0 {
		bM = c
		aK = F
		aL = d
		goto ad
	}
	dT = *(*int32)(unsafe.Add(a, _consts[68]))
	G = dT
	goto A
B:
	ao = 0
	dV = m.G1
	if dV == 2 {
		goto aZ
	}
	ap = c
	I = G
	bj = ao
	bk = ao
a0:
	d4 = m.G1
	if d4 == 2 {
		goto a1
	}
	bl = ao
a2:
	eb = m.G1
	if eb == 0 {
		goto a3
	}
	ar = bj
	as = bk
a4:
	ed = m.G1
	bn = 0
	if base.B2i32(ed == bn)|base.B2i32(bl == bn) != 0 {
		goto a5
	}
	bp = I
a6:
	eg = m.G1
	if eg == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eq = m.G1
	if eq == 1 {
		f = c
		g = G
		h = d
		i = 3
		goto a
	}
	K = bq
	goto C
aZ:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 16
	dZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ap = d0
	I = d1
	bj = d3
	bk = d2
	goto a0
a8:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bo
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ap
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ar
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	bq = 0
	goto e
a1:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bl = ea
	goto a2
a3:
	ec = m.G0
	aq = ec - 16
	m.G0 = aq
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bm
	ar = bm
	as = aq
	goto a4
a5:
	bo = 0
	m.StepsLeft = b - 1
	ee = Fn6988(m, ar, ap, I, bo)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto a8
	}
	bp = ee
	goto a6
a7:
	m.G0 = as + 16
	bq = bp
	goto e
D:
	if K == 0 {
		bN = c
		aM = K
		aN = d
		goto aj
	}
	es = *(*int32)(unsafe.Add(a, _consts[69]))
	L = es
	goto E
F:
	at = 0
	eu = m.G1
	if eu == 2 {
		goto a9
	}
	au = c
	O = L
	br = at
	bs = at
ba:
	eD = m.G1
	if eD == 2 {
		goto bb
	}
	bt = at
bc:
	eK = m.G1
	if eK == 0 {
		goto bd
	}
	aw = br
	ax = bs
be:
	eM = m.G1
	bv = 0
	if base.B2i32(eM == bv)|base.B2i32(bt == bv) != 0 {
		goto bf
	}
	bx = O
bg:
	eP = m.G1
	if eP == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eZ = m.G1
	if eZ == 1 {
		f = c
		g = L
		h = d
		i = 4
		goto a
	}
	Q = by
	goto G
a9:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(N)))
	eA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	au = ez
	O = eA
	br = eC
	bs = eB
	goto ba
bi:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bw
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(P))) = au
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	by = 0
	goto f
bb:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bt = eJ
	goto bc
bd:
	eL = m.G0
	av = eL - 16
	m.G0 = av
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bu
	aw = bu
	ax = av
	goto be
bf:
	bw = 0
	m.StepsLeft = b - 1
	eN = Fn6988(m, aw, au, O, bw)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bi
	}
	bx = eN
	goto bg
bh:
	m.G0 = ax + 16
	by = bx
	goto f
H:
	bz = base.B2i32(Q == 0)
	if Q == 0 {
		bO = c
		bP = bz
		bQ = d
		goto ap
	}
	bA = bz
	goto I
K:
	R = bB
	S = d
	bE = d
	goto L
M:
	bF = e1
	goto N
O:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 5) != 0 {
		goto bj
	}
bk:
	goto P
bj:
	ay = 0
	e4 = m.G1
	if e4 == 2 {
		goto bl
	}
	az = 3348
	aA = S
	aB = 3349
	aC = q
	bG = ay
	bH = ay
bm:
	ff = m.G1
	if ff == 2 {
		goto bn
	}
	bI = ay
bo:
	fm = m.G1
	if fm == 0 {
		goto bp
	}
	aE = bG
	aF = bH
bq:
	fo = m.G1
	bK = 0
	if base.B2i32(fo == bK)|base.B2i32(bI == bK) != 0 {
		goto br
	}
bs:
	fr = m.G1
	if fr == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fB = m.G1
	if fB == 1 {
		f = c
		g = R
		h = S
		i = 5
		goto a
	}
	goto bk
bl:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 24
	e8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	fa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(j)+20))
	az = e9
	aA = fa
	aB = fb
	aC = fc
	bG = fe
	bH = fd
	goto bm
bu:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 24
	goto g
bn:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bI = fl
	goto bo
bp:
	fn = m.G0
	aD = fn - 16
	m.G0 = aD
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bJ
	aE = bJ
	aF = aD
	goto bq
br:
	m.StepsLeft = b - 1
	fp = Fn2501(m, aE, az, aA, aB, aC)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto bu
	}
	goto bs
bt:
	m.G0 = aF + 16
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	m.G0 = Y + 16
	m.StepsLeft = b
	return c
S:
	fE = *(*int32)(unsafe.Add(a, _consts[27]))
	T = fE
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16839221, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		f = T
		g = aG
		h = aH
		i = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	fJ = *(*int32)(unsafe.Add(a, _consts[27]))
	U = fJ
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16838740, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		f = U
		g = aI
		h = aJ
		i = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fO = *(*int32)(unsafe.Add(a, _consts[27]))
	V = fO
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16822994, 0)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		f = V
		g = aK
		h = aL
		i = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fT = *(*int32)(unsafe.Add(a, _consts[27]))
	W = fT
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16792143, 0)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		f = W
		g = aM
		h = aN
		i = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	fY = *(*int32)(unsafe.Add(a, _consts[27]))
	aO = fY
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, aO, 16786523, 0)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = aO
		g = bP
		h = bQ
		i = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5703(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a8, a9, ba, bb, bc, r, bd, be, bf, bg, bh, s, aw, X, k int32
	var l, bi, bj, bk, bl, bm, bn, bo, d, bp, bq, ax, Y, ay, br, bs int32
	var J, bt, bu, Z, az, bv, aA, bw, bx, K, aB, aC, by, aD, L, aa int32
	var bz, aE, N, bA, bB, bC, bD, bE, o, bF, bG, bH, bI, bJ, bK, O int32
	var ab, ac, ad, ae, aF, bL, bM, bN, bO, bP, bQ, bR, aG, bS, bT, af int32
	var bU, aH, bV, bW, aI, bX, bY, bZ, b0, b1, b2, b3, p, b4, b5, b6 int32
	var aJ, b7, ag, b8, c, aK, t, b9, u, ca, P, Q, v, cb, aL, cc int32
	var aM, cd, ce, cf, aN, R, cg, aO, aP, ah, S, w, ch, x, aQ, ai int32
	var aj, ak, ci, cj, ck, aR, aS, cl, al, cm, am, cn, T, y, n, co int32
	var cp, cq, cr, U, z, cs, aT, A, B, ct, aU, aV, an, C, D, cu int32
	var V, ao, ap, cv, cw, cx, aq, cy, cz, W, cA, cB, aW, aX, aY, aZ int32
	var cC, a0, a1, a2, ar, a3, cD, E, F, G, H, cE, cF, cG, as, at int32
	var au, av, cH, cI, cJ, a4, a5, a6, a7, cK, cL, cM, e, f, g, h int32
	var i, j, cN, cO, cP, cQ, cR, cS, I, cT, cU, cV int32
	q = 0
	a8 = m.G1
	if a8 == 2 {
		goto d
	}
	s = l0
	aw = q
	X = q
	k = q
	l = q
e:
	bi = m.G1
	if bi == 2 {
		goto f
	}
	d = q
g:
	bp = m.G1
	if bp == 0 {
		goto h
	}
	J = aw
i:
	bt = m.G1
	if bt == 0 {
		goto j
	}
	L = J
	aa = X
k:
	bz = m.G1
	aE = 0
	if base.B2i32(bz == aE)|base.B2i32(d == aE) != 0 {
		goto l
	}
	ag = s
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	c = ag
	aK = L
	t = aa
o:
	b9 = m.G1
	if b9 != 0 {
		goto p
	}
	u = base.B2i32(c == 0)
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	Q = u
	v = t
s:
	cb = m.G1
	if v != 0 {
		goto t
	}
	aL = 1
u:
	if aL != 0 {
		goto v
	}
	R = Q
w:
	cg = m.G1
	if cg == 0 {
		goto x
	}
	ah = R
	S = v
	w = k
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	aj = ah
	ak = l
A:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	aR = aj
	aS = ak
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
	T = aR
	y = S
	n = aS
G:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
I:
	cq = m.G1
	if cq == 0 {
		goto J
	}
	U = T
	z = w
K:
	cs = m.G1
	if cs == 0 {
		goto L
	}
	A = U
	B = y
M:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	an = A
	C = B
	D = z
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
	ap = an
Q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
S:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	aq = ap
U:
	cy = m.G1
	if cy|D&1 == 0 {
		goto V
	}
	W = n
W:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
Y:
	aW = aq
	aX = C
	aY = D
	aZ = W
Z:
	cC = m.G1
	if cC != 0 {
		goto aa
	}
	a0 = c
ab:
	a1 = aW
	a2 = aX
	ar = a0
	a3 = aZ
ac:
	cD = m.G1
	if cD == 0 {
		goto ad
	}
	E = a1
	F = a2
	G = ar
	H = a3
b:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
af:
	cG = m.G1
	if cG == 0 {
		goto ag
	}
	as = E
	at = F
	au = G
	av = H
ah:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	cJ = m.G1
	if cJ == 0 {
		goto ak
	}
	a4 = as
	a5 = at
	a6 = au
	a7 = av
al:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	be = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bd
	aw = bh
	X = be
	k = bf
	l = bg
	goto e
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = j
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	m.StepsLeft = b
	return 0
f:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	d = bo
	goto g
h:
	bq = m.G0
	ax = 16
	Y = bq - ax
	m.G0 = Y
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ay
	br = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bs = Fn6941(m, br)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + ax
	J = base.B2i32(bs != 0)
	goto i
j:
	if J != 0 {
		c = s
		aK = J
		t = X
		goto o
	}
	bu = m.G0
	Z = bu - 16
	m.G0 = Z
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	bv = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	aA = Fn6958(m, bv)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto ap
	}
	K = 0
aq:
	m.G0 = Z + 16
	aB = 0
	aC = base.B2i32(K&1 == aB)
	if aC == aB {
		goto ar
	}
	m.StepsLeft = b - 1
	by = Fn6298(m, K)
	a = m.M
	b = m.StepsLeft
	aD = by
as:
	L = aD
	aa = aC
	goto k
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+32)))
	K = bx
	goto aq
ar:
	aD = K<<8 | 14
	goto as
l:
	N = 0
	bA = m.G1
	if bA == 2 {
		goto at
	}
	O = s
	ab = L
	ac = N
	ad = N
	ae = 3423
	aF = N
au:
	bL = m.G1
	if bL == 2 {
		goto av
	}
	aG = N
aw:
	bS = m.G1
	if bS == 0 {
		goto ax
	}
	af = aF
ay:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(aG == aH) != 0 {
		goto az
	}
	aI = O
aA:
	bX = m.G1
	if bX == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b7 = m.G1
	if b7 == 1 {
		e = s
		f = L
		g = aa
		h = k
		i = l
		j = 0
		goto a
	}
	ag = aJ
	goto m
at:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	O = bF
	ab = bG
	ac = bH
	ad = bI
	ae = bJ
	aF = bK
	goto au
aC:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = af
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	aJ = 0
	goto c
av:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aG = bR
	goto aw
ax:
	m.StepsLeft = b - 1
	bT = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	af = bT
	goto ay
az:
	m.StepsLeft = b - 1
	bV = Fn2194(m, O, ab, ac, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto aC
	}
	aI = bV
	goto aA
aB:
	aJ = aI
	goto c
n:
	m.StepsLeft = b
	return ag
p:
	u = aK
	goto q
r:
	if u != 0 {
		E = u
		F = t
		G = k
		H = l
		goto b
	}
	if c&3 != 0 {
		E = u
		F = t
		G = k
		H = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&2048 != 0 {
		E = P
		F = t
		G = k
		H = l
		goto b
	}
	Q = P
	v = base.B2i32(P&16415 != 16389)
	goto s
t:
	aL = cb
	goto u
v:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 1) != 0 {
		goto aD
	}
aE:
	ce = m.G1
	if ce != 0 {
		goto aF
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = cf
aG:
	R = aN
	goto w
aD:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cd = m.G1
	if cd == aM {
		e = c
		f = Q
		g = v
		h = k
		i = l
		j = aM
		goto a
	}
	goto aE
aF:
	aN = Q
	goto aG
x:
	if R&31 != 12 {
		as = R
		at = v
		au = k
		av = l
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = aO & -2
	ah = aP
	S = aP
	w = aO
	goto y
z:
	x = ah
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = base.B2i32(x == 18004156)
	if x == 18004156 {
		aR = x
		aS = aQ
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if ai != 0 {
		x = ai
		goto aH
	}
	aj = ai
	ak = aQ
	goto A
B:
	m.StepsLeft = b - 1
	Fn2371(m, S, 18004156)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		e = c
		f = aj
		g = S
		h = w
		i = ak
		j = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	al = c + 20
	if w&1 == 0 {
		goto aI
	}
	am = al
aJ:
	cn = *(*int32)(unsafe.Add(a, uint32(am+12)))
	T = am
	y = cn
	n = al
	goto G
aI:
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	am = cm
	goto aJ
H:
	m.StepsLeft = b - 1
	Fn5658(m, c, 3426, c)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		e = c
		f = T
		g = y
		h = w
		i = n
		j = 3
		goto a
	}
	goto I
J:
	cr = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = base.B2i32(cr == y)
	z = 2
	goto K
L:
	if U != 0 {
		a1 = U
		a2 = y
		ar = z
		a3 = n
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aT
	B = base.B2i32(33554431 < uint32(aT))
	goto M
N:
	if B != 0 {
		aW = A
		aX = B
		aY = z
		aZ = n
		goto Z
	}
	if A&31 != 12 {
		a4 = A
		a5 = B
		a6 = z
		a7 = n
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aV = aU & -2
	an = aV
	C = aV
	D = aU
	goto O
P:
	V = an
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 18004156 {
		aq = V
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ao != 0 {
		V = ao
		goto aK
	}
	ap = ao
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2371(m, C, 18004156)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		e = c
		f = ap
		g = C
		h = D
		i = n
		j = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	W = cz
	goto W
X:
	m.StepsLeft = b - 1
	Fn5861(m, W)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		e = c
		f = aq
		g = C
		h = D
		i = W
		j = 5
		goto a
	}
	goto Y
aa:
	a0 = aY
	goto ab
ad:
	m.StepsLeft = b
	return ar
ae:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		e = c
		f = E
		g = F
		h = G
		i = H
		j = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		e = c
		f = as
		g = at
		h = au
		i = av
		j = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		e = c
		f = a4
		g = a5
		h = a6
		i = a7
		j = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5707(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bg, bh, bi, bj, bk, s, bl, bm, bn, bo, bp, bq, br, A, ab int32
	var aC, p, e, q, d, bs, bt, bu, bv, bw, bx, by, f, bz, bA, aD int32
	var ac, aE, bB, bC, O, bD, bE, ad, aF, bF, aG, bG, bH, P, aH, aI int32
	var aJ, bI, aK, aL, Q, ae, bJ, aM, R, bK, bL, bM, bN, bO, x, bP int32
	var bQ, bR, bS, bT, bU, S, af, ag, ah, ai, aN, bV, bW, bX, bY, bZ int32
	var b0, b1, aO, b2, b3, aj, b4, aP, b5, b6, aQ, b7, b8, b9, ca, cb int32
	var cc, cd, y, ce, cf, cg, aR, ch, ak, ci, c, T, aS, cj, z, ck int32
	var U, V, B, cl, aT, cm, aU, cn, co, cp, aV, W, cq, aW, aX, al int32
	var X, Y, cr, C, aY, am, an, ao, cs, ct, cu, aZ, a0, cv, ap, a1 int32
	var cw, aq, cx, t, u, ar, v, cy, cz, cA, a2, D, E, cB, a3, a4 int32
	var F, as, G, cC, Z, at, au, cD, cE, cF, av, cG, cH, aa, cI, cJ int32
	var a5, a6, a7, a8, cK, cL, a9, H, I, J, K, L, N, cM, cN, cO int32
	var aw, ax, ay, az, aA, aB, cP, cQ, cR, ba, bb, bc, bd, be, bf, cS int32
	var cT, cU, g, h, i, j, k, l, n, o, cV, cW, cX, cY, cZ, c0 int32
	var w, c1, c2, c3 int32
	r = 0
	bg = m.G1
	if bg == 2 {
		goto d
	}
	A = l0
	ab = r
	aC = r
	p = r
	e = r
	q = r
	d = r
e:
	bs = m.G1
	if bs == 2 {
		goto f
	}
	f = r
g:
	bz = m.G1
	if bz == 0 {
		goto h
	}
	O = aC
i:
	bD = m.G1
	if bD == 0 {
		goto j
	}
	Q = ab
	ae = O
k:
	bJ = m.G1
	aM = 0
	if base.B2i32(bJ == aM)|base.B2i32(f == aM) != 0 {
		goto l
	}
	ak = A
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	c = ak
	T = Q
	aS = ae
o:
	cj = m.G1
	if cj != 0 {
		goto p
	}
	z = base.B2i32(c == 0)
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	V = T
	B = z
s:
	cl = m.G1
	if B != 0 {
		goto t
	}
	aT = 1
u:
	if aT != 0 {
		goto v
	}
	W = V
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	al = W
	X = B
	Y = q
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	an = al
	ao = p
A:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	aZ = an
	a0 = ao
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
	t = aZ
	u = X
	ar = a0
	v = Y
G:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	D = ar
	E = e
K:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	F = D
	as = E
	G = d
M:
	cC = m.G1
	if cC == 0 {
		goto N
	}
	au = as
O:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	av = au
S:
	cG = m.G1
	if cG|G&1 == 0 {
		goto T
	}
	aa = u
U:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	a5 = aa
	a6 = F
	a7 = av
	a8 = G
X:
	cK = m.G1
	if cK == 0 {
		goto Y
	}
	H = t
	I = a5
	J = a6
	K = a7
	L = v
	N = a8
b:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	cO = m.G1
	if cO == 0 {
		goto ab
	}
	aw = H
	ax = I
	ay = J
	az = K
	aA = L
	aB = N
ac:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
ae:
	cR = m.G1
	if cR == 0 {
		goto af
	}
	ba = aw
	bb = ax
	bc = ay
	bd = az
	be = aA
	bf = aB
ag:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	cU = m.G1
	if cU == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 28
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+24))
	br = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A = bl
	ab = br
	aC = bm
	p = bn
	e = bo
	q = bp
	d = bq
	goto e
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = o
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 28
	m.StepsLeft = b
	return 0
f:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto g
h:
	bA = m.G0
	aD = 16
	ac = bA - aD
	m.G0 = ac
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aE
	bB = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bC = Fn6941(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aD
	O = base.B2i32(bC != 0)
	goto i
j:
	if O != 0 {
		c = A
		T = ab
		aS = O
		goto o
	}
	bE = m.G0
	ad = bE - 16
	m.G0 = ad
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aF
	bF = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	aG = Fn6958(m, bF)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto ak
	}
	P = 0
al:
	m.G0 = ad + 16
	aH = 0
	aI = base.B2i32(P&1 == aH)
	if aI == aH {
		goto am
	}
	m.StepsLeft = b - 1
	bI = Fn6298(m, P)
	a = m.M
	b = m.StepsLeft
	aK = aI
	aL = bI
an:
	Q = aL
	ae = aK
	goto k
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+32)))
	P = bH
	goto al
am:
	aJ = P << 8
	aK = aJ
	aL = aJ | 14
	goto an
l:
	R = 0
	bK = m.G1
	if bK == 2 {
		goto ao
	}
	S = A
	af = Q
	ag = R
	ah = R
	ai = 3423
	aN = R
ap:
	bV = m.G1
	if bV == 2 {
		goto aq
	}
	aO = R
ar:
	b2 = m.G1
	if b2 == 0 {
		goto as
	}
	aj = aN
at:
	b4 = m.G1
	aP = 0
	if base.B2i32(b4 == aP)|base.B2i32(aO == aP) != 0 {
		goto au
	}
	aQ = S
av:
	b7 = m.G1
	if b7 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
		g = A
		h = Q
		i = ae
		j = p
		k = e
		l = q
		n = d
		o = 0
		goto a
	}
	ak = aR
	goto m
ao:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+20))
	S = bP
	af = bQ
	ag = bR
	ah = bS
	ai = bT
	aN = bU
	goto ap
ax:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aj
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 24
	aR = 0
	goto c
aq:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aO = b1
	goto ar
as:
	m.StepsLeft = b - 1
	b3 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	aj = b3
	goto at
au:
	m.StepsLeft = b - 1
	b5 = Fn2194(m, S, af, ag, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ax
	}
	aQ = b5
	goto av
aw:
	aR = aQ
	goto c
n:
	m.StepsLeft = b
	return ak
p:
	z = aS
	goto q
r:
	if z != 0 {
		H = T
		I = z
		J = p
		K = e
		L = q
		N = d
		goto b
	}
	if c&3 != 0 {
		H = T
		I = z
		J = p
		K = e
		L = q
		N = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&2048 != 0 {
		H = U
		I = z
		J = p
		K = e
		L = q
		N = d
		goto b
	}
	V = U
	B = base.B2i32(U&16415 != 16389)
	goto s
t:
	aT = cl
	goto u
v:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 1) != 0 {
		goto ay
	}
az:
	co = m.G1
	if co != 0 {
		goto aA
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = cp
aB:
	W = aV
	goto w
ay:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cn = m.G1
	if cn == aU {
		g = c
		h = V
		i = B
		j = p
		k = e
		l = q
		n = d
		o = aU
		goto a
	}
	goto az
aA:
	aV = V
	goto aB
x:
	if W&31 != 12 {
		aw = W
		ax = B
		ay = p
		az = e
		aA = q
		aB = d
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aX = aW & -2
	al = aX
	X = aX
	Y = aW
	goto y
z:
	C = al
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = base.B2i32(C == 18004156)
	if C == 18004156 {
		aZ = C
		a0 = aY
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if am != 0 {
		C = am
		goto aC
	}
	an = am
	ao = aY
	goto A
B:
	m.StepsLeft = b - 1
	Fn2371(m, X, 18004156)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		g = c
		h = an
		i = X
		j = ao
		k = e
		l = Y
		n = d
		o = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = c + 20
	a1 = Y & 1
	if a1 == 0 {
		goto aD
	}
	aq = ap
aE:
	cx = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	t = aq
	u = ap
	ar = a1
	v = cx
	goto G
aD:
	cw = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = cw
	goto aE
H:
	m.StepsLeft = b - 1
	Fn5658(m, c, 3433, c)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = c
		h = t
		i = u
		j = ar
		k = e
		l = v
		n = d
		o = 3
		goto a
	}
	goto I
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	D = base.B2i32(33554431 < uint32(a2))
	E = a2
	goto K
L:
	if D != 0 {
		a5 = u
		a6 = D
		a7 = E
		a8 = d
		goto X
	}
	if E&31 != 12 {
		ba = t
		bb = u
		bc = D
		bd = E
		be = v
		bf = d
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a4 = a3 & -2
	F = a4
	as = a4
	G = a3
	goto M
N:
	Z = as
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 18004156 {
		av = Z
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if at != 0 {
		Z = at
		goto aF
	}
	au = at
	goto O
P:
	m.StepsLeft = b - 1
	Fn2371(m, F, 18004156)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		g = c
		h = t
		i = u
		j = F
		k = au
		l = v
		n = G
		o = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = cH
	goto U
V:
	m.StepsLeft = b - 1
	Fn5861(m, aa)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = c
		h = t
		i = aa
		j = F
		k = av
		l = v
		n = G
		o = 5
		goto a
	}
	goto W
Y:
	cL = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cL == v {
		goto aG
	}
	a9 = c
aH:
	m.StepsLeft = b
	return a9
aG:
	a9 = 2
	goto aH
Z:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = c
		h = H
		i = I
		j = J
		k = K
		l = L
		n = N
		o = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = c
		h = aw
		i = ax
		j = ay
		k = az
		l = aA
		n = aB
		o = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		g = c
		h = ba
		i = bb
		j = bc
		k = bd
		l = be
		n = bf
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, y, l, g, n, z, aq, A, B, h, C, D, E, ar, F, G int32
	var as, H, I, d, o, J, at, K, L, i, p, e, t, q, au, N int32
	var av, u, aw, v, ax, ay, az, aA, aB, aC, O, P, r, aD, Q, R int32
	var S, aE, s, T, aF, j, U, V, k, W, X, Y, aG, Z, aa, ab int32
	var ac, ad, w, aH, ae, af, ag, ah, ai, aI, aJ, aK, aj, ak, x, aL int32
	var al, am, an, ao, ap, aM, aN, aO, c int32
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y == 524287 {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	H = 524287
	I = 20
	d = *(*int32)(unsafe.Add(a, _consts[70]))
	o = d + l0&H*I
	J = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if J != 0 {
		goto i
	}
	L = 2147483647
j:
	if 174 < uint32(l1) {
		goto k
	}
	i = l1
l:
	p = y&H*I + d
	e = o
	t = L
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if uint32(as&255) < uint32(q) {
		goto n
	}
	r = e
o:
	aD = *(*int32)(unsafe.Add(a, uint32(r+8)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	if J != 0 {
		goto p
	}
	Q = r
q:
	if aD != 0 {
		goto r
	}
	R = Q
s:
	S = 20
	aE = base.I32_div_s(R-d, S)
	s = d + aE&524287*S
	T = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if T == 0 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if uint32(aF) < 10 {
		goto c
	}
	j = 0
	U = *(*int32)(unsafe.Add(a, _consts[71]))
	V = U + T<<4 - 16
	if V == j {
		c = j
		goto a
	}
	k = V
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if i != W {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ah = d + aG&524287*20
v:
	ai = 20
	aI = base.I32_div_s(ah-d, ai)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+aI&524287*ai+16))))
	aK = aJ - 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aK)
b:
	c = 1
a:
	m.StepsLeft = b
	return c
d:
	ap = 20
	aM = base.I32_div_s(ao-g, ap)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g+aM&524287*ap+16))))
	aO = aN - 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aO)
	goto b
e:
	aj = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aj == 524287 {
		c = f
		goto a
	}
	ak = aj
	x = n
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if aL == l {
		ao = x
		goto d
	}
	al = 524287
	am = g + ak&al*20
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if an != al {
		ak = an
		x = am
		goto w
	}
	c = f
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	if 174 < uint32(l1) {
		goto x
	}
	l = l1
y:
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	n = g + l0&524287*20
	z = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if z == 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if uint32(aq) < 10 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[71]))
	B = A + z<<4 - 16
	if B == 0 {
		c = f
		goto a
	}
	h = B
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if l != C {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ao = g + ar&524287*20
	goto d
x:
	l = int32(uint32(l1) >> 4)
	goto y
B:
	c = f
	goto a
f:
	G = A + F<<4 - 16
	if G != 0 {
		h = G
		goto z
	}
	goto B
A:
	if uint32(l) < uint32(C) {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if E != 0 {
		F = E
		goto f
	}
	c = f
	goto a
C:
	D = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if D == 0 {
		c = f
		goto a
	}
	F = D
	goto f
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if 9 < uint32(at) {
		goto D
	}
	K = 2147483647
E:
	L = K
	goto j
D:
	K = 2
	goto E
k:
	i = int32(uint32(l1) >> 4)
	goto l
n:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if uint32(q) < uint32(au) {
		goto F
	}
	v = p
G:
	if v == e {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if i == ay {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	O = d + aC&524287*20
	P = 1
	if P < t {
		p = v
		e = O
		t = t - P
		goto m
	}
	r = O
	goto o
F:
	N = p
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(N+12)))
	u = d + av&524287*20
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if uint32(q) < uint32(aw) {
		N = u
		goto J
	}
	v = u
	goto G
H:
	ax = base.I32_div_s(e-d, int32(20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ax
	goto b
I:
	az = q - 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, _consts[70]))
	aB = base.I32_div_s(e-aA, int32(20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aB
	goto b
c:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if ac == 524287 {
		c = ab
		goto a
	}
	ad = ac
	w = s
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if aH == i {
		ah = w
		goto v
	}
	ae = 524287
	af = d + ad&ae*20
	ag = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if ag != ae {
		ad = ag
		w = af
		goto K
	}
	c = ab
	goto a
p:
	Q = o
	goto q
r:
	R = r
	goto s
L:
	c = j
	goto a
g:
	aa = U + Z<<4 - 16
	if aa != 0 {
		k = aa
		goto t
	}
	goto L
u:
	if uint32(i) < uint32(W) {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if Y != 0 {
		Z = Y
		goto g
	}
	c = j
	goto a
M:
	X = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if X == 0 {
		c = j
		goto a
	}
	Z = X
	goto g
}
func Fn5818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bv, bw, bx, by, bz, c, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, h, x, J, aL, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, aM, ah, ai, aj, bR, bS, bT, bU, bV, bW, bX int32
	var K, bY, aN, bZ, b0, L, ak, b1, aO, b2, b3, z, b4, b5, aP, aQ int32
	var y, A, B, C, w, o, p, q, r, s, t, u, v, b6, b7, N int32
	var b8, al, aR, aS, aT, b9, aU, aV, aW, aX, aY, f, g, n, i, j int32
	var k, l, aZ, a0, ca, cb, am, O, cc, P, an, a1, a2, cd, ce, Q int32
	var R, cf, cg, a3, ch, D, ci, a4, cj, a5, ck, a6, a7, a8, a9, ba int32
	var E, bb, cl, bc, S, bd, T, be, bf, bg, bh, bi, cm, U, V, W int32
	var F, cn, bj, bk, G, bl, ao, co, ap, bm, bn, aq, bo, ar, as, at int32
	var au, av, aw, cp, H, cq, cr, cs, I, ct, bp, cu, bq, br, bs, cv int32
	var bt, cw, cx, bu, X, cy, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, cz, cA, cB, cC, cD, cE, d, cF, cG, cH int32
	e = 0
	bv = m.G1
	if bv == 2 {
		goto e
	}
	h = l0
	x = l1
	J = l2
	aL = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	aM = e
	ah = e
	ai = e
	aj = e
f:
	bR = m.G1
	if bR == 2 {
		goto g
	}
	K = e
h:
	bY = m.G1
	if bY == 0 {
		goto i
	}
	L = aL
	ak = aM
j:
	b1 = m.G1
	aO = 0
	if base.B2i32(b1 == aO)|base.B2i32(K == aO) != 0 {
		goto k
	}
	z = L
l:
	b4 = m.G1
	if b4 == 0 {
		goto m
	}
	aQ = Y
	y = ab
	A = ac
	B = ad
	C = ae
n:
	w = z
	o = aQ
	p = Z
	q = aa
	r = af
	s = ag
	t = ah
	u = ai
	v = aj
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	N = w
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	aW = N
	aX = o
	aY = p
	f = r
	g = s
	n = t
	i = u
	j = v
r:
	k = aW
	l = aX
	aZ = aY
	a0 = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca == 0 {
		goto t
	}
	am = aZ
	O = a0
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	Q = am
	R = O
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(K == 1) != 0 {
		goto x
	}
	D = Q
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	a9 = D
	ba = R
A:
	E = a9
	bb = ba
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	bf = k
	bg = l
	bh = E
	bi = bb
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	U = bf
	V = bg
	W = bh
	F = bi
d:
	cn = m.G1
	if F != 0 {
		goto F
	}
	bj = 1
G:
	if bj == 0 {
		w = U
		o = V
		p = W
		q = F
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	}
	bk = U
	G = V
	bl = W
	ao = F
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	bn = bk
	aq = G
	bo = bl
	ar = ao
	as = f
	at = g
	au = n
	av = i
	aw = j
J:
	cp = m.G1
	if cp != 0 {
		goto K
	}
	H = 0
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(K == 2) != 0 {
		goto M
	}
	I = aq
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
P:
	cu = m.G1
	if cu != 0 {
		goto Q
	}
	bq = I - 2
R:
	br = H
	bs = bq
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	bu = br
U:
	X = bu
b:
	cy = m.G1
	if cy == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 68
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
	bK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bA
	x = bQ
	J = bB
	aL = bC
	Y = bD
	Z = bF
	aa = bE
	ab = bG
	ac = bH
	ad = bI
	ae = bJ
	af = bK
	ag = bL
	aM = bM
	ah = bN
	ai = bO
	aj = bP
	goto f
c:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aK
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aJ
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 68
	m.StepsLeft = b
	return 0
g:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	K = bX
	goto h
i:
	aN = h + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	L = b0
	ak = aN
	goto j
k:
	m.StepsLeft = b - 1
	b2 = m.T0[L].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ax = L
		ay = Y
		az = Z
		aA = aa
		aB = ab
		aC = ac
		aD = ad
		aE = ae
		aF = af
		aG = ag
		aH = ah
		aI = ai
		aJ = aj
		aK = 0
		goto c
	}
	z = b2
	goto l
m:
	b5 = base.B2i32(z == -1)
	if z == -1 {
		goto W
	}
	aP = z
X:
	aQ = b5
	y = h + 20
	A = aP
	B = h + 16
	C = h + 3
	goto n
W:
	aP = 0
	goto X
o:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	N = base.B2i32(4 < uint32(b7))
	goto p
q:
	if N != 0 {
		bn = N
		aq = o
		bo = p
		ar = q
		as = r
		at = s
		au = t
		av = u
		aw = v
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(uint32(aR) <= uint32(al)) {
		aS = 12
		aT = h + aS
		b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
		aV = *(*int32)(unsafe.Add(a, uint32(y)))
		aW = aV + al*aS
		aX = al
		aY = aU
		f = aR
		g = aV
		n = aT
		i = b9
		j = aU
		goto r
	}
	m.StepsLeft = b
	return 0
t:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	am = 0
	O = base.B2i32(A != cb)
	goto u
v:
	if O != 0 {
		E = am
		bb = O
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(k+4)))
	an = base.B2i32(P != x)
	if an != 0 {
		cd = *(*int32)(unsafe.Add(a, uint32(ak)))
		ce = *(*int32)(unsafe.Add(a, uint32(cd)))
		Q = P
		R = ce
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	a2 = base.B2i32(g != a1)
	if g != a1 {
		w = a2
		o = l
		p = P
		q = an
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	}
	bk = a2
	G = l
	bl = P
	ao = an
	goto H
x:
	m.StepsLeft = b - 1
	cg = m.T0[R].(func(*base.Module, int32, int32) int32)(m, x, Q)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	ch = m.G1
	if ch == a3 {
		ax = k
		ay = l
		az = Q
		aA = R
		aB = y
		aC = A
		aD = B
		aE = C
		aF = f
		aG = g
		aH = n
		aI = i
		aJ = j
		aK = a3
		goto c
	}
	D = cg
	goto y
z:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cj = base.B2i32(j != a4)
	if j != a4 {
		w = k
		o = l
		p = D
		q = cj
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	ck = base.B2i32(f != a5)
	if f != a5 {
		w = k
		o = l
		p = D
		q = ck
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	}
	a6 = base.B2i32(D == 0)
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	a8 = base.B2i32(i != a7)
	if i != a7 {
		w = k
		o = l
		p = a6
		q = a8
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	}
	a9 = a6
	ba = a8
	goto A
C:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	S = base.B2i32(g != bc)
	if g != bc {
		U = k
		V = l
		W = E
		F = S
		goto d
	}
	if E != 0 {
		U = k
		V = l
		W = E
		F = S
		goto d
	}
	bd = k + 12
	T = l + 1
	be = base.B2i32(f != T)
	if f != T {
		k = bd
		l = T
		aZ = be
		a0 = S
		goto s
	}
	bf = bd
	bg = T
	bh = be
	bi = S
	goto D
E:
	m.StepsLeft = b
	return 0
F:
	bj = cn
	goto G
I:
	ap = 0
	bm = G + 2
	switch bm {
	case 0:
		w = ap
		o = G
		p = bm
		q = ao
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	case 1:
		X = ap
		goto b
	default:
		br = ap
		bs = G
		goto S
	}
K:
	H = bn
	goto L
M:
	m.StepsLeft = b - 1
	cr = Fn5819(m, h, A, x)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		ax = H
		ay = aq
		az = bo
		aA = ar
		aB = y
		aC = A
		aD = B
		aE = C
		aF = as
		aG = at
		aH = au
		aI = av
		aJ = aw
		aK = 2
		goto c
	}
	I = cr
	goto N
O:
	bp = I + 2
	switch bp {
	case 0:
		w = H
		o = I
		p = bp
		q = ar
		r = as
		s = at
		t = au
		u = av
		v = aw
		goto a
	case 1:
		X = H
		goto b
	default:
	}
	goto P
Q:
	bq = I
	goto R
T:
	bt = 1
	if J == 0 {
		X = bt
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h+20)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+bs*12+8)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	bu = bt
	goto U
V:
	m.StepsLeft = b
	return X
}
func Fn5820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bv, bw, bx, by, bz, c, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, h, x, J, aL, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, aM, ah, ai, aj, bR, bS, bT, bU, bV, bW, bX int32
	var K, bY, aN, bZ, b0, L, ak, b1, aO, b2, b3, z, b4, b5, aP, aQ int32
	var y, A, B, C, w, o, p, q, r, s, t, u, v, b6, b7, N int32
	var b8, al, aR, aS, aT, b9, aU, aV, aW, aX, aY, f, g, n, i, j int32
	var k, l, aZ, a0, ca, cb, am, O, cc, P, an, a1, a2, cd, ce, Q int32
	var R, cf, cg, a3, ch, D, ci, a4, cj, a5, ck, a6, a7, a8, a9, ba int32
	var E, bb, cl, bc, S, bd, T, be, bf, bg, bh, bi, cm, U, V, W int32
	var F, cn, bj, bk, G, bl, ao, co, ap, bm, bn, aq, bo, ar, as, at int32
	var au, av, aw, cp, H, cq, cr, cs, I, ct, bp, cu, bq, br, bs, cv int32
	var bt, cw, cx, bu, X, cy, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, cz, cA, cB, cC, cD, cE, d, cF, cG, cH int32
	e = 0
	bv = m.G1
	if bv == 2 {
		goto e
	}
	h = l0
	x = l1
	J = l2
	aL = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	aM = e
	ah = e
	ai = e
	aj = e
f:
	bR = m.G1
	if bR == 2 {
		goto g
	}
	K = e
h:
	bY = m.G1
	if bY == 0 {
		goto i
	}
	L = aL
	ak = aM
j:
	b1 = m.G1
	aO = 0
	if base.B2i32(b1 == aO)|base.B2i32(K == aO) != 0 {
		goto k
	}
	z = L
l:
	b4 = m.G1
	if b4 == 0 {
		goto m
	}
	aQ = Y
	y = ab
	A = ac
	B = ad
	C = ae
n:
	w = z
	o = aQ
	p = Z
	q = aa
	r = af
	s = ag
	t = ah
	u = ai
	v = aj
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	N = w
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	aW = N
	aX = o
	aY = p
	f = r
	g = s
	n = t
	i = u
	j = v
r:
	k = aW
	l = aX
	aZ = aY
	a0 = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca == 0 {
		goto t
	}
	am = aZ
	O = a0
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	Q = am
	R = O
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(K == 1) != 0 {
		goto x
	}
	D = Q
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	a9 = D
	ba = R
A:
	E = a9
	bb = ba
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	bf = k
	bg = l
	bh = E
	bi = bb
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	U = bf
	V = bg
	W = bh
	F = bi
d:
	cn = m.G1
	if F != 0 {
		goto F
	}
	bj = 1
G:
	if bj == 0 {
		w = U
		o = V
		p = W
		q = F
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	}
	bk = U
	G = V
	bl = W
	ao = F
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	bn = bk
	aq = G
	bo = bl
	ar = ao
	as = f
	at = g
	au = n
	av = i
	aw = j
J:
	cp = m.G1
	if cp != 0 {
		goto K
	}
	H = 0
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(K == 2) != 0 {
		goto M
	}
	I = aq
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
P:
	cu = m.G1
	if cu != 0 {
		goto Q
	}
	bq = I - 2
R:
	br = H
	bs = bq
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	bu = br
U:
	X = bu
b:
	cy = m.G1
	if cy == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 68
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
	bK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bA
	x = bQ
	J = bB
	aL = bC
	Y = bD
	Z = bF
	aa = bE
	ab = bG
	ac = bH
	ad = bI
	ae = bJ
	af = bK
	ag = bL
	aM = bM
	ah = bN
	ai = bO
	aj = bP
	goto f
c:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aK
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aJ
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 68
	m.StepsLeft = b
	return 0
g:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	K = bX
	goto h
i:
	aN = h + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	L = b0
	ak = aN
	goto j
k:
	m.StepsLeft = b - 1
	b2 = m.T0[L].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ax = L
		ay = Y
		az = Z
		aA = aa
		aB = ab
		aC = ac
		aD = ad
		aE = ae
		aF = af
		aG = ag
		aH = ah
		aI = ai
		aJ = aj
		aK = 0
		goto c
	}
	z = b2
	goto l
m:
	b5 = base.B2i32(z == -1)
	if z == -1 {
		goto W
	}
	aP = z
X:
	aQ = b5
	y = h + 20
	A = aP
	B = h + 16
	C = h + 3
	goto n
W:
	aP = 0
	goto X
o:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	N = base.B2i32(4 < uint32(b7))
	goto p
q:
	if N != 0 {
		bn = N
		aq = o
		bo = p
		ar = q
		as = r
		at = s
		au = t
		av = u
		aw = v
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(uint32(aR) <= uint32(al)) {
		aS = 12
		aT = h + aS
		b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
		aV = *(*int32)(unsafe.Add(a, uint32(y)))
		aW = aV + al*aS
		aX = al
		aY = aU
		f = aR
		g = aV
		n = aT
		i = b9
		j = aU
		goto r
	}
	m.StepsLeft = b
	return 0
t:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	am = 0
	O = base.B2i32(A != cb)
	goto u
v:
	if O != 0 {
		E = am
		bb = O
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(k+4)))
	an = base.B2i32(P != x)
	if an != 0 {
		cd = *(*int32)(unsafe.Add(a, uint32(ak)))
		ce = *(*int32)(unsafe.Add(a, uint32(cd)))
		Q = P
		R = ce
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	a2 = base.B2i32(g != a1)
	if g != a1 {
		w = a2
		o = l
		p = P
		q = an
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	}
	bk = a2
	G = l
	bl = P
	ao = an
	goto H
x:
	m.StepsLeft = b - 1
	cg = m.T0[R].(func(*base.Module, int32, int32) int32)(m, x, Q)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	ch = m.G1
	if ch == a3 {
		ax = k
		ay = l
		az = Q
		aA = R
		aB = y
		aC = A
		aD = B
		aE = C
		aF = f
		aG = g
		aH = n
		aI = i
		aJ = j
		aK = a3
		goto c
	}
	D = cg
	goto y
z:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cj = base.B2i32(j != a4)
	if j != a4 {
		w = k
		o = l
		p = D
		q = cj
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	ck = base.B2i32(f != a5)
	if f != a5 {
		w = k
		o = l
		p = D
		q = ck
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	}
	a6 = base.B2i32(D == 0)
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	a8 = base.B2i32(i != a7)
	if i != a7 {
		w = k
		o = l
		p = a6
		q = a8
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	}
	a9 = a6
	ba = a8
	goto A
C:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	S = base.B2i32(g != bc)
	if g != bc {
		U = k
		V = l
		W = E
		F = S
		goto d
	}
	if E != 0 {
		U = k
		V = l
		W = E
		F = S
		goto d
	}
	bd = k + 12
	T = l + 1
	be = base.B2i32(f != T)
	if f != T {
		k = bd
		l = T
		aZ = be
		a0 = S
		goto s
	}
	bf = bd
	bg = T
	bh = be
	bi = S
	goto D
E:
	m.StepsLeft = b
	return 0
F:
	bj = cn
	goto G
I:
	ap = 0
	bm = G + 2
	switch bm {
	case 0:
		w = ap
		o = G
		p = bm
		q = ao
		r = f
		s = g
		t = n
		u = i
		v = j
		goto a
	case 1:
		X = ap
		goto b
	default:
		br = ap
		bs = G
		goto S
	}
K:
	H = bn
	goto L
M:
	m.StepsLeft = b - 1
	cr = Fn5819(m, h, A, x)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		ax = H
		ay = aq
		az = bo
		aA = ar
		aB = y
		aC = A
		aD = B
		aE = C
		aF = as
		aG = at
		aH = au
		aI = av
		aJ = aw
		aK = 2
		goto c
	}
	I = cr
	goto N
O:
	bp = I + 2
	switch bp {
	case 0:
		w = H
		o = I
		p = bp
		q = ar
		r = as
		s = at
		t = au
		u = av
		v = aw
		goto a
	case 1:
		X = H
		goto b
	default:
	}
	goto P
Q:
	bq = I
	goto R
T:
	bt = 1
	if J == 0 {
		X = bt
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h+20)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+bs*12+4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	bu = bt
	goto U
V:
	m.StepsLeft = b
	return X
}
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var G, c, H, j, I, J, s, t, K, k, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, u, aP, ab, aQ, ac, aR, ad int32
	var g, v, ae, w, l, n, o, af, ag, ah, ai, aj, x, y, z, A int32
	var p, ak, al, am, B, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, C, e, q, d, D, aB, aS, h, aT, aC, aU, aD, aV int32
	var aE, E, aF, f, i, r, aG, aW, aH, aX, aI, aY, aJ, F, aK, aL int32
	var aM, aN, aO int32
	_ = aS
	G = 0
	if uint32(l1) < 4 {
		goto j
	}
	c = l0 & 3
	switch c - 1 {
	case 0:
		goto k
	case 1:
		ab = G
		goto b
	case 2:
		ac = G
		goto c
	default:
	}
	H = 4
	j = l1 - H
	if j&H != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(uint32(I*-862048943)>>15) | I*1520566272 ^ l2
	s = l0 + 4
	t = int32(uint32(J*461845907)>>21) | J*967612416
	K = j
m:
	if uint32(j) < 4 {
		f = s
		i = t
		r = j
		goto a
	}
	k = s
	L = t
	N = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+4)))
	P = -862048943
	Q = 15
	R = 1520566272
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	T = int32(uint32(S*P)>>(uint(Q)%32)) | S*R ^ L
	U = 461845907
	V = 21
	W = 967612416
	X = int32(uint32(O*P)>>(uint(Q)%32)) | O*R ^ (int32(uint32(T*U)>>(uint(V)%32)) | T*W)
	Y = int32(uint32(X*U)>>(uint(V)%32)) | X*W
	Z = 8
	aa = k + Z
	u = N - Z
	if 3 < uint32(u) {
		k = aa
		L = Y
		N = u
		goto n
	}
	f = aa
	i = Y
	r = u
a:
	aG = 0
	switch r - 1 {
	case 0:
		aI = aG
		goto d
	case 1:
		aH = aG
		goto e
	case 2:
		goto o
	default:
		aK = i
	}
p:
	aL = l1 ^ aK
	aM = 16
	aN = (int32(uint32(aL)>>(uint(aM)%32)) ^ aL) * -2048144789
	aO = (int32(uint32(aN)>>13) ^ aN) * -1028477387
	m.StepsLeft = b
	return int32(uint32(aO)>>(uint(aM)%32)) ^ aO
f:
	aK = (aJ ^ F - base.I32_rotl(F, int32(7))) * 461845907
	goto p
j:
	f = l0
	i = l2
	r = l1
	goto a
c:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = 3
	g = c << (uint(ad) % 32)
	v = (ac | aR) << (uint(g) % 32)
	ae = 4
	w = ae - c
	l = w << (uint(ad) % 32)
	n = l0 + w
	o = l1 - w
	if uint32(o) < uint32(ae) {
		e = n
		q = l2
		d = o
		D = v
		goto g
	}
	af = l1 + c
	if af&4 == 0 {
		goto q
	}
	x = n
	y = l2
	z = o
	A = v
r:
	if af&-4 == 8 {
		e = x
		q = y
		d = z
		D = A
		goto g
	}
	p = x
	ak = y
	al = z
	am = A
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(p+4)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = int32(int64(B<<(uint(l)%32)) | int64(int32(uint32(an)>>(uint(g)%32))))
	ap = -862048943
	aq = 15
	ar = 1520566272
	as = int32(int64(int32(uint32(am)>>(uint(g)%32))) | int64(an<<(uint(l)%32)))
	at = int32(uint32(as*ap)>>(uint(aq)%32)) | as*ar ^ ak
	au = 461845907
	av = 21
	aw = 967612416
	ax = int32(uint32(ao*ap)>>(uint(aq)%32)) | ao*ar ^ (int32(uint32(at*au)>>(uint(av)%32)) | at*aw)
	ay = int32(uint32(ax*au)>>(uint(av)%32)) | ax*aw
	az = 8
	aA = p + az
	C = al - az
	if 3 < uint32(C) {
		p = aA
		ak = ay
		al = C
		am = B
		goto s
	}
	e = aA
	q = ay
	d = C
	D = B
g:
	aB = 0
	aS = base.B2i32(uint32(d) < uint32(c))
	if uint32(d) < uint32(c) {
		goto t
	}
	h = c
u:
	switch h - 1 {
	case 0:
		aD = aB
		goto h
	case 1:
		aC = aB
		goto i
	case 2:
		goto v
	default:
		aE = h
	}
w:
	E = int32(int64(aE<<(uint(l)%32)) | int64(int32(uint32(D)>>(uint(g)%32))))
	if uint32(d) < uint32(c) {
		aJ = q
		F = E
		goto f
	}
	aF = E*1520566272 | int32(uint32(E*-862048943)>>15) ^ q
	f = e + h
	i = int32(uint32(aF*461845907)>>21) | aF*967612416
	r = d - h
	goto a
b:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	ac = aQ<<8 | ab
	goto c
k:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	ab = aP << 16
	goto b
l:
	s = l0
	t = l2
	K = l1
	goto m
q:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = int32(int64(int32(uint32(v)>>(uint(g)%32))) | int64(ag<<(uint(l)%32)))
	ai = int32(uint32(ah*-862048943)>>15) | ah*1520566272 ^ l2
	aj = 4
	x = n + aj
	y = int32(uint32(ai*461845907)>>21) | ai*967612416
	z = o - aj
	A = ag
	goto r
t:
	h = d
	goto u
h:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aE = aD | aV
	goto w
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	aD = aU<<8 | aC
	goto h
v:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	aC = aT << 16
	goto i
d:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aJ = i
	F = aI | aY
	goto f
e:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	aI = aX<<8 | aH
	goto d
o:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	aH = aW << 16
	goto e
}
func Fn5846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, aU, aV, G, e int32
	var f, H, I, J, K, aW, aX, aY, aZ, a0, a1, a2, i, a3, a4, an int32
	var ao, L, V, a5, a6, g, A, l, n, o, p, a7, ap, a8, aq, a9 int32
	var ba, W, bb, ar, bc, bd, N, B, be, bf, as, bg, C, bh, D, bi int32
	var O, at, au, E, q, F, bj, bk, bl, d, bm, av, c, j, X, Y int32
	var P, Q, bn, Z, aa, bo, R, ab, bp, aw, bq, br, ax, ay, az, S int32
	var ac, ad, ae, bs, bt, bu, T, bv, af, aA, bw, aB, bx, aC, ag, ah int32
	var ai, aj, ak, al, by, bz, U, bA, bB, bC, aD, aE, aF, aG, aH, aI int32
	var aJ, bD, bE, am, bF, bG, bH, r, s, t, u, v, w, x, y, bI int32
	var bJ, bK, bL, bM, bN, k, bO, bP, bQ int32
	z = 0
	aK = m.G1
	if aK == 2 {
		goto d
	}
	G = l0
	e = l1
	f = l2
	H = z
	I = z
	J = z
	K = z
e:
	aW = m.G1
	if aW == 2 {
		goto f
	}
	i = z
g:
	a3 = m.G1
	if a3 == 0 {
		goto h
	}
	g = G
	A = f
	l = H
	n = I
	o = J
	p = K
i:
	a7 = m.G1
	if A != 0 {
		goto j
	}
	ap = 1
k:
	if ap != 0 {
		goto l
	}
	ar = A
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	N = ar
	B = l
o:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	C = N
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	at = g
	au = B
s:
	E = at
	q = C
	F = au
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	d = E
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	c = d
	j = q
	X = F
	Y = n
	P = o
	Q = p
w:
	bn = m.G1
	if bn == 0 {
		goto x
	}
	S = e
	ac = j
	ad = X
	ae = Y
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	T = ac
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	aC = c
	ag = S
	ah = T
	ai = ad
	aj = ae
	ak = P
	al = Q
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	U = aC
E:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
G:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	aD = U
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	aI = ak
	aJ = al
I:
	bD = m.G1
	if bD == 0 {
		goto J
	}
	am = aD
K:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	bH = m.G1
	if bH == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 28
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = aP
	e = aV
	f = aQ
	H = aR
	I = aS
	J = aT
	K = aU
	goto e
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = y
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = x
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 28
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
	i = a2
	goto g
h:
	if G != 0 {
		c = G
		j = f
		X = H
		Y = I
		P = J
		Q = K
		goto w
	}
	a4 = base.B2i32(134217728 <= uint32(f))
	if 134217728 <= uint32(f) {
		aC = a4
		ag = e
		ah = f
		ai = H
		aj = I
		ak = J
		al = K
		goto C
	}
	an = 32 - base.I32_clz(f)
	ao = 2
	if uint32(ao) < uint32(an) {
		goto O
	}
	L = ao
P:
	V = L << 3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[72]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[73]))))
	g = int32(8) << (uint(L) % 32)
	A = base.B2i32(15 < uint32(f))
	l = V
	n = L
	o = a5
	p = a6
	goto i
O:
	L = an
	goto P
j:
	ap = a7
	goto k
l:
	a8 = m.G1
	aq = 0
	if base.B2i32(a8 == aq)|base.B2i32(i == aq) != 0 {
		goto Q
	}
	W = A
R:
	bb = m.G1
	if bb == 0 {
		E = g
		q = W
		F = l
		goto b
	}
	ar = W
	goto m
Q:
	m.StepsLeft = b - 1
	a9 = Fn2944(m, g)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		r = g
		s = e
		t = A
		u = l
		v = n
		w = o
		x = p
		y = 0
		goto a
	}
	W = a9
	goto R
n:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	N = bd<<2 + g
	B = l + 18005748
	goto o
p:
	m.StepsLeft = b - 1
	bf = Fn2944(m, N)
	a = m.M
	b = m.StepsLeft
	as = 1
	bg = m.G1
	if bg == as {
		r = g
		s = e
		t = N
		u = B
		v = n
		w = o
		x = p
		y = as
		goto a
	}
	C = bf
	goto q
r:
	D = g + C
	if D == 0 {
		E = D
		q = C
		F = B
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	O = bi << 2
	if O == 0 {
		E = D
		q = C
		F = O
		goto b
	}
	base.MemoryFill(m, D, int32(0), O)
	at = D
	au = O
	goto s
t:
	m.StepsLeft = b - 1
	bk = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		r = E
		s = e
		t = q
		u = F
		v = n
		w = o
		x = p
		y = 2
		goto a
	}
	d = bk
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = av
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	m.StepsLeft = b
	return d
x:
	if 134217728 <= uint32(j) {
		aD = c
		aE = e
		aF = j
		aG = X
		aH = Y
		aI = P
		aJ = Q
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	Z = 32 - base.I32_clz(j)
	aa = 2
	bo = base.B2i32(uint32(aa) < uint32(Z))
	if uint32(aa) < uint32(Z) {
		goto S
	}
	R = aa
T:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(R)
	ab = R << 3
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[73]))))
	*(*uint16)(unsafe.Add(a, uint32(c+1))) = uint16(bp)
	aw = int32(8) << (uint(R) % 32)
	bq = base.B2i32(uint32(j) < 16)
	if uint32(j) < 16 {
		goto U
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[74])))
	ax = br << 2
	ay = ax
	az = int32(int64(ax) + int64(aw))
V:
	S = az
	ac = ay
	ad = bo
	ae = ab
	goto y
S:
	R = Z
	goto T
U:
	ay = bq
	az = aw
	goto V
z:
	m.StepsLeft = b - 1
	bt = Fn2944(m, S)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		r = c
		s = S
		t = ac
		u = ad
		v = ae
		w = P
		x = Q
		y = 3
		goto a
	}
	T = bt
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = T
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(af) < 5 {
		goto c
	}
	aA = int32(int64(int32(8)<<(uint(af)%32)) + int64(T))
	if aA == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(af<<3)+uint32(_consts[74])))
	aB = bw << 2
	if aB == 0 {
		goto c
	}
	base.MemoryFill(m, aA, int32(0), aB)
c:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(bx)
	m.StepsLeft = b
	return c
D:
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	U = bz
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16847558, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		r = U
		s = ag
		t = ah
		u = ai
		v = aj
		w = ak
		x = al
		y = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
	am = bE
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16847558, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		r = am
		s = aE
		t = aF
		u = aG
		v = aH
		w = aI
		x = aJ
		y = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bw, bx, by, bz, bA, d, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, h, c, av, aO, K, v, T, aP, j, p, q, k int32
	var l, bO, bP, bQ, bR, bS, bT, bU, r, bV, bW, aQ, U, n, bX, aR int32
	var bY, aS, bZ, b0, aw, b1, s, b2, w, b3, V, aT, b4, ax, b5, ay int32
	var L, N, W, b6, aU, b7, aV, b8, b9, ca, cb, cc, cd, ce, aW, cf int32
	var cg, ch, ci, cj, ck, cl, aX, cm, cn, X, co, aY, cp, cq, az, cr int32
	var cs, ct, cu, cv, cw, aZ, cx, cy, cz, cA, cB, a0, a1, cC, aA, cD int32
	var aB, cE, t, x, cF, Y, cG, cH, cI, cJ, cK, Z, cL, cM, cN, cO int32
	var f, a2, aC, O, cP, cQ, cR, cS, cT, cU, cV, aa, cW, ab, cX, cY int32
	var a3, ac, ad, cZ, a4, c0, c1, i, c2, ae, c3, c4, a5, af, ag, c5 int32
	var c6, a6, c7, a7, c8, c9, a8, a9, ba, bb, bc, da, bd, be, bf, bg int32
	var db, dc, aD, dd, de, df, aE, aF, aG, aH, aI, dg, dh, di, dj, dk int32
	var dl, ah, dm, dn, do, bh, dp, o, dq, bi, bj, bk, P, bl, u, y int32
	var bm, aJ, dr, bn, bo, ds, dt, bp, du, ai, aK, dv, dw, dx, aj, dy int32
	var dz, dA, dB, bq, br, dC, ak, al, Q, dD, dE, dF, aL, dG, am, an int32
	var ao, R, ap, aq, ar, as, at, dH, dI, bs, S, au, dJ, bt, aM, dK int32
	var bu, bv, aN, dL, dM, dN, z, dO, A, B, C, D, E, F, G, H int32
	var I, J, dP, dQ, dR, dS, dT, dU, e, dV, dW, dX int32
	g = 0
	bw = m.G1
	if bw == 2 {
		goto j
	}
	h = l0
	c = l1
	av = l2
	aO = g
	K = g
	v = g
	T = g
	aP = g
	j = g
	p = g
	q = g
	k = g
	l = g
k:
	bO = m.G1
	if bO == 2 {
		goto l
	}
	r = g
m:
	bV = m.G1
	if bV == 0 {
		goto n
	}
	U = aO
	n = aP
o:
	bX = m.G1
	if U != 0 {
		goto p
	}
	aR = 1
q:
	if aR != 0 {
		goto r
	}
	s = T
s:
	b2 = m.G1
	if b2 != 0 {
		goto t
	}
	w = base.B2i32(c == 0)
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	L = w
	N = K
	W = v
w:
	b6 = m.G1
	if L != 0 {
		goto x
	}
	aU = 1
y:
	if aU != 0 {
		goto z
	}
	aB = s
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	t = p
	x = q
C:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(r == 2) != 0 {
		goto D
	}
	o = aB
E:
	dq = m.G1
	if dq == 0 {
		goto F
	}
	bj = N
	bk = W
	P = k
G:
	bl = L
	u = bj
	y = bk
	bm = j
	aJ = l
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = m.G1
	if dr == 0 {
		goto I
	}
	ai = bl
	aK = bm
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(r == 3) != 0 {
		goto K
	}
	aj = aK
L:
	dy = m.G1
	if dy == 0 {
		goto M
	}
	ak = ai
	al = aj
	Q = aJ
N:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(r == 4) != 0 {
		goto O
	}
	aL = ak
P:
	dG = m.G1
	if dG == 0 {
		goto Q
	}
	am = aL
	an = u
	ao = y
	R = o
	ap = al
	aq = t
	ar = x
	as = P
	at = Q
d:
	dH = m.G1
	if dH == 0 {
		goto R
	}
	aN = an
S:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(r == 5) != 0 {
		goto T
	}
U:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	z = R
b:
	dO = m.G1
	if dO == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 52
	bA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bB
	c = bN
	av = bC
	aO = bD
	K = bE
	v = bF
	T = bH
	aP = bG
	j = bI
	p = bJ
	q = bK
	k = bL
	l = bM
	goto k
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = J
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = I
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 52
	m.StepsLeft = b
	return 0
l:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	r = bU
	goto m
n:
	bW = m.G0
	aQ = bW - 16
	m.G0 = aQ
	U = base.B2i32(c != 2)
	n = aQ
	goto o
p:
	aR = bX
	goto q
r:
	bY = m.G1
	aS = 0
	if base.B2i32(bY == aS)|base.B2i32(r == aS) != 0 {
		goto X
	}
	aw = T
Y:
	b1 = m.G1
	if b1 == 0 {
		z = aw
		goto b
	}
	s = aw
	goto s
X:
	m.StepsLeft = b - 1
	bZ = Fn6257(m, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		A = U
		B = K
		C = v
		D = T
		E = j
		F = p
		G = q
		H = k
		I = l
		J = 0
		goto a
	}
	aw = bZ
	goto Y
t:
	w = U
	goto u
v:
	if w != 0 {
		am = w
		an = K
		ao = v
		R = s
		ap = j
		aq = p
		ar = q
		as = k
		at = l
		goto d
	}
	if c&3 != 0 {
		am = w
		an = K
		ao = v
		R = s
		ap = j
		aq = p
		ar = q
		as = k
		at = l
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&31 != 7 {
		am = w
		an = V
		ao = v
		R = s
		ap = j
		aq = p
		ar = q
		as = k
		at = l
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT&1040384 != 0 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ax = b4
aa:
	if V&8192 != 0 {
		goto ab
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = b5
ac:
	L = base.B2i32(ay <= ax)
	N = ay
	W = ax
	goto w
Z:
	ax = int32(uint32(aT)>>13) & 127
	goto aa
ab:
	ay = int32(uint32(V)>>15) & 127
	goto ac
x:
	aU = b6
	goto y
z:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(r == 1) != 0 {
		goto ad
	}
	aA = s
ae:
	cD = m.G1
	if cD == 0 {
		z = aA
		goto b
	}
	aB = aA
	goto A
ad:
	aV = 0
	b8 = m.G1
	if b8 == 2 {
		goto af
	}
	aW = aV
ag:
	cf = m.G1
	if cf == 2 {
		goto ah
	}
	aX = aV
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
	X = aW
ak:
	co = m.G1
	aY = 0
	if base.B2i32(co == aY)|base.B2i32(aX == aY) != 0 {
		goto al
	}
	az = X
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = 1
	cC = m.G1
	if cC == a1 {
		A = L
		B = N
		C = W
		D = s
		E = j
		F = p
		G = q
		H = k
		I = l
		J = a1
		goto a
	}
	aA = a0
	goto ae
af:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aW = ce
	goto ag
ao:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aZ
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = X
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aZ
	a0 = 0
	goto f
ah:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aX = cl
	goto ai
aj:
	cn = *(*int32)(unsafe.Add(a, _consts[55]))
	X = cn
	goto ak
al:
	m.StepsLeft = b - 1
	cp = Fn2815(m, X, 8, 40)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ao
	}
	az = cp
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(az+12))) = 2
	a0 = az
	goto f
B:
	t = c + 12
	x = h + 16
	goto C
D:
	Y = 0
	cG = m.G1
	if cG == 2 {
		goto ap
	}
	f = N
	a2 = Y
	aC = Y
	O = Y
aq:
	cP = m.G1
	if cP == 2 {
		goto ar
	}
	aa = Y
as:
	cW = m.G1
	if cW != 0 {
		goto at
	}
	ab = base.B2i32(f < 0)
au:
	cX = m.G1
	if cX == 0 {
		goto av
	}
	ac = ab
	ad = aC
aw:
	cZ = m.G1
	a4 = 0
	if base.B2i32(cZ == a4)|base.B2i32(aa == a4) != 0 {
		goto ax
	}
	i = ac
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
	ae = ad
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	af = ae
	ag = O
aC:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(aa == 1) != 0 {
		goto aD
	}
	a7 = f
aE:
	c8 = m.G1
	if c8 == 0 {
		goto aF
	}
	a9 = a7
aG:
	ba = a9
	bb = af
	bc = ag
aH:
	da = m.G1
	if da == 0 {
		goto aI
	}
	bd = ba
	be = i
	bf = bb
	bg = bc
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	aD = bd
aL:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(aa == 2) != 0 {
		goto aM
	}
aN:
	df = m.G1
	if df == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dp = m.G1
	if dp == 1 {
		A = L
		B = N
		C = W
		D = aB
		E = j
		F = t
		G = x
		H = k
		I = l
		J = 2
		goto a
	}
	o = bh
	goto E
ap:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = cL
	a2 = cO
	aC = cM
	O = cN
	goto aq
e:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = aI
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aH
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 16
	bh = 0
	goto g
ar:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aa = cV
	goto as
at:
	ab = a2
	goto au
av:
	if ab != 0 {
		bd = f
		be = ab
		bf = aC
		bg = O
		goto aJ
	}
	cY = *(*int32)(unsafe.Add(a, _consts[55]))
	if 4 < uint32(f) {
		goto h
	}
	if uint32(f) <= 2 {
		goto h
	}
	a3 = f<<3 + 20
aP:
	ac = cY
	ad = a3
	goto aw
h:
	a3 = 40
	goto aP
ax:
	m.StepsLeft = b - 1
	c0 = Fn2815(m, ac, 8, ad)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aE = f
		aF = ac
		aG = ad
		aH = O
		aI = 0
		goto e
	}
	i = c0
	goto ay
az:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = 2
	ae = base.B2i32(uint32(f) < 5)
	goto aA
aB:
	if ae != 0 {
		ba = f
		bb = ae
		bc = O
		goto aH
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c4&16777216 != 0 {
		goto aQ
	}
	a5 = 17891680
aR:
	af = i + 16
	ag = a5
	goto aC
aQ:
	a5 = 17891568
	goto aR
aD:
	m.StepsLeft = b - 1
	c6 = Fn5804(m, af, ag, f)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c7 = m.G1
	if c7 == a6 {
		aE = f
		aF = i
		aG = af
		aH = ag
		aI = a6
		goto e
	}
	a7 = c6
	goto aE
aF:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = c9 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	a9 = a8
	goto aG
aI:
	bh = i
	goto g
aK:
	dc = *(*int32)(unsafe.Add(a, _consts[27]))
	aD = dc
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2345(m, aD, 16936201, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		aE = aD
		aF = be
		aG = bf
		aH = bg
		aI = 2
		goto e
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bi = 0
	bj = bi
	bk = bi
	P = c + 20
	goto G
I:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = bn & 8192
	if bo == 0 {
		goto aS
	}
	if uint32(int32(uint32(bn)>>15)&127) <= uint32(u) {
		z = o
		goto b
	}
	bp = t
aT:
	du = *(*int32)(unsafe.Add(a, uint32(bp+y)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = du
	ai = n + 12
	aK = bo
	goto J
aS:
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if ds <= u {
		z = o
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	bp = dt
	goto aT
K:
	m.StepsLeft = b - 1
	dw = Fn6245(m, h, ai, av)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		A = ai
		B = u
		C = y
		D = o
		E = aK
		F = t
		G = x
		H = P
		I = aJ
		J = 3
		goto a
	}
	aj = dw
	goto L
M:
	if aj < 0 {
		z = o
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(h)+1)))
	if dA&4064 != 0 {
		goto aU
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h+20)))
	bq = dB
aV:
	br = aj << 2
	dC = *(*int32)(unsafe.Add(a, uint32(bq+br)))
	ak = dC
	al = br
	Q = dz
	goto N
aU:
	bq = x
	goto aV
O:
	m.StepsLeft = b - 1
	dE = Fn3127(m, o, Q, ak)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		A = ak
		B = u
		C = y
		D = o
		E = al
		F = t
		G = x
		H = P
		I = Q
		J = 4
		goto a
	}
	aL = dE
	goto P
Q:
	bl = aL
	u = u + 1
	y = y + 4
	bm = al
	aJ = Q
	goto H
R:
	dI = *(*int32)(unsafe.Add(a, _consts[23]))
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	S = c + 4
c:
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if au == 0 {
		goto aW
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if dJ&8220 != 0 {
		goto aX
	}
	bu = au
aY:
	bv = bu
aZ:
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	aN = dI
	goto S
i:
	switch c {
	case 0:
		S = 18652948
		goto c
	default:
	case 2:
		goto a0
	case 6:
		goto a1
	}
	if c&1 != 0 {
		goto a2
	}
	bs = 18654428
a3:
	S = bs
	goto c
a1:
	S = 18652944
	goto c
a0:
	S = 18652940
	goto c
a2:
	bs = 18652876
	goto a3
aW:
	bv = 0
	goto aZ
aX:
	bt = au
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(bt+20)))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if dK&8220 != 0 {
		bt = aM
		goto a4
	}
	bu = aM
	goto aY
T:
	m.StepsLeft = b - 1
	Fn2345(m, aN, 16935079, n)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		A = am
		B = aN
		C = ao
		D = R
		E = ap
		F = aq
		G = ar
		H = as
		I = at
		J = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = n + 16
	m.StepsLeft = b
	return z
}
func Fn6533(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bg, bh, bi, bj, bk, u, bl, bm, bn, bo, bp, bq, c, N, ah int32
	var q, z, r, br, bs, bt, bu, bv, bw, bx, e, by, aH, O, bz, bA int32
	var bB, bC, bD, P, bE, bF, bG, bH, p, v, A, aI, bI, bJ, bK, bL int32
	var bM, bN, bO, ai, bP, w, bQ, bR, aJ, aK, aL, Q, R, bS, aj, aM int32
	var bT, aN, bU, bV, bW, aO, bX, aP, S, T, bY, bZ, ak, b0, aQ, b1 int32
	var b2, aR, aS, aT, aU, b3, b4, b5, b6, b7, b8, U, b9, ca, cb, aV int32
	var cc, d, cd, V, ce, aW, W, X, cf, aX, aY, al, s, aZ, f, cg int32
	var B, a0, am, an, ao, ch, a1, ci, cj, a2, t, ck, a3, cl, a4, a5 int32
	var g, Y, a6, a7, Z, ap, C, D, cm, aa, aq, ar, cn, co, cp, as int32
	var cq, at, cr, a8, cs, E, F, G, H, ct, cu, ab, cv, cw, cx, ac int32
	var au, av, aw, ax, cy, cz, cA, a9, ay, az, aA, aB, cB, cC, ad, cD int32
	var cE, cF, ae, I, J, K, L, cG, cH, af, cI, cJ, cK, aC, ag, aD int32
	var aE, aF, cL, cM, cN, ba, bb, bc, bd, be, bf, cO, cP, aG, cQ, cR int32
	var cS, h, i, j, k, l, n, o, cT, cU, cV, cW, cX, cY, x, cZ int32
	var c0, c1 int32
	y = 0
	bg = m.G1
	if bg == 2 {
		goto g
	}
	c = l0
	N = l1
	ah = y
	q = y
	z = y
	r = y
h:
	br = m.G1
	if br == 2 {
		goto i
	}
	e = y
j:
	by = m.G1
	aH = 0
	if base.B2i32(by == aH)|base.B2i32(e == aH) != 0 {
		goto k
	}
	d = ah
l:
	cd = m.G1
	if cd != 0 {
		goto m
	}
	V = base.B2i32(c == 0)
n:
	ce = m.G1
	if ce == 0 {
		goto o
	}
	al = V
	s = q
	aZ = z
	f = r
p:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	an = al
	ao = aZ
r:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	a2 = an
	t = ao
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	Z = a2
	ap = s
	C = t
	D = f
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	ar = ap
z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	cp = m.G1
	if cp == 0 {
		goto C
	}
	as = ar
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	E = Z
	F = as
	G = C
	H = D
b:
	ct = m.G1
	if ct == 0 {
		goto F
	}
	ab = c
G:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	ac = ab
	au = E
	av = F
	aw = G
	ax = H
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	cA = m.G1
	if cA == 0 {
		goto N
	}
	a9 = ac
	ay = au
	az = av
	aA = aw
	aB = ax
O:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	ad = a9
Q:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	cF = m.G1
	if cF == 0 {
		goto T
	}
	ae = ad
	I = ay
	J = az
	K = aA
	L = aB
c:
	cG = m.G1
	if cG == 0 {
		goto U
	}
	af = ae
V:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	cK = m.G1
	if cK == 0 {
		goto Y
	}
	aC = af
	ag = I
	aD = J
	aE = K
	aF = L
Z:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	cN = m.G1
	if cN == 0 {
		goto ac
	}
	ba = aC
	bb = ag
	bc = d
	bd = aD
	be = aE
	bf = aF
ad:
	cO = m.G1
	if cO == 0 {
		goto ae
	}
	aG = ba
af:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	cS = m.G1
	if cS == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+20))
	c = bl
	N = bm
	ah = bq
	q = bn
	z = bo
	r = bp
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = o
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
	m.StepsLeft = b
	return 0
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	e = bx
	goto j
k:
	O = 0
	bz = m.G1
	if bz == 2 {
		goto aj
	}
	p = N
	v = 18012304
	A = O
	aI = O
ak:
	bI = m.G1
	if bI == 2 {
		goto al
	}
	ai = O
am:
	bP = m.G1
	if bP != 0 {
		goto an
	}
	w = base.B2i32(p == 0)
ao:
	bQ = m.G1
	if bQ == 0 {
		goto ap
	}
	aL = O
	Q = A
	R = w
aq:
	bS = m.G1
	if bS == 0 {
		goto ar
	}
as:
	bT = m.G1
	aN = 0
	if base.B2i32(bT == aN)|base.B2i32(ai == aN) != 0 {
		goto at
	}
au:
	bV = m.G1
	if bV == 0 {
		goto av
	}
aw:
	bW = m.G1
	if bW == 0 {
		goto ax
	}
	S = Q
	T = R
d:
	bY = m.G1
	if bY == 0 {
		goto ay
	}
	ak = v
az:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(ai == 1) != 0 {
		goto aA
	}
aB:
	b2 = m.G1
	if b2 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cc = m.G1
	if cc == 1 {
		h = c
		i = N
		j = ah
		k = q
		l = z
		n = r
		o = 0
		goto a
	}
	d = aV
	goto l
aj:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = bE
	v = bF
	A = bH
	aI = bG
	goto ak
f:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aU
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aS
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aV = 0
	goto e
al:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ai = bO
	goto am
an:
	w = aI
	goto ao
ap:
	if w != 0 {
		S = A
		T = w
		goto d
	}
	if p&3 != 0 {
		S = A
		T = w
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if bR&31 != 12 {
		S = A
		T = w
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p+16)))
	aK = aJ & -2
	aL = aK
	Q = aJ
	R = aK
	goto aq
ar:
	aj = aL
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == aj {
		goto aw
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aM != 0 {
		aj = aM
		goto aD
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn2371(m, R, v)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aR = v
		aS = Q
		aT = R
		aU = 0
		goto f
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aO = p + 20
	if Q&1 != 0 {
		goto aE
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = bX
aF:
	aV = aP
	goto e
aE:
	aP = aO
	goto aF
ay:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = bZ
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2372(m, p, ak)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b1 = m.G1
	if b1 == aQ {
		aR = ak
		aS = S
		aT = T
		aU = aQ
		goto f
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = N
	goto n
o:
	if V != 0 {
		E = V
		F = q
		G = z
		H = r
		goto b
	}
	aW = c & 3
	if aW != 0 {
		E = aW
		F = q
		G = z
		H = r
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = W & 2048
	if X != 0 {
		E = W
		F = q
		G = X
		H = r
		goto b
	}
	cf = base.B2i32(W&31 != 12)
	if W&31 != 12 {
		ac = c
		au = cf
		av = q
		aw = X
		ax = r
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aY = aX & -2
	al = aY
	s = aX
	aZ = X
	f = aY
	goto p
q:
	B = al
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = base.B2i32(B == 18008448)
	if B == 18008448 {
		a2 = B
		t = a0
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if am != 0 {
		B = am
		goto aG
	}
	an = am
	ao = a0
	goto r
s:
	m.StepsLeft = b - 1
	Fn2371(m, f, 18008448)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	ci = m.G1
	if ci == a1 {
		h = c
		i = an
		j = d
		k = s
		l = ao
		n = f
		o = a1
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a3 = c + 20
	if s&1 != 0 {
		goto aH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cl
aI:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 != 0 {
		a9 = c
		ay = a5
		az = s
		aA = t
		aB = f
		goto O
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if g == 0 {
		ae = c
		I = g
		J = s
		K = t
		L = f
		goto c
	}
	if g&3 != 0 {
		ae = c
		I = g
		J = s
		K = t
		L = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y&2048 != 0 {
		ae = c
		I = g
		J = Y
		K = t
		L = f
		goto c
	}
	if Y&31 != 12 {
		aC = c
		ag = g
		aD = Y
		aE = t
		aF = f
		goto Z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	a7 = a6 & -2
	Z = g
	ap = a7
	C = a7
	D = a6
	goto x
aH:
	a4 = a3
	goto aI
y:
	aa = ap
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 18008448 {
		as = aa
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aq != 0 {
		aa = aq
		goto aJ
	}
	ar = aq
	goto z
A:
	m.StepsLeft = b - 1
	Fn2371(m, C, 18008448)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		h = c
		i = Z
		j = d
		k = ar
		l = C
		n = D
		o = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	at = Z + 20
	if D&1 != 0 {
		goto aK
	}
	cr = *(*int32)(unsafe.Add(a, uint32(at)))
	a8 = cr
aL:
	cs = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cs != 0 {
		ba = c
		bb = at
		bc = d
		bd = as
		be = C
		bf = D
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d+172))) = c
	m.StepsLeft = b
	return c
aK:
	a8 = at
	goto aL
F:
	cu = *(*int32)(unsafe.Add(a, _consts[75]))
	ab = cu
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16821850, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = ab
		i = E
		j = d
		k = F
		l = G
		n = H
		o = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn2372(m, ac, 16821821)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = ac
		i = au
		j = d
		k = av
		l = aw
		n = ax
		o = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cC = *(*int32)(unsafe.Add(a, _consts[75]))
	ad = cC
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16821928, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		h = ad
		i = ay
		j = d
		k = az
		l = aA
		n = aB
		o = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cH = *(*int32)(unsafe.Add(a, _consts[75]))
	af = cH
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, af, 16821888, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		h = af
		i = I
		j = d
		k = J
		l = K
		n = L
		o = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn2372(m, ag, 16821821)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		h = aC
		i = ag
		j = d
		k = aD
		l = aE
		n = aF
		o = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cP = *(*int32)(unsafe.Add(a, _consts[75]))
	aG = cP
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, aG, 16821968, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		h = aG
		i = bb
		j = bc
		k = bd
		l = be
		n = bf
		o = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6570(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aZ, a0, a1, a2, a3, l, a4, a5, a6, a7, a8, f, ad, A, n int32
	var B, a9, ba, bb, bc, bd, be, bf, t, bg, C, bh, bi, ae, af, bj int32
	var D, E, bk, ag, ah, bl, bm, bn, bo, bp, bq, br, h, bs, bt, bu int32
	var bv, bw, bx, by, ai, bz, aj, bA, bB, bC, ak, bD, bE, al, am, bF int32
	var bG, bH, bI, bJ, bK, an, bL, bM, bN, bO, bP, ao, bQ, g, bR, u int32
	var bS, ap, bT, bU, aq, d, e, bV, ar, bW, bX, bY, bZ, b0, as, b1 int32
	var b2, v, at, b3, F, b4, b5, b6, b7, b8, b9, ca, cb, au, cc, cd int32
	var G, ce, av, cf, cg, H, ch, ci, cj, ck, cl, cm, aw, cn, co, cp int32
	var ax, ay, cq, w, cr, cs, ct, az, aA, cu, i, aB, aC, aD, I, J int32
	var K, aE, o, p, aF, aG, aH, L, N, O, aI, aJ, aK, aL, cv, aM int32
	var cw, q, P, Q, R, aN, x, S, aO, cx, cy, cz, T, cA, j, r int32
	var U, V, cB, W, aP, aQ, y, z, aR, cC, aS, aT, aU, aV, aW, X int32
	var aX, aY, b, cD, Y, Z, aa, ab, ac, cE, cF, cG, cH, cI, cJ, s int32
	var cK, cL, cM int32
	k = 0
	aZ = m.G1
	if aZ == 2 {
		goto m
	}
	f = l0
	ad = k
	A = k
	n = k
	B = k
n:
	a9 = m.G1
	if a9 == 2 {
		goto o
	}
	t = k
p:
	bg = m.G1
	if bg != 0 {
		goto q
	}
	C = f & 1
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	E = C
t:
	bk = m.G1
	ag = 0
	if base.B2i32(bk == ag)|base.B2i32(t == ag) != 0 {
		goto u
	}
	g = E
v:
	bR = m.G1
	if bR != 0 {
		goto w
	}
	u = base.B2i32(g == 2)
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	d = f
	e = u
z:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(t == 1) != 0 {
		goto A
	}
	w = n
B:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	x = d
	S = e
	aO = w
D:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(t == 2) != 0 {
		goto E
	}
	T = x
F:
	cA = m.G1
	if cA == 0 {
		b = T
		goto a
	}
	j = T
	r = g
	U = S
	V = B
d:
	cB = m.G1
	if cB != 0 {
		goto G
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if uint32(W-58) < 4294967286 {
		b = j
		goto a
	}
	if 53 < W {
		b = j
		goto a
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	if uint32(aP-58) < 4294967286 {
		b = j
		goto a
	}
	aQ = V + (W*10+aP)*60 - 1900800
H:
	y = j
	z = U
	aR = aQ
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	b = y
a:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = a4
	ad = a8
	A = a5
	n = a6
	B = a7
	goto n
b:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ac
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = B
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	m.StepsLeft = c
	return 0
o:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	t = bf
	goto p
q:
	C = ad
	goto r
s:
	if C != 0 {
		b = f
		goto a
	}
	bi = base.B2i32(f == 0)
	if f == 0 {
		D = bi
		goto e
	}
	ae = f & 2
	if ae != 0 {
		D = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = base.B2i32(af&31 == 10)
	if af&31 == 10 {
		b = f
		goto a
	}
	D = bj
e:
	E = D
	goto t
u:
	ah = 0
	bl = m.G1
	if bl == 2 {
		goto L
	}
	h = f
M:
	bs = m.G1
	if bs == 2 {
		goto N
	}
	ai = ah
O:
	bz = m.G1
	if bz != 0 {
		goto P
	}
	aj = base.B2i32(h == 0)
Q:
	bA = m.G1
	if bA == 0 {
		goto R
	}
S:
	bC = m.G1
	ak = 0
	if base.B2i32(bC == ak)|base.B2i32(ai == ak) != 0 {
		goto T
	}
	al = h
U:
	am = al
V:
	bF = m.G1
	if bF == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bQ = m.G1
	if bQ == 1 {
		Y = f
		Z = E
		aa = A
		ab = n
		ac = 0
		goto b
	}
	g = ao
	goto v
L:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = br
	goto M
X:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + an
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = h
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + an
	ao = 0
	goto f
N:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ai = by
	goto O
P:
	aj = ah
	goto Q
R:
	if aj != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if bB&31 == 5 {
		am = h
		goto V
	}
g:
	goto S
T:
	m.StepsLeft = c - 1
	bD = Fn4449(m, h, 5, 16845851, 3377)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto X
	}
	al = bD
	goto U
W:
	ao = am
	goto f
w:
	u = A
	goto x
y:
	if u != 0 {
		x = f
		S = u
		aO = n
		goto D
	}
	ap = g + 16
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bT&32 != 0 {
		goto Y
	}
	aq = ap
Z:
	d = 2
	e = aq
	goto z
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bU
	goto Z
A:
	ar = 0
	bW = m.G1
	if bW == 2 {
		goto aa
	}
	v = g
	at = ar
ab:
	b3 = m.G1
	if b3 != 0 {
		goto ac
	}
	F = 0
ad:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto ae
	}
	au = ar
af:
	if base.B2i32(b4 == 0)|base.B2i32(au == 0) != 0 {
		goto ag
	}
	G = v
ah:
	ce = m.G1
	if ce == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = 1
	cq = m.G1
	if cq == ay {
		Y = d
		Z = g
		aa = e
		ab = n
		ac = ay
		goto b
	}
	w = ax
	goto B
aj:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = v
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = F
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	ax = 0
	goto h
aa:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(as)))
	b2 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	v = b1
	at = b2
	goto ab
ac:
	F = at
	goto ad
ae:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	au = cb
	goto af
ag:
	m.StepsLeft = c - 1
	cc = Fn1919(m, v)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aj
	}
	G = cc
	goto ah
ai:
	if G < 0 {
		H = F
		goto i
	}
	av = G & 16777215
	cf = *(*int32)(unsafe.Add(a, _consts[60]))
	if cf <= av {
		H = 0
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av<<4)+uint32(_consts[61])))
	H = cg
i:
	ax = H
	goto h
C:
	cs = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cs != 1 {
		b = d
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(w+71))))
	if ct&1 != 0 {
		b = d
		goto a
	}
	az = 0
	aA = 3
	cu = *(*int32)(unsafe.Add(a, uint32(g+12)))
	switch cu - 1 {
	case 0:
		goto ak
	default:
		b = d
		goto a
	case 2:
		goto al
	case 4:
		q = az
		P = aA
		goto c
	case 5:
		aM = az
		goto j
	case 6:
		goto am
	case 8:
		goto an
	}
k:
	y = d
	z = e
	aR = -1900800
	goto I
c:
	Q = e + P
	if q != 0 {
		goto ao
	}
	if Q != 0 {
		j = d
		r = Q
		U = e
		V = -31680
		goto d
	}
	goto k
am:
	q = e + 5
	P = aA
	goto c
j:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if cw == 58 {
		q = aM
		P = 4
		goto c
	}
	b = d
	goto a
an:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if cv != 58 {
		b = d
		goto a
	}
	aM = e + 7
	goto j
al:
	J = 16910486
	K = e
	aE = 3
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if p != 0 {
		goto aq
	}
	aF = 0
ar:
	if aF == 0 {
		goto as
	}
	if uint32((o-65)&255) < 26 {
		goto at
	}
	L = o
au:
	if uint32((p-65)&255) < 26 {
		goto av
	}
	N = p
aw:
	if L == N&255 {
		goto ax
	}
	if base.I32_extend8_s(N) < base.I32_extend8_s(L) {
		goto ay
	}
	aJ = -1
az:
	aK = aJ
aA:
	aL = aK
aB:
	if aL != 0 {
		goto k
	}
	m.StepsLeft = c
	return 10
ak:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i == 90 {
		goto aC
	}
	aB = i - 65
	if uint32(aB&255) <= 8 {
		I = i + -64
		goto l
	}
	aC = 2
	aD = 255
	if uint32((i-75)&aD) <= uint32(aC) {
		I = aB & aD
		goto l
	}
	if 11 < uint32((i-78)&255) {
		b = aC
		goto a
	}
	I = base.I32_extend8_s(77 - i)
l:
	m.StepsLeft = c
	return I*7200 | 1
aC:
	m.StepsLeft = c
	return 10
aq:
	aF = o
	goto ar
as:
	if p&255 != 0 {
		goto aD
	}
	aG = 0
aE:
	if o != 0 {
		goto aF
	}
	aH = aG
aG:
	aL = aH
	goto aB
aD:
	aG = -1
	goto aE
aF:
	aH = 1
	goto aG
at:
	L = o | 32
	goto au
av:
	N = p | 32
	goto aw
ax:
	O = 1
	aI = aE - O
	if aI == 0 {
		aK = 0
		goto aA
	}
	J = J + O
	K = K + O
	aE = aI
	goto ap
ay:
	aJ = 1
	goto az
ao:
	R = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if uint32(R-58) < 4294967286 {
		b = d
		goto a
	}
	if 53 < R {
		b = d
		goto a
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	if uint32(aN-58) < 4294967286 {
		b = d
		goto a
	}
	j = d
	r = Q
	U = e
	V = R*10 + aN - 32208
	goto d
E:
	m.StepsLeft = c - 1
	cy = Fn6579(m, x)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		Y = x
		Z = g
		aa = S
		ab = aO
		ac = 2
		goto b
	}
	T = cy
	goto F
G:
	aQ = r
	goto H
J:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch aS - 43 {
	case 0, 2:
	default:
		b = y
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	if uint32(aT-58) < 4294967286 {
		b = y
		goto a
	}
	aU = 2
	aV = int32(*(*int8)(unsafe.Add(a, uint32(z+aU))))
	if uint32(aV-58) < 4294967286 {
		b = aU
		goto a
	}
	aW = 10
	X = (aT*aW+aV)*3600 + aR
	if aS == 45 {
		goto aH
	}
	aX = X
aI:
	aY = 1
	m.StepsLeft = c
	return aX<<(uint(aY)%32) | aY
aH:
	if X == 0 {
		b = aW
		goto a
	}
	aX = 0 - X
	goto aI
K:
	m.StepsLeft = c
	return b
}
func Fn6591(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, cD, cE, cF, cG, cH, ab, cI, cJ, cK, ac, J, bi, cL, cM, cN int32
	var cO, cP, cQ, cR, v, cS, cT, bj, r, cU, bk, K, cV, cW, cX, cY int32
	var cZ, L, c0, c1, c2, c3, c4, j, N, O, bl, bm, c5, c6, c7, c8 int32
	var c9, da, db, ad, dc, dd, bn, A, P, de, df, bo, bp, at, Q, R int32
	var dg, ae, au, av, dh, bq, di, dj, br, dk, bs, dl, af, dm, S, T int32
	var U, dn, bt, do, dp, bu, bv, bw, dq, dr, ds, aw, dt, du, dv, ax int32
	var ay, az, aA, dw, dx, dy, dz, dA, dB, V, dC, dD, dE, bx, dF, aB int32
	var dG, aC, dH, aD, by, k, ag, dI, bz, bA, bB, ah, dJ, dK, dL, dM int32
	var dN, dO, bC, dP, dQ, ai, aE, dR, dS, dT, dU, dV, dW, dX, dY, bD int32
	var dZ, d0, bE, d1, d2, d3, d4, d5, d6, d7, bF, d8, d9, ea, bG, bH int32
	var eb, aF, ec, B, W, ed, ee, bI, ef, eg, bJ, f, bK, eh, w, ei int32
	var ej, ek, el, c, bL, bM, d, aG, em, aH, en, eo, ep, eq, er, aI int32
	var es, et, eu, aj, C, bN, ev, ew, ex, ey, ez, eA, eB, bO, eC, eD int32
	var bP, D, eE, bQ, eF, eG, s, eH, bR, bS, eI, eJ, aJ, bT, ak, aK int32
	var X, aL, bU, bV, eK, aM, eL, bW, aN, eM, eN, eO, eP, eQ, eR, aO int32
	var eS, eT, eU, bX, eV, al, eW, am, eX, Y, eY, eZ, e0, e1, e2, l int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, Z, aP, aQ, aR, aS, aT, bY int32
	var aU, aV, fc, fd, fe, ff, fg, fh, fi, aW, fj, fk, aX, t, fl, bZ int32
	var fm, fn, aY, fo, b0, b1, x, b2, aZ, a0, a1, fp, fq, a2, a3, a4 int32
	var an, a5, a6, fr, fs, b3, ft, b4, fu, b5, b6, b7, b8, fv, fw, fx int32
	var fy, fz, fA, n, fB, fC, fD, b9, fE, g, fF, h, o, fG, E, y int32
	var fH, fI, ca, cb, cc, cd, fJ, ce, a7, cf, fK, cg, fL, fM, fN, fO int32
	var fP, a8, fQ, ch, fR, fS, fT, fU, fV, fW, fX, ci, fY, cj, fZ, ao int32
	var f0, ck, cl, f1, f2, p, f3, cm, cn, co, f4, cp, f5, f6, f7, f8 int32
	var f9, ga, gb, a9, gc, gd, ge, ba, gf, bb, gg, cq, gh, cr, bc, gi int32
	var F, G, H, gj, gk, gl, gm, gn, gp, ap, gq, gr, gs int32
	var gt, bd, cs, e, be, ct, cu, cv, aa, bf, cw, bg, cx, q, cy, i int64
	var aq, cz, bh, ar, gu, gv, z, cA, cB, u, cC, I int64
	as = 0
	cD = m.G1
	if cD == 2 {
		goto q
	}
	ac = l0
	bd = 0
	J = as
	bi = as
r:
	cL = m.G1
	if cL == 2 {
		goto s
	}
	v = as
t:
	cS = m.G1
	if cS == 0 {
		goto u
	}
	r = bi
v:
	cU = m.G1
	bk = 0
	if base.B2i32(cU == bk)|base.B2i32(v == bk) != 0 {
		goto w
	}
	aB = ac
x:
	dG = m.G1
	if dG == 0 {
		goto y
	}
	aC = aB
	e = bd
z:
	dH = m.G1
	if dH == 0 {
		goto A
	}
	k = aC
	ag = J
B:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	ah = ag
D:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(v == 1) != 0 {
		goto E
	}
	aF = k
F:
	ec = m.G1
	if ec == 0 {
		f = aF
		bK = ah
		goto G
	}
	B = aF
	W = ah
d:
	ed = m.G1
	if ed == 0 {
		goto H
	}
I:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(v == 2) != 0 {
		goto J
	}
	bJ = B
K:
	f = bJ
	bK = W
G:
	eh = m.G1
	if eh != 0 {
		goto L
	}
	w = base.B2i32(f == 0)
M:
	ei = m.G1
	if ei == 0 {
		goto N
	}
	d = f
	aG = w
O:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(v == 3) != 0 {
		goto P
	}
	al = aG
Q:
	eW = m.G1
	if eW == 0 {
		goto R
	}
	aa = e
	am = al
S:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(v == 4) != 0 {
		goto T
	}
	g = am
U:
	fF = m.G1
	if fF == 0 {
		goto V
	}
	h = d
	q = aa
	o = g
a:
	fG = m.G1
	if fG != 0 {
		goto W
	}
	cy = base.I64_extend_i32_u(h)
X:
	E = h
	i = cy
	y = o
c:
	fH = m.G1
	if fH == 0 {
		goto Y
	}
	cb = E
	cz = i
Z:
	cc = cb
	bh = cz
	cd = y
aa:
	fJ = m.G1
	if fJ == 0 {
		goto ab
	}
	a7 = cc
	ar = bh
	cf = cd
ac:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(v == 5) != 0 {
		goto ad
	}
	bb = a7
ae:
	gg = m.G1
	if gg == 0 {
		bc = bb
		goto i
	}
	cq = bb
	cC = ar
af:
	gh = m.G1
	if gh != 0 {
		goto ag
	}
	cr = base.I32_wrap_i64(cC)
ah:
	bc = cr
i:
	gi = m.G1
	if gi == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	gt = *(*int64)(unsafe.Add(a, uint32(ab)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = cI
	bd = gt
	J = cK
	bi = cJ
	goto r
b:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = H
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = r
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 20
	m.StepsLeft = b
	return 0
s:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	v = cR
	goto t
u:
	cT = m.G0
	bj = cT - 16
	m.G0 = bj
	r = bj
	goto v
w:
	K = 0
	cV = m.G1
	if cV == 2 {
		goto aj
	}
	j = ac
	N = K
	O = K
	bl = K
	bm = K
ak:
	c5 = m.G1
	if c5 == 2 {
		goto al
	}
	ad = K
am:
	dc = m.G1
	if dc == 0 {
		goto an
	}
	A = bl
	P = bm
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	at = N
	Q = O
	R = A
aq:
	dg = m.G1
	if dg == 0 {
		goto ar
	}
	av = at
as:
	dh = m.G1
	bq = 0
	if base.B2i32(dh == bq)|base.B2i32(ad == bq) != 0 {
		goto at
	}
au:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	br = av
aw:
	dk = m.G1
	if dk == 0 {
		goto ax
	}
	S = br
	T = Q
	U = R
e:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(ad == 1) != 0 {
		goto ay
	}
az:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
	bu = S
	bv = T
	bw = U
aB:
	dq = m.G1
	if dq == 0 {
		goto aC
	}
	aw = bu
aD:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ad == 2) != 0 {
		goto aE
	}
aF:
	dv = m.G1
	if dv == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dF = m.G1
	if dF == 1 {
		F = ac
		I = bd
		G = J
		H = 0
		goto b
	}
	aB = bx
	goto x
aj:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 20
	cZ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	j = c0
	N = c1
	O = c4
	bl = c2
	bm = c3
	goto ak
f:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aA
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ay
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	bx = 0
	goto j
al:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ad = db
	goto am
an:
	dd = m.G0
	bn = dd - 16
	m.G0 = bn
	A = base.B2i32(j == 0)
	P = bn
	goto ao
ap:
	if A != 0 {
		S = N
		T = O
		U = A
		goto e
	}
	if j&3 != 0 {
		S = N
		T = O
		U = A
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if df&31 != 12 {
		S = N
		T = O
		U = A
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bp = bo & -2
	at = bp
	Q = bo
	R = bp
	goto aq
ar:
	ae = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 18008752 {
		br = ae
		goto aw
	}
	au = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if au != 0 {
		ae = au
		goto aH
	}
	av = au
	goto as
at:
	m.StepsLeft = b - 1
	Fn2371(m, R, 18008752)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		ax = av
		ay = Q
		az = R
		aA = 0
		goto f
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bs = j + 20
	if Q&1 == 0 {
		goto aI
	}
	af = bs
aJ:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(af+28))))
	if dm&14336 == 6144 {
		bu = af
		bv = Q
		bw = R
		goto aB
	}
	m.G0 = P + 16
	bx = af
	goto j
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(bs)))
	af = dl
	goto aJ
ay:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16859712)
	a = m.M
	b = m.StepsLeft
	bt = 1
	do = m.G1
	if do == bt {
		ax = S
		ay = T
		az = U
		aA = bt
		goto f
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	dr = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	ds = Fn4410(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P))) = ds
	aw = dr
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16958983, P)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		ax = aw
		ay = bv
		az = bw
		aA = 2
		goto f
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cs = *(*int64)(unsafe.Add(a, uint32(aB)))
	aC = base.B2i32(cs&1 == 0)
	e = cs
	goto z
A:
	if aC != 0 {
		by = base.I32_wrap_i64(e)
		k = by
		ag = base.B2i32(by == 0)
		goto B
	}
	be = e >> 1
	aD = base.B2i32(be != 0)
	if aD != 0 {
		ct = 1000000000
		cu = base.I64_div_s(be, ct)
		cv = 1
		E = aD
		i = ((be-cu*ct)>>63+cu)<<(uint(cv)%64) | cv
		y = J
		goto c
	}
	cc = aD
	bh = 0
	cd = J
	goto aa
C:
	if ag != 0 {
		B = k
		W = ag
		goto d
	}
	bz = k & 2
	if bz != 0 {
		B = k
		W = bz
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = base.B2i32(bA&31 != 10)
	if bA&31 != 10 {
		B = k
		W = bB
		goto d
	}
	ah = bB
	goto D
E:
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	ai = k
	aE = 2000000001
aL:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto aM
	}
	bD = 0
aN:
	if base.B2i32(dR == 0)|base.B2i32(bD == 0) != 0 {
		goto aO
	}
	bE = ai
aP:
	d1 = m.G1
	if d1 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bH = 1
	eb = m.G1
	if eb == bH {
		F = k
		I = e
		G = ah
		H = bH
		goto b
	}
	aF = bG
	goto F
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bC)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ai = dP
	aE = dQ
	goto aL
aR:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ai
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aE
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	bG = 0
	goto k
aM:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bD = dY
	goto aN
aO:
	m.StepsLeft = b - 1
	dZ = Fn1669(m, ai, aE, 47)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aR
	}
	bE = dZ
	goto aP
aQ:
	bG = bE
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(r))) = 2000000001
	goto I
J:
	bI = 1
	m.StepsLeft = b - 1
	ef = Fn6978(m, B, 3697, bI, r)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == bI {
		F = B
		I = e
		G = W
		H = 2
		goto b
	}
	bJ = ef
	goto K
L:
	w = bK
	goto M
N:
	if w != 0 {
		c = f
		goto g
	}
	if f&3 != 0 {
		c = f
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if ej&31 != 15 {
		c = f
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ek != 3 {
		h = f
		q = e
		o = w
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = el
g:
	if c&1 != 0 {
		goto aS
	}
	if c == 0 {
		h = c
		q = e
		o = w
		goto a
	}
	if c&2 != 0 {
		h = c
		q = e
		o = w
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = base.B2i32(bL&31 != 10)
	if bL&31 != 10 {
		h = c
		q = e
		o = bM
		goto a
	}
	d = c
	aG = bM
	goto O
aS:
	E = c
	i = base.I64_extend_i32_s(c)
	y = w
	goto c
P:
	aH = 0
	en = m.G1
	if en == 2 {
		goto aT
	}
	aj = d
	C = aH
	bN = aH
aU:
	ev = m.G1
	if ev == 2 {
		goto aV
	}
	bO = aH
aW:
	eC = m.G1
	if eC == 0 {
		goto aX
	}
	D = bN
aY:
	eE = m.G1
	bQ = 0
	if base.B2i32(eE == bQ)|base.B2i32(bO == bQ) != 0 {
		goto aZ
	}
	s = aj
a0:
	eH = m.G1
	if eH == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eV = m.G1
	if eV == 1 {
		F = d
		I = e
		G = aG
		H = 3
		goto b
	}
	al = bX
	goto Q
aT:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 12
	er = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(aI)))
	et = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aj = es
	C = eu
	bN = et
	goto aU
a2:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aj
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = D
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	bX = 0
	goto l
aV:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bO = eB
	goto aW
aX:
	eD = m.G0
	bP = eD - 16
	m.G0 = bP
	D = bP
	goto aY
aZ:
	m.StepsLeft = b - 1
	eF = Fn4451(m, aj)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto a2
	}
	s = eF
	goto a0
a1:
	if s&1 != 0 {
		goto a3
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if bS&16384 == 0 {
		goto a4
	}
	aJ = s + 12
	bT = int32(uint32(bS)>>15) & 511
a5:
	ak = aJ
	aK = bT<<2 + aJ
a6:
	X = aK
	aL = ak - aK
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) <= uint32(ak) {
		goto a8
	}
	bU = 4
	bV = X - bU
	eK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if eK == 0 {
		X = bV
		aL = aL + bU
		goto a7
	}
a8:
	if X == ak {
		goto a9
	}
	eL = *(*int32)(unsafe.Add(a, uint32(X-4)))
	bW = base.I32_clz(eL)
	if C != 0 {
		goto ba
	}
bb:
	aN = 0 - (aL + int32(uint32(bW)>>3))
m:
	m.G0 = D + 16
	bX = aN
	goto l
a3:
	bR = s >> 31
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s>>1 ^ bR - bR
	ak = D + 12
	aK = D + 16
	goto a6
a4:
	eI = *(*int32)(unsafe.Add(a, uint32(s+16)))
	eJ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aJ = eI
	bT = eJ
	goto a5
a9:
	aM = 0
	if C == aM {
		aN = aM
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	aN = aM
	goto m
ba:
	*(*int32)(unsafe.Add(a, uint32(C))) = bW & 7
	goto bb
R:
	if 8 < uint32(al) {
		h = d
		q = e
		o = al
		goto a
	}
	aa = 1
	am = r + 8
	goto S
T:
	Y = 0
	eY = m.G1
	if eY == 2 {
		goto bc
	}
	Z = d
	aP = am
	aQ = 1
	aR = 8
	aS = Y
	aT = 64
	bY = Y
	aU = Y
	aV = Y
bd:
	fc = m.G1
	if fc == 2 {
		goto be
	}
	aW = Y
bf:
	fj = m.G1
	if fj == 0 {
		goto bg
	}
	t = bY
bh:
	fl = m.G1
	bZ = 0
	if base.B2i32(fl == bZ)|base.B2i32(aW == bZ) != 0 {
		goto bi
	}
	aY = Z
bj:
	fo = m.G1
	if fo == 0 {
		goto bk
	}
	an = aY
	a5 = aU
	a6 = aV
bl:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(aW == 1) != 0 {
		goto bm
	}
	b4 = an
bn:
	fu = m.G1
	if fu == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fE = m.G1
	if fE == 1 {
		F = d
		I = aa
		G = am
		H = 4
		goto b
	}
	g = b9
	goto U
bc:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 36
	e2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l)))
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(l)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Z = e3
	aP = fb
	aQ = e4
	aR = e5
	aS = e6
	aT = e7
	bY = e8
	aU = e9
	aV = fa
	goto bd
o:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = b8
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = b6
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = b7
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 36
	b9 = 0
	goto n
be:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aW = fi
	goto bf
bg:
	fk = m.G0
	aX = fk - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = Z
	t = aX
	goto bh
bi:
	m.StepsLeft = b - 1
	fm = Fn4451(m, Z)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		b5 = Z
		b6 = aU
		b7 = aV
		b8 = 0
		goto o
	}
	aY = fm
	goto bj
bk:
	b0 = t + 12
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b0))) = aY
	b1 = 1
	x = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if x&b1 != 0 {
		goto bp
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a0&8192 != 0 {
		goto bq
	}
	a1 = -1
br:
	if a0&16384 == 0 {
		goto bs
	}
	a2 = int32(uint32(a0)>>15) & 511
	a3 = a1
	a4 = x + 12
p:
	an = a4
	a5 = a2
	a6 = a3
	goto bl
bp:
	b2 = 1
	aZ = x >> 31
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = x>>(uint(b2)%32) ^ aZ - aZ
	a2 = b1
	a3 = aZ | b2
	a4 = t + 8
	goto p
bq:
	a1 = 1
	goto br
bs:
	fp = *(*int32)(unsafe.Add(a, uint32(x+12)))
	fq = *(*int32)(unsafe.Add(a, uint32(x+16)))
	a2 = fp
	a3 = a1
	a4 = fq
	goto p
bm:
	m.StepsLeft = b - 1
	fs = Fn1624(m, a6, an, a5, aP, aQ, aR, aS, aT)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	ft = m.G1
	if ft == b3 {
		b5 = an
		b6 = a5
		b7 = a6
		b8 = b3
		goto o
	}
	b4 = fs
	goto bn
bo:
	m.G0 = t + 16
	b9 = b4
	goto n
V:
	switch g + 1 {
	case 0:
		goto bt
	case 1:
		E = d
		i = aa
		y = g
		goto c
	default:
	}
	if g != 1 {
		h = d
		q = aa
		o = g
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if 4611686018427387903 < uint64(bg) {
		h = d
		q = bg
		o = g
		goto a
	}
	cx = 1
	E = d
	i = bg<<(uint(cx)%64) | cx
	y = g
	goto c
bt:
	bf = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if 4611686018427387904 < uint64(bf) {
		h = d
		q = bf
		o = g
		goto a
	}
	cw = 1
	E = d
	i = cw - bf<<(uint(cw)%64)
	y = g
	goto c
W:
	cy = q
	goto X
Y:
	fI = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		cq = fI
		cC = i
		goto af
	}
	aq = i >> 1
	ca = base.B2i32(2147483647 < uint64(aq+1073741824))
	if 2147483647 < uint64(aq+1073741824) {
		a7 = ca
		ar = aq
		cf = y
		goto ac
	}
	cb = ca
	cz = aq
	goto Z
ab:
	ce = 1
	bc = base.I32_wrap_i64(bh)<<(uint(ce)%32) | ce
	goto i
ad:
	cg = 0
	fL = m.G1
	if fL == 2 {
		goto bu
	}
	z = ar
	ch = cg
	cA = 0
bv:
	fR = m.G1
	if fR == 2 {
		goto bw
	}
	ci = cg
bx:
	fY = m.G1
	if fY == 0 {
		goto by
	}
	ao = ch
	u = cA
bz:
	f0 = m.G1
	ck = 0
	if base.B2i32(f0 == ck)|base.B2i32(ci == ck) != 0 {
		goto bA
	}
	p = ao
bB:
	f3 = m.G1
	if f3 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gf = m.G1
	if gf == 1 {
		F = a7
		I = ar
		G = cf
		H = 5
		goto b
	}
	bb = ba
	goto ae
bu:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 20
	fP = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fP)))
	gu = *(*int64)(unsafe.Add(a, uint32(a8)))
	gv = *(*int64)(unsafe.Add(a, uint32(a8)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	z = gu
	ch = fQ
	cA = gv
	goto bv
bD:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = z
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(a9)+12)) = u
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 20
	ba = 0
	goto h
bw:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	ci = fX
	goto bx
by:
	if !(uint64(z+1073741824) <= 2147483647) {
		cB = z >> 63
		fZ = *(*int32)(unsafe.Add(a, _consts[28]))
		ao = fZ
		u = cB ^ z - cB
		goto bz
	}
	cj = 1
	ba = base.I32_wrap_i64(z)<<(uint(cj)%32) | cj
	goto h
bA:
	cl = 1
	m.StepsLeft = b - 1
	f1 = Fn1604(m, ao, 2, cl)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cl {
		goto bD
	}
	p = f1
	goto bB
bC:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if cm&16384 != 0 {
		goto bE
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int64)(unsafe.Add(a, uint32(f4))) = u
	if 4294967296 <= uint64(u) {
		goto bF
	}
	cp = base.B2i32(base.I32_wrap_i64(u) != 0)
bG:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = cp
bH:
	if z < 0 {
		goto bI
	}
bJ:
	ba = p
	goto h
bE:
	*(*int64)(unsafe.Add(a, uint32(p+12))) = u
	if base.I32_wrap_i64(u) != 0 {
		goto bK
	}
	cn = 0
bL:
	if 4294967296 <= uint64(u) {
		goto bM
	}
	co = cn
bN:
	*(*int32)(unsafe.Add(a, uint32(p))) = cm&-16744449 | co
	goto bH
bK:
	cn = 32768
	goto bL
bM:
	co = 65536
	goto bN
bF:
	cp = 2
	goto bG
bI:
	f5 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f5 & -8193
	goto bJ
ag:
	cr = cq
	goto ah
ai:
	m.G0 = r + 16
	m.StepsLeft = b
	return bc
}
func Fn6688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, d, e, f, g, h, i, c int32
	j = -1
	b = l0 & 32512
	if uint32(b) <= 4095 {
		goto c
	}
	if b == 4096 {
		goto a
	}
	if b == 16384 {
		goto a
	}
	if b != 8192 {
		c = j
		goto b
	}
a:
	k = 98304
	if l0&k == k {
		c = j
		goto b
	}
	if l0&32768 != 0 {
		goto d
	}
	d = 0
e:
	if l0&65536 != 0 {
		goto f
	}
	e = d
g:
	if l0&1048576 != 0 {
		goto h
	}
	f = e
i:
	if l0&4096 != 0 {
		goto j
	}
	g = f
k:
	if l0&8192 != 0 {
		goto l
	}
	h = g
m:
	if l0&16384 != 0 {
		goto n
	}
	i = h
o:
	if l0&256 == 0 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+i<<2))) = 16858764
	c = i + 1
b:
	return c
c:
	if b == 0 {
		goto a
	}
	if b == 256 {
		goto a
	}
	c = j
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16857999
	d = 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1+d<<2))) = 16858015
	e = d + 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1+e<<2))) = 16852172
	f = e + 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1+f<<2))) = 16858782
	g = f + 1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1+g<<2))) = 16858753
	h = g + 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1+h<<2))) = 16858784
	i = h + 1
	goto o
}
func Fn6692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, K, C, w, ag, aB, aC, ah, aD, x, y, bG, bH, bI, bJ, bK int32
	var bL, bM, h, bN, bO, aE, bP, ai, d, u, bQ, bR, L, bS, N, bT int32
	var aF, D, bU, bV, bW, bX, bY, O, bZ, b0, b1, b2, P, aG, aH, aI int32
	var b3, b4, b5, b6, b7, b8, b9, aJ, ca, cb, aj, aK, aL, aM, aN, aO int32
	var cc, Q, cd, aP, R, aQ, S, ce, aR, cf, aS, aT, aU, aV, aW, cg int32
	var ak, al, ch, aX, ci, cj, ck, cl, cm, cn, co, cp, T, cq, cr, cs int32
	var ct, aY, cu, cv, E, z, cw, cx, aZ, cy, am, cz, U, cA, cB, V int32
	var F, cC, cD, cE, W, cF, an, G, cG, cH, X, cI, cJ, ao, cK, a0 int32
	var cL, ap, cM, j, Y, cN, e, cO, cP, Z, cQ, aa, cR, a1, ab, cS int32
	var aq, A, a2, a3, a4, a5, ar, a6, a7, a8, as, a9, ba, cT, H, at int32
	var au, i, k, v, cU, ac, cV, cW, cX, cY, cZ, ad, c0, c1, c2, c3 int32
	var ae, av, bb, bc, c4, c5, c6, c7, c8, c9, da, bd, db, dc, dd, aw int32
	var ax, de, be, df, dg, bf, dh, di, dj, dk, dl, dm, dn, af, do, dp int32
	var dq, bg, dr, c, ds, bh, dt, du, B, dv, bi, ay, az, dw, dx, dy int32
	var I, dz, dA, dB, dC, dD, dE, dF, bj, dG, bk, bl, aA, bm, bn, bo int32
	var bp, dH, dI, dJ, bq, J, dK, l, n, o, p, q, r, s, dL, dM int32
	var dN, dO, dP, dQ, g, dR, dS, dT int32
	var dU int64
	t = 0
	br = m.G1
	if br == 2 {
		goto m
	}
	K = l0
	C = l1
	w = l2
	ag = l3
	aB = t
	aC = t
	ah = t
	aD = t
	x = t
	y = t
n:
	bG = m.G1
	if bG == 2 {
		goto o
	}
	h = t
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	ai = aB
	d = aC
	u = aD
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	L = ai
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	N = L
v:
	bT = m.G1
	aF = 0
	if base.B2i32(bT == aF)|base.B2i32(h == aF) != 0 {
		goto w
	}
x:
	aY = N
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	E = aY
	z = ah
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	am = C
C:
	cz = m.G1
	if cz != 0 {
		goto D
	}
	U = base.B2i32(am == 0)
E:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	V = U
	F = E
G:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	W = V
I:
	cF = m.G1
	if cF == 0 {
		goto J
	}
K:
	an = W
	G = F
f:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	j = an
	Y = w
M:
	cN = m.G1
	if cN == 0 {
		goto N
	}
	au = Y
	i = z
	k = x
	v = y
O:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	c = au
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	az = G
S:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	dy = m.G1
	if dy != 0 {
		goto V
	}
	I = base.B2i32(c == 0)
W:
	dz = m.G1
	if dz == 0 {
		goto X
	}
Y:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
b:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	bj = c
ab:
	dG = m.G1
	if dG == 0 {
		goto ac
	}
	bl = bj
ad:
	aA = bl
	bm = I
	bn = i
	bo = k
	bp = v
ae:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
ag:
	dJ = m.G1
	if dJ != 0 {
		goto ah
	}
	bq = 0
ai:
	J = bq
c:
	dK = m.G1
	if dK == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 40
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = bw
	C = bF
	w = bx
	ag = by
	aB = bz
	aC = bA
	ah = bB
	aD = bC
	x = bD
	y = bE
	goto n
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = s
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = r
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 40
	m.StepsLeft = b
	return 0
o:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	h = bM
	goto p
q:
	bO = m.G0
	aE = bO - 16
	m.G0 = aE
	bP = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ai = bP
	d = aE
	u = -1
	goto r
s:
	if ai != 0 {
		J = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bR = *(*int32)(unsafe.Add(a, _consts[16]))
	L = bR
	goto t
u:
	if L != 0 {
		aY = L
		goto y
	}
	N = d + 8
	goto v
w:
	D = 0
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	P = N
	aG = D
	aH = D
	aI = D
al:
	b3 = m.G1
	if b3 == 2 {
		goto am
	}
	aJ = D
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
	aP = D
	R = aG
	aQ = aH
	S = aI
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	al = aQ
ar:
	ch = m.G1
	aX = 0
	if base.B2i32(ch == aX)|base.B2i32(aJ == aX) != 0 {
		goto as
	}
g:
	cj = m.G1
	if cj == 0 {
		goto at
	}
h:
	ct = m.G1
	if ct == 1 {
		l = C
		n = w
		o = N
		p = ah
		q = x
		r = y
		s = 0
		goto a
	}
	goto x
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = bZ
	aG = b2
	aH = b0
	aI = b1
	goto al
au:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	goto h
am:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aJ = b9
	goto an
ao:
	cb = m.G0
	aj = cb - 16
	m.G0 = aj
	aK = *(*int32)(unsafe.Add(a, _consts[34]))
	aL = *(*int32)(unsafe.Add(a, _consts[16]))
	if aL != 0 {
		Q = aL
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	if aO == aN {
		Q = aN
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	Q = cc
i:
	cd = *(*int32)(unsafe.Add(a, uint32(aK+44)))
	aP = base.B2i32(Q != cd)
	R = aj
	aQ = Q
	S = aK
	goto ap
aq:
	if aP == 0 {
		goto av
	}
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	if aT != 0 {
		ak = aT
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	if aW == aV {
		ak = aV
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	ak = cg
j:
	al = ak
	goto ar
av:
	aR = S + 48
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cf + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	goto g
as:
	m.StepsLeft = b - 1
	Fn7437(m, al, S, P)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto au
	}
	goto g
at:
	m.G0 = R + 16
	goto h
z:
	cv = *(*int32)(unsafe.Add(a, _consts[76]))
	E = cv
	z = d + 12
	goto A
B:
	m.StepsLeft = b - 1
	cx = Fn5818(m, E, C, z)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cy = m.G1
	if cy == aZ {
		l = C
		n = w
		o = E
		p = z
		q = x
		r = y
		s = aZ
		goto a
	}
	am = cx
	goto C
D:
	U = am
	goto E
F:
	if U != 0 {
		an = U
		G = E
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = cB
	F = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	cD = Fn5818(m, V, w, F)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		l = V
		n = w
		o = F
		p = z
		q = x
		r = y
		s = 2
		goto a
	}
	W = cD
	goto I
J:
	if W != 0 {
		an = W
		G = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto K
L:
	cH = *(*int32)(unsafe.Add(a, _consts[16]))
	if cH == 0 {
		goto aw
	}
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ap == 0 {
		J = u
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	j = ap
	Y = cM
	goto M
aw:
	X = *(*int32)(unsafe.Add(a, _consts[34]))
	cI = *(*int32)(unsafe.Add(a, uint32(X+184)))
	cJ = *(*int32)(unsafe.Add(a, uint32(X+44)))
	if cI == cJ {
	}
	ao = X + 48
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	a0 = cK - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a0
	cL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cL == 0 {
		goto ay
	}
az:
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(X+44))) = 0
	goto az
N:
	if Y != 0 {
		aA = Y
		bm = G
		bn = z
		bo = x
		bp = y
		goto ae
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cO = base.B2i32(e == 0)
	if e == 0 {
		J = u
		goto c
	}
	if e&3 == 0 {
		A = e
		goto d
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cP == 0 {
		goto aA
	}
	Z = e + 1
	if Z&3 == 0 {
		A = Z
		goto d
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cQ == 0 {
		H = Z
		goto e
	}
	aa = e + 2
	if aa&3 == 0 {
		A = aa
		goto d
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cR == 0 {
		H = aa
		goto e
	}
	a1 = 3
	ab = e + a1
	if ab&a1 == 0 {
		A = ab
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cS == 0 {
		H = ab
		goto e
	}
	aq = e + 4
	if aq&3 != 0 {
		H = aq
		goto e
	}
	A = aq
d:
	a2 = A - 5
	a3 = A - 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 4
	a5 = a2 + a4
	ar = a3 + a4
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	a7 = -2139062144
	if (16843008-a6|a6)&a7 == a7 {
		a2 = a5
		a3 = ar
		goto aB
	}
	a8 = a5
	as = ar
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 1
	ba = a8 + a9
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cT != 0 {
		a8 = ba
		as = as + a9
		goto aC
	}
	H = ba
e:
	at = H - e
aD:
	au = cO
	i = at
	k = at + 10
	v = e
	goto O
aA:
	at = 0
	goto aD
P:
	ac = 0
	cV = m.G1
	if cV == 2 {
		goto aE
	}
	ae = ac
	av = k
	bb = ac
	bc = ac
aF:
	c4 = m.G1
	if c4 == 2 {
		goto aG
	}
	bd = ac
aH:
	db = m.G1
	if db == 0 {
		goto aI
	}
	aw = bb
	ax = bc
aJ:
	de = m.G1
	be = 0
	if base.B2i32(de == be)|base.B2i32(bd == be) != 0 {
		goto aK
	}
	bf = ae
aL:
	dh = m.G1
	if dh == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dr = m.G1
	if dr == 1 {
		l = j
		n = au
		o = G
		p = i
		q = k
		r = v
		s = 3
		goto a
	}
	c = bg
	goto Q
aE:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = c0
	av = c1
	bb = c3
	bc = c2
	goto aF
aN:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aw
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	bg = 0
	goto k
aG:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bd = da
	goto aH
aI:
	dc = *(*int32)(unsafe.Add(a, _consts[57]))
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = dd
	ax = dc
	goto aJ
aK:
	m.StepsLeft = b - 1
	df = Fn5881(m, aw, ae, av, ax)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aN
	}
	bf = df
	goto aL
aM:
	bg = bf
	goto k
R:
	bh = c + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dt&32 != 0 {
		goto aO
	}
	B = bh
aP:
	dv = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(B)+8)) = uint16(dv)
	dU = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(B))) = dU
	if i == 0 {
		ay = B
		goto l
	}
	if i == 0 {
		ay = B
		goto l
	}
	bi = B + 10
	base.MemoryCopy(m, bi, v, i)
	ay = bi
l:
	az = ay
	goto S
aO:
	du = *(*int32)(unsafe.Add(a, uint32(bh)))
	B = du
	goto aP
T:
	m.StepsLeft = b - 1
	Fn5915(m, c, k)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		l = j
		n = c
		o = az
		p = i
		q = k
		r = v
		s = 4
		goto a
	}
	goto U
V:
	I = az
	goto W
X:
	if I != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dA&8 != 0 {
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		l = j
		n = c
		o = I
		p = i
		q = k
		r = v
		s = 5
		goto a
	}
	goto b
aa:
	m.StepsLeft = b - 1
	dE = Fn4098(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		l = j
		n = c
		o = I
		p = i
		q = k
		r = v
		s = 6
		goto a
	}
	bj = dE
	goto ab
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bk == 0 {
		J = u
		goto c
	}
	bl = bk
	goto ad
af:
	m.StepsLeft = b - 1
	Fn6691(m, K, aA, ag)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		l = j
		n = aA
		o = bm
		p = bn
		q = bo
		r = bp
		s = 7
		goto a
	}
	goto ag
ah:
	bq = u
	goto ai
aj:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
}
func Fn6726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, am, an, ao, ap, aq, o, ar, as, at, au, av, f, g, b, W int32
	var X, aw, ax, ay, az, aA, aB, aC, h, aD, aE, Y, p, e, aF, O int32
	var v, aG, Z, P, aH, aa, aI, aJ, q, aK, aL, ab, aM, d, aN, w int32
	var aO, ac, x, i, aP, ad, aQ, aR, aS, Q, aT, r, aU, aV, aW, aX int32
	var aY, aZ, ae, a0, a1, y, z, a2, R, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, af, bb, bc, bd, be, bf, bg, bh, ag, bi, bj, bk, bl, bm, bn int32
	var bo, bp, S, bq, br, ah, ai, bs, bt, A, bu, B, s, t, bv, bw int32
	var aj, bx, by, T, bz, C, D, E, bA, bB, bC, ak, bD, bE, al, F int32
	var U, V, bF, bG, G, H, I, bH, J, K, L, bI, bJ, bK, j, k int32
	var l, n, bL, bM, bN, bO, bP, bQ, u, bR, bS, bT int32
	N = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	f = l0
	g = l1
	b = l2
	W = N
	X = N
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	h = N
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	p = W
	e = X
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	v = p
n:
	aG = m.G1
	if v != 0 {
		goto o
	}
	Z = 1
p:
	P = 0
	aH = m.G1
	if base.B2i32(aH == P)|base.B2i32(h == P) != 0 {
		goto q
	}
	aa = P
r:
	if aa != 0 {
		goto s
	}
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	q = v
v:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	d = g
x:
	aN = m.G1
	if aN != 0 {
		goto y
	}
	w = base.B2i32(d < 0)
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	x = w
	i = q
B:
	aP = m.G1
	if i != 0 {
		goto C
	}
	ad = 1
D:
	if ad != 0 {
		goto E
	}
	r = x
F:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
J:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	S = r
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	B = S
	s = d
	t = i
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	C = B
	D = s
	E = t
P:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
	ak = C
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	al = ak
T:
	F = al
	U = D
	V = E
d:
	bF = m.G1
	if bF == 0 {
		goto U
	}
V:
	G = F
	H = U
	I = V
b:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	J = G
	K = H
	L = I
c:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = ar
	g = av
	b = as
	W = at
	X = au
	goto h
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	m.StepsLeft = c
	return 0
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	h = aC
	goto j
k:
	aE = m.G0
	Y = aE - 16
	m.G0 = Y
	p = base.B2i32(b == 0)
	e = Y
	goto l
m:
	if p != 0 {
		J = f
		K = g
		L = p
		goto c
	}
	if b&3 != 0 {
		J = f
		K = g
		L = p
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O&2048 != 0 {
		J = f
		K = g
		L = O
		goto c
	}
	v = base.B2i32(O&16415 != 16389)
	goto n
o:
	Z = aG
	goto p
q:
	aa = Z
	goto r
s:
	m.StepsLeft = c - 1
	Fn5918(m, b)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		j = f
		k = g
		l = v
		n = 0
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	q = e + 8
	goto v
w:
	m.StepsLeft = c - 1
	aL = Fn6753(m, f, g, q)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aM = m.G1
	if aM == ab {
		j = f
		k = g
		l = q
		n = ab
		goto a
	}
	d = aL
	goto x
y:
	w = f
	goto z
A:
	if w != 0 {
		G = w
		H = d
		I = q
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = ac
	i = base.B2i32(b != ac)
	goto B
C:
	ad = aP
	goto D
E:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 2) != 0 {
		goto aa
	}
	Q = x
ab:
	aT = m.G1
	if aT == 0 {
		G = Q
		H = d
		I = i
		goto b
	}
	r = Q
	goto F
aa:
	m.StepsLeft = c - 1
	aR = Fn1948(m, b, d)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		j = x
		k = d
		l = i
		n = 2
		goto a
	}
	Q = aR
	goto ab
G:
	aV = m.G1
	if aV == 2 {
		goto ac
	}
	y = r
	z = b
ad:
	a2 = m.G1
	R = 0
	a3 = m.G1
	a4 = m.G1
	if a4 == 2 {
		goto ae
	}
	af = 0
af:
	if base.B2i32(base.B2i32(a2 == R)&base.B2i32(y == z) == R)&(base.B2i32(a3 == R)|base.B2i32(af == 0)) != 0 {
		goto ag
	}
e:
	bl = m.G1
	if bl == 1 {
		j = r
		k = d
		l = i
		n = 3
		goto a
	}
	goto H
ac:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = a1
	z = a0
	goto ad
ah:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	goto e
ae:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	af = ba
	goto af
ag:
	m.StepsLeft = c - 1
	Fn5938(m, z, y)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto ah
	}
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto J
K:
	m.StepsLeft = c - 1
	bo = Fn1948(m, b, d)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		j = r
		k = d
		l = i
		n = 4
		goto a
	}
	S = bo
	goto L
M:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if br&48 != 0 {
		G = S
		H = d
		I = i
		goto b
	}
	ah = 0
	if d < ah {
		A = ah
		goto f
	}
	ai = d & 16777215
	bs = *(*int32)(unsafe.Add(a, _consts[60]))
	if bs <= ai {
		A = 0
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[61])))
	A = bt
f:
	bu = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = 2097152
	s = A
	t = base.B2i32(bu != 1)
	goto N
O:
	if t != 0 {
		F = B
		U = s
		V = t
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s+71))))
	if bw&1 != 0 {
		F = B
		U = s
		V = t
		goto d
	}
	aj = b + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bx&32 != 0 {
		goto ai
	}
	T = aj
aj:
	bz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	C = T + bz
	D = T
	E = e + 12
	goto P
ai:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	T = by
	goto aj
Q:
	m.StepsLeft = c - 1
	bB = Fn5893(m, D, C, 0, E)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = C
		k = D
		l = E
		n = 5
		goto a
	}
	ak = bB
	goto R
S:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = bE
	goto T
U:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG&-3145729 | F
	goto V
W:
	m.G0 = e + 16
	m.StepsLeft = c
	return b
X:
	m.StepsLeft = c - 1
	Fn2455(m, b)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		j = J
		k = K
		l = L
		n = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6732(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cC, cD, cE, cF, cG, v, cH, cI, cJ, cK, cL, cM, cN, cO, d int32
	var ba, I, J, K, w, x, t, cP, cQ, cR, cS, cT, cU, cV, c, cW int32
	var D, cX, cY, bb, bc, A, aE, B, cZ, L, bd, aF, aG, aH, c0, be int32
	var c1, c2, bf, N, c3, bg, c4, O, bh, aI, E, c5, F, c6, c7, c8 int32
	var c9, da, P, db, dc, dd, de, df, bi, bj, bk, aJ, ag, dg, dh, di int32
	var dj, dk, dl, dm, ah, dn, do, bl, dp, dq, Q, ai, aj, dr, bm, ds int32
	var bn, dt, du, aK, dv, ak, dw, bo, al, dx, dy, bp, dz, R, dA, bq int32
	var br, aL, aM, dB, dC, dD, bs, dE, bt, dF, aN, aO, aP, aQ, dG, dH int32
	var dI, dJ, dK, dL, S, dM, dN, dO, bu, bv, dP, e, dQ, bw, dR, am int32
	var q, dS, bx, by, bz, r, f, bA, s, bB, bC, dT, dU, dV, bD, bE int32
	var dW, aR, T, C, dX, dY, U, dZ, an, d0, d1, d2, d3, d4, ao, d5 int32
	var d6, d7, d8, ap, aS, aT, aU, d9, ea, eb, ec, ed, ee, ef, aV, eg int32
	var eh, aq, ei, bF, bG, ej, ek, V, el, em, en, eo, aW, aX, aY, ep int32
	var eq, bH, er, bI, es, bJ, bK, bL, bM, bN, et, eu, ev, ew, ex, ey int32
	var ar, ez, eA, eB, bO, eC, aZ, eD, as, y, eE, eF, eG, at, eH, bP int32
	var eI, eJ, eK, eL, eM, bQ, eN, eO, au, bR, eP, eQ, eR, eS, eT, eU int32
	var eV, bS, eW, eX, bT, W, eY, eZ, a0, bU, e0, a1, bV, a2, e1, bW int32
	var e2, e3, a3, e4, e5, e6, e7, e8, e9, fa, bX, fb, fc, fd, bY, fe int32
	var G, ff, fg, av, fh, fi, fj, aw, fk, bZ, fl, fm, fn, fo, fp, b0 int32
	var fq, fr, ax, b1, fs, ft, fu, fv, fw, fx, fy, b2, fz, fA, b3, X int32
	var fB, fC, a4, b4, fD, a5, b5, a6, fE, b6, fF, fG, a7, fH, fI, fJ int32
	var fK, fL, fM, fN, b7, fO, fP, fQ, b8, fR, ay, fS, b9, fT, fU, fV int32
	var fW, fX, ca, fY, fZ, az, cb, f0, f1, f2, f3, f4, f5, f6, cc, f7 int32
	var f8, aA, aB, f9, cd, ga, gb, ce, gc, gd, ge, gf, gg, gh, gi, cf int32
	var gj, gk, gl, cg, gm, ch, a8, Y, aC, gn, gp, gq, gr, ci, aD, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, gs, H, Z, aa, ab, ac int32
	var ad, ae, af, gt, gu, gv, cu, cv, cw, cx, cy, cz, cA, cB, gw, gx int32
	var a9, gy, gz, gA, g, h, i, j, k, l, n, o, p, gB, gC, gD int32
	var gE, gF, gG, z, gH, gI, gJ int32
	_ = gp
	u = 0
	cC = m.G1
	if cC == 2 {
		goto l
	}
	d = l0
	ba = u
	I = u
	J = u
	K = u
	w = u
	x = u
	t = u
m:
	cP = m.G1
	if cP == 2 {
		goto n
	}
	c = u
o:
	cW = m.G1
	if cW != 0 {
		goto p
	}
	D = base.B2i32(d == 0)
q:
	cX = m.G1
	if cX == 0 {
		goto r
	}
	A = D
	aE = I
	B = J
s:
	cZ = m.G1
	if cZ == 0 {
		goto t
	}
	aG = aE
	aH = K
u:
	c0 = m.G1
	be = 0
	if base.B2i32(c0 == be)|base.B2i32(c == be) != 0 {
		goto v
	}
w:
	c2 = m.G1
	if c2 == 0 {
		goto x
	}
	bf = aG
	N = aH
y:
	c3 = m.G1
	if c3 == 0 {
		goto z
	}
	aI = d
	E = bf
A:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(c == 1) != 0 {
		goto B
	}
	e = w
C:
	dQ = m.G1
	if dQ == 0 {
		goto D
	}
	am = aI
	q = x
E:
	dS = m.G1
	if dS == 0 {
		goto F
	}
	by = am
	bz = E
	r = t
G:
	f = by
	bA = A
	s = bz
	bB = B
	bC = N
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = m.G1
	if dT == 0 {
		goto I
	}
	aR = bA
	T = bB
	C = bC
J:
	dX = m.G1
	if dX == 0 {
		goto K
	}
	U = aR
L:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(c == 2) != 0 {
		goto M
	}
	aZ = T
N:
	eD = m.G1
	if eD == 0 {
		a8 = U
		Y = aZ
		aC = C
		goto O
	}
	as = U
	y = aZ
P:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(c == 3) != 0 {
		goto Q
	}
	at = as
R:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 4) != 0 {
		goto S
	}
	G = C
T:
	ff = m.G1
	if ff == 0 {
		goto U
	}
	av = at
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(c == 5) != 0 {
		goto W
	}
	aw = av
X:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 6) != 0 {
		goto Y
	}
	ay = aw
Z:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(c == 7) != 0 {
		goto aa
	}
	ch = y
ab:
	a8 = ay
	Y = ch
	aC = G
O:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(c == 8) != 0 {
		goto ac
	}
ad:
	gr = m.G1
	if gr == 0 {
		goto ae
	}
	cl = f
	cm = a8
	cn = s
af:
	co = cl
	cp = cm
	cq = cn
	cr = Y
	cs = aC
	ct = r
ag:
	gs = m.G1
	if gs == 0 {
		goto ah
	}
	H = co
	Z = cp
	aa = cq
	ab = cr
	ac = cs
	ad = e
	ae = q
	af = ct
b:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(c == 9) != 0 {
		goto ai
	}
aj:
	gv = m.G1
	if gv == 0 {
		goto ak
	}
	cu = H
	cv = Z
	cw = aa
	cx = ab
	cy = ac
	cz = ad
	cA = ae
	cB = af
al:
	gw = m.G1
	if gw == 0 {
		goto am
	}
	a9 = cu
an:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(c == 10) != 0 {
		goto ao
	}
ap:
	gA = m.G1
	if gA == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 32
	cG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	cI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = cH
	ba = cO
	I = cI
	J = cJ
	K = cK
	w = cL
	x = cM
	t = cN
	goto m
a:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = p
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = o
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 32
	m.StepsLeft = b
	return 0
n:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	c = cV
	goto o
p:
	D = ba
	goto q
r:
	if D != 0 {
		H = d
		Z = D
		aa = I
		ab = J
		ac = K
		ad = w
		ae = x
		af = t
		goto b
	}
	if d&3 != 0 {
		H = d
		Z = D
		aa = I
		ab = J
		ac = K
		ad = w
		ae = x
		af = t
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if cY&31 != 12 {
		H = d
		Z = D
		aa = I
		ab = J
		ac = K
		ad = w
		ae = x
		af = t
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bc = bb & -2
	A = bc
	aE = bc
	B = bb
	goto s
t:
	L = aE
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = base.B2i32(L == 18010928)
	if L == 18010928 {
		bf = L
		N = bd
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aF != 0 {
		L = aF
		goto ar
	}
	aG = aF
	aH = bd
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, A, 18010928)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		g = d
		h = A
		i = aG
		j = B
		k = aH
		l = w
		n = x
		o = t
		p = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bg = d + 20
	if B&1 == 0 {
		goto as
	}
	O = bg
at:
	bh = base.B2i32(O == 0)
	if O == 0 {
		cu = bh
		cv = A
		cw = O
		cx = B
		cy = N
		cz = w
		cA = x
		cB = t
		goto al
	}
	aI = bh
	E = O
	goto A
as:
	c4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	O = c4
	goto at
B:
	F = 0
	c6 = m.G1
	if c6 == 2 {
		goto au
	}
	bi = F
	bj = F
	bk = F
	aJ = F
	ag = F
av:
	dg = m.G1
	if dg == 2 {
		goto aw
	}
	ah = F
ax:
	dn = m.G1
	if dn == 0 {
		goto ay
	}
	Q = bi
	ai = bj
	aj = bk
az:
	dr = m.G1
	if ai != 0 {
		goto aA
	}
	bm = 1
aB:
	if bm != 0 {
		goto aC
	}
	ak = Q
aD:
	dw = m.G1
	if dw == 0 {
		goto aE
	}
	al = ai
aF:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ah == 1) != 0 {
		goto aG
	}
	R = ak
aH:
	dA = m.G1
	if dA == 0 {
		goto aI
	}
	aL = al
	aM = ag
aJ:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(ah == 2) != 0 {
		goto aK
	}
	bs = aJ
aL:
	dE = m.G1
	if dE == 0 {
		goto aM
	}
aN:
	bt = R
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = 1
	dP = m.G1
	if dP == bv {
		g = aI
		h = A
		i = E
		j = B
		k = N
		l = w
		n = x
		o = t
		p = bv
		goto a
	}
	e = bu
	goto C
au:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	dc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(P)+8))
	de = *(*int32)(unsafe.Add(a, uint32(P)+12))
	df = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bi = db
	bj = dc
	bk = dd
	aJ = df
	ag = de
	goto av
c:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aQ
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aN
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aJ
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	bu = 0
	goto d
aw:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ah = dm
	goto ax
ay:
	do = m.G0
	bl = do - 16
	m.G0 = bl
	dp = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	dq = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	Q = dp
	ai = base.B2i32(dq == 0)
	aj = bl
	goto az
aA:
	bm = dr
	goto aB
aC:
	ds = m.G1
	bn = 0
	if base.B2i32(ds == bn)|base.B2i32(ah == bn) != 0 {
		goto aQ
	}
	aK = Q
aR:
	dv = m.G1
	if dv == 0 {
		bt = aK
		goto aO
	}
	ak = aK
	goto aD
aQ:
	m.StepsLeft = b - 1
	dt = Fn2815(m, Q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aN = Q
		aO = ai
		aP = ag
		aQ = 0
		goto c
	}
	aK = dt
	goto aR
aE:
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bo
	al = bo
	goto aF
aG:
	m.StepsLeft = b - 1
	dy = Fn2814(m, al, ak, 7, 24)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dz = m.G1
	if dz == bp {
		aN = ak
		aO = al
		aP = ag
		aQ = bp
		goto c
	}
	R = dy
	goto aH
aI:
	bq = R + 20
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = R + 12
	*(*int64)(unsafe.Add(a, uint32(br))) = 0
	aL = bq
	aM = br
	goto aJ
aK:
	m.StepsLeft = b - 1
	dC = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aN = R
		aO = aL
		aP = aM
		aQ = 2
		goto c
	}
	bs = dC
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = bs
	goto aN
aP:
	m.G0 = aj + 16
	bu = bt
	goto d
D:
	bw = E + 60
	dR = *(*int32)(unsafe.Add(a, uint32(bw)))
	am = base.B2i32(dR <= 0)
	q = bw
	goto E
F:
	if am != 0 {
		co = am
		cp = A
		cq = E
		cr = B
		cs = N
		ct = t
		goto ag
	}
	bx = 0
	by = bx
	bz = bx
	r = E + 48
	goto G
I:
	dU = *(*int32)(unsafe.Add(a, uint32(r)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+f)))
	bD = *(*int32)(unsafe.Add(a, uint32(dV)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	aR = bE
	T = bD
	C = dW
	goto J
K:
	if C != 0 {
		as = aR
		y = T
		goto P
	}
	dY = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = dY
	goto L
M:
	an = 0
	d0 = m.G1
	if d0 == 2 {
		goto aS
	}
	ap = U
	aS = an
	aT = an
	aU = an
aT:
	d9 = m.G1
	if d9 == 2 {
		goto aU
	}
	aV = an
aV:
	eg = m.G1
	if eg == 0 {
		goto aW
	}
	aq = ap
aX:
	ei = m.G1
	bF = 0
	if base.B2i32(ei == bF)|base.B2i32(aV == bF) != 0 {
		goto aY
	}
aZ:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
	V = aq
a1:
	el = m.G1
	if el == 0 {
		goto a2
	}
	aW = aS
	aX = aT
	aY = aU
a3:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aV == 1) != 0 {
		goto a4
	}
	bI = V
a5:
	es = m.G1
	if es == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eC = m.G1
	if eC == 1 {
		g = f
		h = U
		i = s
		j = T
		k = C
		l = e
		n = q
		o = r
		p = 2
		goto a
	}
	aZ = bO
	goto N
aS:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 16
	d4 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = d5
	aS = d8
	aT = d6
	aU = d7
	goto aT
f:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bN
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bK
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 16
	bO = 0
	goto e
aU:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	aV = ef
	goto aV
aW:
	if ap != 0 {
		V = ap
		goto a1
	}
	eh = *(*int32)(unsafe.Add(a, _consts[27]))
	aq = eh
	goto aX
aY:
	bG = 0
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16831967, bG)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		bJ = aq
		bK = aS
		bL = aT
		bM = aU
		bN = bG
		goto f
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	en = Fn8202(m, V)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, _consts[57]))
	aW = en
	aX = eo
	aY = em
	goto a3
a4:
	m.StepsLeft = b - 1
	eq = Fn5881(m, aY, V, aW, aX)
	a = m.M
	b = m.StepsLeft
	bH = 1
	er = m.G1
	if er == bH {
		bJ = V
		bK = aW
		bL = aX
		bM = aY
		bN = bH
		goto f
	}
	bI = eq
	goto a5
a6:
	bO = bI
	goto e
Q:
	m.StepsLeft = b - 1
	eF = Fn6723(m, as)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = f
		h = as
		i = s
		j = y
		k = C
		l = e
		n = q
		o = r
		p = 3
		goto a
	}
	at = eF
	goto R
S:
	bP = 0
	eI = m.G1
	if eI == 2 {
		goto a7
	}
	au = at
	bR = bP
a8:
	eP = m.G1
	if eP == 2 {
		goto a9
	}
	bS = bP
ba:
	eW = m.G1
	if eW == 0 {
		goto bb
	}
	W = bR
bc:
	eY = m.G1
	if eY == 0 {
		goto bd
	}
	a2 = au
be:
	e1 = m.G1
	bW = 0
	if base.B2i32(e1 == bW)|base.B2i32(bS == bW) != 0 {
		goto bf
	}
bg:
	e3 = m.G1
	if e3 == 0 {
		goto bh
	}
	a3 = a2
g:
	e4 = m.G1
	if e4 == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fe = m.G1
	if fe == 1 {
		g = f
		h = at
		i = s
		j = y
		k = C
		l = e
		n = q
		o = r
		p = 4
		goto a
	}
	G = bY
	goto T
a7:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eO = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	au = eN
	bR = eO
	goto a8
bj:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = a2
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = W
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 8
	bY = 0
	goto h
a9:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bS = eV
	goto ba
bb:
	eX = m.G0
	bT = eX - 16
	m.G0 = bT
	W = bT
	goto bc
bd:
	if au == 0 {
		goto bk
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(au+68)))
	a0 = eZ & 16777215
	bU = base.B2i32(255 < uint32(a0))
	if bU == 0 {
		goto bl
	}
	bV = bU
bm:
	*(*int32)(unsafe.Add(a, uint32(W))) = a0
	a2 = bV
	goto be
bk:
	a3 = 2
	goto g
bl:
	e0 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	a1 = Fn1438(m, e0, a0)
	a = m.M
	b = m.StepsLeft
	if a1 != 2 {
		a3 = a1
		goto g
	}
	bV = a1
	goto bm
bf:
	m.StepsLeft = b - 1
	Fn2365(m, 16792454, W)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bj
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.G0 = W + 16
	bY = a3
	goto h
U:
	fg = *(*int32)(unsafe.Add(a, uint32(y+4)))
	av = fg
	goto V
W:
	m.StepsLeft = b - 1
	fi = Fn6723(m, av)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		g = f
		h = av
		i = s
		j = y
		k = G
		l = e
		n = q
		o = r
		p = 5
		goto a
	}
	aw = fi
	goto X
Y:
	bZ = 0
	fl = m.G1
	if fl == 2 {
		goto bn
	}
	ax = aw
	b1 = bZ
bo:
	fs = m.G1
	if fs == 2 {
		goto bp
	}
	b2 = bZ
bq:
	fz = m.G1
	if fz == 0 {
		goto br
	}
	X = b1
bs:
	fB = m.G1
	if fB == 0 {
		goto bt
	}
	a6 = ax
bu:
	fE = m.G1
	b6 = 0
	if base.B2i32(fE == b6)|base.B2i32(b2 == b6) != 0 {
		goto bv
	}
bw:
	fG = m.G1
	if fG == 0 {
		goto bx
	}
	a7 = a6
i:
	fH = m.G1
	if fH == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fR = m.G1
	if fR == 1 {
		g = f
		h = aw
		i = s
		j = y
		k = G
		l = e
		n = q
		o = r
		p = 6
		goto a
	}
	ay = b8
	goto Z
bn:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(b0)))
	fr = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ax = fq
	b1 = fr
	goto bo
bz:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = a6
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = X
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 8
	b8 = 0
	goto j
bp:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	b2 = fy
	goto bq
br:
	fA = m.G0
	b3 = fA - 16
	m.G0 = b3
	X = b3
	goto bs
bt:
	if ax == 0 {
		goto bA
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ax+68)))
	a4 = fC & 16777215
	b4 = base.B2i32(255 < uint32(a4))
	if b4 == 0 {
		goto bB
	}
	b5 = b4
bC:
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	a6 = b5
	goto bu
bA:
	a7 = 2
	goto i
bB:
	fD = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	a5 = Fn1438(m, fD, a4)
	a = m.M
	b = m.StepsLeft
	if a5 != 2 {
		a7 = a5
		goto i
	}
	b5 = a5
	goto bC
bv:
	m.StepsLeft = b - 1
	Fn2365(m, 16792454, X)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bz
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.G0 = X + 16
	b8 = a7
	goto j
aa:
	b9 = 0
	fT = m.G1
	if fT == 2 {
		goto bD
	}
	az = ay
	cb = b9
bE:
	f0 = m.G1
	if f0 == 2 {
		goto bF
	}
	cc = b9
bG:
	f7 = m.G1
	if f7 == 0 {
		goto bH
	}
	aB = cb
bI:
	f9 = m.G1
	cd = 0
	if base.B2i32(f9 == cd)|base.B2i32(cc == cd) != 0 {
		goto bJ
	}
	ce = az
bK:
	gc = m.G1
	if gc == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gm = m.G1
	if gm == 1 {
		g = f
		h = ay
		i = s
		j = y
		k = G
		l = e
		n = q
		o = r
		p = 7
		goto a
	}
	ch = cg
	goto ab
bD:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 8
	fX = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ca)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	az = fY
	cb = fZ
	goto bE
bM:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = az
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = aB
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 8
	cg = 0
	goto k
bF:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cc = f6
	goto bG
bH:
	f8 = m.G0
	aA = f8 - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aA))) = G
	aB = aA
	goto bI
bJ:
	m.StepsLeft = b - 1
	ga = Fn1416(m, 2, aB)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		goto bM
	}
	ce = ga
	goto bK
bL:
	m.G0 = aB + 16
	cg = ce
	goto k
ac:
	m.StepsLeft = b - 1
	gp = Fn1428(m, e, Y)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		g = f
		h = a8
		i = s
		j = Y
		k = aC
		l = e
		n = q
		o = r
		p = 8
		goto a
	}
	goto ad
ae:
	ci = f + 24
	aD = s + 1
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	ck = base.B2i32(aD < cj)
	if aD < cj {
		f = ci
		bA = ck
		s = aD
		bB = Y
		bC = aC
		goto H
	}
	cl = ci
	cm = ck
	cn = aD
	goto af
ah:
	m.StepsLeft = b
	return e
ai:
	m.StepsLeft = b - 1
	Fn2372(m, H, 16783022)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		g = H
		h = Z
		i = aa
		j = ab
		k = ac
		l = ad
		n = ae
		o = af
		p = 9
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	gx = *(*int32)(unsafe.Add(a, _consts[23]))
	a9 = gx
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, a9, 16816364, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		g = a9
		h = cv
		i = cw
		j = cx
		k = cy
		l = cz
		n = cA
		o = cB
		p = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, a2, a3, a4, a5, a6, v, a7, a8, a9, ba, bb, c, S, am, an int32
	var w, bc, bd, be, bf, bg, bh, bi, d, bj, ao, T, G, x, n, bk int32
	var ap, aq, bl, ar, as, U, y, p, bm, H, V, W, bn, at, bo, bp int32
	var au, bq, av, br, I, f, J, bs, X, bt, bu, bv, bw, bx, aw, by int32
	var bz, K, ax, bA, bB, bC, bD, bE, bF, bG, ay, bH, az, q, aA, bI int32
	var bJ, bK, aB, bL, bM, Y, bN, aC, bO, bP, bQ, bR, bS, bT, bU, aD int32
	var bV, bW, bX, aE, aF, bY, Z, bZ, L, b0, b1, b2, b3, b4, aa, b5 int32
	var b6, b7, N, ab, aG, b8, b9, ca, cb, cc, cd, ce, aH, cf, cg, ac int32
	var ch, aI, aJ, ci, cj, aK, ck, cl, cm, cn, co, cp, cq, ad, cr, cs int32
	var ct, aL, cu, g, cv, cw, O, cx, aM, cy, cz, cA, cB, cC, aN, cD int32
	var cE, z, aO, cF, cG, cH, cI, cJ, cK, cL, aP, cM, cN, ae, cO, aQ int32
	var cP, cQ, aR, cR, cS, cT, cU, cV, cW, cX, aS, cY, cZ, c0, aT, c1 int32
	var o, c2, c3, c4, c5, e, c6, c7, c8, c9, da, db, s, A, B, C int32
	var dc, dd, de, aU, af, ag, ah, df, dg, P, dh, di, dj, D, r, t int32
	var u, dk, dl, dm, Q, dn, do, dp, dq, dr, ds, dt, du, ai, dv, dw int32
	var dx, dy, dz, dA, dB, dC, aV, dD, dE, dF, dG, dH, dI, dJ, aW, dK int32
	var dL, dM, dN, dO, dP, dQ, aX, aj, ak, al, dR, dS, R, dT, dU, dV int32
	var aY, aZ, a0, a1, dW, dX, dY, h, i, j, k, l, dZ, d0, d1, d2 int32
	var d3, d4, E, d5, d6, d7 int32
	F = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	S = l1
	am = F
	an = F
	w = F
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	d = F
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	G = S
	x = am
	n = an
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	U = G
	y = x
	p = w
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	W = U
q:
	bn = m.G1
	at = 0
	if base.B2i32(bn == at)|base.B2i32(d == at) != 0 {
		goto r
	}
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	au = W
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	f = au
	J = y
w:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	Z = J
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	g = p
A:
	cv = m.G1
	if cv == 0 {
		goto B
	}
	O = Z
C:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	o = O
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	e = c
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	s = e
	A = f
	B = o
	C = g
b:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
L:
	de = m.G1
	if de == 0 {
		goto M
	}
	aU = s
	af = A
	ag = B
	ah = C
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	P = aU
P:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
R:
	dj = m.G1
	if dj == 0 {
		goto S
	}
	D = P
	r = af
	t = ag
	u = ah
c:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 7) != 0 {
		goto T
	}
	Q = D
U:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 8) != 0 {
		goto V
	}
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
	aX = Q
	aj = r
	ak = t
	al = u
Y:
	dR = m.G1
	if dR == 0 {
		goto Z
	}
	R = aX
aa:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 9) != 0 {
		goto ab
	}
ac:
	dV = m.G1
	if dV == 0 {
		goto ad
	}
	aY = R
	aZ = aj
	a0 = ak
	a1 = al
ae:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 10) != 0 {
		goto af
	}
ag:
	dY = m.G1
	if dY == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = a7
	S = bb
	am = a8
	an = a9
	w = ba
	goto i
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = l
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	m.StepsLeft = b
	return 0
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	d = bi
	goto k
l:
	ao = m.G0
	T = ao - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = S
	G = base.B2i32(c == 0)
	x = ao
	n = T
	goto m
n:
	if G != 0 {
		s = c
		A = G
		B = x
		C = w
		goto b
	}
	ap = c & 3
	if ap != 0 {
		s = c
		A = ap
		B = x
		C = w
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = base.B2i32(aq&31 != 12)
	if aq&31 != 12 {
		s = c
		A = bl
		B = x
		C = w
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	U = as
	y = as
	p = ar
	goto o
p:
	H = U
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18010928 {
		au = H
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if V != 0 {
		H = V
		goto ai
	}
	W = V
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, y, 18010928)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		h = c
		i = W
		j = y
		k = p
		l = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	av = c + 20
	if p&1 == 0 {
		goto aj
	}
	I = av
ak:
	if I == 0 {
		aU = c
		af = I
		ag = y
		ah = p
		goto N
	}
	f = I
	J = n + 28
	goto w
aj:
	br = *(*int32)(unsafe.Add(a, uint32(av)))
	I = br
	goto ak
x:
	X = 0
	bt = m.G1
	if bt == 2 {
		goto al
	}
	K = J
	ax = X
am:
	bA = m.G1
	if bA == 2 {
		goto an
	}
	ay = X
ao:
	bH = m.G1
	if bH == 0 {
		goto ap
	}
	q = ax
	aA = X
aq:
	bI = m.G1
	if bI == 0 {
		goto ar
	}
as:
	bK = m.G1
	aB = 0
	if base.B2i32(bK == aB)|base.B2i32(ay == aB) != 0 {
		goto at
	}
	Y = q
au:
	bN = m.G1
	if bN == 0 {
		goto av
	}
aw:
	aC = Y
ax:
	bO = m.G1
	if bO == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	bY = m.G1
	if bY == aF {
		h = c
		i = f
		j = J
		k = p
		l = aF
		goto a
	}
	Z = aE
	goto y
al:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(aw)))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	K = by
	ax = bz
	goto am
az:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = q
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	aE = 0
	goto d
an:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ay = bG
	goto ao
ap:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	q = az
	aA = base.B2i32(az == 0)
	goto aq
ar:
	if aA != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if bJ&31 == 5 {
		aC = q
		goto ax
	}
e:
	goto as
at:
	m.StepsLeft = b - 1
	bL = Fn4447(m, q, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto az
	}
	Y = bL
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(K))) = Y
	goto aw
ay:
	aE = aC
	goto d
z:
	L = 0
	b0 = m.G1
	if b0 == 2 {
		goto aA
	}
	N = L
	ab = L
	aG = L
aB:
	b8 = m.G1
	if b8 == 2 {
		goto aC
	}
	aH = L
aD:
	cf = m.G1
	if cf == 0 {
		goto aE
	}
	ac = aG
aF:
	ch = m.G1
	aI = 0
	if base.B2i32(ch == aI)|base.B2i32(aH == aI) != 0 {
		goto aG
	}
	aK = N
aH:
	ck = m.G1
	if ck == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cu = m.G1
	if cu == 1 {
		h = c
		i = f
		j = Z
		k = p
		l = 2
		goto a
	}
	g = aL
	goto A
aA:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	N = b5
	ab = b6
	aG = b7
	goto aB
aJ:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aJ
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = N
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	aL = 0
	goto f
aC:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aH = ce
	goto aD
aE:
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = cg
	goto aF
aG:
	aJ = 0
	m.StepsLeft = b - 1
	ci = Fn5906(m, ac, N, ab, aJ)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aJ
	}
	aK = ci
	goto aH
aI:
	aL = aK
	goto f
B:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+28))
	O = cw
	goto C
D:
	aM = 0
	cy = m.G1
	if cy == 2 {
		goto aK
	}
	z = O
	aO = aM
aL:
	cF = m.G1
	if cF == 2 {
		goto aM
	}
	aP = aM
aN:
	cM = m.G1
	if cM == 0 {
		goto aO
	}
	ae = aO
aP:
	cO = m.G1
	aQ = 0
	if base.B2i32(cO == aQ)|base.B2i32(aP == aQ) != 0 {
		goto aQ
	}
	aR = z
aR:
	cR = m.G1
	if cR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c1 = m.G1
	if c1 == 1 {
		h = c
		i = f
		j = O
		k = g
		l = 3
		goto a
	}
	o = aT
	goto E
aK:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aN)))
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	z = cD
	aO = cE
	goto aL
aT:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = z
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ae
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	aT = 0
	goto g
aM:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aP = cL
	goto aN
aO:
	m.StepsLeft = b - 1
	cN = Fn4410(m, z)
	a = m.M
	b = m.StepsLeft
	ae = cN
	goto aP
aQ:
	m.StepsLeft = b - 1
	cP = Fn5911(m, ae, z)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aT
	}
	aR = cP
	goto aR
aS:
	aT = aR
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 262145
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	goto G
H:
	m.StepsLeft = b - 1
	c4 = Fn6735(m, 5, n, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		h = c
		i = f
		j = o
		k = g
		l = 4
		goto a
	}
	e = c4
	goto I
J:
	c7 = *(*int32)(unsafe.Add(a, _consts[80]))
	if c7 == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[81]))
	if c8 == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[82]))
	if c9 == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	da = *(*int32)(unsafe.Add(a, _consts[83]))
	if da == e {
		aX = e
		aj = f
		ak = o
		al = g
		goto Y
	}
	db = *(*int32)(unsafe.Add(a, _consts[84]))
	if db != e {
		aY = e
		aZ = f
		a0 = o
		a1 = g
		goto ae
	}
	m.G0 = n + 32
	m.StepsLeft = b
	return g
K:
	m.StepsLeft = b - 1
	Fn2372(m, s, 16783022)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		h = s
		i = A
		j = B
		k = C
		l = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dg = *(*int32)(unsafe.Add(a, _consts[23]))
	P = dg
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, P, 16816364, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		h = P
		i = af
		j = ag
		k = ah
		l = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	dl = Fn6704(m, r)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		h = D
		i = r
		j = t
		k = u
		l = 7
		goto a
	}
	Q = dl
	goto U
V:
	do = m.G1
	if do == 2 {
		goto aU
	}
	ai = Q
aV:
	dv = m.G1
	dw = m.G1
	if dw == 2 {
		goto aW
	}
	aV = 0
aX:
	if base.B2i32(dv == 0)|base.B2i32(aV == 0) != 0 {
		goto aY
	}
aZ:
	dE = m.G1
	if dE == 0 {
		goto a0
	}
a1:
	dP = m.G1
	if dP == 1 {
		h = Q
		i = r
		j = t
		k = u
		l = 8
		goto a
	}
	goto W
aU:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ai = du
	goto aV
a2:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + aW
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = ai
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + aW
	goto a1
aW:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aV = dC
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn2486(m, ai, 6, 10)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto a2
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dS = *(*int32)(unsafe.Add(a, _consts[27]))
	R = dS
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16881291, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		h = R
		i = aj
		j = ak
		k = al
		l = 9
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn2365(m, 16786191, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		h = aY
		i = aZ
		j = a0
		k = a1
		l = 10
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6786(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bt, bu, bv, bw, bx, s, by, bz, bA, bB, bC, bD, bE, bF, f int32
	var D, g, ay, az, ab, d, c, bG, bH, bI, bJ, bK, bL, bM, e, bN int32
	var bO, aA, bP, E, v, bQ, K, bR, aB, aC, bS, bT, bU, bV, bW, aD int32
	var bX, bY, w, aE, bZ, b0, b1, b2, b3, b4, b5, aF, b6, b7, ac, b8 int32
	var b9, ad, ca, aG, aH, cb, cc, aI, aJ, cd, ce, cf, cg, ch, ci, cj int32
	var aK, ck, cl, cm, aL, cn, ae, co, L, x, cp, z, cq, cr, aM, cs int32
	var N, ct, aN, cu, cv, cw, cx, cy, aO, cz, cA, F, aP, cB, cC, cD int32
	var cE, cF, cG, cH, aQ, cI, cJ, af, cK, aR, cL, cM, aS, cN, cO, cP int32
	var cQ, cR, cS, cT, aT, cU, cV, cW, aU, cX, t, cY, cZ, c0, O, c1 int32
	var ag, c2, c3, c4, c5, c6, ah, c7, c8, c9, ai, q, aV, da, db, dc int32
	var dd, de, df, dg, aj, dh, di, ak, aW, P, dj, dk, dl, aX, dm, dn int32
	var al, do, Q, dp, dq, aY, dr, aZ, ds, a0, a1, dt, du, dv, dw, dx int32
	var dy, am, dz, dA, dB, a2, dC, an, dD, dE, dF, a3, dG, dH, a4, h int32
	var ao, G, A, dI, dJ, dK, dL, dM, dN, dO, dP, R, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, a5, dY, dZ, d0, d1, d2, d3, d4, a6, d5, d6, d7 int32
	var d8, d9, a7, ea, a8, eb, ec, ap, ed, a9, aq, ee, ar, ef, eg, eh int32
	var ei, ej, ba, ek, el, bb, bc, em, en, eo, ep, eq, er, es, bd, et int32
	var eu, be, ev, S, T, ew, ex, bf, U, ey, bg, ez, eA, bh, as, eB int32
	var eC, eD, eE, eF, eG, eH, bi, eI, eJ, eK, bj, eL, r, eM, eN, eO int32
	var eP, bk, B, V, eQ, at, eR, W, H, I, eS, eT, eU, X, eV, bl int32
	var eW, bm, bn, C, Y, Z, aa, eX, bo, bp, bq, br, au, av, aw, J int32
	var eY, ax, eZ, e0, e1, e2, bs, e3, e4, i, j, k, l, n, o, p int32
	var e5, e6, e7, e8, e9, fa, u, fb, fc, fd int32
	y = 0
	bt = m.G1
	if bt == 2 {
		goto n
	}
	f = l0
	D = l1
	g = l2
	ay = y
	az = y
	ab = y
	d = y
	c = y
o:
	bG = m.G1
	if bG == 2 {
		goto p
	}
	e = y
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	E = ay
	v = az
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	K = ab
u:
	bR = m.G1
	aB = 0
	if base.B2i32(bR == aB)|base.B2i32(e == aB) != 0 {
		goto v
	}
	ae = D
w:
	co = m.G1
	if co == 0 {
		h = ae
		ao = g
		G = E
		A = K
		goto x
	}
	L = ae
	x = K
y:
	cp = m.G1
	if cp != 0 {
		goto z
	}
	z = v + 11
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	N = L
C:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	t = N
E:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	O = z
G:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	an = g
I:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	a3 = t
K:
	dG = m.G1
	if dG == 0 {
		goto L
	}
	a4 = x
M:
	h = a3
	ao = an
	G = O
	A = a4
x:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	a8 = ao
O:
	eb = m.G1
	if eb == 0 {
		goto P
	}
	ap = a8
Q:
	ed = m.G1
	if ed == 0 {
		goto R
	}
	aq = ap
S:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	r = G
U:
	eM = m.G1
	if eM == 0 {
		goto V
	}
	B = aq
	V = d
W:
	eQ = m.G1
	if eQ == 0 {
		goto X
	}
	W = r
	H = V
	I = c
Y:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 8) != 0 {
		goto Z
	}
	X = W
aa:
	eV = m.G1
	if eV == 0 {
		goto ab
	}
	bm = B
	bn = X
ac:
	C = bm
	Y = bn
	Z = H
	aa = I
b:
	eX = m.G1
	if eX != 0 {
		goto ad
	}
	bo = f + 16
	if C != 0 {
		goto ae
	}
	bp = bo
af:
	bq = bo
	br = bp
ag:
	au = bq
	av = Z
	aw = aa
	J = br
d:
	eY = m.G1
	if eY == 0 {
		goto ah
	}
	ax = au
ai:
	eZ = m.G1
	if eZ == 0 {
		goto aj
	}
ak:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
c:
	e2 = m.G1
	if e2 == 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = by
	D = bF
	g = bz
	ay = bA
	az = bB
	ab = bC
	d = bD
	c = bE
	goto o
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = p
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = o
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 32
	m.StepsLeft = b
	return
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	e = bM
	goto q
r:
	bO = m.G0
	aA = bO - 16
	m.G0 = aA
	bP = *(*int32)(unsafe.Add(a, _consts[85]))
	E = base.B2i32(bP != D)
	v = aA
	goto s
t:
	if E != 0 {
		L = D
		x = ab
		goto y
	}
	K = 1
	goto u
v:
	aC = 0
	bS = m.G1
	if bS == 2 {
		goto ao
	}
	w = g
	aE = aC
ap:
	bZ = m.G1
	if bZ == 2 {
		goto aq
	}
	aF = aC
ar:
	b6 = m.G1
	if b6 == 0 {
		goto as
	}
	ac = aE
at:
	b8 = m.G1
	if b8 == 0 {
		goto au
	}
	ad = ac
av:
	ca = m.G1
	aG = 0
	if base.B2i32(ca == aG)|base.B2i32(aF == aG) != 0 {
		goto aw
	}
	aI = w
ax:
	aJ = aI
ay:
	cd = m.G1
	if cd == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		i = D
		j = g
		k = E
		l = K
		n = d
		o = c
		p = 0
		goto a
	}
	ae = aL
	goto w
ao:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	bY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	w = bX
	aE = bY
	goto ap
aA:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = w
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ad
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aL = 0
	goto e
aq:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aF = b5
	goto ar
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = base.B2i32(b7&18432 == 2048)
	goto at
au:
	if ac != 0 {
		aJ = w
		goto ay
	}
	m.StepsLeft = b - 1
	b9 = Fn4410(m, w)
	a = m.M
	b = m.StepsLeft
	ad = b9
	goto av
aw:
	aH = 1
	m.StepsLeft = b - 1
	cb = Fn5886(m, ad, w, aH)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aH {
		goto aA
	}
	aI = cb
	goto ax
az:
	aL = aJ
	goto e
z:
	z = E
	goto A
B:
	m.StepsLeft = b - 1
	cr = Fn6783(m, L, z, 3956)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cs = m.G1
	if cs == aM {
		i = L
		j = g
		k = z
		l = x
		n = d
		o = c
		p = aM
		goto a
	}
	N = cr
	goto C
D:
	aN = 0
	cu = m.G1
	if cu == 2 {
		goto aB
	}
	F = N
	aP = aN
aC:
	cB = m.G1
	if cB == 2 {
		goto aD
	}
	aQ = aN
aE:
	cI = m.G1
	if cI == 0 {
		goto aF
	}
	af = aP
aG:
	cK = m.G1
	aR = 0
	if base.B2i32(cK == aR)|base.B2i32(aQ == aR) != 0 {
		goto aH
	}
	aS = F
aI:
	cN = m.G1
	if cN == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cX = m.G1
	if cX == 1 {
		i = N
		j = g
		k = z
		l = x
		n = d
		o = c
		p = 2
		goto a
	}
	t = aU
	goto E
aB:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	cA = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	F = cz
	aP = cA
	goto aC
aK:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = F
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = af
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	aU = 0
	goto f
aD:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aQ = cH
	goto aE
aF:
	m.StepsLeft = b - 1
	cJ = Fn4410(m, F)
	a = m.M
	b = m.StepsLeft
	af = cJ
	goto aG
aH:
	m.StepsLeft = b - 1
	cL = Fn5911(m, af, F)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aK
	}
	aS = cL
	goto aI
aJ:
	aU = aS
	goto f
F:
	m.StepsLeft = b - 1
	cZ = Fn5919(m, t, 16917665, 2)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = t
		j = g
		k = z
		l = x
		n = d
		o = c
		p = 3
		goto a
	}
	O = cZ
	goto G
H:
	ag = 0
	c2 = m.G1
	if c2 == 2 {
		goto aL
	}
	ai = t
	q = g
	aV = ag
aM:
	da = m.G1
	if da == 2 {
		goto aN
	}
	aj = ag
aO:
	dh = m.G1
	if dh == 0 {
		goto aP
	}
	aW = ag
	P = aV
aQ:
	dj = m.G1
	if dj == 0 {
		goto aR
	}
aS:
	dl = m.G1
	aX = 0
	if base.B2i32(dl == aX)|base.B2i32(aj == aX) != 0 {
		goto aT
	}
	al = q
aU:
	do = m.G1
	if do == 0 {
		goto aV
	}
aW:
	Q = al
aX:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aj == 1) != 0 {
		goto aY
	}
	aZ = Q
aZ:
	ds = m.G1
	if ds == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dC = m.G1
	if dC == 1 {
		i = t
		j = g
		k = O
		l = x
		n = d
		o = c
		p = 4
		goto a
	}
	an = a2
	goto I
aL:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = c7
	q = c8
	aV = c9
	goto aM
h:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = a1
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = P
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	a2 = 0
	goto g
aN:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aj = dg
	goto aO
aP:
	di = m.G0
	ak = di - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = q
	aW = base.B2i32(q == 0)
	P = ak
	goto aQ
aR:
	if aW != 0 {
		goto i
	}
	if q&3 != 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	if dk&31 == 5 {
		Q = q
		goto aX
	}
i:
	goto aS
aT:
	m.StepsLeft = b - 1
	dm = Fn4447(m, q, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		a0 = q
		a1 = 0
		goto h
	}
	al = dm
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = al
	goto aW
aY:
	m.StepsLeft = b - 1
	dq = Fn5987(m, ai, Q)
	a = m.M
	b = m.StepsLeft
	aY = 1
	dr = m.G1
	if dr == aY {
		a0 = Q
		a1 = aY
		goto h
	}
	aZ = dq
	goto aZ
a0:
	m.G0 = P + 16
	a2 = aZ
	goto g
J:
	m.StepsLeft = b - 1
	dE = Fn5880(m, t)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		i = t
		j = an
		k = O
		l = x
		n = d
		o = c
		p = 5
		goto a
	}
	a3 = dE
	goto K
L:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+11)))
	a4 = dH
	goto M
N:
	dJ = m.G1
	if dJ == 2 {
		goto a1
	}
	R = h
a2:
	dQ = m.G1
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	a5 = 0
a4:
	if base.B2i32(dQ == 0)|base.B2i32(a5 == 0) != 0 {
		goto a5
	}
a6:
	dZ = m.G1
	if dZ == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		i = h
		j = ao
		k = G
		l = A
		n = d
		o = c
		p = 6
		goto a
	}
	a8 = a7
	goto O
a1:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	R = dP
	goto a2
a8:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + a6
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = R
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + a6
	a7 = 0
	goto j
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	a5 = dX
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4984(m, R)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto a8
	}
	goto a6
a7:
	a7 = R
	goto j
P:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ap = base.B2i32(ec&1 == 0)
	goto Q
R:
	if ap == 0 {
		goto a9
	}
ba:
	au = G
	av = d
	aw = c
	J = f + 16
	goto d
bb:
	aq = a9
	goto S
a9:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if a9 != 0 {
		goto bb
	}
	goto ba
T:
	ar = 0
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	bb = ar
	bc = ar
bd:
	em = m.G1
	if em == 2 {
		goto be
	}
	bd = ar
bf:
	et = m.G1
	if et == 0 {
		goto bg
	}
	S = bb
	T = bc
bh:
	ew = m.G1
	if ew == 0 {
		goto bi
	}
	U = S
bj:
	ey = m.G1
	bg = 0
	if base.B2i32(ey == bg)|base.B2i32(bd == bg) != 0 {
		goto bk
	}
	bh = U
bl:
	as = bh
k:
	eB = m.G1
	if eB == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eL = m.G1
	if eL == 1 {
		i = h
		j = aq
		k = G
		l = A
		n = d
		o = c
		p = 7
		goto a
	}
	r = bj
	goto U
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(ba)))
	el = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = ek
	bc = el
	goto bd
bn:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = U
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = T
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 8
	bj = 0
	goto l
be:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bd = es
	goto bf
bg:
	eu = m.G0
	be = eu - 16
	m.G0 = be
	ev = *(*int32)(unsafe.Add(a, _consts[13]))
	S = ev
	T = be
	goto bh
bi:
	if S == 0 {
		goto bo
	}
	ex = *(*int32)(unsafe.Add(a, _consts[14]))
	if ex == 0 {
		as = S
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bf
	U = bf
	goto bj
bo:
	as = 18637072
	goto k
bk:
	m.StepsLeft = b - 1
	ez = Fn7216(m, U)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bn
	}
	bh = ez
	goto bl
bm:
	m.G0 = T + 16
	bj = as
	goto l
V:
	if r == 0 {
		goto m
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(r+72))))
	if eN != 0 {
		goto m
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(r+73))))
	if eO == 0 {
		au = r
		av = d
		aw = c
		J = f + 16
		goto d
	}
m:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bk = 0
	B = bk
	V = base.B2i32(eP&1 == bk)
	goto W
X:
	if V != 0 {
		C = B
		Y = r
		Z = V
		aa = c
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if at == 0 {
		C = B
		Y = r
		Z = at
		aa = c
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	W = eR
	H = at
	I = v + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	eT = Fn5818(m, H, W, I)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = h
		j = B
		k = W
		l = A
		n = H
		o = I
		p = 8
		goto a
	}
	X = eT
	goto aa
ab:
	bl = base.B2i32(X == 0)
	if X == 0 {
		C = B
		Y = bl
		Z = H
		aa = I
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bm = eW
	bn = bl
	goto ac
ad:
	bq = Y
	br = C
	goto ag
ae:
	bp = C
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(J+56))) = h
	ax = base.B2i32(h == 0)
	goto ai
aj:
	if ax != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2819(m, f, h)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		i = h
		j = J
		k = ax
		l = A
		n = av
		o = aw
		p = 9
		goto a
	}
	goto c
am:
	bs = J + 78
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	e4 = A | e3&254
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(e4)
	m.G0 = v + 16
	goto an
}
func Fn6879(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, by, bz, bA, bB, bC, s, bD, bE, bF, bG, bH, bI, bJ, c, d int32
	var ax, G, A, ay, t, bK, bL, bM, bN, bO, bP, bQ, e, bR, bS, ag int32
	var bT, ah, h, bU, az, ai, bV, aA, aj, bW, bX, bY, bZ, b0, aB, b1 int32
	var b2, aC, aD, b3, b4, b5, b6, b7, b8, b9, aE, ca, cb, aF, cc, H int32
	var I, cd, ce, aG, J, cf, aH, cg, ch, aI, ak, ci, cj, ck, cl, cm int32
	var cn, co, aJ, cp, cq, cr, aK, cs, f, ct, cu, cv, cw, aL, w, K int32
	var cx, al, cy, L, B, C, cz, cA, aM, cB, N, cC, aN, cD, aO, aP int32
	var x, O, P, Q, cE, aQ, aR, aS, aT, am, D, i, R, cF, aU, cG int32
	var an, g, cH, cI, cJ, cK, cL, cM, cN, cO, S, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, aV, cX, cY, cZ, c0, c1, c2, c3, aW, c4, c5, c6, c7 int32
	var c8, aX, c9, aY, da, db, T, dc, U, dd, E, de, df, dg, dh, di int32
	var V, dj, dk, dl, dm, W, aZ, a0, a1, dn, do, dp, dq, dr, ds, dt int32
	var a2, du, dv, ao, a3, a4, a5, a6, a7, dw, X, dx, a8, Y, a9, Z int32
	var dy, ba, dz, bb, bc, bd, be, bf, dA, ap, aq, dB, bg, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, aa, dK, dL, dM, dN, bh, dO, dP, y, F, dQ int32
	var bi, dR, ar, dS, dT, dU, dV, dW, bj, dX, dY, bk, bl, dZ, d0, d1 int32
	var d2, d3, d4, d5, bm, d6, d7, bn, d8, ab, ac, d9, ea, bo, ad, eb int32
	var bp, ec, ed, bq, as, ee, ef, eg, eh, ei, ej, ek, br, el, em, en int32
	var bs, eo, j, ep, eq, er, es, et, eu, bt, z, at, ev, ae, ew, ex int32
	var ey, ez, bu, eA, bv, au, bw, eB, av, eC, eD, eE, eF, af, eG, eH int32
	var aw, eI, bx, eJ, k, l, n, o, p, q, r, eK, eL, eM, eN, eO int32
	var eP, u, eQ, eR, eS int32
	v = 0
	by = m.G1
	if by == 2 {
		goto r
	}
	c = l0
	d = l1
	ax = v
	G = v
	A = v
	ay = v
	t = v
s:
	bK = m.G1
	if bK == 2 {
		goto t
	}
	e = v
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	ah = ax
	h = ay
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	ai = ah
y:
	bV = m.G1
	aA = 0
	if base.B2i32(bV == aA)|base.B2i32(e == aA) != 0 {
		goto z
	}
	f = G
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	w = ai
	K = A
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	L = f
	B = K
	C = t
E:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	N = L
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
	aO = w
	aP = N
I:
	x = aO
	O = aP
	P = B
	Q = C
b:
	cE = m.G1
	if cE != 0 {
		goto J
	}
	aQ = c + 16
	if x != 0 {
		goto K
	}
	aR = aQ
L:
	aS = aQ
	aT = aR
M:
	am = aS
	D = P
	i = Q
	R = aT
d:
	cF = m.G1
	if cF == 0 {
		goto N
	}
	an = R
	g = am
O:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	aY = an
Q:
	da = m.G1
	if da == 0 {
		goto R
	}
	T = aY
S:
	dc = m.G1
	if dc == 0 {
		goto T
	}
	U = T
U:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
W:
	bh = U
X:
	dO = m.G1
	if dO == 0 {
		goto Y
	}
	y = bh
	F = D
Z:
	dQ = m.G1
	if F != 0 {
		goto aa
	}
	bi = 1
ab:
	if bi == 0 {
		z = y
		at = F
		goto e
	}
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 4) != 0 {
		goto ac
	}
	j = F
ad:
	ep = m.G1
	if ep == 0 {
		goto ae
	}
af:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
	bt = y
ah:
	z = bt
	at = j
e:
	ev = m.G1
	if ev == 0 {
		goto ai
	}
	ae = at
aj:
	ew = m.G1
	if ew == 0 {
		goto ak
	}
al:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
c:
	ez = m.G1
	if ez == 0 {
		goto an
	}
	au = c
	bw = d
ao:
	eB = m.G1
	if eB == 0 {
		goto ap
	}
	av = au
aq:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto ar
	}
f:
	eE = m.G1
	if eE == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
r:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 28
	bC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bD
	d = bJ
	ax = bE
	G = bF
	A = bG
	ay = bH
	t = bI
	goto s
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = r
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 28
	m.StepsLeft = b
	return
t:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	e = bQ
	goto u
v:
	bS = m.G0
	ag = bS - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ah = base.B2i32(bT&1 == 0)
	h = ag
	goto w
x:
	if ah == 0 {
		goto au
	}
av:
	am = G
	D = A
	i = t
	R = c + 16
	goto d
aw:
	ai = az
	goto y
au:
	az = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if az != 0 {
		goto aw
	}
	goto av
z:
	aj = 0
	bW = m.G1
	if bW == 2 {
		goto ax
	}
	aC = aj
	aD = aj
ay:
	b3 = m.G1
	if b3 == 2 {
		goto az
	}
	aE = aj
aA:
	ca = m.G1
	if ca == 0 {
		goto aB
	}
	H = aC
	I = aD
aC:
	cd = m.G1
	if cd == 0 {
		goto aD
	}
	J = H
aE:
	cf = m.G1
	aH = 0
	if base.B2i32(cf == aH)|base.B2i32(aE == aH) != 0 {
		goto aF
	}
	aI = J
aG:
	ak = aI
g:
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
		k = c
		l = d
		n = ai
		o = G
		p = A
		q = t
		r = 0
		goto a
	}
	f = aK
	goto A
ax:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = b1
	aD = b2
	goto ay
aI:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = J
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = I
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	aK = 0
	goto h
az:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aE = b9
	goto aA
aB:
	cb = m.G0
	aF = cb - 16
	m.G0 = aF
	cc = *(*int32)(unsafe.Add(a, _consts[13]))
	H = cc
	I = aF
	goto aC
aD:
	if H == 0 {
		goto aJ
	}
	ce = *(*int32)(unsafe.Add(a, _consts[14]))
	if ce == 0 {
		ak = H
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aG
	J = aG
	goto aE
aJ:
	ak = 18637072
	goto g
aF:
	m.StepsLeft = b - 1
	cg = Fn7216(m, J)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aI
	}
	aI = cg
	goto aG
aH:
	m.G0 = I + 16
	aK = ak
	goto h
B:
	if f == 0 {
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if cu != 0 {
		goto i
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if cv == 0 {
		am = f
		D = A
		i = t
		R = c + 16
		goto d
	}
i:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aL = 0
	w = aL
	K = base.B2i32(cw&1 == aL)
	goto C
D:
	if K != 0 {
		x = w
		O = f
		P = K
		Q = t
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if al == 0 {
		x = w
		O = f
		P = al
		Q = t
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	L = cy
	B = al
	C = h + 12
	goto E
F:
	m.StepsLeft = b - 1
	cA = Fn5818(m, B, L, C)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cB = m.G1
	if cB == aM {
		k = c
		l = d
		n = w
		o = L
		p = B
		q = C
		r = aM
		goto a
	}
	N = cA
	goto G
H:
	aN = base.B2i32(N == 0)
	if N == 0 {
		x = w
		O = aN
		P = B
		Q = C
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = cD
	aP = aN
	goto I
J:
	aS = O
	aT = x
	goto M
K:
	aR = x
	goto L
N:
	aU = R + 20
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	an = aU
	g = cG
	goto O
P:
	cI = m.G1
	if cI == 2 {
		goto aK
	}
	S = d
aL:
	cP = m.G1
	cQ = m.G1
	if cQ == 2 {
		goto aM
	}
	aV = 0
aN:
	if base.B2i32(cP == 0)|base.B2i32(aV == 0) != 0 {
		goto aO
	}
aP:
	cY = m.G1
	if cY == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c9 = m.G1
	if c9 == 1 {
		k = c
		l = d
		n = an
		o = g
		p = D
		q = i
		r = 2
		goto a
	}
	aY = aX
	goto Q
aK:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	S = cO
	goto aL
aR:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + aW
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = S
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + aW
	aX = 0
	goto j
aM:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aV = cW
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4984(m, S)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aR
	}
	goto aP
aQ:
	aX = S
	goto j
R:
	db = *(*int32)(unsafe.Add(a, _consts[16]))
	T = db
	goto S
T:
	if T != 0 {
		bh = T
		goto X
	}
	U = h + 4
	goto U
V:
	E = 0
	de = m.G1
	if de == 2 {
		goto aS
	}
	W = U
	aZ = E
	a0 = E
	a1 = E
aT:
	dn = m.G1
	if dn == 2 {
		goto aU
	}
	a2 = E
aV:
	du = m.G1
	if du == 0 {
		goto aW
	}
	a8 = E
	Y = aZ
	a9 = a0
	Z = a1
aX:
	dy = m.G1
	if dy == 0 {
		goto aY
	}
	aq = a9
aZ:
	dB = m.G1
	bg = 0
	if base.B2i32(dB == bg)|base.B2i32(a2 == bg) != 0 {
		goto a0
	}
k:
	dD = m.G1
	if dD == 0 {
		goto a1
	}
l:
	dN = m.G1
	if dN == 1 {
		k = c
		l = d
		n = U
		o = g
		p = D
		q = i
		r = 3
		goto a
	}
	goto W
aS:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(V)))
	dk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = dj
	aZ = dm
	a0 = dk
	a1 = dl
	goto aT
a2:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto l
aU:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a2 = dt
	goto aV
aW:
	dv = m.G0
	ao = dv - 16
	m.G0 = ao
	a3 = *(*int32)(unsafe.Add(a, _consts[34]))
	a4 = *(*int32)(unsafe.Add(a, _consts[16]))
	if a4 != 0 {
		X = a4
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a5
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	if a7 == a6 {
		X = a6
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	X = dw
m:
	dx = *(*int32)(unsafe.Add(a, uint32(a3+44)))
	a8 = base.B2i32(X != dx)
	Y = ao
	a9 = X
	Z = a3
	goto aX
aY:
	if a8 == 0 {
		goto a3
	}
	bc = *(*int32)(unsafe.Add(a, _consts[16]))
	if bc != 0 {
		ap = bc
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bd
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	if bf == be {
		ap = be
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	ap = dA
n:
	aq = ap
	goto aZ
a3:
	ba = Z + 48
	dz = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = dz + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	goto k
a0:
	m.StepsLeft = b - 1
	Fn7437(m, aq, Z, W)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto a2
	}
	goto k
a1:
	m.G0 = Y + 16
	goto l
Y:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	y = c + 16
	F = dP & 64
	goto Z
aa:
	bi = dQ
	goto ab
ac:
	ar = 0
	dS = m.G1
	if dS == 2 {
		goto a4
	}
	bk = ar
	bl = ar
a5:
	dZ = m.G1
	if dZ == 2 {
		goto a6
	}
	bm = ar
a7:
	d6 = m.G1
	if d6 == 0 {
		goto a8
	}
	ab = bk
	ac = bl
a9:
	d9 = m.G1
	if d9 == 0 {
		goto ba
	}
	ad = ab
bb:
	eb = m.G1
	bp = 0
	if base.B2i32(eb == bp)|base.B2i32(bm == bp) != 0 {
		goto bc
	}
	bq = ad
bd:
	as = bq
o:
	ee = m.G1
	if ee == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eo = m.G1
	if eo == 1 {
		k = c
		l = d
		n = y
		o = g
		p = F
		q = i
		r = 4
		goto a
	}
	j = bs
	goto ad
a4:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 8
	dW = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bj)))
	dY = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bk = dX
	bl = dY
	goto a5
bf:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ad
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ac
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	bs = 0
	goto p
a6:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bm = d5
	goto a7
a8:
	d7 = m.G0
	bn = d7 - 16
	m.G0 = bn
	d8 = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = d8
	ac = bn
	goto a9
ba:
	if ab == 0 {
		goto bg
	}
	ea = *(*int32)(unsafe.Add(a, _consts[14]))
	if ea == 0 {
		as = ab
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bo
	ad = bo
	goto bb
bg:
	as = 18637072
	goto o
bc:
	m.StepsLeft = b - 1
	ec = Fn7216(m, ad)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto bf
	}
	bq = ec
	goto bd
be:
	m.G0 = ac + 16
	bs = as
	goto p
ae:
	if j == 0 {
		goto q
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if eq != 0 {
		goto q
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if er != 1 {
		z = y
		at = j
		goto e
	}
q:
	goto af
ag:
	m.StepsLeft = b - 1
	et = Fn1743(m, c, j)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		k = c
		l = d
		n = y
		o = g
		p = j
		q = i
		r = 5
		goto a
	}
	bt = et
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(z+56))) = d
	ae = base.B2i32(d == 0)
	goto aj
ak:
	if ae != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn2819(m, c, d)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		k = c
		l = d
		n = z
		o = g
		p = ae
		q = i
		r = 6
		goto a
	}
	goto c
an:
	bu = z + 78
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	bv = eA | 1
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(bv)
	au = base.B2i32(g == 0)
	bw = bv
	goto ao
ap:
	if au != 0 {
		goto f
	}
	av = h + 8
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn6331(m, g, 3987, av)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		k = av
		l = bw
		n = z
		o = g
		p = ae
		q = i
		r = 7
		goto a
	}
	goto f
as:
	eF = *(*int32)(unsafe.Add(a, _consts[16]))
	if eF == 0 {
		goto bh
	}
bi:
	m.G0 = h + 16
	goto at
bh:
	af = *(*int32)(unsafe.Add(a, _consts[34]))
	eG = *(*int32)(unsafe.Add(a, uint32(af+184)))
	eH = *(*int32)(unsafe.Add(a, uint32(af+44)))
	if eG == eH {
	}
	aw = af + 48
	eI = *(*int32)(unsafe.Add(a, uint32(aw)))
	bx = eI - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bx
	*(*int32)(unsafe.Add(a, uint32(h+4))) = bx
	eJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eJ == 0 {
		goto bj
	}
bk:
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(af+44))) = 0
	goto bk
}
func Fn6927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, b2, b3, b4, b5, b6, r, b7, b8, b9, ca, cb, c, ad, ba, bb int32
	var ae, cc, cd, ce, cf, cg, ch, ci, e, cj, bc, z, A, af, n, ck int32
	var bd, cl, cm, l, cn, co, B, f, cp, cq, be, ag, ah, ai, cr, bf int32
	var cs, ct, s, cu, C, cv, cw, cx, cy, cz, D, cA, cB, cC, cD, aj int32
	var bg, ak, al, cE, cF, cG, cH, cI, cJ, cK, E, cL, cM, F, G, p int32
	var cN, bh, cO, cP, H, cQ, bi, cR, I, J, cS, cT, bj, cU, K, cV int32
	var cW, cX, bk, cY, bl, am, an, ao, ap, cZ, c0, c1, c2, c3, c4, L int32
	var c5, c6, c7, bm, c8, N, c9, bn, aq, t, da, bo, db, dc, dd, de int32
	var df, ar, dg, dh, di, O, o, bp, dj, dk, dl, dm, dn, do, dp, P int32
	var dq, dr, as, d, ds, bq, at, dt, br, du, dv, Q, dw, dx, dy, R int32
	var dz, dA, bs, dB, au, dC, S, av, dD, dE, dF, bt, dG, aw, ax, ay int32
	var dH, dI, dJ, dK, dL, dM, az, dN, dO, dP, bu, dQ, T, dR, dS, dT int32
	var dU, dV, dW, aA, dX, dY, dZ, U, aB, aC, d0, d1, d2, d3, d4, d5 int32
	var d6, aD, d7, bv, d8, d9, aE, ea, bw, eb, ec, bx, by, ed, ee, ef int32
	var eg, eh, ei, aF, ej, ek, el, em, en, g, aG, eo, ep, V, bz, eq int32
	var er, es, bA, et, aH, aI, bB, bC, bD, eu, bE, bF, ev, aJ, bG, bH int32
	var ew, ex, bI, bJ, aK, aL, ey, ez, eA, u, eB, eC, eD, eE, W, eF int32
	var bK, bL, aM, eG, eH, X, eI, eJ, eK, eL, eM, eN, aN, eO, eP, eQ int32
	var Y, aO, aP, eR, eS, eT, eU, eV, eW, eX, aQ, eY, bM, eZ, e0, aR int32
	var e1, bN, e2, e3, bO, bP, e4, e5, e6, e7, e8, e9, aS, fa, fb, fc int32
	var fd, fe, bQ, aT, ff, fg, v, aU, fh, fi, bR, Z, fj, fk, fl, fm int32
	var fn, fo, aV, fp, fq, fr, aa, aW, aX, fs, ft, fu, fv, fw, fx, fy int32
	var aY, fz, bS, fA, fB, aZ, fC, bT, fD, fE, bU, bV, fF, fG, fH, fI int32
	var fJ, fK, a0, fL, fM, fN, fO, fP, q, a1, fQ, fR, ab, fS, a2, w int32
	var fT, a3, bW, fU, fV, a4, bX, fW, fX, a5, bY, fY, fZ, bZ, ac, f0 int32
	var a6, a7, b0, a8, f1, f2, f3, h, i, j, k, f4, f5, f6, f7, f8 int32
	var f9, x, ga, gb, gc int32
	var a9, b1, gd int64
	_ = fg
	y = 0
	b2 = m.G1
	if b2 == 2 {
		goto o
	}
	c = l0
	ad = l1
	ba = y
	bb = y
	ae = y
p:
	cc = m.G1
	if cc == 2 {
		goto q
	}
	e = y
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	A = ad
	af = ba
	n = bb
t:
	ck = m.G1
	bd = 0
	if base.B2i32(ck == bd)|base.B2i32(e == bd) != 0 {
		goto u
	}
	l = A
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	B = af
	f = ae
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	ai = B
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	s = ai
D:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	N = l
F:
	c9 = m.G1
	if N != 0 {
		goto G
	}
	bn = 1
H:
	if bn == 0 {
		bL = N
		aM = s
		goto I
	}
	aq = N
	t = s
J:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	T = aq
L:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	en = m.G1
	if en == 0 {
		goto O
	}
	g = T
	aG = t
P:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto Q
	}
	V = base.B2i32(aG&16415 != 16389)
R:
	if V != 0 {
		goto S
	}
	bz = 1
T:
	if bz != 0 {
		goto U
	}
V:
	es = m.G1
	if es == 0 {
		goto W
	}
	aL = V
X:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	u = aL
Z:
	eB = m.G1
	if base.B2i32(eB == 0)&base.B2i32(u != 10) != 0 {
		bQ = g
		aT = u
		goto aa
	}
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	W = u
ac:
	eF = m.G1
	if W != 0 {
		goto ad
	}
	bK = 1
ae:
	if bK == 0 {
		v = g
		aU = W
		goto af
	}
	bL = g
	aM = W
I:
	eG = m.G1
	if eG == 0 {
		goto ag
	}
	X = bL
ah:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	fe = m.G1
	if fe == 0 {
		goto ak
	}
	bQ = X
	aT = aM
aa:
	ff = m.G1
	if ff == 0 {
		goto al
	}
	v = bQ
	aU = aT
af:
	fh = m.G1
	if fh == 0 {
		goto am
	}
	Z = v
an:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
ap:
	fP = m.G1
	if fP == 0 {
		goto aq
	}
	q = Z
	a1 = aU
d:
	fQ = m.G1
	if fQ == 0 {
		goto ar
	}
	b0 = q
	a8 = a1
as:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
au:
	f3 = m.G1
	if f3 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = b7
	ad = cb
	ba = b8
	bb = b9
	ae = ca
	goto p
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = k
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	m.StepsLeft = b
	return 0
q:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	e = ci
	goto r
s:
	bc = m.G0
	z = bc - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ad
	A = z + 12
	af = bc
	n = z
	goto t
u:
	m.StepsLeft = b - 1
	cl = Fn6310(m, A)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = A
		i = af
		j = ae
		k = 0
		goto a
	}
	l = cl
	goto v
w:
	co = *(*int32)(unsafe.Add(a, uint32(n)+12))
	B = co
	f = base.B2i32(l == 0)
	goto x
y:
	if f != 0 {
		s = B
		goto D
	}
	if base.B2i32(l&14 == 12)&base.B2i32(174 < uint32(l)) == 0 {
		aq = l
		t = B
		goto J
	}
	cq = base.B2i32(c == 0)
	if c == 0 {
		ah = cq
		goto e
	}
	be = c & 3
	if be != 0 {
		ah = be
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&2048 == 0 {
		g = l
		aG = ag
		goto P
	}
	ah = ag
e:
	ai = ah
	goto z
A:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cs = m.G1
	if cs == bf {
		h = l
		i = ai
		j = f
		k = bf
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	C = 0
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	aj = s
	bg = C
	ak = C
	al = C
ax:
	cE = m.G1
	if cE == 2 {
		goto ay
	}
	E = C
az:
	cL = m.G1
	if cL == 0 {
		goto aA
	}
	G = aj
	p = bg
aB:
	cN = m.G1
	bh = 0
	if base.B2i32(cN == bh)|base.B2i32(E == bh) != 0 {
		goto aC
	}
	H = ak
aD:
	cQ = m.G1
	if cQ == 0 {
		goto aE
	}
	I = G
	J = al
aF:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(E == 1) != 0 {
		goto aG
	}
	K = I
aH:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(E == 2) != 0 {
		goto aI
	}
	bk = K
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		h = l
		i = s
		j = f
		k = 2
		goto a
	}
	N = bm
	goto F
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aj = cA
	bg = cB
	ak = cD
	al = cC
	goto ax
b:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ap
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = am
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	bm = 0
	goto f
ay:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	E = cK
	goto az
aA:
	cM = m.G0
	F = cM - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aj
	G = F + 12
	p = F
	goto aB
aC:
	m.StepsLeft = b - 1
	cO = Fn5965(m, G)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		am = G
		an = ak
		ao = al
		ap = 0
		goto b
	}
	H = cO
	goto aD
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	I = bi
	J = cR
	goto aF
aG:
	m.StepsLeft = b - 1
	cT = Fn1921(m, I)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cU = m.G1
	if cU == bj {
		am = I
		an = H
		ao = J
		ap = bj
		goto b
	}
	K = cT
	goto aH
aI:
	m.StepsLeft = b - 1
	cW = Fn6288(m, H, J, K, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		am = K
		an = H
		ao = J
		ap = 2
		goto b
	}
	bk = cW
	goto aJ
aK:
	bl = 12
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + bl
	m.G0 = p + 16
	bm = base.B2i32(bk == bl)
	goto f
G:
	bn = c9
	goto H
K:
	bo = 0
	db = m.G1
	if db == 2 {
		goto aL
	}
	O = 16810739
	o = 30
	bp = bo
aM:
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	P = bo
aO:
	dq = m.G1
	if dq == 0 {
		goto aP
	}
	d = bp
aQ:
	ds = m.G1
	if ds == 0 {
		goto aR
	}
	at = O
aS:
	dt = m.G1
	br = 0
	if base.B2i32(dt == br)|base.B2i32(P == br) != 0 {
		goto aT
	}
aU:
	dv = m.G1
	if dv == 0 {
		goto aV
	}
	Q = at
g:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
	R = Q
aX:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(P == 1) != 0 {
		goto aY
	}
	au = R
aZ:
	dC = m.G1
	if dC == 0 {
		goto a0
	}
	S = au
	av = o
a1:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(P == 2) != 0 {
		goto a2
	}
	bt = S
a3:
	dG = m.G1
	if dG == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dQ = m.G1
	if dQ == 1 {
		h = aq
		i = t
		j = f
		k = 3
		goto a
	}
	T = bu
	goto L
aL:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 12
	df = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	di = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	O = dg
	o = di
	bp = dh
	goto aM
c:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = ay
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = d
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	bu = 0
	goto h
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	P = dp
	goto aO
aP:
	dr = m.G0
	as = dr - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 1610612736
	d = as
	goto aQ
aR:
	if O != 0 {
		Q = O
		goto g
	}
	bq = 16976656
	if o == 0 {
		Q = bq
		goto g
	}
	at = bq
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aw = at
		ax = o
		ay = 0
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dx
	dy = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(dy)
	R = d + 4
	goto aX
aY:
	m.StepsLeft = b - 1
	dA = Fn5883(m, R)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dB = m.G1
	if dB == bs {
		aw = R
		ax = o
		ay = bs
		goto c
	}
	au = dA
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = au
	S = d + 4
	av = d + 30
	goto a1
a2:
	m.StepsLeft = b - 1
	dE = Fn5867(m, 18654384, S, av)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aw = S
		ax = av
		ay = 2
		goto c
	}
	bt = dE
	goto a3
a4:
	m.G0 = d + 32
	bu = bt
	goto h
M:
	dS = m.G1
	if dS == 2 {
		goto a5
	}
	U = T
	aB = c
	aC = t
a6:
	d0 = m.G1
	if d0 == 2 {
		goto a7
	}
	aD = 0
a8:
	d7 = m.G1
	bv = 0
	if base.B2i32(d7 == bv)|base.B2i32(aD == bv) != 0 {
		goto a9
	}
	aE = U
ba:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aD == 1) != 0 {
		goto bb
	}
bc:
	ec = m.G1
	if ec == 0 {
		goto bd
	}
be:
	em = m.G1
	if em == 1 {
		h = T
		i = t
		j = f
		k = 4
		goto a
	}
	goto N
a5:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	dY = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	U = dX
	aB = dY
	aC = dZ
	goto a6
i:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = by
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bx
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	goto be
a7:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aD = d6
	goto a8
a9:
	m.StepsLeft = b - 1
	d8 = Fn2384(m, U, aB, aC)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		bx = U
		by = 0
		goto i
	}
	aE = d8
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2474(m, aE)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eb = m.G1
	if eb == bw {
		bx = aE
		by = bw
		goto i
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	V = aG
	goto R
S:
	bz = eo
	goto T
U:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 5) != 0 {
		goto bf
	}
bg:
	goto V
bf:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		h = g
		i = V
		j = f
		k = 5
		goto a
	}
	goto bg
W:
	a9 = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if a9 == 0 {
		goto bh
	}
	ev = m.G0
	aJ = ev - 16
	m.G0 = aJ
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
	if bG != 0 {
		goto bi
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bH
	ew = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	bI = ex
bj:
	b1 = *(*int64)(unsafe.Add(a, uint32(bI+8)))
	m.G0 = aJ + 16
	bJ = base.B2i32(base.B2i32(a9 == b1) == 0)
	if base.B2i32(a9 == b1) == 0 {
		q = g
		a1 = bJ
		goto d
	}
	aK = bJ
j:
	aL = aK
	goto X
bh:
	bA = *(*int32)(unsafe.Add(a, _consts[16]))
	if bA != 0 {
		aK = bA
		goto j
	}
	et = m.G0
	aH = 16
	aI = et - aH
	m.G0 = aI
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	eu = *(*int32)(unsafe.Add(a, uint32(bC+aH)))
	bE = *(*int32)(unsafe.Add(a, uint32(eu+32)))
	m.G0 = aI + aH
	bF = base.B2i32(bE == bD)
	if bE == bD {
		aK = bF
		goto j
	}
	q = g
	a1 = bF
	goto d
bi:
	bI = bG
	goto bj
Y:
	m.StepsLeft = b - 1
	ez = Fn6842(m, c, g, 10)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		h = g
		i = aL
		j = f
		k = 6
		goto a
	}
	u = ez
	goto Z
ab:
	m.StepsLeft = b - 1
	eD = Fn6924(m, c, g)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = g
		i = u
		j = f
		k = 7
		goto a
	}
	W = eD
	goto ac
ad:
	bK = eF
	goto ae
ag:
	eH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = eH
	goto ah
ai:
	eJ = m.G1
	if eJ == 2 {
		goto bk
	}
	Y = 16810493
	aO = c
	aP = X
bl:
	eR = m.G1
	if eR == 2 {
		goto bm
	}
	aQ = 0
bn:
	eY = m.G1
	bM = 0
	if base.B2i32(eY == bM)|base.B2i32(aQ == bM) != 0 {
		goto bo
	}
	aR = Y
bp:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aQ == 1) != 0 {
		goto bq
	}
br:
	e3 = m.G1
	if e3 == 0 {
		goto bs
	}
bt:
	fd = m.G1
	if fd == 1 {
		h = X
		i = aM
		j = f
		k = 8
		goto a
	}
	goto aj
bk:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 12
	eN = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(aN)))
	eP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	Y = eO
	aO = eP
	aP = eQ
	goto bl
k:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bP
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	goto bt
bm:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aQ = eX
	goto bn
bo:
	m.StepsLeft = b - 1
	eZ = Fn5892(m, Y)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bO = Y
		bP = 0
		goto k
	}
	aR = eZ
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn2473(m, aR, aO, aP)
	a = m.M
	b = m.StepsLeft
	bN = 1
	e2 = m.G1
	if e2 == bN {
		bO = aR
		bP = bN
		goto k
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fg = 18620584
	gd = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, _consts[86])) = gd + 1
	m.G0 = n + 16
	m.StepsLeft = b
	return aT
am:
	if v&1 != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	fi = Fn6298(m, v)
	a = m.M
	b = m.StepsLeft
	bR = fi
bv:
	Z = bR
	goto an
bu:
	bR = v<<8 | 14
	goto bv
ao:
	fk = m.G1
	if fk == 2 {
		goto bw
	}
	aa = 16810369
	aW = c
	aX = Z
bx:
	fs = m.G1
	if fs == 2 {
		goto by
	}
	aY = 0
bz:
	fz = m.G1
	bS = 0
	if base.B2i32(fz == bS)|base.B2i32(aY == bS) != 0 {
		goto bA
	}
	aZ = aa
bB:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(aY == 1) != 0 {
		goto bC
	}
bD:
	fE = m.G1
	if fE == 0 {
		goto bE
	}
bF:
	fO = m.G1
	if fO == 1 {
		h = Z
		i = aU
		j = f
		k = 9
		goto a
	}
	goto ap
bw:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 12
	fo = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	fq = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aa = fp
	aW = fq
	aX = fr
	goto bx
l:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bV
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bU
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aX
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 12
	goto bF
by:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	aY = fy
	goto bz
bA:
	m.StepsLeft = b - 1
	fA = Fn5892(m, aa)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		bU = aa
		bV = 0
		goto l
	}
	aZ = fA
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2473(m, aZ, aW, aX)
	a = m.M
	b = m.StepsLeft
	bT = 1
	fD = m.G1
	if fD == bT {
		bU = aZ
		bV = bT
		goto l
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fR = *(*int32)(unsafe.Add(a, _consts[30]))
	ab = 0
	fS = m.G0
	a2 = fS - 16
	if 174 < uint32(q) {
		goto bG
	}
	w = q
bH:
	if w == 0 {
		a6 = ab
		goto m
	}
	fT = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(fT) <= uint32(w) {
		a6 = ab
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a3
	bW = a3 + 20
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(a3+16))))
	if fU&1 == 0 {
		goto bI
	}
	a4 = bW
bJ:
	bX = int32(uint32(w) >> 9)
	fW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(fW) <= uint32(bX) {
		ac = ab
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(fX+bX<<2)))
	if a5 == 0 {
		ac = ab
		goto n
	}
	bY = a5 + 20
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a5+16))))
	if fY&1 != 0 {
		goto bK
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = fZ
bL:
	ac = bZ + w&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a2 + 12
	if ac == 0 {
		goto bM
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	a6 = f0
m:
	a7 = a6
bN:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	b0 = a7
	a8 = fR
	goto as
bG:
	w = int32(uint32(q) >> 4)
	goto bH
bI:
	fV = *(*int32)(unsafe.Add(a, uint32(bW)))
	a4 = fV
	goto bJ
bK:
	bZ = bY
	goto bL
bM:
	a7 = 0
	goto bN
at:
	m.StepsLeft = b - 1
	Fn2345(m, a8, 16811380, n)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = b0
		i = a8
		j = f
		k = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bl, bm, bn, bo, bp, u, bq, br, bs, bt, bu, bv, f, c, H int32
	var g, aB, aC, bw, bx, by, bz, bA, bB, bC, j, bD, bE, bF, aD, bG int32
	var bH, aE, aF, v, ac, bI, aG, aH, ad, bJ, aI, aJ, bK, bL, bM, bN int32
	var bO, ae, bP, bQ, bR, af, ag, ah, bS, bT, bU, bV, bW, bX, bY, aK int32
	var bZ, I, b0, aL, b1, b2, aM, b3, b4, b5, b6, b7, b8, b9, ai, ca int32
	var cb, cc, aN, cd, e, ce, J, cf, cg, aO, ch, K, aP, ci, cj, A int32
	var aQ, aR, L, N, ck, aj, cl, cm, cn, co, cp, O, cq, cr, cs, ct int32
	var q, P, r, aS, cu, cv, cw, cx, cy, cz, cA, ak, cB, aT, cC, al int32
	var Q, cD, aU, cE, cF, aV, cG, cH, cI, aW, cJ, cK, cL, aX, cM, cN int32
	var cO, cP, cQ, cR, R, cS, cT, cU, aY, cV, cW, w, x, cX, cY, aZ int32
	var am, an, S, cZ, c0, s, t, d, h, c1, a0, ao, c2, c3, c4, a1 int32
	var c5, a2, ap, c6, c7, c8, a3, c9, da, a4, a5, B, T, a6, a7, db int32
	var y, dc, dd, de, df, dg, C, dh, di, dj, dk, dl, a8, a9, ba, aq int32
	var U, dm, dn, do, dp, dq, dr, ds, V, dt, du, bb, dv, dw, D, W int32
	var X, dx, bc, dy, bd, dz, dA, ar, dB, Y, dC, be, Z, dD, dE, bf int32
	var dF, E, dG, bg, bh, as, at, dH, dI, dJ, bi, dK, bj, dL, au, av int32
	var aw, ax, dM, dN, dO, dP, dQ, dR, F, dS, dT, dU, bk, dV, i, dW int32
	var dX, ay, az, dY, dZ, aa, G, d0, aA, d1, d2, k, l, n, o, p int32
	var d3, d4, d5, d6, d7, d8, z, d9, ea, eb int32
	ab = 0
	bl = m.G1
	if bl == 2 {
		goto o
	}
	f = l0
	c = l1
	H = l2
	g = l3
	aB = ab
	aC = ab
p:
	bw = m.G1
	if bw == 2 {
		goto q
	}
	j = ab
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	v = aB
	ac = aC
t:
	bI = m.G1
	if bI|ac == 0 {
		goto u
	}
	ad = ac
v:
	bJ = m.G1
	aI = 0
	if base.B2i32(bJ == aI)|base.B2i32(j == aI) != 0 {
		goto w
	}
	e = v
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	J = ad
z:
	cf = m.G1
	if cf == 0 {
		goto A
	}
	L = f
	N = J
B:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
D:
	cW = m.G1
	if cW == 0 {
		s = L
		t = c
		d = e
		h = N
		goto c
	}
	w = L
	x = N
d:
	cX = m.G1
	if cX == 0 {
		goto E
	}
	an = w
	S = c
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
H:
	s = an
	t = S
	d = e
	h = x
c:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	ao = s
J:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	a1 = ao
N:
	c5 = m.G1
	if c5 == 0 {
		goto O
	}
	ap = a1
P:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
R:
	c8 = m.G1
	if c8 == 0 {
		goto S
	}
	a3 = ap
T:
	c9 = m.G1
	da = m.G1
	if da != 0 {
		goto U
	}
	a4 = d + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	B = a4
	T = a5
	a6 = base.B2i32(a5 != 2)
V:
	if a6 != 0 {
		goto W
	}
	a7 = 1
X:
	if a7 == 0 {
		aa = B
		G = T
		goto e
	}
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 5) != 0 {
		goto Y
	}
	i = T
Z:
	dW = m.G1
	if dW == 0 {
		goto aa
	}
	az = B
ab:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	aa = az
	G = i
e:
	d0 = m.G1
	if d0 != 0 {
		goto ae
	}
	aA = H - 2
af:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
b:
	m.StepsLeft = b
	return
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = bq
	c = bv
	H = br
	g = bs
	aB = bt
	aC = bu
	goto p
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = p
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	m.StepsLeft = b
	return
q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	j = bC
	goto r
s:
	if c == 0 {
		goto j
	}
	if f == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	if bE == c {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = 5
	if bF&aD != aD {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if bH&1 == 0 {
		goto f
	}
j:
	aE = f + 68
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	v = aF
	ac = base.B2i32(aF == 0)
	goto t
f:
	aE = c - 8
	goto ah
u:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	aH = base.B2i32(aG&126976 == 8192)
	if aG&126976 == 8192 {
		s = f
		t = c
		d = v
		h = aH
		goto c
	}
	ad = aH
	goto v
w:
	aJ = 2
	bK = m.G1
	if bK == aJ {
		goto ai
	}
	af = aJ
	ag = v
	ah = 20
aj:
	bS = m.G1
	if bS == 2 {
		goto ak
	}
	aK = 0
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
	I = af
an:
	b0 = m.G1
	aL = 0
	if base.B2i32(b0 == aL)|base.B2i32(aK == aL) != 0 {
		goto ao
	}
	aM = I
ap:
	b3 = m.G1
	if b3 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cd = m.G1
	if cd == 1 {
		k = f
		l = c
		n = v
		o = ad
		p = 0
		goto a
	}
	e = aN
	goto x
ai:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = bP
	ag = bQ
	ah = bR
	goto aj
ar:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = I
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aN = 0
	goto k
ak:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aK = bY
	goto al
am:
	I = af<<12 | 0 | 26
	goto an
ao:
	m.StepsLeft = b - 1
	b1 = Fn2815(m, ag, I, ah)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ar
	}
	aM = b1
	goto ap
aq:
	aN = aM
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 2
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934594
	J = base.B2i32(c == 0)
	goto z
A:
	if J != 0 {
		w = f
		x = J
		goto d
	}
	if f == 0 {
		goto as
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	ch = base.B2i32(aO == c)
	if aO == c {
		w = f
		x = ch
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = 5
	if K&aP != aP {
		A = K
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	if cj&1 != 0 {
		w = f
		x = K
		goto d
	}
	A = K
l:
	aQ = A & 8
	if aQ == 0 {
		goto at
	}
	L = aQ
	N = A
	goto B
as:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	A = cg
	goto l
at:
	aR = c - 8
	*(*int32)(unsafe.Add(a, uint32(aR))) = e
	s = aR
	t = c
	d = e
	h = A
	goto c
C:
	aj = 0
	cl = m.G1
	if cl == 2 {
		goto au
	}
	q = c
	P = -2
	r = e
	aS = aj
av:
	cu = m.G1
	if cu == 2 {
		goto aw
	}
	ak = aj
ax:
	cB = m.G1
	if cB == 0 {
		goto ay
	}
	al = aj
	Q = aS
az:
	cD = m.G1
	if cD == 0 {
		goto aA
	}
	aU = al
aB:
	cE = m.G1
	if cE == 0 {
		goto aC
	}
aD:
	cF = m.G1
	aV = 0
	if base.B2i32(cF == aV)|base.B2i32(ak == aV) != 0 {
		goto aE
	}
g:
	cH = m.G1
	if cH == 0 {
		goto aF
	}
aG:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ak == 1) != 0 {
		goto aH
	}
aI:
	cK = m.G1
	if cK == 0 {
		goto aJ
	}
h:
	aY = 1
	cV = m.G1
	if cV == aY {
		k = L
		l = c
		n = e
		o = N
		p = aY
		goto a
	}
	goto D
au:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	cr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(O)+12))
	q = cq
	P = cr
	r = cs
	aS = ct
	goto av
m:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aX
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	goto h
aw:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ak = cA
	goto ax
ay:
	aT = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	al = base.B2i32(cC&1 == 0)
	Q = aT
	goto az
aA:
	if al != 0 {
		goto aG
	}
	aU = base.B2i32(r == 0)
	goto aB
aC:
	if aU != 0 {
		goto g
	}
	if r&3 != 0 {
		goto g
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2819(m, Q, r)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aX = 0
		goto m
	}
	goto g
aF:
	*(*int32)(unsafe.Add(a, uint32(P<<2+q))) = r
	goto h
aH:
	m.StepsLeft = b - 1
	Fn2896(m, Q)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cJ = m.G1
	if cJ == aW {
		aX = aW
		goto m
	}
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(P<<2+q))) = r
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cL & -9
	goto h
E:
	cY = *(*int32)(unsafe.Add(a, uint32(w+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(cY+8)))
	*(*int32)(unsafe.Add(a, uint32(w+68))) = e
	am = e & 3
	if am != 0 {
		s = am
		t = aZ
		d = e
		h = x
		goto c
	}
	an = am
	S = aZ
	goto F
G:
	m.StepsLeft = b - 1
	Fn2819(m, S, e)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = an
		l = S
		n = e
		o = x
		p = 2
		goto a
	}
	goto H
I:
	switch H {
	case 0:
	case 1:
		a1 = s
		goto N
	default:
		a3 = s
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	if g == 0 {
		goto b
	}
	a0 = g & 3
	if a0 != 0 {
		goto b
	}
	ao = a0
	goto J
K:
	m.StepsLeft = b - 1
	Fn2819(m, d, g)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		k = ao
		l = t
		n = d
		o = h
		p = 3
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = g
	if g == 0 {
		goto b
	}
	a2 = g & 3
	if a2 != 0 {
		goto b
	}
	ap = a2
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2819(m, d, g)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		k = ap
		l = t
		n = d
		o = h
		p = 4
		goto a
	}
	goto R
S:
	m.StepsLeft = b
	return
U:
	B = a3
	T = t
	a6 = h
	goto V
W:
	a7 = c9
	goto X
Y:
	y = 0
	dc = m.G1
	if dc == 2 {
		goto aK
	}
	a8 = y
	a9 = y
	ba = y
	aq = y
	U = y
aL:
	dm = m.G1
	if dm == 2 {
		goto aM
	}
	V = y
aN:
	dt = m.G1
	if dt == 0 {
		goto aO
	}
	D = a8
	W = a9
	X = ba
aP:
	dx = m.G1
	if W != 0 {
		goto aQ
	}
	bc = 1
aR:
	if bc != 0 {
		goto aS
	}
	Y = D
aT:
	dC = m.G1
	if dC == 0 {
		goto aU
	}
	Z = W
aV:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(V == 1) != 0 {
		goto aW
	}
	E = Y
aX:
	dG = m.G1
	if dG == 0 {
		goto aY
	}
	as = Z
	at = U
aZ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(V == 2) != 0 {
		goto a0
	}
	bi = aq
a1:
	dK = m.G1
	if dK == 0 {
		goto a2
	}
a3:
	bj = E
a4:
	dL = m.G1
	if dL == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dV = m.G1
	if dV == 1 {
		k = B
		l = T
		n = d
		o = h
		p = 5
		goto a
	}
	i = bk
	goto Z
aK:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 20
	dg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(C)))
	di = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(C)+16))
	a8 = dh
	a9 = di
	ba = dj
	aq = dl
	U = dk
	goto aL
i:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ax
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(F))) = au
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aq
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 20
	bk = 0
	goto n
aM:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	V = ds
	goto aN
aO:
	du = m.G0
	bb = du - 16
	m.G0 = bb
	dv = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	dw = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	D = dv
	W = base.B2i32(dw == 0)
	X = bb
	goto aP
aQ:
	bc = dx
	goto aR
aS:
	dy = m.G1
	bd = 0
	if base.B2i32(dy == bd)|base.B2i32(V == bd) != 0 {
		goto a6
	}
	ar = D
a7:
	dB = m.G1
	if dB == 0 {
		bj = ar
		goto a4
	}
	Y = ar
	goto aT
a6:
	m.StepsLeft = b - 1
	dz = Fn2815(m, D, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		au = D
		av = W
		aw = U
		ax = 0
		goto i
	}
	ar = dz
	goto a7
aU:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = be
	Z = be
	goto aV
aW:
	m.StepsLeft = b - 1
	dE = Fn2814(m, Z, Y, 7, 24)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dF = m.G1
	if dF == bf {
		au = Y
		av = Z
		aw = U
		ax = bf
		goto i
	}
	E = dE
	goto aX
aY:
	bg = E + 20
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = E + 12
	*(*int64)(unsafe.Add(a, uint32(bh))) = 0
	as = bg
	at = bh
	goto aZ
a0:
	m.StepsLeft = b - 1
	dI = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		au = E
		av = as
		aw = at
		ax = 2
		goto i
	}
	bi = dI
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = bi
	goto a3
a5:
	m.G0 = X + 16
	bk = bj
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	dX = base.B2i32(i == 0)
	if i == 0 {
		aa = dX
		G = i
		goto e
	}
	ay = i & 3
	if ay != 0 {
		aa = ay
		G = i
		goto e
	}
	az = ay
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2819(m, d, i)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = az
		l = i
		n = d
		o = h
		p = 6
		goto a
	}
	goto ad
ae:
	aA = aa
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1426(m, G, aA, g)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = aA
		l = G
		n = d
		o = h
		p = 7
		goto a
	}
	goto b
	goto b
}
func Fn7426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bR, bS, bT, bU, bV, i, bW, bX, bY, bZ, b0, b1, b2, b3, aR int32
	var aS, aT, aU, aV, aW, aX, aY, b4, b5, b6, b7, b8, b9, ca, o, cb int32
	var aZ, a0, cc, a1, j, a2, c, p, a3, a4, a5, e, W, cd, a6, a7 int32
	var ce, a8, f, L, d, cf, a9, X, g, cg, u, ch, ci, cj, Y, ck int32
	var ba, cl, cm, aq, cn, h, q, co, cp, k, cq, bb, cr, cs, bc, bd int32
	var ar, ct, as, at, N, cu, au, cv, O, be, P, Z, aa, Q, ab, ac int32
	var cw, cx, bf, cy, av, cz, ad, cA, ae, cB, cC, cD, cE, cF, R, cG int32
	var cH, cI, cJ, cK, aw, af, bg, ax, bh, cL, cM, cN, cO, cP, cQ, cR int32
	var ay, cS, bi, az, aA, aB, cT, bj, cU, cV, v, cW, bk, cX, cY, bl int32
	var aC, cZ, bm, c0, c1, bn, bo, bp, c2, c3, c4, c5, c6, c7, S, c8 int32
	var c9, da, bq, db, aD, dc, br, bs, aE, bt, bu, bv, bw, dd, de, aF int32
	var bx, w, aG, aH, T, aI, df, dg, by, bz, ag, bA, bB, bC, bD, bE int32
	var dh, di, ah, ai, aj, ak, al, am, an, dj, dk, dl, r, s, t, x int32
	var y, z, A, dm, dn, do, aJ, dp, dq, ao, dr, ds, dt, du, dv, U int32
	var dw, dx, dy, dz, dA, aK, ap, bF, aL, bG, dB, dC, dD, dE, dF, dG int32
	var dH, aM, dI, bH, aN, aO, aP, dJ, bI, dK, dL, B, dM, bJ, dN, dO int32
	var bK, aQ, dP, bL, dQ, dR, bM, bN, bO, dS, dT, dU, dV, dW, dX, V int32
	var dY, dZ, d0, bP, d1, bQ, C, d2, D, E, F, G, H, I, J, K int32
	var d3, d4, d5, d6, d7, d8, l, d9, ea, eb int32
	n = 0
	bR = m.G1
	if bR == 2 {
		goto i
	}
	aR = l0
	aS = l1
	aT = n
	aU = n
	aV = n
	aW = n
	aX = n
	aY = n
j:
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	o = n
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	a1 = aT
	j = aW
	a2 = aX
n:
	c = aR
	p = aS
	a3 = a1
	a4 = aU
	a5 = aV
	e = a2
	W = aY
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto p
	}
	f = a3
	L = a4
	d = a5
q:
	cf = m.G1
	if cf == 0 {
		goto r
	}
	X = L
	g = W
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	u = X
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	Y = p
w:
	ck = m.G1
	ba = 0
	if base.B2i32(ck == ba)|base.B2i32(o == ba) != 0 {
		goto x
	}
	aq = f
y:
	cn = m.G1
	if cn == 0 {
		C = aq
		goto b
	}
	h = Y
	q = aq
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	P = h
	Z = q
	aa = u
	Q = d
	ab = e
	ac = g
B:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(o == 1) != 0 {
		goto C
	}
	av = c
D:
	cz = m.G1
	if cz == 0 {
		goto E
	}
	ad = av
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	aD = Z
H:
	dc = m.G1
	if dc == 0 {
		C = aD
		goto b
	}
	br = ad
	bs = P
	aE = aD
	bt = aa
	bu = Q
	bv = ab
	bw = ac
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	aF = br
	bx = bs
	w = aE
	aG = bt
	aH = bu
	T = bv
	aI = bw
K:
	df = m.G1
	if df == 0 {
		goto L
	}
	bD = bx
	bE = aH
M:
	dh = m.G1
	if dh == 0 {
		goto N
	}
	ah = aF
	ai = bD
	aj = w
	ak = aG
	al = bE
	am = T
	an = aI
d:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
P:
	dl = m.G1
	if dl == 0 {
		goto Q
	}
	r = ah
	s = ai
	t = aj
	x = ak
	y = al
	z = am
	A = an
c:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(o == 4) != 0 {
		goto R
	}
	aJ = r
S:
	dp = m.G1
	if dp == 0 {
		goto T
	}
U:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(o == 5) != 0 {
		goto V
	}
	bQ = t
W:
	C = bQ
b:
	d2 = m.G1
	if d2 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 32
	bV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = bW
	aS = b3
	aT = bX
	aU = bY
	aV = bZ
	aW = b0
	aX = b1
	aY = b2
	goto j
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = K
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = J
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 32
	m.StepsLeft = b
	return 0
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	o = ca
	goto l
m:
	aZ = m.G0
	a0 = aZ - 32
	m.G0 = a0
	cc = *(*int32)(unsafe.Add(a, _consts[87]))
	a1 = aZ
	j = a0
	a2 = cc
	goto n
p:
	a6 = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(p+a6)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a7+84))))
	a8 = ce & 31
	f = a7
	L = base.B2i32(uint32(a8-a6) < 3)
	d = a8
	goto q
r:
	if L != 0 {
		aF = c
		bx = p
		w = f
		aG = L
		aH = d
		T = e
		aI = W
		goto K
	}
	if 8 < uint32(d) {
		ah = c
		ai = p
		aj = f
		ak = L
		al = d
		am = e
		an = W
		goto d
	}
	a9 = int32(1) << (uint(d) % 32)
	X = a9
	g = a9 & 137
	goto s
t:
	if g != 0 {
		br = c
		bs = p
		aE = f
		bt = X
		bu = d
		bv = e
		bw = g
		goto I
	}
	u = X & 260
	goto u
v:
	if u != 0 {
		h = p
		q = f
		goto z
	}
	ci = base.B2i32(d != 1)
	if d != 1 {
		ah = c
		ai = ci
		aj = f
		ak = u
		al = d
		am = e
		an = g
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+32)))
	Y = cj
	goto w
x:
	m.StepsLeft = b - 1
	cl = Fn7398(m, c, Y)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		D = c
		E = Y
		F = f
		G = u
		H = d
		I = e
		J = g
		K = 0
		goto a
	}
	aq = cl
	goto y
A:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(q+86))))
	if cp&32 == 0 {
		goto Y
	}
	k = *(*int32)(unsafe.Add(a, uint32(q+108)))
	if e != k {
		goto Z
	}
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(q+32)))
	C = cq
	goto b
Z:
	bb = *(*int32)(unsafe.Add(a, uint32(q+104)))
	cr = base.B2i32(bb == 0)
	if bb == 0 {
		r = c
		s = h
		t = cr
		x = k
		y = d
		z = e
		A = g
		goto c
	}
	cs = base.B2i32(h == k)
	if h == k {
		r = c
		s = h
		t = cs
		x = k
		y = d
		z = e
		A = g
		goto c
	}
	bc = h
	bd = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ar+84))))
	as = base.B2i32(ct&31 == 2)
	at = 0
	N = bd + as
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ar+86))))
	au = base.B2i32(cu&32 == at)
	if au == at {
		goto ac
	}
	O = at
ad:
	if O != k {
		bc = O
		bd = N
		goto ab
	}
	be = base.B2i32(N < 2)
	if N < 2 {
		r = c
		s = O
		t = be
		x = k
		y = N
		z = as
		A = au
		goto c
	}
	P = O
	Z = be
	aa = k
	Q = N
	ab = as
	ac = au
	goto B
Y:
	if h == e {
		goto aa
	}
	r = c
	s = h
	t = q
	x = u
	y = d
	z = e
	A = g
	goto c
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(ar+104)))
	O = cv
	goto ad
C:
	m.StepsLeft = b - 1
	cx = Fn7426(m, c, P)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cy = m.G1
	if cy == bf {
		D = c
		E = P
		F = Z
		G = aa
		H = Q
		I = ab
		J = ac
		K = bf
		goto a
	}
	av = cx
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Q
	ad = j + 16
	goto F
G:
	ae = 0
	cB = m.G1
	if cB == 2 {
		goto ae
	}
	aw = 16958685
	af = ad
	bg = ae
	ax = ae
	bh = ae
af:
	cL = m.G1
	if cL == 2 {
		goto ag
	}
	ay = ae
ah:
	cS = m.G1
	if cS == 0 {
		goto ai
	}
	aA = bg
	aB = bh
aj:
	cT = m.G1
	bj = 0
	if base.B2i32(cT == bj)|base.B2i32(ay == bj) != 0 {
		goto ak
	}
	v = aA
al:
	cW = m.G1
	if cW == 0 {
		goto am
	}
	aC = ax
an:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(ay == 1) != 0 {
		goto ao
	}
ap:
	c1 = m.G1
	if c1 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	db = m.G1
	if db == 1 {
		D = ad
		E = P
		F = Z
		G = aa
		H = Q
		I = ab
		J = ac
		K = 2
		goto a
	}
	aD = bq
	goto H
ae:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	cH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aw = cG
	af = cK
	bg = cH
	ax = cI
	bh = cJ
	goto af
f:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bp
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aw
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aB
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	bq = 0
	goto e
ag:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ay = cR
	goto ah
ai:
	bi = m.G0
	az = bi - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = af
	aA = bi
	aB = az
	goto aj
ak:
	m.StepsLeft = b - 1
	cU = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bn = aA
		bo = ax
		bp = 0
		goto f
	}
	v = cU
	goto al
am:
	bk = v + 16
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cX&32 != 0 {
		goto ar
	}
	bl = bk
as:
	aC = bl
	goto an
ar:
	cY = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = cY
	goto as
ao:
	m.StepsLeft = b - 1
	Fn5799(m, v, aC, aw, af)
	a = m.M
	b = m.StepsLeft
	bm = 1
	c0 = m.G1
	if c0 == bm {
		bn = v
		bo = aC
		bp = bm
		goto f
	}
	goto ap
aq:
	m.G0 = aB + 16
	bq = v
	goto e
J:
	de = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	C = de
	goto b
L:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(w+86))))
	by = 0
	bz = base.B2i32(dg&32 == by)
	if bz == by {
		goto at
	}
	bB = bz
	bC = aH
au:
	bD = bB
	bE = bC
	goto M
at:
	ag = *(*int32)(unsafe.Add(a, uint32(w+104)))
	bA = base.B2i32(T != ag)
	if T != ag {
		c = aF
		p = ag
		a3 = w
		a4 = aG
		a5 = bA
		e = T
		W = aI
		goto o
	}
	bB = ag
	bC = bA
	goto au
N:
	di = *(*int32)(unsafe.Add(a, uint32(w+32)))
	C = di
	goto b
O:
	m.StepsLeft = b - 1
	Fn2365(m, 16863999, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		D = ah
		E = ai
		F = aj
		G = ak
		H = al
		I = am
		J = an
		K = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	dn = Fn7426(m, r, s)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		D = r
		E = s
		F = t
		G = x
		H = y
		I = z
		J = A
		K = 4
		goto a
	}
	aJ = dn
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	goto U
V:
	ao = 0
	dr = m.G1
	if dr == 2 {
		goto av
	}
	aK = 16958671
	ap = j
	bF = ao
	aL = ao
	bG = ao
aw:
	dB = m.G1
	if dB == 2 {
		goto ax
	}
	aM = ao
ay:
	dI = m.G1
	if dI == 0 {
		goto az
	}
	aO = bF
	aP = bG
aA:
	dJ = m.G1
	bI = 0
	if base.B2i32(dJ == bI)|base.B2i32(aM == bI) != 0 {
		goto aB
	}
	B = aO
aC:
	dM = m.G1
	if dM == 0 {
		goto aD
	}
	aQ = aL
aE:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aM == 1) != 0 {
		goto aF
	}
aG:
	dR = m.G1
	if dR == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d1 = m.G1
	if d1 == 1 {
		D = aJ
		E = s
		F = t
		G = x
		H = y
		I = z
		J = A
		K = 5
		goto a
	}
	bQ = bP
	goto W
av:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 20
	dv = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(U)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aK = dw
	ap = dA
	bF = dx
	aL = dy
	bG = dz
	goto aw
h:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bO
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = aP
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	bP = 0
	goto g
ax:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	aM = dH
	goto ay
az:
	bH = m.G0
	aN = bH - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ap
	aO = bH
	aP = aN
	goto aA
aB:
	m.StepsLeft = b - 1
	dK = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bM = aO
		bN = aL
		bO = 0
		goto h
	}
	B = dK
	goto aC
aD:
	bJ = B + 16
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if dN&32 != 0 {
		goto aI
	}
	bK = bJ
aJ:
	aQ = bK
	goto aE
aI:
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = dO
	goto aJ
aF:
	m.StepsLeft = b - 1
	Fn5799(m, B, aQ, aK, ap)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dQ = m.G1
	if dQ == bL {
		bM = B
		bN = aQ
		bO = bL
		goto h
	}
	goto aG
aH:
	m.G0 = aP + 16
	bP = B
	goto g
X:
	m.G0 = j + 32
	m.StepsLeft = b
	return C
}
func Fn7458(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bz, bA, bB, bC, bD, q, bE, bF, bG, bH, bI, bJ, c, aF, z int32
	var aG, A, B, bK, bL, bM, bN, bO, bP, bQ, e, bR, bS, aH, r, g int32
	var bT, bU, aI, aJ, H, an, s, bV, C, aK, ao, ap, aq, bW, aL, bX int32
	var bY, aM, h, bZ, aN, b0, ar, b1, I, d, b2, b3, J, b4, K, b5 int32
	var D, b6, b7, b8, b9, ca, L, cb, cc, cd, ce, N, aO, aP, aQ, cf int32
	var cg, ch, ci, cj, ck, cl, aR, cm, cn, as, aS, aT, aU, aV, aW, co int32
	var O, cp, aX, P, aY, Q, cq, aZ, cr, a0, a1, a2, a3, a4, cs, at int32
	var au, ct, a5, cu, cv, cw, cx, cy, cz, cA, cB, R, cC, cD, cE, a6 int32
	var cF, a7, cG, cH, a8, cI, S, t, cJ, cK, cL, cM, a9, cN, av, ba int32
	var cO, cP, cQ, bb, cR, cS, bc, bd, T, cT, cU, aw, cV, be, cW, bf int32
	var bg, cX, bh, U, V, cY, cZ, ax, ay, u, v, c0, W, c1, c2, c3 int32
	var c4, c5, X, c6, c7, c8, c9, f, w, E, bi, da, db, dc, dd, de int32
	var df, dg, az, dh, x, di, dj, bj, bk, bl, Y, Z, dk, aA, bm, dl int32
	var bn, dm, dn, do, bo, dp, bp, aa, ab, dq, dr, aB, ds, bq, dt, du int32
	var br, bs, bt, bu, dv, dw, dx, dy, dz, dA, ac, dB, dC, dD, bv, dE int32
	var F, dF, dG, dH, aC, dI, ad, bw, aD, aE, dJ, bx, ae, dK, dL, dM int32
	var by, af, ag, ah, ai, dN, G, aj, ak, al, am, dO, dP, dQ, i, j int32
	var k, l, n, o, dR, dS, dT, dU, dV, dW, y, dX, dY, dZ int32
	_, _ = cO, cR
	p = 0
	bz = m.G1
	if bz == 2 {
		goto k
	}
	c = l0
	aF = p
	z = p
	aG = p
	A = p
	B = p
l:
	bK = m.G1
	if bK == 2 {
		goto m
	}
	e = p
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	r = aF
	g = aG
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	H = r
	an = z
	s = A
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	ap = an
	aq = B
t:
	bW = m.G1
	aL = 0
	if base.B2i32(bW == aL)|base.B2i32(e == aL) != 0 {
		goto u
	}
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	aM = ap
	h = aq
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	I = H
	d = aM
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	J = I
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	K = J
D:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
F:
	a7 = K
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	S = a7
	t = s
I:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
K:
	cL = m.G1
	if cL == 0 {
		goto L
	}
	bf = S
	bg = t
M:
	cX = m.G1
	if cX == 0 {
		goto N
	}
	U = bf
	V = bg
O:
	cY = m.G1
	if cY == 0 {
		goto P
	}
	ay = U
	u = V
	v = h
Q:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	F = ay
S:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
	aC = c
U:
	dI = m.G1
	if dI == 0 {
		af = aC
		ag = F
		ah = u
		ai = v
		goto b
	}
	ad = aC
	bw = F
	aD = u
	aE = v
V:
	dJ = m.G1
	if dJ == 0 {
		goto W
	}
	ae = bw
X:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
	by = ad
Z:
	af = by
	ag = ae
	ah = aD
	ai = aE
b:
	dN = m.G1
	if dN == 0 {
		goto aa
	}
	G = af
	aj = ag
	ak = d
	al = ah
	am = ai
c:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	dQ = m.G1
	if dQ == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 24
	bD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bE
	aF = bJ
	z = bF
	aG = bG
	A = bH
	B = bI
	goto l
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = o
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	m.StepsLeft = b
	return 0
m:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	e = bQ
	goto n
o:
	bS = m.G0
	aH = bS - 16
	m.G0 = aH
	r = base.B2i32(c == 0)
	g = aH
	goto p
q:
	if r != 0 {
		G = c
		aj = r
		ak = z
		al = A
		am = B
		goto c
	}
	if c&3 != 0 {
		G = c
		aj = r
		ak = z
		al = A
		am = B
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&31 != 12 {
		G = c
		aj = r
		ak = z
		al = A
		am = B
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aJ = aI & -2
	H = aJ
	an = aJ
	s = aI
	goto r
s:
	C = an
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = base.B2i32(C == 18014448)
	if C == 18014448 {
		aM = C
		h = aK
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ao != 0 {
		C = ao
		goto ae
	}
	ap = ao
	aq = aK
	goto t
u:
	m.StepsLeft = b - 1
	Fn2371(m, H, 18014448)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		i = c
		j = H
		k = ap
		l = s
		n = aq
		o = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aN = c + 20
	if s&1 == 0 {
		goto af
	}
	ar = aN
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	I = base.B2i32(b1&-3 == 0)
	d = ar
	goto z
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	ar = b0
	goto ag
A:
	if I != 0 {
		bf = I
		bg = s
		goto M
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[16]))
	J = b3
	goto B
C:
	if J != 0 {
		a7 = J
		goto G
	}
	K = g + 4
	goto D
E:
	D = 0
	b6 = m.G1
	if b6 == 2 {
		goto ah
	}
	N = K
	aO = D
	aP = D
	aQ = D
ai:
	cf = m.G1
	if cf == 2 {
		goto aj
	}
	aR = D
ak:
	cm = m.G1
	if cm == 0 {
		goto al
	}
	aX = D
	P = aO
	aY = aP
	Q = aQ
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	au = aY
ao:
	ct = m.G1
	a5 = 0
	if base.B2i32(ct == a5)|base.B2i32(aR == a5) != 0 {
		goto ap
	}
e:
	cv = m.G1
	if cv == 0 {
		goto aq
	}
f:
	a6 = 1
	cF = m.G1
	if cF == a6 {
		i = c
		j = K
		k = d
		l = s
		n = h
		o = a6
		goto a
	}
	goto F
ah:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	cc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cb
	aO = ce
	aP = cc
	aQ = cd
	goto ai
ar:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	goto f
aj:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aR = cl
	goto ak
al:
	cn = m.G0
	as = cn - 16
	m.G0 = as
	aS = *(*int32)(unsafe.Add(a, _consts[34]))
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	if aT != 0 {
		O = aT
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	if aW == aV {
		O = aV
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	O = co
g:
	cp = *(*int32)(unsafe.Add(a, uint32(aS+44)))
	aX = base.B2i32(O != cp)
	P = as
	aY = O
	Q = aS
	goto am
an:
	if aX == 0 {
		goto as
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[16]))
	if a1 != 0 {
		at = a1
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a2
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	if a4 == a3 {
		at = a3
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	at = cs
h:
	au = at
	goto ao
as:
	aZ = Q + 48
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cr + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(N))) = a0
	goto e
ap:
	m.StepsLeft = b - 1
	Fn7437(m, au, Q, N)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ar
	}
	goto e
aq:
	m.G0 = P + 16
	goto f
H:
	cH = *(*int32)(unsafe.Add(a, _consts[16]))
	if cH == 0 {
	}
	a8 = d + 12
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	S = cI
	t = a8
	goto I
J:
	m.StepsLeft = b - 1
	Fn3086(m, S, 4245, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		i = c
		j = S
		k = d
		l = t
		n = h
		o = 2
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a9 = cM + 60
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	av = cN - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = av
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba&20351 != 0 {
		goto at
	}
	bb = ba
au:
	if bb&96 != 0 {
		goto av
	}
aw:
	bc = *(*int32)(unsafe.Add(a, _consts[16]))
	if bc != 0 {
		af = bc
		ag = av
		ah = t
		ai = h
		goto b
	}
	bd = g + 4
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	cT = *(*int32)(unsafe.Add(a, uint32(T+184)))
	cU = *(*int32)(unsafe.Add(a, uint32(T+44)))
	if cT == cU {
	}
	aw = T + 48
	cV = *(*int32)(unsafe.Add(a, uint32(aw)))
	be = cV - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = be
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	cW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cW == 0 {
		goto ax
	}
ay:
	af = bd
	ag = av
	ah = t
	ai = h
	goto b
at:
	cO = 18656000
	cP = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = cP - 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = cQ
	goto au
av:
	cR = 18655996
	cS = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = cS - 1
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(T+44))) = 0
	goto ay
N:
	bh = *(*int32)(unsafe.Add(a, uint32(d+8)))
	U = base.B2i32(bh == 0)
	V = bh
	goto O
P:
	if U != 0 {
		ad = c
		bw = U
		aD = V
		aE = h
		goto V
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(V+8)))
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax
	ay = ax
	u = cZ
	v = ax
	goto Q
R:
	W = 0
	c1 = m.G1
	if c1 == 2 {
		goto az
	}
	f = u
	w = 18012304
	E = W
	bi = W
aA:
	da = m.G1
	if da == 2 {
		goto aB
	}
	az = W
aC:
	dh = m.G1
	if dh != 0 {
		goto aD
	}
	x = base.B2i32(f == 0)
aE:
	di = m.G1
	if di == 0 {
		goto aF
	}
	bl = W
	Y = E
	Z = x
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
aI:
	dl = m.G1
	bn = 0
	if base.B2i32(dl == bn)|base.B2i32(az == bn) != 0 {
		goto aJ
	}
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
aM:
	do = m.G1
	if do == 0 {
		goto aN
	}
	aa = Y
	ab = Z
d:
	dq = m.G1
	if dq == 0 {
		goto aO
	}
	aB = w
aP:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(az == 1) != 0 {
		goto aQ
	}
aR:
	du = m.G1
	if du == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dE = m.G1
	if dE == 1 {
		i = c
		j = ay
		k = d
		l = u
		n = v
		o = 3
		goto a
	}
	F = bv
	goto S
az:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 16
	c5 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(X)))
	c7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	f = c6
	w = c7
	E = c9
	bi = c8
	goto aA
j:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bu
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bs
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bv = 0
	goto i
aB:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	az = dg
	goto aC
aD:
	x = bi
	goto aE
aF:
	if x != 0 {
		aa = E
		ab = x
		goto d
	}
	if f&3 != 0 {
		aa = E
		ab = x
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if dj&31 != 12 {
		aa = E
		ab = x
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bk = bj & -2
	bl = bk
	Y = bj
	Z = bk
	goto aG
aH:
	aA = bl
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == aA {
		goto aM
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aA+52)))
	if bm != 0 {
		aA = bm
		goto aT
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2371(m, Z, w)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		br = w
		bs = Y
		bt = Z
		bu = 0
		goto j
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bo = f + 20
	if Y&1 != 0 {
		goto aU
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = dp
aV:
	bv = bp
	goto i
aU:
	bp = bo
	goto aV
aO:
	dr = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = dr
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2372(m, f, aB)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dt = m.G1
	if dt == bq {
		br = aB
		bs = aa
		bt = ab
		bu = bq
		goto j
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	dG = Fn7451(m, v, F, 4244, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		i = c
		j = F
		k = d
		l = u
		n = v
		o = 4
		goto a
	}
	aC = dG
	goto U
W:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bx
	ae = bx
	goto X
Y:
	m.StepsLeft = b - 1
	dL = Fn7451(m, ae, 0, 4244, ad)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		i = ad
		j = ae
		k = d
		l = aD
		n = aE
		o = 5
		goto a
	}
	by = dL
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(d+4))) = 0
	m.G0 = g + 16
	m.StepsLeft = b
	return 10
ab:
	m.StepsLeft = b - 1
	Fn2372(m, G, 16787214)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = G
		j = aj
		k = ak
		l = al
		n = am
		o = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bk, bl, bm, bn, bo, d, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, c, u, o, aK, aL, aM, aN, aO, aP, aQ, bz, bA, bB, bC, bD int32
	var bE, bF, O, bG, bH, P, aR, v, Q, aS, R, aT, af, bI, aU, bJ int32
	var ag, aV, aW, w, x, y, ah, ai, g, S, p, bK, T, U, aX, aY int32
	var k, z, h, q, i, bL, bM, aZ, aj, V, ak, a0, a1, bN, W, A int32
	var X, bO, a2, bP, bQ, al, bR, Y, a3, am, an, bS, a4, a5, a6, a7 int32
	var ao, l, r, B, C, Z, s, bT, D, bU, aa, a8, a9, E, j, n int32
	var t, bV, bW, ba, ap, ab, aq, bb, bc, bX, ac, ad, F, bY, bZ, bd int32
	var b0, ar, b1, as, at, au, ae, b2, av, aw, ax, ay, az, aA, b3, G int32
	var H, I, J, K, L, N, b4, be, b5, b6, b7, b8, b9, ca, cb, bf int32
	var cc, cd, ce, cf, cg, ch, ci, bg, cj, ck, aB, cl, bh, bi, cm, cn int32
	var co, cp, cq, cr, cs, ct, bj, cu, cv, cw, cx, cy, cz, cA, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, cB, cC, cD, cE, cF, cG, e, cH, cI, cJ int32
	_ = cm
	f = 0
	bk = m.G1
	if bk == 2 {
		goto e
	}
	c = l0
	u = l1
	o = l2
	aK = f
	aL = f
	aM = f
	aN = f
	aO = f
	aP = f
	aQ = f
f:
	bz = m.G1
	if bz == 2 {
		goto g
	}
	O = f
h:
	bG = m.G1
	if bG == 0 {
		goto i
	}
	w = u
	x = aK
	y = aL
	ah = aM
	ai = aN
	g = aO
	S = aP
	p = aQ
j:
	bK = m.G1
	if bK == 0 {
		goto k
	}
	k = w
	z = o
	h = y
	q = ah
	i = ai
l:
	bL = m.G1
	if bL == 0 {
		goto m
	}
	W = z
	A = x
	X = p
n:
	bO = m.G1
	a2 = 0
	if base.B2i32(bO == a2)|base.B2i32(O == a2) != 0 {
		goto o
	}
	al = k
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
r:
	Y = al
	a3 = W
	am = A
	an = X
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	a6 = Y
	a7 = a3
u:
	ao = a6
	l = a7
	r = am
	B = h
	C = q
	Z = i
	s = an
c:
	bT = m.G1
	if bT != 0 {
		goto v
	}
	D = base.B2i32(g == 0)
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	E = D
	j = B
	n = C
	t = Z
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	ac = E
	ad = l
	F = r
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(O == 1) != 0 {
		goto B
	}
	ar = n
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
E:
	as = ac
	at = ad
	au = F
	ae = ar
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
H:
	av = as
	aw = at
	ax = au
	ay = j
	az = ae
	aA = t
d:
	b3 = m.G1
	if b3 == 0 {
		goto I
	}
	G = av
	H = aw
	I = ax
	J = ay
	K = az
	L = aA
	N = s
a:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(O == 2) != 0 {
		goto J
	}
K:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	m.StepsLeft = b
	return
e:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 40
	bo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bp
	u = by
	o = bq
	aK = br
	aL = bs
	aM = bt
	aN = bu
	aO = bv
	aP = bw
	aQ = bx
	goto f
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aJ
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aI
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 40
	m.StepsLeft = b
	return
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	O = bF
	goto h
i:
	bH = m.G0
	P = bH - 16
	m.G0 = P
	aR = u >> 31
	v = aR ^ u - aR
	Q = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 10
	R = base.I32_div_u_s(v, aS)
	aT = v - R*aS | 48
	*(*uint8)(unsafe.Add(a, uint32(P-Q&255+15))) = uint8(aT)
	af = Q + 1
	bI = base.B2i32(9 < uint32(v))
	if 9 < uint32(v) {
		v = R
		Q = af
		goto M
	}
	if u < 0 {
		goto N
	}
	ag = af
	aV = R
O:
	aW = ag & 255
	w = base.B2i32(uint32(o) <= uint32(aW))
	x = R
	y = ag
	ah = bI
	ai = aV
	g = aW
	S = P
	p = aT
	goto j
N:
	aU = P + 5
	bJ = 45
	*(*uint8)(unsafe.Add(a, uint32(aU-af&255+10))) = uint8(bJ)
	ag = Q + 2
	aV = aU
	goto O
k:
	if w != 0 {
		ao = w
		l = o
		r = x
		B = y
		C = ah
		Z = ai
		s = p
		goto c
	}
	T = (o - y) & 255
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(U^-1) < uint32(T) {
		G = w
		H = o
		I = x
		J = y
		K = U
		L = T
		N = p
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aY = U + T
	k = aX
	z = base.B2i32(uint32(aX) < uint32(aY))
	h = aY
	q = U
	i = T
	goto l
m:
	if z == 0 {
		goto P
	}
	aZ = 1
	if uint32(k) <= uint32(aZ) {
		goto Q
	}
	aj = k
R:
	if 2 <= uint32(h) {
		goto S
	}
	a0 = aj
T:
	a1 = c + 8
	bN = *(*int32)(unsafe.Add(a, uint32(a1)))
	W = a1
	A = a0
	X = bN
	goto n
P:
	bM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Y = bM
	a3 = z
	am = x
	an = p
	goto s
Q:
	aj = aZ
	goto R
S:
	V = aj
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V < 0 {
		G = k
		H = z
		I = V
		J = h
		K = q
		L = i
		N = p
		goto a
	}
	ak = V << 1
	if uint32(ak) < uint32(h) {
		V = ak
		goto U
	}
	a0 = ak
	goto T
o:
	m.StepsLeft = b - 1
	bP = Fn2962(m, X, A, k)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aC = k
		aD = W
		aE = A
		aF = h
		aG = q
		aH = i
		aI = X
		aJ = 0
		goto b
	}
	al = bP
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = A
	*(*int32)(unsafe.Add(a, uint32(W))) = al
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	a4 = base.B2i32(i == 0)
	if i == 0 {
		ao = Y
		l = a4
		r = am
		B = h
		C = q
		Z = i
		s = an
		goto c
	}
	a5 = Y + q
	base.MemoryFill(m, a5, int32(32), i)
	a6 = a5
	a7 = a4
	goto u
v:
	D = ao
	goto w
x:
	if D != 0 {
		av = D
		aw = l
		ax = r
		ay = B
		az = C
		aA = Z
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aa^-1) < uint32(g) {
		G = D
		H = l
		I = r
		J = B
		K = C
		L = aa
		N = s
		goto a
	}
	a8 = aa + g
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = base.B2i32(uint32(a9) < uint32(a8))
	j = a8
	n = a9
	t = aa
	goto y
z:
	if E == 0 {
		goto V
	}
	ba = 1
	if uint32(n) <= uint32(ba) {
		goto W
	}
	ap = n
X:
	if 2 <= uint32(j) {
		goto Y
	}
	bb = ap
Z:
	bc = c + 8
	bX = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bc
	ad = bX
	F = bb
	goto A
V:
	bW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	as = E
	at = l
	au = r
	ae = bW
	goto F
W:
	ap = ba
	goto X
Y:
	ab = ap
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab < 0 {
		G = E
		H = l
		I = ab
		J = j
		K = n
		L = t
		N = s
		goto a
	}
	aq = ab << 1
	if uint32(aq) < uint32(j) {
		ab = aq
		goto aa
	}
	bb = aq
	goto Z
B:
	m.StepsLeft = b - 1
	bZ = Fn2962(m, ad, F, n)
	a = m.M
	b = m.StepsLeft
	bd = 1
	b0 = m.G1
	if b0 == bd {
		aC = ac
		aD = ad
		aE = F
		aF = j
		aG = n
		aH = t
		aI = s
		aJ = bd
		goto b
	}
	ar = bZ
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = F
	*(*int32)(unsafe.Add(a, uint32(ac))) = ar
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if g == 0 {
		av = as
		aw = at
		ax = au
		ay = j
		az = ae
		aA = t
		goto d
	}
	base.MemoryCopy(m, ae+t, S-g+16, g)
	goto H
I:
	m.G0 = S + 16
	m.StepsLeft = b
	return
J:
	be = 0
	b5 = m.G1
	if b5 == 2 {
		goto ab
	}
	bf = be
ac:
	cc = m.G1
	if cc == 2 {
		goto ad
	}
	bg = be
ae:
	cj = m.G1
	if cj == 0 {
		goto af
	}
	aB = bf
ag:
	cl = m.G1
	bh = 0
	if base.B2i32(cl == bh)|base.B2i32(bg == bh) != 0 {
		goto ah
	}
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
ak:
	cz = m.G1
	if cz == 1 {
		aC = G
		aD = H
		aE = I
		aF = J
		aG = K
		aH = L
		aI = N
		aJ = 2
		goto b
	}
	goto K
ab:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	bf = cb
	goto ac
al:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + bj
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aB
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + bj
	goto ak
ad:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	bg = ci
	goto ae
af:
	ck = *(*int32)(unsafe.Add(a, _consts[35]))
	aB = ck
	goto ag
ah:
	bi = 1
	m.StepsLeft = b - 1
	cm = Fn8174(m, 16965872, 33, bi, aB)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == bi {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7862(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aV, aW, aX, aY, aZ, i, a0, a1, a2, a3, a4, a5, a6, a7, j int32
	var o, V, W, X, Y, Z, aa, a8, a9, ba, bb, bc, bd, be, B, bf int32
	var bg, ab, bh, C, c, D, bi, ac, q, E, u, bj, ad, bk, ae, bl int32
	var af, F, v, G, H, I, w, J, bm, ag, x, ah, e, ai, r, f int32
	var bn, aj, k, s, bo, ak, al, am, an, y, bp, ao, bq, br, bs, ap int32
	var h, g, d, bt, z, aq, ar, as, at, K, au, av, aw, ax, bu, ay int32
	var L, p, bv, bw, az, aA, aB, aC, bx, N, aD, A, t, aE, O, aF int32
	var by, aG, P, aH, Q, R, aI, S, T, U, bz, aJ, bA, bB, bC, aK int32
	var bD, aL, aM, aN, aO, aP, aQ, aR, aS, bE, bF, bG, bH, bI, bJ, l int32
	var bK, bL, bM int32
	var bN, aT, aU, bO, bP int64
	_ = bw
	n = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	j = l0
	o = l1
	V = n
	W = n
	X = n
	Y = n
	Z = n
	aa = n
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	B = n
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	C = V
	c = W
	D = Y
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	G = C
	H = X
	I = D
	w = Z
	J = aa
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	ag = G
	x = w
n:
	ah = o
	e = ag
	ai = H
	r = I
	f = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = m.G1
	if bn == 0 {
		goto p
	}
	k = ah
	s = ai
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	y = f
s:
	bp = m.G1
	ao = 0
	if base.B2i32(bp == ao)|base.B2i32(B == ao) != 0 {
		goto t
	}
u:
	br = m.G1
	if br == 0 {
		goto v
	}
	ap = y
w:
	h = k
	g = e
	d = ap
a:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	ar = h
	as = r
y:
	at = ar
	K = g
	au = s
	av = as
	aw = x
	ax = d
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	L = at
	p = av
B:
	bv = m.G1
	if bv == 0 {
		goto C
	}
	Q = j
	R = L
	aI = au
	S = p
	T = aw
	U = ax
D:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(B == 1) != 0 {
		goto E
	}
b:
	bB = m.G1
	if bB == 0 {
		goto F
	}
G:
	aK = K
H:
	bD = m.G1
	if bD == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 32
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	j = a0
	o = a1
	V = a2
	W = a3
	X = a7
	Y = a4
	Z = a5
	aa = a6
	goto f
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aS
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aO
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 32
	m.StepsLeft = b
	return 0
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	B = be
	goto h
i:
	bg = m.G0
	ab = bg - 48
	m.G0 = ab
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	C = 0
	c = ab
	D = base.B2i32(bh != 146)
	goto j
k:
	if D != 0 {
		aK = C
		goto H
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(o+4)))
	E = q + 1
	u = *(*int32)(unsafe.Add(a, uint32(o+8)))
	bj = base.B2i32(u-q < 2)
	if u-q < 2 {
		F = bj
		v = E
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bk = base.B2i32(ad != 13)
	if ad != 13 {
		F = bk
		v = E
		goto d
	}
	ae = q + 2
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if bl == 10 {
		goto J
	}
	af = E
K:
	F = ae
	v = af
d:
	G = ac
	H = F
	I = v
	w = base.B2i32(uint32(u) <= uint32(v))
	J = u
	goto l
J:
	af = ae
	goto K
m:
	if w != 0 {
		at = o
		K = G
		au = H
		av = I
		aw = w
		ax = J
		goto z
	}
	ag = 0
	x = o + 8
	goto n
p:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	k = aj
	s = aj - 101
	goto q
r:
	switch s {
	case 0:
		goto L
	default:
	case 4:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	case 14:
		goto Q
	case 16:
		goto R
	case 19:
		goto S
	}
	y = c + 32
	goto s
R:
	an = e & -961
	h = an
	g = an | 512
	d = f
	goto a
Q:
	am = e & -961
	h = am
	g = am | 256
	d = f
	goto a
O:
	al = e & -961
	h = al
	g = al | 128
	d = f
	goto a
L:
	ak = e & -961
	h = ak
	g = ak | 64
	d = f
	goto a
P:
	h = k
	g = e | 32
	d = f
	goto a
S:
	h = k
	g = e | 8
	d = f
	goto a
N:
	h = k
	g = e | 16
	d = f
	goto a
M:
	h = k
	g = e | 4
	d = f
	goto a
t:
	m.StepsLeft = b - 1
	Fn7549(m, y, k)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		aL = j
		aM = k
		aN = e
		aO = s
		aP = r
		aQ = x
		aR = y
		aS = 0
		goto c
	}
	goto u
v:
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = bs
	goto w
x:
	z = r + 1
	aq = base.B2i32(uint32(z) < uint32(d))
	if uint32(z) < uint32(d) {
		ah = aq
		e = g
		ai = s
		r = z
		f = d
		goto o
	}
	ar = aq
	as = z
	goto y
A:
	ay = *(*int32)(unsafe.Add(a, uint32(c+32)))
	L = base.B2i32(ay == 0)
	p = ay
	goto B
C:
	if L != 0 {
		goto b
	}
	bw = base.B2i32(p == 1)
	if p == 1 {
		goto T
	}
	az = 7
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	if p == 1 {
		goto V
	}
	aA = 16801011
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j+172)))
	aC = *(*int32)(unsafe.Add(a, uint32(j+188)))
	bx = *(*int32)(unsafe.Add(a, uint32(j+192)))
	N = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aD = 0
	A = N
	t = p
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) < 8 {
		goto Y
	}
	aE = 8
	bN = *(*int64)(unsafe.Add(a, uint32(A)))
	aT = bN ^ base.I64_extend_i32_u(aD)*72340172838076673
	aU = -9187201950435737472
	if (72340172838076672-aT|aT)&aU == aU {
		A = A + aE
		t = t - aE
		goto X
	}
Z:
	O = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = O + A
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if by == aD {
		P = aF
		goto ab
	}
	aG = O + 1
	if t != aG {
		O = aG
		goto aa
	}
ac:
	P = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	if P != 0 {
		goto ad
	}
	aH = p
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	bO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bP
	Q = j + 276
	R = j + 4
	aI = aB
	S = aC - aB
	T = bx - aC
	U = c + 8
	goto D
T:
	az = 6
	goto U
V:
	aA = 16826874
	goto W
Y:
	if t == 0 {
		goto ac
	}
	goto Z
ad:
	aH = P - N
	goto ae
E:
	m.StepsLeft = b - 1
	Fn7583(m, R, Q, S, T, 256, U, c)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bA = m.G1
	if bA == aJ {
		aL = Q
		aM = R
		aN = K
		aO = aI
		aP = S
		aQ = T
		aR = U
		aS = aJ
		goto c
	}
	goto b
F:
	bC = *(*int32)(unsafe.Add(a, uint32(c+40)))
	m.StepsLeft = b - 1
	Fn2967(m, bC)
	a = m.M
	b = m.StepsLeft
	goto G
I:
	m.G0 = c + 48
	m.StepsLeft = b
	return aK & 65535
}
func Fn7993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, j, y, k, L, N, O, P, Q, R, S, T, aT, aU, aV int32
	var aW, aX, aY, aZ, z, a0, a1, U, A, c, e, a2, V, B, C, D int32
	var p, W, l, E, a3, a4, r, a5, X, a6, a7, n, a8, a9, Y, F int32
	var Z, ba, s, d, t, bb, aa, bc, bd, ab, be, ac, ad, bf, G, bg int32
	var bh, ae, bi, u, bj, bk, af, bl, bm, ag, bn, bo, ah, bp, bq, ai int32
	var br, bs, aj, bt, bu, ak, H, bv, bw, al, bx, am, an, v, by, ao int32
	var ap, aq, ar, I, o, J, q, as, K, at, au, w, x, av, aw, bz int32
	var ax, bA, bB, ay, h, bC, az, aA, aB, aC, bD, bE, bF, bG, bH, bI int32
	var g, bJ, bK, bL int32
	i = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	j = l0
	y = l1
	k = l2
	L = i
	N = i
	O = i
	P = i
	Q = i
	R = i
	S = i
	T = i
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	z = i
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	A = N
	c = O
	e = S
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	V = A
	B = P
	C = Q
	D = R
l:
	p = y
	W = L
	l = V
	E = T
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	r = W
o:
	a5 = m.G1
	X = 0
	if base.B2i32(a5 == X)|base.B2i32(z == X) != 0 {
		goto p
	}
	n = r
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	s = n
	d = l
	t = E
s:
	bb = m.G1
	aa = 0
	if t&base.B2i32(bb == aa) == aa {
		goto t
	}
	ad = s
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	ay = e
y:
	h = ay
a:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 44
	aH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aI
	y = aS
	k = aJ
	L = aK
	N = aL
	O = aM
	P = aN
	Q = aO
	R = aP
	S = aQ
	T = aR
	goto f
c:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aC
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aB
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 44
	m.StepsLeft = b
	return 0
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	z = aZ
	goto h
i:
	a1 = m.G0
	U = a1 - 48
	m.G0 = U
	A = base.B2i32(uint32(k) <= uint32(y))
	c = U
	e = -223
	goto j
k:
	if A != 0 {
		h = e
		goto a
	}
	V = 0
	B = j + 20
	C = j + 12
	D = j + 8
	goto l
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	r = a4
	goto o
p:
	m.StepsLeft = b - 1
	a6 = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, k, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		az = r
		aA = l
		aB = E
		aC = 0
		goto c
	}
	n = a6
	goto q
r:
	switch n - 32 {
	case 0, 13:
		F = l
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto A
	default:
	}
	if n == 95 {
		F = l
		goto d
	}
A:
	if 127 < uint32(n) {
		h = e
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(a9)
	Y = l + 1
	if 45 < Y {
		h = e
		goto a
	}
	F = Y
d:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	s = Z
	d = F
	t = base.B2i32(Z == ba)
	goto s
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(z == 1) != 0 {
		goto B
	}
	ac = s
C:
	ad = ac
	goto u
B:
	m.StepsLeft = b - 1
	bd = Fn5456(m, p, k, j)
	a = m.M
	b = m.StepsLeft
	ab = 1
	be = m.G1
	if be == ab {
		az = s
		aA = d
		aB = t
		aC = ab
		goto c
	}
	ac = bd
	goto C
v:
	G = p + ad
	bg = base.B2i32(uint32(G) < uint32(k))
	if uint32(G) < uint32(k) {
		p = G
		W = bg
		l = d
		E = t
		goto m
	}
	goto w
x:
	ae = d + c
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bi)
	u = d - 1
	if 44 < uint32(u) {
		h = e
		goto a
	}
	switch u {
	case 0:
		ak = d
		goto D
	case 1:
		aj = d
		goto E
	case 2, 3:
		ai = d
		goto F
	case 4:
		ah = d
		goto G
	case 5, 6, 7, 8, 9, 10:
		ag = d
		goto H
	case 11, 12, 13, 14:
		af = d
		goto I
	default:
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[91]))))
	af = d + bk
I:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[91]))))
	ag = bm + af
H:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[91]))))
	ah = ag + bo
G:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[91]))))
	ai = ah + bq
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[91]))))
	aj = ai + bs
E:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[92]))))
	ak = bu + aj
D:
	H = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae-H))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<(uint(H)%32))+uint32(_consts[91]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(H)%32))+uint32(_consts[92]))))
	am = bw + (bx + ak)
	if 7474 < uint32(am) {
		h = e
		goto a
	}
	an = am << 2
	v = int32(*(*int16)(unsafe.Add(a, uint32(an)+uint32(_consts[93]))))
	if v < 0 {
		h = e
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[94]))))
	if by != al {
		h = e
		goto a
	}
	ao = c | 1
	ap = v + 18443965
	if u == 0 {
		goto J
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if aq == 0 {
		goto K
	}
	ar = 1
	I = ao + ar
	o = ap
	J = u - ar
	q = aq
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if q != as {
		w = o
		x = q
		goto b
	}
	if as == 0 {
		w = o
		x = q
		goto b
	}
	if J == 0 {
		w = o
		x = q
		goto b
	}
	K = 1
	at = o + K
	au = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if au != 0 {
		I = I + K
		o = at
		J = J - K
		q = au
		goto L
	}
	w = at
	x = 0
b:
	av = w
	aw = x
M:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ax = aw - bz
N:
	if ax != 0 {
		h = e
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v+18443964+d))))
	if bA != 0 {
		h = e
		goto a
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(an)+uint32(_consts[95]))))
	ay = bB
	goto y
J:
	ax = 0
	goto N
K:
	av = ap
	aw = 0
	goto M
z:
	m.G0 = c + 48
	m.StepsLeft = b
	return h
}
func Fn8085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aP, aQ, aR, aS, aT, f, aU, aV, aW, aX, aY, g, K, ad, ae int32
	var t, aZ, a0, a1, a2, a3, a4, a5, u, a6, a7, af, v, h, a8, i int32
	var a9, ag, ah, ba, bb, L, bc, w, ai, bd, be, x, y, bf, aj, bg int32
	var bh, bi, bj, bk, j, bl, bm, bn, bo, bp, z, A, B, N, ak, bq int32
	var br, bs, bt, bu, bv, bw, O, bx, by, P, C, D, bz, E, bA, al int32
	var am, bB, bC, Q, bD, R, bE, bF, an, bG, ao, ap, bH, aq, ar, bI int32
	var bJ, bK, bL, bM, bN, k, bO, bP, bQ, as, at, bR, au, F, av, aw int32
	var bS, ax, S, T, bT, bU, G, bV, bW, bX, bY, bZ, b0, l, b1, b2 int32
	var b3, b4, b5, n, ay, o, H, e, b6, b7, b8, b9, ca, cb, cc, U int32
	var cd, ce, az, aA, d, cf, cg, aB, I, ch, aC, aD, ci, cj, p, ck int32
	var V, q, W, cl, cm, aE, cn, X, co, cp, J, cq, aF, Y, cr, aG int32
	var aH, aI, cs, ct, cu, cv, cw, cx, r, cy, cz, cA, aJ, cB, aK, aL int32
	var cC, Z, aa, ab, ac, cD, cE, cF, cG, cH, cI, s, cJ, cK, cL int32
	var aM, aN, aO, cM int64
	c = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	g = l0
	K = l1
	ad = c
	ae = c
	t = c
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	u = c
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	v = ad
	h = ae
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	i = v
o:
	a9 = m.G1
	ag = 0
	if base.B2i32(a9 == ag)|base.B2i32(u == ag) != 0 {
		goto p
	}
	L = g
q:
	bc = m.G1
	if bc == 0 {
		F = L
		av = i
		aw = t
		goto r
	}
	w = L
	ai = i
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	x = ai
	y = t
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(u == 1) != 0 {
		goto v
	}
	au = w
w:
	F = au
	av = x
	aw = y
r:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	S = av
	T = aw
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	G = S
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(u == 2) != 0 {
		goto B
	}
	aK = G
C:
	aL = aK
D:
	cC = m.G1
	if cC == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aU
	K = aY
	ad = aV
	ae = aW
	t = aX
	goto i
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = ac
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ab
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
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
	u = a5
	goto k
l:
	a7 = m.G0
	af = a7 - 16
	m.G0 = af
	v = 0
	h = af
	goto m
n:
	if v != 0 {
		w = g
		ai = v
		goto s
	}
	i = h + 12
	goto o
p:
	ah = 1
	m.StepsLeft = b - 1
	ba = Fn8078(m, g, i, 18818324, 18818328, ah)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == ah {
		Z = g
		aa = i
		ab = t
		ac = 0
		goto a
	}
	L = ba
	goto q
t:
	be = *(*int32)(unsafe.Add(a, _consts[96]))
	x = h + 12
	y = be
	goto u
v:
	aj = 0
	bg = m.G1
	if bg == 2 {
		goto F
	}
	z = w
	A = x
	B = 18818324
	N = y
	ak = aj
G:
	bq = m.G1
	if bq == 2 {
		goto H
	}
	O = aj
I:
	bx = m.G1
	if bx == 0 {
		goto J
	}
	C = N
	D = ak
K:
	bz = m.G1
	if bz == 0 {
		goto L
	}
	E = C
M:
	bA = m.G1
	al = 0
	if base.B2i32(bA == al)|base.B2i32(O == al) != 0 {
		goto N
	}
	Q = E
O:
	bD = m.G1
	if bD == 0 {
		ap = Q
		goto P
	}
	R = Q
Q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(O == 1) != 0 {
		goto R
	}
	ao = R
S:
	ap = ao
P:
	bH = m.G1
	if bH == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 1
	bR = m.G1
	if bR == at {
		Z = w
		aa = x
		ab = y
		ac = at
		goto a
	}
	au = as
	goto w
F:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = bl
	A = bp
	B = bm
	N = bn
	ak = bo
	goto G
d:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	as = 0
	goto c
H:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	O = bw
	goto I
J:
	by = m.G0
	P = by - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	C = 0
	D = P
	goto K
L:
	if C != 0 {
		R = C
		goto Q
	}
	E = D + 12
	goto M
N:
	am = 0
	m.StepsLeft = b - 1
	bB = Fn8078(m, z, A, B, E, am)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aq = E
		ar = am
		goto d
	}
	Q = bB
	goto O
R:
	m.StepsLeft = b - 1
	bF = Fn8096(m, z, A, B)
	a = m.M
	b = m.StepsLeft
	an = 1
	bG = m.G1
	if bG == an {
		aq = R
		ar = an
		goto d
	}
	ao = bF
	goto S
T:
	m.G0 = D + 16
	as = ap
	goto c
x:
	ax = -1
	S = ax
	T = base.B2i32(F != ax)
	goto y
z:
	if T != 0 {
		bU = *(*int32)(unsafe.Add(a, _consts[98]))
		G = bU
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 44
	aL = S
	goto D
B:
	bW = m.G1
	if bW == 2 {
		goto U
	}
	n = c
	ay = c
	o = F
	H = G
	e = K
V:
	b6 = m.G1
	if b6 == 2 {
		goto W
	}
	U = c
X:
	cd = m.G1
	if cd == 0 {
		goto Y
	}
	aA = 0
	d = ay
Z:
	cf = m.G1
	if cf == 0 {
		goto aa
	}
	I = n
ab:
	ch = m.G1
	aC = 0
	if base.B2i32(ch == aC)|base.B2i32(U == aC) != 0 {
		goto ac
	}
	p = I
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
	q = p
	W = H
af:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(U == 1) != 0 {
		goto ag
	}
	X = o
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
aj:
	J = q
b:
	cq = m.G1
	if cq != 0 {
		goto ak
	}
	aF = -1
al:
	Y = aF
e:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cB = m.G1
	if cB == 1 {
		Z = F
		aa = G
		ab = T
		ac = 2
		goto a
	}
	aK = aJ
	goto C
U:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = b4
	ay = b5
	o = b1
	H = b2
	e = b3
	goto V
g:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aI
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	aJ = 0
	goto f
W:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	U = cc
	goto X
Y:
	ce = m.G0
	az = ce - 96
	m.G0 = az
	aA = base.B2i32(7 < uint32(e))
	d = az
	goto Z
aa:
	if aA == 0 {
		goto an
	}
	aB = n
ao:
	*(*int32)(unsafe.Add(a, _consts[97])) = 28
	J = aB
	goto b
ap:
	I = d + 32
	goto ab
an:
	cg = base.B2i32(n == 0)
	if n == 0 {
		goto ap
	}
	aB = cg
	goto ao
ac:
	aD = 1
	m.StepsLeft = b - 1
	ci = Fn8065(m, o, aD, H, I)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == aD {
		aG = I
		aH = H
		aI = 0
		goto g
	}
	p = ci
	goto ad
ae:
	if p != 0 {
		goto aq
	}
	V = 0
	if e == V {
		Y = V
		goto e
	}
	q = V
	W = d + 8
	goto af
aq:
	*(*int32)(unsafe.Add(a, _consts[97])) = p
	J = p
	goto b
ag:
	m.StepsLeft = b - 1
	cm = Fn8060(m, o, W)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cn = m.G1
	if cn == aE {
		aG = q
		aH = W
		aI = aE
		goto g
	}
	X = cm
	goto ah
ai:
	if X != 0 {
		goto ar
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if cp == 3 {
		goto as
	}
	aM = 2
at:
	if 4 <= uint32(e) {
		goto au
	}
	aN = 0
av:
	aO = base.I64_extend_i32_u(e<<5&64) | aN
	cM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if aO == cM&aO {
		Y = q
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 2
	goto aj
ar:
	*(*int32)(unsafe.Add(a, _consts[97])) = X
	J = q
	goto b
as:
	aM = 16384
	goto at
au:
	aN = aM
	goto av
ak:
	aF = J
	goto al
am:
	m.G0 = d + 96
	aJ = Y
	goto f
E:
	m.G0 = h + 16
	m.StepsLeft = b
	return aL
}
