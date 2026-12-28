package p112

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p102"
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
	cn = Fn8580(m, cm)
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
	cG = Fn4738(m, w, K)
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
	cM = Fn4738(m, B, ai)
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
	Fn8594(m, L, 0, 2)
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
	Q = 16948687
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
	ds = Fn7545(m, aE, Q, aD, bs)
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
	dL = Fn8580(m, dK)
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
	d5 = Fn4738(m, y, T)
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
	eb = Fn4738(m, E, aL)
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
	Fn8594(m, X, aS, aS)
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
	cn = Fn8580(m, cm)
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
	cG = Fn4738(m, w, K)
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
	cM = Fn4738(m, B, ai)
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
	Fn8594(m, L, 0, 2)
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
	Q = 16949941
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
	ds = Fn7545(m, aE, Q, aD, bs)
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
	dL = Fn8580(m, dK)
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
	d5 = Fn4738(m, y, T)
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
	eb = Fn4738(m, E, aL)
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
	Fn8594(m, X, aS, aS)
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
	cn = Fn8580(m, cm)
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
	cG = Fn4738(m, w, K)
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
	cM = Fn4738(m, B, ai)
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
	Fn8594(m, L, 0, 2)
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
	Q = 16948687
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
	ds = Fn7545(m, aE, Q, aD, bs)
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
	dL = Fn8580(m, dK)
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
	d5 = Fn4738(m, y, T)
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
	eb = Fn4738(m, E, aL)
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
	Fn8594(m, X, aS, aS)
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
	cn = Fn8580(m, cm)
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
	cG = Fn4738(m, w, K)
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
	cM = Fn4738(m, B, ai)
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
	Fn8594(m, L, 0, 2)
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
	Q = 16950291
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
	ds = Fn7545(m, aE, Q, aD, bs)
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
	dL = Fn8580(m, dK)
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
	d5 = Fn4738(m, y, T)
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
	eb = Fn4738(m, E, aL)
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
	Fn8594(m, X, aS, aS)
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
	cn = Fn8580(m, cm)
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
	cG = Fn4738(m, w, K)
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
	cM = Fn4738(m, B, ai)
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
	Fn8594(m, L, 0, 2)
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
	Q = 16916236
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
	ds = Fn7545(m, aE, Q, aD, bs)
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
	dL = Fn8580(m, dK)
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
	d5 = Fn4738(m, y, T)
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
	eb = Fn4738(m, E, aL)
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
	Fn8594(m, X, aS, aS)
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
	cn = Fn8580(m, cm)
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
	cG = Fn4738(m, w, K)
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
	cM = Fn4738(m, B, ai)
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
	Fn8594(m, L, 0, 2)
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
	Q = 16948687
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
	ds = Fn7545(m, aE, Q, aD, bs)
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
	dL = Fn8580(m, dK)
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
	d5 = Fn4738(m, y, T)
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
	eb = Fn4738(m, E, aL)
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
	Fn8594(m, X, aS, aS)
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
	a3 = Fn8618(m, l, 43, ae, C)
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
	a9 = Fn7932(m, 16783926, 3)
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
	be = Fn8618(m, e, E, aj, j)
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
	bl = Fn8618(m, c, s, aq, F)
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
	bq = Fn8618(m, e, 37, as, d)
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
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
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
	ci = Fn4014(m, P, 18088032)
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
	co = Fn7967(m, a6, Q, A+12)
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
	cF = *(*int32)(unsafe.Add(a, _consts[4]))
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
	c2 = Fn4014(m, e, 18088032)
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
	c7 = Fn7970(m, h, C)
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
	da = Fn7962(m, 0)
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
	df = Fn7968(m, V, C, g)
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
	Fn4095(m, G)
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
	dP = Fn5919(m, ae, ag)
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
	dU = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = dU
	aj = i + 16
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3986(m, ai, 16976058, aj)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = dZ
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3986(m, ak, 16976111, s)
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
	if E == 17217000 {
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
	Fn4012(m, D, 17217000)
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
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16864761
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16908527
	*(*int32)(unsafe.Add(a, uint32(o))) = 16789877
	P = o
	goto ak
al:
	m.StepsLeft = b - 1
	bv = Fn9802(m, 18692752, 17010676, P)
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
	Fn4013(m, c, 16825936)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	J = b4
	goto F
G:
	m.StepsLeft = b - 1
	Fn3986(m, J, 16789726, 0)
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
	ca = *(*int32)(unsafe.Add(a, _consts[6]))
	V = ca
	goto L
M:
	m.StepsLeft = b - 1
	Fn3986(m, V, 16819530, h)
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
func Fn1426(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bn, bo, bp, bq, br, q, bs, bt, bu, bv, e, c, k, ar, bw int32
	var bx, by, bz, bA, bB, bC, d, bD, r, bE, as, bF, s, bG, at, S int32
	var bH, bI, bJ, bK, bL, t, bM, bN, bO, bP, T, u, au, av, bQ, bR int32
	var bS, bT, bU, bV, bW, aw, bX, bY, U, ax, V, W, bZ, ay, az, b0 int32
	var b1, aA, b2, b3, b4, b5, b6, b7, b8, v, b9, ca, cb, aB, cc, X int32
	var cd, aC, ce, cf, w, cg, Y, ch, ci, cj, ck, cl, x, cm, cn, co int32
	var cp, Z, y, aD, aE, cq, cr, cs, ct, cu, cv, cw, aF, cx, cy, aa int32
	var aG, ab, ac, cz, aH, aI, cA, cB, aJ, cC, cD, cE, cF, cG, cH, cI int32
	var z, cJ, cK, cL, aK, aL, cM, A, cN, cO, n, cP, ad, cQ, cR, cS int32
	var cT, cU, B, cV, cW, cX, cY, ae, C, aM, aN, cZ, c0, c1, c2, c3 int32
	var c4, c5, aO, c6, c7, af, aP, ag, ah, c8, aQ, aR, c9, da, aS, db int32
	var dc, dd, de, df, dg, dh, D, di, dj, dk, aT, dl, E, dm, dn, F int32
	var G, do, aU, ai, aj, dp, dq, ak, dr, ds, H, dt, du, dv, i, dw int32
	var I, dx, J, dy, dz, dA, dB, dC, dD, dE, dF, dG, K, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, aV, aW, dP, dQ, aX, dR, dS, dT, dU, dV, dW int32
	var aY, dX, dY, dZ, d0, d1, aZ, d2, a0, p, d3, al, d4, am, a1, a2 int32
	var a3, an, d5, d6, L, d7, d8, d9, j, ea, o, eb, a4, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, N, el, em, en, eo, ep, eq, er, es, a5 int32
	var a6, et, eu, a7, ev, ew, ex, ey, ez, eA, a8, eB, eC, eD, eE, eF int32
	var a9, eG, ba, O, eH, bb, ao, bc, bd, eI, eJ, P, eK, eL, eM, l int32
	var eN, be, eO, eP, eQ, eR, eS, eT, eU, eV, eW, Q, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, bf, bg, e5, e6, bh, e7, e8, e9, fa, fb, fc, bi int32
	var fd, fe, ff, fg, fh, bj, fi, bk, ap, fj, bl, bm, f, g, h, fk int32
	var fl, fm, fn, fo, fp, R, fq, fr, fs int32
	aq = 0
	bn = m.G1
	if bn == 2 {
		goto j
	}
	e = l0
	c = l1
	k = l2
	ar = aq
k:
	bw = m.G1
	if bw == 2 {
		goto l
	}
	d = aq
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	r = ar
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	s = r
q:
	bG = m.G1
	at = 0
	if base.B2i32(bG == at)|base.B2i32(d == at) != 0 {
		goto r
	}
	X = s
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	w = X
u:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	A = w
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	n = A
y:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	E = c
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	F = E
	G = n
b:
	do = m.G1
	if do != 0 {
		goto C
	}
	aU = 18697608
D:
	ai = G
	aj = aU
E:
	dp = m.G1
	if dp == 0 {
		goto F
	}
	ak = aj
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	H = ak
I:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	i = H
K:
	dw = m.G1
	if dw != 0 {
		goto L
	}
	I = base.B2i32(i == 2)
M:
	dx = m.G1
	if dx == 0 {
		goto N
	}
	J = I
O:
	dy = m.G1
	if dy|J != 0 {
		goto P
	}
	p = i >> 1
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	a1 = p
	a2 = J
S:
	a3 = a1
	an = a2
T:
	d5 = m.G1
	if d5 == 0 {
		goto U
	}
	L = a3
V:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	j = L
X:
	ea = m.G1
	if ea != 0 {
		goto Y
	}
	o = base.B2i32(j == 2)
Z:
	eb = m.G1
	if eb != 0 {
		goto aa
	}
	if o != 0 {
		bd = j
		goto ab
	}
	a4 = base.B2i32(j&1 == 0)
ac:
	ec = m.G1
	if a4|ec != 0 {
		goto ad
	}
	O = j >> 1
ae:
	eH = m.G1
	if eH == 0 {
		goto af
	}
	bc = O
ag:
	bd = bc
ab:
	eI = m.G1
	if eI == 0 {
		goto ah
	}
	P = bd
ai:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	l = P
ak:
	eN = m.G1
	if eN != 0 {
		goto al
	}
	if l == 2 {
		goto c
	}
	be = base.B2i32(l&1 == 0)
am:
	eO = m.G1
	if be|eO != 0 {
		goto an
	}
	ap = l >> 1
ao:
	fj = m.G1
	if fj == 0 {
		goto ap
	}
c:
	m.StepsLeft = b
	return
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bs
	c = bv
	k = bt
	ar = bu
	goto k
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = h
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = g
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	m.StepsLeft = b
	return
l:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	d = bC
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c
	r = base.B2i32(c != 2)
	goto o
p:
	if r != 0 {
		bF = *(*int32)(unsafe.Add(a, _consts[10]))
		s = bF
		goto q
	}
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = as
	F = as
	G = r
	goto b
r:
	S = 0
	bH = m.G1
	if bH == 2 {
		goto aq
	}
	T = c
	u = s
	au = S
	av = S
ar:
	bQ = m.G1
	if bQ == 2 {
		goto as
	}
	aw = S
at:
	bX = m.G1
	if bX == 0 {
		goto au
	}
	V = au
	W = av
av:
	bZ = m.G1
	ay = 0
	if base.B2i32(bZ == ay)|base.B2i32(aw == ay) != 0 {
		goto aw
	}
	aA = u
ax:
	b2 = m.G1
	if b2 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cc = m.G1
	if cc == 1 {
		f = c
		g = s
		h = 0
		goto a
	}
	X = aB
	goto s
aq:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	T = bM
	u = bN
	au = bP
	av = bO
	goto ar
az:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = az
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = V
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aB = 0
	goto d
as:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aw = bW
	goto at
au:
	bY = m.G0
	U = bY - 16
	m.G0 = U
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ax
	V = ax
	W = U
	goto av
aw:
	az = 0
	m.StepsLeft = b - 1
	b0 = Fn8628(m, V, T, u, az)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto az
	}
	aA = b0
	goto ax
ay:
	m.G0 = W + 16
	aB = aA
	goto d
t:
	if X != 0 {
		goto aA
	}
	aC = 18697592
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, _consts[11]))
	w = cf
	goto u
aA:
	aC = 18697600
	goto aB
v:
	Y = 0
	ch = m.G1
	if ch == 2 {
		goto aC
	}
	Z = c
	y = w
	aD = Y
	aE = Y
aD:
	cq = m.G1
	if cq == 2 {
		goto aE
	}
	aF = Y
aF:
	cx = m.G1
	if cx == 0 {
		goto aG
	}
	ab = aD
	ac = aE
aH:
	cz = m.G1
	aH = 0
	if base.B2i32(cz == aH)|base.B2i32(aF == aH) != 0 {
		goto aI
	}
	aJ = y
aJ:
	cC = m.G1
	if cC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = 1
	cM = m.G1
	if cM == aL {
		f = c
		g = w
		h = aL
		goto a
	}
	A = aK
	goto w
aC:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	co = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Z = cm
	y = cn
	aD = cp
	aE = co
	goto aD
aL:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ab
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aK = 0
	goto e
aE:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aF = cw
	goto aF
aG:
	cy = m.G0
	aa = cy - 16
	m.G0 = aa
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aG
	ab = aG
	ac = aa
	goto aH
aI:
	aI = 0
	m.StepsLeft = b - 1
	cA = Fn8628(m, ab, Z, y, aI)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aL
	}
	aJ = cA
	goto aJ
aK:
	m.G0 = ac + 16
	aK = aJ
	goto e
x:
	if A != 0 {
		F = c
		G = A
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, _consts[12]))
	n = cO
	goto y
z:
	ad = 0
	cQ = m.G1
	if cQ == 2 {
		goto aM
	}
	ae = c
	C = n
	aM = ad
	aN = ad
aN:
	cZ = m.G1
	if cZ == 2 {
		goto aO
	}
	aO = ad
aP:
	c6 = m.G1
	if c6 == 0 {
		goto aQ
	}
	ag = aM
	ah = aN
aR:
	c8 = m.G1
	aQ = 0
	if base.B2i32(c8 == aQ)|base.B2i32(aO == aQ) != 0 {
		goto aS
	}
	aS = C
aT:
	db = m.G1
	if db == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		f = c
		g = n
		h = 2
		goto a
	}
	E = aT
	goto A
aM:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(B)))
	cW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ae = cV
	C = cW
	aM = cY
	aN = cX
	goto aN
aV:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aR
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	aT = 0
	goto f
aO:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aO = c5
	goto aP
aQ:
	c7 = m.G0
	af = c7 - 16
	m.G0 = af
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aP
	ag = aP
	ah = af
	goto aR
aS:
	aR = 0
	m.StepsLeft = b - 1
	c9 = Fn8628(m, ag, ae, C, aR)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aV
	}
	aS = c9
	goto aT
aU:
	m.G0 = ah + 16
	aT = aS
	goto f
B:
	dn = base.B2i32(E == 0)
	if E == 0 {
		F = dn
		G = n
		goto b
	}
	ai = n
	aj = 18697616
	goto E
C:
	aU = F
	goto D
F:
	dq = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = dq
	ak = base.B2i32(k == 2)
	goto G
H:
	if ak != 0 {
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, _consts[8]))
	H = ds
	goto I
J:
	m.StepsLeft = b - 1
	du = Fn4753(m, k, H)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = H
		g = ai
		h = 3
		goto a
	}
	i = du
	goto K
L:
	I = ai
	goto M
N:
	if I != 0 {
		a3 = i
		an = I
		goto T
	}
	J = base.B2i32(i&1 == 0)
	goto O
P:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 4) != 0 {
		goto aW
	}
	a0 = i
aX:
	p = a0
	goto Q
aW:
	dA = m.G1
	if dA == 2 {
		goto aY
	}
	K = i
aZ:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto a0
	}
	aV = 0
a1:
	if base.B2i32(dH == 0)|base.B2i32(aV == 0) != 0 {
		goto a2
	}
	aX = K
a3:
	dR = m.G1
	if dR == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d2 = m.G1
	if d2 == 1 {
		f = i
		g = J
		h = 4
		goto a
	}
	a0 = aZ
	goto aX
aY:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	K = dG
	goto aZ
a5:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aW
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + aY
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = K
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + aY
	aZ = 0
	goto g
a0:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aV = dO
	goto a1
a2:
	aW = 0
	m.StepsLeft = b - 1
	dP = Fn5919(m, K, aW)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a5
	}
	aX = dP
	goto a3
a4:
	aZ = aX
	goto g
R:
	al = 256
	d4 = base.B2i32(uint32(al) < uint32(p))
	if uint32(al) < uint32(p) {
		goto a6
	}
	am = al
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = am
	a1 = am
	a2 = d4
	goto S
a6:
	am = p
	goto a7
U:
	d6 = *(*int32)(unsafe.Add(a, _consts[9]))
	L = d6
	goto V
W:
	m.StepsLeft = b - 1
	d8 = Fn4753(m, k, L)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = L
		g = an
		h = 5
		goto a
	}
	j = d8
	goto X
Y:
	o = an
	goto Z
aa:
	a4 = o
	goto ac
ad:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 6) != 0 {
		goto a8
	}
	ba = j
a9:
	O = ba
	goto ae
a8:
	ee = m.G1
	if ee == 2 {
		goto ba
	}
	N = j
bb:
	el = m.G1
	em = m.G1
	if em == 2 {
		goto bc
	}
	a5 = 0
bd:
	if base.B2i32(el == 0)|base.B2i32(a5 == 0) != 0 {
		goto be
	}
	a7 = N
bf:
	ev = m.G1
	if ev == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eG = m.G1
	if eG == 1 {
		f = j
		g = o
		h = 6
		goto a
	}
	ba = a9
	goto a9
ba:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	N = ek
	goto bb
bh:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a6
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + a8
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = N
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + a8
	a9 = 0
	goto h
bc:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	a5 = es
	goto bd
be:
	a6 = 0
	m.StepsLeft = b - 1
	et = Fn5919(m, N, a6)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto bh
	}
	a7 = et
	goto bf
bg:
	a9 = a7
	goto h
af:
	bb = 256
	if uint32(O) <= uint32(bb) {
		goto bi
	}
	ao = O
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ao
	bc = ao
	goto ag
bi:
	ao = bb
	goto bj
ah:
	eJ = *(*int32)(unsafe.Add(a, _consts[13]))
	P = eJ
	goto ai
aj:
	m.StepsLeft = b - 1
	eL = Fn4753(m, k, P)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = P
		g = o
		h = 7
		goto a
	}
	l = eL
	goto ak
al:
	be = k
	goto am
an:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 8) != 0 {
		goto bk
	}
	bk = l
bl:
	ap = bk
	goto ao
bk:
	eQ = m.G1
	if eQ == 2 {
		goto bm
	}
	Q = l
bn:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto bo
	}
	bf = 0
bp:
	if base.B2i32(eX == 0)|base.B2i32(bf == 0) != 0 {
		goto bq
	}
	bh = Q
br:
	e7 = m.G1
	if e7 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fi = m.G1
	if fi == 1 {
		f = l
		g = o
		h = 8
		goto a
	}
	bk = bj
	goto bl
bm:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	Q = eW
	goto bn
bt:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bg
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + bi
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = Q
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + bi
	bj = 0
	goto i
bo:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bf = e4
	goto bp
bq:
	bg = 0
	m.StepsLeft = b - 1
	e5 = Fn5919(m, Q, bg)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bt
	}
	bh = e5
	goto br
bs:
	bj = bh
	goto i
ap:
	bl = 1024
	if uint32(ap) <= uint32(bl) {
		goto bu
	}
	bm = ap
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = bm
	goto c
bu:
	bm = bl
	goto bv
}
func Fn1600(m *base.Module, l0 int32, l1 int32) int32 {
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
	if J == 17923876 {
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
	Fn4012(m, f, 17923876)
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
	ck = Fn6087(m, h, 5, 16860535, 3377)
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
	cp = Fn7607(m, N, B)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	cs = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cs != 0 {
		al = a0
		goto av
	}
	P = a0
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3986(m, P, 16867793, 0)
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
	Fn3986(m, al, 16831799, 0)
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
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[15]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[15]))))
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
	be = 17928846
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(av)+15)))
	if cR != 0 {
		C = be
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(av)))
	if cS == 18683916 {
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[16]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(T+k))))
	if as == ba {
		goto aG
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[15]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[15]))))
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
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	dd = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	aA = bh
	W = base.B2i32(dd == 1)
	goto aP
aQ:
	if W != 0 {
		E = ax
		goto aV
	}
	df = *(*int32)(unsafe.Add(a, _consts[14]))
	X = df
	goto aR
aS:
	bj = 0
	m.StepsLeft = b - 1
	Fn3986(m, X, 16845397, bj)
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
	dl = Fn9833(m, E)
	a = m.M
	b = m.StepsLeft
	aB = dk
	aC = dl
	goto aX
aY:
	m.StepsLeft = b - 1
	dn = Fn7520(m, aB, E, aC, aA)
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
	Fn4013(m, n, 16873549)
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
	Z = 16839077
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
	dU = Fn7540(m, Z)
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
	dX = Fn8428(m, aa)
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
	Fn3986(m, aK, 16873437, 0)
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
func Fn1638(m *base.Module, l0 int32) int32 {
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
	aN = base.B2i32(E == 17923944)
	if E == 17923944 {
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
	Fn4012(m, N, 17923944)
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
	cf = *(*int32)(unsafe.Add(a, _consts[18]))
	al = cf
	goto au
av:
	m.StepsLeft = b - 1
	ch = Fn3056(m, al, P)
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
	cC = *(*int32)(unsafe.Add(a, _consts[17]))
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
	cU = Fn9833(m, G)
	a = m.M
	b = m.StepsLeft
	at = cU
	goto aH
aI:
	m.StepsLeft = b - 1
	cW = Fn7674(m, G, at, as)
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
	da = Fn3070(m, p, T)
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
	de = Fn6070(m, p)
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
	Fn4013(m, z, 16793025)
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
	aa = 16839077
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
	dA = Fn7540(m, aa)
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
	dD = Fn8428(m, ab)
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
	Fn3986(m, ac, 16873466, 0)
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
	ad = 16839077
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
	ea = Fn7540(m, ad)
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
	ed = Fn8428(m, ae)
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
	Fn3986(m, aJ, 16792079, 0)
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
func Fn1640(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a7, a8, a9, ba, bb, A, bc, bd, be, bf, c, as, q, r, bg int32
	var bh, bi, bj, bk, bl, bm, d, bn, o, bo, bp, at, au, s, W, e int32
	var bq, B, X, Y, br, av, bs, bt, k, bu, aw, bv, C, bw, bx, D int32
	var ax, E, F, by, bz, bA, bB, bC, bD, Z, bE, bF, bG, ay, az, t int32
	var bH, bI, bJ, bK, bL, bM, bN, aA, bO, aB, u, aa, bP, aC, ab, bQ int32
	var aD, bR, bS, aE, ac, bT, bU, bV, bW, bX, bY, bZ, ad, b0, b1, b2 int32
	var aF, aG, b3, l, b4, G, b5, b6, b7, b8, b9, H, ca, cb, cc, cd int32
	var ae, aH, aI, af, ce, cf, cg, ch, ci, cj, ck, ag, cl, aJ, cm, ah int32
	var I, cn, co, J, cp, aK, aL, cq, cr, v, cs, ct, cu, ai, aj, cv int32
	var cw, aM, cx, aN, cy, aO, aP, aQ, aR, cz, cA, cB, cC, cD, cE, K int32
	var cF, cG, cH, aS, cI, w, cJ, cK, cL, L, cM, cN, cO, p, x, y int32
	var z, cP, cQ, cR, ak, N, O, P, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var Q, c0, c1, c2, c3, c4, c5, c6, al, c7, aT, c8, c9, R, da, db int32
	var aU, dc, aV, dd, aW, aX, de, df, dg, dh, di, aY, dj, dk, dl, dm int32
	var dn, aZ, do, S, dp, dq, dr, am, an, ao, ap, ds, dt, du, dv, dw int32
	var dx, dy, dz, T, dA, dB, dC, dD, dE, dF, dG, aq, dH, a0, dI, dJ int32
	var U, dK, dL, a1, dM, a2, dN, a3, a4, dO, dP, dQ, dR, dS, a5, dT int32
	var dU, dV, dW, dX, a6, dY, ar, dZ, d0, d1, f, g, h, i, j, d2 int32
	var d3, d4, d5, d6, d7, V, d8, d9, ea int32
	n = 0
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	c = l0
	as = n
	q = n
	r = n
l:
	bg = m.G1
	if bg == 2 {
		goto m
	}
	d = n
n:
	bn = m.G1
	if bn != 0 {
		goto o
	}
	o = base.B2i32(c == 0)
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	s = o
	W = q
	e = r
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	Y = W
t:
	br = m.G1
	av = 0
	if base.B2i32(br == av)|base.B2i32(d == av) != 0 {
		goto u
	}
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	k = Y
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	E = c
	F = s
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	l = E
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	w = F
D:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	L = k
F:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	p = l
	x = w
	y = L
	z = e
b:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	cR = m.G1
	if cR == 0 {
		goto L
	}
	ak = p
	N = x
	O = y
	P = z
M:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
	S = ak
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 7) != 0 {
		goto P
	}
Q:
	dr = m.G1
	if dr == 0 {
		goto R
	}
	am = S
	an = N
	ao = O
	ap = P
S:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 8) != 0 {
		goto T
	}
	ar = am
U:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 9) != 0 {
		goto V
	}
W:
	d1 = m.G1
	if d1 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	be = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = bc
	as = bf
	q = bd
	r = be
	goto l
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = j
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	m.StepsLeft = b
	return 0
m:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	d = bm
	goto n
o:
	o = as
	goto p
q:
	if o != 0 {
		p = c
		x = o
		y = q
		z = r
		goto b
	}
	if c&3 != 0 {
		p = c
		x = o
		y = q
		z = r
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&31 != 12 {
		p = c
		x = o
		y = q
		z = r
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = at & -2
	s = au
	W = au
	e = at
	goto r
s:
	B = W
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17923944 {
		k = B
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if X != 0 {
		B = X
		goto Y
	}
	Y = X
	goto t
u:
	m.StepsLeft = b - 1
	Fn4012(m, s, 17923944)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		f = c
		g = s
		h = Y
		i = e
		j = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aw = c + 20
	if e&1 == 0 {
		goto Z
	}
	C = aw
aa:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+52)))
	if bx&2 != 0 {
		ak = C
		N = s
		O = k
		P = e
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = base.B2i32(D == 0)
	if D == 0 {
		am = D
		an = ax
		ao = k
		ap = e
		goto S
	}
	E = D
	F = ax
	goto z
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	C = bv
	goto aa
A:
	bz = m.G1
	if bz == 2 {
		goto ab
	}
	ay = n
	az = n
	t = E
ac:
	bH = m.G1
	if bH == 2 {
		goto ad
	}
	aA = 0
ae:
	bO = m.G1
	if bO == 0 {
		goto af
	}
	u = ay
	aa = az
ag:
	bP = m.G1
	if bP == 0 {
		goto ah
	}
	ab = aa
ai:
	bQ = m.G1
	aD = 0
	if base.B2i32(bQ == aD)|base.B2i32(aA == aD) != 0 {
		goto aj
	}
	aE = u
ak:
	ac = aE
c:
	bT = m.G1
	if bT == 0 {
		aF = ac
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aG = 1
	b3 = m.G1
	if b3 == aG {
		f = E
		g = F
		h = k
		i = e
		j = aG
		goto a
	}
	l = aF
	goto B
ab:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	bF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ay = bG
	az = bF
	t = bE
	goto ac
al:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = t
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = u
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aF = 0
	goto d
ad:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aA = bN
	goto ae
af:
	aB = 0
	u = aB
	aa = base.B2i32(t == aB)
	goto ag
ah:
	if aa != 0 {
		ac = u
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)+200))
	if aC == 0 {
		ac = u
		goto c
	}
	ab = aC
	goto ai
aj:
	m.StepsLeft = b - 1
	bR = Fn1825(m, t, ab)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto al
	}
	aE = bR
	goto ak
C:
	G = 0
	b5 = m.G1
	if b5 == 2 {
		goto am
	}
	ae = l
	aH = G
	aI = G
	af = G
an:
	ce = m.G1
	if ce == 2 {
		goto ao
	}
	ag = G
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	ah = aH
	I = aI
ar:
	cn = m.G1
	if cn == 0 {
		goto as
	}
	J = ae
at:
	cp = m.G1
	aK = 0
	if base.B2i32(cp == aK)|base.B2i32(ag == aK) != 0 {
		goto au
	}
av:
	cr = m.G1
	if cr == 0 {
		goto aw
	}
	v = J
ax:
	cs = m.G1
	if cs == 0 {
		goto ay
	}
	ai = I
	aj = af
az:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(ag == 1) != 0 {
		goto aA
	}
	aN = v
aB:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cI = m.G1
	if cI == 1 {
		f = l
		g = F
		h = k
		i = e
		j = 2
		goto a
	}
	w = aS
	goto D
am:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(H)))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ae = ca
	aH = cd
	aI = cb
	af = cc
	goto an
f:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aR
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	aS = 0
	goto e
ao:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ag = ck
	goto ap
aq:
	aJ = *(*int32)(unsafe.Add(a, _consts[17]))
	cm = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	ah = aJ
	I = base.B2i32(cm == 1)
	goto ar
as:
	if I != 0 {
		v = ae
		goto ax
	}
	co = *(*int32)(unsafe.Add(a, _consts[14]))
	J = co
	goto at
au:
	aL = 0
	m.StepsLeft = b - 1
	Fn3986(m, J, 16845397, aL)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aO = J
		aP = I
		aQ = af
		aR = aL
		goto f
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	cu = Fn9833(m, v)
	a = m.M
	b = m.StepsLeft
	ai = ct
	aj = cu
	goto az
aA:
	m.StepsLeft = b - 1
	cw = Fn7520(m, ai, v, aj, ah)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cx = m.G1
	if cx == aM {
		aO = v
		aP = ai
		aQ = aj
		aR = aM
		goto f
	}
	aN = cw
	goto aB
aC:
	aS = aN
	goto e
E:
	m.StepsLeft = b - 1
	cK = Fn6070(m, w)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		f = l
		g = w
		h = k
		i = e
		j = 3
		goto a
	}
	L = cK
	goto F
G:
	m.StepsLeft = b - 1
	Fn1664(m, l)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		f = l
		g = w
		h = L
		i = e
		j = 4
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return L
J:
	m.StepsLeft = b - 1
	Fn4013(m, p, 16793025)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		f = p
		g = x
		h = y
		i = z
		j = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cT = m.G1
	if cT == 2 {
		goto aD
	}
	Q = 16839077
aE:
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	al = 0
aG:
	c7 = m.G1
	aT = 0
	if base.B2i32(c7 == aT)|base.B2i32(al == aT) != 0 {
		goto aH
	}
	R = Q
aI:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(al == 1) != 0 {
		goto aJ
	}
	aV = R
aK:
	dd = m.G1
	if dd == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		f = ak
		g = N
		h = O
		i = P
		j = 6
		goto a
	}
	S = aZ
	goto O
aD:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	Q = cZ
	goto aE
h:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aX
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + aY
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aW
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + aY
	aZ = 0
	goto g
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	al = c6
	goto aG
aH:
	m.StepsLeft = b - 1
	c8 = Fn7540(m, Q)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aW = Q
		aX = 0
		goto h
	}
	R = c8
	goto aI
aJ:
	m.StepsLeft = b - 1
	db = Fn8428(m, R)
	a = m.M
	b = m.StepsLeft
	aU = 1
	dc = m.G1
	if dc == aU {
		aW = R
		aX = aU
		goto h
	}
	aV = db
	goto aK
aL:
	aZ = aV
	goto g
P:
	m.StepsLeft = b - 1
	Fn3986(m, S, 16873466, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		f = S
		g = N
		h = O
		i = P
		j = 7
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dt = m.G1
	if dt == 2 {
		goto aM
	}
	T = 16839077
aN:
	dA = m.G1
	if dA == 2 {
		goto aO
	}
	aq = 0
aP:
	dH = m.G1
	a0 = 0
	if base.B2i32(dH == a0)|base.B2i32(aq == a0) != 0 {
		goto aQ
	}
	U = T
aR:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(aq == 1) != 0 {
		goto aS
	}
	a2 = U
aT:
	dN = m.G1
	if dN == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dY = m.G1
	if dY == 1 {
		f = am
		g = an
		h = ao
		i = ap
		j = 8
		goto a
	}
	ar = a6
	goto U
aM:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	T = dz
	goto aN
j:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = a4
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + a5
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = a3
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + a5
	a6 = 0
	goto i
aO:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aq = dG
	goto aP
aQ:
	m.StepsLeft = b - 1
	dI = Fn7540(m, T)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		a3 = T
		a4 = 0
		goto j
	}
	U = dI
	goto aR
aS:
	m.StepsLeft = b - 1
	dL = Fn8428(m, U)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dM = m.G1
	if dM == a1 {
		a3 = U
		a4 = a1
		goto j
	}
	a2 = dL
	goto aT
aU:
	a6 = a2
	goto i
V:
	m.StepsLeft = b - 1
	Fn3986(m, ar, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		f = ar
		g = an
		h = ao
		i = ap
		j = 9
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1658(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aq, ar, as, at, au, h, av, aw, ax, ay, az, aA, b, d, H int32
	var P, I, J, aB, aC, aD, aE, aF, aG, aH, f, aI, aJ, v, aK, Q int32
	var R, S, T, g, i, aL, U, w, e, aM, x, aN, aO, aP, V, aQ int32
	var W, X, Y, y, aR, Z, aS, aT, K, aU, aV, z, aW, aX, A, aY int32
	var aZ, aa, a0, L, a1, a2, a3, a4, a5, ab, ac, ad, a6, a7, B, a8 int32
	var a9, j, ba, ae, C, af, ag, ah, ai, aj, D, t, u, E, bb, bc int32
	var bd, be, bf, bg, bh, bi, ak, al, bj, bk, bl, bm, bn, F, bo, bp int32
	var G, bq, br, bs, N, bt, bu, bv, bw, bx, am, an, ao, ap, by, bz int32
	var O, bA, bB, k, l, n, o, p, q, bC, bD, bE, bF, bG, bH, r int32
	var bI, bJ, bK int32
	_, _, _, _ = a2, a4, bu, bw
	s = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	b = l0
	d = l1
	H = s
	P = s
	I = s
	J = s
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	f = s
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	v = P
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	Q = I
	R = J
n:
	S = H
	T = v
	g = Q
	i = R
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aL = m.G1
	if aL == 0 {
		goto p
	}
	w = S
	e = T
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	x = w
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	y = x
u:
	aR = m.G1
	Z = 0
	if base.B2i32(aR == Z)|base.B2i32(f == Z) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		j = y
		goto b
	}
	K = y
c:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	z = K
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	A = z
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	L = A
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	ac = L
E:
	ad = ac
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	B = ad
H:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	j = B
b:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	ah = e
	ai = g
	aj = i
L:
	D = j
	t = ah
	u = ai
	E = aj
M:
	bb = m.G1
	bc = m.G1
	if bc != 0 {
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bd) <= uint32(d) {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(be) <= uint32(d) {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(d) < uint32(bg) {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	m.StepsLeft = c
	return
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = av
	d = aA
	H = aw
	P = ax
	I = ay
	J = az
	goto h
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 24
	m.StepsLeft = c
	return
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	f = aH
	goto j
e:
	m.StepsLeft = c
	return
k:
	if d == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	v = base.B2i32(aJ <= 0)
	goto l
m:
	if v != 0 {
		D = H
		t = v
		u = I
		E = J
		goto M
	}
	Q = d + 4
	R = 0
	goto n
p:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	w = base.B2i32(U == 0)
	e = U
	goto q
r:
	if w != 0 {
		j = w
		goto b
	}
	x = base.B2i32(b == 0)
	goto s
t:
	if x != 0 {
		K = x
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aO) <= uint32(e) {
		goto P
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aP) <= uint32(e) {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(aQ)) {
		W = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = W
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		j = W
		goto b
	}
P:
	X = *(*int32)(unsafe.Add(a, uint32(b)+552))
	Y = base.B2i32(X == 0)
	if X == 0 {
		K = Y
		goto c
	}
	y = Y
	goto u
Q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	j = V
	goto b
v:
	m.StepsLeft = c - 1
	Fn1656(m, b, e)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		k = b
		l = y
		n = e
		o = g
		p = i
		q = 0
		goto a
	}
	goto w
x:
	aV = *(*int32)(unsafe.Add(a, _consts[19]))
	z = base.B2i32(aV == 0)
	goto y
z:
	if z != 0 {
		ad = z
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, _consts[20]))
	A = aX
	goto A
B:
	m.StepsLeft = c - 1
	aZ = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	aa = 1
	a0 = m.G1
	if a0 == aa {
		k = b
		l = A
		n = e
		o = g
		p = i
		q = aa
		goto a
	}
	L = aZ
	goto C
D:
	a2 = 18697960
	a3 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = a3 - L
	a4 = 18697996
	a5 = *(*int32)(unsafe.Add(a, _consts[22]))
	ab = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ab
	ac = ab
	goto E
G:
	a7 = *(*int32)(unsafe.Add(a, _consts[23]))
	B = a7
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		k = b
		l = B
		n = e
		o = g
		p = i
		q = 2
		goto a
	}
	goto J
K:
	ae = g + 4
	C = i + 1
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = base.B2i32(C < af)
	if C < af {
		S = j
		T = ag
		g = ae
		i = C
		goto o
	}
	ah = ag
	ai = ae
	aj = C
	goto L
N:
	ak = t
R:
	if ak != 0 {
		goto S
	}
	al = 1
T:
	if al != 0 {
		goto U
	}
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	F = b
X:
	bo = m.G1
	if bo == 0 {
		goto Y
	}
	G = F
Z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	N = u
ab:
	bt = m.G1
	if bt == 0 {
		goto ac
	}
	an = G
ad:
	ao = an
	ap = N
ae:
	by = m.G1
	if by == 0 {
		goto af
	}
	O = ao
ag:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
f:
	goto e
d:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ak = base.B2i32(bi == 0)
	goto R
O:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	m.StepsLeft = c
	return
S:
	al = bb
	goto T
U:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 3) != 0 {
		goto ai
	}
aj:
	bl = m.G1
	if bl == 0 {
		goto ak
	}
	goto V
ai:
	m.StepsLeft = c - 1
	Fn1656(m, b, d)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		k = b
		l = D
		n = t
		o = u
		p = E
		q = 3
		goto a
	}
	goto aj
ak:
	m.StepsLeft = c
	return
W:
	bn = *(*int32)(unsafe.Add(a, _consts[19]))
	F = base.B2i32(bn == 0)
	goto X
Y:
	if F != 0 {
		ao = F
		ap = u
		goto ae
	}
	bp = *(*int32)(unsafe.Add(a, _consts[20]))
	G = bp
	goto Z
aa:
	m.StepsLeft = c - 1
	br = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = G
		l = D
		n = t
		o = u
		p = E
		q = 4
		goto a
	}
	N = br
	goto ab
ac:
	bu = 18697960
	bv = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bv - N
	bw = 18697996
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
	am = bx - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = am
	an = am
	goto ad
af:
	bz = *(*int32)(unsafe.Add(a, _consts[23]))
	O = bz
	goto ag
ah:
	m.StepsLeft = c - 1
	m.T0[O].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		k = O
		l = D
		n = t
		o = ap
		p = E
		q = 5
		goto a
	}
	goto f
	goto f
}
func Fn1742(m *base.Module, l0 int32) int32 {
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
	aI = Fn1746(m, l)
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
	aQ = Fn1747(m, l)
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
	aU = Fn1748(m, l)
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
	bw = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[25]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1146
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1147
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
func Fn1818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ag, ah, ai, aj, ak, p, al, am, an, ao, ap, q, H, P, x int32
	var I, aq, ar, as, at, au, av, aw, e, ax, ay, Q, c, az, J, R int32
	var S, r, s, y, aA, T, U, aB, aC, aD, V, aE, aF, l, K, d int32
	var aG, aH, z, aI, n, o, aJ, aK, aL, aM, aN, aO, aP, A, aQ, aR int32
	var aS, B, aT, aU, aV, f, C, W, aW, aX, D, aY, X, E, aZ, a0 int32
	var a1, t, a2, a3, F, Y, L, a4, a5, a6, a7, N, u, a8, Z, aa int32
	var O, a9, ba, bb, bc, ab, ac, ad, bd, ae, be, af, G, bf, g, h int32
	var i, j, k, bg, bh, bi, bj, bk, bl, v, bm, bn, bo int32
	var bp int64
	w = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	q = l0
	H = l1
	P = w
	x = w
	I = w
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	e = w
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	c = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = q
	s = H
	y = I
k:
	aA = m.G1
	T = 0
	if base.B2i32(aA == T)|base.B2i32(e == T) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
o:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
q:
	aF = m.G1
	if aF == 0 {
		G = s
		goto c
	}
	l = r
	K = s
	d = y
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	z = x
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	n = K
	o = z
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
z:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	A = l
D:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	B = A
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	aV = m.G1
	if aV == 0 {
		G = n
		goto c
	}
	f = B
	C = n
	W = o
K:
	aW = m.G1
	if aW == 0 {
		goto L
	}
	D = W
M:
	aY = m.G1
	if aY == 0 {
		goto N
	}
	E = C
O:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	a1 = m.G1
	if a1 == 0 {
		G = E
		goto c
	}
	t = E
R:
	a2 = m.G1
	if a2 == 0 {
		goto S
	}
	N = t
	u = D
T:
	a8 = m.G1
	if a8|N == 0 {
		goto U
	}
	O = N
V:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
X:
	bb = m.G1
	if bb == 0 {
		goto Y
	}
	ab = d
Z:
	ac = O
	ad = ab
aa:
	bd = m.G1
	if bd == 0 {
		goto ab
	}
	af = ac
ac:
	G = af
c:
	bf = m.G1
	if bf == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = al
	H = am
	P = an
	x = ao
	I = ap
	goto e
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = k
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	e = aw
	goto g
h:
	ay = m.G0
	Q = ay + -64
	m.G0 = Q
	c = Q
	goto i
j:
	if q != 0 {
		goto ae
	}
	R = I
	S = 16792154
af:
	r = S
	s = 21
	y = R
	goto k
ae:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if J != 0 {
		l = q
		K = H
		d = J
		goto r
	}
	R = J
	S = 16792109
	goto af
l:
	U = 0
	m.StepsLeft = b - 1
	Fn1651(m, 21, r, U)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		g = r
		h = s
		i = x
		j = y
		k = U
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 96601
	*(*int32)(unsafe.Add(a, uint32(c))) = 16871287
	goto o
p:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16912702, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	aE = m.G1
	if aE == V {
		g = r
		h = s
		i = x
		j = y
		k = V
		goto a
	}
	goto q
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+151)))
	z = base.B2i32(aH == 1)
	goto t
u:
	if z != 0 {
		f = l
		C = K
		W = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 96605
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16871287
	n = 21
	o = c + 48
	goto v
w:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16912702, o)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		g = l
		h = n
		i = o
		j = d
		k = 2
		goto a
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 21
	goto z
A:
	m.StepsLeft = b - 1
	Fn1725(m, d, 21)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = l
		h = n
		i = o
		j = d
		k = 3
		goto a
	}
	goto B
C:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	A = c + 32
	goto D
E:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16912789, A)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		g = A
		h = n
		i = o
		j = d
		k = 4
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 96609
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16871287
	B = c + 16
	goto H
I:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16912702, B)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		g = B
		h = n
		i = o
		j = d
		k = 5
		goto a
	}
	goto J
L:
	aX = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	D = base.B2i32(uint32(C) < uint32(aX))
	goto M
N:
	if D != 0 {
		t = C
		goto R
	}
	X = 25
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = X
	E = X
	goto O
P:
	m.StepsLeft = b - 1
	Fn1725(m, d, 25)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = f
		h = E
		i = D
		j = d
		k = 6
		goto a
	}
	goto Q
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	F = a3 + t*40
	Y = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if Y == 0 {
		goto b
	}
	if 30 < uint32(t) {
		goto ag
	}
	L = int32(1) << (uint(t) % 32)
ah:
	if Y&L == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if a4&L != 0 {
		goto ai
	}
aj:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(a6)
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	N = a7 & 144
	u = F
	goto T
ag:
	L = -2147483648
	goto ah
ai:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if a5&4 == 0 {
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(F)))
	if 1 < uint64(bp) {
		goto b
	}
	goto aj
U:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+24))
	aa = base.B2i32(Z == 0)
	if Z == 0 {
		ac = aa
		ad = d
		goto aa
	}
	O = aa
	goto V
W:
	m.StepsLeft = b - 1
	Fn1782(m, u)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = f
		h = O
		i = u
		j = d
		k = 7
		goto a
	}
	goto X
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = bc
	goto Z
ab:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = ae
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(be)
	af = ae
	goto ac
ad:
	m.G0 = c - -64
	m.StepsLeft = b
	return G
}
func Fn2020(m *base.Module, l0 int32, l1 int32) {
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
	Fn1656(m, c, d)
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
	bb = *(*int32)(unsafe.Add(a, _consts[19]))
	H = base.B2i32(bb == 0)
	goto v
w:
	if H != 0 {
		ao = H
		S = g
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bi = 18697960
	ak = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = ak - R
	bj = 18697996
	bk = *(*int32)(unsafe.Add(a, _consts[22]))
	al = bk - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = al
	am = al
	an = ak
	goto B
D:
	bm = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bz = Fn1677(m, c, s)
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
	bD = Fn1662(m, s)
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
	bG = *(*int32)(unsafe.Add(a, _consts[19]))
	C = aD
	O = base.B2i32(bG == 0)
	goto T
U:
	if O != 0 {
		aG = O
		goto aa
	}
	bI = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bN = 18697960
	bO = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bO - Y
	bP = 18697996
	bQ = *(*int32)(unsafe.Add(a, _consts[22]))
	aE = bQ - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aE
	aF = aE
	goto Z
ab:
	bS = *(*int32)(unsafe.Add(a, _consts[23]))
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
func Fn2318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, a2, a3, a4, a5, a6, o, a7, a8, a9, ba, bb, bc, bd, d, ae int32
	var t, u, as, at, au, be, bf, bg, bh, bi, bj, bk, j, bl, bm, v int32
	var bn, bo, bp, i, J, b, K, bq, av, af, br, bs, bt, bu, bv, w int32
	var bw, bx, by, bz, bA, L, x, ag, N, aw, bB, bC, bD, bE, bF, bG int32
	var bH, ax, bI, bJ, ay, e, az, bK, aA, ah, bL, aB, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, y, bX, bY, bZ, aC, b0, p, b1, b2 int32
	var b3, O, b4, P, b5, aD, b6, aE, b7, Q, b8, ai, b9, ca, cb, cc int32
	var cd, z, ce, cf, cg, ch, ci, R, A, aj, S, aF, cj, ck, cl, cm int32
	var cn, co, cp, aG, cq, cr, aH, f, aI, cs, aJ, ak, ct, aK, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, B, cF, cG, cH, aL, cI, q int32
	var cJ, cK, cL, T, cM, U, cN, cO, aM, cP, V, cQ, al, cR, cS, cT int32
	var cU, cV, C, cW, cX, cY, cZ, c0, W, D, am, X, aN, c1, c2, c3 int32
	var c4, c5, c6, c7, aO, c8, c9, aP, g, aQ, da, aR, an, db, aS, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, E, dn, do, dp, aT, dq int32
	var r, dr, ds, dt, Y, du, Z, dv, dw, aU, dx, aa, dy, ao, dz, dA int32
	var dB, dC, dD, F, dE, dF, dG, dH, dI, ab, G, ap, ac, aV, dJ, dK int32
	var dL, dM, dN, dO, dP, aW, dQ, dR, aX, h, aY, dS, aZ, aq, dT, a0 int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, H, d5, d6, d7, a1 int32
	var d8, ad, d9, ea, eb, ar, ec, ed, ee, ef, k, l, n, eg, eh, ei int32
	var ej, ek, el, s, em, en, eo int32
	I = 0
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	d = l0
	ae = l1
	t = l2
	u = l3
	as = I
	at = I
	au = I
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	j = I
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	i = ae
	J = as
	b = at
	K = au
p:
	bq = m.G1
	av = 0
	if base.B2i32(bq == av)|base.B2i32(j == av) != 0 {
		goto q
	}
	p = K
r:
	b1 = m.G1
	if b1 == 0 {
		goto s
	}
	O = J
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	P = O
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
x:
	aE = P
y:
	b7 = m.G1
	if b7 == 0 {
		goto z
	}
	Q = aE
A:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	q = p
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	T = Q
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	U = T
G:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	aM = U
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	V = aM
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	r = q
N:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	Y = V
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	Z = Y
R:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
T:
	aU = Z
U:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	aa = aU
W:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
	ad = r
Y:
	d9 = m.G1
	if d9 == 0 {
		goto Z
	}
	ar = aa
aa:
	ec = m.G1
	if ec == 0 {
		goto ab
	}
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
b:
	ef = m.G1
	if ef == 0 {
		goto ae
	}
af:
	m.StepsLeft = c
	return
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+24))
	d = a7
	ae = a8
	t = a9
	u = ba
	as = bb
	at = bc
	au = bd
	goto l
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = n
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 28
	m.StepsLeft = c
	return
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto n
o:
	bm = m.G0
	v = bm - 160
	m.G0 = v
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+ae<<4)))
	*(*int32)(unsafe.Add(a, uint32(v)+112)) = 1
	i = bp
	J = v + 112
	b = v
	K = v + 128
	goto p
q:
	af = 0
	br = m.G1
	if br == 2 {
		goto ag
	}
	L = 24
	x = K
	ag = 16903885
	N = J
	aw = af
ah:
	bB = m.G1
	if bB == 2 {
		goto ai
	}
	ax = af
aj:
	bI = m.G1
	if bI == 0 {
		goto ak
	}
	e = aw
	az = af
al:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	ah = L
an:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(ax == aB) != 0 {
		goto ao
	}
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
c:
	bQ = m.G1
	if bQ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b0 = m.G1
	if b0 == 1 {
		k = J
		l = K
		n = 0
		goto a
	}
	p = aC
	goto r
ag:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	L = bw
	x = bx
	ag = by
	N = bz
	aw = bA
	goto ah
as:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ah
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	aC = 0
	goto d
ai:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ax = bH
	goto aj
ak:
	bJ = m.G0
	ay = bJ - 32
	m.G0 = ay
	e = ay
	az = base.B2i32(L <= 0)
	goto al
am:
	if az != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ah = e + 8
	goto an
ao:
	m.StepsLeft = c - 1
	Fn1666(m, ah, ag, N)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto as
	}
	goto ap
aq:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bO))) = uint8(bP)
	goto c
ar:
	m.G0 = e + 32
	aC = x
	goto d
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	b3 = Fn1845(m, b2, p, i)
	a = m.M
	c = m.StepsLeft
	O = base.B2i32(b3 == 0)
	goto t
u:
	if O != 0 {
		aE = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	P = b + 96
	goto v
w:
	m.StepsLeft = c - 1
	Fn2301(m, d, 16921415, P)
	a = m.M
	c = m.StepsLeft
	aD = 1
	b6 = m.G1
	if b6 == aD {
		k = P
		l = p
		n = aD
		goto a
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Q = b + 80
	goto A
B:
	ai = 0
	b9 = m.G1
	if b9 == 2 {
		goto at
	}
	R = 24
	A = p
	aj = 16903885
	S = Q
	aF = ai
au:
	cj = m.G1
	if cj == 2 {
		goto av
	}
	aG = ai
aw:
	cq = m.G1
	if cq == 0 {
		goto ax
	}
	f = aF
	aI = ai
ay:
	cs = m.G1
	if cs == 0 {
		goto az
	}
	ak = R
aA:
	ct = m.G1
	aK = 0
	if base.B2i32(ct == aK)|base.B2i32(aG == aK) != 0 {
		goto aB
	}
aC:
	cv = m.G1
	if cv == 0 {
		goto aD
	}
e:
	cy = m.G1
	if cy == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		k = Q
		l = p
		n = 2
		goto a
	}
	q = aL
	goto C
at:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 20
	cd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(z)+16))
	R = ce
	A = cf
	aj = cg
	S = ch
	aF = ci
	goto au
aF:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	aL = 0
	goto f
av:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aG = cp
	goto aw
ax:
	cr = m.G0
	aH = cr - 32
	m.G0 = aH
	f = aH
	aI = base.B2i32(R <= 0)
	goto ay
az:
	if aI != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	ak = f + 8
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn1666(m, ak, aj, S)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aF
	}
	goto aC
aD:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(A+cw))) = uint8(cx)
	goto e
aE:
	m.G0 = f + 32
	aL = A
	goto f
D:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	cL = Fn1845(m, cK, q, i)
	a = m.M
	c = m.StepsLeft
	T = base.B2i32(cL == 0)
	goto E
F:
	if T != 0 {
		aM = T
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	U = b - -64
	goto G
H:
	m.StepsLeft = c - 1
	Fn2301(m, d, 16921415, U)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		k = U
		l = q
		n = 3
		goto a
	}
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	V = b + 48
	goto L
M:
	al = 0
	cR = m.G1
	if cR == 2 {
		goto aG
	}
	W = 24
	D = q
	am = 16903885
	X = V
	aN = al
aH:
	c1 = m.G1
	if c1 == 2 {
		goto aI
	}
	aO = al
aJ:
	c8 = m.G1
	if c8 == 0 {
		goto aK
	}
	g = aN
	aQ = al
aL:
	da = m.G1
	if da == 0 {
		goto aM
	}
	an = W
aN:
	db = m.G1
	aS = 0
	if base.B2i32(db == aS)|base.B2i32(aO == aS) != 0 {
		goto aO
	}
aP:
	dd = m.G1
	if dd == 0 {
		goto aQ
	}
g:
	dg = m.G1
	if dg == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dq = m.G1
	if dq == 1 {
		k = V
		l = q
		n = 4
		goto a
	}
	r = aT
	goto N
aG:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	cX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	W = cW
	D = cX
	am = cY
	X = cZ
	aN = c0
	goto aH
aS:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	aT = 0
	goto h
aI:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aO = c7
	goto aJ
aK:
	c9 = m.G0
	aP = c9 - 32
	m.G0 = aP
	g = aP
	aQ = base.B2i32(W <= 0)
	goto aL
aM:
	if aQ != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	an = g + 8
	goto aN
aO:
	m.StepsLeft = c - 1
	Fn1666(m, an, am, X)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aS
	}
	goto aP
aQ:
	de = *(*int32)(unsafe.Add(a, uint32(g)+24))
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(D+de))) = uint8(df)
	goto g
aR:
	m.G0 = g + 32
	aT = D
	goto h
O:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	dt = Fn1845(m, ds, r, i)
	a = m.M
	c = m.StepsLeft
	Y = base.B2i32(dt == 0)
	goto P
Q:
	if Y != 0 {
		aU = Y
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Z = b + 32
	goto R
S:
	m.StepsLeft = c - 1
	Fn2301(m, d, 16921415, Z)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = Z
		l = r
		n = 5
		goto a
	}
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	aa = b + 16
	goto W
X:
	ao = 0
	dz = m.G1
	if dz == 2 {
		goto aT
	}
	ab = 24
	G = r
	ap = 16903885
	ac = aa
	aV = ao
aU:
	dJ = m.G1
	if dJ == 2 {
		goto aV
	}
	aW = ao
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	h = aV
	aY = ao
aY:
	dS = m.G1
	if dS == 0 {
		goto aZ
	}
	aq = ab
a0:
	dT = m.G1
	a0 = 0
	if base.B2i32(dT == a0)|base.B2i32(aW == a0) != 0 {
		goto a1
	}
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
i:
	dY = m.G1
	if dY == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d8 = m.G1
	if d8 == 1 {
		k = aa
		l = r
		n = 6
		goto a
	}
	ad = a1
	goto Y
aT:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 20
	dD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	dF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ab = dE
	G = dF
	ap = dG
	ac = dH
	aV = dI
	goto aU
a5:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	a1 = 0
	goto j
aV:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aW = dP
	goto aW
aX:
	dR = m.G0
	aX = dR - 32
	m.G0 = aX
	h = aX
	aY = base.B2i32(ab <= 0)
	goto aY
aZ:
	if aY != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	aq = h + 8
	goto a0
a1:
	m.StepsLeft = c - 1
	Fn1666(m, aq, ap, ac)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto a5
	}
	goto a2
a3:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(G+dW))) = uint8(dX)
	goto i
a4:
	m.G0 = h + 32
	a1 = G
	goto j
Z:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	eb = Fn1845(m, ea, ad, i)
	a = m.M
	c = m.StepsLeft
	ar = base.B2i32(eb == 0)
	goto aa
ab:
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn2301(m, d, 16921415, b)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		k = ar
		l = ad
		n = 7
		goto a
	}
	goto b
ae:
	m.G0 = b + 160
	goto af
}
func Fn2514(m *base.Module, l0 int32, l1 int32) int32 {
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
	bl = Fn2465(m, al, d, j, -1)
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
	bq = Fn1875(m, k, j)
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
	bu = base.B2i32(ar != 1157)
	if ar != 1157 {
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
	bB = Fn2546(m, c, H)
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
	bG = Fn2546(m, c, J)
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
	bO = Fn2546(m, c, O)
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
	bW = Fn2266(m, c, d)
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
func Fn2516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aA, aB, aC, aD, aE, e, aF, aG, aH, aI, aJ, aK, aL, c, g int32
	var h, P, Q, R, S, aM, aN, aO, aP, aQ, aR, aS, v, aT, T, U int32
	var w, x, y, aU, aV, V, aW, aX, W, z, n, o, k, aY, X, aZ int32
	var a0, p, a1, Y, q, a2, Z, A, a3, aa, a4, B, a5, ab, l, a6 int32
	var a7, ac, a8, ad, a9, ba, ae, C, r, bb, af, bc, d, bd, be, s int32
	var ag, ah, ai, D, aj, ak, al, am, E, bf, F, i, an, bg, bh, ao int32
	var ap, G, aq, ar, as, bi, bj, bk, bl, bm, bn, f, bo, bp, bq int32
	var at, br, bs, au, av, aw, H, I, J, K, ax, t, L, ay, N, az int64
	var O, u int64
	j = 0
	at = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	c = l0
	g = l1
	h = l2
	P = j
	Q = j
	R = j
	S = j
	au = at
	av = at
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	v = j
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	w = P
	x = Q
	y = S
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	z = w
	n = x
	o = R
	k = y
	H = au
	I = av
m:
	aY = m.G1
	X = 0
	if base.B2i32(aY == X)|base.B2i32(v == X) != 0 {
		goto n
	}
	p = z
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	q = p
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	A = h
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
u:
	B = A
a:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	ab = B
	l = q
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	ae = k
y:
	C = ab
	r = ae
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 44
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int64)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bs = *(*int64)(unsafe.Add(a, uint32(e)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aF
	g = aL
	h = aG
	P = aH
	Q = aI
	R = aJ
	S = aK
	au = br
	av = bs
	goto g
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = as
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = I
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 44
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
	v = aS
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = T
	x = base.B2i32(U < T)
	y = U
	goto k
l:
	if x != 0 {
		C = h
		r = y
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = w * 96
	aw = base.I64_extend_i32_u(W)
	z = W
	n = V
	o = aX
	k = aV
	H = aw
	I = aw | 16
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn1677(m, o, I)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		aq = h
		ar = z
		as = 0
		goto b
	}
	p = aZ
	goto o
p:
	if p != 0 {
		ab = h
		l = p
		goto w
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	q = base.B2i32(g == Y)
	goto q
r:
	if q != 0 {
		B = h
		goto a
	}
	Z = base.B2i32(h&1 == 0)
	if h&1 == 0 {
		B = Z
		goto a
	}
	A = Z
	goto s
t:
	m.StepsLeft = b - 1
	Fn1657(m, o, g)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a4 = m.G1
	if a4 == aa {
		aq = A
		ar = q
		as = aa
		goto b
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	m.StepsLeft = b
	return 0
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = H
	ac = l + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = l
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = a8 * 48
	if ad != 0 {
		goto B
	}
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9 << 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = ba
	goto y
B:
	base.MemoryCopy(m, ac, k, ad)
	goto C
A:
	af = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C&2 == 0 {
		goto D
	}
E:
	d = r*48 + bc
	if g == 0 {
		goto F
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if be&8 == 0 {
		F = 1
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+28))
	J = base.I64_extend_i32_s(s)
	if 8 <= uint32(s) {
		goto G
	}
	if uint32(s) < 2 {
		F = 65266
		goto c
	}
	al = 40
	N = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = N << 1
	am = al - 10
	if uint64(N) < 4 {
		al = am
		N = az
		goto H
	}
	E = am
	O = az
d:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&7<<1)+uint32(_consts[26]))))
	F = bf + E - 280
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(F)
	i = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if an&532480 == 0 {
		G = i
		goto e
	}
	if an&524288 != 0 {
		goto J
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bh != 114 {
		G = i
		goto e
	}
	ao = i + 12
K:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		i = ap
		goto I
	}
L:
	G = 0
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	m.StepsLeft = b
	return r
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	goto E
F:
	bd = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(bd)
	goto L
G:
	ag = 40
	if 256 <= uint32(s) {
		goto M
	}
	D = ag
	t = J
N:
	if uint64(t) < 16 {
		E = D
		O = t
		goto d
	}
	aj = D
	L = t
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int64(uint64(L) >> 1)
	ak = aj + 10
	if 31 < uint64(L) {
		aj = ak
		L = ay
		goto O
	}
	E = ak
	O = ay
	goto d
M:
	ah = ag
	K = J
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int64(uint64(K) >> 4)
	ai = ah + 40
	if 4095 < uint64(K) {
		ah = ai
		K = ax
		goto P
	}
	D = ai
	t = ax
	goto N
J:
	bg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ao = bg + 8
	goto K
}
func Fn2592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bx = Fn1677(m, v, 53)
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
	bZ = Fn2497(m, i, c, P)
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
	b6 = Fn2497(m, Q, c, an)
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
func Fn2625(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bN = Fn1670(m, h, az)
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
	cb = Fn1670(m, K, L)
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
	cv = Fn1722(m, o, 16862519, -1, aO, 0)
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
	cA = Fn1662(m, C)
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
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[15]))))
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
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cE)
	aS = 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(P+aS))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(H+aS))) = uint8(cG)
	aT = 2
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(P+aT))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(H+aT))) = uint8(cI)
	aU = 3
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(P+aU))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[15]))))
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
	Fn1793(m, s, i, c, aZ, 1140)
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
	Fn1723(m, I)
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
	Fn1718(m, ao, 16779118, 0)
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
func Fn2656(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1723(m, d)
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
	bZ = Fn1719(m, d, i, 0)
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
	co = Fn1670(m, f, Z)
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
	cM = Fn1670(m, L, N)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[19]))
	O = base.B2i32(c4 == 0)
	goto P
Q:
	if O != 0 {
		a7 = O
		goto W
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	db = 18697960
	dc = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = dc - al
	dd = 18697996
	de = *(*int32)(unsafe.Add(a, _consts[22]))
	a5 = de - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = a5
	a6 = a5
	goto V
X:
	dg = *(*int32)(unsafe.Add(a, _consts[23]))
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
func Fn2774(m *base.Module, l0 int32) {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[19]))
	y = base.B2i32(a5 == 0)
	goto N
O:
	if y != 0 {
		ak = y
		A = o
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bc = 18697960
	bd = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bd - O
	be = 18697996
	bf = *(*int32)(unsafe.Add(a, _consts[22]))
	ai = bf - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ai
	aj = ai
	goto T
V:
	bh = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bu = *(*int32)(unsafe.Add(a, _consts[19]))
	E = base.B2i32(bu == 0)
	goto ak
al:
	if E != 0 {
		ax = E
		G = p
		goto ar
	}
	bw = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bB = 18697960
	bC = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bC - S
	bD = 18697996
	bE = *(*int32)(unsafe.Add(a, _consts[22]))
	av = bE - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = av
	aw = av
	goto aq
as:
	bG = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[19]))
	I = base.B2i32(bN == 0)
	goto t
u:
	if I != 0 {
		aD = I
		aE = H
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bU = 18697960
	bV = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bV - V
	bW = 18697996
	bX = *(*int32)(unsafe.Add(a, _consts[22]))
	aB = bX - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aB
	aC = aB
	goto z
B:
	bZ = *(*int32)(unsafe.Add(a, _consts[23]))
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
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7557(m, c)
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
	a6 = Fn5894(m, s)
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
	bb = Fn3220(m, c, y, z)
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
	bf = Fn5894(m, S)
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
	bi = Fn3220(m, c, A, B)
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
	bo = Fn6812(m, g, t, p, T, 0)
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
	bu = Fn3220(m, c, U, D)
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
	bz = Fn5894(m, g)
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
	bC = Fn3117(m, c, V)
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
	Fn4096(m, c)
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
	Fn8594(m, al, aD, 2)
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
func Fn3206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bV = Fn8581(m, bU)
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
	w = 16898438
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
	ci = Fn8721(m)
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
	cm = Fn8823(m, I)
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
	cr = Fn3993(m, 0, J, K, w, l)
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
	cu = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = al
	cv = *(*int32)(unsafe.Add(a, _consts[28]))
	am = cu
	an = cv
	ao = h + 12
	goto ap
aq:
	aZ = 1
	m.StepsLeft = b - 1
	cx = Fn8705(m, am, an, aZ, ao)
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
	cQ = Fn8618(m, A, 141, av, s)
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
	c0 = Fn8770(m, T)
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
	Fn8594(m, aE, 0, bo)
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
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bV = Fn8581(m, bU)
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
	w = 16898438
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
	ci = Fn8721(m)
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
	cm = Fn8823(m, I)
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
	cr = Fn3993(m, 0, J, K, w, l)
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
	cu = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	cv = *(*int32)(unsafe.Add(a, _consts[28]))
	ao = cu
	ap = cv
	aq = h + 12
	goto ap
aq:
	aX = 1
	m.StepsLeft = b - 1
	cx = Fn8705(m, ao, ap, aX, aq)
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
	cQ = Fn8618(m, A, 141, ax, s)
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
	c0 = Fn8770(m, U)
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
	Fn8594(m, aC, 0, bo)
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
func Fn3398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bB = *(*int32)(unsafe.Add(a, _consts[29]))
	s = bB
	t = ar
	goto F
G:
	if s == 0 {
		goto M
	}
	bD = *(*int32)(unsafe.Add(a, _consts[30]))
	if bD == 0 {
		P = s
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = as
	u = as
	goto H
M:
	P = 18707840
	goto e
I:
	m.StepsLeft = c - 1
	bF = Fn8858(m, u)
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
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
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
	bV = Fn4452(m, y, G, z, A, R, w)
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
	bY = *(*int32)(unsafe.Add(a, _consts[32]))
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
	aF = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn4460(m, b, b)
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
func Fn3547(m *base.Module, l0 int32) int32 {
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
	e6 = Fn3262(m, 1073741824)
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
	fd = Fn3332(m, y)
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
	fJ = Fn5874(m, l)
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
	fO = Fn5881(m, float64(3.141592653589793))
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
	gk = Fn3058(m, 2, ae)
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
	gU = *(*int32)(unsafe.Add(a, _consts[35]))
	ag = cL
	ah = gU
	a8 = a7
	b4 = nk
	goto bQ
bR:
	m.StepsLeft = b - 1
	gW = Fn4455(m, ag, ah, 4, 20)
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
	Fn8424(m, p)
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
	hf = Fn3510(m, o)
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
	hz = Fn3058(m, 2, am)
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
	h8 = Fn5957(m, t)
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
		R = 18723716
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
	c6 = 18725212
ct:
	R = c6
	goto j
cr:
	R = 18723712
	goto j
cq:
	R = 18723708
	goto j
cs:
	c6 = 18723644
	goto ct
cl:
	m.StepsLeft = b - 1
	ie = Fn6865(m, bi, bh, an)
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
	iL = Fn5874(m, n)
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
	iQ = Fn5881(m, float64(3.141592653589793))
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
	jm = Fn3058(m, 2, as)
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
	jW = Fn3262(m, 1073741824)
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
	j3 = Fn3332(m, H)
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
	kz = *(*int32)(unsafe.Add(a, _consts[35]))
	ax = dL
	ay = kz
	bH = bG
	b5 = nn
	goto do
dp:
	m.StepsLeft = b - 1
	kB = Fn4455(m, ax, ay, 4, 20)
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
	Fn8424(m, r)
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
	lf = Fn5957(m, u)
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
		T = 18723716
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
	dY = 18725212
dR:
	T = dY
	goto n
dP:
	T = 18723712
	goto n
dO:
	T = 18723708
	goto n
dQ:
	dY = 18723644
	goto dR
dJ:
	m.StepsLeft = b - 1
	ll = Fn6865(m, bR, bQ, aA)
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
	lA = Fn3501(m, d)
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
	lE = *(*int32)(unsafe.Add(a, _consts[33]))
	aC = lE
	goto aO
aP:
	d6 = 0
	m.StepsLeft = b - 1
	lG = Fn8618(m, J, aC, d6, d6)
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
	l2 = Fn3509(m, k)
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
	l9 = Fn3510(m, s)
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
	md = Fn3509(m, aD)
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
	mk = Fn5823(m, aG, aF)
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
	mo = *(*int32)(unsafe.Add(a, _consts[34]))
	b3 = mo
	goto em
en:
	eh = 0
	m.StepsLeft = b - 1
	mq = Fn8618(m, N, b3, eh, eh)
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
	mV = Fn3058(m, 2, aL)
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
func Fn3784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[32]))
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
	b9 = Fn4441(m, af)
	a = m.M
	b = m.StepsLeft
	aZ = b9
ak:
	m.StepsLeft = b - 1
	Fn4536(m, aZ, c)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[36]))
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
	cx = *(*int32)(unsafe.Add(a, _consts[18]))
	C = cx
	goto av
aw:
	m.StepsLeft = b - 1
	cz = Fn3056(m, C, i)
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
	Fn3060(m, e, 0, i, B, e)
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
	cU = Fn3058(m, al, f)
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
	cY = Fn3070(m, k, F)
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
	dl = Fn8642(m, K, an, ao, ap, bh)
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
	bl = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dC = Fn4441(m, aw)
	a = m.M
	b = m.StepsLeft
	bn = dC
aT:
	m.StepsLeft = b - 1
	Fn4536(m, bn, c)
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
	dB = *(*int32)(unsafe.Add(a, _consts[36]))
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
	dZ = Fn8642(m, R, ay, az, aA, bs)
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
	bw = *(*int32)(unsafe.Add(a, _consts[32]))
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
	eg = Fn4441(m, aG)
	a = m.M
	b = m.StepsLeft
	by = eg
a9:
	m.StepsLeft = b - 1
	Fn4536(m, by, c)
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
	ef = *(*int32)(unsafe.Add(a, _consts[36]))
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
	eF = Fn8642(m, aK, aL, aM, aN, bE)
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
	bG = *(*int32)(unsafe.Add(a, _consts[32]))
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
	eW = Fn4441(m, aR)
	a = m.M
	b = m.StepsLeft
	bI = eW
bp:
	m.StepsLeft = b - 1
	Fn4536(m, bI, c)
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
	eV = *(*int32)(unsafe.Add(a, _consts[36]))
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
func Fn3863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, _consts[37]))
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
	cf = Fn6089(m, c, 5, 16860535, 3377)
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
	cj = Fn7937(m, ab)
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
	cn = *(*int32)(unsafe.Add(a, _consts[38]))
	aw = cn
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3986(m, aw, 16860478, I)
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
	cD = *(*int32)(unsafe.Add(a, _consts[39]))
	ad = cD
	goto y
z:
	m.StepsLeft = b - 1
	cF = Fn4753(m, ad, E)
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
	cK = Fn8580(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + a9
	cL = *(*int32)(unsafe.Add(a, _consts[40]))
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
	af = 17964736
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
	da = Fn4467(m, aG, aD, aE, af)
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
	dr = Fn3838(m, d, am, i, C, D, 0, 2, j)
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
	dw = Fn8581(m, dv)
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
	if ag == 17964736 {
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
	Fn4012(m, h, 17964736)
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
	dW = *(*int32)(unsafe.Add(a, _consts[41]))
	ah = dW
	goto a2
a3:
	bq = 0
	m.StepsLeft = b - 1
	dY = Fn6409(m, ah, bq)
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
	Fn4460(m, e, k)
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
	Fn4013(m, e, 16823469)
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
	ek = *(*int32)(unsafe.Add(a, _consts[14]))
	aS = ek
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3986(m, aS, 16823432, 0)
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
func Fn4159(m *base.Module, l0 int32) int32 {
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
	cX = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	cY = Fn4572(m, 24)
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
	c1 = Fn4456(m, D, 8199, 24)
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
	c6 = Fn4455(m, T, S, 7, 24)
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
	da = Fn4530(m, 0, 4)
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
	dH = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dN = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn7971(m, V, 4656, f)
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
	ee = *(*int32)(unsafe.Add(a, _consts[38]))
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
	Fn3986(m, aC, 16909718, bA)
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
	ey = Fn7932(m, ab, 2)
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
	eB = Fn7938(m, H)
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
	aF = 16904519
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
	eX = Fn7551(m, 120)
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
	Fn7438(m, A, aL, aF, ad)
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
	fy = Fn7506(m, 18690392, ag, bQ)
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
	Fn4006(m, 16846897, 0)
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
	Fn4006(m, 16846897, 0)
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
	fW = Fn3070(m, f, N)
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
	f1 = *(*int32)(unsafe.Add(a, _consts[43]))
	a1 = f1
	goto at
au:
	m.StepsLeft = b - 1
	Fn3986(m, a1, 16804031, 0)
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
func Fn4177(m *base.Module, l0 int32, l1 int32) int32 {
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
	an = Fn8600(m, bh)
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
	Fn4006(m, 16882294, bk)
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
	cY = 18726768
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
	dz = Fn8423(m, P, aE, 4638)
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16953774
	if aH&-3 != 0 {
		goto aW
	}
	bF = 16783751
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bF
	Q = d + 16
	goto F
aW:
	bF = 17012653
	goto aX
G:
	R = 0
	dO = m.G1
	if dO == 2 {
		goto aY
	}
	E = 16953148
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
	d7 = Fn8721(m)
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
	eb = Fn8823(m, T)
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
	eg = Fn3993(m, 0, U, V, E, y)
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
	ej = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aK
	ek = *(*int32)(unsafe.Add(a, _consts[28]))
	aL = ej
	aM = ek
	aN = t + 12
	goto bd
be:
	bL = 1
	m.StepsLeft = b - 1
	em = Fn8705(m, aL, aM, bL, aN)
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
	aX = Fn8600(m, bV)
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
	Fn4006(m, 16882294, bY)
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
	fb = Fn8844(m)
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
	Fn4181(m, ab, s)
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
	Fn3989(m, s, 3)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16859050
	fk = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = fk
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3986(m, ac, 16801108, d)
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
	fp = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = fp
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3986(m, a2, 16850177, 0)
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
func Fn4228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7557(m, c)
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
	z = 17966560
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
	Fn4012(m, U, z)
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
	Fn4013(m, t, al)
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
	Fn4460(m, c, g)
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
	bj = *(*int32)(unsafe.Add(a, _consts[44]))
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
	Fn3986(m, Y, 16993855, d)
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
	Fn4096(m, c)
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
	dj = *(*int32)(unsafe.Add(a, _consts[44]))
	at = dj
	goto aM
aN:
	bo = 0
	m.StepsLeft = b - 1
	Fn3986(m, at, 16778589, bo)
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
	dB = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(dB) <= uint32(L) {
		ay = ab
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn3986(m, Z, 16994003, ad)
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
	bv = Fn8598(m, dO)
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
	aF = 2360
	aG = ae
	aH = 2361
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
	ed = Fn4142(m, aK, aF, aG, aH, aI)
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
	aN = 16825604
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
	eH = Fn4085(m, ag, aN)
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
	Fn4115(m, aP)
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
func Fn4261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, B, C, e, D, E, F, G, H, I, J, h int32
	var K, L, c, N, i, f, O, P, Q, R, S, T, U, j, V, W int32
	var X, Y, Z, aa, ab, k, ac, l, n, d, o, ad, ae, p, af, ag int32
	var q, g, ah, ai, aj, ak, al, am, r, an, ao, ap, aq, ar, s, as int32
	var t, at, u, au, av, aw, ax, ay, v, az, aA, aB, aC, aD int32
	w = m.G1
	if w == 2 {
		goto c
	}
	e = l0
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	h = 0
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	c = e
h:
	N = m.G1
	i = 0
	if base.B2i32(N == i)|base.B2i32(h == i) != 0 {
		goto i
	}
	t = c
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = C
	goto d
l:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + v
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = c
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + v
	m.StepsLeft = b
	return 0
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = J
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	c = L
	goto h
i:
	f = 0
	O = m.G1
	if O == 2 {
		goto m
	}
	j = f
n:
	V = m.G1
	if V == 2 {
		goto o
	}
	k = f
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	n = c
	d = j
	o = f
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
t:
	ae = m.G1
	p = 0
	if base.B2i32(ae == p)|base.B2i32(k == p) != 0 {
		goto u
	}
v:
	ag = m.G1
	if ag != 0 {
		goto w
	}
	q = 1
x:
	g = q
a:
	ah = m.G1
	if ah == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	as = m.G1
	if as == 1 {
		goto l
	}
	t = s
	goto j
m:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = U
	goto n
z:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + r
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = d
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + r
	s = 0
	goto b
o:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = ab
	goto p
q:
	l = c - 33
	n = l
	d = 0
	o = base.B2i32(15 < uint32(l))
	goto r
s:
	if o != 0 {
		g = d
		goto a
	}
	if int32(1)<<(uint(n)%32)&33025 == 0 {
		g = d
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn4573(m)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto z
	}
	goto v
w:
	q = d
	goto x
y:
	s = g
	goto b
k:
	if t != 0 {
		goto A
	}
	u = 0
B:
	m.StepsLeft = b
	return u
A:
	u = 6
	goto B
}
func Fn4468(m *base.Module, l0 int32, l1 int32) int32 {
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
	bH = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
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
	dl = *(*int32)(unsafe.Add(a, _consts[36]))
	if dl == 0 {
		goto av
	}
	goto ao
ap:
	dn = *(*int32)(unsafe.Add(a, _consts[48]))
	bJ = dn + 616
	do = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if do != 0 {
		bK = bJ
		goto as
	}
	goto aq
ar:
	dp = *(*int32)(unsafe.Add(a, _consts[48]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[14]))
	aO = 0
	dv = m.G0
	aP = dv - 16
	m.G0 = aP
	dw = *(*int32)(unsafe.Add(a, _consts[48]))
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
	bO = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dz = Fn4441(m, aR)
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
	dy = *(*int32)(unsafe.Add(a, _consts[36]))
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
	ac = 16784172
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
	dV = Fn8183(m)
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
	dY = Fn8098(m, 2514, af)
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
	d2 = *(*int32)(unsafe.Add(a, _consts[49]))
	D = d2
	goto aP
aQ:
	aV = 1
	m.StepsLeft = b - 1
	d4 = Fn9807(m, 16986988, 8, aV, D)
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
	d9 = Fn9670(m, D, ac, aW)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[32]))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[32]))
	er = base.B2i32(b3 == 0)
	if b3 == 0 {
		ao = er
		goto e
	}
	a2 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	H = 16936280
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
	eN = Fn8721(m)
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
	eR = Fn8823(m, al)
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
	eW = Fn3993(m, 0, am, an, H, t)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a6
	e0 = *(*int32)(unsafe.Add(a, _consts[28]))
	a7 = eZ
	a8 = e0
	a9 = h + 12
	goto bi
bj:
	cb = 1
	m.StepsLeft = b - 1
	e2 = Fn8705(m, a7, a8, cb, a9)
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
	fz = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	u = ci
	bg = base.B2i32(fz != 1)
	goto bz
bA:
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fB = Fn8183(m)
	a = m.M
	b = m.StepsLeft
	if fB == 0 {
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, _consts[52]))
	fD = *(*int32)(unsafe.Add(a, _consts[48]))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+608)))
	if fE != 0 {
		goto b
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if fF&8 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fG = Fn8183(m)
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
	fH = Fn8099(m)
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
	fK = Fn8098(m, 2552, as)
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
	Fn4490(m, L)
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
	Fn4551(m, L, ar)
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
	v = Fn9841(m, at)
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
	gn = *(*int32)(unsafe.Add(a, _consts[48]))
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
	gs = Fn8183(m)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		P = w
		goto c
	}
	m.StepsLeft = b - 1
	gt = Fn8099(m)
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
	gw = Fn8098(m, 2552, ay)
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
	Fn4490(m, O)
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
	Fn4551(m, O, aw)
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
	y = Fn9841(m, aB)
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
	Fn4445(m)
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
	A = Fn9841(m, aE)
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
	hc = Fn8099(m)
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
	he = Fn8183(m)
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
	hh = Fn8098(m, 2532, cM)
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
	hl = *(*int32)(unsafe.Add(a, _consts[49]))
	aG = hl
	goto cs
ct:
	bz = 1
	m.StepsLeft = b - 1
	hn = Fn9807(m, 16997195, 34, bz, aG)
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
	Fn9747(m, cO)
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
	Fn4445(m)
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
	Fn4602(m, T, bC, bB)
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
func Fn4477(m *base.Module, l0 int32, l1 int32) {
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
	b2 = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn4608(m, cf)
	a = m.M
	b = m.StepsLeft
	goto ab
Y:
	ch = *(*int32)(unsafe.Add(a, _consts[54]))
	aT = base.B2i32(uint32(ch) < 64)
	if aT == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	ci = 18719260
	aU = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	*(*int32)(unsafe.Add(a, _consts[55])) = f
	cj = 18719264
	ck = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = ck + 1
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
	Fn9842(m, f)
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
	Fn4608(m, cz)
	a = m.M
	b = m.StepsLeft
	goto af
G:
	cB = *(*int32)(unsafe.Add(a, _consts[54]))
	br = base.B2i32(uint32(cB) < 64)
	if br != 0 {
		*(*int64)(unsafe.Add(a, uint32(l))) = 0
		cC = 18719260
		bs = *(*int32)(unsafe.Add(a, _consts[55]))
		*(*int32)(unsafe.Add(a, uint32(g))) = bs
		*(*int32)(unsafe.Add(a, _consts[55])) = g
		cD = 18719264
		cE = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, _consts[54])) = cE + 1
		bt = bs
		goto H
	}
	m.StepsLeft = b - 1
	Fn9842(m, g)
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
	cI = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(cI+116))) = 0
	goto K
}
func Fn4583(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) {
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
	Fn9723(m)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ah
	}
	goto af
ag:
	m.StepsLeft = b - 1
	aV = Fn9827(m, j, 61)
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
	ai = *(*int32)(unsafe.Add(a, _consts[56]))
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
	cr = Fn9835(m, j, aj, ah)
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
	fx = Fn8406(m, e, c+124)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	cO = *(*int32)(unsafe.Add(a, _consts[49]))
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
	aq = 16999404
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
	c9 = Fn9670(m, ap, aq, t)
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
	be = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dt = *(*int32)(unsafe.Add(a, _consts[49]))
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
	ax = 17008024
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
	dO = Fn9670(m, aw, ax, w)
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
	bs = *(*int32)(unsafe.Add(a, _consts[32]))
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
	d7 = *(*int32)(unsafe.Add(a, _consts[49]))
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
	aD = 17007952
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
	es = Fn9670(m, aC, aD, z)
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
	bE = *(*int32)(unsafe.Add(a, _consts[32]))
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
	eL = *(*int32)(unsafe.Add(a, _consts[49]))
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
	aL = 17010363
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
	e6 = Fn9670(m, aK, aL, ab)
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
func Fn4646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bw = *(*int32)(unsafe.Add(a, _consts[57]))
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
	bz = Fn7932(m, 16810399, 11)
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
	*(*int32)(unsafe.Add(a, _consts[57])) = U
	goto ac
q:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	ap = *(*int32)(unsafe.Add(a, _consts[32]))
	if ap == 0 {
		goto ad
	}
	A = ap
ae:
	if A == 0 {
		B = A
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[36]))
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
	bP = Fn8580(m, bO)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + av
	c = au
	h = bP
	n = base.B2i32(d <= 0)
	goto r
c:
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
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
	bH = *(*int32)(unsafe.Add(a, _consts[48]))
	ar = bH + 616
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bI != 0 {
		as = ar
		goto aj
	}
	goto ah
ai:
	bJ = *(*int32)(unsafe.Add(a, _consts[48]))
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
	aB = Fn8580(m, bS)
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
	cb = Fn4738(m, q, H)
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
	ch = Fn4738(m, C, af)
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
	cy = Fn3470(m, K, L, aZ, N)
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
	cE = Fn5894(m, o)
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
	Fn9842(m, a4)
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
	cK = *(*int32)(unsafe.Add(a, _consts[14]))
	R = cK
	goto S
T:
	m.StepsLeft = b - 1
	Fn3986(m, R, 16849917, 0)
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
	Fn8594(m, f, ba, ba)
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
func Fn4749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aN = Fn4730(m, c, q, j, g)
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
func Fn4760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bm = Fn4718(m, u, 2605)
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
	br = Fn7468(m, N, j, e)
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
	bA = Fn4730(m, f, v, n, l)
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
	bE = Fn7468(m, i, j, e)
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
	bN = Fn7468(m, Q, j, e)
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
func Fn4831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cu = *(*int32)(unsafe.Add(a, _consts[59]))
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
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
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
	cU = Fn4453(m, H, w, S, a1, T, as)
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
	Fn4454(m, g)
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
	df = Fn4785(m, z)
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
	dj = *(*int32)(unsafe.Add(a, _consts[59]))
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
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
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
	dL = Fn4453(m, J, B, aa, bw, ab, aA)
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
	Fn4454(m, h)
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
	bO = 17967408
a6:
	ag = d + 16
	ah = bO
	goto G
a5:
	bO = 17967296
	goto a6
H:
	m.StepsLeft = b - 1
	d8 = Fn7443(m, ag, ah, c)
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
	eg = Fn4785(m, d)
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
	el = Fn4752(m, r, i, ai)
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
	eq = Fn4768(m, d, i, ak)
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
	ev = *(*int32)(unsafe.Add(a, _consts[14]))
	aL = ev
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3986(m, aL, 16965336, 0)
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
func Fn5476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bP = *(*int32)(unsafe.Add(a, _consts[61]))
	ad = bP
	goto d
I:
	bQ = *(*int32)(unsafe.Add(a, _consts[17]))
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
	cb = Fn7676(m, D, af, ag, aM)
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
	cM = Fn3561(m, f)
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
	cP = Fn3568(m, am)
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
	cU = Fn7533(m, H, ao, an)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dp = Fn7584(m, e, T, U)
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
	ds = Fn6651(m, aE)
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
func Fn5539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cw = Fn3056(m, aL, K)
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
	cL = Fn4768(m, Z, A, c)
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
	c4 = Fn9833(m, E)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, _consts[62]))
	ac = c4
	ad = c5
	goto av
aw:
	aU = 0
	m.StepsLeft = b - 1
	c7 = Fn7931(m, E, ac, ad, aU)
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
	dl = Fn7938(m, F)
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
	dn = Fn3070(m, c, o)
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
	dI = *(*int32)(unsafe.Add(a, _consts[63]))
	N = dI
	O = a8 ^ G - a8
	goto aH
aI:
	ai = 1
	m.StepsLeft = b - 1
	dK = Fn3245(m, N, ai, ai)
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
	dZ = Fn3070(m, c, q)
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
	ek = *(*int32)(unsafe.Add(a, _consts[63]))
	Q = ek
	R = bl ^ H - bl
	goto aV
aW:
	ao = 1
	m.StepsLeft = b - 1
	em = Fn3245(m, Q, ao, ao)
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
	eB = Fn3070(m, c, s)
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
	eW = *(*int32)(unsafe.Add(a, _consts[63]))
	T = eW
	U = by ^ I - by
	goto a9
ba:
	au = 1
	m.StepsLeft = b - 1
	eY = Fn3245(m, T, au, au)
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
	fd = Fn3070(m, c, B)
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
	fi = Fn3070(m, c, W)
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
	fC = *(*int32)(unsafe.Add(a, _consts[63]))
	X = fC
	Y = bL ^ J - bL
	goto bn
bo:
	aB = 1
	m.StepsLeft = b - 1
	fE = Fn3245(m, X, aB, aB)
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
	fT = Fn3070(m, c, aE)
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
func Fn5866(m *base.Module, l0 int32) {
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
	fI = *(*int32)(unsafe.Add(a, _consts[48]))
	if fI != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn9842(m, aA)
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
	fU = *(*int32)(unsafe.Add(a, _consts[48]))
	if fU != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn9842(m, e)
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
	dA = *(*int32)(unsafe.Add(a, _consts[48]))
	if dA != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn9842(m, Q)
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
	dG = *(*int32)(unsafe.Add(a, _consts[48]))
	if dG != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn9842(m, f)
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
	dn = *(*int32)(unsafe.Add(a, _consts[48]))
	if dn != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn9842(m, N)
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
	dt = *(*int32)(unsafe.Add(a, _consts[48]))
	if dt != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn9842(m, i)
	a = m.M
	b = m.StepsLeft
G:
	m.G0 = aJ + 16
	dy = *(*int32)(unsafe.Add(a, uint32(b9)))
	aM = dy
	goto at
au:
	cd = *(*int32)(unsafe.Add(a, _consts[32]))
	if cd == 0 {
		goto aw
	}
	n = cd
ax:
	if n == 0 {
		O = n
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, _consts[36]))
	if dp != 0 {
		O = n
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn4531(m, dq, N)
	a = m.M
	b = m.StepsLeft
	goto F
c:
	m.StepsLeft = b - 1
	dr = Fn4441(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, dr, N)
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
	cf = *(*int32)(unsafe.Add(a, _consts[32]))
	if cf == 0 {
		goto ay
	}
	o = cf
az:
	if o == 0 {
		P = o
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, _consts[36]))
	if dv != 0 {
		P = o
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o+328)))
	m.StepsLeft = b - 1
	Fn4531(m, dw, i)
	a = m.M
	b = m.StepsLeft
	goto G
d:
	m.StepsLeft = b - 1
	dx = Fn4441(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, dx, i)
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
	ci = *(*int32)(unsafe.Add(a, _consts[32]))
	if ci == 0 {
		goto aA
	}
	p = ci
aB:
	if p == 0 {
		R = p
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, _consts[36]))
	if dC != 0 {
		R = p
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p+328)))
	m.StepsLeft = b - 1
	Fn4531(m, dD, Q)
	a = m.M
	b = m.StepsLeft
	goto D
e:
	m.StepsLeft = b - 1
	dE = Fn4441(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, dE, Q)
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
	ck = *(*int32)(unsafe.Add(a, _consts[32]))
	if ck == 0 {
		goto aC
	}
	q = ck
aD:
	if q == 0 {
		S = q
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, _consts[36]))
	if dI != 0 {
		S = q
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn4531(m, dJ, f)
	a = m.M
	b = m.StepsLeft
	goto E
f:
	m.StepsLeft = b - 1
	dK = Fn4441(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, dK, f)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[48]))
	if d7 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn9842(m, X)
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
	ed = *(*int32)(unsafe.Add(a, _consts[48]))
	if ed != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn9842(m, g)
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
	d0 = *(*int32)(unsafe.Add(a, _consts[48]))
	if d0 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn9842(m, j)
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
	dO = *(*int32)(unsafe.Add(a, _consts[48]))
	if dO != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn9842(m, T)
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
	dU = *(*int32)(unsafe.Add(a, _consts[48]))
	if dU != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn9842(m, k)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = aX + 16
	goto aM
aO:
	cs = *(*int32)(unsafe.Add(a, _consts[32]))
	if cs == 0 {
		goto aQ
	}
	r = cs
aR:
	if r == 0 {
		U = r
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[36]))
	if dQ != 0 {
		U = r
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r+328)))
	m.StepsLeft = b - 1
	Fn4531(m, dR, T)
	a = m.M
	b = m.StepsLeft
	goto K
g:
	m.StepsLeft = b - 1
	dS = Fn4441(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, dS, T)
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
	cu = *(*int32)(unsafe.Add(a, _consts[32]))
	if cu == 0 {
		goto aS
	}
	s = cu
aT:
	if s == 0 {
		V = s
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, _consts[36]))
	if dW != 0 {
		V = s
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s+328)))
	m.StepsLeft = b - 1
	Fn4531(m, dX, k)
	a = m.M
	b = m.StepsLeft
	goto L
h:
	m.StepsLeft = b - 1
	dY = Fn4441(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, dY, k)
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
	cw = *(*int32)(unsafe.Add(a, _consts[32]))
	if cw == 0 {
		goto aU
	}
	t = cw
aV:
	if t == 0 {
		W = t
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[36]))
	if d2 != 0 {
		W = t
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(t+328)))
	m.StepsLeft = b - 1
	Fn4531(m, d3, j)
	a = m.M
	b = m.StepsLeft
	goto J
i:
	m.StepsLeft = b - 1
	d4 = Fn4441(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, d4, j)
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
	cz = *(*int32)(unsafe.Add(a, _consts[32]))
	if cz == 0 {
		goto aW
	}
	u = cz
aX:
	if u == 0 {
		Y = u
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[36]))
	if d9 != 0 {
		Y = u
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u+328)))
	m.StepsLeft = b - 1
	Fn4531(m, ea, X)
	a = m.M
	b = m.StepsLeft
	goto H
j:
	m.StepsLeft = b - 1
	eb = Fn4441(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, eb, X)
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
	cB = *(*int32)(unsafe.Add(a, _consts[32]))
	if cB == 0 {
		goto aY
	}
	v = cB
aZ:
	if v == 0 {
		Z = v
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, _consts[36]))
	if ef != 0 {
		Z = v
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn4531(m, eg, g)
	a = m.M
	b = m.StepsLeft
	goto I
k:
	m.StepsLeft = b - 1
	eh = Fn4441(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, eh, g)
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
	fn = *(*int32)(unsafe.Add(a, _consts[48]))
	if fn != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn9842(m, c)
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
	fh = *(*int32)(unsafe.Add(a, _consts[48]))
	if fh != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn9842(m, at)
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
	e7 = *(*int32)(unsafe.Add(a, _consts[48]))
	if e7 != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn9842(m, ar)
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
	e1 = *(*int32)(unsafe.Add(a, _consts[48]))
	if e1 != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn9842(m, ap)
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
	eV = *(*int32)(unsafe.Add(a, _consts[48]))
	if eV != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn9842(m, an)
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
	eP = *(*int32)(unsafe.Add(a, _consts[48]))
	if eP != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn9842(m, al)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if eJ != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn9842(m, aj)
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
	eD = *(*int32)(unsafe.Add(a, _consts[48]))
	if eD != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn9842(m, ah)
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
	ex = *(*int32)(unsafe.Add(a, _consts[48]))
	if ex != 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn9842(m, af)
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
	er = *(*int32)(unsafe.Add(a, _consts[48]))
	if er != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn9842(m, ad)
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
	el = *(*int32)(unsafe.Add(a, _consts[48]))
	if el != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn9842(m, ab)
	a = m.M
	b = m.StepsLeft
W:
	m.G0 = bc + 16
	c = bb
	goto a
bs:
	cG = *(*int32)(unsafe.Add(a, _consts[32]))
	if cG == 0 {
		goto bt
	}
	w = cG
bu:
	if w == 0 {
		ac = w
		goto l
	}
	en = *(*int32)(unsafe.Add(a, _consts[36]))
	if en != 0 {
		ac = w
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn4531(m, eo, ab)
	a = m.M
	b = m.StepsLeft
	goto W
l:
	m.StepsLeft = b - 1
	ep = Fn4441(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, ep, ab)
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
	cI = *(*int32)(unsafe.Add(a, _consts[32]))
	if cI == 0 {
		goto bv
	}
	x = cI
bw:
	if x == 0 {
		ae = x
		goto m
	}
	et = *(*int32)(unsafe.Add(a, _consts[36]))
	if et != 0 {
		ae = x
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x+328)))
	m.StepsLeft = b - 1
	Fn4531(m, eu, ad)
	a = m.M
	b = m.StepsLeft
	goto V
m:
	m.StepsLeft = b - 1
	ev = Fn4441(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, ev, ad)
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
	cK = *(*int32)(unsafe.Add(a, _consts[32]))
	if cK == 0 {
		goto bx
	}
	y = cK
by:
	if y == 0 {
		ag = y
		goto n
	}
	ez = *(*int32)(unsafe.Add(a, _consts[36]))
	if ez != 0 {
		ag = y
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(y+328)))
	m.StepsLeft = b - 1
	Fn4531(m, eA, af)
	a = m.M
	b = m.StepsLeft
	goto U
n:
	m.StepsLeft = b - 1
	eB = Fn4441(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, eB, af)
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
	cM = *(*int32)(unsafe.Add(a, _consts[32]))
	if cM == 0 {
		goto bz
	}
	z = cM
bA:
	if z == 0 {
		ai = z
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, _consts[36]))
	if eF != 0 {
		ai = z
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn4531(m, eG, ah)
	a = m.M
	b = m.StepsLeft
	goto T
o:
	m.StepsLeft = b - 1
	eH = Fn4441(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, eH, ah)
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
	cO = *(*int32)(unsafe.Add(a, _consts[32]))
	if cO == 0 {
		goto bB
	}
	A = cO
bC:
	if A == 0 {
		ak = A
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, _consts[36]))
	if eL != 0 {
		ak = A
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A+328)))
	m.StepsLeft = b - 1
	Fn4531(m, eM, aj)
	a = m.M
	b = m.StepsLeft
	goto S
p:
	m.StepsLeft = b - 1
	eN = Fn4441(m, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, eN, aj)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[32]))
	if cQ == 0 {
		goto bD
	}
	B = cQ
bE:
	if B == 0 {
		am = B
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, _consts[36]))
	if eR != 0 {
		am = B
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn4531(m, eS, al)
	a = m.M
	b = m.StepsLeft
	goto R
q:
	m.StepsLeft = b - 1
	eT = Fn4441(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, eT, al)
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
	cS = *(*int32)(unsafe.Add(a, _consts[32]))
	if cS == 0 {
		goto bF
	}
	C = cS
bG:
	if C == 0 {
		ao = C
		goto r
	}
	eX = *(*int32)(unsafe.Add(a, _consts[36]))
	if eX != 0 {
		ao = C
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C+328)))
	m.StepsLeft = b - 1
	Fn4531(m, eY, an)
	a = m.M
	b = m.StepsLeft
	goto Q
r:
	m.StepsLeft = b - 1
	eZ = Fn4441(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, eZ, an)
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
	cU = *(*int32)(unsafe.Add(a, _consts[32]))
	if cU == 0 {
		goto bH
	}
	D = cU
bI:
	if D == 0 {
		aq = D
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e3 != 0 {
		aq = D
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn4531(m, e4, ap)
	a = m.M
	b = m.StepsLeft
	goto P
s:
	m.StepsLeft = b - 1
	e5 = Fn4441(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, e5, ap)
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
	cW = *(*int32)(unsafe.Add(a, _consts[32]))
	if cW == 0 {
		goto bJ
	}
	E = cW
bK:
	if E == 0 {
		as = E
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e9 != 0 {
		as = E
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(E+328)))
	m.StepsLeft = b - 1
	Fn4531(m, fa, ar)
	a = m.M
	b = m.StepsLeft
	goto O
t:
	m.StepsLeft = b - 1
	fb = Fn4441(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, fb, ar)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[32]))
	if cZ == 0 {
		goto bL
	}
	F = cZ
bM:
	if F == 0 {
		au = F
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, _consts[36]))
	if fj != 0 {
		au = F
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn4531(m, fk, at)
	a = m.M
	b = m.StepsLeft
	goto N
u:
	m.StepsLeft = b - 1
	fl = Fn4441(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, fl, at)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[32]))
	if c1 == 0 {
		goto bN
	}
	G = c1
bO:
	if G == 0 {
		av = G
		goto v
	}
	fp = *(*int32)(unsafe.Add(a, _consts[36]))
	if fp != 0 {
		av = G
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn4531(m, fq, c)
	a = m.M
	b = m.StepsLeft
	goto M
v:
	m.StepsLeft = b - 1
	fr = Fn4441(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, fr, c)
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
	fv = *(*int32)(unsafe.Add(a, _consts[48]))
	if fv != 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn9842(m, ax)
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
	fB = *(*int32)(unsafe.Add(a, _consts[48]))
	if fB != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn9842(m, h)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[32]))
	if c7 == 0 {
		goto bS
	}
	H = c7
bT:
	if H == 0 {
		ay = H
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, _consts[36]))
	if fx != 0 {
		ay = H
		goto w
	}
	fy = *(*int32)(unsafe.Add(a, uint32(H+328)))
	m.StepsLeft = b - 1
	Fn4531(m, fy, ax)
	a = m.M
	b = m.StepsLeft
	goto X
w:
	m.StepsLeft = b - 1
	fz = Fn4441(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, fz, ax)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[32]))
	if c9 == 0 {
		goto bU
	}
	I = c9
bV:
	if I == 0 {
		az = I
		goto x
	}
	fD = *(*int32)(unsafe.Add(a, _consts[36]))
	if fD != 0 {
		az = I
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn4531(m, fE, h)
	a = m.M
	b = m.StepsLeft
	goto Y
x:
	m.StepsLeft = b - 1
	fF = Fn4441(m, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, fF, h)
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
	dd = *(*int32)(unsafe.Add(a, _consts[32]))
	if dd == 0 {
		goto bW
	}
	J = dd
bX:
	if J == 0 {
		aB = J
		goto y
	}
	fK = *(*int32)(unsafe.Add(a, _consts[36]))
	if fK != 0 {
		aB = J
		goto y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(J+328)))
	m.StepsLeft = b - 1
	Fn4531(m, fL, aA)
	a = m.M
	b = m.StepsLeft
	goto B
y:
	m.StepsLeft = b - 1
	fM = Fn4441(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, fM, aA)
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
	fO = *(*int32)(unsafe.Add(a, _consts[48]))
	if fO != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn9842(m, l)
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
	dh = *(*int32)(unsafe.Add(a, _consts[32]))
	if dh == 0 {
		goto b0
	}
	K = dh
b1:
	if K == 0 {
		aC = K
		goto z
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[36]))
	if fQ != 0 {
		aC = K
		goto z
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K+328)))
	m.StepsLeft = b - 1
	Fn4531(m, fR, l)
	a = m.M
	b = m.StepsLeft
	goto Z
z:
	m.StepsLeft = b - 1
	fS = Fn4441(m, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, fS, l)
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
	dj = *(*int32)(unsafe.Add(a, _consts[32]))
	if dj == 0 {
		goto b2
	}
	L = dj
b3:
	if L == 0 {
		aD = L
		goto A
	}
	fW = *(*int32)(unsafe.Add(a, _consts[36]))
	if fW != 0 {
		aD = L
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(L+328)))
	m.StepsLeft = b - 1
	Fn4531(m, fX, e)
	a = m.M
	b = m.StepsLeft
	goto C
A:
	m.StepsLeft = b - 1
	fY = Fn4441(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, fY, e)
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
func Fn6174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	am = 17976784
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
	am = 17976960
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
	bj = Fn7558(m, i, d, w)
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
	bC = Fn7558(m, i, d, p)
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
	Fn4006(m, 16837032, 0)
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
func Fn6297(m *base.Module, l0 int32) int32 {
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
	aB = Fn4585(m, 16)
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
	aF = Fn4530(m, 8, 4)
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
	Fn6197(m, d, 17000417, A)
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
	aP = Fn4585(m, 16)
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
	aT = Fn4530(m, 8, Y)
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
	Fn6197(m, d, 17000417, D)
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
	a3 = Fn4585(m, 16)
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
	a7 = Fn4530(m, 8, 4)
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
	Fn6197(m, d, 17000417, c)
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
func Fn6350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, _consts[61]))
	p = f
	q = d
	g = aW
	h = c
	goto b
n:
	m.StepsLeft = b - 1
	aY = Fn3562(m, 16922015)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[64]))
	if a1 <= af {
		H = 0
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(af<<4)+uint32(_consts[65])))
	H = a2
d:
	p = ad
	q = d
	g = H
	h = c
	goto b
r:
	m.StepsLeft = b - 1
	a4 = Fn3562(m, 16926068)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[64]))
	if a7 <= aj {
		J = 0
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aj<<4)+uint32(_consts[65])))
	J = a8
e:
	p = ah
	q = d
	g = J
	h = c
	goto b
v:
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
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
	al = *(*int32)(unsafe.Add(a, _consts[61]))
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
	bg = Fn6351(m, e)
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
	ar = *(*int32)(unsafe.Add(a, _consts[61]))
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
	bo = *(*int32)(unsafe.Add(a, _consts[62]))
	bp = *(*int32)(unsafe.Add(a, uint32(L+156)))
	if bo != bp {
		i = N
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[61]))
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 16922015
	goto N
O:
	m.StepsLeft = b - 1
	Fn4006(m, 16817316, l)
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
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 16926068
	F = l + 16
	goto T
U:
	m.StepsLeft = b - 1
	Fn4006(m, 16817316, F)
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
	bE = Fn6351(m, e)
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
func Fn6419(m *base.Module, l0 int32, l1 int32) int32 {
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
	a0 = Fn6417(m, q, c)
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
	Fn4006(m, 16968041, b)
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
func Fn6467(m *base.Module, l0 int32) int32 {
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
	Fn7557(m, c)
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
	Q = 16966932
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
	dm = Fn8721(m)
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
	dq = Fn8823(m, ah)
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
	dv = Fn3993(m, 0, ai, aj, Q, x)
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
	dy = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aT
	dz = *(*int32)(unsafe.Add(a, _consts[28]))
	aU = dy
	aV = dz
	aW = n + 12
	goto ay
az:
	bS = 1
	m.StepsLeft = b - 1
	dB = Fn8705(m, aU, aV, bS, aW)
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
	dU = Fn5432(m, y)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[32]))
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
	b4 = *(*int32)(unsafe.Add(a, _consts[48]))
	b5 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	cd = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn9079(m, a6, ar, ao)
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
	Fn4460(m, c, e)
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
	eH = *(*int32)(unsafe.Add(a, _consts[32]))
	if eH != 0 {
		E = B
		F = e
		G = z
		H = A
		I = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[48]))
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
	Y = 16959855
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
	e8 = Fn8721(m)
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
	fc = Fn8823(m, aB)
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
	fh = Fn3993(m, 0, aC, aD, Y, C)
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
	fk = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bc
	fl = *(*int32)(unsafe.Add(a, _consts[28]))
	bd = fk
	be = fl
	bf = o + 12
	goto bq
br:
	cq = 1
	m.StepsLeft = b - 1
	fn = Fn8705(m, bd, be, cq, bf)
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
	ac = 16957796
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
	fV = Fn8721(m)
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
	fZ = Fn8823(m, aF)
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
	f4 = Fn3993(m, 0, aG, aH, ac, D)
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
	f7 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bs
	f8 = *(*int32)(unsafe.Add(a, _consts[28]))
	bt = f7
	bu = f8
	bv = p + 12
	goto bI
bJ:
	cw = 1
	m.StepsLeft = b - 1
	ga = Fn8705(m, bt, bu, cw, bv)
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
	Fn4096(m, c)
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
func Fn6567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4112(m, E, F, 2, aG)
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
	cM = Fn6531(m, t)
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
	cQ = Fn6555(m, 16794171)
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
	cT = *(*int32)(unsafe.Add(a, _consts[66]))
	I = e + 4
	u = cT
	goto aR
aS:
	aO = 2
	m.StepsLeft = b - 1
	cV = Fn6080(m, aO, I, u)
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
	Fn4115(m, J)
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
	Fn4124(m, ae)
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
	dy = Fn6087(m, j, 5, 16860535, 3377)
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
	dO = Fn6641(m)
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
	dR = Fn5071(m, a4, z, N)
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
	dU = *(*int32)(unsafe.Add(a, _consts[66]))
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
	ec = Fn6079(m, P, ai, aj, a8)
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
	Fn4127(m, al, 6, 10)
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
	Fn8594(m, am, 0, bf)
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
func Fn7034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bA = Fn7042(m, b, t)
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
	bH = Fn5894(m, z)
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
	bT = Fn3274(m, N, L, O, 0, K, 7)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[38]))
	T = bZ
	goto L
M:
	m.StepsLeft = c - 1
	Fn3986(m, T, 16909718, 0)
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
	Fn8594(m, U, aZ, 2)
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
	cn = *(*int32)(unsafe.Add(a, _consts[67]))
	at = cn
	au = as
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn3986(m, at, 16996793, au)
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
	cD = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = cD
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn3986(m, aw, 16904787, s)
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
func Fn7071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bv = Fn7071(m, E, j, s)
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
	bB = Fn7077(m, F, G, j)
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
	bL = Fn7071(m, K, j, I)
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
	bS = Fn7071(m, N, j, L)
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
	b3 = Fn7071(m, al, j, R)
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
func Fn7269(m *base.Module, l0 int32) int32 {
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
	cc = *(*int32)(unsafe.Add(a, _consts[68]))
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
	cx = Fn8628(m, ac, aa, t, aZ)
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
	cL = *(*int32)(unsafe.Add(a, _consts[69]))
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
	c6 = Fn8628(m, ah, af, y, a7)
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
	dk = *(*int32)(unsafe.Add(a, _consts[70]))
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
	dF = Fn8628(m, am, ak, D, bg)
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
	dT = *(*int32)(unsafe.Add(a, _consts[71]))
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
	ee = Fn8628(m, ar, ap, I, bo)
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
	es = *(*int32)(unsafe.Add(a, _consts[72]))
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
	eN = Fn8628(m, aw, au, O, bw)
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
	az = 4029
	aA = S
	aB = 4030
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
	fp = Fn4142(m, aE, az, aA, aB, aC)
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
	fE = *(*int32)(unsafe.Add(a, _consts[14]))
	T = fE
	goto T
U:
	m.StepsLeft = b - 1
	Fn3986(m, T, 16853262, 0)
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
	fJ = *(*int32)(unsafe.Add(a, _consts[14]))
	U = fJ
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3986(m, U, 16852781, 0)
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
	fO = *(*int32)(unsafe.Add(a, _consts[14]))
	V = fO
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3986(m, V, 16833815, 0)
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
	fT = *(*int32)(unsafe.Add(a, _consts[14]))
	W = fT
	goto al
am:
	m.StepsLeft = b - 1
	Fn3986(m, W, 16794747, 0)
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
	fY = *(*int32)(unsafe.Add(a, _consts[14]))
	aO = fY
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3986(m, aO, 16788218, 0)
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
func Fn7342(m *base.Module, l0 int32) int32 {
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
	bs = Fn8581(m, br)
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
	aA = Fn8598(m, bv)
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
	by = Fn7938(m, K)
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
	ae = 4104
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
	bT = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	af = bT
	goto ay
az:
	m.StepsLeft = b - 1
	bV = Fn3836(m, O, ab, ac, ad, ae, af)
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
	Fn7557(m, c)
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
	aQ = base.B2i32(x == 18079884)
	if x == 18079884 {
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
	Fn4012(m, S, 18079884)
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
	Fn7297(m, c, 4107, c)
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
	if V == 18079884 {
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
	Fn4012(m, C, 18079884)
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
	Fn7500(m, W)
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
	Fn4096(m, c)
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
	Fn4013(m, c, 16796388)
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
	Fn4013(m, c, 16796388)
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
func Fn7346(m *base.Module, l0 int32) int32 {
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
	bC = Fn8581(m, bB)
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
	aG = Fn8598(m, bF)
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
	bI = Fn7938(m, P)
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
	ai = 4104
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
	b3 = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	aj = b3
	goto at
au:
	m.StepsLeft = b - 1
	b5 = Fn3836(m, S, af, ag, ah, ai, aj)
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
	Fn7557(m, c)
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
	aY = base.B2i32(C == 18079884)
	if C == 18079884 {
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
	Fn4012(m, X, 18079884)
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
	Fn7297(m, c, 4114, c)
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
	if Z == 18079884 {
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
	Fn4012(m, F, 18079884)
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
	Fn7500(m, aa)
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
	Fn4096(m, c)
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
	Fn4013(m, c, 16796388)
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
	Fn4013(m, c, 16796388)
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
func Fn7399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[73]))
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
	U = *(*int32)(unsafe.Add(a, _consts[74]))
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
	g = *(*int32)(unsafe.Add(a, _consts[73]))
	n = g + l0&524287*20
	z = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if z == 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if uint32(aq) < 10 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[74]))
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
	aA = *(*int32)(unsafe.Add(a, _consts[73]))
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
func Fn7457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cr = Fn7458(m, h, A, x)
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
func Fn7459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cr = Fn7458(m, h, A, x)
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
func Fn7485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[75]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[76]))))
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
	a9 = Fn4585(m, g)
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
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	N = bd<<2 + g
	B = l + 18081476
	goto o
p:
	m.StepsLeft = b - 1
	bf = Fn4585(m, N)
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
	bk = Fn4585(m, 24)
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
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[76]))))
	*(*uint16)(unsafe.Add(a, uint32(c+1))) = uint16(bp)
	aw = int32(8) << (uint(R) % 32)
	bq = base.B2i32(uint32(j) < 16)
	if uint32(j) < 16 {
		goto U
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[77])))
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
	bt = Fn4585(m, S)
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
	bw = *(*int32)(unsafe.Add(a, uint32(af<<3)+uint32(_consts[77])))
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
	bz = *(*int32)(unsafe.Add(a, _consts[6]))
	U = bz
	goto E
F:
	m.StepsLeft = b - 1
	Fn3986(m, U, 16862445, 0)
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
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	am = bE
	goto K
L:
	m.StepsLeft = b - 1
	Fn3986(m, am, 16862445, 0)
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
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bZ = Fn7897(m, h)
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
	cn = *(*int32)(unsafe.Add(a, _consts[59]))
	X = cn
	goto ak
al:
	m.StepsLeft = b - 1
	cp = Fn4456(m, X, 8, 40)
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
	cY = *(*int32)(unsafe.Add(a, _consts[59]))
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
	c0 = Fn4456(m, ac, 8, ad)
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
	a5 = 17967408
aR:
	af = i + 16
	ag = a5
	goto aC
aQ:
	a5 = 17967296
	goto aR
aD:
	m.StepsLeft = b - 1
	c6 = Fn7443(m, af, ag, f)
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
	dc = *(*int32)(unsafe.Add(a, _consts[14]))
	aD = dc
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3986(m, aD, 16965336, 0)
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
	dw = Fn7885(m, h, ai, av)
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
	dE = Fn4768(m, o, Q, ak)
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
	dI = *(*int32)(unsafe.Add(a, _consts[38]))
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
		S = 18723716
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
	bs = 18725212
a3:
	S = bs
	goto c
a1:
	S = 18723712
	goto c
a0:
	S = 18723708
	goto c
a2:
	bs = 18723644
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
	Fn3986(m, aN, 16964214, n)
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
func Fn8173(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = 18088032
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
	Fn4012(m, R, v)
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
	Fn4013(m, p, ak)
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
	a0 = base.B2i32(B == 18084176)
	if B == 18084176 {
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
	Fn4012(m, f, 18084176)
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
	if aa == 18084176 {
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
	Fn4012(m, C, 18084176)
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
	cu = *(*int32)(unsafe.Add(a, _consts[78]))
	ab = cu
	goto G
H:
	m.StepsLeft = b - 1
	Fn3986(m, ab, 16832435, 0)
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
	Fn4013(m, ac, 16832406)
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
	cC = *(*int32)(unsafe.Add(a, _consts[78]))
	ad = cC
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3986(m, ad, 16832513, 0)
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
	cH = *(*int32)(unsafe.Add(a, _consts[78]))
	af = cH
	goto V
W:
	m.StepsLeft = b - 1
	Fn3986(m, af, 16832473, 0)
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
	Fn4013(m, ag, 16832406)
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
	cP = *(*int32)(unsafe.Add(a, _consts[78]))
	aG = cP
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3986(m, aG, 16832553, 0)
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
func Fn8210(m *base.Module, l0 int32) int32 {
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
	bD = Fn6089(m, h, 5, 16860535, 3377)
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
	cc = Fn3561(m, v)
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
	cf = *(*int32)(unsafe.Add(a, _consts[64]))
	if cf <= av {
		H = 0
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av<<4)+uint32(_consts[65])))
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
	J = 16935781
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
	cy = Fn8219(m, x)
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
func Fn8332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bR = *(*int32)(unsafe.Add(a, _consts[32]))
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
	aK = *(*int32)(unsafe.Add(a, _consts[48]))
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn9079(m, al, S, P)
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
	cv = *(*int32)(unsafe.Add(a, _consts[79]))
	E = cv
	z = d + 12
	goto A
B:
	m.StepsLeft = b - 1
	cx = Fn7457(m, E, C, z)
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
	cD = Fn7457(m, V, w, F)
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
	cH = *(*int32)(unsafe.Add(a, _consts[32]))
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
	X = *(*int32)(unsafe.Add(a, _consts[48]))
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
	dc = *(*int32)(unsafe.Add(a, _consts[61]))
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = dd
	ax = dc
	goto aJ
aK:
	m.StepsLeft = b - 1
	df = Fn7520(m, aw, ae, av, ax)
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
	dv = int32(*(*uint16)(unsafe.Add(a, _consts[80])))
	*(*uint16)(unsafe.Add(a, uint32(B)+8)) = uint16(dv)
	dU = *(*int64)(unsafe.Add(a, _consts[81]))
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
	Fn7554(m, c, k)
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
	Fn8424(m, c)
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
	dE = Fn5738(m, c)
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
	Fn8331(m, K, aA, ag)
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
func Fn8372(m *base.Module, l0 int32) int32 {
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
	bd = base.B2i32(L == 18086656)
	if L == 18086656 {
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
	Fn4012(m, A, 18086656)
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
	dp = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	dq = Fn4572(m, 24)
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
	dt = Fn4456(m, Q, 8199, 24)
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
	dy = Fn4455(m, al, ak, 7, 24)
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
	dC = Fn4530(m, 0, 4)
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
	eh = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = eh
	goto aX
aY:
	bG = 0
	m.StepsLeft = b - 1
	Fn3986(m, aq, 16845204, bG)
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
	en = Fn9833(m, V)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, _consts[61]))
	aW = en
	aX = eo
	aY = em
	goto a3
a4:
	m.StepsLeft = b - 1
	eq = Fn7520(m, aY, V, aW, aX)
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
	eF = Fn8363(m, as)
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
	e0 = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	a1 = Fn3080(m, e0, a0)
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
	Fn4006(m, 16795137, W)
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
	fi = Fn8363(m, av)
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
	fD = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	a5 = Fn3080(m, fD, a4)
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
	Fn4006(m, 16795137, X)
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
	ga = Fn3058(m, 2, aB)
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
	gp = Fn3070(m, e, Y)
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
	Fn4013(m, H, 16783904)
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
	gx = *(*int32)(unsafe.Add(a, _consts[38]))
	a9 = gx
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3986(m, a9, 16826107, 0)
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
func Fn8376(m *base.Module, l0 int32, l1 int32) int32 {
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
	if H == 18086656 {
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
	Fn4012(m, y, 18086656)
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
	bL = Fn6087(m, q, 5, 16860535, 3377)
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
	ci = Fn7545(m, ac, N, ab, aJ)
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
	cN = Fn6050(m, z)
	a = m.M
	b = m.StepsLeft
	ae = cN
	goto aP
aQ:
	m.StepsLeft = b - 1
	cP = Fn7550(m, ae, z)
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
	c4 = Fn8375(m, 5, n, c)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[83]))
	if c7 == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[84]))
	if c8 == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[85]))
	if c9 == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	da = *(*int32)(unsafe.Add(a, _consts[86]))
	if da == e {
		aX = e
		aj = f
		ak = o
		al = g
		goto Y
	}
	db = *(*int32)(unsafe.Add(a, _consts[87]))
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
	Fn4013(m, s, 16783904)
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
	dg = *(*int32)(unsafe.Add(a, _consts[38]))
	P = dg
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3986(m, P, 16826107, 0)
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
	dl = Fn8344(m, r)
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
	Fn4127(m, ai, 6, 10)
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
	dS = *(*int32)(unsafe.Add(a, _consts[14]))
	R = dS
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3986(m, R, 16902005, 0)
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
	Fn4006(m, 16787768, 0)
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
func Fn8426(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bP = *(*int32)(unsafe.Add(a, _consts[88]))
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
	b9 = Fn6050(m, w)
	a = m.M
	b = m.StepsLeft
	ad = b9
	goto av
aw:
	aH = 1
	m.StepsLeft = b - 1
	cb = Fn7525(m, ad, w, aH)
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
	cr = Fn8423(m, L, z, 4637)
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
	cJ = Fn6050(m, F)
	a = m.M
	b = m.StepsLeft
	af = cJ
	goto aG
aH:
	m.StepsLeft = b - 1
	cL = Fn7550(m, af, F)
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
	cZ = Fn7558(m, t, 16944199, 2)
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
	dm = Fn6087(m, q, 5, 16860535, 3377)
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
	dq = Fn7626(m, ai, Q)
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
	dE = Fn7519(m, t)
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
	Fn6623(m, R)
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
	ev = *(*int32)(unsafe.Add(a, _consts[29]))
	S = ev
	T = be
	goto bh
bi:
	if S == 0 {
		goto bo
	}
	ex = *(*int32)(unsafe.Add(a, _consts[30]))
	if ex == 0 {
		as = S
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bf
	U = bf
	goto bj
bo:
	as = 18707840
	goto k
bk:
	m.StepsLeft = b - 1
	ez = Fn8858(m, U)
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
	eT = Fn7457(m, H, W, I)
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
	Fn4460(m, f, h)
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
func Fn8519(m *base.Module, l0 int32, l1 int32) {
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
	cc = *(*int32)(unsafe.Add(a, _consts[29]))
	H = cc
	I = aF
	goto aC
aD:
	if H == 0 {
		goto aJ
	}
	ce = *(*int32)(unsafe.Add(a, _consts[30]))
	if ce == 0 {
		ak = H
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aG
	J = aG
	goto aE
aJ:
	ak = 18707840
	goto g
aF:
	m.StepsLeft = b - 1
	cg = Fn8858(m, J)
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
	cA = Fn7457(m, B, L, C)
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
	Fn6623(m, S)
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
	db = *(*int32)(unsafe.Add(a, _consts[32]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[48]))
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	bc = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn9079(m, aq, Z, W)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = d8
	ac = bn
	goto a9
ba:
	if ab == 0 {
		goto bg
	}
	ea = *(*int32)(unsafe.Add(a, _consts[30]))
	if ea == 0 {
		as = ab
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bo
	ad = bo
	goto bb
bg:
	as = 18707840
	goto o
bc:
	m.StepsLeft = b - 1
	ec = Fn8858(m, ad)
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
	et = Fn3385(m, c, j)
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
	Fn4460(m, c, d)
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
	Fn7971(m, g, 4668, av)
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
	eF = *(*int32)(unsafe.Add(a, _consts[32]))
	if eF == 0 {
		goto bh
	}
bi:
	m.G0 = h + 16
	goto at
bh:
	af = *(*int32)(unsafe.Add(a, _consts[48]))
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
func Fn9068(m *base.Module, l0 int32, l1 int32) int32 {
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
	cc = *(*int32)(unsafe.Add(a, _consts[89]))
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
	cl = Fn9040(m, c, Y)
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
	cx = Fn9068(m, c, P)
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
	aw = 16994655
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
	cU = Fn7551(m, 120)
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
	Fn7438(m, v, aC, aw, af)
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
	Fn4006(m, 16882235, 0)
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
	dn = Fn9068(m, r, s)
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
	aK = 16994641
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
	dK = Fn7551(m, 120)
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
	Fn7438(m, B, aQ, aK, ap)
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
func Fn9100(m *base.Module, l0 int32) int32 {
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
	aK = base.B2i32(C == 18090176)
	if C == 18090176 {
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
	Fn4012(m, H, 18090176)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	aS = *(*int32)(unsafe.Add(a, _consts[48]))
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn9079(m, au, Q, N)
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
	cH = *(*int32)(unsafe.Add(a, _consts[32]))
	if cH == 0 {
	}
	a8 = d + 12
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	S = cI
	t = a8
	goto I
J:
	m.StepsLeft = b - 1
	Fn4727(m, S, 4926, c)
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
	bc = *(*int32)(unsafe.Add(a, _consts[32]))
	if bc != 0 {
		af = bc
		ag = av
		ah = t
		ai = h
		goto b
	}
	bd = g + 4
	T = *(*int32)(unsafe.Add(a, _consts[48]))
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
	cO = 18726784
	cP = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = cP - 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = cQ
	goto au
av:
	cR = 18726780
	cS = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = cS - 1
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
	w = 18088032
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
	Fn4012(m, Z, w)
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
	Fn4013(m, f, aB)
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
	dG = Fn9093(m, v, F, 4925, c)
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
	dL = Fn9093(m, ae, 0, 4925, ad)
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
	Fn4013(m, G, 16789107)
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
func Fn9635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[92]))))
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
	bd = Fn7095(m, p, k, j)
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
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[93]))))
	af = d + bk
I:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[93]))))
	ag = bm + af
H:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[93]))))
	ah = ag + bo
G:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[93]))))
	ai = ah + bq
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[93]))))
	aj = ai + bs
E:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[94]))))
	ak = bu + aj
D:
	H = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae-H))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<(uint(H)%32))+uint32(_consts[93]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(H)%32))+uint32(_consts[94]))))
	am = bw + (bx + ak)
	if 7474 < uint32(am) {
		h = e
		goto a
	}
	an = am << 2
	v = int32(*(*int16)(unsafe.Add(a, uint32(an)+uint32(_consts[95]))))
	if v < 0 {
		h = e
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[96]))))
	if by != al {
		h = e
		goto a
	}
	ao = c | 1
	ap = v + 18519693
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
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v+18519692+d))))
	if bA != 0 {
		h = e
		goto a
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(an)+uint32(_consts[97]))))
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
func Fn9729(m *base.Module, l0 int32, l1 int32) int32 {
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
	ba = Fn9722(m, g, i, 18889108, 18889112, ah)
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
	be = *(*int32)(unsafe.Add(a, _consts[98]))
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
	B = 18889108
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
	bB = Fn9722(m, z, A, B, E, am)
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
	bF = Fn9742(m, z, A, B)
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
		bU = *(*int32)(unsafe.Add(a, _consts[100]))
		G = bU
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 44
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
	*(*int32)(unsafe.Add(a, _consts[99])) = 28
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
	ci = Fn9709(m, o, aD, H, I)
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
	*(*int32)(unsafe.Add(a, _consts[99])) = p
	J = p
	goto b
ag:
	m.StepsLeft = b - 1
	cm = Fn9704(m, o, W)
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
	*(*int32)(unsafe.Add(a, _consts[99])) = 2
	goto aj
ar:
	*(*int32)(unsafe.Add(a, _consts[99])) = X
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
