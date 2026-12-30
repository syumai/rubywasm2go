package p112

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p102"
	"math"
	"unsafe"
)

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
	cn = Fn8587(m, cm)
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
	cG = Fn4745(m, w, K)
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
	cM = Fn4745(m, B, ai)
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
	Fn8601(m, L, 0, 2)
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
	Q = 16949904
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
	ds = Fn7552(m, aE, Q, aD, bs)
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
	dL = Fn8587(m, dK)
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
	d5 = Fn4745(m, y, T)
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
	eb = Fn4745(m, E, aL)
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
	et = Fn358(m, e, A)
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
	ew = Fn436(m, F)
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
	ez = Fn357(m, Y, W, h)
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
	Fn8601(m, X, aS, aS)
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
	cn = Fn8587(m, cm)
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
	cG = Fn4745(m, w, K)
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
	cM = Fn4745(m, B, ai)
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
	Fn8601(m, L, 0, 2)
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
	Q = 16951158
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
	ds = Fn7552(m, aE, Q, aD, bs)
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
	dL = Fn8587(m, dK)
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
	d5 = Fn4745(m, y, T)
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
	eb = Fn4745(m, E, aL)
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
	et = Fn358(m, e, A)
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
	ez = Fn357(m, Y, W, h)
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
	Fn8601(m, X, aS, aS)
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
	cn = Fn8587(m, cm)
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
	cG = Fn4745(m, w, K)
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
	cM = Fn4745(m, B, ai)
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
	Fn8601(m, L, 0, 2)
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
	Q = 16949904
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
	ds = Fn7552(m, aE, Q, aD, bs)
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
	dL = Fn8587(m, dK)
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
	d5 = Fn4745(m, y, T)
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
	eb = Fn4745(m, E, aL)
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
	et = Fn358(m, e, A)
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
	ew = Fn440(m, F)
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
	ez = Fn357(m, Y, W, h)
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
	Fn8601(m, X, aS, aS)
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
func Fn247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cn = Fn8587(m, cm)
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
	cG = Fn4745(m, w, K)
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
	cM = Fn4745(m, B, ai)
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
	Fn8601(m, L, 0, 2)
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
	Q = 16951508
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
	ds = Fn7552(m, aE, Q, aD, bs)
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
	dL = Fn8587(m, dK)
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
	d5 = Fn4745(m, y, T)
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
	eb = Fn4745(m, E, aL)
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
	et = Fn358(m, e, A)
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
	ew = Fn441(m, F)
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
	ez = Fn357(m, Y, W, h)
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
	Fn8601(m, X, aS, aS)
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
func Fn249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cn = Fn8587(m, cm)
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
	cG = Fn4745(m, w, K)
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
	cM = Fn4745(m, B, ai)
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
	Fn8601(m, L, 0, 2)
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
	Q = 16916913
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
	ds = Fn7552(m, aE, Q, aD, bs)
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
	dL = Fn8587(m, dK)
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
	d5 = Fn4745(m, y, T)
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
	eb = Fn4745(m, E, aL)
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
	et = Fn358(m, e, A)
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
	ew = Fn444(m, F)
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
	ez = Fn357(m, Y, W, h)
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
	Fn8601(m, X, aS, aS)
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
func Fn251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cn = Fn8587(m, cm)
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
	cG = Fn4745(m, w, K)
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
	cM = Fn4745(m, B, ai)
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
	Fn8601(m, L, 0, 2)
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
	Q = 16949904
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
	ds = Fn7552(m, aE, Q, aD, bs)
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
	dL = Fn8587(m, dK)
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
	d5 = Fn4745(m, y, T)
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
	eb = Fn4745(m, E, aL)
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
	et = Fn358(m, e, A)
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
	ew = Fn445(m, F)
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
	ez = Fn357(m, Y, W, h)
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
	Fn8601(m, X, aS, aS)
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
func Fn545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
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
	ci = Fn4021(m, P, 18089328)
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
	co = Fn7974(m, a6, Q, A+12)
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
	cF = *(*int32)(unsafe.Add(a, _consts[2]))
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
	c2 = Fn4021(m, e, 18089328)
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
	c7 = Fn7977(m, h, C)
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
	da = Fn7969(m, 0)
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
	df = Fn7975(m, V, C, g)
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
	Fn4102(m, G)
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
	dP = Fn5926(m, ae, ag)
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
	dU = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = dU
	aj = i + 16
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16977281, aj)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = dZ
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3993(m, ak, 16977334, s)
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
	ef = Fn546(m, c, f)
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
	Fn542(m, c, f)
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
	eu = Fn531(m, c, aq)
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
func Fn694(m *base.Module, l0 int32) int32 {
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
	b4 = Fn6094(m, L, 11, 16923455, 3441)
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
	cA = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = cA
	goto aE
aF:
	aN = 0
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16848498, aN)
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
	c6 = Fn5031(m, A, A)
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
	Fn7564(m, n)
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
	Fn4103(m, n)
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
		ed = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn3993(m, U, 16848498, bb)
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
	Fn8088(m)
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
	ek = *(*int32)(unsafe.Add(a, _consts[4]))
	am = ek
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3993(m, am, 17969328, 0)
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
	eB = Fn5091(m, s)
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
	Fn697(m, e, W)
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
	eL = Fn9814(m, k, bh, u, v)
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
	eQ = Fn7565(m, aa, ab, C)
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
	eX = Fn9805(m, ac)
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
func Fn1607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bz, bA, bB, bC, bD, v, bE, bF, bG, bH, bI, c, ab, aL, aM int32
	var w, bJ, bK, bL, bM, bN, bO, bP, e, bQ, aN, ac, i, d, x, bR int32
	var bS, aO, aP, ad, f, g, bT, J, ae, af, bU, aQ, bV, bW, ag, bX int32
	var aR, bY, aS, ah, j, K, bZ, L, b0, b1, b2, b3, b4, ai, b5, b6 int32
	var b7, y, aT, aU, b8, b9, ca, cb, cc, cd, ce, z, cf, cg, aV, aW int32
	var h, aX, A, ch, ci, cj, aY, ck, cl, aj, cm, N, cn, B, co, cp int32
	var aZ, cq, O, cr, a0, cs, P, ct, cu, cv, ak, cw, al, cx, cy, cz int32
	var Q, R, S, cA, cB, cC, cD, cE, cF, am, cG, cH, cI, a1, a2, cJ int32
	var k, cK, cL, a3, a4, an, a5, l, ao, a6, ap, aq, ar, a7, a8, cM int32
	var cN, a9, T, as, ba, cO, cP, bb, at, au, bc, bd, be, cQ, av, cR int32
	var cS, cT, C, aw, D, cU, cV, U, cW, cX, cY, cZ, c0, V, c1, c2 int32
	var c3, c4, ax, bf, bg, ay, c5, c6, c7, c8, c9, da, db, az, dc, bh int32
	var dd, aA, W, de, df, X, dg, bi, bj, dh, di, E, dj, dk, dl, aB int32
	var aC, dm, dn, bk, do, bl, dp, bm, bn, bo, bp, dq, dr, ds, dt, du int32
	var dv, Y, dw, dx, dy, bq, dz, br, aD, dA, n, F, G, H, dB, dC int32
	var dD, aE, aF, aG, aH, aI, dE, dF, dG, dH, dI, dJ, dK, dL, Z, dM int32
	var dN, dO, dP, dQ, dR, dS, aJ, dT, bs, dU, dV, aa, dW, dX, bt, dY int32
	var bu, dZ, bv, bw, d0, d1, d2, d3, d4, bx, d5, d6, d7, d8, d9, by int32
	var ea, aK, eb, ec, ed, o, p, q, r, s, t, ee, ef, eg, eh, ei int32
	var ej, I, ek, el, em int32
	u = 0
	bz = m.G1
	if bz == 2 {
		goto o
	}
	c = l0
	ab = l1
	aL = u
	aM = u
	w = u
p:
	bJ = m.G1
	if bJ == 2 {
		goto q
	}
	e = u
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	i = ab
	d = aL
	x = aM
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	ad = i
	f = x
	g = w
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	af = ad
x:
	bU = m.G1
	aQ = 0
	if base.B2i32(bU == aQ)|base.B2i32(e == aQ) != 0 {
		goto y
	}
z:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	ag = af
B:
	bX = m.G1
	if bX == 0 {
		goto C
	}
	j = c
	K = ag
D:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	k = K
F:
	cK = m.G1
	if cK == 0 {
		goto G
	}
	D = j
H:
	cU = m.G1
	if cU|D != 0 {
		goto I
	}
	aD = 2
J:
	dA = m.G1
	if dA == 0 {
		goto K
	}
	n = aD
	F = k
	G = f
	H = g
d:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	dD = m.G1
	if dD == 0 {
		goto N
	}
	aE = n
	aF = F
	aG = d
	aH = G
	aI = H
O:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	aK = aE
Q:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	ed = m.G1
	if ed == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bE
	ab = bI
	aL = bF
	aM = bG
	w = bH
	goto p
a:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = t
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = s
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 20
	m.StepsLeft = b
	return 0
q:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	e = bP
	goto r
s:
	aN = m.G0
	ac = aN - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ab
	i = base.B2i32(c == 0)
	d = ac
	x = aN
	goto t
u:
	if i != 0 {
		n = c
		F = i
		G = x
		H = w
		goto d
	}
	if c&3 != 0 {
		n = c
		F = i
		G = x
		H = w
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS&31 != 12 {
		n = c
		F = i
		G = x
		H = w
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = aO & -2
	ad = aP
	f = aP
	g = aO
	goto v
w:
	J = ad
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17925172 {
		ag = J
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if ae != 0 {
		J = ae
		goto U
	}
	af = ae
	goto x
y:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17925172)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		o = c
		p = af
		q = d
		r = f
		s = g
		t = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aR = c + 20
	if g&1 != 0 {
		goto V
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = bY
W:
	ah = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ah == 0 {
		aE = ah
		aF = ag
		aG = d
		aH = f
		aI = g
		goto O
	}
	j = ah
	K = d + 12
	goto D
V:
	aS = aR
	goto W
E:
	L = 0
	b0 = m.G1
	if b0 == 2 {
		goto X
	}
	y = K
	aT = L
	aU = L
Y:
	b8 = m.G1
	if b8 == 2 {
		goto Z
	}
	z = L
aa:
	cf = m.G1
	if cf == 0 {
		goto ab
	}
	h = aT
	aX = L
	A = aU
ac:
	ch = m.G1
	if ch == 0 {
		goto ad
	}
ae:
	cj = m.G1
	aY = 0
	if base.B2i32(cj == aY)|base.B2i32(z == aY) != 0 {
		goto af
	}
	aj = h
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
ai:
	N = aj
aj:
	cn = m.G1
	if cn != 0 {
		goto ak
	}
	B = A + 12
al:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(z == 1) != 0 {
		goto am
	}
	O = N
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	P = O
ap:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(z == 2) != 0 {
		goto aq
	}
ar:
	cv = m.G1
	if cv == 0 {
		goto as
	}
	ak = P
at:
	cw = m.G1
	if cw == 0 {
		goto au
	}
	al = ak
av:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(z == 3) != 0 {
		goto aw
	}
ax:
	cz = m.G1
	if cz == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a2 = 1
	cJ = m.G1
	if cJ == a2 {
		o = j
		p = K
		q = d
		r = f
		s = g
		t = a2
		goto a
	}
	k = a1
	goto F
X:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	y = b5
	aT = b6
	aU = b7
	goto Y
c:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = S
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(am))) = Q
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = A
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	a1 = 0
	goto g
Z:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	z = ce
	goto aa
ab:
	cg = m.G0
	aV = cg - 16
	m.G0 = aV
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	h = aW
	aX = base.B2i32(aW == 0)
	A = aV
	goto ac
ad:
	if aX != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if ci&31 == 5 {
		N = h
		goto aj
	}
h:
	goto ae
af:
	m.StepsLeft = b - 1
	ck = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		Q = y
		R = h
		S = 0
		goto c
	}
	aj = ck
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	goto ai
ak:
	B = y
	goto al
am:
	m.StepsLeft = b - 1
	cp = Fn7614(m, N, B)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cq = m.G1
	if cq == aZ {
		Q = B
		R = N
		S = aZ
		goto c
	}
	O = cp
	goto an
ao:
	if O != 0 {
		ak = O
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	cs = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cs != 0 {
		al = a0
		goto av
	}
	P = a0
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		Q = B
		R = P
		S = 2
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = A + 16
	a1 = ak
	goto g
aw:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Q = B
		R = al
		S = 3
		goto c
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if k == 0 {
		goto az
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if a4 <= a3 {
		aw = a3
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a5 = a4 - 1
	l = a5
	ao = an + a5<<4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a6 == 0 {
		goto i
	}
	ap = a6
	aq = k
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ar == a7 {
		goto aC
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[6]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[6]))))
	if cM != cN {
		goto i
	}
aD:
	a9 = 1
	ap = ap + a9
	aq = aq + a9
	goto aB
e:
	D = aw
	goto H
b:
	aw = C
	goto e
f:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(au+at<<4)+4))
	if bd == bc {
		aw = bc
		goto e
	}
	be = 17930142
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(av)+15)))
	if cR != 0 {
		C = be
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(av)))
	if cS == 18685212 {
		C = be
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(av)+184))
	C = cT
	goto b
az:
	cL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = u
	au = cL
	goto f
aE:
	C = bb
	goto b
i:
	if l != 0 {
		goto j
	}
	T = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[7]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(T+k))))
	if as == ba {
		goto aG
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[6]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[6]))))
	if cO != cP {
		goto j
	}
aH:
	T = T + 1
	goto aF
aC:
	if ar != 0 {
		goto aD
	}
	a8 = 0
	if l < a8 {
		C = a8
		goto b
	}
	at = l
	au = an
	goto f
j:
	bb = 0
	if bb < l {
		l = l - 1
		ao = ao - 16
		goto aA
	}
	goto aE
aG:
	if as != 0 {
		goto aH
	}
	at = 0
	au = an
	goto f
I:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 2) != 0 {
		goto aI
	}
	br = D
aJ:
	aD = br
	goto J
aI:
	U = 0
	cW = m.G1
	if cW == 2 {
		goto aK
	}
	ax = D
	bf = U
	bg = U
	ay = U
aL:
	c5 = m.G1
	if c5 == 2 {
		goto aM
	}
	az = U
aN:
	dc = m.G1
	if dc == 0 {
		goto aO
	}
	aA = bf
	W = bg
aP:
	de = m.G1
	if de == 0 {
		goto aQ
	}
	X = ax
aR:
	dg = m.G1
	bi = 0
	if base.B2i32(dg == bi)|base.B2i32(az == bi) != 0 {
		goto aS
	}
aT:
	di = m.G1
	if di == 0 {
		goto aU
	}
	E = X
aV:
	dj = m.G1
	if dj == 0 {
		goto aW
	}
	aB = W
	aC = ay
aX:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(az == 1) != 0 {
		goto aY
	}
	bl = E
aZ:
	dp = m.G1
	if dp == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dz = m.G1
	if dz == 1 {
		o = D
		p = k
		q = d
		r = f
		s = g
		t = 2
		goto a
	}
	br = bq
	goto aJ
aK:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 16
	c0 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(V)))
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ax = c1
	bf = c4
	bg = c2
	ay = c3
	goto aL
l:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bp
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bm
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aA
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bq = 0
	goto k
aM:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	az = db
	goto aN
aO:
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	dd = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	aA = bh
	W = base.B2i32(dd == 1)
	goto aP
aQ:
	if W != 0 {
		E = ax
		goto aV
	}
	df = *(*int32)(unsafe.Add(a, _consts[5]))
	X = df
	goto aR
aS:
	bj = 0
	m.StepsLeft = b - 1
	Fn3993(m, X, 16845613, bj)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bm = X
		bn = W
		bo = ay
		bp = bj
		goto l
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	dl = Fn9840(m, E)
	a = m.M
	b = m.StepsLeft
	aB = dk
	aC = dl
	goto aX
aY:
	m.StepsLeft = b - 1
	dn = Fn7527(m, aB, E, aC, aA)
	a = m.M
	b = m.StepsLeft
	bk = 1
	do = m.G1
	if do == bk {
		bm = E
		bn = aB
		bo = aC
		bp = bk
		goto l
	}
	bl = dn
	goto aZ
a0:
	bq = bl
	goto k
K:
	m.G0 = d + 16
	m.StepsLeft = b
	return aD
L:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16873807)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		o = n
		p = F
		q = d
		r = G
		s = H
		t = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dF = m.G1
	if dF == 2 {
		goto a1
	}
	Z = 16839278
a2:
	dM = m.G1
	if dM == 2 {
		goto a3
	}
	aJ = 0
a4:
	dT = m.G1
	bs = 0
	if base.B2i32(dT == bs)|base.B2i32(aJ == bs) != 0 {
		goto a5
	}
	aa = Z
a6:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aJ == 1) != 0 {
		goto a7
	}
	bu = aa
a8:
	dZ = m.G1
	if dZ == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ea = m.G1
	if ea == 1 {
		o = aE
		p = aF
		q = aG
		r = aH
		s = aI
		t = 4
		goto a
	}
	aK = by
	goto Q
a1:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	Z = dL
	goto a2
n:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bw
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + bx
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bv
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + bx
	by = 0
	goto m
a3:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aJ = dS
	goto a4
a5:
	m.StepsLeft = b - 1
	dU = Fn7547(m, Z)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bv = Z
		bw = 0
		goto n
	}
	aa = dU
	goto a6
a7:
	m.StepsLeft = b - 1
	dX = Fn8435(m, aa)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dY = m.G1
	if dY == bt {
		bv = aa
		bw = bt
		goto n
	}
	bu = dX
	goto a8
a9:
	by = bu
	goto m
R:
	m.StepsLeft = b - 1
	Fn3993(m, aK, 16873695, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		o = aK
		p = aF
		q = aG
		r = aH
		s = aI
		t = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1645(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bv, bw, bx, by, bz, s, bA, bB, bC, bD, bE, bF, c, aK, B int32
	var C, D, n, bG, bH, bI, bJ, bK, bL, bM, d, bN, t, bO, bP, aL int32
	var aM, af, N, u, bQ, E, aN, ag, ah, ai, bR, aO, bS, bT, aj, v int32
	var bU, aP, bV, w, bW, bX, aQ, x, aR, bY, aS, ak, O, o, e, bZ int32
	var aT, b0, b1, b2, b3, b4, aU, b5, b6, P, aV, b7, b8, b9, ca, cb int32
	var cc, cd, aW, ce, cf, al, cg, aX, ch, ci, aY, cj, ck, cl, cm, cn int32
	var co, cp, aZ, cq, cr, cs, a0, a1, ct, p, cu, Q, cv, a2, am, a3 int32
	var a4, cw, a5, a6, an, cx, ao, ap, cy, cz, a7, aq, q, y, R, cA int32
	var a8, cB, cC, S, F, cD, a9, cE, cF, cG, cH, cI, ar, cJ, cK, cL int32
	var G, as, ba, cM, cN, cO, cP, cQ, cR, cS, bb, cT, cU, at, cV, bc int32
	var cW, cX, bd, cY, cZ, c0, c1, c2, c3, c4, au, c5, c6, c7, be, c8 int32
	var T, c9, da, db, av, U, dc, bf, bg, aw, ax, ay, dd, de, df, az int32
	var dg, z, H, I, J, K, L, dh, di, dj, aA, V, W, X, Y, Z int32
	var dk, dl, dm, dn, do, dp, dq, dr, aa, ds, dt, du, dv, dw, dx, dy int32
	var aB, dz, bh, dA, dB, ab, dC, dD, bi, dE, bj, dF, bk, bl, dG, dH int32
	var dI, dJ, dK, bm, dL, dM, dN, dO, dP, bn, dQ, ac, dR, dS, dT, aC int32
	var aD, aE, aF, aG, aH, dU, dV, dW, dX, dY, dZ, d0, d1, ad, d2, d3 int32
	var d4, d5, d6, d7, d8, aI, d9, bo, ea, eb, ae, ec, ed, bp, ee, bq int32
	var ef, br, bs, eg, eh, ei, ej, ek, bt, el, em, en, eo, ep, bu, eq int32
	var aJ, er, es, et, f, g, h, i, j, k, l, eu, ev, ew, ex, ey int32
	var ez, A, eA, eB, eC int32
	_ = da
	r = 0
	bv = m.G1
	if bv == 2 {
		goto k
	}
	c = l0
	aK = r
	B = r
	C = r
	D = r
	n = r
l:
	bG = m.G1
	if bG == 2 {
		goto m
	}
	d = r
n:
	bN = m.G1
	if bN != 0 {
		goto o
	}
	t = base.B2i32(c == 0)
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	af = t
	N = C
	u = D
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	ah = af
	ai = B
t:
	bR = m.G1
	aO = 0
	if base.B2i32(bR == aO)|base.B2i32(d == aO) != 0 {
		goto u
	}
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	aj = ah
	v = ai
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	ak = c
	O = aj
	o = N
	e = u
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	p = n
B:
	cu = m.G1
	if cu != 0 {
		goto C
	}
	Q = base.B2i32(e <= 0)
D:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	a2 = Q
F:
	am = a2
	a3 = O
	a4 = v
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto H
	}
	q = am
	y = a3
	R = a4
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	S = y
	F = R
K:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	T = S
M:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
O:
	av = T
	U = F
c:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	bg = av
Q:
	aw = q
	ax = bg
	ay = U
R:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	az = aw
T:
	dg = m.G1
	if dg == 0 {
		goto U
	}
	z = az
	H = ax
	I = ay
	J = o
	K = e
	L = p
b:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
W:
	dj = m.G1
	if dj == 0 {
		goto X
	}
	aA = z
	V = H
	W = I
	X = J
	Y = K
	Z = L
Y:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	ac = aA
aa:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
ac:
	dT = m.G1
	if dT == 0 {
		goto ad
	}
	aC = ac
	aD = V
	aE = W
	aF = X
	aG = Y
	aH = Z
ae:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(d == 8) != 0 {
		goto af
	}
	aJ = aC
ag:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 9) != 0 {
		goto ah
	}
ai:
	et = m.G1
	if et == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bA
	aK = bF
	B = bD
	C = bB
	D = bC
	n = bE
	goto l
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = l
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 24
	m.StepsLeft = b
	return 0
m:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	d = bM
	goto n
o:
	t = aK
	goto p
q:
	if t != 0 {
		z = c
		H = t
		I = B
		J = C
		K = D
		L = n
		goto b
	}
	if c&3 != 0 {
		z = c
		H = t
		I = B
		J = C
		K = D
		L = n
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP&31 != 12 {
		z = c
		H = t
		I = B
		J = C
		K = D
		L = n
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = aL & -2
	af = aM
	N = aM
	u = aL
	goto r
s:
	E = af
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = base.B2i32(E == 17925240)
	if E == 17925240 {
		aj = E
		v = aN
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if ag != 0 {
		E = ag
		goto ak
	}
	ah = ag
	ai = aN
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, N, 17925240)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = c
		g = ah
		h = ai
		i = N
		j = u
		k = n
		l = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aP = c + 20
	if u&1 == 0 {
		goto al
	}
	w = aP
am:
	bW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+52)))
	aQ = bX & 2
	if aQ != 0 {
		aA = aQ
		V = aj
		W = v
		X = w
		Y = u
		Z = n
		goto Y
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aR = base.B2i32(x == 0)
	if x == 0 {
		aC = x
		aD = aR
		aE = v
		aF = w
		aG = u
		aH = n
		goto ae
	}
	if x == 0 {
		goto an
	}
	bY = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	aS = bY
ao:
	ak = x
	O = aR
	o = w
	e = aS
	goto z
al:
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	w = bV
	goto am
an:
	aS = 0
	goto ao
A:
	aT = 0
	b0 = m.G1
	if b0 == 2 {
		goto ap
	}
	P = e
	aV = aT
aq:
	b7 = m.G1
	if b7 == 2 {
		goto ar
	}
	aW = aT
as:
	ce = m.G1
	if ce == 0 {
		goto at
	}
	al = aV
au:
	cg = m.G1
	aX = 0
	if base.B2i32(cg == aX)|base.B2i32(aW == aX) != 0 {
		goto av
	}
	aY = P
aw:
	cj = m.G1
	if cj == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = 1
	ct = m.G1
	if ct == a1 {
		f = ak
		g = O
		h = v
		i = o
		j = e
		k = n
		l = a1
		goto a
	}
	p = a0
	goto B
ap:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	P = b5
	aV = b6
	goto aq
ay:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	a0 = 0
	goto d
ar:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aW = cd
	goto as
at:
	cf = *(*int32)(unsafe.Add(a, _consts[9]))
	al = cf
	goto au
av:
	m.StepsLeft = b - 1
	ch = Fn3063(m, al, P)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ay
	}
	aY = ch
	goto aw
ax:
	a0 = aY
	goto d
C:
	Q = ak
	goto D
E:
	if Q != 0 {
		aw = Q
		ax = O
		ay = v
		goto R
	}
	a2 = 0
	goto F
H:
	a5 = am + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a6 == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if an == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = 2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = an + ao<<2
	cy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a5 == cy {
		goto aA
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	a7 = cz + ao
	if a7 < cx {
		ao = a7
		goto az
	}
e:
	aq = 0
aB:
	q = a5
	y = aq
	R = base.B2i32(aq == 0)
	goto I
aA:
	aq = ap + 8
	goto aB
J:
	if R != 0 {
		av = y
		U = R
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cB = base.B2i32(a8 == 63)
	if a8 == 63 {
		av = y
		U = cB
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, _consts[8]))
	S = cC
	F = y + 1
	goto K
L:
	a9 = 0
	cE = m.G1
	if cE == 2 {
		goto aC
	}
	G = F
	as = S
	ba = a9
aD:
	cM = m.G1
	if cM == 2 {
		goto aE
	}
	bb = a9
aF:
	cT = m.G1
	if cT == 0 {
		goto aG
	}
	at = ba
aH:
	cV = m.G1
	bc = 0
	if base.B2i32(cV == bc)|base.B2i32(bb == bc) != 0 {
		goto aI
	}
	bd = G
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
		f = q
		g = S
		h = F
		i = o
		j = e
		k = p
		l = 2
		goto a
	}
	T = be
	goto M
aC:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	cK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	G = cJ
	as = cK
	ba = cL
	goto aD
aL:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(au))) = G
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	be = 0
	goto f
aE:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bb = cS
	goto aF
aG:
	m.StepsLeft = b - 1
	cU = Fn9840(m, G)
	a = m.M
	b = m.StepsLeft
	at = cU
	goto aH
aI:
	m.StepsLeft = b - 1
	cW = Fn7681(m, G, at, as)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aL
	}
	bd = cW
	goto aJ
aK:
	be = bd
	goto f
N:
	m.StepsLeft = b - 1
	da = Fn3077(m, p, T)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = q
		g = T
		h = F
		i = o
		j = e
		k = p
		l = 3
		goto a
	}
	goto O
P:
	bf = base.B2i32(q != e)
	if q != e {
		am = q
		a3 = bf
		a4 = U
		goto G
	}
	bg = bf
	goto Q
S:
	m.StepsLeft = b - 1
	de = Fn6077(m, p)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		f = aw
		g = ax
		h = ay
		i = o
		j = e
		k = p
		l = 4
		goto a
	}
	az = de
	goto T
U:
	m.StepsLeft = b
	return az
V:
	m.StepsLeft = b - 1
	Fn4020(m, z, 16793025)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		f = z
		g = H
		h = I
		i = J
		j = K
		k = L
		l = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dl = m.G1
	if dl == 2 {
		goto aM
	}
	aa = 16839278
aN:
	ds = m.G1
	if ds == 2 {
		goto aO
	}
	aB = 0
aP:
	dz = m.G1
	bh = 0
	if base.B2i32(dz == bh)|base.B2i32(aB == bh) != 0 {
		goto aQ
	}
	ab = aa
aR:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aB == 1) != 0 {
		goto aS
	}
	bj = ab
aT:
	dF = m.G1
	if dF == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		f = aA
		g = V
		h = W
		i = X
		j = Y
		k = Z
		l = 6
		goto a
	}
	ac = bn
	goto aa
aM:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aa = dr
	goto aN
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bl
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + bm
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bk
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + bm
	bn = 0
	goto g
aO:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aB = dy
	goto aP
aQ:
	m.StepsLeft = b - 1
	dA = Fn7547(m, aa)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bk = aa
		bl = 0
		goto h
	}
	ab = dA
	goto aR
aS:
	m.StepsLeft = b - 1
	dD = Fn8435(m, ab)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dE = m.G1
	if dE == bi {
		bk = ab
		bl = bi
		goto h
	}
	bj = dD
	goto aT
aU:
	bn = bj
	goto g
ab:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16873724, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		f = ac
		g = V
		h = W
		i = X
		j = Y
		k = Z
		l = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	dV = m.G1
	if dV == 2 {
		goto aV
	}
	ad = 16839278
aW:
	d2 = m.G1
	if d2 == 2 {
		goto aX
	}
	aI = 0
aY:
	d9 = m.G1
	bo = 0
	if base.B2i32(d9 == bo)|base.B2i32(aI == bo) != 0 {
		goto aZ
	}
	ae = ad
a0:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aI == 1) != 0 {
		goto a1
	}
	bq = ae
a2:
	ef = m.G1
	if ef == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		f = aC
		g = aD
		h = aE
		i = aF
		j = aG
		k = aH
		l = 8
		goto a
	}
	aJ = bu
	goto ag
aV:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	ad = d1
	goto aW
j:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bs
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bt
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = br
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bt
	bu = 0
	goto i
aX:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aI = d8
	goto aY
aZ:
	m.StepsLeft = b - 1
	ea = Fn7547(m, ad)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		br = ad
		bs = 0
		goto j
	}
	ae = ea
	goto a0
a1:
	m.StepsLeft = b - 1
	ed = Fn8435(m, ae)
	a = m.M
	b = m.StepsLeft
	bp = 1
	ee = m.G1
	if ee == bp {
		br = ae
		bs = bp
		goto j
	}
	bq = ed
	goto a2
a3:
	bu = bq
	goto i
ah:
	m.StepsLeft = b - 1
	Fn3993(m, aJ, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = aJ
		g = aD
		h = aE
		i = aF
		j = aG
		k = aH
		l = 9
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1749(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, j, ak, al, am, an, ao, ap, d, L, N int32
	var O, P, Q, aq, ar, as, at, au, av, aw, t, ax, ay, x, i, az int32
	var y, aA, z, aB, aC, R, b, c, k, l, aD, aE, aF, S, aG, A int32
	var aH, T, aI, aJ, B, aK, C, g, aL, aM, D, aN, aO, u, U, V int32
	var aP, aQ, W, aR, E, aS, F, aT, aU, aV, X, p, aW, Y, Z, aX int32
	var G, aY, aZ, a0, a1, a2, a3, a4, a5, a6, v, q, n, a7, a8, aa int32
	var r, f, a9, ba, ab, bb, bc, s, bd, H, ac, be, bf, ad, bg, bh int32
	var bi, bj, bk, bl, ae, w, bm, I, J, K, bn, bo, bp, bq, br, bs int32
	var o, bt, bu, bv int32
	var bw, bx int64
	h = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	d = l0
	L = h
	N = h
	O = h
	P = h
	Q = h
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	t = h
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	x = L
	i = N
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	R = h
	b = x
	c = O
	k = P
	l = Q
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	A = k
o:
	aH = m.G1
	T = 0
	if base.B2i32(aH == T)|base.B2i32(t == T) != 0 {
		goto p
	}
	B = i
q:
	aK = m.G1
	if aK == 0 {
		p = B
		goto c
	}
	C = B
	g = A
d:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if D != 0 {
		w = D
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+156))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+168))
	u = D
	U = base.B2i32(uint32(aN) <= uint32(aO))
s:
	if U != 0 {
		goto t
	}
	V = 1
u:
	if V != 0 {
		goto v
	}
	F = u
w:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(t == 2) != 0 {
		goto x
	}
	X = F
y:
	p = X
c:
	aW = m.G1
	if p != 0 {
		goto z
	}
	Y = 1
A:
	if Y == 0 {
		w = p
		goto a
	}
	Z = p
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	ae = Z
D:
	w = ae
a:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = ak
	L = al
	N = ap
	O = am
	P = an
	Q = ao
	goto g
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = K
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = I
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	m.StepsLeft = e
	return 0
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	t = aw
	goto i
j:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+48))
	x = ay
	i = 0
	goto k
l:
	if x != 0 {
		w = i
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+56))
	z = *(*int32)(unsafe.Add(a, uint32(y)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	R = base.B2i32(aC&4 == 0)
	b = y
	c = aA
	k = aB
	l = z
	goto m
n:
	if R != 0 {
		C = i
		g = k
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(aE) < uint32(aF) {
		C = i
		g = k
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+104))
	aG = base.B2i32(S == 0)
	if S == 0 {
		Z = i
		goto B
	}
	A = aG
	goto o
p:
	m.StepsLeft = e - 1
	aI = Fn1753(m, l)
	a = m.M
	e = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		I = i
		J = A
		K = 0
		goto b
	}
	B = aI
	goto q
r:
	u = C
	U = g
	goto s
t:
	V = aL
	goto u
v:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(t == 1) != 0 {
		goto F
	}
	E = u
G:
	aS = m.G1
	if aS == 0 {
		p = E
		goto c
	}
	F = E
	goto w
F:
	m.StepsLeft = e - 1
	aQ = Fn1754(m, l)
	a = m.M
	e = m.StepsLeft
	W = 1
	aR = m.G1
	if aR == W {
		I = u
		J = g
		K = W
		goto b
	}
	E = aQ
	goto G
x:
	m.StepsLeft = e - 1
	aU = Fn1755(m, l)
	a = m.M
	e = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		I = F
		J = g
		K = 2
		goto b
	}
	X = aU
	goto y
z:
	Y = aW
	goto A
C:
	G = 0
	bw = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c))) = bx
	aY = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aZ = int32(uint32(aY) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aZ)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+38)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(a0)
	a1 = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a4 = 8256
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(a4)
	a5 = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(a5)
	a6 = a3 - a2
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(a6)
	base.MemoryFill(m, c+24, G, int32(76))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if a7&12 == G {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	aa = a8 - v
	if aa == 0 {
		goto e
	}
	base.MemoryFill(m, q+v, int32(0), aa)
e:
	r = q + v
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(r)+1)) = f
	a9 = 13
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(n)+40))
	ab = 8
	bb = int32(uint32(ba) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*uint8)(unsafe.Add(a, uint32(r)+6)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(f)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1153
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1154
	bd = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bd)
	H = v + ab
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H + q
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+21)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = bf
	ad = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad + q
	bg = ad - s
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(bg)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(f)
	bh = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (bh - H) & 65535
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	bj = bi | 2
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(c)+54)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(f)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	*(*uint8)(unsafe.Add(a, uint32(c)+67)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(c)+66)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(s)
	ae = G
	goto D
E:
	m.StepsLeft = e
	return w
}
func Fn1887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var s, aC, aD, aE, aF, aG, i, aH, aI, aJ, aK, aL, h, t, u, V int32
	var W, aM, aN, aO, aP, aQ, aR, aS, X, aT, aU, v, w, b, c, f int32
	var aV, Y, aW, aX, j, aY, aZ, a0, x, n, o, a1, Z, a2, a3, y int32
	var a4, z, aa, a5, A, ab, a6, B, ac, a7, C, ad, a8, D, ae, a9 int32
	var E, af, ba, F, ag, bb, G, ah, bc, H, ai, bd, I, aj, be, J int32
	var ak, bf, K, al, bg, L, am, bh, N, an, bi, O, ao, bj, P, ap int32
	var bk, Q, aq, bl, R, ar, bm, S, as, bn, at, au, bo, av, e, d int32
	var bp, p, aw, ax, ay, T, bq, az, U, aA, k, br, bs, bt, bu, bv int32
	var bw, bx, l, by, bz, bA int32
	var q, bB, bC, r, aB, bD int64
	s = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	h = l0
	t = l1
	u = l2
	V = s
	W = s
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	X = s
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	w = t
	b = u
	c = V
	f = W
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	x = w
	n = b
	o = c
k:
	a1 = m.G1
	Z = 0
	if base.B2i32(a1 == Z)|base.B2i32(X == Z) != 0 {
		goto l
	}
	y = n
m:
	a4 = m.G1
	if a4 == 0 {
		k = y
		goto b
	}
	z = y
	aa = o
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	A = z
	ab = aa
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	B = A
	ac = ab
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	C = B
	ad = ac
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	D = C
	ae = ad
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	E = D
	af = ae
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	F = E
	ag = af
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	G = F
	ah = ag
B:
	bc = m.G1
	if bc == 0 {
		goto C
	}
	H = G
	ai = ah
D:
	bd = m.G1
	if bd == 0 {
		goto E
	}
	I = H
	aj = ai
F:
	be = m.G1
	if be == 0 {
		goto G
	}
	J = I
	ak = aj
H:
	bf = m.G1
	if bf == 0 {
		goto I
	}
	K = J
	al = ak
J:
	bg = m.G1
	if bg == 0 {
		goto K
	}
	L = K
	am = al
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	N = L
	an = am
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	O = N
	ao = an
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	P = O
	ap = ao
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	Q = P
	aq = ap
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	R = Q
	ar = aq
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	S = R
	as = ar
X:
	bn = m.G1
	if bn == 0 {
		goto Y
	}
	at = S
	au = as
Z:
	bo = m.G1
	if bo != 0 {
		goto aa
	}
	av = 17927728
ab:
	e = at
	d = av
a:
	bp = m.G1
	if bp == 0 {
		goto ac
	}
	aA = e
ad:
	k = aA
b:
	br = m.G1
	if br == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	h = aH
	t = aI
	u = aJ
	V = aK
	W = aL
	goto e
af:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	m.StepsLeft = g
	return 0
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	X = aS
	goto g
h:
	aU = m.G0
	v = aU - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	w = t - 1000
	b = 1
	c = 17927408
	f = v
	goto i
j:
	switch w {
	case 0:
		goto ag
	case 1:
	case 2:
		e = b
		d = c
		goto a
	case 3:
		z = b
		aa = c
		goto n
	case 4:
		B = b
		ac = c
		goto r
	case 5:
		C = b
		ad = c
		goto t
	case 6:
		D = b
		ae = c
		goto v
	case 7:
		E = b
		af = c
		goto x
	case 8:
		F = b
		ag = c
		goto z
	case 9:
		G = b
		ah = c
		goto B
	case 10:
		H = b
		ai = c
		goto D
	case 11:
		I = b
		aj = c
		goto F
	case 12:
		J = b
		ak = c
		goto H
	case 13:
		L = b
		am = c
		goto L
	case 14:
		K = b
		al = c
		goto J
	case 15:
		A = b
		ab = c
		goto p
	case 16:
		N = b
		an = c
		goto N
	case 17:
		O = b
		ao = c
		goto P
	case 18:
		P = b
		ap = c
		goto R
	case 19:
		Q = b
		aq = c
		goto T
	case 20:
		R = b
		ar = c
		goto V
	case 21:
		S = b
		as = c
		goto X
	case 22:
		at = b
		au = c
		goto Z
	default:
		k = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j + 4
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j + 12
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	x = aZ
	n = a0
	o = aY
	goto k
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y + 4
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	k = 0
	goto b
l:
	m.StepsLeft = g - 1
	a2 = Fn1888(m, h, o, x, n)
	a = m.M
	g = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto af
	}
	y = a2
	goto m
o:
	e = z
	d = 17927424
	goto a
q:
	e = A
	d = 17927440
	goto a
s:
	e = B
	d = 17927456
	goto a
u:
	e = C
	d = 17927472
	goto a
w:
	e = D
	d = 17927488
	goto a
y:
	e = E
	d = 17927504
	goto a
A:
	e = F
	d = 17927520
	goto a
C:
	e = G
	d = 17927536
	goto a
E:
	e = H
	d = 17927552
	goto a
G:
	e = I
	d = 17927568
	goto a
I:
	e = J
	d = 17927584
	goto a
K:
	e = K
	d = 17927600
	goto a
M:
	e = L
	d = 17927616
	goto a
O:
	e = N
	d = 17927632
	goto a
Q:
	e = O
	d = 17927648
	goto a
S:
	e = P
	d = 17927664
	goto a
U:
	e = Q
	d = 17927680
	goto a
W:
	e = R
	d = 17927696
	goto a
Y:
	e = S
	d = 17927712
	goto a
aa:
	av = au
	goto ab
ac:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p + 4
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p + 8
	q = *(*int64)(unsafe.Add(a, uint32(h)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 0 < aw {
		goto ah
	}
	if aw != 0 {
		aB = q
		goto ai
	}
	bC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	r = q & (bC ^ -1)
aj:
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = r
	if q == r {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ay == 0 {
		goto c
	}
	T = ay
ak:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+152)) = uint8(bq)
	az = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if az != 0 {
		T = az
		goto ak
	}
c:
	aB = r
ai:
	U = 0
	if ax == U {
		k = U
		goto b
	}
	bD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.B2i32(aB&bD != 0)
	aA = U
	goto ad
ah:
	bB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	r = q | bB
	goto aj
ae:
	m.G0 = f + 16
	m.StepsLeft = g
	return k
}
func Fn2027(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aH, aI, aJ, aK, aL, i, aM, aN, aO, aP, aQ, aR, f, u, aa int32
	var ab, ac, g, aS, aT, aU, aV, aW, aX, aY, h, aZ, a0, ad, a1, c int32
	var E, d, a2, F, a3, a4, a5, ae, a6, af, ag, ah, G, a7, ai, a8 int32
	var a9, Q, ba, bb, H, bc, bd, I, be, bf, aj, bg, R, bh, bi, ak int32
	var bj, bk, al, am, an, ao, S, bl, bm, J, bn, bo, y, z, bp, bq int32
	var e, br, bs, K, bt, L, bu, ap, N, bv, T, v, aq, ar, as, at int32
	var U, au, av, aw, V, ax, ay, bw, A, az, aA, j, w, bx, aB, by int32
	var bz, bA, W, bB, X, bC, bD, bE, aC, B, bF, aD, bG, C, O, bH int32
	var bI, P, bJ, bK, bL, Y, bM, bN, bO, bP, bQ, aE, aF, aG, bR, bS int32
	var Z, bT, bU, bV, k, l, n, o, p, q, bW, bX, bY, bZ, b0, b1 int32
	var r, b2, b3, b4 int32
	var b5, D, s, t int64
	_, _, _, _ = bi, bj, bN, bP
	x = 0
	aH = m.G1
	if aH == 2 {
		goto i
	}
	f = l0
	u = l1
	aa = x
	ab = x
	ac = x
	g = x
	D = 0
j:
	aS = m.G1
	if aS == 2 {
		goto k
	}
	h = x
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	c = aa
	E = ab
	d = ac
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	F = E
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	G = F
r:
	a7 = m.G1
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(h == ai) != 0 {
		goto s
	}
t:
	a9 = m.G1
	if a9 == 0 {
		y = G
		z = g
		goto b
	}
	Q = G
f:
	ba = m.G1
	if ba == 0 {
		goto u
	}
	H = Q
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	I = H
x:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	R = I
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	am = R
	an = g
B:
	ao = am
	S = an
C:
	bl = m.G1
	if bl == 0 {
		goto D
	}
	J = ao
E:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
G:
	y = J
	z = S
b:
	bp = m.G1
	if bp == 0 {
		goto H
	}
	e = d
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	j = y
	w = z
	s = D
K:
	bx = m.G1
	if w != 0 {
		goto L
	}
	aB = 1
M:
	if aB != 0 {
		goto N
	}
	X = c
O:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	aC = X
Q:
	B = aC
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	C = f
	O = B
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	P = O
V:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	Y = P
X:
	bM = m.G1
	if bM == 0 {
		goto Y
	}
	aF = Y
Z:
	aG = aF
aa:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
	Z = aG
ac:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
e:
	bV = m.G1
	if bV == 0 {
		goto ae
	}
g:
	m.StepsLeft = b
	return
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 32
	aL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b5 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = aM
	u = aR
	aa = aN
	ab = aO
	ac = aP
	g = aQ
	D = b5
	goto j
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = q
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = t
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 32
	m.StepsLeft = b
	return
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	h = aY
	goto l
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if a0 == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+124))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	c = a1
	E = base.B2i32(ad == 0)
	d = ad
	goto n
o:
	if E != 0 {
		y = E
		z = g
		goto b
	}
	F = base.B2i32(c == 0)
	goto p
q:
	if F != 0 {
		Q = F
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(a4) <= uint32(d) {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(a5) <= uint32(d) {
		goto ag
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(a6)) {
		af = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = af
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		y = af
		z = g
		goto b
	}
af:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ah = base.B2i32(ag == 0)
	if ag == 0 {
		Q = ah
		goto f
	}
	G = ah
	goto r
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	y = ae
	z = g
	goto b
s:
	m.StepsLeft = b - 1
	Fn1663(m, c, d)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		k = f
		l = c
		n = G
		o = d
		p = g
		t = D
		q = 0
		goto a
	}
	goto t
u:
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	H = base.B2i32(bb == 0)
	goto v
w:
	if H != 0 {
		ao = H
		S = g
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	I = bd
	goto x
y:
	m.StepsLeft = b - 1
	bf = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bg = m.G1
	if bg == aj {
		k = f
		l = c
		n = I
		o = d
		p = g
		t = D
		q = aj
		goto a
	}
	R = bf
	goto z
A:
	bi = 18699368
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ak - R
	bj = 18699404
	bk = *(*int32)(unsafe.Add(a, _consts[15]))
	al = bk - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = al
	am = al
	an = ak
	goto B
D:
	bm = *(*int32)(unsafe.Add(a, _consts[16]))
	J = bm
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		k = f
		l = c
		n = J
		o = d
		p = S
		t = D
		q = 2
		goto a
	}
	goto G
H:
	bq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e = bq
	goto I
J:
	if e == 0 {
		goto ah
	}
	if e&3 == 0 {
		v = e
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bs == 0 {
		goto ai
	}
	K = e + 1
	if K&3 == 0 {
		v = K
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bt == 0 {
		A = K
		goto d
	}
	L = e + 2
	if L&3 == 0 {
		v = L
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bu == 0 {
		A = L
		goto d
	}
	ap = 3
	N = e + ap
	if N&ap == 0 {
		v = N
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bv == 0 {
		A = N
		goto d
	}
	T = e + 4
	if T&3 != 0 {
		A = T
		goto d
	}
	v = T
c:
	aq = v - 5
	ar = v - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 4
	at = aq + as
	U = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = U
		goto aj
	}
	aw = at
	V = U
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	ay = aw + ax
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bw != 0 {
		aw = ay
		V = V + ax
		goto ak
	}
	A = ay
d:
	az = A - e
al:
	aA = az + 1
	j = aA
	w = base.B2i32(c == 0)
	s = base.I64_extend_i32_u(aA)
	goto K
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	goto e
ai:
	az = 0
	goto al
L:
	aB = bx
	goto M
N:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 3) != 0 {
		goto am
	}
	W = c
an:
	bB = m.G1
	if bB == 0 {
		B = W
		goto R
	}
	X = W
	goto O
am:
	m.StepsLeft = b - 1
	bz = Fn1684(m, c, s)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = f
		l = c
		n = j
		o = e
		p = w
		t = s
		q = 3
		goto a
	}
	W = bz
	goto an
P:
	m.StepsLeft = b - 1
	bD = Fn1669(m, s)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = f
		l = X
		n = j
		o = e
		p = w
		t = s
		q = 4
		goto a
	}
	aC = bD
	goto Q
S:
	if B == 0 {
		goto h
	}
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, B, e, j)
h:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = B
	aD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aD == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
	C = aD
	O = base.B2i32(bG == 0)
	goto T
U:
	if O != 0 {
		aG = O
		goto aa
	}
	bI = *(*int32)(unsafe.Add(a, _consts[13]))
	P = bI
	goto V
W:
	m.StepsLeft = b - 1
	bK = m.T0[P].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		k = C
		l = P
		n = j
		o = e
		p = w
		t = s
		q = 5
		goto a
	}
	Y = bK
	goto X
Y:
	bN = 18699368
	bO = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bO - Y
	bP = 18699404
	bQ = *(*int32)(unsafe.Add(a, _consts[15]))
	aE = bQ - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aE
	aF = aE
	goto Z
ab:
	bS = *(*int32)(unsafe.Add(a, _consts[16]))
	Z = bS
	goto ac
ad:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		k = C
		l = Z
		n = j
		o = e
		p = w
		t = s
		q = 6
		goto a
	}
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	goto g
}
func Fn2521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, a6, c int32
	var d, ae, P, af, Q, R, S, a7, a8, a9, ba, bb, bc, bd, i, be int32
	var ag, bf, E, f, bg, bh, ah, ai, k, l, aj, z, T, bi, bj, j int32
	var bk, ak, al, bl, bm, U, bn, am, bo, A, an, bp, bq, ao, br, F int32
	var bs, bt, ap, aq, ar, bu, V, bv, as, G, at, au, av, aw, ax, ay int32
	var az, n, aA, aB, bw, bx, by, aC, aD, aE, aF, bz, H, W, o, p int32
	var bA, bB, bC, I, bD, bE, J, bF, bG, bH, X, bI, aG, B, K, C int32
	var bJ, bK, aH, aI, Y, L, N, D, bL, bM, O, bN, bO, bP, q, bQ int32
	var aJ, bR, aK, aL, aM, Z, aa, bS, aN, aO, aP, aQ, ab, r, ac, ad int32
	var bT, aR, bU, bV, bW, bX, aS, bY, s, t, u, v, w, x, y, bZ int32
	var b0, b1, b2, b3, b4, g, b5, b6, b7 int32
	var aT int64
	h = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	c = l0
	d = l1
	ae = h
	P = h
	af = h
	Q = h
	R = h
	S = h
g:
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	i = h
i:
	be = m.G1
	if be == 0 {
		goto j
	}
	E = ae
	f = af
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	ah = E
	ai = Q
	k = S
m:
	l = ah
	aj = P
	z = ai
	T = R
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto o
	}
	j = aj
p:
	bk = m.G1
	ak = 0
	if base.B2i32(bk == ak)|base.B2i32(i == ak) != 0 {
		goto q
	}
	U = T
r:
	bn = m.G1
	am = 1
	bo = m.G1
	if bo != 0 {
		goto s
	}
	A = base.B2i32(uint32(am) < uint32(U))
t:
	if A != 0 {
		goto u
	}
	an = am
v:
	if an == 0 {
		V = j
		goto c
	}
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	F = j
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	V = F
c:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	av = l
	aw = V
	ax = z
A:
	ay = av
	az = aw
	n = ax
	aA = A
	aB = k
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	H = ay
	W = az
	o = aA
	p = aB
D:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	I = H
F:
	bD = m.G1
	if bD == 0 {
		goto G
	}
	J = W
H:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
	X = J
J:
	bI = m.G1
	if bI == 0 {
		goto K
	}
	B = I
	K = X
	C = f
L:
	bJ = m.G1
	if bJ == 0 {
		goto M
	}
	aH = C
	aI = n
N:
	Y = B
	L = K
	N = aH
	D = aI
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto P
	}
	O = Y
Q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
	q = O
S:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
	aN = q
	aO = L
	aP = N
	aQ = D
U:
	ab = aN
	r = aO
	ac = aP
	ad = aQ
d:
	bT = m.G1
	if bT == 0 {
		goto V
	}
W:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	aS = c
Y:
	bY = m.G1
	if bY == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 32
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aZ
	d = a6
	ae = a0
	P = a1
	af = a2
	Q = a3
	R = a5
	S = a4
	goto g
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = y
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = w
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 32
	m.StepsLeft = b
	return 0
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	i = bd
	goto i
j:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	E = base.B2i32(bf <= 0)
	f = ag
	goto k
l:
	if E != 0 {
		ay = E
		az = P
		n = Q
		aA = R
		aB = S
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = f + 8
	ai = 0
	k = bh
	goto m
o:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	j = bj
	goto p
q:
	al = 0
	m.StepsLeft = b - 1
	bl = Fn2472(m, al, d, j, -1)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		s = l
		t = j
		u = f
		v = z
		w = T
		x = k
		y = al
		goto a
	}
	U = bl
	goto r
s:
	A = U
	goto t
u:
	an = bn
	goto v
w:
	m.StepsLeft = b - 1
	bq = Fn1882(m, k, j)
	a = m.M
	b = m.StepsLeft
	ao = 1
	br = m.G1
	if br == ao {
		s = l
		t = j
		u = f
		v = z
		w = A
		x = k
		y = ao
		goto a
	}
	F = bq
	goto x
y:
	if F != 0 {
		aq = F
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if ap != 0 {
		aq = ap
		goto e
	}
	m.StepsLeft = b
	return 1
e:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	bu = base.B2i32(ar != 1164)
	if ar != 1164 {
		V = bu
		goto c
	}
	m.StepsLeft = b
	return 1
z:
	as = l + 16
	G = z + 1
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = base.B2i32(G < at)
	if G < at {
		l = as
		aj = au
		z = G
		T = A
		goto n
	}
	av = as
	aw = au
	ax = G
	goto A
C:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if bx&16 != 0 {
		goto aa
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aD = base.B2i32(uint32(aC) <= 58)
	if aD == 0 {
		goto ab
	}
	aT = base.I64_extend_i32_u(aC)
	aE = base.I32_wrap_i64(int64(base.Ui64(int64(576029743745859584)) >> (uint(aT) % 64)))
	aF = base.I32_wrap_i64(int64(base.Ui64(int64(7212796278210559)) >> (uint(aT) % 64)))
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = bz
	W = aD
	o = aF
	p = aE
	goto D
aa:
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(by)
	m.StepsLeft = b
	return 2
ab:
	aE = 0
	aF = 1
	goto ac
E:
	m.StepsLeft = b - 1
	bB = Fn2553(m, c, H)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		s = H
		t = W
		u = f
		v = n
		w = o
		x = p
		y = 2
		goto a
	}
	I = bB
	goto F
G:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = bE
	goto H
I:
	m.StepsLeft = b - 1
	bG = Fn2553(m, c, J)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		s = I
		t = J
		u = f
		v = n
		w = o
		x = p
		y = 3
		goto a
	}
	X = bG
	goto J
K:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	B = aG
	K = I | X
	C = base.B2i32(aG == 0)
	goto L
M:
	if C != 0 {
		ab = B
		r = K
		ac = C
		ad = n
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if bK <= 0 {
		ab = B
		r = K
		ac = C
		ad = n
		goto d
	}
	aH = 0
	aI = 8
	goto N
P:
	bM = *(*int32)(unsafe.Add(a, uint32(Y+D)))
	O = bM
	goto Q
R:
	m.StepsLeft = b - 1
	bO = Fn2553(m, c, O)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		s = O
		t = L
		u = N
		v = D
		w = o
		x = p
		y = 4
		goto a
	}
	q = bO
	goto S
T:
	if q&2 != 0 {
		goto ad
	}
	aJ = q
ae:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bR != 50 {
		goto af
	}
	aK = aJ
ag:
	aL = L | aK
	aM = D + 16
	Z = N + 1
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if Z < bS {
		Y = aa
		L = aL
		N = Z
		D = aM
		goto O
	}
	aN = aa
	aO = aL
	aP = Z
	aQ = aM
	goto U
ad:
	aJ = q | 4
	goto ae
af:
	aK = q
	goto ag
V:
	if r&1 == 0 {
		goto b
	}
	if p&1 != 0 {
		goto ah
	}
	if r&2 == 0 {
		goto b
	}
ai:
	bU = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(bU)
	m.StepsLeft = b
	return 2
b:
	goto W
ah:
	aR = 12
	if (o|base.B2i32(r&aR != aR))&1 == 0 {
		goto ai
	}
	goto b
X:
	m.StepsLeft = b - 1
	bW = Fn2273(m, c, d)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		s = ab
		t = r
		u = ac
		v = ad
		w = o
		x = p
		y = 5
		goto a
	}
	aS = bW
	goto Y
Z:
	m.StepsLeft = b
	return aS
}
func Fn2599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var i, j, t, d, R, S, T, U, aw, bn, bo, bp, bq, br, bs, bt int32
	var u, bu, bv, v, bw, ax, bx, by, c, bz, V, bA, bB, w, bC, bD int32
	var W, x, bE, bF, ay, az, k, aA, bG, y, z, A, bH, bI, bJ, X int32
	var Y, aB, aC, aD, aE, Z, bK, aF, aG, aH, l, aa, bL, B, ab, C int32
	var bM, D, ac, ad, E, F, bN, e, bO, G, bP, H, bQ, aI, I, bR int32
	var ae, n, aJ, aK, aL, aM, af, aN, aO, aP, ag, aQ, aR, bS, r, J int32
	var o, K, bT, L, bU, N, bV, O, bW, ah, p, aS, aT, aU, aV, ai int32
	var aW, aX, aY, aj, aZ, a0, bX, s, a1, a2, P, ak, al, bY, bZ, a3 int32
	var b0, am, b1, Q, a4, a5, a6, b2, b3, b4, an, b5, b6, b7, a7, b8 int32
	var b9, ca, ao, ap, aq, ar, as, at, au, av, cb, cc, cd, ce, cf, cg int32
	var g, ch, ci, cj, a8 int32
	var q int64
	h = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	i = l0
	j = l1
	t = l2
	d = l3
	R = h
	S = h
	T = h
	U = h
	aw = h
j:
	bn = m.G1
	if bn == 2 {
		goto k
	}
	u = h
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	v = aw
n:
	bw = m.G1
	ax = 0
	if base.B2i32(bw == ax)|base.B2i32(u == ax) != 0 {
		goto o
	}
	c = R
p:
	bz = m.G1
	if bz == 0 {
		goto q
	}
	w = S
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	D = j
	ac = d
	ad = w
	E = T
	F = U
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	P = D
	ak = ac
	al = ad
v:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	am = i
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	Q = am
	a4 = P
	a5 = ak
	a6 = al
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	an = a4
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(u == 2) != 0 {
		goto C
	}
	a7 = Q
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
f:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = be
	j = bm
	t = bf
	d = bg
	R = bh
	S = bi
	T = bj
	U = bk
	aw = bl
	goto j
e:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = av
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 36
	m.StepsLeft = b
	return 0
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	u = bt
	goto l
m:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	v = bv
	goto n
o:
	m.StepsLeft = b - 1
	bx = Fn1684(m, v, 53)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		ao = i
		ap = j
		aq = d
		ar = R
		as = S
		at = T
		au = U
		av = 0
		goto e
	}
	c = bx
	goto p
q:
	if c != 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		*(*int64)(unsafe.Add(a, uint32(c))) = q
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
		V = 0
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
		*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(V)
		bA = 65535
		*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(bA)
		bB = 176
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bB)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
		w = base.B2i32(d < V)
		goto r
	}
	m.StepsLeft = b
	return 0
s:
	if w != 0 {
		goto f
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(j)+32)))
	if bD == d&65535 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = W + d*12
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if bE&32 == 0 {
		goto G
	}
	if d == 0 {
		goto H
	}
	ay = 0
	if 4 <= uint32(d) {
		goto I
	}
	aB = ay
	aC = h
J:
	aD = d & 3
	aE = aB
	Z = W + aC*12 + 10
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	aF = 1
	aG = int32(uint32(bK^-1)>>5)&aF + aE
	aH = aD - aF
	if aH != 0 {
		aD = aH
		aE = aG
		Z = Z + 12
		goto K
	}
	l = aG
g:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(x)+10)))
	if aa&32 == 0 {
		goto L
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(j)+36)))
	B = bL + (d - l)
	ab = l
	C = aa
h:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t + base.I32_extend16_s(B) + 1
	D = base.B2i32(C&512 == 0)
	ac = B
	ad = ab
	E = C
	F = x
	goto t
G:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(x)+10)))
	B = d
	ab = w
	C = bF
	goto h
H:
	l = 0
	goto g
I:
	az = ay
	k = W + 46
	aA = h
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(k-36))))
	y = -1
	z = 5
	A = 1
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(k-24))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(k-12))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	X = int32(uint32(bG^y)>>(uint(z)%32))&A + az + int32(uint32(bH^y)>>(uint(z)%32))&A + int32(uint32(bI^y)>>(uint(z)%32))&A + int32(uint32(bJ^y)>>(uint(z)%32))&A
	Y = aA + 4
	if d&32764 != Y {
		az = X
		k = k + 48
		aA = Y
		goto M
	}
	if d&3 == 0 {
		l = X
		goto g
	}
	aB = X
	aC = Y
	goto J
L:
	B = l
	ab = l
	C = aa
	goto h
u:
	if D != 0 {
		Q = i
		a4 = D
		a5 = ac
		a6 = ad
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	if e&3 == 0 {
		n = e
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bO == 0 {
		goto N
	}
	G = e + 1
	if G&3 == 0 {
		n = G
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bP == 0 {
		r = G
		goto b
	}
	H = e + 2
	if H&3 == 0 {
		n = H
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bQ == 0 {
		r = H
		goto b
	}
	aI = 3
	I = e + aI
	if I&aI == 0 {
		n = I
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bR == 0 {
		r = I
		goto b
	}
	ae = e + 4
	if ae&3 != 0 {
		r = ae
		goto b
	}
	n = ae
a:
	aJ = n - 5
	aK = n - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 4
	aM = aJ + aL
	af = aK + aL
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	aO = -2139062144
	if (16843008-aN|aN)&aO == aO {
		aJ = aM
		aK = af
		goto O
	}
	aP = aM
	ag = af
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 1
	aR = aP + aQ
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bS != 0 {
		aP = aR
		ag = ag + aQ
		goto P
	}
	r = aR
b:
	J = r - e
Q:
	o = J + e
	if E&4 != 0 {
		goto R
	}
	a2 = o
S:
	P = a2 + 1
	ak = J
	al = e
	goto v
N:
	J = 0
	goto Q
R:
	K = o + 1
	if K&3 == 0 {
		p = K
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bT == 0 {
		goto T
	}
	L = o + 2
	if L&3 == 0 {
		p = L
		goto c
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bU == 0 {
		s = L
		goto d
	}
	a8 = 3
	N = o + a8
	if N&a8 == 0 {
		p = N
		goto c
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bV == 0 {
		s = N
		goto d
	}
	O = o + 4
	if O&3 == 0 {
		p = O
		goto c
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bW == 0 {
		s = O
		goto d
	}
	ah = o + 5
	if ah&3 != 0 {
		s = ah
		goto d
	}
	p = ah
c:
	aS = p - 5
	aT = p - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 4
	aV = aS + aU
	ai = aT + aU
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	aX = -2139062144
	if (16843008-aW|aW)&aX == aX {
		aS = aV
		aT = ai
		goto U
	}
	aY = aV
	aj = ai
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 1
	a0 = aY + aZ
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bX != 0 {
		aY = a0
		aj = aj + aZ
		goto V
	}
	s = a0
d:
	a1 = s - K
W:
	a2 = J + (a1 + e) + 1
	goto S
T:
	a1 = 0
	goto W
w:
	m.StepsLeft = b - 1
	bZ = Fn2504(m, i, c, P)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	b0 = m.G1
	if b0 == a3 {
		ao = i
		ap = P
		aq = ak
		ar = c
		as = al
		at = E
		au = F
		av = a3
		goto e
	}
	am = bZ
	goto x
y:
	m.StepsLeft = b
	return am
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	an = b4
	goto B
C:
	m.StepsLeft = b - 1
	b6 = Fn2504(m, Q, c, an)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ao = Q
		ap = an
		aq = a5
		ar = c
		as = a6
		at = E
		au = F
		av = 2
		goto e
	}
	a7 = b6
	goto D
E:
	m.StepsLeft = b
	return a7
F:
	ca = 68
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	m.StepsLeft = b
	return c
}
func Fn2632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bq, br, bs, bt, bu, j, bv, bw, bx, by, bz, bA, g, ap, F int32
	var aq, ar, k, bB, bC, bD, bE, bF, bG, bH, l, bI, as, at, au, h int32
	var R, av, bJ, aw, bK, bL, ax, S, T, U, bM, ay, az, bN, bO, aA int32
	var bP, bQ, aB, d, V, f, bR, aC, n, W, bS, bT, bU, aD, aE, aF int32
	var aG, X, Y, Z, bV, bW, bX, bY, bZ, b0, aH, b1, b2, K, L, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, aI, cb, cc, aJ, cd, ce, cf, cg, ch int32
	var ci, cj, ck, aK, cl, cm, cn, aa, aL, co, aM, G, r, c, cp, N int32
	var cq, aN, cr, cs, o, p, ct, cu, aO, cv, cw, aP, cx, s, cy, cz int32
	var cA, cB, i, cC, aQ, aR, O, H, P, cD, cE, aS, cF, cG, aT, cH int32
	var cI, aU, cJ, cK, Q, ab, ac, ad, aV, cL, cM, ae, aW, aX, aY, af int32
	var ag, ah, ai, cN, aZ, cO, a0, a1, a2, a3, cP, aj, a4, a5, a6, cQ int32
	var a7, cR, cS, cT, cU, cV, a8, cW, cX, t, ak, cY, cZ, c0, c1, c2 int32
	var c3, c4, al, c5, c6, a9, c7, I, ba, bb, c8, bc, c9, da, db, dc int32
	var dd, am, de, bd, df, e, an, dg, dh, di, dj, be, dk, bf, ao, dl int32
	var bg, dm, dn, bh, bi, J, do, bj, bk, bl, bm, dp, dq, dr, ds, dt int32
	var du, bn, dv, dw, dx, dy, u, v, w, x, y, z, A, dz, dA, dB int32
	var dC, dD, dE, q, dF, dG, dH int32
	var dI, B, C, bo, bp, D int64
	E = 0
	bq = m.G1
	if bq == 2 {
		goto h
	}
	g = l0
	ap = l1
	F = l2
	aq = E
	ar = E
	k = E
	B = 0
i:
	bB = m.G1
	if bB == 2 {
		goto j
	}
	l = E
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	h = ap
	R = aq
	av = E
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	T = R
	U = ar
o:
	bM = m.G1
	ay = 0
	if base.B2i32(bM == ay)|base.B2i32(l == ay) != 0 {
		goto p
	}
	aA = U
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	aB = h
s:
	d = aB
	V = T
	f = aA
e:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	n = F
	W = V
u:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	Y = n
	Z = W
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aM = Z
y:
	G = d
	r = Y
	c = aM
c:
	cp = m.G1
	if cp != 0 {
		goto z
	}
	N = base.B2i32(f == 0)
A:
	cq = m.G1
	if cq == 0 {
		goto B
	}
	o = N
	p = r
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
E:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	aP = g
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	s = aP
I:
	cy = m.G1
	if cy != 0 {
		goto J
	}
	C = base.I64_extend_i32_s(c) + 1
K:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
	i = k
M:
	cC = m.G1
	if cC == 0 {
		goto N
	}
	ah = o
	ai = p
O:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(l == 4) != 0 {
		goto P
	}
Q:
	a0 = s
	a1 = ah
	a2 = ai
	a3 = i
	bo = C
R:
	cP = m.G1
	if cP == 0 {
		goto S
	}
	aj = a0
	a4 = a1
	a5 = a2
	a6 = a3
	bp = bo
T:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(l == 5) != 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
h:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 32
	bu = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dI = *(*int64)(unsafe.Add(a, uint32(j)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = bv
	ap = bA
	F = bw
	aq = bx
	ar = by
	k = bz
	B = dI
	goto i
b:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = A
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = D
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 32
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
	l = bH
	goto k
l:
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as)+16)))
	au = 514
	h = as
	R = base.B2i32(at&au != au)
	av = at
	goto m
n:
	if R != 0 {
		goto W
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	bK = base.B2i32(aw != 1)
	if aw == 1 {
		bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
		d = h
		V = bK
		f = bL
		goto e
	}
W:
	ax = 0
	S = av & 1
	if S != 0 {
		d = h
		V = S
		f = ax
		goto e
	}
	T = S
	U = ax
	goto o
p:
	az = 1
	m.StepsLeft = b - 1
	bN = Fn1677(m, h, az)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == az {
		u = g
		v = h
		w = F
		x = T
		y = U
		z = k
		D = B
		A = 0
		goto b
	}
	aA = bN
	goto q
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	aB = bQ
	goto s
t:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	n = aC
	W = base.B2i32(aC&2 == 0)
	goto u
v:
	if W != 0 {
		goto X
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bT == 1 {
		bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
		G = d
		r = n
		c = bU
		goto c
	}
X:
	if n&16 != 0 {
		goto Y
	}
	aG = 0
	X = n & 1
	if X != 0 {
		G = d
		r = X
		c = aG
		goto c
	}
	Y = X
	Z = aG
	goto w
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = base.B2i32(n&1024 == 0)
	if n&1024 == 0 {
		G = d
		r = aE
		c = aD
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	G = aF
	r = aE
	c = aD + aF
	goto c
x:
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	K = d
	L = 1
aa:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto ab
	}
	aI = 0
ac:
	if base.B2i32(b3 == 0)|base.B2i32(aI == 0) != 0 {
		goto ad
	}
	aJ = L
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = 1
	co = m.G1
	if co == aL {
		u = g
		v = d
		w = Y
		x = Z
		y = f
		z = k
		D = B
		A = aL
		goto b
	}
	aM = aa
	goto y
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	K = b1
	L = b2
	goto aa
ag:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = K
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = L
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
	aa = 0
	goto d
ab:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aI = ca
	goto ac
ad:
	m.StepsLeft = b - 1
	cb = Fn1677(m, K, L)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ag
	}
	aJ = cb
	goto ae
af:
	if aJ != 0 {
		ce = *(*int32)(unsafe.Add(a, uint32(K)+12))
		aa = ce
		goto d
	}
	aa = 0
	goto d
z:
	N = G
	goto A
B:
	if N != 0 {
		a0 = g
		a1 = N
		a2 = r
		a3 = k
		bo = B
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	o = aN
	p = base.B2i32(c < cs)
	goto C
D:
	if p != 0 {
		s = g
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 18
	goto E
F:
	aO = 1
	m.StepsLeft = b - 1
	cv = Fn1729(m, o, 16862758, -1, aO, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == aO {
		u = g
		v = o
		w = p
		x = c
		y = f
		z = k
		D = B
		A = 2
		goto b
	}
	aP = cv
	goto G
H:
	m.StepsLeft = b
	return
J:
	C = B
	goto K
L:
	m.StepsLeft = b - 1
	cA = Fn1669(m, C)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		u = s
		v = o
		w = p
		x = c
		y = f
		z = k
		D = C
		A = 3
		goto b
	}
	i = cA
	goto M
N:
	if i == 0 {
		aj = s
		a4 = o
		a5 = p
		a6 = i
		bp = C
		goto T
	}
	if c <= 0 {
		af = o
		ag = p
		goto f
	}
	aQ = c & 3
	aR = 0
	if 4 <= uint32(c) {
		goto ah
	}
	ab = aR
ai:
	ac = ab + f
	ad = ab + i
	aV = aQ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cM)
	ae = 1
	aW = ac + ae
	aX = ad + ae
	aY = aV - ae
	if aY != 0 {
		ac = aW
		ad = aX
		aV = aY
		goto aj
	}
	af = aW
	ag = aX
f:
	ah = af
	ai = ag
	goto O
ah:
	O = aR
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = O + i
	P = O + f
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cE)
	aS = 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(P+aS))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(H+aS))) = uint8(cG)
	aT = 2
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(P+aT))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(H+aT))) = uint8(cI)
	aU = 3
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(P+aU))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(H+aU))) = uint8(cK)
	Q = O + 4
	if c&2147483644 != Q {
		O = Q
		goto ak
	}
	if aQ == 0 {
		af = H
		ag = Q
		goto f
	}
	ab = Q
	goto ai
P:
	aZ = 1
	m.StepsLeft = b - 1
	Fn1800(m, s, i, c, aZ, 1147)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == aZ {
		u = s
		v = ah
		w = ai
		x = c
		y = f
		z = i
		D = C
		A = 4
		goto b
	}
	goto Q
S:
	m.StepsLeft = b
	return
U:
	a7 = 0
	cR = m.G1
	if cR == 2 {
		goto al
	}
	t = aj
	ak = a7
am:
	cY = m.G1
	if cY == 2 {
		goto an
	}
	al = a7
ao:
	c5 = m.G1
	c6 = m.G1
	if c6 != 0 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+17)))
	I = a9
	ba = base.B2i32(c7&144 == 0)
aq:
	if ba != 0 {
		goto ar
	}
	bb = 1
as:
	if bb != 0 {
		goto at
	}
au:
	dc = m.G1
	if dc == 0 {
		goto av
	}
aw:
	am = I
ax:
	de = m.G1
	if de == 0 {
		goto ay
	}
	e = t
	an = am
az:
	dg = m.G1
	if dg == 0 {
		goto aA
	}
	ao = an
aB:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(al == 1) != 0 {
		goto aC
	}
aD:
	dn = m.G1
	if dn == 0 {
		goto aE
	}
a:
	dy = m.G1
	if dy == 1 {
		u = aj
		v = a4
		w = a5
		x = c
		y = f
		z = a6
		D = bp
		A = 5
		goto b
	}
	goto V
al:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(a8)))
	cX = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	t = cW
	ak = cX
	goto am
g:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bm
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bk
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 8
	goto a
an:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	al = c4
	goto ao
ap:
	I = ak
	ba = ak
	goto aq
ar:
	bb = c5
	goto as
at:
	c8 = m.G1
	bc = 0
	if base.B2i32(c8 == bc)|base.B2i32(al == bc) != 0 {
		goto aF
	}
aG:
	da = m.G1
	if da == 0 {
		goto aH
	}
	goto au
aF:
	m.StepsLeft = b - 1
	Fn1730(m, I)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		bk = t
		bl = I
		bm = 0
		goto g
	}
	goto aG
aH:
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	am = db
	goto ax
av:
	dd = 1
	*(*uint16)(unsafe.Add(a, uint32(I)+16)) = uint16(dd)
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 7
	bd = *(*int32)(unsafe.Add(a, uint32(am)+20))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+83)))
	e = bd
	an = df
	goto az
aA:
	if an != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if dh != 0 {
		goto a
	}
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(di)
	dj = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < dj {
		goto aI
	}
aJ:
	be = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(be)
	dk = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = dk + 1
	bf = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if bf == be {
		goto a
	}
	ao = bf
	goto aB
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto aJ
aC:
	m.StepsLeft = b - 1
	Fn1725(m, ao, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dm = m.G1
	if dm == bg {
		bk = e
		bl = ao
		bm = bg
		goto g
	}
	goto aD
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 7
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+164))
	if bi == 0 {
		goto a
	}
	J = bi
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 7
	do = *(*int32)(unsafe.Add(a, uint32(J)+40))
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = do + 1
	bj = *(*int32)(unsafe.Add(a, uint32(J)+164))
	if bj != 0 {
		J = bj
		goto aK
	}
	goto a
	goto a
}
func Fn2663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, a8, a9, ba, bb, bc, p, bd, be, bf, bg, bh, k, an, h, ao int32
	var R, bi, bj, bk, bl, bm, bn, bo, l, bp, bq, ap, br, B, C, bs int32
	var aq, bt, ar, S, bu, bv, bw, bx, by, D, bz, bA, bB, bC, E, i int32
	var as, at, bD, bE, bF, bG, bH, bI, bJ, T, bK, bL, F, d, bM, bN int32
	var G, bO, au, bP, av, bQ, bR, bS, bT, bU, aw, U, bV, bW, q, bX int32
	var ax, bY, bZ, ay, b0, az, b1, b2, aA, b3, aB, aC, V, b4, b5, b6 int32
	var b7, aD, aE, aF, b8, b9, ca, cb, cc, cd, H, ce, cf, cg, I, ch int32
	var W, ci, aG, cj, ck, aH, b, cl, aI, aJ, aK, f, J, j, cm, aL int32
	var aM, aN, X, aO, Y, cn, Z, co, cp, aP, cq, cr, aQ, e, K, cs int32
	var aR, aa, n, ct, cu, cv, aS, aT, aU, ab, cw, cx, cy, cz, cA, cB int32
	var aV, cC, cD, L, N, cE, cF, cG, cH, cI, cJ, cK, cL, aW, cM, cN int32
	var aX, cO, cP, cQ, cR, cS, cT, cU, cV, aY, cW, cX, cY, ac, cZ, aZ int32
	var r, g, c0, ad, o, a0, a1, c1, s, ae, a2, af, ag, ah, c2, a3 int32
	var a4, ai, t, aj, ak, c3, c4, O, c5, c6, P, c7, c8, c9, al, da int32
	var db, dc, dd, de, a5, a6, a7, df, dg, am, dh, di, dj, u, v, w int32
	var x, y, z, dk, dl, dm, dn, do, dp, A, dq, dr, ds int32
	var dt int64
	_, _ = db, dd
	Q = 0
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	k = l0
	an = l1
	h = l2
	ao = Q
	R = Q
m:
	bi = m.G1
	if bi == 2 {
		goto n
	}
	l = Q
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	B = an
	C = ao
q:
	bs = m.G1
	if C != 0 {
		goto r
	}
	aq = 1
s:
	if aq != 0 {
		goto t
	}
	aG = k
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	aH = aG
w:
	b = aH
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
	f = B
	J = C
	j = R
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	Y = J
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	aP = f
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	aQ = aP
F:
	e = aQ
	K = Y
e:
	cs = m.G1
	if cs == 0 {
		goto G
	}
	aa = h
	n = K
H:
	ct = m.G1
	if ct == 0 {
		goto I
	}
	ab = aa
J:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
	aZ = ab
L:
	r = e
	g = aZ
b:
	c0 = m.G1
	if c0 == 0 {
		goto M
	}
	ai = r
	t = g
	aj = n
	ak = j
N:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	O = ai
P:
	c5 = m.G1
	if c5 == 0 {
		goto Q
	}
	P = O
R:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(l == 3) != 0 {
		goto S
	}
	al = P
T:
	da = m.G1
	if da == 0 {
		goto U
	}
	a6 = al
V:
	a7 = a6
W:
	df = m.G1
	if df == 0 {
		goto X
	}
	am = a7
Y:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(l == 4) != 0 {
		goto Z
	}
g:
	dj = m.G1
	if dj == 0 {
		goto aa
	}
c:
	m.StepsLeft = c
	return
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = bd
	an = bh
	h = be
	ao = bf
	R = bg
	goto m
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = z
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = u
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
	m.StepsLeft = c
	return
n:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	l = bo
	goto o
p:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	dt = int64(*(*uint16)(unsafe.Add(a, uint32(bq)+16)))
	if int64(1)<<(uint(dt)%64)&-6148914691236517206 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	br = int32(*(*int16)(unsafe.Add(a, uint32(ap)+16)))
	B = ap
	C = base.B2i32(br < 0)
	goto q
r:
	aq = bs
	goto s
t:
	bt = m.G1
	ar = 0
	if base.B2i32(bt == ar)|base.B2i32(l == ar) != 0 {
		goto ab
	}
	W = k
ac:
	ci = m.G1
	if ci == 0 {
		b = W
		goto x
	}
	aG = W
	goto u
ab:
	S = 0
	bu = m.G1
	if bu == 2 {
		goto ad
	}
	E = k
	i = 36
	as = S
	at = S
ae:
	bD = m.G1
	if bD == 2 {
		goto af
	}
	T = S
ag:
	bK = m.G1
	if bK == 0 {
		goto ah
	}
	F = as
	d = at
ai:
	bM = m.G1
	if bM == 0 {
		goto aj
	}
	G = E
ak:
	bO = m.G1
	if G != 0 {
		goto al
	}
	au = 1
am:
	if au != 0 {
		goto an
	}
ao:
	bS = m.G1
	if bS == 0 {
		goto ap
	}
h:
	bU = m.G1
	if bU == 0 {
		goto aq
	}
	U = G
ar:
	bV = m.G1
	if bV == 0 {
		goto as
	}
	q = F
at:
	bX = m.G1
	if q != 0 {
		goto au
	}
	ax = 1
av:
	if ax != 0 {
		goto aw
	}
	aA = q
ax:
	b3 = m.G1
	if b3 == 0 {
		goto ay
	}
	aC = aA
az:
	V = aC
aA:
	b4 = m.G1
	if b4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ch = m.G1
	if ch == 1 {
		u = k
		v = B
		w = h
		x = C
		y = R
		z = 0
		goto a
	}
	W = I
	goto ac
ad:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	bA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bz
	i = bA
	as = bC
	at = bB
	goto ae
i:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aF
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aD
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aE
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	I = 0
	goto d
af:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	T = bJ
	goto ag
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(0 < i)
	d = bL
	goto ai
aj:
	if F != 0 {
		U = E
		goto ar
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	G = base.B2i32(bN&144 == 0)
	goto ak
al:
	au = bO
	goto am
an:
	bP = m.G1
	av = 0
	if base.B2i32(bP == av)|base.B2i32(T == av) != 0 {
		goto aC
	}
aD:
	bR = m.G1
	if bR == 0 {
		goto h
	}
	goto ao
aC:
	m.StepsLeft = c - 1
	Fn1730(m, d)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aD = G
		aE = F
		aF = 0
		goto i
	}
	goto aD
ap:
	bT = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bT)
	goto h
aq:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw
	I = aw
	goto d
as:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q = base.B2i32(i <= bW)
	goto at
au:
	ax = bX
	goto av
aw:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(T == 1) != 0 {
		goto aE
	}
	az = q
aF:
	b1 = m.G1
	if b1 == 0 {
		goto aG
	}
	aA = az
	goto ax
aE:
	m.StepsLeft = c - 1
	bZ = Fn1726(m, d, i, 0)
	a = m.M
	c = m.StepsLeft
	ay = 1
	b0 = m.G1
	if b0 == ay {
		aD = U
		aE = q
		aF = ay
		goto i
	}
	az = bZ
	goto aF
aG:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = b2
	goto aA
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = aB
	goto az
aB:
	b5 = 32768
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if V == 0 {
		goto aH
	}
	if i != 0 {
		goto aI
	}
aJ:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = b7
	goto d
aH:
	I = 0
	goto d
aI:
	base.MemoryFill(m, V, int32(0), i)
	goto aJ
v:
	ck = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aH = ck
	goto w
y:
	if b == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+16)))
	aK = 514
	f = aI
	J = aJ
	j = base.B2i32(aJ&aK != aK)
	goto z
A:
	if j == 0 {
		goto aK
	}
	X = J & 1
	if X != 0 {
		e = f
		K = X
		goto e
	}
	aO = X
aL:
	Y = aO
	goto B
aK:
	aL = J & 1
	if aL != 0 {
		e = f
		K = aL
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	aN = base.B2i32(aM != 1)
	if aM != 1 {
		aO = aN
		goto aL
	}
	e = f
	K = aN
	goto e
C:
	Z = 1
	m.StepsLeft = c - 1
	co = Fn1677(m, f, Z)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == Z {
		u = b
		v = f
		w = h
		x = Y
		y = j
		z = Z
		goto a
	}
	aP = co
	goto D
E:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = cr
	goto F
G:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	aa = base.B2i32(aR&2 == 0)
	n = aR
	goto H
I:
	if aa != 0 {
		goto aM
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if cu == 1 {
		cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
		r = e
		g = cv
		goto b
	}
aM:
	if n&16 != 0 {
		goto aN
	}
	aU = 0
	if n&1 != 0 {
		r = e
		g = aU
		goto b
	}
	ab = aU
	goto J
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n&1024 == 0 {
		r = e
		g = aS
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	r = aT
	g = aS + aT
	goto b
K:
	cx = m.G1
	if cx == 2 {
		goto aO
	}
	L = e
	N = 1
aP:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto aQ
	}
	aW = 0
aR:
	if base.B2i32(cE == 0)|base.B2i32(aW == 0) != 0 {
		goto aS
	}
	aX = N
aT:
	cO = m.G1
	if cO == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = m.G1
	if cZ == 1 {
		u = b
		v = e
		w = ab
		x = n
		y = j
		z = 2
		goto a
	}
	aZ = ac
	goto L
aO:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aV)))
	cD = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	L = cC
	N = cD
	goto aP
aV:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = L
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = N
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	ac = 0
	goto f
aQ:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aW = cL
	goto aR
aS:
	m.StepsLeft = c - 1
	cM = Fn1677(m, L, N)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aV
	}
	aX = cM
	goto aT
aU:
	if aX != 0 {
		cP = *(*int32)(unsafe.Add(a, uint32(L)+12))
		ac = cP
		goto f
	}
	ac = 0
	goto f
M:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad - 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o != 0 {
		goto aW
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = g + c1
	ae = j
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a2 <= s {
		goto aX
	}
	af = a2 - s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	if af == 0 {
		ah = o
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, ag, ag+s, af)
	ah = ag
k:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c2 != 0 {
		goto c
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ai = base.B2i32(a4 == a3)
	t = a4
	aj = ah
	ak = ae
	goto N
aW:
	if ad < 2 {
		s = g
		ae = j
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = ad<<2 - 8
	if a1 != 0 {
		goto aY
	}
aZ:
	s = g + a0
	ae = a0
	goto j
aY:
	base.MemoryCopy(m, o, o+4, a1)
	goto aZ
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ah = o
	goto k
O:
	if ai != 0 {
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[12]))
	O = base.B2i32(c4 == 0)
	goto P
Q:
	if O != 0 {
		a7 = O
		goto W
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[13]))
	P = c6
	goto R
S:
	m.StepsLeft = c - 1
	c8 = m.T0[P].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		u = b
		v = P
		w = t
		x = aj
		y = ak
		z = 3
		goto a
	}
	al = c8
	goto T
U:
	db = 18699368
	dc = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = dc - al
	dd = 18699404
	de = *(*int32)(unsafe.Add(a, _consts[15]))
	a5 = de - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = a5
	a6 = a5
	goto V
X:
	dg = *(*int32)(unsafe.Add(a, _consts[16]))
	am = dg
	goto Y
Z:
	m.StepsLeft = c - 1
	m.T0[am].(func(*base.Module, int32))(m, t)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		u = b
		v = am
		w = t
		x = aj
		y = ak
		z = 4
		goto a
	}
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto c
}
func Fn2781(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, aO, h, K, X, Y int32
	var L, aP, aQ, aR, aS, aT, aU, aV, e, aW, Z, v, N, aX, aa, ab int32
	var ac, c, ad, aY, ae, aZ, w, f, o, a0, a1, x, a2, af, a3, ag int32
	var a4, a5, y, a6, a7, z, a8, a9, ah, ba, O, bb, bc, bd, be, bf int32
	var ai, aj, ak, A, bg, bh, s, bi, bj, bk, al, P, am, an, Q, bl int32
	var ao, B, R, bm, ap, aq, ar, d, as, bn, at, bo, C, g, p, bp int32
	var bq, D, br, bs, au, bt, bu, E, bv, bw, F, bx, by, bz, S, bA int32
	var bB, bC, bD, bE, av, aw, ax, G, bF, bG, t, bH, bI, bJ, ay, bK int32
	var bL, az, T, aA, H, U, bM, bN, I, bO, bP, J, bQ, bR, bS, V int32
	var bT, bU, bV, bW, bX, aB, aC, aD, aE, bY, bZ, W, b0, b1, i, j int32
	var k, l, n, b2, b3, b4, b5, b6, b7, u, b8, b9, ca int32
	_, _, _, _, _, _ = bc, be, bB, bD, bU, bW
	q = 0
	aF = m.G1
	if aF == 2 {
		goto c
	}
	h = l0
	K = q
	X = q
	Y = q
	L = q
d:
	aP = m.G1
	if aP == 2 {
		goto e
	}
	e = q
f:
	aW = m.G1
	if aW == 0 {
		goto g
	}
	v = X
	N = Y
h:
	aX = m.G1
	if v != 0 {
		goto i
	}
	aa = 1
j:
	if aa != 0 {
		goto k
	}
	P = K
	am = v
	an = N
	Q = L
l:
	bl = m.G1
	if bl == 0 {
		goto m
	}
	B = am
	R = an
n:
	bm = m.G1
	if B != 0 {
		goto o
	}
	ap = 1
p:
	if ap != 0 {
		goto q
	}
	T = P
	aA = B
	H = R
	U = Q
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	I = aA
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	J = I
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 6) != 0 {
		goto w
	}
	V = H
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	aC = J
z:
	aD = aC
	aE = V
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	W = aD
C:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto D
	}
b:
	m.StepsLeft = b
	return
c:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = aK
	K = aL
	X = aM
	Y = aO
	L = aN
	goto d
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = n
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	m.StepsLeft = b
	return
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+40))
	v = base.B2i32(Z == 0)
	N = Z
	goto h
i:
	aa = aX
	goto j
k:
	ab = K
	ac = v
	c = N
	ad = L
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY == 0 {
		goto F
	}
	w = ab
	f = ac
	o = ad
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
	x = w
I:
	a2 = m.G1
	af = 0
	if base.B2i32(a2 == af)|base.B2i32(e == af) != 0 {
		goto J
	}
K:
	ag = x
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	y = ag
N:
	a6 = m.G1
	if a6 == 0 {
		goto O
	}
	z = y
P:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	O = o
R:
	bb = m.G1
	if bb == 0 {
		goto S
	}
	aj = z
T:
	ak = aj
	A = O
U:
	bg = m.G1
	if bg == 0 {
		goto V
	}
	s = ak
W:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	al = c
aa:
	P = s
	am = f
	an = al
	Q = A
	goto l
F:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = base.B2i32(ae == 0)
	f = aZ
	o = ae
	goto G
H:
	if w != 0 {
		ag = w
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = a1
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = x
		j = f
		k = c
		l = o
		n = 0
		goto a
	}
	goto K
M:
	a5 = *(*int32)(unsafe.Add(a, _consts[12]))
	y = base.B2i32(a5 == 0)
	goto N
O:
	if y != 0 {
		ak = y
		A = o
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[13]))
	z = a7
	goto P
Q:
	m.StepsLeft = b - 1
	a9 = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ah = 1
	ba = m.G1
	if ba == ah {
		i = z
		j = f
		k = c
		l = o
		n = ah
		goto a
	}
	O = a9
	goto R
S:
	bc = 18699368
	bd = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bd - O
	be = 18699404
	bf = *(*int32)(unsafe.Add(a, _consts[15]))
	ai = bf - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ai
	aj = ai
	goto T
V:
	bh = *(*int32)(unsafe.Add(a, _consts[16]))
	s = bh
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		i = s
		j = f
		k = c
		l = A
		n = 2
		goto a
	}
	goto Y
Z:
	if f != 0 {
		ab = s
		ac = f
		c = f
		ad = A
		goto E
	}
	al = f
	goto aa
m:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+44))
	B = base.B2i32(ao == 0)
	R = ao
	goto n
o:
	ap = bm
	goto p
q:
	aq = P
	ar = B
	d = R
	as = Q
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = m.G1
	if bn == 0 {
		goto ac
	}
	C = aq
	g = ar
	p = as
ad:
	bp = m.G1
	if bp == 0 {
		goto ae
	}
	D = C
af:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
ah:
	au = D
ai:
	bt = m.G1
	if bt == 0 {
		goto aj
	}
	E = au
ak:
	bv = m.G1
	if bv == 0 {
		goto al
	}
	F = E
am:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 4) != 0 {
		goto an
	}
	S = p
ao:
	bA = m.G1
	if bA == 0 {
		goto ap
	}
	aw = F
aq:
	ax = aw
	G = S
ar:
	bF = m.G1
	if bF == 0 {
		goto as
	}
	t = ax
at:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 5) != 0 {
		goto au
	}
av:
	bJ = m.G1
	if bJ == 0 {
		goto aw
	}
	ay = d
ax:
	bK = m.G1
	if bK == 0 {
		goto ay
	}
	az = g
az:
	T = t
	aA = az
	H = ay
	U = G
	goto r
ac:
	at = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	C = base.B2i32(at == 0)
	g = bo
	p = at
	goto ad
ae:
	if C != 0 {
		au = C
		goto ai
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = bq
	goto af
ag:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		i = D
		j = g
		k = d
		l = p
		n = 3
		goto a
	}
	goto ah
aj:
	bu = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.B2i32(bu == 0)
	goto ak
al:
	if E != 0 {
		ax = E
		G = p
		goto ar
	}
	bw = *(*int32)(unsafe.Add(a, _consts[13]))
	F = bw
	goto am
an:
	m.StepsLeft = b - 1
	by = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		i = F
		j = g
		k = d
		l = p
		n = 4
		goto a
	}
	S = by
	goto ao
ap:
	bB = 18699368
	bC = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bC - S
	bD = 18699404
	bE = *(*int32)(unsafe.Add(a, _consts[15]))
	av = bE - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = av
	aw = av
	goto aq
as:
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
	t = bG
	goto at
au:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		i = t
		j = g
		k = d
		l = G
		n = 5
		goto a
	}
	goto av
aw:
	if g != 0 {
		aq = t
		ar = g
		d = g
		as = G
		goto ab
	}
	ay = g
	goto ax
ay:
	bL = base.B2i32(h == 0)
	if h == 0 {
		goto b
	}
	az = bL
	goto az
s:
	bN = *(*int32)(unsafe.Add(a, _consts[12]))
	I = base.B2i32(bN == 0)
	goto t
u:
	if I != 0 {
		aD = I
		aE = H
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, _consts[13]))
	J = bP
	goto v
w:
	m.StepsLeft = b - 1
	bR = m.T0[J].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = T
		j = J
		k = H
		l = U
		n = 6
		goto a
	}
	V = bR
	goto x
y:
	bU = 18699368
	bV = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bV - V
	bW = 18699404
	bX = *(*int32)(unsafe.Add(a, _consts[15]))
	aB = bX - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aB
	aC = aB
	goto z
B:
	bZ = *(*int32)(unsafe.Add(a, _consts[16]))
	W = bZ
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = T
		j = W
		k = aE
		l = U
		n = 7
		goto a
	}
	goto b
	goto b
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bo, bp, bq, br, bs, d, bt, bu, bv, bw, bx, by, bz, bA, B int32
	var l, p, ao, ap, aq, C, ar, bB, bC, bD, bE, bF, bG, bH, q, bI int32
	var bJ, as, T, at, au, bK, av, U, b, r, aw, bL, V, ax, D, bM int32
	var E, s, ay, W, az, aA, aB, aC, bN, bO, t, bP, bQ, aD, bR, j int32
	var aE, aF, u, bS, aG, aH, aI, X, Y, e, f, Z, aJ, aK, aL, aa int32
	var aM, v, aN, F, aO, ab, aP, aQ, ac, G, aR, aS, aT, aU, aV, aW int32
	var bT, aX, g, ad, bU, aY, ae, aZ, bV, af, H, n, bW, a0, bX, bY int32
	var bZ, a1, I, k, b0, b1, J, b2, b3, K, b4, b5, a2, b6, ag, b7 int32
	var b8, b9, ca, cb, a3, a4, a5, ah, cc, cd, L, ce, cf, a6, a7, cg int32
	var ch, ci, cj, ai, ck, cl, o, aj, w, a8, cm, x, a9, cn, ba, y int32
	var bb, ak, bc, bd, be, bf, co, cp, z, cq, cr, bg, cs, ct, cu, N int32
	var O, P, Q, cv, cw, cx, cy, cz, cA, h, cB, cC, cD int32
	var cE, al, am, cF, cG, cH, bh, bi, bj, bk, A, R, cI, cJ, an, bl int64
	var cK, bm, bn, cL, cM, S int64
	_, _ = b8, ca
	i = 0
	bo = m.G1
	if bo == 2 {
		goto g
	}
	B = l0
	l = l1
	p = l2
	ao = i
	ap = i
	aq = i
	C = i
	ar = i
	al = 0
h:
	bB = m.G1
	if bB == 2 {
		goto i
	}
	q = i
j:
	bI = m.G1
	if bI == 0 {
		goto k
	}
	av = ao
	U = ap
	b = aq
	r = ar
	aw = i
l:
	bL = m.G1
	if bL == 0 {
		goto m
	}
	af = av
	H = U
	n = C
	A = al
n:
	bW = m.G1
	a0 = 0
	if base.B2i32(bW == a0)|base.B2i32(q == a0) != 0 {
		goto o
	}
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	I = af
	k = H
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	J = I
t:
	b2 = m.G1
	if b2 == 0 {
		goto u
	}
	K = J
v:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
	ag = n
x:
	b7 = m.G1
	if b7 == 0 {
		goto y
	}
	a4 = K
z:
	a5 = a4
	ah = ag
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	L = a5
C:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
E:
	a6 = L
	a7 = ah
F:
	cg = m.G1
	if cg == 0 {
		goto G
	}
	an = A
H:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
	ai = k
J:
	ck = m.G1
	if ck == 0 {
		goto K
	}
b:
	cu = m.G1
	if cu == 0 {
		goto L
	}
M:
	m.StepsLeft = c
	return
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 40
	bs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cE = *(*int64)(unsafe.Add(a, uint32(d)+24))
	by = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = bt
	l = bA
	p = bu
	ao = bv
	ap = bw
	aq = bx
	C = bz
	ar = by
	al = cE
	goto h
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = Q
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = P
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 40
	m.StepsLeft = c
	return
i:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	q = bH
	goto j
k:
	bJ = m.G0
	as = bJ - 16
	m.G0 = as
	T = p<<5 + l
	at = T + 12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	bK = *(*int32)(unsafe.Add(a, uint32(T+20)))
	av = at
	U = base.B2i32(bK < au)
	b = T + 8
	r = as
	aw = au
	goto l
m:
	if U == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	D = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bM = m.G0
	E = bM - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	W = ay & 255
	if 0 <= ay {
		goto O
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	aA = az & 255
	if 0 <= az {
		goto P
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	if 0 <= aB {
		goto Q
	}
	aC = 1
	m.StepsLeft = c - 1
	bN = Fn2902(m, s+aC, E+8)
	a = m.M
	c = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO & 2147483647
	t = (bN + aC) & 255
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	m.StepsLeft = c - 1
	bP = Fn2902(m, t+s, b+24)
	a = m.M
	c = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = bP + bQ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	m.G0 = E + 16
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = bR
	aE = C
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j < D {
		goto S
	}
	X = j
	Y = aE
	am = 1
T:
	e = X + ax
	f = r + 8
	Z = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= Z {
		goto U
	}
	aJ = 255
	aK = Z & aJ
	aL = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aa = aL & aJ
	if 0 <= aL {
		goto V
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	v = (aM&127 | aK<<14) & 2080895
	if 0 <= aM {
		goto W
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	F = (aa<<14 | aN&127) & 2080895
	if 0 <= aN {
		goto X
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ab = aO | v<<14
	aP = base.I32_extend8_s(aO)
	if 0 <= aP {
		goto Y
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	ac = aQ&255 | F<<14
	G = F | v<<7
	if 0 <= aQ {
		goto Z
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	aS = aR&255 | ab<<14
	if 0 <= aR {
		goto aa
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	aV = aU&255 | ac<<14
	aW = aS & 2080895
	if 0 <= aU {
		goto ab
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	aX = 15
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aV<<8&532709120|(bT|aW<<(uint(aX)%32))) | base.I64_extend_i32_u(int32(uint32(aP)>>3)&aX|G<<4)<<32
	g = 9
a:
	ad = g + X
	if ad < aw {
		goto ac
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bU == 0 {
		goto b
	}
	aY = Y
	bk = am
ad:
	ae = p + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	bV = base.B2i32(aZ <= ae)
	if aZ <= ae {
		goto b
	}
	af = bV
	H = ae
	n = aY
	A = bk
	goto n
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aY = C
	bk = al
	goto ad
O:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	t = 2
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W<<7&16256 | aA
	t = 3
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA<<7&16256 | W<<14&2080768 | aB
	t = 4
	goto d
S:
	aF = j + ax
	u = 0
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(u+aF))))
	if bS != 0 {
		goto af
	}
	aG = u + 1
	if j+(0-D)+aG != 0 {
		u = aG
		goto ae
	}
	aH = D - j
	aI = D
ag:
	X = aI
	Y = aF
	am = base.I64_extend_i32_u(aH + 1)
	goto T
af:
	aH = u
	aI = j + u
	goto ag
U:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(Z) & 255
	g = 1
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aK<<7&16256 | aa)
	g = 2
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(v | aa<<7&16256)
	g = 3
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(F | v<<7)
	g = 4
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ab|F<<7) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
	g = 5
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ac|ab<<7&266354560) | base.I64_extend_i32_u(int32(uint32(G)>>18))<<32
	g = 6
	goto a
aa:
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aS&-266354561|ac<<(uint(aT)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(G)>>11))<<32
	g = aT
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aV&-266354561|aW<<7) | base.I64_extend_i32_u(int32(uint32(G)>>4))<<32
	g = 8
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	cF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cG = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF + cG
	cH = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	bh = cH + am
	bi = 2147483393
	if bh < bi {
		goto ah
	}
	bj = bi
ai:
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(bj)
	j = ad
	aE = Y
	goto R
ah:
	bj = bh
	goto ai
o:
	m.StepsLeft = c - 1
	Fn2904(m, B, l, H)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		N = af
		O = H
		P = n
		S = A
		Q = 0
		goto c
	}
	goto p
q:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bZ != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	I = base.B2i32(a1 == 0)
	k = a1
	goto r
s:
	if I != 0 {
		a6 = I
		a7 = n
		goto F
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[12]))
	J = base.B2i32(b1 == 0)
	goto t
u:
	if J != 0 {
		a5 = J
		ah = n
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[13]))
	K = b3
	goto v
w:
	m.StepsLeft = c - 1
	b5 = m.T0[K].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	a2 = 1
	b6 = m.G1
	if b6 == a2 {
		N = K
		O = k
		P = n
		S = A
		Q = a2
		goto c
	}
	ag = b5
	goto x
y:
	b8 = 18699368
	b9 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = b9 - ag
	ca = 18699404
	cb = *(*int32)(unsafe.Add(a, _consts[15]))
	a3 = cb - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = a3
	a4 = a3
	goto z
B:
	cd = *(*int32)(unsafe.Add(a, _consts[16]))
	L = cd
	goto C
D:
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32))(m, k)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		N = L
		O = k
		P = ah
		S = A
		Q = 2
		goto c
	}
	goto E
G:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	cI = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	an = cI + (base.I64_extend_i32_s(p)<<31 + cJ<<37) + 68719476736
	goto H
I:
	m.StepsLeft = c - 1
	ci = Fn2910(m, B, an)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		N = a6
		O = k
		P = a7
		S = an
		Q = 3
		goto c
	}
	ai = ci
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai == 0 {
		goto b
	}
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = m.G0
	o = cl - 16
	m.G0 = o
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	y = *(*int32)(unsafe.Add(a, uint32(aj)))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	ak = bb & 255
	if 0 <= bb {
		goto al
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	bd = bc & 255
	if 0 <= bc {
		goto am
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	if 0 <= be {
		goto an
	}
	bf = 1
	m.StepsLeft = c - 1
	co = Fn2902(m, y+bf, o+8)
	a = m.M
	c = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp & 2147483647
	z = (co + bf) & 255
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	m.StepsLeft = c - 1
	cq = Fn2902(m, z+y, b+24)
	a = m.M
	c = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = cq + cr
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
f:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = o + 16
	if ct == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
ao:
	bl = 2147483393
	cK = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	bm = cK + base.I64_extend_i32_s(x+1)
	if bl <= bm {
		goto ap
	}
	bn = bm
aq:
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(bn)
	m.StepsLeft = c - 1
	cs = Fn2902(m, a9, o+8)
	a = m.M
	c = m.StepsLeft
	cL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cM = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL + cM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs + w + x
	goto f
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if w < a8 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto f
ar:
	cm = *(*int32)(unsafe.Add(a, uint32(aj)))
	x = 0
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = x + (cm + w)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cn != 0 {
		goto ao
	}
	ba = x + 1
	if w-a8+ba != 0 {
		x = ba
		goto at
	}
	goto as
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	z = 2
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak<<7&16256 | bd
	z = 3
	goto e
an:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd<<7&16256 | ak<<14&2080768 | be
	z = 4
	goto e
ap:
	bn = bl
	goto aq
L:
	m.G0 = r + 16
	goto M
}
func Fn2983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, aV, aW, aX, aY, aZ, k, a0, a1, a2, a3, a4, a5, a6, o, e int32
	var b, d, ad, L, ae, a7, a8, a9, ba, bb, bc, bd, N, be, bf, af int32
	var bg, bh, bi, y, f, bj, O, P, bk, ag, p, ah, z, bl, bm, Q int32
	var bn, ai, bo, bp, u, R, bq, br, bs, aj, bt, S, ak, al, bu, T int32
	var U, A, B, C, bv, am, bw, bx, D, by, bz, bA, an, ao, E, q int32
	var v, bB, V, ap, W, aq, ar, bC, F, bD, bE, as, bF, r, bG, l int32
	var at, au, bH, av, X, aw, ax, ay, g, h, Y, az, aA, aB, Z, aC int32
	var w, aD, G, aE, aa, aF, aG, ab, H, aH, aI, aJ, aK, aL, aM, bI int32
	var aN, i, bJ, I, j, bK, aO, aP, aQ, aR, bL, bM, bN, bO, bP, bQ int32
	var n, bR, bS, bT int32
	var bU, x, s, aS, ac, J, K, aT, aU int64
	t = 0
	aV = m.G1
	if aV == 2 {
		goto g
	}
	o = l0
	e = l1
	b = l2
	d = l3
	ad = t
	L = t
	ae = t
	x = 0
h:
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	N = t
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	y = ad
	f = ae
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	p = y
	ah = t
	z = L
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	A = e
	B = p
	C = z
	J = x
p:
	bv = m.G1
	am = 0
	if base.B2i32(bv == am)|base.B2i32(N == am) != 0 {
		goto q
	}
	D = B
r:
	by = m.G1
	if by != 0 {
		goto s
	}
	if D != 0 {
		j = D
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = bz
	ao = bA
t:
	E = D
	q = an
	K = J
	v = ao
c:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	W = v
	aq = E
	ar = q
	aT = K
v:
	bC = m.G1
	if bC != 0 {
		goto w
	}
	F = f + 4
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(N == 1) != 0 {
		goto y
	}
	r = F
z:
	bG = m.G1
	if bG == 0 {
		goto A
	}
B:
	j = r
a:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 36
	aZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bU = *(*int64)(unsafe.Add(a, uint32(k)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = a0
	e = a6
	b = a1
	d = a2
	ad = a3
	L = a4
	ae = a5
	x = bU
	goto h
f:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aR
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = aU
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 36
	m.StepsLeft = c
	return 0
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	N = bd
	goto j
k:
	bf = m.G0
	af = bf - 16
	m.G0 = af
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	y = base.B2i32(bi != 2)
	f = af
	goto l
m:
	if y != 0 {
		W = e
		aq = y
		ar = L
		aT = x
		goto v
	}
	O = 25
	if e < 0 {
		j = O
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if P == 0 {
		j = O
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if bk <= e {
		j = O
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+56))
	p = ag
	ah = base.B2i32(ag == 0)
	z = P
	goto n
o:
	if ah == 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)+20))
	u = *(*int32)(unsafe.Add(a, uint32(bp+e<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if bq != 0 {
		T = R
		ac = x
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(R)+24))
	br = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(br)+24))
	bs = base.B2i32(s != aS)
	if s != aS {
		T = bs
		ac = s
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bt = base.B2i32(aj <= 0)
	if aj <= 0 {
		T = bt
		ac = s
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if S != 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+36))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	bu = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = S
	q = al
	K = s
	v = bu
	goto c
D:
	if e != 0 {
		goto F
	}
	Q = 0
G:
	bn = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ai = Q + bn
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	bo = *(*int32)(unsafe.Add(a, uint32(p+e<<2)+24))
	E = p
	q = ai
	K = x
	v = bo - Q
	goto c
F:
	bm = *(*int32)(unsafe.Add(a, uint32(p+e<<2+20)))
	Q = bm
	goto G
E:
	A = u + 20
	B = S + 24
	C = f + 8
	J = s
	goto p
d:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	E = T
	q = U
	K = ac
	v = U
	goto c
q:
	m.StepsLeft = c - 1
	bw = Fn2821(m, A, J, B, b, C)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		aO = A
		aP = B
		aQ = C
		aU = J
		aR = 0
		goto f
	}
	D = bw
	goto r
s:
	an = C
	ao = A
	goto t
u:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if q != 0 {
		goto H
	}
	ap = V
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	m.StepsLeft = c - 1
	Fn2984(m, o, b, d)
	a = m.M
	c = m.StepsLeft
	j = V
	goto a
H:
	ap = v + q
	goto I
w:
	F = aq
	goto x
y:
	m.StepsLeft = c - 1
	bE = Fn2981(m, o, W, b, F)
	a = m.M
	c = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		aO = W
		aP = F
		aQ = ar
		aU = aT
		aR = as
		goto f
	}
	r = bE
	goto z
A:
	if r != 0 {
		j = r
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l != 0 {
		goto J
	}
	au = 0
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	if at <= 0 {
		goto L
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bH == 1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto B
J:
	au = l + at
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	j = r
	goto a
M:
	av = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	X = av & 255
	if 0 <= av {
		goto N
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	ax = aw & 255
	if 0 <= aw {
		goto O
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	if 0 <= ay {
		goto P
	}
	g = l + 1
	h = f + 8
	Y = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= Y {
		goto Q
	}
	az = 255
	aA = Y & az
	aB = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	Z = aB & az
	if 0 <= aB {
		goto R
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	w = (aC&127 | aA<<14) & 2080895
	if 0 <= aC {
		goto S
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	G = (Z<<14 | aD&127) & 2080895
	if 0 <= aD {
		goto T
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aa = aE | w<<14
	aF = base.I32_extend8_s(aE)
	if 0 <= aF {
		goto U
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	ab = aG&255 | G<<14
	H = G | w<<7
	if 0 <= aG {
		goto V
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	aI = aH&255 | aa<<14
	if 0 <= aH {
		goto W
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	aL = aK&255 | ab<<14
	aM = aI & 2080895
	if 0 <= aK {
		goto X
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	aN = 15
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aL<<8&532709120|(bI|aM<<(uint(aN)%32))) | base.I64_extend_i32_u(int32(uint32(aF)>>3)&aN|H<<4)<<32
	i = 9
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ & 2147483647
	I = i
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l + I + 1
	j = r
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	I = 1
	goto e
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = ax | X<<7&16256
	I = 2
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = X<<14&2080768 | ax<<7&16256 | ay
	I = 3
	goto e
Q:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(Y) & 255
	i = 1
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aA<<7&16256 | Z)
	i = 2
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(w | Z<<7&16256)
	i = 3
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(G | w<<7)
	i = 4
	goto b
U:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aa|G<<7) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	i = 5
	goto b
V:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(ab|aa<<7&266354560) | base.I64_extend_i32_u(int32(uint32(H)>>18))<<32
	i = 6
	goto b
W:
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aI&-266354561|ab<<(uint(aJ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(H)>>11))<<32
	i = aJ
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aL&-266354561|aM<<7) | base.I64_extend_i32_u(int32(uint32(H)>>4))<<32
	i = 8
	goto b
C:
	m.G0 = f + 16
	m.StepsLeft = c
	return j
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7564(m, c)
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
	a6 = Fn5901(m, s)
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
	bb = Fn3227(m, c, y, z)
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
	bf = Fn5901(m, S)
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
	bi = Fn3227(m, c, A, B)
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
	bo = Fn6819(m, g, t, p, T, 0)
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
	bu = Fn3227(m, c, U, D)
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
	bz = Fn5901(m, g)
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
	bC = Fn3124(m, c, V)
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
	Fn4103(m, c)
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
	Fn8601(m, al, aD, 2)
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
func Fn3213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bV = Fn8588(m, bU)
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
	w = 16898753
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
	ci = Fn8728(m)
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
	cm = Fn8830(m, I)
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
	cr = Fn4000(m, 0, J, K, w, l)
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
	cu = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = al
	cv = *(*int32)(unsafe.Add(a, _consts[18]))
	am = cu
	an = cv
	ao = h + 12
	goto ap
aq:
	aZ = 1
	m.StepsLeft = b - 1
	cx = Fn8712(m, am, an, aZ, ao)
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
	cQ = Fn8625(m, A, 141, av, s)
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
	c0 = Fn8777(m, T)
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
	Fn8601(m, aE, 0, bo)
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
func Fn3214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bV = Fn8588(m, bU)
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
	w = 16898753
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
	ci = Fn8728(m)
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
	cm = Fn8830(m, I)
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
	cr = Fn4000(m, 0, J, K, w, l)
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
	cu = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	cv = *(*int32)(unsafe.Add(a, _consts[18]))
	ao = cu
	ap = cv
	aq = h + 12
	goto ap
aq:
	aX = 1
	m.StepsLeft = b - 1
	cx = Fn8712(m, ao, ap, aX, aq)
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
	cQ = Fn8625(m, A, 141, ax, s)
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
	c0 = Fn8777(m, U)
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
	Fn8601(m, aC, 0, bo)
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
func Fn3296(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a7, a8, a9, ba, bb, e, bc, bd, be, bf, bg, bh, bi, c, B int32
	var aa, ab, ac, ad, C, bj, bk, bl, bm, bn, bo, bp, D, bq, br, ae int32
	var af, ag, i, f, bs, p, l, E, F, ah, G, H, I, ai, aj, J int32
	var ak, al, am, an, ao, ap, aq, K, q, r, L, bt, ar, bu, bv, d int32
	var bw, as, at, bx, by, N, au, s, O, j, n, av, aw, bz, bA, ax int32
	var ay, az, t, u, v, w, o, bB, aA, aB, aC, aD, x, k, aE, bC int32
	var P, aF, aG, bD, aH, Q, R, S, T, bE, bF, y, bG, aI, bH, bI int32
	var aJ, U, V, aK, W, bJ, aL, aM, z, aN, aO, aP, aQ, aR, aS, aT int32
	var bK, X, aU, aV, bL, aW, aX, aY, aZ, a0, a1, bM, bN, bO, bP, bQ int32
	var bR, g, bS, bT, bU int32
	var bV, Y, bW, bX, a2, a3, Z, a4, bY, a5, a6, A int64
	h = 0
	a7 = m.G1
	if a7 == 2 {
		goto e
	}
	c = l0
	B = l1
	aa = h
	ab = h
	ac = h
	ad = h
	C = h
	Y = 0
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	D = h
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	ag = h
	i = aa
	f = ad
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	K = i
	q = ab
	r = ac
	L = C
l:
	bt = m.G1
	ar = 0
	if base.B2i32(bt == ar)|base.B2i32(D == ar) != 0 {
		goto m
	}
	d = c
n:
	bw = m.G1
	if bw != 0 {
		goto o
	}
	if d&1 != 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at&16384 == 0 {
		goto q
	}
	N = d + 12
	au = int32(uint32(at)>>15) & 511
r:
	s = N
	O = au<<2 + N
s:
	j = O
	n = s - O
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(s) {
		goto u
	}
	av = 4
	aw = j - av
	bz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bz == 0 {
		j = aw
		n = n + av
		goto t
	}
u:
	if j == s {
		t = j
		u = q
		v = r
		w = n
		o = 0
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j-4)))
	ax = j
	ay = n
	az = 0 - (n + int32(uint32(base.I32_clz(bA))>>3))
v:
	t = ax
	u = q
	v = r
	w = ay
	o = az
b:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	aB = o
x:
	aC = aB
	aD = t
	x = u
	k = v
	aE = w
y:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	aH = aC
	Q = aD
	R = x
	S = k
	T = aE
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	y = aH
C:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(D == 1) != 0 {
		goto D
	}
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	aJ = y
	U = Q
	V = R
	aK = S
	W = T
G:
	bJ = m.G1
	if bJ == 0 {
		goto H
	}
	aP = aJ
	a3 = Y
I:
	aQ = aP
	aR = U
	aS = V
	aT = W
	Z = a3
J:
	bK = m.G1
	if bK == 0 {
		goto K
	}
	a6 = Z
L:
	A = a6
a:
	bL = m.G1
	if bL == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 36
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int64)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = bc
	B = bd
	aa = be
	ab = bi
	ac = bf
	ad = bg
	C = bh
	Y = bV
	goto f
c:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = a1
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aY
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 36
	m.StepsLeft = b
	return 0
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	D = bp
	goto h
i:
	br = m.G0
	ae = br - 16
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = af & 16384
	i = af
	f = ae
	goto j
k:
	if ag == 0 {
		goto N
	}
	l = int32(uint32(i)>>15) & 511
	if l == 0 {
		goto O
	}
	E = c + 12
	if i&16744448 == 0 {
		aC = c
		aD = i
		x = E
		k = l
		aE = C
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l<<2+c+8)))
	ah = base.B2i32(F == 0)
	if F == 0 {
		an = i
		ao = E
		ap = l
		aq = ah
		goto d
	}
	aj = F
	J = int32(uint32(i)>>13) & 2044
	ak = E
	al = l
	am = ah
P:
	t = J
	u = ak
	v = al
	w = am
	o = J - int32(uint32(base.I32_clz(aj))>>3)
	goto b
d:
	K = an
	q = ao
	r = ap
	L = aq
	goto l
Q:
	G = p << 2
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H-4)))
	ai = base.B2i32(I == 0)
	if I == 0 {
		an = G
		ao = H
		ap = p
		aq = ai
		goto d
	}
	aj = I
	J = G
	ak = H
	al = p
	am = ai
	goto P
N:
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if p != 0 {
		goto Q
	}
	A = 0
	goto a
O:
	A = 0
	goto a
m:
	m.StepsLeft = b - 1
	bu = Fn6098(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		aW = c
		aX = K
		aY = q
		aZ = r
		a0 = L
		a1 = 0
		goto c
	}
	d = bu
	goto n
o:
	ax = K
	ay = L
	az = d
	goto v
p:
	as = d >> 31
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d>>1 ^ as - as
	s = f + 12
	O = f + 16
	goto s
q:
	bx = *(*int32)(unsafe.Add(a, uint32(d+16)))
	by = *(*int32)(unsafe.Add(a, uint32(d+12)))
	N = bx
	au = by
	goto r
w:
	aA = base.B2i32(8 < uint32(o))
	if 8 < uint32(o) {
		aH = aA
		Q = t
		R = u
		S = v
		T = w
		goto A
	}
	aB = aA
	goto x
z:
	P = 3
	aF = k & P
	aG = k << 2
	bD = base.B2i32(uint32(P) <= uint32(k-1))
	if uint32(P) <= uint32(k-1) {
		aJ = bD
		U = aF
		V = x
		aK = k
		W = aG
		goto G
	}
	aQ = 0
	aR = aF
	aS = x
	aT = aG
	Z = 0
	goto J
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	y = bF
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, y, 16977586, f)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bH = m.G1
	if bH == aI {
		aW = y
		aX = Q
		aY = R
		aZ = S
		a0 = T
		a1 = aI
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aL = V + W
	aM = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = aM + 4
	if aK&-4 != z {
		aM = z
		goto R
	}
	aN = z - 4
	aO = 2
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(aL+(aN^1073741821)<<(uint(aO)%32)))))
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(aL+(aN^1073741820)<<(uint(aO)%32)))))
	a2 = bW<<32 | bX
	if U == 0 {
		A = a2
		goto a
	}
	aP = z
	a3 = a2
	goto I
K:
	X = aS + (aT - aQ<<2) - 4
	aU = aR
	a4 = Z
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	a5 = bY | a4<<32
	aV = aU - 1
	if aV != 0 {
		X = X - 4
		aU = aV
		a4 = a5
		goto S
	}
	a6 = a5
	goto L
M:
	m.G0 = f + 16
	m.StepsLeft = b
	return A
}
func Fn3405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bB = *(*int32)(unsafe.Add(a, _consts[19]))
	s = bB
	t = ar
	goto F
G:
	if s == 0 {
		goto M
	}
	bD = *(*int32)(unsafe.Add(a, _consts[20]))
	if bD == 0 {
		P = s
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = as
	u = as
	goto H
M:
	P = 18709248
	goto e
I:
	m.StepsLeft = c - 1
	bF = Fn8865(m, u)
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
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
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
	bV = Fn4459(m, y, G, z, A, R, w)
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
	bY = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aF = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn4467(m, b, b)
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
func Fn3531(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bF, bG, bH, bI, bJ, t, bK, bL, bM, bN, bO, bP, e, c, aE int32
	var aF, aG, r, bQ, bR, bS, bT, bU, bV, bW, g, bX, bY, aH, aI, aJ int32
	var aK, s, J, bZ, b0, b1, K, b2, aL, b3, b4, ai, b5, L, b6, aM int32
	var N, b7, aN, b8, O, aj, b9, ak, ca, cb, cc, cd, ce, aO, cf, cg int32
	var al, aP, ch, ci, cj, ck, cl, cm, cn, aQ, co, j, aR, cp, cq, cr int32
	var u, P, aS, cs, v, aT, ct, cu, am, an, cv, aU, aV, cw, cx, aW int32
	var cy, aX, ao, cz, cA, cB, cC, cD, cE, cF, aY, cG, cH, cI, D, aZ int32
	var cJ, Q, cK, a0, R, cL, cM, S, cN, a1, cO, cP, T, cQ, a2, ap int32
	var cR, cS, a3, E, U, cT, a4, aq, cU, a5, ar, a6, F, V, cV, a7 int32
	var as, cW, a8, at, au, av, W, cX, cY, cZ, d, h, G, c0, a9, H int32
	var c1, ba, X, i, c2, aw, c3, c4, c5, c6, c7, w, c8, c9, da, db int32
	var dc, dd, ax, Y, Z, aa, bb, bc, de, df, dg, dh, di, dj, dk, ay int32
	var dl, dm, az, bd, dn, do, dp, ab, ac, aA, dq, be, bf, dr, ds, k int32
	var dt, du, bg, ad, ae, aB, dv, bh, bi, bj, dw, bk, bl, bm, bn, dx int32
	var bo, dy, dz, bp, bq, br, bs, dA, dB, dC, dD, dE, dF, x, dG, dH int32
	var dI, bt, dJ, f, dK, dL, bu, dM, dN, dO, dP, bv, dQ, aC, aD, dR int32
	var dS, y, z, A, I, dT, bw, dU, dV, dW, dX, dY, bx, dZ, d0, af int32
	var by, d1, d2, d3, d4, d5, d6, d7, bz, d8, d9, ag, ah, ea, bA, eb int32
	var ec, bB, ed, ee, ef, eg, eh, ei, ej, bC, ek, el, em, bD, en, bE int32
	var eo, l, n, o, p, q, ep, eq, er, es, et, eu, B, ev, ew, ex int32
	var ey float64
	C = 0
	bF = m.G1
	if bF == 2 {
		goto u
	}
	e = l0
	c = l1
	aE = C
	aF = C
	aG = C
	r = C
v:
	bQ = m.G1
	if bQ == 2 {
		goto w
	}
	g = C
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	aK = aE
	s = aF
	J = aG
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	K = aK
B:
	b2 = m.G1
	aL = 0
	if base.B2i32(b2 == aL)|base.B2i32(g == aL) != 0 {
		goto C
	}
	ai = K
D:
	b5 = m.G1
	if b5 != 0 {
		goto E
	}
	L = base.B2i32(ai == 0)
F:
	b6 = m.G1
	if b6 == 0 {
		goto G
	}
	N = L
H:
	b7 = m.G1
	if b7 == 0 {
		goto I
	}
	aj = N
J:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	Q = aj
L:
	cK = m.G1
	if cK == 0 {
		goto M
	}
	R = Q
h:
	cL = m.G1
	if cL == 0 {
		goto N
	}
	S = R
O:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 2) != 0 {
		goto P
	}
	T = S
Q:
	cQ = m.G1
	if T != 0 {
		goto R
	}
	a2 = 1
S:
	if a2 == 0 {
		d = e
		h = c
		G = T
		goto c
	}
	ap = T
j:
	cR = m.G1
	if cR == 0 {
		goto T
	}
	au = e
	av = c
	W = ap
U:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
W:
	cZ = m.G1
	if cZ == 0 {
		goto X
	}
	d = au
	h = av
	G = W
c:
	c0 = m.G1
	if c0 == 0 {
		goto Y
	}
	X = G
	i = r
Z:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
	f = X
ab:
	dK = m.G1
	if dK == 0 {
		goto ac
	}
ad:
	dL = m.G1
	bu = 0
	if J&base.B2i32(dL == bu) == bu {
		goto ae
	}
af:
	dO = m.G1
	if dO == 0 {
		goto ag
	}
	aD = h
ah:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
aj:
	y = d
	z = aD
	A = f
	I = i
d:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 7) != 0 {
		goto ak
	}
	bE = z
al:
	eo = m.G1
	if eo == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = bK
	c = bP
	aE = bL
	aF = bM
	aG = bN
	r = bO
	goto v
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = q
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	m.StepsLeft = b
	return 0
w:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	g = bW
	goto x
y:
	bY = m.G0
	aH = bY - 16
	m.G0 = aH
	aI = 0
	aJ = base.B2i32(c == aI)
	aK = aJ
	s = aH
	J = aJ | base.B2i32(c&3 != aI)
	goto z
A:
	if J != 0 {
		goto an
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0&31 == 14 {
		y = e
		z = c
		A = c
		I = r
		goto d
	}
an:
	b1 = *(*int32)(unsafe.Add(a, _consts[23]))
	K = b1
	goto B
C:
	m.StepsLeft = b - 1
	b3 = Fn6075(m, c, K)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = e
		n = c
		o = K
		p = r
		q = 0
		goto a
	}
	ai = b3
	goto D
E:
	L = ai
	goto F
G:
	if L != 0 {
		ap = L
		goto j
	}
	aM = c & 1
	if aM != 0 {
		d = e
		h = c
		G = aM
		goto c
	}
	N = base.B2i32(c == 0)
	goto H
I:
	if N != 0 {
		R = N
		goto h
	}
	aN = c & 2
	if aN != 0 {
		R = aN
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	O = b8&31 - 4
	switch O {
	case 0, 6, 11:
		d = e
		h = c
		G = O
		goto c
	default:
		R = O
		goto h
	case 10:
	}
	aj = O
	goto J
K:
	ak = 0
	ca = m.G1
	if ca == 2 {
		goto ao
	}
	al = c
	aP = ak
ap:
	ch = m.G1
	if ch == 2 {
		goto aq
	}
	aQ = ak
ar:
	co = m.G1
	if co == 0 {
		goto as
	}
	u = al
	P = aP
	aS = ak
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	an = P
av:
	cv = m.G1
	aU = 0
	if base.B2i32(cv == aU)|base.B2i32(aQ == aU) != 0 {
		goto aw
	}
	aW = u
ax:
	cy = m.G1
	if cy != 0 {
		goto ay
	}
	aX = base.B2i32(aW != 0)
az:
	ao = aX
k:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = 1
	cJ = m.G1
	if cJ == aZ {
		l = e
		n = c
		o = aj
		p = r
		q = aZ
		goto a
	}
	Q = D
	goto L
ao:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	al = cf
	aP = cg
	goto ap
aB:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = u
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = an
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	D = 0
	goto b
aq:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aQ = cn
	goto ar
as:
	j = *(*int32)(unsafe.Add(a, uint32(al+16)))
	if j&1 != 0 {
		goto l
	}
	aR = j & 2
	if j == 0 {
		goto m
	}
	if aR != 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	switch cp&31 - 4 {
	case 0:
		goto aC
	default:
	case 6:
		goto l
	case 11:
		goto aD
	}
m:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	u = j
	P = cr & 32
	aS = aR
	goto at
aD:
	cq = *(*int32)(unsafe.Add(a, uint32(j+12)))
	D = base.B2i32(cq == 1)
	goto b
aC:
	ey = *(*float64)(unsafe.Add(a, uint32(j+12)))
	D = base.F64_eq(ey, float64(0))
	goto b
l:
	D = base.B2i32(j == 1)
	goto b
au:
	if P != 0 {
		am = P
		goto n
	}
	v = 0
	if base.B2i32(aS == v) == base.B2i32(u == v) {
		ao = v
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	if aT == ct {
		am = v
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, _consts[26]))
	if cu == aT {
		ao = v
		goto k
	}
	am = v
n:
	an = am
	goto av
aw:
	aV = 1
	m.StepsLeft = b - 1
	cw = Fn8623(m, u, aV)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == aV {
		goto aB
	}
	aW = cw
	goto ax
ay:
	aX = an
	goto az
aA:
	D = ao
	goto b
M:
	a0 = base.B2i32(Q == 0)
	if Q == 0 {
		ap = a0
		goto j
	}
	d = e
	h = c
	G = a0
	goto c
N:
	cM = *(*int32)(unsafe.Add(a, _consts[27]))
	S = cM
	goto O
P:
	a1 = 0
	m.StepsLeft = b - 1
	cO = Fn8625(m, c, S, a1, a1)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		l = e
		n = c
		o = S
		p = r
		q = 2
		goto a
	}
	T = cO
	goto Q
R:
	a2 = cQ
	goto S
T:
	cS = *(*int32)(unsafe.Add(a, _consts[24]))
	if c == 0 {
		goto o
	}
	if c&3 != 0 {
		goto o
	}
	E = c + 4
e:
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if U == 0 {
		goto aE
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if cT&8220 != 0 {
		goto aF
	}
	a5 = U
aG:
	ar = a5
aH:
	if e == 0 {
		goto p
	}
	if e&3 != 0 {
		goto p
	}
	F = e + 4
f:
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if V == 0 {
		goto aI
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if cV&8220 != 0 {
		goto aJ
	}
	a8 = V
aK:
	at = a8
aL:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	au = at
	av = ar
	W = cS
	goto U
o:
	switch c {
	case 0:
		E = 18725124
		goto e
	default:
	case 2:
		goto aM
	case 6:
		goto aN
	}
	if c&1 != 0 {
		goto aO
	}
	a3 = 18726620
aP:
	E = a3
	goto e
aN:
	E = 18725120
	goto e
aM:
	E = 18725116
	goto e
aO:
	a3 = 18725052
	goto aP
aE:
	ar = 0
	goto aH
aF:
	a4 = U
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if cU&8220 != 0 {
		a4 = aq
		goto aQ
	}
	a5 = aq
	goto aG
p:
	switch e {
	case 0:
		F = 18725124
		goto f
	default:
	case 2:
		goto aR
	case 6:
		goto aS
	}
	if e&1 != 0 {
		goto aT
	}
	a6 = 18726620
aU:
	F = a6
	goto f
aS:
	F = 18725120
	goto f
aR:
	F = 18725116
	goto f
aT:
	a6 = 18725052
	goto aU
aI:
	at = 0
	goto aL
aJ:
	a7 = V
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(a7+20)))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if cW&8220 != 0 {
		a7 = as
		goto aV
	}
	a8 = as
	goto aK
V:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16995685, s)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		l = au
		n = av
		o = W
		p = r
		q = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if d == 0 {
		goto q
	}
	if d&3 != 0 {
		goto q
	}
	H = d + 4
g:
	c1 = *(*int32)(unsafe.Add(a, uint32(H)))
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ba
	X = c1
	i = ba
	goto Z
q:
	switch d {
	case 0:
		H = 18725124
		goto g
	default:
	case 2:
		goto aW
	case 6:
		goto aX
	}
	if d&1 != 0 {
		goto aY
	}
	a9 = 18726620
aZ:
	H = a9
	goto g
aX:
	H = 18725120
	goto g
aW:
	H = 18725116
	goto g
aY:
	a9 = 18725052
	goto aZ
aa:
	aw = 0
	c3 = m.G1
	if c3 == 2 {
		goto a0
	}
	ax = i
	Y = X
	Z = 14
	aa = 20
	bb = aw
	bc = aw
a1:
	de = m.G1
	if de == 2 {
		goto a2
	}
	ay = aw
a3:
	dl = m.G1
	if dl == 0 {
		goto a4
	}
	ab = ax
	ac = bb
	aA = bc
a5:
	dq = m.G1
	be = 0
	if base.B2i32(dq == be)|base.B2i32(ay == be) != 0 {
		goto a6
	}
	k = ab
a7:
	dt = m.G1
	du = m.G1
	if du != 0 {
		goto a8
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if k&3 != 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad&31 != 26 {
		goto i
	}
	if ad&127002 == 53274 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ad & -131078
	bi = ad
	bj = bg
a9:
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	bk = bi
	bl = bj
	bm = base.B2i32(dw&64 == 0)
ba:
	if bm != 0 {
		goto bb
	}
	bn = 1
bc:
	if bn != 0 {
		goto bd
	}
be:
	dz = m.G1
	if dz == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dJ = m.G1
	if dJ == 1 {
		l = d
		n = h
		o = X
		p = i
		q = 4
		goto a
	}
	f = bt
	goto ab
a0:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 24
	c7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	da = *(*int32)(unsafe.Add(a, uint32(w)+12))
	db = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ax = c8
	Y = dd
	Z = c9
	aa = da
	bb = db
	bc = dc
	goto a1
s:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bs
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aA
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 24
	bt = 0
	goto r
a2:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	ay = dk
	goto a3
a4:
	dm = m.G0
	az = dm - 16
	m.G0 = az
	bd = 12
	dn = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+bd)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+328)))
	ab = dp
	ac = az
	aA = az + bd
	goto a5
a6:
	bf = 1
	m.StepsLeft = b - 1
	dr = Fn4460(m, ab, Y, Z, bf, aa, aA)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == bf {
		bp = ab
		bq = Z
		br = aa
		bs = 0
		goto s
	}
	k = dr
	goto a7
a8:
	bk = Z
	bl = aa
	bm = Y
	goto ba
i:
	ae = int32(uint32(bg-12) >> 2)
	aB = 127
	dv = base.B2i32(uint32(ae) < uint32(aB))
	if uint32(ae) < uint32(aB) {
		goto bg
	}
	bh = aB
bh:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bh<<19 | 1610612736
	bi = dv
	bj = ae
	goto a9
bg:
	bh = ae
	goto bh
bb:
	bn = dt
	goto bc
bd:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ay == 1) != 0 {
		goto bi
	}
bj:
	goto be
bi:
	m.StepsLeft = b - 1
	Fn4461(m, k)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dy = m.G1
	if dy == bo {
		bp = k
		bq = bk
		br = bl
		bs = bo
		goto s
	}
	goto bj
bf:
	m.G0 = ac + 16
	bt = k
	goto r
ac:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = h
	goto ad
ae:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 5) != 0 {
		goto bk
	}
bl:
	goto af
bk:
	m.StepsLeft = b - 1
	Fn4467(m, f, h)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		l = d
		n = h
		o = f
		p = i
		q = 5
		goto a
	}
	goto bl
ag:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 1
	dP = base.B2i32(f == 0)
	if f == 0 {
		y = d
		z = dP
		A = f
		I = i
		goto d
	}
	bv = f & 3
	if bv != 0 {
		y = d
		z = bv
		A = f
		I = i
		goto d
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aC = dQ & 8
	if aC != 0 {
		y = d
		z = aC
		A = f
		I = i
		goto d
	}
	aD = aC
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8431(m, f)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		l = d
		n = aD
		o = f
		p = i
		q = 6
		goto a
	}
	goto aj
ak:
	bw = 0
	dU = m.G1
	if dU == 2 {
		goto bm
	}
	af = y
	by = bw
bn:
	d1 = m.G1
	if d1 == 2 {
		goto bo
	}
	bz = bw
bp:
	d8 = m.G1
	if d8 == 0 {
		goto bq
	}
	ah = by
br:
	ea = m.G1
	bA = 0
	if base.B2i32(ea == bA)|base.B2i32(bz == bA) != 0 {
		goto bs
	}
	bB = af
bt:
	ed = m.G1
	if ed == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	en = m.G1
	if en == 1 {
		l = y
		n = z
		o = A
		p = I
		q = 7
		goto a
	}
	bE = bD
	goto al
bm:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	af = dZ
	by = d0
	goto bn
bv:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = af
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = ah
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	bD = 0
	goto t
bo:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bz = d7
	goto bp
bq:
	d9 = m.G0
	ag = d9 - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	ah = ag
	goto br
bs:
	m.StepsLeft = b - 1
	eb = Fn3065(m, 2, ah)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto bv
	}
	bB = eb
	goto bt
bu:
	m.G0 = ah + 16
	bD = bB
	goto t
am:
	m.G0 = s + 16
	m.StepsLeft = b
	return bE
}
func Fn3689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c4, c5, c6, c7, c8, g, c9, da, db, dc, dd, de, df, dg, dh int32
	var d, X, aG, bA, Y, aH, Z, bB, aI, di, dj, dk, dl, dm, dn, do int32
	var e, dp, bC, bD, aJ, K, dq, bE, aK, dr, ds, dt, du, dv, aa, dw int32
	var dx, dy, dz, w, ab, bF, aL, dA, dB, dC, dD, dE, dF, dG, aM, dH int32
	var dI, ac, dJ, bG, dK, dL, h, dM, aN, dN, dO, bH, dP, dQ, bI, dR int32
	var bJ, bK, bL, dS, dT, dU, dV, dW, dX, ad, dY, dZ, d0, aO, d1, c int32
	var d2, bM, aP, d3, aQ, bN, aR, bO, d4, ae, d5, aS, d6, d7, bP, d8 int32
	var bQ, d9, bR, x, af, i, ea, bS, bT, y, L, bU, eb, ec, ag, ed int32
	var bV, ee, ef, eg, eh, ei, ej, ek, u, el, em, en, eo, ep, eq, er int32
	var bW, es, bX, et, eu, ev, bY, ew, ex, bZ, b0, ey, ez, eA, eB, eC int32
	var eD, b1, eE, eF, eG, eH, eI, b2, b3, eJ, f, eK, b4, aT, aU, aV int32
	var eL, aW, b5, eM, eN, N, eO, b6, eP, eQ, eR, aX, eS, B, b7, b8 int32
	var eT, b9, ca, j, C, eU, eV, ah, eW, aY, eX, eY, eZ, e0, e1, ai int32
	var e2, e3, e4, e5, aZ, aj, cb, cc, e6, e7, e8, e9, fa, fb, fc, cd int32
	var fd, fe, a0, ce, a1, a2, ff, cf, cg, fg, fh, ch, fi, fj, fk, fl int32
	var fm, fn, fo, ak, fp, fq, fr, ci, fs, al, ft, fu, am, fv, fw, fx int32
	var fy, fz, fA, an, fB, fC, fD, fE, ao, a3, a4, a5, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, cj, ck, fN, fO, cl, fP, fQ, fR, fS, fT, fU, fV int32
	var ap, fW, fX, fY, cm, fZ, aq, f0, cn, a6, co, cp, f1, cq, a7, a8 int32
	var D, E, F, z, f2, f3, cr, a9, cs, f4, f5, O, ar, f6, ct, f7 int32
	var G, f8, f9, ga, gb, gc, P, gd, ge, gf, gg, gh, cu, cv, cw, ba int32
	var as, gi, gj, gk, gl, gm, gn, gp, at, gq, gr, cx, gs, gt, Q, au int32
	var av, gu, cy, gv, cz, gw, gx, bb, gy, aw, gz, cA, ax, gA, gB, cB int32
	var gC, R, gD, cC, cD, bc, bd, gE, gF, gG, cE, gH, cF, gI, be, bf int32
	var bg, bh, gJ, gK, gL, gM, gN, gO, S, gP, gQ, gR, cG, gS, cH, H int32
	var gT, bi, gU, gV, gW, gX, gY, ay, gZ, g0, g1, g2, bj, bk, bl, bm int32
	var g3, g4, g5, g6, g7, g8, g9, ha, cI, cJ, hb, hc, T, hd, he, hf int32
	var hg, hh, hi, hj, az, hk, hl, hm, cK, hn, aA, ho, aB, hp, hq, hr int32
	var hs, ht, I, hu, hv, hw, hx, hy, hz, bn, aC, bo, aD, bp, cL, hA int32
	var hB, hC, hD, hE, hF, hG, bq, hH, hI, A, br, aE, bs, U, hJ, cM int32
	var bt, hK, cN, cO, hL, hM, bu, hN, cP, bv, bw, hO, hP, cQ, hQ, hR int32
	var cR, cS, cT, cU, hS, hT, hU, hV, hW, hX, J, hY, hZ, h0, h1, h2 int32
	var cV, bx, cW, cX, cY, cZ, h3, h4, V, c0, W, aF, h5, c1, by, h6 int32
	var c2, c3, bz, h7, h8, h9, k, l, n, o, p, q, r, s, ia, ib int32
	var ic, id, ie, ig, t, ih, ii, ij int32
	_ = hP
	v = 0
	c4 = m.G1
	if c4 == 2 {
		goto r
	}
	d = l0
	X = l1
	aG = l2
	bA = v
	Y = v
	aH = v
	Z = v
	bB = v
	aI = v
s:
	di = m.G1
	if di == 2 {
		goto t
	}
	e = v
u:
	dp = m.G1
	if dp == 0 {
		goto v
	}
	aJ = bA
	K = bB
w:
	dq = m.G1
	bE = 0
	if base.B2i32(dq == bE)|base.B2i32(e == bE) != 0 {
		goto x
	}
	c = aH
y:
	d2 = m.G1
	if d2 == 0 {
		goto z
	}
	x = X
	af = aJ
	i = aI
A:
	ea = m.G1
	if ea == 0 {
		goto B
	}
	bS = af
	bT = Y
C:
	y = bS
	L = bT
	bU = Z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto E
	}
	ag = bU
F:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	f = ag
H:
	eK = m.G1
	if eK == 0 {
		goto I
	}
	aU = y
	aV = L
J:
	eL = m.G1
	if eL == 0 {
		a7 = d
		a8 = x
		D = aU
		E = aV
		F = f
		z = i
		goto f
	}
	aW = aU
	b5 = aV
K:
	eM = m.G1
	if eM == 0 {
		goto L
	}
	N = b5
M:
	eO = m.G1
	if N != 0 {
		goto N
	}
	b6 = 1
O:
	if b6 != 0 {
		goto P
	}
	B = N
Q:
	b7 = 1
	if d <= b7 {
		goto R
	}
	b8 = d
S:
	eT = m.G1
	if eT != 0 {
		goto T
	}
	b9 = b8
U:
	ca = d
	j = x
	C = b9
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = m.G1
	if eU == 0 {
		goto W
	}
	ah = ca
X:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 3) != 0 {
		goto Y
	}
	al = ah
Z:
	ft = m.G1
	if ft == 0 {
		goto aa
	}
	am = al
ab:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 4) != 0 {
		goto ac
	}
	aq = am
ad:
	f0 = m.G1
	if f0 == 0 {
		goto ae
	}
	co = j
	cp = C
af:
	f1 = m.G1
	if f1 != 0 {
		goto ag
	}
	cq = 2028
ah:
	a7 = aq
	a8 = co
	D = cp
	E = B
	F = f
	z = cq
f:
	f2 = m.G1
	if f2 == 0 {
		goto ai
	}
	O = a7
	ar = a8
aj:
	f6 = m.G1
	if O != 0 {
		goto ak
	}
	ct = 1
al:
	if ct != 0 {
		goto am
	}
	H = ar
an:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
	aA = O
ap:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
ar:
	h2 = m.G1
	if h2 == 0 {
		goto as
	}
	cV = aA
	bx = H
	cW = D
	cX = E
	cY = F
	cZ = z
at:
	h3 = m.G1
	if h3 == 0 {
		goto au
	}
	bz = cW
av:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
ax:
	h9 = m.G1
	if h9 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 36
	c8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	de = *(*int32)(unsafe.Add(a, uint32(g)+24))
	df = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = c9
	X = dh
	aG = da
	bA = db
	Y = dc
	aH = dd
	Z = de
	bB = df
	aI = dg
	goto s
a:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = s
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = r
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 36
	m.StepsLeft = b
	return 0
t:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	e = do
	goto u
v:
	bC = m.G0
	bD = bC - 16
	m.G0 = bD
	aJ = bC
	K = bD
	goto w
x:
	aK = 0
	dr = m.G1
	if dr == 2 {
		goto az
	}
	w = d
	ab = X
	bF = aK
	aL = aK
aA:
	dA = m.G1
	if dA == 2 {
		goto aB
	}
	aM = aK
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	ac = bF
aE:
	dJ = m.G1
	bG = 0
	if base.B2i32(dJ == bG)|base.B2i32(aM == bG) != 0 {
		goto aF
	}
	h = ac
aG:
	dM = m.G1
	if dM != 0 {
		goto aH
	}
	aN = base.B2i32(w <= 0)
aI:
	dN = m.G1
	if dN == 0 {
		goto aJ
	}
aK:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aM == 1) != 0 {
		goto aL
	}
aM:
	dQ = m.G1
	if dQ == 0 {
		goto aN
	}
c:
	dR = m.G1
	if dR == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d1 = m.G1
	if d1 == 1 {
		k = d
		l = X
		n = aJ
		o = Y
		p = aH
		q = Z
		r = aI
		s = 0
		goto a
	}
	c = aO
	goto y
az:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aa)))
	dx = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	w = dw
	ab = dz
	bF = dx
	aL = dy
	goto aA
g:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bL
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bK
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	aO = 0
	goto d
aB:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aM = dG
	goto aC
aD:
	dI = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = dI
	goto aE
aF:
	m.StepsLeft = b - 1
	dK = Fn3063(m, ac, w)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bJ = ac
		bK = aL
		bL = 0
		goto g
	}
	h = dK
	goto aG
aH:
	aN = aL
	goto aI
aJ:
	if aN != 0 {
		goto c
	}
	if ab == 0 {
		goto c
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3067(m, h, 0, w, ab, h)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dP = m.G1
	if dP == bH {
		bJ = h
		bK = aN
		bL = bH
		goto g
	}
	goto aM
aN:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if bI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h+12))) = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI&-4161537 | w<<15
	aO = h
	goto d
aO:
	aO = h
	goto d
z:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if bM&2048 != 0 {
		goto aP
	}
	aP = 0
	d3 = m.G0
	aQ = d3 - 16
	m.G0 = aQ
	bN = *(*int32)(unsafe.Add(a, _consts[22]))
	if bN == aP {
		goto aQ
	}
	ae = bN
aR:
	if ae != 0 {
		goto aS
	}
aT:
	aS = ae
h:
	m.StepsLeft = b - 1
	d6 = Fn4448(m, aS)
	a = m.M
	b = m.StepsLeft
	bP = d6
aU:
	m.StepsLeft = b - 1
	Fn4543(m, bP, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aQ + 16
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = d8
aV:
	if bQ&8192 != 0 {
		goto aW
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bR = d9
aX:
	x = bR
	af = base.B2i32(d <= 0)
	i = 2027
	goto A
aP:
	bQ = bM
	goto aV
aY:
	d7 = *(*int32)(unsafe.Add(a, uint32(ae+328)))
	bP = d7
	goto aU
aQ:
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aR
	if aR == 0 {
		aS = aP
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	if bO == 0 {
		aS = aP
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	ae = d4
	goto aR
aS:
	d5 = *(*int32)(unsafe.Add(a, _consts[29]))
	if d5 == 0 {
		goto aY
	}
	goto aT
aW:
	bR = c + 12
	goto aX
B:
	if af != 0 {
		a7 = d
		a8 = x
		D = af
		E = Y
		F = Z
		z = i
		goto f
	}
	bS = x
	bT = d
	goto C
E:
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = ec
	goto F
G:
	bV = 0
	ee = m.G1
	if ee == 2 {
		goto aZ
	}
	u = ag
a0:
	el = m.G1
	if el == 2 {
		goto a1
	}
	bW = bV
a2:
	es = m.G1
	if es != 0 {
		goto a3
	}
	bX = base.B2i32(u == 0)
a4:
	et = m.G1
	if et == 0 {
		goto a5
	}
a6:
	ev = m.G1
	bY = 0
	if base.B2i32(ev == bY)|base.B2i32(bW == bY) != 0 {
		goto a7
	}
	bZ = u
a8:
	b0 = bZ
a9:
	ey = m.G1
	if ey == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b3 = 1
	eJ = m.G1
	if eJ == b3 {
		k = d
		l = x
		n = y
		o = L
		p = c
		q = ag
		r = i
		s = b3
		goto a
	}
	f = b2
	goto H
aZ:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	u = ek
	goto a0
bb:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	b1 = 4
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + b1
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = u
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + b1
	b2 = 0
	goto i
a1:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bW = er
	goto a2
a3:
	bX = bV
	goto a4
a5:
	if bX != 0 {
		goto j
	}
	if u&3 != 0 {
		goto j
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if eu&31 == 7 {
		b0 = u
		goto a9
	}
j:
	goto a6
a7:
	m.StepsLeft = b - 1
	ew = Fn6096(m, u, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bb
	}
	bZ = ew
	goto a8
ba:
	b2 = b0
	goto i
I:
	if f == 2 {
		aW = y
		b5 = L
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	b4 = y + 4
	aT = L - 1
	if aT != 0 {
		y = b4
		L = aT
		bU = f
		goto D
	}
	aU = b4
	aV = aT
	goto J
L:
	eN = *(*int32)(unsafe.Add(a, _consts[30]))
	N = eN
	goto M
N:
	b6 = eO
	goto O
P:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 2) != 0 {
		goto bc
	}
	aX = N
bd:
	eS = m.G1
	if eS == 0 {
		goto be
	}
bf:
	B = aX
	goto Q
bc:
	m.StepsLeft = b - 1
	eQ = Fn7939(m, 16847213, 7)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		k = d
		l = x
		n = aW
		o = N
		p = c
		q = f
		r = i
		s = 2
		goto a
	}
	aX = eQ
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[30])) = aX
	goto bf
R:
	b8 = b7
	goto S
T:
	b9 = aW
	goto U
W:
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = eV
	goto X
Y:
	aY = 0
	eX = m.G1
	if eX == 2 {
		goto bg
	}
	aZ = ah
	aj = 3169
	cb = aY
	cc = aY
bh:
	e6 = m.G1
	if e6 == 2 {
		goto bi
	}
	cd = aY
bj:
	fd = m.G1
	if fd == 0 {
		goto bk
	}
	a1 = cb
	a2 = cc
bl:
	ff = m.G1
	cf = 0
	if base.B2i32(ff == cf)|base.B2i32(cd == cf) != 0 {
		goto bm
	}
	ch = aj
bn:
	fi = m.G1
	if fi == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fs = m.G1
	if fs == 1 {
		k = ah
		l = j
		n = C
		o = B
		p = c
		q = f
		r = i
		s = 3
		goto a
	}
	al = ci
	goto Z
bg:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 16
	e1 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aZ = e2
	aj = e3
	cb = e5
	cc = e4
	goto bh
bp:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cg
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = a1
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	ci = 0
	goto k
bi:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cd = fc
	goto bj
bk:
	fe = m.G0
	a0 = fe - 16
	m.G0 = a0
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ce
	a1 = ce
	a2 = a0
	goto bl
bm:
	cg = 0
	m.StepsLeft = b - 1
	fg = Fn8635(m, a1, aZ, aj, cg)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bp
	}
	ch = fg
	goto bn
bo:
	m.G0 = a2 + 16
	ci = ch
	goto k
aa:
	if al == 0 {
		cV = al
		bx = j
		cW = C
		cX = B
		cY = f
		cZ = i
		goto at
	}
	fu = *(*int32)(unsafe.Add(a, uint32(j)))
	am = fu
	goto ab
ac:
	fw = m.G1
	if fw == 2 {
		goto bq
	}
	ao = am
	a3 = B
	a4 = 1
	a5 = 17965936
br:
	fF = m.G1
	fG = m.G1
	if fG == 2 {
		goto bs
	}
	cj = 0
bt:
	if base.B2i32(fF == 0)|base.B2i32(cj == 0) != 0 {
		goto bu
	}
	cl = ao
bv:
	fP = m.G1
	if fP == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fZ = m.G1
	if fZ == 1 {
		k = am
		l = j
		n = C
		o = B
		p = c
		q = f
		r = i
		s = 4
		goto a
	}
	aq = cm
	goto ad
bq:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 16
	fA = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(an)))
	fC = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = fB
	a3 = fC
	a4 = fD
	a5 = fE
	goto br
bx:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a5
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 16
	cm = 0
	goto l
bs:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cj = fM
	goto bt
bu:
	ck = 1
	m.StepsLeft = b - 1
	fN = Fn8649(m, ao, a3, a4, a5, ck)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == ck {
		goto bx
	}
	cl = fN
	goto bv
bw:
	cm = cl
	goto l
ae:
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	cn = j + 4
	a6 = C - 1
	if a6 != 0 {
		ca = aq
		j = cn
		C = a6
		goto V
	}
	co = cn
	cp = a6
	goto af
ag:
	cq = i
	goto ah
ai:
	f3 = m.G0
	cr = 16
	a9 = f3 - cr
	m.G0 = a9
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cs
	f4 = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	m.StepsLeft = b - 1
	f5 = Fn8588(m, f4)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + cr
	O = base.B2i32(f5 != 0)
	ar = 2
	goto aj
ak:
	ct = f6
	goto al
am:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 5) != 0 {
		goto by
	}
	cH = ar
bz:
	H = cH
	goto an
by:
	G = 0
	f8 = m.G1
	if f8 == 2 {
		goto bA
	}
	cu = G
	cv = G
	cw = G
	ba = G
	as = G
bB:
	gi = m.G1
	if gi == 2 {
		goto bC
	}
	at = G
bD:
	gq = m.G1
	if gq == 0 {
		goto bE
	}
	Q = cu
	au = cv
	av = cw
bF:
	gu = m.G1
	if au != 0 {
		goto bG
	}
	cy = 1
bH:
	if cy != 0 {
		goto bI
	}
	aw = Q
bJ:
	gz = m.G1
	if gz == 0 {
		goto bK
	}
	ax = au
bL:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(at == 1) != 0 {
		goto bM
	}
	R = aw
bN:
	gD = m.G1
	if gD == 0 {
		goto bO
	}
	bc = ax
	bd = as
bP:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(at == 2) != 0 {
		goto bQ
	}
	cE = ba
bR:
	gH = m.G1
	if gH == 0 {
		goto bS
	}
bT:
	cF = R
bU:
	gI = m.G1
	if gI == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gS = m.G1
	if gS == 1 {
		k = O
		l = ar
		n = D
		o = E
		p = c
		q = F
		r = z
		s = 5
		goto a
	}
	cH = cG
	goto bz
bA:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 20
	gc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(P)))
	ge = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cu = gd
	cv = ge
	cw = gf
	ba = gh
	as = gg
	goto bB
e:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = bh
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(S))) = be
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = ba
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 20
	cG = 0
	goto m
bC:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	at = gp
	goto bD
bE:
	gr = m.G0
	cx = gr - 16
	m.G0 = cx
	gs = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	gt = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	Q = gs
	au = base.B2i32(gt == 0)
	av = cx
	goto bF
bG:
	cy = gu
	goto bH
bI:
	gv = m.G1
	cz = 0
	if base.B2i32(gv == cz)|base.B2i32(at == cz) != 0 {
		goto bW
	}
	bb = Q
bX:
	gy = m.G1
	if gy == 0 {
		cF = bb
		goto bU
	}
	aw = bb
	goto bJ
bW:
	m.StepsLeft = b - 1
	gw = Fn4463(m, Q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		be = Q
		bf = au
		bg = as
		bh = 0
		goto e
	}
	bb = gw
	goto bX
bK:
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cA
	ax = cA
	goto bL
bM:
	m.StepsLeft = b - 1
	gB = Fn4462(m, ax, aw, 7, 24)
	a = m.M
	b = m.StepsLeft
	cB = 1
	gC = m.G1
	if gC == cB {
		be = aw
		bf = ax
		bg = as
		bh = cB
		goto e
	}
	R = gB
	goto bN
bO:
	cC = R + 20
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = R + 12
	*(*int64)(unsafe.Add(a, uint32(cD))) = 0
	bc = cC
	bd = cD
	goto bP
bQ:
	m.StepsLeft = b - 1
	gF = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		be = R
		bf = bc
		bg = bd
		bh = 2
		goto e
	}
	cE = gF
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = cE
	goto bT
bV:
	m.G0 = av + 16
	cG = cF
	goto m
ao:
	bi = 0
	gU = m.G1
	if gU == 2 {
		goto bY
	}
	bj = H
	bk = c
	bl = bi
	bm = bi
bZ:
	g3 = m.G1
	g4 = m.G1
	if g4 == 2 {
		goto b0
	}
	cI = bi
b1:
	if base.B2i32(g3 == 0)|base.B2i32(cI == 0) != 0 {
		goto b2
	}
	T = bm
b3:
	hd = m.G1
	if hd == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hn = m.G1
	if hn == 1 {
		k = O
		l = H
		n = D
		o = E
		p = c
		q = F
		r = z
		s = 6
		goto a
	}
	aA = cK
	goto ap
bY:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 16
	gY = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	g0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bj = gZ
	bk = g0
	bl = g1
	bm = g2
	goto bZ
b5:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = cJ
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bj
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bm
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 16
	cK = 0
	goto n
b0:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cI = ha
	goto b1
b2:
	cJ = 0
	m.StepsLeft = b - 1
	hb = Fn4463(m, cJ, 20506, 16)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		goto b5
	}
	T = hb
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = bl
	*(*int32)(unsafe.Add(a, uint32(T+8))) = bk
	*(*int32)(unsafe.Add(a, uint32(T+4))) = bj
	cK = T
	goto n
aq:
	aB = 0
	hp = m.G1
	if hp == 2 {
		goto b6
	}
	bn = aG
	aC = 3169
	bo = aB
	aD = z
	bp = aA
	cL = aB
b7:
	hA = m.G1
	if hA == 2 {
		goto b8
	}
	bq = aB
b9:
	hH = m.G1
	if hH == 0 {
		goto ca
	}
	aE = bn
	bs = bo
	U = cL
cb:
	hJ = m.G1
	if aE != 0 {
		goto cc
	}
	cM = 1
cd:
	bt = 0
	hK = m.G1
	if base.B2i32(hK == bt)|base.B2i32(bq == bt) != 0 {
		goto ce
	}
	cN = bt
cf:
	if cN != 0 {
		goto cg
	}
	bu = bs
ch:
	hN = m.G1
	if hN == 0 {
		goto ci
	}
	bv = aE
	bw = aC
cj:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(bq == 1) != 0 {
		goto ck
	}
cl:
	hR = m.G1
	if hR == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h1 = m.G1
	if h1 == 1 {
		k = aA
		l = H
		n = D
		o = E
		p = c
		q = F
		r = z
		s = 7
		goto a
	}
	goto ar
b6:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 24
	ht = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(I)))
	hv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bn = hu
	aC = hv
	bo = hw
	aD = hx
	bp = hy
	cL = hz
	goto b7
p:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = cU
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cR
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = U
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 24
	goto o
b8:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	bq = hG
	goto b9
ca:
	hI = m.G0
	A = hI - 32
	m.G0 = A
	br = 0
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bn
	aE = base.B2i32(aD == br)
	bs = br
	U = A
	goto cb
cc:
	cM = hJ
	goto cd
ce:
	cN = cM
	goto cf
cg:
	cO = 0
	m.StepsLeft = b - 1
	hL = Fn6413(m, aD, bp, cO, -1)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		cR = aE
		cS = aC
		cT = bs
		cU = cO
		goto p
	}
	bu = hL
	goto ch
ci:
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = cP
	bv = U + 8
	bw = cP
	goto cj
ck:
	m.StepsLeft = b - 1
	hP = Fn8784(m, 4743, bv, bu, bw)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	hQ = m.G1
	if hQ == cQ {
		cR = bv
		cS = bw
		cT = bu
		cU = cQ
		goto p
	}
	goto cl
cm:
	m.G0 = U + 32
	goto o
as:
	m.G0 = K + 16
	m.StepsLeft = b
	return H
au:
	h4 = *(*int32)(unsafe.Add(a, _consts[24]))
	V = *(*int32)(unsafe.Add(a, uint32(bx)))
	if V == 0 {
		goto q
	}
	if V&3 != 0 {
		goto q
	}
	W = V + 4
b:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if aF == 0 {
		goto cn
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if h5&8220 != 0 {
		goto co
	}
	c2 = aF
cp:
	c3 = c2
cq:
	*(*int32)(unsafe.Add(a, uint32(K))) = c3
	bz = h4
	goto av
q:
	switch V {
	case 0:
		W = 18725124
		goto b
	default:
	case 2:
		goto cr
	case 6:
		goto cs
	}
	if V&1 != 0 {
		goto ct
	}
	c0 = 18726620
cu:
	W = c0
	goto b
cs:
	W = 18725120
	goto b
cr:
	W = 18725116
	goto b
ct:
	c0 = 18725052
	goto cu
cn:
	c3 = 0
	goto cq
co:
	c1 = aF
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(c1+20)))
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if h6&8220 != 0 {
		c1 = by
		goto cv
	}
	c2 = by
	goto cp
aw:
	m.StepsLeft = b - 1
	Fn3993(m, bz, 16966020, K)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = cV
		l = bx
		n = bz
		o = cX
		p = c
		q = cY
		r = cZ
		s = 8
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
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
	b9 = Fn4448(m, af)
	a = m.M
	b = m.StepsLeft
	aZ = b9
ak:
	m.StepsLeft = b - 1
	Fn4543(m, aZ, c)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	cx = *(*int32)(unsafe.Add(a, _consts[9]))
	C = cx
	goto av
aw:
	m.StepsLeft = b - 1
	cz = Fn3063(m, C, i)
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
	Fn3067(m, e, 0, i, B, e)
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
	cU = Fn3065(m, al, f)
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
	cY = Fn3077(m, k, F)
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
	dl = Fn8649(m, K, an, ao, ap, bh)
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
	bl = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dC = Fn4448(m, aw)
	a = m.M
	b = m.StepsLeft
	bn = dC
aT:
	m.StepsLeft = b - 1
	Fn4543(m, bn, c)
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
	dB = *(*int32)(unsafe.Add(a, _consts[29]))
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
	dZ = Fn8649(m, R, ay, az, aA, bs)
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
	bw = *(*int32)(unsafe.Add(a, _consts[22]))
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
	eg = Fn4448(m, aG)
	a = m.M
	b = m.StepsLeft
	by = eg
a9:
	m.StepsLeft = b - 1
	Fn4543(m, by, c)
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
	ef = *(*int32)(unsafe.Add(a, _consts[29]))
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
	eF = Fn8649(m, aK, aL, aM, aN, bE)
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
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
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
	eW = Fn4448(m, aR)
	a = m.M
	b = m.StepsLeft
	bI = eW
bp:
	m.StepsLeft = b - 1
	Fn4543(m, bI, c)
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
	eV = *(*int32)(unsafe.Add(a, _consts[29]))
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
func Fn4166(m *base.Module, l0 int32) int32 {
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
	cX = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	cY = Fn4579(m, 24)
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
	c1 = Fn4463(m, D, 8199, 24)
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
	c6 = Fn4462(m, T, S, 7, 24)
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
	da = Fn4537(m, 0, 4)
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
	dH = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dN = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn7978(m, V, 4663, f)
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
	ee = *(*int32)(unsafe.Add(a, _consts[24]))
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
	Fn3993(m, aC, 16910062, bA)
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
	ey = Fn7939(m, ab, 2)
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
	eB = Fn7945(m, H)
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
	aF = 16904863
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
	eX = Fn7558(m, 120)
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
	Fn7445(m, A, aL, aF, ad)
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
	fy = Fn7513(m, 18691688, ag, bQ)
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
	Fn4013(m, 16847113, 0)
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
	Fn4013(m, 16847113, 0)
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
	fW = Fn3077(m, f, N)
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
	f1 = *(*int32)(unsafe.Add(a, _consts[32]))
	a1 = f1
	goto at
au:
	m.StepsLeft = b - 1
	Fn3993(m, a1, 16804211, 0)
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
func Fn4184(m *base.Module, l0 int32, l1 int32) int32 {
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
	an = Fn8607(m, bh)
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
	Fn4013(m, 16882559, bk)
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
	cY = 18728176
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
	dz = Fn8430(m, P, aE, 4645)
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16954991
	if aH&-3 != 0 {
		goto aW
	}
	bF = 16783751
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bF
	Q = d + 16
	goto F
aW:
	bF = 17013876
	goto aX
G:
	R = 0
	dO = m.G1
	if dO == 2 {
		goto aY
	}
	E = 16954365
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
	d7 = Fn8728(m)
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
	eb = Fn8830(m, T)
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
	eg = Fn4000(m, 0, U, V, E, y)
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
	ej = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aK
	ek = *(*int32)(unsafe.Add(a, _consts[18]))
	aL = ej
	aM = ek
	aN = t + 12
	goto bd
be:
	bL = 1
	m.StepsLeft = b - 1
	em = Fn8712(m, aL, aM, bL, aN)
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
	aX = Fn8607(m, bV)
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
	Fn4013(m, 16882559, bY)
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
	fb = Fn8851(m)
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
	Fn4188(m, ab, s)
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
	Fn3996(m, s, 3)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16859280
	fk = *(*int32)(unsafe.Add(a, _consts[33]))
	ac = fk
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16801260, d)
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
	fp = *(*int32)(unsafe.Add(a, _consts[33]))
	a2 = fp
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3993(m, a2, 16850407, 0)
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
func Fn4289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, cM, cN, cO, cP, cQ, W, cR, cS, cT, cU, c, e, bk, bl, cV int32
	var cW, cX, cY, cZ, c0, c1, g, c2, c3, az, X, d, c4, bm, c5, bn int32
	var aA, c6, bo, aB, c7, c8, c9, da, db, u, dc, dd, de, df, dg, dh int32
	var Y, Z, aC, aa, aD, bp, di, C, dj, dk, dl, dm, dn, do, dp, aE int32
	var dq, bq, aF, dr, ds, h, dt, du, br, D, dv, aG, aH, bs, dw, aI int32
	var bt, dx, bu, dy, dz, bv, bw, bx, by, dA, dB, dC, dD, dE, dF, v int32
	var dG, dH, dI, bz, dJ, E, dK, ab, dL, aJ, dM, dN, dO, dP, dQ, w int32
	var dR, dS, dT, dU, dV, dW, ac, ad, aK, ae, aL, bA, dX, F, dY, dZ int32
	var d0, d1, d2, d3, d4, aM, d5, bB, aN, d6, d7, i, d8, d9, bC, G int32
	var ea, aO, aP, bD, eb, aQ, bE, ec, bF, ed, ee, bG, bH, bI, bJ, ef int32
	var eg, eh, ei, ej, ek, x, el, em, en, bK, bL, eo, H, ep, bM, eq int32
	var bN, bO, bP, bQ, er, es, I, et, bR, eu, ev, ew, aR, ex, J, ey int32
	var aS, ez, eA, eB, eC, eD, K, eE, eF, eG, eH, eI, af, aT, aU, aV int32
	var aW, eJ, eK, eL, eM, eN, eO, eP, eQ, bS, bT, eR, eS, bU, eT, eU int32
	var eV, eW, eX, eY, eZ, L, e0, e1, e2, bV, e3, aX, e4, ag, e5, aY int32
	var e6, e7, e8, e9, fa, bW, fb, fc, ah, bX, fd, fe, ff, fg, fh, fi int32
	var fj, bY, fk, bZ, r, b0, fl, fm, fn, b1, fo, fp, aZ, fq, b2, fr int32
	var fs, ft, fu, fv, fw, fx, b3, fy, fz, fA, b4, fB, b5, fC, fD, b6 int32
	var ai, a0, fE, aj, fF, fG, fH, fI, fJ, ak, fK, fL, fM, fN, f, b7 int32
	var b8, N, fO, fP, fQ, fR, fS, fT, fU, y, fV, fW, b9, ca, al, a1 int32
	var fX, cb, a2, fY, cc, fZ, f0, j, f1, am, f2, an, cd, ce, O, a3 int32
	var f3, f4, cf, f5, P, f6, f7, f8, ao, ap, f9, ga, gb, cg, s, z int32
	var A, B, gc, gd, ge, aq, gf, gg, gh, ch, gi, Q, R, S, T, U int32
	var gj, gk, gl, gm, gn, gp, ar, gq, gr, gs, ci, gt, a4, gu, cj, ck int32
	var cl, gv, cm, cn, gw, co, as, a5, gx, gy, gz, a6, gA, V, p, gB int32
	var cp, gC, gD, gE, gF, gG, gH, gI, q, gJ, gK, gL, gM, gN, gO, gP int32
	var a7, gQ, a8, gR, gS, cq, cr, cs, a9, gT, ct, gU, gV, gW, cu, gX int32
	var gY, cv, gZ, g0, g1, g2, g3, cw, g4, g5, g6, g7, g8, cx, g9, ba int32
	var ha, hb, t, hc, cy, hd, he, hf, hg, hh, hi, hj, at, hk, hl, hm int32
	var hn, ho, hp, hq, au, hr, cz, hs, cA, ht, hu, av, hv, cB, cC, hw int32
	var hx, bb, hy, cD, hz, hA, hB, bc, hC, hD, hE, bd, be, hF, hG, hH int32
	var hI, hJ, cE, hK, hL, hM, hN, hO, hP, hQ, cF, hR, bf, hS, hT, hU int32
	var hV, hW, hX, bg, hY, hZ, h0, aw, bh, bi, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, cG, cH, h9, ia, cI, ib, ic, id, ie, ig, ih, ii, bj, ij int32
	var ik, il, cJ, im, cK, in, cL, io, k, l, n, o, ip, iq, ir, is int32
	var it, iu, ax, iv, iw, ix int32
	ay = 0
	cM = m.G1
	if cM == 2 {
		goto x
	}
	c = l0
	e = l1
	bk = ay
	bl = ay
y:
	cV = m.G1
	if cV == 2 {
		goto z
	}
	g = ay
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	X = bk
	d = bl
C:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	aA = X
E:
	c6 = m.G1
	bo = 0
	if base.B2i32(c6 == bo)|base.B2i32(g == bo) != 0 {
		goto F
	}
	E = aA
G:
	dK = m.G1
	if dK == 0 {
		goto H
	}
	ab = E
g:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 1) != 0 {
		goto I
	}
	H = ab
J:
	ep = m.G1
	if ep == 0 {
		goto K
	}
	bM = H
L:
	eq = m.G1
	if eq == 0 {
		goto M
	}
	bP = bM
N:
	bQ = bP
O:
	er = m.G1
	if er == 0 {
		goto P
	}
	I = bQ
Q:
	et = m.G1
	if I != 0 {
		goto R
	}
	bR = 1
S:
	if bR != 0 {
		goto T
	}
	J = I
U:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
	aX = c
W:
	e4 = m.G1
	if e4 == 0 {
		goto X
	}
	ag = aX
Y:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	b5 = ag
aa:
	fC = m.G1
	if fC == 0 {
		goto ab
	}
	b6 = b5
ac:
	ai = b6
	a0 = J
ad:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	a4 = ai
af:
	gu = m.G1
	if gu == 0 {
		goto ag
	}
	as = a4
	a5 = a0
ah:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	a6 = as
aj:
	gA = m.G1
	if gA == 0 {
		cL = a6
		goto ak
	}
	V = a6
	p = a5
d:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
	ba = V
am:
	ha = m.G1
	if ha == 0 {
		goto an
	}
	t = ba
ao:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(g == 8) != 0 {
		goto ap
	}
aq:
	hQ = m.G1
	if hQ == 0 {
		goto ar
	}
	bf = e
as:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(g == 9) != 0 {
		goto at
	}
	cK = t
au:
	in = m.G1
	if in == 0 {
		goto av
	}
aw:
	cL = cK
ak:
	io = m.G1
	if io == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(W)))
	cS = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = cR
	e = cU
	bk = cS
	bl = cT
	goto y
a:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = o
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = k
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = d
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 16
	m.StepsLeft = b
	return 0
z:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	g = c1
	goto A
B:
	c3 = m.G0
	az = c3 - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = c
	X = base.B2i32(c == 0)
	d = az
	goto C
D:
	if X != 0 {
		ab = X
		goto g
	}
	bm = c & 3
	if bm != 0 {
		ab = bm
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = base.B2i32(c5&31 != 11)
	if bn != 0 {
		aA = bn
		goto E
	}
	V = c
	p = c
	goto d
F:
	aB = 0
	c7 = m.G1
	if c7 == 2 {
		goto ay
	}
	Y = c
	Z = 11
	aC = 16923455
	aa = 3441
	aD = aB
	bp = aB
az:
	di = m.G1
	if di != 0 {
		goto aA
	}
	C = 2
aB:
	dj = m.G1
	if dj == 2 {
		goto aC
	}
	aE = aB
aD:
	dq = m.G1
	bq = 0
	if base.B2i32(dq == bq)|base.B2i32(aE == bq) != 0 {
		goto aE
	}
	h = aD
aF:
	dt = m.G1
	if dt == 0 {
		goto aG
	}
	aI = Z
	bt = C
aH:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aE == 1) != 0 {
		goto aI
	}
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dJ = m.G1
	if dJ == 1 {
		k = c
		l = e
		n = aA
		o = 0
		goto a
	}
	E = bz
	goto G
i:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = by
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bw
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 24
	bz = 0
	goto h
ay:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 24
	db = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	de = *(*int32)(unsafe.Add(a, uint32(u)+8))
	df = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Y = dc
	Z = dd
	aC = de
	aa = df
	aD = dg
	bp = dh
	goto az
aA:
	C = bp
	goto aB
aC:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aE = dp
	goto aD
aE:
	aF = 0
	m.StepsLeft = b - 1
	dr = Fn8762(m, Y, aa, aF, aF)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		bv = Z
		bw = C
		bx = aD
		by = aF
		goto i
	}
	h = dr
	goto aF
aG:
	switch h - 2 {
	case 0, 8:
		bs = C
		goto aL
	default:
	}
	if h == 0 {
		goto j
	}
	if h&3 != 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = C
	aH = du & 31
k:
	if aH != Z {
		goto aM
	}
	bs = h
aL:
	bz = bs
	goto h
aM:
	m.StepsLeft = b - 1
	dw = Fn7947(m, aa)
	a = m.M
	b = m.StepsLeft
	aI = dw
	bt = aG
	goto aH
j:
	br = 1
	D = base.I32_rotl(h, int32(31))
	if base.B2i32(uint32(D) <= 5)&(int32(base.Ui32(int32(43))>>(uint(D)%32))&br) == 0 {
		aG = D
		aH = h&br | 20
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[34])))
	aG = D
	aH = dv
	goto k
aI:
	m.StepsLeft = b - 1
	Fn4040(m, Y, aC, aI, h)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dy = m.G1
	if dy == bu {
		bv = aI
		bw = bt
		bx = h
		by = bu
		goto i
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if E == 2 {
		bM = E
		goto L
	}
	V = c
	p = E
	goto d
I:
	aJ = 0
	dM = m.G1
	if dM == 2 {
		goto aN
	}
	ac = c
	ad = 11
	aK = 16923455
	ae = 3441
	aL = aJ
	bA = aJ
aO:
	dX = m.G1
	if dX != 0 {
		goto aP
	}
	F = 2
aQ:
	dY = m.G1
	if dY == 2 {
		goto aR
	}
	aM = aJ
aS:
	d5 = m.G1
	bB = 0
	if base.B2i32(d5 == bB)|base.B2i32(aM == bB) != 0 {
		goto aT
	}
	i = aL
aU:
	d8 = m.G1
	if d8 == 0 {
		goto aV
	}
	aQ = ad
	bE = F
aW:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aM == 1) != 0 {
		goto aX
	}
aY:
	ee = m.G1
	if ee == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bL = 1
	eo = m.G1
	if eo == bL {
		k = c
		l = e
		n = ab
		o = bL
		goto a
	}
	H = bK
	goto J
m:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bJ
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bH
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 24
	bK = 0
	goto l
aN:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 24
	dQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	dS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ac = dR
	ad = dS
	aK = dT
	ae = dU
	aL = dV
	bA = dW
	goto aO
aP:
	F = bA
	goto aQ
aR:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aM = d4
	goto aS
aT:
	aN = 0
	m.StepsLeft = b - 1
	d6 = Fn8762(m, ac, ae, aN, aN)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bG = ad
		bH = F
		bI = aL
		bJ = aN
		goto m
	}
	i = d6
	goto aU
aV:
	switch i - 2 {
	case 0, 8:
		bD = F
		goto a0
	default:
	}
	if i == 0 {
		goto n
	}
	if i&3 != 0 {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = F
	aP = d9 & 31
o:
	if aP != ad {
		goto a1
	}
	bD = i
a0:
	bK = bD
	goto l
a1:
	m.StepsLeft = b - 1
	eb = Fn7947(m, ae)
	a = m.M
	b = m.StepsLeft
	aQ = eb
	bE = aO
	goto aW
n:
	bC = 1
	G = base.I32_rotl(i, int32(31))
	if base.B2i32(uint32(G) <= 5)&(int32(base.Ui32(int32(43))>>(uint(G)%32))&bC) == 0 {
		aO = G
		aP = i&bC | 20
		goto o
	}
	ea = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[34])))
	aO = G
	aP = ea
	goto o
aX:
	m.StepsLeft = b - 1
	Fn4040(m, ac, aK, aQ, i)
	a = m.M
	b = m.StepsLeft
	bF = 1
	ed = m.G1
	if ed == bF {
		bG = aQ
		bH = bE
		bI = i
		bJ = bF
		goto m
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if H != 2 {
		V = c
		p = H
		goto d
	}
	bQ = H
	goto O
M:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = base.B2i32(bN&31 == 5)
	if bN&31 == 5 {
		ai = c
		a0 = bO
		goto ad
	}
	bP = bO
	goto N
P:
	es = *(*int32)(unsafe.Add(a, _consts[35]))
	I = es
	goto Q
R:
	bR = et
	goto S
T:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 2) != 0 {
		goto a2
	}
	aR = I
a3:
	ex = m.G1
	if ex == 0 {
		goto a4
	}
a5:
	J = aR
	goto U
a2:
	m.StepsLeft = b - 1
	ev = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		k = c
		l = e
		n = I
		o = 2
		goto a
	}
	aR = ev
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[35])) = aR
	goto a5
V:
	aS = 0
	ez = m.G1
	if ez == 2 {
		goto a6
	}
	af = c
	aT = J
	aU = aS
	aV = aS
	aW = c
a7:
	eJ = m.G1
	eK = m.G1
	if eK == 2 {
		goto a8
	}
	bS = aS
a9:
	if base.B2i32(eJ == 0)|base.B2i32(bS == 0) != 0 {
		goto ba
	}
	bU = af
bb:
	eT = m.G1
	if eT == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e3 = m.G1
	if e3 == 1 {
		k = c
		l = e
		n = J
		o = 3
		goto a
	}
	aX = bV
	goto W
a6:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 20
	eD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(K)))
	eF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(K)+16))
	af = eE
	aT = eF
	aU = eG
	aV = eH
	aW = eI
	goto a7
bd:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bT
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aW
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 20
	bV = 0
	goto p
a8:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bS = eQ
	goto a9
ba:
	bT = 0
	m.StepsLeft = b - 1
	eR = Fn8637(m, af, aT, aU, aV, aW, bT)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bd
	}
	bU = eR
	goto bb
bc:
	bV = bU
	goto p
X:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
	ag = d + 8
	goto Y
Z:
	aY = 0
	e6 = m.G1
	if e6 == 2 {
		goto be
	}
	ah = ag
	bX = aY
bf:
	fd = m.G1
	if fd == 2 {
		goto bg
	}
	bY = aY
bh:
	fk = m.G1
	if fk == 0 {
		goto bi
	}
	r = bX
	b0 = aY
bj:
	fl = m.G1
	if fl == 0 {
		goto bk
	}
bl:
	fn = m.G1
	b1 = 0
	if base.B2i32(fn == b1)|base.B2i32(bY == b1) != 0 {
		goto bm
	}
	aZ = r
bn:
	fq = m.G1
	if fq == 0 {
		goto bo
	}
bp:
	b2 = aZ
bq:
	fr = m.G1
	if fr == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fB = m.G1
	if fB == 1 {
		k = ag
		l = e
		n = J
		o = 4
		goto a
	}
	b5 = b4
	goto aa
be:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 8
	fa = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(bW)))
	fc = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	ah = fb
	bX = fc
	goto bf
bs:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ah
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = r
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	b4 = 0
	goto q
bg:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	bY = fj
	goto bh
bi:
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	r = bZ
	b0 = base.B2i32(bZ == 0)
	goto bj
bk:
	if b0 != 0 {
		goto r
	}
	if r&3 != 0 {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(r)))
	if fm&31 == 5 {
		b2 = r
		goto bq
	}
r:
	goto bl
bm:
	m.StepsLeft = b - 1
	fo = Fn6094(m, r, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bs
	}
	aZ = fo
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aZ
	goto bp
br:
	b4 = b2
	goto q
ab:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = fD
	goto ac
ae:
	aj = 0
	fF = m.G1
	if fF == 2 {
		goto bt
	}
	f = ai
	b7 = aj
	b8 = aj
	N = aj
bu:
	fO = m.G1
	if fO == 2 {
		goto bv
	}
	y = aj
bw:
	fV = m.G1
	if fV == 0 {
		goto bx
	}
	al = b7
	a1 = b8
by:
	fX = m.G1
	if al != 0 {
		goto bz
	}
	cb = 1
bA:
	a2 = 0
	fY = m.G1
	if base.B2i32(fY == a2)|base.B2i32(y == a2) != 0 {
		goto bB
	}
	cc = a2
bC:
	if cc != 0 {
		goto bD
	}
	j = a1
bE:
	f1 = m.G1
	if f1 != 0 {
		goto bF
	}
	am = base.B2i32(j&-3 == 0)
bG:
	f2 = m.G1
	if f2 == 0 {
		goto bH
	}
	O = am
	a3 = N
bI:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(y == 1) != 0 {
		goto bJ
	}
	P = a3
bK:
	f6 = m.G1
	if f6 == 0 {
		goto bL
	}
	ao = O
	ap = j
bM:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(y == 2) != 0 {
		goto bN
	}
	cg = f
bO:
	s = cg
	z = ao
	A = ap
	B = P
c:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(y == 3) != 0 {
		goto bP
	}
	aq = s
bQ:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(y == 4) != 0 {
		goto bR
	}
	ch = aq
bS:
	gi = m.G1
	if gi == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gt = m.G1
	if gt == 1 {
		k = ai
		l = e
		n = a0
		o = 5
		goto a
	}
	a4 = ci
	goto af
bt:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(ak)))
	fL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	f = fK
	b7 = fL
	b8 = fN
	N = fM
	goto bu
b:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = U
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = Q
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = T
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 16
	ci = 0
	goto s
bv:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	y = fU
	goto bw
bx:
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = 127
	ca = int32(uint32(fW)>>22) & b9
	al = base.B2i32(ca != b9)
	a1 = ca
	goto by
bz:
	cb = fX
	goto bA
bB:
	cc = cb
	goto bC
bD:
	m.StepsLeft = b - 1
	fZ = Fn3568(m, f)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		Q = f
		R = al
		S = a1
		T = N
		U = 0
		goto b
	}
	j = fZ
	goto bE
bF:
	am = al
	goto bG
bH:
	if am != 0 {
		s = f
		z = am
		A = j
		B = N
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[36]))
	if an == j {
		s = f
		z = an
		A = j
		B = N
		goto c
	}
	m.StepsLeft = b - 1
	cd = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	ce = base.B2i32(cd == 0)
	if cd == 0 {
		s = f
		z = an
		A = j
		B = ce
		goto c
	}
	O = an
	a3 = ce
	goto bI
bJ:
	m.StepsLeft = b - 1
	f4 = Fn7542(m, f)
	a = m.M
	b = m.StepsLeft
	cf = 1
	f5 = m.G1
	if f5 == cf {
		Q = f
		R = O
		S = j
		T = a3
		U = cf
		goto b
	}
	P = f4
	goto bK
bL:
	if P != 0 {
		s = f
		z = O
		A = j
		B = P
		goto c
	}
	m.StepsLeft = b - 1
	f7 = Fn3575(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f8 = Fn3575(m, O)
	a = m.M
	b = m.StepsLeft
	ao = f8
	ap = f7
	goto bM
bN:
	m.StepsLeft = b - 1
	ga = Fn7566(m, f, ap, ao)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		Q = f
		R = ao
		S = ap
		T = P
		U = 2
		goto b
	}
	cg = ga
	goto bO
bP:
	m.StepsLeft = b - 1
	gd = Fn4284(m, s)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		Q = s
		R = z
		S = A
		T = B
		U = 3
		goto b
	}
	aq = gd
	goto bQ
bR:
	m.StepsLeft = b - 1
	gg = Fn7572(m, aq)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		Q = aq
		R = z
		S = A
		T = B
		U = 4
		goto b
	}
	ch = gg
	goto bS
bT:
	ci = ch
	goto s
ag:
	cj = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(cj))) = a4
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = ck + 16
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+1)))
	cm = 0
	cn = base.B2i32(gv&32 == cm)
	if cn == cm {
		goto bU
	}
	co = cl
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co
	as = d + 8
	a5 = cn
	goto ah
bU:
	gw = *(*int32)(unsafe.Add(a, uint32(cl)))
	co = gw
	goto bV
ai:
	m.StepsLeft = b - 1
	gy = Fn8092(m, 2393, as, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		k = as
		l = e
		n = a5
		o = 6
		goto a
	}
	a6 = gy
	goto aj
al:
	cp = 0
	gC = m.G1
	if gC == 2 {
		goto bW
	}
	q = p
bX:
	gJ = m.G1
	if gJ == 2 {
		goto bY
	}
	a7 = cp
bZ:
	gQ = m.G1
	if gQ != 0 {
		goto b0
	}
	a8 = base.B2i32(q == 0)
b1:
	gR = m.G1
	gS = m.G1
	if gS != 0 {
		goto b2
	}
	if a8 != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if cq&2048 != 0 {
		goto e
	}
	cr = base.B2i32(cq&16415 != 16389)
b3:
	if cr != 0 {
		goto b4
	}
	cs = 1
b5:
	a9 = 0
	gT = m.G1
	if base.B2i32(gT == a9)|base.B2i32(a7 == a9) != 0 {
		goto b6
	}
	ct = a9
b7:
	if ct != 0 {
		goto b8
	}
b9:
	gV = m.G1
	if gV == 0 {
		goto ca
	}
e:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(a7 == 1) != 0 {
		goto cb
	}
cc:
	gY = m.G1
	if gY == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g9 = m.G1
	if g9 == 1 {
		k = V
		l = e
		n = p
		o = 7
		goto a
	}
	ba = cx
	goto am
bW:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	q = gI
	goto bX
u:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = cv
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cw = 4
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + cw
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = q
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + cw
	cx = 0
	goto t
bY:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	a7 = gP
	goto bZ
b0:
	a8 = cp
	goto b1
b2:
	cr = a8
	goto b3
b4:
	cs = gR
	goto b5
b6:
	ct = cs
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn7564(m, q)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		cv = 0
		goto u
	}
	goto b9
ca:
	cx = q
	goto t
cb:
	m.StepsLeft = b - 1
	Fn4103(m, q)
	a = m.M
	b = m.StepsLeft
	cu = 1
	gX = m.G1
	if gX == cu {
		cv = cu
		goto u
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	hb = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	t = hb
	goto ao
ap:
	cy = 0
	hd = m.G1
	if hd == 2 {
		goto ce
	}
	at = t
cf:
	hk = m.G1
	if hk == 2 {
		goto cg
	}
	au = cy
ch:
	hr = m.G1
	if hr != 0 {
		goto ci
	}
	cz = base.B2i32(at == 0)
cj:
	hs = m.G1
	if hs == 0 {
		goto ck
	}
	av = at
cl:
	hv = m.G1
	cB = 0
	if base.B2i32(hv == cB)|base.B2i32(au == cB) != 0 {
		goto cm
	}
cn:
	hx = m.G1
	if hx == 0 {
		goto co
	}
	bb = av
cp:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(au == 1) != 0 {
		goto cq
	}
cr:
	hA = m.G1
	if hA == 0 {
		goto cs
	}
	bc = bb
ct:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(au == 2) != 0 {
		goto cu
	}
cv:
	hE = m.G1
	if hE == 0 {
		goto cw
	}
v:
	hP = m.G1
	if hP == 1 {
		k = t
		l = e
		n = p
		o = 8
		goto a
	}
	goto aq
ce:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	at = hj
	goto cf
f:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = be
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	cE = 4
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + cE
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = bd
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + cE
	goto v
cg:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	au = hq
	goto ch
ci:
	cz = cy
	goto cj
ck:
	if cz != 0 {
		hu = *(*int32)(unsafe.Add(a, _consts[4]))
		av = hu
		goto cl
	}
	cA = *(*int32)(unsafe.Add(a, uint32(at+8)))
	ht = base.B2i32(cA < 0)
	if cA < 0 {
		bb = ht
		goto cp
	}
	goto v
cm:
	cC = 0
	m.StepsLeft = b - 1
	Fn3993(m, av, 16848498, cC)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		bd = av
		be = cC
		goto f
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	cD = 1
	hz = m.G1
	if hz == cD {
		bd = bb
		be = cD
		goto f
	}
	goto cr
cs:
	hB = *(*int32)(unsafe.Add(a, _consts[4]))
	bc = hB
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn3993(m, bc, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		bd = bc
		be = 2
		goto f
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	cF = 8
	hR = *(*int32)(unsafe.Add(a, uint32(t+cF)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hR
	bf = d + cF
	goto as
at:
	hT = m.G1
	if hT == 2 {
		goto cx
	}
	aw = t
	bh = 2394
	bi = bf
cy:
	h1 = m.G1
	h2 = m.G1
	if h2 == 2 {
		goto cz
	}
	cG = 0
cA:
	if base.B2i32(h1 == 0)|base.B2i32(cG == 0) != 0 {
		goto cB
	}
	cI = aw
cC:
	ib = m.G1
	if ib == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	im = m.G1
	if im == 1 {
		k = t
		l = bf
		n = p
		o = 9
		goto a
	}
	cK = cJ
	goto au
cx:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 12
	hX = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(bg)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	aw = hY
	bh = hZ
	bi = h0
	goto cy
cE:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = cH
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aw
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bi
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 12
	cJ = 0
	goto w
cz:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	cG = h8
	goto cA
cB:
	cH = 0
	m.StepsLeft = b - 1
	h9 = Fn8102(m, aw, bh, bi, cH)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		goto cE
	}
	cI = h9
	goto cC
cD:
	cJ = cI
	goto w
av:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 4
	m.G0 = d + 16
	m.StepsLeft = b
	return cL
}
func Fn4484(m *base.Module, l0 int32, l1 int32) {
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
	b2 = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn4615(m, cf)
	a = m.M
	b = m.StepsLeft
	goto ab
Y:
	ch = *(*int32)(unsafe.Add(a, _consts[38]))
	aT = base.B2i32(uint32(ch) < 64)
	if aT == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	ci = 18720668
	aU = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	*(*int32)(unsafe.Add(a, _consts[39])) = f
	cj = 18720672
	ck = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = ck + 1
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
	Fn9849(m, f)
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
	Fn4615(m, cz)
	a = m.M
	b = m.StepsLeft
	goto af
G:
	cB = *(*int32)(unsafe.Add(a, _consts[38]))
	br = base.B2i32(uint32(cB) < 64)
	if br != 0 {
		*(*int64)(unsafe.Add(a, uint32(l))) = 0
		cC = 18720668
		bs = *(*int32)(unsafe.Add(a, _consts[39]))
		*(*int32)(unsafe.Add(a, uint32(g))) = bs
		*(*int32)(unsafe.Add(a, _consts[39])) = g
		cD = 18720672
		cE = *(*int32)(unsafe.Add(a, _consts[38]))
		*(*int32)(unsafe.Add(a, _consts[38])) = cE + 1
		bt = bs
		goto H
	}
	m.StepsLeft = b - 1
	Fn9849(m, g)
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
	cI = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(cI+116))) = 0
	goto K
}
func Fn4653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bw = *(*int32)(unsafe.Add(a, _consts[40]))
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
	bz = Fn7939(m, 16810579, 11)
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
	*(*int32)(unsafe.Add(a, _consts[40])) = U
	goto ac
q:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	if ap == 0 {
		goto ad
	}
	A = ap
ae:
	if A == 0 {
		B = A
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bP = Fn8587(m, bO)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + av
	c = au
	h = bP
	n = base.B2i32(d <= 0)
	goto r
c:
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
	bH = *(*int32)(unsafe.Add(a, _consts[42]))
	ar = bH + 616
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bI != 0 {
		as = ar
		goto aj
	}
	goto ah
ai:
	bJ = *(*int32)(unsafe.Add(a, _consts[42]))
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
	aB = Fn8587(m, bS)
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
	cb = Fn4745(m, q, H)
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
	ch = Fn4745(m, C, af)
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
	cy = Fn3477(m, K, L, aZ, N)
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
	cE = Fn5901(m, o)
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
	Fn9849(m, a4)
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
	cK = *(*int32)(unsafe.Add(a, _consts[5]))
	R = cK
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16850147, 0)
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
	Fn8601(m, f, ba, ba)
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
func Fn4756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aN = Fn4737(m, c, q, j, g)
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
func Fn4767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, _consts[43]))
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
	bm = Fn4725(m, u, 2612)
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
	br = Fn7475(m, N, j, e)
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
	bA = Fn4737(m, f, v, n, l)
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
	bE = Fn7475(m, i, j, e)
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
	bN = Fn7475(m, Q, j, e)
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
func Fn4838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cu = *(*int32)(unsafe.Add(a, _consts[44]))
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
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	cU = Fn4460(m, H, w, S, a1, T, as)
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
	Fn4461(m, g)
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
	df = Fn4792(m, z)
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
	dj = *(*int32)(unsafe.Add(a, _consts[44]))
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
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	dL = Fn4460(m, J, B, aa, bw, ab, aA)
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
	Fn4461(m, h)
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
	bO = 17968704
a6:
	ag = d + 16
	ah = bO
	goto G
a5:
	bO = 17968592
	goto a6
H:
	m.StepsLeft = b - 1
	d8 = Fn7450(m, ag, ah, c)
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
	eg = Fn4792(m, d)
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
	el = Fn4759(m, r, i, ai)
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
	eq = Fn4775(m, d, i, ak)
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
	ev = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = ev
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, aL, 16966559, 0)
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
func Fn4843(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bb, bc, bd, be, bf, r, bg, bh, bi, bj, bk, bl, d, e, av int32
	var aw, F, ax, bm, bn, bo, bp, bq, br, bs, h, bt, bu, ay, az, g int32
	var b, A, bv, bw, aA, G, bx, Z, f, by, bz, H, s, bA, aB, bB int32
	var bC, I, bD, bE, J, aC, bF, B, bG, bH, K, bI, bJ, bK, bL, bM int32
	var bN, aD, bO, bP, L, aa, bQ, bR, bS, bT, bU, bV, bW, bX, aE, bY int32
	var bZ, aF, b0, b1, b2, b3, b4, b5, b6, aG, b7, b8, b9, aH, aI, ca int32
	var ab, cb, aJ, N, aK, cc, O, ac, ad, cd, ce, cf, P, C, aL, cg int32
	var aM, aN, aO, aP, Q, aQ, ae, ch, aR, ci, R, S, cj, ck, cl, cm int32
	var cn, co, af, cp, cq, cr, ag, ah, ai, cs, ct, cu, cv, cw, cx, cy int32
	var cz, aS, cA, cB, cC, cD, cE, cF, cG, cH, aj, cI, cJ, cK, cL, T int32
	var ak, al, cM, am, cN, cO, cP, cQ, cR, t, cS, cT, cU, cV, cW, cX int32
	var an, ao, ap, U, aT, aU, cY, cZ, c0, c1, c2, c3, c4, aV, c5, c6 int32
	var aq, aW, ar, as, c7, aX, c8, c9, aY, da, db, dc, dd, de, df, dg int32
	var u, dh, di, dj, aZ, dk, a0, D, E, j, dl, dm, dn, do, a1, dp int32
	var dq, dr, ds, dt, a2, du, dv, V, a3, dw, dx, dy, dz, dA, dB, dC int32
	var a4, dD, dE, W, X, dF, a5, dG, dH, a6, dI, dJ, dK, dL, dM, dN int32
	var dO, a7, dP, dQ, dR, a8, dS, at, dT, i, v, w, x, dU, au, dV int32
	var dW, dX, dY, a9, Y, dZ, k, l, n, o, p, q, d0, d1, d2, d3 int32
	var d4, d5, y, d6, d7, d8 int32
	var d9, ba, ea int64
	_ = cA
	z = 0
	bb = m.G1
	if bb == 2 {
		goto h
	}
	d = l0
	e = l1
	av = z
	aw = z
	F = z
	ax = z
i:
	bm = m.G1
	if bm == 2 {
		goto j
	}
	h = z
k:
	bt = m.G1
	if bt == 0 {
		goto l
	}
	g = av
	b = aw
	A = ax
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	Z = F
	f = A
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	H = g
	s = Z
q:
	bA = m.G1
	aB = 0
	if base.B2i32(bA == aB)|base.B2i32(h == aB) != 0 {
		goto r
	}
	I = H
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
	J = I
	aC = s
u:
	bF = m.G1
	if bF != 0 {
		goto v
	}
	B = base.B2i32(uint32(J) < 4261412864)
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	K = J
y:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	ab = K
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	O = d
	ac = ab
	ad = B
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
	P = O
	C = ac
	aL = ad
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	aO = C
	aP = aL
I:
	Q = P
	aQ = aO
	ae = aP
J:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	R = aQ
	S = ae
L:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
N:
	T = Q
	ak = R
	al = S
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	a0 = ak
Q:
	D = T
	E = al
	j = a0
R:
	dl = m.G1
	if dl == 0 {
		goto S
	}
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
	at = D
V:
	dT = m.G1
	if dT == 0 {
		Y = at
		goto c
	}
	i = at
	v = j
	w = E
	x = f
b:
	dU = m.G1
	if dU == 0 {
		goto W
	}
	au = e
X:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	dX = m.G1
	if dX == 0 {
		goto aa
	}
	a9 = i
ab:
	Y = a9
c:
	dZ = m.G1
	if dZ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = bg
	e = bl
	av = bh
	aw = bi
	F = bj
	ax = bk
	goto i
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = q
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	m.StepsLeft = c
	return 0
j:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	h = bs
	goto k
l:
	bu = m.G0
	ay = bu - 48
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	g = az
	b = ay
	A = base.B2i32(az&32768 == 0)
	goto m
n:
	if A == 0 {
		goto ad
	}
	if g&983040 != 0 {
		i = d
		v = g
		w = F
		x = A
		goto b
	}
	Y = 2
	goto c
ae:
	if g&16777216 != 0 {
		i = d
		v = g
		w = F
		x = A
		goto b
	}
	aA = 16
	G = d + aA
	d9 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d9
	ba = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	ea = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2760
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	bx = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ba)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(b))) = b + aA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	Z = base.B2i32(d == 0)
	f = G
	goto o
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bw != 0 {
		goto ae
	}
	Y = 2
	goto c
p:
	if Z == 0 {
		goto af
	}
ag:
	H = b + 16
	s = b + 44
	goto q
af:
	bz = base.B2i32(g&2048|d&3 == 0)
	if g&2048|d&3 == 0 {
		J = g
		aC = bz
		goto u
	}
	goto ag
r:
	m.StepsLeft = c - 1
	bB = Fn7464(m, H, e, s)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = d
		l = e
		n = H
		o = s
		p = f
		q = 0
		goto a
	}
	I = bB
	goto s
t:
	if I == 0 {
		i = d
		v = I
		w = s
		x = f
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = d
	E = s
	j = bE
	goto R
v:
	B = aC
	goto w
x:
	if B != 0 {
		P = d
		C = J
		aL = B
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, _consts[45]))
	K = bH
	goto y
z:
	bJ = m.G1
	if bJ == 2 {
		goto ah
	}
	L = d
	aa = K
ai:
	bQ = m.G1
	bR = m.G1
	if bR == 2 {
		goto aj
	}
	aE = 0
ak:
	if base.B2i32(bQ == 0)|base.B2i32(aE == 0) != 0 {
		goto al
	}
	aF = L
am:
	b0 = m.G1
	if b0 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = 1
	ca = m.G1
	if ca == aI {
		k = d
		l = e
		n = K
		o = B
		p = f
		q = aI
		goto a
	}
	ab = aH
	goto A
ah:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(aD)))
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	L = bO
	aa = bP
	goto ai
ao:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = L
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aa
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	aH = 0
	goto d
aj:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aE = bX
	goto ak
al:
	m.StepsLeft = c - 1
	bY = Fn8485(m, L, aa, 2)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ao
	}
	aF = bY
	goto am
an:
	aH = aF
	goto d
B:
	aJ = 1
	N = ab>>(uint(aJ)%32) + aJ
	aK = base.B2i32(uint32(N) < 1073741824)
	if uint32(N) < 1073741824 {
		Q = d
		aQ = aK
		ae = N
		goto J
	}
	cc = *(*int32)(unsafe.Add(a, _consts[33]))
	O = cc
	ac = aK
	ad = N
	goto C
D:
	m.StepsLeft = c - 1
	Fn3993(m, O, 16806117, 0)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = O
		l = e
		n = ac
		o = ad
		p = f
		q = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(P))) = C&-16779265 + 33554432
	aM = 127
	aN = base.B2i32(uint32(C) < 4227858432)
	if uint32(C) < 4227858432 {
		T = P
		ak = aN
		al = aM
		goto O
	}
	aO = aN
	aP = aM
	goto I
K:
	aR = 1
	ci = *(*int32)(unsafe.Add(a, _consts[45]))
	R = ci
	S = ae<<(uint(aR)%32) | aR
	goto L
M:
	ck = m.G1
	if ck == 2 {
		goto ap
	}
	ag = Q
	ah = R
	ai = S
aq:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto ar
	}
	aS = 0
as:
	if base.B2i32(cs == 0)|base.B2i32(aS == 0) != 0 {
		goto at
	}
e:
	cL = m.G1
	if cL == 1 {
		k = Q
		l = e
		n = R
		o = S
		p = f
		q = 3
		goto a
	}
	goto N
ap:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	cq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = cp
	ah = cq
	ai = cr
	goto aq
au:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	goto e
ar:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aS = cz
	goto as
at:
	m.StepsLeft = c - 1
	cA = Fn8501(m, ag, ah, ai)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto au
	}
	goto e
P:
	am = 0
	cN = m.G1
	if cN == 2 {
		goto av
	}
	an = 2761
	ao = b
	ap = 2618
	U = T
	aT = am
	aU = am
aw:
	cY = m.G1
	if cY == 2 {
		goto ax
	}
	aV = am
ay:
	c5 = m.G1
	if c5 == 0 {
		goto az
	}
	ar = aT
	as = aU
aA:
	c7 = m.G1
	aX = 0
	if base.B2i32(c7 == aX)|base.B2i32(aV == aX) != 0 {
		goto aB
	}
	aY = U
aC:
	da = m.G1
	if da == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		k = T
		l = e
		n = ak
		o = al
		p = f
		q = 4
		goto a
	}
	a0 = aZ
	goto Q
av:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+20))
	an = cS
	ao = cT
	ap = cU
	U = cV
	aT = cX
	aU = cW
	goto aw
aE:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ar
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 24
	aZ = 0
	goto f
ax:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aV = c4
	goto ay
az:
	c6 = m.G0
	aq = c6 - 16
	m.G0 = aq
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aW
	ar = aW
	as = aq
	goto aA
aB:
	m.StepsLeft = c - 1
	c8 = Fn4149(m, ar, an, ao, ap, U)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aE
	}
	aY = c8
	goto aC
aD:
	m.G0 = as + 16
	aZ = aY
	goto f
S:
	if j == 10 {
		i = D
		v = j
		w = E
		x = f
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if dm != dn {
		i = D
		v = j
		w = E
		x = f
		goto b
	}
	goto T
U:
	a1 = 0
	dp = m.G1
	if dp == 2 {
		goto aF
	}
	V = j
	a3 = a1
aG:
	dw = m.G1
	if dw == 2 {
		goto aH
	}
	a4 = a1
aI:
	dD = m.G1
	if dD == 0 {
		goto aJ
	}
	X = a3
aK:
	dF = m.G1
	a5 = 0
	if base.B2i32(dF == a5)|base.B2i32(a4 == a5) != 0 {
		goto aL
	}
	a6 = V
aM:
	dI = m.G1
	if dI == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dS = m.G1
	if dS == 1 {
		k = D
		l = e
		n = j
		o = E
		p = f
		q = 5
		goto a
	}
	at = a8
	goto V
aF:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(a2)))
	dv = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	V = du
	a3 = dv
	goto aG
aO:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = X
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	a8 = 0
	goto g
aH:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a4 = dC
	goto aI
aJ:
	dE = m.G0
	W = dE - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = e
	X = W
	goto aK
aL:
	m.StepsLeft = c - 1
	dG = Fn3065(m, 2, X)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aO
	}
	a6 = dG
	goto aM
aN:
	m.G0 = X + 16
	a8 = a6
	goto g
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	au = b + 16
	goto X
Y:
	m.StepsLeft = c - 1
	Fn4734(m, i, 2762, au)
	a = m.M
	c = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		k = i
		l = au
		n = v
		o = w
		p = x
		q = 6
		goto a
	}
	goto Z
aa:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = dY
	goto ab
ac:
	m.G0 = b + 48
	m.StepsLeft = c
	return Y
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dn, do, dp, dq, dr, t, ds, dt, du, dv, dw, dx, dy, d, e int32
	var bT, bU, u, v, aN, dz, dA, dB, dC, dD, dE, dF, g, dG, dH, bV int32
	var c, ab, dI, dJ, dK, bW, aO, bX, dL, dM, ac, f, dN, bY, aP, dO int32
	var bZ, H, dP, dQ, dR, dS, dT, I, dU, dV, dW, dX, dY, J, B, b0 int32
	var b1, aQ, dZ, d0, d1, d2, d3, d4, d5, ad, d6, d7, b2, d8, d9, aR int32
	var r, ea, ae, eb, b3, ec, ed, af, ee, ef, ag, eg, eh, b4, ei, aS int32
	var ej, ek, el, aT, aU, aV, em, b5, en, eo, ep, aW, aX, aY, aZ, a0 int32
	var eq, er, es, et, eu, ev, K, ew, ex, ey, ez, a1, eA, ah, eB, a2 int32
	var eC, eD, eE, eF, eG, b6, eH, eI, ai, b7, eJ, eK, eL, eM, eN, eO int32
	var eP, b8, eQ, b9, w, ca, eR, eS, eT, cb, eU, eV, a3, eW, cc, eX int32
	var eY, eZ, e0, e1, e2, e3, cd, e4, e5, e6, ce, cf, e7, cg, e8, e9 int32
	var aj, fa, ak, fb, fc, fd, fe, ff, L, fg, fh, fi, fj, fk, h, C int32
	var a4, ch, a5, fl, fm, fn, fo, fp, fq, fr, N, fs, ft, ci, s, fu int32
	var cj, fv, fw, D, fx, fy, O, fz, fA, ck, fB, fC, cl, fD, a6, a7 int32
	var fE, fF, cm, fG, a8, fH, a9, P, fI, fJ, fK, al, am, fL, fM, fN int32
	var cn, ba, co, fO, fP, bb, fQ, fR, fS, an, ao, ap, aq, ar, fT, fU int32
	var fV, fW, fX, fY, Q, fZ, f0, f1, cp, f2, E, f3, bc, f4, f5, f6 int32
	var f7, f8, cq, f9, ga, bd, cr, gb, be, gc, gd, ge, gf, gg, gh, gi int32
	var gj, cs, gk, gl, bf, gm, ct, gn, gp, bg, gq, gr, gs, gt, gu, gv int32
	var cu, gw, gx, gy, cv, gz, x, gA, gB, as, gC, at, gD, R, gE, gF int32
	var gG, gH, gI, au, gJ, gK, gL, gM, av, cw, cx, cy, gN, gO, gP, gQ int32
	var gR, gS, gT, cz, gU, gV, bh, cA, cB, cC, cD, cE, gW, aw, gX, cF int32
	var ax, cG, ay, gY, cH, gZ, cI, cJ, cK, cL, cM, g0, bi, bj, g1, cN int32
	var g2, g3, g4, g5, g6, g7, g8, g9, az, ha, hb, hc, hd, y, he, S int32
	var hf, hg, hh, hi, hj, hk, hl, z, hm, hn, ho, hp, hq, hr, hs, ht int32
	var cO, hu, hv, cP, bk, hw, bl, cQ, bm, bn, hx, cR, hy, cS, T, hz int32
	var hA, hB, hC, hD, cT, hE, hF, hG, hH, hI, bo, hJ, U, hK, hL, aA int32
	var hM, hN, hO, hP, hQ, aB, hR, hS, hT, hU, aC, bp, bq, br, hV, hW int32
	var hX, hY, hZ, h0, h1, bs, h2, h3, aD, h4, cU, cV, h5, h6, V, h7 int32
	var h8, h9, ia, bt, bu, bv, ib, ic, cW, id, cX, ie, cY, cZ, c0, c1 int32
	var c2, ig, ih, ii, ij, ik, il, aE, im, in, io, c3, ip, c4, aF, iq int32
	var ir, aG, is, it, bw, iu, c5, iv, iw, ix, iy, aH, iz, W, iA, X int32
	var iB, iC, Y, iD, iE, iF, bx, iG, aI, by, iH, iI, c6, iJ, c7, c8 int32
	var bz, aJ, iK, aK, bA, bB, bC, bD, iL, c9, iM, iN, da, bE, bF, bG int32
	var bH, iO, db, bI, iP, aL, iQ, iR, iS, iT, iU, Z, iV, iW, iX, iY int32
	var iZ, bJ, aM, dc, bK, dd, i0, i1, i2, i3, i4, i5, i6, bL, i7, de int32
	var bM, bN, bO, i8, df, i9, ja, F, jb, dg, jc, jd, dh, bP, je, di int32
	var jf, jg, dj, dk, dl, jh, ji, jj, jk, jl, jm, aa, jn, jo, jp, dm int32
	var jq, bQ, jr, js, jt, bR, bS, ju, jv, jw, i, j, k, l, n, o int32
	var p, q, jx, jy, jz, jA, jB, jC, A, jD, jE, jF int32
	_ = en
	G = 0
	dn = m.G1
	if dn == 2 {
		goto x
	}
	d = l0
	e = l1
	bT = l2
	bU = G
	u = G
	v = G
	aN = G
y:
	dz = m.G1
	if dz == 2 {
		goto z
	}
	g = G
A:
	dG = m.G1
	if dG == 0 {
		goto B
	}
	c = bT
	ab = bU
C:
	dI = m.G1
	if dI == 0 {
		goto D
	}
	ac = ab
	f = aN
E:
	dN = m.G1
	if dN == 0 {
		goto F
	}
	aP = ac
G:
	dO = m.G1
	bZ = 0
	if base.B2i32(dO == bZ)|base.B2i32(g == bZ) != 0 {
		goto H
	}
I:
	a1 = aP
f:
	eA = m.G1
	if eA != 0 {
		goto J
	}
	ah = c + 8
K:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 1) != 0 {
		goto L
	}
	cg = ah
M:
	e8 = m.G1
	if e8 == 0 {
		goto N
	}
	aj = cg
O:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(g == 2) != 0 {
		goto P
	}
	E = aj
Q:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	x = v
S:
	gA = m.G1
	if gA == 0 {
		goto T
	}
	as = u
U:
	gC = m.G1
	if gC == 0 {
		goto V
	}
	at = as
W:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
Y:
	y = at
Z:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	U = E
ab:
	hK = m.G1
	if hK|U != 0 {
		goto ac
	}
	aF = 2
ad:
	iq = m.G1
	if iq == 0 {
		goto ae
	}
af:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	aH = aF
ah:
	iz = m.G1
	if iz != 0 {
		goto ai
	}
	W = base.B2i32(aH != 2)
aj:
	iA = m.G1
	if iA == 0 {
		goto ak
	}
	X = aH
al:
	iB = m.G1
	if iB == 0 {
		goto am
	}
	Y = d
an:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(g == 8) != 0 {
		goto ao
	}
	bx = X
ap:
	iG = m.G1
	if iG == 0 {
		bz = Y
		aJ = bx
		goto g
	}
	aI = Y
	by = bx
aq:
	iH = m.G1
	if iH == 0 {
		goto ar
	}
	c7 = aI
	c8 = by
as:
	bz = c7
	aJ = c8
g:
	iK = m.G1
	if iK == 0 {
		goto at
	}
	aK = bz
	bA = aJ
	bB = y
	bC = W
	bD = f
au:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(g == 9) != 0 {
		goto av
	}
aw:
	iN = m.G1
	if iN == 0 {
		goto ax
	}
	da = aK
	bE = bA
	bF = bB
	bG = bC
	bH = bD
ay:
	iO = m.G1
	if iO == 0 {
		goto az
	}
	bI = da
aA:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(g == 10) != 0 {
		goto aB
	}
	bQ = bI
aC:
	jr = m.G1
	if jr == 0 {
		goto aD
	}
	bR = e
	bS = c
aE:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(g == 11) != 0 {
		goto aF
	}
aG:
	jw = m.G1
	if jw == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 28
	dr = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	dt = *(*int32)(unsafe.Add(a, uint32(t)+8))
	du = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = ds
	e = dy
	bT = dt
	bU = du
	u = dv
	v = dw
	aN = dx
	goto y
a:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = q
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = p
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 28
	m.StepsLeft = b
	return 0
z:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	g = dF
	goto A
B:
	dH = m.G0
	bV = dH - 16
	m.G0 = bV
	c = bV
	ab = base.B2i32(uint32(d-3) <= 4294967293)
	goto C
D:
	if ab != 0 {
		aK = d
		bA = ab
		bB = u
		bC = v
		bD = aN
		goto au
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ
	dK = m.G0
	bW = 16
	aO = dK - bW
	m.G0 = aO
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bX
	dL = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	m.StepsLeft = b - 1
	dM = Fn8588(m, dL)
	a = m.M
	b = m.StepsLeft
	m.G0 = aO + bW
	ac = base.B2i32(d != 2)
	f = base.B2i32(dM != 0)
	goto E
F:
	if ac != 0 {
		a1 = ac
		goto f
	}
	bY = base.B2i32(f == 0)
	if f == 0 {
		a1 = bY
		goto f
	}
	aP = bY
	goto G
H:
	H = 0
	dP = m.G1
	if dP == 2 {
		goto aI
	}
	J = 16790842
	B = H
	b0 = H
	b1 = H
	aQ = H
aJ:
	dZ = m.G1
	if dZ == 2 {
		goto aK
	}
	ad = H
aL:
	d6 = m.G1
	if d6 == 0 {
		goto aM
	}
	aR = b0
	r = b1
aN:
	ea = m.G1
	if ea == 0 {
		goto aO
	}
	ae = aR
aP:
	eb = m.G1
	b3 = 0
	if base.B2i32(eb == b3)|base.B2i32(ad == b3) != 0 {
		goto aQ
	}
	af = ae
aR:
	ee = m.G1
	if ee == 0 {
		goto aS
	}
	ag = aQ
aT:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(ad == 1) != 0 {
		goto aU
	}
	aS = B
aV:
	ej = m.G1
	if ej == 0 {
		goto aW
	}
	aT = J
	aU = aS
	aV = af
aX:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(ad == 2) != 0 {
		goto aY
	}
h:
	ep = m.G1
	if ep == 0 {
		goto aZ
	}
i:
	ez = m.G1
	if ez == 1 {
		i = d
		j = e
		k = c
		l = aP
		n = u
		o = v
		p = f
		q = 0
		goto a
	}
	goto I
aI:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 20
	dT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(I)))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = dU
	B = dY
	b0 = dV
	b1 = dW
	aQ = dX
	goto aJ
d:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = a0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aW
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aZ
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	goto i
aK:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	ad = d5
	goto aL
aM:
	d7 = m.G0
	b2 = d7 - 16
	m.G0 = b2
	m.StepsLeft = b - 1
	d8 = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aR = base.B2i32(d9 == 2)
	r = b2
	goto aN
aO:
	if aR != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	ae = r + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	ec = Fn8830(m, ae)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		aW = J
		aX = B
		aY = ae
		aZ = aQ
		a0 = 0
		goto d
	}
	af = ec
	goto aR
aS:
	ef = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ag = ef
	goto aT
aU:
	m.StepsLeft = b - 1
	eh = Fn4000(m, 0, af, ag, J, B)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	ei = m.G1
	if ei == b4 {
		aW = J
		aX = B
		aY = af
		aZ = ag
		a0 = b4
		goto d
	}
	aS = eh
	goto aV
aW:
	ek = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aS
	el = *(*int32)(unsafe.Add(a, _consts[18]))
	aT = ek
	aU = el
	aV = r + 12
	goto aX
aY:
	b5 = 1
	m.StepsLeft = b - 1
	en = Fn8712(m, aT, aU, b5, aV)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == b5 {
		aW = aT
		aX = aU
		aY = aV
		aZ = ag
		a0 = 2
		goto d
	}
	goto h
aZ:
	m.G0 = r + 16
	goto i
J:
	ah = a1
	goto K
L:
	a2 = 0
	eC = m.G1
	if eC == 2 {
		goto a0
	}
	ai = ah
	b7 = a2
a1:
	eJ = m.G1
	if eJ == 2 {
		goto a2
	}
	b8 = a2
a3:
	eQ = m.G1
	if eQ == 0 {
		goto a4
	}
	w = b7
	ca = a2
a5:
	eR = m.G1
	if eR == 0 {
		goto a6
	}
a7:
	eT = m.G1
	cb = 0
	if base.B2i32(eT == cb)|base.B2i32(b8 == cb) != 0 {
		goto a8
	}
	a3 = w
a9:
	eW = m.G1
	if eW == 0 {
		goto ba
	}
bb:
	cc = a3
bc:
	eX = m.G1
	if eX == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cf = 1
	e7 = m.G1
	if e7 == cf {
		i = d
		j = e
		k = c
		l = ah
		n = u
		o = v
		p = f
		q = cf
		goto a
	}
	cg = ce
	goto M
a0:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 8
	eG = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(b6)))
	eI = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ai = eH
	b7 = eI
	goto a1
be:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ai
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = w
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	ce = 0
	goto j
a2:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	b8 = eP
	goto a3
a4:
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	w = b9
	ca = base.B2i32(b9 == 0)
	goto a5
a6:
	if ca != 0 {
		goto k
	}
	if w&3 != 0 {
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(w)))
	if eS&31 == 5 {
		cc = w
		goto bc
	}
k:
	goto a7
a8:
	m.StepsLeft = b - 1
	eU = Fn6094(m, w, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto be
	}
	a3 = eU
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(ai))) = a3
	goto bb
bd:
	ce = cc
	goto j
N:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = e9
	goto O
P:
	ak = 0
	fb = m.G1
	if fb == 2 {
		goto bf
	}
	h = aj
	C = 16878833
	a4 = ak
	ch = ak
	a5 = ak
bg:
	fl = m.G1
	if fl == 2 {
		goto bh
	}
	N = ak
bi:
	fs = m.G1
	if fs == 0 {
		goto bj
	}
	s = ch
bk:
	fu = m.G1
	cj = 0
	if base.B2i32(fu == cj)|base.B2i32(N == cj) != 0 {
		goto bl
	}
	D = a4
bm:
	fx = m.G1
	if fx == 0 {
		goto bn
	}
	O = a5
bo:
	fz = m.G1
	if fz == 0 {
		goto bp
	}
	a7 = D
bq:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(N == 1) != 0 {
		goto br
	}
	a8 = h
bs:
	fH = m.G1
	if fH == 0 {
		goto bt
	}
	a9 = a8
	P = a7
l:
	fI = m.G1
	if fI == 0 {
		goto bu
	}
	al = a9
	am = C
bv:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(N == 2) != 0 {
		goto bw
	}
bx:
	fN = m.G1
	if fN == 0 {
		goto by
	}
	cn = al
	ba = am
	co = P
bz:
	fO = m.G1
	if fO == 0 {
		goto bA
	}
	bb = cn
bB:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(N == 3) != 0 {
		goto bC
	}
bD:
	fS = m.G1
	if fS == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f2 = m.G1
	if f2 == 1 {
		i = d
		j = e
		k = c
		l = aj
		n = u
		o = v
		p = f
		q = 2
		goto a
	}
	E = cp
	goto Q
bf:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 20
	ff = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(L)))
	fh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	h = fg
	C = fk
	a4 = fh
	ch = fi
	a5 = fj
	goto bg
b:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = ar
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = an
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aq
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	cp = 0
	goto m
bh:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	N = fr
	goto bi
bj:
	ft = m.G0
	ci = ft - 32
	m.G0 = ci
	s = ci
	goto bk
bl:
	m.StepsLeft = b - 1
	fv = Fn3570(m, h)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		an = h
		ao = C
		ap = a4
		aq = a5
		ar = 0
		goto b
	}
	D = fv
	goto bm
bn:
	fy = *(*int32)(unsafe.Add(a, uint32(D+12)))
	O = base.B2i32(fy != 1)
	goto bo
bp:
	if O != 0 {
		a9 = h
		P = D
		goto l
	}
	m.StepsLeft = b - 1
	fA = Fn3565(m, D)
	a = m.M
	b = m.StepsLeft
	if fA != 0 {
		a9 = h
		P = D
		goto l
	}
	ck = h + 16
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fB&32 != 0 {
		goto bF
	}
	cl = ck
bG:
	fD = *(*int32)(unsafe.Add(a, uint32(h+12)))
	m.StepsLeft = b - 1
	a6 = Fn9830(m, cl, 0, fD)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		cn = h
		ba = C
		co = a6
		goto bz
	}
	a7 = a6
	goto bq
bF:
	fC = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fC
	goto bG
br:
	m.StepsLeft = b - 1
	fF = Fn7617(m, h)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fG = m.G1
	if fG == cm {
		an = h
		ao = C
		ap = a7
		aq = O
		ar = cm
		goto b
	}
	a8 = fF
	goto bs
bt:
	m.G0 = s + 32
	cp = a8
	goto m
bu:
	fJ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = fJ
	fK = *(*int32)(unsafe.Add(a, _consts[5]))
	al = fK
	am = s + 16
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16816955, am)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		an = al
		ao = am
		ap = P
		aq = O
		ar = 2
		goto b
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	fP = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = fP
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3993(m, bb, 16868106, s)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		an = bb
		ao = ba
		ap = co
		aq = O
		ar = 3
		goto b
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bc = 0
	f4 = m.G1
	if f4 == 2 {
		goto bH
	}
	bd = bc
	cr = bc
bI:
	gb = m.G1
	if gb != 0 {
		goto bJ
	}
	be = 0
bK:
	gc = m.G1
	gd = m.G1
	if gd == 2 {
		goto bL
	}
	cs = bc
bM:
	if base.B2i32(gc == 0)|base.B2i32(cs == 0) != 0 {
		goto bN
	}
	bf = bd
bO:
	gm = m.G1
	if gm == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gz = m.G1
	if gz == 1 {
		i = d
		j = e
		k = c
		l = E
		n = u
		o = v
		p = f
		q = 3
		goto a
	}
	x = cv
	goto S
bH:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 8
	f8 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	ga = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	bd = ga
	cr = f9
	goto bI
bQ:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = 0
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = be
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = bd
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 8
	cv = 0
	goto n
bJ:
	be = cr
	goto bK
bL:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cs = gj
	goto bM
bN:
	m.StepsLeft = b - 1
	gk = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bQ
	}
	bf = gk
	goto bO
bP:
	if bf < 0 {
		bg = be
		goto o
	}
	ct = bf & 16777215
	gn = *(*int32)(unsafe.Add(a, _consts[46]))
	if gn <= ct {
		bg = 0
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ct<<4)+uint32(_consts[47])))
	bg = gp
o:
	cv = bg
	goto n
T:
	gB = *(*int32)(unsafe.Add(a, _consts[22]))
	as = gB
	goto U
V:
	if as != 0 {
		y = as
		goto Z
	}
	at = c + 12
	goto W
X:
	R = 0
	gE = m.G1
	if gE == 2 {
		goto bR
	}
	av = at
	cw = R
	cx = R
	cy = R
bS:
	gN = m.G1
	if gN == 2 {
		goto bT
	}
	cz = R
bU:
	gU = m.G1
	if gU == 0 {
		goto bV
	}
	cF = R
	ax = cw
	cG = cx
	ay = cy
bW:
	gY = m.G1
	if gY == 0 {
		goto bX
	}
	bj = cG
bY:
	g1 = m.G1
	cN = 0
	if base.B2i32(g1 == cN)|base.B2i32(cz == cN) != 0 {
		goto bZ
	}
p:
	g3 = m.G1
	if g3 == 0 {
		goto b0
	}
q:
	hd = m.G1
	if hd == 1 {
		i = d
		j = e
		k = c
		l = E
		n = at
		o = x
		p = f
		q = 4
		goto a
	}
	goto Y
bR:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 16
	gI = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(au)))
	gK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = gJ
	cw = gM
	cx = gK
	cy = gL
	goto bS
b1:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(az))) = av
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ax
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 16
	goto q
bT:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	cz = gT
	goto bU
bV:
	gV = m.G0
	bh = gV - 16
	m.G0 = bh
	cA = *(*int32)(unsafe.Add(a, _consts[42]))
	cB = *(*int32)(unsafe.Add(a, _consts[22]))
	if cB != 0 {
		aw = cB
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = cC
	cD = 0
	cE = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	if cE == cD {
		aw = cD
		goto r
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cE+12)))
	aw = gW
r:
	gX = *(*int32)(unsafe.Add(a, uint32(cA+44)))
	cF = base.B2i32(aw != gX)
	ax = bh
	cG = aw
	ay = cA
	goto bW
bX:
	if cF == 0 {
		goto b2
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if cJ != 0 {
		bi = cJ
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cK
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	if cM == cL {
		bi = cL
		goto s
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cM+12)))
	bi = g0
s:
	bj = bi
	goto bY
b2:
	cH = ay + 48
	gZ = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = gZ + 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	*(*int32)(unsafe.Add(a, uint32(av))) = cI
	goto p
bZ:
	m.StepsLeft = b - 1
	Fn9086(m, bj, ay, av)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		goto b1
	}
	goto p
b0:
	m.G0 = ax + 16
	goto q
aa:
	S = 0
	hf = m.G1
	if hf == 2 {
		goto b3
	}
	z = E
b4:
	hm = m.G1
	hn = m.G1
	if hn == 2 {
		goto b5
	}
	cO = S
b6:
	if base.B2i32(hm == 0)|base.B2i32(cO == 0) != 0 {
		goto b7
	}
b8:
	hv = m.G1
	if hv == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hJ = m.G1
	if hJ == 1 {
		i = d
		j = e
		k = c
		l = E
		n = y
		o = x
		p = f
		q = 5
		goto a
	}
	U = bo
	goto ab
b3:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	z = hl
	goto b4
ca:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + cT
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = z
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + cT
	bo = 0
	goto e
b5:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	cO = ht
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto ca
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	cP = Fn9834(m, z, 61)
	a = m.M
	b = m.StepsLeft
	if z == cP {
		goto cb
	}
	bk = cP - z
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bk+z))))
	if hw != 0 {
		T = S
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, _consts[48]))
	if bl == 0 {
		T = S
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cQ == 0 {
		T = S
		goto c
	}
	bm = cQ
	bn = bl + 4
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hx = Fn9842(m, z, bm, bk)
	a = m.M
	b = m.StepsLeft
	if hx == 0 {
		goto cd
	}
ce:
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cS != 0 {
		bm = cS
		bn = bn + 4
		goto cc
	}
	T = S
c:
	bo = T
	goto e
cb:
	bo = 0
	goto e
cf:
	T = cR + 1
	goto c
cd:
	cR = bm + bk
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if hy == 61 {
		goto cf
	}
	goto ce
ac:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(g == 6) != 0 {
		goto cg
	}
	c4 = U
ch:
	aF = c4
	goto ad
cg:
	aA = 0
	hM = m.G1
	if hM == 2 {
		goto ci
	}
	aC = U
	bp = aA
	bq = aA
	br = aA
cj:
	hV = m.G1
	if hV == 2 {
		goto ck
	}
	bs = aA
cl:
	h2 = m.G1
	if h2 == 0 {
		goto cm
	}
	aD = aC
cn:
	h4 = m.G1
	cU = 0
	if base.B2i32(h4 == cU)|base.B2i32(bs == cU) != 0 {
		goto co
	}
cp:
	h6 = m.G1
	if h6 == 0 {
		goto cq
	}
	V = aD
cr:
	h7 = m.G1
	if h7 == 0 {
		goto cs
	}
	bt = bp
	bu = bq
	bv = br
ct:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(bs == 1) != 0 {
		goto cu
	}
	cX = V
cv:
	ie = m.G1
	if ie == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ip = m.G1
	if ip == 1 {
		i = d
		j = e
		k = c
		l = U
		n = y
		o = x
		p = f
		q = 6
		goto a
	}
	c4 = c3
	goto ch
ci:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 16
	hQ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(aB)))
	hS = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = hR
	bp = hU
	bq = hS
	br = hT
	goto cj
u:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = c2
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cY
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cZ
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 16
	c3 = 0
	goto t
ck:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	bs = h1
	goto cl
cm:
	if aC != 0 {
		V = aC
		goto cr
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = h3
	goto cn
co:
	cV = 0
	m.StepsLeft = b - 1
	Fn3993(m, aD, 16845420, cV)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		cY = aD
		cZ = bp
		c0 = bq
		c1 = br
		c2 = cV
		goto u
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	h8 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	h9 = Fn9840(m, V)
	a = m.M
	b = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, _consts[49]))
	bt = h9
	bu = ia
	bv = h8
	goto ct
cu:
	m.StepsLeft = b - 1
	ic = Fn7527(m, bv, V, bt, bu)
	a = m.M
	b = m.StepsLeft
	cW = 1
	id = m.G1
	if id == cW {
		cY = V
		cZ = bt
		c0 = bu
		c1 = bv
		c2 = cW
		goto u
	}
	cX = ic
	goto cv
cw:
	c3 = cX
	goto t
ae:
	ir = *(*int32)(unsafe.Add(a, _consts[22]))
	if ir == 0 {
		goto cx
	}
cy:
	goto af
cx:
	aG = *(*int32)(unsafe.Add(a, _consts[42]))
	is = *(*int32)(unsafe.Add(a, uint32(aG+184)))
	it = *(*int32)(unsafe.Add(a, uint32(aG+44)))
	if is == it {
	}
	bw = aG + 48
	iu = *(*int32)(unsafe.Add(a, uint32(bw)))
	c5 = iu - 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = c5
	*(*int32)(unsafe.Add(a, uint32(c+12))) = c5
	iv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if iv == 0 {
		goto cz
	}
cA:
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(aG+44))) = 0
	goto cA
ag:
	m.StepsLeft = b - 1
	ix = Fn4806(m, aF, x)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		i = d
		j = e
		k = c
		l = aF
		n = y
		o = x
		p = f
		q = 7
		goto a
	}
	aH = ix
	goto ah
ai:
	W = x
	goto aj
ak:
	if W != 0 {
		bz = d
		aJ = aH
		goto g
	}
	X = base.B2i32(f == 0)
	goto al
am:
	if X != 0 {
		aI = d
		by = X
		goto aq
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = iC
	goto an
ao:
	m.StepsLeft = b - 1
	iE = Fn8777(m, Y)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		i = Y
		j = e
		k = c
		l = X
		n = y
		o = W
		p = f
		q = 8
		goto a
	}
	bx = iE
	goto ap
ar:
	iI = base.B2i32(aI == 1)
	if aI == 1 {
		da = iI
		bE = by
		bF = y
		bG = W
		bH = f
		goto ay
	}
	c6 = e + 4
	iJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = c6
	c8 = iJ
	goto as
at:
	m.G0 = c + 16
	m.StepsLeft = b
	return aJ
av:
	c9 = 1
	m.StepsLeft = b - 1
	Fn8601(m, aK, c9, 2)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == c9 {
		i = aK
		j = e
		k = c
		l = bA
		n = bB
		o = bC
		p = bD
		q = 9
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	db = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	bI = db
	goto aA
aB:
	aL = 0
	iQ = m.G1
	if iQ == 2 {
		goto cB
	}
	bJ = 16984209
	aM = c
	dc = aL
	bK = aL
	dd = aL
cC:
	i0 = m.G1
	if i0 == 2 {
		goto cD
	}
	bL = aL
cE:
	i7 = m.G1
	if i7 == 0 {
		goto cF
	}
	bN = dc
	bO = dd
cG:
	i8 = m.G1
	df = 0
	if base.B2i32(i8 == df)|base.B2i32(bL == df) != 0 {
		goto cH
	}
	F = bN
cI:
	jb = m.G1
	if jb == 0 {
		goto cJ
	}
	bP = bK
cK:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(bL == 1) != 0 {
		goto cL
	}
cM:
	jg = m.G1
	if jg == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jq = m.G1
	if jq == 1 {
		i = bI
		j = e
		k = c
		l = bE
		n = bF
		o = bG
		p = bH
		q = 10
		goto a
	}
	bQ = dm
	goto aC
cB:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 20
	iU = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(Z)))
	iW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bJ = iV
	aM = iZ
	dc = iW
	bK = iX
	dd = iY
	goto cC
w:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = dl
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bO
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 20
	dm = 0
	goto v
cD:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	bL = i6
	goto cE
cF:
	de = m.G0
	bM = de - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aM
	bN = de
	bO = bM
	goto cG
cH:
	m.StepsLeft = b - 1
	i9 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		dj = bN
		dk = bK
		dl = 0
		goto w
	}
	F = i9
	goto cI
cJ:
	dg = F + 16
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if jc&32 != 0 {
		goto cO
	}
	dh = dg
cP:
	bP = dh
	goto cK
cO:
	jd = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = jd
	goto cP
cL:
	m.StepsLeft = b - 1
	Fn7445(m, F, bP, bJ, aM)
	a = m.M
	b = m.StepsLeft
	di = 1
	jf = m.G1
	if jf == di {
		dj = F
		dk = bP
		dl = di
		goto w
	}
	goto cM
cN:
	m.G0 = bO + 16
	dm = F
	goto v
aD:
	js = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jt = *(*int32)(unsafe.Add(a, _consts[50]))
	bR = jt
	bS = js
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4764(m, bQ, bR, bS)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		i = bQ
		j = bR
		k = bS
		l = bE
		n = bF
		o = bG
		p = bH
		q = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, bh, bi, bj, bk, bl, o, bm, bn, bo, bp, bq, c, f, aw, ax int32
	var ay, br, bs, bt, bu, bv, bw, bx, p, by, bz, az, bA, X, aA, aB int32
	var bB, bC, Y, b, q, r, bD, aC, bE, aD, bF, bG, bH, bI, bJ, A int32
	var bK, bL, bM, bN, B, aE, Z, aa, bO, bP, bQ, bR, bS, bT, bU, aF int32
	var bV, bW, ab, bX, aG, bY, bZ, b0, b1, b2, C, b3, b4, b5, b6, D int32
	var ac, ad, ae, b7, b8, b9, ca, cb, cc, cd, ce, aH, aI, cf, cg, aJ int32
	var ch, ci, cj, ck, cl, cm, cn, E, co, cp, cq, aK, cr, aL, cs, ct int32
	var cu, cv, cw, cx, cy, F, cz, cA, cB, aM, cC, s, cD, cE, aN, aO int32
	var aP, cF, G, H, cG, cH, cI, t, aQ, cJ, af, d, I, cK, cL, ag int32
	var ah, g, cM, cN, aR, aS, cO, ai, J, u, K, aj, cP, aT, cQ, cR int32
	var cS, cT, cU, ak, cV, cW, cX, L, al, aU, cY, cZ, c0, c1, c2, c3 int32
	var c4, aV, c5, c6, aW, h, c7, aX, aY, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, am, di, dj, dk, aZ, dl, dm, v, a0, a1, dn, a2, a3 int32
	var a4, a5, w, N, O, P, do, a6, dp, dq, x, y, i, j, dr, Q int32
	var a7, an, ao, ds, ap, dt, du, dv, dw, dx, k, dy, dz, dA, dB, dC int32
	var dD, aq, ar, as, R, a8, a9, dE, dF, dG, dH, dI, dJ, dK, ba, dL int32
	var dM, at, bb, au, av, dN, bc, dO, dP, bd, dQ, dR, dS, dT, dU, dV int32
	var dW, l, dX, dY, dZ, be, d0, bf, bg, d1, S, T, U, V, W, d2 int32
	var d3, d4, d5, d6, d7, z, d8, d9, ea int32
	var eb float64
	var ec int64
	n = 0
	bh = m.G1
	if bh == 2 {
		goto i
	}
	c = l0
	f = l1
	aw = l2
	ax = n
	ay = n
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	p = n
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	b = aw
	q = ax
	r = ay
n:
	bD = m.G1
	if r != 0 {
		goto o
	}
	aC = 1
p:
	if aC != 0 {
		goto q
	}
	aO = q
	aP = r
r:
	cF = m.G1
	if cF == 0 {
		goto s
	}
	G = aO
	H = aP
t:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	d = G
	I = H
v:
	cK = m.G1
	if cK == 0 {
		goto w
	}
	u = c
	K = f
	aj = I
x:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	v = u
	a0 = K
	a1 = aj
B:
	dn = m.G1
	if dn == 0 {
		goto C
	}
	a4 = a0
	a5 = a1
D:
	w = v
	N = a4
	O = d
	P = a5
d:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
F:
	dq = m.G1
	if dq == 0 {
		goto G
	}
	x = w
	y = N
	i = O
	j = P
a:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	an = x
	ao = y
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(p == 3) != 0 {
		goto J
	}
	bf = i
K:
	bg = bf
L:
	d1 = m.G1
	if d1 == 0 {
		goto M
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
	o = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bm
	f = bq
	aw = bn
	ax = bp
	ay = bo
	goto j
b:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = W
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	m.StepsLeft = e
	return 0
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	p = bx
	goto l
m:
	bz = m.G0
	az = bz - 16432
	m.G0 = az
	bA = m.G0
	X = bA - 16
	m.G0 = X
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(aB+248)))
	if bB == 0 {
		goto N
	}
	Y = 2
O:
	m.G0 = X + 16
	b = az
	q = Y
	r = base.B2i32(Y == 2)
	goto n
N:
	bC = *(*int32)(unsafe.Add(a, uint32(aB+244)))
	Y = bC
	goto O
o:
	aC = bD
	goto p
q:
	bE = m.G1
	aD = 0
	if base.B2i32(bE == aD)|base.B2i32(p == aD) != 0 {
		goto P
	}
	s = q
Q:
	cD = m.G1
	if cD == 0 {
		goto R
	}
	aN = r
S:
	aO = s
	aP = aN
	goto r
P:
	bF = m.G1
	if bF == 2 {
		goto T
	}
	B = q
	aE = n
	Z = c
	aa = f
U:
	bO = m.G1
	if bO == 2 {
		goto V
	}
	aF = n
W:
	bV = m.G1
	if bV == 0 {
		goto X
	}
	ab = aE
Y:
	bX = m.G1
	aG = 0
	if base.B2i32(bX == aG)|base.B2i32(aF == aG) != 0 {
		goto Z
	}
	aL = B
aa:
	cs = m.G1
	if cs == 0 {
		aM = aL
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = m.G1
	if cC == 1 {
		S = c
		T = f
		U = q
		V = r
		W = 0
		goto b
	}
	s = aM
	goto Q
T:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bK
	aE = bN
	Z = bL
	aa = bM
	goto U
ab:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ab
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	aM = 0
	goto e
V:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aF = bU
	goto W
X:
	bW = *(*int32)(unsafe.Add(a, _consts[51]))
	ab = bW
	goto Y
Z:
	bY = m.G1
	if bY == 2 {
		goto ac
	}
	D = B
	ac = ab
	ad = Z
	ae = aa
ad:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto ae
	}
	aH = 0
af:
	if base.B2i32(b7 == 0)|base.B2i32(aH == 0) != 0 {
		goto ag
	}
	aJ = D
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cr = m.G1
	if cr == 1 {
		goto ab
	}
	aL = aK
	goto aa
ac:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = b3
	ac = b4
	ad = b5
	ae = b6
	goto ad
aj:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aI
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ae
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	aK = 0
	goto f
ae:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aH = ce
	goto af
ag:
	aI = 0
	m.StepsLeft = e - 1
	cf = Fn8637(m, D, ac, ad, ae, 10, aI)
	a = m.M
	e = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aj
	}
	aJ = cf
	goto ah
ai:
	aK = aJ
	goto f
R:
	cE = base.B2i32(s != 10)
	if s != 10 {
		bg = s
		goto L
	}
	aN = cE
	goto S
s:
	G = 1
	H = base.B2i32(c <= 0)
	goto t
u:
	if H != 0 {
		w = c
		N = f
		O = G
		P = H
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cH
	if c != 1 {
		goto ak
	}
	t = G
	aQ = 2
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	if uint32(c) <= uint32(t) {
		goto am
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t<<2+f)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cJ
	af = t + 1
an:
	d = af
	I = base.B2i32(uint32(c) <= uint32(af))
	goto v
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(f+4)))
	t = 2
	aQ = cI
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	af = t
	goto an
w:
	if I != 0 {
		v = c
		a0 = f
		a1 = I
		goto B
	}
	cL = base.B2i32(d+1 != c)
	if d+1 != c {
		w = c
		N = f
		O = d
		P = cL
		goto d
	}
	ag = 0
	ah = 2
	g = *(*int32)(unsafe.Add(a, uint32(f+d<<(uint(ah)%32))))
	cM = base.B2i32(g == ah)
	if g == ah {
		x = g
		y = cM
		i = d
		j = ag
		goto a
	}
	cN = base.B2i32(g == 0)
	if g == 0 {
		J = cN
		goto c
	}
	aR = g & 3
	if aR != 0 {
		J = aR
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	cO = base.B2i32(aS&31 != 4)
	if aS&31 != 4 {
		J = cO
		goto c
	}
	eb = *(*float64)(unsafe.Add(a, uint32(g+12)))
	ai = base.F64_eq(eb, math.Float64frombits(uint64(0x7ff0000000000000)))
	if ai != 0 {
		x = g
		y = ai
		i = d
		j = ag
		goto a
	}
	J = ai
c:
	u = g
	K = J
	aj = ag
	goto x
y:
	aT = 0
	cQ = m.G1
	if cQ == 2 {
		goto ao
	}
	L = b
	al = u
	aU = aT
ap:
	cY = m.G1
	if cY == 2 {
		goto aq
	}
	aV = aT
ar:
	c5 = m.G1
	if c5 == 0 {
		goto as
	}
	h = aU
at:
	c7 = m.G1
	aX = 0
	if base.B2i32(c7 == aX)|base.B2i32(aV == aX) != 0 {
		goto au
	}
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
g:
	aZ = 1
	dl = m.G1
	if dl == aZ {
		S = u
		T = K
		U = d
		V = aj
		W = aZ
		goto b
	}
	goto z
ao:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	L = cV
	al = cW
	aU = cX
	goto ap
ax:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(am))) = L
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = h
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	goto g
aq:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aV = c4
	goto ar
as:
	c6 = m.G0
	aW = c6 - 16
	m.G0 = aW
	h = aW
	goto at
au:
	aY = 1
	m.StepsLeft = e - 1
	Fn8228(m, h, al, aY)
	a = m.M
	e = m.StepsLeft
	c8 = m.G1
	if c8 == aY {
		goto ax
	}
	goto av
aw:
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(L))) = ec
	db = base.I32_div_s(da, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_s(db)
	m.G0 = h + 16
	goto g
A:
	x = u
	y = K
	i = d
	j = b
	goto a
C:
	a2 = 0
	a3 = base.B2i32(v == d)
	if v == d {
		x = v
		y = a3
		i = d
		j = a2
		goto a
	}
	a4 = a3
	a5 = a2
	goto D
E:
	a6 = 1
	m.StepsLeft = e - 1
	Fn8601(m, w, a6, 4)
	a = m.M
	e = m.StepsLeft
	dp = m.G1
	if dp == a6 {
		S = w
		T = N
		U = O
		V = P
		W = 2
		goto b
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	a7 = b + 16
	an = a7
	ao = a7
	goto I
J:
	ap = 0
	dt = m.G1
	if dt == 2 {
		goto ay
	}
	aq = 2987
	ar = an
	as = 2988
	R = ao
	a8 = ap
	a9 = ap
az:
	dE = m.G1
	if dE == 2 {
		goto aA
	}
	ba = ap
aB:
	dL = m.G1
	if dL == 0 {
		goto aC
	}
	au = a8
	av = a9
aD:
	dN = m.G1
	bc = 0
	if base.B2i32(dN == bc)|base.B2i32(ba == bc) != 0 {
		goto aE
	}
	bd = R
aF:
	dQ = m.G1
	if dQ == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d0 = m.G1
	if d0 == 1 {
		S = an
		T = ao
		U = i
		V = j
		W = 3
		goto b
	}
	bf = be
	goto K
ay:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 24
	dx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aq = dy
	ar = dz
	as = dA
	R = dB
	a8 = dD
	a9 = dC
	goto az
aH:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = au
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	be = 0
	goto h
aA:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	ba = dK
	goto aB
aC:
	dM = m.G0
	at = dM - 16
	m.G0 = at
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bb
	au = bb
	av = at
	goto aD
aE:
	m.StepsLeft = e - 1
	dO = Fn4149(m, au, aq, ar, as, R)
	a = m.M
	e = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aH
	}
	bd = dO
	goto aF
aG:
	m.G0 = av + 16
	be = bd
	goto h
M:
	m.G0 = b + 16432
	m.StepsLeft = e
	return bg
}
func Fn5455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bb, bc, bd, be, bf, e, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, h, i, Z, l, I, d, J, j, ax, aa, ay, br, bs, bt int32
	var bu, bv, bw, bx, n, by, bz, az, bA, N, C, bB, aA, aB, ab, ac int32
	var bC, bD, bE, bF, bG, ad, bH, bI, ae, aC, bJ, bK, bL, bM, bN, bO int32
	var bP, af, bQ, bR, aD, p, aE, bS, bT, bU, aF, bV, bW, bX, bY, aG int32
	var bZ, b0, aH, b1, b2, b3, b4, b5, b6, ag, b7, b8, b9, aI, ca, D int32
	var cb, cc, cd, aJ, O, ce, cf, aK, cg, g, ch, aL, aM, aN, ci, aO int32
	var P, cj, aP, ck, aQ, q, k, E, cl, aR, aS, cm, ah, cn, co, cp int32
	var cq, cr, F, cs, ct, cu, cv, cw, cx, Q, R, S, G, aT, aU, cy int32
	var cz, cA, cB, cC, cD, cE, T, cF, cG, ai, cH, aV, cI, o, aj, cJ int32
	var aW, aX, cK, cL, r, cM, aY, aZ, cN, U, ak, al, cO, V, cP, a0 int32
	var cQ, a1, cR, am, a2, an, cS, ao, cT, cU, cV, cW, W, cX, a3, cY int32
	var cZ, c0, a4, ap, aq, ar, as, at, c1, c2, c3, c4, c5, c6, H, c7 int32
	var c8, c9, a5, da, a6, a7, c, db, X, s, dc, dd, de, df, K, dg int32
	var dh, di, dj, dk, a8, Y, dl, dm, dn, au, do, av, dp, dq, dr, ds int32
	var t, u, v, w, x, y, z, A, B, dt, du, dv, dw, dx, dy, f int32
	var dz, dA, dB int32
	var dC, a9, ba, aw int64
	_ = cU
	L = 0
	bb = m.G1
	if bb == 2 {
		goto j
	}
	h = l0
	i = l1
	Z = l2
	l = l3
	I = l4
	d = l5
	J = l6
	j = l7
	ax = L
	aa = L
	ay = L
k:
	br = m.G1
	if br == 2 {
		goto l
	}
	n = L
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	N = ax
	C = ay
o:
	bB = m.G1
	aA = 0
	if base.B2i32(bB == aA)|base.B2i32(n == aA) != 0 {
		goto p
	}
	D = N
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	O = aa
s:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	g = O
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	q = I
	k = J
	E = D
w:
	cl = m.G1
	if cl == 0 {
		goto x
	}
y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	a6 = E
A:
	a7 = l
	c = a6
B:
	db = m.G1
	if db == 0 {
		goto C
	}
	X = a7
	s = j
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
F:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
b:
	df = m.G1
	if df == 0 {
		goto H
	}
	K = X
I:
	dg = m.G1
	if dg == 0 {
		goto J
	}
K:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(n == 4) != 0 {
		goto L
	}
c:
	dj = m.G1
	if dj == 0 {
		goto M
	}
	Y = d
N:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(n == 5) != 0 {
		goto O
	}
	au = Y
P:
	do = m.G1
	if do != 0 {
		goto Q
	}
	av = base.B2i32(c == 0)
R:
	dp = m.G1
	if dp == 0 {
		goto S
	}
T:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(n == 6) != 0 {
		goto U
	}
d:
	ds = m.G1
	if ds == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 44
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
	bp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = bg
	i = bq
	Z = bh
	l = bi
	I = bj
	d = bk
	J = bl
	j = bm
	ax = bn
	aa = bo
	ay = bp
	goto k
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = B
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = C
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 44
	m.StepsLeft = b
	return 0
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	n = bx
	goto m
n:
	bz = m.G0
	az = bz - 16
	m.G0 = az
	bA = *(*int32)(unsafe.Add(a, _consts[33]))
	N = bA
	C = az
	goto o
p:
	aB = 4
	ab = 2
	ac = 0
	bC = m.G1
	if bC == ab {
		goto W
	}
	ae = N
	aC = ac
	a9 = 0
X:
	bJ = m.G1
	if bJ == 2 {
		goto Y
	}
	af = ac
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	p = aC
	aE = ac
	aw = a9
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
ad:
	bU = m.G1
	aF = 0
	if base.B2i32(bU == aF)|base.B2i32(af == aF) != 0 {
		goto ae
	}
af:
	bW = m.G1
	if bW == 0 {
		goto ag
	}
ah:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
aj:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(af == 1) != 0 {
		goto ak
	}
al:
	b0 = m.G1
	if b0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ca = m.G1
	if ca == 1 {
		t = i
		u = l
		v = I
		w = d
		x = J
		y = j
		z = N
		A = aa
		B = 0
		goto a
	}
	D = aI
	goto q
W:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	dC = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = bH
	aC = bI
	a9 = dC
	goto X
h:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aH
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = aw
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aI = 0
	goto g
Y:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	af = bP
	goto Z
aa:
	bR = m.G0
	aD = bR - 16
	m.G0 = aD
	ba = base.I64_extend_i32_u(aB) * base.I64_extend_i32_u(ab)
	p = aD
	aE = base.B2i32(int64(uint64(ba)>>32) == 0)
	aw = ba
	goto ab
ac:
	if aE != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	bT = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	if bT != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4451(m, ae, 16784172, p)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aH = 0
		goto h
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.G0 = p + 16
	aI = base.I32_wrap_i64(aw)
	goto g
ak:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bZ = m.G1
	if bZ == aG {
		aH = aG
		goto h
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if cc&16 != 0 {
		goto an
	}
	aJ = 0
ao:
	O = aJ + 44
	goto s
an:
	cd = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = cd
	goto ao
t:
	m.StepsLeft = b - 1
	cf = Fn5418(m, O, D)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cg = m.G1
	if cg == aK {
		t = i
		u = l
		v = I
		w = d
		x = J
		y = j
		z = D
		A = O
		B = aK
		goto a
	}
	g = cf
	goto u
v:
	if D != 0 {
		goto ap
	}
aq:
	aL = 1
	aM = J >> (uint(aL) % 32)
	aN = I >> (uint(aL) % 32)
	if j != 0 {
		goto ar
	}
	aO = aN
	P = aM
as:
	cj = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aP = cj + 96
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ck + 1
	if P&8291|base.B2i32(d != 0) != 0 {
		goto at
	}
	aQ = P | 16
au:
	q = base.B2i32(32767 < uint32(l))
	k = aO
	E = aQ
	goto w
ap:
	base.MemoryFill(m, g, int32(0), D)
	goto aq
ar:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = aN + ci
	P = aM | 32
	goto as
at:
	aQ = P
	goto au
x:
	if q != 0 {
		goto e
	}
	if 8191 < uint32(E) {
		goto e
	}
	if j != 0 {
		goto e
	}
	if !(7 < uint32(k)) {
		aR = 1
		aS = l<<17 | E<<4 | k<<(uint(aR)%32)
		a7 = aS
		c = aS | aR
		goto B
	}
e:
	goto y
z:
	ah = 0
	cn = m.G1
	if cn == 2 {
		goto av
	}
	Q = l
	R = E
	S = k
	G = j
	aT = ah
	aU = ah
aw:
	cy = m.G1
	if cy == 2 {
		goto ax
	}
	T = ah
ay:
	cF = m.G1
	if cF == 0 {
		goto az
	}
	o = aT
	aj = aU
aA:
	cJ = m.G1
	aW = 0
	if base.B2i32(cJ == aW)|base.B2i32(T == aW) != 0 {
		goto aB
	}
	r = G
aC:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
	U = Q
	ak = R
	al = S
aE:
	cO = m.G1
	if cO == 0 {
		goto aF
	}
	V = U
aG:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(T == 1) != 0 {
		goto aH
	}
aI:
	a1 = V
aJ:
	cR = m.G1
	if cR != 0 {
		goto aK
	}
	am = aj + 628
aL:
	a2 = a1
	an = al
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = m.G1
	if cS != 0 {
		goto aN
	}
	ao = o + 12
aO:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(T == 2) != 0 {
		goto aP
	}
aQ:
	cW = m.G1
	if cW == 0 {
		goto aR
	}
	a3 = an
aS:
	cY = m.G1
	if cY == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	da = m.G1
	if da == 1 {
		t = i
		u = l
		v = q
		w = d
		x = k
		y = j
		z = E
		A = g
		B = 2
		goto a
	}
	a6 = a5
	goto A
av:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 24
	cr = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	ct = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(F)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Q = cs
	R = cx
	S = ct
	G = cu
	aT = cv
	aU = cw
	goto aw
f:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = at
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aj
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
	a5 = 0
	goto i
ax:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	T = cE
	goto ay
az:
	cG = m.G0
	ai = cG - 16
	m.G0 = ai
	cH = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 0
	if G != 0 {
		goto aU
	}
aV:
	o = ai
	aj = cH
	goto aA
aU:
	aV = G + 4
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 1
	goto aV
aB:
	aX = 1
	m.StepsLeft = b - 1
	cK = Fn4949(m, 10, G, 20, aX)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == aX {
		ap = Q
		aq = R
		ar = S
		as = G
		at = 0
		goto f
	}
	r = cK
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(r+16))) = S
	aY = r + 12
	*(*int32)(unsafe.Add(a, uint32(aY))) = R
	aZ = r + 8
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Q
	cN = *(*int32)(unsafe.Add(a, _consts[22]))
	U = cN
	ak = aZ
	al = aY
	goto aE
aF:
	if U != 0 {
		a1 = U
		goto aJ
	}
	V = o + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn9085(m, V)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cQ = m.G1
	if cQ == a0 {
		ap = V
		aq = ak
		ar = al
		as = r
		at = a0
		goto f
	}
	goto aI
aK:
	am = ak
	goto aL
aN:
	ao = a2
	goto aO
aP:
	m.StepsLeft = b - 1
	cU = Fn7477(m, am, r, 4704, ao)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		ap = ao
		aq = am
		ar = an
		as = r
		at = 2
		goto f
	}
	goto aQ
aR:
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cX = base.B2i32(W == 0)
	if W == 0 {
		a2 = cX
		an = W
		goto aM
	}
	a3 = W
	goto aS
aT:
	cZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if cZ == 0 {
		goto aW
	}
	a4 = a3
aX:
	m.G0 = o + 16
	a5 = a4
	goto i
aW:
	m.StepsLeft = b - 1
	Fn9088(m, o+8)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a4 = c0
	goto aX
C:
	X = base.B2i32(c == 0)
	s = c & 3
	goto D
E:
	if X != 0 {
		goto b
	}
	if s != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn4467(m, h, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		t = i
		u = X
		v = q
		w = d
		x = k
		y = s
		z = c
		A = g
		B = 3
		goto a
	}
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g+4))) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	K = base.B2i32(d == 0)
	goto I
J:
	if K != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn4467(m, h, d)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		t = i
		u = K
		v = q
		w = d
		x = k
		y = s
		z = c
		A = g
		B = 4
		goto a
	}
	goto c
M:
	if c&1 == 0 {
		goto aY
	}
aZ:
	a8 = 25
a0:
	Y = a8
	goto N
aY:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	if dk&32 != 0 {
		a8 = 68
		goto a0
	}
	goto aZ
O:
	m.StepsLeft = b - 1
	dm = Fn5414(m, h, i, Z, Y, 2, g)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		t = i
		u = K
		v = q
		w = Y
		x = k
		y = s
		z = c
		A = g
		B = 5
		goto a
	}
	au = dm
	goto P
Q:
	av = i
	goto R
S:
	if av != 0 {
		goto d
	}
	if s != 0 {
		goto d
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn4467(m, h, c)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		t = av
		u = K
		v = q
		w = au
		x = k
		y = s
		z = c
		A = g
		B = 6
		goto a
	}
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	m.G0 = C + 16
	m.StepsLeft = b
	return au
}
func Fn5483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bP = *(*int32)(unsafe.Add(a, _consts[49]))
	ad = bP
	goto d
I:
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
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
	cb = Fn7683(m, D, af, ag, aM)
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
	cM = Fn3568(m, f)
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
	cP = Fn3575(m, am)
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
	cU = Fn7540(m, H, ao, an)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dp = Fn7591(m, e, T, U)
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
	ds = Fn6658(m, aE)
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
func Fn5525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aA, aB, aC, aD, aE, c, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var h, f, u, F, G, k, g, W, X, aO, aP, aQ, aR, aS, aT, aU int32
	var i, aV, aW, Y, y, Z, aX, aY, aa, aZ, a0, ab, ac, H, j, I int32
	var a1, ad, a2, a3, v, a4, a5, ae, af, a6, a7, ag, a8, z, a9, ba int32
	var bb, J, bc, bd, ah, K, be, bf, ai, L, aj, bg, N, ak, w, l int32
	var n, bh, bi, bj, O, bk, al, bl, bm, P, bn, x, am, an, ao, bo int32
	var ap, bp, bq, Q, br, aq, ar, as, A, at, au, R, bs, bt, bu, S int32
	var B, T, bv, bw, bx, d, by, av, bz, U, aw, ax, bA, V, C, bB int32
	var ay, bC, bD, D, bE, az, o, p, q, r, s, t, bF, bG, bH, bI int32
	var bJ, bK, e, bL, bM, bN int32
	E = 0
	aA = m.G1
	if aA == 2 {
		goto c
	}
	h = l0
	f = l1
	u = l2
	F = l3
	G = l4
	k = l5
	g = l6
	W = E
	X = E
d:
	aO = m.G1
	if aO == 2 {
		goto e
	}
	i = E
f:
	aV = m.G1
	if aV == 0 {
		goto g
	}
	H = G
	j = W
	I = X
h:
	a1 = m.G1
	ad = 0
	if base.B2i32(a1 == ad)|base.B2i32(i == ad) != 0 {
		goto i
	}
	v = H
j:
	a4 = m.G1
	a5 = m.G1
	if a5 != 0 {
		goto k
	}
	ae = base.B2i32(v != 2)
l:
	if ae != 0 {
		goto m
	}
	af = 1
n:
	if af != 0 {
		goto o
	}
	x = v
	am = k
	an = g
	ao = j
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	aq = x
	ar = am
	as = an
r:
	A = aq
	at = ar
	au = as
	R = ao
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	B = at
	T = au
u:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 4) != 0 {
		goto v
	}
	d = T
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	V = f
	C = A
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 5) != 0 {
		goto z
	}
	D = d
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
a:
	m.StepsLeft = b
	return
c:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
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
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aF
	f = aN
	u = aG
	F = aH
	G = aI
	k = aJ
	g = aK
	W = aL
	X = aM
	goto d
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = t
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 36
	m.StepsLeft = b
	return
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto f
g:
	if g == 10 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aW+80)))
	if Y == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if y == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	aX = base.B2i32(Z&32 == 0)
	if Z&32 == 0 {
		goto C
	}
	aa = y + 12
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if aZ == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a0 <= 0 {
		goto a
	}
	ab = 1
	ac = G << (uint(ab) % 32)
	H = ac
	j = ac | ab
	I = aX
	goto h
C:
	aY = *(*int32)(unsafe.Add(a, uint32(y+20)))
	aa = aY
	goto D
i:
	m.StepsLeft = b - 1
	a2 = Fn4760(m, g, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		o = f
		p = H
		q = k
		r = g
		s = j
		t = 0
		goto b
	}
	v = a2
	goto j
k:
	ae = I
	goto l
m:
	af = a4
	goto n
o:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	z = k
F:
	a9 = m.G1
	if a9 == 0 {
		goto G
	}
	w = v
	l = g
	n = j
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	O = z
J:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	P = O
L:
	bn = m.G1
	if bn == 0 {
		A = w
		at = P
		au = l
		R = n
		goto s
	}
	x = w
	am = P
	an = l
	ao = n
	goto p
E:
	m.StepsLeft = b - 1
	a7 = Fn5546(m, u, k, g, j)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a8 = m.G1
	if a8 == ag {
		o = f
		p = v
		q = k
		r = g
		s = j
		t = ag
		goto b
	}
	z = a7
	goto F
G:
	ba = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+80)))
	J = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if bc&32 != 0 {
		goto M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J+20)))
	ah = bd
N:
	K = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if be&32 != 0 {
		goto O
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K+20)))
	ai = bf
P:
	L = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if aj&8192 != 0 {
		goto Q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L+12)))
	N = bg
R:
	ak = 1
	w = N
	l = L
	n = N<<(uint(ak)%32) | ak
	goto H
M:
	ah = J + 12
	goto N
O:
	ai = K + 12
	goto P
Q:
	N = int32(uint32(aj)>>15) & 127
	goto R
I:
	m.StepsLeft = b - 1
	bi = Fn3077(m, z, n)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = f
		p = w
		q = z
		r = l
		s = n
		t = 2
		goto b
	}
	O = bi
	goto J
K:
	al = 1
	m.StepsLeft = b - 1
	bl = Fn3077(m, l, al)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == al {
		o = f
		p = w
		q = O
		r = l
		s = n
		t = 3
		goto b
	}
	P = bl
	goto L
q:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bp = base.B2i32(ap&32 == 0)
	if ap&32 == 0 {
		goto S
	}
	Q = x + 12
T:
	br = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	aq = br >> 1
	ar = bp
	as = Q
	goto r
S:
	bq = *(*int32)(unsafe.Add(a, uint32(x+20)))
	Q = bq
	goto T
t:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if bt&16 != 0 {
		goto U
	}
	S = 0
V:
	B = S + 44
	T = S
	goto u
U:
	bu = *(*int32)(unsafe.Add(a, uint32(h+8)))
	S = bu
	goto V
v:
	m.StepsLeft = b - 1
	bw = Fn5418(m, B, 20)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		o = f
		p = A
		q = B
		r = T
		s = R
		t = 4
		goto b
	}
	d = bw
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(d))) = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = A
	av = 12
	bz = 2048
	*(*uint16)(unsafe.Add(a, uint32(d+av))) = uint16(bz)
	U = f + av
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	ax = 8
	*(*int32)(unsafe.Add(a, uint32(d+ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = d
	bA = *(*int32)(unsafe.Add(a, uint32(u+ax)))
	V = bA
	C = U
	goto y
z:
	ay = 0
	m.StepsLeft = b - 1
	bC = Fn5414(m, h, V, F, 27, ay, ay)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		o = V
		p = C
		q = B
		r = d
		s = R
		t = 5
		goto b
	}
	D = bC
	goto A
B:
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = az
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	*(*int32)(unsafe.Add(a, uint32(az+4))) = D
	goto a
}
func Fn5612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, cB, cC, cD, cE, cF, c, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, aF, K, Z, bv, bw, bx, C, aa, D, E, L, cR, cS, cT int32
	var cU, cV, cW, cX, j, cY, cZ, by, bz, bA, bB, c0, c1, aG, aH, c2 int32
	var bC, bD, bE, F, ab, ac, G, c3, bF, bG, c4, c5, c6, aI, c7, c8 int32
	var N, O, P, ad, c9, bH, bI, da, db, dc, dd, de, ae, df, dg, dh int32
	var di, af, aJ, aK, bJ, dj, dk, dl, dm, dn, do, dp, bK, dq, dr, aL int32
	var ds, bL, dt, du, bM, dv, dw, dx, dy, dz, dA, dB, ag, dC, dD, dE int32
	var bN, dF, aM, dG, e, Q, f, bO, aN, dH, bP, dI, dJ, R, g, dK int32
	var dL, bQ, dM, k, dN, aO, bR, dO, bS, bT, z, l, bU, ah, A, aP int32
	var dP, dQ, dR, ai, dS, dT, dU, B, dV, dW, dX, H, dY, aQ, dZ, d0 int32
	var d1, d2, d3, aj, d4, d5, d6, d7, S, ak, aR, al, d8, d9, ea, eb int32
	var ec, ed, ee, am, ef, bV, eg, eh, an, ei, ej, bW, ek, aS, el, em int32
	var en, bX, eo, aT, aU, aV, ep, eq, er, es, et, eu, ao, ev, ew, ex int32
	var bY, ey, ap, ez, bZ, aq, eA, eB, eC, b0, eD, b1, ar, b2, b3, b4 int32
	var b5, b6, aW, aX, aY, aZ, as, a0, a1, a2, a3, a4, eE, T, b7, h int32
	var U, at, au, av, aw, V, ax, eF, eG, ay, I, b8, J, a5, a6, n int32
	var b9, eH, a7, a8, eI, ca, a9, ba, W, cb, cc, cd, ce, cf, bb, bc int32
	var bd, eJ, cg, X, Y, eK, ch, eL, eM, eN, eO, eP, ci, eQ, eR, az int32
	var cj, eS, be, eT, eU, eV, eW, eX, eY, eZ, e0, ck, e1, e2, bf, e3 int32
	var cl, e4, e5, bg, e6, e7, e8, e9, fa, fb, cm, fc, fd, fe, cn, ff int32
	var bh, fg, co, fh, bi, aA, fi, cp, fj, fk, fl, fm, fn, cq, fo, fp int32
	var aB, cr, fq, bj, fr, fs, ft, fu, fv, fw, fx, fy, cs, fz, fA, bk int32
	var fB, ct, fC, fD, bl, fE, fF, fG, fH, fI, fJ, cu, fK, fL, fM, cv int32
	var fN, bm, fO, fP, fQ, fR, fS, fT, fU, fV, aC, fW, fX, fY, fZ, bn int32
	var bo, bp, bq, f0, f1, f2, f3, f4, f5, f6, br, f7, f8, bs, f9, ga int32
	var aD, bt, gb, cw, cx, gc, gd, bu, ge, cy, gf, gg, cz, cA, gh, gi int32
	var gj, gk, gl, gm, aE, gn, gp, gq, gr, gs, o, p, q, r, s, t int32
	var u, v, w, x, y, gt, gu, gv, gw, gx, gy, d, gz, gA, gB int32
	i = 0
	cB = m.G1
	if cB == 2 {
		goto n
	}
	aF = l0
	K = l1
	Z = l2
	bv = i
	bw = i
	bx = i
	C = i
	aa = i
	D = i
	E = i
	L = i
o:
	cR = m.G1
	if cR == 2 {
		goto p
	}
	j = i
q:
	cY = m.G1
	if cY == 0 {
		goto r
	}
	F = K
	ab = bv
	ac = bw
	G = bx
s:
	c3 = m.G1
	if c3 == 0 {
		goto t
	}
	N = aF
	O = F
	P = Z
	ad = ab
u:
	c9 = m.G1
	bH = 0
	if base.B2i32(c9 == bH)|base.B2i32(j == bH) != 0 {
		goto v
	}
	aM = ac
w:
	dG = m.G1
	if dG == 0 {
		aW = N
		aX = O
		aY = P
		aZ = ad
		as = aM
		a0 = C
		a1 = aa
		a2 = D
		a3 = E
		a4 = L
		goto e
	}
	e = N
	Q = O
	f = P
	bO = ad
	aN = aM
x:
	dH = m.G1
	if dH == 0 {
		goto y
	}
	R = bO
	g = aa
z:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	k = aN
B:
	dN = m.G1
	if dN == 0 {
		goto C
	}
	bS = Q
	bT = D
	z = L
D:
	l = bS
	bU = R
	ah = C
	A = bT
	aP = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto F
	}
	ai = bU
G:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
	B = ai
I:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	H = aP
K:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
	ap = ah
M:
	ez = m.G1
	if ez == 0 {
		goto N
	}
	aq = ap
O:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
	b0 = B
Q:
	eD = m.G1
	if eD == 0 {
		goto R
	}
	b4 = l
	b5 = b0
	b6 = A
S:
	aW = e
	aX = b4
	aY = f
	aZ = b5
	as = k
	a0 = aq
	a1 = g
	a2 = b6
	a3 = H
	a4 = z
e:
	eE = m.G1
	if eE == 0 {
		goto T
	}
	T = aW
	b7 = aX
	h = aY
	U = aZ
	at = as
	au = a0
	av = a1
	aw = a2
	V = a3
	ax = a4
U:
	eF = m.G1
	if eF == 0 {
		goto V
	}
	Y = b7
W:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(j == 5) != 0 {
		goto X
	}
	bh = h
Y:
	fg = m.G1
	if fg == 0 {
		goto Z
	}
	bi = bh
	aA = at
aa:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(j == 6) != 0 {
		goto ab
	}
	bm = bi
ac:
	fO = m.G1
	if fO == 0 {
		goto ad
	}
ae:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(j == 7) != 0 {
		goto af
	}
ag:
	gs = m.G1
	if gs == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 44
	cF = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = cG
	K = cQ
	Z = cH
	bv = cI
	bw = cJ
	bx = cK
	C = cO
	aa = cL
	D = cM
	E = cN
	L = cP
	goto o
a:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = y
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 44
	m.StepsLeft = b
	return 0
p:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	j = cX
	goto q
r:
	cZ = m.G0
	by = cZ - 16
	m.G0 = by
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	bA = base.B2i32(bz != 48)
	if bA == 0 {
		goto ai
	}
	bC = K
	bD = bz
	bE = bA
aj:
	F = bC
	ab = base.B2i32(bD != 142)
	ac = bE
	G = by
	goto s
ai:
	bB = K
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bB+24)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(c1)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	c2 = base.B2i32(aH == 11)
	if aH == 11 {
		bB = aG
		goto ak
	}
	bC = aG
	bD = aH
	bE = c2
	goto aj
t:
	if ab != 0 {
		e = aF
		Q = F
		f = Z
		bO = ab
		aN = ac
		goto x
	}
	bF = F + 40
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(F+2))))
	if bG&8 != 0 {
		goto al
	}
	if bG&4 == 0 {
		goto am
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[8]))
	aI = c6
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	c8 = *(*int32)(unsafe.Add(a, uint32(F+44)))
	N = c7
	O = aI
	P = c8
	ad = bF
	goto u
al:
	c4 = *(*int32)(unsafe.Add(a, _consts[49]))
	aI = c4
	goto f
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(Z+68)))
	aI = c5
	goto f
v:
	bI = 0
	da = m.G1
	if da == 2 {
		goto an
	}
	af = N
	aJ = P
	aK = O
	bJ = bI
ao:
	dj = m.G1
	if dj == 2 {
		goto ap
	}
	bK = bI
aq:
	dq = m.G1
	if dq == 0 {
		goto ar
	}
	aL = bJ
as:
	ds = m.G1
	bL = 0
	if base.B2i32(ds == bL)|base.B2i32(bK == bL) != 0 {
		goto at
	}
	bM = af
au:
	dv = m.G1
	if dv == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dF = m.G1
	if dF == 1 {
		o = N
		p = O
		q = P
		r = ad
		s = ac
		t = C
		u = aa
		v = D
		w = E
		x = L
		y = 0
		goto a
	}
	aM = bN
	goto w
an:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(ae)))
	dg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	di = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = df
	aJ = dg
	aK = dh
	bJ = di
	goto ao
aw:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aL
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	bN = 0
	goto g
ap:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bK = dp
	goto aq
ar:
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = dr
	goto as
at:
	m.StepsLeft = b - 1
	dt = Fn7527(m, aL, af, aJ, aK)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aw
	}
	bM = dt
	goto au
av:
	bN = bM
	goto g
y:
	bP = Q + 28
	dI = *(*int32)(unsafe.Add(a, uint32(bP)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	R = dJ
	g = bP
	goto z
A:
	m.StepsLeft = b - 1
	dL = Fn5612(m, e, R, f)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dM = m.G1
	if dM == bQ {
		o = e
		p = Q
		q = f
		r = R
		s = aN
		t = C
		u = g
		v = D
		w = E
		x = L
		y = bQ
		goto a
	}
	k = dL
	goto B
C:
	aO = Q + 24
	bR = *(*int32)(unsafe.Add(a, uint32(aO)))
	dO = base.B2i32(uint32(bR) < 2)
	if uint32(bR) < 2 {
		aW = e
		aX = dO
		aY = f
		aZ = R
		as = k
		a0 = C
		a1 = g
		a2 = D
		a3 = E
		a4 = aO
		goto e
	}
	bS = 4
	bT = 1
	z = aO
	goto D
F:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+l)))
	ai = dR
	goto G
H:
	m.StepsLeft = b - 1
	dT = Fn5612(m, e, ai, f)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = e
		p = l
		q = f
		r = ai
		s = k
		t = ah
		u = g
		v = A
		w = aP
		x = z
		y = 2
		goto a
	}
	B = dT
	goto I
J:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+l)))
	H = dX
	goto K
L:
	aQ = 0
	dZ = m.G1
	if dZ == 2 {
		goto ax
	}
	S = k
	ak = B
	aR = aQ
	al = aQ
ay:
	d8 = m.G1
	if d8 == 2 {
		goto az
	}
	am = aQ
aA:
	ef = m.G1
	bV = 0
	if base.B2i32(ef == bV)|base.B2i32(am == bV) != 0 {
		goto aB
	}
	an = aR
aC:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(am == 1) != 0 {
		goto aD
	}
	aS = al
aE:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(am == 2) != 0 {
		goto aF
	}
	bX = S
aG:
	eo = m.G1
	if eo == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ey = m.G1
	if ey == 1 {
		o = e
		p = l
		q = f
		r = B
		s = k
		t = ah
		u = g
		v = A
		w = H
		x = z
		y = 3
		goto a
	}
	ap = bY
	goto M
ax:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 16
	d3 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	S = d4
	ak = d7
	aR = d5
	al = d6
	goto ay
c:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = aV
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = S
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aU
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
	bY = 0
	goto h
az:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	am = ee
	goto aA
aB:
	m.StepsLeft = b - 1
	eg = Fn3568(m, S)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		aT = aR
		aU = al
		aV = 0
		goto c
	}
	an = eg
	goto aC
aD:
	m.StepsLeft = b - 1
	ej = Fn3568(m, ak)
	a = m.M
	b = m.StepsLeft
	bW = 1
	ek = m.G1
	if ek == bW {
		aT = an
		aU = al
		aV = bW
		goto c
	}
	aS = ej
	goto aE
aF:
	m.StepsLeft = b - 1
	em = Fn3601(m, S, ak, an, aS)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		aT = an
		aU = aS
		aV = 2
		goto c
	}
	bX = em
	goto aG
aH:
	bY = bX
	goto h
N:
	bZ = base.B2i32(ap == 0)
	if ap == 0 {
		T = e
		b7 = l
		h = f
		U = B
		at = k
		au = bZ
		av = g
		aw = A
		V = H
		ax = z
		goto U
	}
	aq = bZ
	goto O
P:
	m.StepsLeft = b - 1
	eB = Fn7633(m, k, B)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		o = e
		p = l
		q = f
		r = B
		s = k
		t = aq
		u = g
		v = A
		w = H
		x = z
		y = 4
		goto a
	}
	b0 = eB
	goto Q
R:
	b1 = l + 4
	ar = A + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	b3 = base.B2i32(uint32(ar) < uint32(b2))
	if uint32(ar) < uint32(b2) {
		l = b1
		bU = b3
		ah = aq
		A = ar
		aP = H
		goto E
	}
	b4 = b1
	b5 = b3
	b6 = ar
	goto S
T:
	m.G0 = G + 16
	m.StepsLeft = b
	return as
V:
	eG = m.G0
	ay = eG - 16
	m.G0 = ay
	I = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	b8 = 8
	J = *(*int32)(unsafe.Add(a, uint32(V+b8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h+60)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+b8)))
	n = *(*int32)(unsafe.Add(a, uint32(h+112)))
	b9 = a6 + n<<2
	eH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if uint32(eH) <= uint32(J) {
		goto aI
	}
	ce = n - 8
	if uint32(ce) <= uint32(n) {
		goto aJ
	}
	cf = 0
aK:
	bb = b9 - 4
	bc = n
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bc) <= uint32(cf) {
		goto d
	}
	bd = bc - 1
	eJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(J) < uint32(eJ) {
		bb = bb - 4
		bc = bd
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h+112))) = bd
	X = bd + I
b:
	m.G0 = ay + 16
	Y = X
	goto W
d:
	m.StepsLeft = b - 1
	Fn9248(m, ay+8, a5, J, I)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(h+112))) = cg - I
	X = cg
	goto b
aI:
	a7 = n + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(a7) < uint32(a8) {
		goto aM
	}
aN:
	X = n + I
	goto b
aO:
	ca = n + 9
	if uint32(ca) < uint32(a8) {
		goto aP
	}
	a9 = a8
aQ:
	if uint32(a9) <= uint32(a7) {
		goto d
	}
	ba = n<<2 + a6 + 4
	W = n
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(J) < uint32(cb) {
		goto aS
	}
	if cb == J {
		goto aT
	}
	cd = W + 1
	if a9-1 != cd {
		ba = ba + 4
		W = cd
		goto aR
	}
	goto d
aM:
	eI = *(*int32)(unsafe.Add(a, uint32(a6+a7<<2)))
	if uint32(eI) <= uint32(J) {
		goto aO
	}
	goto aN
aP:
	a9 = ca
	goto aQ
aS:
	*(*int32)(unsafe.Add(a, uint32(h+112))) = W
	X = W + I
	goto b
aT:
	cc = W + 1
	*(*int32)(unsafe.Add(a, uint32(h+112))) = cc
	X = cc + I
	goto b
aJ:
	cf = ce
	goto aK
X:
	ch = 0
	eL = m.G1
	if eL == 2 {
		goto aU
	}
	az = at
	cj = ch
aV:
	eS = m.G1
	if eS != 0 {
		goto aW
	}
	be = 0
aX:
	eT = m.G1
	eU = m.G1
	if eU == 2 {
		goto aY
	}
	ck = ch
aZ:
	if base.B2i32(eT == 0)|base.B2i32(ck == 0) != 0 {
		goto a0
	}
	bf = az
a1:
	e3 = m.G1
	if e3 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ff = m.G1
	if ff == 1 {
		o = T
		p = Y
		q = h
		r = U
		s = at
		t = au
		u = av
		v = aw
		w = V
		x = ax
		y = 5
		goto a
	}
	bh = cn
	goto Y
a3:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = az
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = be
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	cn = 0
	goto i
aU:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 8
	eP = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	eR = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	az = eQ
	cj = eR
	goto aV
aW:
	be = cj
	goto aX
aY:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ck = e0
	goto aZ
a0:
	m.StepsLeft = b - 1
	e1 = Fn3568(m, az)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto a3
	}
	bf = e1
	goto a1
a2:
	if bf < 0 {
		bg = be
		goto j
	}
	cl = bf & 16777215
	e4 = *(*int32)(unsafe.Add(a, _consts[46]))
	if e4 <= cl {
		bg = 0
		goto j
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cl<<4)+uint32(_consts[47])))
	bg = e5
j:
	cn = bg
	goto i
Z:
	co = bh + 4
	fh = *(*int32)(unsafe.Add(a, uint32(co)))
	bi = co
	aA = fh
	goto aa
ab:
	cp = 0
	fj = m.G1
	if fj == 2 {
		goto a4
	}
	aB = U
	cr = cp
a5:
	fq = m.G1
	if fq != 0 {
		goto a6
	}
	bj = 0
a7:
	fr = m.G1
	fs = m.G1
	if fs == 2 {
		goto a8
	}
	cs = cp
a9:
	if base.B2i32(fr == 0)|base.B2i32(cs == 0) != 0 {
		goto ba
	}
	bk = aB
bb:
	fB = m.G1
	if fB == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fN = m.G1
	if fN == 1 {
		o = T
		p = Y
		q = bi
		r = U
		s = aA
		t = au
		u = av
		v = aw
		w = V
		x = ax
		y = 6
		goto a
	}
	bm = cv
	goto ac
bd:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aB
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = bj
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 8
	cv = 0
	goto k
a4:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 8
	fn = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(cq)))
	fp = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	aB = fo
	cr = fp
	goto a5
a6:
	bj = cr
	goto a7
a8:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	cs = fy
	goto a9
ba:
	m.StepsLeft = b - 1
	fz = Fn3568(m, aB)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bd
	}
	bk = fz
	goto bb
bc:
	if bk < 0 {
		bl = bj
		goto l
	}
	ct = bk & 16777215
	fC = *(*int32)(unsafe.Add(a, _consts[46]))
	if fC <= ct {
		bl = 0
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ct<<4)+uint32(_consts[47])))
	bl = fD
l:
	cv = bl
	goto k
ad:
	fP = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	goto ae
af:
	fR = m.G1
	if fR == 2 {
		goto be
	}
	bn = T
	bo = Y
	bp = 16963335
	bq = G
bf:
	f0 = m.G1
	if f0 == 2 {
		goto bg
	}
	br = 0
bh:
	f7 = m.G1
	if f7 == 0 {
		goto bi
	}
	aD = bn
	bt = bq
bj:
	gb = m.G1
	cw = 0
	if base.B2i32(gb == cw)|base.B2i32(br == cw) != 0 {
		goto bk
	}
	bu = aD
bl:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(br == 1) != 0 {
		goto bm
	}
bn:
	gg = m.G1
	if gg == 0 {
		goto bo
	}
bp:
	gr = m.G1
	if gr == 1 {
		o = T
		p = Y
		q = bm
		r = U
		s = aA
		t = au
		u = av
		v = aw
		w = V
		x = ax
		y = 7
		goto a
	}
	goto ag
be:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(aC)))
	fX = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bn = fW
	bo = fX
	bp = fY
	bq = fZ
	goto bf
m:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = cA
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cz
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bt
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	goto bp
bg:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	br = f6
	goto bh
bi:
	f8 = m.G0
	bs = f8 - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bq
	m.StepsLeft = b - 1
	f9 = Fn5667(m, bn)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aD = f9
	bt = ga
	goto bj
bk:
	cx = 0
	m.StepsLeft = b - 1
	gc = Fn3992(m, 2, aD, bo, -1, cx, bp, bt)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		cz = aD
		cA = cx
		goto m
	}
	bu = gc
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn4122(m, bu)
	a = m.M
	b = m.StepsLeft
	cy = 1
	gf = m.G1
	if gf == cy {
		cz = bu
		cA = cy
		goto m
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5855(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cb, cc, cd, ce, cf, B, cg, ch, ci, cj, a3, c, I, a4, ck int32
	var cl, cm, cn, co, cp, cq, d, cr, cs, a5, Q, J, ct, a6, a7, cu int32
	var a8, n, ar, cv, cw, a9, ba, bb, as, at, cx, bc, bd, cy, cz, be int32
	var au, o, cA, cB, l, cC, bf, cD, cE, cF, cG, K, cH, cI, cJ, cK int32
	var R, cL, cM, cN, cO, cP, S, cQ, cR, cS, bg, bh, bi, cT, cU, cV int32
	var cW, cX, cY, cZ, av, c0, c1, aw, bj, c2, T, U, ax, c3, bk, c4 int32
	var c5, v, c6, ay, c7, c8, c9, bl, da, db, bm, bn, bo, dc, dd, de int32
	var df, dg, dh, V, di, dj, dk, bp, dl, L, dm, dn, W, do, dp, dq int32
	var dr, ds, X, dt, du, dv, bq, br, bs, dw, dx, dy, dz, dA, dB, dC int32
	var az, dD, dE, aA, bt, dF, Y, Z, aB, dG, bu, dH, dI, w, dJ, aC int32
	var dK, dL, dM, bv, dN, dO, bw, bx, by, dP, dQ, dR, dS, dT, dU, aa int32
	var dV, dW, dX, bz, dY, N, dZ, bA, d0, d1, d2, d3, d4, aD, d5, d6 int32
	var d7, ab, aE, bB, d8, d9, ea, eb, ec, ed, ee, bC, ef, eg, aF, eh int32
	var bD, ei, ej, bE, ek, el, em, en, eo, ep, eq, aG, er, es, et, bF int32
	var eu, aH, ev, O, p, q, ew, ex, ey, bG, G, ez, bH, eA, ac, eB int32
	var eC, eD, eE, eF, ad, eG, eH, eI, bI, bJ, bK, eJ, eK, eL, eM, eN int32
	var eO, eP, aI, eQ, eR, aJ, bL, eS, ae, af, aK, eT, bM, eU, eV, x int32
	var eW, aL, eX, eY, eZ, bN, e0, e1, bO, bP, bQ, e2, e3, e4, e5, e6 int32
	var e7, ag, e8, e9, fa, bR, fb, aM, fc, aN, fd, fe, ah, ff, fg, fh int32
	var fi, fj, ai, fk, fl, fm, bS, bT, bU, fn, fo, fp, fq, fr, fs, ft int32
	var aO, fu, fv, aP, bV, fw, aj, ak, aQ, fx, bW, fy, fz, y, fA, aR int32
	var fB, fC, fD, bX, fE, fF, bY, bZ, b0, fG, fH, fI, fJ, fK, fL, al int32
	var fM, fN, fO, b1, fP, b2, aS, am, aT, fQ, b3, b4, b5, fR, fS, aU int32
	var fT, fU, fV, e, f, g, h, fW, fX, fY, fZ, f0, f1, C, f2, f3 int32
	var f4 int32
	var aV, f5, f6, f7, D, r, s, an, ao, f8, E, f9, z, F, ga, aW float64
	var b6, b7, H, gb, aX, P, t, u, gc, A, gd, aY, ap, ge, aZ, a0 float64
	var a1, a2, b8, b9, ca, i, j, k float64
	aq = 0
	aV = float64(0)
	cb = m.G1
	if cb == 2 {
		goto s
	}
	a3 = l0
	c = l1
	I = aq
	a4 = aq
	D = aV
	r = aV
	s = aV
t:
	ck = m.G1
	if ck == 2 {
		goto u
	}
	d = aq
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	Q = a3
	J = a4
x:
	ct = m.G1
	if ct == 0 {
		goto y
	}
	n = Q
	ar = I
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	at = ar
B:
	cx = m.G1
	bc = 0
	if base.B2i32(cx == bc)|base.B2i32(d == bc) != 0 {
		goto C
	}
	be = n
D:
	au = at
	ao = D
	o = be
h:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	l = au
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
	E = ao
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
	K = c
J:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	z = r
L:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	F = s
N:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
	L = K
P:
	dm = m.G1
	if dm == 0 {
		goto Q
	}
	H = E
R:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
	N = o
T:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
	aH = L
V:
	ev = m.G1
	if ev == 0 {
		aS = N
		am = aH
		aT = l
		a0 = H
		a1 = z
		a2 = F
		goto i
	}
	O = N
	p = aH
	q = l
	P = H
	t = z
	u = F
f:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 7) != 0 {
		goto W
	}
	A = P
X:
	ey = m.G1
	if ey == 0 {
		goto Y
	}
	G = O
Z:
	ez = m.G1
	if G != 0 {
		goto aa
	}
	bH = 1
ab:
	if bH != 0 {
		goto ac
	}
	aN = p
ad:
	fd = m.G1
	if fd != 0 {
		goto ae
	}
	ap = base.F64_sqrt(A)
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 9) != 0 {
		goto ag
	}
	b2 = aN
ah:
	aS = G
	am = b2
	aT = q
	a0 = ap
	a1 = t
	a2 = u
i:
	fQ = m.G1
	if fQ == 0 {
		goto ai
	}
	b3 = aS
	b4 = am
	b5 = aT
	b8 = a0
	b9 = a1
	ca = a2
aj:
	fR = m.G1
	if fR == 0 {
		goto ak
	}
	aU = b3
al:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 10) != 0 {
		goto am
	}
an:
	fV = m.G1
	if fV == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 40
	cf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	f5 = *(*float64)(unsafe.Add(a, uint32(B)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(B)+20))
	f6 = *(*float64)(unsafe.Add(a, uint32(B)+24))
	f7 = *(*float64)(unsafe.Add(a, uint32(B)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a3 = cg
	c = cj
	I = ch
	a4 = ci
	D = f5
	r = f6
	s = f7
	goto t
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = h
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = J
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = j
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = k
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 40
	m.StepsLeft = b
	return 0
u:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	d = cq
	goto v
w:
	cs = m.G0
	a5 = cs - 16
	m.G0 = a5
	Q = base.B2i32(c == 0)
	J = a5
	goto x
y:
	if Q != 0 {
		O = Q
		p = c
		q = I
		P = D
		t = r
		u = s
		goto f
	}
	a6 = c & 3
	if a6 != 0 {
		O = a6
		p = c
		q = I
		P = D
		t = r
		u = s
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = base.B2i32(a7&31 != 14)
	if a7&31 != 14 {
		O = cu
		p = c
		q = I
		P = D
		t = r
		u = s
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = a8
	ar = base.B2i32(a8 == 0)
	goto z
A:
	if ar != 0 {
		goto g
	}
	if n&3 != 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if cw&31 != 4 {
		goto g
	}
	an = *(*float64)(unsafe.Add(a, uint32(n+12)))
	a9 = base.F64_eq(an, an)
	if a9 != 0 {
		goto ap
	}
	ba = 0
aq:
	au = a9
	ao = an
	o = ba
	goto h
g:
	bb = 0
	as = base.B2i32(n&1 == bb)
	if as == bb {
		au = as
		ao = D
		o = n >> 31 & 6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	at = as
	goto B
ap:
	ba = base.I32_wrap_i64(base.I64_reinterpret_f64(an)>>63) & 6
	goto aq
C:
	bd = 1
	m.StepsLeft = b - 1
	cy = Fn8625(m, n, 60, bd, J)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == bd {
		e = n
		f = c
		g = at
		i = D
		j = r
		k = s
		h = 0
		goto a
	}
	be = cy
	goto D
E:
	cB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = cB
	goto F
G:
	m.StepsLeft = b - 1
	f8 = Fn6117(m, l)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cD = m.G1
	if cD == bf {
		e = o
		f = c
		g = l
		i = ao
		j = r
		k = s
		h = bf
		goto a
	}
	E = f8
	goto H
I:
	m.StepsLeft = b - 1
	cF = Fn3508(m, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		e = o
		f = c
		g = l
		i = E
		j = r
		k = s
		h = 2
		goto a
	}
	K = cF
	goto J
K:
	m.StepsLeft = b - 1
	f9 = Fn6117(m, K)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		e = o
		f = K
		g = l
		i = E
		j = r
		k = s
		h = 3
		goto a
	}
	z = f9
	goto L
M:
	F = base.F64_sqrt(base.F64_mul(base.F64_add(E, z), float64(0.5)))
	goto N
O:
	R = 0
	cL = m.G1
	if cL == 2 {
		goto ar
	}
	aW = F
	bg = R
	bh = R
	bi = R
as:
	cT = m.G1
	if cT == 2 {
		goto at
	}
	av = R
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
	T = bg
	U = bh
	ax = bi
aw:
	c3 = m.G1
	bk = 0
	if base.B2i32(c3 == bk)|base.B2i32(av == bk) != 0 {
		goto ax
	}
	v = T
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	ay = U
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
aC:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(av == 1) != 0 {
		goto aD
	}
b:
	db = m.G1
	if db == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dl = m.G1
	if dl == 1 {
		e = o
		f = K
		g = l
		i = E
		j = z
		k = F
		h = 4
		goto a
	}
	L = bp
	goto P
ar:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cP)))
	ga = *(*float64)(unsafe.Add(a, uint32(S)))
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(S)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aW = ga
	bg = cS
	bh = cQ
	bi = cR
	goto as
k:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bo
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*float64)(unsafe.Add(a, uint32(V))) = aW
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ax
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	bp = 0
	goto j
at:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	av = cZ
	goto au
av:
	c1 = m.G0
	aw = c1 - 16
	m.G0 = aw
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bj
	c2 = *(*int32)(unsafe.Add(a, _consts[56]))
	T = bj
	U = c2
	ax = aw
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn4462(m, T, U, 4, 20)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bm = T
		bn = U
		bo = 0
		goto k
	}
	v = c4
	goto ay
az:
	*(*float64)(unsafe.Add(a, uint32(v+12))) = aW
	ay = base.B2i32(v == 0)
	goto aA
aB:
	if ay != 0 {
		goto b
	}
	if v&3 != 0 {
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if c8&8 != 0 {
		goto b
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn8431(m, v)
	a = m.M
	b = m.StepsLeft
	bl = 1
	da = m.G1
	if da == bl {
		bm = v
		bn = ay
		bo = bl
		goto k
	}
	goto b
aE:
	m.G0 = ax + 16
	bp = v
	goto j
Q:
	b6 = base.F64_sqrt(base.F64_mul(base.F64_sub(z, E), float64(0.5)))
	if o != 0 {
		goto aF
	}
	b7 = b6
aG:
	H = b7
	goto R
aF:
	b7 = base.F64_neg(b6)
	goto aG
S:
	W = 0
	do = m.G1
	if do == 2 {
		goto aH
	}
	aX = H
	bq = W
	br = W
	bs = W
aI:
	dw = m.G1
	if dw == 2 {
		goto aJ
	}
	az = W
aK:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
	Y = bq
	Z = br
	aB = bs
aM:
	dG = m.G1
	bu = 0
	if base.B2i32(dG == bu)|base.B2i32(az == bu) != 0 {
		goto aN
	}
	w = Y
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
	aC = Z
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
aS:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(az == 1) != 0 {
		goto aT
	}
c:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dY = m.G1
	if dY == 1 {
		e = o
		f = L
		g = l
		i = H
		j = z
		k = F
		h = 5
		goto a
	}
	N = bz
	goto T
aH:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 20
	ds = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ds)))
	gb = *(*float64)(unsafe.Add(a, uint32(X)))
	dt = *(*int32)(unsafe.Add(a, uint32(X)+12))
	du = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aX = gb
	bq = dv
	br = dt
	bs = du
	goto aI
m:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = by
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*float64)(unsafe.Add(a, uint32(aa))) = aX
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = aB
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	bz = 0
	goto l
aJ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	az = dC
	goto aK
aL:
	dE = m.G0
	aA = dE - 16
	m.G0 = aA
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bt
	dF = *(*int32)(unsafe.Add(a, _consts[56]))
	Y = bt
	Z = dF
	aB = aA
	goto aM
aN:
	m.StepsLeft = b - 1
	dH = Fn4462(m, Y, Z, 4, 20)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bw = Y
		bx = Z
		by = 0
		goto m
	}
	w = dH
	goto aO
aP:
	*(*float64)(unsafe.Add(a, uint32(w+12))) = aX
	aC = base.B2i32(w == 0)
	goto aQ
aR:
	if aC != 0 {
		goto c
	}
	if w&3 != 0 {
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if dL&8 != 0 {
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn8431(m, w)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dN = m.G1
	if dN == bv {
		bw = w
		bx = aC
		by = bv
		goto m
	}
	goto c
aU:
	m.G0 = aB + 16
	bz = w
	goto l
U:
	bA = 0
	d0 = m.G1
	if d0 == 2 {
		goto aV
	}
	ab = L
	aE = N
	bB = bA
aW:
	d8 = m.G1
	if d8 == 2 {
		goto aX
	}
	bC = bA
aY:
	ef = m.G1
	if ef == 0 {
		goto aZ
	}
	aF = bB
a0:
	eh = m.G1
	bD = 0
	if base.B2i32(eh == bD)|base.B2i32(bC == bD) != 0 {
		goto a1
	}
	bE = ab
a2:
	ek = m.G1
	if ek == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eu = m.G1
	if eu == 1 {
		e = N
		f = L
		g = l
		i = H
		j = z
		k = F
		h = 6
		goto a
	}
	aH = bF
	goto V
aV:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ab = d5
	aE = d6
	bB = d7
	goto aW
a4:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ab
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	bF = 0
	goto n
aX:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bC = ee
	goto aY
aZ:
	eg = *(*int32)(unsafe.Add(a, _consts[57]))
	aF = eg
	goto a0
a1:
	m.StepsLeft = b - 1
	ei = Fn3491(m, aF, ab, aE)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto a4
	}
	bE = ei
	goto a2
a3:
	bF = bE
	goto n
W:
	m.StepsLeft = b - 1
	gc = Fn6117(m, p)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		e = O
		f = p
		g = q
		i = P
		j = t
		k = u
		h = 7
		goto a
	}
	A = gc
	goto X
Y:
	bG = base.F64_lt(A, float64(0))
	if bG != 0 {
		b3 = bG
		b4 = p
		b5 = q
		b8 = A
		b9 = t
		ca = u
		goto aj
	}
	G = base.F64_ne(A, float64(0))
	goto Z
aa:
	bH = ez
	goto ab
ac:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 8) != 0 {
		goto a5
	}
	aM = p
a6:
	fc = m.G1
	if fc == 0 {
		aS = G
		am = aM
		aT = q
		a0 = A
		a1 = t
		a2 = u
		goto i
	}
	aN = aM
	goto ad
a5:
	ac = 0
	eB = m.G1
	if eB == 2 {
		goto a7
	}
	aY = float64(0)
	bI = ac
	bJ = ac
	bK = ac
a8:
	eJ = m.G1
	if eJ == 2 {
		goto a9
	}
	aI = ac
ba:
	eQ = m.G1
	if eQ == 0 {
		goto bb
	}
	ae = bI
	af = bJ
	aK = bK
bc:
	eT = m.G1
	bM = 0
	if base.B2i32(eT == bM)|base.B2i32(aI == bM) != 0 {
		goto bd
	}
	x = ae
be:
	eW = m.G1
	if eW == 0 {
		goto bf
	}
	aL = af
bg:
	eX = m.G1
	if eX == 0 {
		goto bh
	}
bi:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(aI == 1) != 0 {
		goto bj
	}
d:
	e1 = m.G1
	if e1 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fb = m.G1
	if fb == 1 {
		e = G
		f = p
		g = q
		i = A
		j = t
		k = u
		h = 8
		goto a
	}
	aM = bR
	goto a6
a7:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 20
	eF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eF)))
	gd = *(*float64)(unsafe.Add(a, uint32(ad)))
	eG = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aY = gd
	bI = eI
	bJ = eG
	bK = eH
	goto a8
p:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bQ
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*float64)(unsafe.Add(a, uint32(ag))) = aY
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aK
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	bR = 0
	goto o
a9:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	aI = eP
	goto ba
bb:
	eR = m.G0
	aJ = eR - 16
	m.G0 = aJ
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bL
	eS = *(*int32)(unsafe.Add(a, _consts[56]))
	ae = bL
	af = eS
	aK = aJ
	goto bc
bd:
	m.StepsLeft = b - 1
	eU = Fn4462(m, ae, af, 4, 20)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bO = ae
		bP = af
		bQ = 0
		goto p
	}
	x = eU
	goto be
bf:
	*(*float64)(unsafe.Add(a, uint32(x+12))) = aY
	aL = base.B2i32(x == 0)
	goto bg
bh:
	if aL != 0 {
		goto d
	}
	if x&3 != 0 {
		goto d
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if eY&8 != 0 {
		goto d
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn8431(m, x)
	a = m.M
	b = m.StepsLeft
	bN = 1
	e0 = m.G1
	if e0 == bN {
		bO = x
		bP = aL
		bQ = bN
		goto p
	}
	goto d
bk:
	m.G0 = aK + 16
	bR = x
	goto o
ae:
	ap = A
	goto af
ag:
	ah = 0
	ff = m.G1
	if ff == 2 {
		goto bl
	}
	aZ = ap
	bS = ah
	bT = ah
	bU = ah
bm:
	fn = m.G1
	if fn == 2 {
		goto bn
	}
	aO = ah
bo:
	fu = m.G1
	if fu == 0 {
		goto bp
	}
	aj = bS
	ak = bT
	aQ = bU
bq:
	fx = m.G1
	bW = 0
	if base.B2i32(fx == bW)|base.B2i32(aO == bW) != 0 {
		goto br
	}
	y = aj
bs:
	fA = m.G1
	if fA == 0 {
		goto bt
	}
	aR = ak
bu:
	fB = m.G1
	if fB == 0 {
		goto bv
	}
bw:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(aO == 1) != 0 {
		goto bx
	}
e:
	fF = m.G1
	if fF == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fP = m.G1
	if fP == 1 {
		e = G
		f = aN
		g = q
		i = ap
		j = t
		k = u
		h = 9
		goto a
	}
	b2 = b1
	goto ah
bl:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 20
	fj = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fj)))
	ge = *(*float64)(unsafe.Add(a, uint32(ai)))
	fk = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aZ = ge
	bS = fm
	bT = fk
	bU = fl
	goto bm
r:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = b0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*float64)(unsafe.Add(a, uint32(al))) = aZ
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = aQ
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 20
	b1 = 0
	goto q
bn:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aO = ft
	goto bo
bp:
	fv = m.G0
	aP = fv - 16
	m.G0 = aP
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bV
	fw = *(*int32)(unsafe.Add(a, _consts[56]))
	aj = bV
	ak = fw
	aQ = aP
	goto bq
br:
	m.StepsLeft = b - 1
	fy = Fn4462(m, aj, ak, 4, 20)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bY = aj
		bZ = ak
		b0 = 0
		goto r
	}
	y = fy
	goto bs
bt:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = aZ
	aR = base.B2i32(y == 0)
	goto bu
bv:
	if aR != 0 {
		goto e
	}
	if y&3 != 0 {
		goto e
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if fC&8 != 0 {
		goto e
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn8431(m, y)
	a = m.M
	b = m.StepsLeft
	bX = 1
	fE = m.G1
	if fE == bX {
		bY = y
		bZ = aR
		b0 = bX
		goto r
	}
	goto e
by:
	m.G0 = aQ + 16
	b1 = y
	goto q
ai:
	m.G0 = J + 16
	m.StepsLeft = b
	return am
ak:
	fS = *(*int32)(unsafe.Add(a, _consts[55]))
	aU = fS
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, aU, 16787446, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = aU
		f = b4
		g = b5
		i = b8
		j = b9
		k = ca
		h = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5873(m *base.Module, l0 int32) {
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
	fI = *(*int32)(unsafe.Add(a, _consts[42]))
	if fI != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn9849(m, aA)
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
	fU = *(*int32)(unsafe.Add(a, _consts[42]))
	if fU != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn9849(m, e)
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
	dA = *(*int32)(unsafe.Add(a, _consts[42]))
	if dA != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn9849(m, Q)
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
	dG = *(*int32)(unsafe.Add(a, _consts[42]))
	if dG != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn9849(m, f)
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
	dn = *(*int32)(unsafe.Add(a, _consts[42]))
	if dn != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn9849(m, N)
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
	dt = *(*int32)(unsafe.Add(a, _consts[42]))
	if dt != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn9849(m, i)
	a = m.M
	b = m.StepsLeft
G:
	m.G0 = aJ + 16
	dy = *(*int32)(unsafe.Add(a, uint32(b9)))
	aM = dy
	goto at
au:
	cd = *(*int32)(unsafe.Add(a, _consts[22]))
	if cd == 0 {
		goto aw
	}
	n = cd
ax:
	if n == 0 {
		O = n
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, _consts[29]))
	if dp != 0 {
		O = n
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dq, N)
	a = m.M
	b = m.StepsLeft
	goto F
c:
	m.StepsLeft = b - 1
	dr = Fn4448(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dr, N)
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
	cf = *(*int32)(unsafe.Add(a, _consts[22]))
	if cf == 0 {
		goto ay
	}
	o = cf
az:
	if o == 0 {
		P = o
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, _consts[29]))
	if dv != 0 {
		P = o
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dw, i)
	a = m.M
	b = m.StepsLeft
	goto G
d:
	m.StepsLeft = b - 1
	dx = Fn4448(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dx, i)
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
	ci = *(*int32)(unsafe.Add(a, _consts[22]))
	if ci == 0 {
		goto aA
	}
	p = ci
aB:
	if p == 0 {
		R = p
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, _consts[29]))
	if dC != 0 {
		R = p
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dD, Q)
	a = m.M
	b = m.StepsLeft
	goto D
e:
	m.StepsLeft = b - 1
	dE = Fn4448(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dE, Q)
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
	ck = *(*int32)(unsafe.Add(a, _consts[22]))
	if ck == 0 {
		goto aC
	}
	q = ck
aD:
	if q == 0 {
		S = q
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, _consts[29]))
	if dI != 0 {
		S = q
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dJ, f)
	a = m.M
	b = m.StepsLeft
	goto E
f:
	m.StepsLeft = b - 1
	dK = Fn4448(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dK, f)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[42]))
	if d7 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn9849(m, X)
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
	ed = *(*int32)(unsafe.Add(a, _consts[42]))
	if ed != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn9849(m, g)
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
	d0 = *(*int32)(unsafe.Add(a, _consts[42]))
	if d0 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn9849(m, j)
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
	dO = *(*int32)(unsafe.Add(a, _consts[42]))
	if dO != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn9849(m, T)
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
	dU = *(*int32)(unsafe.Add(a, _consts[42]))
	if dU != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn9849(m, k)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = aX + 16
	goto aM
aO:
	cs = *(*int32)(unsafe.Add(a, _consts[22]))
	if cs == 0 {
		goto aQ
	}
	r = cs
aR:
	if r == 0 {
		U = r
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[29]))
	if dQ != 0 {
		U = r
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dR, T)
	a = m.M
	b = m.StepsLeft
	goto K
g:
	m.StepsLeft = b - 1
	dS = Fn4448(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dS, T)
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
	cu = *(*int32)(unsafe.Add(a, _consts[22]))
	if cu == 0 {
		goto aS
	}
	s = cu
aT:
	if s == 0 {
		V = s
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, _consts[29]))
	if dW != 0 {
		V = s
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dX, k)
	a = m.M
	b = m.StepsLeft
	goto L
h:
	m.StepsLeft = b - 1
	dY = Fn4448(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dY, k)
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
	cw = *(*int32)(unsafe.Add(a, _consts[22]))
	if cw == 0 {
		goto aU
	}
	t = cw
aV:
	if t == 0 {
		W = t
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[29]))
	if d2 != 0 {
		W = t
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(t+328)))
	m.StepsLeft = b - 1
	Fn4538(m, d3, j)
	a = m.M
	b = m.StepsLeft
	goto J
i:
	m.StepsLeft = b - 1
	d4 = Fn4448(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, d4, j)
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
	cz = *(*int32)(unsafe.Add(a, _consts[22]))
	if cz == 0 {
		goto aW
	}
	u = cz
aX:
	if u == 0 {
		Y = u
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[29]))
	if d9 != 0 {
		Y = u
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u+328)))
	m.StepsLeft = b - 1
	Fn4538(m, ea, X)
	a = m.M
	b = m.StepsLeft
	goto H
j:
	m.StepsLeft = b - 1
	eb = Fn4448(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, eb, X)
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
	cB = *(*int32)(unsafe.Add(a, _consts[22]))
	if cB == 0 {
		goto aY
	}
	v = cB
aZ:
	if v == 0 {
		Z = v
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, _consts[29]))
	if ef != 0 {
		Z = v
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn4538(m, eg, g)
	a = m.M
	b = m.StepsLeft
	goto I
k:
	m.StepsLeft = b - 1
	eh = Fn4448(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, eh, g)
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
	fn = *(*int32)(unsafe.Add(a, _consts[42]))
	if fn != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn9849(m, c)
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
	fh = *(*int32)(unsafe.Add(a, _consts[42]))
	if fh != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn9849(m, at)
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
	e7 = *(*int32)(unsafe.Add(a, _consts[42]))
	if e7 != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn9849(m, ar)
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
	e1 = *(*int32)(unsafe.Add(a, _consts[42]))
	if e1 != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn9849(m, ap)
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
	eV = *(*int32)(unsafe.Add(a, _consts[42]))
	if eV != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn9849(m, an)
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
	eP = *(*int32)(unsafe.Add(a, _consts[42]))
	if eP != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn9849(m, al)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[42]))
	if eJ != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn9849(m, aj)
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
	eD = *(*int32)(unsafe.Add(a, _consts[42]))
	if eD != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn9849(m, ah)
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
	ex = *(*int32)(unsafe.Add(a, _consts[42]))
	if ex != 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn9849(m, af)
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
	er = *(*int32)(unsafe.Add(a, _consts[42]))
	if er != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn9849(m, ad)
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
	el = *(*int32)(unsafe.Add(a, _consts[42]))
	if el != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn9849(m, ab)
	a = m.M
	b = m.StepsLeft
W:
	m.G0 = bc + 16
	c = bb
	goto a
bs:
	cG = *(*int32)(unsafe.Add(a, _consts[22]))
	if cG == 0 {
		goto bt
	}
	w = cG
bu:
	if w == 0 {
		ac = w
		goto l
	}
	en = *(*int32)(unsafe.Add(a, _consts[29]))
	if en != 0 {
		ac = w
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn4538(m, eo, ab)
	a = m.M
	b = m.StepsLeft
	goto W
l:
	m.StepsLeft = b - 1
	ep = Fn4448(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, ep, ab)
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
	cI = *(*int32)(unsafe.Add(a, _consts[22]))
	if cI == 0 {
		goto bv
	}
	x = cI
bw:
	if x == 0 {
		ae = x
		goto m
	}
	et = *(*int32)(unsafe.Add(a, _consts[29]))
	if et != 0 {
		ae = x
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x+328)))
	m.StepsLeft = b - 1
	Fn4538(m, eu, ad)
	a = m.M
	b = m.StepsLeft
	goto V
m:
	m.StepsLeft = b - 1
	ev = Fn4448(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, ev, ad)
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
	cK = *(*int32)(unsafe.Add(a, _consts[22]))
	if cK == 0 {
		goto bx
	}
	y = cK
by:
	if y == 0 {
		ag = y
		goto n
	}
	ez = *(*int32)(unsafe.Add(a, _consts[29]))
	if ez != 0 {
		ag = y
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(y+328)))
	m.StepsLeft = b - 1
	Fn4538(m, eA, af)
	a = m.M
	b = m.StepsLeft
	goto U
n:
	m.StepsLeft = b - 1
	eB = Fn4448(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, eB, af)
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
	cM = *(*int32)(unsafe.Add(a, _consts[22]))
	if cM == 0 {
		goto bz
	}
	z = cM
bA:
	if z == 0 {
		ai = z
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, _consts[29]))
	if eF != 0 {
		ai = z
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn4538(m, eG, ah)
	a = m.M
	b = m.StepsLeft
	goto T
o:
	m.StepsLeft = b - 1
	eH = Fn4448(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, eH, ah)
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
	cO = *(*int32)(unsafe.Add(a, _consts[22]))
	if cO == 0 {
		goto bB
	}
	A = cO
bC:
	if A == 0 {
		ak = A
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, _consts[29]))
	if eL != 0 {
		ak = A
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A+328)))
	m.StepsLeft = b - 1
	Fn4538(m, eM, aj)
	a = m.M
	b = m.StepsLeft
	goto S
p:
	m.StepsLeft = b - 1
	eN = Fn4448(m, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, eN, aj)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[22]))
	if cQ == 0 {
		goto bD
	}
	B = cQ
bE:
	if B == 0 {
		am = B
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, _consts[29]))
	if eR != 0 {
		am = B
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn4538(m, eS, al)
	a = m.M
	b = m.StepsLeft
	goto R
q:
	m.StepsLeft = b - 1
	eT = Fn4448(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, eT, al)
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
	cS = *(*int32)(unsafe.Add(a, _consts[22]))
	if cS == 0 {
		goto bF
	}
	C = cS
bG:
	if C == 0 {
		ao = C
		goto r
	}
	eX = *(*int32)(unsafe.Add(a, _consts[29]))
	if eX != 0 {
		ao = C
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C+328)))
	m.StepsLeft = b - 1
	Fn4538(m, eY, an)
	a = m.M
	b = m.StepsLeft
	goto Q
r:
	m.StepsLeft = b - 1
	eZ = Fn4448(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, eZ, an)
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
	cU = *(*int32)(unsafe.Add(a, _consts[22]))
	if cU == 0 {
		goto bH
	}
	D = cU
bI:
	if D == 0 {
		aq = D
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[29]))
	if e3 != 0 {
		aq = D
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn4538(m, e4, ap)
	a = m.M
	b = m.StepsLeft
	goto P
s:
	m.StepsLeft = b - 1
	e5 = Fn4448(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, e5, ap)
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
	cW = *(*int32)(unsafe.Add(a, _consts[22]))
	if cW == 0 {
		goto bJ
	}
	E = cW
bK:
	if E == 0 {
		as = E
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[29]))
	if e9 != 0 {
		as = E
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(E+328)))
	m.StepsLeft = b - 1
	Fn4538(m, fa, ar)
	a = m.M
	b = m.StepsLeft
	goto O
t:
	m.StepsLeft = b - 1
	fb = Fn4448(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, fb, ar)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if cZ == 0 {
		goto bL
	}
	F = cZ
bM:
	if F == 0 {
		au = F
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, _consts[29]))
	if fj != 0 {
		au = F
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn4538(m, fk, at)
	a = m.M
	b = m.StepsLeft
	goto N
u:
	m.StepsLeft = b - 1
	fl = Fn4448(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, fl, at)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[22]))
	if c1 == 0 {
		goto bN
	}
	G = c1
bO:
	if G == 0 {
		av = G
		goto v
	}
	fp = *(*int32)(unsafe.Add(a, _consts[29]))
	if fp != 0 {
		av = G
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn4538(m, fq, c)
	a = m.M
	b = m.StepsLeft
	goto M
v:
	m.StepsLeft = b - 1
	fr = Fn4448(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, fr, c)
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
	fv = *(*int32)(unsafe.Add(a, _consts[42]))
	if fv != 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn9849(m, ax)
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
	fB = *(*int32)(unsafe.Add(a, _consts[42]))
	if fB != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn9849(m, h)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[22]))
	if c7 == 0 {
		goto bS
	}
	H = c7
bT:
	if H == 0 {
		ay = H
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, _consts[29]))
	if fx != 0 {
		ay = H
		goto w
	}
	fy = *(*int32)(unsafe.Add(a, uint32(H+328)))
	m.StepsLeft = b - 1
	Fn4538(m, fy, ax)
	a = m.M
	b = m.StepsLeft
	goto X
w:
	m.StepsLeft = b - 1
	fz = Fn4448(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, fz, ax)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[22]))
	if c9 == 0 {
		goto bU
	}
	I = c9
bV:
	if I == 0 {
		az = I
		goto x
	}
	fD = *(*int32)(unsafe.Add(a, _consts[29]))
	if fD != 0 {
		az = I
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn4538(m, fE, h)
	a = m.M
	b = m.StepsLeft
	goto Y
x:
	m.StepsLeft = b - 1
	fF = Fn4448(m, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, fF, h)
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
	dd = *(*int32)(unsafe.Add(a, _consts[22]))
	if dd == 0 {
		goto bW
	}
	J = dd
bX:
	if J == 0 {
		aB = J
		goto y
	}
	fK = *(*int32)(unsafe.Add(a, _consts[29]))
	if fK != 0 {
		aB = J
		goto y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(J+328)))
	m.StepsLeft = b - 1
	Fn4538(m, fL, aA)
	a = m.M
	b = m.StepsLeft
	goto B
y:
	m.StepsLeft = b - 1
	fM = Fn4448(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, fM, aA)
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
	fO = *(*int32)(unsafe.Add(a, _consts[42]))
	if fO != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn9849(m, l)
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
	dh = *(*int32)(unsafe.Add(a, _consts[22]))
	if dh == 0 {
		goto b0
	}
	K = dh
b1:
	if K == 0 {
		aC = K
		goto z
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[29]))
	if fQ != 0 {
		aC = K
		goto z
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K+328)))
	m.StepsLeft = b - 1
	Fn4538(m, fR, l)
	a = m.M
	b = m.StepsLeft
	goto Z
z:
	m.StepsLeft = b - 1
	fS = Fn4448(m, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, fS, l)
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
	dj = *(*int32)(unsafe.Add(a, _consts[22]))
	if dj == 0 {
		goto b2
	}
	L = dj
b3:
	if L == 0 {
		aD = L
		goto A
	}
	fW = *(*int32)(unsafe.Add(a, _consts[29]))
	if fW != 0 {
		aD = L
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(L+328)))
	m.StepsLeft = b - 1
	Fn4538(m, fX, e)
	a = m.M
	b = m.StepsLeft
	goto C
A:
	m.StepsLeft = b - 1
	fY = Fn4448(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, fY, e)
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
func Fn5931(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bz, bA, bB, bC, bD, f, bE, bF, bG, bH, bI, bJ, bK, h, c int32
	var aU, am, B, o, p, bL, bM, bN, bO, bP, bQ, bR, q, bS, an, bT int32
	var C, bU, aV, e, bV, D, aW, bW, E, aX, d, ao, F, bX, aY, aZ int32
	var a0, a1, ap, aq, ar, bY, G, as, at, bZ, a2, a3, b0, b1, H, au int32
	var av, aw, I, ax, b2, ay, J, K, L, N, O, b3, b4, P, b5, a4 int32
	var b6, b7, az, aA, Q, aB, aC, R, S, b8, r, a5, a6, aD, a7, a8 int32
	var a9, aE, aF, b9, aG, ba, bb, aH, bc, bd, T, s, t, u, k, v int32
	var w, ca, be, cb, U, cc, cd, ce, V, aI, aJ, aK, aL, aM, aN, cf int32
	var aO, bf, bg, bh, bi, bj, bk, cg, ch, W, ci, cj, ck, l, cl, X int32
	var Y, Z, aa, ab, ac, ad, ae, cm, cn, co, cp, cq, cr, g, cs, ct int32
	var cu int32
	var bl, cv, cw, af, ag, bm, bn, ah, bo, cx, cy, bp, bq, br, bs, aP int64
	var aQ, aR, bt, aS, bu, cz, bv, bw, bx, n, i, by, x, ai, aT, aj int64
	var y, z, A, ak, al int64
	j = 0
	bl = 0
	bz = m.G1
	if bz == 2 {
		goto f
	}
	h = l0
	c = l1
	aU = j
	am = j
	B = j
	o = j
	p = j
	af = bl
	ag = bl
g:
	bL = m.G1
	if bL == 2 {
		goto h
	}
	q = j
i:
	bS = m.G1
	if bS != 0 {
		goto j
	}
	an = base.B2i32(c&1 == 0)
k:
	bT = m.G1
	if bT == 0 {
		goto l
	}
	C = an
m:
	bU = m.G1
	if bU == 0 {
		goto n
	}
	G = h
	as = C
	at = B
o:
	bZ = m.G1
	a2 = 0
	if base.B2i32(bZ == a2)|base.B2i32(q == a2) != 0 {
		goto p
	}
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	H = G
	au = c
	av = as
	aw = am
	I = at
	ax = p
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	ay = H
	J = au
	K = av
	L = aw
	N = I
	O = ax
d:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	P = ay
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
x:
	b7 = m.G1
	if b7 == 0 {
		goto y
	}
	az = P
	aA = J
	Q = K
	aB = L
	aC = N
	R = o
	S = O
	bo = af
z:
	b8 = m.G1
	if b8 == 0 {
		goto A
	}
	a5 = aB
	br = bo
	bs = ag
B:
	a6 = az
	aD = aA
	a7 = Q
	a8 = a5
	a9 = aC
	aE = R
	aF = S
	aP = br
	aQ = bs
C:
	b9 = m.G1
	if b9 == 0 {
		goto D
	}
	bc = aD
	bd = aE
	bw = aP
	bx = aQ
E:
	T = a6
	s = bc
	t = a7
	u = a8
	k = a9
	v = bd
	w = aF
	n = bw
	i = bx
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	U = T
H:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(q == 2) != 0 {
		goto I
	}
J:
	ce = m.G1
	if ce == 0 {
		goto K
	}
	V = U
	aI = s
	aJ = t
	aK = u
	aL = k
	aM = v
	aN = w
	x = n
	ai = i
e:
	cf = m.G1
	if cf == 0 {
		goto L
	}
	aO = V
	bf = aI
	bg = aJ
	bh = aK
	bi = aL
	bj = aM
	bk = aN
	aj = x
	y = ai
M:
	cg = m.G1
	if cg == 0 {
		goto N
	}
	W = aO
O:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(q == 3) != 0 {
		goto P
	}
Q:
	ck = m.G1
	if ck == 0 {
		goto R
	}
	l = W
	z = aj
	A = y
a:
	cl = m.G1
	if cl == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
f:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 44
	bD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(f)+12))
	cw = *(*int64)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = bE
	c = bK
	aU = bF
	am = bG
	B = bH
	o = bI
	p = bJ
	af = cv
	ag = cw
	goto g
b:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ae
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ak
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ad
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 44
	m.StepsLeft = b
	return
h:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	q = bR
	goto i
j:
	an = aU
	goto k
l:
	if an != 0 {
		C = base.B2i32(c == 0)
		goto m
	}
	bm = base.I64_extend_i32_s(c >> 1)
	l = h
	z = bm
	A = bm >> 63
	goto a
n:
	if C != 0 {
		aq = C
		ar = B
		goto c
	}
	aV = c & 2
	if aV != 0 {
		aq = aV
		ar = B
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = base.B2i32(e&31 != 10)
	if e&31 != 10 {
		aq = bV
		ar = e
		goto c
	}
	if e&16384 == 0 {
		goto U
	}
	E = int32(uint32(e)>>15) & 511
	aX = base.B2i32(5 <= uint32(E))
	if 5 <= uint32(E) {
		ay = h
		J = c
		K = E
		L = aX
		N = e
		O = p
		goto d
	}
	d = E
	ao = aX
	F = c + 12
V:
	bX = base.B2i32(d == 0)
	if d == 0 {
		H = h
		au = bX
		av = d
		aw = ao
		I = e
		ax = F
		goto s
	}
	aY = d & 3
	bn = 0
	if uint32(d) < 4 {
		goto W
	}
	aZ = d
	a0 = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = aZ - 4
	ap = a0 - 16
	if d<<2&16+ap != 0 {
		aZ = a1
		a0 = ap
		goto X
	}
	az = h
	aA = a1
	Q = d
	aB = ap
	aC = e
	R = aY
	S = F
	bo = bn
	goto z
c:
	bY = *(*int32)(unsafe.Add(a, _consts[24]))
	G = bY
	as = aq
	at = ar
	goto o
U:
	D = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aW = base.B2i32(4 < uint32(D))
	if 4 < uint32(D) {
		ay = h
		J = c
		K = D
		L = aW
		N = e
		O = p
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d = D
	ao = aW
	F = bW
	goto V
W:
	a6 = h
	aD = d
	a7 = d
	a8 = ao
	a9 = e
	aE = aY
	aF = F
	aP = bn
	aQ = 0
	goto C
p:
	a3 = 0
	m.StepsLeft = b - 1
	Fn3993(m, G, 16829342, a3)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		X = G
		Y = c
		Z = as
		aa = am
		ab = at
		ac = o
		ad = p
		ak = af
		al = ag
		ae = a3
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ah = 0
	if I&8192 == 0 {
		V = H
		aI = au
		aJ = av
		aK = aw
		aL = I
		aM = o
		aN = ax
		x = ah
		ai = ah
		goto e
	}
	l = H
	z = ah
	A = ah
	goto a
u:
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	P = b4
	goto v
w:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16978288, 0)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	b6 = m.G1
	if b6 == a4 {
		X = P
		Y = J
		Z = K
		aa = L
		ab = N
		ac = o
		ad = O
		ak = af
		al = ag
		ae = a4
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	r = aB + (S + Q<<2)
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(r+4))))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	bp = cx<<32 | cy
	bq = *(*int64)(unsafe.Add(a, uint32(r+8)))
	if R == 0 {
		T = az
		s = aA
		t = Q
		u = r
		k = aC
		v = R
		w = S
		n = bp
		i = bq
		goto F
	}
	a5 = r
	br = bp
	bs = bq
	goto B
D:
	aG = aF + aD<<2 - 4
	ba = aE
	aR = aP
	bt = aQ
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 32
	bu = bt<<(uint(aS)%64) | int64(uint64(aR)>>(uint(aS)%64))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	bv = cz | aR<<(uint(aS)%64)
	bb = aG - 4
	aH = ba - 1
	if aH != 0 {
		aG = bb
		ba = aH
		aR = bv
		bt = bu
		goto Y
	}
	bc = bb
	bd = aH
	bw = bv
	bx = bu
	goto E
G:
	if k&8192 != 0 {
		aO = T
		bf = s
		bg = t
		bh = u
		bi = k
		bj = v
		bk = w
		aj = n
		y = i
		goto M
	}
	by = 0
	if i == int64(-9223372036854775807-1) {
		goto Z
	}
	be = base.B2i32(by <= i)
aa:
	if be != 0 {
		V = T
		aI = s
		aJ = t
		aK = u
		aL = k
		aM = v
		aN = w
		x = n
		ai = i
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, _consts[3]))
	U = cb
	goto H
Z:
	be = base.B2i32(n == by)
	goto aa
I:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16978288, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		X = U
		Y = s
		Z = t
		aa = u
		ab = k
		ac = v
		ad = w
		ak = n
		al = i
		ae = 2
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aT = 0
	l = V
	z = aT - x
	A = aT - (base.I64_extend_i32_u(base.B2i32(x != aT)) + ai)
	goto a
N:
	if 0 <= y {
		l = aO
		z = aj
		A = y
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	W = ch
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16978288, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		X = W
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		ad = bk
		ak = aj
		al = y
		ae = 3
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int64)(unsafe.Add(a, uint32(l))) = z
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = A
	goto T
}
func Fn6181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	am = 17978080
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
	am = 17978256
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
	bj = Fn7565(m, i, d, w)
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
	bC = Fn7565(m, i, d, p)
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
	Fn4013(m, 16837233, 0)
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
func Fn6357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, _consts[49]))
	p = f
	q = d
	g = aW
	h = c
	goto b
n:
	m.StepsLeft = b - 1
	aY = Fn3569(m, 16922784)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a1 <= af {
		H = 0
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(af<<4)+uint32(_consts[47])))
	H = a2
d:
	p = ad
	q = d
	g = H
	h = c
	goto b
r:
	m.StepsLeft = b - 1
	a4 = Fn3569(m, 16927192)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a7 <= aj {
		J = 0
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aj<<4)+uint32(_consts[47])))
	J = a8
e:
	p = ah
	q = d
	g = J
	h = c
	goto b
v:
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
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
	al = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bg = Fn6358(m, e)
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
	ar = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bo = *(*int32)(unsafe.Add(a, _consts[58]))
	bp = *(*int32)(unsafe.Add(a, uint32(L+156)))
	if bo != bp {
		i = N
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[49]))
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 16922784
	goto N
O:
	m.StepsLeft = b - 1
	Fn4013(m, 16817496, l)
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
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 16927192
	F = l + 16
	goto T
U:
	m.StepsLeft = b - 1
	Fn4013(m, 16817496, F)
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
	bE = Fn6358(m, e)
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
func Fn6426(m *base.Module, l0 int32, l1 int32) int32 {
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
	a0 = Fn6424(m, q, c)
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
	Fn4013(m, 16969264, b)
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
func Fn6574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4119(m, E, F, 2, aG)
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
	cM = Fn6538(m, t)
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
	cQ = Fn6562(m, 16794171)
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
	cT = *(*int32)(unsafe.Add(a, _consts[59]))
	I = e + 4
	u = cT
	goto aR
aS:
	aO = 2
	m.StepsLeft = b - 1
	cV = Fn6087(m, aO, I, u)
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
	Fn4122(m, J)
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
	Fn4131(m, ae)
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
	dy = Fn6094(m, j, 5, 16860765, 3377)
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
	dO = Fn6648(m)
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
	dR = Fn5078(m, a4, z, N)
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
	dU = *(*int32)(unsafe.Add(a, _consts[59]))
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
	ec = Fn6086(m, P, ai, aj, a8)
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
	Fn4134(m, al, 6, 10)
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
	Fn8601(m, am, 0, bf)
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
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bA = Fn7049(m, b, t)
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
	bH = Fn5901(m, z)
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
	bT = Fn3281(m, N, L, O, 0, K, 7)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[24]))
	T = bZ
	goto L
M:
	m.StepsLeft = c - 1
	Fn3993(m, T, 16910062, 0)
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
	Fn8601(m, U, aZ, 2)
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
	cn = *(*int32)(unsafe.Add(a, _consts[60]))
	at = cn
	au = as
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn3993(m, at, 16998016, au)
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
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = cD
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn3993(m, aw, 16905131, s)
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
func Fn7303(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aW, aX, aY, aZ, a0, j, a1, a2, a3, a4, a5, a6, a7, a8, c int32
	var B, an, C, D, ao, k, g, a9, ba, bb, bc, bd, be, bf, l, bg int32
	var bh, ap, w, x, bi, bj, aq, ar, X, P, Q, bk, E, as, Y, Z int32
	var aa, bl, at, bm, bn, au, av, bo, ab, aw, bp, ac, bq, ad, h, e int32
	var ae, br, ax, bs, bt, bu, bv, bw, ay, bx, by, R, az, bz, bA, bB int32
	var bC, bD, bE, bF, aA, bG, bH, af, bI, aB, bJ, bK, aC, bL, bM, bN int32
	var bO, bP, bQ, bR, aD, bS, bT, bU, aE, aF, bV, d, bW, F, bX, bY int32
	var bZ, ag, b0, aG, aH, ah, y, f, z, b1, S, ai, aj, b2, b3, b4 int32
	var aI, b5, b6, T, ak, aJ, aK, b7, al, U, V, b8, aL, b9, G, W int32
	var H, ca, cb, cc, cd, aM, aN, aO, aP, ce, A, I, J, K, L, N int32
	var O, cf, cg, ch, am, aQ, aR, aS, aT, aU, aV, ci, cj, ck, o, p int32
	var q, r, s, t, u, v, cl, cm, cn, co, cp, cq, n, cr, cs, ct int32
	i = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	c = l0
	B = i
	an = i
	C = i
	D = i
	ao = i
	k = i
	g = i
f:
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	l = i
h:
	bg = m.G1
	if bg == 0 {
		goto i
	}
	w = an
	x = ao
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	X = B
	P = w
	Q = C
l:
	bk = m.G1
	if bk == 0 {
		goto m
	}
	Z = X
	aa = D
n:
	bl = m.G1
	at = 0
	if base.B2i32(bl == at)|base.B2i32(l == at) != 0 {
		goto o
	}
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	au = Z
	av = aa
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	ad = au
	h = P
	e = Q
	ae = av
t:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	d = ad
v:
	bW = m.G1
	if bW != 0 {
		goto w
	}
	F = base.B2i32(e == 0)
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	ah = c
	y = F
	f = k
	z = g
z:
	b1 = m.G1
	if b1 == 0 {
		goto A
	}
	aj = ah
B:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	aI = aj
F:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	H = aI
H:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
J:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
L:
	aM = H
	aN = y
	aO = f
	aP = z
M:
	ce = m.G1
	if ce == 0 {
		goto N
	}
	A = aM
	I = d
	J = h
	K = e
	L = aN
	N = aO
	O = aP
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
P:
	ch = m.G1
	if ch == 0 {
		goto Q
	}
	am = A
	aQ = I
	aR = J
	aS = K
	aT = L
	aU = N
	aV = O
R:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(l == 6) != 0 {
		goto S
	}
T:
	ck = m.G1
	if ck == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 32
	a0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = a1
	B = a8
	an = a2
	C = a3
	D = a4
	ao = a5
	k = a6
	g = a7
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = u
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 32
	m.StepsLeft = b
	return 0
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	l = bf
	goto h
i:
	bh = m.G0
	ap = bh - 16
	m.G0 = ap
	w = base.B2i32(c == 0)
	x = ap
	goto j
k:
	if w != 0 {
		A = c
		I = B
		J = w
		K = C
		L = D
		N = k
		O = g
		goto b
	}
	if c&3 != 0 {
		A = c
		I = B
		J = w
		K = C
		L = D
		N = k
		O = g
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&31 != 12 {
		A = c
		I = B
		J = w
		K = C
		L = D
		N = k
		O = g
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ar = aq & -2
	X = ar
	P = ar
	Q = aq
	goto l
m:
	E = X
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = base.B2i32(E == 18081180)
	if E == 18081180 {
		au = E
		av = as
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if Y != 0 {
		E = Y
		goto V
	}
	Z = Y
	aa = as
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, P, 18081180)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = c
		p = Z
		q = P
		r = Q
		s = aa
		t = k
		u = g
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ab = c + 20
	aw = Q & 1
	if aw == 0 {
		goto W
	}
	ac = ab
X:
	bq = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	ad = ac
	h = ab
	e = bq
	ae = aw
	goto t
W:
	bp = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bp
	goto X
u:
	ax = 0
	bs = m.G1
	if bs == 2 {
		goto Y
	}
	R = e
	az = ax
Z:
	bz = m.G1
	if bz == 2 {
		goto aa
	}
	aA = ax
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
	af = az
ad:
	bI = m.G1
	aB = 0
	if base.B2i32(bI == aB)|base.B2i32(aA == aB) != 0 {
		goto ae
	}
	aC = R
af:
	bL = m.G1
	if bL == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	bV = m.G1
	if bV == aF {
		o = c
		p = ad
		q = h
		r = e
		s = ae
		t = k
		u = g
		v = aF
		goto a
	}
	d = aE
	goto v
Y:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	by = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	R = bx
	az = by
	goto Z
ah:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = R
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = af
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	aE = 0
	goto d
aa:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aA = bF
	goto ab
ac:
	bH = *(*int32)(unsafe.Add(a, _consts[9]))
	af = bH
	goto ad
ae:
	m.StepsLeft = b - 1
	bJ = Fn3063(m, af, R)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ah
	}
	aC = bJ
	goto af
ag:
	aE = aC
	goto d
w:
	F = ae
	goto x
y:
	if F != 0 {
		aM = c
		aN = F
		aO = k
		aP = g
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bY&32 != 0 {
		goto ai
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ag = bZ
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0&31 != 12 {
		am = c
		aQ = d
		aR = h
		aS = e
		aT = F
		aU = ag
		aV = g
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	ah = aH
	y = aH
	f = ag
	z = aG
	goto z
ai:
	ag = d + 12
	goto aj
A:
	S = ah
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 18081180 {
		aI = S
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if ai != 0 {
		S = ai
		goto ak
	}
	aj = ai
	goto B
C:
	m.StepsLeft = b - 1
	Fn4019(m, y, 18081180)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		o = aj
		p = d
		q = h
		r = e
		s = y
		t = f
		u = z
		v = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if z&1 != 0 {
		goto al
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	T = b6
am:
	ak = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if uint32(aJ) <= uint32(ak) {
		W = f
		goto c
	}
	aK = e << 2
	if aK == 0 {
		W = f
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(T+20)))
	al = ak + 1
	U = b7 + ak<<3
	V = f
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b8 != -1 {
		goto ao
	}
	G = V
ap:
	if uint32(aJ) <= uint32(al) {
		W = G
		goto c
	}
	if G != aK+f {
		al = al + 1
		U = U + 8
		V = G
		goto an
	}
	W = G
c:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = x + 12
	H = (W - f) >> 2
	goto H
al:
	T = h
	goto am
ao:
	aL = 4
	b9 = *(*int32)(unsafe.Add(a, uint32(U+aL)))
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	G = V + aL
	goto ap
I:
	m.StepsLeft = b - 1
	Fn4544(m, d)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		o = H
		p = d
		q = h
		r = e
		s = y
		t = f
		u = z
		v = 3
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn3095(m, d, H)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		o = H
		p = d
		q = h
		r = e
		s = y
		t = f
		u = z
		v = 4
		goto a
	}
	goto L
N:
	m.G0 = x + 16
	m.StepsLeft = b
	return d
O:
	m.StepsLeft = b - 1
	Fn4020(m, A, 16796388)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		o = A
		p = I
		q = J
		r = K
		s = L
		t = N
		u = O
		v = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn4020(m, am, 16796388)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		o = am
		p = aQ
		q = aR
		r = aS
		s = aT
		t = aU
		u = aV
		v = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7349(m *base.Module, l0 int32) int32 {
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
	bs = Fn8588(m, br)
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
	aA = Fn8605(m, bv)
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
	by = Fn7945(m, K)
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
	ae = 4111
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
	bT = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	af = bT
	goto ay
az:
	m.StepsLeft = b - 1
	bV = Fn3843(m, O, ab, ac, ad, ae, af)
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
	Fn7564(m, c)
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
	aQ = base.B2i32(x == 18081180)
	if x == 18081180 {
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
	Fn4019(m, S, 18081180)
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
	Fn7304(m, c, 4114, c)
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
	if V == 18081180 {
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
	Fn4019(m, C, 18081180)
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
	Fn7507(m, W)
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
	Fn4103(m, c)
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
	Fn4020(m, c, 16796388)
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
	Fn4020(m, c, 16796388)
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
func Fn7353(m *base.Module, l0 int32) int32 {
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
	bC = Fn8588(m, bB)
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
	aG = Fn8605(m, bF)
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
	bI = Fn7945(m, P)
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
	ai = 4111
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
	b3 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	aj = b3
	goto at
au:
	m.StepsLeft = b - 1
	b5 = Fn3843(m, S, af, ag, ah, ai, aj)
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
	Fn7564(m, c)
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
	aY = base.B2i32(C == 18081180)
	if C == 18081180 {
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
	Fn4019(m, X, 18081180)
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
	Fn7304(m, c, 4121, c)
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
	if Z == 18081180 {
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
	Fn4019(m, F, 18081180)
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
	Fn7507(m, aa)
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
	Fn4103(m, c)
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
	Fn4020(m, c, 16796388)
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
	Fn4020(m, c, 16796388)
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
func Fn7406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[61]))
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
	U = *(*int32)(unsafe.Add(a, _consts[62]))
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
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	n = g + l0&524287*20
	z = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if z == 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if uint32(aq) < 10 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[62]))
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
	aA = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cr = Fn7465(m, h, A, x)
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
func Fn7466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cr = Fn7465(m, h, A, x)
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
func Fn7492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[63]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[64]))))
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
	a9 = Fn4592(m, g)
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
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	N = bd<<2 + g
	B = l + 18082772
	goto o
p:
	m.StepsLeft = b - 1
	bf = Fn4592(m, N)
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
	bk = Fn4592(m, 24)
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
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c+1))) = uint16(bp)
	aw = int32(8) << (uint(R) % 32)
	bq = base.B2i32(uint32(j) < 16)
	if uint32(j) < 16 {
		goto U
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[65])))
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
	bt = Fn4592(m, S)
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
	bw = *(*int32)(unsafe.Add(a, uint32(af<<3)+uint32(_consts[65])))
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
	bz = *(*int32)(unsafe.Add(a, _consts[33]))
	U = bz
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16862684, 0)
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
	bE = *(*int32)(unsafe.Add(a, _consts[33]))
	am = bE
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16862684, 0)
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
func Fn7639(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aP, aQ, aR, aS, aT, f, aU, aV, aW, aX, aY, aZ, a0, a1, c int32
	var d, ad, v, ae, Q, af, n, a2, a3, a4, a5, a6, a7, a8, j, a9 int32
	var ba, R, k, bb, bc, bd, ag, ah, w, S, be, ai, T, bf, aj, bg int32
	var bh, e, bi, bj, ak, al, x, y, bk, am, bl, bm, an, bn, ao, g int32
	var bo, ap, z, A, bp, aq, ar, B, C, bq, as, br, bs, bt, at, D int32
	var bu, au, av, aw, bv, bw, U, bx, by, bz, ax, E, F, G, bA, bB int32
	var bC, V, bD, bE, ay, az, aA, H, W, bF, aB, I, X, bG, aC, aD int32
	var J, K, bH, aE, bI, bJ, bK, aF, L, bL, aG, aH, aI, bM, bN, Y int32
	var bO, bP, bQ, aJ, N, Z, aa, bR, bS, bT, ab, bU, bV, ac, bW, aK int32
	var aL, bX, bY, O, bZ, b0, aM, aN, b1, b2, P, b3, b4, aO, l, b5 int32
	var o, p, q, r, s, t, u, b6, b7, b8, b9, ca, cb, h, cc, cd int32
	var ce int32
	i = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	c = l0
	d = l1
	ad = i
	v = i
	ae = i
	Q = i
	af = i
	n = i
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	j = i
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	R = ad
	k = ae
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	w = R
	S = af
p:
	be = m.G1
	if w != 0 {
		goto q
	}
	ai = 1
r:
	T = 0
	bf = m.G1
	if base.B2i32(bf == T)|base.B2i32(j == T) != 0 {
		goto s
	}
	aj = T
t:
	if aj != 0 {
		goto u
	}
	e = S
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	x = w
	y = Q
x:
	bk = m.G1
	if x != 0 {
		goto y
	}
	am = 1
z:
	if am != 0 {
		goto A
	}
	g = y
B:
	bo = m.G1
	if bo == 0 {
		goto C
	}
	z = x
	A = v
D:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	B = z
	C = A
F:
	bq = m.G1
	if C != 0 {
		goto G
	}
	as = 1
H:
	if as != 0 {
		goto I
	}
	D = B
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	E = D
	F = C
	G = n
L:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	V = F
N:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	az = E
P:
	aA = az
	H = V
	W = G
Q:
	bF = m.G1
	if bF == 0 {
		goto R
	}
	I = c
	X = aA
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	J = I
	K = X
U:
	bH = m.G1
	if J != 0 {
		goto V
	}
	aE = 1
W:
	if aE != 0 {
		goto X
	}
	L = K
Y:
	bL = m.G1
	if bL == 0 {
		goto Z
	}
	N = J
	Z = L
	aa = W
aa:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 5) != 0 {
		goto ab
	}
	ab = N
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
ae:
	ac = ab
af:
	bW = m.G1
	if bW == 0 {
		goto ag
	}
	aO = k
ah:
	l = aO
a:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 32
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aU
	d = a1
	ad = aV
	v = aW
	ae = aX
	Q = a0
	af = aZ
	n = aY
	goto j
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = u
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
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
	j = a8
	goto l
m:
	ba = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = base.B2i32(ba == 0)
	k = 1
	goto n
o:
	if R != 0 {
		l = k
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bc == 0 {
		l = k
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = 127
	ah = int32(uint32(bd)>>22) & ag
	w = base.B2i32(ah != ag)
	S = ah
	goto p
q:
	ai = be
	goto r
s:
	aj = ai
	goto t
u:
	m.StepsLeft = b - 1
	bg = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		o = c
		p = w
		q = v
		r = Q
		s = S
		t = n
		u = 0
		goto b
	}
	e = bg
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = 127
	al = int32(uint32(bj)>>22) & ak
	x = base.B2i32(al != ak)
	y = al
	goto x
y:
	am = bk
	goto z
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 1) != 0 {
		goto aj
	}
	ao = y
ak:
	g = ao
	goto B
aj:
	m.StepsLeft = b - 1
	bm = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bn = m.G1
	if bn == an {
		o = c
		p = x
		q = v
		r = y
		s = e
		t = n
		u = an
		goto b
	}
	ao = bm
	goto ak
C:
	if g == e {
		l = k
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	z = ap
	A = ap & 3145728
	goto D
E:
	if A != 0 {
		aA = z
		H = A
		W = n
		goto Q
	}
	aq = 127
	ar = int32(uint32(z)>>22) & aq
	B = ar
	C = base.B2i32(ar != aq)
	goto F
G:
	as = bq
	goto H
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(j == 2) != 0 {
		goto al
	}
	at = B
am:
	D = at
	goto J
al:
	m.StepsLeft = b - 1
	bs = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = c
		p = B
		q = C
		r = g
		s = e
		t = n
		u = 2
		goto b
	}
	at = bs
	goto am
K:
	au = c + 16
	av = 0
	if D < av {
		U = av
		goto c
	}
	aw = D & 16777215
	bv = *(*int32)(unsafe.Add(a, _consts[46]))
	if bv <= aw {
		U = 0
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[47])))
	U = bw
c:
	bx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if by&32 != 0 {
		goto an
	}
	ax = au
ao:
	E = U
	F = ax
	G = bx
	goto L
an:
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = bz
	goto ao
M:
	m.StepsLeft = b - 1
	bB = Fn7540(m, F, G, E)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = c
		p = E
		q = F
		r = g
		s = e
		t = G
		u = 3
		goto b
	}
	V = bB
	goto N
O:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = V | bE&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	az = ay
	goto P
R:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aB & 3145728
	X = aB
	goto S
T:
	if I != 0 {
		ac = I
		goto af
	}
	aC = 127
	aD = int32(uint32(X)>>22) & aC
	J = base.B2i32(aD != aC)
	K = aD
	goto U
V:
	aE = bH
	goto W
X:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 4) != 0 {
		goto ap
	}
	aF = K
aq:
	L = aF
	goto Y
ap:
	m.StepsLeft = b - 1
	bJ = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		o = J
		p = K
		q = H
		r = g
		s = e
		t = W
		u = 4
		goto b
	}
	aF = bJ
	goto aq
Z:
	aG = d + 16
	aH = 0
	if L < aH {
		Y = aH
		goto d
	}
	aI = L & 16777215
	bM = *(*int32)(unsafe.Add(a, _consts[46]))
	if bM <= aI {
		Y = 0
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[47])))
	Y = bN
d:
	bO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bP&32 != 0 {
		goto ar
	}
	aJ = aG
as:
	N = aJ
	Z = Y
	aa = bO
	goto aa
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	aJ = bQ
	goto as
ab:
	m.StepsLeft = b - 1
	bS = Fn7540(m, N, aa, Z)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = N
		p = Z
		q = H
		r = g
		s = e
		t = aa
		u = 5
		goto b
	}
	ab = bS
	goto ac
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bV&-3145729 | ab
	goto ae
ag:
	if H != 1048576 {
		goto e
	}
	if ac == 1048576 {
		l = k
		goto a
	}
	aK = 0
	if g < aK {
		O = aK
		goto f
	}
	aL = g & 16777215
	bX = *(*int32)(unsafe.Add(a, _consts[46]))
	if bX <= aL {
		O = 0
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[47])))
	O = bY
f:
	bZ = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if bZ != 1 {
		goto e
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(O+71))))
	if b0&1 == 0 {
		l = 1
		goto a
	}
e:
	if ac != 1048576 {
		goto g
	}
	aM = 0
	if e < aM {
		P = aM
		goto h
	}
	aN = e & 16777215
	b1 = *(*int32)(unsafe.Add(a, _consts[46]))
	if b1 <= aN {
		P = 0
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aN<<4)+uint32(_consts[47])))
	P = b2
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if b3 != 1 {
		goto g
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(P+71))))
	if b4&1 == 0 {
		l = 1
		goto a
	}
g:
	aO = 0
	goto ah
ai:
	m.StepsLeft = b
	return l
}
func Fn7923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bZ = Fn7904(m, h)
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
	cn = *(*int32)(unsafe.Add(a, _consts[44]))
	X = cn
	goto ak
al:
	m.StepsLeft = b - 1
	cp = Fn4463(m, X, 8, 40)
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
	cY = *(*int32)(unsafe.Add(a, _consts[44]))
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
	c0 = Fn4463(m, ac, 8, ad)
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
	a5 = 17968704
aR:
	af = i + 16
	ag = a5
	goto aC
aQ:
	a5 = 17968592
	goto aR
aD:
	m.StepsLeft = b - 1
	c6 = Fn7450(m, af, ag, f)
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
	dc = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = dc
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3993(m, aD, 16966559, 0)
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
	dw = Fn7892(m, h, ai, av)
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
	dE = Fn4775(m, o, Q, ak)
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
	dI = *(*int32)(unsafe.Add(a, _consts[24]))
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
		S = 18725124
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
	bs = 18726620
a3:
	S = bs
	goto c
a1:
	S = 18725120
	goto c
a0:
	S = 18725116
	goto c
a2:
	bs = 18725052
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
	Fn3993(m, aN, 16965437, n)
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
func Fn8030(m *base.Module, l0 int32, l1 int32) int32 {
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
	if B == 18084512 {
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
	Fn4019(m, r, 18084512)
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
	v = 16830901
	F = f
	G = e
	goto c
G:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = ax
	goto H
I:
	v = 16901415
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
	Fn8028(m, u)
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
	Fn4020(m, c, 16782526)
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
	aH = *(*int32)(unsafe.Add(a, _consts[66]))
	H = aH
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16819710, l)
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
func Fn8180(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = 18089328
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
	Fn4019(m, R, v)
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
	Fn4020(m, p, ak)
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
	a0 = base.B2i32(B == 18085472)
	if B == 18085472 {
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
	Fn4019(m, f, 18085472)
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
	if aa == 18085472 {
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
	Fn4019(m, C, 18085472)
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
	cu = *(*int32)(unsafe.Add(a, _consts[66]))
	ab = cu
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16832615, 0)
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
	Fn4020(m, ac, 16832586)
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
	cC = *(*int32)(unsafe.Add(a, _consts[66]))
	ad = cC
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16832693, 0)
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
	cH = *(*int32)(unsafe.Add(a, _consts[66]))
	af = cH
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16832653, 0)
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
	Fn4020(m, ag, 16832586)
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
	cP = *(*int32)(unsafe.Add(a, _consts[66]))
	aG = cP
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, aG, 16832733, 0)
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
func Fn8217(m *base.Module, l0 int32) int32 {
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
	bD = Fn6096(m, h, 5, 16860765, 3377)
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
	cc = Fn3568(m, v)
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
	cf = *(*int32)(unsafe.Add(a, _consts[46]))
	if cf <= av {
		H = 0
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av<<4)+uint32(_consts[47])))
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
	J = 16936989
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
	cy = Fn8226(m, x)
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
func Fn8379(m *base.Module, l0 int32) int32 {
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
	bd = base.B2i32(L == 18087952)
	if L == 18087952 {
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
	Fn4019(m, A, 18087952)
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
	dp = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	dq = Fn4579(m, 24)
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
	dt = Fn4463(m, Q, 8199, 24)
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
	dy = Fn4462(m, al, ak, 7, 24)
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
	dC = Fn4537(m, 0, 4)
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
	eh = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = eh
	goto aX
aY:
	bG = 0
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16845420, bG)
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
	en = Fn9840(m, V)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, _consts[49]))
	aW = en
	aX = eo
	aY = em
	goto a3
a4:
	m.StepsLeft = b - 1
	eq = Fn7527(m, aY, V, aW, aX)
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
	eF = Fn8370(m, as)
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
	e0 = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	a1 = Fn3087(m, e0, a0)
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
	Fn4013(m, 16795137, W)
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
	fi = Fn8370(m, av)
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
	fD = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	a5 = Fn3087(m, fD, a4)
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
	Fn4013(m, 16795137, X)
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
	ga = Fn3065(m, 2, aB)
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
	gp = Fn3077(m, e, Y)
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
	Fn4020(m, H, 16783904)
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
	gx = *(*int32)(unsafe.Add(a, _consts[24]))
	a9 = gx
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, a9, 16826287, 0)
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
func Fn8383(m *base.Module, l0 int32, l1 int32) int32 {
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
	if H == 18087952 {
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
	Fn4019(m, y, 18087952)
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
	bL = Fn6094(m, q, 5, 16860765, 3377)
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
	ci = Fn7552(m, ac, N, ab, aJ)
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
	cN = Fn6057(m, z)
	a = m.M
	b = m.StepsLeft
	ae = cN
	goto aP
aQ:
	m.StepsLeft = b - 1
	cP = Fn7557(m, ae, z)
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
	c4 = Fn8382(m, 5, n, c)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[68]))
	if c7 == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[69]))
	if c8 == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[70]))
	if c9 == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	da = *(*int32)(unsafe.Add(a, _consts[71]))
	if da == e {
		aX = e
		aj = f
		ak = o
		al = g
		goto Y
	}
	db = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn4020(m, s, 16783904)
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
	dg = *(*int32)(unsafe.Add(a, _consts[24]))
	P = dg
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16826287, 0)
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
	dl = Fn8351(m, r)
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
	Fn4134(m, ai, 6, 10)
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
	dS = *(*int32)(unsafe.Add(a, _consts[5]))
	R = dS
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16902349, 0)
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
	Fn4013(m, 16787768, 0)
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
func Fn8387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, be, bf, bg, bh, bi, u, bj, bk, bl, bm, bn, bo, f, c, d int32
	var y, ax, z, bp, bq, br, bs, bt, bu, bv, i, bw, v, bx, by, ay int32
	var az, Z, g, j, bz, N, aa, ab, bA, aA, bB, bC, k, bD, aB, bE int32
	var A, ac, e, bF, ad, aC, bG, bH, bI, bJ, B, aD, bK, bL, bM, aE int32
	var bN, aF, O, bO, bP, bQ, bR, bS, P, aG, aH, aI, Q, h, bT, R int32
	var bU, bV, bW, bX, bY, S, bZ, b0, b1, b2, T, ae, aJ, aK, b3, b4 int32
	var b5, b6, b7, b8, b9, aL, ca, cb, cc, af, ag, cd, aM, ce, cf, aN int32
	var cg, ch, ci, cj, ck, cl, cm, U, cn, co, cp, aO, cq, l, cr, aP int32
	var cs, ct, ah, cu, cv, C, aQ, aR, cw, cx, cy, aS, V, cz, cA, cB int32
	var ai, aj, aT, D, ak, W, al, am, cC, aU, cD, cE, cF, cG, cH, cI int32
	var aV, cJ, cK, E, F, cL, cM, cN, cO, cP, cQ, cR, an, cS, aW, cT int32
	var aX, aY, cU, cV, ao, cW, X, cX, cY, ap, cZ, c0, aZ, c1, a0, c2 int32
	var a1, a2, a3, c3, c4, c5, c6, c7, c8, a4, c9, da, db, aq, dc, a5 int32
	var a6, dd, G, H, w, I, J, K, de, df, dg, a7, ar, as, at, au int32
	var av, dh, di, Y, dj, dk, dl, aw, a8, a9, ba, bb, bc, dm, bd, dn int32
	var do, n, o, p, q, r, s, t, dp, dq, dr, ds, dt, du, x, dv int32
	var dw, dx int32
	L = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	f = l0
	c = l1
	d = l2
	y = L
	ax = L
	z = L
j:
	bp = m.G1
	if bp == 2 {
		goto k
	}
	i = L
l:
	bw = m.G1
	if bw != 0 {
		goto m
	}
	v = base.B2i32(d == 0)
n:
	bx = m.G1
	if bx == 0 {
		goto o
	}
	Z = y
	g = v
	j = z
p:
	bz = m.G1
	if bz == 0 {
		goto q
	}
	ab = Z
r:
	bA = m.G1
	aA = 0
	if base.B2i32(bA == aA)|base.B2i32(i == aA) != 0 {
		goto s
	}
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	k = ab
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	ac = f
	e = d
x:
	bF = m.G1
	if bF != 0 {
		goto y
	}
	if ac == 0 {
		goto z
	}
A:
	aC = 0
	bG = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if bG == aC {
		Q = k
		h = aC
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e+48)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+32)))
	Q = k
	h = bJ
d:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	l = Q
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	D = h
	ak = c
	W = e
	al = g
	am = j
E:
	cC = m.G1
	if D != 0 {
		goto F
	}
	aU = 1
G:
	if aU != 0 {
		goto H
	}
	a6 = D
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	G = a6
	H = ak
	w = W
	I = l
	J = al
	K = am
b:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
L:
	dg = m.G1
	if dg == 0 {
		goto M
	}
	a7 = G
	ar = H
	as = w
	at = I
	au = J
	av = K
N:
	dh = m.G1
	if dh == 0 {
		goto O
	}
	Y = a7
P:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	dl = m.G1
	if dl == 0 {
		goto S
	}
	aw = Y
	a8 = ar
	a9 = as
	ba = at
	bb = au
	bc = av
T:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	do = m.G1
	if do == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = bj
	c = bo
	d = bk
	y = bl
	ax = bm
	z = bn
	goto j
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = t
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 24
	m.StepsLeft = b
	return 0
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	i = bv
	goto l
m:
	v = ax
	goto n
o:
	if v != 0 {
		G = f
		H = c
		w = d
		I = y
		J = v
		K = z
		goto b
	}
	if d&3 != 0 {
		G = f
		H = c
		w = d
		I = y
		J = v
		K = z
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by&31 != 12 {
		G = f
		H = c
		w = d
		I = y
		J = v
		K = z
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+16)))
	az = ay & -2
	Z = az
	g = az
	j = ay
	goto p
q:
	N = Z
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 18087952 {
		k = N
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if aa != 0 {
		N = aa
		goto X
	}
	ab = aa
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, g, 18087952)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		n = f
		o = c
		p = d
		q = ab
		r = g
		s = j
		t = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aB = d + 20
	if j&1 == 0 {
		goto Y
	}
	A = aB
Z:
	if A == 0 {
		a7 = f
		ar = c
		as = A
		at = k
		au = g
		av = j
		goto N
	}
	if 2 <= uint32(f) {
		aw = f
		a8 = c
		a9 = A
		ba = k
		bb = g
		bc = j
		goto T
	}
	ac = base.B2i32(f == 0)
	e = A
	goto x
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	A = bE
	goto Z
e:
	bO = m.G1
	if bO != 0 {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if bP != 0 {
		goto ab
	}
	P = 0
ac:
	if P < O {
		goto ad
	}
	aG = O
ae:
	aH = P
	aI = aG
af:
	Q = aH
	h = aI
	goto d
y:
	B = ac
	aD = c
ag:
	bK = m.G1
	if aD|bK == 0 {
		goto ah
	}
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 1) != 0 {
		goto ai
	}
	aF = B
aj:
	O = aF
	goto e
ak:
	B = ad
	aD = base.B2i32(ad&1 == 0)
	goto ag
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad != 2 {
		goto ak
	}
	goto A
ah:
	O = B >> 1
	goto e
ai:
	m.StepsLeft = b - 1
	bM = Fn5901(m, B)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bN = m.G1
	if bN == aE {
		n = B
		o = c
		p = e
		q = k
		r = g
		s = j
		t = aE
		goto a
	}
	aF = bM
	goto aj
aa:
	aH = k
	aI = O
	goto af
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(e+48)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+32)))
	P = bS
	goto ac
ad:
	aG = P
	goto ae
B:
	R = 0
	bU = m.G1
	if bU == 2 {
		goto al
	}
	T = R
	ae = h
	aJ = R
	aK = R
am:
	b3 = m.G1
	if b3 == 2 {
		goto an
	}
	aL = R
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	af = aJ
	ag = aK
aq:
	cd = m.G1
	aM = 0
	if base.B2i32(cd == aM)|base.B2i32(aL == aM) != 0 {
		goto ar
	}
	aN = T
as:
	cg = m.G1
	if cg == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cq = m.G1
	if cq == 1 {
		n = h
		o = c
		p = e
		q = Q
		r = g
		s = j
		t = 2
		goto a
	}
	l = aO
	goto C
al:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = bZ
	ae = b0
	aJ = b2
	aK = b1
	goto am
au:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = af
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 16
	aO = 0
	goto f
an:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aL = b9
	goto ao
ap:
	cb = *(*int32)(unsafe.Add(a, _consts[49]))
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	af = cc
	ag = cb
	goto aq
ar:
	m.StepsLeft = b - 1
	ce = Fn7527(m, af, T, ae, ag)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto au
	}
	aN = ce
	goto as
at:
	aO = aN
	goto f
D:
	aP = l + 16
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cs&32 != 0 {
		goto av
	}
	ah = aP
aw:
	if h == 0 {
		ai = c
		aj = g
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if cu == 0 {
		ai = c
		aj = g
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e+48)))
	C = *(*int32)(unsafe.Add(a, uint32(cv)))
	aQ = 36
	aR = C + aQ
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+aQ)))
	if 9 <= cx {
		goto ax
	}
	aS = aR
ay:
	V = C + 32
	if h != 0 {
		goto az
	}
aA:
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = cB - h
	ai = C
	aj = V
g:
	aT = *(*int32)(unsafe.Add(a, uint32(e+100)))
	D = base.B2i32(aT == 0)
	ak = ai
	W = aT
	al = aj
	am = ah
	goto E
av:
	ct = *(*int32)(unsafe.Add(a, uint32(aP)))
	ah = ct
	goto aw
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cy
	goto ay
az:
	cz = *(*int32)(unsafe.Add(a, uint32(V)))
	cA = *(*int32)(unsafe.Add(a, uint32(C+28)))
	base.MemoryCopy(m, ah, cz+(aS+cA)-h, h)
	goto aA
F:
	aU = cC
	goto G
H:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 3) != 0 {
		goto aB
	}
	a5 = D
aC:
	a6 = a5
	goto I
aB:
	cE = m.G1
	if cE == 2 {
		goto aD
	}
	E = l
	F = W
aE:
	cL = m.G1
	if cL == 2 {
		goto aF
	}
	an = 0
aG:
	cS = m.G1
	if F != 0 {
		goto aH
	}
	aW = 1
aI:
	if aW != 0 {
		goto aJ
	}
	X = E
aK:
	cX = m.G1
	if cX == 0 {
		goto aL
	}
	ap = F
aM:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(an == 1) != 0 {
		goto aN
	}
	a0 = X
aO:
	c2 = m.G1
	if c2 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dc = m.G1
	if dc == 1 {
		n = D
		o = ak
		p = W
		q = l
		r = al
		s = am
		t = 3
		goto a
	}
	a5 = aq
	goto aC
aD:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	cK = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	E = cJ
	F = cK
	goto aE
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = a3
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	aq = 0
	goto c
aF:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	an = cR
	goto aG
aH:
	aW = cS
	goto aI
aJ:
	cT = m.G1
	aX = 0
	if base.B2i32(cT == aX)|base.B2i32(an == aX) != 0 {
		goto aQ
	}
	ao = E
aR:
	cW = m.G1
	if cW == 0 {
		goto aS
	}
	X = ao
	goto aK
aQ:
	aY = 0
	m.StepsLeft = b - 1
	cU = Fn3597(m, E, aY)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		a1 = E
		a2 = F
		a3 = aY
		goto h
	}
	ao = cU
	goto aR
aS:
	aq = ao
	goto c
aL:
	cY = *(*int32)(unsafe.Add(a, uint32(F+68)))
	ap = cY & 16777215
	goto aM
aN:
	m.StepsLeft = b - 1
	c0 = Fn3597(m, X, ap)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	c1 = m.G1
	if c1 == aZ {
		a1 = X
		a2 = ap
		a3 = aZ
		goto h
	}
	a0 = c0
	goto aO
aP:
	aq = a0
	goto c
J:
	m.StepsLeft = b
	return l
K:
	m.StepsLeft = b - 1
	Fn4020(m, w, 16783904)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		n = G
		o = H
		p = w
		q = I
		r = J
		s = K
		t = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	di = *(*int32)(unsafe.Add(a, _consts[24]))
	Y = di
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16826287, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		n = Y
		o = ar
		p = as
		q = at
		r = au
		s = av
		t = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bd = 1
	m.StepsLeft = b - 1
	Fn8601(m, aw, 0, bd)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == bd {
		n = aw
		o = a8
		p = a9
		q = ba
		r = bb
		s = bc
		t = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8526(m *base.Module, l0 int32, l1 int32) {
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
	cc = *(*int32)(unsafe.Add(a, _consts[19]))
	H = cc
	I = aF
	goto aC
aD:
	if H == 0 {
		goto aJ
	}
	ce = *(*int32)(unsafe.Add(a, _consts[20]))
	if ce == 0 {
		ak = H
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aG
	J = aG
	goto aE
aJ:
	ak = 18709248
	goto g
aF:
	m.StepsLeft = b - 1
	cg = Fn8865(m, J)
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
	cA = Fn7464(m, B, L, C)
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
	Fn6630(m, S)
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
	db = *(*int32)(unsafe.Add(a, _consts[22]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[42]))
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bc = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn9086(m, aq, Z, W)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = d8
	ac = bn
	goto a9
ba:
	if ab == 0 {
		goto bg
	}
	ea = *(*int32)(unsafe.Add(a, _consts[20]))
	if ea == 0 {
		as = ab
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bo
	ad = bo
	goto bb
bg:
	as = 18709248
	goto o
bc:
	m.StepsLeft = b - 1
	ec = Fn8865(m, ad)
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
	et = Fn3392(m, c, j)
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
	Fn4467(m, c, d)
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
	Fn7978(m, g, 4675, av)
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
	eF = *(*int32)(unsafe.Add(a, _consts[22]))
	if eF == 0 {
		goto bh
	}
bi:
	m.G0 = h + 16
	goto at
bh:
	af = *(*int32)(unsafe.Add(a, _consts[42]))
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
func Fn9075(m *base.Module, l0 int32, l1 int32) int32 {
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
	cc = *(*int32)(unsafe.Add(a, _consts[73]))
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
	cl = Fn9047(m, c, Y)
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
	cx = Fn9075(m, c, P)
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
	aw = 16995878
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
	cU = Fn7558(m, 120)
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
	Fn7445(m, v, aC, aw, af)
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
	Fn4013(m, 16882500, 0)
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
	dn = Fn9075(m, r, s)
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
	aK = 16995864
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
	dK = Fn7558(m, 120)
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
	Fn7445(m, B, aQ, aK, ap)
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
func Fn9107(m *base.Module, l0 int32) int32 {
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
	aK = base.B2i32(C == 18091472)
	if C == 18091472 {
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
	Fn4019(m, H, 18091472)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aS = *(*int32)(unsafe.Add(a, _consts[42]))
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn9086(m, au, Q, N)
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
	cH = *(*int32)(unsafe.Add(a, _consts[22]))
	if cH == 0 {
	}
	a8 = d + 12
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	S = cI
	t = a8
	goto I
J:
	m.StepsLeft = b - 1
	Fn4734(m, S, 4933, c)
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
	bc = *(*int32)(unsafe.Add(a, _consts[22]))
	if bc != 0 {
		af = bc
		ag = av
		ah = t
		ai = h
		goto b
	}
	bd = g + 4
	T = *(*int32)(unsafe.Add(a, _consts[42]))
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
	cO = 18728192
	cP = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cP - 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = cQ
	goto au
av:
	cR = 18728188
	cS = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cS - 1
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
	w = 18089328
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
	Fn4019(m, Z, w)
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
	Fn4020(m, f, aB)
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
	dG = Fn9100(m, v, F, 4932, c)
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
	dL = Fn9100(m, ae, 0, 4932, ad)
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
	Fn4020(m, G, 16789107)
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
func Fn9719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, n int32
	var y, f, Z, aa, ab, z, A, a3, a4, a5, a6, a7, a8, a9, B, ba int32
	var bb, ac, ad, C, j, D, bc, ae, af, o, E, bd, ag, be, bf, p int32
	var bg, ah, ai, q, r, F, G, H, bh, bi, bj, bk, bl, bm, g, bn int32
	var bo, bp, bq, br, bs, bt, s, aj, c, I, J, K, L, bu, bv, bw int32
	var bx, by, bz, bA, ak, bB, bC, t, bD, u, bE, al, v, bF, N, k int32
	var am, an, ao, ap, O, aq, ar, as, P, at, au, bG, l, av, Q, bH int32
	var aw, bI, bJ, ax, bK, bL, bM, bN, bO, bP, bQ, h, bR, bS, bT, ay int32
	var az, bU, R, bV, bW, aA, w, bX, aB, aC, aD, aE, aF, aG, bY, bZ int32
	var b0, b1, b2, b3, e, b4, b5, b6 int32
	var aH, b7, b8, aI, S, T, aJ, aK, aL, aM, x, U, aN, V, W, b9 int64
	var ca, X, Y, aO, aP int64
	i = 0
	aH = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	n = l0
	y = l1
	f = l2
	Z = i
	aa = i
	ab = i
	z = i
	A = i
	aI = aH
	S = aH
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	B = i
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	C = Z
	j = aa
	D = ab
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	o = C
	E = D
	x = aI
	U = S
n:
	bd = m.G1
	ag = 0
	if base.B2i32(bd == ag)|base.B2i32(B == ag) != 0 {
		goto o
	}
	p = o
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	q = f
	r = p
	F = E
	G = z
	H = A
	V = x
	W = U
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(B == 1) != 0 {
		goto s
	}
	R = q
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	aA = r
v:
	w = aA
c:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 48
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aV
	y = a2
	f = aW
	Z = aX
	aa = aY
	ab = aZ
	z = a0
	A = a1
	aI = b7
	S = b8
	goto h
d:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aG
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aF
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 48
	m.StepsLeft = b
	return 0
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	B = a9
	goto j
k:
	bb = m.G0
	ac = bb - 32
	m.G0 = ac
	ad = int32(uint32(f&503316480-33554432) >> 25)
	C = ad
	j = ac
	D = base.B2i32(9 < uint32(ad))
	goto l
m:
	if D == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[76])) = 28
	w = -1
	goto c
e:
	o = j + 8
	E = af
	x = aM
	U = aL
	goto n
z:
	if f&67108864 != 0 {
		goto A
	}
	T = -4211012
B:
	aJ = T | 4194625
	if f&268435456 != 0 {
		goto C
	}
	aK = T
D:
	aL = aJ
	aM = aK
	goto e
x:
	ae = int32(1) << (uint(C) % 32)
	af = ae & 642
	if af != 0 {
		goto z
	}
	if ae&9 != 0 {
		aL = S
		aM = -4211012
		goto e
	}
	goto y
A:
	T = -4194626
	goto B
C:
	aK = aJ
	goto D
o:
	m.StepsLeft = b - 1
	be = Fn9711(m, n, o)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		aB = f
		aC = o
		aD = E
		aE = z
		aF = A
		aO = x
		aP = U
		aG = 0
		goto d
	}
	p = be
	goto p
q:
	if p == 0 {
		ah = -1
		ai = 4095
		aN = *(*int64)(unsafe.Add(a, uint32(j)+24))
		q = f & ai
		r = ah
		F = int32(uint32(f^ah)>>24) & 1
		G = int32(uint32(f)>>12) & ai
		H = j + 4
		V = aN & x
		W = aN
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = p
	w = -1
	goto c
s:
	bi = m.G1
	if bi == 2 {
		goto E
	}
	s = n
	aj = i
	c = y
	I = F
	J = G
	K = q
	L = H
	X = V
	Y = W
F:
	bu = m.G1
	if bu == 2 {
		goto G
	}
	ak = 0
H:
	bB = m.G1
	if bB == 0 {
		goto I
	}
	Q = aj
J:
	bH = m.G1
	aw = 0
	if base.B2i32(bH == aw)|base.B2i32(ak == aw) != 0 {
		goto K
	}
	ax = s
L:
	bK = m.G1
	if bK == 0 {
		ay = ax & 65535
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = 1
	bU = m.G1
	if bU == az {
		aB = q
		aC = r
		aD = F
		aE = G
		aF = H
		aO = V
		aP = W
		aG = az
		goto d
	}
	R = ay
	goto t
E:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 44
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b9 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ca = *(*int64)(unsafe.Add(a, uint32(g)+24))
	br = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+40))
	s = bn
	aj = bt
	c = bp
	I = bo
	J = bq
	K = br
	L = bs
	X = b9
	Y = ca
	goto F
M:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = Q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 44
	ay = 0
	goto f
G:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ak = bA
	goto H
I:
	if c&3 == 0 {
		k = c
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bC == 0 {
		goto N
	}
	t = c + 1
	if t&3 == 0 {
		k = t
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bD == 0 {
		l = t
		goto b
	}
	u = c + 2
	if u&3 == 0 {
		k = u
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bE == 0 {
		l = u
		goto b
	}
	al = 3
	v = c + al
	if v&al == 0 {
		k = v
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bF == 0 {
		l = v
		goto b
	}
	N = c + 4
	if N&3 != 0 {
		l = N
		goto b
	}
	k = N
a:
	am = k - 5
	an = k - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 4
	ap = am + ao
	O = an + ao
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = O
		goto O
	}
	as = ap
	P = O
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 1
	au = as + at
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bG != 0 {
		as = au
		P = P + at
		goto P
	}
	l = au
b:
	av = l - c
Q:
	Q = av
	goto J
N:
	av = 0
	goto Q
K:
	m.StepsLeft = b - 1
	bI = m.Wasi_snapshot_preview1.Path_open(m, s, I, c, Q, J, X, Y, K, L)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto M
	}
	ax = bI
	goto L
u:
	if R == 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
		aA = bW
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = R
	w = r
	goto c
w:
	m.G0 = j + 32
	m.StepsLeft = b
	return w
}
func Fn9736(m *base.Module, l0 int32, l1 int32) int32 {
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
	ba = Fn9729(m, g, i, 18890516, 18890520, ah)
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
	be = *(*int32)(unsafe.Add(a, _consts[77]))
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
	B = 18890516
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
	bB = Fn9729(m, z, A, B, E, am)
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
	bF = Fn9749(m, z, A, B)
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
		bU = *(*int32)(unsafe.Add(a, _consts[78]))
		G = bU
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 44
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
	*(*int32)(unsafe.Add(a, _consts[76])) = 28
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
	ci = Fn9716(m, o, aD, H, I)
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
	*(*int32)(unsafe.Add(a, _consts[76])) = p
	J = p
	goto b
ag:
	m.StepsLeft = b - 1
	cm = Fn9711(m, o, W)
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
	*(*int32)(unsafe.Add(a, _consts[76])) = 2
	goto aj
ar:
	*(*int32)(unsafe.Add(a, _consts[76])) = X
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
